package showcase

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fyneTheme "fyne.io/fyne/v2/theme"

	"github.com/myoldhome/fyne-ui-kit/internal/automation"
)

type uiTestProvider struct {
	mu        sync.Mutex
	requests  []automation.ChatRequest
	responses []automation.ChatResponse
	calls     int
}

func (p *uiTestProvider) Chat(_ context.Context, req automation.ChatRequest) (automation.ChatResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.requests = append(p.requests, req)
	idx := p.calls
	p.calls++
	if idx >= len(p.responses) {
		return automation.ChatResponse{Message: automation.ChatMessage{Role: "assistant", Content: "完成"}}, nil
	}
	return p.responses[idx], nil
}

func uiFinal(text string) automation.ChatResponse {
	return automation.ChatResponse{Message: automation.ChatMessage{Role: "assistant", Content: text}, FinishReason: "stop"}
}

func uiToolCall(id, name, args string) automation.ChatResponse {
	return automation.ChatResponse{
		Message: automation.ChatMessage{
			Role:      "assistant",
			ToolCalls: []automation.ToolCall{{ID: id, Type: "function", Function: automation.ToolFunctionCall{Name: name, Arguments: args}}},
		},
		FinishReason: "tool_calls",
	}
}

func newAssistantTestApp(t *testing.T, provider automation.ChatProvider) (*App, fyne.Window, *assistantDrawer) {
	t.Helper()
	app := New(fyneTheme.VariantLight)
	app.today = dateOnly(time.Date(2026, 12, 30, 0, 0, 0, 0, time.Local))
	app.assistantProvider = provider
	app.assistantModelLabel = "测试模型"
	w := test.NewWindow(app.Root())
	t.Cleanup(func() { w.Close() })
	w.Resize(fyne.NewSize(1280, 800))
	invokeOK(t, app.Automation(), "ui_open_page", automation.Args{"key": "settings"})
	snap := snapshotOf(t, app.Automation())
	if n, ok := findNode(snap.Nodes, "settings.assistant"); !ok || n.Role != "button" {
		t.Fatalf("设置页应包含 settings.assistant 按钮：%+v", snap.Nodes)
	}
	invokeOK(t, app.Automation(), "ui_click", automation.Args{"target": "settings.assistant"})
	if app.assistantDrawer == nil || app.host.DrawerCount() != 1 {
		t.Fatalf("AI 助手抽屉应已打开：drawer=%v count=%d", app.assistantDrawer, app.host.DrawerCount())
	}
	return app, w, app.assistantDrawer
}

