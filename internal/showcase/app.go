// Package showcase 是 fyne-ui-kit 的展示应用（Reims 项目工作台 + 组件库页面），
// 同时供截图脚本与测试复用。
package showcase

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fyneTheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	"github.com/myoldhome/fyne-ui-kit/internal/automation"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// PageInfo 描述一个可导航页面。
type PageInfo struct {
	Key   string
	Label string
	Title string
	Desc  string
}

// ComponentPages 是组件库示例页（侧栏“组件”分组）。
var ComponentPages = []PageInfo{
	{"overview", "组件总览", "组件总览", "Reims 令牌驱动的 Fyne 桌面组件库：单一系统蓝、4px 栅格与桌面工具信息密度。"},
	{"basic", "按钮与标签", "按钮与标签", "按钮、标签、徽标等基础展示组件。"},
	{"notice", "提示与进度", "提示与进度", "警告提示、进度条、加载指示器与空状态。"},
	{"input", "输入与选择", "输入与选择", "输入框、搜索框、数字输入、选择器与日期时间选择。"},
	{"form", "开关与表单", "开关与表单", "分段控件、开关、复选/单选、滑块与带校验的表单。"},
	{"data", "数据展示", "数据展示", "卡片容器与数据表格：固定表头、虚拟滚动、排序与行选择。"},
	{"feedback", "反馈与浮层", "反馈与浮层", "页内对话框、抽屉、确认框、轻提示、通知、气泡卡片与页签。"},
	{"nav", "导航与页面", "导航与页面", "下拉操作菜单、可展开侧边导航、分割线与代码块。"},
	{"advanced", "展示与导航", "展示与导航", "面包屑、步骤条、描述列表、统计数值、环形进度、骨架屏、折叠面板、分页、树、上传、列表、时间轴与结果页。"},
	{"pickers", "选择增强与表单", "选择增强与表单", "多选搜索 Select、AutoComplete、Cascader、TreeSelect、月份/年份/范围 DatePicker、横向/内联 Form 与动态 FormList。"},
	{"tablepro", "高级表格与树", "高级表格与树", "树形 Table、列筛选弹层、列宽拖拽、单元格编辑、汇总行；Tree 半选 / 严格模式 / 搜索 / 懒加载；Upload 取消 / 重试 / 拖放。"},
	{"more", "协作与展示", "协作与展示", "评分 Rate、提及 Mentions、穿梭框 Transfer、水印 Watermark 与二维码 QRCode。"},
	{"extra", "引导与媒体", "引导与媒体", "颜色选择 ColorPicker、日历 Calendar、走马灯 Carousel、锚点 Anchor、图片 Image、悬浮按钮 FloatButton 与漫游引导 Tour。"},
	{"console", "脚本控制台", "脚本控制台", "TaskPanel 任务列表与 LogView 实时日志：运行中、失败、级别过滤/搜索与上拉暂停状态。"},
	{"layout", "布局与国际化", "布局与国际化", "Flex 弹性布局、响应式栅格与布局切换、Splitter 分隔面板、ConfigProvider/locale 国际化，以及 Table 展开行、固定列与列宽持久化。"},
}

// Pages 是全部可导航页（顺序即测试覆盖顺序）。
var Pages = []PageInfo{
	{"kanban", "任务看板", "任务看板", ""},
	{"tasks", "任务列表", "任务列表", ""},
	{"milestones", "里程碑", "里程碑", ""},
	{"members", "成员", "成员", ""},
	ComponentPages[0], ComponentPages[1], ComponentPages[2], ComponentPages[3],
	ComponentPages[4], ComponentPages[5], ComponentPages[6], ComponentPages[7], ComponentPages[8], ComponentPages[9],
	ComponentPages[10], ComponentPages[11], ComponentPages[12], ComponentPages[13],
	ComponentPages[14],
	{"settings", "设置", "设置", ""},
}

