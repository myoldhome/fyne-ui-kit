# 更新日志（CHANGELOG）

本文件记录 `fyne-ui-kit` 的版本变更与待办事项。版本号遵循语义化版本（SemVer），格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)。

## 待办事项（TODO）

### 脚本控制台基础能力（2026-12-31 立项）

本项的任务拆解、估时与勾选进度统一维护在 [实施计划-脚本控制台基础能力-M0-M2.md](docs/product/实施计划-脚本控制台基础能力-M0-M2.md)，这里只保留里程碑摘要，不重复列任务清单：

- [x] **M0 基线与原型**（1–2 天）：旧 Qt 版与空白窗基线、H1/H2 原型实测、`docs/PERF.md` 阈值回填与 GO/NO-GO（M0-2 旧 Qt 版基线待人工补测，不阻塞）
- [x] **M1 MVP（P0）**（约 1 周）：环形缓冲与 `LogView` 组件、压测基准、`examples/console` 真实子进程雏形、文档与截图
- [x] **M2 V1（P1）**（约 1–2 周）：`TaskRunner` + `TaskPanel`、完整控制台示例、Showcase「脚本控制台」页、启动/内存首轮优化与文档收尾
- **V2（P2，暂不排期）**：起手模板 / 脚手架命令、跨平台验证、日志高亮规则扩展、任务历史持久化（示例层）

### 组件能力（P2 剩余）

- [x] Flex 布局组件
- [x] 响应式 Grid 与 Layout
- [x] Splitter 分隔面板
- [x] ConfigProvider 与 locale 国际化
- [x] Table 展开行
- [x] Table 固定列
- [x] Table 虚拟列宽持久化

### 文档与工程

- [x] 编写按组件拆分的 API 参考手册（方法签名、配置项、示例），见 [docs/API.md](docs/API.md)
- [x] 补齐 README 测试清单：`entry_align_test.go`、`table_tag_test.go`、`progress_gap_test.go`、`tabpill_test.go`、`tree_hover_test.go` 等（清单现随开发文档维护在 `CONTRIBUTING.md`「测试与自检」）
- [ ] 为修复类改动补充更多像素级视觉回归测试（居中、间距、重绘时机）

### 协作约定

- [x] 后续版本默认只提交到本地 Git 仓库，不自动推送到 GitHub / 远端；需要推送时由用户明确发起

## 变更记录

### [Unreleased]

#### Added

