package fyneui

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func TestMain(m *testing.M) {
	test.NewApp()
	fyne.CurrentApp().Settings().SetTheme(uikit.New())
	os.Exit(m.Run())
}

func TestButtonStatesAndSizes(t *testing.T) {
	clicked := 0
	b := NewButton(ButtonConfig{Text: "保存", Type: ButtonPrimary, Size: SizeMiddle, OnTapped: func() { clicked++ }})
	test.Tap(b)
	if clicked != 1 {
		t.Fatalf("点击后应触发回调一次，实际 %d", clicked)
	}

	b.SetLoading(true)
	test.Tap(b)
	if clicked != 1 {
		t.Fatal("加载中不应触发点击回调")
	}
	b.SetLoading(false)

	b.SetDisabled(true)
	test.Tap(b)
	if clicked != 1 {
		t.Fatal("禁用态不应触发点击回调")
	}
	b.SetDisabled(false)
	b.SetText("提交")
	test.Tap(b)
	if clicked != 2 {
		t.Fatalf("恢复可用后应再次触发回调，实际 %d", clicked)
	}

	for _, tc := range []struct {
		size Size
		want float32
	}{
		{SizeSmall, uikit.ControlHeightSM},
		{SizeMiddle, uikit.ControlHeightMD},
		{SizeLarge, uikit.ControlHeightLG},
	} {
		btn := NewButton(ButtonConfig{Text: "按钮", Type: ButtonDefault, Size: tc.size})
		if h := btn.MinSize().Height; h != tc.want {
			t.Errorf("尺寸 %v 按钮高度应为 %v，实际 %v", tc.size, tc.want, h)
		}
	}
}

func TestButtonVariantsRender(t *testing.T) {
	for _, typ := range []ButtonType{ButtonPrimary, ButtonDefault, ButtonDashed, ButtonText, ButtonLink} {
		b := NewButton(ButtonConfig{Text: "操作", Type: typ, Danger: typ == ButtonPrimary})
		if b.MinSize().Width <= 0 || b.MinSize().Height <= 0 {
			t.Fatalf("按钮类型 %v 的最小尺寸应大于 0", typ)
		}
		_ = test.WidgetRenderer(b)
	}
}

func TestInputTextAndClear(t *testing.T) {
	changed := ""
	in := NewInput(InputConfig{Placeholder: "请输入名称", AllowClear: true, OnChanged: func(s string) { changed = s }})
	w := test.NewWindow(container.NewVBox(in))
	w.Resize(fyne.NewSize(360, 120))
	defer w.Close()

	test.Type(in.Entry(), "abc")
	if in.Text() != "abc" {
		t.Fatalf("输入后 Text 应为 abc，实际 %q", in.Text())
	}
	if changed != "abc" {
		t.Fatalf("OnChanged 应收到 abc，实际 %q", changed)
	}
	if in.clear == nil {
		t.Fatal("AllowClear 应创建清除按钮")
	}
	test.Tap(in.clear)
	if in.Text() != "" {
		t.Fatalf("点击清除后文本应为空，实际 %q", in.Text())
	}

	in.SetStatus(StatusError)
	in.SetDisabled(true)
	if !in.entry.Disabled() {
		t.Fatal("SetDisabled(true) 应禁用内部输入框")
	}
	in.SetDisabled(false)
	if in.entry.Disabled() {
		t.Fatal("SetDisabled(false) 应恢复输入框")
	}
	if in.MinSize().Height != uikit.ControlHeightMD {
		t.Fatalf("默认输入框高度应为 %v，实际 %v", uikit.ControlHeightMD, in.MinSize().Height)
	}
}

func TestInputNumberStepAndClamp(t *testing.T) {
	last := 0.0
	n := NewInputNumber(InputNumberConfig{Value: 5, Min: 0, Max: 10, Step: 2, Precision: 1, OnChanged: func(v float64) { last = v }})
	if n.Value() != 5 {
		t.Fatalf("初始值应为 5，实际 %v", n.Value())
	}
	n.StepBy(1)
	if n.Value() != 7 || last != 7 {
		t.Fatalf("步进 +2 后应为 7，实际 %v / 回调 %v", n.Value(), last)
	}
	n.StepBy(-1)
	if n.Value() != 5 {
		t.Fatalf("步进 -2 后应为 5，实际 %v", n.Value())
	}
	n.SetValue(100)
	if n.Value() != 10 {
		t.Fatalf("超过上限应夹到 10，实际 %v", n.Value())
	}
	n.SetValue(-20)
	if n.Value() != 0 {
		t.Fatalf("低于下限应夹到 0，实际 %v", n.Value())
	}
	n.SetValue(3.26)
	if n.Value() != 3.3 {
		t.Fatalf("Precision=1 应四舍五入为 3.3，实际 %v", n.Value())
	}
	_ = test.WidgetRenderer(n)
}