// App 是展示应用实例。
type App struct {
	variant   fyne.ThemeVariant
	themeMode string // light / dark / system
	active    string

	host   *fyneui.OverlayHost
	root   *fyne.Container
	body   *fyne.Container
	scroll *container.Scroll
	pages  map[string]fyne.CanvasObject

	sidebar  *sidebar
	titlebar *titlebar
	status   *statusBar

	tasksView *tasksView

	tooltipDemo *fyneui.Tooltip

	// 组件页中的演示锚点与弹层（供截图脚本与测试触发）
	datePickerDemo           *fyneui.DatePicker
	timePickerDemo           *fyneui.TimePicker
	feedbackPopconfirmAnchor fyne.CanvasObject
	feedbackPopoverAnchor    fyne.CanvasObject
	selectDemo               *fyneui.Select
	autoCompleteDemo         *fyneui.AutoComplete
	cascaderDemo             *fyneui.Cascader
	treeSelectDemo           *fyneui.TreeSelect
	monthPickerDemo          *fyneui.DatePicker
	rangePickerDemo          *fyneui.RangePicker
	formListDemo             *fyneui.FormList
	tableProDemo             *fyneui.Table
	treeProDemo              *fyneui.Tree
	dataTableDemo            *fyneui.Table
	rateDemo                 *fyneui.Rate
	mentionsDemo             *fyneui.Mentions
	transferDemo             *fyneui.Transfer
	watermarkDemo            *fyneui.Watermark
	qrDemo                   *fyneui.QRCode
	colorPickerDemo          *fyneui.ColorPicker
	calendarDemo             *fyneui.Calendar
	carouselDemo             *fyneui.Carousel
	anchorDemo               *fyneui.Anchor
	imageDemo                *fyneui.Image
	tourDemo                 *fyneui.Tour

	// 脚本控制台页演示控件（供测试与截图脚本访问）
	consolePanel        *fyneui.TaskPanel
	consoleLog          *fyneui.LogView
	consoleFilterLog    *fyneui.LogView
	consolePausedLog    *fyneui.LogView
	consoleLevelSeg     *fyneui.Segmented
	consoleSearch       *fyneui.SearchBox
	consoleFilterSeg    *fyneui.Segmented
	consoleFilterSearch *fyneui.SearchBox
	consoleTasks        []*fyneui.Task

	// 布局与国际化页演示控件（供测试与截图脚本访问）
	layoutProvider     *fyneui.ConfigProvider
	layoutLocaleSeg    *fyneui.Segmented
	layoutSplitterDemo *fyneui.Splitter
	layoutTableDemo    *fyneui.Table
	layoutEmptyDemo    *fyneui.Empty

	// 工作台数据（内存态）
	tasks         []Task
	members       []Member
	projects      []string
	milestones    []Milestone
	filterProject string
	statusFilter  string
	query         string
	showDone      bool
	sidebarHidden bool
	today         time.Time
	syncAt        time.Time
	nextTaskID    int

	// 自动化命令层、内置 AI 助手与对话框的语义句柄（供测试、MCP Agent 与内置助手复用）。
	automation          *automation.Registry
	newTaskDlg          *newTaskDialog
	debugDrawer         *automationDrawer
	assistantDrawer     *assistantDrawer
	assistantProvider   automation.ChatProvider
	assistantModelLabel string
	assistantConfirm    automation.ConfirmFunc
	invoke              func(func())
	startedAt           time.Time
}

// New 创建展示应用；v 决定强制使用的明暗变体。
func New(v fyne.ThemeVariant) *App {
	a := &App{variant: v, pages: map[string]fyne.CanvasObject{}, invoke: func(fn func()) { fn() }}
	a.startedAt = time.Now()
	if v == fyneTheme.VariantDark {
		a.themeMode = "dark"
	} else {
		a.themeMode = "light"
	}
	if app := fyne.CurrentApp(); app != nil && app.Settings() != nil {
		app.Settings().SetTheme(uikit.Forced(v))
	}
	a.today = dateOnly(time.Now())
	a.syncAt = time.Now()
	a.tasks = seedTasks()
	a.members = seedMembers()
	a.projects = seedProjects()
	a.milestones = seedMilestones()
	a.statusFilter = "全部"
	a.showDone = true
	a.nextTaskID = len(a.tasks) + 1

	for _, p := range ComponentPages {
		switch p.Key {
		case "overview":
			a.pages[p.Key] = buildOverview(a)
		case "basic":
			a.pages[p.Key] = buildBasic(a)
		case "notice":
			a.pages[p.Key] = buildNotice(a)
		case "input":
			a.pages[p.Key] = buildInput(a)
		case "form":
			a.pages[p.Key] = buildForm(a)
		case "data":
			a.pages[p.Key] = buildData(a)
		case "feedback":
			a.pages[p.Key] = buildFeedback(a)
		case "nav":
			a.pages[p.Key] = buildNav(a)
		case "advanced":
			a.pages[p.Key] = buildAdvanced(a)
		case "pickers":
			a.pages[p.Key] = buildPickers(a)
		case "tablepro":
			a.pages[p.Key] = buildTablePro(a)
		case "more":
			a.pages[p.Key] = buildMore(a)
		case "extra":
			a.pages[p.Key] = buildExtra(a)
		case "console":
			a.pages[p.Key] = buildConsole(a)
		case "layout":
			a.pages[p.Key] = buildLayout(a)
		}
	}

	a.titlebar = newTitlebar(a)
	a.sidebar = newSidebar(a)
	a.status = newStatusBar(a)
	a.tasksView = newTasksView(a)
	a.scroll = container.NewScroll(nil)
	// 状态栏放在主滚动区之后：两者区域不重叠，但离屏软件渲染不做嵌套裁剪求交，
	// 让不透明的状态栏最后绘制可避免滚动区里嵌套列表的溢出内容压在状态栏上。
	a.body = container.New(shellLayout{}, a.titlebar, a.sidebar, a.scroll, a.status)
	a.host = fyneui.NewOverlayHost(a.body)
	a.root = container.NewStack(a.host)
	a.SetPage("kanban")
	a.automation = a.newAutomationRegistry()
	return a
}

