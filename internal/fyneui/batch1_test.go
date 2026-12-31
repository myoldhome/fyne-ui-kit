package fyneui

import (
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

func TestSelectMultipleSearchAndClear(t *testing.T) {
	var multi [][]string
	s := NewSelect(SelectConfig{
		Options: []SelectOption{
			{Label: "待启动", Value: "todo"},
			{Label: "进行中", Value: "doing"},
			{Label: "已完成", Value: "done", Disabled: true},
		},
		Values:         []string{"todo"},
		Multiple:       true,
		Searchable:     true,
		AllowClear:     true,
		MaxTagCount:    2,
		OnChangedMulti: func(v []string) { multi = append(multi, append([]string(nil), v...)) },
	})
	if got := s.SelectedValues(); len(got) != 1 || got[0] != "todo" {
		t.Fatalf("初始多选值不符：%v", got)
	}
	w := test.NewWindow(container.NewVBox(s))
	w.Resize(fyne.NewSize(360, 240))
	defer w.Close()
	_ = w.Canvas().Capture()

	s.Tapped(nil)
	if !s.PopupOpen() || s.panel == nil || s.search == nil {
		t.Fatal("多选可搜索选择器点击后应打开自绘下拉与搜索框")
	}
	_ = w.Canvas().Capture()
	if s.panel.render == nil || len(s.panel.render.rowRects) != 3 {
		t.Fatalf("下拉面板应有 3 行，实际 render=%v", s.panel.render)
	}
	test.Type(s.search.Entry(), "进行")
	_ = w.Canvas().Capture()
	if len(s.panel.options) != 1 || s.panel.options[0].Value != "doing" {
		t.Fatalf("搜索「进行」应只剩进行中，实际 %+v", s.panel.options)
	}
	rr := s.panel.render.rowRects[0]
	s.panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(rr.x+rr.w/2, rr.y+rr.h/2)})
	got := s.SelectedValues()
	if len(got) != 2 || got[0] != "todo" || got[1] != "doing" {
		t.Fatalf("点击进行中后应多选 todo+doing，实际 %v", got)
	}
	if len(multi) != 1 || len(multi[0]) != 2 {
		t.Fatalf("OnChangedMulti 应收到一次两元素结果，实际 %v", multi)
	}
	// 再次点击同一项取消勾选
	rr = s.panel.render.rowRects[0]
	s.panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(rr.x+rr.w/2, rr.y+rr.h/2)})
	if got := s.SelectedValues(); len(got) != 1 || got[0] != "todo" {
		t.Fatalf("再次点击应取消 doing，实际 %v", got)
	}
	// 点击清除按钮
	_ = w.Canvas().Capture()
	cr := s.render.clearRect
	if !s.render.clearVisible {
		t.Fatal("有选中值时 AllowClear 应显示清除按钮")
	}
	s.Tapped(&fyne.PointEvent{Position: fyne.NewPos(cr.x+cr.w/2, cr.y+cr.h/2)})
	if got := s.SelectedValues(); len(got) != 0 {
		t.Fatalf("点击清除后应为空，实际 %v", got)
	}
	if len(multi) != 3 || len(multi[2]) != 0 {
		t.Fatalf("清除应触发 OnChangedMulti 空切片，实际 %v", multi)
	}
	s.Close()
	if s.PopupOpen() {
		t.Fatal("Close 后下拉应关闭")
	}
}

