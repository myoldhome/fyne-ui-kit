package showcase

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
)

func pageFrame(title, desc string, sections ...fyne.CanvasObject) fyne.CanvasObject {
	items := []fyne.CanvasObject{pageHead(nil, title)}
	if desc != "" {
		items = append(items, fyneui.Text(desc, fyneui.TextSecondary))
	}
	items = append(items, sections...)
	return pageWrap(920, fyneui.Col(12, items...))
}

func field(label string, control fyne.CanvasObject) fyne.CanvasObject {
	return fyneui.Col(6, fyneui.Text(label, fyneui.TextSecondary), control)
}

// ── 组件总览 ────────────────────────────────────────────────────────

func buildOverview(a *App) fyne.CanvasObject {
	tokens := fyneui.Col(12,
		fyneui.Grid(2, 16,
			fyneui.Col(6,
				fyneui.Text("语义色", fyneui.TextSecondary),
				fyneui.Row(8,
					fyneui.NewTag(fyneui.TagConfig{Text: "系统蓝", Preset: fyneui.PresetBlue}),
					fyneui.NewTag(fyneui.TagConfig{Text: "成功", Preset: fyneui.PresetGreen}),
					fyneui.NewTag(fyneui.TagConfig{Text: "警告", Preset: fyneui.PresetOrange}),
					fyneui.NewTag(fyneui.TagConfig{Text: "错误", Preset: fyneui.PresetRed}),
					fyneui.NewTag(fyneui.TagConfig{Text: "中性", Preset: fyneui.PresetGray}),
				),
			),
			fyneui.Col(6,
				fyneui.Text("栅格与圆角", fyneui.TextSecondary),
				fyneui.Text("间距 4 / 8 / 12 / 16 / 24 / 32 · 圆角 6 / 8 / 12 / 16", fyneui.TextSecondary),
			),
		),
		fyneui.Divider(),
		fyneui.Title("标题 24 · 页面主标题", 2),
		fyneui.Text("正文 13 · 用于表格、表单与说明文字，保持桌面工具的信息密度。", fyneui.TextDefault),
	)

	preview := fyneui.Col(12,
		fyneui.Row(8,
			fyneui.NewButton(fyneui.ButtonConfig{Text: "主按钮", Type: fyneui.ButtonPrimary}),
			fyneui.NewButton(fyneui.ButtonConfig{Text: "默认按钮", Type: fyneui.ButtonDefault}),
			fyneui.NewButton(fyneui.ButtonConfig{Text: "虚线按钮", Type: fyneui.ButtonDashed}),
			fyneui.NewButton(fyneui.ButtonConfig{Text: "文字按钮", Type: fyneui.ButtonText}),
		),
		fyneui.Row(10,
			fyneui.NewTag(fyneui.TagConfig{Text: "进行中", Preset: fyneui.PresetBlue}),
			fyneui.NewBadge(fyneui.BadgeConfig{Text: "8"}),
			fyneui.NewBadge(fyneui.BadgeConfig{Text: "新", Preset: fyneui.PresetBlue}),
			fyneui.NewSwitch(fyneui.SwitchConfig{Checked: true}),
			fyneui.Text("68% 已完成 · 3 个任务进行中", fyneui.TextSecondary),
		),
		fyneui.NewProgress(fyneui.ProgressConfig{Value: 68, ShowText: true, Height: 6}),
	)

	cats := fyneui.Grid(3, 12,
		fyneui.NewCard(fyneui.CardConfig{Title: "通用与布局", Content: fyneui.Col(6,
			fyneui.Text("Button · IconButton · Icon", fyneui.TextSecondary),
			fyneui.Text("Tag · Badge · Typography · Divider", fyneui.TextSecondary),
			fyneui.Text("Card · Tooltip · List · Timeline", fyneui.TextSecondary),
			fyneui.Text("Result · FloatButton · Anchor · Tour", fyneui.TextSecondary),
		)}),
		fyneui.NewCard(fyneui.CardConfig{Title: "表单与导航", Content: fyneui.Col(6,
			fyneui.Text("Input · SearchBox · Select · AutoComplete", fyneui.TextSecondary),
			fyneui.Text("Cascader · TreeSelect · DatePicker", fyneui.TextSecondary),
			fyneui.Text("RangePicker · TimePicker · Segmented", fyneui.TextSecondary),
			fyneui.Text("Switch · Slider · Form · FormList", fyneui.TextSecondary),
			fyneui.Text("Upload · Tree · Transfer · Mentions", fyneui.TextSecondary),
			fyneui.Text("Rate · ColorPicker · Calendar", fyneui.TextSecondary),
			fyneui.Text("Breadcrumb · Steps · Collapse · Pagination", fyneui.TextSecondary),
		)}),
		fyneui.NewCard(fyneui.CardConfig{Title: "数据与反馈", Content: fyneui.Col(6,
			fyneui.Text("Table · Avatar · Progress · Empty", fyneui.TextSecondary),
			fyneui.Text("Descriptions · Statistic · Skeleton", fyneui.TextSecondary),
			fyneui.Text("CircleProgress · QRCode · Watermark", fyneui.TextSecondary),
			fyneui.Text("Carousel · Image", fyneui.TextSecondary),
			fyneui.Text("Modal · Drawer · Message · Notification", fyneui.TextSecondary),
			fyneui.Text("Popconfirm · Popover · Tabs", fyneui.TextSecondary),
			fyneui.Text("Menu · Dropdown", fyneui.TextSecondary),
		)}),
	)

	return pageFrame("组件总览",
		"Reims 令牌驱动的 Fyne 桌面组件库：统一的新拟真克制配色、4px 栅格与桌面工具信息密度。",
		section("设计令牌", "theme.Token", tokens),
		section("快速预览", "组合示例", preview),
		section("组件分类", "70 个组件", cats),
	)
}

// ── 按钮与标签 ──────────────────────────────────────────────────────

