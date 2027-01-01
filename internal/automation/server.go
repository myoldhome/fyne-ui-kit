package automation

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Endpoint 是写入本地端点文件的连接信息。
type Endpoint struct {
	Addr      string `json:"addr"`
	Token     string `json:"token"`
	PID       int    `json:"pid"`
	Version   string `json:"version,omitempty"`
	StartedAt string `json:"startedAt"`
}

// ServeOptions 配置本地自动化服务。
type ServeOptions struct {
	Registry *Registry
	// Addr 必须是 loopback 地址，例如 127.0.0.1:0；空值默认 127.0.0.1:0。
	Addr string
	// Token 为空时自动生成随机令牌。
	Token string
	// Version 是写入 capabilities 与端点文件的应用版本说明。
	Version string
	// Invoke 用于把命令处理函数调度到 UI 线程（如 fyne.DoAndWait）；nil 表示直接调用。
	Invoke func(fn func())
}

// Server 是监听本地 loopback 的 JSON-RPC 服务。
type Server struct {
	reg     *Registry
	token   string
	version string
	invoke  func(fn func())
	ln      net.Listener
	http    *http.Server
	ep      Endpoint

	closeOnce sync.Once
}

// Serve 启动本地 JSON-RPC 服务并返回可用的 Server。
func Serve(opts ServeOptions) (*Server, error) {
	if opts.Registry == nil {
		return nil, Errorf("INVALID_SERVER", "Registry 不能为空")
	}
	addr := strings.TrimSpace(opts.Addr)
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, Errorf("INVALID_ADDRESS", "监听地址 %q 无效：%v", addr, err)
	}
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1":
		host = "127.0.0.1"
	case "::1":
	default:
		return nil, Errorf("NON_LOOPBACK_ADDRESS", "自动化服务只允许监听 loopback 地址，收到 %q", addr)
	}
	token := opts.Token
	if token == "" {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			return nil, Errorf("TOKEN_FAILED", "生成访问令牌失败：%v", err)
		}
		token = hex.EncodeToString(buf)
	}
	listenAddr := net.JoinHostPort(host, port)
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return nil, Errorf("LISTEN_FAILED", "监听 %s 失败：%v", listenAddr, err)
	}
	s := &Server{
		reg:     opts.Registry,
		token:   token,
		version: opts.Version,
		invoke:  opts.Invoke,
		ln:      ln,
	}
	s.ep = Endpoint{
		Addr:      ln.Addr().String(),
		Token:     token,
		PID:       os.Getpid(),
		Version:   opts.Version,
		StartedAt: time.Now().Format(time.RFC3339),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/rpc", s.handleRPC)
	s.http = &http.Server{Handler: mux}
	go func() {
		err := s.http.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			// 无日志框架时保持静默；客户端会通过连接失败感知服务退出。
			_ = err
		}
	}()
	return s, nil
}

// Endpoint 返回连接信息副本。
func (s *Server) Endpoint() Endpoint { return s.ep }

// Addr 返回实际监听地址。
func (s *Server) Addr() string { return s.ep.Addr }

// Token 返回本次会话的访问令牌。
func (s *Server) Token() string { return s.token }

// Close 关闭监听并等待服务退出。
func (s *Server) Close() error {
	var err error
	s.closeOnce.Do(func() {
		err = s.http.Close()
	})
	return err
}

func (s *Server) authorized(r *http.Request) bool {
	got := strings.TrimSpace(r.Header.Get("Authorization"))
	const prefix = "Bearer "
	if !strings.HasPrefix(got, prefix) {
		return false
	}
	got = strings.TrimSpace(strings.TrimPrefix(got, prefix))
	if len(got) != len(s.token) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) == 1
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authorized(r) {
		writeUnauthorized(w)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":        true,
		"pid":       s.ep.PID,
		"version":   s.version,
		"addr":      s.ep.Addr,
		"startedAt": s.ep.StartedAt,
	})
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func normalizeID(raw json.RawMessage) json.RawMessage {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || !json.Valid(trimmed) {
		return json.RawMessage("null")
	}
	return json.RawMessage(trimmed)
}

func writeRPC(w http.ResponseWriter, id json.RawMessage, result any, rpcErr *rpcError) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(rpcResponse{
		JSONRPC: "2.0",
		ID:      normalizeID(id),
		Result:  result,
		Error:   rpcErr,
	})
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(rpcResponse{
		JSONRPC: "2.0",
		ID:      json.RawMessage("null"),
		Error:   &rpcError{Code: -32001, Message: "unauthorized"},
	})
}

