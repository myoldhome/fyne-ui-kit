package fyneui

import (
	"fmt"
	"image/color"
	"sort"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "gitee.com/oldhome/fyne-ui-kit/theme"
)

// SelectionMode 是表格行选择模式。
type SelectionMode int

const (
	SelectionNone SelectionMode = iota
	SelectionSingle
	SelectionMulti
)

// Cell 是单元格的展示数据：纯文本，或带预设色的标签。
type Cell struct {
	Text   string
	Tag    bool
	Preset Preset
}

// TableRow 是一行数据（列 Key → 值）。
type TableRow map[string]any

// Column 是列定义。Weight 为相对宽度权重（<=0 按 1 处理）。
type Column struct {
	Key      string
	Title    string
	Weight   float32
	Align    fyne.TextAlign
	Sortable bool
	Render   func(row TableRow) Cell // 可选：自定义单元格文本/标签
}

// TableConfig 是表格配置。
type TableConfig struct {
	Columns            []Column
	Rows               []TableRow
	RowKey             string // 行唯一键字段名，默认 "id"
	Selection          SelectionMode
	EmptyText          string
	OnRowTapped        func(index int, row TableRow)
	OnSelectionChanged func(keys []string)
}

type tableEntry struct {
	key string
	row TableRow
}

// Table 是数据表格（对应 Ant Design Table）：固定表头、虚拟滚动行、排序、行选择、空状态。
type Table struct {
	widget.BaseWidget
	cfg      TableConfig
	entries  []tableEntry
	selected map[string]bool
	sortCol  int
	sortAsc  bool
	header   *tableHeader
	render   *tableRenderer
}

// NewTable 创建表格。
func NewTable(cfg TableConfig) *Table {
	if cfg.RowKey == "" {
		cfg.RowKey = "id"
	}
	if cfg.EmptyText == "" {
		cfg.EmptyText = "暂无数据"
	}
	t := &Table{cfg: cfg, selected: map[string]bool{}, sortCol: -1, sortAsc: true}
	t.header = newTableHeader(t)
	t.rebuild()
	t.ExtendBaseWidget(t)
	return t
}

func (t *Table) rowKey(row TableRow, idx int) string {
	if v, ok := row[t.cfg.RowKey]; ok && v != nil {
		return fmt.Sprint(v)
	}
	return fmt.Sprintf("row-%d", idx)
}

// rebuild 按当前排序状态重算可见行。
func (t *Table) rebuild() {
	t.entries = make([]tableEntry, 0, len(t.cfg.Rows))
	for i, r := range t.cfg.Rows {
		t.entries = append(t.entries, tableEntry{key: t.rowKey(r, i), row: r})
	}
	if t.sortCol >= 0 && t.sortCol < len(t.cfg.Columns) {
		col := t.cfg.Columns[t.sortCol]
		asc := t.sortAsc
		sort.SliceStable(t.entries, func(i, j int) bool {
			a := cellText(col, t.entries[i].row)
			b := cellText(col, t.entries[j].row)
			af, aerr := strconv.ParseFloat(strings.TrimSpace(a), 64)
			bf, berr := strconv.ParseFloat(strings.TrimSpace(b), 64)
			var less bool
			if aerr == nil && berr == nil {
				less = af < bf
			} else {
				less = strings.Compare(a, b) < 0
			}
			if asc {
				return less
			}
			return !less
		})
	}
}

func cellText(col Column, row TableRow) string {
	if col.Render != nil {
		return col.Render(row).Text
	}
	if v, ok := row[col.Key]; ok && v != nil {
		return fmt.Sprint(v)
	}
	return ""
}

func cellData(col Column, row TableRow) Cell {
	if col.Render != nil {
		return col.Render(row)
	}
	return Cell{Text: cellText(col, row)}
}

// SetRows 替换数据（保持当前排序与选中键）。
func (t *Table) SetRows(rows []TableRow) {
	t.cfg.Rows = rows
	t.rebuild()
	t.refreshView()
}

// Rows 返回当前数据（原始顺序）。
func (t *Table) Rows() []TableRow { return t.cfg.Rows }

// SelectedKeys 返回当前选中的行键。
func (t *Table) SelectedKeys() []string {
	out := make([]string, 0, len(t.selected))
	for _, e := range t.entries {
		if t.selected[e.key] {
			out = append(out, e.key)
		}
	}
	return out
}