func buildBasic(a *App) fyne.CanvasObject {
	variants := fyneui.Row(8,
		fyneui.NewButton(fyneui.ButtonConfig{Text: "主按钮", Type: fyneui.ButtonPrimary}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "默认按钮", Type: fyneui.ButtonDefault}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "虚线按钮", Type: fyneui.ButtonDashed}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "文字按钮", Type: fyneui.ButtonText}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "链接按钮", Type: fyneui.ButtonLink}),
	)
	sizes := fyneui.Row(8,
		fyneui.NewButton(fyneui.ButtonConfig{Text: "小按钮", Type: fyneui.ButtonDefault, Size: fyneui.SizeSmall}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "中按钮", Type: fyneui.ButtonDefault, Size: fyneui.SizeMiddle}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "大按钮", Type: fyneui.ButtonDefault, Size: fyneui.SizeLarge}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "加载中", Type: fyneui.ButtonPrimary, Loading: true}),
	)
	states := fyneui.Row(8,
		fyneui.NewButton(fyneui.ButtonConfig{Text: "危险按钮", Type: fyneui.ButtonPrimary, Danger: true}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "危险默认", Type: fyneui.ButtonDefault, Danger: true}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "禁用按钮", Type: fyneui.ButtonPrimary, Disabled: true}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "禁用默认", Type: fyneui.ButtonDefault, Disabled: true}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "禁用虚线", Type: fyneui.ButtonDashed, Disabled: true}),
	)
	buttons := fyneui.Col(12, variants, sizes, states)

	tags := fyneui.Col(14,
		fyneui.Row(8,
			fyneui.NewTag(fyneui.TagConfig{Text: "默认", Preset: fyneui.PresetDefault}),
			fyneui.NewTag(fyneui.TagConfig{Text: "系统蓝", Preset: fyneui.PresetBlue}),
			fyneui.NewTag(fyneui.TagConfig{Text: "成功", Preset: fyneui.PresetGreen}),
			fyneui.NewTag(fyneui.TagConfig{Text: "警告", Preset: fyneui.PresetOrange}),
			fyneui.NewTag(fyneui.TagConfig{Text: "危险", Preset: fyneui.PresetRed}),
			fyneui.NewTag(fyneui.TagConfig{Text: "中性", Preset: fyneui.PresetGray}),
			fyneui.NewTag(fyneui.TagConfig{Text: "可关闭", Preset: fyneui.PresetBlue, Closable: true, OnClose: func() {
				a.host.Message(fyneui.MessageConfig{Text: "标签已关闭（演示）"})
			}}),
		),
		fyneui.Row(12,
			fyneui.NewBadge(fyneui.BadgeConfig{Text: "5"}),
			fyneui.NewBadge(fyneui.BadgeConfig{Text: "12", Preset: fyneui.PresetBlue}),
			fyneui.NewBadge(fyneui.BadgeConfig{Text: "新", Preset: fyneui.PresetGreen}),
			fyneui.NewBadge(fyneui.BadgeConfig{Text: "99+", Preset: fyneui.PresetOrange}),
			fyneui.NewBadge(fyneui.BadgeConfig{Dot: true}),
			fyneui.NewBadge(fyneui.BadgeConfig{Dot: true, Preset: fyneui.PresetGreen}),
			fyneui.Text("徽标 Badge：计数 / 圆点", fyneui.TextSecondary),
		),
	)

	return pageFrame("按钮与标签", "按钮、标签、徽标等基础展示组件。",
		section("按钮 Button", "类型 / 尺寸 / 状态", buttons),
		section("标签与徽标", "Tag / Badge", tags),
	)
}

// ── 提示与进度 ──────────────────────────────────────────────────────

func buildNotice(a *App) fyne.CanvasObject {
	alerts := fyneui.Grid(2, 12,
		fyneui.NewAlert(fyneui.AlertConfig{Type: fyneui.StatusInfo, Title: "提示", Description: "系统将在今晚 23:00 进行例行维护，请提前保存工作。"}),
		fyneui.NewAlert(fyneui.AlertConfig{Type: fyneui.StatusSuccess, Title: "提交成功", Description: "项目配置已保存并生效。"}),
		fyneui.NewAlert(fyneui.AlertConfig{Type: fyneui.StatusWarning, Title: "库存预警", Description: "原料 A-102 库存低于安全线，请及时补货。", Closable: true}),
		fyneui.NewAlert(fyneui.AlertConfig{Type: fyneui.StatusError, Title: "同步失败", Description: "无法连接 MES 网关，请检查网络。", Closable: true, OnClose: func() {
			a.host.Message(fyneui.MessageConfig{Text: "已关闭错误提示"})
		}}),
	)

	progressCol := fyneui.Col(10,
		fyneui.NewProgress(fyneui.ProgressConfig{Value: 42, ShowText: true}),
		fyneui.NewProgress(fyneui.ProgressConfig{Value: 78, ShowText: true, Status: fyneui.StatusSuccess}),
		fyneui.NewProgress(fyneui.ProgressConfig{Value: 64, ShowText: true, Status: fyneui.StatusWarning}),
		fyneui.NewProgress(fyneui.ProgressConfig{Value: 100, ShowText: true, Status: fyneui.StatusError}),
	)
	loading := fyneui.Row(16,
		fyneui.NewSpin(),
		fyneui.Text("加载中…", fyneui.TextSecondary),
	)
	empty := fyneui.NewEmpty(fyneui.EmptyConfig{Text: "暂无任务", Detail: "新建项目后，任务会显示在这里"})
	progress := fyneui.Row(24,
		newBoxSize(460, 0, fyneui.Col(10, progressCol, loading)),
		empty,
	)

	return pageFrame("提示与进度", "警告提示、进度条、加载指示器与空状态。",
		section("警告提示 Alert", "4 种语义状态", alerts),
		section("进度、加载与空状态", "Progress / Spin / Empty", progress),
	)
}

// ── 输入与选择 ──────────────────────────────────────────────────────

func buildInput(a *App) fyne.CanvasObject {
	inputs := fyneui.Grid(2, 16,
		field("默认输入框", fyneui.NewInput(fyneui.InputConfig{Placeholder: "请输入项目名称"})),
		field("错误状态", fyneui.NewInput(fyneui.InputConfig{Text: "MES-2026-0X", Status: fyneui.StatusError})),
		field("密码框", fyneui.NewInput(fyneui.InputConfig{Placeholder: "请输入密码", Password: true})),
		field("禁用状态", fyneui.NewInput(fyneui.InputConfig{Text: "只读内容", Disabled: true})),
		field("可清除输入框", fyneui.NewInput(fyneui.InputConfig{Text: "可一键清空", AllowClear: true})),
		field("多行文本域", fyneui.NewInput(fyneui.InputConfig{Placeholder: "请输入补充说明…", Multiline: true})),
	)

	numbers := fyneui.Grid(2, 16,
		field("整数步进", fyneui.NewInputNumber(fyneui.InputNumberConfig{Value: 128, Min: 0, Max: 999, Step: 1})),
		field("小数精度", fyneui.NewInputNumber(fyneui.InputNumberConfig{Value: 12.5, Min: 0, Max: 100, Step: 0.5, Precision: 1})),
		field("下拉选择器", fyneui.NewSelect(fyneui.SelectConfig{
			Options: []fyneui.SelectOption{
				{Label: "进行中", Value: "doing"},
				{Label: "已完成", Value: "done"},
				{Label: "已暂停", Value: "paused"},
				{Label: "已归档", Value: "archived", Disabled: true},
			},
			Value: "doing",
		})),
		field("禁用选择器", fyneui.NewSelect(fyneui.SelectConfig{
			Options:  []fyneui.SelectOption{{Label: "只读选项", Value: "ro"}},
			Value:    "ro",
			Disabled: true,
		})),
	)

	datePicker := fyneui.NewDatePicker(fyneui.DatePickerConfig{
		Value: time.Date(2026, 12, 30, 0, 0, 0, 0, time.Local),
	})
	timePicker := fyneui.NewTimePicker(fyneui.TimePickerConfig{
		Value: time.Date(2026, 12, 30, 10, 30, 0, 0, time.Local),
	})
	a.datePickerDemo = datePicker
	a.timePickerDemo = timePicker
	dates := fyneui.Grid(2, 16,
		field("日期选择", datePicker),
		field("时间选择", timePicker),
		field("禁用日期", fyneui.NewDatePicker(fyneui.DatePickerConfig{
			Value:    time.Date(2026, 12, 30, 0, 0, 0, 0, time.Local),
			Disabled: true,
		})),
		field("分钟步长 15", fyneui.NewTimePicker(fyneui.TimePickerConfig{
			Value:      time.Date(2026, 12, 30, 9, 0, 0, 0, time.Local),
			MinuteStep: 15,
		})),
	)

	return pageFrame("输入与选择", "输入框、数字输入、选择器与日期时间选择。",
		section("输入框 Input", "状态与形态", inputs),
		section("数字与选择", "InputNumber / Select", numbers),
		section("日期与时间", "DatePicker / TimePicker", dates),
	)
}

