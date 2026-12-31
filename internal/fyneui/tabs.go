package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// TabType 是页签外观。
type TabType int

const (
	TabLine TabType = iota // 下划线页签（默认）
	TabPill                // 胶囊/分段页签
)

// TabItem 是一个页签。
type TabItem struct {
	Key      string
	Label    string
	Content  fyne.CanvasObject
	Disabled bool
}

// TabsConfig 是页签配置。
type TabsConfig struct {
	Items    []TabItem
	Active   string // 默认第一个
	Type     TabType
	OnChange func(key string)
}

// Tabs 是页签容器（对应 Ant Design Tabs）。
type Tabs struct {
	widget.BaseWidget
	cfg     TabsConfig
	active  int
	header  *tabHeader
	content fyne.CanvasObject
	render  *tabsRenderer
}

// NewTabs 创建页签容器。
func NewTabs(cfg TabsConfig) *Tabs {
	t := &Tabs{cfg: cfg, active: 0}
	for i, it := range cfg.Items {
		if it.Key == cfg.Active && !it.Disabled {
			t.active = i
			break
		}
	}
	t.header = newTabHeader(t)
	t.ExtendBaseWidget(t)
	t.content = t.currentContent()
	return t
}

func (t *Tabs) currentContent() fyne.CanvasObject {
	if t.active < 0 || t.active >= len(t.cfg.Items) {
		return nil
	}
	return t.cfg.Items[t.active].Content
}

// ActiveKey 返回当前页签 key。
func (t *Tabs) ActiveKey() string {
	if t.active < 0 || t.active >= len(t.cfg.Items) {
		return ""
	}
	return t.cfg.Items[t.active].Key
}

// SetActive 切换页签。
func (t *Tabs) SetActive(key string) {
	for i, it := range t.cfg.Items {
		if it.Key == key && !it.Disabled {
			t.setActive(i, true)
			return
		}
	}
}

func (t *Tabs) setActive(i int, fire bool) {
	if i == t.active || i < 0 || i >= len(t.cfg.Items) {
		return
	}
	t.active = i
	t.content = t.currentContent()
	t.header.Refresh()
	if t.render != nil {
		t.render.headerHeight()
		t.Refresh()
	}
	if fire && t.cfg.OnChange != nil {
		t.cfg.OnChange(t.cfg.Items[i].Key)
	}
}

func (t *Tabs) CreateRenderer() fyne.WidgetRenderer {
	t.render = &tabsRenderer{owner: t}
	return t.render
}

type tabsRenderer struct {
	owner *Tabs
}

func (r *tabsRenderer) headerHeight() float32 {
	if len(r.owner.cfg.Items) == 0 {
		return 0
	}
	return r.owner.header.MinSize().Height
}

func (r *tabsRenderer) Layout(size fyne.Size) {
	t := r.owner
	hh := r.headerHeight()
	t.header.Resize(fyne.NewSize(size.Width, hh))
	t.header.Move(fyne.NewPos(0, 0))
	if t.content != nil {
		top := hh
		if hh > 0 {
			top += uikit.Spacing3
		}
		ch := size.Height - top
		if ch < 0 {
			ch = 0
		}
		t.content.Resize(fyne.NewSize(size.Width, ch))
		t.content.Move(fyne.NewPos(0, top))
	}
}

func (r *tabsRenderer) MinSize() fyne.Size {
	t := r.owner
	w := float32(0)
	if len(t.cfg.Items) > 0 {
		w = t.header.MinSize().Width
	}
	h := r.headerHeight()
	if t.content != nil {
		cs := t.content.MinSize()
		if cs.Width > w {
			w = cs.Width
		}
		h += uikit.Spacing3 + cs.Height
	}
	return fyne.NewSize(w, h)
}

func (r *tabsRenderer) Refresh() {
	t := r.owner
	t.header.Refresh()
	if t.content != nil {
		t.content.Refresh()
	}
	if t.Size().Width > 0 {
		r.Layout(t.Size())
	}
}

func (r *tabsRenderer) Objects() []fyne.CanvasObject {
	t := r.owner
	objs := []fyne.CanvasObject{t.header}
	if t.content != nil {
		objs = append(objs, t.content)
	}
	return objs
}

func (r *tabsRenderer) Destroy() {}

type tabHeader struct {
	widget.BaseWidget
	owner *Tabs
	cells []*tabCell
}

func newTabHeader(owner *Tabs) *tabHeader {
	h := &tabHeader{owner: owner}
	for i, it := range owner.cfg.Items {
		idx := i
		h.cells = append(h.cells, newTabCell(it, owner.cfg.Type, i == owner.active, func() {
			owner.setActive(idx, true)
		}))
	}
	h.ExtendBaseWidget(h)
	return h
}

func (h *tabHeader) CreateRenderer() fyne.WidgetRenderer {
	return &tabHeaderRenderer{owner: h}
}

func (h *tabHeader) Refresh() {
	if len(h.cells) == len(h.owner.cfg.Items) {
		for i, c := range h.cells {
			c.setActive(i == h.owner.active)
		}
	}
	h.BaseWidget.Refresh()
}

type tabHeaderRenderer struct {
	owner *tabHeader
}

func (r *tabHeaderRenderer) Layout(size fyne.Size) {
	x := float32(0)
	for _, c := range r.owner.cells {
		ms := c.MinSize()
		c.Resize(fyne.NewSize(ms.Width, size.Height))
		c.Move(fyne.NewPos(x, 0))
		x += ms.Width + uikit.Spacing2
	}
}