// ClearSelection 清空选择。
func (t *Table) ClearSelection() {
	t.selected = map[string]bool{}
	t.refreshView()
}

func (t *Table) sortBy(colIdx int) {
	if colIdx < 0 || colIdx >= len(t.cfg.Columns) || !t.cfg.Columns[colIdx].Sortable {
		return
	}
	if t.sortCol == colIdx {
		t.sortAsc = !t.sortAsc
	} else {
		t.sortCol = colIdx
		t.sortAsc = true
	}
	t.rebuild()
	t.refreshView()
}

func (t *Table) rowTapped(e tableEntry) {
	idx := -1
	for i, x := range t.entries {
		if x.key == e.key {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	changed := false
	switch t.cfg.Selection {
	case SelectionSingle:
		if !t.selected[e.key] {
			t.selected = map[string]bool{e.key: true}
			changed = true
		}
	case SelectionMulti:
		if t.selected[e.key] {
			delete(t.selected, e.key)
		} else {
			t.selected[e.key] = true
		}
		changed = true
	}
	if t.cfg.OnRowTapped != nil {
		t.cfg.OnRowTapped(idx, e.row)
	}
	if changed && t.cfg.OnSelectionChanged != nil {
		t.cfg.OnSelectionChanged(t.SelectedKeys())
	}
	t.refreshView()
}

// colWidths 按权重把总宽度分给各列。
func (t *Table) colWidths(total float32) []float32 {
	n := len(t.cfg.Columns)
	if n == 0 {
		return nil
	}
	if total <= 0 {
		total = 600
	}
	sum := float32(0)
	ws := make([]float32, n)
	for i, c := range t.cfg.Columns {
		w := c.Weight
		if w <= 0 {
			w = 1
		}
		ws[i] = w
		sum += w
	}
	out := make([]float32, n)
	used := float32(0)
	for i := range ws {
		if i == n-1 {
			out[i] = total - used
		} else {
			out[i] = float32(int(total*ws[i]/sum + 0.5))
			used += out[i]
		}
	}
	return out
}

func (t *Table) refreshView() {
	if t.render != nil {
		t.render.sync()
	}
	if t.header != nil {
		t.header.Refresh()
	}
	t.Refresh()
}

// Refresh 重绘表格。
func (t *Table) Refresh() { t.BaseWidget.Refresh() }

func (t *Table) CreateRenderer() fyne.WidgetRenderer {
	if t.render == nil {
		r := &tableRenderer{owner: t}
		r.list = widget.NewList(
			func() int { return len(t.entries) },
			func() fyne.CanvasObject { return newTableRow(t) },
			func(id widget.ListItemID, o fyne.CanvasObject) {
				row := o.(*tableRow)
				if int(id) < len(t.entries) {
					row.setEntry(t.entries[id])
				}
			},
		)
		r.list.HideSeparators = true
		r.empty = NewEmpty(EmptyConfig{Text: t.cfg.EmptyText})
		t.render = r
		r.sync()
	}
	return t.render
}

type tableRenderer struct {
	owner *Table
	list  *widget.List
	empty *Empty
}

func (r *tableRenderer) bodyTop() float32 { return uikit.TableHeadHeight }

func (r *tableRenderer) Layout(size fyne.Size) {
	// 表头高度固定，主体填满剩余区域
	h := size.Width
	r.owner.header.Resize(fyne.NewSize(h, uikit.TableHeadHeight))
	r.owner.header.Move(fyne.NewPos(0, 0))
	by := r.bodyTop()
	bh := size.Height - by
	if bh < 0 {
		bh = 0
	}
	if len(r.owner.entries) == 0 {
		r.list.Hide()
		r.empty.Show()
		r.empty.Resize(fyne.NewSize(size.Width, bh))
		r.empty.Move(fyne.NewPos(0, by))
	} else {
		r.empty.Hide()
		r.list.Show()
		r.list.Resize(fyne.NewSize(size.Width, bh))
		r.list.Move(fyne.NewPos(0, by))
	}
}

func (r *tableRenderer) MinSize() fyne.Size {
	n := len(r.owner.cfg.Columns)
	if n == 0 {
		n = 1
	}
	rows := len(r.owner.entries)
	if rows > 5 {
		rows = 5
	}
	h := uikit.TableHeadHeight + float32(rows)*uikit.TableRowHeight
	if rows == 0 {
		h += 96
	}
	return fyne.NewSize(float32(n)*96, h)
}

func (r *tableRenderer) Refresh() {
	r.sync()
	r.owner.header.Refresh()
	r.list.Refresh()
	r.empty.Refresh()
	r.Layout(r.owner.Size())
}

func (r *tableRenderer) sync() {
	r.list.HideSeparators = true
	// list 数据量变化需通过 Refresh 触发重新构建行
	if r.owner.header != nil {
		r.owner.header.sync()
	}
}

func (r *tableRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.header, r.list, r.empty}
}

func (r *tableRenderer) Destroy() {}

// ── 表头 ────────────────────────────────────────────────────────────

type tableHeader struct {
	widget.BaseWidget
	table *Table
	cells []*headerCell
	bg    *canvas.Rectangle
	line  *canvas.Rectangle
}

func newTableHeader(t *Table) *tableHeader {
	h := &tableHeader{table: t}
	for i, c := range t.cfg.Columns {
		h.cells = append(h.cells, newHeaderCell(t, i, c))
	}
	h.ExtendBaseWidget(h)
	return h
}

func (h *tableHeader) CreateRenderer() fyne.WidgetRenderer {
	h.bg = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM)
	h.line = canvas.NewRectangle(color.Black)
	h.sync()
	return &tableHeaderRenderer{owner: h}
}

