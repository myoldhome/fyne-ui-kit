package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// ModalConfig 是对话框配置。
type ModalConfig struct {
	Title        string
	Description  string // 标题下方的说明文字（可选）
	Content      fyne.CanvasObject
	Width        float32 // 默认 440；480 为中等对话框
	OKText       string  // 默认「确定」
	CancelText   string  // 默认「取消」
	HideCancel   bool
	Danger       bool
	DisableClose bool        // 禁止点遮罩/X/取消关闭（如必须确认）
	DisableOK    bool        // 禁用确定按钮（如没有可清空的数据）
	Validate     func() bool // 返回 false 时保持对话框打开
	OnOK         func()
	OnCancel     func()
}

// ConfirmConfig 是确认框配置（Modal 的快捷形式）。
type ConfirmConfig struct {
	Title      string
	Message    string
	OKText     string
	CancelText string
	Danger     bool
	OnOK       func()
	OnCancel   func()
}

// Modal 是一次打开的对话框句柄。
type Modal struct {
	host  *OverlayHost
	layer *modalLayer
	cfg   ModalConfig
}

// Close 关闭对话框并触发 OnCancel（如果配置了且不是通过确定关闭）。
func (m *Modal) Close() {
	if m.layer == nil || m.host == nil {
		return
	}
	layer := m.layer
	m.layer = nil
	m.host.dismissModal(layer, true)
}

// ShowModal 打开对话框。
func (h *OverlayHost) ShowModal(cfg ModalConfig) *Modal {
	if cfg.Width <= 0 {
		cfg.Width = 440
	}
	if cfg.OKText == "" {
		cfg.OKText = LocaleText(LocaleKeyCommonOK)
	}
	if cfg.CancelText == "" {
		cfg.CancelText = LocaleText(LocaleKeyCommonCancel)
	}
	m := &Modal{host: h, cfg: cfg}
	m.layer = &modalLayer{host: h, modal: m}
	m.layer.ExtendBaseWidget(m.layer)
	h.stack.add(m.layer)
	return m
}

// Confirm 打开确认框。
func (h *OverlayHost) Confirm(cfg ConfirmConfig) *Modal {
	width := float32(420)
	body := newWrappedText(cfg.Message, uikit.FS13, width-uikit.Spacing5*2-8, TextDefault)
	return h.ShowModal(ModalConfig{
		Title:      cfg.Title,
		Content:    body,
		Width:      width,
		OKText:     cfg.OKText,
		CancelText: cfg.CancelText,
		Danger:     cfg.Danger,
		OnOK:       cfg.OnOK,
		OnCancel:   cfg.OnCancel,
	})
}

// modalLayer 是全屏遮罩 + 居中卡片的一层。
type modalLayer struct {
	widget.BaseWidget
	host  *OverlayHost
	modal *Modal
	scrim *canvas.Rectangle
	card  *modalCard
}

var _ fyne.Tappable = (*modalLayer)(nil)

func (l *modalLayer) CreateRenderer() fyne.WidgetRenderer {
	l.scrim = canvas.NewRectangle(color.Black)
	l.card = newModalCard(l.modal,
		func() { l.host.dismissModal(l, true) },
		func() { l.host.dismissModal(l, false) },
	)
	return &modalLayerRenderer{owner: l}
}

func (l *modalLayer) Tapped(*fyne.PointEvent) {
	if l.modal != nil && !l.modal.cfg.DisableClose {
		l.host.dismissModal(l, true)
	}
}

func (l *modalLayer) Refresh() {
	if l.scrim != nil {
		l.scrim.FillColor = paletteOfWidget(l).Scrim
		l.scrim.Refresh()
	}
	if l.card != nil {
		l.card.Refresh()
	}
}

func (h *OverlayHost) dismissModal(l *modalLayer, fireCancel bool) {
	if l == nil || l.modal == nil {
		return
	}
	cfg := l.modal.cfg
	l.modal = nil
	h.stack.remove(l)
	if fireCancel && !cfg.HideCancel && cfg.OnCancel != nil {
		cfg.OnCancel()
	}
}

type modalLayerRenderer struct {
	owner *modalLayer
}