- AI 原生自动化增强：新增 Record/Replay 录制回放（`internal/automation/recording.go`：`record_start` / `record_stop` / `record_cancel` / `record_status` / `replay_run` 会话命令、`MaxReplaySteps=1000`、基线采集与恢复钩子、失败即停并返回 `ReplayReport`、录制文件 `SaveRecording` / `LoadRecording` 与默认目录 `DefaultRecordingDir()`；`Registry` 支持重入执行锁令牌，回放递归调用子命令不死锁；Showcase 基线覆盖页面/主题/侧栏/筛选/任务数据/对话框草稿并支持恢复）；新增设置页「自动化与 AI」入口与右侧抽屉可视化调试面板（`internal/showcase/debugpanel.go`：500 条 `LogView` 时间线、状态摘要、录制/停止/取消/回放/保存录制/导出追踪包/刷新，语义节点 `settings.debug`）；新增内置 AI 助手（`internal/automation/assistant.go` 与 `openai.go`：`ChatProvider`、OpenAI-compatible `/chat/completions` 客户端、环境变量 `FYNEUI_AI_*`/`OPENAI_*` 配置、默认 8 轮工具循环、只读工具自动执行、修改工具经 `ConfirmFunc` 人工确认、默认拦截 `record_*`/`replay_*` 会话命令、工具结果字段与总字节裁剪、取消/最大轮数/Provider 错误处理；`internal/showcase/assistant_ui.go`：模型状态、对话与工具记录、多行输入、人工确认弹窗、清空对话，语义节点 `settings.assistant`，命令执行与确认框经 `SetInvoke` 调度 UI 线程）；`reims-ctl` 新增 `record-start` / `record-stop [-out file]` / `record-status` / `record-cancel` / `replay <file>` / `replay-last`；新增 `recording_test.go`、`assistant_test.go`、`openai_test.go`、`recording_test.go`（showcase）、`debugpanel_test.go`、`assistant_ui_test.go`、`cmd/reims-ctl/e2e_test.go` 与 CLI 测试，`docs/AUTOMATION.md` 增补录制回放、调试面板、内置助手与测试说明。
- AI 原生自动化基础：新增纯标准库 `internal/automation`（命令 Registry、状态版本、500 条环形 Trace、结果/错误模型、语义快照结构、`ExportBundle` 追踪 zip、本地 loopback JSON-RPC Server/Client、MCP stdio 桥 `RunMCP` 与端点文件读写）；Showcase 接入 10 条语义命令（`ui_list_pages` / `ui_open_page` / `ui_set_theme` / `ui_snapshot` / `ui_get_state` / `ui_click` / `ui_set_text` / `ui_select` / `ui_screenshot` / `trace_export`）与稳定语义节点 ID，UI 按钮、测试与 Agent 共用同一套状态与校验；新增 `cmd/showcase` 可选启动参数 `-automation` / `-automation-token` / `-automation-file`（默认关闭，仅 loopback + Bearer Token，端点文件原子写入并随进程清理）；新增 MCP stdio 桥 `cmd/fyneui-mcp` 与调试 CLI `cmd/reims-ctl`；`trace_export` 输出 `meta.json` / `state.json` / `trace.jsonl` / `screenshot.png`；新增 `docs/AUTOMATION.md`、`internal/automation/automation_test.go`、`internal/showcase/automation_test.go` 与 `cmd/reims-ctl/main_test.go`，并同步 README/CONTRIBUTING 导航、结构与测试清单。
- 主题令牌同步 reims-ui-skill 0.2.0：`theme.FS18` 字号常量（18px）与 `theme.Token.ErrorSolid`（实心危险底 `#d70015`，对应 `--danger-solid`，明暗同值）；实心红 `Badge` 与 `FloatButton` 角标改用 `ErrorSolid` 提升白字对比度；浅色 `SuccessText` / `WarningText` 分别由 `#188c2c` / `#a86200` 加深为 `#147426` / `#965600`，在软底上达到 WCAG AA 4.5:1；补充 `theme_test.go` 与 `TestSolidRedBadgeUsesErrorSolid` 回归测试，同步 `docs/API.md` / `docs/THEME.md` 并刷新 69 张预览截图。
- 新增 Flex 弹性布局组件（根包 `NewFlex` / `FlexConfig` / `FlexDirection` / `FlexAlign` / `FlexJustify` 与 `FlexRow` / `FlexColumn` / `FlexAlignStretch` / `FlexAlignStart` / `FlexAlignCenter` / `FlexAlignEnd` / `FlexJustifyStart` / `FlexJustifyCenter` / `FlexJustifyEnd` / `FlexJustifySpaceBetween` / `FlexJustifySpaceAround`）：水平/垂直主轴、水平自动换行、主轴对齐与 SpaceBetween/SpaceAround、交叉轴拉伸/起止/居中、`Gap` 与独立 `RowGap`/`ColumnGap`，实现 `HeightForWidth` 可嵌套于 `Col`/`Grid`。
- 新增响应式布局能力（根包 `Breakpoint` / `BreakpointXS` / `BreakpointSM` / `BreakpointMD` / `BreakpointLG` / `BreakpointXL`、`BreakpointWidth`、`BreakpointForWidth`、`ResponsiveGrid` / `ResponsiveGridConfig`、`ResponsiveLayout` / `ResponsiveLayoutConfig`）：断点阈值 0/576/768/992/1200；`ResponsiveGrid` 按断点切换列数并向下回退、`MinSize` 按 XS 列数计算且支持 `HeightForWidth`；`ResponsiveLayout` 在 `Wide`/`Narrow` 两套 `fyne.Layout` 间切换（默认阈值 768，默认单列 Grid / VBox）。
- 新增 Splitter 分隔面板（根包 `NewSplitter` / `SplitterConfig` / `SplitDirection` 与 `SplitHorizontal` / `SplitVertical`）：左右或上下分栏、拖动分隔条调整占比、`Ratio`/`MinFirst`/`MinSecond` 约束夹取、`BarSize`、悬停/拖动高亮与 H/V 光标、`OnRatioChanged`；`Ratio` / `SetRatio` / `SetPanels` / `Dragging` / `Direction`。
- 新增 ConfigProvider 与 locale 国际化（根包 `LocaleZhCN` / `LocaleEnUS`、`LocaleKey*` 文案键常量、`ActiveLocale` / `LocaleText` / `SetLocale`、`NewConfigProvider` / `ConfigProviderConfig` 及 `Locale` / `Text` / `SetLocale` / `SetOverride` / `ClearOverride` / `SetChild` / `Child`）：内置 `zh-CN` / `en-US` 两套默认文案，支持 `Overrides` 覆盖任意文案键与 `zh`/`en` 简写、未知值回退 `zh-CN`；`Empty`、`Table`（空态+编辑按钮）、`LogView`（空态+无匹配）、`TaskPanel`、`Transfer`、`Modal` / `Popconfirm` 默认按钮、`TimePicker` / `TreeSelect` 确定按钮已接入并随已挂载组件即时更新，显式设置的文案不被覆盖。
- Table 新增展开行：`TableConfig` 增 `ExpandedRowRender` / `RowExpandable` / `ExpandedRowKeys` / `OnRowExpand`，`Table` 增 `ExpandRow` / `CollapseRow` / `ToggleRowExpanded` / `IsRowExpanded` / `SetExpandedRowKeys` / `ExpandedRowKeys`；详情行作为独立条目插入虚拟列表并按内容 `HeightForWidth` 动态设高，不计入汇总/选择；首列新增独立展开箭头与点击区，可与树形展开箭头共存。
- Table 新增固定列：`Column.Fixed`（`ColumnFixedNone` / `ColumnFixedLeft` / `ColumnFixedRight`），展示顺序按「左固定列 → 普通列 → 右固定列」归位并恒贴两侧；固定列保留显式宽度（未配置 `Width` 默认 140px），不参与弹性缩放、不被窄宽度压缩，表头/数据行/汇总行统一使用同一列布局。
- Table 新增列宽持久化：`TableConfig` 增 `TableKey` / `ColumnWidths` / `WidthStore` / `OnColumnWidthsChanged`，`Table` 增 `ColumnWidths` / `SetColumnWidths` / `SetColumnWidth` / `ResetColumnWidths`；提供 `ColumnWidths`、`ColumnWidthStore` 接口与内置 `MemoryColumnWidthStore`（`NewMemoryColumnWidthStore`）及 `FileColumnWidthStore`（`NewFileColumnWidthStore`，JSON 原子写入、`LastError`、`Clear`）；`NewTable` 按 `Width` → `ColumnWidths` → Store 优先级应用，拖拽/列宽方法与重置均写回 Store 并回调。
- 新增 Showcase「布局与国际化」页（第 15 个组件库页面）：Flex、响应式 Grid、Splitter、ConfigProvider/locale（简体中文/English 切换，Empty 与 Table 空态即时更新）、Table 展开行/固定列/内存列宽存储演示；新增 `cmd/preview` 4 张截图定义 `layout-light` / `layout-dark` / `layout-en-light` / `layout-table-light`，截图画廊更新为 69 张，并新增 `TestLayoutDemos` 与根包门面测试 `TestFacadeP2LayoutLocaleAndTable`。
- 新增 `internal/fyneui/p2_test.go` 覆盖 P2 七项能力（Flex 换行/对齐/垂直、断点与响应式容器、Splitter 水平/垂直拖动/夹取/回调、ConfigProvider 切换/覆盖/显式文案保护/Modal 默认按钮、Table 展开行/固定列/列宽持久化）。
- 新增 `LogView` 日志视图组件（根包门面 `NewLogView` / `LogViewConfig` / `LogLine` / `LogLevel` / `LogSource` 与 `LogDebug` / `LogInfo` / `LogWarn` / `LogError` / `LogStdout` / `LogStderr` / `LogRowHeight`）：固定行高 24px 虚拟滚动、默认 10 万行环形缓冲与丢弃提示条、级别过滤、大小写不敏感搜索、跟随/上翻暂停/回到最新、空态与零命中态、rune 安全截断省略、`Lines` / `FilteredLines` / `Export`。
- 新增 `TaskRunner` 后台任务模型（根包门面 `NewTaskRunner` / `TaskRunnerConfig` / `TaskConfig` / `Task` / `TaskStatus` 与 `TaskPending` / `TaskRunning` / `TaskSucceeded` / `TaskFailed` / `TaskCanceled`）：并发上限调度（默认 4）、每任务独立 10 万行环形日志缓冲、stdout/stderr 按行扫描（单行上限 1 MB）并经 33ms 合帧与 `fyne.Do` 投递 UI 线程；`Run` / `Tasks` / `MaxConcurrent` / `StopAll`；`Task` 提供 `ID` / `Config` / `Status` / `StartedAt` / `EndedAt` / `Duration` / `ExitCode` / `ErrorMessage` / `LineCount` / `Dropped` / `Lines` / `ForceKilled` / `Done` / `Stop` / `Retry`；停止时立即置已取消、300ms 宽限后仍未退出则强杀进程树（Windows `taskkill /T /F`，其他平台进程组 `SIGKILL`），启动失败归为失败并记录原因。
- 新增 `TaskPanel` 任务面板组件（根包门面 `NewTaskPanel` / `TaskPanelConfig`）：56px 任务行（状态徽标、名称/命令、开始时间、耗时，运行中每秒刷新），运行中/等待中可停止、失败/已取消可重试（未提供 `OnStop` / `OnRetry` 时默认调用 `Task.Stop` / `Task.Retry`），选中高亮与 `OnSelect` 联动，窄面板（<420px）自动隐藏时间列并按像素截断文本，空态「暂无任务」；`SetTasks` / `RefreshTask` / `Tasks` / `Selected` / `Select`。
- 新增 `examples/console` 完整脚本控制台示例（`go run ./examples/console`）：内置脚本预设（持续输出、告警与错误、长时间运行、自定义命令，Windows PowerShell / 其他平台 sh）、命令/参数/工作目录表单、任务列表（停止全部/单项停止与重试）、选中任务联动实时日志（按帧合批写入）、结果区（状态/退出码/耗时/输出行数）、级别过滤/搜索/跟随/复制/导出，关闭窗口时停止未结束任务并等待退出（最多 2 秒）。
- 新增 Showcase「脚本控制台」页（第 14 个组件库页面）：5 个演示任务（运行中/失败/成功/已取消/等待中）与 LogView 联动，演示切换任务日志、过滤、搜索、暂停与缓冲上限丢弃提示；新增 `console-light.png` / `console-dark.png` / `console-states-light.png` 预览截图与 `console-console-light.png` 示例截图，截图画廊更新为 65 张。
- 新增 `docs/PERF.md`：M0 性能基线（空白窗冷启动/内存、H1/H2 原型实测）、PRD §4.5 阈值回填、M1 正式基准回归基线、M2-5 控制台示例冷启动/空闲/长任务/10 万行突发实测与优化前后对比（示例层日志合批 + `LogView` 渲染去重）；`README.md` 文档导航新增入口。
- 文档整理：PRD、实施计划与竞品分析三份项目文档由仓库根目录迁入 `docs/product/`（`git mv`），根目录只保留 README / LICENSE / CHANGELOG / CONTRIBUTING / NOTICE 五项标准开源文档；`README.md` 文档导航与文档结构树、`CONTRIBUTING.md` 文档分工、跨文档引用同步更新；`COMPETITIVE-ANALYSIS.md` 纳入仓库管理并按本地 tag 现状修正「最新版本」与 90 天行动第 2 条；待办「协作约定」勾选已生效的本地提交约定。
- 新增 `docs/product/PRD-脚本控制台基础能力.md`（v1.0 定稿：脚本控制台基础能力 PRD，Q1–Q10 已按建议默认值确认）与 `docs/product/实施计划-脚本控制台基础能力-M0-M2.md`（M0 基线与原型 → M1 MVP → M2 V1 的任务拆解、估时、退出闸门与进度勾选清单）；本文件待办事项仅新增脚本控制台能力的里程碑摘要并链接到计划文档。
- 新增 API 参考文档 [docs/API.md](docs/API.md)：覆盖接入约定、主题包、工具函数、全部组件配置与方法、枚举类型及典型用法示例。
- 新增最小可运行示例 `examples/basic`（表单校验、可排序/筛选表格、轻提示与明暗主题切换）及无窗口渲染测试 `main_test.go`。
- 新增根包公开门面冒烟测试 `fyneui_test.go`：通过根包构造全部组件并完成布局与绘制，覆盖 OverlayHost、Tour、常量与排版辅助函数。
- 新增 `CONTRIBUTING.md` 与 `.github/` 协作模板：缺陷报告、功能建议、Issue 入口配置与 Pull Request 模板。
- 新增 [docs/GUIDE.md](docs/GUIDE.md) 使用指南：原 README「快速开始」第 3～11 节代码片段按场景归并为浮层与反馈、表单与基础控件、数据展示、选择器、日期与时间、表格与树、上传、媒体与引导八章。
- 新增 [docs/COMPONENTS.md](docs/COMPONENTS.md) 组件总表：70 个组件的构造入口、能力要点与 API 约定。
- 新增 [docs/THEME.md](docs/THEME.md) 主题与字体：明暗主题切换、令牌摘要与内嵌 Noto Sans SC 说明。
- 新增 [docs/screenshots/README.md](docs/screenshots/README.md) 截图画廊：61 张 1280×800 预览截图与分组配文索引。

