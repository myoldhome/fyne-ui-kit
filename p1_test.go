package fyneui

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// ── P0：自绘下拉键盘导航、弹层高度自适应 ─────────────────────────────

func TestSelectKeyboardNavigationAndFilterResize(t *testing.T) {
	opts := []SelectOption{
		{Label: "选项一", Value: "1"},
		{Label: "选项二", Value: "2", Disabled: true},
		{Label: "选项三", Value: "3"},
		{Label: "选项四", Value: "4"},
		{Label: "选项五", Value: "5"},
		{Label: "选项六", Value: "6"},
		{Label: "选项七", Value: "7"},
		{Label: "选项八", Value: "8"},
		{Label: "选项九", Value: "9"},
		{Label: "选项十", Value: "10"},
	}
	sel := NewSelect(SelectConfig{Options: opts, Multiple: true, Searchable: true})
	w := test.NewWindow(container.NewVBox(sel))
	w.Resize(fyne.NewSize(480, 620))
	defer w.Close()
	_ = w.Canvas().Capture()
	sel.Resize(fyne.NewSize(260, 32))

	sel.Open()
	if !sel.PopupOpen() || sel.panel == nil || sel.drop == nil {
		t.Fatal("Open 后应打开自绘下拉面板")
	}
	_ = w.Canvas().Capture()
	initialH := sel.drop.Size().Height
	if initialH <= 8*selectRowH+8 {
		t.Fatalf("10 个选项时应限制为 8 行高度并滚动，实际高度 %v", initialH)
	}
	// 初始高亮第一项；按下键应跳过禁用项到达第三项。
	if opt, ok := sel.panel.ActiveOption(); !ok || opt.Value != "1" {
		t.Fatalf("初始高亮应为第一项，实际 %+v ok=%v", opt, ok)
	}
	if !sel.panelKey(&fyne.KeyEvent{Name: fyne.KeyDown}) {
		t.Fatal("KeyDown 应被面板消费")
	}
	if opt, _ := sel.panel.ActiveOption(); opt.Value != "3" {
		t.Fatalf("按下键应跳过禁用项到选项三，实际 %+v", opt)
	}
	// 回车选择选项三（多选保持打开）
	if !sel.panelKey(&fyne.KeyEvent{Name: fyne.KeyReturn}) {
		t.Fatal("回车应被面板消费")
	}
	if len(sel.SelectedValues()) != 1 || sel.SelectedValues()[0] != "3" {
		t.Fatalf("回车后应选中选项三，实际 %v", sel.SelectedValues())
	}
	// 过滤后弹层高度收缩
	sel.search.SetText("十")
	sel.resizePanel()
	shrunkH := sel.drop.Size().Height
	if shrunkH >= initialH {
		t.Fatalf("过滤为 1 项后弹层应收缩：before=%v after=%v", initialH, shrunkH)
	}
	if shrunkH != selectRowH+8+41 {
		t.Fatalf("1 项搜索弹层高度应为 %v，实际 %v", selectRowH+8+41, shrunkH)
	}
	// 过滤无结果时仍保留一行高度，不塌陷
	sel.search.SetText("不存在")
	sel.resizePanel()
	if h := sel.drop.Size().Height; h != selectRowH+8+41 {
		t.Fatalf("无结果时弹层应保持一行高度 %v，实际 %v", selectRowH+8+41, h)
	}
	// Esc 关闭
	if !sel.panelKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) {
		t.Fatal("Esc 应被面板消费")
	}
	if sel.PopupOpen() {
		t.Fatal("Esc 后下拉应关闭")
	}

	// 不可搜索的多选面板：无搜索框时通过面板自身处理键盘
	sel2 := NewSelect(SelectConfig{Options: opts, Multiple: true})
	w2 := test.NewWindow(container.NewVBox(sel2))
	w2.Resize(fyne.NewSize(480, 620))
	defer w2.Close()
	_ = w2.Canvas().Capture()
	sel2.Resize(fyne.NewSize(240, 32))
	sel2.Open()
	if !sel2.PopupOpen() || sel2.panel == nil {
		t.Fatal("不可搜索多选应打开自绘面板")
	}
	_ = w2.Canvas().Capture()
	sel2.panel.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	sel2.panel.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if len(sel2.SelectedValues()) != 1 || sel2.SelectedValues()[0] != "3" {
		t.Fatalf("面板自身键盘应选择下一可用项，实际 %v", sel2.SelectedValues())
	}
	sel2.panel.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if sel2.PopupOpen() {
		t.Fatal("面板 TypedKey Esc 应关闭下拉")
	}
}

