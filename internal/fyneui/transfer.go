package fyneui

import (
	"fmt"
	"image/color"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// TransferItem 是穿梭框条目（对应 Ant Design Transfer 的 dataSource 项）。
type TransferItem struct {
	Key         string
	Label       string
	Description string
	Disabled    bool
}

// TransferConfig 是穿梭框配置。
type TransferConfig struct {
	DataSource []TransferItem
	TargetKeys []string
	Titles     [2]string // 左右标题；零值分别为「源列表」「目标列表」
	Searchable bool
	Width      float32 // 单栏宽度，默认 280
	Height     float32 // 整体高度，默认 300
	OnChanged  func(targetKeys []string)
}

// Transfer 是双栏穿梭框：勾选条目后在左右列表之间移动，支持搜索与全选。
type Transfer struct {
	widget.BaseWidget
	mu       sync.RWMutex
	cfg      TransferConfig
	items    []TransferItem
	target   map[string]bool
	checkedL map[string]bool
	checkedR map[string]bool
	queries  [2]string
	left     *transferPanel
	right    *transferPanel
	moveR    *IconButton
	moveL    *IconButton
	render   *transferRenderer
}

// NewTransfer 创建穿梭框。
func NewTransfer(cfg TransferConfig) *Transfer {
	if cfg.Width <= 0 {
		cfg.Width = 280
	}
	if cfg.Height <= 0 {
		cfg.Height = 300
	}
	if cfg.Titles[0] == "" {
		cfg.Titles[0] = "源列表"
	}
	if cfg.Titles[1] == "" {
		cfg.Titles[1] = "目标列表"
	}
	t := &Transfer{
		cfg:      cfg,
		target:   map[string]bool{},
		checkedL: map[string]bool{},
		checkedR: map[string]bool{},
	}
	t.items = append([]TransferItem(nil), cfg.DataSource...)
	valid := map[string]bool{}
	for i := range t.items {
		if t.items[i].Key == "" {
			t.items[i].Key = fmt.Sprintf("item-%d", i)
		}
		valid[t.items[i].Key] = true
	}
	for _, k := range cfg.TargetKeys {
		if valid[k] {
			t.target[k] = true
		}
	}
	t.left = newTransferPanel(t, 0)
	t.right = newTransferPanel(t, 1)
	t.moveR = NewIconButton(IconButtonConfig{
		Icon: IconChevronRight, Size: 14, Box: 28, OnTapped: func() { t.MoveRight() },
	})
	t.moveL = NewIconButton(IconButtonConfig{
		Icon: IconChevronLeft, Size: 14, Box: 28, OnTapped: func() { t.MoveLeft() },
	})
	t.ExtendBaseWidget(t)
	t.refreshPanels()
	return t
}

// TargetKeys 返回目标栏中的 key 列表（按数据源顺序）。
func (t *Transfer) TargetKeys() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]string, 0, len(t.target))
	for _, it := range t.items {
		if t.target[it.Key] {
			out = append(out, it.Key)
		}
	}
	return out
}

// SetTargetKeys 设置目标栏 key 集合（忽略不存在的 key；不触发 OnChanged）。
func (t *Transfer) SetTargetKeys(keys []string) {
	t.mu.Lock()
	t.target = map[string]bool{}
	for _, k := range keys {
		t.target[k] = true
	}
	t.checkedL = map[string]bool{}
	t.checkedR = map[string]bool{}
	t.mu.Unlock()
	t.refreshPanels()
}

// SetDataSource 替换数据源；仍存在的 key 保留在目标栏，旧目标 key 中被移除的自动丢弃。
func (t *Transfer) SetDataSource(items []TransferItem) {
	cp := append([]TransferItem(nil), items...)
	t.mu.Lock()
	t.items = cp
	valid := map[string]bool{}
	for i := range t.items {
		if t.items[i].Key == "" {
			t.items[i].Key = fmt.Sprintf("item-%d", i)
		}
		valid[t.items[i].Key] = true
	}
	for k := range t.target {
		if !valid[k] {
			delete(t.target, k)
		}
	}
	t.checkedL = map[string]bool{}
	t.checkedR = map[string]bool{}
	t.mu.Unlock()
	t.refreshPanels()
}

