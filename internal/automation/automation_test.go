package automation

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRegistryValidationAndInvoke(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(Command{Name: "", Handler: func(context.Context, Args) (any, error) { return nil, nil }}); err == nil {
		t.Fatal("空命令名应注册失败")
	}
	if err := reg.Register(Command{Name: "noop"}); err == nil {
		t.Fatal("缺少处理函数应注册失败")
	}
	cmd := Command{
		Name:        "echo",
		Description: "原样返回参数",
		InputSchema: map[string]any{"type": "object"},
		Handler: func(_ context.Context, args Args) (any, error) {
			s, err := args.String("text")
			if err != nil {
				return nil, err
			}
			return map[string]any{"text": s}, nil
		},
	}
	if err := reg.Register(cmd); err != nil {
		t.Fatalf("注册 echo 失败：%v", err)
	}
	if err := reg.Register(cmd); err == nil {
		t.Fatal("重复注册应失败")
	}
	cmds := reg.Commands()
	if len(cmds) != 1 || cmds[0].Name != "echo" || cmds[0].Handler != nil {
		t.Fatalf("Commands 结果异常：%+v", cmds)
	}
	if cmds[0].InputSchema == nil {
		t.Fatal("Commands 应保留 InputSchema")
	}

	res := reg.Invoke(context.Background(), "test", "echo", Args{"text": "你好"})
	if !res.OK || res.StateVersion != 0 || res.Error != nil {
		t.Fatalf("echo 调用异常：%+v", res)
	}
	data, ok := res.Data.(map[string]any)
	if !ok || data["text"] != "你好" {
		t.Fatalf("echo 返回值异常：%#v", res.Data)
	}
	if len(res.Events) != 1 || res.Events[0].Source != "test" || res.Events[0].Target != "" {
		t.Fatalf("echo 事件异常：%+v", res.Events)
	}

	bad := reg.Invoke(context.Background(), "test", "echo", Args{})
	if bad.OK || bad.Error == nil || bad.Error.Code != "INVALID_PARAMS" {
		t.Fatalf("缺少参数应返回 INVALID_PARAMS：%+v", bad)
	}
	if bad.StateVersion != 0 {
		t.Fatalf("失败调用不应改变状态版本：%d", bad.StateVersion)
	}
	failed := reg.Trace().LastError()
	if failed == nil || failed.OK || failed.Command != "echo" || failed.Error == nil || failed.Error.Code != "INVALID_PARAMS" {
		t.Fatalf("失败 trace 记录异常：%+v", failed)
	}

	unknown := reg.Invoke(context.Background(), "agent", "missing", nil)
	if unknown.OK || unknown.Error == nil || unknown.Error.Code != "UNKNOWN_COMMAND" {
		t.Fatalf("未知命令应返回 UNKNOWN_COMMAND：%+v", unknown)
	}
	if reg.Version() != 0 {
		t.Fatalf("未知命令不应改变版本：%d", reg.Version())
	}
	if _, ok := reg.Lookup("missing"); ok {
		t.Fatal("Lookup 不应找到未知命令")
	}
}