func TestSelectValueAndPopup(t *testing.T) {
	got := ""
	s := NewSelect(SelectConfig{
		Options: []SelectOption{
			{Label: "待启动", Value: "todo"},
			{Label: "进行中", Value: "doing"},
			{Label: "已完成", Value: "done", Disabled: true},
		},
		Value:     "todo",
		OnChanged: func(v string) { got = v },
	})
	if s.Selected() != "todo" || s.label() != "待启动" {
		t.Fatalf("初始选中状态不正确：%q / %q", s.Selected(), s.label())
	}
	s.SetValue("todo")
	if s.Selected() != "todo" {
		t.Fatal("SetValue 应更新选中值")
	}

	w := test.NewWindow(container.NewVBox(s))
	w.Resize(fyne.NewSize(320, 200))
	defer w.Close()

	s.Tapped(nil)
	if s.popup == nil {
		t.Fatal("点击后应弹出选项菜单")
	}
	if len(s.items) != 3 {
		t.Fatalf("弹出菜单应有 3 项，实际 %d", len(s.items))
	}
	if !s.items[2].Disabled {
		t.Fatal("禁用选项应保持 Disabled")
	}
	s.items[1].Action()
	if got != "doing" || s.Selected() != "doing" {
		t.Fatalf("选择选项后应回调 doing，实际 %q / %q", got, s.Selected())
	}

	// 禁用后不再弹出
	s.SetDisabled(true)
	s.popup = nil
	s.Tapped(nil)
	if s.popup != nil {
		t.Fatal("禁用选择器不应弹出菜单")
	}
}

func TestSelectSetValueUpdatesSelection(t *testing.T) {
	changed := 0
	s := NewSelect(SelectConfig{
		Options: []SelectOption{
			{Label: "待启动", Value: "todo"},
			{Label: "进行中", Value: "doing"},
		},
		Value:     "todo",
		OnChanged: func(string) { changed++ },
	})
	s.SetValue("doing")
	if s.Selected() != "doing" || s.SelectedValues()[0] != "doing" {
		t.Fatalf("单选 SetValue 应更新选中值，实际 %q / %v", s.Selected(), s.SelectedValues())
	}
	if s.label() != "进行中" {
		t.Fatalf("单选 SetValue 后显示标签应为「进行中」，实际 %q", s.label())
	}
	if changed != 0 {
		t.Fatalf("SetValue 不应触发 OnChanged，实际 %d 次", changed)
	}
	s.SetValue("")
	if s.Selected() != "" || len(s.SelectedValues()) != 0 || s.label() != "" {
		t.Fatalf("SetValue(\"\") 应清空单选值，实际 %q / %v / %q", s.Selected(), s.SelectedValues(), s.label())
	}
	multi := NewSelect(SelectConfig{
		Options:  []SelectOption{{Label: "A", Value: "a"}, {Label: "B", Value: "b"}},
		Multiple: true,
		Values:   []string{"a", "b"},
	})
	multi.SetValue("b")
	if multi.Selected() != "b" || len(multi.SelectedValues()) != 1 || multi.SelectedValues()[0] != "b" {
		t.Fatalf("多选 SetValue 应只保留一个值，实际 %q / %v", multi.Selected(), multi.SelectedValues())
	}
}

func TestSwitchToggle(t *testing.T) {
	got := false
	changes := 0
	sw := NewSwitch(SwitchConfig{OnChanged: func(v bool) { got = v; changes++ }})
	if sw.Checked() {
		t.Fatal("默认应为关闭")
	}
	test.Tap(sw)
	if !sw.Checked() || !got || changes != 1 {
		t.Fatalf("点击后应切换为开启并回调一次，实际 checked=%v got=%v changes=%d", sw.Checked(), got, changes)
	}
	sw.SetDisabled(true)
	test.Tap(sw)
	if !sw.Checked() || changes != 1 {
		t.Fatal("禁用态不应切换")
	}
	sw.SetDisabled(false)
	sw.SetChecked(false)
	if sw.Checked() {
		t.Fatal("SetChecked(false) 应关闭")
	}
	if sw.MinSize().Height <= 0 {
		t.Fatal("开关最小尺寸应大于 0")
	}
}