// Root 返回可放入窗口/测试画布的根对象。
func (a *App) Root() fyne.CanvasObject { return a.root }

// Automation 返回应用的语义命令注册表：UI 外的测试、MCP Agent 与本地 HTTP
// 服务都通过同一套命令操作和观测应用状态。
func (a *App) Automation() *automation.Registry { return a.automation }

// Host 返回页内浮层宿主。
func (a *App) Host() *fyneui.OverlayHost { return a.host }

// Active 返回当前页 key（项目筛选时为 "project:<项目名>"）。
func (a *App) Active() string { return a.active }

// Variant 返回当前生效的明暗变体。
func (a *App) Variant() fyne.ThemeVariant { return a.variant }

// ThemeMode 返回主题模式：light / dark / system。
func (a *App) ThemeMode() string { return a.themeMode }

// PageCount 返回可导航页面数量。
func (a *App) PageCount() int { return len(Pages) }

// SetPage 切换到指定页面；离开项目筛选时清空项目过滤。
func (a *App) SetPage(key string) {
	valid := false
	for _, p := range Pages {
		if p.Key == key {
			valid = true
			break
		}
	}
	if !valid {
		return
	}
	a.active = key
	a.filterProject = ""
	if key == "tasks" {
		a.tasksView.syncFilter()
	}
	a.render()
	a.resetScrollTop()
}

// resetScrollTop 在切换页面后把内容区滚回顶部，避免沿用上一页的滚动偏移。
func (a *App) resetScrollTop() {
	if a.scroll == nil {
		return
	}
	a.scroll.Offset = fyne.NewPos(0, 0)
	a.scroll.Refresh()
}

// SelectProject 按项目过滤并切到任务列表。
func (a *App) SelectProject(name string) {
	found := false
	for _, p := range a.projects {
		if p == name {
			found = true
			break
		}
	}
	if !found {
		return
	}
	a.filterProject = name
	a.active = "project:" + name
	a.statusFilter = "全部"
	a.tasksView.syncFilter()
	a.render()
	a.resetScrollTop()
}

// SetFilter 设置任务列表的状态筛选（测试与外部调用用）。
func (a *App) SetFilter(status string) {
	a.statusFilter = status
	a.tasksView.syncFilter()
	a.render()
}

// SetQuery 设置任务搜索关键字（测试与外部调用用）。
func (a *App) SetQuery(q string) {
	a.query = q
	a.tasksView.syncFilter()
	a.render()
}

// SetTheme 切换浅色/深色并重建当前页。
func (a *App) SetTheme(v fyne.ThemeVariant) {
	a.variant = v
	if v == fyneTheme.VariantDark {
		a.themeMode = "dark"
	} else {
		a.themeMode = "light"
	}
	if app := fyne.CurrentApp(); app != nil && app.Settings() != nil {
		app.Settings().SetTheme(uikit.Forced(v))
	}
	a.tasksView = newTasksView(a)
	a.render()
	canvas.Refresh(a.root)
}

// SetThemeMode 设置 light / dark / system。
func (a *App) SetThemeMode(mode string) {
	switch mode {
	case "light":
		a.SetTheme(fyneTheme.VariantLight)
	case "dark":
		a.SetTheme(fyneTheme.VariantDark)
	case "system":
		a.themeMode = "system"
		if app := fyne.CurrentApp(); app != nil && app.Settings() != nil {
			app.Settings().SetTheme(uikit.New())
			a.variant = app.Settings().ThemeVariant()
		}
		a.tasksView = newTasksView(a)
		a.render()
		canvas.Refresh(a.root)
	}
}

// render 更新外壳状态并刷新当前页内容。
func (a *App) render() {
	a.titlebar.update()
	a.sidebar.update()
	a.status.update()
	a.scroll.Content = a.currentPage()
	a.scroll.Refresh()
	a.root.Refresh()
}

