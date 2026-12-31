# 组件总表

本页是 76 个组件与入口的速查索引：分类、构造入口与能力要点。逐个配置字段与方法签名以 [API 参考](API.md) 为准；场景化组合示例见 [使用指南](GUIDE.md)。

> 返回 [README](../README.md) · 主题与字体见 [主题与字体](THEME.md) · 预览见 [截图画廊](screenshots/README.md)

## 组件一览（76 个）

| 分类 | 组件 | 构造 / 入口 | 说明 |
| --- | --- | --- | --- |
| 主题与基础 | Theme / Tokens | `theme.New()` `theme.Light()` `theme.Dark()` `theme.Forced(v)` `theme.TokenFor(v)` | Fyne 主题适配与 Reims 令牌，集中定义在 `theme/tokens.go` |
| 主题与基础 | OverlayHost | `fyneui.NewOverlayHost(base)` | 页内浮层宿主；`ShowModal` / `Confirm` / `Message` / `Notification` / `ShowDrawer` / `ShowPopover` / `ShowPopconfirm` 都挂载在它上面 |
| 主题与基础 | ConfigProvider 与 locale | `NewConfigProvider(ConfigProviderConfig, child)` `SetLocale(locale)` `ActiveLocale()` `LocaleText(key)` | 内置 `zh-CN` / `en-US` 文案包，`Overrides` 覆盖任意文案键；已挂载的 Empty / Table / LogView / TaskPanel / Modal 等默认文案随 locale 即时更新，显式文案不被覆盖 |
| 通用 | Button 按钮 | `NewButton(ButtonConfig)` | Primary/Default/Dashed/Text/Link 及 `ButtonDangerOutline`，支持 `IconName`、danger/loading/disabled/block |
| 通用 | IconButton 图标按钮 | `NewIconButton(IconButtonConfig)` | 透明点击区 + lucide 线性图标，支持 Danger、禁用、动态换图标 |
| 通用 | Icon 图标 | `NewIcon(IconConfig)` `IconResource(name, color)` | 按名取 SVG 图标（`IconSearch` 等常量），按名 + 色缓存资源 |
| 通用 | Typography 排版 | `Title` `Text` `DividerText` `Link` `Code` | 分级标题、次要/语义文字（在 `Col`/`Grid`/`Card` 受限宽度下自动按宽度换行并撑开高度，`HeightForWidth` 供自定义布局协作）、文本链接、代码块 |
| 通用 | Divider 分割线 | `Divider()` `DividerText(s)` | 1px 分隔线 / 带文字分隔线 |
| 通用 | Tag 标签 | `NewTag(TagConfig)` | 6 种预设色、可关闭，关闭按钮使用 lucide X |
| 通用 | Badge 徽标 | `NewBadge(BadgeConfig)` | 实心数字/文本徽标，或 `Soft` 浅底胶囊（可选 `DotBefore` 前置圆点） |
| 布局 | Space / Row / Col / Grid | `Space(h)` `HSpace(w)` `Row(gap, ...)` `Col(gap, ...)` `Grid(cols, gap, ...)` | 4px 栅格布局辅助 |
| 布局 | Flex 弹性布局 | `NewFlex(FlexConfig, items...)` | 水平/垂直主轴、水平自动换行、主轴 `Justify`（Start/Center/End/SpaceBetween/SpaceAround）、交叉轴 `Align`（Stretch/Start/Center/End）、`Gap`/`RowGap`/`ColumnGap`；实现 `HeightForWidth` 可嵌套于 Col/Grid |
| 布局 | 响应式 Grid 与 Layout | `BreakpointWidth` `BreakpointForWidth` `ResponsiveGrid(ResponsiveGridConfig, items...)` `ResponsiveLayout(ResponsiveLayoutConfig, items...)` | 断点 `XS<576 / SM≥576 / MD≥768 / LG≥992 / XL≥1200`；`ResponsiveGrid` 按断点切换列数并向下回退；`ResponsiveLayout` 在 `Wide` / `Narrow` 两套 `fyne.Layout` 间切换（默认阈值 768） |
| 布局 | Splitter 分隔面板 | `NewSplitter(SplitterConfig)` | 水平/垂直分栏、拖动分隔条调整占比、`MinFirst`/`MinSecond` 最小尺寸夹取、悬停/拖动高亮与双向光标、`OnRatioChanged`；`Ratio`/`SetRatio`/`SetPanels`/`Dragging`/`Direction` |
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
| 数据录入 | Calendar 日历 | `NewCalendar(CalendarConfig)` | 固定 276×308 月历（被拉宽时内容区水平居中）、周一开头 6×7 网格、选中蓝底 / 今天蓝描边 / 非本月置灰、`DisabledDate`、上/下月与「今天」按钮、`Value`/`SetValue`/`Month`/`SetMonth`/`PrevMonth`/`NextMonth`/`GoToday` |
| 数据录入 | Tree 树形控件 | `NewTree(TreeConfig)` | 展开/折叠、选中、复选级联与半选、父节点回写、`CheckStrictly` 严格模式、节点搜索（`SetSearch`/`VisibleRowCount`）、`LoadData` 懒加载、禁用节点、`SetNodes`/`ExpandAll`/`CollapseAll`/`SetCheckedKeys` |
| 数据录入 | Upload 上传 | `NewUpload(UploadConfig)` | 点击弹出 Windows 原生「打开文件」选择器（多选 + 扩展名过滤，其他平台回退 Fyne 对话框）、拖放选择（`AttachDrop`/`HandleDrop`）、`AddPath` 添加本地路径并填充 `UploadFile.Path` 与真实大小、`Accept` 扩展名过滤、异步队列与 `Concurrency` 并发、`UploadFunc` 进度回报、取消（`Cancel`）/重试（`Retry`）、`OnUploaded`/`OnFailed`、错误与取消态、`MaxCount`/`MaxSizeMB` |
| 数据显示 | Table 表格 | `NewTable(TableConfig)` | 固定表头、虚拟滚动、列排序（数值/百分比按数值比较，`Column.Sorter` 可自定义）/多选、Tag 单元格、空态；列宽拖拽（`Resizable`/`Width`/`MinWidth`）、列筛选弹层（`Filterable`/`OpenColumnFilter`）、汇总行（`Summary`）、树形数据（`TreeChildrenKey`/`ExpandedKeys`/`DefaultExpandAll`）、单元格编辑（`Editable`/`OpenCellEditor`/`CommitEdit`/`CancelEdit`）；展开行（`ExpandedRowRender`/`RowExpandable`/`ExpandedRowKeys`/`OnRowExpand`）、固定列（`Column.Fixed` Left/Right 贴边且不被压缩）、列宽持久化（`TableKey`/`ColumnWidths`/`WidthStore` + 内置 Memory/File Store） |
| 数据显示 | Avatar 头像 | `NewAvatar(AvatarConfig)` | 首字圆形头像或 `Square` 方形成员瓦片，支持自定义尺寸与配色 |
| 数据显示 | LogView 日志视图 | `NewLogView(LogViewConfig)` | 实时日志：固定行高 24px 虚拟滚动、环形缓冲上限（默认 10 万行，Dropped() 计数）、级别过滤、大小写不敏感搜索、跟随/上翻暂停/回到最新、丢弃提示条、超宽截断省略；Append/AppendLines/SetLines/Clear/SetLevelFilter/SetSearch/SetFollow/Lines/FilteredLines/Export/Dropped |
| 数据显示 | TaskPanel 任务面板 | `NewTaskPanel(TaskPanelConfig)` | 后台任务列表：56px 行、状态徽标、名称/命令、开始时间与耗时（运行中每秒刷新）、停止/重试、选中高亮、空态、窄面板隐藏时间列；`SetTasks`/`RefreshTask`/`Tasks`/`Selected`/`Select`；配合 `TaskRunner`（`NewTaskRunner`）提供并发调度、日志缓冲、取消/进程树强杀与重试 |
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

