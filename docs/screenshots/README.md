# 截图画廊

全部截图由 `go run ./cmd/preview -out docs/screenshots`（`cmd/preview`，基于 Fyne 测试驱动离屏渲染）生成（`console-console-light.png` 由 `examples/console` 测试生成），分辨率 1280×800，共 69 张，无需真实显示器即可重新生成；单张可用 `-only <名称>` 刷新。

> 返回 [README](../../README.md) · 按场景使用的代码片段见 [使用指南](../GUIDE.md) · 组件索引见 [组件总表](../COMPONENTS.md)

## 项目工作台

Showcase 重做为完整的「项目工作台」：一体化标题栏（品牌标 + 命令式搜索 + 主题切换）、侧栏导航、任务看板、任务列表、里程碑、成员、设置、右下角轻提示与模态对话框。

### 任务看板（浅色）

![任务看板 · 浅色](kanban-light.png)

### 任务看板（深色）

![任务看板 · 深色](kanban-dark.png)

### 任务列表（浅色）

Segmented 状态筛选 + 搜索框 + 自绘表格卡（状态/优先级为浅底胶囊徽标，操作列 lucide 图标按钮），底部真实分页（每页 8 条）。

![任务列表 · 浅色](tasks-light.png)

### 任务列表（深色）

![任务列表 · 深色](tasks-dark.png)

### 里程碑

![里程碑](milestones-light.png)

### 成员

![成员](members-light.png)

### 设置（浅色）

主题模式 Segmented、看板显示已完成列 Switch、导出 JSON 与清空确认。

![设置 · 浅色](settings-light.png)

### 设置（深色）

![设置 · 深色](settings-dark.png)

## 对话框与轻提示

### 新建任务对话框

480px 宽，带描述文字、表单校验、优先级 Segmented。

![新建任务对话框](newtask-modal-light.png)

### 删除确认框

420px 宽，危险主按钮。

![删除确认框](delete-confirm-light.png)

### 轻提示（深色）

右下角 toast，44px 高，lucide 状态图标。

![轻提示 · 深色](message-dark.png)

### 通知提醒

右上角通知堆叠：状态图标、标题、自动折行描述、操作文本与关闭按钮。

![通知提醒](notification-light.png)

## 组件库页面

### 组件总览（浅色）

![组件总览 · 浅色](overview-light.png)

### 组件总览（深色）

![组件总览 · 深色](overview-dark.png)

### 按钮与标签

![按钮与标签](basic-light.png)

### 提示与进度

![提示与进度](notice-light.png)

### 输入与选择

![输入与选择](input-light.png)

日期与时间选择（滚动到页面下方）：

![日期与时间](input-datetime-light.png)

DatePicker 日历弹层（触发框靠近底部时自动向上翻转）：

![日期选择器](datepicker-open.png)

TimePicker 时/分双列弹层：

![时间选择器](timepicker-open.png)

### 开关与表单

![开关与表单](form-light.png)

### 数据展示（卡片 + 可排序多选表格）

支持列筛选弹层、列宽拖拽、双击进度编辑与汇总行（表头筛选图标、列右边缘拖拽手柄）。

![数据展示](data-light.png)

点击「状态」列筛选图标打开多选弹层：

![数据展示 · 列筛选](data-filter-open.png)

### 反馈与浮层（对话框）

![反馈与浮层 · 对话框](feedback-modal-light.png)

### 反馈与浮层（Drawer / Popconfirm / Popover）

![抽屉 Drawer](drawer-light.png)

![气泡确认 Popconfirm](popconfirm-light.png)

![气泡卡片 Popover](popover-light.png)

### 导航与页面

![导航与页面](nav-light.png)

### 展示与导航（浅色）

面包屑、步骤条、描述列表、统计数值与环形进度。

![展示与导航 · 浅色](advanced-light.png)

### 展示与导航（深色）

![展示与导航 · 深色](advanced-dark.png)

### 展示与导航（滚动后）

骨架屏、折叠面板、分页与文字提示。

![展示与导航 · 滚动后](advanced-collect-light.png)

### 树形控件 Tree

展开 / 折叠、选中、复选级联与禁用节点。

![树形控件](advanced-tree-light.png)

### 上传 Upload