func (h *tableHeader) sync() {
	if h.bg == nil {
		return
	}
	p := paletteOfWidget(h)
	h.bg.FillColor = p.Surface1
	h.bg.StrokeColor = color.Transparent
	h.line.FillColor = p.Border
	h.bg.Refresh()
	h.line.Refresh()
	for _, c := range h.cells {
		c.sync()
	}
}

func (h *tableHeader) Refresh() {
	if h.bg == nil {
		h.CreateRenderer()
		return
	}
	h.sync()
	h.bg.Refresh()
	h.line.Refresh()
}

type tableHeaderRenderer struct {
	owner *tableHeader
}

func (r *tableHeaderRenderer) Layout(size fyne.Size) {
	h := r.owner
	h.bg.Resize(fyne.NewSize(size.Width, uikit.TableHeadHeight-1))
	h.bg.Move(fyne.NewPos(0, 0))
	h.line.Resize(fyne.NewSize(size.Width, 1))
	h.line.Move(fyne.NewPos(0, uikit.TableHeadHeight-1))
	widths := h.table.colWidths(size.Width)
	x := float32(0)
	for i, c := range h.cells {
		w := float32(0)
		if i < len(widths) {
			w = widths[i]
		}
		c.Resize(fyne.NewSize(w, uikit.TableHeadHeight-1))
		c.Move(fyne.NewPos(x, 0))
		x += w
	}
}

func (r *tableHeaderRenderer) MinSize() fyne.Size {
	return fyne.NewSize(float32(len(r.owner.cells))*96, uikit.TableHeadHeight)
}

func (r *tableHeaderRenderer) Refresh() {
	r.owner.sync()
	r.Layout(r.owner.Size())
}

func (r *tableHeaderRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.owner.bg, r.owner.line}
	for _, c := range r.owner.cells {
		objs = append(objs, c)
	}
	return objs
}

func (r *tableHeaderRenderer) Destroy() {}

type headerCell struct {
	widget.BaseWidget
	table  *Table
	colIdx int
	col    Column
	hover  bool
	bg     *canvas.Rectangle
	title  *canvas.Text
	arrow  *canvas.Text
}

var (
	_ fyne.Tappable     = (*headerCell)(nil)
	_ desktop.Hoverable = (*headerCell)(nil)
)

func newHeaderCell(t *Table, idx int, col Column) *headerCell {
	c := &headerCell{table: t, colIdx: idx, col: col}
	c.ExtendBaseWidget(c)
	return c
}

func (c *headerCell) CreateRenderer() fyne.WidgetRenderer {
	c.bg = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM/2)
	c.title = textObj(c.col.Title, uikit.FS12, color.Black, true)
	c.arrow = textObj("△", 10, color.Black, false)
	c.sync()
	return &headerCellRenderer{owner: c}
}

