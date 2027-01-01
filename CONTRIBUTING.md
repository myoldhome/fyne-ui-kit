# 参与贡献

感谢关注 fyne-ui-kit。本文说明本地开发环境、常用命令、改动约定与提交规范。

## 开发环境

- Go 1.27.5（版本以 `go.mod` 为准）。
- 启用 CGO（`CGO_ENABLED=1`），Fyne 需要 C 编译器：
  - Windows：MinGW-w64 gcc（MSYS2 UCRT64 或 winlibs），确保 `gcc` 在 `PATH` 中；CI 使用 MSYS2 UCRT64。
  - Linux：`sudo apt-get install -y gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev xvfb`。
  - macOS：安装 Xcode Command Line Tools。

## 常用命令

| 目的 | 命令 |
| --- | --- |
| 编译全部包 | `go build ./...` |
| 静态检查 | `go vet ./...` |
| 运行全部测试（Linux 无头环境加 `xvfb-run -a`） | `go test ./... -count=1` |
| 只跑根部门面、主题与示例测试 | `go test . ./theme ./examples/basic ./examples/console -count=1` |
| 运行最小示例 | `go run ./examples/basic` |
| 启动 Showcase | `go run ./cmd/showcase` |
| 启动 Showcase（开启本地自动化语义命令） | `go run ./cmd/showcase -automation 127.0.0.1:0` |
| 调试 CLI / MCP stdio 桥 | `go run ./cmd/reims-ctl snapshot` / `go run ./cmd/fyneui-mcp` |
| 录制/回放调试 | `go run ./cmd/reims-ctl record-start` → 操作 → `record-stop -out recording.json` → `replay recording.json` / `replay-last` |
| 重新生成预览截图 | `go run ./cmd/preview -out docs/screenshots`（单张加 `-only <名称>`） |

首次 `go test` 需要编译并链接 Fyne 的 CGO 依赖，Windows 上可能要数分钟，之后命中构建缓存。

`examples/basic` 支持 `EXAMPLE_SCREENSHOT=<绝对路径> go test ./examples/basic`，把无窗口渲染结果另存为 PNG，便于检查布局；`examples/console` 同样支持 `EXAMPLE_SCREENSHOT=<绝对路径> go test ./examples/console -run '^TestConsoleRenders$' -count=1` 另存控制台示例截图。

## 运行 Showcase 与生成截图

```powershell
# 启动真实窗口演示（1280×800）
go run ./cmd/showcase

# 开启本地自动化语义命令服务（loopback + 随机令牌，端点文件写入用户缓存目录）
go run ./cmd/showcase -automation 127.0.0.1:0

# 另一个终端用调试 CLI 读取语义快照 / 截图 / 导出追踪包（详见 docs/AUTOMATION.md）
go run ./cmd/reims-ctl snapshot
go run ./cmd/reims-ctl screenshot -out showcase.png
go run ./cmd/reims-ctl trace-export -out .\traces

# 录制/回放：录一段界面操作，漂移现场后回放（默认先恢复录制基线）
go run ./cmd/reims-ctl record-start
go run ./cmd/reims-ctl click nav.kanban
go run ./cmd/reims-ctl record-stop -out .\recording.json
go run ./cmd/reims-ctl open-page settings
go run ./cmd/reims-ctl replay .\recording.json

# 内置 AI 助手（也可在 Showcase 设置页 → 自动化与 AI → 打开 AI 助手）
$env:FYNEUI_AI_MODEL="<模型名>"
$env:FYNEUI_AI_BASE_URL="<OpenAI-compatible /v1 地址>"
$env:FYNEUI_AI_API_KEY="<可选密钥；本地服务可留空>"
go run ./cmd/showcase

# 离屏渲染 69 张截图到 docs/screenshots/（可加 -out 指定目录）
go run ./cmd/preview -out docs/screenshots

# 只重生成某一张
go run ./cmd/preview -out docs/screenshots -only tasks-light
```

Showcase 是一个完整的「项目工作台」：

