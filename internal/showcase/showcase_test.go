package showcase

import (
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fyneTheme "fyne.io/fyne/v2/theme"

	fyneui "github.com/myoldhome/fyne-ui-kit"
)

func TestMain(m *testing.M) {
	test.NewApp()
	os.Exit(m.Run())
}

func TestShowcaseBuildsAllPages(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()

	for _, p := range Pages {
		app.SetPage(p.Key)
		if app.Active() != p.Key {
			t.Fatalf("SetPage(%q) 后 Active 应为 %q，实际 %q", p.Key, p.Key, app.Active())
		}
		if img := w.Canvas().Capture(); img == nil {
			t.Fatalf("页面 %q 截图失败", p.Key)
		}
	}

	app.SetTheme(fyneTheme.VariantDark)
	if app.Variant() != fyneTheme.VariantDark {
		t.Fatal("SetTheme 后应切换为深色")
	}
	_ = w.Canvas().Capture()
	app.SetTheme(fyneTheme.VariantLight)
	if app.Variant() != fyneTheme.VariantLight {
		t.Fatal("SetTheme 后应切回浅色")
	}

	app.ShowDemoModal()
	_ = w.Canvas().Capture()
	app.ShowDemoConfirm()
	_ = w.Canvas().Capture()

	app.SetPage("feedback")
	app.ShowDemoMessage(fyneui.StatusSuccess)
	_ = w.Canvas().Capture()
	app.ShowDemoNotification()
	_ = w.Canvas().Capture()
	if app.Host().NotificationCount() != 2 {
		t.Fatalf("ShowDemoNotification 应弹出 2 条通知，实际 %d", app.Host().NotificationCount())
	}
	app.Host().CloseNotifications()

	app.SetPage("advanced")
	_ = w.Canvas().Capture()
	app.ShowDemoTooltip()
	if app.tooltipDemo == nil || !app.tooltipDemo.PopupOpen() {
		t.Fatal("ShowDemoTooltip 应弹出提示气泡")
	}
	_ = w.Canvas().Capture()
	app.HideDemoTooltip()
	app.SetScrollY(600)
	_ = w.Canvas().Capture()
}

