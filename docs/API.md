# Fyne UI Kit API 参考

本文档是 `github.com/myoldhome/fyne-ui-kit` 的组件与主题 API 参考（根包 `fyneui.go` 为公开门面，组件实现位于 `internal/fyneui/`），按源码导出声明整理，覆盖通用组件、数据录入、数据显示（含脚本控制台的 LogView / TaskRunner / TaskPanel）、反馈与浮层、导航五类组件，以及主题子包、工具函数、枚举与公共类型。

- 模块路径：`github.com/myoldhome/fyne-ui-kit`
- 根包：`fyneui`（`import "github.com/myoldhome/fyne-ui-kit"`）
- 主题子包：`theme`（`import "github.com/myoldhome/fyne-ui-kit/theme"`）
- 适用版本：`v0.3.17` 及之后（含本地 CHANGELOG 提交）
- 文档生成日期：2027-01-01

## 目录

- [接入与约定](#接入与约定)
- [主题包 API](#主题包-api)
- [工具函数与布局辅助](#工具函数与布局辅助)
- [通用组件](#通用组件)
- [数据录入](#数据录入)
- [数据显示](#数据显示)
- [反馈与浮层](#反馈与浮层)
- [导航](#导航)
- [枚举与公共类型](#枚举与公共类型)

## 接入与约定

### 最小接入示例

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	"github.com/myoldhome/fyne-ui-kit/theme"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(theme.New()) // 跟随系统明暗

	content := container.NewVBox(
		fyneui.Title("示例页面", 1),
		fyneui.NewButton(fyneui.ButtonConfig{
			Text: "确定",
			OnTapped: func() { println("clicked") },
		}),
	)

	// 需要 Modal / Drawer / Popover / Message / Notification 等页内浮层时，
	// 用 OverlayHost 包裹页面根内容，并通过 host 调用对应方法。
	host := fyneui.NewOverlayHost(content)
	w := a.NewWindow("Demo")
	w.Resize(fyne.NewSize(960, 640))
	w.SetContent(host)
	w.ShowAndRun()
}
```

### 统一约定

- **构造方式**：组件统一使用 `NewXxx(XxxConfig) *Xxx`；`Config` 零值通常即默认外观，必填项会在对应配置表中注明。
- **配置字段命名**：仿 Ant Design，常用字段包括 `Type`、`Size`、`Status`、`Disabled`、`Text`、`Value`/`Values`、`Placeholder`、`OnChanged`、`OnTapped`、`IconName`、`Soft` 等。
- **程序化更新 vs 回调**：`SetText`、`SetValue`、`SetValues`、`SetRange`、`SetOptions`、`SetValue`、`SetChecked`、`SetExpandedKeys` 等 `Set*` 方法通常**不触发** `OnChanged` / `OnSelect` / `OnCheck` 等回调；只有用户交互（点击、选择、输入）触发回调。个别例外在方法说明中单独标注。
- **浮层宿主**：`ShowModal`、`Confirm`、`Message`、`Notification`、`ShowDrawer`、`ShowPopover`、`ShowPopconfirm` 均为 `OverlayHost` 的方法，浮层绘制在页面内部而非系统窗口；`Tooltip`、`Select`/`DatePicker` 等下拉弹层由组件自身管理。
- **颜色与图标**：组件内部颜色全部取 `theme.Token`；自定义控件可通过 `theme.New().Token()` 或 `theme.TokenFor(variant)` 取当前语义色。图标使用 `IconResource(name, color)` 生成，按名称与颜色缓存。
- **文本换行**：`Title` / `Text` / `Paragraph`、`List` / `Timeline` 等文本在 `Col`、`Grid`、`Card` 等受限宽度容器内会按宽度自动换行；自定义布局可调用 `HeightForWidth(obj, width)` 获取高度。
- **交互接口**：需要点击、悬停、键盘、拖拽的组件已实现 `fyne.Tappable` / `desktop.Hoverable` / `desktop.Keyable` / `fyne.Draggable` 等接口；这些底层事件方法不在每个组件的方法表中重复列出。
- **并发与状态**：组件状态方法供 UI 主线程调用；`Upload.UploadFunc` 的 `report` 可在任意 goroutine 调用（见 Upload 说明）。

## 主题包 API

导入路径：`github.com/myoldhome/fyne-ui-kit/theme`，包名 `theme`。

### 主题构造

| 函数 | 说明 |
| --- | --- |
| `theme.New() fyne.Theme` | 返回跟随系统明暗的 Reims 主题 |
| `theme.Light() fyne.Theme` | 返回强制浅色的 Reims 主题 |
| `theme.Dark() fyne.Theme` | 返回强制深色的 Reims 主题 |
| `theme.Forced(v fyne.ThemeVariant) fyne.Theme` | 返回强制指定变体的主题（运行时切换用） |
| `theme.FontStatus() string` | 返回当前生效字体描述，供演示页或排查使用 |
| `theme.TokenLight() Token` | 返回浅色令牌（包级缓存，零分配，按只读使用） |
| `theme.TokenDark() Token` | 返回深色令牌（包级缓存，零分配，按只读使用） |
| `theme.TokenFor(v fyne.ThemeVariant) Token` | 按 Fyne 明暗变体返回缓存的令牌 |

`ReimsTheme` 实现 `fyne.Theme`：`Color` 映射语义色、`Font` 返回内嵌/外部中文字体、`Icon` 沿用 Fyne 矢量图标、`Size` 返回 Reims 密度参数、`Token()` 返回当前生效调色板。

运行时切换示例：

```go
import (
	fyneTheme "fyne.io/fyne/v2/theme"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

a.Settings().SetTheme(uikit.Forced(fyneTheme.VariantDark))
a.Settings().SetTheme(uikit.Forced(fyneTheme.VariantLight))
```

### 令牌（Token）

`theme.Token` 按下表分组保存全部语义色；组件与自定义控件应始终通过 Token 取色，不要硬编码颜色字面量。

| 分类 | 字段 |
| --- | --- |
| 表面 | `Canvas`、`Surface0`、`Surface1`、`Card`、`Sidebar`、`Chrome`、`InputBg`、`MenuBg`、`Hover`、`Active`、`Track`、`Scrim`、`Knob`、`SegThumb` |
| 头像瓦片 | `TileSlateBg`、`TileSlateFg` |
| 边框 | `Border`、`BorderStrong` |
| 文本 | `Text`、`Text2`、`Text3`、`TextCode`、`AccentText` |
| 强调色（系统蓝） | `Accent`、`AccentHover`、`AccentSoft`、`AccentSoftText`、`FocusRing` |
| 语义色 | `Success`、`SuccessSoft`、`SuccessText`、`Warning`、`WarningSoft`、`WarningText`、`Error`、`ErrorSoft`、`ErrorBorder`、`ErrorText`、`ErrorSolid`、`NoticeSoft`、`NoticeBorder`、`Idle` |

> 取色注意：`AccentText`（白色）仅用于实心 `Accent` 背景；`AccentSoft` 浅蓝背景必须搭配 `AccentSoftText`，否则在浅色/深色主题下对比度不足。实心危险底（计数徽标、悬浮按钮角标）使用 `ErrorSolid`（对应 Reims `--danger-solid`，#d70015）搭配白字；`ErrorText` 用于浅底文字/描边。

### 主题常量

| 分组 | 常量 |
| --- | --- |
| 间距（4px 栅格） | `Spacing1=4`、`Spacing2=8`、`Spacing3=12`、`Spacing4=16`、`Spacing5=20`、`Spacing6=24`、`Spacing8=32` |
| 圆角 | `RadiusSM=6`、`RadiusMD=8`、`RadiusLG=12`、`RadiusXL=16` |
| 字号 | `FS11=11`、`FS12=12`、`FS13=13`、`FS14=14`、`FS15=15`、`FS16=16`、`FS18=18`、`FS20=20`、`FS24=24` |
| 密度与布局 | `ControlHeightSM=28`、`ControlHeightMD=32`、`ControlHeightLG=40`、`TableRowHeight=34`、`TableHeadHeight=32`、`SidebarWidth=224`、`TitlebarHeight=40`、`StatusbarHeight=28` |

## 工具函数与布局辅助

### 布局

| 函数 | 说明 |
| --- | --- |
| `Space(h float32) fyne.CanvasObject` | 高度为 `h` 的垂直间距占位 |
| `HSpace(w float32) fyne.CanvasObject` | 宽度为 `w` 的水平占位，可用于把后续元素推到右侧 |
| `Row(gap float32, items ...fyne.CanvasObject) *fyne.Container` | 按固定间距水平排列子元素（垂直居中） |
| `Col(gap float32, items ...fyne.CanvasObject) *fyne.Container` | 按固定间距垂直排列子元素（撑满宽度） |
| `Grid(cols int, gap float32, items ...fyne.CanvasObject) *fyne.Container` | 等宽 `cols` 列栅格布局 |
| `HeightForWidth(obj fyne.CanvasObject, width float32) float32` | 按给定宽度计算对象所需高度，供自动换行文本的自定义布局协作 |

### Flex 弹性布局

`NewFlex(cfg FlexConfig, items ...fyne.CanvasObject) *fyne.Container` — 创建弹性布局容器；实现 `HeightForWidth`，可嵌套在 `Col` / `Grid` 等受限宽度容器中。

**FlexConfig**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Direction` | `FlexDirection` | 主轴方向，`FlexRow`（默认，水平）或 `FlexColumn`（垂直） |
| `Wrap` | `bool` | 水平主轴时是否自动换行；垂直主轴忽略 |
| `Justify` | `FlexJustify` | 主轴排列：`FlexJustifyStart`（默认）/`Center`/`End`/`SpaceBetween`/`SpaceAround` |
| `Align` | `FlexAlign` | 交叉轴对齐：`FlexAlignStretch`（默认）/`Start`/`Center`/`End` |
| `Gap` | `float32` | 主轴与交叉轴间距简写，`<=0` 按 0 |
| `RowGap` | `float32` | 多行之间的垂直间距；`>0` 时覆盖 `Gap` |
| `ColumnGap` | `float32` | 主轴方向的水平间距；`>0` 时覆盖 `Gap` |

### 响应式 Grid 与 Layout

| 函数 / 类型 | 说明 |
| --- | --- |
| `BreakpointWidth(bp Breakpoint) float32` | 返回断点起始宽度：`BreakpointXS=0`、`SM=576`、`MD=768`、`LG=992`、`XL=1200` |
| `BreakpointForWidth(width float32) Breakpoint` | 返回给定宽度命中的最大断点 |
| `ResponsiveGrid(cfg ResponsiveGridConfig, items ...fyne.CanvasObject) *fyne.Container` | 按可用宽度切换列数的栅格；未配置的断点向下回退，全部缺失时为 1 列；`MinSize` 按 XS 列数计算，避免窄窗口撑破 |
| `ResponsiveLayout(cfg ResponsiveLayoutConfig, items ...fyne.CanvasObject) *fyne.Container` | 按可用宽度在 `Wide` / `Narrow` 两套 `fyne.Layout` 之间切换 |

**ResponsiveGridConfig**：`Columns map[Breakpoint]int`（各断点列数）、`Gap float32`。

**ResponsiveLayoutConfig**：`Breakpoint float32`（阈值 px，`<=0` 默认 768）、`Wide fyne.Layout`（宽度 `>= Breakpoint` 时使用，nil 回退单列 `layout.NewGridLayout(1)`）、`Narrow fyne.Layout`（宽度 `< Breakpoint` 时使用，nil 回退 `layout.NewVBoxLayout()`）。

### Splitter 分隔面板

`NewSplitter(cfg SplitterConfig) *Splitter` — 创建可拖动分隔面板（对应 Ant Design Splitter）；分隔条支持悬停/拖动高亮、水平/垂直拖动、最小尺寸夹取与 `OnRatioChanged` 回调。调用 `Refresh` 会同步刷新两侧面板与分隔条，宿主切换主题后子面板配色随当前令牌更新。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Direction() SplitDirection` | 返回分隔方向。 |
| `Ratio() float32` | 返回第一面板当前占比。 |
| `SetRatio(ratio float32)` | 设置第一面板占比（夹取到 0..1），按最小尺寸约束生效并触发 `OnRatioChanged`。 |
| `Dragging() bool` | 分隔条是否正在拖动。 |
| `SetPanels(first, second fyne.CanvasObject)` | 替换两侧（或上下）面板内容。 |

**SplitterConfig**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Direction` | `SplitDirection` | `SplitHorizontal`（默认，左右分栏）或 `SplitVertical`（上下分栏） |
| `First` / `Second` | `fyne.CanvasObject` | 左侧/上方与右侧/下方面板 |
| `Ratio` | `float32` | 第一面板占比 `(0,1)`，`<=0` 默认 0.5 |
| `MinFirst` / `MinSecond` | `float32` | 两侧最小尺寸（px），默认 0 |
| `BarSize` | `float32` | 分隔条厚度（px），`<=0` 默认 8 |
| `OnRatioChanged` | `func(ratio float32)` | 占比变化回调（拖拽中与 `SetRatio` 触发） |

### ConfigProvider 与 locale 国际化

ConfigProvider 包裹内容并激活 locale 文案上下文；已挂载的 `Empty`、`Table`（空态与编辑按钮）、`LogView`（空态与零命中）、`TaskPanel`、`Transfer` 空态、`Modal` / `Popconfirm` 默认按钮、`TimePicker` / `TreeSelect` 确定按钮会随 locale 切换即时更新默认文案；显式设置的 `EmptyText` / `Text` 不会被覆盖。

**常量**

| 常量 | 值 / 说明 |
| --- | --- |
| `LocaleZhCN` / `LocaleEnUS` | `"zh-CN"` / `"en-US"`；`SetLocale` 与配置也接受 `zh` / `zh-CN` / `en` / `en-US` 等简写，未知值回退 `zh-CN` |
| `LocaleKeyTableEmpty` | `"table.empty"` |
| `LocaleKeyEmptyDefault` | `"empty.default"` |
| `LocaleKeyLogViewEmpty` / `LocaleKeyLogViewNoMatch` / `LocaleKeyLogViewNoMatchDetail` | `"logview.empty"` / `"logview.noMatch"` / `"logview.noMatchDetail"` |
| `LocaleKeyTaskPanelEmpty` | `"taskpanel.empty"` |
| `LocaleKeyTransferEmpty` | `"transfer.empty"` |
| `LocaleKeyCommonOK` / `LocaleKeyCommonCancel` | `"common.ok"` / `"common.cancel"` |

**包级函数**

| 函数 | 说明 |
| --- | --- |
| `ActiveLocale() string` | 返回当前生效的 locale 标识。 |
| `LocaleText(key string) string` | 返回当前 locale 下某文案键的文案；未命中回退 `zh-CN` 内置文案，仍缺失返回 key。 |
| `SetLocale(locale string)` | 切换全局默认 locale 并通知已订阅组件（清除当前 provider 覆盖）。 |

**构造与方法**

- `NewConfigProvider(cfg ConfigProviderConfig, child fyne.CanvasObject) *ConfigProvider` — 创建并立即激活其 locale。
- 方法：`Locale() string`、`Text(key string) string`、`SetLocale(locale string)`（保留 `Overrides` 并激活）、`SetOverride(key, value string)`、`ClearOverride(key string)`、`SetChild(fyne.CanvasObject)`、`Child() fyne.CanvasObject`。

**ConfigProviderConfig**：`Locale string`（locale 标识）、`Overrides map[string]string`（按文案键覆盖当前 locale 内置文案）、`Child fyne.CanvasObject`（被包裹内容，可为 nil 仅设置上下文）。

### 排版

| 函数 | 说明 |
| --- | --- |
| `Title(s string, level int) fyne.CanvasObject` | 分级标题，`level` 取 1..5，对应字号 24/20/16/15/14，粗体 |
| `Text(s string, preset TextPreset) fyne.CanvasObject` | 带语义色的正文，在受限宽度下自动换行 |
| `Paragraph(s string) *widget.Label` | 自动换行的段落 |
| `Code(s string) fyne.CanvasObject` | 等宽代码文本块 |
| `Link(s, url string) *widget.Hyperlink` | 跳转链接（系统浏览器打开） |
| `Divider() fyne.CanvasObject` | 1px 分割线 |
| `DividerText(s string) fyne.CanvasObject` | 带文字分割线，如「—— 或者 ——」 |

### 图标

| 函数 | 说明 |
| --- | --- |
| `IconResource(name IconName, col color.Color) fyne.Resource` | 按图标名与颜色生成可渲染 SVG 资源（按名 + 色缓存） |
| `NewIcon(cfg IconConfig) *Icon` | 创建图标控件，详见通用组件 |

## 通用组件

### Button 按钮

Button 是自绘的按钮：支持类型、尺寸、危险、禁用、加载态。

**构造**

- `ActionLink(s string, onTap func()) *Button` — 创建点击式链接（不跳转，执行回调）。
- `NewButton(cfg ButtonConfig) *Button` — 创建按钮。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetLoading(v bool)` | 切换加载态（加载中不触发点击）。 |
| `SetOnTapped(cb func())` | 更换点击回调。 |
| `SetText(s string)` | 更新按钮文字。 |

**ButtonConfig**：ButtonConfig 是 Button 的配置；零值 = 主按钮。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` |  |
| `Type` | `ButtonType` |  |
| `Size` | `Size` |  |
| `Danger` | `bool` |  |
| `Disabled` | `bool` |  |
| `Loading` | `bool` |  |
| `Block` | `bool` | 撑满父容器宽度（示例页用） |
| `Icon` | `fyne.Resource` |  |
| `IconName` | `IconName` | 内置线性图标，颜色随按钮文字色自动变化 |
| `OnTapped` | `func()` |  |

### IconButton 图标按钮

IconButton 是自绘的图标按钮（悬停浅底、按下加深），用于标题栏、工具条与行操作。

**构造**

- `NewIconButton(cfg IconButtonConfig) *IconButton` — 创建图标按钮。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetIcon(name IconName)` | 更换图标。 |
| `SetOnTapped(cb func())` | 更换点击回调。 |

**IconButtonConfig**：IconButtonConfig 是只有线性图标的方形按钮配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Icon` | `IconName` |  |
| `Size` | `float32` | 图标尺寸，默认 16 |
| `Box` | `float32` | 点击区边长，默认 28 |
| `Color` | `color.Color` |  |
| `Danger` | `bool` | 悬停时图标变红、背景为错误浅底 |
| `Disabled` | `bool` |  |
| `OnTapped` | `func()` |  |

### Icon 图标

Icon 是按主题色动态着色的线性图标控件。

**构造**

- `NewIcon(cfg IconConfig) *Icon` — 创建图标控件。

**IconConfig**：IconConfig 是 Icon 配置；Color 为 nil 时跟随主题（Text2）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Name` | `IconName` |  |
| `Size` | `float32` | 默认 16 |
| `Color` | `color.Color` |  |

### Tag 标签

Tag 是展示型标签（对应 Ant Design Tag），可选可关闭。

**构造**

- `NewTag(cfg TagConfig) *Tag` — 创建标签。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetText(s string)` | 更新标签文字。 |

**TagConfig**：TagConfig 是标签配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` |  |
| `Preset` | `Preset` |  |
| `Closable` | `bool` |  |
| `OnClose` | `func()` |  |

### Badge 徽标

Badge 是独立展示的计数/状态徽标。

**构造**

- `NewBadge(cfg BadgeConfig) *Badge` — 创建徽标。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetText(s string)` | 更新文字。 |

**BadgeConfig**：BadgeConfig 是徽标配置。 - 默认（Soft=false）：实心计数/圆点徽标，Dot=true 时只显示圆点； - Soft=true：浅底胶囊徽标（Reims 的 .badge），可用 DotBefore 在文字左侧加状态圆点。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` |  |
| `Dot` | `bool` |  |
| `DotBefore` | `bool` |  |
| `Soft` | `bool` |  |
| `Preset` | `Preset` |  |

### Avatar 头像

Avatar 是首字头像（对应 Reims 的 .avatar / .tile-badge）。

**构造**

- `NewAvatar(cfg AvatarConfig) *Avatar` — 创建头像。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetText(s string)` | 更新文字（取首字显示）。 |

**AvatarConfig**：AvatarConfig 是头像/首字瓦片配置。 Square=false 为圆形首字头像（任务卡、表格）；Square=true 为圆角方形成员瓦片（成员列表）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` |  |
| `Size` | `float32` | 默认 20（圆形）/ 32（方形） |
| `Square` | `bool` |  |
| `Preset` | `Preset` | 仅方形瓦片生效，默认 Slate |

### Card 卡片

Card 是带圆角描边的容器卡片（对应 Ant Design Card）。

**构造**

- `NewCard(cfg CardConfig) *Card` — 创建卡片。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetContent(obj fyne.CanvasObject)` | 替换卡片主体内容。 |

**CardConfig**：CardConfig 是卡片配置：标题、右上角辅助文字、主体内容。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Extra` | `string` |  |
| `Content` | `fyne.CanvasObject` |  |
| `Padding` | `float32` |  |

## 数据录入

### Input 输入框

Input 是带圆角描边、状态色、清除按钮的输入框。

**构造**

- `NewInput(cfg InputConfig) *Input` — 创建输入框。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Entry() *widget.Entry` | 返回内部 Fyne Entry，便于需要精细控制时使用。 |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetOnChanged(cb func(string))` | 替换文本变化回调。 |
| `SetOnSubmitted(cb func(string))` | 替换回车提交回调。 |
| `SetPlaceholder(s string)` | 更新占位提示。 |
| `SetStatus(s Status)` | 设置校验/语义状态（如 StatusError 变红框）。 |
| `SetText(s string)` | 设置文本。 |
| `Text() string` | 返回当前文本。 |

**InputConfig**：InputConfig 是输入框配置。Multiline=true 时表现为多行文本域（TextArea）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Placeholder` | `string` |  |
| `Text` | `string` |  |
| `Password` | `bool` |  |
| `Multiline` | `bool` |  |
| `Disabled` | `bool` |  |
| `Status` | `Status` |  |
| `Size` | `Size` |  |
| `PrefixIcon` | `fyne.Resource` |  |
| `AllowClear` | `bool` |  |
| `OnChanged` | `func(string)` |  |
| `OnSubmitted` | `func(string)` |  |

### SearchBox 搜索框

SearchBox 是带前置放大镜的搜索输入框。

**构造**

- `NewSearchBox(cfg SearchBoxConfig) *SearchBox` — 创建搜索框。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Entry() *widget.Entry` | 返回内部输入框，便于设置焦点。 |
| `Focus()` | 把键盘焦点移到搜索输入框。 |
| `SetText(v string)` | 设置搜索文字（不触发 OnChanged）。 |
| `Text() string` | 返回当前搜索文字。 |

**SearchBoxConfig**：SearchBoxConfig 是搜索框配置（Reims 的 .search-box：圆角描边 + 前置放大镜）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Placeholder` | `string` |  |
| `Text` | `string` |  |
| `Width` | `float32` | 默认 240 |
| `Height` | `float32` | 默认 30 |
| `OnChanged` | `func(string)` |  |
| `OnSubmitted` | `func(string)` |  |

### InputNumber 数字输入框

InputNumber 是带上下步进按钮的数字输入框。

**构造**

- `NewInputNumber(cfg InputNumberConfig) *InputNumber` — 创建数字输入框。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetValue(v float64)` | 设置数值并按 Precision 格式化显示。 |
| `StepBy(dir int)` | 按步长增减（dir=1 加，dir=-1 减）。 |
| `Value() float64` | 返回当前数值。 |

**InputNumberConfig**：InputNumberConfig 是数字输入框配置。 Min/Max 同时为 0 时视为不限制范围。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Value` | `float64` |  |
| `Min` | `float64` |  |
| `Max` | `float64` |  |
| `Step` | `float64` |  |
| `Precision` | `int` |  |
| `Disabled` | `bool` |  |
| `Size` | `Size` |  |
| `Placeholder` | `string` |  |
| `OnChanged` | `func(float64)` |  |

### Segmented 分段控制器

Segmented 是带滑动滑块的分段控件：轨道取 surface-active，选中项为浮起的浅色滑块。

**构造**

- `NewSegmented(cfg SegmentedConfig) *Segmented` — 创建分段控件。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Selected() int` | 返回当前选中项索引。 |
| `SetOptions(opts []string)` | 替换选项列表。 |
| `SetSelected(i int)` | 设置选中项（不触发 OnChanged）。 |

**SegmentedConfig**：SegmentedConfig 是分段控件配置（对应 Reims 的 .seg / Ant Design Segmented）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Options` | `[]string` |  |
| `Selected` | `int` |  |
| `FullWidth` | `bool` |  |
| `OnChanged` | `func(index int)` |  |

### Select 选择器

Select 是下拉选择器（对应 Ant Design Select）。 单选且不可搜索时保留原生弹出菜单；多选或可搜索时使用自绘下拉面板。

**构造**

- `NewSelect(cfg SelectConfig) *Select` — 创建选择器。
- `NewSelectStrings(options []string, value string, onChanged func(string)) *Select` — 用字符串切片快速创建选择器。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Clear()` | 清空选择（不触发回调）。 |
| `Close()` | 关闭下拉面板。 |
| `Open()` | 展开下拉面板（等同于点击选择框）。 |
| `PopupOpen() bool` | 返回下拉面板是否打开。 若浮层已被点击外部等方式关闭，会顺手清理残留引用， 避免下一次点击被误判为“再次点击关闭”而毫无反应。 |
| `Selected() string` | 返回当前选中的值；多选时返回第一个选中值。 |
| `SelectedValues() []string` | 返回当前选中值的副本。 |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetOptions(opts []SelectOption)` | 替换选项列表。 |
| `SetValue(v string)` | 设置当前值（不触发 OnChanged）。单选同步选中值，多选时等价只选中一个值，空字符串清空。 |
| `SetValues(vs []string)` | 设置多选值（不触发 OnChanged）；单选时取第一个值。 |

**SelectConfig**：SelectConfig 是选择器配置。 Multiple / Searchable / AllowClear 为零值时保持原来的单选弹出菜单行为。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Options` | `[]SelectOption` |  |
| `Value` | `string` | 单选值；多选时作为第一个值的兼容写法 |
| `Values` | `[]string` | 多选初始值 |
| `Multiple` | `bool` |  |
| `Searchable` | `bool` |  |
| `AllowClear` | `bool` |  |
| `MaxTagCount` | `int` | 多选触发框最多展示的标签数，默认 3 |
| `Placeholder` | `string` |  |
| `Disabled` | `bool` |  |
| `Size` | `Size` |  |
| `OnChanged` | `func(string)` |  |
| `OnChangedMulti` | `func([]string)` | OnChangedMulti 仅在选择器为 Multiple 时触发；传参为当前选中值的副本。 |

**SelectOption**：SelectOption 是选择器选项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` |  |
| `Value` | `string` |  |
| `Disabled` | `bool` |  |

### AutoComplete 自动完成

AutoComplete 是带下拉候选列表的输入框。

**构造**

- `NewAutoComplete(cfg AutoCompleteConfig) *AutoComplete` — 创建自动完成输入框。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Close()` | 关闭候选列表。 |
| `Open()` | 打开候选列表。 |
| `PopupOpen() bool` | 返回候选弹层是否打开。 |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetOptions(opts []string)` | 替换候选列表。 |
| `SetText(s string)` | 设置输入文本（不触发 OnChanged / OnSelected）。 |
| `Text() string` | 返回当前输入文本。 |

**AutoCompleteConfig**：AutoCompleteConfig 是自动完成输入框配置（对应 Ant Design AutoComplete）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Options` | `[]string` |  |
| `Value` | `string` |  |
| `Placeholder` | `string` |  |
| `Disabled` | `bool` |  |
| `Size` | `Size` |  |
| `OnChanged` | `func(string)` |  |
| `OnSelected` | `func(string)` |  |

### Cascader 级联选择

Cascader 是级联选择器：点击逐列展开，叶子节点选中后关闭并回调。

**构造**

- `NewCascader(cfg CascaderConfig) *Cascader` — 创建级联选择器。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Clear()` | 清空选择（不触发 OnChanged）。 |
| `Close()` | 关闭弹层。 |
| `Open()` | 打开级联面板。 |
| `PopupOpen() bool` | 返回弹层是否打开。 |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetOptions(opts []CascaderOption)` | 替换选项树。 |
| `SetValue(values []string)` | 设置选中路径（不触发 OnChanged）。 |
| `Value() []string` | 返回当前选中路径值的副本。 |

**CascaderConfig**：CascaderConfig 是级联选择器配置（对应 Ant Design Cascader）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Options` | `[]CascaderOption` |  |
| `Value` | `[]string` | 选中路径的值，例如 ["zj", "hz"] |
| `Placeholder` | `string` |  |
| `Disabled` | `bool` |  |
| `Size` | `Size` |  |
| `ChangeOnSelect` | `bool` | 允许选中非叶子节点 |
| `OnChanged` | `func([]string)` |  |

**CascaderOption**：CascaderOption 是级联选择选项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` |  |
| `Value` | `string` |  |
| `Children` | `[]CascaderOption` |  |
| `Disabled` | `bool` |  |

### TreeSelect 树选择

TreeSelect 是树形选择器：点击触发框弹出 Tree，单选直接提交，多选复选后点“确定”关闭。

**构造**

- `NewTreeSelect(cfg TreeSelectConfig) *TreeSelect` — 创建树选择器。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Clear()` | 清空选择（不触发回调）。 |
| `Close()` | 关闭树弹层。 |
| `Open()` | 打开树弹层。 |
| `PopupOpen() bool` | 返回树弹层是否打开。 |
| `Selected() string` | 返回单选值。 |
| `SelectedValues() []string` | 返回多选值副本。 |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetValue(v string)` | 设置单选值（不触发回调）；多选时等价于只选一个值。 |
| `SetValues(values []string)` | 设置多选值（不触发回调）。 |
| `Value() string` | 返回单选值；多选时返回第一个选中值。 |

**TreeSelectConfig**：TreeSelectConfig 是树选择器配置（对应 Ant Design TreeSelect）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Nodes` | `[]TreeNode` |  |
| `Value` | `string` | 单选值 |
| `Values` | `[]string` | 多选初始值 |
| `Multiple` | `bool` |  |
| `Placeholder` | `string` |  |
| `Disabled` | `bool` |  |
| `Size` | `Size` |  |
| `ExpandedKeys` | `[]string` |  |
| `DefaultExpandAll` | `bool` |  |
| `OnChanged` | `func(string)` |  |
| `OnChangedMulti` | `func([]string)` |  |

**TreeNode**：TreeNode 是树节点。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` |  |
| `Title` | `string` |  |
| `Children` | `[]TreeNode` |  |
| `Disabled` | `bool` |  |
| `IsLeaf` | `bool` | 懒加载场景下显式标记叶子节点；未标记且无 Children 的节点显示展开箭头 |
| `Loaded` | `bool` | 懒加载数据是否已加载（由 Tree 维护） |

### DatePicker 日期选择

DatePicker 是日期选择器（对应 Ant Design DatePicker）：输入框样式触发 + 日历弹层。

**构造**

- `NewDatePicker(cfg DatePickerConfig) *DatePicker` — 创建日期选择器。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Clear()` | 清空日期（不触发 OnChanged）。 |
| `Close()` | 关闭日历弹层。 |
| `Date() time.Time` | 返回当前选中的日期（零值表示未选择）。 |
| `Open()` | 打开日历弹层。 |
| `PopupOpen() bool` | 返回日历弹层是否打开。 |
| `SetDate(t time.Time)` | 设置日期（不触发 OnChanged）。 |

**DatePickerConfig**：DatePickerConfig 是日期选择器配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Value` | `time.Time` | 零值表示未选择 |
| `Placeholder` | `string` | 默认「请选择日期 / 请选择月份 / 请选择年份」 |
| `Format` | `string` | 默认按模式：2006-01-02 / 2006-01 / 2006 |
| `Mode` | `string` | date（默认）/ month / year |
| `DisabledDate` | `func(time.Time) bool` |  |
| `Disabled` | `bool` |  |
| `Size` | `Size` |  |
| `OnChanged` | `func(time.Time)` |  |

### RangePicker 日期范围选择

RangePicker 是日期范围选择器：第一次点击选择开始日期，第二次点击选择结束日期并关闭。

**构造**

- `NewRangePicker(cfg RangePickerConfig) *RangePicker` — 创建日期范围选择器。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Clear()` | 清空范围（不触发 OnChanged）。 |
| `Close()` | 关闭弹层。 |
| `End() time.Time` | 返回结束日期。 |
| `Open()` | 打开范围日历弹层。 |
| `PopupOpen() bool` | 返回弹层是否打开。 |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetRange(start, end time.Time)` | 设置起止日期（不触发 OnChanged）。 |
| `Start() time.Time` | 返回开始日期。 |

**RangePickerConfig**：RangePickerConfig 是日期范围选择器配置（对应 Ant Design DatePicker.RangePicker）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Start` | `time.Time` |  |
| `End` | `time.Time` |  |
| `StartPlaceholder` | `string` | 默认「开始日期」 |
| `EndPlaceholder` | `string` | 默认「结束日期」 |
| `Placeholder` | `string` | 可选：整体占位文案，默认由起止占位拼成 |
| `Format` | `string` | 默认 2006-01-02 |
| `Disabled` | `bool` |  |
| `Size` | `Size` |  |
| `DisabledDate` | `func(time.Time) bool` |  |
| `OnChanged` | `func(start, end time.Time)` |  |

### TimePicker 时间选择

TimePicker 是时间选择器（对应 Ant Design TimePicker）：触发框 + 时/分双列弹层。

**构造**

- `NewTimePicker(cfg TimePickerConfig) *TimePicker` — 创建时间选择器。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Close()` | 关闭时间弹层。 |
| `Open()` | 打开时间弹层。 |
| `PopupOpen() bool` | 返回时间弹层是否打开。 |
| `SetTime(v time.Time)` | 设置时间（不触发 OnChanged）。 |
| `Time() time.Time` | 返回当前选中的时间（零值表示未选择）。 |

**TimePickerConfig**：TimePickerConfig 是时间选择器配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Value` | `time.Time` | 只使用时分；零值表示未选择 |
| `Placeholder` | `string` | 默认「请选择时间」 |
| `Format` | `string` | 默认 15:04 |
| `MinuteStep` | `int` | 分钟步长，默认 1 |
| `Disabled` | `bool` |  |
| `Size` | `Size` |  |
| `OnChanged` | `func(time.Time)` |  |

### Checkbox 多选框

CheckboxConfig 是多选框配置。

**构造**

- `NewCheckbox(cfg CheckboxConfig) *widget.Check` — 创建多选框（复用 Fyne Check，外观由 Reims 主题统一着色）。

**CheckboxConfig 字段**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` |  |
| `Checked` | `bool` |  |
| `Disabled` | `bool` |  |
| `OnChanged` | `func(bool)` |  |

### Radio 单选框

RadioConfig 是单选框组配置。

**构造**

- `NewRadio(cfg RadioConfig) *widget.RadioGroup` — 创建单选框组（复用 Fyne RadioGroup）。

**RadioConfig 字段**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Options` | `[]string` |  |
| `Selected` | `string` |  |
| `Horizontal` | `bool` |  |
| `Disabled` | `bool` |  |
| `OnChanged` | `func(string)` |  |

### Switch 开关

Switch 是自绘的开关（对应 Ant Design Switch）。

**构造**

- `NewSwitch(cfg SwitchConfig) *Switch` — 创建开关。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Checked() bool` | 返回是否开启。 |
| `SetChecked(v bool)` | 设置开关状态（不触发回调）。 |
| `SetDisabled(v bool)` | 切换禁用态。 |

**SwitchConfig**：SwitchConfig 是开关配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Checked` | `bool` |  |
| `Disabled` | `bool` |  |
| `OnChanged` | `func(bool)` |  |

### Slider 滑块

Slider 是 Reims 风格的滑块：4px 圆角轨道 + 系统蓝已选段 + 圆形滑块。

**构造**

- `NewSlider(cfg SliderConfig) *Slider` — 创建滑块。

**Slider 字段**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Min` | `float64` |  |
| `Max` | `float64` |  |
| `Step` | `float64` |  |
| `Value` | `float64` |  |
| `OnChanged` | `func(float64)` |  |

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetValue(v float64)` | 设置当前值（自动夹取到 [Min, Max] 并按 Step 取整）。 |

**SliderConfig**：SliderConfig 是滑块配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Min` | `float64` |  |
| `Max` | `float64` |  |
| `Value` | `float64` |  |
| `Step` | `float64` |  |
| `OnChanged` | `func(float64)` |  |

### Form 表单

Form 是表单容器，负责统一布局和校验提示。

**构造**

- `NewForm(items ...FormItem) *Form` — 创建表单。

**方法**

| 方法 | 说明 |
| --- | --- |
| `AddItem(it FormItem) int` | 追加一个表单项，返回其索引。 |
| `Count() int` | 返回表单项数量。 |
| `Error(index int) string` | 返回第 index 项当前的错误信息。 |
| `Item(index int) FormItem` | 返回指定索引的表单项（索引越界时返回零值）。 |
| `RemoveItem(index int) bool` | 移除指定索引的表单项，返回是否成功。 |
| `ResetErrors()` | 清空所有错误信息。 |
| `SetError(index int, msg string)` | 手动设置某项错误文字（传空串清除）。 |
| `SetLabelWidth(w float32)` | 设置横向表单的标签列宽（默认 96px）。 |
| `SetLayout(layout FormLayout)` | 设置表单排布方式（FormVertical / FormHorizontal / FormInline）。 |
| `Validate() bool` | 执行所有表单项的校验函数；返回 true 表示全部通过。 错误信息会显示在对应控件下方。 |

**FormItem**：FormItem 是表单项：标签（可带必填星号）、控件、辅助说明与校验函数。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` |  |
| `Required` | `bool` |  |
| `Control` | `fyne.CanvasObject` |  |
| `Help` | `string` |  |
| `Validate` | `func() error` |  |

**FormLayout**：FormLayout 是表单排布方式（对应 Ant Design Form 的 layout）。

取值：`FormVertical`（标签在上、控件在下（默认））、`FormHorizontal`（标签在左、控件在右）、`FormInline`（标签与控件同一行并自动换行）

### FormList 动态表单

FormList 是可增删行的动态表单列表。

**构造**

- `NewFormList(cfg FormListConfig) *FormList` — 创建动态表单列表。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Add() bool` | 按 NewItem 工厂新建一行；达到 MaxItems 或未提供 NewItem 时返回 false。 |
| `AddItem(ctrl fyne.CanvasObject) bool` | 追加一个已有控件行。 |
| `Controls() []fyne.CanvasObject` | 返回当前行控件的副本。 |
| `Count() int` | 返回当前行数。 |
| `Remove(index int) bool` | 删除指定行；若低于 MinItems 或索引越界返回 false。 |

**FormListConfig**：FormListConfig 是动态表单列表配置（对应 Ant Design Form.List）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]fyne.CanvasObject` | 初始行控件 |
| `AddText` | `string` | 添加按钮文案，默认「添加一项」 |
| `MinItems` | `int` | 最少保留行数 |
| `MaxItems` | `int` | 最大行数，0 表示不限制 |
| `NewItem` | `func(index int) fyne.CanvasObject` |  |
| `OnAdd` | `func(index int)` |  |
| `OnRemove` | `func(index int, control fyne.CanvasObject)` |  |
| `OnChanged` | `func(count int)` |  |

### Mentions 提及

Mentions 是支持 @ 触发候选列表的输入框（对应 Ant Design Mentions）。

**构造**

- `NewMentions(cfg MentionsConfig) *Mentions` — 创建提及输入框。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Close()` | 关闭候选弹层。 |
| `Open()` | 手动打开候选列表（不依赖 @ 输入）。 |
| `PopupOpen() bool` | 返回候选弹层是否打开。 |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetOptions(opts []MentionOption)` | 替换候选项。 |
| `SetText(s string)` | 设置文本（不触发 OnChanged / OnMentioned）。 |
| `SetValue(s string)` | 设置文本（Ant 风格别名）。 |
| `Text() string` | 返回当前文本。 |
| `Value() string` | 返回当前文本（Ant 风格别名）。 |

**MentionsConfig**：MentionsConfig 是提及输入框配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Options` | `[]MentionOption` |  |
| `Value` | `string` |  |
| `Placeholder` | `string` |  |
| `Disabled` | `bool` |  |
| `Size` | `Size` |  |
| `OnChanged` | `func(string)` |  |
| `OnMentioned` | `func(MentionOption)` |  |

**MentionOption**：MentionOption 是提及候选项（对应 Ant Design Mentions 的 options）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` |  |
| `Value` | `string` |  |

### Rate 评分

Rate 是评分组件：支持半星、只读/禁用、再次点击清除与悬停预览。

**构造**

- `NewRate(cfg RateConfig) *Rate` — 创建评分组件。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Clear()` | 清零（不触发 OnChanged）。 |
| `SetDisabled(v bool)` | 切换禁用态（禁用时不可点击，悬停高亮也不再变化）。 |
| `SetValue(v float64)` | 设置分值（自动夹取并按是否允许半星取整；不触发 OnChanged）。 |
| `Value() float64` | 返回当前分值。 |

**RateConfig**：RateConfig 是评分组件配置（对应 Ant Design Rate）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Count` | `int` | 星星数量，默认 5 |
| `Value` | `float64` | 当前分值 |
| `AllowHalf` | `bool` | 允许半星 |
| `AllowClear` | `bool` | 再次点击当前分值可清零 |
| `Disabled` | `bool` |  |
| `Size` | `float32` | 单颗星边长，默认 22 |
| `Gap` | `float32` | 星星间距，默认 6 |
| `OnChanged` | `func(float64)` |  |

### Transfer 穿梭框

Transfer 是双栏穿梭框：勾选条目后在左右列表之间移动，支持搜索与全选。

**构造**

- `NewTransfer(cfg TransferConfig) *Transfer` — 创建穿梭框。

**方法**

| 方法 | 说明 |
| --- | --- |
| `CheckKeys(keys ...string)` | 清空已有勾选，并按条目当前所在栏勾选指定 key（用于代码控制/演示）。 |
| `MoveLeft() bool` | 将目标栏勾选项移回源栏；返回是否发生变化。 |
| `MoveRight() bool` | 将源栏勾选项移入目标栏；返回是否发生变化。 |
| `SetDataSource(items []TransferItem)` | 替换数据源；仍存在的 key 保留在目标栏，旧目标 key 中被移除的自动丢弃。 |
| `SetTargetKeys(keys []string)` | 设置目标栏 key 集合（忽略不存在的 key；不触发 OnChanged）。 |
| `TargetKeys() []string` | 返回目标栏中的 key 列表（按数据源顺序）。 |

**TransferConfig**：TransferConfig 是穿梭框配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `DataSource` | `[]TransferItem` |  |
| `TargetKeys` | `[]string` |  |
| `Titles` | `[2]string` | 左右标题；零值分别为「源列表」「目标列表」 |
| `Searchable` | `bool` |  |
| `Width` | `float32` | 单栏宽度，默认 280 |
| `Height` | `float32` | 整体高度，默认 300 |
| `OnChanged` | `func(targetKeys []string)` |  |

**TransferItem**：TransferItem 是穿梭框条目（对应 Ant Design Transfer 的 dataSource 项）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` |  |
| `Label` | `string` |  |
| `Description` | `string` |  |
| `Disabled` | `bool` |  |

### ColorPicker 颜色选择

ColorPicker 是颜色选择器（对应 Ant Design ColorPicker）：触发框显示色块与十六进制值， 弹层提供色板网格与十六进制输入。未显式传入 Presets 时由主题令牌派生 16 色。

**构造**

- `NewColorPicker(cfg ColorPickerConfig) *ColorPicker` — 创建颜色选择器。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Close()` | 关闭颜色弹层。 |
| `Open()` | 在触发框下方打开颜色面板。 |
| `PopupOpen() bool` | 返回颜色弹层是否打开。 |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetOnChanged(cb func(color.Color))` | 替换颜色变化回调。 |
| `SetValue(v color.Color)` | 设置当前颜色（不触发 OnChanged）；nil 表示清空。 |
| `Value() color.Color` | 返回当前颜色。 |

**ColorPickerConfig**：ColorPickerConfig 是颜色选择器配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Value` | `color.Color` | nil 表示未选择 |
| `Presets` | `[]color.Color` |  |
| `Placeholder` | `string` | 默认“选择颜色” |
| `Disabled` | `bool` |  |
| `AllowClear` | `bool` |  |
| `OnChanged` | `func(color.Color)` | 清空时回调 nil |

### Calendar 日历

Calendar 是月历组件：周一开头，6 行日期网格，支持选中、今天标记、禁用日期与月份切换。

**构造**

- `NewCalendar(cfg CalendarConfig) *Calendar` — 创建日历。

**方法**

| 方法 | 说明 |
| --- | --- |
| `GoToday()` | 回到当前月份；若今天未被禁用且未选中，则选中今天并回调。 |
| `Month() time.Time` | 返回当前展示月份（当月 1 日）。 |
| `NextMonth()` | 切到下一月。 |
| `PrevMonth()` | 切到上一月。 |
| `SetDisabledDate(fn func(time.Time) bool)` | 替换不可选日期判定函数。 |
| `SetMonth(t time.Time)` | 切换展示月份。 |
| `SetOnChanged(cb func(time.Time))` | 替换日期变化回调。 |
| `SetValue(t time.Time)` | 设置选中日期（不触发 OnChanged）；零值清空。 |
| `Value() time.Time` | 返回当前选中日期；可能为零值。 |

**CalendarConfig**：CalendarConfig 是日历配置（对应 Ant Design Calendar）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Value` | `time.Time` | 选中日期；零值表示未选中 |
| `Month` | `time.Time` | 当前展示月份；零值取 Value 或当前时间 |
| `DisabledDate` | `func(time.Time) bool` | 不可选日期 |
| `OnChanged` | `func(time.Time)` | 选中日期变化 |

### Tree 树形控件

Tree 是树形控件（对应 Ant Design Tree）：展开/折叠、选中、复选级联与半选、搜索过滤、懒加载。

**构造**

- `NewTree(cfg TreeConfig) *Tree` — 创建树形控件。

**方法**

| 方法 | 说明 |
| --- | --- |
| `CheckedKeys() []string` | 返回已勾选的节点 Key（按树的展示顺序）。 |
| `ClearSearch()` | 清除搜索过滤。 |
| `CollapseAll()` | 折叠全部节点。 |
| `ExpandAll()` | 展开全部节点。 |
| `SearchKeyword() string` | 返回当前搜索关键字。 |
| `Selected() string` | 返回当前选中的节点 Key。 |
| `SetCheckedKeys(keys ...string)` | 设置勾选节点（不触发 OnCheck）；非严格模式下会同步父节点全选状态。 |
| `SetNodes(nodes []TreeNode)` | 替换树数据（保留展开/勾选状态，不触发回调）。 |
| `SetSearch(keyword string)` | 按标题关键字过滤树；空字符串等价于清除搜索。匹配节点的祖先会自动展示。 |
| `SetSelected(key string)` | 设置选中节点（不触发 OnSelect）。 |
| `VisibleRowCount() int` | 返回当前搜索与展开状态下可见的树行数量（含祖先占位行）。 |

**TreeConfig**：TreeConfig 是树形控件配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Nodes` | `[]TreeNode` |  |
| `SelectedKey` | `string` |  |
| `ExpandedKeys` | `[]string` |  |
| `DefaultExpandAll` | `bool` |  |
| `Checkable` | `bool` |  |
| `CheckStrictly` | `bool` | 父子节点勾选不关联 |
| `CheckedKeys` | `[]string` |  |
| `LoadData` | `func(key string) []TreeNode` | 懒加载回调：展开未加载节点时调用 |
| `OnSelect` | `func(key string)` |  |
| `OnCheck` | `func(keys []string)` |  |

**TreeNode**：TreeNode 是树节点。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` |  |
| `Title` | `string` |  |
| `Children` | `[]TreeNode` |  |
| `Disabled` | `bool` |  |
| `IsLeaf` | `bool` | 懒加载场景下显式标记叶子节点；未标记且无 Children 的节点显示展开箭头 |
| `Loaded` | `bool` | 懒加载数据是否已加载（由 Tree 维护） |

### Upload 上传

Upload 是点击选择 / 拖拽上传区域与文件列表（对应 Ant Design Upload）。

**构造**

- `NewUpload(cfg UploadConfig) *Upload` — 创建上传组件。

**方法**

| 方法 | 说明 |
| --- | --- |
| `AddFile(name string, size int64) bool` | 添加文件；超过 MaxCount 或扩展名不符合 Accept 时返回 false，超过 MaxSizeMB 则标记为失败项。 配置了 UploadFunc 时文件进入待上传队列，否则保持同步完成行为。 |
| `AddPath(path string) bool` | 按本地文件路径添加文件：自动读取文件名与大小，并在 UploadFile.Path 中保留绝对路径。 |
| `AttachDrop(w fyne.Window)` | 把窗口级文件拖放事件接入 Upload。 注意：Fyne 只有窗口级 SetOnDropped，调用后会覆盖该窗口已有的拖放回调。 |
| `Cancel(index int) bool` | 取消指定文件的上传；待上传和上传中的文件可取消，取消后可通过 Retry 重新入队。 |
| `Clear()` | 清空文件列表并触发 OnChanged。 |
| `Files() []UploadFile` | 返回当前文件列表副本。 |
| `HandleDrop(uris []fyne.URI) int` | 处理拖放进来的文件 URI 列表，返回成功加入队列的文件数量。 |
| `Remove(index int)` | 移除指定文件并触发 OnChanged。 |
| `Retry(index int) bool` | 重试失败或已取消的文件；未配置 UploadFunc 时直接标记完成。 |
| `SetFiles(files []UploadFile)` | 替换文件列表并刷新。 |
| `SetProgress(index int, percent int)` | 更新某个文件的上传进度（按索引；异步队列内部按 token 更新）。 |

**UploadConfig**：UploadConfig 是上传组件配置（对应 Ant Design Upload）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Files` | `[]UploadFile` |  |
| `Accept` | `string` | 扩展名，逗号分隔，如 ".pdf,.docx,.png"；空为不限 |
| `Multiple` | `bool` |  |
| `MaxCount` | `int` | >0 时限制文件数量 |
| `MaxSizeMB` | `int` | >0 时单文件大小上限（MB） |
| `Hint` | `string` | 拖拽区副标题 |
| `Concurrency` | `int` | UploadFunc 非空时的并发上传数，默认 3 |
| `UploadFunc` | `func(file UploadFile, report func(percent int)) error` | UploadFunc 非空时启用异步上传队列：AddFile 后文件进入 Pending 并由队列并发调用。 report 可在任意 goroutine 调用以汇报进度（0-100）；返回 error 时标记失败，可 Retry。 |
| `OnChanged` | `func(files []UploadFile)` |  |
| `OnUploaded` | `func(file UploadFile)` | 单个文件上传成功回调 |
| `OnFailed` | `func(file UploadFile)` | 单个文件上传失败回调 |

**UploadFile**：UploadFile 是一个上传文件项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Name` | `string` |  |
| `Path` | `string` | 本地文件绝对路径；通过系统文件选择器、拖放或 AddPath 添加时填充 |
| `Size` | `int64` | 字节数 |
| `Status` | `UploadStatus` |  |
| `Percent` | `int` | 0-100，仅上传中有效 |
| `Error` | `string` | 失败原因 |

**UploadStatus**：UploadStatus 是上传文件的状态。

取值：`UploadPending`、`UploadUploading`、`UploadDone`、`UploadError`、`UploadCanceled`

## 数据显示

### Table 表格

Table 是数据表格（对应 Ant Design Table）：固定表头、虚拟滚动行、排序、行选择、空状态、列宽拖拽、列筛选、汇总行、树形数据、可展开行、左右固定列、列宽持久化与可编辑单元格。

**构造**

- `NewTable(cfg TableConfig) *Table` — 创建表格。

**方法**

| 方法 | 说明 |
| --- | --- |
| `ActiveFilters() map[string][]string` | 返回当前启用的筛选（列 → 排序后的值列表）。 |
| `CancelEdit()` | 关闭编辑弹层并丢弃草稿。 |
| `ClearFilter(colKey string)` | 清除单列筛选。 |
| `ClearFilters()` | 清除全部列筛选。 |
| `ClearSelection()` | 清空选择。 |
| `CloseColumnFilter()` | 关闭列筛选面板。 |
| `Collapse(key string)` | 收起指定节点。 |
| `CollapseAll()` | 收起所有节点。 |
| `CollapseRow(key string)` | 收起指定行的展开详情。 |
| `ColumnWidths() map[string]float32` | 返回当前显式列宽（列 Key → 像素）副本。 |
| `CommitEdit() bool` | 确认编辑弹层中的值；被 OnCellEdited 拒绝时返回 false 并保持弹层打开。 |
| `EditPopupOpen() bool` | 返回单元格编辑弹层是否打开。 |
| `Expand(key string)` | 展开指定节点。 |
| `ExpandAll()` | 展开所有含子节点的节点。 |
| `ExpandRow(key string)` | 展开指定行的详情内容，触发 `OnRowExpand`。 |
| `ExpandedKeys() []string` | 返回当前展开的节点键（按字典序）。 |
| `ExpandedRowKeys() []string` | 返回当前展开详情行的行键（按字典序）。 |
| `FilterOptions(colKey string) []string` | 返回某列所有不重复的可选值（按展示文本排序）。 |
| `IsRowExpanded(key string) bool` | 指定行是否展开详情。 |
| `OpenCellEditor(rowKey, colKey string) bool` | 打开单元格编辑弹层；列未开启 Editable 或行不存在时返回 false。弹层优先锚定到该单元格，行不在可视区时回退到整表锚点。 |
| `OpenColumnFilter(colKey string) bool` | 打开指定列的筛选面板；列未开启 Filterable 或表格未渲染时返回 false。 |
| `ResetColumnWidths()` | 清除拖拽/持久化的列宽，恢复 `Column.Width` 初始配置并清空 Store 记录。 |
| `Rows() []TableRow` | 返回当前数据（原始顺序）。 |
| `SelectedKeys() []string` | 返回当前选中的行键：可见行按展示顺序在前，被筛选/折叠隐藏的选中键按字典序追加在后。 |
| `SetColumnWidth(colKey string, width float32) bool` | 设置指定列宽（夹取到 `MinWidth`）；列不存在或宽度 `<=0` 返回 false。 |
| `SetColumnWidths(widths map[string]float32)` | 批量设置列宽（列 Key → 像素），同步持久化与回调。 |
| `SetExpandedKeys(keys []string)` | 设置展开的节点键（不触发 OnExpand）。 |
| `SetExpandedRowKeys(keys []string)` | 设置展开详情行的行键（不触发 `OnRowExpand`）。 |
| `SetFilter(colKey string, values []string)` | 设置某列筛选值（空切片等价于清除该列筛选）。 |
| `SetRows(rows []TableRow)` | 替换数据（保持当前排序、筛选、展开与选中键）。 |
| `ToggleColumnExpanded(key string)` | 供外部切换树形表格节点的展开状态（等价于点击展开箭头）。 |
| `ToggleExpanded(key string)` | 切换树节点的展开状态。 |
| `ToggleRowExpanded(key string)` | 切换指定行的展开详情。 |

**TableConfig**：TableConfig 是表格配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Columns` | `[]Column` |  |
| `Rows` | `[]TableRow` |  |
| `RowKey` | `string` | 行唯一键字段名，默认 "id" |
| `Selection` | `SelectionMode` |  |
| `EmptyText` | `string` |  |
| `TreeChildrenKey` | `string` | 非空时按该字段（[]TableRow）渲染为树形表格 |
| `ExpandedKeys` | `[]string` |  |
| `DefaultExpandAll` | `bool` |  |
| `Summary` | `func(rows []TableRow) TableRow` | 非空时在底部显示汇总行（rows 为当前过滤/排序后的行） |
| `ExpandedRowRender` | `func(row TableRow, index int) fyne.CanvasObject` | 非空时启用可展开行，返回行下方详情内容 |
| `RowExpandable` | `func(row TableRow) bool` | 可选：控制某行是否允许展开 |
| `ExpandedRowKeys` | `[]string` | 初始展开的行键 |
| `OnRowExpand` | `func(key string, expanded bool)` | 行展开/收起回调 |
| `OnRowTapped` | `func(index int, row TableRow)` |  |
| `OnSelectionChanged` | `func(keys []string)` |  |
| `OnExpand` | `func(key string, expanded bool)` |  |
| `OnCellEdited` | `func(rowKey, colKey, value string) bool` | 返回 false 拒绝修改 |
| `TableKey` | `string` | 列宽持久化键（配合 `WidthStore`） |
| `ColumnWidths` | `map[string]float32` | 初始列宽（列 Key → 像素），优先级低于 `WidthStore` 中已存记录 |
| `WidthStore` | `ColumnWidthStore` | 可选：列宽持久化存储；`NewTable` 按 `Width` → `ColumnWidths` → `WidthStore` 顺序应用（Store 优先） |
| `OnColumnWidthsChanged` | `func(widths map[string]float32)` | 列宽变化回调（拖拽 / `SetColumnWidth(s)` / `ResetColumnWidths`） |

**Column**：Column 是列定义。Weight 为相对宽度权重（<=0 按 1 处理）；Width > 0 时作为初始固定列宽。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` |  |
| `Title` | `string` |  |
| `Weight` | `float32` |  |
| `Width` | `float32` | 初始列宽（像素）；>0 时优先于 Weight |
| `MinWidth` | `float32` | 拖拽调整列宽时的最小宽度，默认 56 |
| `Resizable` | `bool` | 是否允许拖动列右边缘调整宽度 |
| `Align` | `fyne.TextAlign` |  |
| `Sortable` | `bool` |  |
| `Filterable` | `bool` | 是否允许在表头打开列筛选面板 |
| `Editable` | `bool` | 是否允许双击编辑（纯文本单元格） |
| `Fixed` | `ColumnFixed` | 固定列位置：`ColumnFixedNone`（默认）/`Left` 恒贴左/`Right` 恒贴右；固定列不参与弹性缩放，未配置 `Width` 时默认 140px |
| `Render` | `func(TableRow) Cell` | 可选：自定义单元格文本/标签 |
| `Sorter` | `func(a, b TableRow) int` | 可选：自定义排序比较器（对应 Ant Design 列 sorter） |

**Cell**：Cell 是单元格的展示数据：纯文本，或带预设色的标签。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` |  |
| `Tag` | `bool` |  |
| `Preset` | `Preset` |  |

**TableRow**：TableRow 是一行数据（列 Key → 值）。

类型定义：`type TableRow map[string]any`

**SelectionMode**：SelectionMode 是表格行选择模式。

取值：`SelectionNone`、`SelectionSingle`、`SelectionMulti`

**ColumnFixed**：`ColumnFixedNone`（默认）、`ColumnFixedLeft`、`ColumnFixedRight`；展示顺序按「左固定列 → 普通列 → 右固定列」排列，固定列宽度不参与弹性缩放、不被窄宽度压缩。

**列宽持久化类型**

| 类型 / 函数 | 说明 |
| --- | --- |
| `ColumnWidths` | `map[string]float32` 别名，列 Key → 像素。 |
| `ColumnWidthStore` 接口 | `LoadWidths(tableKey string) map[string]float32`、`SaveWidths(tableKey string, widths map[string]float32)`。 |
| `NewMemoryColumnWidthStore() *MemoryColumnWidthStore` | 进程内线程安全实现；`LoadWidths` / `SaveWidths` / `Clear(tableKey)`。 |
| `NewFileColumnWidthStore(path string) (*FileColumnWidthStore, error)` | JSON 文件持久化实现（临时文件 + 重命名原子写入）；`LoadWidths` / `SaveWidths` / `Clear(tableKey)` / `LastError() error`（最近一次写入错误，nil 表示成功）。 |

### Watermark 水印

Watermark 在内容上方平铺低透明度、可旋转的文字水印。

**构造**

- `NewWatermark(cfg WatermarkConfig) *Watermark` — 创建水印容器。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetContent(content fyne.CanvasObject)` | 替换被水印覆盖的内容。 |
| `SetOpacity(v float32)` | 更新水印透明度（0..1）。 |
| `SetText(s string)` | 更新水印文字并重绘。 |
| `Text() string` | 返回当前水印文字。 |

**WatermarkConfig**：WatermarkConfig 是水印组件配置（对应 Ant Design Watermark）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` |  |
| `Content` | `fyne.CanvasObject` |  |
| `FontSize` | `float32` | 默认 14 |
| `Color` | `color.Color` | 默认取主题 Text3 |
| `Opacity` | `float32` | 默认 0.16 |
| `Rotate` | `float64` | 旋转角度（度），零值使用默认 -22 |
| `GapX` | `float32` | 水印单元额外横向间距，默认 96 |
| `GapY` | `float32` | 水印单元额外纵向间距，默认 64 |

### QRCode 二维码

QRCode 是本地生成的二维码组件：支持容错级别、主题前景/背景色与动态更新。

**构造**

- `NewQRCode(cfg QRCodeConfig) *QRCode` — 创建二维码组件。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetLevel(level string)` | 更新容错级别（L/M/Q/H）。 |
| `SetSize(size float32)` | 更新二维码边长。 |
| `SetText(s string)` | 更新二维码内容并重新生成；内容过长无法编码时记录错误并清空图案。 |
| `Text() string` | 返回当前二维码内容。 |

**QRCodeConfig**：QRCodeConfig 是二维码组件配置（对应 Ant Design QRCode）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` |  |
| `Size` | `float32` | 边长，默认 148 |
| `Level` | `string` | 容错级别 L / M / Q / H，默认 M |
| `Foreground` | `color.Color` | 可选；默认取主题正文色 |
| `Background` | `color.Color` | 可选；默认取主题画布色 |

### Image 图片

Image 是带占位、悬停预览蒙层与全屏预览的图片组件。

**构造**

- `NewImage(cfg ImageConfig) *Image` — 创建图片组件。

**方法**

| 方法 | 说明 |
| --- | --- |
| `ClosePreview()` | 关闭全屏预览。 |
| `OpenPreview()` | 打开全屏预览；无可用图片时忽略。 |
| `PreviewOpen() bool` | 返回全屏预览是否打开。 |
| `SetAlt(s string)` | 设置占位文字与预览说明。 |
| `SetFile(path string)` | 替换本地图片文件路径（空字符串清空）。 |
| `SetFit(fit ImageFit)` | 设置缩放模式。 |
| `SetImage(src stdimage.Image)` | 直接设置已解码图像（空值清空）。 |
| `SetOnTapped(cb func())` | 设置自定义点击回调。 |
| `SetResource(r fyne.Resource)` | 替换内存图片资源。 |
| `SetSize(w, h float32)` | 设置图片固定尺寸。 |

**ImageConfig**：ImageConfig 是图片组件配置（对应 Ant Design Image）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Resource` | `fyne.Resource` |  |
| `File` | `string` |  |
| `Image` | `stdimage.Image` | 直接传入已解码图像（可选） |
| `Width` | `float32` | 默认 240 |
| `Height` | `float32` | 默认 160 |
| `Fit` | `ImageFit` |  |
| `Alt` | `string` | 无图占位文字 / 预览底部说明，默认“图片” |
| `CornerRadius` | `float32` | 默认 8 |
| `DisablePreview` | `bool` | 禁用点击全屏预览 |
| `OnTapped` | `func()` | 自定义点击回调；设置后优先于默认预览 |

**ImageFit**：ImageFit 控制图片在固定尺寸容器内的缩放方式。

取值：`ImageFitContain`（ImageFitContain 保持比例完整显示（默认）。）、`ImageFitCover`（ImageFitCover 保持比例铺满并裁切超出部分。）、`ImageFitStretch`（ImageFitStretch 拉伸填满（不保持比例）。）

### Carousel 走马灯

Carousel 是走马灯：全尺寸切换子视图，带左右箭头与底部指示点。调用 `Refresh` 会同步刷新幻灯片、箭头与指示点，宿主切换主题后子项配色随当前令牌更新。

**构造**

- `NewCarousel(cfg CarouselConfig) *Carousel` — 创建走马灯。Items 中的每项会被拉伸到 Carousel 尺寸（默认 480×240）。

**方法**

| 方法 | 说明 |
| --- | --- |
| `CurrentIndex() int` | 返回当前下标。 |
| `Len() int` | 返回子项数量。 |
| `Next()` | 切换到下一项（循环）。 |
| `Prev()` | 切换到上一项（循环）。 |
| `SetAutoplay(on bool)` | 开启或关闭自动轮播。 |
| `SetIndex(i int)` | 切换到指定下标（越界回绕），变化时触发 OnChanged。 |
| `SetItems(items []fyne.CanvasObject)` | 替换全部子项并回到第一项。 |
| `StopAutoplay()` | 停止自动轮播（可再次 SetAutoplay(true) 恢复）。 |

**CarouselConfig**：CarouselConfig 是走马灯配置（对应 Ant Design Carousel）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]fyne.CanvasObject` |  |
| `Width` | `float32` | 默认 480 |
| `Height` | `float32` | 默认 240 |
| `Autoplay` | `bool` |  |
| `Interval` | `time.Duration` | 默认 3s |
| `HideArrows` | `bool` |  |
| `HideIndicators` | `bool` |  |
| `OnChanged` | `func(index int)` |  |

### Progress 进度条

Progress 是细条圆角进度条（对应 Ant Design Progress，line 形态）。

**构造**

- `NewProgress(cfg ProgressConfig) *Progress` — 创建进度条。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetValue(v float64)` | 更新进度（0..100）。 |
| `Value() float64` | 返回当前进度。 |

**ProgressConfig**：ProgressConfig 是进度条配置。Value 范围 0..100。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Value` | `float64` |  |
| `ShowText` | `bool` |  |
| `Status` | `Status` |  |
| `Height` | `float32` |  |

### CircleProgress 环形进度

CircleProgress 是环形进度（对应 Ant Design Progress type="circle"）。

**构造**

- `NewCircleProgress(cfg CircleProgressConfig) *CircleProgress` — 创建环形进度。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetValue(v float64)` | 更新进度（0..100）。 |
| `Value() float64` | 返回当前进度。 |

**CircleProgressConfig**：CircleProgressConfig 是环形进度配置。Value 范围 0..100。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Value` | `float64` |  |
| `Size` | `float32` | 外径，默认 96 |
| `StrokeWidth` | `float32` | 环宽，默认 8 |
| `Status` | `Status` | 默认 StatusInfo（系统蓝） |
| `Text` | `string` | 中心文字覆盖（可选）；为空时显示百分比 |
| `HideText` | `bool` | 隐藏中心文字 |

### Skeleton 骨架屏

Skeleton 是骨架屏占位（对应 Ant Design Skeleton）。

**构造**

- `NewSkeleton(cfg SkeletonConfig) *Skeleton` — 创建骨架屏。

**SkeletonConfig**：SkeletonConfig 是骨架屏配置。 - Height > 0：渲染 Width × Height 的单块占位（图片/封面/输入框）。 - Height == 0：渲染文章骨架（可选头像 + 标题 + Lines 行段落），Lines 默认 3。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Width` | `float32` | 默认 320 |
| `Height` | `float32` |  |
| `Lines` | `int` |  |
| `ShowTitle` | `bool` |  |
| `Avatar` | `bool` |  |
| `Radius` | `float32` | 单块占位圆角，默认 RadiusLG |

### Descriptions 描述列表

Descriptions 是键值对描述列表（对应 Ant Design Descriptions）。

**构造**

- `NewDescriptions(cfg DescriptionsConfig) *Descriptions` — 创建描述列表。

**DescriptionsConfig**：DescriptionsConfig 是描述列表配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Column` | `int` | 每行列数，默认 3 |
| `Items` | `[]DescriptionItem` |  |

**DescriptionItem**：DescriptionItem 是描述列表的一项；Span 为占用的列数（默认 1）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` |  |
| `Value` | `string` |  |
| `Span` | `int` |  |

### Statistic 统计数值

Statistic 是统计数值（对应 Ant Design Statistic）。

**构造**

- `NewStatistic(cfg StatisticConfig) *Statistic` — 创建统计数值。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetValue(v string)` | 更新主数值。 |
| `Value() string` | 返回主数值。 |

**StatisticConfig**：StatisticConfig 是统计数值配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Value` | `string` |  |
| `Prefix` | `string` | 数值前缀（如 ¥） |
| `Suffix` | `string` | 数值后缀（如 个 / %） |
| `Footnote` | `string` | 底部说明 |
| `Status` | `Status` | 仅影响 Footnote 颜色；默认 Text3 |

### List 列表

List 是通用列表，支持头像、描述、元信息、右侧附加内容与行点击。

**构造**

- `NewList(cfg ListConfig) *List` — 创建列表。

**ListConfig**：ListConfig 是列表配置（对应 Ant Design List）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]ListItem` |  |
| `Bordered` | `bool` | 是否显示外框与分隔线 |
| `OnItemTapped` | `func(index int, item ListItem)` |  |

**ListItem**：ListItem 是列表的一项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Description` | `string` |  |
| `Meta` | `string` |  |
| `Avatar` | `string` | 头像文字（通常取姓名首字）；为空时取 Title 首字 |
| `Extra` | `fyne.CanvasObject` |  |
| `Disabled` | `bool` |  |
| `OnTapped` | `func()` |  |

### Timeline 时间轴

Timeline 是纵向时间轴。

**构造**

- `NewTimeline(cfg TimelineConfig) *Timeline` — 创建时间轴。

**TimelineConfig**：TimelineConfig 是时间轴配置（对应 Ant Design Timeline）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]TimelineItem` |  |

**TimelineItem**：TimelineItem 是时间轴的一项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Description` | `string` |  |
| `Time` | `string` |  |
| `Status` | `Status` | 默认 StatusInfo（蓝色） |

### Result 结果页

Result 是结果反馈页，居中展示状态图标、标题、说明与操作区。

**构造**

- `NewResult(cfg ResultConfig) *Result` — 创建结果页。

**ResultConfig**：ResultConfig 是结果页配置（对应 Ant Design Result）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Status` | `Status` | 默认 StatusInfo |
| `Title` | `string` |  |
| `SubTitle` | `string` |  |
| `Extra` | `fyne.CanvasObject` | 操作区（通常是一排按钮） |
| `Children` | `fyne.CanvasObject` | 底部附加内容（如说明卡片） |

### LogView 实时日志视图

LogView 面向脚本控制台类场景：固定行高虚拟滚动（仅渲染可见行）、环形缓冲上限、级别过滤、关键字搜索、自动跟随 / 上翻暂停 / 回到最新、丢弃提示条与空态。行内三列：时间（96px 固定宽，`Text3`）、级别（48px，Debug=`Text3` / Info=`Text2` / Warn=`Warning` / Error=`Error`）、消息（`Text`，超宽按 rune 安全截断并追加 `…`，不折行）；容器底色 `Surface0`、边框 `Border`，全部取当前主题令牌。

**构造**

- `NewLogView(cfg LogViewConfig) *LogView` — 创建日志视图；`MaxLines <= 0` 时取 `DefaultLogMaxLines`（100,000），`EmptyText` 为空时取「暂无日志」。

**LogViewConfig**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `MaxLines` | `int` | 环形缓冲上限，默认 `DefaultLogMaxLines`（100,000）；达到上限后丢弃最旧日志并累计 `Dropped()` |
| `Follow` | `bool` | 是否跟随最新日志，默认开启（见 `Paused`） |
| `Paused` | `bool` | 初始暂停跟随（从历史日志开始浏览时使用） |
| `LevelFilter` | `[]LogLevel` | 初始级别过滤；空表示显示全部级别 |
| `EmptyText` | `string` | 无日志时的空态主文案，默认「暂无日志」 |
| `OnLineTapped` | `func(LogLine, int)` | 点击某行回调；第二参数为该行在当前可见列表中的下标 |

**类型**

| 类型 | 取值 / 字段 | 说明 |
| --- | --- | --- |
| `LogLevel` | `LogDebug`、`LogInfo`、`LogWarn`、`LogError` | 日志级别，`String()` 返回 `DEBUG`/`INFO`/`WARN`/`ERROR` |
| `LogSource` | `LogStdout`、`LogStderr` | 日志来源，`String()` 返回 `stdout`/`stderr` |
| `LogLine` | `Time time.Time`、`Level LogLevel`、`Source LogSource`、`Text string` | 一条日志；`Text` 入缓冲时按 1024 rune 截断（尾部 `…`） |

**常量**

- `LogRowHeight`（`24`）：单行固定高度（4px 栅格）。
- `DefaultLogMaxLines`（`100000`）：默认缓冲上限（内部包常量，配置默认值即为它）。

**方法**

- `Append(line LogLine)` — 追加一条日志并刷新（跟随中自动滚底）。
- `AppendLines(lines []LogLine)` — 批量追加，只触发一次刷新与滚动；空切片为无操作。
- `SetLines(lines []LogLine)` — 重置为给定日志（丢弃计数清零）。
- `Clear()` — 清空日志与丢弃计数。
- `SetLevelFilter(levels ...LogLevel)` — 设置级别过滤；不传参数显示全部级别。
- `SetSearch(keyword string)` — 设置关键字搜索（大小写不敏感子串）；空串清除搜索。
- `SetFollow(follow bool)` — `true` 立即恢复跟随并滚到底部；`false` 暂停跟随并显示「回到最新」悬浮按钮。
- `Lines() []LogLine` — 返回缓冲中全部日志副本。
- `FilteredLines() []LogLine` — 返回过滤/搜索后的日志副本。
- `Dropped() int` — 返回因超出上限被丢弃的最旧日志条数。
- `Export(w io.Writer) (int, error)` — 将当前过滤结果按纯文本写入 `w`（每行 `2006-01-02 15:04:05.000 [LEVEL] text`），返回写入行数。

**跟随行为**

- 跟随中用户上翻离开底部 → 自动暂停并在右下角显示「回到最新」按钮；暂停期间追加不会强制滚底。
- 点击「回到最新」、手动滚回底部或调用 `SetFollow(true)` → 恢复跟随并滚底。
- 缓冲发生丢弃时顶部显示提示条「已达缓冲区上限，已丢弃最早的 N 条日志（保留最近 M 条）」；`Clear()` 后隐藏。
- 过滤/搜索后零命中显示「无匹配日志」空态；无任何日志显示 `EmptyText` 空态。

**示例**

```go
logView := fyneui.NewLogView(fyneui.LogViewConfig{MaxLines: 50000, EmptyText: "暂无日志"})
logView.AppendLines([]fyneui.LogLine{
	{Time: time.Now(), Level: fyneui.LogInfo, Source: fyneui.LogStdout, Text: "build started"},
	{Time: time.Now(), Level: fyneui.LogWarn, Source: fyneui.LogStderr, Text: "retry in 1s"},
})
logView.SetLevelFilter(fyneui.LogWarn, fyneui.LogError)
logView.SetSearch("retry")
```

完整接入见 `examples/console`。

### TaskRunner 后台任务运行器

TaskRunner 是普通 Go 类型（非 widget），在后台启动外部命令、收集 stdout / stderr 到每个任务独立的环形缓冲，并通过状态机管理并发、取消与重试。状态流转：`TaskPending → TaskRunning → TaskSucceeded / TaskFailed / TaskCanceled`；所有 `OnStateChange` / `OnLine` / `OnExit` 回调统一经 `fyne.Do` 投递到 UI 线程（无 Fyne App 的测试环境直接调用）。stdout 行记为 `LogInfo` + `LogStdout`，stderr 行记为 `LogWarn` + `LogStderr`；单行读取缓冲上限 1 MB，日志按 33ms 合帧写入任务缓冲后再触发 `OnLine`。

**构造**

- `NewTaskRunner(cfg TaskRunnerConfig) *TaskRunner` — 创建任务运行器；`MaxConcurrent <= 0` 时取 4，`MaxLines <= 0` 时取 100,000。

**TaskRunnerConfig**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `MaxConcurrent` | `int` | 最大并发任务数，默认 4；超出上限的任务保持等待中，空出槽位后按提交顺序启动 |
| `MaxLines` | `int` | 每个任务的日志缓冲上限，默认 100,000（`DefaultLogMaxLines`） |
| `OnStateChange` | `func(task *Task)` | 任务状态变化回调（经 `fyne.Do` 投递） |
| `OnLine` | `func(task *Task, line LogLine)` | 每个输出行回调（经 `fyne.Do` 投递；高频输出建议在调用方合批后再写 `LogView`） |
| `OnExit` | `func(task *Task)` | 任务结束回调（状态变更后触发，经 `fyne.Do` 投递） |

**TaskConfig**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Name` | `string` | 展示名；为空时取命令的文件名 |
| `Command` | `string` | 可执行文件名或路径 |
| `Args` | `[]string` | 命令行参数 |
| `Dir` | `string` | 工作目录；为空时继承当前进程目录 |
| `Env` | `[]string` | 追加到当前环境之后的环境变量，格式 `"KEY=VALUE"` |

**TaskStatus**

| 取值 | `String()` | 说明 |
| --- | --- | --- |
| `TaskPending` | 等待中 | 已提交、等待并发槽位 |
| `TaskRunning` | 运行中 | 子进程已启动 |
| `TaskSucceeded` | 成功 | 退出码为 0 |
| `TaskFailed` | 失败 | 非 0 退出码或启动失败（`ExitCode() == -1` 且 `ErrorMessage()` 给出原因） |
| `TaskCanceled` | 已取消 | 被 `Stop()` / `StopAll()` 取消；`ForceKilled()` 标记是否超过宽限被强杀 |

**TaskRunner 方法**

- `MaxConcurrent() int` — 返回最大并发数。
- `Tasks() []*Task` — 返回已提交任务列表副本（按提交顺序）。
- `Run(cfg TaskConfig) *Task` — 提交一个任务并返回任务句柄；超过并发上限时先进入等待状态。
- `StopAll()` — 取消所有未结束任务（等待中直接取消，运行中走宽限 + 强杀）。

**Task 方法**

| 方法 | 说明 |
| --- | --- |
| `ID() int` | 任务编号（从 1 递增） |
| `Config() TaskConfig` | 任务配置副本 |
| `Status() TaskStatus` | 当前状态；`TaskStatus.IsTerminal()` 判断是否终态 |
| `StartedAt() time.Time` / `EndedAt() time.Time` / `Duration() time.Duration` | 起止时间与耗时（运行中为已运行时长，等待中为 0） |
| `ExitCode() int` | 退出码；启动失败或未结束时为 -1 |
| `ErrorMessage() string` | 失败原因（启动失败或非零退出错误文本） |
| `LineCount() int` / `Dropped() int` / `Lines() []LogLine` | 累计接收行数、因上限丢弃的最旧行数、日志缓冲副本 |
| `ForceKilled() bool` | 是否因取消宽限（300ms）超时被强制结束进程树 |
| `Done() <-chan struct{}` | 任务进入终态并完成回调投递前关闭的结束信号 |
| `Stop()` | 请求取消：等待中立即变为已取消；运行中立即标记已取消，300ms 后仍未退出则强杀进程树（Windows `taskkill /T /F`，其他平台进程组 `SIGKILL`） |
| `Retry() *Task` | 使用相同配置重新提交一个新任务并返回其句柄 |

**示例**

```go
runner := fyneui.NewTaskRunner(fyneui.TaskRunnerConfig{
	MaxConcurrent: 4,
	OnStateChange: func(task *fyneui.Task) { /* 刷新任务面板/结果区 */ },
	OnLine:        func(task *fyneui.Task, line fyneui.LogLine) { /* 合批写入 LogView */ },
	OnExit:        func(task *fyneui.Task) { /* 刷新结果区 */ },
})
task := runner.Run(fyneui.TaskConfig{
	Name: "构建", Command: "go", Args: []string{"test", "./..."}, Dir: ".",
})
// 需要停止：task.Stop()；需要重试：next := task.Retry()
// 等待结束：<-task.Done()
```

### TaskPanel 任务面板

TaskPanel 展示后台任务列表（每行 56px）：状态徽标、名称/命令、开始时间、耗时（运行中每秒刷新）、停止/重试操作与选中高亮（`AccentSoft`）；无任务时显示空态。窄面板（宽度 < 420px）自动隐藏开始时间与耗时列并按像素截断名称/命令，避免挤压按钮。

**构造**

- `NewTaskPanel(cfg TaskPanelConfig) *TaskPanel` — 创建任务面板；`EmptyText` 为空时取「暂无任务」。

**TaskPanelConfig**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `EmptyText` | `string` | 无任务时的空态主文案，默认「暂无任务」 |
| `OnSelect` | `func(task *Task)` | 选中任务（或清除选中传 nil）回调 |
| `OnStop` | `func(task *Task)` | 点击停止按钮回调；为空时默认调用 `task.Stop()` |
| `OnRetry` | `func(task *Task)` | 点击重试按钮回调；为空时默认调用 `task.Retry()` |

**方法**

- `SetTasks(tasks []*Task)` — 替换任务列表并重建行（保留仍存在的选中项）。
- `RefreshTask(task *Task)` — 刷新单个任务行的状态、耗时与操作按钮。
- `Tasks() []*Task` — 返回当前任务列表副本。
- `Selected() *Task` — 返回当前选中任务（未选中为 nil）。
- `Select(task *Task)` — 以编程方式选中任务并触发 `OnSelect`；传 nil 清除选中。

**示例**

```go
logView := fyneui.NewLogView(fyneui.LogViewConfig{MaxLines: 100000})
runner := fyneui.NewTaskRunner(fyneui.TaskRunnerConfig{})
var panel *fyneui.TaskPanel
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
task := runner.Run(fyneui.TaskConfig{Name: "构建", Command: "go", Args: []string{"build", "./..."}})
panel.SetTasks(runner.Tasks())
panel.Select(task)
```

完整接入（脚本预设、停止全部、合批日志、结果区与关闭窗口清理）见 `examples/console`。
### Empty 空状态

Empty 是空状态占位（对应 Ant Design Empty）。

**构造**

- `NewEmpty(cfg EmptyConfig) *Empty` — 创建空状态。

**EmptyConfig**：EmptyConfig 是空状态配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` | 主文案，默认「暂无数据」 |
| `Detail` | `string` | 辅助说明，可空 |

## 反馈与浮层

### OverlayHost 浮层宿主

OverlayHost 是页内浮层的宿主：页面根内容放在它里面， Modal / Confirm / Message 都以覆盖层形式绘制在页面之上，而不是弹出系统窗口。 host := fyneui.NewOverlayHost(page) host.ShowModal(...) host.Message(...)

**构造**

- `NewOverlayHost(base fyne.CanvasObject) *OverlayHost` — 用页面根内容创建浮层宿主。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Base() fyne.CanvasObject` | 返回被包裹的页面根内容。 |
| `CloseDrawers()` | 关闭全部抽屉并触发各自的 OnClose。 |
| `CloseModals()` | 关闭全部对话框，并按普通取消处理（触发 OnCancel）。 |
| `CloseNotifications()` | 关闭全部通知。 |
| `ClosePopovers()` | 关闭全部气泡并触发各自 OnClose。 |
| `Confirm(cfg ConfirmConfig) *Modal` | 打开确认框。 |
| `DrawerCount() int` | 返回当前打开的抽屉数量。 |
| `Message(cfg MessageConfig) *Message` | 在页面右下角弹出一条轻提示（Reims 的 toast 位置）。 |
| `ModalCount() int` | 返回当前打开着的对话框数量（不含轻提示）。 |
| `Notification(cfg NotificationConfig) *Notification` | 在页面右上角弹出一条通知（标题 + 描述 + 可选操作）。 |
| `NotificationCount() int` | 返回当前显示中的通知数量。 |
| `PopoverCount() int` | 返回当前打开的气泡数量。 |
| `ShowDrawer(cfg DrawerConfig) *Drawer` | 打开抽屉。 |
| `ShowModal(cfg ModalConfig) *Modal` | 打开对话框。 |
| `ShowPopconfirm(anchor fyne.CanvasObject, cfg PopconfirmConfig) *Popover` | 在锚点旁打开气泡确认框。 |
| `ShowPopover(cfg PopoverConfig) *Popover` | 在锚点旁打开气泡卡片（点击外部关闭）。 |

### Modal 对话框

Modal 是一次打开的对话框句柄。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Close()` | 关闭对话框并触发 OnCancel（如果配置了且不是通过确定关闭）。 |

**ModalConfig**：ModalConfig 是对话框配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Description` | `string` | 标题下方的说明文字（可选） |
| `Content` | `fyne.CanvasObject` |  |
| `Width` | `float32` | 默认 440；480 为中等对话框 |
| `OKText` | `string` | 默认「确定」 |
| `CancelText` | `string` | 默认「取消」 |
| `HideCancel` | `bool` |  |
| `Danger` | `bool` |  |
| `DisableClose` | `bool` | 禁止点遮罩/X/取消关闭（如必须确认） |
| `DisableOK` | `bool` | 禁用确定按钮（如没有可清空的数据） |
| `Validate` | `func() bool` | 返回 false 时保持对话框打开 |
| `OnOK` | `func()` |  |
| `OnCancel` | `func()` |  |

### Drawer 抽屉

Drawer 是一次打开的抽屉句柄。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Close()` | 关闭抽屉并触发 OnClose。 |

**DrawerConfig**：DrawerConfig 是抽屉配置（对应 Ant Design Drawer）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Content` | `fyne.CanvasObject` |  |
| `Footer` | `fyne.CanvasObject` | 可选底部操作区 |
| `Width` | `float32` | 默认 420 |
| `Placement` | `string` | right（默认）/ left |
| `HideClose` | `bool` |  |
| `OnClose` | `func()` |  |

### Popover 气泡卡片

Popover 是一次打开的气泡卡片句柄。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Close()` | 关闭气泡并触发 OnClose。 |
| `PopupOpen() bool` | 返回气泡是否仍显示。 |

**PopoverConfig**：PopoverConfig 是气泡卡片配置（对应 Ant Design Popover）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Anchor` | `fyne.CanvasObject` | 锚点控件（必填），气泡相对它定位 |
| `Content` | `fyne.CanvasObject` |  |
| `Placement` | `string` | bottom（默认）/ top / left / right |
| `Width` | `float32` | 可选最小宽度 |
| `OnClose` | `func()` |  |

**PopconfirmConfig**：PopconfirmConfig 是气泡确认框配置（对应 Ant Design Popconfirm）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Description` | `string` |  |
| `OKText` | `string` |  |
| `CancelText` | `string` |  |
| `Danger` | `bool` |  |
| `Placement` | `string` |  |
| `OnConfirm` | `func()` |  |
| `OnCancel` | `func()` |  |

**ConfirmConfig**：ConfirmConfig 是确认框配置（Modal 的快捷形式）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Message` | `string` |  |
| `OKText` | `string` |  |
| `CancelText` | `string` |  |
| `Danger` | `bool` |  |
| `OnOK` | `func()` |  |
| `OnCancel` | `func()` |  |

### Message 轻提示

Message 是一条轻提示的句柄。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Close()` | 立即移除这条提示。 |

**MessageConfig**：MessageConfig 是全局轻提示配置（Ant Design message）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` |  |
| `Type` | `Status` | 默认 StatusInfo；也可用 StatusSuccess / Warning / Error |
| `Duration` | `time.Duration` | 0 表示默认 3s；负数表示不自动消失 |

### Notification 通知提醒

Notification 是一条通知的句柄。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Close()` | 立即关闭这条通知。 |

**NotificationConfig**：NotificationConfig 是通知提醒框配置（对应 Ant Design notification）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Description` | `string` |  |
| `Type` | `Status` | 默认 StatusInfo |
| `Duration` | `time.Duration` | 0 表示默认 4.5s；负数表示不自动关闭 |
| `ActionText` | `string` |  |
| `OnAction` | `func()` |  |

### Alert 警告提示

Alert 是页内提示条（对应 Reims 的 .notice / Ant Design Alert）。

**构造**

- `NewAlert(cfg AlertConfig) *Alert` — 创建提示条。

**AlertConfig**：AlertConfig 是警告提示配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Type` | `Status` |  |
| `Title` | `string` |  |
| `Description` | `string` |  |
| `Closable` | `bool` |  |
| `OnClose` | `func()` |  |

### Tooltip 文字提示

Tooltip 包裹任意触发元素，悬停时在其周围显示一条文字提示（对应 Ant Design Tooltip）。 适合包裹文字、徽标、图标等触发元素；交互控件建议把提示直接写在控件文案里或搭配 IconButton。

**构造**

- `NewTooltip(content fyne.CanvasObject, cfg TooltipConfig) *Tooltip` — 用触发元素与提示配置创建 Tooltip。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Hide()` | 隐藏提示气泡。 |
| `PopupOpen() bool` | 返回提示气泡当前是否显示。 |
| `Show()` | 显示提示气泡（通常由悬停触发，也可程序调用）。 |

**TooltipConfig**：TooltipConfig 是文字提示配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Text` | `string` |  |
| `Placement` | `string` | top（默认）/ bottom / left / right |

### Spin 加载中

Spin 是加载指示器（对应 Ant Design Spin），内部复用 Fyne Activity， 颜色由 Reims 主题的 Primary（系统蓝）着色。

**构造**

- `NewSpin() *Spin` — 创建加载指示器；返回后默认已开始旋转。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Start()` | 重新开始旋转。 |
| `Stop()` | 停止旋转。 |

## 导航

### Tabs 页签

Tabs 是页签容器（对应 Ant Design Tabs）。

**构造**

- `NewTabs(cfg TabsConfig) *Tabs` — 创建页签容器。

**方法**

| 方法 | 说明 |
| --- | --- |
| `ActiveKey() string` | 返回当前页签 key。 |
| `SetActive(key string)` | 切换页签。 |

**TabsConfig**：TabsConfig 是页签配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]TabItem` |  |
| `Active` | `string` | 默认第一个 |
| `Type` | `TabType` |  |
| `OnChange` | `func(key string)` |  |

**TabItem**：TabItem 是一个页签。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` |  |
| `Label` | `string` |  |
| `Content` | `fyne.CanvasObject` |  |
| `Disabled` | `bool` |  |

**TabType**：TabType 是页签外观。

取值：`TabLine`（下划线页签（默认））、`TabPill`（胶囊/分段页签）

### Menu 导航菜单

Menu 是垂直导航菜单（对应 Ant Design Menu 侧边栏形态）。

**构造**

- `NewMenu(cfg MenuConfig) *Menu` — 创建导航菜单。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Select(key string)` | 以代码方式选中某项（仅更新选中态，不触发 OnSelect；用户点击菜单项才会触发）。 |
| `SelectedKey() string` | 返回当前选中项。 |

**MenuConfig**：MenuConfig 是导航菜单配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]MenuItem` |  |
| `Selected` | `string` |  |
| `Width` | `float32` | 默认 224 |
| `OnSelect` | `func(key string)` |  |

**MenuItem**：MenuItem 是导航菜单项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` |  |
| `Label` | `string` |  |
| `Icon` | `fyne.Resource` | 可选：位图/矢量图标 |
| `IconGlyph` | `string` | 可选：用字符作为图标（Icon 为空时生效） |
| `Disabled` | `bool` |  |
| `Children` | `[]MenuItem` | 非空时作为可展开子菜单 |

### Dropdown 下拉菜单

Dropdown 是点按展开的下拉操作菜单（对应 Ant Design Dropdown）。

**构造**

- `NewDropdown(cfg DropdownConfig) *Dropdown` — 创建下拉菜单触发器。

**DropdownConfig**：DropdownConfig 是下拉菜单配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` |  |
| `Items` | `[]DropdownItem` |  |
| `OnSelect` | `func(key string)` |  |

**DropdownItem**：DropdownItem 是下拉菜单项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` |  |
| `Label` | `string` |  |
| `Disabled` | `bool` |  |
| `Divider` | `bool` | 为 true 时渲染为分隔线（忽略其他字段） |

### Breadcrumb 面包屑

Breadcrumb 是路径导航（对应 Ant Design Breadcrumb）。

**构造**

- `NewBreadcrumb(cfg BreadcrumbConfig) *Breadcrumb` — 创建面包屑导航。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetItems(items []BreadcrumbItem)` | 替换路径项。 |

**BreadcrumbConfig**：BreadcrumbConfig 是面包屑配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]BreadcrumbItem` |  |
| `Separator` | `string` | 自定义分隔文字；为空时使用 chevron-right 线性图标 |

**BreadcrumbItem**：BreadcrumbItem 是面包屑的一节；OnTapped 为空表示当前页（不可点击）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Label` | `string` |  |
| `OnTapped` | `func()` |  |

### Steps 步骤条

Steps 是水平步骤条（对应 Ant Design Steps）。

**构造**

- `NewSteps(cfg StepsConfig) *Steps` — 创建步骤条。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Current() int` | 返回当前步骤索引。 |
| `SetCurrent(i int)` | 设置当前步骤（不触发 OnChange）。 |

**StepsConfig**：StepsConfig 是步骤条配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]StepItem` |  |
| `Current` | `int` | 当前步骤索引（从 0 开始） |
| `Status` | `Status` | 当前步骤语义状态；默认 StatusInfo（系统蓝） |
| `OnChange` | `func(index int)` | 非空时步骤可点击切换 |

**StepItem**：StepItem 是步骤条的一项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Description` | `string` |  |

### Pagination 分页

Pagination 是分页器（对应 Ant Design Pagination）。

**构造**

- `NewPagination(cfg PaginationConfig) *Pagination` — 创建分页器。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Change(page int)` | 跳到指定页；合法且不同于当前页时触发 OnChange。 |
| `Current() int` | 返回当前页。 |
| `PageCount() int` | 返回总页数（至少 1）。 |
| `PageSize() int` | 返回每页条数。 |
| `SetCurrent(page int)` | 设置当前页（不触发 OnChange）。 |
| `SetTotal(total, pageSize int)` | 更新总条数与每页条数（不触发 OnChange），必要时夹取当前页。 |
| `Total() int` | 返回总条数。 |

**PaginationConfig**：PaginationConfig 是分页器配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Total` | `int` | 总条数 |
| `PageSize` | `int` | 每页条数，默认 10 |
| `Current` | `int` | 当前页（从 1 开始），默认 1 |
| `OnChange` | `func(page int)` |  |

### Collapse 折叠面板

Collapse 是折叠面板（对应 Ant Design Collapse）。

**构造**

- `NewCollapse(cfg CollapseConfig) *Collapse` — 创建折叠面板。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Active() []string` | 返回当前展开项的 Key（按配置顺序）。 |
| `SetActive(keys ...string)` | 设置展开项（不触发 OnChanged）。 |
| `Toggle(key string)` | 切换指定项的展开状态，并触发 OnChanged。 |

**CollapseConfig**：CollapseConfig 是折叠面板配置。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]CollapseItem` |  |
| `Active` | `[]string` | 初始展开项的 Key |
| `Accordion` | `bool` | 手风琴模式：同时只展开一项 |
| `OnChanged` | `func(active []string)` |  |

**CollapseItem**：CollapseItem 是折叠面板的一项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` |  |
| `Title` | `string` |  |
| `Content` | `fyne.CanvasObject` |  |

### Anchor 锚点

Anchor 是纵向锚点导航：左侧细轨 + 当前项系统蓝指示条，点击切换并回调。

**构造**

- `NewAnchor(cfg AnchorConfig) *Anchor` — 创建锚点导航；Active 为空时默认第一项。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Active() string` | 返回当前激活项 key。 |
| `SetActive(key string)` | 设置当前激活项；未找到 key 时忽略。 |
| `SetItems(items []AnchorItem)` | 替换锚点项；当前激活项不存在时回退到第一项。 |
| `SetOnSelect(cb func(key string))` | 替换点击回调。 |

**AnchorConfig**：AnchorConfig 是锚点导航配置（对应 Ant Design Anchor）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Items` | `[]AnchorItem` |  |
| `Active` | `string` |  |
| `Width` | `float32` | 默认 180 |
| `OnSelect` | `func(key string)` |  |
| `OnChange` | `func(key string)` |  |

**AnchorItem**：AnchorItem 是锚点列表的一项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Key` | `string` |  |
| `Title` | `string` |  |

### Tour 漫游引导

Tour 是分步引导气泡：按目标控件定位，提供进度、上一步/下一步/完成与关闭。

**构造**

- `NewTour(cfg TourConfig) *Tour` — 创建引导。

**方法**

| 方法 | 说明 |
| --- | --- |
| `Close()` | 关闭引导；若由用户主动关闭则触发 OnClose。 |
| `Current() int` | 返回当前步骤下标。 |
| `Len() int` | 返回步骤数。 |
| `Next()` | 下一步；最后一步时完成并关闭，触发 OnFinish。 |
| `Open()` | 打开引导并从第一步开始。 |
| `PopupOpen() bool` | 返回引导气泡是否打开。 |
| `Prev()` | 上一步；已在第一步时忽略。 |
| `SetSteps(steps []TourStep)` | 替换步骤列表；若正在显示则回到第一步重新展示。 |

**TourConfig**：TourConfig 是漫游引导配置（对应 Ant Design Tour）。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Steps` | `[]TourStep` |  |
| `Width` | `float32` | 气泡宽度，默认 320 |
| `OnChange` | `func(index int)` |  |
| `OnFinish` | `func()` |  |
| `OnClose` | `func()` |  |

**TourStep**：TourStep 是引导步骤：目标控件、标题与说明。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Title` | `string` |  |
| `Description` | `string` |  |
| `Target` | `fyne.CanvasObject` | 气泡锚定的目标；为空时居中展示 |

### FloatButton 悬浮按钮

FloatButton 是悬浮操作按钮（对应 Ant Design FloatButton）：系统蓝主按钮或中性默认按钮。

**构造**

- `NewFloatButton(cfg FloatButtonConfig) *FloatButton` — 创建悬浮按钮。

**方法**

| 方法 | 说明 |
| --- | --- |
| `SetBadge(s string)` | 设置角标文字；空字符串隐藏角标。 |
| `SetDisabled(v bool)` | 切换禁用态。 |
| `SetIcon(name IconName)` | 更换图标。 |
| `SetOnTapped(cb func())` | 替换点击回调。 |
| `SetText(s string)` | 更新文字。 |

**FloatButtonConfig**：FloatButtonConfig 是悬浮按钮配置。Text 为空时为圆形按钮，否则为胶囊按钮。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `Icon` | `IconName` | 默认 IconPlus |
| `Text` | `string` |  |
| `Type` | `FloatButtonType` |  |
| `Size` | `float32` | 高度/圆形直径，默认 44 |
| `Badge` | `string` | 右上角角标文字；配合 Dot 使用圆点 |
| `Dot` | `bool` | 仅显示红点 |
| `Disabled` | `bool` |  |
| `OnTapped` | `func()` |  |

**FloatButtonType**：FloatButtonType 对应 Ant Design FloatButton 的视觉类型。

取值：`FloatPrimary`、`FloatDefault`

## 枚举与公共类型

### ButtonType

ButtonType 对应 Ant Design 的按钮类型。

| 常量 | 说明 |
| --- | --- |
| `ButtonPrimary` |  |
| `ButtonDefault` |  |
| `ButtonDashed` |  |
| `ButtonText` |  |
| `ButtonLink` |  |
| `ButtonDangerOutline` |  |

### FloatButtonType

FloatButtonType 对应 Ant Design FloatButton 的视觉类型。

| 常量 | 说明 |
| --- | --- |
| `FloatPrimary` |  |
| `FloatDefault` |  |

### FormLayout

FormLayout 是表单排布方式（对应 Ant Design Form 的 layout）。

| 常量 | 说明 |
| --- | --- |
| `FormVertical` | 标签在上、控件在下（默认） |
| `FormHorizontal` | 标签在左、控件在右 |
| `FormInline` | 标签与控件同一行并自动换行 |

### IconName

IconName 是内置线性图标名（lucide 风格，24 网格，1.75 描边，圆头圆角）。

| 常量 | 说明 |
| --- | --- |
| `IconPanelLeft` |  |
| `IconSearch` |  |
| `IconMoon` |  |
| `IconSun` |  |
| `IconMinus` |  |
| `IconSquare` |  |
| `IconX` |  |
| `IconPlus` |  |
| `IconCheck` |  |
| `IconCheckCircle` |  |
| `IconInfo` |  |
| `IconAlert` |  |
| `IconUndo` |  |
| `IconTrash` |  |
| `IconGrid` |  |
| `IconList` |  |
| `IconFlag` |  |
| `IconUsers` |  |
| `IconCalendar` |  |
| `IconFolder` |  |
| `IconSliders` |  |
| `IconDownload` |  |
| `IconChevronDown` |  |
| `IconChevronRight` |  |
| `IconChevronLeft` |  |
| `IconChevronUp` |  |
| `IconChevronsUpDown` |  |
| `IconFilter` |  |
| `IconRotateCcw` |  |
| `IconBox` |  |
| `IconType` |  |
| `IconBell` |  |
| `IconTable` |  |
| `IconMessage` |  |
| `IconCompass` |  |
| `IconInbox` |  |
| `IconInput` |  |
| `IconFormCheck` |  |
| `IconClock` |  |
| `IconUpload` |  |
| `IconFileText` |  |
| `IconMore` |  |
| `IconXCircle` |  |
| `IconStar` |  |
| `IconImage` |  |
| `IconArrowUp` |  |

### ImageFit

ImageFit 控制图片在固定尺寸容器内的缩放方式。

| 常量 | 说明 |
| --- | --- |
| `ImageFitContain` | ImageFitContain 保持比例完整显示（默认）。 |
| `ImageFitCover` | ImageFitCover 保持比例铺满并裁切超出部分。 |
| `ImageFitStretch` | ImageFitStretch 拉伸填满（不保持比例）。 |

### Preset

Preset 是 Tag / Badge 的色板预设。

| 常量 | 说明 |
| --- | --- |
| `PresetDefault` |  |
| `PresetBlue` |  |
| `PresetGreen` |  |
| `PresetOrange` |  |
| `PresetRed` |  |
| `PresetGray` |  |

### SelectionMode

SelectionMode 是表格行选择模式。

| 常量 | 说明 |
| --- | --- |
| `SelectionNone` |  |
| `SelectionSingle` |  |
| `SelectionMulti` |  |

### Size

Size 是三档控件尺寸（对应 Ant Design 的 small / middle / large）。 零值为 SizeMiddle，保证 Config{} 得到默认（32px）外观。

| 常量 | 说明 |
| --- | --- |
| `SizeMiddle` |  |
| `SizeSmall` |  |
| `SizeLarge` |  |

### Status

Status 是语义状态（对应 Ant Design 的 info / success / warning / error）。

| 常量 | 说明 |
| --- | --- |
| `StatusInfo` |  |
| `StatusSuccess` |  |
| `StatusWarning` |  |
| `StatusError` |  |

### TabType

TabType 是页签外观。

| 常量 | 说明 |
| --- | --- |
| `TabLine` | 下划线页签（默认） |
| `TabPill` | 胶囊/分段页签 |

### TextPreset

TextPreset 是 Typography 的语义样式。

| 常量 | 说明 |
| --- | --- |
| `TextDefault` |  |
| `TextSecondary` |  |
| `TextSuccess` |  |
| `TextWarning` |  |
| `TextDanger` |  |
| `TextDisabled` |  |

### UploadStatus

UploadStatus 是上传文件的状态。

| 常量 | 说明 |
| --- | --- |
| `UploadPending` |  |
| `UploadUploading` |  |
| `UploadDone` |  |
| `UploadError` |  |
| `UploadCanceled` |  |

## 典型用法示例

### 浮层：对话框 + 轻提示

```go
host := fyneui.NewOverlayHost(page)

host.ShowModal(fyneui.ModalConfig{
	Title:  "新建项目",
	Width:  480,
	Content: form,
	Validate: func() bool { return nameInput.Text != "" },
	OnOK: func() {
		host.Message(fyneui.MessageConfig{Text: "已保存", Type: fyneui.StatusSuccess})
	},
})
```

### 表格：自定义渲染与排序

```go
table := fyneui.NewTable(fyneui.TableConfig{
	Columns: []fyneui.Column{
		{Key: "name", Title: "项目", Weight: 2, Sortable: true, Filterable: true, Resizable: true},
		{Key: "status", Title: "状态", Weight: 1, Render: func(r fyneui.TableRow) fyneui.Cell {
			return fyneui.Cell{Text: fmt.Sprint(r["status"]), Tag: true, Preset: fyneui.PresetBlue}
		}},
		{Key: "progress", Title: "进度", Weight: 0.8, Editable: true, Sorter: func(a, b fyneui.TableRow) int {
			return comparePercent(a["progress"], b["progress"])
		}},
	},
	Rows: rows,
	Summary: func(rs []fyneui.TableRow) fyneui.TableRow {
		return fyneui.TableRow{"name": fmt.Sprintf("共 %d 个节点", len(rs))}
	},
})
table.SetRows(newRows)
```

### 树：复选、搜索与懒加载

```go
tree := fyneui.NewTree(fyneui.TreeConfig{
	Checkable:    true,
	Nodes:        nodes,
	ExpandedKeys: []string{"mes"},
	OnCheck: func(keys []string) {
		fmt.Println("checked:", keys)
	},
})
tree.SetSearch("工单")
tree.ExpandAll()
```

### 上传：异步队列

```go
upload := fyneui.NewUpload(fyneui.UploadConfig{
	Accept:    ".pdf,.docx,.xlsx,.png",
	Multiple:  true,
	MaxCount:  10,
	MaxSizeMB: 20,
	UploadFunc: func(f fyneui.UploadFile, report func(percent int)) error {
		// 在任意 goroutine 中调用 report 汇报进度；返回 error 会标记失败并允许 Retry。
		report(100)
		return nil
	},
	OnUploaded: func(f fyneui.UploadFile) { fmt.Println("done:", f.Name) },
})
upload.AddPath(`D:\docs\需求规格说明书.docx`)
```

---

更多项目介绍、截图与快速开始见 [README.md](../README.md)；版本变更与待办事项见 [CHANGELOG.md](../CHANGELOG.md)。