func TestAssistantDrawerReadOnlyToolLoop(t *testing.T) {
	provider := &uiTestProvider{responses: []automation.ChatResponse{
		uiToolCall("c1", "ui_list_pages", `{}`),
		uiFinal("页面已列出"),
	}}
	app, _, d := newAssistantTestApp(t, provider)
	if !strings.Contains(d.model.Text, "测试模型") {
		t.Fatalf("模型状态文本异常：%q", d.model.Text)
	}
	if d.output.Text != assistantOutputPlaceholder {
		t.Fatalf("初始输出占位异常：%q", d.output.Text)
	}
	app.assistantConfirm = func(context.Context, automation.ConfirmRequest) (bool, error) {
		t.Error("只读命令不应请求确认")
		return false, nil
	}
	versionBefore := app.Automation().Version()
	d.appendOutputDirect("你：列出页面")
	d.runAssistantPrompt("列出页面")

	if d.assistant == nil {
		t.Fatal("运行后应创建助手实例")
	}
	joined := strings.Join(d.transcript, "\n")
	for _, want := range []string{"工具 #1", "ui_list_pages", "成功", "助手：页面已列出"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("助手对话输出缺少 %q：\n%s", want, joined)
		}
	}
	if !strings.Contains(d.output.Text, "助手：页面已列出") {
		t.Fatalf("输出标签未更新：%q", d.output.Text)
	}
	if app.Automation().Version() != versionBefore {
		t.Fatalf("只读工具不应改变状态版本：%d -> %d", versionBefore, app.Automation().Version())
	}
	if app.active != "settings" {
		t.Fatalf("只读工具不应改变当前页：%s", app.active)
	}
	if provider.calls != 2 {
		t.Fatalf("应调用 Provider 两次，实际 %d", provider.calls)
	}
	first := provider.requests[0]
	foundList, foundSession := false, false
	for _, tool := range first.Tools {
		if tool.Function.Name == "ui_list_pages" {
			foundList = true
		}
		if tool.Function.Name == "record_start" || tool.Function.Name == "replay_run" {
			foundSession = true
		}
	}
	if !foundList || foundSession {
		t.Fatalf("工具列表应包含 ui_list_pages 且默认过滤会话命令：list=%v session=%v", foundList, foundSession)
	}

	// 清空对话恢复初始状态。
	d.reset()
	if len(d.transcript) != 0 || d.output.Text != assistantOutputPlaceholder {
		t.Fatalf("清空对话后输出未重置：%q", d.output.Text)
	}
	if hist := d.assistant.History(); len(hist) != 1 || hist[0].Role != "system" {
		t.Fatalf("清空对话后助手历史未重置：%+v", hist)
	}

	// 空输入发送不触发 Provider。
	beforeCalls := provider.calls
	d.input.SetText("   ")
	d.send()
	if provider.calls != beforeCalls || len(d.transcript) != 0 || d.busy {
		t.Fatalf("空白输入不应发送：calls=%d transcript=%v busy=%v", provider.calls, d.transcript, d.busy)
	}
}

func TestAssistantDrawerMutatingConfirmation(t *testing.T) {
	t.Run("approved", func(t *testing.T) {
		provider := &uiTestProvider{responses: []automation.ChatResponse{
			uiToolCall("c1", "ui_open_page", `{"key":"tasks"}`),
			uiFinal("已切换到任务页"),
		}}
		app, _, d := newAssistantTestApp(t, provider)
		var confirms []automation.ConfirmRequest
		app.assistantConfirm = func(_ context.Context, req automation.ConfirmRequest) (bool, error) {
			confirms = append(confirms, req)
			return true, nil
		}
		versionBefore := app.Automation().Version()
		d.runAssistantPrompt("切到任务页")
		if app.active != "tasks" {
			t.Fatalf("确认后应切换到任务页：%s", app.active)
		}
		if len(confirms) != 1 || confirms[0].Command != "ui_open_page" || !confirms[0].Mutating {
			t.Fatalf("确认请求异常：%+v", confirms)
		}
		if key, _ := confirms[0].Args["key"].(string); key != "tasks" {
			t.Fatalf("确认参数异常：%+v", confirms[0].Args)
		}
		if app.Automation().Version() <= versionBefore {
			t.Fatalf("确认执行后状态版本应递增：%d -> %d", versionBefore, app.Automation().Version())
		}
		joined := strings.Join(d.transcript, "\n")
		if !strings.Contains(joined, "[确认]") || !strings.Contains(joined, "修改界面，已确认") || !strings.Contains(joined, "助手：已切换到任务页") {
			t.Fatalf("确认执行输出异常：\n%s", joined)
		}
		events := app.Automation().Trace().All()
		found := false
		for _, ev := range events {
			if ev.Command == "ui_open_page" && ev.Source == "assistant" && ev.OK {
				found = true
			}
		}
		if !found {
			t.Fatalf("trace 应记录助手来源的 ui_open_page：%+v", events)
		}
	})

	t.Run("rejected", func(t *testing.T) {
		provider := &uiTestProvider{responses: []automation.ChatResponse{
			uiToolCall("c1", "ui_set_theme", `{"mode":"dark"}`),
			uiFinal("已按拒绝停止"),
		}}
		app, _, d := newAssistantTestApp(t, provider)
		var confirms int
		app.assistantConfirm = func(_ context.Context, req automation.ConfirmRequest) (bool, error) {
			confirms++
			if req.Command != "ui_set_theme" {
				t.Fatalf("确认命令异常：%s", req.Command)
			}
			return false, nil
		}
		versionBefore := app.Automation().Version()
		d.runAssistantPrompt("切到深色主题")
		if confirms != 1 {
			t.Fatalf("应请求确认一次，实际 %d", confirms)
		}
		if app.themeMode != "light" || app.Automation().Version() != versionBefore {
			t.Fatalf("拒绝后不应修改主题或版本：theme=%s v=%d/%d", app.themeMode, app.Automation().Version(), versionBefore)
		}
		joined := strings.Join(d.transcript, "\n")
		if !strings.Contains(joined, "USER_REJECTED") || !strings.Contains(joined, "助手：已按拒绝停止") {
			t.Fatalf("拒绝后的输出异常：\n%s", joined)
		}
		for _, ev := range app.Automation().Trace().All() {
			if ev.Command == "ui_set_theme" {
				t.Fatalf("拒绝的操作不应进入 trace：%+v", ev)
			}
		}
	})
}