#### Changed

- 文档与截图同步（AI 原生自动化增强）：`README.md` 特性、文档导航、快速开始（录制回放与内置助手环境变量示例）、结构树与 Roadmap 更新；`CONTRIBUTING.md` 常用命令、Showcase 说明、测试清单与目录/文档分工更新；`docs/AUTOMATION.md` 更新命令总数 15 条与录制/回放、调试面板、内置 AI 助手、错误码与测试说明；重新生成 `docs/screenshots/settings-light.png` 与 `settings-dark.png`（总截图数仍为 69 张）。根包公开 API 未变化，`docs/API.md` 无需更新。
- 性能优化（热路径，逐字节等价并已固化守卫）：
  - 主题令牌缓存（`theme/tokens.go`）：`TokenLight` / `TokenDark` / `TokenFor` 由每次逐字段构造约 42 个 `color.Color` 改为返回包级缓存值，令牌查询 0 allocs/op，`TokenLight` / `TokenDark` / `ThemeToken` / `ThemeColor` 基准 -95.6%～-96.8%，`LogViewStream2000` 端到端 -47.35%、分配数约 -89%。
  - 水印平铺（`internal/fyneui/watermark.go` `tileImage`）改为整行 memmove 复用同相位行：1280×800 -84.4%、1920×1080 -83.4%，输出逐字节一致。
  - 环形进度（`internal/fyneui/circleprogress.go` `draw`）按环形包围带逐行裁剪并跳开内孔：size_192 -48.5%，输出逐字节一致。
  - 新增 `theme/bench_test.go`、`theme/tokens_cache_test.go`、`theme/tokens_guard_test.go`、`internal/fyneui/render_bench_test.go`、`internal/fyneui/watermark_tile_test.go`、`internal/fyneui/circleprogress_band_test.go`、`internal/fyneui/render_guard_test.go`；原始样本归档 `docs/perf/2027-01-01/`，测量合同与裁决见 `docs/PERF.md` §7。