func TestAutoCompleteKeyboardSelect(t *testing.T) {
	var selected []string
	ac := NewAutoComplete(AutoCompleteConfig{
		Options:    []string{"apple", "apricot", "banana"},
		OnSelected: func(s string) { selected = append(selected, s) },
	})
	w := test.NewWindow(container.NewVBox(ac))
	w.Resize(fyne.NewSize(420, 320))
	defer w.Close()
	_ = w.Canvas().Capture()
	ac.Resize(fyne.NewSize(240, 32))
	ac.input.entry.SetText("ap")
	if !ac.PopupOpen() || ac.panel == nil {
		t.Fatal("输入匹配应打开候选面板")
	}
	_ = w.Canvas().Capture()
	ac.input.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	ac.input.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if ac.PopupOpen() {
		t.Fatal("回车选择后候选应关闭")
	}
	if ac.Text() != "apricot" {
		t.Fatalf("按下键再回车应选中 apricot，实际 %q", ac.Text())
	}
	if len(selected) != 1 || selected[0] != "apricot" {
		t.Fatalf("OnSelected 应收到 apricot，实际 %v", selected)
	}
	// Esc 关闭
	ac.input.entry.SetText("a")
	if !ac.PopupOpen() {
		t.Fatal("输入 a 应重新打开候选")
	}
	ac.input.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if ac.PopupOpen() {
		t.Fatal("Esc 应关闭候选面板")
	}
}

func TestRangePickerDraftCleanupOnClose(t *testing.T) {
	rp := NewRangePicker(RangePickerConfig{Format: "2006-01-02"})
	w := test.NewWindow(container.NewVBox(rp))
	w.Resize(fyne.NewSize(440, 500))
	defer w.Close()
	_ = w.Canvas().Capture()

	rp.Open()
	_ = w.Canvas().Capture()
	panel := rp.panel
	if panel == nil {
		t.Fatal("应打开范围日历")
	}
	find := func(day int) int {
		for i, d := range panel.days {
			if d.inMonth && d.date.Day() == day {
				return i
			}
		}
		return -1
	}
	idx := find(10)
	if idx < 0 {
		t.Fatal("未找到 10 日")
	}
	cr := panel.render.cellRects[idx]
	panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(cr.x+cr.w/2, cr.y+cr.h/2)})
	if panel.rangeAnchor.IsZero() || !rp.PopupOpen() {
		t.Fatal("第一次点击应只写入草稿并保持打开")
	}
	rp.Close()
	if rp.PopupOpen() || rp.panel != nil {
		t.Fatal("Close 应清理弹层与面板引用")
	}
	if !rp.Start().IsZero() || !rp.End().IsZero() {
		t.Fatalf("关闭后不应提交未完成的草稿，start=%v end=%v", rp.Start(), rp.End())
	}
	// 重新打开后草稿必须清空
	rp.Open()
	_ = w.Canvas().Capture()
	p2 := rp.panel
	if p2 == nil || !p2.rangeAnchor.IsZero() || !p2.rangeStart.IsZero() || !p2.rangeEnd.IsZero() {
		t.Fatalf("重新打开应清除范围草稿，anchor=%v range=%v~%v", p2.rangeAnchor, p2.rangeStart, p2.rangeEnd)
	}
	// 已有范围时：修改第一项草稿后关闭，重新打开仍回到已提交范围
	start := time.Date(2026, 12, 5, 0, 0, 0, 0, time.Local)
	end := time.Date(2026, 12, 15, 0, 0, 0, 0, time.Local)
	rp.SetRange(start, end)
	p2.onRange = nil // 防止测试中第二次点击提交
	// 用新面板重新打开（Close 已关闭旧面板）
	rp.Close()
	rp.Open()
	_ = w.Canvas().Capture()
	p3 := rp.panel
	if !p3.rangeAnchor.Equal(dayOnly(start)) || !p3.rangeStart.Equal(dayOnly(start)) || !p3.rangeEnd.Equal(dayOnly(end)) {
		t.Fatalf("重新打开应恢复已提交范围，anchor=%v range=%v~%v", p3.rangeAnchor, p3.rangeStart, p3.rangeEnd)
	}
}

