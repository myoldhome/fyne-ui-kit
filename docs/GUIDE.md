# 使用指南

本页按使用场景归并常用组合片段，配合以下资料阅读：

- 完整可运行示例：[`examples/basic/main.go`](../examples/basic/main.go)（`go run ./examples/basic`）
- 配置字段、方法签名与枚举：[API 参考](API.md)
- 组件索引：[组件总表](COMPONENTS.md)
- 主题与字体：[主题与字体](THEME.md)
- 返回：[README](../README.md)

> 约定：片段假设已设置主题（`a.Settings().SetTheme(uikit.New())`），并把页面根内容交给 `fyneui.NewOverlayHost(...)` 托管；下文中的 `host` 即该宿主，`window` 为 `fyne.Window`，`time`、`color`、`fmt` 等标准库包按需导入。

## 目录

- [浮层与反馈](#浮层与反馈)
- [表单与基础控件](#表单与基础控件)
- [数据展示](#数据展示)
- [选择器](#选择器)
- [日期与时间](#日期与时间)
- [表格与树](#表格与树)
- [上传](#上传)
- [媒体与引导](#媒体与引导)
- [日志视图](#日志视图)
- [任务运行与任务面板](#任务运行与任务面板)

## 浮层与反馈

Modal / Confirm / Drawer / Popover / Popconfirm / Message / Notification 均由 `OverlayHost` 在页面画布内绘制，不弹出系统窗口。

### 对话框与确认框

`ShowModal` 支持描述文字、`Validate` 校验与 `DisableOK`；`Confirm` 是危险操作确认的快捷形式。

```go
host.ShowModal(fyneui.ModalConfig{
	Title:       "新建项目",
	Description: "项目创建后可在工作台继续添加任务。",
	Content:     fyneui.NewInput(fyneui.InputConfig{Placeholder: "项目名称"}),
	Width:       480,
	Validate:    func() bool { return true }, // 返回 false 保持打开
	OnOK:        func() { /* ... */ },
})

host.Confirm(fyneui.ConfirmConfig{
	Title:   "删除项目",
	Message: "删除后不可恢复，确定继续吗？",
	Danger:  true,
	OKText:  "删除",
	OnOK:    func() { /* ... */ },
})
```

### 抽屉、气泡卡片与气泡确认

`ShowDrawer` 支持左右停靠与 `Footer`；`ShowPopover` 相对锚点定位并自动翻转夹取；`ShowPopconfirm` 是轻量确认气泡。

```go
// 抽屉、气泡卡片与气泡确认
var drawer *fyneui.Drawer
drawer = host.ShowDrawer(fyneui.DrawerConfig{
	Title: "任务详情", Width: 420,
	Content: fyneui.Col(12, fyneui.Text("抽屉正文", fyneui.TextDefault)),
	Footer: fyneui.Row(8, fyneui.NewButton(fyneui.ButtonConfig{
		Text: "关闭", OnTapped: func() { drawer.Close() },
	})),
})

pop := host.ShowPopover(fyneui.PopoverConfig{
	Anchor: anchorBtn, Placement: "bottom", Width: 220,
	Content: fyneui.Text("气泡内容", fyneui.TextSecondary),
})
_ = pop // 点击外部或 pop.Close() 关闭

host.ShowPopconfirm(deleteBtn, fyneui.PopconfirmConfig{
	Title: "归档项目", Description: "归档后成员只能查看。",
	OKText: "归档", Danger: true,
	OnConfirm: func() { /* 确认 */ },
	OnCancel:  func() { /* 取消或点击外部 */ },
})
```

### 文字提示与通知

`Tooltip` 包裹触发元素、悬停显示；`Notification` 在右上角堆叠，可带操作文本与自动关闭。

```go
tip := fyneui.NewTooltip(
	fyneui.NewBadge(fyneui.BadgeConfig{Text: "悬停查看", Soft: true}),
	fyneui.TooltipConfig{Text: "逾期按截止日期与今天比较计算", Placement: "top"},
)

notice := host.Notification(fyneui.NotificationConfig{
	Title:       "同步完成",
	Description: "MES 网关的 3 条产线数据已同步。",
	Type:        fyneui.StatusSuccess,
	ActionText:  "查看任务",
	OnAction:    func() { /* ... */ },
})
_ = notice // notice.Close() 可手动关闭；host.CloseNotifications() 清空全部
```

## 表单与基础控件

### 图标、分段与搜索框

带图标按钮、分段控制器、搜索框与徽标头像的常用组合。

```go
btn := fyneui.NewButton(fyneui.ButtonConfig{
	Text: "新建任务", Type: fyneui.ButtonPrimary, IconName: fyneui.IconPlus,
	OnTapped: func() { /* ... */ },
})

iconBtn := fyneui.NewIconButton(fyneui.IconButtonConfig{
	Icon: fyneui.IconTrash, Size: 14, Box: 26, Danger: true,
	OnTapped: func() { /* ... */ },
})

seg := fyneui.NewSegmented(fyneui.SegmentedConfig{
	Options: []string{"全部", "待办", "进行中", "已完成", "已逾期"},
	Selected: 0, FullWidth: true,
	OnChanged: func(i int) { /* ... */ },
})

search := fyneui.NewSearchBox(fyneui.SearchBoxConfig{
	Placeholder: "搜索任务、项目或负责人", Width: 240,
	OnChanged: func(s string) { /* ... */ },
})

badge := fyneui.NewBadge(fyneui.BadgeConfig{
	Text: "进行中", Soft: true, DotBefore: true, Preset: fyneui.PresetBlue,
})
avatar := fyneui.NewAvatar(fyneui.AvatarConfig{Text: "林工", Square: true})
```

### 表单布局与动态表单

`Form` 支持纵向 / 横向 / 内联布局与行级校验；`FormList` 提供动态增删行。

```go
// Form：纵向（默认）/ 横向 / 内联
form := fyneui.NewForm(
	fyneui.FormItem{Label: "项目名称", Required: true, Control: fyneui.NewInput(fyneui.InputConfig{})},
	fyneui.FormItem{Label: "负责人", Control: fyneui.NewSelect(fyneui.SelectConfig{Options: opts})},
)
form.SetLayout(fyneui.FormHorizontal) // 或 fyneui.FormInline
form.SetLabelWidth(96)
form.AddItem(fyneui.FormItem{Label: "备注", Control: fyneui.NewInput(fyneui.InputConfig{})})
form.RemoveItem(2)
form.Validate() // 校验并显示行级错误

// FormList：动态增删行
list := fyneui.NewFormList(fyneui.FormListConfig{
	Items: []fyne.CanvasObject{fyneui.NewInput(fyneui.InputConfig{Text: "里程碑 1"})},
	AddText: "添加里程碑", MinItems: 1, MaxItems: 4,
	NewItem:   func(index int) fyne.CanvasObject { return fyneui.NewInput(fyneui.InputConfig{}) },
	OnChanged: func(count int) { /* 当前行数 */ },
})
list.Add()
list.Remove(0)
```

## 数据展示

### 数据表格

基础表格：列宽权重、排序、状态标签单元格与多选。

```go
table := fyneui.NewTable(fyneui.TableConfig{
	Selection: fyneui.SelectionMulti,
	Columns: []fyneui.Column{
		{Key: "name", Title: "项目 / 任务", Weight: 1.5, Sortable: true},
		{Key: "owner", Title: "负责人", Weight: 0.8, Sortable: true},
		{Key: "progress", Title: "进度", Weight: 0.8, Sortable: true,
			// 默认数值/百分比按数值排序；需要自定义规则时可设置 Sorter: func(a, b TableRow) int。
		},
		{Key: "status", Title: "状态", Weight: 0.9, Render: func(r fyneui.TableRow) fyneui.Cell {
			return fyneui.Cell{Text: r["status"].(string), Tag: true, Preset: fyneui.PresetBlue}
		}},
	},
	Rows: []fyneui.TableRow{
		{"id": "1", "name": "MES 二期 · 工单模块", "owner": "林工", "progress": 72, "status": "进行中"},
		{"id": "2", "name": "SMT 产线数据采集", "owner": "王工", "progress": 100, "status": "已完成"},
	},
	OnSelectionChanged: func(keys []string) { /* 选中的行 id */ },
})
```

### 表格展开行、固定列与列宽持久化

```go
store := fyneui.NewMemoryColumnWidthStore()

table = fyneui.NewTable(fyneui.TableConfig{
	RowKey:     "id",
	TableKey:   "orders",
	WidthStore: store, // 也可用 NewFileColumnWidthStore("data/column-widths.json")
	Columns: []fyneui.Column{
		{Key: "id", Title: "单号", Width: 120, Fixed: fyneui.ColumnFixedLeft, Resizable: true},
		{Key: "customer", Title: "客户", Weight: 1},
		{Key: "status", Title: "状态", Weight: 1},
		{Key: "action", Title: "操作", Width: 76, Fixed: fyneui.ColumnFixedRight},
	},
	Rows:              rows,
	ExpandedRowKeys:   []string{"1"},
	ExpandedRowRender: func(row fyneui.TableRow, index int) fyne.CanvasObject {
		return fyneui.Text(fmt.Sprintf("详情：%v（索引 %d）", row["customer"], index), fyneui.TextSecondary)
	},
	RowExpandable: func(row fyneui.TableRow) bool { return true },
	OnRowExpand:   func(key string, expanded bool) { /* 展开/收起 */ },
})

table.ExpandRow("2")           // 展开行 2
table.ToggleRowExpanded("2")   // 切换行 2
table.SetColumnWidth("id", 160) // 写入 WidthStore 并回填 ColumnWidths
table.ResetColumnWidths()       // 恢复 Column.Width，清空 Store 记录
```

### 展示、统计与分页

面包屑、步骤条、描述列表、统计数值、环形进度、骨架屏、折叠面板与分页。

```go
// 面包屑 + 步骤条
crumb := fyneui.NewBreadcrumb(fyneui.BreadcrumbConfig{
	Items: []fyneui.BreadcrumbItem{
		{Label: "工作区", OnTapped: func() { /* 返回工作区 */ }},
		{Label: "任务列表"},
	},
})
steps := fyneui.NewSteps(fyneui.StepsConfig{
	Current: 1,
	Items: []fyneui.StepItem{
		{Title: "需求确认", Description: "范围已确认"},
		{Title: "方案设计", Description: "评审中"},
		{Title: "验收上线", Description: "待发布"},
	},
	OnChange: func(i int) { /* 点击切换步骤 */ },
})

// 描述列表 + 统计数值
desc := fyneui.NewDescriptions(fyneui.DescriptionsConfig{
	Title: "项目信息", Column: 3,
	Items: []fyneui.DescriptionItem{
		{Label: "负责人", Value: "林工"},
		{Label: "项目说明", Value: "统一官网信息架构与移动端适配。", Span: 3},
	},
})
stat := fyneui.NewStatistic(fyneui.StatisticConfig{
	Title: "逾期", Value: "1", Suffix: "项", Footnote: "需尽快处理", Status: fyneui.StatusError,
})

// 环形进度 + 骨架屏
ring := fyneui.NewCircleProgress(fyneui.CircleProgressConfig{Value: 68, Size: 84})
skeleton := fyneui.NewSkeleton(fyneui.SkeletonConfig{Width: 320, Avatar: true, ShowTitle: true, Lines: 3})

// 折叠面板 + 分页
collapse := fyneui.NewCollapse(fyneui.CollapseConfig{
	Active: []string{"flow"},
	Items: []fyneui.CollapseItem{
		{Key: "flow", Title: "任务如何流转？", Content: fyneui.Text("待办 → 进行中 → 已完成", fyneui.TextSecondary)},
	},
})
pager := fyneui.NewPagination(fyneui.PaginationConfig{
	Total: 86, PageSize: 20, Current: 1,
	OnChange: func(page int) { /* 加载第 page 页 */ },
})
```

### 列表、时间轴与结果页

```go
list := fyneui.NewList(fyneui.ListConfig{
	Bordered: true,
	Items: []fyneui.ListItem{
		{Avatar: "林", Title: "林工", Description: "项目经理", Meta: "10 分钟前",
			Extra: fyneui.NewTag(fyneui.TagConfig{Text: "进行中", Preset: fyneui.PresetBlue})},
		{Title: "赵工（已停用）", Disabled: true},
	},
	OnItemTapped: func(index int, item fyneui.ListItem) { /* 点击行 */ },
})

timeline := fyneui.NewTimeline(fyneui.TimelineConfig{Items: []fyneui.TimelineItem{
	{Title: "需求确认", Time: "2026-12-20", Status: fyneui.StatusSuccess, Description: "范围与验收标准已确认。"},
	{Title: "开发联调", Time: "2026-12-28", Status: fyneui.StatusInfo},
}})

result := fyneui.NewResult(fyneui.ResultConfig{
	Status: fyneui.StatusSuccess, Title: "提交成功",
	SubTitle: "项目「MES 二期实施」已创建。",
	Extra: fyneui.Row(8, fyneui.NewButton(fyneui.ButtonConfig{Text: "查看详情", Type: fyneui.ButtonPrimary})),
})
```

## 选择器

### 下拉选择增强

`Select` 支持多选、搜索过滤、清空与 Tag 折叠；`AutoComplete` 随输入实时过滤候选。

```go
// Select：多选 + 搜索 + 清空 + Tag 折叠
projects := fyneui.NewSelect(fyneui.SelectConfig{
	Multiple: true, Searchable: true, AllowClear: true, MaxTagCount: 3,
	Placeholder: "请选择项目",
	Values: []string{"mes", "smt"},
	Options: []fyneui.SelectOption{
		{Label: "MES 二期实施", Value: "mes"},
		{Label: "SMT 产线数据采集", Value: "smt"},
		{Label: "EAM 设备点检", Value: "eam"},
	},
	OnChangedMulti: func(values []string) { /* 多选值 */ },
})
projects.SetValues([]string{"eam"})
projects.Clear()            // 清空选中
projects.Open()             // 代码打开下拉
_ = projects.SelectedValues()

// AutoComplete：输入过滤 + 选中回填
auto := fyneui.NewAutoComplete(fyneui.AutoCompleteConfig{
	Options: []string{"MES 二期实施", "SMT 产线数据采集", "EAM 设备点检"},
	OnChanged:  func(text string) { /* 输入变化 */ },
	OnSelected: func(text string) { /* 点击候选项或回车 */ },
})
```

### 级联与树选择

`Cascader` 多列级联；`TreeSelect` 复用 `Tree` 的单选 / 多选弹层。

```go
// Cascader：多列级联；ChangeOnSelect=true 时点非叶子也提交
cascader := fyneui.NewCascader(fyneui.CascaderConfig{
	Value: []string{"fj", "zz"},
	Options: []fyneui.CascaderOption{
		{Label: "福建", Value: "fj", Children: []fyneui.CascaderOption{
			{Label: "漳州", Value: "zz"}, {Label: "厦门", Value: "xm"},
		}},
	},
	OnChanged: func(path []string) { /* ["fj", "zz"] */ },
})

// TreeSelect：单选点击即提交；Multiple=true 时复选并点击「确定」
treeSel := fyneui.NewTreeSelect(fyneui.TreeSelectConfig{
	DefaultExpandAll: true,
	Value: "mes-orders",
	Nodes: []fyneui.TreeNode{
		{Key: "mes", Title: "MES 二期实施", Children: []fyneui.TreeNode{
			{Key: "mes-orders", Title: "工单模块"},
			{Key: "mes-picking", Title: "领料流程"},
		}},
	},
	OnChanged: func(key string) { /* 单选 key */ },
})
```

### 颜色选择

默认色板由主题令牌派生，也可通过 `Presets` 指定。

```go
// 颜色选择：默认色板由主题令牌派生，也可通过 Presets 指定
picker := fyneui.NewColorPicker(fyneui.ColorPickerConfig{
	Value:      color.NRGBA{R: 0, G: 122, B: 255, A: 255},
	AllowClear: true,
	OnChanged:  func(c color.Color) {},
})
```

## 日期与时间

### 日期与时间选择

```go
// 日期 / 时间选择
date := fyneui.NewDatePicker(fyneui.DatePickerConfig{
	Value: time.Now(),
	OnChanged: func(t time.Time) { /* 选中日期，弹层自动关闭 */ },
})
clock := fyneui.NewTimePicker(fyneui.TimePickerConfig{
	Value: time.Now(), MinuteStep: 15,
	OnChanged: func(t time.Time) { /* 点击「确定」或「此刻」后提交 */ },
})
```

### 月份年份与日期范围

`DatePicker` 通过 `Mode` 切换月份 / 年份面板；`RangePicker` 两次点击选择范围，反向选择自动排序。

```go
// DatePicker：日期 / 月份 / 年份模式与禁用日期
month := fyneui.NewDatePicker(fyneui.DatePickerConfig{
	Mode: "month",              // "" 或 "date" | "month" | "year"
	Value: time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local),
	DisabledDate: func(d time.Time) bool { return d.Month() < time.April },
	OnChanged: func(t time.Time) { /* 2026-04-01，显示格式 2006-01 */ },
})

// RangePicker：两次点击选范围，反向选择自动排序
rangePicker := fyneui.NewRangePicker(fyneui.RangePickerConfig{
	Start: time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local),
	End:   time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local),
	DisabledDate: func(d time.Time) bool { return d.After(time.Now()) },
	OnChanged: func(start, end time.Time) { /* 完整范围提交 */ },
})
```

### 日历

周一开头、可禁用日期、可翻月与回到今天。

```go
// 日历：周一开头、可禁用日期、可翻月 / 回到今天
cal := fyneui.NewCalendar(fyneui.CalendarConfig{
	Value:        time.Now(),
	DisabledDate: func(d time.Time) bool { return d.Weekday() == time.Sunday },
	OnChanged:    func(d time.Time) {},
})
```

## 表格与树

### 表格进阶

列筛选、列宽拖拽、汇总行、树形数据与单元格编辑。

```go
// Table：列筛选 / 列宽拖拽 / 汇总行 / 树形数据 / 单元格编辑
table := fyneui.NewTable(fyneui.TableConfig{
	RowKey:           "id",
	TreeChildrenKey:  "children",
	DefaultExpandAll: true,
	Columns: []fyneui.Column{
		{Key: "name", Title: "项目 / 任务", Weight: 2.2, Sortable: true, Filterable: true, Resizable: true, MinWidth: 180},
		{Key: "status", Title: "状态", Weight: 1.0, Filterable: true},
		{Key: "progress", Title: "进度", Weight: 0.8, Editable: true},
	},
	Rows: rows, // 子节点放在 row["children"]（[]TableRow）
	Summary: func(rows []fyneui.TableRow) fyneui.TableRow {
		return fyneui.TableRow{"name": fmt.Sprintf("共 %d 个节点", len(rows))}
	},
	OnCellEdited: func(rowKey, colKey string, value string) bool {
		return true // 返回 false 拒绝写回，编辑器保持打开
	},
})
table.OpenColumnFilter("status") // 代码打开列筛选弹层
table.ExpandAll()
table.OpenCellEditor("t1", "progress")
table.CommitEdit()
table.CancelEdit()
```

### 树形控件基础

展开 / 选中 / 复选级联。

```go
// 树形控件：展开 / 选中 / 复选级联
tree := fyneui.NewTree(fyneui.TreeConfig{
	Checkable: true,
	DefaultExpandAll: true,
	ExpandedKeys: []string{"mes"},
	Nodes: []fyneui.TreeNode{
		{Key: "mes", Title: "MES 二期实施", Children: []fyneui.TreeNode{
			{Key: "orders", Title: "工单模块"},
			{Key: "picking", Title: "领料流程"},
		}},
		{Key: "legacy", Title: "旧版报表（已停用）", Disabled: true},
	},
	OnSelect: func(key string) { /* 选中节点 */ },
	OnCheck:  func(keys []string) { /* 勾选结果（父节点级联子节点） */ },
})
tree.ExpandAll()
tree.SetSelected("orders")
```

### 树形控件进阶

半选与父节点回写、严格模式、搜索保留祖先路径与 `LoadData` 懒加载。

```go
// Tree：半选 / 父节点回写 / 严格模式 / 搜索 / 懒加载
tree := fyneui.NewTree(fyneui.TreeConfig{
	Checkable:     true,
	CheckStrictly: false, // true 时父子勾选不联动
	Nodes:         nodes,
	LoadData: func(key string) []fyneui.TreeNode {
		return nil // 展开未加载节点时拉取一次子节点
	},
})
tree.SetSearch("工单") // 保留匹配节点与祖先路径
tree.VisibleRowCount()
tree.ClearSearch()
tree.SetNodes(newNodes)
```

## 上传

### 上传基础

点击选择文件、扩展名与大小限制、文件列表与进度。

```go
// 上传：点击选择文件 + 文件列表 + 进度
upload := fyneui.NewUpload(fyneui.UploadConfig{
	Accept: ".pdf,.docx,.png", Multiple: true, MaxCount: 5, MaxSizeMB: 10,
	Hint: "支持 PDF、DOCX、PNG，单个不超过 10MB",
	OnChanged: func(files []fyneui.UploadFile) { /* 文件列表变化 */ },
})
upload.AddFile("需求规格说明书.docx", 1887436)
upload.AddPath(`C:\docs\需求规格说明书.docx`) // 按本地路径添加（自动读取大小并填充 Path）
upload.SetProgress(0, 60) // 上传中 60%
upload.Remove(0)
```

### 异步上传队列与拖放

并发队列、`UploadFunc` 进度回报、取消 / 重试与窗口级拖放。

```go
// Upload：异步队列 + 并发 + 取消 / 重试 + 拖放
upload := fyneui.NewUpload(fyneui.UploadConfig{
	Accept: ".pdf,.docx,.png", Multiple: true, MaxCount: 10, Concurrency: 3,
	UploadFunc: func(file fyneui.UploadFile, report func(int)) error {
		report(50) // 可在任意 goroutine 调用，内部通过 fyne.Do 回到 UI 线程
		return nil
	},
	OnUploaded: func(file fyneui.UploadFile) {},
	OnFailed:   func(file fyneui.UploadFile, err error) {},
})
upload.AttachDrop(window) // 接入窗口级文件拖放
upload.HandleDrop(uris)   // 或手动投递 URI 列表
upload.Cancel(0)
upload.Retry(0)
```

## 媒体与引导

### 走马灯

每项会被拉伸到指定尺寸，支持箭头、指示点与自动播放。

```go
// 走马灯：每项会被拉伸到指定尺寸
carousel := fyneui.NewCarousel(fyneui.CarouselConfig{
	Items:  []fyne.CanvasObject{slide1, slide2, slide3},
	Width:  760, Height: 260,
	OnChanged: func(i int) {},
})
```

### 图片与全屏预览

支持占位、Fyne 资源 / 本地文件 / 已解码图像，点击打开全屏预览。

```go
// 图片：占位、Fyne 资源 / 本地文件 / 已解码图像，点击打开全屏预览
img := fyneui.NewImage(fyneui.ImageConfig{
	File:   "cover.png",
	Width:  360, Height: 200,
	Alt:    "项目封面",
})
```

### 锚点与悬浮按钮

```go
// 锚点与悬浮按钮
anchor := fyneui.NewAnchor(fyneui.AnchorConfig{
	Items:    []fyneui.AnchorItem{{Key: "intro", Title: "概览"}, {Key: "api", Title: "API"}},
	OnSelect: func(key string) {},
})
fab := fyneui.NewFloatButton(fyneui.FloatButtonConfig{
	Icon: fyneui.IconArrowUp, Type: fyneui.FloatPrimary, Badge: "3",
	OnTapped: func() {},
})
```

### 漫游引导

气泡锚定 `Target`，无目标时居中。

```go
// 漫游引导：气泡锚定 Target；无目标时居中
tour := fyneui.NewTour(fyneui.TourConfig{
	Steps: []fyneui.TourStep{
		{Title: "新建任务", Description: "从这里创建任务。", Target: newTaskBtn},
		{Title: "导出报表", Description: "导出当前筛选结果。", Target: exportBtn},
	},
	OnFinish: func() {},
})
tour.Open()
```

## 日志视图

LogView 用于实时展示子进程或任务输出：固定行高虚拟滚动、环形缓冲上限、级别过滤、搜索与自动跟随。完整可运行示例见 [`examples/console`](../examples/console/main.go)（脚本控制台：`TaskRunner` 启动子进程并管理任务状态，任务列表选中后联动日志视图，支持脚本预设、停止/重试、过滤、搜索、跟随、复制与导出）。

### 基础用法与过滤搜索

```go
logView := fyneui.NewLogView(fyneui.LogViewConfig{
	MaxLines:  100000,
	EmptyText: "暂无日志",
})
logView.AppendLines([]fyneui.LogLine{
	{Time: time.Now(), Level: fyneui.LogInfo, Source: fyneui.LogStdout, Text: "build started"},
	{Time: time.Now(), Level: fyneui.LogWarn, Source: fyneui.LogStderr, Text: "retry in 1s"},
})
// 仅看警告与错误；空参数恢复全部级别
logView.SetLevelFilter(fyneui.LogWarn, fyneui.LogError)
// 关键字搜索（大小写不敏感子串）；空串清除
logView.SetSearch("retry")
// 导出当前过滤结果
var sb strings.Builder
n, _ := logView.Export(&sb)
```

### 跟随、上翻暂停与回到最新

默认跟随最新日志。用户上翻离开底部后自动暂停并显示右下角「回到最新」按钮，暂停期间追加不会强制滚底；点击按钮或手动滚回底部即恢复跟随，也可主动调用 `SetFollow`：

```go
logView.SetFollow(false) // 暂停跟随（从历史位置查看）
logView.SetFollow(true)  // 恢复跟随并滚到底部
```

### 子进程输出接入（合帧 + fyne.Do）

高频输出不要逐行刷新 UI：读 goroutine 先把行送入 channel，UI 侧约 25–33ms 合并一帧后经 `fyne.Do` 调用 `AppendLines`：

```go
go func() {
	frame := make([]fyneui.LogLine, 0, 256)
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	flush := func() {
		if len(frame) == 0 {
			return
		}
		batch := append([]fyneui.LogLine(nil), frame...)
		frame = frame[:0]
		fyne.Do(func() { logView.AppendLines(batch) })
	}
	for {
		select {
		case line, ok := <-lineCh:
			if !ok {
				flush()
				return
			}
			frame = append(frame, line)
		case <-ticker.C:
			flush()
		}
	}
}()
```

## 任务运行与任务面板

`TaskRunner` 负责启动外部命令、收集 stdout/stderr、维护任务状态与取消/重试；`TaskPanel` 负责展示任务列表并触发选中、停止与重试。两者与 `LogView` 组合，就是 `examples/console` 的完整控制台骨架。

### 创建运行器并提交任务

```go
var (
	runner  *fyneui.TaskRunner
	logView = fyneui.NewLogView(fyneui.LogViewConfig{MaxLines: 100000})
	panel   *fyneui.TaskPanel
)

runner = fyneui.NewTaskRunner(fyneui.TaskRunnerConfig{
	MaxConcurrent: 4,          // 超出并发上限的任务保持「等待中」，空出槽位后自动开始
	MaxLines:      100000,     // 每个任务独立的环形日志缓冲上限
	OnStateChange: func(task *fyneui.Task) {
		panel.SetTasks(runner.Tasks())
		panel.RefreshTask(task)
	},
	OnLine: func(task *fyneui.Task, line fyneui.LogLine) {
		// 回调已经由 TaskRunner 经 fyne.Do 投递到 UI 线程；
		// 高频输出建议像 examples/console 一样暂存后按帧调用 AppendLines。
		if panel.Selected() == task {
			logView.AppendLines([]fyneui.LogLine{line})
		}
	},
	OnExit: func(task *fyneui.Task) {
		panel.RefreshTask(task)
	},
})

panel = fyneui.NewTaskPanel(fyneui.TaskPanelConfig{
	OnSelect: func(task *fyneui.Task) {
		if task == nil {
			logView.Clear()
			return
		}
		logView.SetLines(task.Lines())
	},
	OnRetry: func(task *fyneui.Task) {
		next := task.Retry()
		panel.SetTasks(runner.Tasks())
		panel.Select(next)
	},
})

task := runner.Run(fyneui.TaskConfig{
	Name:    "运行测试",
	Command: "go",
	Args:    []string{"test", "./..."},
})
panel.SetTasks(runner.Tasks())
panel.Select(task)
```

### 状态、停止与重试

- 状态流转：`TaskPending`（等待中）→ `TaskRunning`（运行中）→ `TaskSucceeded` / `TaskFailed` / `TaskCanceled`；`TaskStatus.IsTerminal()` 判断是否结束，`Task.Done()` 可等待结束。
- 结果读取：`ExitCode()`、`ErrorMessage()`、`LineCount()`、`Dropped()`、`Lines()`、`Duration()`、`ForceKilled()`。
- 停止：`task.Stop()` 立即把运行中任务标记为已取消并发出取消信号；300ms 宽限内未退出则强制结束整个进程树（Windows 使用 `taskkill /T /F`，其他平台使用进程组 `SIGKILL`），`ForceKilled()` 为 true。`runner.StopAll()` 停止全部未结束任务；关闭窗口前可调用并等待 `Done()`。
- 重试：`task.Retry()` 使用相同配置提交一个**新任务**并返回新句柄（原任务保留在列表中）；`TaskPanel` 未提供 `OnRetry` 时默认直接调用它，示例层通常接管以刷新列表并选中新任务。
- 任务面板：每行显示状态徽标、名称/命令、开始时间与耗时（运行中每秒刷新），运行中/等待中显示「停止」，失败/已取消显示「重试」，选中行使用 `AccentSoft` 高亮；面板宽度小于 420px 时自动隐藏时间列并截断文本。`SetTasks` 替换列表、`RefreshTask` 刷新单行、`Select` 触发 `OnSelect`。
- 回调线程：所有回调经 `fyne.Do` 投递到 UI 线程，可在回调里安全操作 `TaskPanel` / `LogView`；`OnLine` 每批（33ms）逐行回调，接入 `LogView` 时请按帧合批写入以降低重绘压力。

完整实现（脚本预设、参数解析、结果区、关闭窗口清理）见 [`examples/console`](../examples/console/main.go)；API 字段与签名见 [docs/API.md](API.md#taskrunner-后台任务运行器) 与 [docs/API.md](API.md#taskpanel-任务面板)。

## 布局与国际化

### Flex 与响应式布局

```go
// 水平弹性布局：自动换行 + 间距 + 交叉轴居中
tags := fyneui.NewFlex(fyneui.FlexConfig{
	Direction: fyneui.FlexRow,
	Wrap:      true,
	Gap:       8,
	Align:     fyneui.FlexAlignCenter,
	Justify:   fyneui.FlexJustifyStart,
},
	fyneui.NewTag(fyneui.TagConfig{Text: "MES", Preset: fyneui.PresetBlue}),
	fyneui.NewTag(fyneui.TagConfig{Text: "质量追溯", Preset: fyneui.PresetOrange}),
)

// 响应式栅格：XS 1 列、SM/MD 2 列、LG 4 列（更低断点未配置时自动回退）
grid := fyneui.ResponsiveGrid(fyneui.ResponsiveGridConfig{
	Columns: map[fyneui.Breakpoint]int{
		fyneui.BreakpointXS: 1,
		fyneui.BreakpointSM: 2,
		fyneui.BreakpointLG: 4,
	},
	Gap: 12,
}, cards...)

// 响应式布局切换：宽屏并排、窄屏单列（默认阈值 768px）
layout := fyneui.ResponsiveLayout(fyneui.ResponsiveLayoutConfig{
	Breakpoint: 768,
	Wide:       layout.NewGridLayoutWithColumns(2),
	Narrow:     layout.NewVBoxLayout(),
}, leftPane, rightPane)
```

### Splitter 分隔面板

```go
splitter := fyneui.NewSplitter(fyneui.SplitterConfig{
	Direction:      fyneui.SplitHorizontal, // 或 SplitVertical
	First:          listPane,
	Second:         detailPane,
	Ratio:          0.4,
	MinFirst:       180,
	MinSecond:      220,
	BarSize:        8,
	OnRatioChanged: func(ratio float32) { /* 持久化比例 */ },
})
splitter.SetRatio(0.5)
splitter.SetPanels(newListPane, detailPane)
```

### ConfigProvider 与 locale

```go
provider := fyneui.NewConfigProvider(fyneui.ConfigProviderConfig{
	Locale: fyneui.LocaleZhCN,
	Overrides: map[string]string{
		fyneui.LocaleKeyTableEmpty: "还没有工单",
	},
}, pageContent) // 构造后立即激活为当前 locale 文案

provider.SetLocale(fyneui.LocaleEnUS) // 保留 Overrides，已挂载组件默认文案即时更新
provider.SetOverride(fyneui.LocaleKeyCommonOK, "Confirm")
provider.ClearOverride(fyneui.LocaleKeyCommonOK)

fyneui.SetLocale(fyneui.LocaleZhCN) // 切换全局默认 locale（清除 provider 覆盖）
```