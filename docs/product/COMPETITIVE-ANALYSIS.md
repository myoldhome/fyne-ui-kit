# fyne-ui-kit 竞品分析报告

- 分析日期：2026-12-31
- 分析对象：`github.com/myoldhome/fyne-ui-kit`（Go + Fyne 的 Reims 风格、Ant Design 式桌面组件库）
- 方法：competitive-analysis 技能（范围 → 一手/二手来源取证 → 按竞品整理 → 横向对比 → 差异化机会 → 行动建议）
- 数据口径：GitHub 数据来自 GitHub REST API（2026-12-31 抓取）；产品能力来自竞品官网、博客、发布页与文档；性能数字标注了第三方来源

> 数据保质期提示：竞品情报变化快，本报告建议每季度复核一次，Wails FluidUI 这类"实验期"项目建议每月扫一次。

---

## 1. 竞品范围

### 1.1 我方基线（2026-12-31）

| 项 | 现状 |
| --- | --- |
| 仓库 | `myoldhome/fyne-ui-kit`，MIT，GitHub Star 1 |
| 技术栈 | Go ≥ 1.22 + Fyne v2.8.5（CGO + OpenGL），Windows 需 gcc（MSYS2 / WinLibs） |
| 组件规模 | 70 个组件（README 组件总表口径；仓库 About 仍写"58 个组件"，待修正） |
| 差异化资产 | Ant 命名/交互体系、Reims 令牌、OverlayHost 页内浮层（Modal/Message/Notification/Drawer…）、Table 列宽拖拽/筛选/汇总/树形/编辑、内嵌 Noto Sans SC、离屏截图命令、61 张预览图 |
| 成熟度 | v0.x，API 尚未承诺 semver，文档中文为主 |

### 1.2 选谁做竞品

判断标准：**会抢走"用 Go（或同类系统语言）做中文业务桌面端（后台、工作台、MES/ERP 控制台）"的开发者或项目的方案**。信息类（博客、工具站）不入选。

最终选定 5 个直接竞品：

1. **Fyne 官方 + fyne-x** —— 同底座默认选项，使用者"不加组件库"时停留的地方
2. **Wails v3 · FluidUI** —— 2026-12-24 随 Wails v3.2.0 发布的 GPU 自绘 Go UI 工具包，100+ 组件，形态与我方最像
3. **Wails v3 + Web 前端（Ant Design / Naive UI 等）** —— 同用户群里最成熟的 Go 桌面路线
4. **Gio + Vibrant Gio** —— Go 生态另一条自绘路线及其组件设计系统
5. **GPUI Kit（Rust）** —— 跨语言的"现代桌面组件库"标杆，组件体系与数据表格能力已商业化验证

观察名单（暂不列为直接竞品）：GOUI（纯 Go、无 GCC、159 star、v0.x）、miqt/Qt6、Slint（GPLv3/商业/royalty-free）、Tauri。

---

## 2. 竞品总览（截至 2026-12-31）

| 维度 | fyne-ui-kit（我方） | Fyne 官方 + fyne-x | Wails v3 · FluidUI | Wails v3 + Web/Ant Design | Gio + Vibrant Gio | GPUI Kit |
| --- | --- | --- | --- | --- | --- | --- |
| 语言 | Go | Go | Go | Go + JS/TS | Go | Rust |
| 渲染方式 | Fyne 自绘（OpenGL） | Fyne 自绘（OpenGL） | GPU 自绘 | 系统 WebView | GPU 自绘 | GPUI GPU 自绘 |
| 组件规模 | 70 个（Ant 对齐） | 21 个标准控件 + 5 个容器；fyne-x 另加约 10 类 | 100+（含表格、图表、停靠面板、PDF、视频、地图） | Ant Design 80+ / Naive UI 等 | 组件层 button/input/chip/picker 等 + patterns 17 个 | 75+ 组件与原语 |
| 设计语言 | Reims 令牌 + Ant 语义 | Material Design | Borealis / Australis（明暗） | Ant Design 等 Web 设计体系 | 类型化 tokens + 主题契约 | shadcn/ui + macOS/Windows 质感 |
| 中文字体 | 内嵌 Noto Sans SC 子集 | 依赖系统字体 | 未提及 | 取决于 Web 配置 | 未提及 | 宣称 CJK 支持 |
| 构建前提 | CGO + gcc + OpenGL | CGO + gcc + OpenGL | Windows 无需 C 编译器；Linux/macOS CGO | WebView2 / WebKitGTK | CGO + 平台库 | Rust 工具链 |
| 许可 | MIT | BSD-3-Clause | MIT（随 Wails） | MIT（+AntD MIT） | MIT | Apache-2.0 |
| 最新版本 | v0.3.17（本地 tag v0.1.0–v0.3.17） | v2.8.5（2026-12-15） | v3.2.0（2026-12-23，FluidUI 标为 experimental） | v3.2.0 | Gio v0.10.3（2026-09） | v1.2.0（2026-12-28，v1.0 于 12-14） |
| GitHub Star | 1 | 28,940（fyne-x 355） | 37,475（wails 主仓） | 37,475 | 2,335（镜像仓；Vibrant Gio 各仓 0–1） | 24,184 |
| 未关闭 Issue | 0 | 743（fyne-x 26） | 480 | 480 | 22（镜像仓） | 52 |
| 商业形态 | 无 | 赞助 $5–$2500/月；Fyne Labs 商业支持/定制开发 | 开源，赞助 | 开源 | 开源 | 开源；由 Longbridge Pro 商用产品自用验证 |