func TestFormListRelayoutOnAddRemove(t *testing.T) {
	fl := NewFormList(FormListConfig{
		MinItems: 1,
		MaxItems: 3,
		Items:    []fyne.CanvasObject{NewInput(InputConfig{Placeholder: "成员 1"})},
		NewItem: func(i int) fyne.CanvasObject {
			return widget.NewLabel("成员")
		},
	})
	below := widget.NewLabel("下方内容")
	root := container.NewVBox(fl, below)
	w := test.NewWindow(root)
	w.Resize(fyne.NewSize(520, 500))
	defer w.Close()
	_ = w.Canvas().Capture()

	h1 := fl.MinSize().Height
	belowY1 := below.Position().Y
	if !fl.Add() {
		t.Fatal("应允许添加一行")
	}
	_ = w.Canvas().Capture()
	if fl.Count() != 2 {
		t.Fatalf("添加后应为 2 行，实际 %d", fl.Count())
	}
	if fl.MinSize().Height <= h1 {
		t.Fatalf("添加后最小高度应增加：before=%v after=%v", h1, fl.MinSize().Height)
	}
	if fl.Size().Height != fl.MinSize().Height {
		t.Fatalf("添加后 FormList 自身高度应同步为最小高度：size=%v min=%v", fl.Size().Height, fl.MinSize().Height)
	}
	belowY2 := below.Position().Y
	if belowY2 <= belowY1 {
		t.Fatalf("添加行后父容器应重排，下方控件 Y 应下移：before=%v after=%v", belowY1, belowY2)
	}
	ctrl1 := fl.Controls()[1]
	if ctrl1.Position().Y <= fl.Controls()[0].Position().Y {
		t.Fatalf("第二行应布局在第一行下方：%v vs %v", ctrl1.Position().Y, fl.Controls()[0].Position().Y)
	}
	_ = w.Canvas().Capture()
	if !fl.Add() {
		t.Fatal("应允许添加第三行")
	}
	if fl.Add() {
		t.Fatal("达到 MaxItems 后不应继续添加")
	}
	if !fl.Remove(1) || fl.Count() != 2 {
		t.Fatalf("删除后应为 2 行，实际 %d", fl.Count())
	}
	_ = w.Canvas().Capture()
	if fl.MinSize().Height != h1+maxFloat(0, 32)*0 {
		// 高度应随行数回落：两行高于一行基线
		if fl.MinSize().Height <= h1 {
			t.Fatalf("删除一行后高度应仍大于一行基线：%v", fl.MinSize().Height)
		}
	}
	if !fl.Remove(1) || fl.Count() != 1 {
		t.Fatalf("删除到 1 行应成功，实际 %d", fl.Count())
	}
	if fl.Remove(0) {
		t.Fatal("低于 MinItems 时不应继续删除")
	}
}

// ── P1：Table 列筛选 / 汇总 / 树形 / 列宽 / 编辑 ──────────────────────

func TestTableFilterAndSummary(t *testing.T) {
	rows := []TableRow{
		{"id": "1", "name": "A 任务", "status": "进行中", "progress": "30"},
		{"id": "2", "name": "B 任务", "status": "已完成", "progress": "100"},
		{"id": "3", "name": "C 任务", "status": "进行中", "progress": "60"},
	}
	cols := []Column{
		{Key: "name", Title: "名称", Weight: 2, Filterable: true},
		{Key: "status", Title: "状态", Weight: 1, Filterable: true},
		{Key: "progress", Title: "进度", Weight: 1, Sortable: true},
	}
	tbl := NewTable(TableConfig{
		Columns: cols, Rows: rows, Selection: SelectionMulti,
		Summary: func(rs []TableRow) TableRow {
			total := 0
			for _, r := range rs {
				switch v := r["progress"].(type) {
				case string:
					if len(v) > 0 {
						total += int(v[len(v)-1] - '0')
					}
				}
			}
			return TableRow{"name": "筛选合计", "progress": "P"}
		},
	})
	w := test.NewWindow(tbl)
	w.Resize(fyne.NewSize(640, 360))
	defer w.Close()
	_ = w.Canvas().Capture()
	if !tbl.hasSummary || tbl.summaryRow == nil || tbl.summaryRow["name"] != "筛选合计" {
		t.Fatalf("应计算汇总行，实际 %+v", tbl.summaryRow)
	}
	if tbl.render == nil || tbl.render.summary == nil {
		t.Fatal("渲染器应包含汇总行控件")
	}
	// 汇总行位于表格底部
	tbl.Resize(fyne.NewSize(640, 300))
	tbl.render.Layout(fyne.NewSize(640, 300))
	if tbl.render.summary.Position().Y != 300-tableSummaryH {
		t.Fatalf("汇总行应固定在底部，实际 Y=%v", tbl.render.summary.Position().Y)
	}
	// 列筛选
	tbl.SetFilter("status", []string{"进行中"})
	if len(tbl.entries) != 2 {
		t.Fatalf("按状态筛选后应有 2 行，实际 %d", len(tbl.entries))
	}
	if got := tbl.ActiveFilters()["status"]; len(got) != 1 || got[0] != "进行中" {
		t.Fatalf("ActiveFilters 不正确：%v", got)
	}
	_ = w.Canvas().Capture()
	// 打开筛选面板并通过面板点击切换值
	headerCell0 := tbl.header.cells[1]
	tbl.openFilterPopup(1, headerCell0)
	if tbl.filterPop == nil || tbl.filterPane == nil {
		t.Fatal("应打开列筛选面板")
	}
	_ = w.Canvas().Capture()
	pane := tbl.filterPane
	// 选项排序后：已完成、进行中；点击第一项（已完成）追加筛选
	pane.Tapped(&fyne.PointEvent{Position: fyne.NewPos(20, 4+tableFilterRowH/2)})
	if len(tbl.entries) != 3 {
		t.Fatalf("同列多选值应取并集，实际 %d 行", len(tbl.entries))
	}
	// 点击其它列筛选图标坐标应打开弹层（模拟表头筛选按钮点击）
	tbl.closeFilterPopup()
	_ = w.Canvas().Capture()
	cell := tbl.header.cells[0]
	cell.Resize(fyne.NewSize(240, uikitHeadHeightForTest()))
	cell.render.Layout(cell.Size())
	r := cell.filterRect
	if r.w == 0 {
		t.Fatal("筛选按钮布局区域应存在")
	}
	cell.Tapped(&fyne.PointEvent{Position: fyne.NewPos(r.x+r.w/2, r.y+r.h/2)})
	if tbl.filterPop == nil || tbl.filterCol != 0 {
		t.Fatal("点击筛选图标应打开对应列筛选面板")
	}
	_ = w.Canvas().Capture()
	// 清除筛选
	tbl.ClearFilters()
	if len(tbl.entries) != 3 || len(tbl.ActiveFilters()) != 0 {
		t.Fatalf("ClearFilters 后应恢复 3 行，实际 %d", len(tbl.entries))
	}
	// 筛选为空时也应保留汇总行
	tbl.SetFilter("status", []string{"不存在"})
	if len(tbl.entries) != 0 || !tbl.hasSummary {
		t.Fatalf("筛选为空时应返回 0 行并保留汇总行：entries=%d hasSummary=%v", len(tbl.entries), tbl.hasSummary)
	}
	_ = w.Canvas().Capture()
	tbl.ClearFilters()
}