// ── 开关与表单 ──────────────────────────────────────────────────────

func buildForm(a *App) fyne.CanvasObject {
	sw2 := fyneui.NewSwitch(fyneui.SwitchConfig{Disabled: true})
	toggles := fyneui.Col(14,
		fyneui.Row(24,
			fyneui.Row(8, fyneui.NewSwitch(fyneui.SwitchConfig{Checked: true}), fyneui.Text("开启", fyneui.TextSecondary)),
			fyneui.Row(8, fyneui.NewSwitch(fyneui.SwitchConfig{}), fyneui.Text("关闭", fyneui.TextSecondary)),
			fyneui.Row(8, sw2, fyneui.Text("禁用", fyneui.TextSecondary)),
		),
		fyneui.Row(24,
			fyneui.NewCheckbox(fyneui.CheckboxConfig{Text: "已勾选", Checked: true}),
			fyneui.NewCheckbox(fyneui.CheckboxConfig{Text: "未勾选"}),
			fyneui.NewCheckbox(fyneui.CheckboxConfig{Text: "禁用", Disabled: true}),
		),
		fyneui.NewRadio(fyneui.RadioConfig{Options: []string{"按周", "按月", "按季度"}, Selected: "按月", Horizontal: true}),
		fyneui.NewSlider(fyneui.SliderConfig{Min: 0, Max: 100, Value: 60, Step: 5}),
		fyneui.Divider(),
		fyneui.Text("强调色统一为系统蓝，禁用态降为中性灰。", fyneui.TextSecondary),
	)

	nameIn := fyneui.NewInput(fyneui.InputConfig{Placeholder: "请输入项目名称", AllowClear: true})
	ownerSel := fyneui.NewSelect(fyneui.SelectConfig{
		Placeholder: "请选择负责人",
		Options: []fyneui.SelectOption{
			{Label: "林工", Value: "lin"},
			{Label: "陈工", Value: "chen"},
			{Label: "王工", Value: "wang"},
		},
	})
	budgetIn := fyneui.NewInputNumber(fyneui.InputNumberConfig{Value: 20, Min: 0, Max: 500, Step: 5})
	noteIn := fyneui.NewInput(fyneui.InputConfig{Placeholder: "可选：补充项目范围与里程碑", Multiline: true})
	form := fyneui.NewForm(
		fyneui.FormItem{Label: "项目名称", Required: true, Control: nameIn, Help: "2–20 个字符", Validate: func() error {
			if len([]rune(nameIn.Text())) < 2 {
				return fmt.Errorf("项目名称至少 2 个字符")
			}
			return nil
		}},
		fyneui.FormItem{Label: "负责人", Required: true, Control: ownerSel, Validate: func() error {
			if ownerSel.Selected() == "" {
				return fmt.Errorf("请选择项目负责人")
			}
			return nil
		}},
		fyneui.FormItem{Label: "预算（万元）", Required: true, Control: budgetIn, Validate: func() error {
			if budgetIn.Value() <= 0 {
				return fmt.Errorf("预算必须大于 0")
			}
			return nil
		}},
		fyneui.FormItem{Label: "备注", Control: noteIn, Help: "最多 200 字"},
	)
	submit := fyneui.NewButton(fyneui.ButtonConfig{Text: "提交表单", Type: fyneui.ButtonPrimary, OnTapped: func() {
		if form.Validate() {
			a.host.Message(fyneui.MessageConfig{Text: "校验通过，表单已提交", Type: fyneui.StatusSuccess})
		} else {
			a.host.Message(fyneui.MessageConfig{Text: "请先修正表单中的错误", Type: fyneui.StatusError})
		}
	}})
	reset := fyneui.NewButton(fyneui.ButtonConfig{Text: "重置", Type: fyneui.ButtonDefault, OnTapped: func() {
		nameIn.SetText("")
		ownerSel.SetValue("")
		budgetIn.SetValue(0)
		noteIn.SetText("")
		for i := 0; i < 4; i++ {
			form.SetError(i, "")
		}
	}})
	formBox := fyneui.Col(12, form, fyneui.Row(8, submit, reset))

	return pageFrame("开关与表单", "开关、复选/单选、滑块与带校验的表单。",
		fyneui.Row(16,
			newBoxSize(440, 504, section("开关与选择", "Switch / Checkbox / Radio / Slider", toggles)),
			newBoxSize(440, 504, section("表单示例 Form", "校验与提交", formBox)),
		),
	)
}

// ── 数据展示 ────────────────────────────────────────────────────────