func TestSwitchKnobMovesOnToggle(t *testing.T) {
	sw := NewSwitch(SwitchConfig{Checked: true})
	w := test.NewWindow(sw)
	defer w.Close()
	w.Resize(fyne.NewSize(60, 28))
	_ = w.Canvas().Capture()
	onX := sw.render.knob.Position().X
	if onX != switchW-knobSz-2 {
		t.Fatalf("开启态圆点应在右侧 x=%.1f，实际 %.1f", switchW-knobSz-2, onX)
	}
	test.Tap(sw)
	_ = w.Canvas().Capture()
	if sw.Checked() {
		t.Fatal("点击后应关闭")
	}
	if offX := sw.render.knob.Position().X; offX != 2 {
		t.Fatalf("关闭态圆点应回到左侧 x=2，实际 %.1f", offX)
	}
	if sw.render.track.FillColor == nil {
		t.Fatal("轨道颜色不应为空")
	}
}

func TestSliderSnapAndTap(t *testing.T) {
	last := -1.0
	s := NewSlider(SliderConfig{Min: 0, Max: 100, Step: 5, Value: 60, OnChanged: func(v float64) { last = v }})
	if s.Value != 60 {
		t.Fatalf("初始值应为 60，实际 %v", s.Value)
	}
	s.SetValue(63)
	if s.Value != 65 || last != 65 {
		t.Fatalf("63 应按步长 5 取整到 65，实际 %v / %v", s.Value, last)
	}
	s.SetValue(200)
	if s.Value != 100 {
		t.Fatalf("超限应夹到 100，实际 %v", s.Value)
	}
	s.Resize(fyne.NewSize(200, 20))
	s.Tapped(&fyne.PointEvent{Position: fyne.NewPos(100, 10)})
	if s.Value != 50 {
		t.Fatalf("点击轨道中点应得到 50，实际 %v", s.Value)
	}
	if s.MinSize().Height <= 0 || s.MinSize().Width <= 0 {
		t.Fatal("滑块最小尺寸应大于 0")
	}
	_ = test.WidgetRenderer(s)
}

func TestFormValidation(t *testing.T) {
	name := NewInput(InputConfig{})
	form := NewForm(
		FormItem{Label: "项目名称", Required: true, Control: name, Validate: func() error {
			if name.Text() == "" {
				return errors.New("请输入项目名称")
			}
			return nil
		}},
		FormItem{Label: "备注", Control: NewInput(InputConfig{})},
	)
	if form.Validate() {
		t.Fatal("空表单不应通过校验")
	}
	if form.Error(0) != "请输入项目名称" {
		t.Fatalf("第 0 项错误应为「请输入项目名称」，实际 %q", form.Error(0))
	}
	if form.Error(5) != "" {
		t.Fatal("越界索引应返回空错误")
	}
	name.SetText("MES 二期")
	if !form.Validate() {
		t.Fatal("填写名称后应通过校验")
	}
	if form.Error(0) != "" {
		t.Fatalf("校验通过后错误应清空，实际 %q", form.Error(0))
	}
	form.SetError(1, "备注过长")
	if form.Error(1) != "备注过长" {
		t.Fatalf("SetError 应写入错误，实际 %q", form.Error(1))
	}
	if form.MinSize().Height <= 0 {
		t.Fatal("表单最小尺寸应大于 0")
	}
}