func uikitHeadHeightForTest() float32 { return 32 }

func TestTableTreeColumnResizeAndEditing(t *testing.T) {
	rows := []TableRow{
		{"id": "p1", "name": "项目 A", "status": "进行中", "progress": "30", "children": []TableRow{
			{"id": "t1", "name": "任务 A1", "status": "进行中", "progress": "40"},
			{"id": "t2", "name": "任务 A2", "status": "已完成", "progress": "100"},
		}},
		{"id": "p2", "name": "项目 B", "status": "已完成", "progress": "90"},
	}
	cols := []Column{
		{Key: "name", Title: "名称", Weight: 2, Resizable: true, Filterable: true},
		{Key: "status", Title: "状态", Weight: 1, Filterable: true},
		{Key: "progress", Title: "进度", Weight: 1, Editable: true},
	}
	var expandedKey string
	var expandedVal bool
	editCalls := 0
	tbl := NewTable(TableConfig{
		Columns: cols, Rows: rows, TreeChildrenKey: "children",
		OnExpand: func(key string, expanded bool) { expandedKey, expandedVal = key, expanded },
		OnCellEdited: func(rowKey, colKey, value string) bool {
			editCalls++
			return value != "拒绝"
		},
	})
	w := test.NewWindow(tbl)
	w.Resize(fyne.NewSize(700, 360))
	defer w.Close()
	_ = w.Canvas().Capture()
	if len(tbl.entries) != 2 {
		t.Fatalf("树形表格默认折叠应显示 2 个根节点，实际 %d", len(tbl.entries))
	}
	if tbl.entries[0].depth != 0 || !tbl.entries[0].hasChildren || tbl.entries[0].expanded {
		t.Fatalf("根节点状态不正确：%+v", tbl.entries[0])
	}
	// 展开 p1
	tbl.Expand("p1")
	if len(tbl.entries) != 4 {
		t.Fatalf("展开 p1 后应有 4 行，实际 %d", len(tbl.entries))
	}
	if expandedKey != "p1" || !expandedVal {
		t.Fatalf("OnExpand 回调不正确：key=%q val=%v", expandedKey, expandedVal)
	}
	if tbl.entries[1].depth != 1 || tbl.entries[1].key != "t1" {
		t.Fatalf("子节点层级/键不正确：%+v", tbl.entries[1])
	}
	_ = w.Canvas().Capture()
	// 树形筛选自动展示匹配路径及祖先
	tbl.SetFilter("status", []string{"已完成"})
	if len(tbl.entries) != 3 {
		t.Fatalf("筛选已完成应显示 p1、t2、p2 共 3 行，实际 %d: %+v", len(tbl.entries), tbl.entries)
	}
	if tbl.entries[0].key != "p1" || !tbl.entries[0].expanded || tbl.entries[1].key != "t2" {
		t.Fatalf("筛选应自动展开匹配路径，实际 %+v", tbl.entries)
	}
	_ = w.Canvas().Capture()
	tbl.ClearFilters()
	// 点击单元格展开区域折叠
	if tbl.render == nil {
		t.Fatal("应已创建渲染器")
	}
	tbl.Collapse("p1")
	if len(tbl.entries) != 2 {
		t.Fatalf("折叠后应剩 2 行，实际 %d", len(tbl.entries))
	}
	cell := newTableCell(tbl, 0, cols[0])
	cell.Resize(fyne.NewSize(240, 34))
	_ = cell.CreateRenderer()
	tbl.Expand("p1")
	// 重新渲染单元格绑定到子行/根行
	cell.setEntry(Cell{Text: "项目 A"}, tbl.entries[0], true)
	cell.Resize(fyne.NewSize(240, 34))
	cell.render.Layout(cell.Size())
	tr := cell.toggleRect
	if tr.w == 0 {
		t.Fatal("树节点首列应布局展开箭头区域")
	}
	cell.Tapped(&fyne.PointEvent{Position: fyne.NewPos(tr.x+tr.w/2, tr.y+tr.h/2)})
	if len(tbl.entries) != 2 {
		t.Fatalf("点击展开箭头应收起 p1，实际 %d 行", len(tbl.entries))
	}
	_ = w.Canvas().Capture()

	// 列宽拖拽
	header := tbl.header
	header.Resize(fyne.NewSize(600, 36))
	header.render.Layout(header.Size())
	before := tbl.colWidths(600)
	grip := tbl.header.cells[0].grip
	if grip == nil {
		t.Fatal("Resizable 列应存在拖拽手柄")
	}
	grip.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 60}})
	after := tbl.colWidths(600)
	if after[0] <= before[0] {
		t.Fatalf("向右拖拽应加宽第一列：before=%v after=%v", before[0], after[0])
	}
	if after[1] <= 0 || after[2] <= 0 {
		t.Fatalf("剩余列应仍分配宽度：%v", after)
	}
	// 最小宽度约束
	grip.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: -9999}})
	clamped := tbl.colWidths(600)
	if clamped[0] < 56 {
		t.Fatalf("第一列不应小于最小宽度 56，实际 %v", clamped[0])
	}
	_ = w.Canvas().Capture()

	// 单元格编辑
	tbl.Expand("p1")
	if !tbl.OpenCellEditor("t1", "progress") || !tbl.EditPopupOpen() {
		t.Fatal("Editable 列应打开编辑弹层")
	}
	_ = w.Canvas().Capture()
	if tbl.editInput == nil {
		t.Fatal("编辑弹层应包含输入框")
	}
	tbl.editInput.SetText("55")
	if !tbl.CommitEdit() {
		t.Fatal("提交合法编辑应成功")
	}
	if tbl.EditPopupOpen() {
		t.Fatal("提交成功后编辑弹层应关闭")
	}
	var t1 TableRow
	for _, e := range tbl.entries {
		if e.key == "t1" {
			t1 = e.row
		}
	}
	if t1["progress"] != "55" {
		t.Fatalf("编辑应写回行数据，实际 %v", t1["progress"])
	}
	if editCalls != 1 {
		t.Fatalf("OnCellEdited 应调用一次，实际 %d", editCalls)
	}
	// 取消丢弃草稿
	tbl.OpenCellEditor("t1", "progress")
	tbl.editInput.SetText("999")
	tbl.CancelEdit()
	if tbl.EditPopupOpen() {
		t.Fatal("CancelEdit 应关闭弹层")
	}
	for _, e := range tbl.entries {
		if e.key == "t1" && e.row["progress"] != "55" {
			t.Fatalf("取消编辑不应修改数据，实际 %v", e.row["progress"])
		}
	}
	// 回调拒绝：保持弹层打开
	tbl.OpenCellEditor("t1", "progress")
	tbl.editInput.SetText("拒绝")
	if tbl.CommitEdit() {
		t.Fatal("OnCellEdited 返回 false 时应拒绝提交")
	}
	if !tbl.EditPopupOpen() {
		t.Fatal("被拒绝时应保持编辑弹层打开")
	}
	tbl.CancelEdit()
	// 非 Editable 列不可编辑
	if tbl.OpenCellEditor("t1", "name") {
		t.Fatal("非 Editable 列不应打开编辑器")
	}
}