func (a *App) currentPage() fyne.CanvasObject {
	switch {
	case a.active == "kanban":
		return buildKanban(a)
	case a.active == "milestones":
		return buildMilestones(a)
	case a.active == "members":
		return buildMembers(a)
	case a.active == "settings":
		return buildSettings(a)
	case strings.HasPrefix(a.active, "project:"):
		return a.tasksView.Root()
	case a.active == "tasks":
		return a.tasksView.Root()
	}
	if p, ok := a.pages[a.active]; ok {
		return p
	}
	return buildKanban(a)
}

// ToggleSidebar 折叠/展开侧栏。
func (a *App) ToggleSidebar() {
	a.sidebarHidden = !a.sidebarHidden
	if a.sidebarHidden {
		a.sidebar.Hide()
	} else {
		a.sidebar.Show()
	}
	a.body.Refresh()
	a.root.Refresh()
}

// SidebarHidden 返回侧栏是否已折叠。
func (a *App) SidebarHidden() bool { return a.sidebarHidden }

// FocusSearch 切到任务列表并把焦点移到搜索框。
func (a *App) FocusSearch() {
	if a.active != "tasks" && !strings.HasPrefix(a.active, "project:") {
		a.active = "tasks"
		a.filterProject = ""
		a.tasksView.syncFilter()
		a.render()
		a.resetScrollTop()
	}
	a.tasksView.search.Focus()
}

// OpenNewTask 打开“新建任务”对话框。
func (a *App) OpenNewTask() {
	if a.newTaskDlg != nil {
		return
	}
	pal := paletteCurrent()
	titleIn := fyneui.NewInput(fyneui.InputConfig{Placeholder: "例如：整理接口文档目录"})
	projectOpts := make([]fyneui.SelectOption, 0, len(a.projects))
	for _, p := range a.projects {
		projectOpts = append(projectOpts, fyneui.SelectOption{Label: p, Value: p})
	}
	defaultProject := a.filterProject
	if defaultProject == "" {
		defaultProject = a.projects[0]
	}
	projectSel := fyneui.NewSelect(fyneui.SelectConfig{Options: projectOpts, Value: defaultProject})
	memberOpts := make([]fyneui.SelectOption, 0, len(a.members))
	for _, m := range a.members {
		memberOpts = append(memberOpts, fyneui.SelectOption{Label: m.Name, Value: m.Name})
	}
	assigneeSel := fyneui.NewSelect(fyneui.SelectConfig{Options: memberOpts, Value: a.members[0].Name})
	dueIn := fyneui.NewInput(fyneui.InputConfig{Text: a.today.AddDate(0, 0, 7).Format("2006-01-02"), Placeholder: "YYYY-MM-DD"})
	prioritySeg := fyneui.NewSegmented(fyneui.SegmentedConfig{Options: taskPriorities(), Selected: 1, FullWidth: true})
	fieldLabel := func(s string) fyne.CanvasObject {
		return fyneui.Text(s, fyneui.TextSecondary)
	}
	content := fyneui.Col(12,
		fieldLabel("任务名称"), titleIn,
		fyneui.Grid(2, 12,
			fyneui.Col(6, fieldLabel("所属项目"), projectSel),
			fyneui.Col(6, fieldLabel("负责人"), assigneeSel),
		),
		fyneui.Grid(2, 12,
			fyneui.Col(6, fieldLabel("截止日期"), dueIn),
			fyneui.Col(6, fieldLabel("优先级"), prioritySeg),
		),
	)
	_ = pal
	validate := func() bool {
		if strings.TrimSpace(titleIn.Text()) == "" {
			titleIn.SetStatus(fyneui.StatusError)
			a.host.Message(fyneui.MessageConfig{Text: "请输入任务名称", Type: fyneui.StatusError})
			return false
		}
		due := strings.TrimSpace(dueIn.Text())
		if _, err := time.Parse("2006-01-02", due); err != nil {
			dueIn.SetStatus(fyneui.StatusError)
			a.host.Message(fyneui.MessageConfig{Text: "截止日期格式应为 YYYY-MM-DD", Type: fyneui.StatusWarning})
			return false
		}
		return true
	}
	submit := func() {
		prio := taskPriorities()[prioritySeg.Selected()%3]
		task := Task{
			ID:       fmt.Sprintf("t%d", a.nextTaskID),
			Title:    strings.TrimSpace(titleIn.Text()),
			Project:  projectSel.Selected(),
			Assignee: assigneeSel.Selected(),
			Priority: prio,
			Due:      strings.TrimSpace(dueIn.Text()),
			Status:   StatusTodo,
		}
		a.nextTaskID++
		a.tasks = append([]Task{task}, a.tasks...)
		a.syncAt = time.Now()
		a.newTaskDlg = nil
		a.render()
		a.host.Message(fyneui.MessageConfig{Text: "已创建任务「" + task.Title + "」", Type: fyneui.StatusSuccess})
	}
	dlg := &newTaskDialog{
		titleIn:     titleIn,
		projectSel:  projectSel,
		assigneeSel: assigneeSel,
		dueIn:       dueIn,
		prioritySeg: prioritySeg,
		validate:    validate,
		submit:      submit,
	}
	dlg.modal = a.host.ShowModal(fyneui.ModalConfig{
		Title:       "新建任务",
		Description: "任务会出现在所属项目的看板「待办」列。",
		Content:     content,
		Width:       480,
		OKText:      "创建任务",
		Validate:    validate,
		OnOK:        submit,
		OnCancel: func() {
			if a.newTaskDlg == dlg {
				a.newTaskDlg = nil
			}
		},
	})
	a.newTaskDlg = dlg
}