- **外壳**：40px 标题栏（折叠侧栏按钮 + 蓝色 R 品牌标 + 「项目工作台」+ 居中命令式搜索框「搜索任务 Ctrl K」+ 主题切换），224px 侧栏可折叠，底部 28px 状态栏显示进行中/已逾期/本周截止计数、进度条与同步时间。
- **项目工作台页面**：任务看板（三列，可切换显示已完成列）、任务列表（搜索 + 状态筛选 Segmented + 自绘表格 + 真实分页，每页 8 条）、里程碑、成员、设置（主题模式、显示已完成列、导出 JSON、清空已完成确认、打开调试面板、打开 AI 助手）。
- **组件库页面（15 页）**：组件总览（76 个组件）、按钮与标签、提示与进度、输入与选择（含 DatePicker / TimePicker）、开关与表单、数据展示（含列筛选/列宽拖拽/编辑/汇总）、反馈与浮层（含 Drawer / Popconfirm / Popover）、导航与页面、展示与导航（面包屑、步骤条、描述列表、统计数值、环形进度、骨架屏、折叠面板、分页、Tooltip、Tree、Upload、List、Timeline、Result）、选择增强与表单（多选搜索 Select、AutoComplete、Cascader、TreeSelect、DatePicker 月份/年份、RangePicker、横向/内联 Form 与 FormList）、高级表格与树（树形 Table、列筛选、列宽拖拽、单元格编辑、汇总行、Tree 半选/搜索、Upload 取消/重试/拖放）、协作与展示（Rate 评分、Mentions 提及、Transfer 穿梭框、Watermark 水印、QRCode 二维码）、引导与媒体（ColorPicker 颜色选择、Calendar 日历、Carousel 走马灯、Anchor 锚点、Image 图片预览、FloatButton 悬浮按钮、Tour 漫游引导）、脚本控制台（TaskPanel 五种任务状态与 LogView 实时日志联动，级别过滤/搜索与上拉暂停/缓冲上限）、布局与国际化（Flex 换行与对齐、响应式 Grid/Layout、Splitter、ConfigProvider/locale 切换，以及 Table 展开行、固定列与列宽持久化）。
- **交互**：项目筛选、状态筛选、关键字搜索、任务列表分页、完成任务（可撤回为待办）、删除确认、新建任务（标题/日期校验 + 优先级分段选择）、清空已完成二次确认、导出任务清单、侧栏折叠、浅/深/跟随系统主题切换、右下角轻提示、右上角通知提醒、悬停文字提示。

`internal/showcase/data.go` 为内存种子数据（10 个任务、4 个成员、3 个项目、3 个里程碑），逾期与本周截止按当天日期动态计算，退出不持久化。截图的分组说明与配文索引见 [docs/screenshots/README.md](docs/screenshots/README.md)。

## 测试与自检

```powershell
go build ./...
go vet ./...
go test ./... -count=1
```

