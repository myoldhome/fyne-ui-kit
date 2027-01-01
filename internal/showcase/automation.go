package showcase

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"os"
	"reflect"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	fyneTheme "fyne.io/fyne/v2/theme"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	"github.com/myoldhome/fyne-ui-kit/internal/automation"
)

var taskPriorityValues = []string{"低", "中", "高"}

func taskPriorities() []string { return append([]string(nil), taskPriorityValues...) }

// newTaskDialog 保存新建任务对话框的句柄，使语义命令与真实按钮共享同一套控件和校验。
type newTaskDialog struct {
	modal       *fyneui.Modal
	titleIn     *fyneui.Input
	projectSel  *fyneui.Select
	assigneeSel *fyneui.Select
	dueIn       *fyneui.Input
	prioritySeg *fyneui.Segmented
	validate    func() bool
	submit      func()
}

func isKnownPage(key string) bool {
	for _, p := range Pages {
		if p.Key == key {
			return true
		}
	}
	return false
}

func pageLabelFor(active string) string {
	if strings.HasPrefix(active, "project:") {
		return "任务列表"
	}
	for _, p := range Pages {
		if p.Key == active {
			if p.Label != "" {
				return p.Label
			}
			return p.Key
		}
	}
	return active
}

func isTasksPage(active string) bool {
	return active == "tasks" || strings.HasPrefix(active, "project:")
}

func variantName(v fyne.ThemeVariant) string {
	if v == fyneTheme.VariantDark {
		return "dark"
	}
	return "light"
}

func (a *App) stateVersion() uint64 {
	if a == nil || a.automation == nil {
		return 0
	}
	return a.automation.Version()
}