- 文档同步（审查修复）：`README.md` 结构树 `internal/fyneui` 更新为 111 个 Go 文件；`docs/API.md` 补 `IconChevronsUpDown` 常量并更新 `OpenCellEditor` / `SelectedKeys` 说明；`docs/COMPONENTS.md` 补充 Calendar 拉宽居中；`CONTRIBUTING.md` 测试清单新增 `review_fixes_test.go`；刷新全部 69 张截图。
- 文档同步（P2 剩余完成）：`README.md` 组件数更新为 76、截图数 69、结构树更新 `internal/fyneui`（110 个 Go 文件）与根包 P2 测试，特性与 Roadmap 标注第五批 P2 能力已完成；`docs/API.md` 补充 Flex / 响应式 Grid 与 Layout / Splitter / ConfigProvider 与 locale、Table 展开行/固定列/列宽持久化 API；`docs/COMPONENTS.md` 新增 ConfigProvider、Flex、响应式 Grid 与 Layout、Splitter 条目并更新组件总数为 76；`docs/GUIDE.md` 新增「布局与国际化」与表格增强用法；`CONTRIBUTING.md` 同步 15 个组件页、76 个组件、69 张截图与 P2 测试清单；`docs/screenshots/README.md` 新增「布局与国际化」分组。
- 脚本控制台示例层日志改为按帧合批追加（`AppendLines`，100ms 合批），`LogView` 内部刷新去重（`afterChange` 单次 `sync`、丢弃提示条按需刷新、行文本去除重复刷新）；10 万行突发峰值工作集由 30s 627MB 且持续增长降至 359MB 平台，长任务 90s 平台约 416MB；不改变公开 API 与视觉。
- 文档同步：`README.md` 组件数更新为 72、截图数 65、结构树补充 `TaskRunner` / `TaskPanel` 与 `examples/console` 完整流程；`docs/API.md` 补 `TaskRunner` / `TaskPanel` API；`docs/COMPONENTS.md` 新增 `TaskPanel`；`docs/GUIDE.md` 新增「任务运行与任务面板」；`CONTRIBUTING.md` 测试清单补齐 `TaskRunner` / `TaskPanel` / Showcase 控制台测试；清理 `CHANGELOG.md` 历史版本中重复的 `LogView` / `examples/console` / `PERF` / 截图条目。
- 修复 `internal/fyneui/taskrunner_test.go` 初始化重置全局主题导致同包后续字体度量测试（`TestInputTextAndClear`、`TestWrapLinesKeepsEnglishWordsTogether`）偶发失败的问题，初始化时保持与 `TestMain` 一致的 Reims 主题。
- README 精简为落地页（1115 行 → 216 行）：保留文档导航、4 张截图精选、特性、环境要求、引入模块与最小示例、组件分类概览、项目结构、与 Ant Design 的差异、Roadmap 与许可；原使用片段、截图清单、组件总表、主题字体与测试维护内容分别迁入上述文档与 `CONTRIBUTING.md`。
- `CONTRIBUTING.md` 新增「运行 Showcase 与生成截图」「测试与自检」两节（含完整测试清单），目录与改动约定补充文档分工和各文档的同步要求。
- 待办事项移除已完成的「补齐 README 测试清单」一项。