func (c *headerCell) sync() {
	if c.bg == nil {
		return
	}
	p := paletteOfWidget(c)
	c.bg.FillColor = color.Transparent
	if c.hover && c.col.Sortable {
		c.bg.FillColor = p.Hover
	}
	c.bg.Refresh()
	c.title.Text = c.col.Title
	c.title.Color = p.Text2
	c.title.TextSize = uikit.FS12
	c.title.Refresh()
	if c.col.Sortable {
		c.arrow.Show()
		if c.table.sortCol == c.colIdx {
			if c.table.sortAsc {
				c.arrow.Text = "▲"
			} else {
				c.arrow.Text = "▼"
			}
			c.arrow.Color = p.Accent
		} else {
			c.arrow.Text = "△"
			c.arrow.Color = p.Text3
		}
	} else {
		c.arrow.Hide()
	}
	c.arrow.Refresh()
}

func (c *headerCell) Tapped(*fyne.PointEvent)        { c.table.sortBy(c.colIdx) }
func (c *headerCell) MouseIn(*desktop.MouseEvent)    { c.hover = true; c.sync() }
func (c *headerCell) MouseMoved(*desktop.MouseEvent) {}
func (c *headerCell) MouseOut()                      { c.hover = false; c.sync() }

type headerCellRenderer struct {
	owner *headerCell
}

func (r *headerCellRenderer) Layout(size fyne.Size) {
	c := r.owner
	c.bg.Resize(size)
	c.bg.Move(fyne.NewPos(0, 0))
	pad := uikit.Spacing3
	tw := measure(c.col.Title, uikit.FS12, true).Width
	aw := float32(0)
	if c.col.Sortable {
		aw = 14
	}
	c.title.Resize(fyne.NewSize(tw+2, size.Height))
	c.title.Move(fyne.NewPos(pad, (size.Height-uikit.FS12*1.35)/2))
	c.arrow.Resize(fyne.NewSize(aw, size.Height))
	c.arrow.Move(fyne.NewPos(pad+tw+3, (size.Height-12)/2))
}

func (r *headerCellRenderer) MinSize() fyne.Size {
	return fyne.NewSize(measure(r.owner.col.Title, uikit.FS12, true).Width+40, uikit.TableHeadHeight-1)
}

func (r *headerCellRenderer) Refresh() {
	r.owner.sync()
	if r.owner.bg != nil {
		r.owner.bg.Refresh()
	}
}

func (r *headerCellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.title, r.owner.arrow}
}

func (r *headerCellRenderer) Destroy() {}

// ── 数据行 ──────────────────────────────────────────────────────────

type tableRow struct {
	widget.BaseWidget
	table    *Table
	entry    tableEntry
	cells    []*tableCell
	hover    bool
	selected bool
	bg       *canvas.Rectangle
	line     *canvas.Rectangle
}

var (
	_ fyne.Tappable     = (*tableRow)(nil)
	_ desktop.Hoverable = (*tableRow)(nil)
)

func newTableRow(t *Table) *tableRow {
	r := &tableRow{table: t}
	for _, col := range t.cfg.Columns {
		r.cells = append(r.cells, newTableCell(col))
	}
	r.ExtendBaseWidget(r)
	return r
}

func (r *tableRow) CreateRenderer() fyne.WidgetRenderer {
	r.bg = newRoundRect(color.Transparent, color.Transparent, 0, 0)
	r.line = canvas.NewRectangle(color.Black)
	r.sync()
	return &tableRowRenderer{owner: r}
}

func (r *tableRow) setEntry(e tableEntry) {
	r.entry = e
	r.hover = false
	r.selected = r.table.selected[e.key]
	for i, c := range r.cells {
		if i < len(r.table.cfg.Columns) {
			c.set(cellData(r.table.cfg.Columns[i], e.row))
		}
	}
	r.sync()
}

func (r *tableRow) sync() {
	if r.bg == nil {
		return
	}
	p := paletteOfWidget(r)
	switch {
	case r.selected:
		r.bg.FillColor = p.AccentSoft
	case r.hover:
		r.bg.FillColor = p.Hover
	default:
		r.bg.FillColor = color.Transparent
	}
	r.line.FillColor = p.Border
	r.bg.Refresh()
	r.line.Refresh()
	for _, c := range r.cells {
		c.sync()
	}
}

func (r *tableRow) Tapped(*fyne.PointEvent) {
	r.table.rowTapped(r.entry)
}
func (r *tableRow) MouseIn(*desktop.MouseEvent)    { r.hover = true; r.sync() }
func (r *tableRow) MouseMoved(*desktop.MouseEvent) {}
func (r *tableRow) MouseOut()                      { r.hover = false; r.sync() }