func objectSchema(props map[string]any, required ...string) map[string]any {
	schema := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func stringProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func enumProp(desc string, values ...string) map[string]any {
	return map[string]any{"type": "string", "description": desc, "enum": values}
}

// newAutomationRegistry 注册 Showcase 的语义命令。
// 所有命令与 UI 共享 App 的状态与渲染函数，不依赖屏幕坐标。
func (a *App) newAutomationRegistry() *automation.Registry {
	reg := automation.NewRegistry()
	add := func(cmd automation.Command) {
		if err := reg.Register(cmd); err != nil {
			panic(err)
		}
	}
	add(automation.Command{
		Name:        "ui_list_pages",
		Description: "列出 Showcase 的全部可导航页面、当前页、主题与页面数量。",
		InputSchema: objectSchema(map[string]any{}),
		Handler:     a.cmdListPages,
	})
	add(automation.Command{
		Name:        "ui_open_page",
		Description: "切换到指定页面（按页面 key，例如 kanban、tasks、settings）；不存在的 key 返回 PAGE_NOT_FOUND。",
		Mutating:    true,
		InputSchema: objectSchema(map[string]any{
			"key": stringProp("目标页面 key，完整列表可用 ui_list_pages 获取"),
		}, "key"),
		Handler: a.cmdOpenPage,
	})
	add(automation.Command{
		Name:        "ui_set_theme",
		Description: "设置主题模式：light（浅色）/ dark（深色）/ system（跟随系统）。",
		Mutating:    true,
		InputSchema: objectSchema(map[string]any{
			"mode": enumProp("主题模式", "light", "dark", "system"),
		}, "mode"),
		Handler: a.cmdSetTheme,
	})
	add(automation.Command{
		Name:        "ui_snapshot",
		Description: "获取当前界面的语义快照：页面、主题、浮层数量与带稳定 ID 的可交互节点（导航、按钮、输入框、下拉等）。",
		InputSchema: objectSchema(map[string]any{}),
		Handler:     a.cmdSnapshot,
	})
	add(automation.Command{
		Name:        "ui_get_state",
		Description: "读取应用业务状态：当前页、主题、任务/成员/项目统计与明细、筛选条件、新建任务对话框内容及浮层状态。",
		InputSchema: objectSchema(map[string]any{}),
		Handler:     a.cmdGetState,
	})
	add(automation.Command{
		Name:        "ui_click",
		Description: "点击语义节点（例如 nav.settings、kanban.newTask、task.t1.complete、modal.newTask.ok）；节点必须存在于当前 ui_snapshot 中。",
		Mutating:    true,
		InputSchema: objectSchema(map[string]any{
			"target": stringProp("语义节点 ID"),
		}, "target"),
		Handler: a.cmdClick,
	})
	add(automation.Command{
		Name:        "ui_set_text",
		Description: "设置当前文本输入节点（如 tasks.search、modal.newTask.title、modal.newTask.due）的值，不依赖键盘事件。",
		Mutating:    true,
		InputSchema: objectSchema(map[string]any{
			"target": stringProp("语义节点 ID"),
			"value":  stringProp("要写入的文本"),
		}, "target", "value"),
		Handler: a.cmdSetText,
	})
	add(automation.Command{
		Name:        "ui_select",
		Description: "设置选择类节点的值（如 tasks.filter、settings.theme、settings.showDone、modal.newTask.project/assignee/priority）。",
		Mutating:    true,
		InputSchema: objectSchema(map[string]any{
			"target": stringProp("语义节点 ID"),
			"value":  stringProp("目标选项值"),
		}, "target", "value"),
		Handler: a.cmdSelect,
	})
	add(automation.Command{
		Name:        "ui_screenshot",
		Description: "截取当前窗口画布，返回 PNG 的 base64 数据与宽高（用于视觉取证，不作为主操作链路）。",
		InputSchema: objectSchema(map[string]any{}),
		Handler:     a.cmdScreenshot,
	})
	add(automation.Command{
		Name:        "trace_export",
		Description: "导出调试追踪包 zip（meta.json、state.json、trace.jsonl 及可用的 screenshot.png），返回文件路径与条目列表。",
		InputSchema: objectSchema(map[string]any{
			"dir":               stringProp("可选导出目录；缺省使用用户缓存目录下的 fyne-ui-kit/traces"),
			"includeScreenshot": map[string]any{"type": "boolean", "description": "是否附带当前画布截图，默认 true"},
		}),
		Handler: a.cmdTraceExport,
	})
	reg.SetBaselineHooks(a.captureAutomationBaseline, a.restoreAutomationBaseline)
	if err := automation.RegisterSessionCommands(reg); err != nil {
		panic(err)
	}
	return reg
}

// automationBaseline 是录制开始时保存的界面基线，用于回放前把应用恢复到录制起点。
type automationBaseline struct {
	ActivePage    string           `json:"activePage"`
	ThemeMode     string           `json:"themeMode"`
	SidebarHidden bool             `json:"sidebarHidden"`
	ShowDone      bool             `json:"showDone"`
	FilterProject string           `json:"filterProject,omitempty"`
	StatusFilter  string           `json:"statusFilter"`
	Query         string           `json:"query"`
	Tasks         []Task           `json:"tasks"`
	NextTaskID    int              `json:"nextTaskId"`
	NewTaskModal  *newTaskStateDTO `json:"newTaskModal,omitempty"`
}

func (a *App) captureAutomationBaseline() any {
	b := automationBaseline{
		ActivePage:    a.active,
		ThemeMode:     a.themeMode,
		SidebarHidden: a.sidebarHidden,
		ShowDone:      a.showDone,
		FilterProject: a.filterProject,
		StatusFilter:  a.statusFilter,
		Query:         a.query,
		Tasks:         append([]Task(nil), a.tasks...),
		NextTaskID:    a.nextTaskID,
	}
	if d := a.activeNewTaskDialog(); d != nil {
		b.NewTaskModal = &newTaskStateDTO{
			Open:     true,
			Title:    d.titleIn.Text(),
			Project:  d.projectSel.Selected(),
			Assignee: d.assigneeSel.Selected(),
			Due:      d.dueIn.Text(),
			Priority: taskPriorityValues[d.prioritySeg.Selected()%len(taskPriorityValues)],
		}
	}
	return b
}

func (a *App) restoreAutomationBaseline(raw json.RawMessage) error {
	var b automationBaseline
	if err := json.Unmarshal(raw, &b); err != nil {
		return err
	}
	if a.host != nil {
		a.host.CloseModals()
	}
	a.newTaskDlg = nil

	a.tasks = append([]Task(nil), b.Tasks...)
	a.nextTaskID = b.NextTaskID
	if a.nextTaskID < len(a.tasks)+1 {
		a.nextTaskID = len(a.tasks) + 1
	}
	a.showDone = b.ShowDone
	a.statusFilter = b.StatusFilter
	if indexOfString(taskStatusOptions, a.statusFilter) < 0 {
		a.statusFilter = "全部"
	}
	a.query = b.Query
	a.filterProject = b.FilterProject

	switch b.ThemeMode {
	case "light", "dark", "system":
		a.SetThemeMode(b.ThemeMode)
	default:
		a.SetThemeMode("light")
	}

	a.sidebarHidden = b.SidebarHidden
	if a.sidebar != nil {
		if a.sidebarHidden {
			a.sidebar.Hide()
		} else {
			a.sidebar.Show()
		}
	}

	active := b.ActivePage
	if strings.HasPrefix(active, "project:") {
		name := strings.TrimPrefix(active, "project:")
		if indexOfString(a.projects, name) < 0 {
			active = "tasks"
		} else {
			a.filterProject = name
		}
	} else if !isKnownPage(active) {
		active = "kanban"
	}
	a.active = active
	a.tasksView.syncFilter()
	a.render()
	a.resetScrollTop()

	if b.NewTaskModal != nil && b.NewTaskModal.Open {
		a.OpenNewTask()
		if d := a.activeNewTaskDialog(); d != nil {
			d.titleIn.SetText(b.NewTaskModal.Title)
			d.dueIn.SetText(b.NewTaskModal.Due)
			if indexOfString(a.projects, b.NewTaskModal.Project) >= 0 {
				d.projectSel.SetValue(b.NewTaskModal.Project)
			}
			if indexOfString(a.memberNames(), b.NewTaskModal.Assignee) >= 0 {
				d.assigneeSel.SetValue(b.NewTaskModal.Assignee)
			}
			if idx := indexOfString(taskPriorityValues, b.NewTaskModal.Priority); idx >= 0 {
				d.prioritySeg.SetSelected(idx)
			}
		}
	}
	return nil
}

// ── 命令处理函数 ────────────────────────────────────────────────────

func (a *App) cmdListPages(_ context.Context, _ automation.Args) (any, error) {
	type pageEntry struct {
		Key    string `json:"key"`
		Label  string `json:"label"`
		Title  string `json:"title"`
		Desc   string `json:"desc,omitempty"`
		Active bool   `json:"active"`
	}
	pages := make([]pageEntry, 0, len(Pages))
	for _, p := range Pages {
		pages = append(pages, pageEntry{
			Key:    p.Key,
			Label:  p.Label,
			Title:  p.Title,
			Desc:   p.Desc,
			Active: p.Key == a.active,
		})
	}
	return map[string]any{
		"active":      a.active,
		"activeLabel": pageLabelFor(a.active),
		"theme":       variantName(a.variant),
		"themeMode":   a.themeMode,
		"pages":       pages,
	}, nil
}

func (a *App) cmdOpenPage(_ context.Context, args automation.Args) (any, error) {
	key, err := args.String("key")
	if err != nil {
		return nil, err
	}
	key = strings.TrimSpace(key)
	if !isKnownPage(key) {
		return nil, automation.Errorf("PAGE_NOT_FOUND", "未知页面 %q", key)
	}
	before := a.active
	a.SetPage(key)
	return map[string]any{
		"active":      a.active,
		"activeLabel": pageLabelFor(a.active),
		"changed":     before != a.active,
	}, nil
}

func (a *App) cmdSetTheme(_ context.Context, args automation.Args) (any, error) {
	mode, err := args.String("mode")
	if err != nil {
		return nil, err
	}
	mode = strings.ToLower(strings.TrimSpace(mode))
	switch mode {
	case "light", "dark", "system":
	default:
		return nil, automation.Errorf("INVALID_OPTION", "主题模式 %q 无效，可选 light/dark/system", mode)
	}
	a.SetThemeMode(mode)
	return map[string]any{
		"themeMode": a.themeMode,
		"theme":     variantName(a.variant),
	}, nil
}

func (a *App) cmdSnapshot(_ context.Context, _ automation.Args) (any, error) {
	return a.snapshot(), nil
}

func (a *App) cmdGetState(_ context.Context, _ automation.Args) (any, error) {
	return a.stateSummary(), nil
}

func (a *App) cmdClick(_ context.Context, args automation.Args) (any, error) {
	target, err := args.String("target")
	if err != nil {
		return nil, err
	}
	return a.clickNode(target)
}

func (a *App) cmdSetText(_ context.Context, args automation.Args) (any, error) {
	target, err := args.String("target")
	if err != nil {
		return nil, err
	}
	value, err := args.String("value")
	if err != nil {
		return nil, err
	}
	if err := a.checkNodeAction(target, "set_text"); err != nil {
		return nil, err
	}
	switch target {
	case "modal.newTask.title":
		d := a.activeNewTaskDialog()
		if d == nil {
			return nil, automation.Errorf("NODE_NOT_FOUND", "新建任务对话框未打开")
		}
		d.titleIn.SetText(value)
		return map[string]any{"target": target, "value": d.titleIn.Text()}, nil
	case "modal.newTask.due":
		d := a.activeNewTaskDialog()
		if d == nil {
			return nil, automation.Errorf("NODE_NOT_FOUND", "新建任务对话框未打开")
		}
		d.dueIn.SetText(value)
		return map[string]any{"target": target, "value": d.dueIn.Text()}, nil
	case "tasks.search":
		a.SetQuery(value)
		return map[string]any{"target": target, "value": a.query}, nil
	default:
		return nil, automation.Errorf("NODE_NOT_FOUND", "当前界面不存在可输入节点 %q", target)
	}
}

func (a *App) cmdSelect(_ context.Context, args automation.Args) (any, error) {
	target, err := args.String("target")
	if err != nil {
		return nil, err
	}
	value, err := args.String("value")
	if err != nil {
		return nil, err
	}
	if err := a.checkNodeAction(target, "select"); err != nil {
		return nil, err
	}
	switch target {
	case "modal.newTask.project":
		d := a.activeNewTaskDialog()
		if d == nil {
			return nil, automation.Errorf("NODE_NOT_FOUND", "新建任务对话框未打开")
		}
		if indexOfString(a.projects, value) < 0 {
			return nil, automation.Errorf("INVALID_OPTION", "项目 %q 不在可选项中：%s", value, strings.Join(a.projects, "、"))
		}
		d.projectSel.SetValue(value)
		return map[string]any{"target": target, "value": d.projectSel.Selected()}, nil
	case "modal.newTask.assignee":
		d := a.activeNewTaskDialog()
		if d == nil {
			return nil, automation.Errorf("NODE_NOT_FOUND", "新建任务对话框未打开")
		}
		if indexOfString(a.memberNames(), value) < 0 {
			return nil, automation.Errorf("INVALID_OPTION", "负责人 %q 不在可选项中：%s", value, strings.Join(a.memberNames(), "、"))
		}
		d.assigneeSel.SetValue(value)
		return map[string]any{"target": target, "value": d.assigneeSel.Selected()}, nil
	case "modal.newTask.priority":
		d := a.activeNewTaskDialog()
		if d == nil {
			return nil, automation.Errorf("NODE_NOT_FOUND", "新建任务对话框未打开")
		}
		idx := indexOfString(taskPriorityValues, value)
		if idx < 0 {
			return nil, automation.Errorf("INVALID_OPTION", "优先级 %q 不在可选项中：%s", value, strings.Join(taskPriorityValues, "、"))
		}
		d.prioritySeg.SetSelected(idx)
		return map[string]any{"target": target, "value": taskPriorityValues[d.prioritySeg.Selected()%len(taskPriorityValues)]}, nil
	case "settings.theme":
		value = strings.ToLower(strings.TrimSpace(value))
		switch value {
		case "light", "dark", "system":
		default:
			return nil, automation.Errorf("INVALID_OPTION", "主题模式 %q 无效，可选 light/dark/system", value)
		}
		a.SetThemeMode(value)
		return map[string]any{"target": target, "value": a.themeMode, "theme": variantName(a.variant)}, nil
	case "settings.showDone":
		low := strings.ToLower(strings.TrimSpace(value))
		if low != "true" && low != "false" {
			return nil, automation.Errorf("INVALID_OPTION", "showDone 只接受 true/false，收到 %q", value)
		}
		a.showDone = low == "true"
		a.render()
		return map[string]any{"target": target, "value": a.showDone}, nil
	case "tasks.filter":
		if indexOfString(taskStatusOptions, value) < 0 {
			return nil, automation.Errorf("INVALID_OPTION", "状态筛选 %q 不在可选项中：%s", value, strings.Join(taskStatusOptions, "、"))
		}
		a.SetFilter(value)
		return map[string]any{"target": target, "value": a.statusFilter}, nil
	default:
		return nil, automation.Errorf("NODE_NOT_FOUND", "当前界面不存在选择节点 %q", target)
	}
}

func (a *App) cmdScreenshot(_ context.Context, _ automation.Args) (any, error) {
	shot, _, err := a.captureScreenshot()
	if err != nil {
		return nil, err
	}
	return shot, nil
}

func (a *App) cmdTraceExport(_ context.Context, args automation.Args) (any, error) {
	dir := args.OptionalString("dir", "")
	includeScreenshot := args.Bool("includeScreenshot", true)
	var screenshotPNG []byte
	screenshotIncluded := false
	if includeScreenshot {
		if _, pngBytes, err := a.captureScreenshot(); err == nil {
			screenshotPNG = pngBytes
			screenshotIncluded = true
		}
	}
	events := a.automation.Trace().All()
	state := a.stateSummary()
	meta := map[string]any{
		"app":          "fyne-ui-kit-showcase",
		"page":         a.active,
		"stateVersion": a.stateVersion(),
		"eventCount":   len(events),
	}
	path, err := automation.ExportBundle(dir, meta, state, events, screenshotPNG)
	if err != nil {
		return nil, err
	}
	entries := []string{"meta.json", "state.json", "trace.jsonl"}
	if screenshotIncluded {
		entries = append(entries, "screenshot.png")
	}
	var size int64
	if st, statErr := os.Stat(path); statErr == nil {
		size = st.Size()
	}
	return map[string]any{
		"path":       path,
		"entries":    entries,
		"eventCount": len(events),
		"screenshot": screenshotIncluded,
		"sizeBytes":  size,
	}, nil
}

// ── 语义快照与节点操作 ──────────────────────────────────────────────

func (a *App) snapshot() automation.Snapshot {
	overlays := automation.Overlays{}
	if a.host != nil {
		overlays = automation.Overlays{
			Modals:        a.host.ModalCount(),
			Drawers:       a.host.DrawerCount(),
			Popovers:      a.host.PopoverCount(),
			Notifications: a.host.NotificationCount(),
		}
	}
	return automation.Snapshot{
		Kind:          "fyne-ui-kit/showcase",
		SchemaVersion: automation.SchemaVersion,
		StateVersion:  a.stateVersion(),
		Page:          a.active,
		PageLabel:     pageLabelFor(a.active),
		Theme:         variantName(a.variant),
		ThemeMode:     a.themeMode,
		SidebarHidden: a.sidebarHidden,
		Overlays:      overlays,
		Nodes:         a.semanticNodes(),
		GeneratedAt:   time.Now().Format(time.RFC3339Nano),
	}
}

func (a *App) semanticNodes() []automation.Node {
	nodes := make([]automation.Node, 0, 48)
	for _, p := range Pages {
		nodes = append(nodes, automation.Node{
			ID:      "nav." + p.Key,
			Role:    "nav-item",
			Name:    p.Label,
			Enabled: true,
			Actions: []string{"click"},
			State:   map[string]any{"active": p.Key == a.active},
		})
	}
	nodes = append(nodes,
		automation.Node{
			ID: "titlebar.toggle_sidebar", Role: "button", Name: "折叠/展开侧栏",
			Enabled: true, Actions: []string{"click"},
			State: map[string]any{"hidden": a.sidebarHidden},
		},
		automation.Node{
			ID: "titlebar.search", Role: "button", Name: "搜索任务",
			Enabled: true, Actions: []string{"click"},
		},
		automation.Node{
			ID: "titlebar.toggle_theme", Role: "button", Name: "切换明暗主题",
			Enabled: true, Actions: []string{"click"},
			State: map[string]any{"theme": variantName(a.variant)},
		},
	)

	switch {
	case a.active == "kanban":
		nodes = append(nodes, automation.Node{
			ID: "kanban.newTask", Role: "button", Name: "新建任务",
			Enabled: true, Actions: []string{"click"},
		})
		for _, t := range a.tasks {
			nodes = append(nodes, automation.Node{
				ID: "task." + t.ID, Role: "task-card", Name: t.Title,
				Enabled: true,
				State: map[string]any{
					"id": t.ID, "status": t.Status, "effectiveStatus": a.effectiveStatus(t),
					"project": t.Project, "assignee": t.Assignee, "priority": t.Priority,
					"due": t.Due, "overdue": a.isOverdue(t),
				},
			})
			completeName := "标记完成：" + t.Title
			done := t.Status == StatusDone
			if done {
				completeName = "恢复待办：" + t.Title
			}
			nodes = append(nodes,
				automation.Node{
					ID: "task." + t.ID + ".complete", Role: "button", Name: completeName,
					Enabled: true, Actions: []string{"click"},
					State: map[string]any{"taskId": t.ID, "done": done},
				},
				automation.Node{
					ID: "task." + t.ID + ".delete", Role: "button", Name: "删除任务：" + t.Title,
					Enabled: true, Actions: []string{"click"},
					State: map[string]any{"taskId": t.ID, "danger": true},
				},
			)
		}
	case isTasksPage(a.active):
		nodes = append(nodes,
			automation.Node{
				ID: "tasks.newTask", Role: "button", Name: "新建任务",
				Enabled: true, Actions: []string{"click"},
			},
			automation.Node{
				ID: "tasks.search", Role: "searchbox", Name: "搜索任务",
				Value: a.query, Enabled: true, Actions: []string{"set_text"},
			},
			automation.Node{
				ID: "tasks.filter", Role: "segmented", Name: "状态筛选",
				Value: a.statusFilter, Options: append([]string(nil), taskStatusOptions...),
				Enabled: true, Actions: []string{"select"},
			},
		)
	case a.active == "milestones":
		nodes = append(nodes, automation.Node{
			ID: "milestones.newTask", Role: "button", Name: "新建任务",
			Enabled: true, Actions: []string{"click"},
		})
	case a.active == "settings":
		nodes = append(nodes,
			automation.Node{
				ID: "settings.theme", Role: "select", Name: "主题",
				Value: a.themeMode, Options: []string{"light", "dark", "system"},
				Enabled: true, Actions: []string{"select"},
			},
			automation.Node{
				ID: "settings.showDone", Role: "switch", Name: "看板显示已完成列",
				Value: a.showDone, Options: []string{"true", "false"},
				Enabled: true, Actions: []string{"select"},
			},
			automation.Node{
				ID: "settings.debug", Role: "button", Name: "打开调试面板",
				Enabled: true, Actions: []string{"click"},
				State: map[string]any{"drawerOpen": a.debugDrawer != nil},
			},
			automation.Node{
				ID: "settings.assistant", Role: "button", Name: "打开 AI 助手",
				Enabled: true, Actions: []string{"click"},
				State: map[string]any{"drawerOpen": a.assistantDrawer != nil},
			},
		)
	}

	if d := a.activeNewTaskDialog(); d != nil {
		nodes = append(nodes,
			automation.Node{
				ID: "modal.newTask", Role: "dialog", Name: "新建任务", Enabled: true,
				State: map[string]any{
					"project": d.projectSel.Selected(), "assignee": d.assigneeSel.Selected(),
					"priority": taskPriorityValues[d.prioritySeg.Selected()%len(taskPriorityValues)],
				},
			},
			automation.Node{
				ID: "modal.newTask.title", Role: "textbox", Name: "任务名称",
				Value: d.titleIn.Text(), Enabled: true, Actions: []string{"set_text"},
			},
			automation.Node{
				ID: "modal.newTask.project", Role: "select", Name: "所属项目",
				Value: d.projectSel.Selected(), Options: append([]string(nil), a.projects...),
				Enabled: true, Actions: []string{"select"},
			},
			automation.Node{
				ID: "modal.newTask.assignee", Role: "select", Name: "负责人",
				Value: d.assigneeSel.Selected(), Options: a.memberNames(),
				Enabled: true, Actions: []string{"select"},
			},
			automation.Node{
				ID: "modal.newTask.due", Role: "textbox", Name: "截止日期",
				Value: d.dueIn.Text(), Enabled: true, Actions: []string{"set_text"},
			},
			automation.Node{
				ID: "modal.newTask.priority", Role: "segmented", Name: "优先级",
				Value:   taskPriorityValues[d.prioritySeg.Selected()%len(taskPriorityValues)],
				Options: append([]string(nil), taskPriorityValues...), Enabled: true, Actions: []string{"select"},
			},
			automation.Node{
				ID: "modal.newTask.cancel", Role: "button", Name: "取消",
				Enabled: true, Actions: []string{"click"},
			},
			automation.Node{
				ID: "modal.newTask.ok", Role: "button", Name: "创建任务",
				Enabled: true, Actions: []string{"click"},
			},
		)
	}
	return nodes
}

func (a *App) activeNewTaskDialog() *newTaskDialog {
	if a.newTaskDlg == nil || a.host == nil || a.host.ModalCount() == 0 {
		return nil
	}
	return a.newTaskDlg
}

func (a *App) memberNames() []string {
	out := make([]string, 0, len(a.members))
	for _, m := range a.members {
		out = append(out, m.Name)
	}
	return out
}

func indexOfString(list []string, value string) int {
	for i, s := range list {
		if s == value {
			return i
		}
	}
	return -1
}

func nodeHasAction(n automation.Node, action string) bool {
	for _, act := range n.Actions {
		if act == action {
			return true
		}
	}
	return false
}

func (a *App) checkNodeAction(target, action string) error {
	for _, n := range a.semanticNodes() {
		if n.ID != target {
			continue
		}
		if action != "" && !nodeHasAction(n, action) {
			return automation.Errorf("ACTION_NOT_SUPPORTED", "节点 %q 不支持动作 %q", target, action)
		}
		return nil
	}
	return automation.Errorf("NODE_NOT_FOUND", "当前界面不存在节点 %q", target)
}

func (a *App) clickNode(target string) (any, error) {
	if err := a.checkNodeAction(target, "click"); err != nil {
		return nil, err
	}
	switch {
	case strings.HasPrefix(target, "nav."):
		key := strings.TrimPrefix(target, "nav.")
		if !isKnownPage(key) {
			return nil, automation.Errorf("PAGE_NOT_FOUND", "未知页面 %q", key)
		}
		before := a.active
		a.SetPage(key)
		return map[string]any{"target": target, "active": a.active, "activeLabel": pageLabelFor(a.active), "changed": before != a.active}, nil
	case target == "titlebar.toggle_sidebar":
		a.ToggleSidebar()
		return map[string]any{"target": target, "sidebarHidden": a.sidebarHidden}, nil
	case target == "titlebar.search":
		a.FocusSearch()
		return map[string]any{"target": target, "active": a.active}, nil
	case target == "titlebar.toggle_theme":
		if a.variant == fyneTheme.VariantDark {
			a.SetTheme(fyneTheme.VariantLight)
		} else {
			a.SetTheme(fyneTheme.VariantDark)
		}
		return map[string]any{"target": target, "theme": variantName(a.variant), "themeMode": a.themeMode}, nil
	case target == "kanban.newTask" || target == "tasks.newTask" || target == "milestones.newTask":
		a.OpenNewTask()
		return map[string]any{"target": target, "modalCount": a.host.ModalCount()}, nil
	case target == "settings.debug":
		a.ShowAutomationDrawer()
		return map[string]any{"target": target, "drawerOpen": a.debugDrawer != nil, "drawerCount": a.host.DrawerCount()}, nil
	case target == "settings.assistant":
		a.ShowAssistantDrawer()
		return map[string]any{"target": target, "drawerOpen": a.assistantDrawer != nil, "drawerCount": a.host.DrawerCount()}, nil
	case target == "modal.newTask.cancel":
		d := a.activeNewTaskDialog()
		if d == nil {
			return nil, automation.Errorf("NODE_NOT_FOUND", "新建任务对话框未打开")
		}
		d.modal.Close()
		return map[string]any{"target": target, "closed": true, "modalCount": a.host.ModalCount()}, nil
	case target == "modal.newTask.ok":
		d := a.activeNewTaskDialog()
		if d == nil {
			return nil, automation.Errorf("NODE_NOT_FOUND", "新建任务对话框未打开")
		}
		if !d.validate() {
			return nil, automation.Errorf("VALIDATION_FAILED", "新建任务校验失败：请检查任务名称与截止日期")
		}
		d.submit()
		d.modal.Close()
		created := a.tasks[0]
		return map[string]any{
			"target":     target,
			"created":    true,
			"task":       a.taskDTO(created),
			"modalCount": a.host.ModalCount(),
		}, nil
	case strings.HasPrefix(target, "task.") && strings.HasSuffix(target, ".complete"):
		id := strings.TrimSuffix(strings.TrimPrefix(target, "task."), ".complete")
		a.CompleteTask(id)
		for _, t := range a.tasks {
			if t.ID == id {
				return map[string]any{
					"target":          target,
					"taskId":          id,
					"status":          t.Status,
					"effectiveStatus": a.effectiveStatus(t),
				}, nil
			}
		}
		return nil, automation.Errorf("TASK_NOT_FOUND", "任务 %q 不存在", id)
	case strings.HasPrefix(target, "task.") && strings.HasSuffix(target, ".delete"):
		id := strings.TrimSuffix(strings.TrimPrefix(target, "task."), ".delete")
		a.DeleteTask(id)
		return map[string]any{"target": target, "taskId": id, "confirmOpened": a.host.ModalCount() > 0}, nil
	}
	return nil, automation.Errorf("NODE_NOT_FOUND", "当前界面不存在节点 %q", target)
}

// ── 业务状态与截图 ──────────────────────────────────────────────────

type taskDTO struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Project         string `json:"project"`
	Assignee        string `json:"assignee"`
	Priority        string `json:"priority"`
	Due             string `json:"due"`
	Status          string `json:"status"`
	EffectiveStatus string `json:"effectiveStatus"`
	Overdue         bool   `json:"overdue"`
}