func (r *modalLayerRenderer) Layout(size fyne.Size) {
	l := r.owner
	l.scrim.Resize(size)
	l.scrim.Move(fyne.NewPos(0, 0))
	cw := l.modal.cfg.Width
	if cw > size.Width-48 {
		cw = size.Width - 48
	}
	if cw < 280 {
		cw = 280
	}
	ms := l.card.MinSize()
	ch := ms.Height
	if ch > size.Height-48 {
		ch = size.Height - 48
	}
	l.card.Resize(fyne.NewSize(cw, ch))
	l.card.Move(fyne.NewPos((size.Width-cw)/2, (size.Height-ch)/2))
}

func (r *modalLayerRenderer) MinSize() fyne.Size { return fyne.Size{} }

func (r *modalLayerRenderer) Refresh() {
	r.owner.Refresh()
	r.Layout(r.owner.Size())
}

func (r *modalLayerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.scrim, r.owner.card}
}

func (r *modalLayerRenderer) Destroy() {}

// modalCard 是居中对话框本体，拦截遮罩点击。
type modalCard struct {
	widget.BaseWidget
	modal     *Modal
	onClose   func()
	bg        *canvas.Rectangle
	title     *canvas.Text
	desc      *canvas.Text
	close     *tapIcon
	headLine  *canvas.Rectangle
	footLine  *canvas.Rectangle
	content   fyne.CanvasObject
	btnOK     *Button
	btnCancel *Button
}

var _ fyne.Tappable = (*modalCard)(nil)

func newModalCard(m *Modal, onClose, onOK func()) *modalCard {
	c := &modalCard{modal: m, onClose: onClose, content: m.cfg.Content}
	if !m.cfg.DisableClose {
		c.close = newTapIconName(IconX, 14, onClose)
	}
	c.btnCancel = NewButton(ButtonConfig{Text: m.cfg.CancelText, Type: ButtonDefault, Size: SizeMiddle, OnTapped: onClose})
	c.btnCancel.Hide()
	c.btnOK = NewButton(ButtonConfig{Text: m.cfg.OKText, Type: ButtonPrimary, Size: SizeMiddle, Danger: m.cfg.Danger, Disabled: m.cfg.DisableOK, OnTapped: func() {
		if m.cfg.DisableOK {
			return
		}
		if m.cfg.Validate != nil && !m.cfg.Validate() {
			return
		}
		onOK()
		if m.cfg.OnOK != nil {
			m.cfg.OnOK()
		}
	}})
	c.ExtendBaseWidget(c)
	return c
}

func (c *modalCard) Tapped(*fyne.PointEvent) {}

func (c *modalCard) CreateRenderer() fyne.WidgetRenderer {
	c.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusXL)
	c.title = textObj(c.modal.cfg.Title, uikit.FS16, color.Black, true)
	c.desc = textObj(c.modal.cfg.Description, uikit.FS13, color.Black, false)
	if c.modal.cfg.Description == "" {
		c.desc.Hide()
	}
	c.headLine = canvas.NewRectangle(color.Transparent)
	c.footLine = canvas.NewRectangle(color.Transparent)
	if c.modal.cfg.Width < 460 {
		c.footLine.Hide()
	}
	if c.modal.cfg.Title == "" {
		c.headLine.Hide()
	}
	return &modalCardRenderer{owner: c}
}

func (c *modalCard) Refresh() {
	if c.bg == nil {
		return
	}
	p := paletteOfWidget(c)
	c.bg.FillColor = p.MenuBg
	c.bg.StrokeColor = p.Border
	c.bg.StrokeWidth = 1
	c.bg.CornerRadius = uikit.RadiusXL
	c.bg.Refresh()
	c.title.Color = p.Text
	c.title.Refresh()
	c.desc.Color = p.Text2
	c.desc.Refresh()
	c.headLine.FillColor = p.Border
	c.headLine.Refresh()
	c.footLine.FillColor = p.Border
	c.footLine.Refresh()
	c.btnOK.Refresh()
	c.btnCancel.Refresh()
	if c.close != nil {
		c.close.Refresh()
	}
	if c.content != nil {
		c.content.Refresh()
	}
}

type modalCardRenderer struct {
	owner *modalCard
}

const (
	modalPadX     float32 = 22
	modalHeadTop  float32 = 14
	modalHeadPadB float32 = 12
	modalBodyPadY float32 = 20
	modalFootPadT float32 = 12
	modalFootPadB float32 = 14
	modalFooterH  float32 = 32
	modalFootGap  float32 = 12
)

func (r *modalCardRenderer) titleH() float32 {
	return measure("中", uikit.FS16, true).Height
}

