package automation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// DefaultAssistantMaxSteps 是内置助手单轮最多调用模型的轮数（含工具调用轮）。
const DefaultAssistantMaxSteps = 8

const defaultMaxToolResultBytes = 16384

// ToolDefinition 是 OpenAI-compatible 工具定义。
type ToolDefinition struct {
	Type     string             `json:"type"`
	Function ToolFunctionSchema `json:"function"`
}

// ToolFunctionSchema 描述一个可调用函数工具的 JSON Schema。
type ToolFunctionSchema struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

// ToolCall 是模型返回的一次函数调用。
type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function ToolFunctionCall `json:"function"`
}

// ToolFunctionCall 是函数调用的名称与原始参数 JSON 文本。
type ToolFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ChatMessage 是对话消息；role 可为 system/user/assistant/tool。
type ChatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	Name       string     `json:"name,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// ChatRequest 是发送给 Provider 的一次对话请求。
type ChatRequest struct {
	Messages []ChatMessage
	Tools    []ToolDefinition
}

// ChatResponse 是 Provider 返回的助手消息。
type ChatResponse struct {
	Message      ChatMessage
	FinishReason string
}

// ChatProvider 抽象 OpenAI-compatible 或其他模型服务。
type ChatProvider interface {
	Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
}

// ConfirmRequest 描述一次需要人工确认的修改操作。
type ConfirmRequest struct {
	Step        int    `json:"step"`
	CallID      string `json:"callId,omitempty"`
	Command     string `json:"command"`
	Description string `json:"description,omitempty"`
	Args        Args   `json:"args,omitempty"`
	Mutating    bool   `json:"mutating"`
}

// ConfirmFunc 请求用户确认修改操作；返回 false 表示拒绝。
type ConfirmFunc func(ctx context.Context, req ConfirmRequest) (bool, error)

// AssistantEvent 是内置助手执行过程事件，用于界面展示进度。
type AssistantEvent struct {
	Type         string `json:"type"` // request / tool_call / tool_result / confirm_requested
	Round        int    `json:"round,omitempty"`
	Step         int    `json:"step,omitempty"`
	CallID       string `json:"callId,omitempty"`
	Command      string `json:"command,omitempty"`
	Mutating     bool   `json:"mutating,omitempty"`
	Args         Args   `json:"args,omitempty"`
	OK           bool   `json:"ok,omitempty"`
	StateVersion uint64 `json:"stateVersion,omitempty"`
	Error        *Error `json:"error,omitempty"`
}

// AssistantInvoker 允许宿主把命令执行调度到 UI 线程；nil 时直接调用 Registry.Invoke。
type AssistantInvoker func(ctx context.Context, source, command string, args Args) Result

// AssistantConfig 配置内置 AI 助手。
type AssistantConfig struct {
	Provider             ChatProvider
	Registry             *Registry
	SystemPrompt         string
	MaxSteps             int // 默认 8
	MaxToolResultBytes   int // 默认 16384
	Confirm              ConfirmFunc
	Invoke               AssistantInvoker
	AllowSessionCommands bool // 默认禁止助手调用 record_/replay_ 会话控制命令
	OnEvent              func(AssistantEvent)
}

// AssistantStep 记录一次工具调用的参数、确认与结果。
type AssistantStep struct {
	Index        int    `json:"index"`
	Round        int    `json:"round"`
	ToolCallID   string `json:"toolCallId,omitempty"`
	Command      string `json:"command"`
	Description  string `json:"description,omitempty"`
	Args         Args   `json:"args,omitempty"`
	Mutating     bool   `json:"mutating"`
	Approved     *bool  `json:"approved,omitempty"`
	OK           bool   `json:"ok"`
	StateVersion uint64 `json:"stateVersion,omitempty"`
	Error        *Error `json:"error,omitempty"`
}

// AssistantReply 是一轮 Run 的结果摘要。
type AssistantReply struct {
	Text      string          `json:"text"`
	Rounds    int             `json:"rounds"`
	Completed bool            `json:"completed"`
	Stopped   string          `json:"stopped,omitempty"`
	Steps     []AssistantStep `json:"steps,omitempty"`
}

// Assistant 是使用语义命令工具循环的内置助手；内部保存多轮对话历史。
type Assistant struct {
	cfg AssistantConfig

	mu      sync.Mutex
	history []ChatMessage
	runMu   sync.Mutex
}

const defaultAssistantSystemPrompt = "你是 fyne-ui-kit Showcase 桌面应用的内置助手。你可以调用提供的语义工具查看界面状态、切换页面、编辑表单和操作任务；不要猜测界面状态，操作前优先用 ui_snapshot 或 ui_get_state 观察。会修改界面状态的工具执行前需要用户确认，用户拒绝时不要重试该操作并说明结果。回复使用简体中文，简洁说明执行了哪些操作及结果。"

// NewAssistant 创建助手实例并校验 Provider 与 Registry。
func NewAssistant(cfg AssistantConfig) (*Assistant, error) {
	if cfg.Provider == nil {
		return nil, Errorf("ASSISTANT_CONFIG", "缺少模型 Provider")
	}
	if cfg.Registry == nil {
		return nil, Errorf("ASSISTANT_CONFIG", "缺少命令 Registry")
	}
	if cfg.MaxSteps <= 0 {
		cfg.MaxSteps = DefaultAssistantMaxSteps
	}
	if cfg.MaxToolResultBytes <= 0 {
		cfg.MaxToolResultBytes = defaultMaxToolResultBytes
	}
	if strings.TrimSpace(cfg.SystemPrompt) == "" {
		cfg.SystemPrompt = defaultAssistantSystemPrompt
	}
	a := &Assistant{cfg: cfg}
	a.history = []ChatMessage{{Role: "system", Content: cfg.SystemPrompt}}
	return a, nil
}

// Reset 清空对话历史，仅保留 system 提示。
func (a *Assistant) Reset() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.history = []ChatMessage{{Role: "system", Content: a.cfg.SystemPrompt}}
}

// History 返回当前对话历史副本。
func (a *Assistant) History() []ChatMessage {
	a.mu.Lock()
	defer a.mu.Unlock()
	return cloneMessages(a.history)
}

// Tools 返回暴露给模型的工具列表；默认过滤会话控制命令与其它未允许命令。
func (a *Assistant) Tools() []ToolDefinition {
	if a == nil || a.cfg.Registry == nil {
		return nil
	}
	cmds := a.cfg.Registry.Commands()
	out := make([]ToolDefinition, 0, len(cmds))
	for _, cmd := range cmds {
		if !a.cfg.AllowSessionCommands && isSessionCommand(cmd.Name) {
			continue
		}
		desc := cmd.Description
		if cmd.Mutating {
			if desc != "" {
				desc += " "
			}
			desc += "（会修改界面状态，执行前需用户确认）"
		}
		schema := cloneMap(cmd.InputSchema)
		if schema == nil {
			schema = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		out = append(out, ToolDefinition{
			Type: "function",
			Function: ToolFunctionSchema{
				Name:        cmd.Name,
				Description: desc,
				Parameters:  schema,
			},
		})
	}
	return out
}

// Run 追加用户消息并执行工具循环，直到模型返回最终文本或达到最大轮数。
func (a *Assistant) Run(ctx context.Context, userInput string) (AssistantReply, error) {
	userInput = strings.TrimSpace(userInput)
	if userInput == "" {
		return AssistantReply{}, Errorf("INVALID_PARAMS", "用户消息不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	a.runMu.Lock()
	defer a.runMu.Unlock()

	a.mu.Lock()
	a.history = append(a.history, ChatMessage{Role: "user", Content: userInput})
	a.mu.Unlock()

	reply := AssistantReply{}
	tools := a.Tools()
	reg := a.cfg.Registry
	invoke := a.cfg.Invoke
	if invoke == nil {
		invoke = func(ctx context.Context, source, command string, args Args) Result {
			return reg.Invoke(ctx, source, command, args)
		}
	}
	emit := func(ev AssistantEvent) {
		if a.cfg.OnEvent != nil {
			a.cfg.OnEvent(ev)
		}
	}

	for round := 1; round <= a.cfg.MaxSteps; round++ {
		if err := ctx.Err(); err != nil {
			reply.Stopped = "canceled"
			return reply, Errorf("ASSISTANT_CANCELED", "助手已取消：%v", err)
		}
		emit(AssistantEvent{Type: "request", Round: round})
		req := ChatRequest{Messages: a.History(), Tools: tools}
		resp, err := a.cfg.Provider.Chat(ctx, req)
		if err != nil {
			if ctx.Err() != nil {
				reply.Stopped = "canceled"
				return reply, Errorf("ASSISTANT_CANCELED", "助手已取消：%v", ctx.Err())
			}
			reply.Stopped = "provider_error"
			return reply, err
		}
		msg := normalizeAssistantMessage(resp.Message)
		if msg.Role == "" {
			msg.Role = "assistant"
		}
		for i := range msg.ToolCalls {
			tc := &msg.ToolCalls[i]
			if tc.Type == "" {
				tc.Type = "function"
			}
			if tc.ID == "" {
				tc.ID = fmt.Sprintf("call_%d_%d", round, i+1)
			}
		}
		a.mu.Lock()
		a.history = append(a.history, msg)
		a.mu.Unlock()
		reply.Rounds = round

		if len(msg.ToolCalls) == 0 {
			reply.Text = msg.Content
			reply.Completed = true
			return reply, nil
		}

		for _, tc := range msg.ToolCalls {
			stepIdx := len(reply.Steps) + 1
			step := AssistantStep{
				Index:      stepIdx,
				Round:      round,
				ToolCallID: tc.ID,
				Command:    tc.Function.Name,
			}
			var toolErr *Error
			var data any
			var stateVersion uint64
			var approvedPtr *bool

			if err := ctx.Err(); err != nil {
				toolErr = &Error{Code: "ASSISTANT_CANCELED", Message: "助手已取消：" + err.Error()}
			} else {
				args, parseErr := parseToolArguments(tc.Function.Arguments)
				if parseErr != nil {
					toolErr = parseErr
				} else {
					step.Args = CloneArgs(args)
					cmd, ok := reg.Lookup(step.Command)
					if !ok {
						toolErr = &Error{Code: "UNKNOWN_COMMAND", Message: fmt.Sprintf("未知工具 %q", step.Command)}
					} else {
						step.Description = cmd.Description
						step.Mutating = cmd.Mutating
						if !a.cfg.AllowSessionCommands && isSessionCommand(cmd.Name) {
							toolErr = &Error{Code: "ASSISTANT_COMMAND_BLOCKED", Message: fmt.Sprintf("内置助手默认不允许调用会话命令 %q", cmd.Name)}
						} else {
							if cmd.Mutating {
								approved, confirmErr := a.confirmMutation(ctx, ConfirmRequest{
									Step:        stepIdx,
									CallID:      tc.ID,
									Command:     cmd.Name,
									Description: cmd.Description,
									Args:        CloneArgs(args),
									Mutating:    true,
								})
								approvedPtr = &approved
								if confirmErr != nil {
									if ctx.Err() != nil {
										toolErr = &Error{Code: "ASSISTANT_CANCELED", Message: "助手已取消：" + ctx.Err().Error()}
									} else {
										toolErr = AsError(confirmErr)
									}
								} else if !approved {
									toolErr = &Error{Code: "USER_REJECTED", Message: fmt.Sprintf("用户拒绝执行修改操作 %q", cmd.Name)}
								}
							}
							if toolErr == nil {
								emit(AssistantEvent{Type: "tool_call", Round: round, Step: stepIdx, CallID: tc.ID, Command: cmd.Name, Mutating: cmd.Mutating, Args: CloneArgs(args)})
								res := invoke(ctx, "assistant", cmd.Name, CloneArgs(args))
								stateVersion = res.StateVersion
								if res.OK {
									data = res.Data
								} else if res.Error != nil {
									toolErr = res.Error
								} else {
									toolErr = &Error{Code: "INTERNAL_ERROR", Message: "命令执行失败且未返回错误信息"}
								}
							}
						}
					}
				}
			}

			step.Approved = approvedPtr
			step.OK = toolErr == nil
			step.StateVersion = stateVersion
			step.Error = toolErr
			reply.Steps = append(reply.Steps, step)

			payload := assistantToolPayload{OK: toolErr == nil, StateVersion: stateVersion}
			if toolErr != nil {
				payload.Error = toolErr
			} else {
				payload.Data = sanitizeToolData(data, 2048)
			}
			content := encodeAssistantToolResult(payload, a.cfg.MaxToolResultBytes)
			a.mu.Lock()
			a.history = append(a.history, ChatMessage{Role: "tool", ToolCallID: tc.ID, Content: content})
			a.mu.Unlock()

			emit(AssistantEvent{
				Type:         "tool_result",
				Round:        round,
				Step:         stepIdx,
				CallID:       tc.ID,
				Command:      step.Command,
				Mutating:     step.Mutating,
				OK:           step.OK,
				StateVersion: stateVersion,
				Error:        toolErr,
			})
		}
		if err := ctx.Err(); err != nil {
			reply.Stopped = "canceled"
			return reply, Errorf("ASSISTANT_CANCELED", "助手已取消：%v", err)
		}
	}

	reply.Stopped = "max_steps"
	return reply, Errorf("ASSISTANT_MAX_STEPS", "助手在 %d 轮内未给出最终回复", a.cfg.MaxSteps)
}

func (a *Assistant) confirmMutation(ctx context.Context, req ConfirmRequest) (bool, error) {
	if a.cfg.Confirm == nil {
		return false, Errorf("ASSISTANT_CONFIRM_REQUIRED", "命令 %q 会修改界面状态，需要人工确认但未配置确认回调", req.Command)
	}
	if a.cfg.OnEvent != nil {
		a.cfg.OnEvent(AssistantEvent{Type: "confirm_requested", Step: req.Step, CallID: req.CallID, Command: req.Command, Mutating: true, Args: CloneArgs(req.Args)})
	}
	approved, err := a.cfg.Confirm(ctx, req)
	if err != nil {
		return false, Errorf("ASSISTANT_CONFIRM_FAILED", "确认 %q 失败：%v", req.Command, err)
	}
	return approved, nil
}

func normalizeAssistantMessage(msg ChatMessage) ChatMessage {
	msg.Role = strings.ToLower(strings.TrimSpace(msg.Role))
	if msg.Role == "" {
		msg.Role = "assistant"
	}
	if msg.ToolCalls != nil {
		calls := make([]ToolCall, len(msg.ToolCalls))
		for i, tc := range msg.ToolCalls {
			calls[i] = ToolCall{
				ID:   tc.ID,
				Type: tc.Type,
				Function: ToolFunctionCall{
					Name:      strings.TrimSpace(tc.Function.Name),
					Arguments: tc.Function.Arguments,
				},
			}
		}
		msg.ToolCalls = calls
	}
	return msg
}

func parseToolArguments(raw string) (Args, *Error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return Args{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil, &Error{Code: "INVALID_PARAMS", Message: fmt.Sprintf("工具参数不是合法 JSON 对象：%v", err)}
	}
	if m == nil {
		m = map[string]any{}
	}
	return Args(m), nil
}

type assistantToolPayload struct {
	OK           bool   `json:"ok"`
	StateVersion uint64 `json:"stateVersion,omitempty"`
	Data         any    `json:"data,omitempty"`
	Error        *Error `json:"error,omitempty"`
}

func encodeAssistantToolResult(payload assistantToolPayload, maxBytes int) string {
	raw, err := json.Marshal(payload)
	if err != nil {
		fallback, _ := json.Marshal(assistantToolPayload{
			OK:    false,
			Error: &Error{Code: "INTERNAL_ERROR", Message: "编码工具结果失败：" + err.Error()},
		})
		return string(fallback)
	}
	if maxBytes > 0 && len(raw) > maxBytes {
		origLen := len(raw)
		payload.Data = fmt.Sprintf("<工具结果过大，已省略（原始 %d 字节）>", origLen)
		raw, _ = json.Marshal(payload)
	}
	return string(raw)
}

// sanitizeToolData 把结果转成 JSON 友好结构，并截断超长字符串与超大数组，
// 避免截图 base64 等大字段撑爆模型上下文。
func sanitizeToolData(data any, maxString int) any {
	if data == nil {
		return nil
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return fmt.Sprintf("<无法序列化的结果：%v>", err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return string(raw)
	}
	return sanitizeValue(v, maxString, 0)
}

func sanitizeValue(v any, maxString, depth int) any {
	if depth > 16 {
		return "<嵌套过深，已省略>"
	}
	switch t := v.(type) {
	case string:
		if maxString > 0 && len(t) > maxString {
			return fmt.Sprintf("<已省略超长字符串：原长 %d 字符，前缀：%s>", len(t), t[:minInt(len(t), 80)])
		}
		return t
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = sanitizeValue(val, maxString, depth+1)
		}
		return out
	case []any:
		const maxItems = 200
		if len(t) > maxItems {
			out := make([]any, 0, maxItems+1)
			for _, item := range t[:maxItems] {
				out = append(out, sanitizeValue(item, maxString, depth+1))
			}
			return append(out, fmt.Sprintf("<其余 %d 项已省略>", len(t)-maxItems))
		}
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = sanitizeValue(item, maxString, depth+1)
		}
		return out
	default:
		return v
	}
}

func cloneMessages(in []ChatMessage) []ChatMessage {
	out := make([]ChatMessage, len(in))
	for i, msg := range in {
		out[i] = msg
		if msg.ToolCalls != nil {
			out[i].ToolCalls = append([]ToolCall(nil), msg.ToolCalls...)
		}
	}
	return out
}

func cloneMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