func TestTableSortSelectAndEmpty(t *testing.T) {
	rows := []TableRow{
		{"id": "1", "name": "B 任务", "progress": 20},
		{"id": "2", "name": "A 任务", "progress": 80},
		{"id": "3", "name": "C 任务", "progress": 50},
	}
	cols := []Column{
		{Key: "name", Title: "名称", Weight: 1, Sortable: true},
		{Key: "progress", Title: "进度", Weight: 1, Sortable: true, Render: func(r TableRow) Cell { return Cell{Text: "进度"} }},
	}
	rowTaps := 0
	selChanges := 0
	tbl := NewTable(TableConfig{Columns: cols, Rows: rows, Selection: SelectionMulti,
		OnRowTapped:        func(index int, row TableRow) { rowTaps++ },
		OnSelectionChanged: func(keys []string) { selChanges++ },
	})
	w := test.NewWindow(tbl)
	w.Resize(fyne.NewSize(600, 300))
	defer w.Close()

	// 按名称排序：升序 A/B/C
	tbl.header.cells[0].Tapped(nil)
	if got := cellText(cols[0], tbl.entries[0].row); got != "A 任务" {
		t.Fatalf("首次点击应按名称升序，第一行实际 %q", got)
	}
	// 再次点击：降序 C/B/A
	tbl.header.cells[0].Tapped(nil)
	if got := cellText(cols[0], tbl.entries[0].row); got != "C 任务" {
		t.Fatalf("再次点击应按名称降序，第一行实际 %q", got)
	}

	// 行选择
	tbl.rowTapped(tbl.entries[0])
	tbl.rowTapped(tbl.entries[1])
	if len(tbl.SelectedKeys()) != 2 {
		t.Fatalf("多选两行后应返回 2 个键，实际 %v", tbl.SelectedKeys())
	}
	if rowTaps != 2 || selChanges != 2 {
		t.Fatalf("点击行回调次数不正确：rowTaps=%d selChanges=%d", rowTaps, selChanges)
	}
	tbl.rowTapped(tbl.entries[0])
	if len(tbl.SelectedKeys()) != 1 {
		t.Fatalf("再次点击已选行应取消选择，实际 %v", tbl.SelectedKeys())
	}
	tbl.ClearSelection()
	if len(tbl.SelectedKeys()) != 0 {
		t.Fatal("ClearSelection 应清空选择")
	}

	// 空态
	emptyTbl := NewTable(TableConfig{Columns: cols})
	if len(emptyTbl.entries) != 0 {
		t.Fatal("无数据时条目应为 0")
	}
	ew := test.NewWindow(emptyTbl)
	ew.Resize(fyne.NewSize(400, 200))
	defer ew.Close()
	if emptyTbl.render == nil || emptyTbl.render.empty == nil {
		t.Fatal("空表格应渲染 Empty 空态")
	}
	if emptyTbl.MinSize().Height <= 0 {
		t.Fatal("表格最小尺寸应大于 0")
	}
}

func TestTablePercentAndCustomSorter(t *testing.T) {
	rows := []TableRow{
		{"id": "1", "progress": "100%", "rank": "第 10 名"},
		{"id": "2", "progress": "58%", "rank": "第 2 名"},
		{"id": "3", "progress": "0%", "rank": "第 1 名"},
		{"id": "4", "progress": "35%", "rank": "第 3 名"},
	}
	cols := []Column{
		{Key: "progress", Title: "进度", Sortable: true},
		{Key: "rank", Title: "名次", Sortable: true, Sorter: func(a, b TableRow) int {
			// 模拟 Ant Design 的列 sorter：按业务字段数值排序，而不是按展示文本。
			var ra, rb int
			fmt.Sscanf(fmt.Sprint(a["rank"]), "第 %d 名", &ra)
			fmt.Sscanf(fmt.Sprint(b["rank"]), "第 %d 名", &rb)
			return ra - rb
		}},
	}
	tbl := NewTable(TableConfig{Columns: cols, Rows: rows})
	w := test.NewWindow(tbl)
	w.Resize(fyne.NewSize(600, 260))
	defer w.Close()

	tbl.header.cells[0].Tapped(nil)
	wantAsc := []string{"0%", "35%", "58%", "100%"}
	for i, want := range wantAsc {
		if got := cellText(cols[0], tbl.entries[i].row); got != want {
			t.Fatalf("百分比升序第 %d 行应为 %q，实际 %q", i, want, got)
		}
	}
	tbl.header.cells[0].Tapped(nil)
	wantDesc := []string{"100%", "58%", "35%", "0%"}
	for i, want := range wantDesc {
		if got := cellText(cols[0], tbl.entries[i].row); got != want {
			t.Fatalf("百分比降序第 %d 行应为 %q，实际 %q", i, want, got)
		}
	}
	tbl.header.cells[1].Tapped(nil)
	if got := cellText(cols[1], tbl.entries[0].row); got != "第 1 名" {
		t.Fatalf("自定义 Sorter 升序首行应为第 1 名，实际 %q", got)
	}
}