func (r *tabHeaderRenderer) MinSize() fyne.Size {
	w := float32(0)
	h := float32(0)
	for i, c := range r.owner.cells {
		ms := c.MinSize()
		w += ms.Width
		if i > 0 {
			w += uikit.Spacing2
		}
		if ms.Height > h {
			h = ms.Height
		}
	}
	return fyne.NewSize(w, h)
}

func (r *tabHeaderRenderer) Refresh() {
	for _, c := range r.owner.cells {
		c.Refresh()
	}
}

func (r *tabHeaderRenderer) Objects() []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, len(r.owner.cells))
	for i, c := range r.owner.cells {
		out[i] = c
	}
	return out
}

func (r *tabHeaderRenderer) Destroy() {}

type tabCell struct {
	widget.BaseWidget
	label    string
	typ      TabType
	active   bool
	hover    bool
	disabled bool
	onTap    func()
	bg       *canvas.Rectangle
	text     *canvas.Text
	line     *canvas.Rectangle
}

var (
	_ fyne.Tappable     = (*tabCell)(nil)
	_ desktop.Hoverable = (*tabCell)(nil)
)

func newTabCell(it TabItem, typ TabType, active bool, onTap func()) *tabCell {
	c := &tabCell{label: it.Label, typ: typ, active: active, disabled: it.Disabled, onTap: onTap}
	c.ExtendBaseWidget(c)
	return c
}

func (c *tabCell) setActive(v bool) {
	if c.active == v {
		return
	}
	c.active = v
	c.Refresh()
}

func (c *tabCell) CreateRenderer() fyne.WidgetRenderer {
	c.bg = canvas.NewRectangle(color.Transparent)
	c.text = textObj(c.label, uikit.FS13, color.Black, false)
	c.line = canvas.NewRectangle(color.Transparent)
	r := &tabCellRenderer{owner: c}
	c.apply()
	return r
}

func (c *tabCell) apply() {
	p := paletteOfWidget(c)
	if c.typ == TabLine {
		c.bg.FillColor = color.Transparent
		if c.hover && !c.disabled {
			c.bg.FillColor = p.Hover
		}
		if c.active {
			c.bg.FillColor = color.Transparent
		}
		c.line.FillColor = color.Transparent
		if c.active {
			c.line.FillColor = p.Accent
		}
	} else {
		c.bg.CornerRadius = uikit.RadiusSM
		c.bg.FillColor = color.Transparent
		if c.active {
			c.bg.FillColor = p.AccentSoft
		} else if c.hover && !c.disabled {
			c.bg.FillColor = p.Hover
		}
		c.line.FillColor = color.Transparent
	}
	c.bg.Refresh()
	c.line.Refresh()
	switch {
	case c.disabled:
		c.text.Color = p.Text3
	case c.active && c.typ == TabPill:
		c.text.Color = p.Accent
	case c.active:
		c.text.Color = p.Text
	default:
		c.text.Color = p.Text3
	}
	c.text.TextStyle = fyne.TextStyle{Bold: c.active}
	// 文字在页签单元内水平居中（单元宽度 = 文字宽度 + 左右各 12px 内边距）。
	c.text.Alignment = fyne.TextAlignCenter
	c.text.Refresh()
}

func (c *tabCell) Tapped(*fyne.PointEvent) {
	if c.disabled || c.onTap == nil {
		return
	}
	c.onTap()
}

func (c *tabCell) MouseIn(*desktop.MouseEvent) {
	c.hover = true
	c.Refresh()
}

func (c *tabCell) MouseMoved(*desktop.MouseEvent) {}

func (c *tabCell) MouseOut() {
	c.hover = false
	c.Refresh()
}

type tabCellRenderer struct {
	owner *tabCell
}

func (r *tabCellRenderer) Layout(size fyne.Size) {
	c := r.owner
	c.bg.Resize(size)
	c.bg.Move(fyne.NewPos(0, 0))
	if c.typ == TabLine {
		c.text.Alignment = fyne.TextAlignCenter
		c.text.Resize(fyne.NewSize(size.Width, 20))
		c.text.Move(fyne.NewPos(0, (size.Height-20)/2-1))
		// 下划线只在文字正下方，并与文字一起居中，不能铺满整个页签单元。
		lw := measure(c.label, uikit.FS13, true).Width
		if lw > size.Width {
			lw = size.Width
		}
		c.line.Resize(fyne.NewSize(lw, 2))
		c.line.Move(fyne.NewPos((size.Width-lw)/2, size.Height-2))
	} else {
		c.text.Alignment = fyne.TextAlignCenter
		c.text.Resize(fyne.NewSize(size.Width, 20))
		c.text.Move(fyne.NewPos(0, (size.Height-20)/2))
	}
}

func (r *tabCellRenderer) MinSize() fyne.Size {
	c := r.owner
	w := measure(c.label, uikit.FS13, true).Width + 24
	if c.typ == TabPill {
		return fyne.NewSize(w, 30)
	}
	return fyne.NewSize(w, 36)
}

func (r *tabCellRenderer) Refresh() {
	r.owner.apply()
}

func (r *tabCellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.text, r.owner.line}
}

func (r *tabCellRenderer) Destroy() {}