func (r *modalCardRenderer) descH() float32 {
	if r.owner.modal.cfg.Description == "" {
		return 0
	}
	return measure("中", uikit.FS13, false).Height
}

func (r *modalCardRenderer) headH() float32 {
	cfg := r.owner.modal.cfg
	if cfg.Title == "" && cfg.Description == "" {
		return modalHeadTop
	}
	h := modalHeadTop + r.titleH() + modalHeadPadB
	if cfg.Description != "" {
		h += 2 + r.descH()
	}
	return h
}

func (r *modalCardRenderer) contentTop() float32 {
	return r.headH() + modalBodyPadY
}

func (r *modalCardRenderer) footerTop(size fyne.Size) float32 {
	return size.Height - modalFootPadB - modalFooterH
}

func (r *modalCardRenderer) Layout(size fyne.Size) {
	c := r.owner
	c.bg.Resize(size)
	c.bg.Move(fyne.NewPos(0, 0))
	innerW := size.Width - modalPadX*2
	hh := r.headH()
	if c.modal.cfg.Title != "" {
		th := r.titleH()
		c.title.Resize(fyne.NewSize(innerW-28, th))
		c.title.Move(fyne.NewPos(modalPadX, modalHeadTop))
		if c.modal.cfg.Description != "" {
			c.desc.Resize(fyne.NewSize(innerW-28, r.descH()))
			c.desc.Move(fyne.NewPos(modalPadX, modalHeadTop+th+2))
		}
		if c.close != nil {
			box := c.close.MinSize()
			c.close.Resize(box)
			c.close.Move(fyne.NewPos(size.Width-modalPadX-box.Width+6, modalHeadTop-2))
		}
		if c.headLine.Visible() {
			c.headLine.Resize(fyne.NewSize(size.Width, 1))
			c.headLine.Move(fyne.NewPos(0, hh-1))
		}
	} else if c.close != nil {
		box := c.close.MinSize()
		c.close.Resize(box)
		c.close.Move(fyne.NewPos(size.Width-modalPadX-box.Width+6, modalHeadTop-4))
	}
	ft := r.footerTop(size)
	lineY := ft - modalFootPadT - 1
	if c.footLine.Visible() {
		c.footLine.Resize(fyne.NewSize(size.Width, 1))
		c.footLine.Move(fyne.NewPos(0, lineY))
	}
	ct := r.contentTop()
	if c.content != nil {
		var bottom float32
		if c.footLine.Visible() {
			// 内容与页脚分割线之间保留 12px 呼吸空间，避免底边贴线/被裁。
			bottom = lineY - modalFootGap
		} else {
			bottom = ft - modalFootGap
		}
		ch := bottom - ct
		if ch < 0 {
			ch = 0
		}
		c.content.Resize(fyne.NewSize(innerW, ch))
		c.content.Move(fyne.NewPos(modalPadX, ct))
	}
	okW := c.btnOK.MinSize().Width
	c.btnOK.Resize(fyne.NewSize(okW, modalFooterH))
	c.btnOK.Move(fyne.NewPos(size.Width-modalPadX-okW, ft))
	if !c.modal.cfg.HideCancel {
		cw := c.btnCancel.MinSize().Width
		c.btnCancel.Show()
		c.btnCancel.Resize(fyne.NewSize(cw, modalFooterH))
		c.btnCancel.Move(fyne.NewPos(size.Width-modalPadX-okW-uikit.Spacing2-cw, ft))
	}
}

func (r *modalCardRenderer) MinSize() fyne.Size {
	c := r.owner
	w := c.modal.cfg.Width
	if w <= 0 {
		w = 440
	}
	h := r.contentTop() + modalFootGap + modalFooterH + modalFootPadB
	if r.owner.footLine.Visible() {
		h += 1 + modalFootPadT
	}
	if c.content != nil {
		h += c.content.MinSize().Height
	}
	return fyne.NewSize(w, h)
}

func (r *modalCardRenderer) Refresh() {
	r.owner.Refresh()
	r.Layout(r.owner.Size())
}

func (r *modalCardRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.owner.bg, r.owner.headLine, r.owner.footLine, r.owner.title, r.owner.desc}
	if r.owner.close != nil {
		objs = append(objs, r.owner.close)
	}
	if r.owner.content != nil {
		objs = append(objs, r.owner.content)
	}
	objs = append(objs, r.owner.btnCancel, r.owner.btnOK)
	return objs
}

func (r *modalCardRenderer) Destroy() {}