---

## 3. 逐个竞品分析

### 3.1 Fyne 官方 + fyne-x

- **定位**：Go 语言首选跨平台 GUI 工具包，Material Design 风格，桌面与移动单代码库（"Cross platform GUI toolkit in Go inspired by Material Design"）。
- **目标用户**：想用 Go 写桌面的开发者、工具类小应用作者、教学与快速原型场景。
- **核心功能**：21 个标准控件 + 5 个容器；主题 JSON 化（`theme.FromJSONReader`）；2.8 新增 GPU 图形（阴影、Bezier、Shader）、RichText Markdown、多显示器 API；fyne-x 社区扩展提供日历、地图、文件树、补全输入、7 段数码管、数据校验、MQTT 绑定等。
- **定价与宣传话术**：免费 BSD-3；赞助页明码标价（$5 点赞、$25 贴纸、$100 一小时沟通、$500 优先修 2 个 issue、$2500 下一大版本加特性）；商业支持/外包走 Fyne Labs。话术核心是"简单易用、单代码库、跨桌面与移动"。
- **市场影响力**：28,940 star，2026 年内仍有 2.8 大版本，是 Go 桌面的事实标准入口，但 743 个未关闭 issue。
- **对我的含义**：**不是要打败的对象，而是流量与底座**。官方只有 21 个控件、Material 大圆角宽松密度，业务型表格/日期范围/穿梭框/上传队列都要自造 —— 这正是 fyne-ui-kit 的"然后呢"。同时：官方主题/组件没有 Ant 式体系，Fyne 生态检索中没有同量级组件库（Fyne 生态检索中，主题类仓库最高仅 158 star 的 fyne-theme-generator，且 2021 年后停更。

### 3.2 Wails v3 · FluidUI（最大直接威胁）

- **定位**：Wails v3.2.0 随附的"GPU 渲染 Go UI 框架"——用 Go 函数描述窗口，GPU 绘制，无 HTML/JS/WebView 组件；Wails 博客原话："If you've ever wished you could stay in Go for the whole application, now you can."
- **目标用户**：已用 Wails、希望全栈纯 Go、不想写前端的开发者；并押注 AI agent 开发者（`wails3 shot` 无屏截图、`wails3 mcp`、Constructor 可视化编辑器 + Timeline 调试）。
- **核心功能**：100+ 组件（按钮、输入、表格、数据网格、树、图表、对话框、停靠面板、PDF 阅读器、视频、地图）；Borealis / Australis 两套明暗主题；Kage 着色器动效；Properties/Bindings/Job；桌面 + iOS/Android；6 套布局模板（fluid-sidebar / navbar / list-detail / wizard / tray / launcher）。
- **定价与宣传话术**：MIT 免费。话术围绕"100+ components""no HTML, no JavaScript and no web view""stay in Go for the whole application""Built for agents"；同步强调"Windows 上什么都不需要，连 C 编译器都不要"。
- **市场影响力**：Wails 主仓 37,475 star，v3.0 于 2026-10-26 转正，v3.2.0 已于 12-23 发布；FluidUI 自带 37k star 分发渠道与 CLI 模板。
- **弱点（官方 Known limits 自述）**：FluidUI 是 experimental，API 与文件格式可能变；`List`/`TableOf` 行高统一为当前最高行；Constructor 中 Go 代码元素只显示占位符、不可编辑且 Eject 不可逆；自定义 `Widget/Renderer` 尚不稳定；新增状态仍需改 Go 重新编译；Linux 无桌面会话时 GTK 门户会卡约 25 秒。
- **对我的含义**：同语言、同形态（纯 Go 自绘组件库）、同组件叙事，且**组件广度、跨端、工具链、AI 工具、分发渠道全面领先**；但它的组件未以 Ant 命名/交互模型组织，设计语言是自创 Borealis/Australis，且处于实验期。**不要在"组件数量/图表/停靠面板/PDF/移动端"上正面拼广度**，要在"稳定 API + Ant 语义 + 中文业务场景 + 数据密集表格深度"上占位。