// CheckKeys 清空已有勾选，并按条目当前所在栏勾选指定 key（用于代码控制/演示）。
func (t *Transfer) CheckKeys(keys ...string) {
	t.mu.Lock()
	t.checkedL = map[string]bool{}
	t.checkedR = map[string]bool{}
	for _, key := range keys {
		for _, it := range t.items {
			if it.Key == key && !it.Disabled {
				if t.target[key] {
					t.checkedR[key] = true
				} else {
					t.checkedL[key] = true
				}
				break
			}
		}
	}
	t.mu.Unlock()
	t.refreshPanels()
}

// MoveRight 将源栏勾选项移入目标栏；返回是否发生变化。
func (t *Transfer) MoveRight() bool {
	return t.move(true)
}

// MoveLeft 将目标栏勾选项移回源栏；返回是否发生变化。
func (t *Transfer) MoveLeft() bool {
	return t.move(false)
}

func (t *Transfer) move(toTarget bool) bool {
	t.mu.Lock()
	changed := false
	if toTarget {
		for _, it := range t.items {
			if !t.target[it.Key] && t.checkedL[it.Key] && !it.Disabled {
				t.target[it.Key] = true
				changed = true
			}
		}
		t.checkedL = map[string]bool{}
	} else {
		for _, it := range t.items {
			if t.target[it.Key] && t.checkedR[it.Key] && !it.Disabled {
				delete(t.target, it.Key)
				changed = true
			}
		}
		t.checkedR = map[string]bool{}
	}
	cb := t.cfg.OnChanged
	t.mu.Unlock()
	if changed {
		t.refreshPanels()
		if cb != nil {
			cb(t.TargetKeys())
		}
	}
	return changed
}

// visibleForPanel 返回某一栏经搜索过滤后的条目及勾选状态。
func (t *Transfer) visibleForPanel(side int) (items []TransferItem, checked map[string]bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(t.queries[side]))
	checked = map[string]bool{}
	for _, it := range t.items {
		inTarget := t.target[it.Key]
		if (side == 1) != inTarget {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(it.Label), q) && !strings.Contains(strings.ToLower(it.Description), q) {
			continue
		}
		items = append(items, it)
		if side == 0 && t.checkedL[it.Key] {
			checked[it.Key] = true
		}
		if side == 1 && t.checkedR[it.Key] {
			checked[it.Key] = true
		}
	}
	return items, checked
}

func (t *Transfer) sideTotal(side int) int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	n := 0
	for _, it := range t.items {
		if (side == 1) == t.target[it.Key] {
			n++
		}
	}
	return n
}

func (t *Transfer) toggleCheck(side int, key string, disabled bool) {
	if disabled {
		return
	}
	t.mu.Lock()
	if side == 0 {
		if t.checkedL[key] {
			delete(t.checkedL, key)
		} else {
			t.checkedL[key] = true
		}
	} else {
		if t.checkedR[key] {
			delete(t.checkedR, key)
		} else {
			t.checkedR[key] = true
		}
	}
	t.mu.Unlock()
	t.refreshPanels()
}

func (t *Transfer) toggleAll(side int, visible []TransferItem, checked map[string]bool) {
	all := true
	for _, it := range visible {
		if !it.Disabled && !checked[it.Key] {
			all = false
			break
		}
	}
	t.mu.Lock()
	m := t.checkedL
	if side == 1 {
		m = t.checkedR
	}
	for _, it := range visible {
		if it.Disabled {
			continue
		}
		if all {
			delete(m, it.Key)
		} else {
			m[it.Key] = true
		}
	}
	t.mu.Unlock()
	t.refreshPanels()
}

