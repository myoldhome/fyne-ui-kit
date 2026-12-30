package fyneui

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "gitee.com/oldhome/fyne-ui-kit/theme"
)

// TreeNode 是树节点。
type TreeNode struct {
	Key      string
	Title    string
	Children []TreeNode
	Disabled bool
}

// TreeConfig 是树形控件配置。
type TreeConfig struct {
	Nodes            []TreeNode
	SelectedKey      string
	ExpandedKeys     []string
	DefaultExpandAll bool
	Checkable        bool
	CheckedKeys      []string
	OnSelect         func(key string)
	OnCheck          func(keys []string)
}

// Tree 是树形控件（对应 Ant Design Tree）：展开/折叠、选中、复选。
type Tree struct {
	widget.BaseWidget
	mu       sync.RWMutex
	cfg      TreeConfig
	selected string
	expanded map[string]bool
	checked  map[string]bool
	hover    int
	render   *treeRenderer
}

var (
	_ fyne.Tappable      = (*Tree)(nil)
	_ desktop.Hoverable  = (*Tree)(nil)
	_ desktop.Cursorable = (*Tree)(nil)
)

const treeRowH float32 = 30

// NewTree 创建树形控件。
func NewTree(cfg TreeConfig) *Tree {
	t := &Tree{cfg: cfg, selected: cfg.SelectedKey, expanded: map[string]bool{}, checked: map[string]bool{}, hover: -1}
	for _, k := range cfg.ExpandedKeys {
		t.expanded[k] = true
	}
	for _, k := range cfg.CheckedKeys {
		t.checked[k] = true
	}
	if cfg.DefaultExpandAll {
		t.expandAllLocked(true)
	}
	t.ExtendBaseWidget(t)
	return t
}

func (t *Tree) hasChildren(n TreeNode) bool { return len(n.Children) > 0 }

func (t *Tree) expandAllLocked(v bool) {
	var walk func(nodes []TreeNode)
	walk = func(nodes []TreeNode) {
		for _, n := range nodes {
			if len(n.Children) > 0 {
				if v {
					t.expanded[n.Key] = true
				} else {
					delete(t.expanded, n.Key)
				}
				walk(n.Children)
			}
		}
	}
	walk(t.cfg.Nodes)
}

// ExpandAll 展开全部节点。
func (t *Tree) ExpandAll() {
	t.mu.Lock()
	t.expandAllLocked(true)
	t.mu.Unlock()
	t.Refresh()
}

// CollapseAll 折叠全部节点。
func (t *Tree) CollapseAll() {
	t.mu.Lock()
	t.expandAllLocked(false)
	t.mu.Unlock()
	t.Refresh()
}

// Selected 返回当前选中的节点 Key。
func (t *Tree) Selected() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.selected
}

// SetSelected 设置选中节点（不触发 OnSelect）。
func (t *Tree) SetSelected(key string) {
	t.mu.Lock()
	t.selected = key
	t.mu.Unlock()
	t.Refresh()
}

// CheckedKeys 返回已勾选的节点 Key（按树的展示顺序）。
func (t *Tree) CheckedKeys() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := []string{}
	var walk func(nodes []TreeNode)
	walk = func(nodes []TreeNode) {
		for _, n := range nodes {
			if t.checked[n.Key] {
				out = append(out, n.Key)
			}
			walk(n.Children)
		}
	}
	walk(t.cfg.Nodes)
	return out
}

// SetCheckedKeys 设置勾选节点（不触发 OnCheck）。
func (t *Tree) SetCheckedKeys(keys ...string) {
	t.mu.Lock()
	t.checked = map[string]bool{}
	for _, k := range keys {
		t.checked[k] = true
	}
	t.mu.Unlock()
	t.Refresh()
}

type treeRow struct {
	key      string
	title    string
	depth    int
	hasKids  bool
	expanded bool
	disabled bool
	selected bool
	checked  bool
}

func (t *Tree) visibleRows() []treeRow {
	t.mu.RLock()
	defer t.mu.RUnlock()
	var rows []treeRow
	var walk func(nodes []TreeNode, depth int)
	walk = func(nodes []TreeNode, depth int) {
		for _, n := range nodes {
			exp := t.expanded[n.Key]
			rows = append(rows, treeRow{
				key: n.Key, title: n.Title, depth: depth,
				hasKids: len(n.Children) > 0, expanded: exp,
				disabled: n.Disabled, selected: t.selected == n.Key,
				checked: t.checked[n.Key],
			})
			if len(n.Children) > 0 && exp {
				walk(n.Children, depth+1)
			}
		}
	}
	walk(t.cfg.Nodes, 0)
	return rows
}

