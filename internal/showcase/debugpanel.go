package showcase

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	"github.com/myoldhome/fyne-ui-kit/internal/automation"
)

// automationDrawer 是可视化调试面板：展示语义动作时间线、录制/回放控制、
// 保存录制与导出追踪包。操作与外部 Agent 一样走 automation.Registry 命令。
type automationDrawer struct {
	app        *App
	drawer     *fyneui.Drawer
	traceLog   *fyneui.LogView
	status     *widget.Label
	hint       *widget.Label
	startBtn   *fyneui.Button
	stopBtn    *fyneui.Button
	cancelBtn  *fyneui.Button
	replayBtn  *fyneui.Button
	saveBtn    *fyneui.Button
	exportBtn  *fyneui.Button
	refreshBtn *fyneui.Button
	closeBtn   *fyneui.Button
}

// ShowAutomationDrawer 打开自动化调试抽屉；已打开时刷新现有面板。
func (a *App) ShowAutomationDrawer() {
	if a.debugDrawer != nil {
		a.debugDrawer.refresh()
		return
	}
	d := &automationDrawer{app: a}
	d.traceLog = fyneui.NewLogView(fyneui.LogViewConfig{
		MaxLines:  500,
		Follow:    true,
		EmptyText: "暂无动作记录：执行界面操作或 Agent 调用后将出现在这里",
	})
	d.status = widget.NewLabel("")
	d.status.Wrapping = fyne.TextWrapWord
	d.hint = widget.NewLabel("外部 Agent 接入：启动 Showcase 时加 -automation 127.0.0.1:0，再通过 reims-ctl 或 fyneui-mcp 连接（默认关闭，仅 loopback + 令牌）。")
	d.hint.Wrapping = fyne.TextWrapWord

	d.startBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "开始录制", Type: fyneui.ButtonPrimary, OnTapped: func() { d.invokeAction("record_start", nil, "已开始录制") }})
	d.stopBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "停止录制", Type: fyneui.ButtonDefault, OnTapped: d.stopRecording})
	d.cancelBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "取消录制", Type: fyneui.ButtonDangerOutline, OnTapped: func() { d.invokeAction("record_cancel", nil, "已取消录制") }})
	d.replayBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "回放最近录制", Type: fyneui.ButtonDefault, OnTapped: d.replayLast})
	d.saveBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "保存录制", Type: fyneui.ButtonDefault, OnTapped: d.saveRecording})
	d.exportBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "导出追踪包", Type: fyneui.ButtonDefault, OnTapped: d.exportTrace})
	d.refreshBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "刷新", Type: fyneui.ButtonDefault, OnTapped: func() { d.refresh() }})
	d.closeBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "关闭", Type: fyneui.ButtonDefault, OnTapped: func() {
		if d.drawer != nil {
			d.drawer.Close()
		}
	}})

	content := fyneui.Col(12,
		fyneui.Row(8, d.startBtn, d.stopBtn, d.cancelBtn),
		fyneui.Row(8, d.replayBtn, d.saveBtn, d.exportBtn, d.refreshBtn),
		fyneui.Text("当前状态", fyneui.TextSecondary),
		d.status,
		fyneui.Text("动作时间线（最近 500 条）", fyneui.TextSecondary),
		newBoxSize(0, 310, d.traceLog),
		d.hint,
	)
	footer := fyneui.Row(8, d.closeBtn)
	d.drawer = a.host.ShowDrawer(fyneui.DrawerConfig{
		Title:   "自动化调试",
		Content: content,
		Footer:  footer,
		Width:   460,
		OnClose: func() {
			if a.debugDrawer == d {
				a.debugDrawer = nil
			}
		},
	})
	a.debugDrawer = d
	d.refresh()
}

func (d *automationDrawer) refresh() {
	if d == nil || d.app == nil || d.app.automation == nil {
		return
	}
	status := d.app.automation.RecordingStatus()
	var b strings.Builder
	fmt.Fprintf(&b, "状态版本 v%d · 当前页 %s（%s）· 主题 %s\n", d.app.stateVersion(), d.app.active, pageLabelFor(d.app.active), variantName(d.app.variant))
	if status.Active {
		fmt.Fprintf(&b, "录制中：%s，已记录 %d 步（起始 v%d）", status.ID, status.StepCount, status.InitialStateVersion)
	} else if status.LastRecordingID != "" {
		fmt.Fprintf(&b, "录制空闲；最近录制：%s（%d 步）", status.LastRecordingID, status.LastRecordingSteps)
	} else {
		b.WriteString("录制空闲；尚无录制")
	}
	if status.LastReplay != nil {
		b.WriteString("\n")
		if status.LastReplay.OK {
			fmt.Fprintf(&b, "最近回放：成功 %d/%d 步（基线恢复=%v，版本 v%d）", status.LastReplay.Executed, status.LastReplay.Total, status.LastReplay.RestoredBaseline, status.LastReplay.FinalStateVersion)
		} else if status.LastReplay.Error != nil {
			fmt.Fprintf(&b, "最近回放：第 %d 步失败（%s：%s）", status.LastReplay.FailedAt, status.LastReplay.Error.Code, status.LastReplay.Error.Message)
		} else {
			b.WriteString("最近回放：失败")
		}
	}
	d.status.SetText(b.String())

	d.startBtn.SetDisabled(status.Active)
	d.stopBtn.SetDisabled(!status.Active)
	d.cancelBtn.SetDisabled(!status.Active)
	d.replayBtn.SetDisabled(status.Active || status.LastRecordingID == "")
	d.saveBtn.SetDisabled(status.Active || status.LastRecordingID == "")

	events := d.app.automation.Trace().All()
	lines := make([]fyneui.LogLine, 0, len(events))
	for _, ev := range events {
		ts, err := time.Parse(time.RFC3339Nano, ev.Time)
		if err != nil {
			ts = time.Now()
		}
		level := fyneui.LogInfo
		source := fyneui.LogStdout
		if !ev.OK {
			level = fyneui.LogError
			source = fyneui.LogStderr
		}
		var text strings.Builder
		fmt.Fprintf(&text, "#%d %s %s v%d %.1fms src=%s", ev.Seq, ev.Command, ev.Target, ev.StateVersion, ev.DurationMs, ev.Source)
		if ev.Error != nil {
			fmt.Fprintf(&text, " ! %s: %s", ev.Error.Code, ev.Error.Message)
		}
		lines = append(lines, fyneui.LogLine{Time: ts, Level: level, Source: source, Text: text.String()})
	}
	d.traceLog.SetLines(lines)
}