type filterDTO struct {
	Project  string `json:"project"`
	Status   string `json:"status"`
	Query    string `json:"query"`
	ShowDone bool   `json:"showDone"`
}

type newTaskStateDTO struct {
	Open     bool   `json:"open"`
	Title    string `json:"title"`
	Project  string `json:"project"`
	Assignee string `json:"assignee"`
	Due      string `json:"due"`
	Priority string `json:"priority"`
}

type appStateDTO struct {
	StateVersion   uint64              `json:"stateVersion"`
	ActivePage     string              `json:"activePage"`
	PageLabel      string              `json:"pageLabel"`
	Theme          string              `json:"theme"`
	ThemeMode      string              `json:"themeMode"`
	SidebarHidden  bool                `json:"sidebarHidden"`
	PageCount      int                 `json:"pageCount"`
	TaskCount      int                 `json:"taskCount"`
	OpenCount      int                 `json:"openCount"`
	CompletedCount int                 `json:"completedCount"`
	OverdueCount   int                 `json:"overdueCount"`
	Tasks          []taskDTO           `json:"tasks"`
	Projects       []string            `json:"projects"`
	Members        []string            `json:"members"`
	Filter         filterDTO           `json:"filter"`
	Overlays       automation.Overlays `json:"overlays"`
	NewTaskModal   *newTaskStateDTO    `json:"newTaskModal,omitempty"`
}