- `API.md` 已完成，更新待办事项勾选状态。
- 目录结构规范化：
  - `API.md` 移入 `docs/API.md`，61 张预览截图由 `preview/` 移入 `docs/screenshots/`；
  - Showcase 实现由顶层 `showcase/` 移入 `internal/showcase/`，`cmd/showcase` 与 `cmd/preview` 同步更新导入路径；
  - `cmd/preview` 默认输出目录改为 `docs/screenshots`，README 中的截图链接与命令同步更新；
  - README 增加「项目结构」说明。
- 源码目录规范化：根目录原来平铺的 92 个 Go 文件（74 个实现 + 18 个测试）全部移入 `internal/fyneui/`；根目录只保留入口门面 `fyneui.go`、配置文件与文档。`fyneui.go` 通过类型别名、常量转发和函数包装保持根包 `github.com/myoldhome/fyne-ui-kit` 的导入路径与公开 API 兼容。

#### Fixed

- 修复 `Select.SetValue` 在单选模式下只更新配置值、未同步内部 `values` 的问题：此前对单选调用 `SetValue("新值")` 后 `Selected()` / `SelectedValues()` / 显示标签仍停留在旧值，多选才生效；现单选同步更新选中值并支持 `SetValue("")` 清空，补充 `TestSelectSetValueUpdatesSelection` 并同步 `docs/API.md`。
- 修复深色主题下 Showcase 缓存组件页主标题不可见的问题：组件页在构造期缓存复用，原 `pageHead` 使用静态 `canvas.Text`，切换深色后标题仍保持浅色主题深字色；改为主题感知的 `themeText` 控件，`Refresh` 时按当前令牌重新着色。新增 `TestComponentPageTitlesFollowTheme`（逐页校验浅色/深色/切回浅色后的标题颜色与截图可见像素）。
- 修复深色主题下 `Carousel` 与 `Splitter` 内部子项残留浅色的主题刷新缺陷：`carouselRenderer.Refresh` 显式刷新幻灯片、左右箭头与指示点，`splitterRenderer.Refresh` 显式刷新两侧面板与分隔条，使宿主主题切换后调用方传入的内容随令牌更新；新增 `TestCarouselRefreshPropagatesToChildren` / `TestSplitterRefreshPropagatesToPanels` 与 Showcase 整块像素回归 `TestCachedCompositePagesFollowTheme`。
- 修正 Showcase「选择增强与表单」页内联表单负责人下拉的占位文案：原占位「负责人」与左侧标签重复，改为「请选择负责人」。
- 新增无窗口画布交互回归测试 `internal/showcase/interaction_test.go`：以真实画布坐标点击新建任务对话框的创建按钮、键入任务名称、打开发起项目下拉并提交，覆盖空名称校验、表单输入与新增待办任务链路；并验证对话框遮罩吞掉落在侧栏的点击，不穿透触发页面切换。
- 修复 Table 表头排序箭头下移压住表头下边线的问题：改为 12px 线性图标（未排序 `IconChevronsUpDown`、升序 `IconChevronUp`、降序 `IconChevronDown`）并在表头内垂直居中；新增导出图标常量 `IconChevronsUpDown`（同步 `docs/API.md`）与 `TestTableHeaderSortIconAndCentering`。
- 修复按钮禁用态与危险色对比度不足：禁用主按钮由半透明蓝底白字改为中性灰底灰字（`Surface1` + 半透明 `BorderStrong` 描边 + `Text3` 文字），禁用文字/链接/危险描边统一使用中性或语义令牌；实心危险按钮与描边危险按钮改用 `ErrorSolid` / `ErrorBorder` / `ErrorText` 令牌（`TestButtonDisabledAndDangerColors`）。
- 修复 Table 单元格编辑弹层锚定整张表格而非单元格的问题：新增 `cellAnchor` 按列布局与 `widget.List` 行步长（含 `SizeNamePadding`）及滚动偏移计算单元格矩形，弹层跟随单元格并在底部空间不足时向上翻转；行滚出可视区或表格未渲染时回退到整表锚点。`utils.go` 抽出 `popupPosForAnchor` 复用翻转/夹取逻辑（`TestTableOpenCellEditorAnchorsToCell`、`TestPopupPosForAnchorFlipAndClamp`）。
- 修复 Upload 每次进度回调都重建全部文件行控件的问题：`uploadRenderer.syncFiles` 在文件数量与顺序不变时原位刷新目标行，进度条与重试图标常驻按状态显隐，仅增删/重排时重建（`TestUploadProgressUpdatesRowInPlace`）。
- 优化 Watermark：缓存已解析的 `opentype.Font`（按资源名+长度），`Refresh` 在图块参数（文字/字号/颜色/透明度/旋转/间距）未变时跳过重建；`watermarkFace` 补齐应用/设置/主题判空（`TestWatermarkTileCacheReuse`）。
- 修复多处 `fyne.CurrentApp()` 未判空直接访问 `Driver()` / `Settings()` 的潜在崩溃：Select（菜单/面板）、AutoComplete、Mentions、Table（列筛选/单元格编辑）改走统一的 `canvasForObject` 安全解析，Watermark 解析字体前判空。
- 修复 Table `SelectedKeys` 只遍历当前可见条目导致被筛选/折叠行选中态静默丢失的问题：可见选中键按展示顺序在前，隐藏选中键按字典序追加在后（`TestTableSelectedKeysKeepsHiddenRows`）。
- 修复 DatePicker 日期模式未归一的问题：构造与 `SetDate` 均归一为本地零点，与日历格按日比较一致（`TestDatePickerNormalizesDayOnly`）。
- 修复 Calendar 在容器中被拉宽时网格偏左上角的问题：固定内容区水平居中，`Layout` / 点击 / 命中测试共用同一偏移；简化周末列颜色同值分支（`TestCalendarCentersWhenWide`）。
- 修复 Carousel 在 `NewCarousel` 构造期即启动自动轮播 goroutine 的问题：改为仅在创建渲染器（上屏）后启动，`StopAutoplay` 仍由渲染器 `Destroy` 兜底（`TestCarouselAutoplayStartsOnlyWhenRendered`）。
- 清理冗余与死代码：Table `treeIndent` 同值分支化简、Upload `progressToken` 冗余 `if percent >= 100`、删除 `kit.go` 未被引用的 `statusIcon` / `builtinIcon`、删除 `taskPanelRenderer.updateDurations`（ticker 实际走 `owner.Refresh`，同步调整 `taskpanel_test.go` 断言方式）、删除 Select 与 `TypedKey` 重复的 `KeyDown` / `KeyUp`（Fyne glfw 每次按键都会派发 `TypedKey`）。
- 修复离屏预览截图中滚动区嵌套列表内容压在状态栏上的伪影（`console-light` / `console-dark` / `layout-en-light`）：Showcase 外壳将不透明状态栏放到主滚动区之后绘制（两者区域不重叠，真实窗口视觉不变），绕过 Fyne 离屏软件渲染对嵌套裁剪只替换不求交的限制；重新生成全部 69 张截图。
- 收敛 Showcase「展示与导航」页的环形进度配色：仅保留一个表示完成态的语义绿，其余统一系统蓝，去掉蓝绿橙红四色并排的仪表盘观感。
- 修复 Table 展开行在虚拟列表复用后详情内容未按当前宽度重排、文字按零宽度逐字竖排的问题：行控件在内容更新后立即按当前尺寸重排。
- 修复两项时间敏感测试随当前日期漂移导致的失败：`RangePicker` 显示文案改为按实际点击日期断言；Showcase 工作台流程测试固定 `today` 为演示数据对应的 2026-12-30。

