// Package fyneui 提供 Reims 风格、Ant Design 式的 Fyne 桌面组件库。
//
// 本文件是根包 fyneui 的公开门面：全部组件实现位于 internal/fyneui，
// 根包通过类型别名、常量转发和函数包装保持 github.com/myoldhome/fyne-ui-kit
// 的原始导入路径与公开 API 不变。
package fyneui

import (
	color "image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	impl "github.com/myoldhome/fyne-ui-kit/internal/fyneui"
)

// 类型别名：内部类型与根包类型完全等价，方法集保持一致。
type (
	Alert                  = impl.Alert
	AlertConfig            = impl.AlertConfig
	Breakpoint             = impl.Breakpoint
	ColumnFixed            = impl.ColumnFixed
	ColumnWidthStore       = impl.ColumnWidthStore
	ColumnWidths           = impl.ColumnWidths
	ConfigProvider         = impl.ConfigProvider
	ConfigProviderConfig   = impl.ConfigProviderConfig
	FileColumnWidthStore   = impl.FileColumnWidthStore
	FlexAlign              = impl.FlexAlign
	FlexConfig             = impl.FlexConfig
	FlexDirection          = impl.FlexDirection
	FlexJustify            = impl.FlexJustify
	MemoryColumnWidthStore = impl.MemoryColumnWidthStore
	ResponsiveGridConfig   = impl.ResponsiveGridConfig
	ResponsiveLayoutConfig = impl.ResponsiveLayoutConfig
	SplitDirection         = impl.SplitDirection
	Splitter               = impl.Splitter
	SplitterConfig         = impl.SplitterConfig
	Anchor                 = impl.Anchor
	AnchorConfig           = impl.AnchorConfig
	AnchorItem             = impl.AnchorItem
	AutoComplete           = impl.AutoComplete
	AutoCompleteConfig     = impl.AutoCompleteConfig
	Avatar                 = impl.Avatar
	AvatarConfig           = impl.AvatarConfig
	Badge                  = impl.Badge
	BadgeConfig            = impl.BadgeConfig
	Breadcrumb             = impl.Breadcrumb
	BreadcrumbConfig       = impl.BreadcrumbConfig
	BreadcrumbItem         = impl.BreadcrumbItem
	Button                 = impl.Button
	ButtonConfig           = impl.ButtonConfig
	ButtonType             = impl.ButtonType
	Calendar               = impl.Calendar
	CalendarConfig         = impl.CalendarConfig
	Card                   = impl.Card
	CardConfig             = impl.CardConfig
	Carousel               = impl.Carousel
	CarouselConfig         = impl.CarouselConfig
	Cascader               = impl.Cascader
	CascaderConfig         = impl.CascaderConfig
	CascaderOption         = impl.CascaderOption
	Cell                   = impl.Cell
	CheckboxConfig         = impl.CheckboxConfig
	CircleProgress         = impl.CircleProgress
	CircleProgressConfig   = impl.CircleProgressConfig
	Collapse               = impl.Collapse
	CollapseConfig         = impl.CollapseConfig
	CollapseItem           = impl.CollapseItem
	ColorPicker            = impl.ColorPicker
	ColorPickerConfig      = impl.ColorPickerConfig
	Column                 = impl.Column
	ConfirmConfig          = impl.ConfirmConfig
	DatePicker             = impl.DatePicker
	DatePickerConfig       = impl.DatePickerConfig
	DescriptionItem        = impl.DescriptionItem
	Descriptions           = impl.Descriptions
	DescriptionsConfig     = impl.DescriptionsConfig
	Drawer                 = impl.Drawer
	DrawerConfig           = impl.DrawerConfig
	Dropdown               = impl.Dropdown
	DropdownConfig         = impl.DropdownConfig
	DropdownItem           = impl.DropdownItem
	Empty                  = impl.Empty
	EmptyConfig            = impl.EmptyConfig
	FloatButton            = impl.FloatButton
	FloatButtonConfig      = impl.FloatButtonConfig
	FloatButtonType        = impl.FloatButtonType
	Form                   = impl.Form
	FormItem               = impl.FormItem
	FormLayout             = impl.FormLayout
	FormList               = impl.FormList
	FormListConfig         = impl.FormListConfig
	Icon                   = impl.Icon
	IconButton             = impl.IconButton
	IconButtonConfig       = impl.IconButtonConfig
	IconConfig             = impl.IconConfig
	IconName               = impl.IconName
	Image                  = impl.Image
	ImageConfig            = impl.ImageConfig
	ImageFit               = impl.ImageFit
	Input                  = impl.Input
	InputConfig            = impl.InputConfig
	InputNumber            = impl.InputNumber
	InputNumberConfig      = impl.InputNumberConfig
	List                   = impl.List
	ListConfig             = impl.ListConfig
	ListItem               = impl.ListItem
	LogLevel               = impl.LogLevel
	LogLine                = impl.LogLine
	LogSource              = impl.LogSource
	LogView                = impl.LogView
	LogViewConfig          = impl.LogViewConfig
	MentionOption          = impl.MentionOption
	Mentions               = impl.Mentions
	MentionsConfig         = impl.MentionsConfig
	Menu                   = impl.Menu
	MenuConfig             = impl.MenuConfig
	MenuItem               = impl.MenuItem
	Message                = impl.Message
	MessageConfig          = impl.MessageConfig
	Modal                  = impl.Modal
	ModalConfig            = impl.ModalConfig
	Notification           = impl.Notification
	NotificationConfig     = impl.NotificationConfig
	OverlayHost            = impl.OverlayHost
	Pagination             = impl.Pagination
	PaginationConfig       = impl.PaginationConfig
	PopconfirmConfig       = impl.PopconfirmConfig
	Popover                = impl.Popover
	PopoverConfig          = impl.PopoverConfig
	Preset                 = impl.Preset
	Progress               = impl.Progress
	ProgressConfig         = impl.ProgressConfig
	QRCode                 = impl.QRCode
	QRCodeConfig           = impl.QRCodeConfig
	RadioConfig            = impl.RadioConfig
	RangePicker            = impl.RangePicker
	RangePickerConfig      = impl.RangePickerConfig
	Rate                   = impl.Rate
	RateConfig             = impl.RateConfig
	Result                 = impl.Result
	ResultConfig           = impl.ResultConfig
	SearchBox              = impl.SearchBox
	SearchBoxConfig        = impl.SearchBoxConfig
	Segmented              = impl.Segmented
	SegmentedConfig        = impl.SegmentedConfig
	Select                 = impl.Select
	SelectConfig           = impl.SelectConfig
	SelectOption           = impl.SelectOption
	SelectionMode          = impl.SelectionMode
	Size                   = impl.Size
	Skeleton               = impl.Skeleton
	SkeletonConfig         = impl.SkeletonConfig
	Slider                 = impl.Slider
	SliderConfig           = impl.SliderConfig
	Spin                   = impl.Spin
	Statistic              = impl.Statistic
	StatisticConfig        = impl.StatisticConfig
	Status                 = impl.Status
	StepItem               = impl.StepItem
	Steps                  = impl.Steps
	StepsConfig            = impl.StepsConfig
	Switch                 = impl.Switch
	SwitchConfig           = impl.SwitchConfig
	TabItem                = impl.TabItem
	TabType                = impl.TabType
	Table                  = impl.Table
	TableConfig            = impl.TableConfig
	TableRow               = impl.TableRow
	Tabs                   = impl.Tabs
	TabsConfig             = impl.TabsConfig
	Task                   = impl.Task
	TaskConfig             = impl.TaskConfig
	TaskPanel              = impl.TaskPanel
	TaskPanelConfig        = impl.TaskPanelConfig
	TaskRunner             = impl.TaskRunner
	TaskRunnerConfig       = impl.TaskRunnerConfig
	TaskStatus             = impl.TaskStatus
	Tag                    = impl.Tag
	TagConfig              = impl.TagConfig
	TextPreset             = impl.TextPreset
	TimePicker             = impl.TimePicker
	TimePickerConfig       = impl.TimePickerConfig
	Timeline               = impl.Timeline
	TimelineConfig         = impl.TimelineConfig
	TimelineItem           = impl.TimelineItem
	Tooltip                = impl.Tooltip
	TooltipConfig          = impl.TooltipConfig
	Tour                   = impl.Tour
	TourConfig             = impl.TourConfig
	TourStep               = impl.TourStep
	Transfer               = impl.Transfer
	TransferConfig         = impl.TransferConfig
	TransferItem           = impl.TransferItem
	Tree                   = impl.Tree
	TreeConfig             = impl.TreeConfig
	TreeNode               = impl.TreeNode
	TreeSelect             = impl.TreeSelect
	TreeSelectConfig       = impl.TreeSelectConfig
	Upload                 = impl.Upload
	UploadConfig           = impl.UploadConfig
	UploadFile             = impl.UploadFile
	UploadStatus           = impl.UploadStatus
	Watermark              = impl.Watermark
	WatermarkConfig        = impl.WatermarkConfig
)

