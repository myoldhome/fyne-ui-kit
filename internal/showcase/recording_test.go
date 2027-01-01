package showcase

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fyneTheme "fyne.io/fyne/v2/theme"

	"github.com/myoldhome/fyne-ui-kit/internal/automation"
)

func TestAutomationRecordAndReplay(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	app.today = dateOnly(time.Date(2026, 12, 30, 0, 0, 0, 0, time.Local))
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	reg := app.Automation()

	startRes := invokeOK(t, reg, "record_start", nil)
	var startData map[string]any
	if err := automation.DecodeData(startRes.Data, &startData); err != nil {
		t.Fatalf("解析 record_start 失败：%v", err)
	}
	if startData["active"] != true || startData["initialStateVersion"] != float64(0) {
		t.Fatalf("record_start 返回异常：%#v", startData)
	}

	// 录制一段完整工作流：切页 → 新建任务对话框 → 填表 → 提交。
	invokeOK(t, reg, "ui_open_page", automation.Args{"key": "tasks"})
	invokeOK(t, reg, "ui_click", automation.Args{"target": "tasks.newTask"})
	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.title", "value": "录制回放任务"})
	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.due", "value": "2027-01-15"})
	invokeOK(t, reg, "ui_select", automation.Args{"target": "modal.newTask.project", "value": "移动端 App v3"})
	invokeOK(t, reg, "ui_select", automation.Args{"target": "modal.newTask.assignee", "value": "王工"})
	invokeOK(t, reg, "ui_select", automation.Args{"target": "modal.newTask.priority", "value": "高"})
	createdRes := invokeOK(t, reg, "ui_click", automation.Args{"target": "modal.newTask.ok"})
	if createdRes.StateVersion != 8 {
		t.Fatalf("录制流程结束版本应为 8，实际 %d", createdRes.StateVersion)
	}
	state := stateOf(t, reg)
	if state.TaskCount != 11 || state.Tasks[0].Title != "录制回放任务" || state.ActivePage != "tasks" {
		t.Fatalf("录制流程后的状态异常：count=%d first=%+v page=%s", state.TaskCount, state.Tasks[0], state.ActivePage)
	}

	stopRes := invokeOK(t, reg, "record_stop", nil)
	var rec automation.Recording
	if err := automation.DecodeData(stopRes.Data, &rec); err != nil {
		t.Fatalf("解析录制失败：%v", err)
	}
	if len(rec.Steps) != 8 || rec.InitialStateVersion != 0 || rec.FinalStateVersion != 8 {
		t.Fatalf("录制内容异常：steps=%d initial=%d final=%d", len(rec.Steps), rec.InitialStateVersion, rec.FinalStateVersion)
	}
	wantCommands := []string{"ui_open_page", "ui_click", "ui_set_text", "ui_set_text", "ui_select", "ui_select", "ui_select", "ui_click"}
	for i, want := range wantCommands {
		if rec.Steps[i].Command != want || rec.Steps[i].Index != i+1 {
			t.Fatalf("第 %d 步录制异常：%+v，期望命令 %s", i+1, rec.Steps[i], want)
		}
	}
	if len(rec.Baseline) == 0 {
		t.Fatal("录制应包含界面基线")
	}
	if st := reg.RecordingStatus(); st.Active || st.LastRecordingID != rec.ID || st.LastRecordingSteps != 8 {
		t.Fatalf("停止后录制状态异常：%+v", st)
	}

	// 录制完成后改变现场：切到设置页、深色主题、折叠侧栏。
	invokeOK(t, reg, "ui_open_page", automation.Args{"key": "settings"})
	invokeOK(t, reg, "ui_set_theme", automation.Args{"mode": "dark"})
	invokeOK(t, reg, "ui_click", automation.Args{"target": "titlebar.toggle_sidebar"})
	drift := stateOf(t, reg)
	if drift.ActivePage != "settings" || drift.ThemeMode != "dark" || !drift.SidebarHidden || drift.TaskCount != 11 {
		t.Fatalf("漂移后的状态异常：%+v", drift)
	}

	// 不传 recording：replay_run 使用最近一次录制，并先恢复基线（kanban/light/10 条任务/侧栏展开）。
	replayRes := invokeOK(t, reg, "replay_run", automation.Args{})
	var report automation.ReplayReport
	if err := automation.DecodeData(replayRes.Data, &report); err != nil {
		t.Fatalf("解析回放报告失败：%v", err)
	}
	if !report.OK || !report.RestoredBaseline || report.Total != 8 || report.Executed != 8 || report.FailedAt != 0 || report.Error != nil {
		t.Fatalf("回放报告异常：%+v", report)
	}
	after := stateOf(t, reg)
	if after.ActivePage != "tasks" || after.ThemeMode != "light" || after.SidebarHidden || after.TaskCount != 11 ||
		after.Tasks[0].Title != "录制回放任务" || after.Tasks[0].Project != "移动端 App v3" || after.Tasks[0].Assignee != "王工" ||
		after.Tasks[0].Priority != "高" || after.Tasks[0].Due != "2027-01-15" {
		t.Fatalf("回放后的业务状态异常：%+v first=%+v", after, after.Tasks[0])
	}
	if st := reg.RecordingStatus(); st.LastReplay == nil || !st.LastReplay.OK || st.LastReplay.Executed != 8 {
		t.Fatalf("record_status 应记录成功回放：%+v", st.LastReplay)
	}

	// 再次回放：基线恢复会回到 10 条任务，不会累积出 t12。
	replayRes = invokeOK(t, reg, "replay_run", automation.Args{})
	if err := automation.DecodeData(replayRes.Data, &report); err != nil || !report.OK {
		t.Fatalf("第二次回放失败：%v %+v", err, report)
	}
	again := stateOf(t, reg)
	if again.TaskCount != 11 || again.Tasks[0].ID != "t11" || again.Tasks[0].Title != "录制回放任务" {
		t.Fatalf("重复回放不应累积任务：count=%d first=%+v", again.TaskCount, again.Tasks[0])
	}

	// 录制文件保存、读取并作为显式 recording 回放。
	dir := t.TempDir()
	path := filepath.Join(dir, "workflow.json")
	if err := automation.SaveRecording(path, rec); err != nil {
		t.Fatalf("保存录制失败：%v", err)
	}
	onDisk, err := automation.LoadRecording(path)
	if err != nil {
		t.Fatalf("读取录制失败：%v", err)
	}
	raw, _ := json.Marshal(onDisk)
	var obj map[string]any
	_ = json.Unmarshal(raw, &obj)
	invokeOK(t, reg, "ui_open_page", automation.Args{"key": "settings"})
	explicitRes := invokeOK(t, reg, "replay_run", automation.Args{"recording": obj})
	var explicitReport automation.ReplayReport
	if err := automation.DecodeData(explicitRes.Data, &explicitReport); err != nil {
		t.Fatalf("解析显式回放报告失败：%v", err)
	}
	if !explicitReport.OK || !explicitReport.RestoredBaseline || explicitReport.Executed != 8 {
		t.Fatalf("显式录制文件回放异常：%+v", explicitReport)
	}
	finalState := stateOf(t, reg)
	if finalState.ActivePage != "tasks" || finalState.TaskCount != 11 || finalState.Tasks[0].Title != "录制回放任务" {
		t.Fatalf("显式录制文件回放后的状态异常：%+v %+v", finalState, finalState.Tasks[0])
	}
}