func TestWorkbenchFlows(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	// 演示数据固定在 2026-12-30 前后，测试固定“今天”避免随时间漂移。
	app.today = dateOnly(time.Date(2026, 12, 30, 0, 0, 0, 0, time.Local))
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))

	if app.Active() != "kanban" {
		t.Fatalf("默认页应为任务看板，实际 %q", app.Active())
	}
	doing, overdue, week := app.counts()
	if doing != 5 || overdue != 1 || week != 4 || app.openCount() != 8 || app.completedCount() != 2 {
		t.Fatalf("初始统计不符：doing=%d overdue=%d week=%d open=%d done=%d", doing, overdue, week, app.openCount(), app.completedCount())
	}
	if img := w.Canvas().Capture(); img == nil {
		t.Fatal("看板截图失败")
	}

	// 任务列表：筛选、搜索、项目过滤
	app.SetPage("tasks")
	if len(app.tasksView.table.rows) != 10 {
		t.Fatalf("任务列表初始应有 10 行，实际 %d", len(app.tasksView.table.rows))
	}
	// 分页：每页 8 条，第 1 页 8 行、第 2 页 2 行
	table := app.tasksView.table
	if table.Page() != 1 || len(table.visible) != 8 {
		t.Fatalf("第 1 页应显示 8 行，实际 page=%d visible=%d", table.Page(), len(table.visible))
	}
	table.pagination.Change(2)
	if table.Page() != 2 || len(table.visible) != 2 {
		t.Fatalf("第 2 页应显示 2 行，实际 page=%d visible=%d", table.Page(), len(table.visible))
	}
	// 筛选后重置到第 1 页
	app.SetFilter("进行中")
	if table.Page() != 1 || len(table.visible) != 5 {
		t.Fatalf("筛选后应回到第 1 页并显示 5 行，实际 page=%d visible=%d", table.Page(), len(table.visible))
	}
	if len(app.tasksView.table.rows) != 5 {
		t.Fatalf("「进行中」应有 5 行，实际 %d", len(app.tasksView.table.rows))
	}
	app.SetFilter("已逾期")
	if len(app.tasksView.table.rows) != 1 {
		t.Fatalf("「已逾期」应有 1 行，实际 %d", len(app.tasksView.table.rows))
	}
	app.SetFilter("全部")
	app.SetQuery("接口")
	if len(app.tasksView.table.rows) != 3 {
		t.Fatalf("搜索「接口」应有 3 行，实际 %d", len(app.tasksView.table.rows))
	}
	app.SetQuery("")
	if len(app.tasksView.table.rows) != 10 {
		t.Fatalf("清空搜索后应恢复 10 行，实际 %d", len(app.tasksView.table.rows))
	}

	app.SelectProject("官网改版 2.0")
	if app.Active() != "project:官网改版 2.0" {
		t.Fatalf("项目过滤后 Active 应为 project:官网改版 2.0，实际 %q", app.Active())
	}
	if len(app.tasksView.table.rows) != 4 {
		t.Fatalf("官网改版 2.0 应有 4 个任务，实际 %d", len(app.tasksView.table.rows))
	}

	// 完成任务后统计与列表同步
	app.CompleteTask("t1")
	if doing, _, _ := app.counts(); doing != 4 {
		t.Fatalf("完成后进行中应变为 4，实际 %d", doing)
	}
	if app.openCount() != 7 || app.completedCount() != 3 {
		t.Fatalf("完成后计数不符 open=%d done=%d", app.openCount(), app.completedCount())
	}
	// 再次切换会恢复到待办（而非回到进行中）
	app.CompleteTask("t1")
	if doing, _, _ := app.counts(); doing != 4 {
		t.Fatalf("恢复为待办后进行中应保持 4，实际 %d", doing)
	}
	if app.openCount() != 8 || app.completedCount() != 2 {
		t.Fatalf("恢复为待办后计数不符 open=%d done=%d", app.openCount(), app.completedCount())
	}

	// 删除确认框
	app.DeleteTask("t1")
	if app.Host().ModalCount() != 1 {
		t.Fatal("DeleteTask 应弹出确认框")
	}
	app.Host().CloseModals()
	if app.Host().ModalCount() != 0 {
		t.Fatal("CloseModals 后确认框应关闭")
	}

	// 新建任务对话框
	app.SetPage("kanban")
	app.OpenNewTask()
	if app.Host().ModalCount() != 1 {
		t.Fatal("OpenNewTask 应打开对话框")
	}
	_ = w.Canvas().Capture()
	app.Host().CloseModals()

	// 清空已完成确认框
	app.SetPage("settings")
	app.ClearCompleted()
	if app.Host().ModalCount() != 1 {
		t.Fatal("ClearCompleted 应打开确认框")
	}
	app.Host().CloseModals()

	// 侧栏折叠与主题模式
	app.ToggleSidebar()
	if !app.SidebarHidden() {
		t.Fatal("ToggleSidebar 应隐藏侧栏")
	}
	_ = w.Canvas().Capture()
	app.ToggleSidebar()
	if app.SidebarHidden() {
		t.Fatal("再次 ToggleSidebar 应恢复侧栏")
	}
	app.SetThemeMode("dark")
	if app.ThemeMode() != "dark" || app.Variant() != fyneTheme.VariantDark {
		t.Fatalf("切换深色失败：mode=%s variant=%v", app.ThemeMode(), app.Variant())
	}
	app.SetPage("tasks")
	_ = w.Canvas().Capture()
	app.SetThemeMode("light")
	if app.ThemeMode() != "light" || app.Variant() != fyneTheme.VariantLight {
		t.Fatalf("切回浅色失败：mode=%s variant=%v", app.ThemeMode(), app.Variant())
	}
	app.SetThemeMode("system")
	if app.ThemeMode() != "system" {
		t.Fatalf("ThemeMode 应为 system，实际 %q", app.ThemeMode())
	}
	app.SetTheme(fyneTheme.VariantLight)

	// 轻提示
	app.ShowDemoMessage(fyneui.StatusSuccess)
	_ = w.Canvas().Capture()
	// 通知
	app.ShowDemoNotification()
	_ = w.Canvas().Capture()
	if app.Host().NotificationCount() != 2 {
		t.Fatalf("应显示 2 条通知，实际 %d", app.Host().NotificationCount())
	}
	app.Host().CloseNotifications()
	if app.Host().NotificationCount() != 0 {
		t.Fatal("CloseNotifications 后通知应清空")
	}
}