// 常量转发：枚举与图标常量保持原类型与取值。
const (
	// 后台任务状态
	TaskPending   = impl.TaskPending
	TaskRunning   = impl.TaskRunning
	TaskSucceeded = impl.TaskSucceeded
	TaskFailed    = impl.TaskFailed
	TaskCanceled  = impl.TaskCanceled
	// 日志级别与来源
	LogDebug  = impl.LogDebug
	LogInfo   = impl.LogInfo
	LogWarn   = impl.LogWarn
	LogError  = impl.LogError
	LogStdout = impl.LogStdout
	LogStderr = impl.LogStderr
	// LogRowHeight 是 LogView 单行固定高度
	LogRowHeight        = impl.LogRowHeight
	ButtonPrimary       = impl.ButtonPrimary
	ButtonDefault       = impl.ButtonDefault
	ButtonDashed        = impl.ButtonDashed
	ButtonText          = impl.ButtonText
	ButtonLink          = impl.ButtonLink
	ButtonDangerOutline = impl.ButtonDangerOutline
	FloatPrimary        = impl.FloatPrimary
	FloatDefault        = impl.FloatDefault
	// 标签在上、控件在下（默认）
	FormVertical = impl.FormVertical
	// 标签在左、控件在右
	FormHorizontal = impl.FormHorizontal
	// 标签与控件同一行并自动换行
	FormInline         = impl.FormInline
	IconPanelLeft      = impl.IconPanelLeft
	IconSearch         = impl.IconSearch
	IconMoon           = impl.IconMoon
	IconSun            = impl.IconSun
	IconMinus          = impl.IconMinus
	IconSquare         = impl.IconSquare
	IconX              = impl.IconX
	IconPlus           = impl.IconPlus
	IconCheck          = impl.IconCheck
	IconCheckCircle    = impl.IconCheckCircle
	IconInfo           = impl.IconInfo
	IconAlert          = impl.IconAlert
	IconUndo           = impl.IconUndo
	IconTrash          = impl.IconTrash
	IconGrid           = impl.IconGrid
	IconList           = impl.IconList
	IconFlag           = impl.IconFlag
	IconUsers          = impl.IconUsers
	IconCalendar       = impl.IconCalendar
	IconFolder         = impl.IconFolder
	IconSliders        = impl.IconSliders
	IconDownload       = impl.IconDownload
	IconChevronDown    = impl.IconChevronDown
	IconChevronRight   = impl.IconChevronRight
	IconChevronLeft    = impl.IconChevronLeft
	IconChevronUp      = impl.IconChevronUp
	IconChevronsUpDown = impl.IconChevronsUpDown
	IconFilter         = impl.IconFilter
	IconRotateCcw      = impl.IconRotateCcw
	IconBox            = impl.IconBox
	IconType           = impl.IconType
	IconBell           = impl.IconBell
	IconTable          = impl.IconTable
	IconMessage        = impl.IconMessage
	IconCompass        = impl.IconCompass
	IconInbox          = impl.IconInbox
	IconInput          = impl.IconInput
	IconFormCheck      = impl.IconFormCheck
	IconClock          = impl.IconClock
	IconUpload         = impl.IconUpload
	IconFileText       = impl.IconFileText
	IconMore           = impl.IconMore
	IconXCircle        = impl.IconXCircle
	IconStar           = impl.IconStar
	IconImage          = impl.IconImage
	IconArrowUp        = impl.IconArrowUp
	// ImageFitContain 保持比例完整显示（默认）。
	ImageFitContain = impl.ImageFitContain
	// ImageFitCover 保持比例铺满并裁切超出部分。
	ImageFitCover = impl.ImageFitCover
	// ImageFitStretch 拉伸填满（不保持比例）。
	ImageFitStretch = impl.ImageFitStretch
	StatusInfo      = impl.StatusInfo
	StatusSuccess   = impl.StatusSuccess
	StatusWarning   = impl.StatusWarning
	StatusError     = impl.StatusError
	PresetDefault   = impl.PresetDefault
	PresetBlue      = impl.PresetBlue
	PresetGreen     = impl.PresetGreen
	PresetOrange    = impl.PresetOrange
	PresetRed       = impl.PresetRed
	PresetGray      = impl.PresetGray
	SizeMiddle      = impl.SizeMiddle
	SizeSmall       = impl.SizeSmall
	SizeLarge       = impl.SizeLarge
	SelectionNone   = impl.SelectionNone
	SelectionSingle = impl.SelectionSingle
	SelectionMulti  = impl.SelectionMulti
	// 下划线页签（默认）
	TabLine = impl.TabLine
	// 胶囊/分段页签
	TabPill         = impl.TabPill
	TextDefault     = impl.TextDefault
	TextSecondary   = impl.TextSecondary
	TextSuccess     = impl.TextSuccess
	TextWarning     = impl.TextWarning
	TextDanger      = impl.TextDanger
	TextDisabled    = impl.TextDisabled
	UploadPending   = impl.UploadPending
	UploadUploading = impl.UploadUploading
	UploadDone      = impl.UploadDone
	UploadError     = impl.UploadError
	UploadCanceled  = impl.UploadCanceled
	// Flex 方向 / 对齐 / 主轴排列
	FlexRow                 = impl.FlexRow
	FlexColumn              = impl.FlexColumn
	FlexAlignStretch        = impl.FlexAlignStretch
	FlexAlignStart          = impl.FlexAlignStart
	FlexAlignCenter         = impl.FlexAlignCenter
	FlexAlignEnd            = impl.FlexAlignEnd
	FlexJustifyStart        = impl.FlexJustifyStart
	FlexJustifyCenter       = impl.FlexJustifyCenter
	FlexJustifyEnd          = impl.FlexJustifyEnd
	FlexJustifySpaceBetween = impl.FlexJustifySpaceBetween
	FlexJustifySpaceAround  = impl.FlexJustifySpaceAround
	// 响应式断点
	BreakpointXS = impl.BreakpointXS
	BreakpointSM = impl.BreakpointSM
	BreakpointMD = impl.BreakpointMD
	BreakpointLG = impl.BreakpointLG
	BreakpointXL = impl.BreakpointXL
	// Splitter 方向
	SplitHorizontal = impl.SplitHorizontal
	SplitVertical   = impl.SplitVertical
	// 表格固定列位置
	ColumnFixedNone  = impl.ColumnFixedNone
	ColumnFixedLeft  = impl.ColumnFixedLeft
	ColumnFixedRight = impl.ColumnFixedRight
	// 内置 locale 与文案键
	LocaleZhCN                    = impl.LocaleZhCN
	LocaleEnUS                    = impl.LocaleEnUS
	LocaleKeyTableEmpty           = impl.LocaleKeyTableEmpty
	LocaleKeyEmptyDefault         = impl.LocaleKeyEmptyDefault
	LocaleKeyLogViewEmpty         = impl.LocaleKeyLogViewEmpty
	LocaleKeyLogViewNoMatch       = impl.LocaleKeyLogViewNoMatch
	LocaleKeyLogViewNoMatchDetail = impl.LocaleKeyLogViewNoMatchDetail
	LocaleKeyTaskPanelEmpty       = impl.LocaleKeyTaskPanelEmpty
	LocaleKeyTransferEmpty        = impl.LocaleKeyTransferEmpty
	LocaleKeyCommonOK             = impl.LocaleKeyCommonOK
	LocaleKeyCommonCancel         = impl.LocaleKeyCommonCancel
)