## API 约定

- 统一 `NewXxx(Config) *Xxx`；`Config` 字段使用与 Ant Design 对齐的命名（`Type`、`Size`、`Status`、`Disabled`、`OnChanged`、`OnTapped`、`IconName`、`Soft` 等）。
- 动态更新通过方法完成：`SetText`、`SetValue`、`SetValues`、`SetRange`、`SetOptions`、`SetDisabled`、`SetLoading`、`SetStatus`、`SetRows`、`SetActive`、`SetError`、`SetChecked`、`SetSelected`、`SetIcon`、`SetItems`、`SetTotal`、`SetCurrent`、`Change`、`Toggle`、`Show`/`Hide`、`Open`/`Close`、`SetDate`/`SetTime`、`ExpandAll`/`CollapseAll`/`SetCheckedKeys`、`AddFile`/`SetProgress`/`Remove`/`Clear`、`SetFiles`、`AddItem`/`RemoveItem`、`Add`/`Remove`。
- 第二批增强 API：Table 的 `SetFilter`/`ClearFilter`/`ClearFilters`/`ActiveFilters`/`OpenColumnFilter`/`CloseColumnFilter`、`Expand`/`Collapse`/`ToggleExpanded`/`ExpandAll`/`CollapseAll`/`SetExpandedKeys`/`ExpandedKeys`、`OpenCellEditor`/`CommitEdit`/`CancelEdit`；Tree 的 `SetSearch`/`SearchKeyword`/`ClearSearch`/`VisibleRowCount`/`SetNodes`；Upload 的 `Cancel`/`Retry`/`HandleDrop`/`AttachDrop`；Select 与 AutoComplete 支持方向键/回车/Esc 键盘操作，FormList 增删行自动重排外层容器。
- 第三批新增组件 API：Rate（`Value`/`SetValue`/`Clear`/`SetDisabled`）、Mentions（`Text`/`Value`/`SetText`/`SetValue`/`SetOptions`/`SetDisabled`/`Open`/`Close`/`PopupOpen`）、Transfer（`TargetKeys`/`SetTargetKeys`/`SetDataSource`/`CheckKeys`/`MoveRight`/`MoveLeft`/`OnChanged`）、Watermark（`Text`/`SetText`/`SetContent`/`SetOpacity`）、QRCode（`Text`/`SetText`/`SetLevel`/`SetSize`）。
- 第四批新增组件 API：ColorPicker（`Value`/`SetValue`/`SetDisabled`/`Open`/`Close`/`PopupOpen`/`OnChanged`）、Calendar（`Value`/`SetValue`/`Month`/`SetMonth`/`PrevMonth`/`NextMonth`/`GoToday`/`SetDisabledDate`/`OnChanged`）、Carousel（`CurrentIndex`/`Len`/`SetIndex`/`Next`/`Prev`/`SetItems`/`SetAutoplay`/`StopAutoplay`）、Anchor（`Active`/`SetActive`/`SetItems`/`OnSelect`/`OnChange`）、Image（`SetResource`/`SetFile`/`SetImage`/`SetSize`/`SetFit`/`SetAlt`/`OpenPreview`/`ClosePreview`/`PreviewOpen`）、FloatButton（`SetIcon`/`SetText`/`SetBadge`/`SetDisabled`）、Tour（`Open`/`Close`/`Next`/`Prev`/`Current`/`Len`/`PopupOpen`/`SetSteps`/`OnChange`/`OnFinish`/`OnClose`）。
- 脚本控制台能力 API：LogView（`Append`/`AppendLines`/`SetLines`/`Clear`/`SetLevelFilter`/`SetSearch`/`SetFollow`/`Lines`/`FilteredLines`/`Dropped`/`Export`）、TaskRunner（`NewTaskRunner`/`Run`/`Tasks`/`MaxConcurrent`/`StopAll`；Task：`Stop`/`Retry`/`Done`/`Lines`/`LineCount`/`Dropped`/`ExitCode`/`ErrorMessage`/`ForceKilled`）、TaskPanel（`NewTaskPanel`/`SetTasks`/`RefreshTask`/`Tasks`/`Selected`/`Select`）。
- 第五批（P2 剩余）新增 API：Flex（`NewFlex`；`FlexConfig`/`FlexDirection`/`FlexAlign`/`FlexJustify`）、响应式（`BreakpointWidth`/`BreakpointForWidth`/`ResponsiveGrid`/`ResponsiveLayout`）、Splitter（`NewSplitter`/`Ratio`/`SetRatio`/`SetPanels`/`Dragging`/`Direction`）、ConfigProvider（`NewConfigProvider`/`Locale`/`Text`/`SetLocale`/`SetOverride`/`ClearOverride`/`SetChild`/`Child`、`ActiveLocale`/`LocaleText`/`SetLocale` 与 `LocaleKey*` 常量）；Table（`ExpandRow`/`CollapseRow`/`ToggleRowExpanded`/`IsRowExpanded`/`SetExpandedRowKeys`/`ExpandedRowKeys`、`Column.Fixed`、`ColumnWidths`/`SetColumnWidths`/`SetColumnWidth`/`ResetColumnWidths`、`NewMemoryColumnWidthStore`/`NewFileColumnWidthStore`）。
- 需要回调或交互的组件实现 `fyne.Tappable` / `desktop.Hoverable` / `desktop.Keyable` / `fyne.Draggable`。
- 颜色不直接使用 `color.NRGBA` 字面量，统一取 `theme.Token` 或 `theme/paletteCurrent`；图标通过 `IconResource(name, color)` 动态取当前主题色。
- 浮层宿主 `OverlayHost` 额外提供 `ModalCount()` / `CloseModals()` / `NotificationCount()` / `CloseNotifications()` / `DrawerCount()` / `CloseDrawers()` / `PopoverCount()` / `ClosePopovers()`，便于测试与路由切换时统一收起。
