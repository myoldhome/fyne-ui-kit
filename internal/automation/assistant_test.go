package automation

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
)

type asstScriptProvider struct {
	mu        sync.Mutex
	requests  []ChatRequest
	responses []ChatResponse
	errs      []error
	calls     int
}

func (p *asstScriptProvider) Chat(_ context.Context, req ChatRequest) (ChatResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	copied := ChatRequest{Tools: append([]ToolDefinition(nil), req.Tools...), Messages: cloneMessages(req.Messages)}
	p.requests = append(p.requests, copied)
	idx := p.calls
	p.calls++
	if idx < len(p.errs) && p.errs[idx] != nil {
		return ChatResponse{}, p.errs[idx]
	}
	if idx >= len(p.responses) {
		return ChatResponse{Message: ChatMessage{Role: "assistant", Content: "（无预设响应）"}}, nil
	}
	return p.responses[idx], nil
}

func (p *asstScriptProvider) lastRequest(t *testing.T) ChatRequest {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.requests) == 0 {
		t.Fatal("Provider 尚未收到请求")
	}
	return p.requests[len(p.requests)-1]
}

func asstFinal(text string) ChatResponse {
	return ChatResponse{Message: ChatMessage{Role: "assistant", Content: text}, FinishReason: "stop"}
}

func asstToolCalls(calls ...ToolCall) ChatResponse {
	return ChatResponse{Message: ChatMessage{Role: "assistant", ToolCalls: calls}, FinishReason: "tool_calls"}
}

func asstCall(id, name, args string) ToolCall {
	return ToolCall{ID: id, Type: "function", Function: ToolFunctionCall{Name: name, Arguments: args}}
}

func asstErrorCode(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("期望返回错误，实际为 nil")
	}
	ae := AsError(err)
	if ae == nil {
		t.Fatalf("错误无法规范化：%v", err)
	}
	return ae.Code
}

