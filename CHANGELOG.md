# 更新日志（CHANGELOG）

本文件记录 `fyne-ui-kit` 的版本变更与待办事项。版本号遵循语义化版本（SemVer），格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)。

## 待办事项（TODO）

### 脚本控制台基础能力（2026-12-31 立项，见 `PRD-脚本控制台基础能力-v1.0.md` 与 `实施计划-脚本控制台基础能力-M0-M2.md`）

M0 基线与原型（退出闸门：H1/H2 有实测结论，`docs/PERF.md` 阈值回填完毕）

- [ ] M0-1 环境与工具链确认（`go build` / `go vet` / `go test ./... -count=1`）
- [ ] M0-2 旧 Qt 版基线：冷启动耗时、空闲常驻内存、卡顿日志速率
- [ ] M0-3 fyne-ui-kit 空白窗口基线：冷启动耗时、空闲内存
- [ ] M0-4 H1 原型基准：单批 5,000 行追加 / 2,000 行每秒持续 10 秒 / 10 万行过滤搜索 / 内存曲线
- [ ] M0-5 H2 真实子进程链路探针（`bufio.Scanner` → 合帧 → `fyne.Do` → 追加）
- [ ] M0-6 回填 `docs/PERF.md` 验收阈值，同步 PRD §4.5 与 README 文档导航
- [ ] M0-7 GO / NO-GO 评审（H1 不过时的备选路径记录）

M1 MVP（P0；退出闸门：LogView 达标，`examples/console` 可 `go run`，文档与截图齐全）

- [ ] M1-1 日志模型与环形缓冲（`LogLine`、级别/来源、上限丢弃计数、过滤/搜索视图、超长行截断）
- [ ] M1-2 LogView 组件与虚拟化渲染（内嵌 `widget.List`、固定行高、时间列对齐、空态与零命中空态、丢弃提示）
- [ ] M1-3 跟随 / 上翻暂停 / 「回到最新」（基于 `GetScrollOffset()` 与 `ScrollToBottom()`）
- [ ] M1-4 公开方法与根包门面（`Append` / `AppendLines` / `SetLines` / `Clear` / `SetLevelFilter` / `SetSearch` / `SetFollow` / `Lines` / `FilteredLines` / `Export`）
- [ ] M1-5 压测基准 `BenchmarkLogView*`（`-benchmem -count=3`，结果留档）
- [ ] M1-6 `examples/console` 真实子进程雏形（`os/exec` 直连、过滤/搜索/复制/导出）
- [ ] M1-7 单测与像素回归补齐（行高、截断省略号、跟随按钮显隐、零命中空态、`Export` 范围）
- [ ] M1-8 截图与文档同步（`docs/API.md`、`docs/COMPONENTS.md`、`docs/GUIDE.md`、`README.md`、截图索引、`CONTRIBUTING.md` 测试清单）

M2 V1（P1；退出闸门：并发 8 任务与取消 300ms 内生效达标，示例与 Showcase 双入口可用）

- [ ] M2-1 TaskRunner（`os/exec` + `context`、状态机、并发上限、行扫描缓冲 1MB、合帧 + `fyne.Do`、宽限 300ms 后强杀进程树、退出码与 stderr 必达）
- [ ] M2-2 TaskPanel 任务面板（状态徽标、开始时间与耗时、停止/重试、选中高亮、空态）
- [ ] M2-3 `examples/console` 完整控制台流程（参数表单 + 任务面板 + 日志联动 + 结果区 + 退出时停止任务）
- [ ] M2-4 Showcase「脚本控制台」页与 `cmd/preview` 截图，更新截图索引与 `CONTRIBUTING.md`
- [ ] M2-5 启动 / 内存测量与首轮优化（优化前后留数字）
- [ ] M2-6 文档收尾（CHANGELOG、API、COMPONENTS、GUIDE、README）

V2（P2，暂不排期）：起手模板 / 脚手架命令、跨平台验证、日志高亮规则扩展（自定义着色、正则、stdout/stderr 分流色）、任务历史持久化（示例层）。

### 组件能力（P2 剩余）

- [ ] Flex 布局组件
- [ ] 响应式 Grid 与 Layout
- [ ] Splitter 分隔面板
- [ ] ConfigProvider 与 locale 国际化
- [ ] Table 展开行
- [ ] Table 固定列
- [ ] Table 虚拟列宽持久化

### 文档与工程

- [x] 编写按组件拆分的 API 参考手册（方法签名、配置项、示例），见 [docs/API.md](docs/API.md)
- [x] 补齐 README 测试清单：`entry_align_test.go`、`table_tag_test.go`、`progress_gap_test.go`、`tabpill_test.go`、`tree_hover_test.go` 等（清单现随开发文档维护在 `CONTRIBUTING.md`「测试与自检」）
- [ ] 为修复类改动补充更多像素级视觉回归测试（居中、间距、重绘时机）

### 协作约定

- [ ] 后续版本默认只提交到本地 Git 仓库，不自动推送到 GitHub / 远端；需要推送时由用户明确发起

## 变更记录

### [Unreleased]

#### Added

- 新增 `PRD-脚本控制台基础能力-v1.0.md`（定稿：脚本控制台基础能力 PRD，Q1–Q10 已按建议默认值确认）与 `实施计划-脚本控制台基础能力-M0-M2.md`（M0 基线与原型 → M1 MVP → M2 V1 的任务拆解、估时与退出闸门）；本文件待办事项同步新增脚本控制台能力任务清单。
- 新增 API 参考文档 [docs/API.md](docs/API.md)：覆盖接入约定、主题包、工具函数、全部组件配置与方法、枚举类型及典型用法示例。
- 新增最小可运行示例 `examples/basic`（表单校验、可排序/筛选表格、轻提示与明暗主题切换）及无窗口渲染测试 `main_test.go`。
- 新增根包公开门面冒烟测试 `fyneui_test.go`：通过根包构造全部组件并完成布局与绘制，覆盖 OverlayHost、Tour、常量与排版辅助函数。
- 新增 `CONTRIBUTING.md` 与 `.github/` 协作模板：缺陷报告、功能建议、Issue 入口配置与 Pull Request 模板。
- 新增 [docs/GUIDE.md](docs/GUIDE.md) 使用指南：原 README「快速开始」第 3～11 节代码片段按场景归并为浮层与反馈、表单与基础控件、数据展示、选择器、日期与时间、表格与树、上传、媒体与引导八章。
- 新增 [docs/COMPONENTS.md](docs/COMPONENTS.md) 组件总表：70 个组件的构造入口、能力要点与 API 约定。
- 新增 [docs/THEME.md](docs/THEME.md) 主题与字体：明暗主题切换、令牌摘要与内嵌 Noto Sans SC 说明。
- 新增 [docs/screenshots/README.md](docs/screenshots/README.md) 截图画廊：61 张 1280×800 预览截图与分组配文索引。

#### Changed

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
