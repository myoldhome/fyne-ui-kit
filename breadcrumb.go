package fyneui

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// BreadcrumbItem 是面包屑的一节；OnTapped 为空表示当前页（不可点击）。
type BreadcrumbItem struct {
	Label    string
	OnTapped func()
}

// BreadcrumbConfig 是面包屑配置。
type BreadcrumbConfig struct {
	Items     []BreadcrumbItem
	Separator string // 自定义分隔文字；为空时使用 chevron-right 线性图标
}

// Breadcrumb 是路径导航（对应 Ant Design Breadcrumb）。
type Breadcrumb struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    BreadcrumbConfig
	hover  int
	render *breadcrumbRenderer
}

var (
	_ fyne.Tappable      = (*Breadcrumb)(nil)
	_ desktop.Hoverable  = (*Breadcrumb)(nil)
	_ desktop.Cursorable = (*Breadcrumb)(nil)
)

// NewBreadcrumb 创建面包屑导航。
func NewBreadcrumb(cfg BreadcrumbConfig) *Breadcrumb {
	b := &Breadcrumb{cfg: cfg, hover: -1}
	b.ExtendBaseWidget(b)
	return b
}

// SetItems 替换路径项。
func (b *Breadcrumb) SetItems(items []BreadcrumbItem) {
	b.mu.Lock()
	b.cfg.Items = items
	b.hover = -1
	b.mu.Unlock()
	b.Refresh()
}

func (b *Breadcrumb) CreateRenderer() fyne.WidgetRenderer {
	if b.render == nil {
		b.render = &breadcrumbRenderer{owner: b}
		b.render.rebuild()
	}
	return b.render
}

func (b *Breadcrumb) MouseIn(e *desktop.MouseEvent)    { b.updateHover(e) }
func (b *Breadcrumb) MouseMoved(e *desktop.MouseEvent) { b.updateHover(e) }

func (b *Breadcrumb) MouseOut() {
	if b.hover != -1 {
		b.hover = -1
		b.Refresh()
	}
}

func (b *Breadcrumb) updateHover(e *desktop.MouseEvent) {
	if e == nil {
		return
	}
	idx := b.indexAt(e.Position)
	b.mu.Lock()
	changed := idx != b.hover
	b.hover = idx
	b.mu.Unlock()
	if changed {
		b.Refresh()
	}
}

func (b *Breadcrumb) indexAt(pos fyne.Position) int {
	if b.render == nil {
		return -1
	}
	b.mu.RLock()
	items := b.cfg.Items
	b.mu.RUnlock()
	for i, r := range b.render.itemRects {
		if i >= len(items) || items[i].OnTapped == nil {
			continue
		}
		if pos.X >= r.x && pos.X <= r.x+r.w && pos.Y >= r.y && pos.Y <= r.y+r.h {
			return i
		}
	}
	return -1
}

// Tapped 触发被点击的路径项回调。
func (b *Breadcrumb) Tapped(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	idx := b.indexAt(ev.Position)
	if idx < 0 {
		return
	}
	b.mu.RLock()
	cb := b.cfg.Items[idx].OnTapped
	b.mu.RUnlock()
	if cb != nil {
		cb()
	}
}

func (b *Breadcrumb) Cursor() desktop.Cursor {
	if b.render == nil {
		return desktop.DefaultCursor
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.hover >= 0 && b.hover < len(b.cfg.Items) && b.cfg.Items[b.hover].OnTapped != nil {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

type breadcrumbRenderer struct {
	owner     *Breadcrumb
	objects   []fyne.CanvasObject
	items     []*canvas.Text
	seps      []fyne.CanvasObject
	itemW     []float32
	sepW      []float32
	itemRects []rectBox
	totalW    float32
	height    float32
}

// rectBox 是渲染器内部使用的矩形区域。
type rectBox struct {
	x, y, w, h float32
}

func (r *breadcrumbRenderer) rebuild() {
	o := r.owner
	o.mu.RLock()
	cfg, hover := o.cfg, o.hover
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	const iconSepW float32 = 22
	lineH := measure("路径", uikit.FS13, false).Height
	r.height = lineH + 4
	r.objects = r.objects[:0]
	r.items = r.items[:0]
	r.seps = r.seps[:0]
	r.itemW = r.itemW[:0]
	r.sepW = r.sepW[:0]
	r.totalW = 0
	for i, it := range cfg.Items {
		if i > 0 {
			if cfg.Separator != "" {
				sep := textObj(cfg.Separator, uikit.FS12, p.Text3, false)
				sw := measure(cfg.Separator, uikit.FS12, false).Width
				r.seps = append(r.seps, sep)
				r.sepW = append(r.sepW, sw)
				r.objects = append(r.objects, sep)
				r.totalW += sw
			} else {
				img := canvas.NewImageFromResource(IconResource(IconChevronRight, p.Text3))
				img.FillMode = canvas.ImageFillContain
				r.seps = append(r.seps, img)
				r.sepW = append(r.sepW, iconSepW)
				r.objects = append(r.objects, img)
				r.totalW += iconSepW
			}
		}
		last := i == len(cfg.Items)-1
		clickable := it.OnTapped != nil && !last
		col := p.Text
		if clickable {
			col = p.Text3
			if hover == i {
				col = p.Accent
			}
		}
		txt := textObj(it.Label, uikit.FS13, col, !clickable)
		w := measure(it.Label, uikit.FS13, !clickable).Width + 2
		r.items = append(r.items, txt)
		r.itemW = append(r.itemW, w)
		r.objects = append(r.objects, txt)
		r.totalW += w
	}
	r.itemRects = make([]rectBox, len(cfg.Items))
	if len(cfg.Items) == 0 {
		r.height = 0
	}
}

func (r *breadcrumbRenderer) Layout(size fyne.Size) {
	lineH := measure("路径", uikit.FS13, false).Height
	y := (size.Height - lineH) / 2
	var x float32
	for i, txt := range r.items {
		if i > 0 {
			sw := r.sepW[i-1]
			if sep, ok := r.seps[i-1].(*canvas.Text); ok {
				sh := measure(sep.Text, uikit.FS12, false).Height
				sep.Resize(fyne.NewSize(sw+2, sh))
				sep.Move(fyne.NewPos(x, (size.Height-sh)/2))
			} else {
				img := r.seps[i-1].(*canvas.Image)
				img.Resize(fyne.NewSize(12, 12))
				img.Move(fyne.NewPos(x+(sw-12)/2, (size.Height-12)/2))
			}
			x += sw
		}
		w := r.itemW[i]
		txt.Resize(fyne.NewSize(w, lineH))
		txt.Move(fyne.NewPos(x, y))
		r.itemRects[i] = rectBox{x: x, y: 0, w: w, h: size.Height}
		x += w
	}
}

func (r *breadcrumbRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.totalW, r.height)
}

func (r *breadcrumbRenderer) Refresh() {
	r.rebuild()
	r.Layout(r.owner.Size())
}

func (r *breadcrumbRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *breadcrumbRenderer) Destroy()                     {}