// 函数与构造函数转发：签名中的类型均指向根包别名。
// ActionLink 创建点击式链接（不跳转，执行回调）。
func ActionLink(s string, onTap func()) *Button {
	return impl.ActionLink(s, onTap)
}

// Code 创建等宽代码文本块。
func Code(s string) fyne.CanvasObject {
	return impl.Code(s)
}

// Col 把子元素按固定间距垂直排列（子元素撑满宽度）。
func Col(gap float32, items ...fyne.CanvasObject) *fyne.Container {
	return impl.Col(gap, items...)
}

// Divider 创建一条 1px 分割线（颜色取 --border）。
func Divider() fyne.CanvasObject {
	return impl.Divider()
}

// DividerText 创建带文字的分割线，如「—— 或者 ——」。
func DividerText(s string) fyne.CanvasObject {
	return impl.DividerText(s)
}

// Grid 创建等宽 cols 列的栅格布局。
func Grid(cols int, gap float32, items ...fyne.CanvasObject) *fyne.Container {
	return impl.Grid(cols, gap, items...)
}

// HSpace 创建一个宽度为 w 的水平占位，可用于把后续元素推到右侧。
func HSpace(w float32) fyne.CanvasObject {
	return impl.HSpace(w)
}

// HeightForWidth 按给定宽度计算对象所需高度，使自动换行文本在受限宽度下获得正确行高。 无法感知宽度的对象回退到 MinSize().Height。
func HeightForWidth(obj fyne.CanvasObject, width float32) float32 {
	return impl.HeightForWidth(obj, width)
}