func (t *Transfer) setQuery(side int, q string) {
	t.mu.Lock()
	t.queries[side] = q
	t.mu.Unlock()
	if side == 0 && t.left != nil {
		t.left.refreshRows()
	} else if side == 1 && t.right != nil {
		t.right.refreshRows()
	}
}

func (t *Transfer) hasChecked(side int) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	m := t.checkedL
	if side == 1 {
		m = t.checkedR
	}
	return len(m) > 0
}

// refreshPanels 重建左右行并同步箭头按钮可用态。
func (t *Transfer) refreshPanels() {
	if t.left != nil {
		t.left.refreshRows()
	}
	if t.right != nil {
		t.right.refreshRows()
	}
	if t.moveR != nil {
		t.moveR.SetDisabled(!t.hasChecked(0))
	}
	if t.moveL != nil {
		t.moveL.SetDisabled(!t.hasChecked(1))
	}
	if t.render != nil {
		t.render.Refresh()
	}
}

// CreateRenderer 实现 fyne.Widget。
func (t *Transfer) CreateRenderer() fyne.WidgetRenderer {
	if t.render == nil {
		t.render = &transferRenderer{owner: t, gap: 40}
	}
	return t.render
}

type transferRenderer struct {
	owner *Transfer
	gap   float32
}

func (r *transferRenderer) Layout(size fyne.Size) {
	o := r.owner
	pw := o.cfg.Width
	h := size.Height
	if h <= 0 {
		h = o.cfg.Height
	}
	o.left.Resize(fyne.NewSize(pw, h))
	o.left.Move(fyne.NewPos(0, 0))
	o.right.Resize(fyne.NewSize(pw, h))
	o.right.Move(fyne.NewPos(size.Width-pw, 0))
	btn := o.moveR.MinSize()
	gap := float32(10)
	totalH := btn.Height*2 + gap
	x := (size.Width - btn.Width) / 2
	y := (h - totalH) / 2
	o.moveR.Resize(btn)
	o.moveR.Move(fyne.NewPos(x, y))
	o.moveL.Resize(btn)
	o.moveL.Move(fyne.NewPos(x, y+btn.Height+gap))
}

func (r *transferRenderer) MinSize() fyne.Size {
	o := r.owner
	return fyne.NewSize(o.cfg.Width*2+r.gap, o.cfg.Height)
}

func (r *transferRenderer) Refresh() {
	o := r.owner
	o.left.Refresh()
	o.right.Refresh()
	o.moveR.Refresh()
	o.moveL.Refresh()
	r.Layout(o.Size())
}

func (r *transferRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	return []fyne.CanvasObject{o.left, o.right, o.moveR, o.moveL}
}

func (r *transferRenderer) Destroy() {}

// ── 单栏面板 ─────────────────────────────────────────────────────────

type transferPanel struct {
	widget.BaseWidget
	owner      *Transfer
	side       int
	bg         *canvas.Rectangle
	title      *canvas.Text
	count      *canvas.Text
	all        *transferCheck
	search     *SearchBox
	scroll     *container.Scroll
	list       *fyne.Container
	rows       []*transferRow
	headerText string
	render     *transferPanelRenderer
}

func newTransferPanel(t *Transfer, side int) *transferPanel {
	p := &transferPanel{owner: t, side: side}
	p.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
	p.title = textObj(t.cfg.Titles[side], uikit.FS13, color.Black, true)
	p.count = textObj("", uikit.FS12, color.Black, false)
	p.count.Alignment = fyne.TextAlignTrailing
	p.all = newTransferCheck(func() {
		items, checked := t.visibleForPanel(side)
		t.toggleAll(side, items, checked)
	})
	if t.cfg.Searchable {
		p.search = NewSearchBox(SearchBoxConfig{
			Placeholder: "搜索" + t.cfg.Titles[side],
			Width:       t.cfg.Width - 20,
			Height:      28,
			OnChanged: func(q string) {
				t.setQuery(side, q)
			},
		})
	}
	p.list = container.NewVBox()
	p.scroll = container.NewVScroll(p.list)
	p.list.Layout = gapLayout{vertical: true, gap: 0}
	p.ExtendBaseWidget(p)
	return p
}