func TestAutomationRecordBaselineWithOpenModal(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	app.today = dateOnly(time.Date(2026, 12, 30, 0, 0, 0, 0, time.Local))
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	reg := app.Automation()

	// 在对话框打开且已填草稿时开始录制，验证基线可以恢复模态对话框及字段。
	invokeOK(t, reg, "ui_click", automation.Args{"target": "kanban.newTask"})
	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.title", "value": "基线草稿"})
	invokeOK(t, reg, "record_start", nil)

	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.title", "value": "最终交付任务"})
	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.due", "value": "2027-01-20"})
	invokeRes := invokeOK(t, reg, "ui_click", automation.Args{"target": "modal.newTask.ok"})
	if invokeRes.StateVersion != 5 {
		t.Fatalf("基线录制工作流结束版本应为 5，实际 %d", invokeRes.StateVersion)
	}
	stopRes := invokeOK(t, reg, "record_stop", nil)
	var rec automation.Recording
	if err := automation.DecodeData(stopRes.Data, &rec); err != nil {
		t.Fatalf("解析录制失败：%v", err)
	}
	if len(rec.Steps) != 3 {
		t.Fatalf("应记录 3 步（标题、日期、提交），实际 %d", len(rec.Steps))
	}

	// 关闭对话框并切换页面，模拟录制后的现场变化。
	invokeOK(t, reg, "ui_open_page", automation.Args{"key": "settings"})
	replayRes := invokeOK(t, reg, "replay_run", automation.Args{})
	var report automation.ReplayReport
	if err := automation.DecodeData(replayRes.Data, &report); err != nil || !report.OK || !report.RestoredBaseline {
		t.Fatalf("对话框基线回放异常：%v %+v", err, report)
	}
	state := stateOf(t, reg)
	if state.ActivePage != "kanban" || state.NewTaskModal != nil || state.TaskCount != 11 {
		t.Fatalf("对话框基线回放后的状态异常：%+v", state)
	}
	if state.Tasks[0].Title != "最终交付任务" || state.Tasks[0].Due != "2027-01-20" {
		t.Fatalf("对话框基线回放创建的任务异常：%+v", state.Tasks[0])
	}
	snap := snapshotOf(t, reg)
	if _, ok := findNode(snap.Nodes, "modal.newTask"); ok {
		t.Fatal("回放提交后对话框应关闭")
	}
}

func TestAutomationReplayInvalidAndFileErrors(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	defer w.Close()
	reg := app.Automation()

	invokeFail(t, reg, "replay_run", nil, "RECORDING_NOT_FOUND")
	raw, _ := json.Marshal(map[string]any{"ui_open_page": "bad"})
	var obj map[string]any
	_ = json.Unmarshal(raw, &obj)
	invokeFail(t, reg, "replay_run", automation.Args{"recording": obj}, "REPLAY_INVALID")

	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte("not-json"), 0o600)
	if _, err := automation.LoadRecording(bad); err == nil {
		t.Fatal("损坏的录制文件应返回错误")
	}

	// 空录制可以保存，但不可回放。
	emptyPath := filepath.Join(dir, "empty.json")
	if err := automation.SaveRecording(emptyPath, automation.Recording{SchemaVersion: automation.SchemaVersion, ID: "rec-empty"}); err != nil {
		t.Fatalf("保存空录制失败：%v", err)
	}
	emptyRec, err := automation.LoadRecording(emptyPath)
	if err != nil {
		t.Fatalf("读取空录制失败：%v", err)
	}
	obj = nil
	raw, _ = json.Marshal(emptyRec)
	_ = json.Unmarshal(raw, &obj)
	res := invokeFail(t, reg, "replay_run", automation.Args{"recording": obj}, "REPLAY_INVALID")
	if res.StateVersion != 0 {
		t.Fatalf("非法回放不应改变状态版本：%d", res.StateVersion)
	}
}