// BreakpointForWidth 返回给定宽度命中的最大断点。
func BreakpointForWidth(width float32) Breakpoint { return impl.BreakpointForWidth(width) }

// BreakpointWidth 返回断点的起始宽度（px）。
func BreakpointWidth(bp Breakpoint) float32 { return impl.BreakpointWidth(bp) }

// ActiveLocale 返回当前生效的 locale 标识。
func ActiveLocale() string { return impl.ActiveLocale() }

// LocaleText 返回当前生效 locale 下某个文案键的文案。
func LocaleText(key string) string { return impl.LocaleText(key) }

// SetLocale 切换全局默认 locale 并通知已订阅组件。
func SetLocale(locale string) { impl.SetLocale(locale) }

// NewFileColumnWidthStore 创建基于本地 JSON 文件的列宽存储。
func NewFileColumnWidthStore(path string) (*FileColumnWidthStore, error) {
	return impl.NewFileColumnWidthStore(path)
}

// NewMemoryColumnWidthStore 创建内存列宽存储。
func NewMemoryColumnWidthStore() *MemoryColumnWidthStore {
	return impl.NewMemoryColumnWidthStore()
}

// NewConfigProvider 创建配置提供者并激活其 locale。
func NewConfigProvider(cfg ConfigProviderConfig, child fyne.CanvasObject) *ConfigProvider {
	return impl.NewConfigProvider(cfg, child)
}