func TestP0Demos(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()

	app.SetPage("feedback")
	_ = w.Canvas().Capture()
	if app.feedbackPopconfirmAnchor == nil || app.feedbackPopoverAnchor == nil {
		t.Fatal("反馈页应记录气泡锚点")
	}
	app.ShowDemoDrawer()
	_ = w.Canvas().Capture()
	if app.Host().DrawerCount() != 1 {
		t.Fatalf("ShowDemoDrawer 应打开 1 个抽屉，实际 %d", app.Host().DrawerCount())
	}
	app.Host().CloseDrawers()
	if app.Host().DrawerCount() != 0 {
		t.Fatal("CloseDrawers 后抽屉应清空")
	}
	app.ShowDemoPopconfirm()
	_ = w.Canvas().Capture()
	if app.Host().PopoverCount() != 1 {
		t.Fatalf("ShowDemoPopconfirm 应打开 1 个气泡，实际 %d", app.Host().PopoverCount())
	}
	app.Host().ClosePopovers()
	app.ShowDemoPopover()
	_ = w.Canvas().Capture()
	if app.Host().PopoverCount() != 1 {
		t.Fatalf("ShowDemoPopover 应打开 1 个气泡，实际 %d", app.Host().PopoverCount())
	}
	app.Host().ClosePopovers()

	app.SetPage("input")
	_ = w.Canvas().Capture()
	if app.datePickerDemo == nil || app.timePickerDemo == nil {
		t.Fatal("输入页应记录日期/时间选择器")
	}
	app.OpenDemoDatePicker()
	_ = w.Canvas().Capture()
	if !app.datePickerDemo.PopupOpen() {
		t.Fatal("OpenDemoDatePicker 应打开日历弹层")
	}
	app.datePickerDemo.Close()
	app.OpenDemoTimePicker()
	_ = w.Canvas().Capture()
	if !app.timePickerDemo.PopupOpen() {
		t.Fatal("OpenDemoTimePicker 应打开时间弹层")
	}
	app.timePickerDemo.Close()
}

func TestPickerDemos(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()

	app.SetPage("pickers")
	_ = w.Canvas().Capture()
	if app.selectDemo == nil || app.autoCompleteDemo == nil || app.cascaderDemo == nil ||
		app.treeSelectDemo == nil || app.monthPickerDemo == nil || app.rangePickerDemo == nil || app.formListDemo == nil {
		t.Fatal("选择增强页应记录各演示控件")
	}
	app.OpenDemoSelect()
	_ = w.Canvas().Capture()
	if !app.selectDemo.PopupOpen() {
		t.Fatal("OpenDemoSelect 应打开多选下拉")
	}
	app.selectDemo.Close()

	app.OpenDemoAutoComplete()
	_ = w.Canvas().Capture()
	if !app.autoCompleteDemo.PopupOpen() {
		t.Fatal("OpenDemoAutoComplete 应打开候选弹层")
	}
	app.autoCompleteDemo.Close()

	app.OpenDemoCascader()
	_ = w.Canvas().Capture()
	if !app.cascaderDemo.PopupOpen() {
		t.Fatal("OpenDemoCascader 应打开级联面板")
	}
	app.cascaderDemo.Close()

	app.OpenDemoTreeSelect()
	_ = w.Canvas().Capture()
	if !app.treeSelectDemo.PopupOpen() {
		t.Fatal("OpenDemoTreeSelect 应打开树弹层")
	}
	app.treeSelectDemo.Close()

	app.OpenDemoMonthPicker()
	_ = w.Canvas().Capture()
	if !app.monthPickerDemo.PopupOpen() {
		t.Fatal("OpenDemoMonthPicker 应打开月份面板")
	}
	app.monthPickerDemo.Close()

	app.OpenDemoRangePicker()
	_ = w.Canvas().Capture()
	if !app.rangePickerDemo.PopupOpen() {
		t.Fatal("OpenDemoRangePicker 应打开范围面板")
	}
	app.rangePickerDemo.Close()

	before := app.formListDemo.Count()
	if !app.formListDemo.Add() || app.formListDemo.Count() != before+1 {
		t.Fatalf("FormList 演示应可添加行，before=%d after=%d", before, app.formListDemo.Count())
	}
	_ = w.Canvas().Capture()
}