- `theme/theme_test.go`：令牌取值、主题映射、尺寸常量、内嵌字体资源与 `FontStatus`。
- 根目录 `fyneui_test.go`：通过公开门面构造全部组件并完成一次布局与绘制（兜住 `fyneui.go` 的类型别名与构造函数转发）、Tour 状态方法、OverlayHost 的 Modal / Confirm / Message 开关、常量与排版辅助函数。
- 根目录 `fyneui_p2_test.go`：第五批公开门面冒烟测试 `TestFacadeP2LayoutLocaleAndTable`，确认 Flex / 响应式 / Splitter / ConfigProvider / Table 增强的类型别名、常量与构造函数转发可用。
- `examples/console/main_test.go`：脚本控制台示例无窗口渲染（设置 `EXAMPLE_SCREENSHOT=<绝对路径>` 另存 PNG）、脚本预设切换、空命令校验与防重复点击、自定义命令运行成功 / 坏命令失败 / 运行中任务联动日志与结果区、关闭窗口停止运行中任务、命令行参数切分与工具栏过滤/搜索/复制联动。
- `examples/basic/main_test.go`：无窗口渲染示例页面，设置 `EXAMPLE_SCREENSHOT=<绝对路径>` 时另存 PNG 便于检查布局。
- `logbuf_test.go`：日志环形缓冲上限与丢弃计数、级别过滤、大小写不敏感搜索、零命中、过滤下丢旧后可见索引、rune 安全截断（1024 rune + `…`）、`SetLines`/`Clear` 重置、纯文本导出。
- `logview_test.go` / `logview_pixel_test.go`：LogView 空态/零命中/丢弃提示条布局、行高 24px 与时间/级别/消息三列坐标、超宽截断省略、级别与令牌配色、点击回调、跟随/上翻暂停/回到最新/手动滚回恢复、`SetLines` 切换、过滤导出，以及深浅色切换像素与令牌一致性。
- `logview_bench_test.go`：`BenchmarkLogViewAppendBatch5000` / `BenchmarkLogViewStream2000` / `BenchmarkLogViewFilterSearch100k` / `BenchmarkLogViewMemoryCurve`，数字记录在 `docs/PERF.md`。
- `theme/bench_test.go` / `theme/tokens_cache_test.go` / `theme/tokens_guard_test.go`：令牌查询基准、缓存值与重新构建值等价 oracle、零分配回归守卫。
- `internal/fyneui/render_bench_test.go` / `watermark_tile_test.go` / `circleprogress_band_test.go` / `render_guard_test.go`：水印平铺与环形进度绘制基准、逐字节等价 oracle、分配守卫；原始样本在 `docs/perf/2027-01-01/`，合同与裁决见 `docs/PERF.md` §7。
- `taskrunner_test.go`：辅助子进程覆盖成功/非零退出/启动失败/混合 stdout+stderr/2 MB 超长行/停止与宽限强杀/进程树清理/并发上限/重试/状态回调投递。
- `taskpanel_test.go`：任务行高 56、状态徽标与语义色、名称/命令、开始时间与耗时、停止/重试操作与默认回调、选中高亮、空态、每秒耗时刷新，以及窄面板（360px）隐藏时间列、文本截断与按钮右对齐布局回归。
- 以下组件测试均位于 `internal/fyneui/`：
- 布局与像素回归：`entry_align_test.go`（单行输入框/搜索框文字垂直居中）、`table_tag_test.go`（表格 Tag 单元格文字居中）、`tabpill_test.go`（胶囊页签与下划线页签文字/指示条居中）、`progress_gap_test.go`（进度条与百分比文字间距）、`tree_hover_test.go`（Tree 悬停原地更新）、`wrap_text_test.go`（受限宽度自动换行、英文单词不断词、宽度变化后重排）。
- 交互回归：`interaction_test.go`（Input/SearchBox/InputNumber 聚焦蓝框跟踪画布焦点、Input 清除按钮可见且可点、InputNumber 步进按钮画布点击、Select 弹层关闭后重新打开、Modal 内 Select 可展开、DatePicker 外部关闭后重新打开）。
- `upload_picker_windows_test.go`：Windows 文件选择器过滤串 UTF-16 编码、`OPENFILENAME` 缓冲区解析与 `AddPath` 填充路径和大小（仅 Windows 构建）。
- `widgets_test.go`：Button 点击/禁用/加载/尺寸/图标、Input 输入与清除、InputNumber 步进夹取、Select 弹层与回调、`Select.SetValue` 单选/多选/清空选中值更新（`TestSelectSetValueUpdatesSelection`）、Switch 切换、Slider 取整与点击、Form 校验、Table 排序（数值/百分比/自定义 `Sorter`）/多选/空态、Tabs 切换与禁用、Menu 展开/选择与选中行蓝字主题色、Dropdown 弹层、基础展示组件渲染。
- `upload_click_test.go`：Upload 行右侧移除图标通过画布坐标真实点击并清空文件。
- `new_components_test.go`：IconResource 缓存与描边色、IconButton 点击/禁用/换图标、Soft Badge 与 DotBefore、Avatar 圆形/方形与首字、Segmented 点击/选中/FullWidth 等宽、SearchBox 回调、Modal Description/Validate/DisableOK/CloseModals、Toast 右下角定位。
- `advanced_components_test.go`：Breadcrumb 点击/悬停/SetItems、Collapse 展开/收起/手风琴/点击切换、Pagination 省略号算法/夹取/点击/悬停、Steps 状态与点击、CircleProgress 夹取/绘制/隐藏文字、Skeleton 两种形态、Descriptions 行列与 Span、Statistic 文本与前后缀、Tooltip 悬停显示隐藏、Notification 右上角堆叠/操作/关闭。
- `overlay_test.go`：OverlayHost 浮层栈、Modal 确定/遮罩/DisableClose、Confirm、Message 生命周期与定时器。
- `p0_components_test.go`：DatePicker 初始值/打开/点击日期/月份切换/禁用/清空、TimePicker 步长/时选择/确定/此刻、Tree 展开折叠/选中/复选级联/禁用/全选、Drawer 打开/关闭/遮罩/Footer/HideClose/批量关闭、Popover 与 Popconfirm 定位/外部关闭/确认取消回调、Result 四种状态渲染、Timeline 换行与空态、List 点击/禁用/悬停/空列表、Upload 添加/超限/进度/移除/清空/拷贝语义。
- `batch1_test.go`：Select 多选搜索/取消勾选/清空与 Tag 折叠、AutoComplete 输入过滤/选择/禁用、Cascader 展开/叶子提交/`ChangeOnSelect`、TreeSelect 单选与多选、DatePicker 禁用日期/月份/年份翻页、RangePicker 两次点击/反向排序/禁用/SetRange/Clear、Form 横排/内联/校验与增删项、FormList 增删与 MinItems/MaxItems 限制。
- `p1_test.go`：第二批能力测试——Select/AutoComplete 键盘导航与过滤后弹层高度自适应、RangePicker 关闭时清理未提交草稿、FormList 增删行外层重排、Table 列筛选与汇总行、树形表格/列宽拖拽/单元格编辑、Tree 半选/父节点回写/严格模式/搜索/懒加载、Upload 异步队列并发/取消/重试/Accept 与拖放。
- `p2_components_test.go`：第三批组件测试——Rate 半星点击/清除/悬停预览/禁用/整星取整、Mentions `@` 触发/过滤/回车插入/Esc 关闭/选项更新/禁用、Transfer 勾选移动/行点击/禁用项/搜索全选/`SetTargetKeys`/`SetDataSource`/按钮禁用态、QRCode 矩阵生成/尺寸/级别/空内容、Watermark tile 生成与内容撑满、Input 文本与占位符实际绘制回归。
- `p2_test.go`：第五批（P2 剩余）组件测试——Flex 换行/对齐/垂直、响应式断点与容器、Splitter 水平/垂直拖动与最小尺寸夹取/回调、ConfigProvider en-US/覆盖/运行时切换/显式文案保护/Modal 默认按钮、Table 展开行 API 与详情渲染/树展开共存、固定列布局、列宽持久化 Memory/File/Reset/优先级。
- `p3_components_test.go`：第四批组件测试——FloatButton 圆形/胶囊/角标/禁用、Anchor 点击切换与 `SetItems` 回退、ColorPicker 十六进制解析/预设点击/应用/清除/禁用、Calendar 日期点击/禁用日/翻月/今天、Carousel 切换/回绕/指示点/SetItems/隐藏控件、Image 占位/资源/文件/已解码图像/全屏预览/自定义点击、Tour 打开/上一步/下一步/完成/关闭/无目标居中。
- `review_fixes_test.go`：Table 表头排序图标（chevrons-up-down / chevron-up / chevron-down）与垂直居中、按钮禁用灰底与危险色令牌、单元格编辑弹层锚定单元格及滚出可视区回退、`popupPosForAnchor` 翻转与边界夹取、`SelectedKeys` 保留被筛选隐藏的选中键、Upload 进度原位更新不重建行、Watermark 图块缓存复用与改写重建、DatePicker 归一本地零点、Calendar 加宽后水平居中与命中一致、Carousel 仅在渲染后启动自动轮播。
- `theme_refresh_test.go`：主题切换后 `Carousel.Refresh` 将刷新传播到幻灯片、箭头与指示点，`Splitter.Refresh` 传播到两侧面板与分隔条，子项底色/文字色随深色令牌更新。
- `internal/automation/automation_test.go`：自动化基础层——Registry 命令注册/重名与空处理器拒绝、Args 校验、Mutating 状态版本递增与失败不递增、panic 兜底、串行执行、trace 环形容量与序号/注入时钟、端点文件原子写入与权限/PID 保护、HTTP Bearer 鉴权与 JSON-RPC 协议错误/业务失败、loopback 地址限制、随机令牌与客户端错误分支、MCP initialize/tools/list/tools/call/截图 image 内容/传输失败、追踪包 zip 条目与内容、错误包装与数据解码。
- `internal/automation/recording_test.go`：录制/回放——只录成功的 Mutating 命令且跳过控制命令、回放恢复基线/首败停止/失败步报告、`replay_run` 经注册表执行、无最近录制错误、录制文件往返与坏文件错误、会话命令重复注册校验。
- `internal/automation/assistant_test.go`：内置助手——工具循环与 tool 消息 ID 对应、事件序列与 Invoke 注入、确认/拒绝/回调失败/未配置确认回调、会话命令默认拦截与显式放开、最大轮数/Provider 错误/取消/无效参数/未知工具、工具结果截断与整体字节上限。
- `internal/automation/openai_test.go`：OpenAI-compatible Provider——请求路径/鉴权/请求体与工具 schema、无密钥与完整端点地址、配置校验、HTTP 错误/畸形响应/空 choices/200 内嵌错误/传输失败/取消、环境变量优先级与密钥脱敏。
- `internal/showcase/automation_test.go`：Showcase 语义命令集成——`ui_list_pages`/`ui_snapshot`/`ui_open_page`/`ui_set_text`/`ui_select`/`ui_click`/`ui_get_state`/`ui_set_theme` 主流程（含新建任务对话框校验失败与填表提交、完成任务与恢复、trace 取证），非法页面/节点/动作/选项/日期校验与取消边界，设置页与顶栏动作，删除仅打开确认框，HTTP + `fyne.DoAndWait` 集成与截图/追踪包导出，无画布降级。
- `internal/showcase/recording_test.go`：Showcase 录制/回放——对话框草稿基线恢复、重复回放不累积副作用、保存/加载后显式回放、无录制/空录制/损坏文件错误与版本不变。
- `internal/showcase/debugpanel_test.go`：可视化调试面板——`settings.debug` 打开抽屉、录制/停止/取消/回放/保存/导出按钮、时间线内容与状态文本、重复打开去重与关闭清理（写入临时目录）。
- `internal/showcase/assistant_ui_test.go`：内置助手界面——只读工具循环与工具列表过滤、修改操作确认/拒绝与 trace/版本断言、未配置模型降级提示、默认确认框取消流程、清空对话与空白输入。
- `cmd/reims-ctl/main_test.go` / `e2e_test.go`：调试 CLI 命令映射与录制文件错误分支；真实 `Serve` HTTP 服务上通过 CLI 完成录制、保存、漂移、回放、`replay-last` 与取消流程。
- `internal/showcase/theme_render_test.go`：缓存组件页标题在浅色/深色/切回浅色后的令牌颜色与截图像素可见性（`TestComponentPageTitlesFollowTheme`），以及走马灯、分隔面板整块背景在深色下不残留大块浅色（`TestCachedCompositePagesFollowTheme`）。
- `internal/showcase/interaction_test.go`：按真实画布坐标点击新建任务对话框的创建按钮与下拉、键入名称并提交，校验空名称拦截、默认项目与新增待办任务（`TestNewTaskModalCanvasInteraction`），以及遮罩吞掉侧栏点击不穿透导航（`TestModalScrimBlocksUnderlyingClick`）。
- `internal/showcase/showcase_test.go`：各页面构建与截图、工作台交互流（任务列表筛选/搜索/项目过滤、分页切换与筛选重置、完成与恢复、删除确认、新建任务、清空确认、侧栏折叠、主题模式、轻提示、通知、文字提示、浅深色切换）、选择增强页各弹层打开与 FormList 添加、高级表格与树页的列筛选/树搜索演示、协作与展示页的 Mentions 弹层与 Transfer 移动及深浅色渲染、引导与媒体页的 ColorPicker / Image / Tour / Carousel 演示与深浅色渲染、脚本控制台页的 5 种任务状态/选中联动日志/过滤搜索/上拉暂停与缓冲上限丢弃提示（`TestConsoleDemos`）、布局与国际化页的 Flex/响应式/Splitter/ConfigProvider locale 切换与 Table 展开行/固定列/列宽持久化（`TestLayoutDemos`），以及切换页面后滚动位置归零。

