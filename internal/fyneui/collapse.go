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

// CollapseItem 是折叠面板的一项。
type CollapseItem struct {
	Key     string
	Title   string
	Content fyne.CanvasObject
}

// CollapseConfig 是折叠面板配置。
type CollapseConfig struct {
	Items     []CollapseItem
	Active    []string // 初始展开项的 Key
	Accordion bool     // 手风琴模式：同时只展开一项
	OnChanged func(active []string)
}

// Collapse 是折叠面板（对应 Ant Design Collapse）。
type Collapse struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    CollapseConfig
	open   map[string]bool
	hover  int
	render *collapseRenderer
}

var (
	_ fyne.Tappable      = (*Collapse)(nil)
	_ desktop.Hoverable  = (*Collapse)(nil)
	_ desktop.Cursorable = (*Collapse)(nil)
)

// NewCollapse 创建折叠面板。
func NewCollapse(cfg CollapseConfig) *Collapse {
	c := &Collapse{cfg: cfg, open: map[string]bool{}, hover: -1}
	for _, k := range cfg.Active {
		c.open[k] = true
		if cfg.Accordion {
			break
		}
	}
	c.ExtendBaseWidget(c)
	return c
}

// Active 返回当前展开项的 Key（按配置顺序）。
func (c *Collapse) Active() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]string, 0, len(c.open))
	for _, it := range c.cfg.Items {
		if c.open[it.Key] {
			out = append(out, it.Key)
		}
	}
	return out
}

// SetActive 设置展开项（不触发 OnChanged）。
func (c *Collapse) SetActive(keys ...string) {
	c.mu.Lock()
	c.open = map[string]bool{}
	for _, k := range keys {
		c.open[k] = true
		if c.cfg.Accordion {
			break
		}
	}
	c.mu.Unlock()
	c.Refresh()
}

// Toggle 切换指定项的展开状态，并触发 OnChanged。
func (c *Collapse) Toggle(key string) {
	c.mu.Lock()
	was := c.open[key]
	if c.cfg.Accordion {
		c.open = map[string]bool{}
	}
	if was {
		delete(c.open, key)
	} else {
		c.open[key] = true
	}
	cb := c.cfg.OnChanged
	c.mu.Unlock()
	c.Refresh()
	if cb != nil {
		cb(c.Active())
	}
}

func (c *Collapse) CreateRenderer() fyne.WidgetRenderer {
	if c.render == nil {
		r := &collapseRenderer{owner: c}
		c.render = r
		r.build()
		r.apply()
	}
	return c.render
}

func (c *Collapse) headerAt(pos fyne.Position) int {
	if c.render == nil {
		return -1
	}
	c.mu.RLock()
	n := len(c.cfg.Items)
	c.mu.RUnlock()
	for i := 0; i < n && i < len(c.render.headerRects); i++ {
		r := c.render.headerRects[i]
		if pos.X >= r.x && pos.X <= r.x+r.w && pos.Y >= r.y && pos.Y <= r.y+r.h {
			return i
		}
	}
	return -1
}

func (c *Collapse) Tapped(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	idx := c.headerAt(ev.Position)
	if idx < 0 {
		return
	}
	c.mu.RLock()
	key := c.cfg.Items[idx].Key
	c.mu.RUnlock()
	c.Toggle(key)
}

func (c *Collapse) MouseIn(e *desktop.MouseEvent) {
	if e == nil {
		return
	}
	idx := c.headerAt(e.Position)
	c.mu.Lock()
	changed := idx != c.hover
	c.hover = idx
	c.mu.Unlock()
	if changed {
		c.Refresh()
	}
}

func (c *Collapse) MouseMoved(e *desktop.MouseEvent) { c.MouseIn(e) }

func (c *Collapse) MouseOut() {
	if c.hover != -1 {
		c.hover = -1
		c.Refresh()
	}
}