// CompleteTask 切换任务完成/恢复状态。
func (a *App) CompleteTask(id string) {
	for i := range a.tasks {
		if a.tasks[i].ID != id {
			continue
		}
		if a.tasks[i].Status == StatusDone {
			a.tasks[i].Status = StatusTodo
			a.syncAt = time.Now()
			a.render()
			a.host.Message(fyneui.MessageConfig{Text: "已恢复到待办：「" + a.tasks[i].Title + "」", Type: fyneui.StatusSuccess})
		} else {
			a.tasks[i].Status = StatusDone
			a.syncAt = time.Now()
			a.render()
			a.host.Message(fyneui.MessageConfig{Text: "已完成：「" + a.tasks[i].Title + "」", Type: fyneui.StatusSuccess})
		}
		return
	}
}

// DeleteTask 弹出确认框并删除任务。
func (a *App) DeleteTask(id string) {
	var target Task
	found := false
	for _, t := range a.tasks {
		if t.ID == id {
			target = t
			found = true
			break
		}
	}
	if !found {
		return
	}
	a.host.Confirm(fyneui.ConfirmConfig{
		Title:   "删除任务",
		Message: fmt.Sprintf("「%s」删除后无法恢复，所属项目的看板与成员统计会同步更新。", target.Title),
		OKText:  "删除任务",
		Danger:  true,
		OnOK: func() {
			out := a.tasks[:0]
			for _, t := range a.tasks {
				if t.ID != id {
					out = append(out, t)
				}
			}
			a.tasks = out
			a.syncAt = time.Now()
			a.render()
			a.host.Message(fyneui.MessageConfig{Text: "已删除任务「" + target.Title + "」", Type: fyneui.StatusSuccess})
		},
	})
}

// ClearCompleted 清空已完成任务（带确认）。
func (a *App) ClearCompleted() {
	n := a.completedCount()
	msg := fmt.Sprintf("将删除全部 %d 个已完成任务，删除后无法恢复。", n)
	if n == 0 {
		msg = "当前没有已完成任务，无需清空。"
	}
	a.host.ShowModal(fyneui.ModalConfig{
		Title:     "清空已完成任务",
		Content:   fyneui.Text(msg, fyneui.TextSecondary),
		Width:     420,
		OKText:    "清空",
		Danger:    true,
		DisableOK: n == 0,
		OnOK: func() {
			out := a.tasks[:0]
			for _, t := range a.tasks {
				if t.Status != StatusDone {
					out = append(out, t)
				}
			}
			a.tasks = out
			a.syncAt = time.Now()
			a.render()
			a.host.Message(fyneui.MessageConfig{Text: fmt.Sprintf("已清空 %d 个已完成任务", n), Type: fyneui.StatusSuccess})
		},
	})
}

// ExportTasks 把任务清单导出为 JSON 文件到 Downloads（不存在时用用户主目录）。
func (a *App) ExportTasks() {
	data, err := json.MarshalIndent(a.tasks, "", "  ")
	if err != nil {
		a.host.Message(fyneui.MessageConfig{Text: "导出失败：" + err.Error(), Type: fyneui.StatusError})
		return
	}
	dir, err := os.UserHomeDir()
	if err != nil || dir == "" {
		dir = "."
	}
	downloads := filepath.Join(dir, "Downloads")
	if st, statErr := os.Stat(downloads); statErr == nil && st.IsDir() {
		dir = downloads
	}
	name := fmt.Sprintf("tasks-%s.json", a.today.Format("2006-01-02"))
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		a.host.Message(fyneui.MessageConfig{Text: "导出失败：" + err.Error(), Type: fyneui.StatusError})
		return
	}
	a.host.Message(fyneui.MessageConfig{Text: fmt.Sprintf("已导出 %d 个任务到 %s", len(a.tasks), path), Type: fyneui.StatusSuccess})
}

