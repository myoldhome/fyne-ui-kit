package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// PopoverConfig 是气泡卡片配置（对应 Ant Design Popover）。
type PopoverConfig struct {
	Anchor    fyne.CanvasObject // 锚点控件（必填），气泡相对它定位
	Content   fyne.CanvasObject
	Placement string  // bottom（默认）/ top / left / right
	Width     float32 // 可选最小宽度
	OnClose   func()
}

// Popover 是一次打开的气泡卡片句柄。
type Popover struct {
	host    *OverlayHost
	layer   *popoverLayer
	onClose func()
	closed  bool
}

// Close 关闭气泡并触发 OnClose。
func (p *Popover) Close() {
	if p == nil || p.closed || p.host == nil {
		return
	}
	p.host.removePopover(p, true)
}

// PopupOpen 返回气泡是否仍显示。
func (p *Popover) PopupOpen() bool { return p != nil && !p.closed }

// ShowPopover 在锚点旁打开气泡卡片（点击外部关闭）。
func (h *OverlayHost) ShowPopover(cfg PopoverConfig) *Popover {
	if cfg.Content == nil {
		cfg.Content = widget.NewLabel("")
	}
	if cfg.Placement == "" {
		cfg.Placement = "bottom"
	}
	p := &Popover{host: h, onClose: cfg.OnClose}
	l := &popoverLayer{host: h, handle: p, cfg: cfg}
	l.ExtendBaseWidget(l)
	p.layer = l
	h.stack.add(l)
	return p
}

func (h *OverlayHost) removePopover(p *Popover, fireClose bool) {
	if p == nil || p.closed {
		return
	}
	p.closed = true
	if p.layer != nil {
		h.stack.remove(p.layer)
		p.layer = nil
	}
	if fireClose && p.onClose != nil {
		p.onClose()
	}
}

// PopoverCount 返回当前打开的气泡数量。
func (h *OverlayHost) PopoverCount() int {
	if h == nil || h.stack == nil {
		return 0
	}
	n := 0
	for _, l := range h.stack.layers {
		if _, ok := l.(*popoverLayer); ok {
			n++
		}
	}
	return n
}

// ClosePopovers 关闭全部气泡并触发各自 OnClose。
func (h *OverlayHost) ClosePopovers() {
	if h == nil || h.stack == nil {
		return
	}
	layers := append([]fyne.CanvasObject(nil), h.stack.layers...)
	for _, l := range layers {
		if pl, ok := l.(*popoverLayer); ok && pl.handle != nil {
			h.removePopover(pl.handle, true)
		}
	}
}

type popoverLayer struct {
	widget.BaseWidget
	host   *OverlayHost
	handle *Popover
	cfg    PopoverConfig
	hit    *canvas.Rectangle
	card   *popoverCard
}

var _ fyne.Tappable = (*popoverLayer)(nil)

func (l *popoverLayer) CreateRenderer() fyne.WidgetRenderer {
	l.hit = canvas.NewRectangle(color.Transparent)
	l.card = newPopoverCard(l.cfg.Content, l.cfg.Width)
	return &popoverLayerRenderer{owner: l}
}

func (l *popoverLayer) Tapped(*fyne.PointEvent) {
	if l.host != nil && l.handle != nil {
		l.host.removePopover(l.handle, true)
	}
}

func (l *popoverLayer) Refresh() {
	if l.card != nil {
		l.card.Refresh()
	}
}

type popoverLayerRenderer struct{ owner *popoverLayer }

