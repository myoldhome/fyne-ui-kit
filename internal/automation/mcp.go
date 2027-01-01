package automation

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// RunMCP 在 stdio 上运行 MCP（Model Context Protocol）桥接：
// 每行一条 JSON-RPC 消息，stdout 只输出协议响应，日志请写入 errOut。
func RunMCP(ctx context.Context, client *Client, in io.Reader, out, errOut io.Writer) error {
	b := &mcpBridge{
		client:  client,
		in:      in,
		out:     bufio.NewWriter(out),
		errOut:  errOut,
		name:    "fyne-ui-kit-showcase",
		version: "1.0",
	}
	return b.run(ctx)
}

type mcpBridge struct {
	client  *Client
	in      io.Reader
	out     *bufio.Writer
	errOut  io.Writer
	name    string
	version string
}

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type mcpContent struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

type mcpToolResult struct {
	Content []mcpContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

func (b *mcpBridge) run(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	scanner := bufio.NewScanner(b.in)
	scanner.Buffer(make([]byte, 64*1024), 32*1024*1024)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var req mcpRequest
		if err := json.Unmarshal(line, &req); err != nil {
			b.writeError(nil, -32700, "JSON 解析失败："+err.Error())
			continue
		}
		if req.JSONRPC != "2.0" || strings.TrimSpace(req.Method) == "" {
			if !isNotification(req.ID) {
				b.writeError(req.ID, -32600, "无效的 JSON-RPC 请求")
			}
			continue
		}
		if isNotification(req.ID) {
			_ = b.handleNotification(req.Method)
			continue
		}
		result, rpcErr := b.handleRequest(ctx, req)
		if rpcErr != nil {
			b.writeError(req.ID, rpcErr.Code, rpcErr.Message)
			continue
		}
		b.writeResult(req.ID, result)
	}
	if err := scanner.Err(); err != nil {
		return Errorf("MCP_READ_FAILED", "读取 MCP 输入失败：%v", err)
	}
	return nil
}

func isNotification(id json.RawMessage) bool {
	trimmed := bytes.TrimSpace(id)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

func (b *mcpBridge) handleNotification(method string) error {
	// MCP 的 notifications/initialized、notifications/cancelled 等无需响应。
	_ = method
	return nil
}

func (b *mcpBridge) handleRequest(ctx context.Context, req mcpRequest) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		return b.handleInitialize(req.Params), nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return b.handleToolsList(ctx)
	case "tools/call":
		return b.handleToolsCall(ctx, req.Params)
	default:
		return nil, &rpcError{Code: -32601, Message: "未实现的方法：" + req.Method}
	}
}

func (b *mcpBridge) handleInitialize(raw json.RawMessage) any {
	version := "2024-11-05"
	if len(bytes.TrimSpace(raw)) > 0 {
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if err := json.Unmarshal(raw, &p); err == nil && strings.TrimSpace(p.ProtocolVersion) != "" {
			version = p.ProtocolVersion
		}
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities": map[string]any{
			"tools": map[string]any{"listChanged": false},
		},
		"serverInfo": map[string]any{
			"name":    b.name,
			"version": b.version,
		},
		"instructions": "通过 tools/list 查看 Showcase 的语义命令，使用 ui_snapshot 获取可寻址节点，再用 ui_click / ui_set_text / ui_select 操作界面；调试时用 trace_export 导出取证包。",
	}
}