func (s *Server) handleRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.authorized(r) {
		writeUnauthorized(w)
		return
	}
	limit := int64(1 << 20)
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if err != nil {
		writeRPC(w, nil, nil, &rpcError{Code: -32700, Message: "请求体读取失败：" + err.Error()})
		return
	}
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeRPC(w, nil, nil, &rpcError{Code: -32700, Message: "JSON 解析失败：" + err.Error()})
		return
	}
	if req.JSONRPC != "2.0" || strings.TrimSpace(req.Method) == "" {
		writeRPC(w, req.ID, nil, &rpcError{Code: -32600, Message: "无效的 JSON-RPC 请求"})
		return
	}
	args := Args{}
	trimmedParams := bytes.TrimSpace(req.Params)
	if len(trimmedParams) > 0 && !bytes.Equal(trimmedParams, []byte("null")) {
		if trimmedParams[0] != '{' {
			writeRPC(w, req.ID, nil, &rpcError{Code: -32602, Message: "params 必须是 JSON 对象"})
			return
		}
		dec := json.NewDecoder(bytes.NewReader(trimmedParams))
		dec.UseNumber()
		if err := dec.Decode(&args); err != nil {
			writeRPC(w, req.ID, nil, &rpcError{Code: -32602, Message: "params 解析失败：" + err.Error()})
			return
		}
	}

	if req.Method == "rpc.capabilities" {
		res := Result{
			OK:           true,
			StateVersion: s.reg.Version(),
			Data: map[string]any{
				"server":   "fyne-ui-kit-showcase",
				"version":  s.version,
				"commands": s.reg.Commands(),
			},
		}
		writeRPC(w, req.ID, res, nil)
		return
	}

	source := strings.TrimSpace(r.Header.Get("X-Automation-Source"))
	if source == "" {
		source = "http"
	}
	if len(source) > 64 {
		source = source[:64]
	}
	var res Result
	run := func() {
		res = s.reg.Invoke(r.Context(), source, req.Method, args)
	}
	if err := runMaybeOnUI(s.invoke, run); err != nil {
		res = Result{OK: false, StateVersion: s.reg.Version(), Error: AsError(err)}
	}
	writeRPC(w, req.ID, res, nil)
}

func runMaybeOnUI(invoke func(fn func()), fn func()) (err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = Errorf("SERVER_PANIC", "执行命令时发生异常：%v", rec)
		}
	}()
	if invoke != nil {
		invoke(fn)
	} else {
		fn()
	}
	return nil
}

// DefaultEndpointPath 返回默认端点文件路径，可用 FYNEUI_AUTOMATION_FILE 覆盖。
func DefaultEndpointPath() string {
	if env := strings.TrimSpace(os.Getenv("FYNEUI_AUTOMATION_FILE")); env != "" {
		return env
	}
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "fyne-ui-kit", "automation.json")
}

// WriteEndpoint 原子写入端点文件（权限 0600）。
func WriteEndpoint(path string, ep Endpoint) error {
	if strings.TrimSpace(path) == "" {
		path = DefaultEndpointPath()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return Errorf("ENDPOINT_FAILED", "创建端点目录失败：%v", err)
	}
	data, err := json.MarshalIndent(ep, "", "  ")
	if err != nil {
		return Errorf("ENDPOINT_FAILED", "编码端点信息失败：%v", err)
	}
	data = append(data, '\n')
	tmp := fmt.Sprintf("%s.tmp-%d", path, os.Getpid())
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return Errorf("ENDPOINT_FAILED", "写入端点临时文件失败：%v", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return Errorf("ENDPOINT_FAILED", "替换端点文件失败：%v", err)
	}
	return nil
}

// ReadEndpoint 读取并校验端点文件。
func ReadEndpoint(path string) (Endpoint, error) {
	if strings.TrimSpace(path) == "" {
		path = DefaultEndpointPath()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Endpoint{}, Errorf("ENDPOINT_NOT_FOUND", "读取端点文件 %s 失败：%v", path, err)
	}
	var ep Endpoint
	if err := json.Unmarshal(data, &ep); err != nil {
		return Endpoint{}, Errorf("ENDPOINT_INVALID", "解析端点文件 %s 失败：%v", path, err)
	}
	if ep.Addr == "" || ep.Token == "" {
		return Endpoint{}, Errorf("ENDPOINT_INVALID", "端点文件 %s 缺少 addr 或 token", path)
	}
	return ep, nil
}

