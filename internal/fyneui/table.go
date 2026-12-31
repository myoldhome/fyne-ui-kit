package fyneui

import (
	"fmt"
	"image/color"
	"sort"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	fyneTheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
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

// ColumnFixed 是列的固定（冻结）位置：左右固定列在列宽分配与展示顺序中贴住表格两侧。
type ColumnFixed int

const (
	ColumnFixedNone ColumnFixed = iota
	ColumnFixedLeft
	ColumnFixedRight
)

// Column 是列定义。Weight 为相对宽度权重（<=0 按 1 处理）；Width > 0 时作为初始固定列宽。
type Column struct {
	Key        string
	Title      string
	Weight     float32
	Width      float32 // 初始列宽（像素）；>0 时优先于 Weight
	MinWidth   float32 // 拖拽调整列宽时的最小宽度，默认 56
	Resizable  bool    // 是否允许拖动列右边缘调整宽度
	Align      fyne.TextAlign
	Sortable   bool
	Filterable bool                    // 是否允许在表头打开列筛选面板
	Editable   bool                    // 是否允许双击编辑（纯文本单元格）
	Fixed      ColumnFixed             // 固定列位置；Left 恒贴左、Right 恒贴右，不参与弹性缩放
	Render     func(TableRow) Cell     // 可选：自定义单元格文本/标签
	Sorter     func(a, b TableRow) int // 可选：自定义排序比较器（对应 Ant Design 列 sorter）
}

// TableConfig 是表格配置。
type TableConfig struct {
	Columns               []Column
	Rows                  []TableRow
	RowKey                string // 行唯一键字段名，默认 "id"
	Selection             SelectionMode
	EmptyText             string
	TreeChildrenKey       string // 非空时按该字段（[]TableRow）渲染为树形表格
	ExpandedKeys          []string
	DefaultExpandAll      bool
	ExpandedRowRender     func(row TableRow, index int) fyne.CanvasObject // 非空时启用可展开行，返回行下方详情内容
	RowExpandable         func(row TableRow) bool                         // 可选：控制某行是否允许展开
	ExpandedRowKeys       []string                                        // 初始展开的行键
	OnRowExpand           func(key string, expanded bool)                 // 行展开/收起回调
	Summary               func(rows []TableRow) TableRow                  // 非空时在底部显示汇总行（rows 为当前过滤/排序后的行）
	OnRowTapped           func(index int, row TableRow)
	OnSelectionChanged    func(keys []string)
	OnExpand              func(key string, expanded bool)
	OnCellEdited          func(rowKey, colKey, value string) bool // 返回 false 拒绝修改
	TableKey              string                                  // 列宽持久化键（配合 WidthStore）
	ColumnWidths          map[string]float32                      // 初始列宽（列 Key → 像素），优先级低于 WidthStore 中已存记录
	WidthStore            ColumnWidthStore                        // 可选：列宽持久化存储
	OnColumnWidthsChanged func(widths map[string]float32)         // 列宽变化回调（拖拽/SetColumnWidth(s)/Reset）
}

type tableEntry struct {
	key           string
	row           TableRow
	depth         int
	hasChildren   bool
	expanded      bool
	parentKey     string
	srcIndex      int
	rowExpandable bool
	rowExpanded   bool
	detail        bool
	detailObj     fyne.CanvasObject
}

// Table 是数据表格（对应 Ant Design Table）：固定表头、虚拟滚动行、排序、行选择、空状态、
// 列宽拖拽、列筛选、汇总行、树形数据、可展开行、固定列、列宽持久化与可编辑单元格。
type Table struct {
	widget.BaseWidget
	cfg          TableConfig
	entries      []tableEntry
	selected     map[string]bool
	sortCol      int
	sortAsc      bool
	widths       map[int]float32
	filters      map[string]map[string]bool
	expanded     map[string]bool
	rowExpanded  map[string]bool
	summaryRow   TableRow
	hasSummary   bool
	filterPop    *widget.PopUp
	filterPane   *tableFilterPanel
	filterCol    int
	editPop      *widget.PopUp
	editInput    *Input
	editKey      string
	editCol      string
	header       *tableHeader
	render       *tableRenderer
	emptyTextSet bool
	localeSub    *localeSubscription
}

// NewTable 创建表格。EmptyText 为空时使用当前 locale 的 table.empty 文案。
func NewTable(cfg TableConfig) *Table {
	if cfg.RowKey == "" {
		cfg.RowKey = "id"
	}
	textSet := cfg.EmptyText != ""
	if !textSet {
		cfg.EmptyText = LocaleText(LocaleKeyTableEmpty)
	}
	t := &Table{cfg: cfg, selected: map[string]bool{}, sortCol: -1, sortAsc: true,
		widths: map[int]float32{}, filters: map[string]map[string]bool{}, expanded: map[string]bool{},
		rowExpanded: map[string]bool{}, emptyTextSet: textSet}
	for i, c := range cfg.Columns {
		if c.Width > 0 {
			t.widths[i] = c.Width
		}
	}
	t.applyColumnWidthMap(cfg.ColumnWidths)
	if cfg.WidthStore != nil && cfg.TableKey != "" {
		t.applyColumnWidthMap(cfg.WidthStore.LoadWidths(cfg.TableKey))
	}
	for _, k := range cfg.ExpandedKeys {
		t.expanded[k] = true
	}
	if cfg.DefaultExpandAll && cfg.TreeChildrenKey != "" {
		t.expandAllKeys(cfg.Rows)
	}
	if cfg.ExpandedRowRender != nil {
		for _, k := range cfg.ExpandedRowKeys {
			t.rowExpanded[k] = true
		}
	}
	t.header = newTableHeader(t)
	t.rebuild()
	t.ExtendBaseWidget(t)
	return t
}

func (t *Table) expandAllKeys(rows []TableRow) {
	for _, r := range rows {
		kids := tableChildren(r, t.cfg.TreeChildrenKey)
		if len(kids) == 0 {
			continue
		}
		if v, ok := r[t.cfg.RowKey]; ok && v != nil {
			t.expanded[fmt.Sprint(v)] = true
		}
		t.expandAllKeys(kids)
	}
}

func tableChildren(row TableRow, key string) []TableRow {
	if key == "" || row == nil {
		return nil
	}
	switch v := row[key].(type) {
	case []TableRow:
		return v
	case []map[string]any:
		out := make([]TableRow, 0, len(v))
		for _, m := range v {
			out = append(out, TableRow(m))
		}
		return out
	}
	return nil
}

func (t *Table) rowKey(row TableRow, idx int) string {
	if v, ok := row[t.cfg.RowKey]; ok && v != nil {
		return fmt.Sprint(v)
	}
	return fmt.Sprintf("row-%d", idx)
}

func cloneTableRow(row TableRow) TableRow {
	out := make(TableRow, len(row))
	for k, v := range row {
		out[k] = v
	}
	return out
}

func (t *Table) colIndex(key string) int {
	for i, c := range t.cfg.Columns {
		if c.Key == key {
			return i
		}
	}
	return -1
}

// rowMatchesFilters 判断一行是否满足所有启用的列筛选（同列多个值之间为“或”，不同列之间为“与”）。
func (t *Table) rowMatchesFilters(row TableRow) bool {
	for key, vals := range t.filters {
		if len(vals) == 0 {
			continue
		}
		idx := t.colIndex(key)
		if idx < 0 {
			continue
		}
		text := cellText(t.cfg.Columns[idx], row)
		if !vals[text] {
			return false
		}
	}
	return true
}

func (t *Table) hasActiveFilters() bool {
	for _, v := range t.filters {
		if len(v) > 0 {
			return true
		}
	}
	return false
}

// filterTree 递归过滤树形数据：保留匹配节点及其祖先；无筛选时原样返回。
func (t *Table) filterTree(rows []TableRow) []TableRow {
	if !t.hasActiveFilters() {
		return rows
	}
	out := make([]TableRow, 0, len(rows))
	for _, r := range rows {
		kids := tableChildren(r, t.cfg.TreeChildrenKey)
		var keptKids []TableRow
		if len(kids) > 0 {
			keptKids = t.filterTree(kids)
		}
		match := t.rowMatchesFilters(r)
		if !match && len(keptKids) == 0 {
			continue
		}
		if len(kids) > 0 {
			clone := cloneTableRow(r)
			clone[t.cfg.TreeChildrenKey] = keptKids
			out = append(out, clone)
		} else {
			out = append(out, r)
		}
	}
	return out
}

func (t *Table) rowCanExpand(row TableRow) bool {
	if t.cfg.ExpandedRowRender == nil {
		return false
	}
	if t.cfg.RowExpandable != nil {
		return t.cfg.RowExpandable(row)
	}
	return true
}

func (t *Table) appendDetailEntry(parent tableEntry, srcIndex int) {
	var obj fyne.CanvasObject
	if t.cfg.ExpandedRowRender != nil {
		obj = t.cfg.ExpandedRowRender(parent.row, srcIndex)
	}
	t.entries = append(t.entries, tableEntry{
		key: parent.key + "\x00detail", row: parent.row, depth: parent.depth,
		parentKey: parent.key, srcIndex: srcIndex, detail: true, detailObj: obj,
	})
}

// rebuild 按当前筛选、树展开、排序与行展开状态重算可见行。
func (t *Table) rebuild() {
	t.entries = make([]tableEntry, 0, len(t.cfg.Rows))
	if t.cfg.TreeChildrenKey != "" {
		filterActive := t.hasActiveFilters()
		roots := t.filterTree(t.cfg.Rows)
		rowIdx := 0
		var walk func(rows []TableRow, depth int, parent, prefix string)
		walk = func(rows []TableRow, depth int, parent, prefix string) {
			for i, r := range rows {
				key := t.rowKey(r, i)
				if _, ok := r[t.cfg.RowKey]; !ok && prefix != "" {
					key = prefix + "/" + key
				}
				kids := tableChildren(r, t.cfg.TreeChildrenKey)
				hasKids := len(kids) > 0
				exp := t.expanded[key]
				if filterActive && hasKids {
					exp = true
				}
				srcIdx := rowIdx
				rowIdx++
				e := tableEntry{key: key, row: r, depth: depth, hasChildren: hasKids,
					expanded: exp && hasKids, parentKey: parent, srcIndex: srcIdx}
				e.rowExpandable = t.rowCanExpand(r)
				e.rowExpanded = e.rowExpandable && t.rowExpanded[key]
				t.entries = append(t.entries, e)
				if e.rowExpanded {
					t.appendDetailEntry(e, srcIdx)
				}
				if hasKids && exp {
					childPrefix := key
					if prefix != "" {
						childPrefix = prefix + "/" + key
					}
					walk(kids, depth+1, key, childPrefix)
				}
			}
		}
		walk(roots, 0, "", "")
		t.updateSummary()
		return
	}
	base := make([]tableEntry, 0, len(t.cfg.Rows))
	filterActive := t.hasActiveFilters()
	for i, r := range t.cfg.Rows {
		if filterActive && !t.rowMatchesFilters(r) {
			continue
		}
		key := t.rowKey(r, i)
		e := tableEntry{key: key, row: r, srcIndex: i}
		e.rowExpandable = t.rowCanExpand(r)
		e.rowExpanded = e.rowExpandable && t.rowExpanded[key]
		base = append(base, e)
	}
	if t.sortCol >= 0 && t.sortCol < len(t.cfg.Columns) {
		col := t.cfg.Columns[t.sortCol]
		asc := t.sortAsc
		sort.SliceStable(base, func(i, j int) bool {
			cmp := tableCellCompare(col, base[i].row, base[j].row)
			if asc {
				return cmp < 0
			}
			return cmp > 0
		})
	}
	for _, e := range base {
		t.entries = append(t.entries, e)
		if e.rowExpanded {
			t.appendDetailEntry(e, e.srcIndex)
		}
	}
	t.updateSummary()
}

func (t *Table) findRowByKey(key string) (TableRow, int, bool) {
	var walk func(rows []TableRow, prefix string) (TableRow, int, bool)
	walk = func(rows []TableRow, prefix string) (TableRow, int, bool) {
		for i, r := range rows {
			k := t.rowKey(r, i)
			full := k
			if _, ok := r[t.cfg.RowKey]; !ok && prefix != "" {
				full = prefix + "/" + k
			}
			if full == key {
				return r, i, true
			}
			if kids := tableChildren(r, t.cfg.TreeChildrenKey); len(kids) > 0 {
				childPrefix := full
				if prefix != "" {
					childPrefix = prefix + "/" + full
				}
				if row, idx, ok := walk(kids, childPrefix); ok {
					return row, idx, true
				}
			}
		}
		return nil, 0, false
	}
	return walk(t.cfg.Rows, "")
}

func (t *Table) updateSummary() {
	if t.cfg.Summary == nil {
		t.summaryRow = nil
		t.hasSummary = false
		return
	}
	rows := make([]TableRow, 0, len(t.entries))
	for _, e := range t.entries {
		if e.detail {
			continue
		}
		rows = append(rows, e.row)
	}
	t.summaryRow = t.cfg.Summary(rows)
	t.hasSummary = t.summaryRow != nil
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

// SetRows 替换数据（保持当前排序、筛选、展开与选中键）。
func (t *Table) SetRows(rows []TableRow) {
	t.cfg.Rows = rows
	t.rebuild()
	t.refreshView()
}

// Rows 返回当前数据（原始顺序）。
func (t *Table) Rows() []TableRow { return t.cfg.Rows }

// SelectedKeys 返回当前选中的行键：可见行按展示顺序在前，被筛选/折叠隐藏的选中键按字典序追加在后。
func (t *Table) SelectedKeys() []string {
	out := make([]string, 0, len(t.selected))
	seen := make(map[string]bool, len(t.selected))
	for _, e := range t.entries {
		if e.detail {
			continue
		}
		if t.selected[e.key] {
			out = append(out, e.key)
			seen[e.key] = true
		}
	}
	hidden := make([]string, 0)
	for k, on := range t.selected {
		if on && !seen[k] {
			hidden = append(hidden, k)
		}
	}
	sort.Strings(hidden)
	return append(out, hidden...)
}

// ClearSelection 清空选择。
func (t *Table) ClearSelection() {
	t.selected = map[string]bool{}
	t.refreshView()
}

// tableCellCompare 比较两行在指定列上的顺序。
// 优先使用列的 Sorter；否则数值（含 "72%" 这类百分比文本）按数值比较，其余按字典序。
func tableCellCompare(col Column, a, b TableRow) int {
	if col.Sorter != nil {
		return col.Sorter(a, b)
	}
	sa := strings.TrimSpace(cellText(col, a))
	sb := strings.TrimSpace(cellText(col, b))
	af, aerr := parseSortFloat(sa)
	bf, berr := parseSortFloat(sb)
	if aerr == nil && berr == nil {
		switch {
		case af < bf:
			return -1
		case af > bf:
			return 1
		default:
			return 0
		}
	}
	return strings.Compare(sa, sb)
}

func parseSortFloat(s string) (float64, error) {
	t := strings.TrimSpace(s)
	t = strings.TrimSuffix(t, "%")
	return strconv.ParseFloat(strings.TrimSpace(t), 64)
}

func (t *Table) sortBy(colIdx int) {
	if colIdx < 0 || colIdx >= len(t.cfg.Columns) || !t.cfg.Columns[colIdx].Sortable {
		return
	}
	if t.cfg.TreeChildrenKey != "" {
		// 树形表格保持层级顺序，不做跨层级排序。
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
	if e.detail {
		return
	}
	idx := -1
	for i, x := range t.entries {
		if !x.detail && x.key == e.key {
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

// ── 树形展开 ────────────────────────────────────────────────────────

// ToggleExpanded 切换树节点的展开状态。
func (t *Table) ToggleExpanded(key string) {
	if _, ok := t.expanded[key]; ok {
		delete(t.expanded, key)
	} else {
		t.expanded[key] = true
	}
	exp := t.expanded[key]
	t.rebuild()
	t.refreshView()
	if t.cfg.OnExpand != nil {
		t.cfg.OnExpand(key, exp)
	}
}

// Expand 展开指定节点。
func (t *Table) Expand(key string) {
	if t.expanded[key] {
		return
	}
	t.expanded[key] = true
	t.rebuild()
	t.refreshView()
	if t.cfg.OnExpand != nil {
		t.cfg.OnExpand(key, true)
	}
}

// Collapse 收起指定节点。
func (t *Table) Collapse(key string) {
	if !t.expanded[key] {
		return
	}
	delete(t.expanded, key)
	t.rebuild()
	t.refreshView()
	if t.cfg.OnExpand != nil {
		t.cfg.OnExpand(key, false)
	}
}

// ExpandAll 展开所有含子节点的节点。
func (t *Table) ExpandAll() {
	t.expandAllKeys(t.cfg.Rows)
	t.rebuild()
	t.refreshView()
}

// CollapseAll 收起所有节点。
func (t *Table) CollapseAll() {
	t.expanded = map[string]bool{}
	t.rebuild()
	t.refreshView()
}

// SetExpandedKeys 设置展开的节点键（不触发 OnExpand）。
func (t *Table) SetExpandedKeys(keys []string) {
	t.expanded = map[string]bool{}
	for _, k := range keys {
		t.expanded[k] = true
	}
	t.rebuild()
	t.refreshView()
}

// ExpandedKeys 返回当前展开的节点键（按字典序）。
func (t *Table) ExpandedKeys() []string {
	out := make([]string, 0, len(t.expanded))
	for k, v := range t.expanded {
		if v {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// ── 展开行（Ant Design expandable rows）──────────────────────────────

// rowExpandAllowed 判断指定行当前是否允许展开。
func (t *Table) rowExpandAllowed(key string) bool {
	if t.cfg.ExpandedRowRender == nil {
		return false
	}
	row, _, ok := t.findRowByKey(key)
	return ok && t.rowCanExpand(row)
}

// ExpandRow 展开指定数据行的详情区域（独立于树形节点的展开状态）。
func (t *Table) ExpandRow(key string) {
	if !t.rowExpandAllowed(key) || t.rowExpanded[key] {
		return
	}
	t.rowExpanded[key] = true
	t.rebuild()
	t.refreshView()
	if t.cfg.OnRowExpand != nil {
		t.cfg.OnRowExpand(key, true)
	}
}

// CollapseRow 收起指定数据行的详情区域。
func (t *Table) CollapseRow(key string) {
	if !t.rowExpanded[key] {
		return
	}
	delete(t.rowExpanded, key)
	t.rebuild()
	t.refreshView()
	if t.cfg.OnRowExpand != nil {
		t.cfg.OnRowExpand(key, false)
	}
}

// ToggleRowExpanded 切换指定数据行的展开状态。
func (t *Table) ToggleRowExpanded(key string) {
	if !t.rowExpandAllowed(key) {
		return
	}
	if t.rowExpanded[key] {
		t.CollapseRow(key)
		return
	}
	t.ExpandRow(key)
}

// IsRowExpanded 返回指定行是否展开。
func (t *Table) IsRowExpanded(key string) bool { return t.rowExpanded[key] }

// SetExpandedRowKeys 设置展开的行键（不触发 OnRowExpand）。
func (t *Table) SetExpandedRowKeys(keys []string) {
	t.rowExpanded = map[string]bool{}
	if t.cfg.ExpandedRowRender != nil {
		for _, k := range keys {
			t.rowExpanded[k] = true
		}
	}
	t.rebuild()
	t.refreshView()
}

// ExpandedRowKeys 返回当前展开的行键（按字典序）。
func (t *Table) ExpandedRowKeys() []string {
	out := make([]string, 0, len(t.rowExpanded))
	for k, v := range t.rowExpanded {
		if v && t.rowExpandAllowed(k) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// ── 列筛选 ──────────────────────────────────────────────────────────

// FilterOptions 返回某列所有不重复的可选值（按展示文本排序）。
func (t *Table) FilterOptions(colKey string) []string {
	idx := t.colIndex(colKey)
	if idx < 0 {
		return nil
	}
	col := t.cfg.Columns[idx]
	seen := map[string]bool{}
	var collect func(rows []TableRow)
	collect = func(rows []TableRow) {
		for _, r := range rows {
			seen[cellText(col, r)] = true
			if kids := tableChildren(r, t.cfg.TreeChildrenKey); len(kids) > 0 {
				collect(kids)
			}
		}
	}
	collect(t.cfg.Rows)
	out := make([]string, 0, len(seen))
	for v := range seen {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

// SetFilter 设置某列筛选值（空切片等价于清除该列筛选）。
func (t *Table) SetFilter(colKey string, values []string) {
	if len(values) == 0 {
		delete(t.filters, colKey)
	} else {
		set := make(map[string]bool, len(values))
		for _, v := range values {
			set[v] = true
		}
		t.filters[colKey] = set
	}
	t.rebuild()
	t.refreshView()
}

// ClearFilter 清除单列筛选。
func (t *Table) ClearFilter(colKey string) {
	delete(t.filters, colKey)
	t.rebuild()
	t.refreshView()
}

// ClearFilters 清除全部列筛选。
func (t *Table) ClearFilters() {
	t.filters = map[string]map[string]bool{}
	t.rebuild()
	t.refreshView()
}

// ActiveFilters 返回当前启用的筛选（列 → 排序后的值列表）。
func (t *Table) ActiveFilters() map[string][]string {
	out := map[string][]string{}
	for k, vals := range t.filters {
		if len(vals) == 0 {
			continue
		}
		list := make([]string, 0, len(vals))
		for v := range vals {
			list = append(list, v)
		}
		sort.Strings(list)
		out[k] = list
	}
	return out
}

func (t *Table) toggleFilterValue(colKey, val string) {
	if t.filters[colKey] == nil {
		t.filters[colKey] = map[string]bool{}
	}
	if t.filters[colKey][val] {
		delete(t.filters[colKey], val)
	} else {
		t.filters[colKey][val] = true
	}
	if len(t.filters[colKey]) == 0 {
		delete(t.filters, colKey)
	}
	t.rebuild()
	t.refreshView()
}

// OpenColumnFilter 打开指定列的筛选面板；列未开启 Filterable 或表格未渲染时返回 false。
func (t *Table) OpenColumnFilter(colKey string) bool {
	idx := t.colIndex(colKey)
	if idx < 0 || !t.cfg.Columns[idx].Filterable || t.header == nil || idx >= len(t.header.cells) {
		return false
	}
	t.openFilterPopup(idx, t.header.cells[idx])
	return t.filterPop != nil
}

// CloseColumnFilter 关闭列筛选面板。
func (t *Table) CloseColumnFilter() { t.closeFilterPopup() }

// ToggleColumnExpanded 供外部切换树形表格节点的展开状态（等价于点击展开箭头）。
func (t *Table) ToggleColumnExpanded(key string) { t.ToggleExpanded(key) }

func (t *Table) closeFilterPopup() {
	if t.filterPop != nil {
		t.filterPop.Hide()
	}
	t.filterPop = nil
	t.filterPane = nil
}

func (t *Table) openFilterPopup(colIdx int, anchor fyne.CanvasObject) {
	if colIdx < 0 || colIdx >= len(t.cfg.Columns) || !t.cfg.Columns[colIdx].Filterable || anchor == nil {
		return
	}
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	canvas := app.Driver().CanvasForObject(anchor)
	if canvas == nil {
		return
	}
	t.closeFilterPopup()
	col := t.cfg.Columns[colIdx]
	opts := t.FilterOptions(col.Key)
	pane := newTableFilterPanel(t, col.Key, opts)
	t.filterPane = pane
	t.filterCol = colIdx
	w := float32(220)
	h := pane.minHeight()
	pm := widget.NewPopUp(pane, canvas)
	pm.Resize(fyne.NewSize(w, h))
	t.filterPop = pm
	pm.ShowAtRelativePosition(popupAnchorPos(anchor, fyne.NewSize(w, h)), anchor)
}

// ── 单元格编辑 ──────────────────────────────────────────────────────

// EditPopupOpen 返回单元格编辑弹层是否打开。
func (t *Table) EditPopupOpen() bool { return t.editPop != nil }

// OpenCellEditor 打开单元格编辑弹层；列未开启 Editable 或行不存在时返回 false。
func (t *Table) OpenCellEditor(rowKey, colKey string) bool {
	colIdx := t.colIndex(colKey)
	if colIdx < 0 || !t.cfg.Columns[colIdx].Editable {
		return false
	}
	entryIdx := -1
	for i := range t.entries {
		if t.entries[i].key == rowKey {
			entryIdx = i
			break
		}
	}
	if entryIdx < 0 {
		return false
	}
	found := &t.entries[entryIdx]
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return false
	}
	canvas := app.Driver().CanvasForObject(t)
	if canvas == nil {
		return false
	}
	t.closeEditPopup()
	col := t.cfg.Columns[colIdx]
	in := NewInput(InputConfig{Text: cellText(col, found.row), Placeholder: col.Title})
	in.setKeyHandler(func(ev *fyne.KeyEvent) bool {
		switch ev.Name {
		case fyne.KeyReturn, fyne.KeyEnter:
			t.CommitEdit()
			return true
		case fyne.KeyEscape:
			t.CancelEdit()
			return true
		}
		return false
	})
	cancel := NewButton(ButtonConfig{Text: LocaleText(LocaleKeyCommonCancel), Size: SizeSmall, OnTapped: func() { t.CancelEdit() }})
	ok := NewButton(ButtonConfig{Text: LocaleText(LocaleKeyCommonOK), Type: ButtonPrimary, Size: SizeSmall, OnTapped: func() { t.CommitEdit() }})
	buttons := container.NewHBox(layout.NewSpacer(), cancel, ok)
	body := Col(8, in, buttons)
	pm := widget.NewPopUp(body, canvas)
	w := float32(260)
	h := body.MinSize().Height
	if h < 96 {
		h = 96
	}
	pm.Resize(fyne.NewSize(w, h))
	t.editInput = in
	t.editKey = rowKey
	t.editCol = colKey
	t.editPop = pm
	pm.Resize(fyne.NewSize(w, h))
	popupSize := fyne.NewSize(w, h)
	pos := popupAnchorPos(t, popupSize)
	if rect, ok := t.cellAnchor(entryIdx, colIdx); ok {
		abs := app.Driver().AbsolutePositionForObject(t)
		rel := popupPosForAnchor(fyne.NewPos(abs.X+rect.x, abs.Y+rect.y), fyne.NewSize(rect.w, rect.h), canvas.Size(), popupSize)
		pos = fyne.NewPos(rect.x+rel.X, rect.y+rel.Y)
	}
	pm.ShowAtRelativePosition(pos, t)
	canvas.Focus(in.entry)
	return true
}

// cellAnchor 计算指定条目与列在 Table 本地坐标系中的单元格矩形（随列表滚动偏移变化）。
// 表格未渲染、条目越界或该行不在列表可视区内时返回 false，调用方可回退到整表锚点。
func (t *Table) cellAnchor(entryIdx, colIdx int) (rectBox, bool) {
	if t.render == nil || t.render.list == nil || entryIdx < 0 || entryIdx >= len(t.entries) {
		return rectBox{}, false
	}
	top := t.render.bodyTop()
	bottom := t.render.bodyBottom(t.Size())
	if bottom <= top {
		return rectBox{}, false
	}
	width := t.tableWidth()
	var col *tableColLayout
	for _, cl := range t.columnLayout(width) {
		if cl.colIdx == colIdx {
			c := cl
			col = &c
			break
		}
	}
	if col == nil || col.width <= 0 {
		return rectBox{}, false
	}
	// widget.List 的条目按「条目高度 + Theme.Size(SizeNamePadding)」步长排布，
	// 即使 HideSeparators 为 true 该步长仍保留。
	pad := t.render.list.Theme().Size(fyneTheme.SizeNamePadding)
	y := top
	for i := 0; i < entryIdx; i++ {
		y += t.entryHeight(t.entries[i], width) + pad
	}
	y -= t.render.list.GetScrollOffset()
	h := t.entryHeight(t.entries[entryIdx], width)
	if y+h <= top || y >= bottom {
		return rectBox{}, false
	}
	return rectBox{x: col.x, y: y, w: col.width, h: h}, true
}

// CommitEdit 确认编辑弹层中的值；被 OnCellEdited 拒绝时返回 false 并保持弹层打开。
func (t *Table) CommitEdit() bool {
	if t.editPop == nil || t.editInput == nil {
		return false
	}
	ok := t.applyCellEdit(t.editKey, t.editCol, t.editInput.Text())
	if ok {
		t.closeEditPopup()
	}
	return ok
}

// CancelEdit 关闭编辑弹层并丢弃草稿。
func (t *Table) CancelEdit() { t.closeEditPopup() }

func (t *Table) closeEditPopup() {
	if t.editPop != nil {
		t.editPop.Hide()
	}
	t.editPop = nil
	t.editInput = nil
	t.editKey = ""
	t.editCol = ""
}

// applyCellEdit 应用修改：先询问 OnCellEdited，未拒绝时写回行数据并刷新。
func (t *Table) applyCellEdit(rowKey, colKey, value string) bool {
	colIdx := t.colIndex(colKey)
	if colIdx < 0 || !t.cfg.Columns[colIdx].Editable {
		return false
	}
	var row TableRow
	for _, e := range t.entries {
		if e.key == rowKey {
			row = e.row
			break
		}
	}
	if row == nil {
		return false
	}
	if t.cfg.OnCellEdited != nil && !t.cfg.OnCellEdited(rowKey, colKey, value) {
		return false
	}
	row[colKey] = value
	t.rebuild()
	t.refreshView()
	return true
}

// ── 列宽 ────────────────────────────────────────────────────────────

func (t *Table) minColWidth(colIdx int) float32 {
	if colIdx >= 0 && colIdx < len(t.cfg.Columns) && t.cfg.Columns[colIdx].MinWidth > 0 {
		return t.cfg.Columns[colIdx].MinWidth
	}
	return 56
}

func (t *Table) resizeColumnBy(colIdx int, dx float32) {
	if colIdx < 0 || colIdx >= len(t.cfg.Columns) {
		return
	}
	widths := t.colWidths(t.tableWidth())
	if colIdx >= len(widths) {
		return
	}
	cur := t.widths[colIdx]
	if cur <= 0 {
		cur = widths[colIdx]
	}
	nw := cur + dx
	minW := t.minColWidth(colIdx)
	total := t.tableWidth()
	// 限制在剩余空间内，避免挤压其他固定列或突破最小宽度。
	otherFixed := float32(0)
	flexCount := 0
	for i, c := range t.cfg.Columns {
		if i == colIdx {
			continue
		}
		fw := t.widths[i]
		if fw <= 0 {
			fw = c.Width
		}
		if c.Fixed != ColumnFixedNone && fw <= 0 {
			fw = 140
		}
		if fw > 0 {
			otherFixed += fw
		} else {
			flexCount++
		}
	}
	maxW := total - otherFixed - float32(flexCount)*48
	if maxW < minW {
		maxW = minW
	}
	if nw < minW {
		nw = minW
	}
	if nw > maxW {
		nw = maxW
	}
	t.widths[colIdx] = nw
	t.persistColumnWidths()
	t.refreshView()
}

func (t *Table) tableWidth() float32 {
	if t.header != nil && t.header.Size().Width > 0 {
		return t.header.Size().Width
	}
	if t.Size().Width > 0 {
		return t.Size().Width
	}
	return 600
}

// colWidths 计算各列像素宽度：显式/拖拽列宽优先，剩余宽度按 Weight 分配。
// Fixed 列（Left/Right）即使未配置 Width 也按固定列宽（默认 140）处理，不参与弹性缩放。
func (t *Table) colWidths(total float32) []float32 {
	n := len(t.cfg.Columns)
	if n == 0 {
		return nil
	}
	if total <= 0 {
		total = 600
	}
	out := make([]float32, n)
	fixed := make([]bool, n)
	fixedSum := float32(0)
	hasFixed := false
	for i, c := range t.cfg.Columns {
		w := t.widths[i]
		if w <= 0 {
			w = c.Width
		}
		if c.Fixed != ColumnFixedNone {
			hasFixed = true
			if w <= 0 {
				w = 140
			}
		}
		if w > 0 {
			out[i] = w
			fixed[i] = true
			fixedSum += w
		}
	}
	if fixedSum <= 0 {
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
	remaining := total - fixedSum
	flexSum := float32(0)
	flexCount := 0
	for i, c := range t.cfg.Columns {
		if fixed[i] {
			continue
		}
		w := c.Weight
		if w <= 0 {
			w = 1
		}
		flexSum += w
		flexCount++
	}
	if flexCount > 0 {
		rem := remaining
		if rem < 0 {
			rem = 0
		}
		used := float32(0)
		lastFlex := -1
		for i := range t.cfg.Columns {
			if !fixed[i] {
				lastFlex = i
			}
		}
		for i, c := range t.cfg.Columns {
			if fixed[i] {
				continue
			}
			w := c.Weight
			if w <= 0 {
				w = 1
			}
			if i == lastFlex {
				out[i] = rem - used
				if out[i] < 0 {
					out[i] = 0
				}
			} else {
				out[i] = float32(int(rem*w/flexSum + 0.5))
				used += out[i]
			}
		}
		return out
	}
	// 全部为固定列：显式 Fixed 列保持配置宽度（不足时允许溢出、富余时贴边留白）；
	// 未声明 Fixed 的纯固定宽列表保持历史行为（按比例缩放或在总宽富余时补给最后一列）。
	if hasFixed {
		return out
	}
	if fixedSum > total && total > 0 {
		scale := total / fixedSum
		for i := range out {
			out[i] = float32(int(out[i]*scale + 0.5))
		}
	} else if fixedSum < total {
		out[n-1] += total - fixedSum
	}
	return out
}

// tableColLayout 是某列在表格宽度内的最终位置；colIdx 指向原始列下标。
type tableColLayout struct {
	colIdx int
	x      float32
	width  float32
}

// columnLayout 计算展示顺序与位置：左固定列贴左、普通列居中、右固定列贴右。
// 返回顺序即绘制顺序；固定列按其原始顺序排列，普通列保持相对顺序。
func (t *Table) columnLayout(total float32) []tableColLayout {
	n := len(t.cfg.Columns)
	if n == 0 {
		return nil
	}
	widths := t.colWidths(total)
	left := make([]int, 0, n)
	mid := make([]int, 0, n)
	right := make([]int, 0, n)
	for i, c := range t.cfg.Columns {
		switch c.Fixed {
		case ColumnFixedLeft:
			left = append(left, i)
		case ColumnFixedRight:
			right = append(right, i)
		default:
			mid = append(mid, i)
		}
	}
	out := make([]tableColLayout, 0, n)
	x := float32(0)
	for _, i := range left {
		out = append(out, tableColLayout{colIdx: i, x: x, width: widths[i]})
		x += widths[i]
	}
	for _, i := range mid {
		out = append(out, tableColLayout{colIdx: i, x: x, width: widths[i]})
		x += widths[i]
	}
	rightSum := float32(0)
	for _, i := range right {
		rightSum += widths[i]
	}
	rx := total - rightSum
	if rx < 0 {
		rx = 0
	}
	for _, i := range right {
		out = append(out, tableColLayout{colIdx: i, x: rx, width: widths[i]})
		rx += widths[i]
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
		if !t.emptyTextSet {
			t.cfg.EmptyText = LocaleText(LocaleKeyTableEmpty)
		}
		r.empty = NewEmpty(EmptyConfig{Text: t.cfg.EmptyText})
		t.localeSub = subscribeLocaleChange(func() {
			if t.emptyTextSet || t.render == nil || t.render.empty == nil {
				return
			}
			text := LocaleText(LocaleKeyTableEmpty)
			t.cfg.EmptyText = text
			t.render.empty.SetText(text)
		})
		r.summary = newTableSummary(t)
		t.render = r
		r.sync()
	}
	return t.render
}

type tableRenderer struct {
	owner     *Table
	list      *widget.List
	empty     *Empty
	summary   *tableSummary
	lastWidth float32
}

const tableSummaryH float32 = uikit.TableRowHeight

func (t *Table) entryHeight(e tableEntry, width float32) float32 {
	if !e.detail {
		return uikit.TableRowHeight
	}
	inner := width - uikit.Spacing4*2
	if inner < 0 {
		inner = 0
	}
	h := float32(48)
	if e.detailObj != nil {
		h = HeightForWidth(e.detailObj, inner) + uikit.Spacing3*2
	}
	if h < 48 {
		h = 48
	}
	return h
}

func (r *tableRenderer) syncItemHeights(width float32) {
	if r.list == nil || r.owner == nil {
		return
	}
	for i := range r.owner.entries {
		r.list.SetItemHeight(i, r.owner.entryHeight(r.owner.entries[i], width))
	}
}

func (r *tableRenderer) bodyTop() float32 { return uikit.TableHeadHeight }

func (r *tableRenderer) bodyBottom(size fyne.Size) float32 {
	if r.owner.hasSummary {
		return size.Height - tableSummaryH
	}
	return size.Height
}

func (r *tableRenderer) Layout(size fyne.Size) {
	// 表头高度固定，主体填满剩余区域；汇总行固定在底部。
	r.owner.header.Resize(fyne.NewSize(size.Width, uikit.TableHeadHeight))
	r.owner.header.Move(fyne.NewPos(0, 0))
	if size.Width != r.lastWidth {
		r.lastWidth = size.Width
		r.syncItemHeights(size.Width)
	}
	by := r.bodyTop()
	bottom := r.bodyBottom(size)
	bh := bottom - by
	if bh < 0 {
		bh = 0
	}
	if r.owner.hasSummary {
		r.summary.Show()
		r.summary.Resize(fyne.NewSize(size.Width, tableSummaryH))
		r.summary.Move(fyne.NewPos(0, size.Height-tableSummaryH))
	} else {
		r.summary.Hide()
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
	if r.owner.hasSummary {
		h += tableSummaryH
	}
	return fyne.NewSize(float32(n)*96, h)
}

func (r *tableRenderer) Refresh() {
	r.sync()
	r.owner.header.Refresh()
	r.list.Refresh()
	r.empty.Refresh()
	r.summary.Refresh()
	r.Layout(r.owner.Size())
}

func (r *tableRenderer) sync() {
	r.list.HideSeparators = true
	if r.owner.header != nil {
		r.owner.header.sync()
	}
	if r.summary != nil {
		r.summary.sync()
	}
	r.syncItemHeights(r.owner.tableWidth())
}

func (r *tableRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.header, r.list, r.empty, r.summary}
}

func (r *tableRenderer) Destroy() {
	if r.owner != nil && r.owner.localeSub != nil {
		r.owner.localeSub.stop()
		r.owner.localeSub = nil
	}
}

// ── 汇总行 ──────────────────────────────────────────────────────────

type tableSummary struct {
	widget.BaseWidget
	table  *Table
	render *tableSummaryRenderer
}

func newTableSummary(t *Table) *tableSummary {
	s := &tableSummary{table: t}
	s.ExtendBaseWidget(s)
	return s
}

func (s *tableSummary) CreateRenderer() fyne.WidgetRenderer {
	if s.render == nil {
		r := &tableSummaryRenderer{owner: s}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 0, 0)
		r.line = canvas.NewRectangle(color.Black)
		s.render = r
		r.sync()
	}
	return s.render
}

func (s *tableSummary) sync() {
	if s.render != nil {
		s.render.sync()
	}
}

type tableSummaryRenderer struct {
	owner *tableSummary
	bg    *canvas.Rectangle
	line  *canvas.Rectangle
	texts []*canvas.Text
	objs  []fyne.CanvasObject
}

func (r *tableSummaryRenderer) sync() {
	t := r.owner.table
	p := paletteOfWidget(r.owner)
	r.bg.FillColor = p.Surface1
	r.bg.StrokeColor = color.Transparent
	r.bg.StrokeWidth = 0
	r.bg.CornerRadius = 0
	r.bg.Refresh()
	r.line.FillColor = p.Border
	r.line.Refresh()
	r.texts = nil
	r.objs = []fyne.CanvasObject{r.bg, r.line}
	if t == nil || t.summaryRow == nil {
		return
	}
	for i, col := range t.cfg.Columns {
		text := ""
		v, ok := t.summaryRow[col.Key]
		if col.Render != nil && ok && v != nil {
			text = col.Render(t.summaryRow).Text
		} else if ok && v != nil {
			text = fmt.Sprint(v)
		}
		txt := textObj(text, uikit.FS12, p.Text, true)
		txt.Alignment = col.Align
		r.texts = append(r.texts, txt)
		r.objs = append(r.objs, txt)
		_ = i
	}
}

func (r *tableSummaryRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.line.Resize(fyne.NewSize(size.Width, 1))
	r.line.Move(fyne.NewPos(0, 0))
	layout := r.owner.table.columnLayout(size.Width)
	for _, col := range layout {
		if col.colIdx < 0 || col.colIdx >= len(r.texts) {
			continue
		}
		txt := r.texts[col.colIdx]
		pad := uikit.Spacing3
		txt.Resize(fyne.NewSize(maxFloat(0, col.width-pad*2), size.Height))
		txt.Move(fyne.NewPos(col.x+pad, 0))
	}
}

func (r *tableSummaryRenderer) MinSize() fyne.Size { return fyne.NewSize(320, tableSummaryH) }

func (r *tableSummaryRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
}

func (r *tableSummaryRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *tableSummaryRenderer) Destroy()                     {}

// ── 表头 ────────────────────────────────────────────────────────────

type tableHeader struct {
	widget.BaseWidget
	table  *Table
	cells  []*headerCell
	bg     *canvas.Rectangle
	line   *canvas.Rectangle
	render *tableHeaderRenderer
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
	h.render = &tableHeaderRenderer{owner: h}
	return h.render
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
	for _, col := range h.table.columnLayout(size.Width) {
		if col.colIdx < 0 || col.colIdx >= len(h.cells) {
			continue
		}
		c := h.cells[col.colIdx]
		c.Resize(fyne.NewSize(col.width, uikit.TableHeadHeight-1))
		c.Move(fyne.NewPos(col.x, 0))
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
	table      *Table
	colIdx     int
	col        Column
	hover      bool
	bg         *canvas.Rectangle
	title      *canvas.Text
	arrow      *canvas.Image
	filter     *canvas.Image
	filterRect rectBox
	filterOn   bool
	grip       *tableResizeGrip
	render     *headerCellRenderer
}

var (
	_ fyne.Tappable     = (*headerCell)(nil)
	_ desktop.Hoverable = (*headerCell)(nil)
)

func newHeaderCell(t *Table, idx int, col Column) *headerCell {
	c := &headerCell{table: t, colIdx: idx, col: col}
	if col.Resizable {
		c.grip = newTableResizeGrip(t, idx)
	}
	c.ExtendBaseWidget(c)
	return c
}

func (c *headerCell) CreateRenderer() fyne.WidgetRenderer {
	c.bg = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM/2)
	c.title = textObj(c.col.Title, uikit.FS12, color.Black, true)
	c.arrow = canvas.NewImageFromResource(nil)
	c.arrow.FillMode = canvas.ImageFillContain
	c.filter = canvas.NewImageFromResource(nil)
	c.filter.FillMode = canvas.ImageFillContain
	c.sync()
	c.render = &headerCellRenderer{owner: c}
	return c.render
}

func (c *headerCell) sync() {
	if c.bg == nil {
		return
	}
	p := paletteOfWidget(c)
	c.bg.FillColor = color.Transparent
	if c.hover && (c.col.Sortable || c.col.Resizable) {
		c.bg.FillColor = p.Hover
	}
	c.bg.Refresh()
	c.title.Text = c.col.Title
	c.title.Color = p.Text2
	c.title.TextSize = uikit.FS12
	c.title.Refresh()
	if c.col.Sortable {
		c.arrow.Show()
		ic := IconChevronsUpDown
		col := p.Text3
		if c.table.sortCol == c.colIdx {
			if c.table.sortAsc {
				ic = IconChevronUp
			} else {
				ic = IconChevronDown
			}
			col = p.Accent
		}
		c.arrow.Resource = IconResource(ic, col)
		c.arrow.Refresh()
	} else {
		c.arrow.Hide()
		c.arrow.Resource = nil
		c.arrow.Refresh()
	}
	if c.col.Filterable {
		c.filter.Show()
		active := false
		if m := c.table.filters[c.col.Key]; len(m) > 0 {
			active = true
		}
		c.filterOn = active
		col := p.Text3
		if active {
			col = p.Accent
		}
		c.filter.Resource = IconResource(IconFilter, col)
		c.filter.Refresh()
	} else {
		c.filter.Hide()
		c.filterOn = false
	}
	if c.grip != nil {
		c.grip.sync()
	}
}

func (c *headerCell) Tapped(ev *fyne.PointEvent) {
	if c.col.Filterable && ev != nil && c.filterRect.w > 0 {
		r := c.filterRect
		if ev.Position.X >= r.x && ev.Position.X <= r.x+r.w && ev.Position.Y >= r.y && ev.Position.Y <= r.y+r.h {
			c.table.openFilterPopup(c.colIdx, c)
			return
		}
	}
	c.table.sortBy(c.colIdx)
}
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
	c.title.Move(fyne.NewPos(pad, 0))
	x := pad + tw + 3
	if c.col.Sortable {
		c.arrow.Resize(fyne.NewSize(12, 12))
		c.arrow.Move(fyne.NewPos(x+(aw-12)/2, (size.Height-12)/2))
		x += aw + 4
	}
	if c.col.Filterable {
		fs := float32(14)
		fx := x
		if fx+fs > size.Width-6 {
			fx = size.Width - 6 - fs
		}
		if fx < pad {
			fx = pad
		}
		c.filterRect = rectBox{x: fx - 2, y: (size.Height - 18) / 2, w: fs + 4, h: 18}
		c.filter.Resize(fyne.NewSize(fs, fs))
		c.filter.Move(fyne.NewPos(fx, (size.Height-fs)/2))
	} else {
		c.filterRect = rectBox{}
	}
	if c.grip != nil {
		gw := float32(7)
		c.grip.Resize(fyne.NewSize(gw, size.Height))
		c.grip.Move(fyne.NewPos(size.Width-gw, 0))
	}
}

func (r *headerCellRenderer) MinSize() fyne.Size {
	return fyne.NewSize(measure(r.owner.col.Title, uikit.FS12, true).Width+40, uikit.TableHeadHeight-1)
}

func (r *headerCellRenderer) Refresh() {
	r.owner.sync()
	if r.owner.bg != nil {
		r.owner.bg.Refresh()
	}
	r.Layout(r.owner.Size())
}

func (r *headerCellRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.owner.bg, r.owner.title, r.owner.arrow, r.owner.filter}
	if r.owner.grip != nil {
		objs = append(objs, r.owner.grip)
	}
	return objs
}

func (r *headerCellRenderer) Destroy() {}

// tableResizeGrip 是表头右边缘的列宽拖拽手柄。
type tableResizeGrip struct {
	widget.BaseWidget
	table  *Table
	colIdx int
	hover  bool
	line   *canvas.Rectangle
}

var (
	_ fyne.Draggable     = (*tableResizeGrip)(nil)
	_ desktop.Hoverable  = (*tableResizeGrip)(nil)
	_ desktop.Cursorable = (*tableResizeGrip)(nil)
)

func newTableResizeGrip(t *Table, colIdx int) *tableResizeGrip {
	g := &tableResizeGrip{table: t, colIdx: colIdx}
	g.ExtendBaseWidget(g)
	return g
}

func (g *tableResizeGrip) CreateRenderer() fyne.WidgetRenderer {
	g.line = canvas.NewRectangle(color.Transparent)
	return &tableResizeGripRenderer{owner: g}
}

func (g *tableResizeGrip) Dragged(ev *fyne.DragEvent) {
	if ev == nil {
		return
	}
	g.table.resizeColumnBy(g.colIdx, ev.Dragged.DX)
}

func (g *tableResizeGrip) DragEnd() {}

func (g *tableResizeGrip) sync() {
	if g.line == nil {
		return
	}
	p := paletteOfWidget(g)
	if g.hover {
		g.line.FillColor = p.Accent
	} else {
		g.line.FillColor = color.Transparent
	}
	g.line.Refresh()
}

func (g *tableResizeGrip) MouseIn(*desktop.MouseEvent)    { g.hover = true; g.sync() }
func (g *tableResizeGrip) MouseMoved(*desktop.MouseEvent) {}
func (g *tableResizeGrip) MouseOut()                      { g.hover = false; g.sync() }
func (g *tableResizeGrip) Cursor() desktop.Cursor         { return desktop.HResizeCursor }

type tableResizeGripRenderer struct{ owner *tableResizeGrip }

func (r *tableResizeGripRenderer) Layout(size fyne.Size) {
	if r.owner.line == nil {
		return
	}
	r.owner.line.Resize(fyne.NewSize(1, maxFloat(8, size.Height-12)))
	r.owner.line.Move(fyne.NewPos((size.Width-1)/2, 6))
}

func (r *tableResizeGripRenderer) MinSize() fyne.Size {
	return fyne.NewSize(7, uikit.TableHeadHeight-1)
}
func (r *tableResizeGripRenderer) Refresh() {
	r.owner.sync()
	r.Layout(r.owner.Size())
}
func (r *tableResizeGripRenderer) Objects() []fyne.CanvasObject {
	if r.owner.line == nil {
		return nil
	}
	return []fyne.CanvasObject{r.owner.line}
}
func (r *tableResizeGripRenderer) Destroy() {}

// ── 数据行 ──────────────────────────────────────────────────────────

type tableRow struct {
	widget.BaseWidget
	table      *Table
	entry      tableEntry
	cells      []*tableCell
	hover      bool
	selected   bool
	bg         *canvas.Rectangle
	line       *canvas.Rectangle
	detailHost *fyne.Container
	render     *tableRowRenderer
}

var (
	_ fyne.Tappable     = (*tableRow)(nil)
	_ desktop.Hoverable = (*tableRow)(nil)
)

func newTableRow(t *Table) *tableRow {
	r := &tableRow{table: t}
	for i, col := range t.cfg.Columns {
		r.cells = append(r.cells, newTableCell(t, i, col))
	}
	r.ExtendBaseWidget(r)
	return r
}

func (r *tableRow) CreateRenderer() fyne.WidgetRenderer {
	r.bg = newRoundRect(color.Transparent, color.Transparent, 0, 0)
	r.line = canvas.NewRectangle(color.Black)
	r.detailHost = container.NewStack()
	r.detailHost.Hide()
	r.sync()
	r.render = &tableRowRenderer{owner: r}
	return r.render
}

func (r *tableRow) setEntry(e tableEntry) {
	if r.detailHost == nil {
		r.detailHost = container.NewStack()
	}
	r.entry = e
	r.hover = false
	r.selected = !e.detail && r.table.selected[e.key]
	if e.detail {
		for _, c := range r.cells {
			c.Hide()
		}
		if e.detailObj != nil {
			r.detailHost.Objects = []fyne.CanvasObject{e.detailObj}
		} else {
			r.detailHost.Objects = nil
		}
		r.detailHost.Show()
		r.detailHost.Refresh()
		r.sync()
		r.relayout()
		return
	}
	r.detailHost.Hide()
	r.detailHost.Objects = nil
	for i, c := range r.cells {
		c.rowExpand = i == 0 && e.rowExpandable
		c.rowExpanded = i == 0 && e.rowExpanded
		c.Show()
		if i < len(r.table.cfg.Columns) {
			c.setEntry(cellData(r.table.cfg.Columns[i], e.row), e, i == 0 && r.table.cfg.TreeChildrenKey != "")
		}
	}
	r.sync()
	r.relayout()
}

// relayout 在控件复用更新内容后立即按当前尺寸重排，避免详情文本以旧宽度/零宽度折行。
func (r *tableRow) relayout() {
	if r.render != nil && r.Size().Width > 0 {
		r.render.Layout(r.Size())
	}
}

func (r *tableRow) sync() {
	if r.bg == nil {
		return
	}
	p := paletteOfWidget(r)
	if r.entry.detail {
		r.bg.FillColor = p.Surface1
		r.line.FillColor = p.Border
		r.bg.Refresh()
		r.line.Refresh()
		return
	}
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
	if r.entry.detail {
		return
	}
	r.table.rowTapped(r.entry)
}
func (r *tableRow) MouseIn(*desktop.MouseEvent) {
	if r.entry.detail {
		return
	}
	r.hover = true
	r.sync()
}
func (r *tableRow) MouseMoved(*desktop.MouseEvent) {}
func (r *tableRow) MouseOut() {
	r.hover = false
	r.sync()
}

type tableRowRenderer struct {
	owner *tableRow
}

func (r *tableRowRenderer) Layout(size fyne.Size) {
	row := r.owner
	row.bg.Resize(size)
	row.bg.Move(fyne.NewPos(0, 0))
	row.line.Resize(fyne.NewSize(size.Width, 1))
	row.line.Move(fyne.NewPos(0, size.Height-1))
	if row.entry.detail {
		if row.detailHost != nil {
			innerW := maxFloat(0, size.Width-uikit.Spacing4*2)
			innerH := maxFloat(0, size.Height-uikit.Spacing3*2)
			row.detailHost.Resize(fyne.NewSize(innerW, innerH))
			row.detailHost.Move(fyne.NewPos(uikit.Spacing4, uikit.Spacing3))
			row.detailHost.Layout.Layout(row.detailHost.Objects, row.detailHost.Size())
		}
		return
	}
	if row.detailHost != nil {
		row.detailHost.Hide()
	}
	for _, col := range row.table.columnLayout(size.Width) {
		if col.colIdx < 0 || col.colIdx >= len(row.cells) {
			continue
		}
		c := row.cells[col.colIdx]
		c.Resize(fyne.NewSize(col.width, size.Height-1))
		c.Move(fyne.NewPos(col.x, 0))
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
	r.Layout(r.owner.Size())
}

func (r *tableRowRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.owner.bg, r.owner.line}
	for _, c := range r.owner.cells {
		objs = append(objs, c)
	}
	if r.owner.detailHost != nil {
		objs = append(objs, r.owner.detailHost)
	}
	return objs
}

func (r *tableRowRenderer) Destroy() {}

// tableCell 是表格内的单元格：纯文本或标签，支持树形缩进/展开、行展开箭头与双击编辑。
type tableCell struct {
	widget.BaseWidget
	table         *Table
	colIdx        int
	col           Column
	cell          Cell
	entry         tableEntry
	tree          bool
	editable      bool
	rowExpand     bool
	rowExpanded   bool
	rowToggle     *canvas.Image
	rowToggleRect rectBox
	toggle        *canvas.Image
	toggleRect    rectBox
	bg            *canvas.Rectangle
	txt           *canvas.Text
	render        *tableCellRenderer
}

var (
	_ fyne.Tappable       = (*tableCell)(nil)
	_ fyne.DoubleTappable = (*tableCell)(nil)
)

func newTableCell(t *Table, idx int, col Column) *tableCell {
	c := &tableCell{table: t, colIdx: idx, col: col}
	c.ExtendBaseWidget(c)
	return c
}

func (c *tableCell) CreateRenderer() fyne.WidgetRenderer {
	c.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)
	c.txt = textObj("", uikit.FS13, color.Black, false)
	c.rowToggle = canvas.NewImageFromResource(nil)
	c.rowToggle.FillMode = canvas.ImageFillContain
	c.toggle = canvas.NewImageFromResource(nil)
	c.toggle.FillMode = canvas.ImageFillContain
	c.render = &tableCellRenderer{owner: c}
	c.sync()
	return c.render
}

func (c *tableCell) setEntry(d Cell, e tableEntry, tree bool) {
	c.cell = d
	c.entry = e
	c.tree = tree
	c.editable = c.col.Editable && !d.Tag
	c.sync()
	// 行控件复用时会先布局再更新数据，标签/树形缩进变化后需要重新布局一次。
	if c.render != nil && c.Size().Width > 0 {
		c.render.Layout(c.Size())
	}
}

// set 保留旧的纯数据接口，便于测试与内部复用。
func (c *tableCell) set(d Cell) { c.setEntry(d, c.entry, c.tree) }

const tableTreeIndent float32 = 16

func (c *tableCell) treeIndent() float32 {
	if !c.tree || c.colIdx != 0 {
		return 0
	}
	// 无论是否有子节点都预留展开箭头宽度，同层文字保持对齐。
	return float32(c.entry.depth)*tableTreeIndent + 18
}

func (c *tableCell) sync() {
	if c.bg == nil {
		return
	}
	p := paletteOfWidget(c)
	c.txt.Text = c.cell.Text
	c.txt.TextSize = uikit.FS13
	// 标签单元格的文字始终在胶囊内水平居中；普通单元格才使用列对齐方式。
	c.txt.Alignment = c.col.Align
	if c.colIdx == 0 && c.rowExpand {
		c.rowToggle.Show()
		ic := IconChevronRight
		if c.rowExpanded {
			ic = IconChevronDown
		}
		c.rowToggle.Resource = IconResource(ic, p.Text3)
		c.rowToggle.Refresh()
	} else {
		c.rowToggle.Hide()
	}
	if c.tree && c.colIdx == 0 && c.entry.hasChildren {
		c.toggle.Show()
		ic := IconChevronRight
		if c.entry.expanded {
			ic = IconChevronDown
		}
		c.toggle.Resource = IconResource(ic, p.Text3)
		c.toggle.Refresh()
	} else {
		c.toggle.Hide()
	}
	if c.cell.Tag {
		fg, soft, text := presetColors(p, c.cell.Preset)
		c.bg.Show()
		c.bg.FillColor = soft
		c.bg.StrokeColor = withAlpha(text, 0.22)
		c.bg.StrokeWidth = 1
		c.bg.CornerRadius = uikit.RadiusSM
		c.bg.Refresh()
		c.txt.Color = text
		c.txt.Alignment = fyne.TextAlignCenter
		_ = fg
	} else {
		c.bg.Hide()
		c.txt.Color = p.Text
		c.txt.Alignment = c.col.Align
	}
	c.txt.Refresh()
}

func (c *tableCell) Tapped(ev *fyne.PointEvent) {
	if c.colIdx == 0 && c.rowExpand && ev != nil && c.rowToggleRect.w > 0 {
		r := c.rowToggleRect
		if ev.Position.X >= r.x && ev.Position.X <= r.x+r.w && ev.Position.Y >= r.y && ev.Position.Y <= r.y+r.h {
			c.table.ToggleRowExpanded(c.entry.key)
			return
		}
	}
	if c.tree && c.colIdx == 0 && c.entry.hasChildren && ev != nil && c.toggleRect.w > 0 {
		r := c.toggleRect
		if ev.Position.X >= r.x && ev.Position.X <= r.x+r.w && ev.Position.Y >= r.y && ev.Position.Y <= r.y+r.h {
			c.table.ToggleExpanded(c.entry.key)
			return
		}
	}
	if c.table != nil {
		c.table.rowTapped(c.entry)
	}
}

func (c *tableCell) DoubleTapped(*fyne.PointEvent) {
	if c.table != nil && c.col.Editable && !c.cell.Tag {
		c.table.OpenCellEditor(c.entry.key, c.col.Key)
	}
}

type tableCellRenderer struct {
	owner *tableCell
}

func (r *tableCellRenderer) Layout(size fyne.Size) {
	c := r.owner
	pad := uikit.Spacing3
	rowH := size.Height
	expandExtra := float32(0)
	if c.colIdx == 0 && c.rowExpand {
		expandExtra = 18
		ts := float32(14)
		tx := pad
		c.rowToggleRect = rectBox{x: tx - 2, y: (rowH - 18) / 2, w: ts + 4, h: 18}
		c.rowToggle.Resize(fyne.NewSize(ts, ts))
		c.rowToggle.Move(fyne.NewPos(tx, (rowH-ts)/2))
	} else {
		c.rowToggleRect = rectBox{}
	}
	indent := c.treeIndent() + expandExtra
	if c.tree && c.colIdx == 0 && c.entry.hasChildren {
		ts := float32(14)
		tx := pad + expandExtra + float32(c.entry.depth)*tableTreeIndent
		c.toggleRect = rectBox{x: tx - 2, y: (rowH - 18) / 2, w: ts + 4, h: 18}
		c.toggle.Resize(fyne.NewSize(ts, ts))
		c.toggle.Move(fyne.NewPos(tx, (rowH-ts)/2))
	} else {
		c.toggleRect = rectBox{}
	}
	if c.cell.Tag {
		tw := measure(c.cell.Text, uikit.FS12, false).Width
		bw := tw + uikit.Spacing2*2
		bh := float32(20)
		x := pad + indent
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
		c.txt.Move(fyne.NewPos(x, (rowH-bh)/2))
		return
	}
	c.txt.Resize(fyne.NewSize(maxFloat(0, size.Width-pad*2-indent), rowH))
	c.txt.Move(fyne.NewPos(pad+indent, 0))
}

func (r *tableCellRenderer) MinSize() fyne.Size { return fyne.NewSize(48, uikit.TableRowHeight) }
func (r *tableCellRenderer) Refresh() {
	r.owner.sync()
	r.Layout(r.owner.Size())
}
func (r *tableCellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.rowToggle, r.owner.toggle, r.owner.txt}
}
func (r *tableCellRenderer) Destroy() {}