func (r *popoverLayerRenderer) Layout(size fyne.Size) {
	l := r.owner
	l.hit.Resize(size)
	l.hit.Move(fyne.NewPos(0, 0))
	ms := l.card.MinSize()
	if l.cfg.Width > ms.Width {
		ms.Width = l.cfg.Width
	}
	l.card.Resize(ms)
	ax, ay := float32(24), float32(24)
	aw, ah := float32(0), float32(0)
	if l.cfg.Anchor != nil {
		app := fyne.CurrentApp()
		if app != nil && app.Driver() != nil {
			ap := app.Driver().AbsolutePositionForObject(l.cfg.Anchor)
			lp := app.Driver().AbsolutePositionForObject(l)
			ax = ap.X - lp.X
			ay = ap.Y - lp.Y
			asz := l.cfg.Anchor.Size()
			aw, ah = asz.Width, asz.Height
		}
	}
	var x, y float32
	const gap float32 = 6
	switch l.cfg.Placement {
	case "top":
		x = ax + aw/2 - ms.Width/2
		y = ay - ms.Height - gap
	case "left":
		x = ax - ms.Width - gap
		y = ay + ah/2 - ms.Height/2
	case "right":
		x = ax + aw + gap
		y = ay + ah/2 - ms.Height/2
	default:
		x = ax + aw/2 - ms.Width/2
		y = ay + ah + gap
	}
	if x < 8 {
		x = 8
	}
	if x+ms.Width > size.Width-8 {
		x = size.Width - ms.Width - 8
	}
	if y < 8 {
		y = 8
	}
	if y+ms.Height > size.Height-8 {
		y = size.Height - ms.Height - 8
	}
	l.card.Move(fyne.NewPos(x, y))
}

func (r *popoverLayerRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *popoverLayerRenderer) Refresh() {
	r.Layout(r.owner.Size())
	r.owner.card.Refresh()
}
func (r *popoverLayerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.hit, r.owner.card}
}
func (r *popoverLayerRenderer) Destroy() {}

type popoverCard struct {
	widget.BaseWidget
	content fyne.CanvasObject
	minW    float32
	bg      *canvas.Rectangle
}

var _ fyne.Tappable = (*popoverCard)(nil)

func newPopoverCard(content fyne.CanvasObject, minW float32) *popoverCard {
	c := &popoverCard{content: content, minW: minW}
	c.ExtendBaseWidget(c)
	return c
}

func (c *popoverCard) Tapped(*fyne.PointEvent) {}

const popoverPad float32 = 12

func (c *popoverCard) CreateRenderer() fyne.WidgetRenderer {
	c.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
	return &popoverCardRenderer{owner: c}
}

func (c *popoverCard) Refresh() {
	if c.bg == nil {
		return
	}
	tok := paletteOfWidget(c)
	c.bg.FillColor = tok.MenuBg
	c.bg.StrokeColor = tok.Border
	c.bg.StrokeWidth = 1
	c.bg.CornerRadius = uikit.RadiusLG
	c.bg.Refresh()
	if c.content != nil {
		c.content.Refresh()
	}
}

type popoverCardRenderer struct{ owner *popoverCard }

func (r *popoverCardRenderer) Layout(size fyne.Size) {
	c := r.owner
	c.bg.Resize(size)
	c.bg.Move(fyne.NewPos(0, 0))
	if c.content != nil {
		c.content.Resize(fyne.NewSize(size.Width-popoverPad*2, size.Height-popoverPad*2))
		c.content.Move(fyne.NewPos(popoverPad, popoverPad))
	}
}

func (r *popoverCardRenderer) MinSize() fyne.Size {
	c := r.owner
	w := c.minW
	if c.content != nil {
		ms := c.content.MinSize()
		if ms.Width > w {
			w = ms.Width
		}
		return fyne.NewSize(w+popoverPad*2, ms.Height+popoverPad*2)
	}
	return fyne.NewSize(w+popoverPad*2, popoverPad*2)
}

func (r *popoverCardRenderer) Refresh() {
	r.owner.Refresh()
	r.Layout(r.owner.Size())
}

func (r *popoverCardRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.content}
}
func (r *popoverCardRenderer) Destroy() {}