// NewFlex 创建弹性布局容器。
func NewFlex(cfg FlexConfig, items ...fyne.CanvasObject) *fyne.Container {
	return impl.NewFlex(cfg, items...)
}

// NewSplitter 创建可拖动的分隔面板。
func NewSplitter(cfg SplitterConfig) *Splitter {
	return impl.NewSplitter(cfg)
}

// ResponsiveGrid 创建随可用宽度自动切换列数的栅格容器。
func ResponsiveGrid(cfg ResponsiveGridConfig, items ...fyne.CanvasObject) *fyne.Container {
	return impl.ResponsiveGrid(cfg, items...)
}

// ResponsiveLayout 创建按可用宽度在 Wide / Narrow 两套布局间切换的容器。
func ResponsiveLayout(cfg ResponsiveLayoutConfig, items ...fyne.CanvasObject) *fyne.Container {
	return impl.ResponsiveLayout(cfg, items...)
}

// IconResource 按图标名与颜色生成可被 canvas.Image 渲染的 SVG 资源（按名+色缓存）。
func IconResource(name IconName, col color.Color) fyne.Resource {
	return impl.IconResource(name, col)
}

// Link 创建跳转链接（系统浏览器打开）。
func Link(s, url string) *widget.Hyperlink {
	return impl.Link(s, url)
}