func buildData(a *App) fyne.CanvasObject {
	cardA := fyneui.NewCard(fyneui.CardConfig{
		Title: "项目概览",
		Extra: "今天",
		Content: fyneui.Col(10,
			fyneui.Text("MES 二期实施", fyneui.TextDefault),
			fyneui.Text("覆盖 3 条产线，当前联调中。", fyneui.TextSecondary),
			fyneui.NewProgress(fyneui.ProgressConfig{Value: 62, ShowText: true, Height: 4}),
		),
	})
	cardB := fyneui.NewCard(fyneui.CardConfig{
		Title: "最近活动",
		Extra: "3 条",
		Content: fyneui.Col(8,
			fyneui.Text("林工 更新了工序任务单", fyneui.TextSecondary),
			fyneui.Text("陈工 提交了领料申请", fyneui.TextSecondary),
			fyneui.Text("系统 完成夜间数据同步", fyneui.TextSecondary),
		),
	})
	cardC := fyneui.NewCard(fyneui.CardConfig{
		Title: "快捷操作",
		Extra: "Card",
		Content: fyneui.Col(10,
			fyneui.Row(8,
				fyneui.NewButton(fyneui.ButtonConfig{Text: "新建任务", Type: fyneui.ButtonPrimary, Size: fyneui.SizeSmall, OnTapped: func() { a.SetPage("feedback") }}),
				fyneui.NewButton(fyneui.ButtonConfig{Text: "查看报表", Type: fyneui.ButtonDefault, Size: fyneui.SizeSmall}),
			),
			fyneui.Text("卡片支持标题、辅助文字与任意内容。", fyneui.TextSecondary),
		),
	})
	cards := fyneui.Grid(3, 12, cardA, cardB, cardC)

	presetOf := func(s string) fyneui.Preset {
		switch s {
		case "进行中":
			return fyneui.PresetBlue
		case "已完成":
			return fyneui.PresetGreen
		case "风险":
			return fyneui.PresetRed
		case "待启动":
			return fyneui.PresetGray
		}
		return fyneui.PresetOrange
	}
	statusCol := fyneui.Column{Key: "status", Title: "状态", Weight: 0.9, Sortable: true, Filterable: true, Render: func(r fyneui.TableRow) fyneui.Cell {
		s := fmt.Sprint(r["status"])
		return fyneui.Cell{Text: s, Tag: true, Preset: presetOf(s)}
	}}
	table := fyneui.NewTable(fyneui.TableConfig{
		RowKey:    "id",
		Selection: fyneui.SelectionMulti,
		Columns: []fyneui.Column{
			{Key: "name", Title: "项目 / 任务", Weight: 2.4, Sortable: true, Filterable: true, Resizable: true, MinWidth: 160},
			statusCol,
			{Key: "owner", Title: "负责人", Weight: 1.1, Sortable: true, Filterable: true},
			{Key: "progress", Title: "进度", Weight: 0.9, Sortable: true, Editable: true},
			{Key: "updated", Title: "更新时间", Weight: 1.5, Sortable: true},
		},
		Rows: []fyneui.TableRow{
			{"id": 1, "name": "MES 二期 · 工单模块", "status": "进行中", "owner": "林工", "progress": "72%", "updated": "2026-12-28"},
			{"id": 2, "name": "MES 二期 · 领料流程", "status": "进行中", "owner": "陈工", "progress": "58%", "updated": "2026-12-27"},
			{"id": 3, "name": "SMT 产线数据采集", "status": "已完成", "owner": "王工", "progress": "100%", "updated": "2026-12-20"},
			{"id": 4, "name": "EAM 设备点检", "status": "待启动", "owner": "赵工", "progress": "0%", "updated": "2026-12-26"},
			{"id": 5, "name": "仓储条码改造", "status": "风险", "owner": "周工", "progress": "35%", "updated": "2026-12-25"},
			{"id": 6, "name": "质量追溯看板", "status": "进行中", "owner": "林工", "progress": "61%", "updated": "2026-12-24"},
			{"id": 7, "name": "ERP 接口对账", "status": "已完成", "owner": "陈工", "progress": "100%", "updated": "2026-12-18"},
			{"id": 8, "name": "能源管理试点", "status": "待启动", "owner": "王工", "progress": "0%", "updated": "2026-12-22"},
		},
		Summary: func(rows []fyneui.TableRow) fyneui.TableRow {
			return fyneui.TableRow{"name": fmt.Sprintf("共 %d 项任务", len(rows)), "owner": "—", "progress": "—", "updated": "—"}
		},
		OnSelectionChanged: func(keys []string) {},
	})
	a.dataTableDemo = table
	tableBox := newBoxSize(0, 34*6+34+32+28, table) // 表头 + 6 行 + 汇总行 + 自身滚动条

	return pageFrame("数据展示", "卡片容器与数据表格：固定表头、虚拟滚动、排序、行选择、列筛选弹层、列宽拖拽、双击进度编辑与汇总行。",
		section("卡片 Card", "标题 / 辅助文字 / 内容", cards),
		section("数据表格 Table", "多选 · 点击表头排序 · 拖动列右边缘调整列宽 · 点击列头筛选图标 · 双击进度编辑", tableBox),
	)
}

// ── 反馈与浮层 ──────────────────────────────────────────────────────

func buildFeedback(a *App) fyne.CanvasObject {
	popconfirmBtn := fyneui.NewButton(fyneui.ButtonConfig{Text: "气泡确认", Type: fyneui.ButtonDefault, OnTapped: func() { a.ShowDemoPopconfirm() }})
	popoverBtn := fyneui.NewButton(fyneui.ButtonConfig{Text: "气泡卡片", Type: fyneui.ButtonDefault, OnTapped: func() { a.ShowDemoPopover() }})
	a.feedbackPopconfirmAnchor = popconfirmBtn
	a.feedbackPopoverAnchor = popoverBtn
	actions := fyneui.Col(12,
		fyneui.Text("对话框、抽屉、确认框、轻提示、通知与气泡均绘制在页面根容器的浮层上，不额外弹出系统窗口。", fyneui.TextSecondary),
		fyneui.Row(8,
			fyneui.NewButton(fyneui.ButtonConfig{Text: "打开对话框", Type: fyneui.ButtonPrimary, OnTapped: func() { a.ShowDemoModal() }}),
			fyneui.NewButton(fyneui.ButtonConfig{Text: "删除确认", Type: fyneui.ButtonDefault, Danger: true, OnTapped: func() { a.ShowDemoConfirm() }}),
			fyneui.NewButton(fyneui.ButtonConfig{Text: "成功提示", Type: fyneui.ButtonDefault, OnTapped: func() { a.ShowDemoMessage(fyneui.StatusSuccess) }}),
			fyneui.NewButton(fyneui.ButtonConfig{Text: "警告提示", Type: fyneui.ButtonDefault, OnTapped: func() { a.ShowDemoMessage(fyneui.StatusWarning) }}),
			fyneui.NewButton(fyneui.ButtonConfig{Text: "失败提示", Type: fyneui.ButtonDefault, OnTapped: func() { a.ShowDemoMessage(fyneui.StatusError) }}),
			fyneui.NewButton(fyneui.ButtonConfig{Text: "通知提醒", Type: fyneui.ButtonDefault, IconName: fyneui.IconBell, OnTapped: func() { a.ShowDemoNotification() }}),
		),
		fyneui.Row(8,
			fyneui.NewButton(fyneui.ButtonConfig{Text: "打开抽屉", Type: fyneui.ButtonDefault, OnTapped: func() { a.ShowDemoDrawer() }}),
			popconfirmBtn,
			popoverBtn,
			fyneui.Text("气泡可点击外部关闭；气泡确认支持确认 / 取消回调。", fyneui.TextSecondary),
		),
	)

	lineTabs := fyneui.NewTabs(fyneui.TabsConfig{
		Active: "detail",
		Items: []fyneui.TabItem{
			{Key: "detail", Label: "项目详情", Content: fyneui.Col(8,
				fyneui.Text("MES 二期实施 · 覆盖工单、领料与质量追溯三个子域。", fyneui.TextDefault),
				fyneui.Text("当前阶段：联调 · 负责人：林工", fyneui.TextSecondary),
			)},
			{Key: "members", Label: "成员", Content: fyneui.Col(8,
				fyneui.Text("林工（项目经理） · 陈工（实施） · 王工（开发）", fyneui.TextSecondary),
			)},
			{Key: "logs", Label: "活动日志", Content: fyneui.Col(8,
				fyneui.Text("12-28 更新工单模块进度至 72%", fyneui.TextSecondary),
				fyneui.Text("12-27 完成领料流程评审", fyneui.TextSecondary),
			)},
			{Key: "disabled", Label: "已归档", Disabled: true, Content: fyneui.Text("不可访问", fyneui.TextSecondary)},
		},
	})

	pillTabs := fyneui.NewTabs(fyneui.TabsConfig{
		Type:   fyneui.TabPill,
		Active: "all",
		Items: []fyneui.TabItem{
			{Key: "all", Label: "全部", Content: fyneui.Row(8,
				fyneui.NewTag(fyneui.TagConfig{Text: "进行中 2", Preset: fyneui.PresetBlue}),
				fyneui.NewTag(fyneui.TagConfig{Text: "已完成 1", Preset: fyneui.PresetGreen}),
			)},
			{Key: "mine", Label: "我负责的", Content: fyneui.Text("共 3 个任务，其中 1 个即将到期。", fyneui.TextSecondary)},
			{Key: "risk", Label: "有风险", Content: fyneui.Text("暂无风险任务。", fyneui.TextSecondary)},
		},
	})

	return pageFrame("反馈与浮层", "页内对话框、抽屉、确认框、气泡卡片、轻提示、通知提醒与页签。",
		section("对话框与浮层", "Modal / Drawer / Confirm / Message / Notification / Popconfirm / Popover", actions),
		section("下划线页签", "Tabs · TabLine", lineTabs),
		section("胶囊页签", "Tabs · TabPill", pillTabs),
	)
}