点击上传区选择文件、文件列表、上传进度与错误提示。

![上传 Upload](advanced-upload-light.png)

### 列表 List

头像、描述、元信息、右侧附加标签与禁用行。

![列表 List](advanced-list-light.png)

### 时间轴 Timeline

状态圆点、连线、时间与自动折行描述。

![时间轴 Timeline](advanced-timeline-light.png)

### 结果页 Result

状态图标、标题、副标题与操作区。

![结果页 Result](advanced-result-light.png)

## 选择增强与表单（第一批 Ant Design 对齐能力）

新增 Select 多选/搜索/清空、AutoComplete、Cascader、TreeSelect、DatePicker 月份/年份/禁用日期、RangePicker 日期范围，以及 Form 横排/内联布局与 FormList 动态增删行。

### 页面总览（浅色）

![选择增强与表单 · 浅色](pickers-light.png)

### 页面总览（深色）

![选择增强与表单 · 深色](pickers-dark.png)

### 滚动到表单与动态列表

横向表单、内联自动换行表单与 FormList 动态行。

![选择增强与表单 · 底部](pickers-bottom-light.png)

### 多选搜索 Select

已选值以 Tag 展示（`MaxTagCount=2` 折叠为 `+N`），支持搜索过滤、再次点击取消、清空按钮。

![多选搜索 Select](select-open.png)

### AutoComplete 自动完成

输入关键字实时过滤候选，点击候选项回填并触发 `OnSelected`。

![AutoComplete 自动完成](autocomplete-open.png)

### Cascader 级联选择

多列面板逐级展开，叶子节点提交完整路径，支持 `ChangeOnSelect` 点击即选。

![Cascader 级联选择](cascader-open.png)

### TreeSelect 树选择

弹层复用 Tree，支持单选、多选复选与确认；单选点击节点即提交。

![TreeSelect 树选择](treeselect-open.png)

### DatePicker 月份 / 年份模式

`Mode: "month"` 显示 12 个月面板，`Mode: "year"` 显示十年段并支持翻页；`DisabledDate` 可同时禁用日期、月份或年份。

![DatePicker 月份模式](monthpicker-open.png)

### RangePicker 日期范围

两次点击选择范围，反向点击自动排序，区间以浅蓝底高亮。

![RangePicker 日期范围](rangepicker-open.png)

### 文字提示 Tooltip

![文字提示](tooltip-light.png)

## 高级表格与树（第二批 Ant Design 对齐能力）

树形 Table（层级缩进、展开折叠、列筛选、列宽拖拽、单元格编辑、汇总行）、Tree 半选/父节点回写/严格模式/搜索/懒加载、Upload 异步队列/并发/取消/重试/拖放，以及 Select 与 AutoComplete 的键盘导航、弹层高度自适应与 FormList 增删重排。

### 页面总览（浅色）

![高级表格与树 · 浅色](tablepro-light.png)

### 页面总览（深色）

![高级表格与树 · 深色](tablepro-dark.png)

### 列筛选弹层

点击表头筛选图标打开多选面板，勾选值后表格实时过滤，汇总行按过滤结果重算。

![高级表格与树 · 列筛选](tablepro-filter-open.png)

## 协作与展示（第三批 Ant Design 对齐能力）

Rate 评分（半星 / 清除 / 禁用）、Mentions 提及（@ 触发、键盘选择、过滤）、Transfer 穿梭框（搜索 / 全选 / 移动）、Watermark 水印（旋转平铺）、QRCode 二维码（本地生成、L/M/Q/H 容错）。

### 页面总览（浅色）

![协作与展示 · 浅色](more-light.png)

### 页面总览（深色）

![协作与展示 · 深色](more-dark.png)

### Mentions 提及候选

输入 `@` 触发候选，`↑/↓` 切换、`Enter` 插入、`Esc` 关闭。

![Mentions 提及](mentions-open.png)

### Transfer 穿梭框勾选

勾选源列表后 `→` 启用，支持搜索与表头全选。

![Transfer 穿梭框](transfer-selected.png)

### 水印与二维码

滚动到页面底部：Watermark 覆盖周报卡片，QRCode 本地绘制。

![水印与二维码](more-bottom-light.png)