func TestAutoCompleteTypingAndPick(t *testing.T) {
	var changed, selected []string
	a := NewAutoComplete(AutoCompleteConfig{
		Options:     []string{"Alpha", "Beta", "Gamma"},
		Placeholder: "输入关键字",
		OnChanged:   func(s string) { changed = append(changed, s) },
		OnSelected:  func(s string) { selected = append(selected, s) },
	})
	w := test.NewWindow(container.NewVBox(a))
	w.Resize(fyne.NewSize(320, 180))
	defer w.Close()
	_ = w.Canvas().Capture()

	test.Type(a.input.Entry(), "al")
	if a.Text() != "al" {
		t.Fatalf("输入后文本应为 al，实际 %q", a.Text())
	}
	if len(changed) == 0 || changed[len(changed)-1] != "al" {
		t.Fatalf("OnChanged 应收到输入内容，实际 %v", changed)
	}
	if !a.PopupOpen() || a.panel == nil {
		t.Fatal("输入匹配项后应打开候选弹层")
	}
	_ = w.Canvas().Capture()
	if len(a.panel.options) != 1 || a.panel.options[0].Label != "Alpha" {
		t.Fatalf("应过滤到 Alpha，实际 %+v", a.panel.options)
	}
	rr := a.panel.render.rowRects[0]
	a.panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(rr.x+rr.w/2, rr.y+rr.h/2)})
	if a.Text() != "Alpha" || len(selected) != 1 || selected[0] != "Alpha" {
		t.Fatalf("点击候选项应回填并触发 OnSelected，文本=%q selected=%v", a.Text(), selected)
	}
	if a.PopupOpen() {
		t.Fatal("选中候选项后弹层应关闭")
	}
	a.SetText("自定义")
	if a.Text() != "自定义" || a.PopupOpen() {
		t.Fatalf("SetText 应更新文本并关闭弹层，实际 %q open=%v", a.Text(), a.PopupOpen())
	}
	a.Open()
	if !a.PopupOpen() {
		t.Fatal("Open 应展示全部候选")
	}
	a.Close()
	a.SetDisabled(true)
	a.Open()
	if a.PopupOpen() {
		t.Fatal("禁用后不应打开候选弹层")
	}
}

func TestCascaderExpandAndSelect(t *testing.T) {
	opts := []CascaderOption{
		{Label: "浙江", Value: "zj", Children: []CascaderOption{
			{Label: "杭州", Value: "hz"},
			{Label: "宁波", Value: "nb"},
		}},
		{Label: "江苏", Value: "js", Children: []CascaderOption{{Label: "南京", Value: "nj"}}},
	}
	var got []string
	c := NewCascader(CascaderConfig{
		Options: opts,
		OnChanged: func(v []string) {
			got = append([]string(nil), v...)
		},
	})
	w := test.NewWindow(container.NewVBox(c))
	w.Resize(fyne.NewSize(480, 300))
	defer w.Close()
	_ = w.Canvas().Capture()

	c.Open()
	if !c.PopupOpen() || c.panel == nil {
		t.Fatal("Open 后应打开级联面板")
	}
	_ = w.Canvas().Capture()
	p := c.panel
	if len(p.render.rects) != 1 {
		t.Fatalf("初始应只有一列，实际 %d", len(p.render.rects))
	}
	r0 := p.render.rects[0][0]
	p.Tapped(&fyne.PointEvent{Position: fyne.NewPos(r0.x+r0.w/2, r0.y+r0.h/2)})
	if c.PopupOpen() == false {
		t.Fatal("展开非叶子节点时不应关闭")
	}
	if len(p.render.rects) != 2 || len(p.render.rects[1]) != 2 {
		t.Fatalf("展开浙江后应有第二列两个子项，实际 %d 列", len(p.render.rects))
	}
	r1 := p.render.rects[1][0]
	p.Tapped(&fyne.PointEvent{Position: fyne.NewPos(r1.x+r1.w/2, r1.y+r1.h/2)})
	if len(got) != 2 || got[0] != "zj" || got[1] != "hz" {
		t.Fatalf("应选中浙江/杭州，实际 %v", got)
	}
	if v := c.Value(); len(v) != 2 || v[1] != "hz" {
		t.Fatalf("Value 应更新为路径，实际 %v", v)
	}
	if c.PopupOpen() {
		t.Fatal("选中叶子后弹层应关闭")
	}
	if c.label() != "浙江 / 杭州" {
		t.Fatalf("触发器应显示路径标签，实际 %q", c.label())
	}

	// ChangeOnSelect：点击非叶子也提交并关闭
	var one []string
	c2 := NewCascader(CascaderConfig{
		Options:        opts,
		ChangeOnSelect: true,
		OnChanged:      func(v []string) { one = append([]string(nil), v...) },
	})
	w2 := test.NewWindow(container.NewVBox(c2))
	w2.Resize(fyne.NewSize(420, 240))
	defer w2.Close()
	_ = w2.Canvas().Capture()
	c2.Open()
	_ = w2.Canvas().Capture()
	rr := c2.panel.render.rects[0][1]
	c2.panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(rr.x+rr.w/2, rr.y+rr.h/2)})
	if len(one) != 1 || one[0] != "js" || c2.PopupOpen() {
		t.Fatalf("ChangeOnSelect 应提交江苏并关闭，实际 %v open=%v", one, c2.PopupOpen())
	}
}