func TestRegistryMutatingVersionAndPanic(t *testing.T) {
	reg := newRegistry(func() time.Time { return time.Unix(1700000000, 0) }, 3)
	var calls int32
	_ = reg.Register(Command{
		Name:     "bump",
		Mutating: true,
		Handler: func(_ context.Context, args Args) (any, error) {
			if args.Bool("fail", false) {
				return nil, Errorf("BAD_INPUT", "按参数要求失败")
			}
			if args.Bool("panic", false) {
				panic("boom")
			}
			atomic.AddInt32(&calls, 1)
			return map[string]any{"calls": calls}, nil
		},
	})

	first := reg.Invoke(context.Background(), "test", "bump", nil)
	if !first.OK || first.StateVersion != 1 {
		t.Fatalf("第一次变更调用异常：%+v", first)
	}
	failed := reg.Invoke(context.Background(), "test", "bump", Args{"fail": "true"})
	if failed.OK || failed.Error == nil || failed.Error.Code != "BAD_INPUT" || failed.StateVersion != 1 {
		t.Fatalf("业务失败结果异常：%+v", failed)
	}
	panicked := reg.Invoke(context.Background(), "test", "bump", Args{"panic": true})
	if panicked.OK || panicked.Error == nil || panicked.Error.Code != "INTERNAL_ERROR" || panicked.StateVersion != 1 {
		t.Fatalf("panic 应转为 INTERNAL_ERROR 且不改版本：%+v", panicked)
	}
	if strings.Contains(MarshalJSONString(panicked.Error), "INVALID") {
		t.Fatal("panic 错误编码异常")
	}
	second := reg.Invoke(context.Background(), "test", "bump", Args{})
	if !second.OK || second.StateVersion != 2 {
		t.Fatalf("第二次成功调用应升到版本 2：%+v", second)
	}

	// trace 容量为 3：共 5 次调用，保留最近 3 条（panic、第二次 bump、unknown），序号继续递增到 5。
	reg.Invoke(context.Background(), "test", "nope", nil)
	all := reg.Trace().All()
	if len(all) != 3 {
		t.Fatalf("trace 容量应为 3，实际 %d", len(all))
	}
	if all[0].Seq != 3 || all[2].Seq != 5 {
		t.Fatalf("trace 序号应单调递增且保留最新 3 条：%+v", all)
	}
	if all[0].Time != time.Unix(1700000000, 0).Format(time.RFC3339Nano) {
		t.Fatalf("trace 时间应来自注入时钟，实际 %q", all[0].Time)
	}
	after := reg.Trace().List(4, 0)
	if len(after) != 1 || after[0].Seq != 5 {
		t.Fatalf("Trace.List(afterSeq) 过滤异常：%+v", after)
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("成功处理器应只执行 2 次，实际 %d", calls)
	}
}

func TestRegistrySerializesConcurrentMutatingCalls(t *testing.T) {
	reg := NewRegistry()
	var active int32
	var maxActive int32
	_ = reg.Register(Command{
		Name:     "slow",
		Mutating: true,
		Handler: func(_ context.Context, _ Args) (any, error) {
			cur := atomic.AddInt32(&active, 1)
			for {
				prev := atomic.LoadInt32(&maxActive)
				if cur <= prev || atomic.CompareAndSwapInt32(&maxActive, prev, cur) {
					break
				}
			}
			time.Sleep(2 * time.Millisecond)
			atomic.AddInt32(&active, -1)
			return nil, nil
		},
	})
	var wg sync.WaitGroup
	const n = 6
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res := reg.Invoke(context.Background(), "test", "slow", nil)
			if !res.OK {
				t.Errorf("slow 调用失败：%+v", res)
			}
		}()
	}
	wg.Wait()
	if reg.Version() != n {
		t.Fatalf("并发 %d 次变更后版本应为 %d，实际 %d", n, n, reg.Version())
	}
	if atomic.LoadInt32(&maxActive) != 1 {
		t.Fatalf("命令应串行执行，最大并发 %d", maxActive)
	}
}