type tableRowRenderer struct {
	owner *tableRow
}

func (r *tableRowRenderer) Layout(size fyne.Size) {
	row := r.owner
	row.bg.Resize(size)
	row.bg.Move(fyne.NewPos(0, 0))
	row.line.Resize(fyne.NewSize(size.Width, 1))
	row.line.Move(fyne.NewPos(0, size.Height-1))
	widths := row.table.colWidths(size.Width)
	x := float32(0)
	for i, c := range row.cells {
		w := float32(0)
		if i < len(widths) {
			w = widths[i]
		}
		c.Resize(fyne.NewSize(w, size.Height-1))
		c.Move(fyne.NewPos(x, 0))
		x += w
	}
}

func (r *tableRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(320, uikit.TableRowHeight)
}

func (r *tableRowRenderer) Refresh() {
	r.owner.sync()
	if r.owner.bg != nil {
		r.owner.bg.Refresh()
	}
}

func (r *tableRowRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.owner.bg, r.owner.line}
	for _, c := range r.owner.cells {
		objs = append(objs, c)
	}
	return objs
}

func (r *tableRowRenderer) Destroy() {}

// tableCell 是表格内的单元格：纯文本或标签。
type tableCell struct {
	widget.BaseWidget
	col    Column
	cell   Cell
	bg     *canvas.Rectangle
	txt    *canvas.Text
	render *tableCellRenderer
}

func newTableCell(col Column) *tableCell {
	c := &tableCell{col: col}
	c.ExtendBaseWidget(c)
	return c
}

func (c *tableCell) CreateRenderer() fyne.WidgetRenderer {
	c.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)
	c.txt = textObj("", uikit.FS13, color.Black, false)
	c.render = &tableCellRenderer{owner: c}
	c.sync()
	return c.render
}

func (c *tableCell) set(d Cell) {
	c.cell = d
	c.sync()
	// 行控件复用时会先布局再更新数据，标签/纯文本切换后需要重新布局一次。
	if c.render != nil && c.Size().Width > 0 {
		c.render.Layout(c.Size())
	}
}

func (c *tableCell) sync() {
	if c.bg == nil {
		return
	}
	p := paletteOfWidget(c)
	c.txt.Text = c.cell.Text
	c.txt.TextSize = uikit.FS13
	c.txt.Alignment = c.col.Align
	if c.cell.Tag {
		fg, soft, text := presetColors(p, c.cell.Preset)
		c.bg.Show()
		c.bg.FillColor = soft
		c.bg.StrokeColor = withAlpha(text, 0.22)
		c.bg.StrokeWidth = 1
		c.bg.CornerRadius = uikit.RadiusSM
		c.bg.Refresh()
		c.txt.Color = text
		_ = fg
	} else {
		c.bg.Hide()
		c.txt.Color = p.Text
	}
	c.txt.Refresh()
}

type tableCellRenderer struct {
	owner *tableCell
}

func (r *tableCellRenderer) Layout(size fyne.Size) {
	c := r.owner
	pad := uikit.Spacing3
	rowH := size.Height
	if c.cell.Tag {
		tw := measure(c.cell.Text, uikit.FS12, false).Width
		bw := tw + uikit.Spacing2*2
		bh := float32(20)
		x := pad
		if c.col.Align == fyne.TextAlignCenter {
			x = (size.Width - bw) / 2
		} else if c.col.Align == fyne.TextAlignTrailing {
			x = size.Width - pad - bw
		}
		c.bg.Resize(fyne.NewSize(bw, bh))
		c.bg.Move(fyne.NewPos(x, (rowH-bh)/2))
		c.txt.TextSize = uikit.FS12
		c.txt.Resize(fyne.NewSize(bw, bh))
		c.txt.Alignment = fyne.TextAlignCenter
		c.txt.Move(fyne.NewPos(x, (rowH-12*1.35)/2))
		return
	}
	c.txt.Resize(fyne.NewSize(size.Width-pad*2, rowH))
	c.txt.Move(fyne.NewPos(pad, (rowH-uikit.FS13*1.35)/2))
}

func (r *tableCellRenderer) MinSize() fyne.Size { return fyne.NewSize(48, uikit.TableRowHeight) }
func (r *tableCellRenderer) Refresh()           { r.owner.sync() }
func (r *tableCellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.txt}
}
func (r *tableCellRenderer) Destroy() {}