// ShowDemoModal 打开示例对话框。
func (a *App) ShowDemoModal() {
	name := fyneui.NewInput(fyneui.InputConfig{Placeholder: "例如：MES 二期实施"})
	owner := fyneui.NewSelect(fyneui.SelectConfig{
		Options: []fyneui.SelectOption{
			{Label: "林工", Value: "lin"},
			{Label: "陈工", Value: "chen"},
			{Label: "王工", Value: "wang"},
		},
		Value: "lin",
	})
	content := fyneui.Col(12,
		fyneui.Col(6, fyneui.Text("项目名称", fyneui.TextSecondary), name),
		fyneui.Col(6, fyneui.Text("负责人", fyneui.TextSecondary), owner),
	)
	a.host.ShowModal(fyneui.ModalConfig{
		Title:       "新建项目",
		Description: "项目创建后可在工作台切换、归档和导出。",
		Content:     content,
		Width:       480,
		OKText:      "创建项目",
		OnOK: func() {
			a.host.Message(fyneui.MessageConfig{Text: "项目已创建（演示）", Type: fyneui.StatusSuccess})
		},
	})
}

// ShowDemoConfirm 打开示例确认框。
func (a *App) ShowDemoConfirm() {
	a.host.Confirm(fyneui.ConfirmConfig{
		Title:   "删除项目",
		Message: "删除后不可恢复，确定要删除「MES 二期实施」吗？",
		OKText:  "删除项目",
		Danger:  true,
		OnOK: func() {
			a.host.Message(fyneui.MessageConfig{Text: "项目已删除（演示）", Type: fyneui.StatusSuccess})
		},
	})
}

// ShowDemoMessage 弹出示例轻提示。
func (a *App) ShowDemoMessage(s fyneui.Status) {
	text := "这是一条普通提示"
	switch s {
	case fyneui.StatusSuccess:
		text = "保存成功"
	case fyneui.StatusWarning:
		text = "请注意：库存低于安全线"
	case fyneui.StatusError:
		text = "提交失败：请检查网络"
	}
	a.host.Message(fyneui.MessageConfig{Text: text, Type: s})
}

// ShowDemoNotification 在右上角弹出一条示例通知。
func (a *App) ShowDemoNotification() {
	a.host.Notification(fyneui.NotificationConfig{
		Title:       "同步完成",
		Description: "MES 网关的 3 条产线数据已同步，1 条任务因截止日期已过被标记为「已逾期」。",
		Type:        fyneui.StatusSuccess,
		Duration:    -1,
	})
	a.host.Notification(fyneui.NotificationConfig{
		Title:       "接口异常重试",
		Description: "订单接口连续 2 次超时，已进入重试队列。可在任务列表查看处理进度。",
		Type:        fyneui.StatusWarning,
		Duration:    -1,
		ActionText:  "查看任务",
		OnAction: func() {
			a.SetPage("tasks")
			a.host.Message(fyneui.MessageConfig{Text: "已定位到「接入订单接口异常重试告警」"})
		},
	})
}

// ShowDemoTooltip 显示示例文字提示（用于截图与测试）。
func (a *App) ShowDemoTooltip() {
	if a.tooltipDemo != nil {
		a.tooltipDemo.Show()
	}
}

// HideDemoTooltip 隐藏示例文字提示。
func (a *App) HideDemoTooltip() {
	if a.tooltipDemo != nil {
		a.tooltipDemo.Hide()
	}
}

// ShowDemoDrawer 打开示例抽屉（任务详情）。
func (a *App) ShowDemoDrawer() {
	var d *fyneui.Drawer
	info := fyneui.NewDescriptions(fyneui.DescriptionsConfig{
		Column: 1,
		Items: []fyneui.DescriptionItem{
			{Label: "任务标题", Value: "接入订单接口异常重试告警"},
			{Label: "所属项目", Value: "MES 二期实施"},
			{Label: "负责人", Value: "林工"},
			{Label: "截止日期", Value: "2027-01-06"},
			{Label: "优先级", Value: "高"},
		},
	})
	content := fyneui.Col(14,
		fyneui.Row(8,
			fyneui.NewTag(fyneui.TagConfig{Text: "进行中", Preset: fyneui.PresetBlue}),
			fyneui.NewTag(fyneui.TagConfig{Text: "高优先级", Preset: fyneui.PresetRed}),
		),
		info,
		fyneui.Text("订单接口连续 2 次超时，需检查 MES 网关配置。", fyneui.TextSecondary),
	)
	footer := fyneui.Row(8,
		fyneui.NewButton(fyneui.ButtonConfig{Text: "关闭", Type: fyneui.ButtonDefault, OnTapped: func() {
			if d != nil {
				d.Close()
			}
		}}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "标记完成", Type: fyneui.ButtonPrimary, OnTapped: func() {
			if d != nil {
				d.Close()
			}
			a.host.Message(fyneui.MessageConfig{Text: "任务已完成（演示）", Type: fyneui.StatusSuccess})
		}}),
	)
	d = a.host.ShowDrawer(fyneui.DrawerConfig{
		Title:   "任务详情",
		Content: content,
		Footer:  footer,
		Width:   420,
	})
}