首次 `go test` 需要链接 Fyne 的 CGO 依赖，耗时可能数分钟；后续会命中构建缓存。

## 目录与改动约定

- 目录分工：组件实现与单元测试位于 `internal/fyneui/`；Showcase 页面、演示逻辑、语义命令绑定、调试面板与内置助手界面位于 `internal/showcase/`；语义命令注册表、trace、录制回放、AI 助手/OpenAI-compatible Provider、本地 JSON-RPC 与 MCP 桥位于 `internal/automation/`（纯标准库）；CLI/MCP 入口位于 `cmd/reims-ctl` 与 `cmd/fyneui-mcp`；最小可运行示例位于 `examples/`。
- 根目录 `fyneui.go` 是唯一公开门面：新增或调整组件时，同步更新类型别名、常量转发与构造函数包装。漏改会让 `fyneui_test.go` 编译失败。
- 颜色、间距、圆角一律取 `theme.Token` 与 `theme` 常量，不在组件内硬编码颜色字面量。
- 文档分工：`README.md` 是落地页与导航；使用片段放 `docs/GUIDE.md`；API 签名放 `docs/API.md`（权威来源）；AI 原生自动化、录制回放、调试面板、内置助手、MCP/CLI 与追踪包放 `docs/AUTOMATION.md`；组件索引放 `docs/COMPONENTS.md`；主题与字体放 `docs/THEME.md`；截图清单放 `docs/screenshots/README.md`。同一内容只维护一份，其余位置链接过去。
- 项目文档（`docs/product/`）：`PRD-脚本控制台基础能力.md` 管需求、验收与决策记录；`实施计划-脚本控制台基础能力-M0-M2.md` 管任务拆解与进度勾选（唯一勾选处）；`COMPETITIVE-ANALYSIS.md` 是带日期的竞品分析快照，过期后整篇复核。`CHANGELOG.md` 待办只保留里程碑摘要并链接到计划文档。仓库根目录只保留标准开源文档（README、LICENSE、CHANGELOG、CONTRIBUTING、NOTICE）。
- 新增组件或配置项需同步更新 `docs/API.md`、`docs/COMPONENTS.md`（组件总表）、`docs/GUIDE.md`（如涉及新的组合场景）与 `README.md` 的组件分类概览，并补充预览截图与 `docs/screenshots/README.md` 对应条目。
- 不要提交构建产物；`bin/`、`*.exe` 已在 `.gitignore` 中忽略。

