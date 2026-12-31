# Fyne UI Kit（Reims 风格 · Ant Design 式组件体系）

[![CI](https://github.com/myoldhome/fyne-ui-kit/actions/workflows/ci.yml/badge.svg)](https://github.com/myoldhome/fyne-ui-kit/actions/workflows/ci.yml)

用 Go + [Fyne v2.8](https://fyne.io/) 实现的桌面端组件库：组件分类、命名与交互范式仿 **Ant Design**，视觉严格采用 **Reims-Go / reims-ui-kit** 的令牌体系——单一系统蓝、中性白灰画布、4px 栅格、6/8/12/16 圆角、32px 控件高度与 34px 表格行高，不做渐变、假 KPI 与多色装饰。

- 模块路径：`github.com/myoldhome/fyne-ui-kit`（根包 `fyneui`，主题子包 `theme`）
- 依赖版本：`fyne.io/fyne/v2 v2.8.5`
- 演示程序：`cmd/showcase`（1280×800，一体化标题栏 + 224px 侧栏 + 28px 状态栏，浅/深色切换）
- 截图生成：`cmd/preview`（基于 Fyne 测试驱动离屏渲染，无需真实显示器）
- 内嵌字体与线性 SVG 图标，克隆即可编译，不依赖系统字体
- 相关文档：[API 参考](docs/API.md) · [更新日志与待办](CHANGELOG.md) · [归属与许可](NOTICE.md)

## 项目结构

```text
fyne-ui-kit/
├── fyneui.go                 # 根包 fyneui 公开门面（引导文件）：类型别名、常量与构造函数转发
├── fyneui_test.go            # 根包公开门面冒烟测试：全部组件构造与渲染、浮层宿主、常量与辅助函数
├── examples/
│   └── basic/                # 最小可运行示例（go run ./examples/basic）与无窗口渲染测试
├── internal/
│   ├── fyneui/               # 全部组件实现与单元测试（92 个 Go 文件）
│   └── showcase/             # Showcase 页面与演示逻辑（模块内部包，不对外暴露）
├── theme/                    # 主题子包：Reims 令牌、明暗主题、字体与图标资源
├── cmd/
│   ├── showcase/             # 桌面演示程序入口（go run ./cmd/showcase）
│   └── preview/              # 离屏截图命令（go run ./cmd/preview）
├── docs/
│   ├── API.md                # 组件与主题 API 参考
│   └── screenshots/          # 61 张 1280×800 预览截图
├── .github/
│   ├── workflows/ci.yml      # GitHub Actions CI（Linux / macOS / Windows）
│   ├── ISSUE_TEMPLATE/       # 缺陷报告、功能建议模板与入口配置
│   └── PULL_REQUEST_TEMPLATE.md
├── CHANGELOG.md              # 版本变更与待办事项
├── CONTRIBUTING.md           # 开发环境、常用命令、测试与提交约定
├── README.md / NOTICE.md / LICENSE
├── go.mod / go.sum / .gitignore
```

> 说明：项目根目录只保留配置、文档与入口门面文件 `fyneui.go`；全部组件实现与测试收拢到 `internal/fyneui/`，根包通过类型别名和函数转发保持 `github.com/myoldhome/fyne-ui-kit` 的导入路径与公开 API 不变。构建产物输出到被 `.gitignore` 忽略的 `bin/`。

## 截图

以下截图由 `go run ./cmd/preview -out docs/screenshots` 离屏生成，分辨率 1280×800。

### 项目工作台

Showcase 重做为完整的「项目工作台」：一体化标题栏（品牌标 + 命令式搜索 + 主题切换）、侧栏导航、任务看板、任务列表、里程碑、成员、设置、右下角轻提示与模态对话框。

#### 任务看板（浅色）

![任务看板 · 浅色](docs/screenshots/kanban-light.png)

#### 任务看板（深色）

![任务看板 · 深色](docs/screenshots/kanban-dark.png)

#### 任务列表（浅色）

Segmented 状态筛选 + 搜索框 + 自绘表格卡（状态/优先级为浅底胶囊徽标，操作列 lucide 图标按钮），底部真实分页（每页 8 条）。

![任务列表 · 浅色](docs/screenshots/tasks-light.png)

#### 任务列表（深色）

![任务列表 · 深色](docs/screenshots/tasks-dark.png)

#### 里程碑

![里程碑](docs/screenshots/milestones-light.png)

#### 成员

![成员](docs/screenshots/members-light.png)

#### 设置（浅色）

主题模式 Segmented、看板显示已完成列 Switch、导出 JSON 与清空确认。

![设置 · 浅色](docs/screenshots/settings-light.png)

#### 设置（深色）

![设置 · 深色](docs/screenshots/settings-dark.png)

### 对话框与轻提示

#### 新建任务对话框

480px 宽，带描述文字、表单校验、优先级 Segmented。

![新建任务对话框](docs/screenshots/newtask-modal-light.png)

#### 删除确认框

420px 宽，危险主按钮。

![删除确认框](docs/screenshots/delete-confirm-light.png)

#### 轻提示（深色）

右下角 toast，44px 高，lucide 状态图标。

![轻提示 · 深色](docs/screenshots/message-dark.png)

#### 通知提醒

右上角通知堆叠：状态图标、标题、自动折行描述、操作文本与关闭按钮。

![通知提醒](docs/screenshots/notification-light.png)

### 组件库页面

#### 组件总览（浅色）

![组件总览 · 浅色](docs/screenshots/overview-light.png)

#### 组件总览（深色）

![组件总览 · 深色](docs/screenshots/overview-dark.png)

#### 按钮与标签

![按钮与标签](docs/screenshots/basic-light.png)

#### 提示与进度

![提示与进度](docs/screenshots/notice-light.png)

#### 输入与选择

![输入与选择](docs/screenshots/input-light.png)

日期与时间选择（滚动到页面下方）：

![日期与时间](docs/screenshots/input-datetime-light.png)

DatePicker 日历弹层（触发框靠近底部时自动向上翻转）：

![日期选择器](docs/screenshots/datepicker-open.png)

TimePicker 时/分双列弹层：

![时间选择器](docs/screenshots/timepicker-open.png)

#### 开关与表单

![开关与表单](docs/screenshots/form-light.png)

#### 数据展示（卡片 + 可排序多选表格）

支持列筛选弹层、列宽拖拽、双击进度编辑与汇总行（表头筛选图标、列右边缘拖拽手柄）。

![数据展示](docs/screenshots/data-light.png)

点击「状态」列筛选图标打开多选弹层：

![数据展示 · 列筛选](docs/screenshots/data-filter-open.png)

#### 反馈与浮层（对话框）

![反馈与浮层 · 对话框](docs/screenshots/feedback-modal-light.png)

#### 反馈与浮层（Drawer / Popconfirm / Popover）

![抽屉 Drawer](docs/screenshots/drawer-light.png)

![气泡确认 Popconfirm](docs/screenshots/popconfirm-light.png)

![气泡卡片 Popover](docs/screenshots/popover-light.png)

#### 导航与页面

![导航与页面](docs/screenshots/nav-light.png)

#### 展示与导航（浅色）

面包屑、步骤条、描述列表、统计数值与环形进度。

![展示与导航 · 浅色](docs/screenshots/advanced-light.png)

#### 展示与导航（深色）

![展示与导航 · 深色](docs/screenshots/advanced-dark.png)

#### 展示与导航（滚动后）

骨架屏、折叠面板、分页与文字提示。

![展示与导航 · 滚动后](docs/screenshots/advanced-collect-light.png)

#### 树形控件 Tree

展开 / 折叠、选中、复选级联与禁用节点。

![树形控件](docs/screenshots/advanced-tree-light.png)

#### 上传 Upload

点击上传区选择文件、文件列表、上传进度与错误提示。

![上传 Upload](docs/screenshots/advanced-upload-light.png)

#### 列表 List

头像、描述、元信息、右侧附加标签与禁用行。

![列表 List](docs/screenshots/advanced-list-light.png)

#### 时间轴 Timeline

状态圆点、连线、时间与自动折行描述。

![时间轴 Timeline](docs/screenshots/advanced-timeline-light.png)

#### 结果页 Result

状态图标、标题、副标题与操作区。

![结果页 Result](docs/screenshots/advanced-result-light.png)

### 选择增强与表单（第一批 Ant Design 对齐能力）

新增 Select 多选/搜索/清空、AutoComplete、Cascader、TreeSelect、DatePicker 月份/年份/禁用日期、RangePicker 日期范围，以及 Form 横排/内联布局与 FormList 动态增删行。

#### 页面总览（浅色）

![选择增强与表单 · 浅色](docs/screenshots/pickers-light.png)

#### 页面总览（深色）

![选择增强与表单 · 深色](docs/screenshots/pickers-dark.png)

#### 滚动到表单与动态列表

横向表单、内联自动换行表单与 FormList 动态行。

![选择增强与表单 · 底部](docs/screenshots/pickers-bottom-light.png)

#### 多选搜索 Select

已选值以 Tag 展示（`MaxTagCount=2` 折叠为 `+N`），支持搜索过滤、再次点击取消、清空按钮。

![多选搜索 Select](docs/screenshots/select-open.png)

#### AutoComplete 自动完成

输入关键字实时过滤候选，点击候选项回填并触发 `OnSelected`。

![AutoComplete 自动完成](docs/screenshots/autocomplete-open.png)

#### Cascader 级联选择

多列面板逐级展开，叶子节点提交完整路径，支持 `ChangeOnSelect` 点击即选。

![Cascader 级联选择](docs/screenshots/cascader-open.png)

#### TreeSelect 树选择

弹层复用 Tree，支持单选、多选复选与确认；单选点击节点即提交。

![TreeSelect 树选择](docs/screenshots/treeselect-open.png)

#### DatePicker 月份 / 年份模式

`Mode: "month"` 显示 12 个月面板，`Mode: "year"` 显示十年段并支持翻页；`DisabledDate` 可同时禁用日期、月份或年份。

![DatePicker 月份模式](docs/screenshots/monthpicker-open.png)

#### RangePicker 日期范围

两次点击选择范围，反向点击自动排序，区间以浅蓝底高亮。

![RangePicker 日期范围](docs/screenshots/rangepicker-open.png)

#### 文字提示 Tooltip

![文字提示](docs/screenshots/tooltip-light.png)

### 高级表格与树（第二批 Ant Design 对齐能力）

树形 Table（层级缩进、展开折叠、列筛选、列宽拖拽、单元格编辑、汇总行）、Tree 半选/父节点回写/严格模式/搜索/懒加载、Upload 异步队列/并发/取消/重试/拖放，以及 Select 与 AutoComplete 的键盘导航、弹层高度自适应与 FormList 增删重排。

#### 页面总览（浅色）

![高级表格与树 · 浅色](docs/screenshots/tablepro-light.png)

#### 页面总览（深色）

![高级表格与树 · 深色](docs/screenshots/tablepro-dark.png)

#### 列筛选弹层

点击表头筛选图标打开多选面板，勾选值后表格实时过滤，汇总行按过滤结果重算。

![高级表格与树 · 列筛选](docs/screenshots/tablepro-filter-open.png)

### 协作与展示（第三批 Ant Design 对齐能力）

Rate 评分（半星 / 清除 / 禁用）、Mentions 提及（@ 触发、键盘选择、过滤）、Transfer 穿梭框（搜索 / 全选 / 移动）、Watermark 水印（旋转平铺）、QRCode 二维码（本地生成、L/M/Q/H 容错）。

#### 页面总览（浅色）

![协作与展示 · 浅色](docs/screenshots/more-light.png)

#### 页面总览（深色）

![协作与展示 · 深色](docs/screenshots/more-dark.png)

#### Mentions 提及候选

输入 `@` 触发候选，`↑/↓` 切换、`Enter` 插入、`Esc` 关闭。

![Mentions 提及](docs/screenshots/mentions-open.png)

#### Transfer 穿梭框勾选

勾选源列表后 `→` 启用，支持搜索与表头全选。

![Transfer 穿梭框](docs/screenshots/transfer-selected.png)

#### 水印与二维码

滚动到页面底部：Watermark 覆盖周报卡片，QRCode 本地绘制。

![水印与二维码](docs/screenshots/more-bottom-light.png)

### 引导与媒体（第四批 Ant Design 对齐能力）

ColorPicker 颜色选择、Calendar 日历、Carousel 走马灯、Anchor 锚点、Image 图片预览、FloatButton 悬浮按钮与 Tour 漫游引导。

#### 页面总览（浅色）

颜色选择与日历：触发框、16 色预设 + 十六进制面板，周一开头的 6 行月历与禁用日期。

![引导与媒体 · 浅色](docs/screenshots/extra-light.png)

#### 页面总览（深色）

![引导与媒体 · 深色](docs/screenshots/extra-dark.png)

#### ColorPicker 颜色面板

8 列预设色板、当前色勾选、十六进制输入与清空。

![ColorPicker 颜色面板](docs/screenshots/colorpicker-open.png)

#### Carousel / Anchor / Image

轮播支持箭头、指示点与循环切换；锚点带当前指示条；图片支持占位、悬停蒙层与预览。

![走马灯 · 锚点 · 图片](docs/screenshots/extra-carousel-light.png)

#### FloatButton 与 Tour

圆形 / 胶囊悬浮按钮（角标、红点、禁用态）与锚定目标控件的分步引导气泡。

![悬浮按钮与漫游引导](docs/screenshots/extra-bottom-light.png)

#### Image 全屏预览

点击图片打开全屏预览，点击任意位置或右上角关闭。

![Image 全屏预览](docs/screenshots/image-preview.png)

#### Tour 漫游引导

气泡自动锚定目标按钮并显示步骤进度（1 / 2），提供上一步 / 下一步 / 完成。

![Tour 漫游引导](docs/screenshots/tour-open.png)

`docs/screenshots/` 目录共 61 张，全部由 `cmd/preview` 重新生成。

## 特性

- **Reims 令牌单一来源**：所有颜色、间距、圆角、字号集中在 `theme/tokens.go`，组件与示例一律从 `theme.Token` 取色，无散落 hex。
- **浅/深两套主题**：`theme.New()` 跟随系统；`theme.Light()` / `theme.Dark()` / `theme.Forced(variant)` 强制指定变体，运行时可即时切换。
- **自绘关键控件**：Button、IconButton、Input、SearchBox、Segmented、InputNumber、Select（多选/搜索/键盘导航/弹层高度自适应）、AutoComplete（键盘导航/高度自适应）、Cascader、TreeSelect、DatePicker（日期/月份/年份/范围）、RangePicker、TimePicker、ColorPicker、Calendar、Carousel、Anchor、Image、FloatButton、Tour、Mentions、Transfer、Rate、Watermark、QRCode、Switch、Slider、Tag、Badge（含 Soft 胶囊）、Avatar、Card、Alert、Table（列宽拖拽/列筛选/汇总行/树形数据/单元格编辑）、Tabs、Menu、Breadcrumb、Steps、Collapse、Pagination、Descriptions、Statistic、CircleProgress、Skeleton、Tooltip、Tree（半选/父节点回写/严格模式/搜索/懒加载）、Upload（异步队列/并发/取消/重试/拖放）、List、Timeline、Result、Form（纵向/横向/内联）与 FormList 等按 Reims 密度自绘，不套用 Fyne 默认的大圆角与宽松内边距。
- **lucide 线性 SVG 图标**：`Icon` / `IconButton` 支持 45 个 24×24 网格、1.75 描边的线性图标（按名 + 色缓存为 `fyne.StaticResource`），按钮、徽标、空态、弹窗关闭、日期/时间、上传、轻提示、通知、面包屑、分页、步骤条与表格操作列统一使用。
- **页内浮层**：`OverlayHost` 统一承载 Modal / Confirm / Message / Notification / Drawer / Popconfirm / Popover，全部绘制在页面画布内，不弹出系统级窗口；Modal 支持描述文字、`Validate` 校验与 `DisableOK`，Drawer 支持左右停靠与 Footer，Popover/Popconfirm 相对锚点定位并自动翻转/夹取，轻提示在右下角堆叠，通知提醒在右上角堆叠并支持操作按钮与自动关闭。
- **内嵌中文字体**：`theme/assets/` 随二进制内嵌 Noto Sans SC 子集（常规 + SemiBold，各约 2.4MB，SIL OFL 1.1），开箱即显示中文，无需系统字体或网络（见下文「字体说明」）。

## 环境要求

| 项 | 要求 |
| --- | --- |
| Go | ≥ 1.22（本仓库用 Go 1.27 验证） |
| C 编译器 | 必需，`CGO_ENABLED=1`。Windows 推荐 MSYS2 UCRT64 或 WinLibs MinGW-w64 的 `gcc`；macOS 用 Xcode Command Line Tools；Linux 用 `build-essential` 与 X11/GL/Wayland 开发库（Ubuntu：`gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev xvfb`） |
| 平台 | Windows / macOS / Linux 桌面（Fyne 依赖 OpenGL） |

Windows PowerShell 构建前把 Go 与 gcc 加入 PATH：

```powershell
$env:Path = 'C:\Program Files\Go\bin;C:\Users\my_ol\DoubaoWork\tools\winlibs\mingw64\bin;' + $env:Path
$env:CGO_ENABLED = '1'
go build ./...
```

## 快速开始

### 1. 引入模块

已推送到远端后直接 `go get`：

```powershell
go get github.com/myoldhome/fyne-ui-kit@latest
```

本地开发或尚未推送时，在主工程 `go.mod` 中用 `replace` 指到本目录：

```go
require github.com/myoldhome/fyne-ui-kit v0.0.0

replace github.com/myoldhome/fyne-ui-kit => ../fyne-ui-kit
```

### 2. 最小可运行示例

仓库内的 [`examples/basic`](examples/basic/main.go) 是可直接运行的完整示例（`go run ./examples/basic`：表单校验、可排序/筛选表格、轻提示与明暗主题切换）；下面是最小代码片段。

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(uikit.New()) // 跟随系统；也可用 uikit.Light()/uikit.Dark()

	name := fyneui.NewInput(fyneui.InputConfig{Placeholder: "请输入项目名称", AllowClear: true})
	status := fyneui.NewSelect(fyneui.SelectConfig{
		Placeholder: "请选择状态",
		Value:       "doing",
		Options: []fyneui.SelectOption{
			{Label: "进行中", Value: "doing"},
			{Label: "已完成", Value: "done"},
		},
	})

	// 页面根内容交给 OverlayHost 托管，Modal / Message 才有绘制位置
	host := fyneui.NewOverlayHost(container.NewVBox(
		fyneui.Title("新建项目", 2),
		name,
		status,
		fyneui.NewButton(fyneui.ButtonConfig{
			Text: "创建", Type: fyneui.ButtonPrimary, Size: fyneui.SizeMiddle,
			OnTapped: func() {
				host.Message(fyneui.MessageConfig{
					Text: "已创建：" + name.Text(),
					Type: fyneui.StatusSuccess,
				})
			},
		}),
	))

	w := a.NewWindow("Reims Fyne Demo")
	w.Resize(fyne.Size{Width: 960, Height: 640})
	w.SetContent(host)
	w.ShowAndRun()
}
```

### 3. 对话框与确认框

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

### 4. 数据表格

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

### 5. 图标、分段与搜索框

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

### 6. 展示、统计与分页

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

### 7. 文字提示与通知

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

### 8. 日期时间、树、上传与浮层扩展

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

// 列表、时间轴与结果页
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

### 9. 选择增强、日期模式与动态表单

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

### 10. 高级表格、树与上传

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

### 11. 颜色、日历、走马灯、图片与引导

```go
// 颜色选择：默认色板由主题令牌派生，也可通过 Presets 指定
picker := fyneui.NewColorPicker(fyneui.ColorPickerConfig{
	Value:      color.NRGBA{R: 0, G: 122, B: 255, A: 255},
	AllowClear: true,
	OnChanged:  func(c color.Color) {},
})

// 日历：周一开头、可禁用日期、可翻月 / 回到今天
cal := fyneui.NewCalendar(fyneui.CalendarConfig{
	Value:        time.Now(),
	DisabledDate: func(d time.Time) bool { return d.Weekday() == time.Sunday },
	OnChanged:    func(d time.Time) {},
})

// 走马灯：每项会被拉伸到指定尺寸
carousel := fyneui.NewCarousel(fyneui.CarouselConfig{
	Items:  []fyne.CanvasObject{slide1, slide2, slide3},
	Width:  760, Height: 260,
	OnChanged: func(i int) {},
})

// 图片：占位、Fyne 资源 / 本地文件 / 已解码图像，点击打开全屏预览
img := fyneui.NewImage(fyneui.ImageConfig{
	File:   "cover.png",
	Width:  360, Height: 200,
	Alt:    "项目封面",
})

// 锚点与悬浮按钮
anchor := fyneui.NewAnchor(fyneui.AnchorConfig{
	Items:    []fyneui.AnchorItem{{Key: "intro", Title: "概览"}, {Key: "api", Title: "API"}},
	OnSelect: func(key string) {},
})
fab := fyneui.NewFloatButton(fyneui.FloatButtonConfig{
	Icon: fyneui.IconArrowUp, Type: fyneui.FloatPrimary, Badge: "3",
	OnTapped: func() {},
})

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

## 组件总表（70 个）

| 分类 | 组件 | 构造 / 入口 | 说明 |
| --- | --- | --- | --- |
| 主题与基础 | Theme / Tokens | `theme.New()` `theme.Light()` `theme.Dark()` `theme.Forced(v)` `theme.TokenFor(v)` | Fyne 主题适配与 Reims 令牌，集中定义在 `theme/tokens.go` |
| 主题与基础 | OverlayHost | `fyneui.NewOverlayHost(base)` | 页内浮层宿主；`ShowModal` / `Confirm` / `Message` / `Notification` / `ShowDrawer` / `ShowPopover` / `ShowPopconfirm` 都挂载在它上面 |
| 通用 | Button 按钮 | `NewButton(ButtonConfig)` | Primary/Default/Dashed/Text/Link 及 `ButtonDangerOutline`，支持 `IconName`、danger/loading/disabled/block |
| 通用 | IconButton 图标按钮 | `NewIconButton(IconButtonConfig)` | 透明点击区 + lucide 线性图标，支持 Danger、禁用、动态换图标 |
| 通用 | Icon 图标 | `NewIcon(IconConfig)` `IconResource(name, color)` | 按名取 SVG 图标（`IconSearch` 等常量），按名 + 色缓存资源 |
| 通用 | Typography 排版 | `Title` `Text` `DividerText` `Link` `Code` | 分级标题、次要/语义文字（在 `Col`/`Grid`/`Card` 受限宽度下自动按宽度换行并撑开高度，`HeightForWidth` 供自定义布局协作）、文本链接、代码块 |
| 通用 | Divider 分割线 | `Divider()` `DividerText(s)` | 1px 分隔线 / 带文字分隔线 |
| 通用 | Tag 标签 | `NewTag(TagConfig)` | 6 种预设色、可关闭，关闭按钮使用 lucide X |
| 通用 | Badge 徽标 | `NewBadge(BadgeConfig)` | 实心数字/文本徽标，或 `Soft` 浅底胶囊（可选 `DotBefore` 前置圆点） |
| 布局 | Space / Row / Col / Grid | `Space(h)` `HSpace(w)` `Row(gap, ...)` `Col(gap, ...)` `Grid(cols, gap, ...)` | 4px 栅格布局辅助 |
| 布局 | Card 卡片 | `NewCard(CardConfig)` | 标题、extra、内容区、1px 描边与圆角 |
| 数据录入 | Input 输入框 | `NewInput(InputConfig)` | 单行/多行、密码、清除、前缀图标、错误/禁用态 |
| 数据录入 | SearchBox 搜索框 | `NewSearchBox(SearchBoxConfig)` | 30px 高圆角描边 + 前置放大镜 + Entry，支持宽度、回调、`Focus()` |
| 数据录入 | Segmented 分段控制器 | `NewSegmented(SegmentedConfig)` | 32px 轨道 + 滑块、支持 `FullWidth`、`OnChanged`、`SetSelected`/`Selected` |
| 数据录入 | InputNumber 数字输入框 | `NewInputNumber(InputNumberConfig)` | 步进按钮、范围夹取、精度格式化 |
| 数据录入 | Select 选择器 | `NewSelect(SelectConfig)` `NewSelectStrings(...)` | 单选/多选、搜索过滤、Tag 折叠（`MaxTagCount`）、清除、禁用项、`Open`/`Close`、`SetValues`/`SelectedValues` |
| 数据录入 | AutoComplete 自动完成 | `NewAutoComplete(AutoCompleteConfig)` | 输入实时过滤候选、点击/回车回填、`SetOptions`/`SetText`/`Open`/`Close` |
| 数据录入 | Cascader 级联选择 | `NewCascader(CascaderConfig)` | 多列级联面板、叶子提交路径、`ChangeOnSelect`、`Open`/`Close`、`SetOptions` |
| 数据录入 | TreeSelect 树选择 | `NewTreeSelect(TreeSelectConfig)` | 弹层复用 Tree，单选即提交、多选复选+确定、`SetValue`/`SetValues`/`Clear` |
| 数据录入 | DatePicker 日期选择 | `NewDatePicker(DatePickerConfig)` | 日期/月份/年份（`Mode`）、周日历与月/年面板、`DisabledDate`、今天高亮、上下自动翻转 |
| 数据录入 | RangePicker 日期范围 | `NewRangePicker(RangePickerConfig)` | 两次点击选范围、反向自动排序、区间高亮、`DisabledDate`、`SetRange`/`Clear` |
| 数据录入 | TimePicker 时间选择 | `NewTimePicker(TimePickerConfig)` | 触发框 + 时/分双列滚动弹层、`MinuteStep`、此刻/确定 |
| 数据录入 | Checkbox 多选框 | `NewCheckbox(CheckboxConfig)` | 复用 Fyne Check，主题统一着色 |
| 数据录入 | Radio 单选框 | `NewRadio(RadioConfig)` | 复用 Fyne RadioGroup，支持横向/禁用 |
| 数据录入 | Switch 开关 | `NewSwitch(SwitchConfig)` | 自绘开关，支持禁用与回调 |
| 数据录入 | Slider 滑块 | `NewSlider(SliderConfig)` | 自绘轨道与滑块，步长取整、点击/拖动 |
| 数据录入 | Form 表单 | `NewForm(items ...FormItem)` | 必填星号、帮助文字、`Validate()` 与行级错误；`SetLayout` 纵向/横向/内联、`SetLabelWidth`、`AddItem`/`RemoveItem` |
| 数据录入 | FormList 动态表单 | `NewFormList(FormListConfig)` | 动态添加/删除行、`NewItem` 工厂、`MinItems`/`MaxItems`、增删与数量回调 |
| 数据录入 | Mentions 提及 | `NewMentions(MentionsConfig)` | `@` 触发候选弹层、输入词过滤、↑/↓/Enter/Esc 键盘操作、选中替换并追加空格；`OnChanged`/`OnMentioned`、`SetOptions`/`SetDisabled`/`Open`/`Close`/`PopupOpen` |
| 数据录入 | Rate 评分 | `NewRate(RateConfig)` | 整星/半星、悬停预览、点击清除（`AllowClear`）、禁用/只读、自定义 `Size`/`Gap`；`Value`/`SetValue`/`Clear`/`SetDisabled` |
| 数据录入 | Transfer 穿梭框 | `NewTransfer(TransferConfig)` | 左右双栏、搜索过滤、表头全选、勾选移动（`CheckKeys`/`MoveRight`/`MoveLeft`）、禁用条目；`TargetKeys`/`SetTargetKeys`/`SetDataSource`、`OnChanged` |
| 数据显示 | Watermark 水印 | `NewWatermark(WatermarkConfig)` | 包裹任意 `Content`，将文字渲染为旋转（默认 -22°）低透明度 tile 平铺覆盖；`Text`/`FontSize`/`Color`/`Opacity`/`Rotate`/`GapX`/`GapY`、`SetText`/`SetContent`/`SetOpacity` |
| 数据显示 | QRCode 二维码 | `NewQRCode(QRCodeConfig)` | 基于 `skip2/go-qrcode` 本地生成矩阵，Raster 逐像素绘制并保留 2 模块静区；`Level` L/M/Q/H、`Size`、前景/背景色、`SetText`/`SetLevel`/`SetSize` |
| 数据显示 | Image 图片 | `NewImage(ImageConfig)` | `Resource` / `File` / `Image` 三种来源，无图占位（图标 + `Alt`）、悬停蒙层、点击全屏预览（`OpenPreview`/`ClosePreview`/`PreviewOpen`）、`Fit`（Contain/Cover/Stretch）、`CornerRadius`、`DisablePreview`、`SetResource`/`SetFile`/`SetImage`/`SetSize` |
| 数据显示 | Carousel 走马灯 | `NewCarousel(CarouselConfig)` | 全尺寸切换子视图、左右箭头、底部指示点（可点击）、循环切换、自动播放（`Autoplay`/`Interval`/`SetAutoplay`/`StopAutoplay`）、`HideArrows`/`HideIndicators`、`SetIndex`/`Next`/`Prev`/`SetItems` |
| 数据录入 | ColorPicker 颜色选择 | `NewColorPicker(ColorPickerConfig)` | 32px 触发框（色块 + 十六进制 + 清空）、默认 16 色预设（令牌派生，可由 `Presets` 覆盖）、十六进制输入（`#RGB`/`#RRGGBB`/`#RRGGBBAA`）、`AllowClear`、`Open`/`Close`/`PopupOpen`、`SetValue`/`SetDisabled`/`OnChanged` |
| 数据录入 | Calendar 日历 | `NewCalendar(CalendarConfig)` | 固定 276×308 月历、周一开头 6×7 网格、选中蓝底 / 今天蓝描边 / 非本月置灰、`DisabledDate`、上/下月与「今天」按钮、`Value`/`SetValue`/`Month`/`SetMonth`/`PrevMonth`/`NextMonth`/`GoToday` |
| 数据录入 | Tree 树形控件 | `NewTree(TreeConfig)` | 展开/折叠、选中、复选级联与半选、父节点回写、`CheckStrictly` 严格模式、节点搜索（`SetSearch`/`VisibleRowCount`）、`LoadData` 懒加载、禁用节点、`SetNodes`/`ExpandAll`/`CollapseAll`/`SetCheckedKeys` |
| 数据录入 | Upload 上传 | `NewUpload(UploadConfig)` | 点击弹出 Windows 原生「打开文件」选择器（多选 + 扩展名过滤，其他平台回退 Fyne 对话框）、拖放选择（`AttachDrop`/`HandleDrop`）、`AddPath` 添加本地路径并填充 `UploadFile.Path` 与真实大小、`Accept` 扩展名过滤、异步队列与 `Concurrency` 并发、`UploadFunc` 进度回报、取消（`Cancel`）/重试（`Retry`）、`OnUploaded`/`OnFailed`、错误与取消态、`MaxCount`/`MaxSizeMB` |
| 数据显示 | Table 表格 | `NewTable(TableConfig)` | 固定表头、虚拟滚动、列排序（数值/百分比按数值比较，`Column.Sorter` 可自定义）/多选、Tag 单元格、空态；列宽拖拽（`Resizable`/`Width`/`MinWidth`）、列筛选弹层（`Filterable`/`OpenColumnFilter`）、汇总行（`Summary`）、树形数据（`TreeChildrenKey`/`ExpandedKeys`/`DefaultExpandAll`）、单元格编辑（`Editable`/`OpenCellEditor`/`CommitEdit`/`CancelEdit`） |
| 数据显示 | Avatar 头像 | `NewAvatar(AvatarConfig)` | 首字圆形头像或 `Square` 方形成员瓦片，支持自定义尺寸与配色 |
| 数据显示 | Empty 空状态 | `NewEmpty(EmptyConfig)` | lucide inbox 图标 + 主文案 + 说明 |
| 数据显示 | Progress 进度条 | `NewProgress(ProgressConfig)` | 线性进度、语义状态色、百分比文字 |
| 数据显示 | CircleProgress 环形进度 | `NewCircleProgress(CircleProgressConfig)` | 抗锯齿环形（Raster 逐像素），百分比/自定义文字、语义状态色、`SetValue` |
| 数据显示 | Skeleton 骨架屏 | `NewSkeleton(SkeletonConfig)` | 文章骨架（头像/标题/多行）或 `Width × Height` 单块占位 |
| 数据显示 | Descriptions 描述列表 | `NewDescriptions(DescriptionsConfig)` | 多列键值对、`Span` 跨列、可选标题 |
| 数据显示 | Statistic 统计数值 | `NewStatistic(StatisticConfig)` | 标题/数值/前后缀/脚注、语义状态色、`SetValue` |
| 数据显示 | List 列表 | `NewList(ListConfig)` | 头像/首字、标题、描述、元信息、右侧 Extra、悬停高亮、禁用行、点击回调 |
| 数据显示 | Timeline 时间轴 | `NewTimeline(TimelineConfig)` | 状态圆点与连线、时间右对齐、标题与描述自动折行 |
| 数据显示 | Result 结果页 | `NewResult(ResultConfig)` | 大圆软底状态图标、居中标题/副标题、Extra 操作区与 Children |
| 反馈 | Alert 警告提示 | `NewAlert(AlertConfig)` | info/success 浅底无边框、warning/error 描边，lucide 图标、描述文字、可关闭 |
| 反馈 | Modal 对话框 | `host.ShowModal(ModalConfig)` | 16px 圆角、页内居中、遮罩、`Description`、`Validate`、`DisableOK`、危险确认 |
| 反馈 | Drawer 抽屉 | `host.ShowDrawer(DrawerConfig)` | 左右停靠、遮罩、标题与关闭按钮、可滚动正文、Footer、`Close()`；`DrawerCount()`/`CloseDrawers()` |
| 反馈 | Popover 气泡卡片 | `host.ShowPopover(PopoverConfig)` | 相对锚点定位（bottom/top/left/right）与画布夹取，点击外部关闭，`PopoverCount()`/`ClosePopovers()` |
| 反馈 | Popconfirm 气泡确认 | `host.ShowPopconfirm(anchor, PopconfirmConfig)` | 基于 Popover 的轻量确认，确定/取消回调与危险样式 |
| 反馈 | Confirm 确认框 | `host.Confirm(ConfirmConfig)` | 危险操作确认快捷形式（420px） |
| 反馈 | Message 轻提示 | `host.Message(MessageConfig)` | 右下角堆叠、12px 圆角、lucide 状态图标、自动/手动关闭 |
| 反馈 | Notification 通知提醒 | `host.Notification(NotificationConfig)` | 右上角堆叠、340px 宽、描述自动折行、可选操作文本、自动关闭/常驻、`Close()` |
| 反馈 | Tooltip 文字提示 | `NewTooltip(content, TooltipConfig)` | 包裹触发元素，悬停显示气泡，支持 top/bottom/left/right 与 `Show()`/`Hide()` |
| 反馈 | Spin 加载中 | `NewSpin()` | 复用 Fyne Activity，提供 `Start()`/`Stop()` |
| 导航 | Tabs 页签 | `NewTabs(TabsConfig)` | 下划线（TabLine）与胶囊（TabPill）两种形态 |
| 导航 | Menu 导航菜单 | `NewMenu(MenuConfig)` | 侧栏菜单：选中态、禁用、分组展开、图标字符 |
| 导航 | Dropdown 下拉菜单 | `NewDropdown(DropdownConfig)` | 操作菜单：分隔线、禁用项、动作回调 |
| 导航 | Breadcrumb 面包屑 | `NewBreadcrumb(BreadcrumbConfig)` | chevron 图标分隔、可点击项悬停变系统蓝、`SetItems` |
| 导航 | Steps 步骤条 | `NewSteps(StepsConfig)` | 水平等宽步骤、完成/当前/未到状态、语义色、点击切换回调 |
| 导航 | Pagination 分页 | `NewPagination(PaginationConfig)` | 28px 页码按钮、省略号算法、`SetTotal`/`SetCurrent`/`Change` |
| 导航 | Collapse 折叠面板 | `NewCollapse(CollapseConfig)` | 单项/多项展开、手风琴模式、`Active`/`SetActive`/`Toggle` |
| 导航 | Anchor 锚点 | `NewAnchor(AnchorConfig)` | 纵向锚点导航、左侧细轨 + 系统蓝当前指示条、悬停高亮、点击回调 `OnSelect`/`OnChange`、`Active`/`SetActive`/`SetItems` |
| 导航 | Tour 漫游引导 | `NewTour(TourConfig)` | 步骤列表 `TourStep{Title,Description,Target}`、气泡锚定目标控件并自动翻转/夹取（无目标时居中）、`1 / N` 进度、上一步/下一步/完成/关闭、`Open`/`Close`/`Next`/`Prev`/`Current`/`PopupOpen`、`OnChange`/`OnFinish`/`OnClose` |
| 反馈 | FloatButton 悬浮按钮 | `NewFloatButton(FloatButtonConfig)` | 44px 圆形或胶囊按钮、`FloatPrimary`/`FloatDefault`、`Badge` 角标 / `Dot` 红点、图标 + 文字、悬停/按下/禁用态、`SetIcon`/`SetText`/`SetBadge`/`SetDisabled` |

### API 约定

- 统一 `NewXxx(Config) *Xxx`；`Config` 字段使用与 Ant Design 对齐的命名（`Type`、`Size`、`Status`、`Disabled`、`OnChanged`、`OnTapped`、`IconName`、`Soft` 等）。
- 动态更新通过方法完成：`SetText`、`SetValue`、`SetValues`、`SetRange`、`SetOptions`、`SetDisabled`、`SetLoading`、`SetStatus`、`SetRows`、`SetActive`、`SetError`、`SetChecked`、`SetSelected`、`SetIcon`、`SetItems`、`SetTotal`、`SetCurrent`、`Change`、`Toggle`、`Show`/`Hide`、`Open`/`Close`、`SetDate`/`SetTime`、`ExpandAll`/`CollapseAll`/`SetCheckedKeys`、`AddFile`/`SetProgress`/`Remove`/`Clear`、`SetFiles`、`AddItem`/`RemoveItem`、`Add`/`Remove`。
- 第二批增强 API：Table 的 `SetFilter`/`ClearFilter`/`ClearFilters`/`ActiveFilters`/`OpenColumnFilter`/`CloseColumnFilter`、`Expand`/`Collapse`/`ToggleExpanded`/`ExpandAll`/`CollapseAll`/`SetExpandedKeys`/`ExpandedKeys`、`OpenCellEditor`/`CommitEdit`/`CancelEdit`；Tree 的 `SetSearch`/`SearchKeyword`/`ClearSearch`/`VisibleRowCount`/`SetNodes`；Upload 的 `Cancel`/`Retry`/`HandleDrop`/`AttachDrop`；Select 与 AutoComplete 支持方向键/回车/Esc 键盘操作，FormList 增删行自动重排外层容器。
- 第三批新增组件 API：Rate（`Value`/`SetValue`/`Clear`/`SetDisabled`）、Mentions（`Text`/`Value`/`SetText`/`SetValue`/`SetOptions`/`SetDisabled`/`Open`/`Close`/`PopupOpen`）、Transfer（`TargetKeys`/`SetTargetKeys`/`SetDataSource`/`CheckKeys`/`MoveRight`/`MoveLeft`/`OnChanged`）、Watermark（`Text`/`SetText`/`SetContent`/`SetOpacity`）、QRCode（`Text`/`SetText`/`SetLevel`/`SetSize`）。
- 第四批新增组件 API：ColorPicker（`Value`/`SetValue`/`SetDisabled`/`Open`/`Close`/`PopupOpen`/`OnChanged`）、Calendar（`Value`/`SetValue`/`Month`/`SetMonth`/`PrevMonth`/`NextMonth`/`GoToday`/`SetDisabledDate`/`OnChanged`）、Carousel（`CurrentIndex`/`Len`/`SetIndex`/`Next`/`Prev`/`SetItems`/`SetAutoplay`/`StopAutoplay`）、Anchor（`Active`/`SetActive`/`SetItems`/`OnSelect`/`OnChange`）、Image（`SetResource`/`SetFile`/`SetImage`/`SetSize`/`SetFit`/`SetAlt`/`OpenPreview`/`ClosePreview`/`PreviewOpen`）、FloatButton（`SetIcon`/`SetText`/`SetBadge`/`SetDisabled`）、Tour（`Open`/`Close`/`Next`/`Prev`/`Current`/`Len`/`PopupOpen`/`SetSteps`/`OnChange`/`OnFinish`/`OnClose`）。
- 需要回调或交互的组件实现 `fyne.Tappable` / `desktop.Hoverable` / `desktop.Keyable` / `fyne.Draggable`。
- 颜色不直接使用 `color.NRGBA` 字面量，统一取 `theme.Token` 或 `theme/paletteCurrent`；图标通过 `IconResource(name, color)` 动态取当前主题色。
- 浮层宿主 `OverlayHost` 额外提供 `ModalCount()` / `CloseModals()` / `NotificationCount()` / `CloseNotifications()` / `DrawerCount()` / `CloseDrawers()` / `PopoverCount()` / `ClosePopovers()`，便于测试与路由切换时统一收起。

## 主题接入与明暗切换

```go
a.Settings().SetTheme(uikit.New())   // 跟随系统主题变体
a.Settings().SetTheme(uikit.Light()) // 强制浅色
a.Settings().SetTheme(uikit.Dark())  // 强制深色
```

运行时切换（Showcase 中的做法）：

```go
a.Settings().SetTheme(uikit.Forced(fyneTheme.VariantDark))
a.Settings().SetTheme(uikit.Forced(fyneTheme.VariantLight))
```

自定义控件取色：

```go
p := uikit.TokenFor(fyne.CurrentApp().Settings().ThemeVariant())
p.Accent // 系统蓝
```

### 令牌摘要

| 语义 | 浅色 | 深色 |
| --- | --- | --- |
| 系统蓝 Accent | `#007aff` | `#0a84ff` |
| 画布 Canvas | `#ffffff` | `#1d1e24` |
| 侧栏 Sidebar | `#f0f4fa` | `#17181d` |
| 壳层 Chrome（标题栏/状态栏） | `#eef2f8` | `#18191e` |
| 分区 Surface1（看板列体/表格卡底） | `#f7f8fa` | `#23242b` |
| 卡片 Card | `#ffffff` | `#2a2b34` |
| 弹层 MenuBg | `#ffffff` | `#2a2b32` |
| 分段滑块 SegThumb | `#ffffff` | `#555760` |
| 正文 Text | `#1d1d1f` | `#f5f5f7` |
| 次要文字 Text2 | `#424247` | `#c2c2ca` |
| 占位 Text3 | `#6e6e73` | `#92929c` |
| 成功 / 警告 / 错误 | `#28cd41` / `#ff9f0a` / `#ff3b30` | `#30d158` / `#ffd60a` / `#ff453a` |
| 间距 | 4 / 8 / 12 / 16 / 20 / 24 / 32 | 同左 |
| 圆角 | 6 / 8 / 12 / 16 | 同左 |
| 控件高 | 28 / 32 / 40 | 同左 |
| 表格 | 行 34 / 表头 32 | 同左 |
| 壳层 | 侧栏 224 / 标题栏 40 / 状态栏 28 | 同左 |

## 字体说明

Fyne v2 只解析单字体文件（TTF/OTF），不解析 TTC 字体集合。为了让开箱即用且跨平台一致，本库在 `theme/assets/` 内嵌了 **Noto Sans SC 子集**，由 `theme/fonts.go` 通过 `//go:embed` 编译进二进制：

- `NotoSansSC-Regular.ttf`（wght 400，约 2.4MB）与 `NotoSansSC-SemiBold.ttf`（wght 600 用于加粗标题/主按钮，约 2.4MB）。
- 子集由系统 `NotoSansSC-VF.ttf` 实例化并按 GB2312 汉字 + ASCII + 常用标点裁剪，覆盖常规中英文界面文案。
- 许可为 **SIL Open Font License 1.1**，许可证全文见 `theme/assets/OFL.txt`。
- 覆盖方式：设置环境变量 `REIMS_FONT`（常规）与 `REIMS_FONT_BOLD`（粗体）指向任意合法单文件 TTF/OTF 即可替换内嵌字体（例如需要 GBK 生僻字时）。
- `theme.FontStatus()` 返回当前生效的字体状态描述（内嵌子集或外部字体路径），可用于「关于」页。
- 斜体、等宽与符号样式始终使用 Fyne 默认字体（拉丁字符覆盖完整）。

## 运行 Showcase 与生成截图

```powershell
# 启动真实窗口演示（1280×800）
go run ./cmd/showcase

# 离屏渲染 61 张截图到 docs/screenshots/（可加 -out 指定目录）
go run ./cmd/preview -out docs/screenshots

# 只重生成某一张
go run ./cmd/preview -out docs/screenshots -only tasks-light
```

Showcase 是一个完整的「项目工作台」：

- **外壳**：40px 标题栏（折叠侧栏按钮 + 蓝色 R 品牌标 + 「项目工作台」+ 居中命令式搜索框「搜索任务 Ctrl K」+ 主题切换），224px 侧栏可折叠，底部 28px 状态栏显示进行中/已逾期/本周截止计数、进度条与同步时间。
- **项目工作台页面**：任务看板（三列，可切换显示已完成列）、任务列表（搜索 + 状态筛选 Segmented + 自绘表格 + 真实分页，每页 8 条）、里程碑、成员、设置（主题模式、显示已完成列、导出 JSON、清空已完成确认）。
- **组件库页面（13 页）**：组件总览（70 个组件）、按钮与标签、提示与进度、输入与选择（含 DatePicker / TimePicker）、开关与表单、数据展示（含列筛选/列宽拖拽/编辑/汇总）、反馈与浮层（含 Drawer / Popconfirm / Popover）、导航与页面、展示与导航（面包屑、步骤条、描述列表、统计数值、环形进度、骨架屏、折叠面板、分页、Tooltip、Tree、Upload、List、Timeline、Result）、选择增强与表单（多选搜索 Select、AutoComplete、Cascader、TreeSelect、DatePicker 月份/年份、RangePicker、横向/内联 Form 与 FormList）、高级表格与树（树形 Table、列筛选、列宽拖拽、单元格编辑、汇总行、Tree 半选/搜索、Upload 取消/重试/拖放）、协作与展示（Rate 评分、Mentions 提及、Transfer 穿梭框、Watermark 水印、QRCode 二维码）、引导与媒体（ColorPicker 颜色选择、Calendar 日历、Carousel 走马灯、Anchor 锚点、Image 图片预览、FloatButton 悬浮按钮、Tour 漫游引导）。
- **交互**：项目筛选、状态筛选、关键字搜索、任务列表分页、完成任务（可撤回为待办）、删除确认、新建任务（标题/日期校验 + 优先级分段选择）、清空已完成二次确认、导出任务清单、侧栏折叠、浅/深/跟随系统主题切换、右下角轻提示、右上角通知提醒、悬停文字提示。

`internal/showcase/data.go` 为内存种子数据（10 个任务、4 个成员、3 个项目、3 个里程碑），逾期与本周截止按当天日期动态计算，退出不持久化。

## 测试与自检

```powershell
go build ./...
go vet ./...
go test ./... -count=1
```

- `theme/theme_test.go`：令牌取值、主题映射、尺寸常量、内嵌字体资源与 `FontStatus`。
- 根目录 `fyneui_test.go`：通过公开门面构造全部组件并完成一次布局与绘制（兜住 `fyneui.go` 的类型别名与构造函数转发）、Tour 状态方法、OverlayHost 的 Modal / Confirm / Message 开关、常量与排版辅助函数。
- `examples/basic/main_test.go`：无窗口渲染示例页面，设置 `EXAMPLE_SCREENSHOT=<绝对路径>` 时另存 PNG 便于检查布局。
- 以下组件测试均位于 `internal/fyneui/`：
- `widgets_test.go`：Button 点击/禁用/加载/尺寸/图标、Input 输入与清除、InputNumber 步进夹取、Select 弹层与回调、Switch 切换、Slider 取整与点击、Form 校验、Table 排序（数值/百分比/自定义 `Sorter`）/多选/空态、Tabs 切换与禁用、Menu 展开/选择与选中行蓝字主题色、Dropdown 弹层、基础展示组件渲染。
- `upload_click_test.go`：Upload 行右侧移除图标通过画布坐标真实点击并清空文件。
- `new_components_test.go`：IconResource 缓存与描边色、IconButton 点击/禁用/换图标、Soft Badge 与 DotBefore、Avatar 圆形/方形与首字、Segmented 点击/选中/FullWidth 等宽、SearchBox 回调、Modal Description/Validate/DisableOK/CloseModals、Toast 右下角定位。
- `advanced_components_test.go`：Breadcrumb 点击/悬停/SetItems、Collapse 展开/收起/手风琴/点击切换、Pagination 省略号算法/夹取/点击/悬停、Steps 状态与点击、CircleProgress 夹取/绘制/隐藏文字、Skeleton 两种形态、Descriptions 行列与 Span、Statistic 文本与前后缀、Tooltip 悬停显示隐藏、Notification 右上角堆叠/操作/关闭。
- `overlay_test.go`：OverlayHost 浮层栈、Modal 确定/遮罩/DisableClose、Confirm、Message 生命周期与定时器。
- `p0_components_test.go`：DatePicker 初始值/打开/点击日期/月份切换/禁用/清空、TimePicker 步长/时选择/确定/此刻、Tree 展开折叠/选中/复选级联/禁用/全选、Drawer 打开/关闭/遮罩/Footer/HideClose/批量关闭、Popover 与 Popconfirm 定位/外部关闭/确认取消回调、Result 四种状态渲染、Timeline 换行与空态、List 点击/禁用/悬停/空列表、Upload 添加/超限/进度/移除/清空/拷贝语义。
- `batch1_test.go`：Select 多选搜索/取消勾选/清空与 Tag 折叠、AutoComplete 输入过滤/选择/禁用、Cascader 展开/叶子提交/`ChangeOnSelect`、TreeSelect 单选与多选、DatePicker 禁用日期/月份/年份翻页、RangePicker 两次点击/反向排序/禁用/SetRange/Clear、Form 横排/内联/校验与增删项、FormList 增删与 MinItems/MaxItems 限制。
- `p1_test.go`：第二批能力测试——Select/AutoComplete 键盘导航与过滤后弹层高度自适应、RangePicker 关闭时清理未提交草稿、FormList 增删行外层重排、Table 列筛选与汇总行、树形表格/列宽拖拽/单元格编辑、Tree 半选/父节点回写/严格模式/搜索/懒加载、Upload 异步队列并发/取消/重试/Accept 与拖放。
- `p2_components_test.go`：第三批组件测试——Rate 半星点击/清除/悬停预览/禁用/整星取整、Mentions `@` 触发/过滤/回车插入/Esc 关闭/选项更新/禁用、Transfer 勾选移动/行点击/禁用项/搜索全选/`SetTargetKeys`/`SetDataSource`/按钮禁用态、QRCode 矩阵生成/尺寸/级别/空内容、Watermark tile 生成与内容撑满、Input 文本与占位符实际绘制回归。
- `p3_components_test.go`：第四批组件测试——FloatButton 圆形/胶囊/角标/禁用、Anchor 点击切换与 `SetItems` 回退、ColorPicker 十六进制解析/预设点击/应用/清除/禁用、Calendar 日期点击/禁用日/翻月/今天、Carousel 切换/回绕/指示点/SetItems/隐藏控件、Image 占位/资源/文件/已解码图像/全屏预览/自定义点击、Tour 打开/上一步/下一步/完成/关闭/无目标居中。
- `internal/showcase/showcase_test.go`：各页面构建与截图、工作台交互流（任务列表筛选/搜索/项目过滤、分页切换与筛选重置、完成与恢复、删除确认、新建任务、清空确认、侧栏折叠、主题模式、轻提示、通知、文字提示、浅深色切换）、选择增强页各弹层打开与 FormList 添加、高级表格与树页的列筛选/树搜索演示、协作与展示页的 Mentions 弹层与 Transfer 移动及深浅色渲染、引导与媒体页的 ColorPicker / Image / Tour / Carousel 演示与深浅色渲染、切换页面后滚动位置归零。

首次 `go test` 需要链接 Fyne 的 CGO 依赖，耗时可能数分钟；后续会命中构建缓存。

## 与 Ant Design 的差异

- **视觉不照搬 Ant**：Ant 默认主色 `#1677ff` 与 6px 控件圆角、大内边距在桌面高密度场景偏松；本库统一使用 Reims 令牌（系统蓝、32px 控件、34px 表格行、6/8/12/16 圆角）。
- **组件命名与交互对齐 Ant**：`Button/Primary/Default/Dashed/Text/Link`、`InputNumber`、`Select`、`Segmented`、`Table` 排序选择、`Modal/Confirm/Message`、`Tabs/Menu/Dropdown` 等概念一一对应。
- **浮层不走系统窗口**：Modal / Confirm / Message / Notification / Drawer / Popover / Popconfirm 由 `OverlayHost` 在页面画布内绘制，与桌面一体；Select 单选且不可搜索时使用 Fyne 原生 `PopUpMenu`，多选或可搜索时使用自绘下拉卡片；`AutoComplete` / `Cascader` / `TreeSelect` / `DatePicker` / `RangePicker` / `TimePicker` 使用 `widget.PopUp` 并做上下翻转/水平夹取。
- **表格基于 `widget.List` 虚拟化**：表头自绘、行虚拟复用，适合上千行；复杂单元格内置文本与 Tag 两种展示，并支持列筛选、列宽拖拽、汇总行、树形数据与双击单元格编辑。
- **弹层与交互补齐**：Select/AutoComplete 支持上下键、回车与 Esc 键盘操作，过滤后弹层高度按可见项收缩；Mentions 复用同一键盘选择模型；FormList 增删行自动重排外层布局；Tree 支持半选展示与父节点回写、搜索保留祖先路径、`LoadData` 懒加载；Upload 支持拖放、并发队列、取消与重试；Transfer 提供搜索、全选与勾选移动。
- **桌面限制**：Fyne 无法去除系统原生窗口边框，因此不绘制 Web 版中的假窗口三键。

## Roadmap

P0（DatePicker、TimePicker、Tree、Upload、Drawer、Popconfirm、Result、Timeline、List、Popover）已完成。

第一批 Ant Design 对齐能力已完成：Select 多选搜索/清空/Tag、AutoComplete、Cascader、TreeSelect、DatePicker 月份/年份/禁用日期、RangePicker、Form 横向/内联布局与 FormList。

第二批 Ant Design 对齐能力已完成：Table 列宽拖拽 / 列筛选 / 汇总行 / 树形数据 / 单元格编辑；Tree 半选与父节点回写 / `CheckStrictly` / 搜索 / 懒加载；Upload 异步队列 / 并发 / 取消重试 / 拖放；Select 与 AutoComplete 键盘导航及弹层高度自适应；FormList 增删行自动重排。

第三批 Ant Design 对齐能力已完成：Rate 评分、Mentions 提及、Transfer 穿梭框、Watermark 水印、QRCode 二维码；同时修复 Input 内层 Entry 未参与布局导致文本/占位符不显示的问题。

第四批 Ant Design 对齐能力已完成：ColorPicker 颜色选择、Calendar 日历、Carousel 走马灯、Anchor 锚点、Image 图片与全屏预览、FloatButton 悬浮按钮、Tour 漫游引导。

后续计划补齐的 Ant Design 能力：

- **P2 剩余**：Flex / 响应式 Grid 与 Layout、Splitter、ConfigProvider 与 locale；Table 展开行 / 固定列 / 虚拟列宽持久化。

## 许可与归属

设计令牌取自 [Nwflower/Reims-Go](https://github.com/Nwflower/Reims-Go) 与 `reims-ui-kit`；线性图标路径数据参考 Lucide（ISC License）；内嵌 Noto Sans SC 子集采用 SIL OFL 1.1；Fyne 采用 BSD-3-Clause。详见 [NOTICE.md](NOTICE.md)。本项目采用 [MIT License](LICENSE)。