func TestTabsSwitchAndDisabled(t *testing.T) {
	changes := []string{}
	tabs := NewTabs(TabsConfig{
		Items: []TabItem{
			{Key: "a", Label: "详情", Content: widget.NewLabel("内容 A")},
			{Key: "b", Label: "成员", Content: widget.NewLabel("内容 B")},
			{Key: "c", Label: "归档", Content: widget.NewLabel("内容 C"), Disabled: true},
		},
		OnChange: func(key string) { changes = append(changes, key) },
	})
	if tabs.ActiveKey() != "a" {
		t.Fatalf("默认应激活第一项，实际 %q", tabs.ActiveKey())
	}
	w := test.NewWindow(tabs)
	w.Resize(fyne.NewSize(480, 200))
	defer w.Close()

	tabs.header.cells[1].Tapped(nil)
	if tabs.ActiveKey() != "b" {
		t.Fatalf("点击第二项后应激活 b，实际 %q", tabs.ActiveKey())
	}
	tabs.SetActive("c")
	if tabs.ActiveKey() != "b" {
		t.Fatal("禁用页签不能被激活")
	}
	tabs.SetActive("a")
	if tabs.ActiveKey() != "a" {
		t.Fatalf("SetActive 应切回 a，实际 %q", tabs.ActiveKey())
	}
	if len(changes) != 2 || changes[0] != "b" || changes[1] != "a" {
		t.Fatalf("OnChange 调用序列不正确：%v", changes)
	}
	if tabs.MinSize().Width <= 0 || tabs.MinSize().Height <= 0 {
		t.Fatal("页签最小尺寸应大于 0")
	}
}

func TestMenuSelectAndExpand(t *testing.T) {
	selected := ""
	menu := NewMenu(MenuConfig{
		Selected: "home",
		Items: []MenuItem{
			{Key: "home", Label: "工作台"},
			{Key: "disabled", Label: "禁用项", Disabled: true},
			{Key: "projects", Label: "项目", Children: []MenuItem{
				{Key: "p1", Label: "子项一"},
			}},
		},
		OnSelect: func(key string) { selected = key },
	})
	w := test.NewWindow(menu)
	w.Resize(fyne.NewSize(224, 300))
	defer w.Close()

	if len(menu.rows) != 3 {
		t.Fatalf("折叠时应有 3 行，实际 %d", len(menu.rows))
	}
	// 禁用项点击无效
	menu.rows[1].Tapped(nil)
	if selected != "" {
		t.Fatalf("禁用项不应触发 OnSelect，实际 %q", selected)
	}
	// 展开分组
	menu.rows[2].Tapped(nil)
	if len(menu.rows) != 4 {
		t.Fatalf("展开后应有 4 行，实际 %d", len(menu.rows))
	}
	// 点击子项
	menu.rows[3].Tapped(nil)
	if selected != "p1" {
		t.Fatalf("点击子项应触发 OnSelect(p1)，实际 %q", selected)
	}
	_ = w.Canvas().Capture()
	// 选中项使用浅蓝底，文字应为深一些的 AccentSoftText，不能是实心按钮的白色。
	if got, want := menu.rows[3].label.Color, paletteOfWidget(menu).AccentSoftText; got != want {
		t.Fatalf("选中菜单项文字应为 AccentSoftText，实际 %v", got)
	}
	// 代码选中不触发回调
	menu.Select("home")
	if menu.SelectedKey() != "home" {
		t.Fatalf("Select 后 SelectedKey 应为 home，实际 %q", menu.SelectedKey())
	}
	if selected != "p1" {
		t.Fatalf("代码选中不应触发 OnSelect，实际 %q", selected)
	}
	if menu.MinSize().Height <= 0 {
		t.Fatal("菜单最小尺寸应大于 0")
	}
}

func TestDropdownPopupAction(t *testing.T) {
	picked := ""
	d := NewDropdown(DropdownConfig{
		Label: "更多操作",
		Items: []DropdownItem{
			{Key: "new", Label: "新建项目"},
			{Key: "divider", Divider: true},
			{Key: "export", Label: "导出配置"},
			{Key: "off", Label: "不可用", Disabled: true},
		},
		OnSelect: func(key string) { picked = key },
	})
	w := test.NewWindow(container.NewVBox(d))
	w.Resize(fyne.NewSize(320, 200))
	defer w.Close()

	d.Tapped(nil)
	if !d.open || d.popup == nil {
		t.Fatal("点击后应打开下拉菜单")
	}
	if len(d.items) != 4 {
		t.Fatalf("应保留分隔线共 4 项，实际 %d", len(d.items))
	}
	if !d.items[1].IsSeparator {
		t.Fatal("第二项应为分隔线")
	}
	if !d.items[3].Disabled {
		t.Fatal("禁用项应保持 Disabled")
	}
	d.items[0].Action()
	if picked != "new" {
		t.Fatalf("触发动作后应回调 new，实际 %q", picked)
	}
}