// PopconfirmConfig 是气泡确认框配置（对应 Ant Design Popconfirm）。
type PopconfirmConfig struct {
	Title       string
	Description string
	OKText      string
	CancelText  string
	Danger      bool
	Placement   string
	OnConfirm   func()
	OnCancel    func()
}

const popconfirmW float32 = 260

// ShowPopconfirm 在锚点旁打开气泡确认框。
func (h *OverlayHost) ShowPopconfirm(anchor fyne.CanvasObject, cfg PopconfirmConfig) *Popover {
	if cfg.OKText == "" {
		cfg.OKText = LocaleText(LocaleKeyCommonOK)
	}
	if cfg.CancelText == "" {
		cfg.CancelText = LocaleText(LocaleKeyCommonCancel)
	}
	if cfg.Title == "" {
		cfg.Title = "确认操作？"
	}
	const innerW = popconfirmW - popoverPad*2
	title := textObj(cfg.Title, uikit.FS13, color.Black, true)
	titleW := measure(cfg.Title, uikit.FS13, true).Width + 2
	titleBox := newStaticTextWidget(title, titleW)
	var desc fyne.CanvasObject
	if cfg.Description != "" {
		desc = newWrappedText(cfg.Description, uikit.FS12, innerW, TextSecondary)
	}

	var pop *Popover
	btnCancel := NewButton(ButtonConfig{
		Text: cfg.CancelText, Type: ButtonDefault, Size: SizeSmall, OnTapped: func() {
			if pop != nil {
				pop.Close()
			}
		},
	})
	btnOK := NewButton(ButtonConfig{
		Text: cfg.OKText, Type: ButtonPrimary, Size: SizeSmall, Danger: cfg.Danger, OnTapped: func() {
			if pop != nil {
				pop.host.removePopover(pop, false)
			}
			if cfg.OnConfirm != nil {
				cfg.OnConfirm()
			}
		},
	})
	rowW := btnCancel.MinSize().Width + 8 + btnOK.MinSize().Width
	spacerW := innerW - rowW
	if spacerW < 0 {
		spacerW = 0
	}
	buttons := Row(8, HSpace(spacerW), btnCancel, btnOK)
	items := []fyne.CanvasObject{titleBox}
	if desc != nil {
		items = append(items, desc)
	}
	items = append(items, buttons)
	body := Col(8, items...)
	pop = h.ShowPopover(PopoverConfig{
		Anchor:    anchor,
		Content:   body,
		Placement: cfg.Placement,
		OnClose:   cfg.OnCancel,
	})
	return pop
}

// staticTextWidget 把 canvas.Text 包装成带固定最小尺寸的控件，供布局容器使用。
type staticTextWidget struct {
	widget.BaseWidget
	txt *canvas.Text
	w   float32
}

func newStaticTextWidget(txt *canvas.Text, w float32) *staticTextWidget {
	s := &staticTextWidget{txt: txt, w: w}
	s.ExtendBaseWidget(s)
	return s
}

func (s *staticTextWidget) CreateRenderer() fyne.WidgetRenderer {
	return &staticTextRenderer{owner: s}
}

type staticTextRenderer struct{ owner *staticTextWidget }

func (r *staticTextRenderer) Layout(size fyne.Size) {
	th := measure(r.owner.txt.Text, r.owner.txt.TextSize, r.owner.txt.TextStyle.Bold).Height
	r.owner.txt.Resize(fyne.NewSize(size.Width, th))
	r.owner.txt.Move(fyne.NewPos(0, (size.Height-th)/2))
}
func (r *staticTextRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.owner.w, measure(r.owner.txt.Text, r.owner.txt.TextSize, r.owner.txt.TextStyle.Bold).Height)
}
func (r *staticTextRenderer) Refresh() {
	p := paletteOfWidget(r.owner)
	r.owner.txt.Color = p.Text
	r.owner.txt.Refresh()
}
func (r *staticTextRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.txt}
}
func (r *staticTextRenderer) Destroy() {}