func TestAssistantToolLoopAndConfirmation(t *testing.T) {
	reg := NewRegistry()
	changed := 0
	var invoked []string
	mustRegister := func(cmd Command) {
		if err := reg.Register(cmd); err != nil {
			t.Fatalf("注册命令失败：%v", err)
		}
	}
	mustRegister(Command{Name: "read", Description: "读取数据", Handler: func(context.Context, Args) (any, error) {
		return map[string]any{"value": 1}, nil
	}})
	mustRegister(Command{
		Name: "change", Description: "修改数据", Mutating: true,
		InputSchema: objectSchema(map[string]any{"amount": map[string]any{"type": "integer"}}, "amount"),
		Handler: func(context.Context, Args) (any, error) {
			changed++
			return map[string]any{"counter": changed}, nil
		},
	})
	mustRegister(Command{Name: "fail", Description: "总是失败", Handler: func(context.Context, Args) (any, error) {
		return nil, Errorf("BAD_STATE", "操作失败")
	}})

	provider := &asstScriptProvider{responses: []ChatResponse{
		asstToolCalls(asstCall("call_1", "read", "{}"), asstCall("call_2", "change", `{"amount":2}`)),
		asstToolCalls(asstCall("call_3", "fail", `{}`)),
		asstFinal("已完成更新"),
	}}
	var confirms []ConfirmRequest
	var events []AssistantEvent
	assistant, err := NewAssistant(AssistantConfig{
		Provider: provider,
		Registry: reg,
		Confirm: func(_ context.Context, req ConfirmRequest) (bool, error) {
			confirms = append(confirms, req)
			return true, nil
		},
		Invoke: func(ctx context.Context, source, command string, args Args) Result {
			invoked = append(invoked, source+":"+command)
			return reg.Invoke(ctx, source, command, args)
		},
		OnEvent: func(ev AssistantEvent) {
			events = append(events, ev)
		},
	})
	if err != nil {
		t.Fatalf("NewAssistant 失败：%v", err)
	}

	tools := assistant.Tools()
	if len(tools) != 3 {
		t.Fatalf("工具数量应为 3，实际 %d", len(tools))
	}
	for _, tool := range tools {
		if tool.Type != "function" || tool.Function.Name == "" || tool.Function.Parameters == nil {
			t.Fatalf("工具定义不完整：%+v", tool)
		}
		if tool.Function.Name == "change" && !strings.Contains(tool.Function.Description, "需用户确认") {
			t.Fatalf("修改命令描述应说明需要确认：%q", tool.Function.Description)
		}
	}

	reply, err := assistant.Run(context.Background(), "帮我读取并更新")
	if err != nil {
		t.Fatalf("Run 失败：%v", err)
	}
	if !reply.Completed || reply.Text != "已完成更新" || reply.Rounds != 3 {
		t.Fatalf("回复摘要异常：%+v", reply)
	}
	if len(reply.Steps) != 3 {
		t.Fatalf("步骤数应为 3，实际 %d", len(reply.Steps))
	}
	if !reply.Steps[0].OK || reply.Steps[0].Mutating || reply.Steps[0].Approved != nil {
		t.Fatalf("只读步骤异常：%+v", reply.Steps[0])
	}
	if !reply.Steps[1].OK || !reply.Steps[1].Mutating || reply.Steps[1].Approved == nil || !*reply.Steps[1].Approved {
		t.Fatalf("修改步骤应经确认并成功：%+v", reply.Steps[1])
	}
	if reply.Steps[2].OK || reply.Steps[2].Error == nil || reply.Steps[2].Error.Code != "BAD_STATE" {
		t.Fatalf("失败步骤异常：%+v", reply.Steps[2])
	}
	if changed != 1 {
		t.Fatalf("修改命令应只执行一次，实际 %d", changed)
	}
	if len(confirms) != 1 {
		t.Fatalf("修改命令应只确认一次，实际 %d", len(confirms))
	}
	if confirms[0].Command != "change" || confirms[0].CallID != "call_2" || confirms[0].Step != 2 || !confirms[0].Mutating {
		t.Fatalf("确认请求异常：%+v", confirms[0])
	}
	if amount, _ := confirms[0].Args["amount"].(float64); amount != 2 {
		t.Fatalf("确认参数应保留 amount=2：%#v", confirms[0].Args)
	}
	if len(invoked) != 3 || invoked[0] != "assistant:read" || invoked[1] != "assistant:change" || invoked[2] != "assistant:fail" {
		t.Fatalf("命令应通过注入的 Invoke 以 assistant 来源执行：%v", invoked)
	}
	if reg.Version() != 1 {
		t.Fatalf("仅成功的修改命令应递增状态版本，实际 %d", reg.Version())
	}
	eventsList := reg.Trace().All()
	if len(eventsList) != 3 {
		t.Fatalf("trace 应记录 3 次助手命令，实际 %d", len(eventsList))
	}
	for _, ev := range eventsList {
		if ev.Source != "assistant" {
			t.Fatalf("trace 来源应为 assistant：%+v", ev)
		}
	}

	// 事件序列：3 次 request、3 次 tool_call/tool_result、1 次 confirm_requested。
	counts := map[string]int{}
	for _, ev := range events {
		counts[ev.Type]++
	}
	if counts["request"] != 3 || counts["confirm_requested"] != 1 || counts["tool_call"] != 3 || counts["tool_result"] != 3 {
		t.Fatalf("助手事件计数异常：%v", counts)
	}

	// 检查第 2 次请求中已经包含匹配的 tool 消息。
	provider.mu.Lock()
	second := cloneMessages(provider.requests[1].Messages)
	third := cloneMessages(provider.requests[2].Messages)
	provider.mu.Unlock()
	if len(second) < 4 {
		t.Fatalf("第二次请求消息过少：%d", len(second))
	}
	var toolMessages []ChatMessage
	for _, msg := range second {
		if msg.Role == "tool" {
			toolMessages = append(toolMessages, msg)
		}
	}
	if len(toolMessages) != 2 || toolMessages[0].ToolCallID != "call_1" || toolMessages[1].ToolCallID != "call_2" {
		t.Fatalf("tool 消息未按调用 ID 对应：%+v", toolMessages)
	}
	if !strings.Contains(toolMessages[0].Content, `"ok":true`) || !strings.Contains(toolMessages[1].Content, `"counter":1`) {
		t.Fatalf("tool 结果内容异常：%s / %s", toolMessages[0].Content, toolMessages[1].Content)
	}
	var failMsg ChatMessage
	for _, msg := range third {
		if msg.Role == "tool" && msg.ToolCallID == "call_3" {
			failMsg = msg
		}
	}
	if !strings.Contains(failMsg.Content, "BAD_STATE") || !strings.Contains(failMsg.Content, `"ok":false`) {
		t.Fatalf("失败工具结果应携带错误码：%s", failMsg.Content)
	}
	if len(assistant.History()) != 8 {
		// system + user + assistant(toolcalls) + tool ×2 + assistant(toolcalls) + tool + assistant(final)
		t.Fatalf("历史消息数应为 8，实际 %d", len(assistant.History()))
	}
	assistant.Reset()
	if hist := assistant.History(); len(hist) != 1 || hist[0].Role != "system" {
		t.Fatalf("Reset 后只应保留 system 消息：%+v", hist)
	}
}