## 测试要求

- 行为修复与新增能力都要有对应单元测试：组件测试放在 `internal/fyneui/`，根包公开门面覆盖放在根目录 `fyneui_test.go` / `fyneui_p2_test.go`。
- 测试须能在无显示器环境运行（CI 在 Linux 上通过 `xvfb-run` 执行），不要依赖真实窗口或人工操作。
- 像素级回归（居中、间距、重绘时机）优先断言布局数值，可参考 `progress_gap_test.go`、`entry_align_test.go`。

## 提交与版本约定

- 面向使用者的变化写入 `CHANGELOG.md` 的 `[Unreleased]` 段落，发布时再整理为版本小节。
- 版本号遵循语义化版本（`vMAJOR.MINOR.PATCH`），发布时在对应提交打 tag。
- 提交信息建议使用 `feat:`、`fix:`、`docs:`、`refactor:`、`chore:`、`test:` 前缀。
- **默认只提交到本地仓库，不自动推送或打 tag**；需要推送、发布时由维护者明确发起。
- 提交前确认 `go build ./...`、`go vet ./...`、`go test ./... -count=1` 全部通过。

## 问题反馈与 Pull Request

- 缺陷与功能建议请使用仓库的 Issue 模板；缺陷尽量附最小复现代码、版本与操作系统。
- PR 请说明改动目的、影响的组件与验证方式（命令与结果）；涉及界面变化的附改动前后截图。
- 提交贡献即表示同意以 [MIT License](LICENSE) 授权你的改动；如引入第三方代码或资源，请同步更新 [NOTICE.md](NOTICE.md)。