func (t *Tree) toggleExpanded(key string) {
	t.mu.Lock()
	if t.expanded[key] {
		delete(t.expanded, key)
	} else {
		t.expanded[key] = true
	}
	t.mu.Unlock()
	t.Refresh()
}

func (t *Tree) toggleChecked(key string) {
	t.mu.Lock()
	// 找到该节点并级联子节点
	var target *TreeNode
	var find func(nodes []TreeNode) *TreeNode
	find = func(nodes []TreeNode) *TreeNode {
		for i := range nodes {
			if nodes[i].Key == key {
				return &nodes[i]
			}
			if c := find(nodes[i].Children); c != nil {
				return c
			}
		}
		return nil
	}
	target = find(t.cfg.Nodes)
	checked := !t.checked[key]
	var apply func(n TreeNode)
	apply = func(n TreeNode) {
		if n.Disabled {
			return
		}
		if checked {
			t.checked[n.Key] = true
		} else {
			delete(t.checked, n.Key)
		}
		for _, c := range n.Children {
			apply(c)
		}
	}
	if target != nil && !target.Disabled {
		apply(*target)
	}
	cb := t.cfg.OnCheck
	t.mu.Unlock()
	t.Refresh()
	if cb != nil {
		cb(t.CheckedKeys())
	}
}

func (t *Tree) CreateRenderer() fyne.WidgetRenderer {
	if t.render == nil {
		t.render = &treeRenderer{owner: t}
		t.render.rebuild()
	}
	return t.render
}

type treeRowRect struct {
	row      rectBox
	toggle   rectBox
	check    rectBox
	hasTog   bool
	hasCheck bool
}

type treeRenderer struct {
	owner   *Tree
	rows    []treeRow
	bgs     []*canvas.Rectangle
	toggles []*canvas.Image
	boxes   []*canvas.Rectangle
	checks  []*canvas.Image
	texts   []*canvas.Text
	objects []fyne.CanvasObject
	rects   []treeRowRect
}

func (r *treeRenderer) rebuild() {
	t := r.owner
	t.mu.RLock()
	checkable, hover := t.cfg.Checkable, t.hover
	t.mu.RUnlock()
	rows := t.visibleRows()
	p := paletteOfWidget(t)
	r.rows = rows
	r.bgs = make([]*canvas.Rectangle, len(rows))
	r.toggles = make([]*canvas.Image, len(rows))
	r.boxes = make([]*canvas.Rectangle, len(rows))
	r.checks = make([]*canvas.Image, len(rows))
	r.texts = make([]*canvas.Text, len(rows))
	r.rects = make([]treeRowRect, len(rows))
	r.objects = make([]fyne.CanvasObject, 0, len(rows)*5)
	for i, row := range rows {
		bg := newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM)
		if row.selected {
			bg.FillColor = p.AccentSoft
		} else if i == hover && !row.disabled {
			bg.FillColor = p.Hover
		}
		bg.Refresh()
		r.bgs[i] = bg
		r.objects = append(r.objects, bg)

		tog := canvas.NewImageFromResource(nil)
		tog.FillMode = canvas.ImageFillContain
		if row.hasKids {
			name := IconChevronRight
			if row.expanded {
				name = IconChevronDown
			}
			col := p.Text3
			if i == hover && !row.disabled {
				col = p.Text2
			}
			tog.Resource = IconResource(name, col)
		}
		r.toggles[i] = tog
		r.objects = append(r.objects, tog)

		var box *canvas.Rectangle
		var chk *canvas.Image
		if checkable {
			box = newRoundRect(p.MenuBg, p.Border, 1, 4)
			if row.checked {
				box.FillColor = p.Accent
				box.StrokeColor = p.Accent
			}
			r.boxes[i] = box
			r.objects = append(r.objects, box)
			chk = canvas.NewImageFromResource(nil)
			chk.FillMode = canvas.ImageFillContain
			if row.checked {
				chk.Resource = IconResource(IconCheck, p.AccentText)
			}
			r.checks[i] = chk
			r.objects = append(r.objects, chk)
		}

		col := p.Text
		if row.selected && !row.disabled {
			col = p.AccentSoftText
		}
		if row.disabled {
			col = p.Text3
		}
		txt := textObj(row.title, uikit.FS13, col, row.selected && !row.disabled)
		r.texts[i] = txt
		r.objects = append(r.objects, txt)
	}
}