func (d *automationDrawer) invoke(ctx context.Context, method string, args automation.Args) automation.Result {
	if args == nil {
		args = automation.Args{}
	}
	return d.app.automation.Invoke(ctx, "panel", method, args)
}

func (d *automationDrawer) notify(text string, status fyneui.Status) {
	if d.app != nil && d.app.host != nil {
		d.app.host.Message(fyneui.MessageConfig{Text: text, Type: status})
	}
}

func (d *automationDrawer) invokeAction(method string, args automation.Args, okText string) {
	res := d.invoke(context.Background(), method, args)
	if !res.OK {
		msg := "操作失败"
		if res.Error != nil {
			msg = res.Error.Code + "：" + res.Error.Message
		}
		d.notify(msg, fyneui.StatusError)
		d.refresh()
		return
	}
	d.refresh()
	d.notify(okText, fyneui.StatusSuccess)
}

func (d *automationDrawer) stopRecording() {
	res := d.invoke(context.Background(), "record_stop", nil)
	if !res.OK {
		msg := "停止录制失败"
		if res.Error != nil {
			msg = res.Error.Code + "：" + res.Error.Message
		}
		d.notify(msg, fyneui.StatusError)
		d.refresh()
		return
	}
	steps := 0
	var rec automation.Recording
	if err := automation.DecodeData(res.Data, &rec); err == nil {
		steps = len(rec.Steps)
	}
	d.refresh()
	d.notify(fmt.Sprintf("录制完成：共 %d 步，可回放或保存录制文件", steps), fyneui.StatusSuccess)
}

func (d *automationDrawer) replayLast() {
	res := d.invoke(context.Background(), "replay_run", automation.Args{})
	if !res.OK {
		msg := "回放失败"
		if res.Error != nil {
			msg = res.Error.Code + "：" + res.Error.Message
		}
		d.notify(msg, fyneui.StatusError)
		d.refresh()
		return
	}
	var report automation.ReplayReport
	_ = automation.DecodeData(res.Data, &report)
	d.refresh()
	d.notify(fmt.Sprintf("回放完成：执行 %d/%d 步，已恢复基线=%v", report.Executed, report.Total, report.RestoredBaseline), fyneui.StatusSuccess)
}

func (d *automationDrawer) saveRecording() {
	rec, ok := d.app.automation.LastRecording()
	if !ok {
		d.notify("没有可保存的录制", fyneui.StatusWarning)
		return
	}
	id := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			return r
		default:
			return '-'
		}
	}, rec.ID)
	if strings.TrimSpace(id) == "" {
		id = "recording"
	}
	path := filepath.Join(automation.DefaultRecordingDir(), "record-"+id+".json")
	if err := automation.SaveRecording(path, rec); err != nil {
		msg := "保存录制失败"
		if ae := automation.AsError(err); ae != nil {
			msg = ae.Code + "：" + ae.Message
		}
		d.notify(msg, fyneui.StatusError)
		return
	}
	abs, _ := filepath.Abs(path)
	d.refresh()
	d.notify("已保存录制："+abs, fyneui.StatusSuccess)
}

func (d *automationDrawer) exportTrace() {
	res := d.invoke(context.Background(), "trace_export", nil)
	if !res.OK {
		msg := "导出追踪包失败"
		if res.Error != nil {
			msg = res.Error.Code + "：" + res.Error.Message
		}
		d.notify(msg, fyneui.StatusError)
		d.refresh()
		return
	}
	var data struct {
		Path string `json:"path"`
	}
	_ = automation.DecodeData(res.Data, &data)
	path := data.Path
	if path == "" {
		path = "已生成追踪包"
	} else if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	d.refresh()
	d.notify("已导出追踪包："+path, fyneui.StatusSuccess)
}