func (p *transferPanel) refreshRows() {
	items, checked := p.owner.visibleForPanel(p.side)
	rows := make([]fyne.CanvasObject, 0, len(items)+1)
	p.rows = p.rows[:0]
	if len(items) == 0 {
		hint := textObj(LocaleText(LocaleKeyTransferEmpty), uikit.FS12, paletteCurrent().Text3, false)
		hint.Alignment = fyne.TextAlignCenter
		rows = append(rows, container.NewVBox(Space(20), hint, Space(20)))
	} else {
		for _, it := range items {
			row := newTransferRow(p, it, checked[it.Key])
			p.rows = append(p.rows, row)
			rows = append(rows, row)
		}
	}
	p.list.Objects = rows
	p.list.Refresh()
	p.scroll.Refresh()

	visibleEnabled, visibleChecked := 0, 0
	for _, it := range items {
		if it.Disabled {
			continue
		}
		visibleEnabled++
		if checked[it.Key] {
			visibleChecked++
		}
	}
	p.all.setChecked(visibleEnabled > 0 && visibleChecked == visibleEnabled)
	p.all.setIndeterminate(visibleChecked > 0 && visibleChecked < visibleEnabled)
	p.all.setDisabled(visibleEnabled == 0)
	p.count.Text = fmt.Sprintf("%d 项", p.owner.sideTotal(p.side))
	p.count.Refresh()
	p.Refresh()
	if p.render != nil {
		p.render.Layout(p.Size())
	}
}

func (p *transferPanel) CreateRenderer() fyne.WidgetRenderer {
	r := &transferPanelRenderer{owner: p}
	p.render = r
	return r
}

type transferPanelRenderer struct {
	owner *transferPanel
}

func (r *transferPanelRenderer) Layout(size fyne.Size) {
	p := r.owner
	searchH := float32(0)
	if p.search != nil {
		searchH = 28 + 8
	}
	p.bg.Resize(size)
	p.bg.Move(fyne.NewPos(0, 0))
	const headerH float32 = 40
	// 全选复选框
	cb := p.all.MinSize()
	p.all.Resize(cb)
	p.all.Move(fyne.NewPos(12, (headerH-cb.Height)/2))
	titleLH := measure("中", uikit.FS13, true).Height
	p.title.Resize(fyne.NewSize(size.Width-36-70, titleLH))
	p.title.Move(fyne.NewPos(36, (headerH-titleLH)/2))
	countLH := measure("0", uikit.FS12, false).Height
	p.count.Resize(fyne.NewSize(60, countLH))
	p.count.Move(fyne.NewPos(size.Width-12-60, (headerH-countLH)/2))
	y := headerH
	if p.search != nil {
		p.search.Resize(fyne.NewSize(size.Width-20, 28))
		p.search.Move(fyne.NewPos(10, y))
		y += searchH
	}
	sh := size.Height - y - 8
	if sh < 24 {
		sh = 24
	}
	p.scroll.Resize(fyne.NewSize(size.Width-2, sh))
	p.scroll.Move(fyne.NewPos(1, y))
}

func (r *transferPanelRenderer) MinSize() fyne.Size {
	p := r.owner
	return fyne.NewSize(p.owner.cfg.Width, p.owner.cfg.Height)
}

func (r *transferPanelRenderer) Refresh() {
	p := r.owner
	pl := paletteCurrent()
	p.bg.FillColor = pl.Card
	p.bg.StrokeColor = pl.Border
	p.title.Color = pl.Text
	p.count.Color = pl.Text3
	p.bg.Refresh()
	p.title.Refresh()
	p.count.Refresh()
	p.all.Refresh()
	if p.search != nil {
		p.search.Refresh()
	}
	for _, row := range p.rows {
		row.Refresh()
	}
	r.Layout(p.Size())
}