func TestTreeSelectSingleAndMultiple(t *testing.T) {
	nodes := []TreeNode{
		{Key: "a", Title: "A", Children: []TreeNode{
			{Key: "a1", Title: "A1"},
			{Key: "a2", Title: "A2"},
		}},
		{Key: "b", Title: "B"},
	}
	var single string
	ts := NewTreeSelect(TreeSelectConfig{Nodes: nodes, DefaultExpandAll: true, OnChanged: func(k string) { single = k }})
	w := test.NewWindow(container.NewVBox(ts))
	w.Resize(fyne.NewSize(360, 260))
	defer w.Close()
	_ = w.Canvas().Capture()

	ts.Open()
	if !ts.PopupOpen() || ts.tree == nil {
		t.Fatal("Open 后应打开树弹层")
	}
	_ = w.Canvas().Capture()
	tree := ts.tree
	tree.render.Layout(tree.Size())
	rows := tree.visibleRows()
	rowIdx := -1
	for i, rr := range rows {
		if rr.key == "a1" {
			rowIdx = i
			break
		}
	}
	if rowIdx < 0 {
		t.Fatalf("未找到 a1 行，rows=%d", len(tree.render.rects))
	}
	row := tree.render.rects[rowIdx]
	tree.Tapped(&fyne.PointEvent{Position: fyne.NewPos(180, row.row.y+row.row.h/2)})
	if ts.Value() != "a1" || single != "a1" || ts.PopupOpen() {
		t.Fatalf("单选应提交 a1 并关闭，value=%q single=%q open=%v", ts.Value(), single, ts.PopupOpen())
	}
	if ts.label() != "A1" {
		t.Fatalf("单选标签应为 A1，实际 %q", ts.label())
	}

	var multi [][]string
	tm := NewTreeSelect(TreeSelectConfig{
		Nodes:            nodes,
		Multiple:         true,
		DefaultExpandAll: true,
		Values:           []string{"b"},
		OnChangedMulti:   func(v []string) { multi = append(multi, append([]string(nil), v...)) },
	})
	w2 := test.NewWindow(container.NewVBox(tm))
	w2.Resize(fyne.NewSize(360, 300))
	defer w2.Close()
	_ = w2.Canvas().Capture()
	tm.Open()
	if !tm.PopupOpen() || tm.tree == nil {
		t.Fatal("多选树选择器应打开弹层")
	}
	_ = w2.Canvas().Capture()
	tree2 := tm.tree
	tree2.render.Layout(tree2.Size())
	rows2 := tree2.visibleRows()
	idx := -1
	for i, rr := range rows2 {
		if rr.key == "a1" {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("多选树中未找到 a1")
	}
	row2 := tree2.render.rects[idx]
	tree2.Tapped(&fyne.PointEvent{Position: fyne.NewPos(row2.check.x+row2.check.w/2, row2.check.y+row2.check.h/2)})
	got := tm.SelectedValues()
	hasA1, hasB := false, false
	for _, k := range got {
		if k == "a1" {
			hasA1 = true
		}
		if k == "b" {
			hasB = true
		}
	}
	if len(got) != 2 || !hasA1 || !hasB {
		t.Fatalf("多选勾选 a1 后应包含 b 与 a1，实际 %v", got)
	}
	if len(multi) == 0 {
		t.Fatal("多选勾选应触发 OnChangedMulti")
	}
	tm.Close()
	if tm.PopupOpen() {
		t.Fatal("Close 应关闭多选树弹层")
	}
}

func TestDatePickerModesAndDisabledDate(t *testing.T) {
	initial := time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local)
	disabled := func(d time.Time) bool { return d.Before(time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local)) }
	var picked time.Time
	dp := NewDatePicker(DatePickerConfig{
		Value:        initial,
		DisabledDate: disabled,
		OnChanged:    func(v time.Time) { picked = v },
	})
	w := test.NewWindow(container.NewVBox(dp))
	w.Resize(fyne.NewSize(420, 480))
	defer w.Close()
	_ = w.Canvas().Capture()
	dp.Open()
	_ = w.Canvas().Capture()
	panel := dp.panel
	disabledIdx, enabledIdx := -1, -1
	for i, d := range panel.days {
		if d.inMonth && d.date.Day() == 10 {
			disabledIdx = i
		}
		if d.inMonth && d.date.Day() == 16 {
			enabledIdx = i
		}
	}
	if disabledIdx < 0 || enabledIdx < 0 {
		t.Fatal("未找到 12 月 10/16 日格")
	}
	cr := panel.render.cellRects[disabledIdx]
	panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(cr.x+cr.w/2, cr.y+cr.h/2)})
	if !dp.Date().Equal(initial) || !dp.PopupOpen() {
		t.Fatalf("点击禁用日期不应改变值或关闭弹层，date=%v open=%v", dp.Date(), dp.PopupOpen())
	}
	cr = panel.render.cellRects[enabledIdx]
	panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(cr.x+cr.w/2, cr.y+cr.h/2)})
	if dp.Date().Day() != 16 || picked.Day() != 16 || dp.PopupOpen() {
		t.Fatalf("点击 16 日应提交并关闭，date=%v picked=%v open=%v", dp.Date(), picked, dp.PopupOpen())
	}
	if dp.Date().Format("2006-01-02") != "2026-12-16" {
		t.Fatalf("日期格式化不符：%v", dp.Date())
	}

	// 月份模式 + 禁用月份
	var monthPicked time.Time
	mp := NewDatePicker(DatePickerConfig{
		Mode:  "month",
		Value: time.Date(2026, 3, 1, 0, 0, 0, 0, time.Local),
		DisabledDate: func(d time.Time) bool {
			return d.Month() == time.February
		},
		OnChanged: func(v time.Time) { monthPicked = v },
	})
	if mp.cfg.Format != "2006-01" || mp.cfg.Placeholder != "请选择月份" {
		t.Fatalf("月份模式默认配置不符：format=%q placeholder=%q", mp.cfg.Format, mp.cfg.Placeholder)
	}
	w2 := test.NewWindow(container.NewVBox(mp))
	w2.Resize(fyne.NewSize(420, 420))
	defer w2.Close()
	_ = w2.Canvas().Capture()
	mp.Open()
	if !mp.PopupOpen() || mp.period == nil {
		t.Fatal("月份模式应打开月份面板")
	}
	_ = w2.Canvas().Capture()
	pp := mp.period
	if pp.mode != "month" || pp.anchorYear != 2026 || len(pp.render.cellRects) != 12 {
		t.Fatalf("月份面板状态不符：mode=%q anchor=%d cells=%d", pp.mode, pp.anchorYear, len(pp.render.cellRects))
	}
	// 2 月禁用
	feb := pp.render.cellRects[1]
	pp.Tapped(&fyne.PointEvent{Position: fyne.NewPos(feb.x+feb.w/2, feb.y+feb.h/2)})
	if mp.Date().Month() != time.March || !mp.PopupOpen() {
		t.Fatalf("点击禁用月份不应改变选择，date=%v open=%v", mp.Date(), mp.PopupOpen())
	}
	apr := pp.render.cellRects[3]
	pp.Tapped(&fyne.PointEvent{Position: fyne.NewPos(apr.x+apr.w/2, apr.y+apr.h/2)})
	if mp.Date().Month() != time.April || mp.Date().Year() != 2026 || monthPicked.Month() != time.April || mp.PopupOpen() {
		t.Fatalf("选择 4 月应提交 2026-04 并关闭，date=%v picked=%v open=%v", mp.Date(), monthPicked, mp.PopupOpen())
	}
	if got := mp.Date().Format(mp.cfg.Format); got != "2026-04" {
		t.Fatalf("月份格式应为 2026-04，实际 %q", got)
	}

	// 年份模式翻页与选择
	yp := NewDatePicker(DatePickerConfig{Mode: "year", Value: time.Date(2024, 6, 1, 0, 0, 0, 0, time.Local)})
	if yp.cfg.Format != "2006" || yp.cfg.Placeholder != "请选择年份" {
		t.Fatalf("年份模式默认配置不符：format=%q placeholder=%q", yp.cfg.Format, yp.cfg.Placeholder)
	}
	w3 := test.NewWindow(container.NewVBox(yp))
	w3.Resize(fyne.NewSize(420, 360))
	defer w3.Close()
	_ = w3.Canvas().Capture()
	yp.Open()
	_ = w3.Canvas().Capture()
	yearPanel := yp.period
	if yearPanel.anchorYear != 2020 || len(yearPanel.render.cellRects) != 10 {
		t.Fatalf("年份面板应显示 2020-2029，实际 anchor=%d cells=%d", yearPanel.anchorYear, len(yearPanel.render.cellRects))
	}
	next := yearPanel.render.nextRect
	yearPanel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(next.x+next.w/2, next.y+next.h/2)})
	if yearPanel.anchorYear != 2030 {
		t.Fatalf("年份面板下一页应从 2030 开始，实际 %d", yearPanel.anchorYear)
	}
	prev := yearPanel.render.prevRect
	yearPanel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(prev.x+prev.w/2, prev.y+prev.h/2)})
	if yearPanel.anchorYear != 2020 {
		t.Fatalf("年份面板上一页应回到 2020，实际 %d", yearPanel.anchorYear)
	}
	cell := yearPanel.render.cellRects[6]
	yearPanel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(cell.x+cell.w/2, cell.y+cell.h/2)})
	if yp.Date().Year() != 2026 || yp.PopupOpen() {
		t.Fatalf("点击 2026 应提交并关闭，date=%v open=%v", yp.Date(), yp.PopupOpen())
	}
}