### 3.3 Wails v3 + Web 前端组件库（Ant Design / Naive UI 等）

- **定位**：Go 后端 + HTML/CSS/JS 前端，系统 WebView 渲染（"Create beautiful applications using Go"）。
- **目标用户**：有前端能力的团队、需要复用 Web 生态（Ant Design 全家桶、ECharts 等）的团队。
- **核心功能**：多窗口、系统托盘、原生菜单、服务与生成绑定、内置更新器、移动端支持、打包签名；UI 能力完全继承 Web 生态（Ant Design 80+ 组件、ProComponents、表格/表单校验成熟）。
- **定价与宣传话术**：MIT 免费，单二进制约 10MB 级别；官方 FAQ 强调 v3.0.0 是稳定版、新项目用 v3。
- **市场影响力**：Wails 37,475 star，是 Go 桌面开发者规模最大的社区。
- **对我的含义**：Ant Design 组件心智的主场在 Web。我的差异化只能是**"不想写前端、不想维护 WebView 桥接、要单语言交付"的 Go 团队**；对这类人，Wails+AntD 不是替代品而是"退路"，要把"从 Web/AntD 迁到 fyne-ui-kit 的迁移成本"讲清楚（同名组件、同语义）。

### 3.4 Gio + Vibrant Gio

- **定位**：Gio 是"紧贴平台库"的自绘即时模式 Go UI 库（"depends only on the platform libraries for window management, input and GPU drawing"）；Vibrant Gio 是在 Gio 上构建的设计系统（类型化 design tokens + 响应式主题契约 + 应用壳/虚拟表格/弹窗/Toast 等 patterns）。
- **目标用户**：偏好极致轻量、可控自绘的 Go 开发者；Vibrant Gio 目前是极小众项目（各仓 0–1 star，2026-07 创建，12 月仍在更新）。
- **核心功能**：Gio v0.10.3（2026-09：Linux X11/Wayland 输入法、窗口关闭取消事件）；Vibrant Gio 提供 button/input/chip/picker 等组件 + 17 个组合 patterns（应用壳、分栏、虚拟化数据表、对话框、通知列）。
- **定价与宣传话术**：MIT。Vibrant Gio 话术："Gio 只给你绘图原语和事件循环，不是组件集……components 把它写一次"——与我方叙事高度同构。
- **市场影响力**：Gio 镜像仓 2,335 star；Vibrant Gio 几乎无影响力，但说明"Gio 上的类 Reims/Ant 设计系统"这一细分已有进入者。
- **对我的含义**：Gio 路线证明"自绘 + 设计令牌 + 应用壳/表格 patterns"是通用需求；Vibrant Gio 的体量不足为惧，但其话术（"Gio 没组件集，我们写一次"）可作灵感。

### 3.5 GPUI Kit（Rust，跨语言标杆）

