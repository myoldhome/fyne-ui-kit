package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// DrawerConfig 是抽屉配置（对应 Ant Design Drawer）。
type DrawerConfig struct {
	Title     string
	Content   fyne.CanvasObject
	Footer    fyne.CanvasObject // 可选底部操作区
	Width     float32           // 默认 420
	Placement string            // right（默认）/ left
	HideClose bool
	OnClose   func()
}

// Drawer 是一次打开的抽屉句柄。
type Drawer struct {
	host  *OverlayHost
	layer *drawerLayer
}

// Close 关闭抽屉并触发 OnClose。
func (d *Drawer) Close() {
	if d == nil || d.layer == nil || d.host == nil {
		return
	}
	l := d.layer
	d.layer = nil
	d.host.dismissDrawer(l, true)
}

// ShowDrawer 打开抽屉。
func (h *OverlayHost) ShowDrawer(cfg DrawerConfig) *Drawer {
	if cfg.Width <= 0 {
		cfg.Width = 420
	}
	if cfg.Placement == "" {
		cfg.Placement = "right"
	}
	d := &Drawer{host: h}
	d.layer = &drawerLayer{host: h, drawer: d, cfg: cfg}
	d.layer.ExtendBaseWidget(d.layer)
	h.stack.add(d.layer)
	return d
}

// DrawerCount 返回当前打开的抽屉数量。
func (h *OverlayHost) DrawerCount() int {
	if h == nil || h.stack == nil {
		return 0
	}
	n := 0
	for _, l := range h.stack.layers {
		if _, ok := l.(*drawerLayer); ok {
			n++
		}
	}
	return n
}

// CloseDrawers 关闭全部抽屉并触发各自的 OnClose。
func (h *OverlayHost) CloseDrawers() {
	if h == nil || h.stack == nil {
		return
	}
	layers := append([]fyne.CanvasObject(nil), h.stack.layers...)
	for _, l := range layers {
		if dl, ok := l.(*drawerLayer); ok {
			h.dismissDrawer(dl, true)
		}
	}
}

func (h *OverlayHost) dismissDrawer(l *drawerLayer, fireClose bool) {
	if l == nil || l.drawer == nil {
		return
	}
	cfg := l.cfg
	l.drawer = nil
	h.stack.remove(l)
	if fireClose && cfg.OnClose != nil {
		cfg.OnClose()
	}
}

type drawerLayer struct {
	widget.BaseWidget
	host   *OverlayHost
	drawer *Drawer
	cfg    DrawerConfig
	scrim  *canvas.Rectangle
	panel  *drawerPanel
}

var _ fyne.Tappable = (*drawerLayer)(nil)

func (l *drawerLayer) CreateRenderer() fyne.WidgetRenderer {
	l.scrim = canvas.NewRectangle(color.Black)
	l.panel = newDrawerPanel(l.cfg, func() { l.host.dismissDrawer(l, true) })
	return &drawerLayerRenderer{owner: l}
}

func (l *drawerLayer) Tapped(*fyne.PointEvent) {
	if l.drawer != nil {
		l.host.dismissDrawer(l, true)
	}
}

func (l *drawerLayer) Refresh() {
	if l.scrim != nil {
		l.scrim.FillColor = paletteOfWidget(l).Scrim
		l.scrim.Refresh()
	}
	if l.panel != nil {
		l.panel.Refresh()
	}
}

type drawerLayerRenderer struct{ owner *drawerLayer }

func (r *drawerLayerRenderer) Layout(size fyne.Size) {
	l := r.owner
	l.scrim.Resize(size)
	l.scrim.Move(fyne.NewPos(0, 0))
	w := l.cfg.Width
	if w > size.Width-64 {
		w = size.Width - 64
	}
	if w < 280 {
		w = 280
	}
	l.panel.Resize(fyne.NewSize(w, size.Height))
	if l.cfg.Placement == "left" {
		l.panel.Move(fyne.NewPos(0, 0))
	} else {
		l.panel.Move(fyne.NewPos(size.Width-w, 0))
	}
}

func (r *drawerLayerRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *drawerLayerRenderer) Refresh() {
	r.owner.Refresh()
	r.Layout(r.owner.Size())
}
func (r *drawerLayerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.scrim, r.owner.panel}
}
func (r *drawerLayerRenderer) Destroy() {}

const (
	drawerHeadH float32 = 56
	drawerPadX  float32 = 20
)

type drawerPanel struct {
	widget.BaseWidget
	cfg     DrawerConfig
	onClose func()
	bg      *canvas.Rectangle
	title   *canvas.Text
	close   *tapIcon
	headLn  *canvas.Rectangle
	footLn  *canvas.Rectangle
	scroll  *container.Scroll
	body    fyne.CanvasObject
	footer  fyne.CanvasObject
}