// NewAlert 创建提示条。
func NewAlert(cfg AlertConfig) *Alert {
	return impl.NewAlert(cfg)
}

// NewAnchor 创建锚点导航；Active 为空时默认第一项。
func NewAnchor(cfg AnchorConfig) *Anchor {
	return impl.NewAnchor(cfg)
}

// NewAutoComplete 创建自动完成输入框。
func NewAutoComplete(cfg AutoCompleteConfig) *AutoComplete {
	return impl.NewAutoComplete(cfg)
}

// NewAvatar 创建头像。
func NewAvatar(cfg AvatarConfig) *Avatar {
	return impl.NewAvatar(cfg)
}

// NewBadge 创建徽标。
func NewBadge(cfg BadgeConfig) *Badge {
	return impl.NewBadge(cfg)
}

// NewBreadcrumb 创建面包屑导航。
func NewBreadcrumb(cfg BreadcrumbConfig) *Breadcrumb {
	return impl.NewBreadcrumb(cfg)
}

// NewButton 创建按钮。
func NewButton(cfg ButtonConfig) *Button {
	return impl.NewButton(cfg)
}

// NewCalendar 创建日历。
func NewCalendar(cfg CalendarConfig) *Calendar {
	return impl.NewCalendar(cfg)
}

// NewCard 创建卡片。
func NewCard(cfg CardConfig) *Card {
	return impl.NewCard(cfg)
}

// NewCarousel 创建走马灯。Items 中的每项会被拉伸到 Carousel 尺寸（默认 480×240）。
func NewCarousel(cfg CarouselConfig) *Carousel {
	return impl.NewCarousel(cfg)
}

// NewCascader 创建级联选择器。
func NewCascader(cfg CascaderConfig) *Cascader {
	return impl.NewCascader(cfg)
}

// NewCheckbox 创建多选框（复用 Fyne Check，外观由 Reims 主题统一着色）。
func NewCheckbox(cfg CheckboxConfig) *widget.Check {
	return impl.NewCheckbox(cfg)
}

// NewCircleProgress 创建环形进度。
func NewCircleProgress(cfg CircleProgressConfig) *CircleProgress {
	return impl.NewCircleProgress(cfg)
}

// NewCollapse 创建折叠面板。
func NewCollapse(cfg CollapseConfig) *Collapse {
	return impl.NewCollapse(cfg)
}

// NewColorPicker 创建颜色选择器。
func NewColorPicker(cfg ColorPickerConfig) *ColorPicker {
	return impl.NewColorPicker(cfg)
}

// NewDatePicker 创建日期选择器。
func NewDatePicker(cfg DatePickerConfig) *DatePicker {
	return impl.NewDatePicker(cfg)
}

// NewDescriptions 创建描述列表。
func NewDescriptions(cfg DescriptionsConfig) *Descriptions {
	return impl.NewDescriptions(cfg)
}