- **定位**：基于 Zed 的 GPUI 的 Rust 桌面应用框架 + 组件体系（gpui-kit / gpui-base 无样式行为层 / gpui-component 完整样式系统 / gpui-shell JS 扩展运行时）；"75+ documented components and primitives"。
- **目标用户**：Rust 桌面应用开发者、追求 120fps 与原生质感的商业桌面应用。
- **核心功能**：75+ 组件（表单、导航、浮层、数据展示、编辑、反馈、布局）；虚拟滚动数据表（固定列/可拖列宽/排序/单元格选择、十万行）；虚拟列表；20 万行代码编辑器（Tree-sitter/LSP）；Dock 布局；Markdown/HTML/图表；WASM；AccessKit 无障碍；无头窗口 UI 集成测试；`driver` 脚本驱动真实窗口。
- **定价与宣传话术**：Apache-2.0（UI 设计基于 shadcn/ui 与 Reui，Lucide 图标）；1.0 于 2026-12-14 发布，1.2.0 于 12-28；话术："Production Ready: Used to build Longbridge Pro from day one"、"Native Feel"、"120 FPS"。
- **市场影响力**：24,184 star，是"原生自绘组件库"赛道的热度标杆；同期 Slint 25,189 star，Qt 走商业/LGPL 模块授权 — 说明这条赛道存在商业授权与开源宽松许可并存的格局，而 Go 生态（Fyne/Wails/Gio/GPUI Kit 的 Go 对应物）全是免费宽松许可。
- **对我的含义**：GPUI Kit 示范了一个组件库如何从"组件多"升级为"框架级叙事"（设计系统分层 + 商用产品验证 + 无障碍 + 集成测试 + 稳定 1.0 + semver 承诺）。它的 **1.0 时间线（12-14）与 FluidUI 发布（12-24）几乎同期**，说明"现代桌面组件库"赛道竞争窗口在 2026 年末骤然收窄 —— 我方的 1.0 与稳定承诺要尽快落地。

---

## 4. 对比矩阵（能打/有差距）

| 能力 | 我方 | Fyne 官方 | FluidUI | Wails+AntD | Gio+Vibrant | GPUI Kit |
| --- | --- | --- | --- | --- | --- | --- |
| Ant 式命名与语义（Button/Modal/Form/Table…） | ✅ 核心资产 | ❌ Material | ❌ 自有 | ✅ | ❌ | ❌ shadcn 风格 |
| 组件数量 | 70 | 21+5 | 100+ | 80+ | 少量 + 17 patterns | 75+ |
| 高密度数据表格 | ✅ 拖宽/筛选/汇总/树形/编辑 | ❌ 基础 | ⚠️ 行高统一限制 | ✅ 最成熟 | ⚠️ 虚拟表格 | ✅ 十万行/固定列 |
| 图表 / 停靠 / PDF / 视频 / 地图 | ❌ | 地图（fyne-x） | ✅ | ✅（Web 生态） | ❌ | ✅ 图表、Dock |
| 页内浮层统一托管 | ✅ OverlayHost | ⚠️ 系统弹窗/弹层 | ✅ 对话框 | ✅ Web 层 | ✅ | ✅ |
| 中文字体内嵌开箱 | ✅ Noto Sans SC | ❌ | 未提及 | 需配置 | 未提及 | 宣称支持 |
| 明暗主题 | ✅ | ✅ | ✅（2 套视觉） | ✅ | ✅ 跟随系统 | ✅ |
| 多端（移动/Web） | ❌ 桌面 | ✅ 桌面+移动 | ✅ 桌面+移动 | ✅ 移动 | ⚠️ | ✅ WASM |
| 无头截图 / 自动化测试 | ✅ cmd/preview + 冒烟/无窗口测试 | ⚠️ 测试驱动 | ✅ wails3 shot + MCP | ✅ 生态成熟 | ⚠️ | ✅ 集成测试 + driver |
| AI Agent 工具链 | ❌ 仅截图命令 | ❌ | ✅ MCP + Constructor | ⚠️ | ❌ | ✅ 编码指南 |
| 构建门槛 | ⚠️ CGO+gcc | ⚠️ CGO+gcc | ✅ Windows 免 C 编译器 | ⚠️ WebView 版本 | ⚠️ CGO | ⚠️ Rust 工具链 |
| 版本稳定性承诺 | ❌ v0.x | ✅ 2.x | ❌ experimental | ✅ v3 稳定 | ⚠️ v0.10 | ✅ 1.x semver |
| 社区规模/分发 | 1 star | 28.9k | 37.5k（Wails） | 37.5k | 2.3k | 24.2k |

---

## 5. 定位图（文字版）

坐标：横轴 = **组件与场景完备度**（低 → 高）；纵轴 = **中文业务工作台/数据密集型适配**（低 → 高）。

- 右上：Wails + Web/Ant Design（组件最多、Ant 心智最重）——但跨语言栈
- 中上：**fyne-ui-kit（本方）**——70 个 Ant 对齐组件 + 表格深度 + 中文开箱
- 中偏右：Wails · FluidUI（组件广度更高，但 Ant/中文场景未专门打磨、实验期）
- 中偏左：GPUI Kit（框架完整、表格强，但 Rust、shadcn 审美）
- 左下：Fyne 官方 + fyne-x（入口最大、业务组件最少）
- 左侧：Gio + Vibrant Gio（极客、组件少）