func TestTableProDemos(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()

	app.SetPage("data")
	_ = w.Canvas().Capture()
	if app.dataTableDemo == nil || !app.OpenDemoDataFilter() {
		t.Fatal("数据展示页表格应可打开状态列筛选")
	}
	_ = w.Canvas().Capture()
	app.dataTableDemo.CloseColumnFilter()

	app.SetPage("tablepro")
	_ = w.Canvas().Capture()
	if app.tableProDemo == nil || app.treeProDemo == nil {
		t.Fatal("高级表格页应记录表格与树演示控件")
	}
	if !app.OpenDemoTableFilter() {
		t.Fatal("OpenDemoTableFilter 应打开状态列筛选")
	}
	_ = w.Canvas().Capture()
	app.CloseDemoTableFilter()
	if len(app.treeProDemo.CheckedKeys()) != 2 {
		t.Fatalf("半选演示应保留 2 个已勾选叶子，实际 %v", app.treeProDemo.CheckedKeys())
	}
	if rows := app.treeProDemo.VisibleRowCount(); rows < 4 {
		t.Fatalf("半选演示树应展开显示多个节点，实际 %d", rows)
	}
	app.treeProDemo.SetSearch("工单")
	if rows := app.treeProDemo.VisibleRowCount(); rows != 2 {
		t.Fatalf("搜索「工单」应保留祖先与匹配节点 2 行，实际 %d", rows)
	}
	_ = w.Canvas().Capture()
}

func TestMoreDemos(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()

	app.SetPage("more")
	if app.Active() != "more" {
		t.Fatalf("应切换到协作与展示页，实际 %q", app.Active())
	}
	if img := w.Canvas().Capture(); img == nil {
		t.Fatal("协作与展示页截图失败")
	}
	if app.rateDemo == nil || app.mentionsDemo == nil || app.transferDemo == nil || app.watermarkDemo == nil || app.qrDemo == nil {
		t.Fatal("协作与展示页应记录全部 5 个新组件演示控件")
	}
	if app.rateDemo.Value() != 4 || app.qrDemo.Text() == "" || app.transferDemo.TargetKeys() == nil {
		t.Fatal("新组件演示初始状态不符合预期")
	}

	app.OpenDemoMentions()
	_ = w.Canvas().Capture()
	if !app.mentionsDemo.PopupOpen() {
		t.Fatal("OpenDemoMentions 应打开提及候选弹层")
	}
	if app.mentionsDemo.Text() != "请 @" {
		t.Fatalf("OpenDemoMentions 应填入触发文本，实际 %q", app.mentionsDemo.Text())
	}
	app.mentionsDemo.Close()

	app.CheckDemoTransfer()
	if len(app.transferDemo.TargetKeys()) != 2 {
		t.Fatalf("勾选不应直接改变目标栏，实际 %v", app.transferDemo.TargetKeys())
	}
	_ = w.Canvas().Capture()
	if !app.transferDemo.MoveRight() {
		t.Fatal("CheckDemoTransfer 后 MoveRight 应成功")
	}
	keys := app.transferDemo.TargetKeys()
	if len(keys) != 4 {
		t.Fatalf("移入两项后目标栏应有 4 项，实际 %v", keys)
	}
	_ = w.Canvas().Capture()

	// 滚到底部检查 Watermark 与 QRCode 的渲染。
	app.SetScrollY(760)
	_ = w.Canvas().Capture()
	app.SetTheme(fyneTheme.VariantDark)
	if img := w.Canvas().Capture(); img == nil {
		t.Fatal("深色模式下协作与展示页截图失败")
	}
	app.SetTheme(fyneTheme.VariantLight)
}

func TestMorePageInNavigation(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()
	found := false
	for _, p := range Pages {
		if p.Key == "more" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("Pages 应包含 more 页")
	}
	app.SetPage("more")
	_ = w.Canvas().Capture()
	if app.Active() != "more" {
		t.Fatalf("more 页应可导航，实际 %q", app.Active())
	}
}