// ── P1：Tree 半选 / 严格模式 / 搜索 / 懒加载 ──────────────────────────

func TestTreeHalfCheckStrictSearchAndLazyLoad(t *testing.T) {
	nodes := []TreeNode{
		{Key: "a", Title: "设计", Children: []TreeNode{
			{Key: "a1", Title: "平面设计"},
			{Key: "a2", Title: "前端开发", Children: []TreeNode{{Key: "a2x", Title: "组件库"}}},
		}},
		{Key: "b", Title: "后端开发"},
	}
	tr := NewTree(TreeConfig{Nodes: nodes, Checkable: true, DefaultExpandAll: true})
	tr.Resize(fyne.NewSize(360, 240))
	w := test.NewWindow(tr)
	w.Resize(fyne.NewSize(400, 260))
	defer w.Close()
	_ = w.Canvas().Capture()
	// 只勾选一个子项，父节点应显示半选
	tr.SetCheckedKeys("a1")
	rows := tr.visibleRows()
	byKey := map[string]treeRow{}
	for _, r := range rows {
		byKey[r.key] = r
	}
	if !byKey["a"].indeterminate || byKey["a"].checked {
		t.Fatalf("a 应处于半选状态：%+v", byKey["a"])
	}
	if byKey["a2"].checked || byKey["a2"].indeterminate {
		t.Fatalf("a2 尚未勾选子项，应为未选：%+v", byKey["a2"])
	}
	_ = w.Canvas().Capture()
	// 勾选 a：半选状态下首次点击应级联勾选全部子节点
	tr.toggleChecked("a")
	byKey = map[string]treeRow{}
	for _, r := range tr.visibleRows() {
		byKey[r.key] = r
	}
	if !byKey["a"].checked || byKey["a"].indeterminate || !byKey["a2"].checked {
		t.Fatalf("勾选 a 后整个子树应全选：a=%+v a2=%+v", byKey["a"], byKey["a2"])
	}
	if got := tr.CheckedKeys(); len(got) != 4 {
		t.Fatalf("勾选父节点后 CheckedKeys 应包含 4 个节点，实际 %v", got)
	}
	_ = w.Canvas().Capture()
	// 取消一个叶子后父节点逐级回退为半选并从 CheckedKeys 移除
	tr.toggleChecked("a2x")
	byKey = map[string]treeRow{}
	for _, r := range tr.visibleRows() {
		byKey[r.key] = r
	}
	if byKey["a"].checked || !byKey["a"].indeterminate || byKey["a2"].checked || byKey["a2"].indeterminate {
		t.Fatalf("取消 a2x 后 a 应为半选、a2（仅一个子节点）应为未选：a=%+v a2=%+v", byKey["a"], byKey["a2"])
	}
	if got := tr.CheckedKeys(); len(got) != 1 || got[0] != "a1" {
		t.Fatalf("CheckedKeys 不应包含半选父节点，实际 %v", got)
	}
	// 再勾选 a2x 恢复全选与父节点回写
	tr.toggleChecked("a2x")
	byKey = map[string]treeRow{}
	for _, r := range tr.visibleRows() {
		byKey[r.key] = r
	}
	if !byKey["a"].checked || byKey["a"].indeterminate {
		t.Fatalf("重新勾选 a2x 后父节点应全选：%+v", byKey["a"])
	}
	if got := tr.CheckedKeys(); len(got) != 4 {
		t.Fatalf("全选后 CheckedKeys 应包含 4 个节点，实际 %v", got)
	}
	_ = w.Canvas().Capture()

	// CheckStrictly：父子互不影响
	strict := NewTree(TreeConfig{Nodes: nodes, Checkable: true, CheckStrictly: true, DefaultExpandAll: true})
	strict.toggleChecked("a")
	if got := strict.CheckedKeys(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("CheckStrictly 下勾选父节点不应级联子节点，实际 %v", got)
	}
	strictRows := strict.visibleRows()
	for _, r := range strictRows {
		if r.key != "a" && r.checked {
			t.Fatalf("CheckStrictly 下子节点不应被勾选：%+v", r)
		}
		if r.indeterminate {
			t.Fatalf("CheckStrictly 不应出现半选：%+v", r)
		}
	}

	// 搜索过滤：显示匹配节点与祖先
	tr.SetSearch("组件")
	rows = tr.visibleRows()
	if len(rows) != 3 || rows[0].key != "a" || rows[1].key != "a2" || rows[2].key != "a2x" {
		t.Fatalf("搜索「组件」应显示 a > a2 > a2x 共 3 行，实际 %+v", rows)
	}
	if tr.SearchKeyword() != "组件" {
		t.Fatalf("SearchKeyword 应返回当前关键字，实际 %q", tr.SearchKeyword())
	}
	tr.ClearSearch()
	if len(tr.visibleRows()) != 5 {
		t.Fatalf("清除搜索后应恢复 5 行，实际 %d", len(tr.visibleRows()))
	}
	tr.SetSearch("不存在")
	if len(tr.visibleRows()) != 0 {
		t.Fatalf("无匹配时不应显示任何行，实际 %d", len(tr.visibleRows()))
	}
	tr.ClearSearch()

	// 懒加载：LoadData 只调用一次
	loads := 0
	lazy := NewTree(TreeConfig{
		Nodes: []TreeNode{
			{Key: "r1", Title: "根节点"},
			{Key: "r2", Title: "叶子", IsLeaf: true},
		},
		LoadData: func(key string) []TreeNode {
			loads++
			if key == "r1" {
				return []TreeNode{{Key: "c1", Title: "子节点 1", IsLeaf: true}, {Key: "c2", Title: "子节点 2", IsLeaf: true}}
			}
			return nil
		},
	})
	lazy.Resize(fyne.NewSize(320, 200))
	lw := test.NewWindow(lazy)
	defer lw.Close()
	_ = lw.Canvas().Capture()
	initRows := lazy.visibleRows()
	if len(initRows) != 2 || !initRows[0].hasKids || initRows[1].hasKids {
		t.Fatalf("懒加载根节点应可展开，IsLeaf 不应有箭头：%+v", initRows)
	}
	lr := lazy.render.rects[0]
	lazy.Tapped(&fyne.PointEvent{Position: fyne.NewPos(lr.toggle.x+lr.toggle.w/2, lr.toggle.y+lr.toggle.h/2)})
	if loads != 1 {
		t.Fatalf("首次展开应调用 LoadData 一次，实际 %d", loads)
	}
	got := lazy.visibleRows()
	if len(got) != 4 || got[1].key != "c1" || got[2].key != "c2" {
		t.Fatalf("展开后应显示 4 行，实际 %+v", got)
	}
	if got[1].hasKids {
		t.Fatalf("懒加载返回的普通节点已 Loaded，不应再显示展开箭头：%+v", got[1])
	}
	_ = lw.Canvas().Capture()
	// 折叠再展开不重复加载
	lr = lazy.render.rects[0]
	lazy.Tapped(&fyne.PointEvent{Position: fyne.NewPos(lr.toggle.x+lr.toggle.w/2, lr.toggle.y+lr.toggle.h/2)})
	lr = lazy.render.rects[0]
	lazy.Tapped(&fyne.PointEvent{Position: fyne.NewPos(lr.toggle.x+lr.toggle.w/2, lr.toggle.y+lr.toggle.h/2)})
	if loads != 1 {
		t.Fatalf("已加载节点折叠后再展开不应重复调用 LoadData，实际 %d 次", loads)
	}
}