// ShowDemoPopconfirm 打开示例气泡确认框。
func (a *App) ShowDemoPopconfirm() {
	anchor := a.feedbackPopconfirmAnchor
	if anchor == nil {
		anchor = a.root
	}
	a.host.ShowPopconfirm(anchor, fyneui.PopconfirmConfig{
		Title:       "归档项目",
		Description: "归档后成员只能查看，无法继续编辑任务。",
		OKText:      "归档",
		Danger:      true,
		OnConfirm: func() {
			a.host.Message(fyneui.MessageConfig{Text: "项目已归档（演示）", Type: fyneui.StatusSuccess})
		},
	})
}

// ShowDemoPopover 打开示例气泡卡片。
func (a *App) ShowDemoPopover() {
	anchor := a.feedbackPopoverAnchor
	if anchor == nil {
		anchor = a.root
	}
	content := fyneui.Col(8,
		fyneui.Text("项目健康度", fyneui.TextDefault),
		fyneui.Text("进度 62% · 风险 1 项", fyneui.TextSecondary),
		fyneui.ActionLink("查看项目详情", func() {
			a.host.ClosePopovers()
			a.host.Message(fyneui.MessageConfig{Text: "已打开项目详情（演示）"})
		}),
	)
	a.host.ShowPopover(fyneui.PopoverConfig{
		Anchor:    anchor,
		Content:   content,
		Placement: "bottom",
		Width:     220,
	})
}

// OpenDemoDatePicker 打开输入页的日期选择面板（截图与测试用）。
func (a *App) OpenDemoDatePicker() {
	if a.datePickerDemo != nil {
		a.datePickerDemo.Open()
	}
}

// OpenDemoTimePicker 打开输入页的时间选择面板（截图与测试用）。
func (a *App) OpenDemoTimePicker() {
	if a.timePickerDemo != nil {
		a.timePickerDemo.Open()
	}
}

// OpenDemoSelect 打开选择增强页的多选搜索下拉（截图与测试用）。
func (a *App) OpenDemoSelect() {
	if a.selectDemo != nil {
		a.selectDemo.Open()
	}
}

// OpenDemoAutoComplete 打开自动完成候选弹层（截图与测试用）。
func (a *App) OpenDemoAutoComplete() {
	if a.autoCompleteDemo != nil {
		a.autoCompleteDemo.Open()
	}
}

// OpenDemoCascader 打开级联选择面板（截图与测试用）。
func (a *App) OpenDemoCascader() {
	if a.cascaderDemo != nil {
		a.cascaderDemo.Open()
	}
}

// OpenDemoTreeSelect 打开树选择弹层（截图与测试用）。
func (a *App) OpenDemoTreeSelect() {
	if a.treeSelectDemo != nil {
		a.treeSelectDemo.Open()
	}
}

// OpenDemoMonthPicker 打开月份选择面板（截图与测试用）。
func (a *App) OpenDemoMonthPicker() {
	if a.monthPickerDemo != nil {
		a.monthPickerDemo.Open()
	}
}

// OpenDemoRangePicker 打开日期范围选择面板（截图与测试用）。
func (a *App) OpenDemoRangePicker() {
	if a.rangePickerDemo != nil {
		a.rangePickerDemo.Open()
	}
}

// SetScrollY 设置内容区滚动偏移（离屏截图用）。
func (a *App) SetScrollY(y float32) {
	if a.scroll == nil {
		return
	}
	if y < 0 {
		y = 0
	}
	a.scroll.Offset = fyne.NewPos(0, y)
	a.scroll.Refresh()
	a.root.Refresh()
}

// ── 布局辅助 ────────────────────────────────────────────────────────

type padLayout struct{ l, t, r, b float32 }

func (p padLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	o := objs[0]
	o.Resize(fyne.NewSize(size.Width-p.l-p.r, size.Height-p.t-p.b))
	o.Move(fyne.NewPos(p.l, p.t))
}