func (r *treeRenderer) Layout(size fyne.Size) {
	for i, row := range r.rows {
		y := float32(i) * treeRowH
		r.bgs[i].Resize(fyne.NewSize(size.Width, treeRowH))
		r.bgs[i].Move(fyne.NewPos(0, y))
		indent := uikit.Spacing3 + float32(row.depth)*16
		r.rects[i].row = rectBox{x: 0, y: y, w: size.Width, h: treeRowH}
		r.toggles[i].Resize(fyne.NewSize(12, 12))
		r.toggles[i].Move(fyne.NewPos(indent+2, y+(treeRowH-12)/2))
		if row.hasKids {
			r.rects[i].toggle = rectBox{x: indent, y: y, w: 18, h: treeRowH}
			r.rects[i].hasTog = true
		}
		titleX := indent + 18
		if r.boxes[i] != nil {
			r.boxes[i].Resize(fyne.NewSize(16, 16))
			r.boxes[i].Move(fyne.NewPos(indent+18, y+(treeRowH-16)/2))
			r.rects[i].check = rectBox{x: indent + 16, y: y, w: 22, h: treeRowH}
			r.rects[i].hasCheck = true
			r.checks[i].Resize(fyne.NewSize(12, 12))
			r.checks[i].Move(fyne.NewPos(indent+20, y+(treeRowH-12)/2))
			titleX = indent + 40
		}
		lh := measure("中", uikit.FS13, row.selected).Height
		tw := measure(row.title, uikit.FS13, row.selected).Width + 2
		if titleX+tw > size.Width {
			tw = size.Width - titleX
			if tw < 0 {
				tw = 0
			}
		}
		r.texts[i].Resize(fyne.NewSize(tw, lh))
		r.texts[i].Move(fyne.NewPos(titleX, y+(treeRowH-lh)/2))
	}
}

func (r *treeRenderer) MinSize() fyne.Size {
	rows := r.owner.visibleRows()
	t := r.owner
	t.mu.RLock()
	checkable := t.cfg.Checkable
	t.mu.RUnlock()
	w := float32(200)
	h := float32(0)
	for _, row := range rows {
		indent := uikit.Spacing3 + float32(row.depth)*16 + 18
		if checkable {
			indent += 22
		}
		tw := indent + measure(row.title, uikit.FS13, false).Width + 12
		if tw > w {
			w = tw
		}
	}
	h = float32(len(rows)) * treeRowH
	if h <= 0 {
		h = treeRowH
	}
	return fyne.NewSize(w, h)
}

func (r *treeRenderer) Refresh() {
	r.rebuild()
	r.Layout(r.owner.Size())
}

func (r *treeRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *treeRenderer) Destroy()                     {}

func (t *Tree) Tapped(ev *fyne.PointEvent) {
	if ev == nil || t.render == nil {
		return
	}
	pos := ev.Position
	in := func(r rectBox) bool {
		return pos.X >= r.x && pos.X <= r.x+r.w && pos.Y >= r.y && pos.Y <= r.y+r.h
	}
	for i := range t.render.rows {
		rr := t.render.rects[i]
		if i >= len(t.render.rows) || !in(rr.row) {
			continue
		}
		row := t.render.rows[i]
		if row.disabled {
			return
		}
		if rr.hasTog && in(rr.toggle) {
			t.toggleExpanded(row.key)
			return
		}
		if rr.hasCheck && in(rr.check) {
			t.toggleChecked(row.key)
			return
		}
		t.mu.Lock()
		changed := t.selected != row.key
		t.selected = row.key
		cb := t.cfg.OnSelect
		t.mu.Unlock()
		if changed {
			t.Refresh()
			if cb != nil {
				cb(row.key)
			}
		}
		return
	}
}

func (t *Tree) updateHover(pos fyne.Position) {
	if t.render == nil {
		return
	}
	idx := -1
	for i := range t.render.rows {
		rr := t.render.rects[i].row
		if pos.X >= rr.x && pos.X <= rr.x+rr.w && pos.Y >= rr.y && pos.Y <= rr.y+rr.h {
			idx = i
			break
		}
	}
	t.mu.Lock()
	changed := idx != t.hover
	t.hover = idx
	t.mu.Unlock()
	if changed {
		t.Refresh()
	}
}

func (t *Tree) MouseIn(e *desktop.MouseEvent) {
	if e != nil {
		t.updateHover(e.Position)
	}
}
func (t *Tree) MouseMoved(e *desktop.MouseEvent) {
	if e != nil {
		t.updateHover(e.Position)
	}
}

func (t *Tree) MouseOut() {
	if t.hover != -1 {
		t.mu.Lock()
		t.hover = -1
		t.mu.Unlock()
		t.Refresh()
	}
}

func (t *Tree) Cursor() desktop.Cursor {
	if t.hover >= 0 && t.render != nil && t.hover < len(t.render.rows) && !t.render.rows[t.hover].disabled {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}
