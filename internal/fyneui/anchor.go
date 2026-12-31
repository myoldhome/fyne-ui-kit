package fyneui

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// AnchorItem 是锚点列表的一项。
type AnchorItem struct {
	Key   string
	Title string
}

// AnchorConfig 是锚点导航配置（对应 Ant Design Anchor）。
type AnchorConfig struct {
	Items    []AnchorItem
	Active   string
	Width    float32 // 默认 180
	OnSelect func(key string)
	OnChange func(key string)
}

const anchorRowH float32 = 32

// Anchor 是纵向锚点导航：左侧细轨 + 当前项系统蓝指示条，点击切换并回调。
type Anchor struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    AnchorConfig
	hover  int
	render *anchorRenderer
}

var (
	_ fyne.Tappable      = (*Anchor)(nil)
	_ desktop.Hoverable  = (*Anchor)(nil)
	_ desktop.Cursorable = (*Anchor)(nil)
)

// NewAnchor 创建锚点导航；Active 为空时默认第一项。
func NewAnchor(cfg AnchorConfig) *Anchor {
	if cfg.Width <= 0 {
		cfg.Width = 180
	}
	if cfg.Active == "" && len(cfg.Items) > 0 {
		cfg.Active = cfg.Items[0].Key
	}
	a := &Anchor{cfg: cfg, hover: -1}
	a.ExtendBaseWidget(a)
	return a
}

// Active 返回当前激活项 key。
func (a *Anchor) Active() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.cfg.Active
}

// SetActive 设置当前激活项；未找到 key 时忽略。
func (a *Anchor) SetActive(key string) {
	a.mu.Lock()
	found := false
	for _, it := range a.cfg.Items {
		if it.Key == key {
			found = true
			break
		}
	}
	changed := found && a.cfg.Active != key
	if found {
		a.cfg.Active = key
	}
	cb := a.cfg.OnChange
	a.mu.Unlock()
	if changed {
		a.Refresh()
		if cb != nil {
			cb(key)
		}
	}
}

// SetItems 替换锚点项；当前激活项不存在时回退到第一项。
func (a *Anchor) SetItems(items []AnchorItem) {
	cp := append([]AnchorItem(nil), items...)
	a.mu.Lock()
	a.cfg.Items = cp
	valid := false
	for _, it := range cp {
		if it.Key == a.cfg.Active {
			valid = true
			break
		}
	}
	if !valid {
		if len(cp) > 0 {
			a.cfg.Active = cp[0].Key
		} else {
			a.cfg.Active = ""
		}
	}
	a.hover = -1
	a.mu.Unlock()
	a.Refresh()
}

// SetOnSelect 替换点击回调。
func (a *Anchor) SetOnSelect(cb func(key string)) {
	a.mu.Lock()
	a.cfg.OnSelect = cb
	a.mu.Unlock()
}

func (a *Anchor) itemAt(pos fyne.Position) int {
	a.mu.RLock()
	n := len(a.cfg.Items)
	a.mu.RUnlock()
	if pos.Y < 0 || n == 0 {
		return -1
	}
	idx := int(pos.Y / anchorRowH)
	if idx < 0 || idx >= n {
		return -1
	}
	return idx
}

func (a *Anchor) Tapped(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	idx := a.itemAt(ev.Position)
	if idx < 0 {
		return
	}
	a.mu.Lock()
	it := a.cfg.Items[idx]
	changed := a.cfg.Active != it.Key
	a.cfg.Active = it.Key
	cbSelect := a.cfg.OnSelect
	cbChange := a.cfg.OnChange
	a.mu.Unlock()
	a.Refresh()
	if changed && cbChange != nil {
		cbChange(it.Key)
	}
	if cbSelect != nil {
		cbSelect(it.Key)
	}
}