func (p padLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.Size{}
	}
	ms := objs[0].MinSize()
	return fyne.NewSize(ms.Width+p.l+p.r, ms.Height+p.t+p.b)
}

func (p padLayout) HeightForWidth(objs []fyne.CanvasObject, width float32) float32 {
	if len(objs) == 0 {
		return 0
	}
	inner := width - p.l - p.r
	if inner < 0 {
		inner = 0
	}
	return fyneui.HeightForWidth(objs[0], inner) + p.t + p.b
}

func padded(l, t, r, b float32, o fyne.CanvasObject) *fyne.Container {
	return container.New(padLayout{l: l, t: t, r: r, b: b}, o)
}

// boxSize 给内容强制最小尺寸（用于表格、侧栏等）。
type boxSize struct {
	widget.BaseWidget
	content fyne.CanvasObject
	minW    float32
	minH    float32
}

func newBoxSize(w, h float32, o fyne.CanvasObject) *boxSize {
	b := &boxSize{content: o, minW: w, minH: h}
	b.ExtendBaseWidget(b)
	return b
}

func (b *boxSize) CreateRenderer() fyne.WidgetRenderer { return &boxSizeRenderer{owner: b} }

type boxSizeRenderer struct{ owner *boxSize }

func (r *boxSizeRenderer) Layout(size fyne.Size) {
	r.owner.content.Resize(size)
	r.owner.content.Move(fyne.NewPos(0, 0))
}
func (r *boxSizeRenderer) MinSize() fyne.Size {
	ms := r.owner.content.MinSize()
	if ms.Width < r.owner.minW {
		ms.Width = r.owner.minW
	}
	if ms.Height < r.owner.minH {
		ms.Height = r.owner.minH
	}
	return ms
}
func (r *boxSizeRenderer) Refresh()                     { r.owner.content.Refresh() }
func (r *boxSizeRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.owner.content} }
func (r *boxSizeRenderer) Destroy()                     {}

// pageWidth 把内容限制在最大宽度内并水平居中（对应 Reims 的 .page / .page-wide）。
type pageWidth struct {
	widget.BaseWidget
	maxW    float32
	lastW   float32
	content fyne.CanvasObject
}

func newPageWidth(maxW float32, content fyne.CanvasObject) *pageWidth {
	p := &pageWidth{maxW: maxW, content: content}
	p.ExtendBaseWidget(p)
	return p
}

func (p *pageWidth) CreateRenderer() fyne.WidgetRenderer { return &pageWidthRenderer{owner: p} }

type pageWidthRenderer struct{ owner *pageWidth }

func (r *pageWidthRenderer) Layout(size fyne.Size) {
	o := r.owner
	w := o.maxW
	if w > size.Width {
		w = size.Width
	}
	o.lastW = w
	ch := fyneui.HeightForWidth(o.content, w)
	o.content.Resize(fyne.NewSize(w, ch))
	o.content.Move(fyne.NewPos((size.Width-w)/2, 0))
}

func (r *pageWidthRenderer) MinSize() fyne.Size {
	o := r.owner
	w := o.maxW
	if o.lastW > 0 && o.lastW < w {
		w = o.lastW
	}
	return fyne.NewSize(w, fyneui.HeightForWidth(o.content, w))
}
func (r *pageWidthRenderer) Refresh() { r.owner.content.Refresh() }
func (r *pageWidthRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.content}
}
func (r *pageWidthRenderer) Destroy() {}

// pageWrap 生成带上下留白与最大宽度限制的页面。
func pageWrap(maxW float32, content fyne.CanvasObject) fyne.CanvasObject {
	return newPageWidth(maxW, padded(0, 14, 0, 22, content))
}

// section 生成一个带标题的卡片区块。
func section(title, extra string, content fyne.CanvasObject) fyne.CanvasObject {
	return fyneui.NewCard(fyneui.CardConfig{Title: title, Extra: extra, Content: content})
}

// 下面几个小工具避免 showcase 里重复写 canvas/text 的初始化。
func fyneuiText(s string, size float32, bold bool) *canvas.Text {
	t := canvas.NewText(s, color.Black)
	t.TextSize = size
	if bold {
		t.TextStyle = fyne.TextStyle{Bold: true}
	}
	return t
}

func paletteCurrent() uikit.Token {
	app := fyne.CurrentApp()
	if app != nil && app.Settings() != nil {
		if p, ok := app.Settings().Theme().(interface{ Token() uikit.Token }); ok {
			return p.Token()
		}
	}
	return uikit.TokenLight()
}