func TestEndpointFileLifecycle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "automation.json")
	ep := Endpoint{Addr: "127.0.0.1:12345", Token: "secret-token", PID: 111, Version: "test", StartedAt: "2027-01-01T00:00:00+08:00"}
	if err := WriteEndpoint(path, ep); err != nil {
		t.Fatalf("写入端点文件失败：%v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("读取端点文件信息失败：%v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("端点文件权限过宽：%o", info.Mode().Perm())
	}
	got, err := ReadEndpoint(path)
	if err != nil {
		t.Fatalf("读取端点文件失败：%v", err)
	}
	if got != ep {
		t.Fatalf("端点内容不一致：got %+v want %+v", got, ep)
	}
	if err := RemoveEndpoint(path, 222); err != nil {
		t.Fatalf("PID 不匹配时 RemoveEndpoint 不应报错：%v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("PID 不匹配时不应删除端点文件：%v", err)
	}
	if err := RemoveEndpoint(path, 111); err != nil {
		t.Fatalf("PID 匹配时应删除端点文件：%v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("端点文件应已删除，stat err=%v", err)
	}
	if _, err := ReadEndpoint(path); err == nil {
		t.Fatal("缺失端点文件应返回错误")
	}
	badPath := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(badPath, []byte(`{"addr":""}`), 0o600)
	if _, err := ReadEndpoint(badPath); err == nil {
		t.Fatal("缺少 addr/token 的端点文件应报错")
	}
}

func testServer(t *testing.T, opts ServeOptions) *Server {
	t.Helper()
	if opts.Registry == nil {
		opts.Registry = NewRegistry()
	}
	if opts.Addr == "" {
		opts.Addr = "127.0.0.1:0"
	}
	srv, err := Serve(opts)
	if err != nil {
		t.Fatalf("启动测试服务失败：%v", err)
	}
	t.Cleanup(func() { _ = srv.Close() })
	return srv
}

func TestServerAuthAndJSONRPC(t *testing.T) {
	reg := NewRegistry()
	var state string
	_ = reg.Register(Command{
		Name:        "set_state",
		Description: "设置状态",
		Mutating:    true,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"value": map[string]any{"type": "string"}}},
		Handler: func(_ context.Context, args Args) (any, error) {
			v, err := args.String("value")
			if err != nil {
				return nil, err
			}
			if v == "bad" {
				return nil, Errorf("BAD_VALUE", "不接受 bad")
			}
			state = v
			return map[string]any{"state": state}, nil
		},
	})
	var uiCalls int32
	srv := testServer(t, ServeOptions{
		Registry: reg,
		Token:    "fixed-token",
		Version:  "test-version",
		Invoke: func(fn func()) {
			atomic.AddInt32(&uiCalls, 1)
			fn()
		},
	})
	base := "http://" + srv.Addr()

	do := func(method, path, token, body string) (*http.Response, []byte) {
		t.Helper()
		req, err := http.NewRequest(method, base+path, strings.NewReader(body))
		if err != nil {
			t.Fatalf("构造请求失败：%v", err)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("请求失败：%v", err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp, data
	}

	if resp, _ := do(http.MethodGet, "/health", "", ""); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("无令牌访问 health 应 401，实际 %d", resp.StatusCode)
	}
	if resp, _ := do(http.MethodGet, "/health", "wrong", ""); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("错误令牌访问 health 应 401，实际 %d", resp.StatusCode)
	}
	resp, body := do(http.MethodGet, "/health", "fixed-token", "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("health 检查失败：%d %s", resp.StatusCode, body)
	}
	if resp, _ := do(http.MethodGet, "/rpc", "fixed-token", ""); resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET /rpc 应 405，实际 %d", resp.StatusCode)
	}
	if resp, _ := do(http.MethodPost, "/rpc", "", `{}`); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("无令牌调用 /rpc 应 401，实际 %d", resp.StatusCode)
	}

	// 合法调用
	resp, body = do(http.MethodPost, "/rpc", "fixed-token", `{"jsonrpc":"2.0","id":"a1","method":"set_state","params":{"value":"ready"}}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("RPC 调用状态码异常：%d %s", resp.StatusCode, body)
	}
	var env struct {
		ID     string `json:"id"`
		Result Result `json:"result"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("解析 RPC 响应失败：%v body=%s", err, body)
	}
	if env.ID != "a1" || !env.Result.OK || env.Result.StateVersion != 1 {
		t.Fatalf("RPC 成功响应异常：%s", body)
	}
	if state != "ready" {
		t.Fatalf("处理函数应修改状态，实际 %q", state)
	}
	if atomic.LoadInt32(&uiCalls) != 1 {
		t.Fatalf("Invoke 包装应被调用 1 次，实际 %d", uiCalls)
	}

	// 业务失败：返回 result.ok=false 且版本不变
	resp, body = do(http.MethodPost, "/rpc", "fixed-token", `{"jsonrpc":"2.0","id":2,"method":"set_state","params":{"value":"bad"}}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("业务失败仍应是 HTTP 200：%d", resp.StatusCode)
	}
	var failEnv struct {
		Result Result `json:"result"`
	}
	if err := json.Unmarshal(body, &failEnv); err != nil {
		t.Fatalf("解析业务失败响应失败：%v", err)
	}
	if failEnv.Result.OK || failEnv.Result.Error == nil || failEnv.Result.Error.Code != "BAD_VALUE" || failEnv.Result.StateVersion != 1 {
		t.Fatalf("业务失败响应异常：%s", body)
	}

	// 协议错误
	_, body = do(http.MethodPost, "/rpc", "fixed-token", `{bad`)
	if !strings.Contains(string(body), `"code":-32700`) {
		t.Fatalf("非法 JSON 应返回 -32700：%s", body)
	}
	_, body = do(http.MethodPost, "/rpc", "fixed-token", `{"jsonrpc":"2.0","id":3,"method":"set_state","params":[]}`)
	if !strings.Contains(string(body), `"code":-32602`) {
		t.Fatalf("数组 params 应返回 -32602：%s", body)
	}
	_, body = do(http.MethodPost, "/rpc", "fixed-token", `{"jsonrpc":"1.0","id":4,"method":"set_state"}`)
	if !strings.Contains(string(body), `"code":-32600`) {
		t.Fatalf("错误 jsonrpc 版本应返回 -32600：%s", body)
	}
	// 未知命令通过 Registry 结果返回
	_, body = do(http.MethodPost, "/rpc", "fixed-token", `{"jsonrpc":"2.0","id":5,"method":"nope"}`)
	if !strings.Contains(string(body), `"code":"UNKNOWN_COMMAND"`) {
		t.Fatalf("未知命令应返回 UNKNOWN_COMMAND：%s", body)
	}

	// capabilities
	_, body = do(http.MethodPost, "/rpc", "fixed-token", `{"jsonrpc":"2.0","id":6,"method":"rpc.capabilities"}`)
	if !strings.Contains(string(body), `"set_state"`) || !strings.Contains(string(body), `"test-version"`) {
		t.Fatalf("capabilities 响应异常：%s", body)
	}
	_ = do
}

func TestServerRejectsNonLoopback(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:0", ":0", "192.168.1.10:0", "example.com:0"} {
		if _, err := Serve(ServeOptions{Registry: NewRegistry(), Addr: addr}); err == nil {
			t.Fatalf("非 loopback 地址 %q 应被拒绝", addr)
		}
	}
	if _, err := Serve(ServeOptions{Addr: "127.0.0.1:0"}); err == nil {
		t.Fatal("缺少 Registry 应启动失败")
	}
}

func TestServerGeneratesTokenAndClientErrors(t *testing.T) {
	reg := NewRegistry()
	_ = reg.Register(Command{Name: "ping", Handler: func(context.Context, Args) (any, error) {
		return map[string]any{"pong": true}, nil
	}})
	srv := testServer(t, ServeOptions{Registry: reg})
	ep := srv.Endpoint()
	if len(ep.Token) != 64 {
		t.Fatalf("自动令牌应为 64 位十六进制，实际长度 %d", len(ep.Token))
	}
	client := NewClient(ep)
	if err := client.Health(context.Background()); err != nil {
		t.Fatalf("健康检查失败：%v", err)
	}
	res, err := client.Invoke(context.Background(), "ping", nil)
	if err != nil || !res.OK {
		t.Fatalf("ping 调用失败：res=%+v err=%v", res, err)
	}
	cmds, err := client.ListCommands(context.Background())
	if err != nil || len(cmds) != 1 || cmds[0].Name != "ping" {
		t.Fatalf("ListCommands 异常：cmds=%+v err=%v", cmds, err)
	}
	// 错误令牌 -> UNAUTHORIZED Result（不视为传输错误）
	bad := NewClient(Endpoint{Addr: ep.Addr, Token: "wrong"})
	res, err = bad.Invoke(context.Background(), "ping", nil)
	if err != nil {
		t.Fatalf("错误令牌不应是传输错误：%v", err)
	}
	if res.OK || res.Error == nil || res.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("错误令牌应返回 UNAUTHORIZED：%+v", res)
	}
	if err := bad.Health(context.Background()); err == nil {
		t.Fatal("错误令牌健康检查应失败")
	}
	// 无服务端口 -> CONNECT_FAILED
	dead := NewClient(Endpoint{Addr: "127.0.0.1:1", Token: "x"})
	dead.HTTP = &http.Client{Timeout: 2 * time.Second}
	if _, err := dead.Invoke(context.Background(), "ping", nil); err == nil {
		t.Fatal("无服务端口应返回连接错误")
	}
	// 非 JSON 响应
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("启动假服务失败：%v", err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		buf := make([]byte, 4096)
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, _ = conn.Read(buf)
		_, _ = conn.Write([]byte("HTTP/1.1 504 Gateway Timeout\r\nContent-Length: 2\r\n\r\nno"))
	}()
	garbage := NewClient(Endpoint{Addr: ln.Addr().String(), Token: "x"})
	garbage.HTTP = &http.Client{Timeout: 2 * time.Second}
	if _, err := garbage.Invoke(context.Background(), "ping", nil); err == nil {
		t.Fatal("非 JSON 响应应返回解码错误")
	}
}

func TestMCPBridgeProtocolAndTools(t *testing.T) {
	reg := NewRegistry()
	_ = reg.Register(Command{
		Name:        "ui_echo",
		Description: "回显文本",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"value": map[string]any{"type": "string"}},
			"required":   []string{"value"},
		},
		Handler: func(_ context.Context, args Args) (any, error) {
			v, err := args.String("value")
			if err != nil {
				return nil, err
			}
			return map[string]any{"value": v}, nil
		},
	})
	_ = reg.Register(Command{Name: "ui_shot", Handler: func(context.Context, Args) (any, error) {
		return map[string]any{"mimeType": "image/png", "base64": "iVBORw0KGgo=", "width": 2, "height": 3, "size": 8}, nil
	}})
	_ = reg.Register(Command{Name: "ui_fail", Handler: func(context.Context, Args) (any, error) {
		return nil, Errorf("VALIDATION_FAILED", "值无效")
	}})
	srv := testServer(t, ServeOptions{Registry: reg, Token: "mcp-token"})
	client := NewClient(srv.Endpoint())

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ui_echo","arguments":{"value":"hi"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"ui_fail","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"ui_shot","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"nope","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":8,"method":"resources/list"}`,
		`{bad`,
	}, "\n") + "\n"
	var out, errOut bytes.Buffer
	if err := RunMCP(context.Background(), client, strings.NewReader(input), &out, &errOut); err != nil {
		t.Fatalf("RunMCP 失败：%v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 9 {
		t.Fatalf("应输出 9 条响应（通知不响应），实际 %d：\n%s", len(lines), out.String())
	}
	responses := make([]map[string]any, len(lines))
	for i, line := range lines {
		if err := json.Unmarshal([]byte(line), &responses[i]); err != nil {
			t.Fatalf("第 %d 行不是合法 JSON：%v %s", i, err, line)
		}
	}
	if responses[0]["id"].(float64) != 1 {
		t.Fatalf("initialize 响应的 id 异常：%v", responses[0])
	}
	initRes := responses[0]["result"].(map[string]any)
	if initRes["protocolVersion"] != "2025-03-26" {
		t.Fatalf("initialize 应回显协议版本：%v", initRes)
	}
	if _, ok := initRes["capabilities"].(map[string]any)["tools"]; !ok {
		t.Fatalf("initialize 应声明 tools 能力：%v", initRes)
	}

	toolsRes := responses[1]["result"].(map[string]any)["tools"].([]any)
	if len(toolsRes) != 3 {
		t.Fatalf("tools/list 应返回 3 个工具，实际 %d", len(toolsRes))
	}
	echoTool := toolsRes[0].(map[string]any)
	if echoTool["name"] != "ui_echo" || echoTool["description"] != "回显文本" || echoTool["inputSchema"].(map[string]any)["type"] != "object" {
		t.Fatalf("tools/list 工具描述异常：%v", echoTool)
	}

	callRes := responses[2]["result"].(map[string]any)
	if callRes["isError"] != nil {
		t.Fatalf("成功调用不应标记 isError：%v", callRes)
	}
	content := callRes["content"].([]any)[0].(map[string]any)
	if content["type"] != "text" || !strings.Contains(content["text"].(string), `"value":"hi"`) || !strings.Contains(content["text"].(string), `"ok":true`) {
		t.Fatalf("成功调用内容异常：%v", content)
	}

	failRes := responses[3]["result"].(map[string]any)
	if failRes["isError"] != true {
		t.Fatalf("业务失败应标记 isError：%v", failRes)
	}
	failText := failRes["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(failText, "VALIDATION_FAILED") {
		t.Fatalf("业务失败文本缺少错误码：%s", failText)
	}

	shotRes := responses[4]["result"].(map[string]any)
	shotContent := shotRes["content"].([]any)
	if len(shotContent) != 2 {
		t.Fatalf("截图结果应包含 image+text 两段内容：%v", shotContent)
	}
	img := shotContent[0].(map[string]any)
	if img["type"] != "image" || img["mimeType"] != "image/png" || img["data"] != "iVBORw0KGgo=" {
		t.Fatalf("截图 image 内容异常：%v", img)
	}
	metaText := shotContent[1].(map[string]any)["text"].(string)
	if strings.Contains(metaText, "iVBORw0KGgo=") || !strings.Contains(metaText, `"width":2`) {
		t.Fatalf("截图文本不应重复 base64，且应带尺寸：%s", metaText)
	}

	unknown := responses[5]["error"].(map[string]any)
	if unknown["code"].(float64) != -32602 {
		t.Fatalf("未知工具应返回 -32602：%v", unknown)
	}
	if _, ok := responses[6]["result"]; !ok {
		t.Fatalf("ping 应返回空 result：%v", responses[6])
	}
	unknownMethod := responses[7]["error"].(map[string]any)
	if unknownMethod["code"].(float64) != -32601 {
		t.Fatalf("未知方法应返回 -32601：%v", unknownMethod)
	}
	parseErr := responses[8]["error"].(map[string]any)
	if parseErr["code"].(float64) != -32700 {
		t.Fatalf("非法 JSON 应返回 -32700：%v", parseErr)
	}
	if errOut.Len() != 0 {
		t.Fatalf("stdio 桥不应向 errOut 写入内容：%q", errOut.String())
	}
}