**空位**：右上到中上的"**Go 语言 + Ant 语义 + 中文业务工作台开箱即用 + 稳定 API**"象限，目前无人占据。

---

## 6. 差异化机会

1. **"Go 里的 Ant Design for Desktop"—— 语义标准 + 稳定承诺**
   证据：Fyne 官方只有 21 控件、Material 视觉；FluidUI 100+ 组件但实验期、自有 Borealis/Australis；GPUI Kit 用 shadcn 而非 Ant 心智，且已用 1.0 semver 建立信任门槛。=> 把"Ant 同名组件 + Reims 密度 + v1.0 semver 承诺"合并成卖点。
2. **数据密集表格 + 中文工作台壳 = 直接可交付的业务场景**
   证据：我方 Table 已支持列宽拖拽/筛选/汇总行/树形/单元格编辑，Tree 支持半选/懒加载，Upload 支持队列取消重试；竞品中只有 GPUI Kit 和 Web AntD 有同等深度。=> 把组件打包成 2–3 个真实工作台模板（工单列表、工序任务单、BOM/物料清单），而不是只卖组件。
3. **AI-agent 可验证的组件库（追平 FluidUI 的护城河缺口）**
   证据：FluidUI 把 `wails3 shot`、MCP、Constructor 当卖点；GPUI Kit 有无头集成测试与 driver。我方已有 `cmd/preview` 离屏截图与无窗口渲染测试。=> 补齐组件元数据/可机读文档、截图基线 diff、给出"给 agent 的组件使用清单"。
4. **上游痛点的缓解（借 Fyne 生态的势，不与之对抗）**
   证据：Fyne 生态无 Ant 式组件库；fyne 仍 CGO/OpenGL；GOUI 已把"no GCC required"当卖点；Fyne 2.8 刚发布，主题 API 稳定。=> 发布 fyne-ui-kit 到 pkg.go.dev 与 awesome list，提供 Windows 环境一键检查脚本与 CI 模板，把"Fyne 只能做小工具"的认知改写为"Fyne 也能做业务系统"。
5. **定价侧无战事，但可做"影响力换生态位"**
   证据：Go 侧竞品全部 MIT/BSD/Apache 免费；商业授权只存在于 Qt/Slint 等非 Go 路线；Fyne Labs 只做定制开发。=> 维持 MIT，不引入商业许可；以模板包/企业定制/优先支持作为后续变现备选，不进入当前阶段。

---

## 7. 行动建议（按 90 天排期）

### 0–30 天：可信度基础（把"看起来像能用的项目"变成"能用"）

| # | 动作 | 验收指标 |
| --- | --- | --- |
| 1 | 修正仓库 About（"58 个组件"→ 70 个）；补英文 README 摘要；配置 GitHub topics：`golang fyne desktop ui-kit ant-design` | About 与 README 口径一致；英文摘要上线 |
| 2 | 补 Release Notes（引用 CHANGELOG）；确认 pkg.go.dev 可检索最新版本、Go Report Card 通过（本地 tag 已有 v0.1.0–v0.3.17） | pkg.go.dev 可见最新版本，文档完整渲染 |
| 3 | README 顶部加"对比表"：fyne 默认 / fyne-x / fyne-ui-kit / FluidUI / AntD WebView 五行对比 + 一句定位语"Go 的 Ant Design 桌面组件库（Reims 视觉）" | 对比表上线，定位语出现在 README 首屏 |
| 4 | 在 Fyne 社区投递：awesome-fyne（如有）、Fyne Slack/Discord、r/golang、V2EX/掘金/知乎各发一篇"用 Fyne 做业务工作台"的带图文章 | 至少 2 个社区渠道发布；30 天内 Star 1 → 30+ |
| 5 | 发布脚本/CI：Windows 一键环境检查（Go/gcc/OpenGL）、三平台 CI 矩阵跑测试 + 截图 diff | CI 绿灯；新用户按文档 10 分钟内跑通 showcase |

### 30–60 天：占住"数据密集业务场景"空位