func (b *mcpBridge) handleToolsList(ctx context.Context) (any, *rpcError) {
	cmds, err := b.client.ListCommands(ctx)
	if err != nil {
		return nil, &rpcError{Code: -32000, Message: "读取命令列表失败：" + err.Error()}
	}
	tools := make([]mcpTool, 0, len(cmds))
	for _, cmd := range cmds {
		schema := cmd.InputSchema
		if schema == nil {
			schema = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		tools = append(tools, mcpTool{
			Name:        cmd.Name,
			Description: cmd.Description,
			InputSchema: schema,
		})
	}
	return map[string]any{"tools": tools}, nil
}

func (b *mcpBridge) handleToolsCall(ctx context.Context, raw json.RawMessage) (any, *rpcError) {
	var p struct {
		Name      string `json:"name"`
		Arguments Args   `json:"arguments"`
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, &rpcError{Code: -32602, Message: "tools/call 缺少参数"}
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, &rpcError{Code: -32602, Message: "tools/call 参数无效：" + err.Error()}
	}
	if strings.TrimSpace(p.Name) == "" {
		return nil, &rpcError{Code: -32602, Message: "tools/call 缺少工具名称"}
	}
	res, err := b.client.Invoke(ctx, p.Name, p.Arguments)
	if err != nil {
		return mcpToolResult{
			IsError: true,
			Content: []mcpContent{{Type: "text", Text: errorJSON(err)}},
		}, nil
	}
	if !res.OK && res.Error != nil && res.Error.Code == "UNKNOWN_COMMAND" {
		return nil, &rpcError{Code: -32602, Message: "未知工具：" + p.Name}
	}
	return toMCPResult(res), nil
}

func toMCPResult(res Result) mcpToolResult {
	if res.OK {
		if shot, ok := screenshotFromData(res.Data); ok {
			meta := map[string]any{
				"ok":           true,
				"stateVersion": res.StateVersion,
				"width":        shot.Width,
				"height":       shot.Height,
				"size":         shot.Size,
				"mimeType":     shot.MimeType,
				"events":       res.Events,
			}
			metaBytes, _ := json.Marshal(meta)
			return mcpToolResult{
				Content: []mcpContent{
					{Type: "image", Data: shot.Base64, MimeType: shot.MimeType},
					{Type: "text", Text: string(metaBytes)},
				},
			}
		}
		text, _ := json.Marshal(res)
		return mcpToolResult{Content: []mcpContent{{Type: "text", Text: string(text)}}}
	}
	text, _ := json.Marshal(res)
	return mcpToolResult{IsError: true, Content: []mcpContent{{Type: "text", Text: string(text)}}}
}

type screenshotPayload struct {
	MimeType string `json:"mimeType"`
	Base64   string `json:"base64"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Size     int    `json:"size"`
}

func screenshotFromData(data any) (screenshotPayload, bool) {
	if data == nil {
		return screenshotPayload{}, false
	}
	b, err := json.Marshal(data)
	if err != nil {
		return screenshotPayload{}, false
	}
	var shot screenshotPayload
	if err := json.Unmarshal(b, &shot); err != nil {
		return screenshotPayload{}, false
	}
	if shot.Base64 == "" || !strings.HasPrefix(shot.MimeType, "image/") {
		return screenshotPayload{}, false
	}
	return shot, true
}

func errorJSON(err error) string {
	ae := AsError(err)
	b, _ := json.Marshal(map[string]any{"ok": false, "error": ae})
	return string(b)
}

func (b *mcpBridge) writeResult(id json.RawMessage, result any) {
	b.writeResponse(rpcResponse{
		JSONRPC: "2.0",
		ID:      normalizeID(id),
		Result:  result,
	})
}

func (b *mcpBridge) writeError(id json.RawMessage, code int, message string) {
	b.writeResponse(rpcResponse{
		JSONRPC: "2.0",
		ID:      normalizeID(id),
		Error:   &rpcError{Code: code, Message: message},
	})
}

func (b *mcpBridge) writeResponse(resp rpcResponse) {
	data, err := json.Marshal(resp)
	if err != nil {
		// 理论上不会发生；按协议写出最小错误响应。
		data = []byte(`{"jsonrpc":"2.0","id":null,"error":{"code":-32603,"message":"响应编码失败"}}`)
	}
	_, _ = fmt.Fprintln(b.out, string(data))
	_ = b.out.Flush()
}