func (a *App) taskDTO(t Task) taskDTO {
	return taskDTO{
		ID:              t.ID,
		Title:           t.Title,
		Project:         t.Project,
		Assignee:        t.Assignee,
		Priority:        t.Priority,
		Due:             t.Due,
		Status:          t.Status,
		EffectiveStatus: a.effectiveStatus(t),
		Overdue:         a.isOverdue(t),
	}
}

func (a *App) stateSummary() appStateDTO {
	tasks := make([]taskDTO, 0, len(a.tasks))
	overdue := 0
	for _, t := range a.tasks {
		if a.isOverdue(t) {
			overdue++
		}
		tasks = append(tasks, a.taskDTO(t))
	}
	overlays := automation.Overlays{}
	if a.host != nil {
		overlays = automation.Overlays{
			Modals:        a.host.ModalCount(),
			Drawers:       a.host.DrawerCount(),
			Popovers:      a.host.PopoverCount(),
			Notifications: a.host.NotificationCount(),
		}
	}
	state := appStateDTO{
		StateVersion:   a.stateVersion(),
		ActivePage:     a.active,
		PageLabel:      pageLabelFor(a.active),
		Theme:          variantName(a.variant),
		ThemeMode:      a.themeMode,
		SidebarHidden:  a.sidebarHidden,
		PageCount:      len(Pages),
		TaskCount:      len(a.tasks),
		OpenCount:      a.openCount(),
		CompletedCount: a.completedCount(),
		OverdueCount:   overdue,
		Tasks:          tasks,
		Projects:       append([]string(nil), a.projects...),
		Members:        a.memberNames(),
		Filter: filterDTO{
			Project:  a.filterProject,
			Status:   a.statusFilter,
			Query:    a.query,
			ShowDone: a.showDone,
		},
		Overlays: overlays,
	}
	if d := a.activeNewTaskDialog(); d != nil {
		state.NewTaskModal = &newTaskStateDTO{
			Open:     true,
			Title:    d.titleIn.Text(),
			Project:  d.projectSel.Selected(),
			Assignee: d.assigneeSel.Selected(),
			Due:      d.dueIn.Text(),
			Priority: taskPriorityValues[d.prioritySeg.Selected()%len(taskPriorityValues)],
		}
	}
	return state
}