// ── 导航与页面 ──────────────────────────────────────────────────────

func buildNav(a *App) fyne.CanvasObject {
	result := widget.NewLabel("尚未选择")
	dd := fyneui.NewDropdown(fyneui.DropdownConfig{
		Label: "项目操作",
		Items: []fyneui.DropdownItem{
			{Key: "edit", Label: "编辑项目"},
			{Key: "copy", Label: "复制项目"},
			{Key: "archive", Label: "归档项目"},
			{Divider: true},
			{Key: "delete", Label: "删除项目", Disabled: true},
		},
		OnSelect: func(key string) { result.SetText("已选择：" + key) },
	})
	ddBox := fyneui.Row(16, dd, fyneui.Text("点击展开下拉操作菜单", fyneui.TextSecondary), result)

	menuResult := widget.NewLabel("当前：workbench-projects")
	navMenu := fyneui.NewMenu(fyneui.MenuConfig{
		Width:    220,
		Selected: "workbench-projects",
		Items: []fyneui.MenuItem{
			{Key: "workbench", Label: "工作台", IconGlyph: "▣", Children: []fyneui.MenuItem{
				{Key: "workbench-projects", Label: "我的项目"},
				{Key: "workbench-todos", Label: "待办事项"},
			}},
			{Key: "files", Label: "文件", IconGlyph: "▤"},
			{Key: "settings", Label: "设置", IconGlyph: "⚙", Children: []fyneui.MenuItem{
				{Key: "settings-profile", Label: "个人资料"},
				{Key: "settings-security", Label: "安全"},
			}},
			{Key: "archive", Label: "归档", IconGlyph: "▥", Disabled: true},
		},
		OnSelect: func(key string) { menuResult.SetText("当前：" + key) },
	})
	navBox := fyneui.Row(24,
		newBoxSize(220, 150, navMenu),
		fyneui.Col(6,
			fyneui.Text("可折叠侧边导航", fyneui.TextDefault),
			fyneui.Text("支持分组子菜单展开、选中高亮、禁用项与悬停反馈。", fyneui.TextSecondary),
			menuResult,
		),
	)

	misc := fyneui.Col(10,
		fyneui.DividerText("或者"),
		fyneui.Code("host := fyneui.NewOverlayHost(page)"),
		fyneui.Row(12,
			fyneui.Link("Fyne 官方文档", "https://fyne.io"),
			fyneui.ActionLink("返回组件总览", func() { a.SetPage("overview") }),
		),
	)

	return pageFrame("导航与页面", "下拉操作菜单、可展开侧边导航、分割线与代码块。",
		section("下拉菜单 Dropdown", "Dropdown", ddBox),
		section("侧边导航 Menu", "展开 / 选中 / 禁用", navBox),
		section("分割线与排版", "DividerText / Code / Link", misc),
	)
}

// ── 展示与导航（P1 新增组件） ────────────────────────────────────────