func TestMCPBridgeTransportError(t *testing.T) {
	client := NewClient(Endpoint{Addr: "127.0.0.1:1", Token: "x"})
	client.HTTP = &http.Client{Timeout: 2 * time.Second}
	input := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"ui_echo","arguments":{}}}` + "\n"
	var out bytes.Buffer
	if err := RunMCP(context.Background(), client, strings.NewReader(input), &out, &bytes.Buffer{}); err != nil {
		t.Fatalf("RunMCP 失败：%v", err)
	}
	var resp struct {
		Result mcpToolResult `json:"result"`
	}
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("解析输出失败：%v %s", err, out.String())
	}
	if !resp.Result.IsError || !strings.Contains(resp.Result.Content[0].Text, "CONNECT_FAILED") {
		t.Fatalf("传输失败应转为 isError 结果：%+v", resp.Result)
	}
}

func TestExportBundleContents(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "traces")
	events := []Event{
		{Seq: 1, Time: "2027-01-01T10:00:00+08:00", Source: "agent", Command: "ui_snapshot", OK: true, StateVersion: 0},
		{Seq: 2, Time: "2027-01-01T10:00:02+08:00", Source: "agent", Command: "ui_click", Target: "nav.settings", OK: false, StateVersion: 1, Error: &Error{Code: "NOT_FOUND", Message: "目标不存在"}},
	}
	path, err := ExportBundle(dir, map[string]any{"app": "fyne-ui-kit-showcase"}, map[string]any{"stateVersion": 1, "page": "kanban"}, events, []byte{0x89, 'P', 'N', 'G'})
	if err != nil {
		t.Fatalf("ExportBundle 失败：%v", err)
	}
	if filepath.Dir(path) != dir || !strings.HasSuffix(path, ".zip") {
		t.Fatalf("导出路径异常：%s", path)
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("打开 zip 失败：%v", err)
	}
	defer zr.Close()
	files := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("打开条目 %s 失败：%v", f.Name, err)
		}
		data, _ := io.ReadAll(rc)
		_ = rc.Close()
		files[f.Name] = data
	}
	for _, name := range []string{"meta.json", "state.json", "trace.jsonl", "screenshot.png"} {
		if _, ok := files[name]; !ok {
			t.Fatalf("zip 缺少条目 %s，实际：%v", name, files)
		}
	}
	var meta map[string]any
	if err := json.Unmarshal(files["meta.json"], &meta); err != nil {
		t.Fatalf("meta.json 解析失败：%v", err)
	}
	if meta["schemaVersion"].(float64) != SchemaVersion || meta["eventCount"].(float64) != 2 || meta["app"] != "fyne-ui-kit-showcase" {
		t.Fatalf("meta.json 内容异常：%v", meta)
	}
	var state map[string]any
	if err := json.Unmarshal(files["state.json"], &state); err != nil || state["page"] != "kanban" {
		t.Fatalf("state.json 内容异常：%v err=%v", state, err)
	}
	lines := strings.Split(strings.TrimSpace(string(files["trace.jsonl"])), "\n")
	if len(lines) != 2 {
		t.Fatalf("trace.jsonl 应有 2 行，实际 %d：%s", len(lines), files["trace.jsonl"])
	}
	var ev Event
	if err := json.Unmarshal([]byte(lines[1]), &ev); err != nil || ev.Seq != 2 || ev.Error == nil || ev.Error.Code != "NOT_FOUND" {
		t.Fatalf("trace 第二行内容异常：%+v err=%v", ev, err)
	}
	if !bytes.Equal(files["screenshot.png"], []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatalf("screenshot.png 内容异常：%v", files["screenshot.png"])
	}

	// 无截图时不应出现 screenshot.png
	path2, err := ExportBundle(dir, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("无截图导出失败：%v", err)
	}
	zr2, err := zip.OpenReader(path2)
	if err != nil {
		t.Fatalf("打开第二个 zip 失败：%v", err)
	}
	defer zr2.Close()
	for _, f := range zr2.File {
		if f.Name == "screenshot.png" {
			t.Fatal("无截图时不应写入 screenshot.png")
		}
		if f.Name == "state.json" {
			t.Fatal("state 为 nil 时不应写入 state.json")
		}
	}
}

func TestAsErrorAndDecodeData(t *testing.T) {
	if AsError(nil) != nil {
		t.Fatal("AsError(nil) 应为 nil")
	}
	ae := AsError(errors.New("plain"))
	if ae == nil || ae.Code != "INTERNAL_ERROR" || ae.Message != "plain" {
		t.Fatalf("普通错误应转为 INTERNAL_ERROR：%+v", ae)
	}
	custom := Errorf("X", "details")
	if got := AsError(fmtWrap{custom}); got.Code != "X" || got.Message != "details" {
		t.Fatalf("包装后的业务错误应保持错误码：%+v", got)
	}
	var decoded struct {
		Value string `json:"value"`
	}
	if err := DecodeData(map[string]any{"value": "ok"}, &decoded); err != nil || decoded.Value != "ok" {
		t.Fatalf("DecodeData 失败：%+v err=%v", decoded, err)
	}
	if err := DecodeData(map[string]any{"value": 1}, &decoded); err == nil {
		t.Fatal("类型不匹配时 DecodeData 应返回错误")
	}
}

type fmtWrap struct{ err error }

func (w fmtWrap) Error() string { return "wrap: " + w.err.Error() }
func (w fmtWrap) Unwrap() error { return w.err }
