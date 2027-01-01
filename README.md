# Fyne UI Kit（Reims 风格 · Ant Design 式组件体系）

[![CI](https://github.com/myoldhome/fyne-ui-kit/actions/workflows/ci.yml/badge.svg)](https://github.com/myoldhome/fyne-ui-kit/actions/workflows/ci.yml)

用 Go + [Fyne v2.8](https://fyne.io/) 实现的桌面端组件库：组件分类、命名与交互范式仿 **Ant Design**，视觉严格采用 **Reims-Go / reims-ui-kit** 的令牌体系——单一系统蓝、中性白灰画布、4px 栅格、6/8/12/16 圆角、32px 控件高度与 34px 表格行高，不做渐变、假 KPI 与多色装饰。

- 模块路径：`github.com/myoldhome/fyne-ui-kit`（根包 `fyneui`，主题子包 `theme`）
- 依赖版本：`fyne.io/fyne/v2 v2.8.5`
- 演示程序：`cmd/showcase`（1280×800，一体化标题栏 + 224px 侧栏 + 28px 状态栏，浅/深色切换）
- AI 原生自动化：Showcase 可选开启本地语义命令服务（默认关闭、仅 loopback + 随机令牌），配合 `cmd/fyneui-mcp`、`cmd/reims-ctl`、Record/Replay、可视化调试面板与内置 AI 助手（Provider 工具循环 + 人工确认）让外部 Agent 直接调用与调试，见 [AI 原生自动化与调试](docs/AUTOMATION.md)
- 截图生成：`cmd/preview`（基于 Fyne 测试驱动离屏渲染，无需真实显示器）
- 内嵌字体与线性 SVG 图标，克隆即可编译，不依赖系统字体

## 文档导航

| 文档 | 内容 |
| --- | --- |
| [使用指南](docs/GUIDE.md) | 按场景归并的代码片段：浮层与反馈、表单与基础控件、数据展示、选择器、日期与时间、表格与树、上传、媒体与引导、日志视图、任务运行与任务面板 |
| [API 参考](docs/API.md) | 每个组件的配置字段、方法签名、枚举与公共类型 |
| [组件总表](docs/COMPONENTS.md) | 76 个组件的构造入口、能力要点与 API 约定 |
| [截图画廊](docs/screenshots/README.md) | 69 张 1280×800 预览截图，按项目工作台与组件库页面分组 |
| [性能基线与阈值](docs/PERF.md) | 脚本控制台能力的实测基线、验收阈值（PRD §4.5 回填）、H1/H2 结论、M2-5 优化记录、热路径微优化与回归基线 |
| [主题与字体](docs/THEME.md) | 明暗主题切换、令牌摘要与内嵌 Noto Sans SC 说明 |
| [开发与自检](CONTRIBUTING.md) | 环境、常用命令、Showcase 与截图生成、测试清单、提交与版本约定 |
| [AI 原生自动化与调试](docs/AUTOMATION.md) | 语义命令层、语义快照、本地 JSON-RPC、MCP stdio 桥、`reims-ctl` CLI、Record/Replay、可视化调试面板、内置 AI 助手、追踪包与安全边界 |
| [更新日志与待办](CHANGELOG.md) | 版本变更记录与 Roadmap 待办 |
| [归属与许可](NOTICE.md) | 第三方项目、字体与图标许可 |
| [PRD · 脚本控制台基础能力](docs/product/PRD-脚本控制台基础能力.md) | v1.0 定稿：背景、目标用户、核心需求、优先级、业务指标、边界约束与验收标准 |
| [实施计划 · M0–M2](docs/product/实施计划-脚本控制台基础能力-M0-M2.md) | 脚本控制台能力的任务拆解、估时、退出闸门与进度勾选（进度唯一维护处） |
| [竞品分析](docs/product/COMPETITIVE-ANALYSIS.md) | 2026-12-31 快照：Fyne / Wails FluidUI / Gio / GPUI Kit 对比与 90 天行动建议 |

## 截图精选

### 项目工作台 · 任务看板（浅色）

![任务看板 · 浅色](docs/screenshots/kanban-light.png)

### 项目工作台 · 任务列表（浅色）

![任务列表 · 浅色](docs/screenshots/tasks-light.png)

### 新建任务对话框

![新建任务对话框](docs/screenshots/newtask-modal-light.png)

### 开关与表单

![开关与表单](docs/screenshots/form-light.png)

### 布局与国际化

![布局与国际化](docs/screenshots/layout-light.png)

全部 69 张截图与分组说明见 [截图画廊](docs/screenshots/README.md)。

## 特性

- **Reims 令牌单一来源**：所有颜色、间距、圆角、字号集中在 `theme/tokens.go`，组件与示例一律从 `theme.Token` 取色，无散落 hex。
- **脚本控制台基础能力**：`LogView`（固定行高虚拟滚动、10 万行环形缓冲、级别过滤/搜索/跟随、导出）与 `TaskRunner` / `TaskPanel`（并发任务、stdout/stderr 流式收集、停止与进程树清理、重试、状态面板），配完整示例 `examples/console` 与性能记录 `docs/PERF.md`。
- **AI 原生语义命令与调试**：Showcase 内置 `internal/automation`（纯标准库）语义命令层，UI、测试与 Agent 共用同一套命令与校验；`ui_snapshot` 输出带稳定 ID 的语义节点，`ui_click` / `ui_set_text` / `ui_select` 按语义 ID 操作，`ui_get_state` 读取业务状态，`trace_export` 导出含 `meta.json` / `state.json` / `trace.jsonl` / `screenshot.png` 的调试 zip；新增 `record_start` / `record_stop` / `record_cancel` / `record_status` / `replay_run` 录制回放（恢复基线、首败停止）；设置页提供可视化调试面板（动作时间线、录制回放、保存录制、导出追踪包）与内置 AI 助手（OpenAI-compatible Provider、工具循环、修改操作人工确认）；可选开启 loopback + Bearer Token 的本地 JSON-RPC 服务，并提供 `cmd/fyneui-mcp`（MCP stdio 桥）与 `cmd/reims-ctl`（调试 CLI）；详见 [docs/AUTOMATION.md](docs/AUTOMATION.md)。
- **布局与国际化**：`NewFlex` 弹性布局（换行、主轴/交叉轴对齐、间距）、响应式 `Breakpoint` / `ResponsiveGrid` / `ResponsiveLayout`、`NewSplitter` 可拖动分隔面板、`NewConfigProvider` 与 `SetLocale` 内置 `zh-CN` / `en-US` 文案及 `Overrides` 覆盖；`Table` 支持展开行、左/右固定列与列宽持久化（`MemoryColumnWidthStore` / `FileColumnWidthStore`）。
- **浅/深两套主题**：`theme.New()` 跟随系统；`theme.Light()` / `theme.Dark()` / `theme.Forced(variant)` 强制指定变体，运行时可即时切换。
- **自绘关键控件**：Button、IconButton、Input、SearchBox、Segmented、InputNumber、Select（多选/搜索/键盘导航/弹层高度自适应）、AutoComplete（键盘导航/高度自适应）、Cascader、TreeSelect、DatePicker（日期/月份/年份/范围）、RangePicker、TimePicker、ColorPicker、Calendar、Carousel、Anchor、Image、FloatButton、Tour、Mentions、Transfer、Rate、Watermark、QRCode、Switch、Slider、Tag、Badge（含 Soft 胶囊）、Avatar、Card、Alert、Table（列宽拖拽/列筛选/汇总行/树形数据/单元格编辑）、Tabs、Menu、Breadcrumb、Steps、Collapse、Pagination、Descriptions、Statistic、CircleProgress、Skeleton、Tooltip、Tree（半选/父节点回写/严格模式/搜索/懒加载）、Upload（异步队列/并发/取消/重试/拖放）、List、Timeline、Result、Form（纵向/横向/内联）与 FormList 等按 Reims 密度自绘，不套用 Fyne 默认的大圆角与宽松内边距。
- **lucide 线性 SVG 图标**：`Icon` / `IconButton` 支持 45 个 24×24 网格、1.75 描边的线性图标（按名 + 色缓存为 `fyne.StaticResource`），按钮、徽标、空态、弹窗关闭、日期/时间、上传、轻提示、通知、面包屑、分页、步骤条与表格操作列统一使用。
- **页内浮层**：`OverlayHost` 统一承载 Modal / Confirm / Message / Notification / Drawer / Popconfirm / Popover，全部绘制在页面画布内，不弹出系统级窗口；Modal 支持描述文字、`Validate` 校验与 `DisableOK`，Drawer 支持左右停靠与 Footer，Popover/Popconfirm 相对锚点定位并自动翻转/夹取，轻提示在右下角堆叠，通知提醒在右上角堆叠并支持操作按钮与自动关闭。
- **内嵌中文字体**：`theme/assets/` 随二进制内嵌 Noto Sans SC 子集（常规 + SemiBold，各约 2.4MB，SIL OFL 1.1），开箱即显示中文，无需系统字体或网络（见 [主题与字体](docs/THEME.md#字体说明)）。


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

更多场景（对话框、表格、日期时间、树、上传、选择器等）见 [使用指南](docs/GUIDE.md)；可直接运行的完整示例见 [`examples/basic`](examples/basic/main.go)（`go run ./examples/basic`）。

### 3. AI 原生自动化与调试（可选）

Showcase 默认不监听端口；需要让外部 Agent 直接调用时再开启本地自动化服务：

```powershell
# 启动 Showcase，写入端点文件（默认用户缓存目录 fyne-ui-kit/automation.json）
go run ./cmd/showcase -automation 127.0.0.1:0

# 用调试 CLI 读取语义快照 / 切页 / 截图 / 导出追踪包
go run ./cmd/reims-ctl snapshot
go run ./cmd/reims-ctl open-page tasks
go run ./cmd/reims-ctl screenshot -out showcase.png
go run ./cmd/reims-ctl trace-export -out .\traces

# 录制一段操作，漂移现场后回放（回放前自动恢复录制基线）
go run ./cmd/reims-ctl record-start
go run ./cmd/reims-ctl click nav.kanban
go run ./cmd/reims-ctl record-stop -out .\recording.json
go run ./cmd/reims-ctl replay .\recording.json

# 作为 MCP 服务器供 Agent 调用（stdio JSON-RPC，桥接本地 Showcase）
go run ./cmd/fyneui-mcp
```

设置页「自动化与 AI」还可直接打开可视化调试面板与内置 AI 助手；助手使用 OpenAI-compatible 接口并在修改界面前弹出确认框：

```powershell
$env:FYNEUI_AI_MODEL="qwen-plus"
$env:FYNEUI_AI_BASE_URL="https://dashscope.aliyuncs.com/compatible-mode/v1"
$env:FYNEUI_AI_API_KEY="<你的密钥>"
go run ./cmd/showcase
```

命令列表、语义节点 ID、HTTP JSON-RPC 协议、录制/回放、调试面板、内置 AI 助手配置与安全边界见 [AI 原生自动化与调试](docs/AUTOMATION.md)。

## 组件分类概览

| 分类 | 数量 | 代表组件 |
| --- | --- | --- |
| 主题与基础 | 3 | Theme / Tokens、OverlayHost、ConfigProvider |
| 通用 | 7 | Button、IconButton、Icon、Typography、Divider、Tag、Badge |
| 布局 | 5 | Flex、响应式 Grid / Layout、Space / Row / Col / Grid、Splitter 分隔面板、Card |
| 数据录入 | 24 | Input、Select、DatePicker、TimePicker、Tree、Upload、Form、FormList、Transfer、Rate |
| 数据显示 | 17 | Table、List、LogView、TaskPanel、Statistic、Descriptions、Timeline、Result、Image、Carousel、Watermark、QRCode |
| 反馈 | 11 | Alert、Modal、Drawer、Popover、Popconfirm、Confirm、Message、Notification、Tooltip、Spin、FloatButton |
| 导航 | 9 | Tabs、Menu、Dropdown、Breadcrumb、Steps、Pagination、Collapse、Anchor、Tour |

完整 76 个组件的构造入口与能力要点见 [组件总表](docs/COMPONENTS.md)。

## 项目结构

```text
fyne-ui-kit/
├── fyneui.go                 # 根包 fyneui 公开门面：类型别名、常量与构造函数转发
├── fyneui_test.go / fyneui_p2_test.go  # 根包公开门面冒烟测试
├── examples/
│   ├── basic/               # 最小可运行示例与无窗口渲染测试（go run ./examples/basic）
│   └── console/             # 脚本控制台示例：TaskRunner + TaskPanel + LogView 完整流程（go run ./examples/console）
├── internal/
│   ├── automation/           # 语义命令层：Registry、Trace、录制回放、AI 助手与 Provider、本地 JSON-RPC、MCP 桥与追踪包（纯标准库）
│   ├── fyneui/               # 组件实现与单元测试（116 个 Go 文件）
│   └── showcase/             # Showcase 页面、演示逻辑、语义命令绑定、调试面板与内置助手界面（模块内部包，不对外暴露）
├── theme/                    # 主题子包：Reims 令牌、明暗主题、字体与图标资源
├── cmd/
│   ├── showcase/             # 桌面演示程序入口（go run ./cmd/showcase）
│   ├── preview/              # 离屏截图命令（go run ./cmd/preview）
│   ├── fyneui-mcp/           # MCP stdio 桥，连接已开启自动化的 Showcase
│   └── reims-ctl/            # 自动化语义命令调试 CLI
├── docs/
│   ├── GUIDE.md              # 使用指南（按场景归并的代码片段）
│   ├── API.md                # 组件与主题 API 参考
│   ├── AUTOMATION.md         # AI 原生自动化与调试：命令、录制回放、调试面板、AI 助手、MCP、CLI、追踪包与安全边界
│   ├── COMPONENTS.md         # 76 个组件总表与 API 约定
│   ├── PERF.md               # 性能基线、验收阈值与回归基线
│   ├── THEME.md              # 主题接入、令牌摘要与字体说明
│   ├── screenshots/          # 69 张 1280×800 预览截图与索引 README
│   └── product/              # 产品与规划文档：脚本控制台 PRD、M0–M2 实施计划、竞品分析
├── .github/                  # GitHub Actions CI、Issue 模板与 PR 模板
├── CHANGELOG.md              # 版本变更与待办事项
├── CONTRIBUTING.md           # 开发环境、常用命令、测试与截图生成、提交约定
├── README.md / NOTICE.md / LICENSE
├── go.mod / go.sum / .gitignore
```

> 说明：项目根目录只保留配置、文档与入口门面文件 `fyneui.go`；全部组件实现与测试收拢到 `internal/fyneui/`，根包通过类型别名和函数转发保持 `github.com/myoldhome/fyne-ui-kit` 的导入路径与公开 API 不变。构建产物输出到被 `.gitignore` 忽略的 `bin/`。

## 与 Ant Design 的差异

- **视觉不照搬 Ant**：Ant 默认主色 `#1677ff` 与 6px 控件圆角、大内边距在桌面高密度场景偏松；本库统一使用 Reims 令牌（系统蓝、32px 控件、34px 表格行、6/8/12/16 圆角）。
- **组件命名与交互对齐 Ant**：`Button/Primary/Default/Dashed/Text/Link`、`InputNumber`、`Select`、`Segmented`、`Table` 排序选择、`Modal/Confirm/Message`、`Tabs/Menu/Dropdown` 等概念一一对应。
- **浮层不走系统窗口**：Modal / Confirm / Message / Notification / Drawer / Popover / Popconfirm 由 `OverlayHost` 在页面画布内绘制，与桌面一体；Select 单选且不可搜索时使用 Fyne 原生 `PopUpMenu`，多选或可搜索时使用自绘下拉卡片；`AutoComplete` / `Cascader` / `TreeSelect` / `DatePicker` / `RangePicker` / `TimePicker` 使用 `widget.PopUp` 并做上下翻转/水平夹取。
- **表格基于 `widget.List` 虚拟化**：表头自绘、行虚拟复用，适合上千行；复杂单元格内置文本与 Tag 两种展示，并支持列筛选、列宽拖拽、汇总行、树形数据、可展开行、左右固定列、列宽持久化与双击单元格编辑。
- **弹层与交互补齐**：Select/AutoComplete 支持上下键、回车与 Esc 键盘操作，过滤后弹层高度按可见项收缩；Mentions 复用同一键盘选择模型；FormList 增删行自动重排外层布局；Tree 支持半选展示与父节点回写、搜索保留祖先路径、`LoadData` 懒加载；Upload 支持拖放、并发队列、取消与重试；Transfer 提供搜索、全选与勾选移动。
- **桌面限制**：Fyne 无法去除系统原生窗口边框，因此不绘制 Web 版中的假窗口三键。

## Roadmap

P0（DatePicker、TimePicker、Tree、Upload、Drawer、Popconfirm、Result、Timeline、List、Popover）已完成。

第一批 Ant Design 对齐能力已完成：Select 多选搜索/清空/Tag、AutoComplete、Cascader、TreeSelect、DatePicker 月份/年份/禁用日期、RangePicker、Form 横向/内联布局与 FormList。

第二批 Ant Design 对齐能力已完成：Table 列宽拖拽 / 列筛选 / 汇总行 / 树形数据 / 单元格编辑；Tree 半选与父节点回写 / `CheckStrictly` / 搜索 / 懒加载；Upload 异步队列 / 并发 / 取消重试 / 拖放；Select 与 AutoComplete 键盘导航及弹层高度自适应；FormList 增删行自动重排。

第三批 Ant Design 对齐能力已完成：Rate 评分、Mentions 提及、Transfer 穿梭框、Watermark 水印、QRCode 二维码；同时修复 Input 内层 Entry 未参与布局导致文本/占位符不显示的问题。

第四批 Ant Design 对齐能力已完成：ColorPicker 颜色选择、Calendar 日历、Carousel 走马灯、Anchor 锚点、Image 图片与全屏预览、FloatButton 悬浮按钮、Tour 漫游引导。

第五批 Ant Design 对齐能力已完成（P2 剩余）：Flex 弹性布局、响应式 Grid / Layout、Splitter 分隔面板、ConfigProvider 与 locale 国际化；Table 展开行、左/右固定列与虚拟列宽持久化。

AI 原生自动化已完成：语义命令注册表与语义快照、本地 loopback + Token JSON-RPC 服务、MCP stdio 桥（`cmd/fyneui-mcp`）、调试 CLI（`cmd/reims-ctl`）、追踪包导出、Record/Replay 录制回放、可视化调试面板与内置 AI 助手（OpenAI-compatible Provider、工具循环、修改操作人工确认）。

## 许可与归属

设计令牌取自 [Nwflower/Reims-Go](https://github.com/Nwflower/Reims-Go) 与 `reims-ui-kit`；线性图标路径数据参考 Lucide（ISC License）；内嵌 Noto Sans SC 子集采用 SIL OFL 1.1；Fyne 采用 BSD-3-Clause。详见 [NOTICE.md](NOTICE.md)。本项目采用 [MIT License](LICENSE)。