func buildAdvanced(a *App) fyne.CanvasObject {
	crumb := fyneui.NewBreadcrumb(fyneui.BreadcrumbConfig{
		Items: []fyneui.BreadcrumbItem{
			{Label: "工作区", OnTapped: func() { a.host.Message(fyneui.MessageConfig{Text: "返回工作区"}) }},
			{Label: "项目", OnTapped: func() { a.host.Message(fyneui.MessageConfig{Text: "返回项目列表"}) }},
			{Label: "官网改版 2.0", OnTapped: func() { a.host.Message(fyneui.MessageConfig{Text: "返回项目详情"}) }},
			{Label: "任务列表"},
		},
	})

	stepTitles := []string{"需求确认", "方案设计", "开发联调", "验收上线"}
	steps := fyneui.NewSteps(fyneui.StepsConfig{
		Current: 2,
		Items: []fyneui.StepItem{
			{Title: "需求确认", Description: "范围与验收标准已确认"},
			{Title: "方案设计", Description: "接口与页面结构评审"},
			{Title: "开发联调", Description: "MES 网关联调中"},
			{Title: "验收上线", Description: "测试通过后发布"},
		},
		OnChange: func(i int) {
			if i >= 0 && i < len(stepTitles) {
				a.host.Message(fyneui.MessageConfig{Text: "已切换到步骤：" + stepTitles[i]})
			}
		},
	})
	pathSection := section("路径与步骤", "Breadcrumb / Steps", fyneui.Col(14,
		crumb,
		fyneui.Divider(),
		steps,
	))

	desc := fyneui.NewDescriptions(fyneui.DescriptionsConfig{
		Title:  "项目信息",
		Column: 3,
		Items: []fyneui.DescriptionItem{
			{Label: "项目名称", Value: "官网改版 2.0"},
			{Label: "负责人", Value: "林工"},
			{Label: "当前阶段", Value: "开发联调"},
			{Label: "计划上线", Value: "2027-01-09"},
			{Label: "投入成员", Value: "4 人"},
			{Label: "关联任务", Value: "4 个任务"},
			{Label: "项目说明", Value: "统一官网信息架构与移动端适配，接入订单接口与埋点方案。", Span: 3},
		},
	})
	descSection := section("描述列表", "Descriptions · 3 列 · Span", desc)

	stats := fyneui.Grid(4, 16,
		fyneui.NewStatistic(fyneui.StatisticConfig{Title: "任务总数", Value: "10", Suffix: "个", Footnote: "覆盖 3 个项目"}),
		fyneui.NewStatistic(fyneui.StatisticConfig{Title: "进行中", Value: "5", Suffix: "个", Footnote: "其中 1 个即将到期"}),
		fyneui.NewStatistic(fyneui.StatisticConfig{Title: "本周截止", Value: "4", Suffix: "项", Footnote: "截止日期在 7 天内"}),
		fyneui.NewStatistic(fyneui.StatisticConfig{Title: "逾期", Value: "1", Suffix: "项", Footnote: "需尽快处理", Status: fyneui.StatusError}),
	)
	ringRow := fyneui.Row(24,
		fyneui.NewCircleProgress(fyneui.CircleProgressConfig{Value: 68, Size: 84}),
		fyneui.NewCircleProgress(fyneui.CircleProgressConfig{Value: 100, Size: 84, Status: fyneui.StatusSuccess}),
		fyneui.NewCircleProgress(fyneui.CircleProgressConfig{Value: 42, Size: 84, Status: fyneui.StatusWarning}),
		fyneui.NewCircleProgress(fyneui.CircleProgressConfig{Value: 88, Size: 84, Status: fyneui.StatusError}),
		fyneui.Col(4,
			fyneui.Text("环形进度", fyneui.TextDefault),
			fyneui.Text("支持系统蓝与语义状态色，中心显示百分比或自定义文案。", fyneui.TextSecondary),
		),
	)
	statSection := section("统计与环形进度", "Statistic / CircleProgress", fyneui.Col(18, stats, ringRow))

	skelArticle := fyneui.Col(12,
		fyneui.NewSkeleton(fyneui.SkeletonConfig{Width: 340, Avatar: true, ShowTitle: true, Lines: 3}),
		fyneui.NewSkeleton(fyneui.SkeletonConfig{Width: 340, Lines: 2}),
	)
	skelBlock := fyneui.Col(10,
		fyneui.NewSkeleton(fyneui.SkeletonConfig{Width: 180, Height: 92}),
		fyneui.NewSkeleton(fyneui.SkeletonConfig{Width: 180, Lines: 2}),
	)
	skelSection := section("骨架屏 Skeleton", "文章 / 图片占位", fyneui.Row(36, skelArticle, skelBlock))

	collapse := fyneui.NewCollapse(fyneui.CollapseConfig{
		Active: []string{"flow"},
		Items: []fyneui.CollapseItem{
			{Key: "flow", Title: "任务如何流转？", Content: fyneui.Text("待办 → 进行中 → 已完成；超过截止日期且未完成的任务在列表中显示为「已逾期」。", fyneui.TextSecondary)},
			{Key: "perm", Title: "成员权限如何划分？", Content: fyneui.Text("项目经理可新建、分配与归档任务；成员可更新自己负责的任务状态。", fyneui.TextSecondary)},
			{Key: "export", Title: "数据导出包含哪些字段？", Content: fyneui.Text("导出 JSON 包含任务标题、项目、负责人、优先级、截止日期与状态。", fyneui.TextSecondary)},
		},
	})
	collapseSection := section("折叠面板 Collapse", "默认展开第一项 · 点击标题切换", collapse)

	pageBadge := fyneui.NewBadge(fyneui.BadgeConfig{Text: "第 1 / 5 页", Soft: true, Preset: fyneui.PresetBlue})
	pager := fyneui.NewPagination(fyneui.PaginationConfig{
		Total:    86,
		PageSize: 20,
		Current:  1,
		OnChange: func(p int) {
			pageBadge.SetText(fmt.Sprintf("第 %d / 5 页", p))
		},
	})
	pagerRow := fyneui.Row(12,
		pager,
		pageBadge,
		fyneui.Text("共 86 条，每页 20 条，点击页码切换", fyneui.TextSecondary),
	)
	hint := fyneui.NewTooltip(
		fyneui.NewBadge(fyneui.BadgeConfig{Text: "悬停查看提示", Soft: true, Preset: fyneui.PresetGray}),
		fyneui.TooltipConfig{Text: "提示：逾期按截止日期与今天比较计算", Placement: "top"},
	)
	a.tooltipDemo = hint
	tipRow := fyneui.Row(12,
		hint,
		fyneui.Text("鼠标悬停在左侧徽标上显示气泡，或用 ShowDemoTooltip() 触发。", fyneui.TextSecondary),
	)
	pageSection := section("分页与文字提示", "Pagination / Tooltip", fyneui.Col(14, pagerRow, fyneui.Divider(), tipRow))

	tree := fyneui.NewTree(fyneui.TreeConfig{
		Checkable:    true,
		SelectedKey:  "mes-orders",
		ExpandedKeys: []string{"mes", "mes-orders"},
		Nodes: []fyneui.TreeNode{
			{Key: "mes", Title: "MES 二期实施", Children: []fyneui.TreeNode{
				{Key: "mes-orders", Title: "工单模块", Children: []fyneui.TreeNode{
					{Key: "mes-orders-list", Title: "任务列表"},
					{Key: "mes-orders-schedule", Title: "工序调度"},
				}},
				{Key: "mes-picking", Title: "领料流程"},
				{Key: "mes-trace", Title: "质量追溯"},
			}},
			{Key: "smt", Title: "SMT 产线数据采集", Children: []fyneui.TreeNode{
				{Key: "smt-oee", Title: "OEE 看板"},
				{Key: "smt-check", Title: "设备点检"},
			}},
			{Key: "legacy", Title: "旧版报表（已停用）", Disabled: true},
		},
		OnSelect: func(key string) {
			a.host.Message(fyneui.MessageConfig{Text: "已选择节点：" + key})
		},
	})
	treeSection := section("树形控件 Tree", "展开 / 选中 / 复选", tree)

	upload := fyneui.NewUpload(fyneui.UploadConfig{
		Accept:    ".pdf,.docx,.xlsx,.png",
		Multiple:  true,
		MaxCount:  5,
		MaxSizeMB: 10,
		Hint:      "支持 PDF、DOCX、XLSX、PNG，单个不超过 10MB",
		Files: []fyneui.UploadFile{
			{Name: "MES 需求规格说明书.docx", Size: 1887436, Status: fyneui.UploadDone, Percent: 100},
			{Name: "产线接口清单.xlsx", Size: 839680, Status: fyneui.UploadUploading, Percent: 64},
			{Name: "现场照片-工位.png", Size: 24 * 1024 * 1024, Status: fyneui.UploadError, Error: "超过 10MB 限制"},
		},
	})
	uploadSection := section("上传 Upload", "点击上传区选择文件 · 文件列表与进度", upload)

	list := fyneui.NewList(fyneui.ListConfig{
		Bordered: true,
		Items: []fyneui.ListItem{
			{Avatar: "林", Title: "林工", Description: "项目经理 · 负责 MES 二期实施与验收", Meta: "最近更新：10 分钟前",
				Extra: fyneui.NewTag(fyneui.TagConfig{Text: "进行中", Preset: fyneui.PresetBlue})},
			{Avatar: "陈", Title: "陈工", Description: "实施顾问 · 负责领料流程与接口联调", Meta: "最近更新：2 小时前",
				Extra: fyneui.NewTag(fyneui.TagConfig{Text: "已完成", Preset: fyneui.PresetGreen})},
			{Avatar: "王", Title: "王工", Description: "开发工程师 · 负责 SMT 产线数据采集", Meta: "最近更新：昨天",
				Extra: fyneui.NewTag(fyneui.TagConfig{Text: "待启动", Preset: fyneui.PresetGray})},
			{Avatar: "赵", Title: "赵工（已停用）", Description: "账号已停用，仅保留历史操作记录", Meta: "归档成员", Disabled: true},
		},
		OnItemTapped: func(index int, item fyneui.ListItem) {
			a.host.Message(fyneui.MessageConfig{Text: "已选择成员：" + item.Title})
		},
	})
	listSection := section("列表 List", "头像 / 描述 / 元信息 / 右侧附加", list)

	timeline := fyneui.NewTimeline(fyneui.TimelineConfig{
		Items: []fyneui.TimelineItem{
			{Title: "需求确认", Time: "2026-12-20", Status: fyneui.StatusSuccess, Description: "确认工单、领料与质量追溯三个子域的范围与验收标准。"},
			{Title: "方案设计", Time: "2026-12-24", Status: fyneui.StatusSuccess, Description: "完成接口清单、页面结构与权限划分评审。"},
			{Title: "开发联调", Time: "2026-12-28", Status: fyneui.StatusInfo, Description: "MES 网关正在联调，订单接口超时重试策略待验证。"},
			{Title: "验收上线", Time: "计划 2027-01-09", Status: fyneui.StatusWarning, Description: "需完成现场产线数据核对与用户培训。"},
		},
	})
	timelineSection := section("时间轴 Timeline", "状态圆点 / 时间 / 描述", timeline)

	resultDemo := fyneui.NewResult(fyneui.ResultConfig{
		Status:   fyneui.StatusSuccess,
		Title:    "提交成功",
		SubTitle: "项目「MES 二期实施」已创建，相关成员会收到任务分配通知。",
		Extra: fyneui.Row(8,
			fyneui.NewButton(fyneui.ButtonConfig{Text: "查看详情", Type: fyneui.ButtonPrimary, OnTapped: func() {
				a.host.Message(fyneui.MessageConfig{Text: "已打开项目详情（演示）"})
			}}),
			fyneui.NewButton(fyneui.ButtonConfig{Text: "返回列表", Type: fyneui.ButtonDefault, OnTapped: func() {
				a.SetPage("tasks")
			}}),
		),
	})
	resultSection := section("结果页 Result", "成功 / 失败 / 警告 / 提示", resultDemo)

	return pageFrame("展示与导航", "面包屑、步骤条、描述列表、统计数值、环形进度、骨架屏、折叠面板、分页、树、上传、列表、时间轴与结果页。",
		pathSection,
		descSection,
		statSection,
		skelSection,
		collapseSection,
		pageSection,
		treeSection,
		uploadSection,
		listSection,
		timelineSection,
		resultSection,
	)
}

