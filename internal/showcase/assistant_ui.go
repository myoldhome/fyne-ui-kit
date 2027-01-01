package showcase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	"github.com/myoldhome/fyne-ui-kit/internal/automation"
)

const assistantOutputPlaceholder = "输入指令后，助手会通过语义命令调用界面；会修改界面的操作执行前会弹出确认框。"

// assistantDrawer 是内置 AI 助手面板：输入自然语言，经 Provider 工具循环调用语义命令。
type assistantDrawer struct {
	app      *App
	drawer   *fyneui.Drawer
	model    *widget.Label
	output   *widget.Label
	input    *widget.Entry
	sendBtn  *fyneui.Button
	resetBtn *fyneui.Button
	closeBtn *fyneui.Button

	assistant  *automation.Assistant
	busy       bool
	transcript []string
}

// SetInvoke 注入 UI 线程调度函数（例如 fyne.DoAndWait）；nil 时直接执行。
// 本地自动化服务与内置助手都通过它在 UI 线程执行命令和确认框。
func (a *App) SetInvoke(fn func(func())) {
	if fn != nil {
		a.invoke = fn
	}
}

func (a *App) runOnUI(fn func()) {
	if a.invoke != nil {
		a.invoke(fn)
		return
	}
	fn()
}

// ShowAssistantDrawer 打开内置 AI 助手抽屉；已打开时复用现有面板。
func (a *App) ShowAssistantDrawer() {
	if a.assistantDrawer != nil {
		a.assistantDrawer.refreshModelDirect()
		return
	}
	d := &assistantDrawer{app: a}
	d.model = widget.NewLabel("")
	d.model.Wrapping = fyne.TextWrapWord
	d.output = widget.NewLabel(assistantOutputPlaceholder)
	d.output.Wrapping = fyne.TextWrapWord
	d.input = widget.NewMultiLineEntry()
	d.input.SetPlaceHolder("例如：切到任务页，把「完成 Q4 规划文档」标记完成")
	d.input.Wrapping = fyne.TextWrapWord
	d.input.SetMinRowsVisible(3)
	d.sendBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "发送", Type: fyneui.ButtonPrimary, OnTapped: d.send})
	d.resetBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "清空对话", Type: fyneui.ButtonDefault, OnTapped: d.reset})
	d.closeBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "关闭", Type: fyneui.ButtonDefault, OnTapped: func() {
		if d.drawer != nil {
			d.drawer.Close()
		}
	}})
	d.resetBtn.SetDisabled(true)

	outputScroll := container.NewVScroll(d.output)
	content := fyneui.Col(12,
		d.model,
		d.outputPlaceholderHint(),
		newBoxSize(0, 330, outputScroll),
		fyneui.Text("指令", fyneui.TextSecondary),
		d.input,
	)
	footer := fyneui.Row(8, d.sendBtn, d.resetBtn, d.closeBtn)
	d.drawer = a.host.ShowDrawer(fyneui.DrawerConfig{
		Title:   "内置 AI 助手",
		Content: content,
		Footer:  footer,
		Width:   480,
		OnClose: func() {
			if a.assistantDrawer == d {
				a.assistantDrawer = nil
			}
		},
	})
	a.assistantDrawer = d
	d.refreshModelDirect()
}

func (d *assistantDrawer) outputPlaceholderHint() fyne.CanvasObject {
	return fyneui.Text("回复与工具调用记录", fyneui.TextSecondary)
}

func (d *assistantDrawer) refreshModelDirect() {
	label := "未配置模型：设置 FYNEUI_AI_MODEL（可选 FYNEUI_AI_BASE_URL、FYNEUI_AI_API_KEY；本地服务密钥可留空）后重试。"
	if d.app.assistantProvider != nil {
		name := d.app.assistantModelLabel
		if strings.TrimSpace(name) == "" {
			name = fmt.Sprintf("%T", d.app.assistantProvider)
		}
		label = fmt.Sprintf("模型：%s（外部注入 Provider；修改操作执行前需确认）", name)
	} else {
		cfg := automation.OpenAIConfigFromEnv()
		if strings.TrimSpace(cfg.Model) != "" {
			keyState := "未配置密钥（本地服务可留空）"
			if strings.TrimSpace(cfg.APIKey) != "" {
				keyState = "已配置密钥"
			}
			label = fmt.Sprintf("模型：%s · 接口：%s · %s", cfg.Model, cfg.BaseURL, keyState)
		}
	}
	d.model.SetText(label)
}

func (d *assistantDrawer) send() {
	prompt := strings.TrimSpace(d.input.Text)
	if prompt == "" || d.busy {
		return
	}
	d.setBusyDirect(true)
	d.input.SetText("")
	d.appendOutputDirect("你：" + prompt)
	go func() {
		defer d.app.runOnUI(func() { d.setBusyDirect(false) })
		d.runAssistantPrompt(prompt)
	}()
}

func (d *assistantDrawer) reset() {
	if d.busy {
		return
	}
	if d.assistant != nil {
		d.assistant.Reset()
	}
	d.transcript = nil
	d.output.SetText(assistantOutputPlaceholder)
	d.resetBtn.SetDisabled(true)
	d.refreshModelDirect()
}