func (a *Anchor) MouseIn(*desktop.MouseEvent) {}
func (a *Anchor) MouseMoved(ev *desktop.MouseEvent) {
	if ev == nil {
		return
	}
	idx := a.itemAt(ev.Position)
	a.mu.Lock()
	changed := a.hover != idx
	a.hover = idx
	a.mu.Unlock()
	if changed {
		a.Refresh()
	}
}
func (a *Anchor) MouseOut() {
	a.mu.Lock()
	changed := a.hover != -1
	a.hover = -1
	a.mu.Unlock()
	if changed {
		a.Refresh()
	}
}
func (a *Anchor) Cursor() desktop.Cursor { return desktop.PointerCursor }

// CreateRenderer 实现 fyne.Widget。
func (a *Anchor) CreateRenderer() fyne.WidgetRenderer {
	if a.render == nil {
		r := &anchorRenderer{owner: a}
		r.rail = newRoundRect(color.Transparent, color.Transparent, 0, 1)
		r.bar = newRoundRect(color.Transparent, color.Transparent, 0, 2)
		a.render = r
		r.sync()
	}
	return a.render
}

type anchorRenderer struct {
	owner *Anchor
	rail  *canvas.Rectangle
	bar   *canvas.Rectangle
	texts []*canvas.Text
}

func (r *anchorRenderer) sync() {
	o := r.owner
	o.mu.RLock()
	items := append([]AnchorItem(nil), o.cfg.Items...)
	active := o.cfg.Active
	hover := o.hover
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	r.rail.FillColor = p.Border
	r.rail.Refresh()
	r.bar.FillColor = p.Accent
	r.bar.Refresh()
	if len(r.texts) != len(items) {
		r.texts = make([]*canvas.Text, len(items))
		for i := range r.texts {
			r.texts[i] = textObj("", uikit.FS13, p.Text2, false)
		}
	}
	for i, it := range items {
		t := r.texts[i]
		t.Text = it.Title
		col := p.Text2
		if it.Key == active {
			col = p.Accent
			t.TextStyle = fyne.TextStyle{Bold: true}
		} else if i == hover {
			col = p.Text
			t.TextStyle = fyne.TextStyle{}
		} else {
			t.TextStyle = fyne.TextStyle{}
		}
		t.Color = col
		t.Refresh()
	}
	r.Layout(o.Size())
}

func (r *anchorRenderer) MinSize() fyne.Size {
	o := r.owner
	o.mu.RLock()
	w := o.cfg.Width
	items := o.cfg.Items
	o.mu.RUnlock()
	maxW := float32(0)
	for _, it := range items {
		if tw := measure(it.Title, uikit.FS13, false).Width; tw > maxW {
			maxW = tw
		}
	}
	if need := maxW + 16 + 16; need > w {
		w = need
	}
	h := float32(len(items)) * anchorRowH
	if h < anchorRowH && len(items) == 0 {
		h = anchorRowH
	}
	return fyne.NewSize(w, h)
}

func (r *anchorRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.mu.RLock()
	items := o.cfg.Items
	active := o.cfg.Active
	o.mu.RUnlock()
	r.rail.Resize(fyne.NewSize(1, size.Height))
	r.rail.Move(fyne.NewPos(4, 0))
	barY := float32(-100)
	for i, it := range items {
		y := float32(i) * anchorRowH
		if i < len(r.texts) {
			t := r.texts[i]
			lh := measure(it.Title, uikit.FS13, false).Height
			tw := measure(it.Title, uikit.FS13, false).Width
			t.Resize(fyne.NewSize(tw+2, lh))
			t.Move(fyne.NewPos(16, y+(anchorRowH-lh)/2))
		}
		if it.Key == active {
			barY = y + (anchorRowH-16)/2
		}
	}
	if barY < 0 {
		r.bar.Hide()
	} else {
		r.bar.Show()
		r.bar.Resize(fyne.NewSize(3, 16))
		r.bar.Move(fyne.NewPos(3, barY))
	}
}

func (r *anchorRenderer) Refresh() { r.sync() }

func (r *anchorRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, 2+len(r.texts))
	objs = append(objs, r.rail, r.bar)
	for _, t := range r.texts {
		objs = append(objs, t)
	}
	return objs
}

func (r *anchorRenderer) Destroy() {}