// NewDropdown 创建下拉菜单触发器。
func NewDropdown(cfg DropdownConfig) *Dropdown {
	return impl.NewDropdown(cfg)
}

// NewEmpty 创建空状态。
func NewEmpty(cfg EmptyConfig) *Empty {
	return impl.NewEmpty(cfg)
}

// NewFloatButton 创建悬浮按钮。
func NewFloatButton(cfg FloatButtonConfig) *FloatButton {
	return impl.NewFloatButton(cfg)
}

// NewForm 创建表单。
func NewForm(items ...FormItem) *Form {
	return impl.NewForm(items...)
}

// NewFormList 创建动态表单列表。
func NewFormList(cfg FormListConfig) *FormList {
	return impl.NewFormList(cfg)
}

// NewIcon 创建图标控件。
func NewIcon(cfg IconConfig) *Icon {
	return impl.NewIcon(cfg)
}

// NewIconButton 创建图标按钮。
func NewIconButton(cfg IconButtonConfig) *IconButton {
	return impl.NewIconButton(cfg)
}

// NewImage 创建图片组件。
func NewImage(cfg ImageConfig) *Image {
	return impl.NewImage(cfg)
}

// NewInput 创建输入框。
func NewInput(cfg InputConfig) *Input {
	return impl.NewInput(cfg)
}

// NewInputNumber 创建数字输入框。
func NewInputNumber(cfg InputNumberConfig) *InputNumber {
	return impl.NewInputNumber(cfg)
}

// NewList 创建列表。
func NewList(cfg ListConfig) *List {
	return impl.NewList(cfg)
}

// NewLogView 创建实时日志视图。
func NewLogView(cfg LogViewConfig) *LogView {
	return impl.NewLogView(cfg)
}

// NewMentions 创建提及输入框。
func NewMentions(cfg MentionsConfig) *Mentions {
	return impl.NewMentions(cfg)
}

// NewMenu 创建导航菜单。
func NewMenu(cfg MenuConfig) *Menu {
	return impl.NewMenu(cfg)
}

// NewOverlayHost 用页面根内容创建浮层宿主。
func NewOverlayHost(base fyne.CanvasObject) *OverlayHost {
	return impl.NewOverlayHost(base)
}

// NewPagination 创建分页器。
func NewPagination(cfg PaginationConfig) *Pagination {
	return impl.NewPagination(cfg)
}

// NewProgress 创建进度条。
func NewProgress(cfg ProgressConfig) *Progress {
	return impl.NewProgress(cfg)
}

// NewQRCode 创建二维码组件。
func NewQRCode(cfg QRCodeConfig) *QRCode {
	return impl.NewQRCode(cfg)
}

// NewRadio 创建单选框组（复用 Fyne RadioGroup）。
func NewRadio(cfg RadioConfig) *widget.RadioGroup {
	return impl.NewRadio(cfg)
}

// NewRangePicker 创建日期范围选择器。
func NewRangePicker(cfg RangePickerConfig) *RangePicker {
	return impl.NewRangePicker(cfg)
}

// NewRate 创建评分组件。
func NewRate(cfg RateConfig) *Rate {
	return impl.NewRate(cfg)
}

// NewResult 创建结果页。
func NewResult(cfg ResultConfig) *Result {
	return impl.NewResult(cfg)
}

// NewSearchBox 创建搜索框。
func NewSearchBox(cfg SearchBoxConfig) *SearchBox {
	return impl.NewSearchBox(cfg)
}

// NewSegmented 创建分段控件。
func NewSegmented(cfg SegmentedConfig) *Segmented {
	return impl.NewSegmented(cfg)
}

// NewSelect 创建选择器。
func NewSelect(cfg SelectConfig) *Select {
	return impl.NewSelect(cfg)
}

// NewSelectStrings 用字符串切片快速创建选择器。
func NewSelectStrings(options []string, value string, onChanged func(string)) *Select {
	return impl.NewSelectStrings(options, value, onChanged)
}

