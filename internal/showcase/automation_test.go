package showcase

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"io"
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

func invokeOK(t *testing.T, reg *automation.Registry, method string, args automation.Args) automation.Result {
	t.Helper()
	res := reg.Invoke(context.Background(), "test", method, args)
	if !res.OK {
		t.Fatalf("%s 应成功，实际：%+v", method, res)
	}
	return res
}

func invokeFail(t *testing.T, reg *automation.Registry, method string, args automation.Args, wantCode string) automation.Result {
	t.Helper()
	res := reg.Invoke(context.Background(), "test", method, args)
	if res.OK || res.Error == nil {
		t.Fatalf("%s 应失败并返回 %s，实际：%+v", method, wantCode, res)
	}
	if res.Error.Code != wantCode {
		t.Fatalf("%s 错误码应为 %s，实际 %s（%s）", method, wantCode, res.Error.Code, res.Error.Message)
	}
	return res
}

func snapshotOf(t *testing.T, reg *automation.Registry) automation.Snapshot {
	t.Helper()
	res := invokeOK(t, reg, "ui_snapshot", nil)
	var snap automation.Snapshot
	if err := automation.DecodeData(res.Data, &snap); err != nil {
		t.Fatalf("解析 snapshot 失败：%v", err)
	}
	return snap
}

func stateOf(t *testing.T, reg *automation.Registry) appStateDTO {
	t.Helper()
	res := invokeOK(t, reg, "ui_get_state", nil)
	var state appStateDTO
	if err := automation.DecodeData(res.Data, &state); err != nil {
		t.Fatalf("解析 state 失败：%v", err)
	}
	return state
}

func findNode(nodes []automation.Node, id string) (automation.Node, bool) {
	for _, n := range nodes {
		if n.ID == id {
			return n, true
		}
	}
	return automation.Node{}, false
}