### [0.3.17] - 2026-12-31

#### Fixed

- 修复 Tree 树形控件点击后界面不立即更新的问题：行对象重建后显式调用 `canvas.Refresh` 释放旧纹理并触发重绘与重排，消除“点击已生效但需下一次操作才显示”的滞后感。
- 优化 Tree 悬停性能：鼠标跨行时原地更新行背景与展开箭头颜色，不再重建全部行对象。

#### Added

- 新增回归测试 `TestTreeHoverUpdatesInPlace`。

### [0.3.16] - 2026-12-31

#### Fixed

- 修复下划线页签（`TabLine`）标签文字未水平居中的问题，下划线宽度改为与文字一致并居中对齐。
- 新增回归测试 `TestTabLineTextAndInkCentered`。

### [0.3.15] - 2026-12-31

#### Fixed

- 修复胶囊页签（`TabPill`）“全部”等标签文字偏左的问题，改为水平居中。
- 新增回归测试 `TestTabPillTextCentered`。

### [0.3.14] - 2026-12-31

#### Fixed

- 修复 Progress 进度条与右侧百分比文字紧贴、没有间隔的问题：百分比文字右对齐并保留 `Spacing2` 间距。
- 新增回归测试 `TestProgressTextHasGapAfterBar`。

### [0.3.13] - 2026-12-31