// NewSkeleton 创建骨架屏。
func NewSkeleton(cfg SkeletonConfig) *Skeleton {
	return impl.NewSkeleton(cfg)
}

// NewSlider 创建滑块。
func NewSlider(cfg SliderConfig) *Slider {
	return impl.NewSlider(cfg)
}

// NewSpin 创建加载指示器；返回后默认已开始旋转。
func NewSpin() *Spin {
	return impl.NewSpin()
}

// NewStatistic 创建统计数值。
func NewStatistic(cfg StatisticConfig) *Statistic {
	return impl.NewStatistic(cfg)
}

// NewSteps 创建步骤条。
func NewSteps(cfg StepsConfig) *Steps {
	return impl.NewSteps(cfg)
}

// NewSwitch 创建开关。
func NewSwitch(cfg SwitchConfig) *Switch {
	return impl.NewSwitch(cfg)
}

// NewTable 创建表格。
func NewTable(cfg TableConfig) *Table {
	return impl.NewTable(cfg)
}

// NewTabs 创建页签容器。
func NewTabs(cfg TabsConfig) *Tabs {
	return impl.NewTabs(cfg)
}

// NewTaskRunner 创建后台任务运行器。
func NewTaskRunner(cfg TaskRunnerConfig) *TaskRunner {
	return impl.NewTaskRunner(cfg)
}

// NewTaskPanel 创建任务面板。
func NewTaskPanel(cfg TaskPanelConfig) *TaskPanel {
	return impl.NewTaskPanel(cfg)
}

// NewTag 创建标签。
func NewTag(cfg TagConfig) *Tag {
	return impl.NewTag(cfg)
}

// NewTimePicker 创建时间选择器。
func NewTimePicker(cfg TimePickerConfig) *TimePicker {
	return impl.NewTimePicker(cfg)
}

// NewTimeline 创建时间轴。
func NewTimeline(cfg TimelineConfig) *Timeline {
	return impl.NewTimeline(cfg)
}

// NewTooltip 用触发元素与提示配置创建 Tooltip。
func NewTooltip(content fyne.CanvasObject, cfg TooltipConfig) *Tooltip {
	return impl.NewTooltip(content, cfg)
}

// NewTour 创建引导。
func NewTour(cfg TourConfig) *Tour {
	return impl.NewTour(cfg)
}

// NewTransfer 创建穿梭框。
func NewTransfer(cfg TransferConfig) *Transfer {
	return impl.NewTransfer(cfg)
}

// NewTree 创建树形控件。
func NewTree(cfg TreeConfig) *Tree {
	return impl.NewTree(cfg)
}

// NewTreeSelect 创建树选择器。
func NewTreeSelect(cfg TreeSelectConfig) *TreeSelect {
	return impl.NewTreeSelect(cfg)
}

// NewUpload 创建上传组件。
func NewUpload(cfg UploadConfig) *Upload {
	return impl.NewUpload(cfg)
}

// NewWatermark 创建水印容器。
func NewWatermark(cfg WatermarkConfig) *Watermark {
	return impl.NewWatermark(cfg)
}

// Paragraph 创建自动换行的段落。
func Paragraph(s string) *widget.Label {
	return impl.Paragraph(s)
}

// Row 把子元素按固定间距水平排列（垂直居中）。
func Row(gap float32, items ...fyne.CanvasObject) *fyne.Container {
	return impl.Row(gap, items...)
}

// Space 创建一个高度为 h 的垂直间距占位。
func Space(h float32) fyne.CanvasObject {
	return impl.Space(h)
}

// Text 创建一段带语义色的正文。
func Text(s string, preset TextPreset) fyne.CanvasObject {
	return impl.Text(s, preset)
}

// Title 创建分级标题（level 1..5，对应字号 24/20/16/15/14，粗体）。
func Title(s string, level int) fyne.CanvasObject {
	return impl.Title(s, level)
}