func TestRangePickerSelectOrderAndDisabled(t *testing.T) {
	var start, end time.Time
	var calls int
	rp := NewRangePicker(RangePickerConfig{
		OnChanged: func(s, e time.Time) {
			start, end = s, e
			calls++
		},
	})
	if rp.displayText() != "开始日期 ~ 结束日期" {
		t.Fatalf("占位文案应为「开始日期 ~ 结束日期」，实际 %q", rp.displayText())
	}
	w := test.NewWindow(container.NewVBox(rp))
	w.Resize(fyne.NewSize(440, 500))
	defer w.Close()
	_ = w.Canvas().Capture()

	rp.Open()
	if !rp.PopupOpen() || rp.panel == nil || !rp.panel.rangeMode {
		t.Fatal("Open 后应打开范围日历")
	}
	_ = w.Canvas().Capture()
	panel := rp.panel
	find := func(day int) int {
		for i, d := range panel.days {
			if d.inMonth && d.date.Day() == day {
				return i
			}
		}
		return -1
	}
	idx20, idx10 := find(20), find(10)
	if idx20 < 0 || idx10 < 0 {
		t.Fatal("未找到 12 月 10/20 日")
	}
	r20 := panel.render.cellRects[idx20]
	panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(r20.x+r20.w/2, r20.y+r20.h/2)})
	if !rp.PopupOpen() || !panel.rangeStart.Equal(dayOnly(panel.days[idx20].date)) || !panel.rangeEnd.IsZero() {
		t.Fatalf("第一次点击应暂存开始日期并保持打开，draft=%v~%v open=%v", panel.rangeStart, panel.rangeEnd, rp.PopupOpen())
	}
	if !rp.Start().IsZero() || !rp.End().IsZero() {
		t.Fatalf("未完成选择前不应提交范围，实际 start=%v end=%v", rp.Start(), rp.End())
	}
	if calls != 0 {
		t.Fatalf("第一次点击不应触发回调，calls=%d", calls)
	}
	r10 := panel.render.cellRects[idx10]
	panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(r10.x+r10.w/2, r10.y+r10.h/2)})
	if rp.PopupOpen() || calls != 1 {
		t.Fatalf("第二次点击应关闭并触发一次回调，open=%v calls=%d", rp.PopupOpen(), calls)
	}
	// 先点 20 再点 10 应自动排序为 10~20
	if start.Day() != 10 || end.Day() != 20 || rp.Start().Day() != 10 || rp.End().Day() != 20 {
		t.Fatalf("反向选择应自动排序，start=%v end=%v rp=%v~%v", start, end, rp.Start(), rp.End())
	}
	want := panel.days[idx10].date.Format("2006-01-02") + " ~ " + panel.days[idx20].date.Format("2006-01-02")
	if rp.displayText() != want {
		t.Fatalf("选择后显示文案不符：got %q want %q", rp.displayText(), want)
	}

	// 禁用日期
	before := time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local)
	rp2 := NewRangePicker(RangePickerConfig{
		DisabledDate: func(d time.Time) bool { return d.Before(before) },
	})
	w2 := test.NewWindow(container.NewVBox(rp2))
	w2.Resize(fyne.NewSize(440, 500))
	defer w2.Close()
	_ = w2.Canvas().Capture()
	rp2.Open()
	_ = w2.Canvas().Capture()
	p2 := rp2.panel
	di := -1
	for i, d := range p2.days {
		if d.inMonth && d.date.Day() == 10 {
			di = i
			break
		}
	}
	cr := p2.render.cellRects[di]
	p2.Tapped(&fyne.PointEvent{Position: fyne.NewPos(cr.x+cr.w/2, cr.y+cr.h/2)})
	if !rp2.Start().IsZero() {
		t.Fatalf("点击禁用日期不应设置开始日期，实际 %v", rp2.Start())
	}
	rp2.Close()
	rp2.SetDisabled(true)
	rp2.Open()
	if rp2.PopupOpen() {
		t.Fatal("禁用范围选择器不应打开")
	}
	rp2.SetRange(before, before.AddDate(0, 0, 2))
	if rp2.Start().Day() != 15 || rp2.End().Day() != 17 {
		t.Fatalf("SetRange 应更新起止日期，实际 %v~%v", rp2.Start(), rp2.End())
	}
	rp2.Clear()
	if !rp2.Start().IsZero() || !rp2.End().IsZero() {
		t.Fatal("Clear 应清空起止日期")
	}
}