#### Changed

- Showcase 水印演示文案由“奥利普奇智 · 内部资料”调整为“内部测试水印”。

### [0.3.12] - 2026-12-31

#### Fixed

- 修复 Input、SearchBox、InputNumber 单行输入框文字偏上、未垂直居中的问题：保持 Entry 自然高度并在控件内垂直居中（多行输入仍顶部对齐）。
- 新增回归测试 `TestSingleLineEntriesVerticallyCentered`。

### [0.3.11] - 2026-12-31

#### Fixed

- 修复 Table 标签列（Tag）文字左偏、未居中的问题：`tableCell.sync` 不再覆盖对齐设置，标签文字在胶囊内居中，其余列保持列对齐。
- 新增回归测试 `TestTableTagTextCentered`。

### [0.3.10] - 2026-12-31

#### Fixed

- 修复 Reims 深色主题下自绘输入框与 Fyne Entry 背景叠加出现“框中框”的问题：新增 `entry_theme.go`（`bareEntryTheme` / `wrapBareEntry`），使 Entry 自身背景与边框透明。
- 修复 Input `AllowClear` 清除图标初始不显示、点击无反应，以及清空后 × 图标仍残留的问题（同时清空 `Resource` 与 `Image` 像素缓存）。
- 修复 `wrapLines` 换行逻辑：英文按整词折行，中文逐字折行，超长单词退化按字符，保留 `\n`，修复 AutoComplete 被拦腰折行。
- 修复 Table 数值与百分比排序错误：支持 `Column.Sorter`，数值按数值比较而非字符串比较。
- 修复 Menu 选中行浅蓝背景配白字不可读的问题，改用 `AccentSoftText`。
- 修复 Showcase 切页沿用上一页滚动偏移的问题，新增 `resetScrollTop`。
- 调整 Showcase 演示细节：Transfer 高度可完整显示 5 行，ColorPicker 说明改为“初始：系统蓝 #007AFF”。