| # | 动作 | 验收指标 |
| --- | --- | --- |
| 6 | 交付 2 个真实工作台模板示例：`examples/workbench`（工单/任务列表 + 详情抽屉 + 筛选表单）与 `examples/mes-board`（设备状态 + 工序任务 + 物料表），全部用现有组件拼装 | 可运行的示例 + 各 4 张截图 |
| 7 | 补齐 README P2 中影响迁移决策的项：ConfigProvider/locale、Flex/Layout、Table 固定列 | 组件总表更新到 70+，CHANGELOG 同步 |
| 8 | 应对 FluidUI：发一篇"同一工作台用 Fyne 默认主题 / fyne-ui-kit 的截图对比"文章；明确"稳定 API + Ant 语义"差异；不主动贬低，只陈述官方自述的实验性限制 | 文章 1 篇；其中截图来自 `cmd/preview` 生成 |
| 9 | 面向 AI-agent：把 `cmd/preview` 封装为 `fyneui shot` 子命令或 make 目标；导出组件清单 JSON（组件名、配置字段、截图路径） | 一条命令产出全量组件截图 + 清单 JSON |

### 60–90 天：从组件库升级为"框架级叙事"

| # | 动作 | 验收指标 |
| --- | --- | --- |
| 10 | 准备 v0.2 → v1.0 路线：公开 semver 承诺草稿、弃用策略、Fyne 主版本升级策略（对照 GPUI Kit 1.0 公告写法） | 发布 STABILITY.md 或 README 章节 |
| 11 | 性能与体积基线：在 README 公布 showcase 启动时间、内存峰值、二进制体积、三平台测试矩阵（与 Fyne 默认主题对照） | 一组可复现基线数字 |
| 12 | 每月竞品雷达：FluidUI 是否脱离 experimental、是否出现中文/业务组件；GPUI Kit 组件增量；Fyne 3.0 动向；GOUI 0.x | 每月一页更新记录（追加到本报告"监测日志"） |

### 监测清单（每月复核）

- FluidUI：版本号 / 是否 GA / 组件目录是否增加业务型控件（表单校验、范围日期、树形选择）
- Wails+Web：Ant Design 生态是否有官方 Go 模板
- Fyne 官方：是否会推出官方高密度组件或主题（如 Fyne 3.0）
- GPUI Kit：组件数、1.x 发布节奏、是否有中文文档与 Ant 风格主题
- GOUI：v0.x → v1 进度、"无 GCC"卖点是否被更多人采用

---

## 8. 风险提示

- **热度差距悬殊**：1 vs 2.4w–3.7w star，短期内不可能靠"功能覆盖"追平，必须靠**单一场景 + 稳定承诺 + 社区分发**占细分。
- **FluidUI 一旦转正**：其 100+ 组件、跨端、免 C 编译器、agent 工具链将直接覆盖我方大部分卖点；我方护城河只剩"Ant 语义 + 中文业务场景 + 稳定 API"，需在 90 天内把这三条做实。
- **Fyne 上游风险**：CGO/OpenGL 门槛与 Fyne 原生主题演进不受我方控制；若 Fyne 3.0 改变主题 API，需预留兼容层预算。
- **数据局限**：第三方内存测试（Zenn, 2026-08）显示 Fyne 峰值内存约 395MB、Wails 约 323MB，仅作量级参考，不同机器/场景不可直接比较；Star/Issue 数随日期变化，引用时请带日期。

---

## 9. 主要来源

- Fyne：https://github.com/fyne-io/fyne ；https://pkg.go.dev/fyne.io/x/fyne ；https://docs.fyne.io/explore/widgets/ ；https://fyne.io/sponsor/ ；https://fyne.io/support
- Wails / FluidUI：https://github.com/wailsapp/wails ；https://wails.io/faq/ ；https://wails.io/blog/wails-v3-released/ ；https://wails.io/blog/wails-v3-2-released/ ；https://wails.io/experimental/fluidui/what-to-expect/
- Gio / Vibrant Gio：https://gioui.org/news/2026-09 ；https://github.com/vibrantgio/components ；https://github.com/vibrantgio/patterns
- GPUI Kit：https://github.com/longbridge/gpui-kit ；https://github.com/longbridge/gpui-kit/releases/tag/v1.0.0 ；https://gpui-kit.com/docs/comparison/
- 其他：https://justinfx.com/2026/11/10/go-gui-five-ways/ ；https://zenn.dev/mizugeeks/articles/1019cf2353d343 ；https://github.com/golang-gui/goui ；https://github.com/Nwflower/Reims-Go
- GitHub 仓库统计：GitHub REST API（2026-12-31 抓取）