func TestAutomationMainFlowCommands(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	fixedToday := dateOnly(time.Date(2026, 12, 30, 0, 0, 0, 0, time.Local))
	app.today = fixedToday
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	reg := app.Automation()

	// 1) 页面列表与初始语义快照
	listRes := invokeOK(t, reg, "ui_list_pages", nil)
	var pagesData struct {
		Active string `json:"active"`
		Pages  []struct {
			Key    string `json:"key"`
			Label  string `json:"label"`
			Active bool   `json:"active"`
		} `json:"pages"`
	}
	if err := automation.DecodeData(listRes.Data, &pagesData); err != nil {
		t.Fatalf("解析页面列表失败：%v", err)
	}
	if pagesData.Active != "kanban" || len(pagesData.Pages) != len(Pages) || !pagesData.Pages[0].Active {
		t.Fatalf("页面列表异常：%+v", pagesData)
	}
	snap := snapshotOf(t, reg)
	if snap.Kind != "fyne-ui-kit/showcase" || snap.SchemaVersion != automation.SchemaVersion || snap.Page != "kanban" || snap.StateVersion != 0 {
		t.Fatalf("初始快照元数据异常：%+v", snap)
	}
	if snap.Theme != "light" || snap.ThemeMode != "light" || snap.Overlays.Modals != 0 {
		t.Fatalf("初始快照主题/浮层异常：%+v", snap)
	}
	seen := map[string]bool{}
	for _, n := range snap.Nodes {
		if n.ID == "" || seen[n.ID] {
			t.Fatalf("节点 ID 必须非空且唯一：%+v", n)
		}
		seen[n.ID] = true
	}
	for _, id := range []string{"nav.kanban", "nav.settings", "kanban.newTask", "titlebar.search", "task.t1.complete"} {
		if _, ok := findNode(snap.Nodes, id); !ok {
			t.Fatalf("看板快照缺少节点 %s", id)
		}
	}
	if _, ok := findNode(snap.Nodes, "modal.newTask.title"); ok {
		t.Fatal("未打开对话框时快照不应包含 modal.newTask.title")
	}
	if nav, _ := findNode(snap.Nodes, "nav.kanban"); nav.State["active"] != true {
		t.Fatalf("nav.kanban 应标记 active=true：%+v", nav)
	}
	if _, ok := findNode(snap.Nodes, "tasks.search"); ok {
		t.Fatal("看板页快照不应包含 tasks.search")
	}

	// 2) 切页 + 任务搜索/筛选
	res := invokeOK(t, reg, "ui_open_page", automation.Args{"key": "tasks"})
	if res.StateVersion != 1 || app.Active() != "tasks" {
		t.Fatalf("切到 tasks 后状态异常：%+v active=%q", res, app.Active())
	}
	snap = snapshotOf(t, reg)
	if snap.Page != "tasks" || snap.StateVersion != 1 {
		t.Fatalf("tasks 快照异常：%+v", snap)
	}
	for _, id := range []string{"tasks.newTask", "tasks.search", "tasks.filter"} {
		if _, ok := findNode(snap.Nodes, id); !ok {
			t.Fatalf("tasks 快照缺少节点 %s", id)
		}
	}
	if _, ok := findNode(snap.Nodes, "kanban.newTask"); ok {
		t.Fatal("tasks 快照不应包含 kanban.newTask")
	}
	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "tasks.search", "value": "官网"})
	if app.query != "官网" {
		t.Fatalf("搜索词应写入 App.query，实际 %q", app.query)
	}
	if len(app.tasksView.filtered()) == 0 {
		t.Fatal("搜索「官网」后应至少匹配一条任务")
	}
	res = invokeOK(t, reg, "ui_select", automation.Args{"target": "tasks.filter", "value": StatusDone})
	if res.StateVersion != 3 {
		t.Fatalf("筛选应使版本升到 3，实际 %d", res.StateVersion)
	}
	state := stateOf(t, reg)
	if state.Filter.Query != "官网" || state.Filter.Status != StatusDone || state.ActivePage != "tasks" {
		t.Fatalf("状态筛选/查询异常：%+v", state.Filter)
	}
	node, _ := findNode(snapshotOf(t, reg).Nodes, "tasks.filter")
	if node.Value != StatusDone || len(node.Options) != len(taskStatusOptions) {
		t.Fatalf("tasks.filter 快照值异常：%+v", node)
	}

	// 3) 返回看板并打开新建任务对话框
	invokeOK(t, reg, "ui_click", automation.Args{"target": "nav.kanban"})
	if app.Active() != "kanban" {
		t.Fatalf("点击 nav.kanban 后应回到看板，实际 %q", app.Active())
	}
	beforeVersion := reg.Version()
	res = invokeOK(t, reg, "ui_click", automation.Args{"target": "kanban.newTask"})
	if res.StateVersion != beforeVersion+1 || app.Host().ModalCount() != 1 {
		t.Fatalf("点击新建任务后状态异常：%+v modal=%d", res, app.Host().ModalCount())
	}
	snap = snapshotOf(t, reg)
	for _, id := range []string{
		"modal.newTask", "modal.newTask.title", "modal.newTask.project", "modal.newTask.assignee",
		"modal.newTask.due", "modal.newTask.priority", "modal.newTask.cancel", "modal.newTask.ok",
	} {
		if _, ok := findNode(snap.Nodes, id); !ok {
			t.Fatalf("对话框打开后快照缺少节点 %s", id)
		}
	}
	state = stateOf(t, reg)
	if state.NewTaskModal == nil || !state.NewTaskModal.Open {
		t.Fatalf("state.newTaskModal 应记录打开状态：%+v", state.NewTaskModal)
	}
	if state.NewTaskModal.Project != app.projects[0] || state.NewTaskModal.Assignee != app.members[0].Name ||
		state.NewTaskModal.Due != "2027-01-06" || state.NewTaskModal.Priority != "中" {
		t.Fatalf("新建任务默认值异常：%+v", state.NewTaskModal)
	}

	// 4) 空标题提交应校验失败、不改状态版本/任务数/对话框
	beforeVersion = reg.Version()
	beforeTasks := len(app.tasks)
	invokeFail(t, reg, "ui_click", automation.Args{"target": "modal.newTask.ok"}, "VALIDATION_FAILED")
	if reg.Version() != beforeVersion || len(app.tasks) != beforeTasks || app.Host().ModalCount() != 1 {
		t.Fatalf("校验失败后状态不应变化：version %d->%d tasks %d->%d modal=%d",
			beforeVersion, reg.Version(), beforeTasks, len(app.tasks), app.Host().ModalCount())
	}
	if last := reg.Trace().LastError(); last == nil || last.Command != "ui_click" || last.Target != "modal.newTask.ok" || last.Error.Code != "VALIDATION_FAILED" {
		t.Fatalf("校验失败 trace 异常：%+v", last)
	}

	// 5) 填表并提交
	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.title", "value": "自动化验收任务"})
	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.due", "value": "2027-01-15"})
	invokeOK(t, reg, "ui_select", automation.Args{"target": "modal.newTask.project", "value": app.projects[1]})
	invokeOK(t, reg, "ui_select", automation.Args{"target": "modal.newTask.assignee", "value": "王工"})
	invokeOK(t, reg, "ui_select", automation.Args{"target": "modal.newTask.priority", "value": "高"})
	state = stateOf(t, reg)
	if state.NewTaskModal == nil || state.NewTaskModal.Title != "自动化验收任务" || state.NewTaskModal.Due != "2027-01-15" ||
		state.NewTaskModal.Project != app.projects[1] || state.NewTaskModal.Assignee != "王工" || state.NewTaskModal.Priority != "高" {
		t.Fatalf("填表后的对话框状态异常：%+v", state.NewTaskModal)
	}
	res = invokeOK(t, reg, "ui_click", automation.Args{"target": "modal.newTask.ok"})
	if app.Host().ModalCount() != 0 || len(app.tasks) != beforeTasks+1 {
		t.Fatalf("提交后对话框应关闭并新增任务：modal=%d tasks=%d", app.Host().ModalCount(), len(app.tasks))
	}
	var created struct {
		Created bool    `json:"created"`
		Task    taskDTO `json:"task"`
	}
	if err := automation.DecodeData(res.Data, &created); err != nil {
		t.Fatalf("解析创建结果失败：%v", err)
	}
	if !created.Created || created.Task.ID != "t11" || created.Task.Title != "自动化验收任务" ||
		created.Task.Project != app.projects[1] || created.Task.Assignee != "王工" ||
		created.Task.Due != "2027-01-15" || created.Task.Priority != "高" || created.Task.Status != StatusTodo {
		t.Fatalf("创建结果异常：%+v", created)
	}
	task := app.tasks[0]
	if task.ID != "t11" || task.Title != "自动化验收任务" || task.Project != app.projects[1] ||
		task.Assignee != "王工" || task.Due != "2027-01-15" || task.Priority != "高" || task.Status != StatusTodo {
		t.Fatalf("新增任务写入异常：%+v", task)
	}
	if app.nextTaskID != 12 {
		t.Fatalf("nextTaskID 应递增为 12，实际 %d", app.nextTaskID)
	}
	state = stateOf(t, reg)
	if state.TaskCount != 11 || state.NewTaskModal != nil || state.Overlays.Modals != 0 {
		t.Fatalf("提交后的业务状态异常：taskCount=%d modal=%v overlays=%+v", state.TaskCount, state.NewTaskModal, state.Overlays)
	}
	if _, ok := findNode(snapshotOf(t, reg).Nodes, "modal.newTask.title"); ok {
		t.Fatal("对话框关闭后快照不应再包含 modal.newTask.title")
	}
	if _, ok := findNode(snapshotOf(t, reg).Nodes, "task.t11.complete"); !ok {
		t.Fatal("新任务应出现在看板语义节点中")
	}

	// 6) 完成任务与恢复待办
	doneBefore := state.CompletedCount
	res = invokeOK(t, reg, "ui_click", automation.Args{"target": "task.t11.complete"})
	if res.StateVersion != reg.Version() {
		t.Fatalf("事件应记录最新版本：%+v version=%d", res, reg.Version())
	}
	state = stateOf(t, reg)
	if state.CompletedCount != doneBefore+1 || state.Tasks[0].Status != StatusDone || !strings.HasPrefix(state.Tasks[0].EffectiveStatus, StatusDone) {
		t.Fatalf("完成任务后状态异常：completed=%d task=%+v", state.CompletedCount, state.Tasks[0])
	}
	invokeOK(t, reg, "ui_click", automation.Args{"target": "task.t11.complete"})
	state = stateOf(t, reg)
	if state.CompletedCount != doneBefore || state.Tasks[0].Status != StatusTodo {
		t.Fatalf("恢复待办后状态异常：completed=%d task=%+v", state.CompletedCount, state.Tasks[0])
	}

	// 7) 主题切换
	res = invokeOK(t, reg, "ui_set_theme", automation.Args{"mode": "dark"})
	if app.Variant() != fyneTheme.VariantDark || app.ThemeMode() != "dark" || res.StateVersion != reg.Version() {
		t.Fatalf("切到深色后状态异常：variant=%v mode=%q res=%+v", app.Variant(), app.ThemeMode(), res)
	}
	snap = snapshotOf(t, reg)
	if snap.Theme != "dark" || snap.ThemeMode != "dark" {
		t.Fatalf("深色快照主题异常：%+v", snap)
	}
	invokeOK(t, reg, "ui_set_theme", automation.Args{"mode": "light"})
	if app.Variant() != fyneTheme.VariantLight || app.ThemeMode() != "light" {
		t.Fatalf("切回浅色失败：variant=%v mode=%q", app.Variant(), app.ThemeMode())
	}

	// 8) trace 完整记录命令与来源
	events := reg.Trace().All()
	if len(events) < 10 {
		t.Fatalf("trace 事件过少：%d", len(events))
	}
	foundCreate := false
	for _, ev := range events {
		if ev.Source != "test" {
			t.Fatalf("事件来源应为 test，实际 %+v", ev)
		}
		if ev.Command == "ui_click" && ev.Target == "modal.newTask.ok" && ev.OK && ev.StateVersion == 11 {
			foundCreate = true
		}
	}
	if !foundCreate {
		t.Fatal("trace 应记录创建任务的成功点击事件")
	}
}