// ── 选择增强与动态表单（第一批 Ant Design 对齐能力） ──────────────────

func buildPickers(a *App) fyne.CanvasObject {
	projectOptions := []fyneui.SelectOption{
		{Label: "MES 二期实施", Value: "mes"},
		{Label: "SMT 产线数据采集", Value: "smt"},
		{Label: "EAM 设备点检", Value: "eam"},
		{Label: "仓储条码改造", Value: "wms"},
		{Label: "ERP 接口对账", Value: "erp"},
		{Label: "旧版报表（已停用）", Value: "legacy", Disabled: true},
	}
	statusOptions := []fyneui.SelectOption{
		{Label: "待启动", Value: "todo"},
		{Label: "进行中", Value: "doing"},
		{Label: "已完成", Value: "done"},
		{Label: "已暂停", Value: "paused"},
	}
	memberOptions := []fyneui.SelectOption{
		{Label: "林工", Value: "lin"},
		{Label: "陈工", Value: "chen"},
		{Label: "王工", Value: "wang"},
	}

	multiSelect := fyneui.NewSelect(fyneui.SelectConfig{
		Options:     projectOptions,
		Values:      []string{"mes", "smt", "eam"},
		Multiple:    true,
		Searchable:  true,
		AllowClear:  true,
		MaxTagCount: 2,
		Placeholder: "请选择项目",
	})
	searchSelect := fyneui.NewSelect(fyneui.SelectConfig{
		Options:     statusOptions,
		Value:       "doing",
		Searchable:  true,
		AllowClear:  true,
		Placeholder: "搜索并选择状态",
	})
	a.selectDemo = multiSelect

	auto := fyneui.NewAutoComplete(fyneui.AutoCompleteConfig{
		Options: []string{
			"MES 二期实施",
			"SMT 产线数据采集",
			"EAM 设备点检",
			"仓储条码改造",
			"ERP 接口对账",
		},
		Value:       "SMT 产线数据采集",
		Placeholder: "输入项目关键字",
	})
	a.autoCompleteDemo = auto

	cascader := fyneui.NewCascader(fyneui.CascaderConfig{
		Value:       []string{"fj", "zz"},
		Placeholder: "请选择所在地区",
		Options: []fyneui.CascaderOption{
			{Label: "福建", Value: "fj", Children: []fyneui.CascaderOption{
				{Label: "漳州", Value: "zz"},
				{Label: "厦门", Value: "xm"},
				{Label: "福州", Value: "fz"},
			}},
			{Label: "四川", Value: "sc", Children: []fyneui.CascaderOption{
				{Label: "宜宾", Value: "yb"},
				{Label: "绵阳", Value: "my"},
			}},
			{Label: "广西", Value: "gx", Children: []fyneui.CascaderOption{
				{Label: "南宁", Value: "nn"},
				{Label: "柳州", Value: "lz"},
			}},
		},
	})
	a.cascaderDemo = cascader

	choosers := fyneui.Grid(2, 16,
		field("多选 + 搜索 + 清除（MaxTagCount=2）", multiSelect),
		field("可搜索单选 + 清除", searchSelect),
		field("自动完成 AutoComplete", auto),
		field("级联选择 Cascader", cascader),
	)

	treeSelect := fyneui.NewTreeSelect(fyneui.TreeSelectConfig{
		Value:            "mes-orders",
		DefaultExpandAll: true,
		Nodes: []fyneui.TreeNode{
			{Key: "mes", Title: "MES 二期实施", Children: []fyneui.TreeNode{
				{Key: "mes-orders", Title: "工单模块", Children: []fyneui.TreeNode{
					{Key: "mes-orders-list", Title: "任务列表"},
					{Key: "mes-orders-schedule", Title: "工序调度"},
				}},
				{Key: "mes-picking", Title: "领料流程"},
				{Key: "mes-trace", Title: "质量追溯"},
			}},
			{Key: "smt", Title: "SMT 产线数据采集", Children: []fyneui.TreeNode{
				{Key: "smt-oee", Title: "OEE 看板"},
				{Key: "smt-check", Title: "设备点检"},
			}},
		},
	})
	a.treeSelectDemo = treeSelect

	monthPicker := fyneui.NewDatePicker(fyneui.DatePickerConfig{
		Mode:  "month",
		Value: time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local),
		DisabledDate: func(d time.Time) bool {
			return d.Before(time.Date(2026, 4, 1, 0, 0, 0, 0, time.Local))
		},
	})
	a.monthPickerDemo = monthPicker

	yearPicker := fyneui.NewDatePicker(fyneui.DatePickerConfig{
		Mode:  "year",
		Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local),
	})

	rangePicker := fyneui.NewRangePicker(fyneui.RangePickerConfig{
		Start: time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local),
	})
	a.rangePickerDemo = rangePicker

	treeDates := fyneui.Grid(2, 16,
		field("树选择 TreeSelect", treeSelect),
		field("月份选择 DatePicker · month（1–3 月禁用）", monthPicker),
		field("年份选择 DatePicker · year", yearPicker),
		field("日期范围 RangePicker", rangePicker),
	)

	hName := fyneui.NewInput(fyneui.InputConfig{Text: "MES 二期实施"})
	hOwner := fyneui.NewSelect(fyneui.SelectConfig{Options: memberOptions, Value: "lin"})
	hStatus := fyneui.NewSelect(fyneui.SelectConfig{Options: statusOptions, Value: "doing"})
	hForm := fyneui.NewForm(
		fyneui.FormItem{Label: "项目名称", Required: true, Control: hName},
		fyneui.FormItem{Label: "负责人", Required: true, Control: hOwner},
		fyneui.FormItem{Label: "当前状态", Control: hStatus},
	)
	hForm.SetLayout(fyneui.FormHorizontal)
	hForm.SetLabelWidth(84)

	iKey := fyneui.NewInput(fyneui.InputConfig{Placeholder: "任务名称或编号"})
	iStatus := fyneui.NewSelect(fyneui.SelectConfig{Options: statusOptions, Value: "doing"})
	iOwner := fyneui.NewSelect(fyneui.SelectConfig{Options: memberOptions, Placeholder: "负责人"})
	iQuery := fyneui.NewButton(fyneui.ButtonConfig{
		Text: "查询", Type: fyneui.ButtonPrimary, IconName: fyneui.IconSearch,
		OnTapped: func() {
			a.host.Message(fyneui.MessageConfig{Text: "已按条件筛选任务（演示）", Type: fyneui.StatusInfo})
		},
	})
	iForm := fyneui.NewForm(
		fyneui.FormItem{Label: "关键字", Control: iKey},
		fyneui.FormItem{Label: "状态", Control: iStatus},
		fyneui.FormItem{Label: "负责人", Control: iOwner},
		fyneui.FormItem{Label: "", Control: iQuery},
	)
	iForm.SetLayout(fyneui.FormInline)

	formLayouts := fyneui.Grid(2, 20,
		fyneui.Col(10,
			fyneui.Text("横向表单 FormHorizontal", fyneui.TextDefault),
			fyneui.Text("标签左对齐，控件填满剩余列，可配置标签列宽。", fyneui.TextSecondary),
			hForm,
		),
		fyneui.Col(10,
			fyneui.Text("内联表单 FormInline", fyneui.TextDefault),
			fyneui.Text("标签与控件同行排列，宽度不足时自动换行。", fyneui.TextSecondary),
			iForm,
		),
	)

	formList := fyneui.NewFormList(fyneui.FormListConfig{
		Items: []fyne.CanvasObject{
			fyneui.NewInput(fyneui.InputConfig{Text: "里程碑 1 · 需求确认"}),
			fyneui.NewInput(fyneui.InputConfig{Text: "里程碑 2 · 方案设计"}),
		},
		AddText:  "添加里程碑",
		MinItems: 1,
		MaxItems: 4,
		NewItem: func(index int) fyne.CanvasObject {
			return fyneui.NewInput(fyneui.InputConfig{Placeholder: "里程碑名称"})
		},
		OnChanged: func(count int) {
			a.host.Message(fyneui.MessageConfig{Text: fmt.Sprintf("动态表单现有 %d 项", count)})
		},
	})
	a.formListDemo = formList
	formListBlock := fyneui.Grid(2, 20,
		newBoxSize(460, 0, formList),
		fyneui.Col(8,
			fyneui.Text("动态增删表单行", fyneui.TextDefault),
			fyneui.Text("通过 NewItem 工厂添加输入行，支持 MinItems / MaxItems 限制与 OnAdd / OnRemove / OnChanged 回调。", fyneui.TextSecondary),
			fyneui.Text("行数到达上限时「添加」按钮自动禁用；只剩最小行数时删除按钮禁用。", fyneui.TextSecondary),
		),
	)

	return pageFrame("选择增强与表单",
		"第一批 Ant Design 对齐能力：Select 多选搜索、AutoComplete、Cascader、TreeSelect、DatePicker 月/年/范围、Form 横排/内联与 FormList 动态行。",
		section("选择器增强", "Select 多选搜索 · AutoComplete · Cascader", choosers),
		section("树选择与日期模式", "TreeSelect / DatePicker month·year / RangePicker", treeDates),
		section("表单布局 Form", "FormHorizontal / FormInline", formLayouts),
		section("动态表单 FormList", "添加 / 删除行 · MinItems / MaxItems", formListBlock),
	)
}