## 引导与媒体（第四批 Ant Design 对齐能力）

ColorPicker 颜色选择、Calendar 日历、Carousel 走马灯、Anchor 锚点、Image 图片预览、FloatButton 悬浮按钮与 Tour 漫游引导。

### 页面总览（浅色）

颜色选择与日历：触发框、16 色预设 + 十六进制面板，周一开头的 6 行月历与禁用日期。

![引导与媒体 · 浅色](extra-light.png)

### 页面总览（深色）

![引导与媒体 · 深色](extra-dark.png)

### ColorPicker 颜色面板

8 列预设色板、当前色勾选、十六进制输入与清空。

![ColorPicker 颜色面板](colorpicker-open.png)

### Carousel / Anchor / Image

轮播支持箭头、指示点与循环切换；锚点带当前指示条；图片支持占位、悬停蒙层与预览。

![走马灯 · 锚点 · 图片](extra-carousel-light.png)

### FloatButton 与 Tour

圆形 / 胶囊悬浮按钮（角标、红点、禁用态）与锚定目标控件的分步引导气泡。

![悬浮按钮与漫游引导](extra-bottom-light.png)

### Image 全屏预览

点击图片打开全屏预览，点击任意位置或右上角关闭。

![Image 全屏预览](image-preview.png)

### Tour 漫游引导

气泡自动锚定目标按钮并显示步骤进度（1 / 2），提供上一步 / 下一步 / 完成。

![Tour 漫游引导](tour-open.png)

`docs/screenshots/` 目录共 69 张，除 `console-console-light.png` 由 `examples/console` 测试生成外，其余由 `cmd/preview` 重新生成。

## 日志与脚本控制台

### 脚本控制台示例（浅色）

`examples/console` 接入 `TaskRunner` + `TaskPanel` + `LogView`：选择脚本、填参数与工作目录后运行，任务列表展示成功/失败/运行中状态与停止/重试操作，选中任务联动结果区（状态、退出码、耗时、输出行数）与实时日志，支持级别过滤、关键字搜索、跟随开关、复制与导出。该图由 `EXAMPLE_SCREENSHOT=docs/screenshots/console-console-light.png go test ./examples/console -run TestConsoleRenders -count=1` 重新生成。

![脚本控制台示例 · 浅色](console-console-light.png)

### 脚本控制台（浅色 / 深色）

Showcase「脚本控制台」页：`TaskPanel` 演示运行中 / 失败 / 成功 / 已取消 / 等待中五种状态，选中任务联动 `LogView` 实时日志；下方展示级别过滤、关键字搜索与上拉暂停 / 缓冲上限丢弃提示。

![脚本控制台 · 浅色](console-light.png)

![脚本控制台 · 深色](console-dark.png)

### 脚本控制台 · 状态区（浅色）

滚动到页面下方：「级别过滤与搜索」预置警告级别 + `retry` 关键字；「上拉暂停与缓冲上限」暂停跟随并显示丢弃提示条与「回到最新」按钮。

![脚本控制台 · 状态区](console-states-light.png)

## 布局与国际化（P2 剩余）

第五批 Ant Design 对齐能力：Flex 弹性布局、响应式 Grid / Layout、Splitter 分隔面板、ConfigProvider / locale 国际化，以及 Table 展开行、左右固定列与列宽持久化（Showcase 第 15 个组件页「布局与国际化」）。

### 页面总览（浅色）

Flex 自动换行、响应式栅格、Splitter 左右分栏。

![布局与国际化 · 浅色](layout-light.png)

### 页面总览（深色）

![布局与国际化 · 深色](layout-dark.png)

### ConfigProvider 与 locale 切换

`ConfigProvider` 激活 en-US 后，已挂载的 Empty / Table 空态默认文案即时切换为 `No data`，静态页面说明保持原样。

![布局与国际化 · English](layout-en-light.png)

### Table 展开行 · 固定列 · 列宽持久化

520px 窄表格：左侧「任务」列固定 136px、右侧「操作」列固定 76px 贴边不被压缩；行 `t1` 展开独立详情行，拖拽或 `SetColumnWidth` 后按 `TableKey` 写入 `MemoryColumnWidthStore`。

![布局与国际化 · Table 增强](layout-table-light.png)