func (r *transferPanelRenderer) Objects() []fyne.CanvasObject {
	p := r.owner
	objs := []fyne.CanvasObject{p.bg, p.all, p.title, p.count}
	if p.search != nil {
		objs = append(objs, p.search)
	}
	objs = append(objs, p.scroll)
	return objs
}

func (r *transferPanelRenderer) Destroy() {}

// ── 行 ──────────────────────────────────────────────────────────────

type transferRow struct {
	widget.BaseWidget
	panel   *transferPanel
	item    TransferItem
	checked bool
	hover   bool
	render  *transferRowRenderer
}

func newTransferRow(panel *transferPanel, item TransferItem, checked bool) *transferRow {
	r := &transferRow{panel: panel, item: item, checked: checked}
	r.ExtendBaseWidget(r)
	return r
}

func (r *transferRow) Tapped(*fyne.PointEvent) {
	r.panel.owner.toggleCheck(r.panel.side, r.item.Key, r.item.Disabled)
}

func (r *transferRow) MouseIn(*desktop.MouseEvent)    { r.hover = true; r.Refresh() }
func (r *transferRow) MouseMoved(*desktop.MouseEvent) {}
func (r *transferRow) MouseOut()                      { r.hover = false; r.Refresh() }

func (r *transferRow) Cursor() desktop.Cursor {
	if r.item.Disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (r *transferRow) CreateRenderer() fyne.WidgetRenderer {
	rr := &transferRowRenderer{
		owner: r,
		bg:    canvas.NewRectangle(color.Transparent),
		box:   newRoundRect(color.Transparent, color.Transparent, 1, 4),
		check: canvas.NewImageFromResource(nil),
		label: textObj(r.item.Label, uikit.FS13, color.Black, false),
		desc:  textObj(r.item.Description, uikit.FS11, color.Black, false),
	}
	rr.check.FillMode = canvas.ImageFillContain
	if r.item.Description == "" {
		rr.desc.Hide()
	}
	r.render = rr
	rr.Refresh()
	return rr
}

type transferRowRenderer struct {
	owner *transferRow
	bg    *canvas.Rectangle
	box   *canvas.Rectangle
	check *canvas.Image
	label *canvas.Text
	desc  *canvas.Text
}

func (r *transferRow) rowHeight() float32 {
	if r.item.Description != "" {
		return 46
	}
	return 36
}

func (r *transferRowRenderer) Layout(size fyne.Size) {
	o := r.owner
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	const boxD float32 = 16
	boxX := float32(12)
	boxY := (size.Height - boxD) / 2
	if o.item.Description != "" {
		boxY = 14
	}
	r.box.Resize(fyne.NewSize(boxD, boxD))
	r.box.Move(fyne.NewPos(boxX, boxY))
	r.check.Resize(fyne.NewSize(12, 12))
	r.check.Move(fyne.NewPos(boxX+2, boxY+2))
	textX := float32(36)
	textW := size.Width - textX - 10
	if textW < 0 {
		textW = 0
	}
	if o.item.Description == "" {
		lh := measure("中", uikit.FS13, false).Height
		r.label.Resize(fyne.NewSize(textW, lh))
		r.label.Move(fyne.NewPos(textX, (size.Height-lh)/2))
	} else {
		lh := measure("中", uikit.FS13, false).Height
		dh := measure("中", uikit.FS11, false).Height
		blockH := lh + 2 + dh
		top := (size.Height - blockH) / 2
		r.label.Resize(fyne.NewSize(textW, lh))
		r.label.Move(fyne.NewPos(textX, top))
		r.desc.Resize(fyne.NewSize(textW, dh))
		r.desc.Move(fyne.NewPos(textX, top+lh+2))
	}
}

func (r *transferRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(80, r.owner.rowHeight())
}

func (r *transferRowRenderer) Refresh() {
	o := r.owner
	pl := paletteCurrent()
	r.bg.FillColor = color.Transparent
	if o.hover && !o.item.Disabled {
		r.bg.FillColor = pl.Hover
	}
	boxFill, boxStroke := pl.MenuBg, pl.BorderStrong
	if o.item.Disabled {
		boxFill = pl.Surface1
		boxStroke = pl.Border
	} else if o.checked {
		boxFill = pl.Accent
		boxStroke = pl.Accent
	}
	r.box.FillColor = boxFill
	r.box.StrokeColor = boxStroke
	r.box.Refresh()
	r.bg.Refresh()
	if o.checked {
		r.check.Resource = IconResource(IconCheck, pl.AccentText)
		r.check.Show()
	} else {
		r.check.Hide()
	}
	r.check.Refresh()
	labelCol := pl.Text
	if o.item.Disabled {
		labelCol = pl.Text3
	}
	r.label.Color = labelCol
	r.label.Refresh()
	r.desc.Color = pl.Text3
	r.desc.Refresh()
	r.Layout(o.Size())
}

func (r *transferRowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.box, r.check, r.label, r.desc}
}