func TestExtraDemos(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()
	app.SetPage("extra")
	if app.Active() != "extra" {
		t.Fatalf("应切换到引导与媒体页，实际 %q", app.Active())
	}
	if img := w.Canvas().Capture(); img == nil {
		t.Fatal("引导与媒体页截图失败")
	}
	if app.carouselDemo == nil || app.calendarDemo == nil || app.anchorDemo == nil || app.imageDemo == nil {
		t.Fatal("extra 页演示控件应初始化")
	}
	app.OpenDemoColorPicker()
	if app.colorPickerDemo == nil || !app.colorPickerDemo.PopupOpen() {
		t.Fatal("OpenDemoColorPicker 应打开颜色弹层")
	}
	_ = w.Canvas().Capture()
	app.colorPickerDemo.Close()
	app.OpenDemoImagePreview()
	if app.imageDemo == nil || !app.imageDemo.PreviewOpen() {
		t.Fatal("OpenDemoImagePreview 应打开图片预览")
	}
	_ = w.Canvas().Capture()
	app.imageDemo.ClosePreview()
	app.OpenDemoTour()
	if app.tourDemo == nil || !app.tourDemo.PopupOpen() {
		t.Fatal("OpenDemoTour 应打开漫游引导")
	}
	_ = w.Canvas().Capture()
	app.tourDemo.Next()
	_ = w.Canvas().Capture()
	app.tourDemo.Close()
	// 走马灯演示可切换。
	before := app.carouselDemo.CurrentIndex()
	app.carouselDemo.Next()
	if app.carouselDemo.CurrentIndex() == before {
		t.Fatal("走马灯 Next 应切换下标")
	}
	_ = w.Canvas().Capture()
	// 深色下重新构建页面并截图。
	app.SetTheme(fyneTheme.VariantDark)
	app.SetPage("extra")
	_ = w.Canvas().Capture()
	app.SetTheme(fyneTheme.VariantLight)
}

func TestConsoleDemos(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()

	app.SetPage("console")
	if app.Active() != "console" {
		t.Fatalf("应切换到脚本控制台页，实际 %q", app.Active())
	}
	if img := w.Canvas().Capture(); img == nil {
		t.Fatal("脚本控制台页截图失败")
	}
	if app.consolePanel == nil || app.consoleLog == nil || app.consoleFilterLog == nil || app.consolePausedLog == nil {
		t.Fatal("脚本控制台页应记录 TaskPanel 与各 LogView 演示控件")
	}
	if len(app.consoleTasks) != 5 {
		t.Fatalf("应演示 5 种任务状态，实际 %d", len(app.consoleTasks))
	}
	wantStatus := []fyneui.TaskStatus{
		fyneui.TaskRunning, fyneui.TaskFailed, fyneui.TaskSucceeded, fyneui.TaskCanceled, fyneui.TaskPending,
	}
	for i, want := range wantStatus {
		if got := app.consoleTasks[i].Status(); got != want {
			t.Fatalf("第 %d 个演示任务状态 %v，期望 %v", i, got, want)
		}
	}
	if app.consolePanel.Selected() != app.consoleTasks[0] {
		t.Fatal("默认应选中运行中任务")
	}
	if got, want := len(app.consoleLog.Lines()), app.consoleTasks[0].LineCount(); got != want || got == 0 {
		t.Fatalf("主日志应展示选中任务日志，实际 %d 行，期望 %d", got, want)
	}

	// 选中失败任务后日志联动切换
	failed := app.consoleTasks[1]
	app.consolePanel.Select(failed)
	if got, want := len(app.consoleLog.Lines()), failed.LineCount(); got != want || got == 0 {
		t.Fatalf("切换选中后日志行数 %d，期望 %d", got, want)
	}
	hasError := false
	for _, ln := range app.consoleLog.Lines() {
		if ln.Level == fyneui.LogError {
			hasError = true
			break
		}
	}
	if !hasError {
		t.Fatal("失败任务日志应包含 ERROR 行")
	}

	// 过滤与搜索：预置「警告 + retry」只显示警告级匹配行
	if app.consoleFilterSeg.Selected() != 2 || app.consoleFilterSearch.Text() != "retry" {
		t.Fatalf("过滤演示初始状态不符：seg=%d search=%q", app.consoleFilterSeg.Selected(), app.consoleFilterSearch.Text())
	}
	filtered := app.consoleFilterLog.FilteredLines()
	if len(filtered) == 0 || len(filtered) >= len(app.consoleFilterLog.Lines()) {
		t.Fatalf("过滤后行数应少于全量且非零，实际 %d / %d", len(filtered), len(app.consoleFilterLog.Lines()))
	}
	for _, ln := range filtered {
		if ln.Level != fyneui.LogWarn {
			t.Fatalf("过滤结果应为 WARN，实际 %v", ln.Level)
		}
	}

	// 上拉暂停 + 缓冲上限：64 行写入 40 行上限，丢弃 24 行
	if dropped := app.consolePausedLog.Dropped(); dropped != 24 {
		t.Fatalf("暂停演示日志应丢弃最旧 24 行，实际 %d", dropped)
	}
	if got := len(app.consolePausedLog.Lines()); got != 40 {
		t.Fatalf("暂停演示保留行数应为 40，实际 %d", got)
	}

	// 交互：级别切换与搜索
	app.consoleFilterLog.SetLevelFilter(fyneui.LogError)
	errLines := app.consoleFilterLog.FilteredLines()
	if len(errLines) == 0 {
		t.Fatal("切换错误级别后应显示错误行")
	}
	for _, ln := range errLines {
		if ln.Level != fyneui.LogError {
			t.Fatalf("错误级别过滤结果应全为 ERROR，实际 %v", ln.Level)
		}
	}
	app.consoleFilterLog.SetLevelFilter()
	app.consoleFilterLog.SetSearch("不存在的关键字-xyz")
	if got := len(app.consoleFilterLog.FilteredLines()); got != 0 {
		t.Fatalf("无匹配关键字应返回 0 行，实际 %d", got)
	}

	// 滚动到下方状态区并验证深色
	app.SetScrollY(360)
	_ = w.Canvas().Capture()
	app.SetTheme(fyneTheme.VariantDark)
	app.SetPage("console")
	_ = w.Canvas().Capture()
	app.SetTheme(fyneTheme.VariantLight)
}