func (c *Collapse) Cursor() desktop.Cursor {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.hover >= 0 && c.hover < len(c.cfg.Items) {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

type collapseRenderer struct {
	owner       *Collapse
	bg          *canvas.Rectangle
	lines       []*canvas.Rectangle
	titles      []*canvas.Text
	chevrons    []*canvas.Image
	headerRects []rectBox
	objects     []fyne.CanvasObject
}

const collapseHeaderH float32 = 40

func (r *collapseRenderer) build() {
	o := r.owner
	o.mu.RLock()
	items := o.cfg.Items
	o.mu.RUnlock()
	r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
	r.objects = []fyne.CanvasObject{r.bg}
	r.titles = make([]*canvas.Text, len(items))
	r.chevrons = make([]*canvas.Image, len(items))
	r.lines = make([]*canvas.Rectangle, len(items))
	r.headerRects = make([]rectBox, len(items))
	for i, it := range items {
		txt := textObj(it.Title, uikit.FS13, color.Black, true)
		img := canvas.NewImageFromResource(nil)
		img.FillMode = canvas.ImageFillContain
		line := canvas.NewRectangle(color.Transparent)
		r.titles[i] = txt
		r.chevrons[i] = img
		r.lines[i] = line
		r.objects = append(r.objects, line, txt, img)
		if it.Content != nil {
			r.objects = append(r.objects, it.Content)
		}
	}
}

func (r *collapseRenderer) apply() {
	o := r.owner
	o.mu.RLock()
	items, open, hover := o.cfg.Items, copyOpen(o.open), o.hover
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	r.bg.FillColor = p.Card
	r.bg.StrokeColor = p.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusLG
	r.bg.Refresh()
	for i, it := range items {
		txt := r.titles[i]
		col := p.Text
		if hover == i {
			col = p.Accent
		}
		txt.Text = it.Title
		txt.Color = col
		txt.Refresh()
		icon := IconChevronRight
		if open[it.Key] {
			icon = IconChevronDown
		}
		ic := p.Text3
		if hover == i {
			ic = p.Text2
		}
		r.chevrons[i].Resource = IconResource(icon, ic)
		r.chevrons[i].Refresh()
		r.lines[i].FillColor = p.Border
		r.lines[i].Refresh()
		if it.Content != nil {
			it.Content.Refresh()
		}
	}
}

func copyOpen(m map[string]bool) map[string]bool {
	out := make(map[string]bool, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (r *collapseRenderer) contentH(i int) float32 {
	o := r.owner
	o.mu.RLock()
	content := o.cfg.Items[i].Content
	o.mu.RUnlock()
	if content == nil {
		return 0
	}
	return content.MinSize().Height
}

func (r *collapseRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.mu.RLock()
	items, open := o.cfg.Items, copyOpen(o.open)
	o.mu.RUnlock()
	totalH := float32(0)
	for i := range items {
		totalH += collapseHeaderH
		if open[items[i].Key] {
			if ch := r.contentH(i); ch > 0 {
				totalH += ch + uikit.Spacing3
			}
		}
		if i < len(items)-1 {
			totalH += 1
		}
	}
	r.bg.Resize(fyne.NewSize(size.Width, totalH))
	r.bg.Move(fyne.NewPos(0, 0))
	y := float32(0)
	for i, it := range items {
		txt := r.titles[i]
		th := measure(it.Title, uikit.FS13, true).Height
		tw := measure(it.Title, uikit.FS13, true).Width
		txt.Resize(fyne.NewSize(tw+2, th))
		txt.Move(fyne.NewPos(uikit.Spacing4, y+(collapseHeaderH-th)/2))
		img := r.chevrons[i]
		img.Resize(fyne.NewSize(14, 14))
		img.Move(fyne.NewPos(size.Width-uikit.Spacing4-14, y+(collapseHeaderH-14)/2))
		r.headerRects[i] = rectBox{x: 0, y: y, w: size.Width, h: collapseHeaderH}
		y += collapseHeaderH
		if it.Content != nil {
			content := it.Content
			expanded := open[it.Key]
			if expanded {
				ch := r.contentH(i)
				if ch > 0 {
					cw := size.Width - uikit.Spacing4*2
					if cw < 0 {
						cw = 0
					}
					content.Resize(fyne.NewSize(cw, ch))
					content.Move(fyne.NewPos(uikit.Spacing4, y))
					y += ch + uikit.Spacing3
				}
				content.Show()
			} else {
				content.Hide()
			}
		}
		if i < len(items)-1 {
			line := r.lines[i]
			line.Resize(fyne.NewSize(size.Width-8, 1))
			line.Move(fyne.NewPos(4, y))
			y += 1
		}
	}
	// 最后一项之后的分隔线隐藏
	if len(r.lines) > 0 {
		last := r.lines[len(r.lines)-1]
		last.Resize(fyne.NewSize(0, 0))
	}
}

func (r *collapseRenderer) MinSize() fyne.Size {
	o := r.owner
	o.mu.RLock()
	items, open := o.cfg.Items, copyOpen(o.open)
	o.mu.RUnlock()
	w := float32(220)
	h := float32(0)
	for i, it := range items {
		if tw := measure(it.Title, uikit.FS13, true).Width + uikit.Spacing4*2 + 14 + uikit.Spacing3; tw > w {
			w = tw
		}
		h += collapseHeaderH
		if open[it.Key] {
			if ch := r.contentH(i); ch > 0 {
				h += ch + uikit.Spacing3
			}
		}
		if i < len(items)-1 {
			h += 1
		}
	}
	if len(items) == 0 {
		h = collapseHeaderH
	}
	return fyne.NewSize(w, h)
}

func (r *collapseRenderer) Refresh() {
	r.apply()
	r.Layout(r.owner.Size())
}

func (r *collapseRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *collapseRenderer) Destroy()                     {}