func (r *transferRowRenderer) Destroy() {}

// ── 小型复选框（全选用） ─────────────────────────────────────────────

type transferCheck struct {
	widget.BaseWidget
	checked       bool
	indeterminate bool
	disabled      bool
	hover         bool
	onTap         func()
	render        *transferCheckRenderer
}

func newTransferCheck(onTap func()) *transferCheck {
	c := &transferCheck{onTap: onTap}
	c.ExtendBaseWidget(c)
	return c
}

func (c *transferCheck) setChecked(v bool)       { c.checked = v }
func (c *transferCheck) setIndeterminate(v bool) { c.indeterminate = v }
func (c *transferCheck) setDisabled(v bool)      { c.disabled = v }

func (c *transferCheck) Tapped(*fyne.PointEvent) {
	if c.disabled || c.onTap == nil {
		return
	}
	c.onTap()
}

func (c *transferCheck) MouseIn(*desktop.MouseEvent)    { c.hover = true }
func (c *transferCheck) MouseMoved(*desktop.MouseEvent) {}
func (c *transferCheck) MouseOut()                      { c.hover = false }

func (c *transferCheck) Cursor() desktop.Cursor {
	if c.disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (c *transferCheck) CreateRenderer() fyne.WidgetRenderer {
	r := &transferCheckRenderer{owner: c, box: newRoundRect(color.Transparent, color.Transparent, 1, 4), icon: canvas.NewImageFromResource(nil)}
	r.icon.FillMode = canvas.ImageFillContain
	c.render = r
	return r
}

type transferCheckRenderer struct {
	owner *transferCheck
	box   *canvas.Rectangle
	icon  *canvas.Image
}

func (r *transferCheckRenderer) Layout(size fyne.Size) {
	c := r.owner
	boxD := float32(16)
	y := (size.Height - boxD) / 2
	r.box.Resize(fyne.NewSize(boxD, boxD))
	r.box.Move(fyne.NewPos(0, y))
	r.icon.Resize(fyne.NewSize(12, 12))
	r.icon.Move(fyne.NewPos(2, y+2))
	_ = c
}

func (r *transferCheckRenderer) MinSize() fyne.Size { return fyne.NewSize(16, 28) }

func (r *transferCheckRenderer) Refresh() {
	c := r.owner
	p := paletteCurrent()
	fill, stroke := p.MenuBg, p.BorderStrong
	if c.disabled {
		fill, stroke = p.Surface1, p.Border
	} else if c.checked || c.indeterminate {
		fill, stroke = p.Accent, p.Accent
	}
	r.box.FillColor = fill
	r.box.StrokeColor = stroke
	r.box.Refresh()
	if c.indeterminate {
		r.icon.Resource = IconResource(IconMinus, p.AccentText)
		r.icon.Show()
	} else if c.checked {
		r.icon.Resource = IconResource(IconCheck, p.AccentText)
		r.icon.Show()
	} else {
		r.icon.Hide()
	}
	r.icon.Refresh()
	r.Layout(c.Size())
}

func (r *transferCheckRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.box, r.icon}
}
func (r *transferCheckRenderer) Destroy() {}