// ── P1：Upload 队列 / 并发 / 取消 / 重试 / 拖放 ───────────────────────

func waitFor(t *testing.T, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal(msg)
}

func TestUploadAsyncQueueCancelRetryAndAccept(t *testing.T) {
	u := NewUpload(UploadConfig{Accept: ".pdf,.png"})
	if u.AddFile("note.txt", 10) {
		t.Fatal("扩展名不在 Accept 内应拒绝")
	}
	if !u.AddFile("doc.pdf", 10) || u.Files()[0].Status != UploadDone {
		t.Fatal("无 UploadFunc 时应保持同步完成行为")
	}

	var uploadedMu sync.Mutex
	var uploaded []string
	var failed []string
	gate := make(chan struct{})
	var calls int32
	u2 := NewUpload(UploadConfig{
		Concurrency: 1, Multiple: true,
		UploadFunc: func(f UploadFile, report func(int)) error {
			atomic.AddInt32(&calls, 1)
			if f.Name == "slow.pdf" {
				<-gate
				report(100)
				return nil
			}
			if f.Name == "bad.pdf" {
				report(30)
				return errors.New("网络错误")
			}
			if f.Name == "queued.pdf" {
				report(50)
				return nil
			}
			return nil
		},
		OnUploaded: func(f UploadFile) {
			uploadedMu.Lock()
			uploaded = append(uploaded, f.Name)
			uploadedMu.Unlock()
		},
		OnFailed: func(f UploadFile) {
			uploadedMu.Lock()
			failed = append(failed, f.Name)
			uploadedMu.Unlock()
		},
	})
	w := test.NewWindow(container.NewVBox(u2))
	w.Resize(fyne.NewSize(640, 360))
	defer w.Close()
	_ = w.Canvas().Capture()

	if !u2.AddFile("slow.pdf", 100) {
		t.Fatal("应添加 slow.pdf")
	}
	waitFor(t, func() bool {
		fs := u2.Files()
		return len(fs) == 1 && fs[0].Status == UploadUploading
	}, "slow.pdf 应进入上传中")
	if !u2.AddFile("queued.pdf", 100) {
		t.Fatal("应添加 queued.pdf")
	}
	_ = w.Canvas().Capture()
	// 并发上限为 1：queued 应保持待上传
	if fs := u2.Files(); fs[1].Status != UploadPending {
		t.Fatalf("并发为 1 时第二个文件应为待上传，实际 %+v", fs[1])
	}
	// 取消排队中的文件
	if !u2.Cancel(1) {
		t.Fatal("应能取消待上传文件")
	}
	if fs := u2.Files(); fs[1].Status != UploadCanceled {
		t.Fatalf("取消后状态应为 UploadCanceled，实际 %+v", fs[1])
	}
	_ = w.Canvas().Capture()
	close(gate)
	waitFor(t, func() bool {
		fs := u2.Files()
		return fs[0].Status == UploadDone && fs[0].Percent == 100
	}, "slow.pdf 完成后应为已完成")
	if fs := u2.Files(); fs[1].Status != UploadCanceled {
		t.Fatalf("已取消文件不应被启动上传，实际 %+v", fs[1])
	}
	// 重试已取消文件
	if !u2.Retry(1) {
		t.Fatal("已取消文件应可重试")
	}
	waitFor(t, func() bool {
		fs := u2.Files()
		return fs[1].Status == UploadDone && fs[1].Percent == 100
	}, "重试后 queued.pdf 应完成")
	// 失败与重试
	if !u2.AddFile("bad.pdf", 10) {
		t.Fatal("应添加 bad.pdf")
	}
	waitFor(t, func() bool {
		fs := u2.Files()
		return len(fs) == 3 && fs[2].Status == UploadError
	}, "bad.pdf 应失败")
	if fs := u2.Files(); fs[2].Error != "网络错误" {
		t.Fatalf("失败原因应为网络错误，实际 %q", fs[2].Error)
	}
	_ = w.Canvas().Capture()
	// 失败行提供重试图标
	if u2.render == nil || len(u2.render.rows) != 3 || u2.render.rows[2].retry == nil {
		t.Fatal("失败文件行应渲染重试图标")
	}
	// 失败后重试仍会再次失败（回调固定返回错误），验证可重入且不会卡死
	if !u2.Retry(2) {
		t.Fatal("失败文件应可重试")
	}
	waitFor(t, func() bool {
		fs := u2.Files()
		return fs[2].Status == UploadError
	}, "重试失败文件应再次回到失败")
	if !u2.Cancel(2) {
		t.Fatal("失败文件也应允许取消")
	}
	uploadedMu.Lock()
	defer uploadedMu.Unlock()
	if len(uploaded) != 2 {
		t.Fatalf("成功回调应收到 slow 与 queued 两次，实际 %v", uploaded)
	}
	if len(failed) == 0 {
		t.Fatal("失败回调应被触发")
	}
}

