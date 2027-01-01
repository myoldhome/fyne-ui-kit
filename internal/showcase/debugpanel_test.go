package showcase

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fyneTheme "fyne.io/fyne/v2/theme"

	"github.com/myoldhome/fyne-ui-kit/internal/automation"
)

func TestAutomationDebugDrawer(t *testing.T) {
	recDir := t.TempDir()
	traceDir := t.TempDir()
	t.Setenv("FYNEUI_RECORDING_DIR", recDir)
	t.Setenv("FYNEUI_TRACE_DIR", traceDir)

	app := New(fyneTheme.VariantLight)
	app.today = dateOnly(time.Date(2026, 12, 30, 0, 0, 0, 0, time.Local))
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	reg := app.Automation()

	invokeOK(t, reg, "ui_open_page", automation.Args{"key": "settings"})
	snap := snapshotOf(t, reg)
	if n, ok := findNode(snap.Nodes, "settings.debug"); !ok || n.Role != "button" {
		t.Fatalf("设置页快照应包含 settings.debug 按钮：%+v", snap.Nodes)
	}
	openRes := invokeOK(t, reg, "ui_click", automation.Args{"target": "settings.debug"})
	if openRes.OK != true {
		t.Fatalf("打开调试面板失败：%+v", openRes)
	}
	if app.debugDrawer == nil || app.host.DrawerCount() != 1 {
		t.Fatalf("调试抽屉应已打开：drawer=%v count=%d", app.debugDrawer, app.host.DrawerCount())
	}
	d := app.debugDrawer
	d.refresh()
	if !strings.Contains(d.status.Text, "录制空闲") || !strings.Contains(d.status.Text, "状态版本 v") {
		t.Fatalf("调试面板初始状态文本异常：%q", d.status.Text)
	}
	// 空闲且无录制：点击停止/回放不生效；开始录制可用。
	d.stopBtn.Tapped(&fyne.PointEvent{})
	d.replayBtn.Tapped(&fyne.PointEvent{})
	if st := reg.RecordingStatus(); st.Active || st.LastReplay != nil {
		t.Fatalf("禁用状态下的停止/回放不应生效：%+v", st)
	}
	d.startBtn.Tapped(&fyne.PointEvent{})
	stActive := reg.RecordingStatus()
	if !stActive.Active || stActive.ID == "" {
		t.Fatal("点击开始录制后应处于录制中")
	}
	if !strings.Contains(d.status.Text, "录制中") {
		t.Fatalf("录制中面板状态异常：%q", d.status.Text)
	}
	// 录制中再次点击开始录制应被禁用，不改变当前录制。
	d.startBtn.Tapped(&fyne.PointEvent{})
	if again := reg.RecordingStatus(); again.ID != stActive.ID {
		t.Fatalf("录制中重复开始不应改变录制 ID：%s -> %s", stActive.ID, again.ID)
	}
	invokeOK(t, reg, "ui_open_page", automation.Args{"key": "kanban"})
	d.stopBtn.Tapped(&fyne.PointEvent{})
	st := reg.RecordingStatus()
	if st.Active || st.LastRecordingID == "" || st.LastRecordingSteps != 1 {
		t.Fatalf("点击停止录制后状态异常：%+v", st)
	}
	if !strings.Contains(d.status.Text, "录制空闲；最近录制") || !strings.Contains(d.status.Text, "1 步") {
		t.Fatalf("停止后面板状态文本异常：%q", d.status.Text)
	}
	lines := d.traceLog.Lines()
	if len(lines) == 0 {
		t.Fatal("动作时间线不应为空")
	}
	joined := ""
	for _, ln := range lines {
		joined += ln.Text + "\n"
	}
	if !strings.Contains(joined, "ui_open_page") || !strings.Contains(joined, "record_stop") {
		t.Fatalf("动作时间线缺少命令记录：%s", joined)
	}

	// 保存录制到 FYNEUI_RECORDING_DIR，导出追踪包到 FYNEUI_TRACE_DIR。
	d.saveBtn.Tapped(&fyne.PointEvent{})
	entries, err := os.ReadDir(recDir)
	if err != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "record-") {
		t.Fatalf("保存录制文件异常：%v %+v", err, entries)
	}
	if _, err := automation.LoadRecording(filepath.Join(recDir, entries[0].Name())); err != nil {
		t.Fatalf("保存的录制文件无法加载：%v", err)
	}
	d.exportBtn.Tapped(&fyne.PointEvent{})
	traceEntries, err := os.ReadDir(traceDir)
	if err != nil || len(traceEntries) != 1 || !strings.HasPrefix(traceEntries[0].Name(), "trace-") {
		t.Fatalf("导出追踪包异常：%v %+v", err, traceEntries)
	}
	if !strings.Contains(d.status.Text, "最近回放") && !strings.Contains(d.status.Text, "录制空闲") {
		t.Fatalf("导出后状态文本异常：%q", d.status.Text)
	}

	// 漂移现场后点击回放：恢复基线（settings）并执行录制的切页步骤（kanban）。
	invokeOK(t, reg, "ui_open_page", automation.Args{"key": "settings"})
	invokeOK(t, reg, "ui_set_theme", automation.Args{"mode": "dark"})
	d.replayBtn.Tapped(&fyne.PointEvent{})
	state := stateOf(t, reg)
	if state.ActivePage != "kanban" || state.ThemeMode != "light" {
		t.Fatalf("调试面板回放后状态异常：active=%s theme=%s", state.ActivePage, state.ThemeMode)
	}
	if !strings.Contains(d.status.Text, "最近回放：成功 1/1 步") {
		t.Fatalf("回放后面板状态文本异常：%q", d.status.Text)
	}

	// 再次打开不应重复创建抽屉；关闭后清理句柄。
	invokeOK(t, reg, "ui_open_page", automation.Args{"key": "settings"})
	invokeOK(t, reg, "ui_click", automation.Args{"target": "settings.debug"})
	if app.host.DrawerCount() != 1 || app.debugDrawer != d {
		t.Fatalf("重复打开不应创建第二个抽屉：count=%d same=%v", app.host.DrawerCount(), app.debugDrawer == d)
	}
	d.closeBtn.Tapped(&fyne.PointEvent{})
	if app.debugDrawer != nil || app.host.DrawerCount() != 0 {
		t.Fatalf("关闭调试抽屉后状态异常：drawer=%v count=%d", app.debugDrawer, app.host.DrawerCount())
	}
}
