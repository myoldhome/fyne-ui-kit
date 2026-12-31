package fyneui_test

import (
	"image/color"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func TestMain(m *testing.M) {
	test.NewApp()
	os.Exit(m.Run())
}

// TestFacadeConstructors 通过根包公开门面构造全部组件并完成一次布局与绘制。
// 门面文件 fyneui.go 漏掉类型别名或构造函数转发时，本测试会直接编译失败；
// 内部实现的渲染器 panic 也会在这里暴露，而不是等到使用方运行时才发现。
func TestFacadeConstructors(t *testing.T) {
	now := time.Date(2026, 12, 31, 10, 30, 0, 0, time.Local)
	content := widget.NewLabel("内容")

	cases := []struct {
		name string
		obj  fyne.CanvasObject
	}{
		{"Alert", fyneui.NewAlert(fyneui.AlertConfig{Type: fyneui.StatusInfo, Title: "提示", Description: "说明文字", Closable: true})},
		{"Anchor", fyneui.NewAnchor(fyneui.AnchorConfig{Items: []fyneui.AnchorItem{{Key: "overview", Title: "概览"}, {Key: "settings", Title: "设置"}}, Active: "overview"})},
		{"AutoComplete", fyneui.NewAutoComplete(fyneui.AutoCompleteConfig{Options: []string{"Go", "Rust"}, Placeholder: "搜索语言"})},
		{"Avatar", fyneui.NewAvatar(fyneui.AvatarConfig{Text: "林"})},
		{"Badge", fyneui.NewBadge(fyneui.BadgeConfig{Text: "3", Preset: fyneui.PresetRed})},
		{"Breadcrumb", fyneui.NewBreadcrumb(fyneui.BreadcrumbConfig{Items: []fyneui.BreadcrumbItem{{Label: "首页"}, {Label: "项目"}}})},
		{"Button", fyneui.NewButton(fyneui.ButtonConfig{Text: "确定", Type: fyneui.ButtonPrimary, IconName: fyneui.IconCheck})},
		{"Calendar", fyneui.NewCalendar(fyneui.CalendarConfig{Value: now})},
		{"Card", fyneui.NewCard(fyneui.CardConfig{Title: "卡片", Extra: "辅助文字", Content: content})},
		{"Carousel", fyneui.NewCarousel(fyneui.CarouselConfig{Items: []fyne.CanvasObject{widget.NewLabel("一"), widget.NewLabel("二")}})},
		{"Cascader", fyneui.NewCascader(fyneui.CascaderConfig{Placeholder: "请选择地区", Options: []fyneui.CascaderOption{{Label: "浙江", Value: "zj", Children: []fyneui.CascaderOption{{Label: "杭州", Value: "hz"}}}}})},
		{"Checkbox", fyneui.NewCheckbox(fyneui.CheckboxConfig{Text: "记住我"})},
		{"CircleProgress", fyneui.NewCircleProgress(fyneui.CircleProgressConfig{Value: 62})},
		{"Collapse", fyneui.NewCollapse(fyneui.CollapseConfig{Items: []fyneui.CollapseItem{{Key: "1", Title: "面板一", Content: widget.NewLabel("面板内容")}}})},
		{"ColorPicker", fyneui.NewColorPicker(fyneui.ColorPickerConfig{Value: color.NRGBA{R: 0x00, G: 0x7a, B: 0xff, A: 0xff}})},
		{"DatePicker", fyneui.NewDatePicker(fyneui.DatePickerConfig{Value: now})},
		{"Descriptions", fyneui.NewDescriptions(fyneui.DescriptionsConfig{Title: "详情", Items: []fyneui.DescriptionItem{{Label: "状态", Value: "进行中"}}})},
		{"Dropdown", fyneui.NewDropdown(fyneui.DropdownConfig{Label: "更多", Items: []fyneui.DropdownItem{{Key: "edit", Label: "编辑"}, {Key: "del", Label: "删除", Disabled: true}}})},
		{"Empty", fyneui.NewEmpty(fyneui.EmptyConfig{Text: "暂无数据", Detail: "可以新建一条记录"})},
		{"FloatButton", fyneui.NewFloatButton(fyneui.FloatButtonConfig{Icon: fyneui.IconPlus, Badge: "1", OnTapped: func() {}})},
		{"Form", fyneui.NewForm(fyneui.FormItem{Label: "名称", Required: true, Control: fyneui.NewInput(fyneui.InputConfig{Placeholder: "请输入名称"})})},
		{"FormList", fyneui.NewFormList(fyneui.FormListConfig{
			Items:   []fyne.CanvasObject{fyneui.NewInput(fyneui.InputConfig{Placeholder: "成员"})},
			NewItem: func(index int) fyne.CanvasObject { return fyneui.NewInput(fyneui.InputConfig{Placeholder: "成员"}) },
		})},
		{"Icon", fyneui.NewIcon(fyneui.IconConfig{Name: fyneui.IconSearch})},
		{"IconButton", fyneui.NewIconButton(fyneui.IconButtonConfig{Icon: fyneui.IconTrash, Danger: true})},
		{"Image", fyneui.NewImage(fyneui.ImageConfig{Alt: "占位图片"})},
		{"Input", fyneui.NewInput(fyneui.InputConfig{Placeholder: "请输入", AllowClear: true})},
		{"InputNumber", fyneui.NewInputNumber(fyneui.InputNumberConfig{Value: 3, Min: 0, Max: 10})},
		{"List", fyneui.NewList(fyneui.ListConfig{Items: []fyneui.ListItem{{Title: "一项", Description: "说明", Meta: "刚刚"}}, Bordered: true})},
		{"LogView", fyneui.NewLogView(fyneui.LogViewConfig{Follow: true, EmptyText: "暂无日志"})},
		{"TaskPanel", fyneui.NewTaskPanel(fyneui.TaskPanelConfig{})},
		{"Mentions", fyneui.NewMentions(fyneui.MentionsConfig{Options: []fyneui.MentionOption{{Label: "林晓", Value: "lin"}}})},
		{"Menu", fyneui.NewMenu(fyneui.MenuConfig{Items: []fyneui.MenuItem{{Key: "home", Label: "概览"}, {Key: "settings", Label: "设置"}}, Selected: "home"})},
		{"Pagination", fyneui.NewPagination(fyneui.PaginationConfig{Total: 120, PageSize: 10, Current: 1})},
		{"Progress", fyneui.NewProgress(fyneui.ProgressConfig{Value: 62, ShowText: true})},
		{"QRCode", fyneui.NewQRCode(fyneui.QRCodeConfig{Text: "https://github.com/myoldhome/fyne-ui-kit"})},
		{"Radio", fyneui.NewRadio(fyneui.RadioConfig{Options: []string{"甲", "乙"}, Selected: "甲"})},
		{"RangePicker", fyneui.NewRangePicker(fyneui.RangePickerConfig{Start: now, End: now.AddDate(0, 0, 7)})},
		{"Rate", fyneui.NewRate(fyneui.RateConfig{Value: 4})},
		{"Result", fyneui.NewResult(fyneui.ResultConfig{Status: fyneui.StatusSuccess, Title: "提交成功", SubTitle: "稍后可在列表中查看"})},
		{"SearchBox", fyneui.NewSearchBox(fyneui.SearchBoxConfig{Placeholder: "搜索任务"})},
		{"Segmented", fyneui.NewSegmented(fyneui.SegmentedConfig{Options: []string{"全部", "进行中", "已完成"}, Selected: 0})},
		{"Select", fyneui.NewSelect(fyneui.SelectConfig{Placeholder: "请选择状态", Value: "doing", Options: []fyneui.SelectOption{{Label: "进行中", Value: "doing"}, {Label: "已完成", Value: "done"}}})},
		{"SelectStrings", fyneui.NewSelectStrings([]string{"甲", "乙"}, "乙", nil)},
		{"Skeleton", fyneui.NewSkeleton(fyneui.SkeletonConfig{Lines: 3, ShowTitle: true})},
		{"Slider", fyneui.NewSlider(fyneui.SliderConfig{Min: 0, Max: 100, Value: 40})},
		{"Spin", fyneui.NewSpin()},
		{"Statistic", fyneui.NewStatistic(fyneui.StatisticConfig{Title: "任务总数", Value: "128", Suffix: "条"})},
		{"Steps", fyneui.NewSteps(fyneui.StepsConfig{Items: []fyneui.StepItem{{Title: "填写信息"}, {Title: "确认"}, {Title: "完成"}}, Current: 1})},
		{"Switch", fyneui.NewSwitch(fyneui.SwitchConfig{Checked: true})},
		{"Table", fyneui.NewTable(fyneui.TableConfig{
			RowKey:  "id",
			Columns: []fyneui.Column{{Key: "title", Title: "任务", Sortable: true}},
			Rows:    []fyneui.TableRow{{"id": "1", "title": "一项"}},
		})},
		{"Tabs", fyneui.NewTabs(fyneui.TabsConfig{Items: []fyneui.TabItem{{Key: "a", Label: "概览", Content: widget.NewLabel("概览")}, {Key: "b", Label: "设置", Content: widget.NewLabel("设置")}}})},
		{"Tag", fyneui.NewTag(fyneui.TagConfig{Text: "进行中", Preset: fyneui.PresetBlue, Closable: true})},
		{"TimePicker", fyneui.NewTimePicker(fyneui.TimePickerConfig{Value: now})},
		{"Timeline", fyneui.NewTimeline(fyneui.TimelineConfig{Items: []fyneui.TimelineItem{{Title: "创建任务", Description: "林晓 创建了任务", Time: "10:00"}}})},
		{"Tooltip", fyneui.NewTooltip(widget.NewLabel("悬停"), fyneui.TooltipConfig{Text: "提示文字"})},
		{"Transfer", fyneui.NewTransfer(fyneui.TransferConfig{DataSource: []fyneui.TransferItem{{Key: "1", Label: "甲"}, {Key: "2", Label: "乙"}}})},
		{"Tree", fyneui.NewTree(fyneui.TreeConfig{Nodes: []fyneui.TreeNode{{Key: "root", Title: "根节点", Children: []fyneui.TreeNode{{Key: "child", Title: "子节点"}}}}, DefaultExpandAll: true})},
		{"TreeSelect", fyneui.NewTreeSelect(fyneui.TreeSelectConfig{Nodes: []fyneui.TreeNode{{Key: "a", Title: "甲"}}, Placeholder: "请选择节点"})},
		{"Upload", fyneui.NewUpload(fyneui.UploadConfig{Multiple: true, Hint: "支持拖放"})},
		{"Watermark", fyneui.NewWatermark(fyneui.WatermarkConfig{Text: "内部资料", Content: widget.NewLabel("内容")})},
	}

	for _, tc := range cases {
		if tc.obj == nil {
			t.Fatalf("%s: 构造函数返回 nil", tc.name)
		}
		t.Run(tc.name, func(t *testing.T) {
			w, ok := tc.obj.(fyne.Widget)
			if !ok {
				t.Fatalf("%s: 构造结果未实现 fyne.Widget", tc.name)
			}
			r := test.WidgetRenderer(w)
			if r == nil {
				t.Fatalf("%s: CreateRenderer 返回 nil", tc.name)
			}
			r.Layout(fyne.NewSize(480, 320))
			if ms := r.MinSize(); ms.Width < 0 || ms.Height < 0 {
				t.Fatalf("%s: MinSize 为负值 %v", tc.name, ms)
			}
			_ = r.Objects()
			r.Refresh()
		})
	}
}

// TestFacadeTour 覆盖非控件类的 Tour 门面类型（不打开弹层，只校验配置与状态方法）。
func TestFacadeTour(t *testing.T) {
	tour := fyneui.NewTour(fyneui.TourConfig{
		Steps: []fyneui.TourStep{
			{Title: "第一步", Description: "说明"},
			{Title: "第二步", Description: "说明"},
		},
	})
	if tour.Len() != 2 {
		t.Fatalf("Tour.Len 应为 2，实际 %d", tour.Len())
	}
	if tour.Current() != 0 {
		t.Fatalf("Tour.Current 初始应为 0，实际 %d", tour.Current())
	}
	tour.SetSteps([]fyneui.TourStep{{Title: "唯一步骤", Description: "说明"}})
	if tour.Len() != 1 {
		t.Fatalf("SetSteps 后 Tour.Len 应为 1，实际 %d", tour.Len())
	}
}

// TestFacadeOverlayHost 验证门面转发的浮层宿主：Modal / Confirm / Message 能正常打开与关闭。
func TestFacadeOverlayHost(t *testing.T) {
	host := fyneui.NewOverlayHost(widget.NewLabel("页面内容"))
	if host.Base() == nil {
		t.Fatal("OverlayHost.Base 不应为 nil")
	}
	w := test.NewWindow(host)
	w.Resize(fyne.NewSize(960, 640))
	defer w.Close()

	host.Message(fyneui.MessageConfig{Text: "已保存", Type: fyneui.StatusSuccess, Duration: -1})
	host.ShowModal(fyneui.ModalConfig{Title: "新建任务", Content: widget.NewLabel("表单")})
	if host.ModalCount() != 1 {
		t.Fatalf("ShowModal 后 ModalCount 应为 1，实际 %d", host.ModalCount())
	}
	_ = w.Canvas().Capture()

	host.Confirm(fyneui.ConfirmConfig{Title: "删除任务", Message: "删除后不可恢复", Danger: true})
	if host.ModalCount() != 2 {
		t.Fatalf("Confirm 后 ModalCount 应为 2，实际 %d", host.ModalCount())
	}
	_ = w.Canvas().Capture()

	host.CloseModals()
	if host.ModalCount() != 0 {
		t.Fatalf("CloseModals 后 ModalCount 应为 0，实际 %d", host.ModalCount())
	}
}

// TestFacadeConstantsAndHelpers 验证门面转发的常量、图标与布局排版辅助函数。
func TestFacadeConstantsAndHelpers(t *testing.T) {
	if fyneui.LogDebug == fyneui.LogError || fyneui.LogStdout == fyneui.LogStderr || fyneui.LogRowHeight != 24 {
		t.Fatal("日志级别/来源常量或行高不符")
	}
	if fyneui.TaskPending == fyneui.TaskCanceled || fyneui.TaskRunning == fyneui.TaskFailed {
		t.Fatal("任务状态常量应互不相同")
	}
	if r := fyneui.NewTaskRunner(fyneui.TaskRunnerConfig{}); r.MaxConcurrent() != 4 {
		t.Fatalf("TaskRunner 默认并发应为 4，实际 %d", r.MaxConcurrent())
	}
	if fyneui.ButtonPrimary == fyneui.ButtonDefault || fyneui.ButtonDashed == fyneui.ButtonText {
		t.Fatal("按钮类型常量应互不相同")
	}
	if fyneui.StatusInfo == fyneui.StatusError || fyneui.PresetBlue == fyneui.PresetRed {
		t.Fatal("状态与预设色常量应互不相同")
	}
	if fyneui.FormVertical == fyneui.FormHorizontal || fyneui.FormInline == fyneui.FormVertical {
		t.Fatal("表单布局常量应互不相同")
	}

	if icon := fyneui.IconResource(fyneui.IconSearch, color.NRGBA{A: 0xff}); icon == nil {
		t.Fatal("IconResource 不应为 nil")
	}

	items := []fyne.CanvasObject{
		fyneui.Title("标题", 1),
		fyneui.Text("正文", fyneui.TextSecondary),
		fyneui.Paragraph("段落文本"),
		fyneui.Code("go build ./..."),
		fyneui.Divider(),
		fyneui.DividerText("或者"),
		fyneui.Space(uikit.Spacing4),
		fyneui.HSpace(uikit.Spacing4),
	}
	for i, it := range items {
		if it == nil {
			t.Fatalf("第 %d 个辅助构造返回 nil", i)
		}
	}
	if fyneui.Row(uikit.Spacing2, items...).MinSize().Width == 0 {
		t.Fatal("Row 最小宽度不应为 0")
	}
	if fyneui.Col(uikit.Spacing2, items...).MinSize().Height == 0 {
		t.Fatal("Col 最小高度不应为 0")
	}
	if fyneui.Grid(2, uikit.Spacing2, items...).MinSize().Height == 0 {
		t.Fatal("Grid 最小高度不应为 0")
	}
	if h := fyneui.HeightForWidth(fyneui.Paragraph("用于计算受限宽度下换行文本所需高度的段落文本"), 160); h <= 0 {
		t.Fatalf("HeightForWidth 应返回正高度，实际 %v", h)
	}
	if fyneui.Link("文档", "https://example.com") == nil {
		t.Fatal("Link 不应为 nil")
	}
	if fyneui.ActionLink("打开", func() {}) == nil {
		t.Fatal("ActionLink 不应为 nil")
	}
}