var _ fyne.Tappable = (*drawerPanel)(nil)

func newDrawerPanel(cfg DrawerConfig, onClose func()) *drawerPanel {
	p := &drawerPanel{cfg: cfg, onClose: onClose}
	if !cfg.HideClose {
		p.close = newTapIconName(IconX, 14, onClose)
	}
	if cfg.Content != nil {
		p.scroll = container.NewVScroll(cfg.Content)
	} else {
		p.scroll = container.NewVScroll(container.NewWithoutLayout())
	}
	p.footer = cfg.Footer
	p.ExtendBaseWidget(p)
	return p
}

func (p *drawerPanel) Tapped(*fyne.PointEvent) {}

func (p *drawerPanel) CreateRenderer() fyne.WidgetRenderer {
	p.bg = newRoundRect(color.Transparent, color.Transparent, 1, 0)
	p.title = textObj(p.cfg.Title, uikit.FS16, color.Black, true)
	p.headLn = canvas.NewRectangle(color.Transparent)
	p.footLn = canvas.NewRectangle(color.Transparent)
	if p.cfg.Title == "" {
		p.headLn.Hide()
	}
	if p.footer == nil {
		p.footLn.Hide()
	}
	return &drawerPanelRenderer{owner: p}
}

func (p *drawerPanel) Refresh() {
	if p.bg == nil {
		return
	}
	tok := paletteOfWidget(p)
	p.bg.FillColor = tok.MenuBg
	p.bg.StrokeColor = tok.Border
	p.bg.StrokeWidth = 1
	p.bg.Refresh()
	p.title.Color = tok.Text
	p.title.Refresh()
	p.headLn.FillColor = tok.Border
	p.headLn.Refresh()
	p.footLn.FillColor = tok.Border
	p.footLn.Refresh()
	if p.close != nil {
		p.close.Refresh()
	}
	if p.footer != nil {
		p.footer.Refresh()
	}
	if p.cfg.Content != nil {
		p.cfg.Content.Refresh()
	}
}

type drawerPanelRenderer struct{ owner *drawerPanel }

func (r *drawerPanelRenderer) Layout(size fyne.Size) {
	p := r.owner
	p.bg.Resize(size)
	p.bg.Move(fyne.NewPos(0, 0))
	th := measure("中", uikit.FS16, true).Height
	p.title.Resize(fyne.NewSize(size.Width-drawerPadX*2-28, th))
	p.title.Move(fyne.NewPos(drawerPadX, (drawerHeadH-th)/2))
	if p.close != nil {
		box := p.close.MinSize()
		p.close.Resize(box)
		p.close.Move(fyne.NewPos(size.Width-drawerPadX-box.Width+4, (drawerHeadH-box.Height)/2))
	}
	if p.headLn.Visible() {
		p.headLn.Resize(fyne.NewSize(size.Width, 1))
		p.headLn.Move(fyne.NewPos(0, drawerHeadH-1))
	}
	footH := float32(0)
	if p.footer != nil {
		fh := p.footer.MinSize().Height
		footH = fh + 16 + 16
		p.footLn.Resize(fyne.NewSize(size.Width, 1))
		p.footLn.Move(fyne.NewPos(0, size.Height-footH))
		fw := p.footer.MinSize().Width
		p.footer.Resize(fyne.NewSize(fw, fh))
		p.footer.Move(fyne.NewPos(size.Width-drawerPadX-fw, size.Height-16-fh))
	}
	bodyTop := drawerHeadH + 14
	bodyH := size.Height - bodyTop - footH - 12
	if bodyH < 0 {
		bodyH = 0
	}
	bodyW := size.Width - drawerPadX*2
	if bodyW < 0 {
		bodyW = 0
	}
	p.scroll.Resize(fyne.NewSize(bodyW, bodyH))
	p.scroll.Move(fyne.NewPos(drawerPadX, bodyTop))
}

func (r *drawerPanelRenderer) MinSize() fyne.Size {
	return fyne.NewSize(420, 480)
}

func (r *drawerPanelRenderer) Refresh() {
	r.owner.Refresh()
	r.Layout(r.owner.Size())
}

func (r *drawerPanelRenderer) Objects() []fyne.CanvasObject {
	p := r.owner
	objs := []fyne.CanvasObject{p.bg, p.headLn, p.footLn, p.title, p.scroll}
	if p.close != nil {
		objs = append(objs, p.close)
	}
	if p.footer != nil {
		objs = append(objs, p.footer)
	}
	return objs
}

func (r *drawerPanelRenderer) Destroy() {}