func TestAssistantDrawerUnconfiguredAndModalCancel(t *testing.T) {
	t.Run("unconfigured shows error", func(t *testing.T) {
		t.Setenv("FYNEUI_AI_BASE_URL", "")
		t.Setenv("FYNEUI_AI_API_KEY", "")
		t.Setenv("FYNEUI_AI_MODEL", "")
		t.Setenv("OPENAI_BASE_URL", "")
		t.Setenv("OPENAI_API_KEY", "")
		t.Setenv("OPENAI_MODEL", "")

		app := New(fyneTheme.VariantLight)
		w := test.NewWindow(app.Root())
		t.Cleanup(func() { w.Close() })
		w.Resize(fyne.NewSize(1280, 800))
		invokeOK(t, app.Automation(), "ui_open_page", automation.Args{"key": "settings"})
		invokeOK(t, app.Automation(), "ui_click", automation.Args{"target": "settings.assistant"})
		d := app.assistantDrawer
		if d == nil {
			t.Fatal("AI 助手抽屉未打开")
		}
		if !strings.Contains(d.model.Text, "未配置模型") {
			t.Fatalf("未配置模型时状态提示异常：%q", d.model.Text)
		}
		d.runAssistantPrompt("你好")
		joined := strings.Join(d.transcript, "\n")
		if !strings.Contains(joined, "无法启动助手") || !strings.Contains(joined, "ASSISTANT_CONFIG") {
			t.Fatalf("未配置模型时应提示错误：\n%s", joined)
		}
		if d.assistant != nil {
			t.Fatal("配置失败时不应保留助手实例")
		}
	})

	t.Run("default confirm modal cancel resolves false", func(t *testing.T) {
		app := New(fyneTheme.VariantLight)
		w := test.NewWindow(app.Root())
		t.Cleanup(func() { w.Close() })
		w.Resize(fyne.NewSize(1280, 800))

		shown := make(chan struct{})
		app.SetInvoke(func(fn func()) {
			fn()
			select {
			case <-shown:
			default:
				close(shown)
			}
		})
		type outcome struct {
			ok  bool
			err error
		}
		ch := make(chan outcome, 1)
		go func() {
			ok, err := app.confirmAssistantAction(context.Background(), automation.ConfirmRequest{
				Command: "ui_open_page", Description: "切换页面", Args: automation.Args{"key": "tasks"}, Mutating: true,
			})
			ch <- outcome{ok, err}
		}()
		select {
		case <-shown:
		case <-time.After(3 * time.Second):
			t.Fatal("确认框未在预期时间内弹出")
		}
		if app.host.ModalCount() != 1 {
			t.Fatalf("应弹出 1 个确认框，实际 %d", app.host.ModalCount())
		}
		app.host.CloseModals()
		select {
		case got := <-ch:
			if got.err != nil || got.ok {
				t.Fatalf("关闭确认框应视为拒绝：%+v", got)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("关闭确认框后确认流程未返回")
		}
		if app.host.ModalCount() != 0 {
			t.Fatalf("取消后确认框应关闭，实际剩余 %d", app.host.ModalCount())
		}
	})
}