func TestAssistantConfirmationOutcomes(t *testing.T) {
	newReg := func() (*Registry, *int) {
		reg := NewRegistry()
		count := 0
		if err := reg.Register(Command{
			Name: "change", Mutating: true,
			Handler: func(context.Context, Args) (any, error) { count++; return "ok", nil },
		}); err != nil {
			t.Fatal(err)
		}
		return reg, &count
	}

	t.Run("nil confirm requires confirmation and does not mutate", func(t *testing.T) {
		reg, count := newReg()
		provider := &asstScriptProvider{responses: []ChatResponse{
			asstToolCalls(asstCall("c1", "change", `{}`)),
			asstFinal("需要确认，已停止"),
		}}
		assistant, err := NewAssistant(AssistantConfig{Provider: provider, Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		reply, err := assistant.Run(context.Background(), "修改")
		if err != nil {
			t.Fatalf("模型可继续回复时 Run 不应失败：%v", err)
		}
		if !reply.Completed || reply.Text != "需要确认，已停止" || len(reply.Steps) != 1 {
			t.Fatalf("回复异常：%+v", reply)
		}
		st := reply.Steps[0]
		if st.OK || st.Error == nil || st.Error.Code != "ASSISTANT_CONFIRM_REQUIRED" || st.Approved == nil || *st.Approved {
			t.Fatalf("未配置确认回调应返回 ASSISTANT_CONFIRM_REQUIRED：%+v", st)
		}
		if *count != 0 || reg.Version() != 0 {
			t.Fatalf("未确认不应执行或递增版本：count=%d v=%d", *count, reg.Version())
		}
		if len(reg.Trace().All()) != 0 {
			t.Fatalf("未执行命令不应写入 trace：%+v", reg.Trace().All())
		}
	})

	t.Run("user rejection", func(t *testing.T) {
		reg, count := newReg()
		provider := &asstScriptProvider{responses: []ChatResponse{
			asstToolCalls(asstCall("c1", "change", `{}`)),
			asstFinal("好的，不执行"),
		}}
		assistant, err := NewAssistant(AssistantConfig{
			Provider: provider, Registry: reg,
			Confirm: func(context.Context, ConfirmRequest) (bool, error) { return false, nil },
		})
		if err != nil {
			t.Fatal(err)
		}
		reply, err := assistant.Run(context.Background(), "修改")
		if err != nil {
			t.Fatal(err)
		}
		st := reply.Steps[0]
		if st.OK || st.Error == nil || st.Error.Code != "USER_REJECTED" || st.Approved == nil || *st.Approved {
			t.Fatalf("拒绝结果异常：%+v", st)
		}
		if *count != 0 {
			t.Fatalf("拒绝后不应执行命令：%d", *count)
		}
	})

	t.Run("confirm callback error", func(t *testing.T) {
		reg, count := newReg()
		provider := &asstScriptProvider{responses: []ChatResponse{
			asstToolCalls(asstCall("c1", "change", `{}`)),
			asstFinal("确认失败"),
		}}
		assistant, err := NewAssistant(AssistantConfig{
			Provider: provider, Registry: reg,
			Confirm: func(context.Context, ConfirmRequest) (bool, error) {
				return false, Errorf("UI_LOST", "确认框不可用")
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		reply, err := assistant.Run(context.Background(), "修改")
		if err != nil {
			t.Fatal(err)
		}
		st := reply.Steps[0]
		if st.OK || st.Error == nil || st.Error.Code != "ASSISTANT_CONFIRM_FAILED" || !strings.Contains(st.Error.Message, "UI_LOST") {
			t.Fatalf("确认回调失败结果异常：%+v", st)
		}
		if *count != 0 {
			t.Fatalf("确认回调失败不应执行命令：%d", *count)
		}
	})
}

func TestAssistantSessionCommandsGuard(t *testing.T) {
	reg := NewRegistry()
	if err := RegisterSessionCommands(reg); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register(Command{Name: "peek", Handler: func(context.Context, Args) (any, error) {
		return "peeked", nil
	}}); err != nil {
		t.Fatal(err)
	}

	t.Run("blocked by default and omitted from tools", func(t *testing.T) {
		provider := &asstScriptProvider{responses: []ChatResponse{
			asstToolCalls(asstCall("c1", "record_start", `{}`)),
			asstFinal("不能开始录制"),
		}}
		assistant, err := NewAssistant(AssistantConfig{Provider: provider, Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		for _, tool := range assistant.Tools() {
			if isSessionCommand(tool.Function.Name) {
				t.Fatalf("默认工具列表不应包含会话命令：%s", tool.Function.Name)
			}
		}
		reply, err := assistant.Run(context.Background(), "开始录制")
		if err != nil {
			t.Fatal(err)
		}
		st := reply.Steps[0]
		if st.OK || st.Error == nil || st.Error.Code != "ASSISTANT_COMMAND_BLOCKED" {
			t.Fatalf("会话命令应被拦截：%+v", st)
		}
		if st.Mutating {
			t.Fatalf("record_start 不应被标记为需要确认的修改命令：%+v", st)
		}
		if st := reg.RecordingStatus(); st.Active {
			t.Fatalf("被拦截时不应开始录制：%+v", st)
		}
	})

	t.Run("explicit opt-in allows session commands", func(t *testing.T) {
		provider := &asstScriptProvider{responses: []ChatResponse{
			asstToolCalls(asstCall("c1", "record_start", `{}`)),
			asstFinal("已开始录制"),
		}}
		assistant, err := NewAssistant(AssistantConfig{
			Provider: provider, Registry: reg, AllowSessionCommands: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, tool := range assistant.Tools() {
			if tool.Function.Name == "record_start" {
				found = true
			}
		}
		if !found {
			t.Fatal("显式允许时应暴露 record_start 工具")
		}
		reply, err := assistant.Run(context.Background(), "开始录制")
		if err != nil {
			t.Fatal(err)
		}
		if !reply.Steps[0].OK {
			t.Fatalf("允许后 record_start 应成功：%+v", reply.Steps[0])
		}
		if st := reg.RecordingStatus(); !st.Active {
			t.Fatalf("允许后应处于录制中：%+v", st)
		}
		if err := reg.CancelRecording(); err != nil {
			t.Fatalf("清理录制失败：%v", err)
		}
	})
}

func TestAssistantLimitsAndFailures(t *testing.T) {
	t.Run("max steps", func(t *testing.T) {
		reg := NewRegistry()
		if err := reg.Register(Command{Name: "read", Handler: func(context.Context, Args) (any, error) { return 1, nil }}); err != nil {
			t.Fatal(err)
		}
		provider := &asstScriptProvider{}
		// 每次 Provider 调用都返回工具调用，触发 MaxSteps 保护。
		provider.responses = []ChatResponse{
			asstToolCalls(asstCall("c1", "read", `{}`)),
			asstToolCalls(asstCall("c2", "read", `{}`)),
			asstToolCalls(asstCall("c3", "read", `{}`)),
		}
		assistant, err := NewAssistant(AssistantConfig{Provider: provider, Registry: reg, MaxSteps: 2})
		if err != nil {
			t.Fatal(err)
		}
		reply, err := assistant.Run(context.Background(), "循环")
		if code := asstErrorCode(t, err); code != "ASSISTANT_MAX_STEPS" {
			t.Fatalf("错误码应为 ASSISTANT_MAX_STEPS，实际 %s", code)
		}
		if reply.Completed || reply.Stopped != "max_steps" || reply.Rounds != 2 || len(reply.Steps) != 2 {
			t.Fatalf("达到最大轮数后回复摘要异常：%+v", reply)
		}
		if provider.calls != 2 {
			t.Fatalf("Provider 调用次数应为 2，实际 %d", provider.calls)
		}
		hist := assistant.History()
		if len(hist) != 6 || hist[5].Role != "tool" || hist[5].ToolCallID != "c2" {
			t.Fatalf("最大轮数后历史应包含已完成的工具结果：%+v", hist)
		}
	})

	t.Run("provider error stops loop", func(t *testing.T) {
		reg := NewRegistry()
		provider := &asstScriptProvider{errs: []error{Errorf("ASSISTANT_HTTP_ERROR", "服务不可用")}}
		assistant, err := NewAssistant(AssistantConfig{Provider: provider, Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		reply, err := assistant.Run(context.Background(), "你好")
		if code := asstErrorCode(t, err); code != "ASSISTANT_HTTP_ERROR" {
			t.Fatalf("应透传 Provider 错误码，实际 %s", code)
		}
		if reply.Stopped != "provider_error" || reply.Completed {
			t.Fatalf("Provider 失败回复摘要异常：%+v", reply)
		}
		if provider.calls != 1 {
			t.Fatalf("Provider 失败后不应重试：%d", provider.calls)
		}
	})

	t.Run("provider error after partial tool steps keeps prior steps", func(t *testing.T) {
		reg := NewRegistry()
		if err := reg.Register(Command{Name: "read", Handler: func(context.Context, Args) (any, error) { return "x", nil }}); err != nil {
			t.Fatal(err)
		}
		provider := &asstScriptProvider{
			responses: []ChatResponse{asstToolCalls(asstCall("c1", "read", `{}`))},
			errs:      []error{nil, Errorf("ASSISTANT_MAX_STEPS", "second fail")},
		}
		assistant, err := NewAssistant(AssistantConfig{Provider: provider, Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		reply, err := assistant.Run(context.Background(), "先读取")
		if code := asstErrorCode(t, err); code != "ASSISTANT_MAX_STEPS" {
			t.Fatalf("应返回第二次 Provider 错误，实际 %s", code)
		}
		if len(reply.Steps) != 1 || reply.Steps[0].Command != "read" || !reply.Steps[0].OK {
			t.Fatalf("已完成步骤应保留：%+v", reply.Steps)
		}
	})

	t.Run("invalid and unknown tool calls return tool errors", func(t *testing.T) {
		reg := NewRegistry()
		provider := &asstScriptProvider{responses: []ChatResponse{
			asstToolCalls(
				asstCall("c1", "read", `not-json`),
				asstCall("c2", "missing", `{}`),
				asstCall("c3", "read", `{"a":`),
				asstCall("c4", "", `{}`),
			),
			asstFinal("已处理错误"),
		}}
		assistant, err := NewAssistant(AssistantConfig{Provider: provider, Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		reply, err := assistant.Run(context.Background(), "调用")
		if err != nil {
			t.Fatalf("工具错误应回传给模型继续对话：%v", err)
		}
		if len(reply.Steps) != 4 {
			t.Fatalf("步骤数应为 4，实际 %d", len(reply.Steps))
		}
		codes := []string{"INVALID_PARAMS", "UNKNOWN_COMMAND", "INVALID_PARAMS", "UNKNOWN_COMMAND"}
		for i, want := range codes {
			st := reply.Steps[i]
			if st.OK || st.Error == nil || st.Error.Code != want {
				t.Fatalf("步骤 %d 错误码应为 %s：%+v", i+1, want, st)
			}
		}
	})

	t.Run("empty input and config validation", func(t *testing.T) {
		if _, err := NewAssistant(AssistantConfig{Registry: NewRegistry()}); asstErrorCode(t, err) != "ASSISTANT_CONFIG" {
			t.Fatalf("缺少 Provider 应返回 ASSISTANT_CONFIG：%v", err)
		}
		provider := &asstScriptProvider{}
		if _, err := NewAssistant(AssistantConfig{Provider: provider}); asstErrorCode(t, err) != "ASSISTANT_CONFIG" {
			t.Fatalf("缺少 Registry 应返回 ASSISTANT_CONFIG：%v", err)
		}
		assistant, err := NewAssistant(AssistantConfig{Provider: provider, Registry: NewRegistry()})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := assistant.Run(context.Background(), "   "); asstErrorCode(t, err) != "INVALID_PARAMS" {
			t.Fatalf("空输入应返回 INVALID_PARAMS：%v", err)
		}
		if provider.calls != 0 {
			t.Fatalf("空输入不应调用 Provider：%d", provider.calls)
		}
		if assistant.cfg.MaxSteps != DefaultAssistantMaxSteps || assistant.cfg.MaxToolResultBytes != defaultMaxToolResultBytes {
			t.Fatalf("默认配置未生效：steps=%d bytes=%d", assistant.cfg.MaxSteps, assistant.cfg.MaxToolResultBytes)
		}
		if !strings.Contains(assistant.History()[0].Content, "fyne-ui-kit") {
			t.Fatalf("默认 system 提示异常：%q", assistant.History()[0].Content)
		}
	})

	t.Run("canceled context before and during run", func(t *testing.T) {
		reg := NewRegistry()
		provider := &asstScriptProvider{}
		assistant, err := NewAssistant(AssistantConfig{Provider: provider, Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		reply, err := assistant.Run(ctx, "取消")
		if code := asstErrorCode(t, err); code != "ASSISTANT_CANCELED" {
			t.Fatalf("已取消上下文应返回 ASSISTANT_CANCELED：%v", err)
		}
		if reply.Stopped != "canceled" || provider.calls != 0 {
			t.Fatalf("取消后不应调用 Provider：%+v calls=%d", reply, provider.calls)
		}
	})
}

func TestAssistantToolResultSanitization(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(Command{Name: "huge", Handler: func(context.Context, Args) (any, error) {
		list := make([]int, 0, 205)
		for i := 0; i < 205; i++ {
			list = append(list, i)
		}
		return map[string]any{
			"base64": strings.Repeat("A", 5000),
			"small":  "ok",
			"list":   list,
		}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	provider := &asstScriptProvider{responses: []ChatResponse{
		asstToolCalls(asstCall("c1", "huge", `{}`)),
		asstFinal("完成"),
	}}
	assistant, err := NewAssistant(AssistantConfig{Provider: provider, Registry: reg})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := assistant.Run(context.Background(), "读取大结果"); err != nil {
		t.Fatal(err)
	}
	req := provider.lastRequest(t)
	var toolContent string
	for _, msg := range req.Messages {
		if msg.Role == "tool" && msg.ToolCallID == "c1" {
			toolContent = msg.Content
		}
	}
	if toolContent == "" {
		t.Fatal("未找到 tool 消息")
	}
	var payload struct {
		OK   bool           `json:"ok"`
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(toolContent), &payload); err != nil {
		t.Fatalf("tool 结果应是合法 JSON：%v\n%s", err, toolContent)
	}
	if !payload.OK {
		t.Fatalf("tool 结果应成功：%s", toolContent)
	}
	b64, _ := payload.Data["base64"].(string)
	if !strings.Contains(b64, "已省略超长字符串") || len(b64) > 200 {
		t.Fatalf("超长字符串应被截断：len=%d %q", len(b64), b64)
	}
	if payload.Data["small"] != "ok" {
		t.Fatalf("普通字段应保留：%#v", payload.Data["small"])
	}
	list, _ := payload.Data["list"].([]any)
	if len(list) != 201 {
		t.Fatalf("超长数组应保留 200 项加省略标记，实际 %d", len(list))
	}
	if marker, _ := list[200].(string); !strings.Contains(marker, "其余 5 项已省略") {
		t.Fatalf("数组省略标记异常：%#v", list[200])
	}

	// 整体超过 MaxToolResultBytes 时替换为占位说明，同时保留 ok 与错误字段结构。
	t.Run("overall size limit", func(t *testing.T) {
		reg := NewRegistry()
		if err := reg.Register(Command{Name: "wide", Handler: func(context.Context, Args) (any, error) {
			m := map[string]any{}
			for i := 0; i < 80; i++ {
				m[string(rune('a'+i%26))+strings.Repeat("x", i%7)] = strings.Repeat("v", 300)
			}
			return m, nil
		}}); err != nil {
			t.Fatal(err)
		}
		provider := &asstScriptProvider{responses: []ChatResponse{
			asstToolCalls(asstCall("c1", "wide", `{}`)),
			asstFinal("完成"),
		}}
		assistant, err := NewAssistant(AssistantConfig{Provider: provider, Registry: reg, MaxToolResultBytes: 512})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := assistant.Run(context.Background(), "读取"); err != nil {
			t.Fatal(err)
		}
		req := provider.lastRequest(t)
		var toolContent string
		for _, msg := range req.Messages {
			if msg.Role == "tool" {
				toolContent = msg.Content
			}
		}
		if len(toolContent) > 512 || !strings.Contains(toolContent, "工具结果过大，已省略") {
			t.Fatalf("超限工具结果应替换为占位说明：len=%d %s", len(toolContent), toolContent)
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(toolContent), &payload); err != nil {
			t.Fatalf("截断后的结果仍应是合法 JSON：%v", err)
		}
		if payload["ok"] != true {
			t.Fatalf("截断后应保留 ok:true：%#v", payload)
		}
	})
}