func TestFormLayoutsAndDynamicItems(t *testing.T) {
	name := NewInput(InputConfig{Placeholder: "项目名称"})
	owner := NewInput(InputConfig{Placeholder: "负责人"})
	f := NewForm(
		FormItem{Label: "项目名称", Required: true, Control: name, Help: "用于列表展示"},
		FormItem{Label: "负责人", Control: owner, Validate: func() error {
			if owner.Text() == "" {
				return errors.New("请填写负责人")
			}
			return nil
		}},
	)
	w := test.NewWindow(container.NewVBox(f))
	w.Resize(fyne.NewSize(520, 320))
	defer w.Close()
	_ = w.Canvas().Capture()

	if f.Count() != 2 {
		t.Fatalf("表单应有 2 项，实际 %d", f.Count())
	}
	if f.Validate() || f.Error(1) != "请填写负责人" {
		t.Fatalf("校验应失败并显示负责人错误，err0=%q err1=%q", f.Error(0), f.Error(1))
	}
	if f.Error(0) != "" {
		t.Fatalf("必填但无校验函数时不应自动报错，实际 %q", f.Error(0))
	}
	name.SetText("MES 二期")
	owner.SetText("林工")
	if !f.Validate() || f.Error(1) != "" {
		t.Fatalf("填写后应校验通过，err=%q", f.Error(1))
	}

	f.SetLayout(FormHorizontal)
	f.SetLabelWidth(140)
	f.Resize(fyne.NewSize(480, f.MinSize().Height))
	_ = w.Canvas().Capture()
	if owner.Position().X != 140 {
		t.Fatalf("横向表单控件应从标签列宽 140 开始，实际 x=%v", owner.Position().X)
	}
	if owner.Size().Width <= 0 || owner.Size().Width > 480-140+1 {
		t.Fatalf("横向表单控件宽度应填满剩余列，实际 %v", owner.Size())
	}
	if f.MinSize().Width < 300 {
		t.Fatalf("横向表单最小宽度异常：%v", f.MinSize())
	}

	f.SetLayout(FormInline)
	if ms := f.MinSize(); ms.Width <= 0 || ms.Height <= 0 {
		t.Fatalf("内联表单最小尺寸异常：%v", ms)
	}
	_ = w.Canvas().Capture()

	idx := f.AddItem(FormItem{Label: "备注", Control: NewInput(InputConfig{Placeholder: "可选"})})
	if idx != 2 || f.Count() != 3 || f.Item(2).Label != "备注" {
		t.Fatalf("AddItem 应追加到索引 2，实际 idx=%d count=%d item=%+v", idx, f.Count(), f.Item(2))
	}
	if !f.RemoveItem(1) || f.Count() != 2 {
		t.Fatal("RemoveItem 应删除指定项")
	}
	if f.RemoveItem(99) {
		t.Fatal("RemoveItem 越界应返回 false")
	}
	f.SetError(0, "手动错误")
	if f.Error(0) != "手动错误" {
		t.Fatalf("SetError 应写入错误，实际 %q", f.Error(0))
	}
	f.ResetErrors()
	if f.Error(0) != "" {
		t.Fatal("ResetErrors 应清空错误")
	}
}