func TestAutomationInvalidInputsAndModalEdges(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	reg := app.Automation()
	version := reg.Version()

	// 非法页面/主题/节点都不改状态版本
	invokeFail(t, reg, "ui_open_page", automation.Args{"key": "nope"}, "PAGE_NOT_FOUND")
	invokeFail(t, reg, "ui_open_page", nil, "INVALID_PARAMS")
	invokeFail(t, reg, "ui_set_theme", automation.Args{"mode": "blue"}, "INVALID_OPTION")
	invokeFail(t, reg, "ui_click", automation.Args{"target": "modal.newTask.ok"}, "NODE_NOT_FOUND")
	invokeFail(t, reg, "ui_click", automation.Args{"target": "nope"}, "NODE_NOT_FOUND")
	invokeFail(t, reg, "ui_click", nil, "INVALID_PARAMS")
	if reg.Version() != version || app.Active() != "kanban" || app.ThemeMode() != "light" {
		t.Fatalf("非法输入后状态不应变化：version %d->%d active=%q mode=%q", version, reg.Version(), app.Active(), app.ThemeMode())
	}

	// 节点存在但动作不匹配
	invokeOK(t, reg, "ui_open_page", automation.Args{"key": "tasks"})
	version = reg.Version()
	invokeFail(t, reg, "ui_click", automation.Args{"target": "tasks.search"}, "ACTION_NOT_SUPPORTED")
	invokeFail(t, reg, "ui_set_text", automation.Args{"target": "tasks.filter", "value": "x"}, "ACTION_NOT_SUPPORTED")
	invokeFail(t, reg, "ui_set_text", automation.Args{"target": "tasks.search", "value": 123}, "INVALID_PARAMS")
	invokeFail(t, reg, "ui_select", automation.Args{"target": "tasks.filter", "value": "未知状态"}, "INVALID_OPTION")
	if reg.Version() != version || app.query != "" || app.statusFilter != "全部" {
		t.Fatalf("动作不匹配/非法选项后状态不应变化：version %d->%d query=%q filter=%q", version, reg.Version(), app.query, app.statusFilter)
	}

	// 对话框校验与选项边界
	invokeOK(t, reg, "ui_click", automation.Args{"target": "tasks.newTask"})
	if app.Host().ModalCount() != 1 {
		t.Fatal("tasks.newTask 应打开新建任务对话框")
	}
	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.title", "value": "边界测试任务"})
	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.due", "value": "2027/01/10"})
	version = reg.Version()
	beforeTasks := len(app.tasks)
	invokeFail(t, reg, "ui_click", automation.Args{"target": "modal.newTask.ok"}, "VALIDATION_FAILED")
	if reg.Version() != version || len(app.tasks) != beforeTasks || app.Host().ModalCount() != 1 {
		t.Fatalf("非法日期校验失败后状态不应变化：version=%d tasks=%d modal=%d", reg.Version(), len(app.tasks), app.Host().ModalCount())
	}
	state := stateOf(t, reg)
	oldProject := state.NewTaskModal.Project
	oldAssignee := state.NewTaskModal.Assignee
	oldPriority := state.NewTaskModal.Priority
	invokeFail(t, reg, "ui_select", automation.Args{"target": "modal.newTask.project", "value": "不存在项目"}, "INVALID_OPTION")
	invokeFail(t, reg, "ui_select", automation.Args{"target": "modal.newTask.assignee", "value": "不存在成员"}, "INVALID_OPTION")
	invokeFail(t, reg, "ui_select", automation.Args{"target": "modal.newTask.priority", "value": "紧急"}, "INVALID_OPTION")
	state = stateOf(t, reg)
	if state.NewTaskModal.Project != oldProject || state.NewTaskModal.Assignee != oldAssignee || state.NewTaskModal.Priority != oldPriority {
		t.Fatalf("非法选项不应修改对话框值：%+v", state.NewTaskModal)
	}
	invokeOK(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.due", "value": "2027-01-10"})

	// 取消应关闭对话框并清理句柄
	invokeOK(t, reg, "ui_click", automation.Args{"target": "modal.newTask.cancel"})
	if app.Host().ModalCount() != 0 || app.newTaskDlg != nil || len(app.tasks) != beforeTasks {
		t.Fatalf("取消后状态异常：modal=%d dlg=%v tasks=%d", app.Host().ModalCount(), app.newTaskDlg, len(app.tasks))
	}
	invokeFail(t, reg, "ui_click", automation.Args{"target": "modal.newTask.cancel"}, "NODE_NOT_FOUND")
	invokeFail(t, reg, "ui_set_text", automation.Args{"target": "modal.newTask.title", "value": "x"}, "NODE_NOT_FOUND")

	// 设置页节点
	invokeOK(t, reg, "ui_open_page", automation.Args{"key": "settings"})
	snap := snapshotOf(t, reg)
	if n, ok := findNode(snap.Nodes, "settings.theme"); !ok || n.Value != "light" || len(n.Options) != 3 {
		t.Fatalf("settings.theme 节点异常：%+v", n)
	}
	if n, ok := findNode(snap.Nodes, "settings.showDone"); !ok || n.Value != true {
		t.Fatalf("settings.showDone 节点异常：%+v", n)
	}
	invokeOK(t, reg, "ui_select", automation.Args{"target": "settings.theme", "value": "dark"})
	if app.ThemeMode() != "dark" || app.Variant() != fyneTheme.VariantDark {
		t.Fatalf("settings.theme 切深色失败：%q %v", app.ThemeMode(), app.Variant())
	}
	invokeFail(t, reg, "ui_select", automation.Args{"target": "settings.theme", "value": "sepia"}, "INVALID_OPTION")
	invokeOK(t, reg, "ui_select", automation.Args{"target": "settings.showDone", "value": "false"})
	if app.showDone || stateOf(t, reg).Filter.ShowDone {
		t.Fatal("settings.showDone=false 应关闭已完成列")
	}
	invokeFail(t, reg, "ui_select", automation.Args{"target": "settings.showDone", "value": "yes"}, "INVALID_OPTION")
	snap = snapshotOf(t, reg)
	if n, _ := findNode(snap.Nodes, "settings.showDone"); n.Value != false {
		t.Fatalf("settings.showDone 快照应更新为 false：%+v", n)
	}

	// 顶栏动作
	invokeOK(t, reg, "ui_click", automation.Args{"target": "titlebar.toggle_theme"})
	if app.ThemeMode() != "light" {
		t.Fatalf("titlebar.toggle_theme 应切回浅色，实际 %q", app.ThemeMode())
	}
	invokeOK(t, reg, "ui_click", automation.Args{"target": "titlebar.toggle_sidebar"})
	if !app.SidebarHidden() {
		t.Fatal("titlebar.toggle_sidebar 应折叠侧栏")
	}
	invokeOK(t, reg, "ui_click", automation.Args{"target": "titlebar.toggle_sidebar"})
	if app.SidebarHidden() {
		t.Fatal("再次点击应展开侧栏")
	}
	invokeOK(t, reg, "ui_click", automation.Args{"target": "titlebar.search"})
	if app.Active() != "tasks" {
		t.Fatalf("titlebar.search 应切到任务列表，实际 %q", app.Active())
	}

	// 删除任务仅打开确认框，不直接删除
	before := len(app.tasks)
	invokeOK(t, reg, "ui_click", automation.Args{"target": "nav.kanban"})
	invokeOK(t, reg, "ui_click", automation.Args{"target": "task.t1.delete"})
	if app.Host().ModalCount() != 1 || len(app.tasks) != before {
		t.Fatalf("删除按钮应只打开确认框：modal=%d tasks=%d", app.Host().ModalCount(), len(app.tasks))
	}
	app.Host().CloseModals()
	if app.Host().ModalCount() != 0 || len(app.tasks) != before {
		t.Fatalf("关闭确认框后任务数不应变化：modal=%d tasks=%d", app.Host().ModalCount(), len(app.tasks))
	}
}

func TestAutomationHTTPBridgeAndDebugBundle(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	reg := app.Automation()
	srv, err := automation.Serve(automation.ServeOptions{
		Registry: reg,
		Addr:     "127.0.0.1:0",
		Version:  "test",
		Invoke:   func(fn func()) { fyne.DoAndWait(fn) },
	})
	if err != nil {
		t.Fatalf("启动自动化服务失败：%v", err)
	}
	defer srv.Close()
	client := automation.NewClient(srv.Endpoint())
	ctx := context.Background()
	if err := client.Health(ctx); err != nil {
		t.Fatalf("健康检查失败：%v", err)
	}
	cmds, err := client.ListCommands(ctx)
	if err != nil {
		t.Fatalf("读取命令列表失败：%v", err)
	}
	names := map[string]bool{}
	for _, c := range cmds {
		names[c.Name] = true
	}
	for _, name := range []string{
		"ui_list_pages", "ui_open_page", "ui_set_theme", "ui_snapshot", "ui_get_state",
		"ui_click", "ui_set_text", "ui_select", "ui_screenshot", "trace_export",
	} {
		if !names[name] {
			t.Fatalf("命令列表缺少 %s：%+v", name, names)
		}
	}

	res, err := client.Invoke(ctx, "ui_open_page", automation.Args{"key": "settings"})
	if err != nil || !res.OK || res.StateVersion != 1 || app.Active() != "settings" {
		t.Fatalf("HTTP ui_open_page 失败：res=%+v err=%v active=%q", res, err, app.Active())
	}
	res, err = client.Invoke(ctx, "ui_snapshot", nil)
	if err != nil || !res.OK {
		t.Fatalf("HTTP ui_snapshot 失败：res=%+v err=%v", res, err)
	}
	var snap automation.Snapshot
	if err := automation.DecodeData(res.Data, &snap); err != nil || snap.Page != "settings" {
		t.Fatalf("HTTP 快照异常：%+v err=%v", snap, err)
	}
	if _, ok := findNode(snap.Nodes, "settings.theme"); !ok {
		t.Fatal("HTTP 快照缺少 settings.theme")
	}
	// 业务失败通过 result.ok=false 传递
	res, err = client.Invoke(ctx, "ui_set_text", automation.Args{"target": "tasks.search", "value": "x"})
	if err != nil {
		t.Fatalf("业务失败不应是传输错误：%v", err)
	}
	if res.OK || res.Error == nil || res.Error.Code != "NODE_NOT_FOUND" {
		t.Fatalf("HTTP 业务失败结果异常：%+v", res)
	}

	// 截图通过 HTTP 返回可用 PNG
	res, err = client.Invoke(ctx, "ui_screenshot", nil)
	if err != nil || !res.OK {
		t.Fatalf("HTTP ui_screenshot 失败：res=%+v err=%v", res, err)
	}
	var shot screenshotDTO
	if err := automation.DecodeData(res.Data, &shot); err != nil {
		t.Fatalf("解析截图结果失败：%v", err)
	}
	pngBytes, err := base64.StdEncoding.DecodeString(shot.Base64)
	if err != nil || len(pngBytes) == 0 || !bytes.HasPrefix(pngBytes, []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatalf("截图数据不是有效 PNG：len=%d err=%v", len(pngBytes), err)
	}
	if shot.MimeType != "image/png" || shot.Width != 1280 || shot.Height != 800 || shot.Size != len(pngBytes) {
		t.Fatalf("截图元数据异常：%+v len=%d", shot, len(pngBytes))
	}

	// 导出调试追踪包
	exportDir := t.TempDir()
	res, err = client.Invoke(ctx, "trace_export", automation.Args{"dir": exportDir, "includeScreenshot": true})
	if err != nil || !res.OK {
		t.Fatalf("trace_export 失败：res=%+v err=%v", res, err)
	}
	var exported struct {
		Path       string   `json:"path"`
		Entries    []string `json:"entries"`
		EventCount int      `json:"eventCount"`
		Screenshot bool     `json:"screenshot"`
		SizeBytes  int64    `json:"sizeBytes"`
	}
	if err := automation.DecodeData(res.Data, &exported); err != nil {
		t.Fatalf("解析 trace_export 结果失败：%v", err)
	}
	if filepath.Dir(exported.Path) != exportDir || !exported.Screenshot || exported.EventCount < 4 || exported.SizeBytes <= 0 {
		t.Fatalf("trace_export 结果异常：%+v", exported)
	}
	zr, err := zip.OpenReader(exported.Path)
	if err != nil {
		t.Fatalf("打开追踪包失败：%v", err)
	}
	defer zr.Close()
	fileEntries := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("打开 zip 条目 %s 失败：%v", f.Name, err)
		}
		data, _ := io.ReadAll(rc)
		_ = rc.Close()
		fileEntries[f.Name] = data
	}
	for _, name := range []string{"meta.json", "state.json", "trace.jsonl", "screenshot.png"} {
		if len(fileEntries[name]) == 0 {
			t.Fatalf("追踪包缺少非空条目 %s，实际：%v", name, fileEntries)
		}
	}
	if !bytes.HasPrefix(fileEntries["screenshot.png"], []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatal("追踪包内 screenshot.png 不是有效 PNG")
	}
	traceText := string(fileEntries["trace.jsonl"])
	for _, want := range []string{`"command":"ui_open_page"`, `"command":"ui_snapshot"`, `"command":"ui_screenshot"`, `"source":"http"`} {
		if !strings.Contains(traceText, want) {
			t.Fatalf("追踪包 trace.jsonl 缺少 %s：%s", want, traceText)
		}
	}
	if strings.Contains(traceText, `"command":"trace_export"`) {
		t.Fatal("追踪包事件应截取到导出命令执行前")
	}
}

func TestAutomationNoCanvasHandling(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	reg := app.Automation()
	// 没有窗口/画布时截图返回明确错误，且不改变状态版本
	version := reg.Version()
	invokeFail(t, reg, "ui_screenshot", nil, "NO_CANVAS")
	if reg.Version() != version {
		t.Fatalf("截图失败不应改变状态版本：%d->%d", version, reg.Version())
	}
	// trace_export 在无画布时仍可导出，只是跳过截图
	dir := t.TempDir()
	res := invokeOK(t, reg, "trace_export", automation.Args{"dir": dir, "includeScreenshot": true})
	var exported struct {
		Path       string   `json:"path"`
		Entries    []string `json:"entries"`
		Screenshot bool     `json:"screenshot"`
	}
	if err := automation.DecodeData(res.Data, &exported); err != nil {
		t.Fatalf("解析导出结果失败：%v", err)
	}
	if exported.Screenshot || len(exported.Entries) != 3 {
		t.Fatalf("无画布导出结果异常：%+v", exported)
	}
	if _, err := os.Stat(exported.Path); err != nil {
		t.Fatalf("追踪包应存在：%v", err)
	}
}