type screenshotDTO struct {
	MimeType string `json:"mimeType"`
	Base64   string `json:"base64"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Size     int    `json:"size"`
}

func (a *App) automationCanvas() fyne.Canvas {
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return nil
	}
	// 逐个窗口核对内容根对象：测试驱动与多窗口场景下 CanvasForObject 可能返回
	// 其他窗口的画布，不能仅凭它判断当前 App 已经有可用画布。
	for _, w := range app.Driver().AllWindows() {
		if w == nil || w.Canvas() == nil || w.Canvas().Content() == nil {
			continue
		}
		if sameCanvasObject(w.Canvas().Content(), a.root) {
			return w.Canvas()
		}
	}
	return nil
}

func sameCanvasObject(a, b fyne.CanvasObject) bool {
	if a == nil || b == nil {
		return false
	}
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	if va.Type() != vb.Type() || !va.Type().Comparable() {
		return false
	}
	return a == b
}

func (a *App) captureScreenshot() (*screenshotDTO, []byte, error) {
	canvas := a.automationCanvas()
	if canvas == nil {
		return nil, nil, automation.Errorf("NO_CANVAS", "当前窗口尚未绑定画布")
	}
	img := canvas.Capture()
	if img == nil {
		return nil, nil, automation.Errorf("CAPTURE_FAILED", "画布截图为空")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, nil, automation.Errorf("CAPTURE_FAILED", "PNG 编码失败：%v", err)
	}
	b := img.Bounds()
	shot := &screenshotDTO{
		MimeType: "image/png",
		Base64:   base64.StdEncoding.EncodeToString(buf.Bytes()),
		Width:    b.Dx(),
		Height:   b.Dy(),
		Size:     buf.Len(),
	}
	return shot, buf.Bytes(), nil
}