#### Added

- 新增输入框主题适配文件 `entry_theme.go` 与相关回归测试。

### [0.3.9] - 2026-12-31

#### Fixed

- 修复 Calendar 头部切换控件无法点击的问题。

### [0.3.8] - 2026-12-31

#### Added

- Text 组件支持在受限布局内自动换行。

### [0.3.7] - 2026-12-31

#### Fixed

- 修复 Steps 步骤条序号在圆圈内未居中的问题。

### [0.3.6] - 2026-12-31

#### Changed

- Upload 改用 Windows 原生文件选择器，并新增 `AddPath`。

### [0.3.5] - 2026-12-31

#### Fixed

- 修复 Switch 切换时滑块位置不更新的问题。

### [0.3.4] - 2026-12-31

#### Fixed

- 修复 Input 聚焦蓝框不显示的问题。
- 修复 Select 弹层被外部点击关闭后无法重新打开的问题。

### [0.3.3] - 2026-12-31

#### Fixed

- 修复 Segmented 标签文字垂直未居中并调整间距。

### [0.3.2] - 2026-12-31

#### Fixed

- 修复 Dropdown 关闭后浮层残留、未正确关闭的问题。

### [0.3.1] - 2026-12-31

#### Fixed

- 修正文本垂直居中问题。
- 修正 Modal 底部按钮区间距。

### [0.3.0] - 2026-12-31

#### Added

- 新增 ColorPicker、Calendar、Carousel、Image、Tour、Anchor、FloatButton 等组件，补齐 70 个组件的组件体系。

### [0.2.0] - 2026-12-31

#### Changed

- CI 安装 Wayland 与 xkbcommon 头文件，修复 Linux 构建环境。

### [0.1.0] - 2026-12-30

#### Added

- 初始版本：Reims 风格、Ant Design 式 Fyne 桌面组件库。
- P0/P1 组件能力升级、Showcase 演示程序、61 张 1280×800 预览截图与发布配置。