// RemoveEndpoint 仅当端点文件记录的 PID 与 pid 一致时删除，避免误删新实例的文件。
func RemoveEndpoint(path string, pid int) error {
	if strings.TrimSpace(path) == "" {
		path = DefaultEndpointPath()
	}
	ep, err := ReadEndpoint(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return nil
	}
	if pid != 0 && ep.PID != pid {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Client 是自动化本地服务的轻量 JSON-RPC 客户端。
type Client struct {
	Addr  string
	Token string
	HTTP  *http.Client
}

// NewClient 根据端点信息创建客户端。
func NewClient(ep Endpoint) *Client {
	return &Client{
		Addr:  ep.Addr,
		Token: ep.Token,
		HTTP:  &http.Client{Timeout: 60 * time.Second},
	}
}

// NewClientForEndpointFile 从端点文件创建客户端。
func NewClientForEndpointFile(path string) (*Client, error) {
	ep, err := ReadEndpoint(path)
	if err != nil {
		return nil, err
	}
	return NewClient(ep), nil
}

// NewClientFromOptions 解析 CLI/MCP 的连接参数：显式 addr+token 优先，
// 否则读取端点文件（file 为空时使用默认端点文件）。
func NewClientFromOptions(file, addr, token string) (*Client, error) {
	addr = strings.TrimSpace(addr)
	token = strings.TrimSpace(token)
	if addr != "" || token != "" {
		if addr == "" || token == "" {
			return nil, Errorf("INVALID_ENDPOINT", "使用 addr 直连时必须同时提供 token")
		}
		return NewClient(Endpoint{Addr: addr, Token: token}), nil
	}
	return NewClientForEndpointFile(file)
}

func (c *Client) baseURL() string {
	addr := strings.TrimSpace(c.Addr)
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return strings.TrimRight(addr, "/")
	}
	return "http://" + strings.TrimRight(addr, "/")
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 60 * time.Second}
}

// Health 检查服务是否在线且令牌有效。
func (c *Client) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL()+"/health", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return Errorf("CONNECT_FAILED", "连接自动化服务失败：%v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Errorf("HEALTH_FAILED", "健康检查返回 HTTP %d", resp.StatusCode)
	}
	return nil
}

// Invoke 通过 JSON-RPC 调用一条命令。
// 传输与解码失败返回 error；协议层错误或业务失败以 Result.OK=false 返回。
func (c *Client) Invoke(ctx context.Context, method string, args Args) (Result, error) {
	if args == nil {
		args = Args{}
	}
	payload, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  args,
	})
	if err != nil {
		return Result{}, Errorf("ENCODE_FAILED", "编码请求失败：%v", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL()+"/rpc", bytes.NewReader(payload))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return Result{}, Errorf("CONNECT_FAILED", "调用自动化服务失败：%v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return Result{}, Errorf("READ_FAILED", "读取响应失败：%v", err)
	}
	var env struct {
		Result *Result   `json:"result"`
		Error  *rpcError `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		if resp.StatusCode != http.StatusOK {
			return Result{}, Errorf("HTTP_ERROR", "自动化服务返回 HTTP %d：%s", resp.StatusCode, strings.TrimSpace(string(body)))
		}
		return Result{}, Errorf("DECODE_FAILED", "解析响应失败：%v", err)
	}
	if env.Error != nil {
		code := "RPC_ERROR"
		switch {
		case resp.StatusCode == http.StatusUnauthorized || env.Error.Code == -32001:
			code = "UNAUTHORIZED"
		case env.Error.Code == -32601:
			code = "UNKNOWN_METHOD"
		case env.Error.Code == -32602:
			code = "INVALID_PARAMS"
		}
		return Result{OK: false, Error: &Error{Code: code, Message: env.Error.Message}}, nil
	}
	if env.Result == nil {
		if resp.StatusCode != http.StatusOK {
			return Result{}, Errorf("HTTP_ERROR", "自动化服务返回 HTTP %d", resp.StatusCode)
		}
		return Result{}, Errorf("DECODE_FAILED", "响应缺少 result")
	}
	return *env.Result, nil
}

// ListCommands 读取服务端注册的命令描述。
func (c *Client) ListCommands(ctx context.Context) ([]Command, error) {
	res, err := c.Invoke(ctx, "rpc.capabilities", nil)
	if err != nil {
		return nil, err
	}
	if !res.OK {
		return nil, res.Error
	}
	var payload struct {
		Commands []Command `json:"commands"`
	}
	if err := DecodeData(res.Data, &payload); err != nil {
		return nil, err
	}
	return payload.Commands, nil
}

// DecodeData 把 Result.Data 重新编码到目标结构。
func DecodeData(data any, out any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return Errorf("DECODE_FAILED", "编码数据失败：%v", err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		return Errorf("DECODE_FAILED", "解析数据失败：%v", err)
	}
	return nil
}