func (d *assistantDrawer) setBusyDirect(busy bool) {
	d.busy = busy
	d.sendBtn.SetDisabled(busy)
	d.sendBtn.SetLoading(busy)
	d.resetBtn.SetDisabled(busy || len(d.transcript) == 0)
}

func (d *assistantDrawer) appendOutputDirect(line string) {
	if strings.TrimSpace(line) == "" {
		return
	}
	d.transcript = append(d.transcript, line)
	d.output.SetText(strings.Join(d.transcript, "\n\n"))
	d.output.Refresh()
	if len(d.transcript) > 0 {
		d.resetBtn.SetDisabled(d.busy)
	}
}

func (d *assistantDrawer) ensureAssistant() (*automation.Assistant, error) {
	if d.assistant != nil {
		return d.assistant, nil
	}
	provider := d.app.assistantProvider
	if provider == nil {
		cfg := automation.OpenAIConfigFromEnv()
		p, err := automation.NewOpenAIProvider(cfg)
		if err != nil {
			return nil, err
		}
		provider = p
	}
	assistant, err := automation.NewAssistant(automation.AssistantConfig{
		Provider: provider,
		Registry: d.app.automation,
		Confirm:  d.app.confirmAssistantAction,
		Invoke: func(ctx context.Context, source, command string, args automation.Args) automation.Result {
			var res automation.Result
			d.app.runOnUI(func() {
				res = d.app.automation.Invoke(ctx, source, command, args)
			})
			return res
		},
		OnEvent: d.onAssistantEvent,
	})
	if err != nil {
		return nil, err
	}
	d.assistant = assistant
	return assistant, nil
}

// runAssistantPrompt 可在后台 goroutine 或测试中同步调用；界面更新通过 runOnUI 调度。
func (d *assistantDrawer) runAssistantPrompt(prompt string) {
	assistant, err := d.ensureAssistant()
	if err != nil {
		d.app.runOnUI(func() {
			d.refreshModelDirect()
			d.appendOutputDirect("无法启动助手：" + formatAssistantError(err))
		})
		return
	}
	reply, err := assistant.Run(context.Background(), prompt)
	if err != nil {
		d.app.runOnUI(func() {
			d.appendOutputDirect("错误：" + formatAssistantError(err))
		})
		return
	}
	text := strings.TrimSpace(reply.Text)
	if text == "" {
		text = "（助手没有返回文本）"
	}
	d.app.runOnUI(func() {
		d.appendOutputDirect("助手：" + text)
	})
}

func (d *assistantDrawer) onAssistantEvent(ev automation.AssistantEvent) {
	var line string
	switch ev.Type {
	case "confirm_requested":
		line = fmt.Sprintf("[确认] 等待用户确认修改操作 %s，参数：%s", ev.Command, compactArgs(ev.Args))
	case "tool_call":
		kind := "只读"
		if ev.Mutating {
			kind = "修改界面，已确认"
		}
		line = fmt.Sprintf("[工具 #%d] 调用 %s（%s），参数：%s", ev.Step, ev.Command, kind, compactArgs(ev.Args))
	case "tool_result":
		if ev.OK {
			line = fmt.Sprintf("[工具 #%d] %s 成功（状态版本 v%d）", ev.Step, ev.Command, ev.StateVersion)
		} else {
			line = fmt.Sprintf("[工具 #%d] %s 失败：%s", ev.Step, ev.Command, formatAutomationError(ev.Error))
		}
	default:
		return
	}
	d.app.runOnUI(func() {
		d.appendOutputDirect(line)
	})
}

func compactArgs(args automation.Args) string {
	if len(args) == 0 {
		return "{}"
	}
	raw, err := json.Marshal(args)
	if err != nil {
		return fmt.Sprintf("%v", args)
	}
	s := string(raw)
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

func formatAutomationError(e *automation.Error) string {
	if e == nil {
		return "未知错误"
	}
	return e.Code + "：" + e.Message
}

func formatAssistantError(err error) string {
	if err == nil {
		return ""
	}
	return formatAutomationError(automation.AsError(err))
}

// confirmAssistantAction 在 UI 线程弹出确认框；用户确认后返回 true。
// assistantConfirm 可在测试中注入，以跳过真实弹窗。
func (a *App) confirmAssistantAction(ctx context.Context, req automation.ConfirmRequest) (bool, error) {
	if a.assistantConfirm != nil {
		return a.assistantConfirm(ctx, req)
	}
	rawArgs, _ := json.MarshalIndent(req.Args, "", "  ")
	argsText := string(rawArgs)
	if strings.TrimSpace(argsText) == "" || argsText == "null" {
		argsText = "{}"
	}
	msg := fmt.Sprintf("内置助手请求执行「%s」\n%s\n\n参数：\n%s", req.Command, req.Description, argsText)
	result := make(chan bool, 1)
	a.runOnUI(func() {
		if ctx.Err() != nil {
			select {
			case result <- false:
			default:
			}
			return
		}
		a.host.Confirm(fyneui.ConfirmConfig{
			Title:      "确认 AI 修改操作",
			Message:    msg,
			OKText:     "确认执行",
			CancelText: "拒绝",
			OnOK: func() {
				select {
				case result <- true:
				default:
				}
			},
			OnCancel: func() {
				select {
				case result <- false:
				default:
				}
			},
		})
	})
	select {
	case ok := <-result:
		return ok, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}