func TestUploadHandleDropAndRetrySync(t *testing.T) {
	u := NewUpload(UploadConfig{MaxSizeMB: 1})
	u.AddFile("big.bin", 2<<20)
	files := u.Files()
	if len(files) == 0 || files[0].Status != UploadError {
		t.Fatalf("超限文件应标记失败，实际 %+v", files)
	}
	if !u.Retry(0) {
		t.Fatal("无 UploadFunc 时 Retry 应直接成功")
	}
	if f := u.Files()[0]; f.Status != UploadDone || f.Percent != 100 || f.Error != "" {
		t.Fatalf("无 UploadFunc 重试后应标记完成，实际 %+v", f)
	}
	u2 := NewUpload(UploadConfig{Multiple: true})
	uris := []fyne.URI{
		storage.NewFileURI("/tmp/one.txt"),
		storage.NewFileURI("/tmp/two.txt"),
	}
	if n := u2.HandleDrop(uris); n != 2 {
		t.Fatalf("HandleDrop 应加入 2 个文件，实际 %d", n)
	}
	if len(u2.Files()) != 2 {
		t.Fatalf("拖放后应有 2 个文件，实际 %d", len(u2.Files()))
	}
	u3 := NewUpload(UploadConfig{Multiple: false})
	if n := u3.HandleDrop(uris); n != 1 {
		t.Fatalf("单选时 HandleDrop 只应加入 1 个文件，实际 %d", n)
	}
	w := test.NewWindow(container.NewVBox(u2))
	w.Resize(fyne.NewSize(640, 300))
	defer w.Close()
	u2.AttachDrop(w)
}