func TestFormListAddRemoveLimits(t *testing.T) {
	var added, removed, changed []int
	fl := NewFormList(FormListConfig{
		Items:    []fyne.CanvasObject{NewInput(InputConfig{Placeholder: "成员 1"})},
		MinItems: 1,
		MaxItems: 2,
		NewItem: func(index int) fyne.CanvasObject {
			return NewInput(InputConfig{Placeholder: "新增成员"})
		},
		OnAdd:     func(i int) { added = append(added, i) },
		OnRemove:  func(i int, _ fyne.CanvasObject) { removed = append(removed, i) },
		OnChanged: func(n int) { changed = append(changed, n) },
	})
	w := test.NewWindow(container.NewVBox(fl))
	w.Resize(fyne.NewSize(420, 320))
	defer w.Close()
	_ = w.Canvas().Capture()

	if fl.Count() != 1 || fl.MinSize().Height < 40 {
		t.Fatalf("初始 FormList 状态异常：count=%d min=%v", fl.Count(), fl.MinSize())
	}
	if !fl.Add() || fl.Count() != 2 || len(added) != 1 || added[0] != 1 {
		t.Fatalf("Add 应新增第 2 项并回调索引 1，count=%d added=%v", fl.Count(), added)
	}
	if fl.Add() {
		t.Fatal("达到 MaxItems 后 Add 应返回 false")
	}
	_ = w.Canvas().Capture()
	if len(fl.render.buttons) != 2 {
		t.Fatalf("FormList 应有 2 个删除按钮，实际 %d", len(fl.render.buttons))
	}
	if !fl.Remove(1) || fl.Count() != 1 || len(removed) != 1 || removed[0] != 1 {
		t.Fatalf("Remove(1) 应删除第 2 项并回调，count=%d removed=%v", fl.Count(), removed)
	}
	if fl.Remove(0) {
		t.Fatal("低于 MinItems 时 Remove 应返回 false")
	}
	if len(changed) != 2 || changed[0] != 2 || changed[1] != 1 {
		t.Fatalf("OnChanged 应依次收到 2,1，实际 %v", changed)
	}
	if !fl.AddItem(NewInput(InputConfig{Placeholder: "外部控件"})) || fl.Count() != 2 {
		t.Fatal("AddItem 应追加外部控件")
	}
	if fl.AddItem(nil) {
		t.Fatal("AddItem(nil) 应返回 false")
	}
}