func TestDropdownDismissesOverlay(t *testing.T) {
	d := NewDropdown(DropdownConfig{
		Label: "项目操作",
		Items: []DropdownItem{
			{Key: "edit", Label: "编辑项目"},
			{Key: "copy", Label: "复制项目"},
		},
	})
	w := test.NewWindow(container.NewVBox(d))
	w.Resize(fyne.NewSize(800, 600))
	defer w.Close()

	test.Tap(d)
	_ = w.Canvas().Capture()
	if !d.open || d.popup == nil {
		t.Fatal("点击后应打开下拉菜单")
	}
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("下拉菜单应添加到画布浮层")
	}
	// 点击菜单外部（例如左侧导航区域）应关闭菜单并移除全屏浮层。
	test.TapCanvas(w.Canvas(), fyne.NewPos(20, 500))
	if d.open || d.popup != nil {
		t.Fatalf("点击外部后下拉应关闭：open=%v popup=%v", d.open, d.popup)
	}
	if top := w.Canvas().Overlays().Top(); top != nil {
		t.Fatalf("点击外部后浮层应被移除，实际仍为 %T", top)
	}
}

func TestBasicDisplayWidgets(t *testing.T) {
	// Tag / Badge / Card / Alert / Empty / Progress 的最小尺寸与渲染路径
	tag := NewTag(TagConfig{Text: "进行中", Preset: PresetBlue, Closable: true})
	tag.SetText("已完成")
	if tag.MinSize().Width <= 0 || tag.MinSize().Height <= 0 {
		t.Fatal("Tag 最小尺寸应大于 0")
	}
	b := NewBadge(BadgeConfig{Text: "9", Preset: PresetRed})
	b.SetText("99")
	if b.MinSize().Width <= 0 {
		t.Fatal("Badge 最小尺寸应大于 0")
	}
	c := NewCard(CardConfig{Title: "项目概览", Extra: "今天", Content: widget.NewLabel("内容")})
	if c.MinSize().Height <= 0 {
		t.Fatal("Card 最小尺寸应大于 0")
	}
	a := NewAlert(AlertConfig{Type: StatusWarning, Title: "库存预警", Description: "原料不足", Closable: true})
	if a.MinSize().Height <= 0 {
		t.Fatal("Alert 最小尺寸应大于 0")
	}
	e := NewEmpty(EmptyConfig{Text: "暂无任务", Detail: "新建项目后显示"})
	if e.MinSize().Height <= 0 {
		t.Fatal("Empty 最小尺寸应大于 0")
	}
	p := NewProgress(ProgressConfig{Value: 40, ShowText: true})
	p.SetValue(120)
	if p.Value() != 100 {
		t.Fatalf("进度应夹到 100，实际 %v", p.Value())
	}
	p.SetValue(-5)
	if p.Value() != 0 {
		t.Fatalf("进度应夹到 0，实际 %v", p.Value())
	}

	// 排版与布局辅助不 panic
	page := Col(12, Title("标题", 1), Text("正文", TextSecondary), Divider(),
		DividerText("或者"), Code("x := 1"), Link("Fyne 官网", "https://fyne.io"), Space(8), HSpace(8),
		Row(8, widget.NewLabel("A"), widget.NewLabel("B")), Grid(2, 8, widget.NewLabel("1"), widget.NewLabel("2")),
	)
	if page.MinSize().Width <= 0 || page.MinSize().Height <= 0 {
		t.Fatal("布局容器最小尺寸应大于 0")
	}
	// 渲染一次确保渲染器建立不 panic
	r := test.WidgetRenderer(tag)
	if r == nil {
		t.Fatal("Tag 渲染器不应为 nil")
	}
	_ = test.WidgetRenderer(c)
	_ = test.WidgetRenderer(a)
	_ = test.WidgetRenderer(e)
	_ = test.WidgetRenderer(p)
	_ = test.WidgetRenderer(b)
	sp := NewSpin()
	if sp.MinSize().Width <= 0 {
		t.Fatal("Spin 最小尺寸应大于 0")
	}
	sp.Stop()
}