func TestSetPageResetsScrollTop(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))

	app.SetPage("advanced")
	_ = w.Canvas().Capture()
	app.SetScrollY(600)
	app.SetPage("pickers")
	if app.scroll.Offset.Y != 0 {
		t.Fatalf("切换页面后滚动偏移应归零，实际 %v", app.scroll.Offset)
	}
}

func TestLayoutDemos(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	defer fyneui.SetLocale(fyneui.LocaleZhCN)
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	app.SetPage("layout")
	_ = w.Canvas().Capture()
	if app.Active() != "layout" {
		t.Fatalf("应切换到布局与国际化页，实际 %q", app.Active())
	}
	if app.layoutProvider == nil || app.layoutTableDemo == nil || app.layoutSplitterDemo == nil || app.layoutEmptyDemo == nil {
		t.Fatal("布局页演示控件不应为 nil")
	}
	if app.layoutProvider.Locale() != fyneui.LocaleZhCN {
		t.Fatalf("初始 locale 应为 zh-CN，实际 %q", app.layoutProvider.Locale())
	}
	if !app.layoutTableDemo.IsRowExpanded("t1") {
		t.Fatal("演示表格应默认展开 t1 行详情")
	}
	if !app.layoutTableDemo.SetColumnWidth("name", 160) || app.layoutTableDemo.ColumnWidths()["name"] != 160 {
		t.Fatalf("演示表格应支持列宽持久化，实际 %v", app.layoutTableDemo.ColumnWidths())
	}
	app.layoutTableDemo.ResetColumnWidths()
	app.layoutSplitterDemo.SetRatio(0.6)
	if got := app.layoutSplitterDemo.Ratio(); got < 0.59 || got > 0.61 {
		t.Fatalf("Splitter SetRatio(0.6) 后比例异常：%v", got)
	}
	app.SetDemoLocale(fyneui.LocaleEnUS)
	_ = w.Canvas().Capture()
	if app.layoutEmptyDemo.Text() != "No data" {
		t.Fatalf("英文 locale 下空状态应为 No data，实际 %q", app.layoutEmptyDemo.Text())
	}
	if app.layoutLocaleSeg.Selected() != 1 {
		t.Fatalf("locale 分段控件应同步选中 English，实际 %d", app.layoutLocaleSeg.Selected())
	}
	app.SetDemoLocale(fyneui.LocaleZhCN)
	_ = w.Canvas().Capture()
	if app.layoutEmptyDemo.Text() != "暂无数据" {
		t.Fatalf("切回中文后空状态应为暂无数据，实际 %q", app.layoutEmptyDemo.Text())
	}
}
