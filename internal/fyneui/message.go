package fyneui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// MessageConfig 是全局轻提示配置（Ant Design message）。
type MessageConfig struct {
	Text     string
	Type     Status        // 默认 StatusInfo；也可用 StatusSuccess / Warning / Error
	Duration time.Duration // 0 表示默认 3s；负数表示不自动消失
}

// Message 是一条轻提示的句柄。
type Message struct {
	host *OverlayHost
	card *toastCard
}

// Close 立即移除这条提示。
func (m *Message) Close() {
	if m == nil || m.card == nil {
		return
	}
	c := m.card
	m.card = nil
	if c.timer != nil {
		c.timer.Stop()
	}
	if m.host != nil && c.layer != nil {
		m.host.removeToast(c)
	}
}

// Message 在页面右下角弹出一条轻提示（Reims 的 toast 位置）。
func (h *OverlayHost) Message(cfg MessageConfig) *Message {
	if cfg.Duration == 0 {
		cfg.Duration = 3 * time.Second
	}
	if h.toasts == nil {
		h.toasts = &toastLayer{}
		h.toasts.ExtendBaseWidget(h.toasts)
		h.stack.add(h.toasts)
	}
	card := &toastCard{cfg: cfg, layer: h.toasts}
	card.ExtendBaseWidget(card)
	h.toasts.cards = append(h.toasts.cards, card)
	h.toasts.Refresh()
	m := &Message{host: h, card: card}
	if cfg.Duration > 0 {
		card.timer = time.AfterFunc(cfg.Duration, func() {
			fyne.Do(func() { m.Close() })
		})
	}
	return m
}

func (h *OverlayHost) removeToast(c *toastCard) {
	if h.toasts == nil {
		return
	}
	h.toasts.remove(c)
	if len(h.toasts.cards) == 0 {
		h.stack.remove(h.toasts)
		h.toasts = nil
	}
}

// toastLayer 是位于页面最上层的轻提示容器（不拦截点击）。
type toastLayer struct {
	widget.BaseWidget
	cards []*toastCard
}

func (l *toastLayer) CreateRenderer() fyne.WidgetRenderer {
	return &toastLayerRenderer{owner: l}
}

func (l *toastLayer) remove(c *toastCard) {
	for i, x := range l.cards {
		if x == c {
			l.cards = append(l.cards[:i], l.cards[i+1:]...)
			break
		}
	}
	l.Refresh()
}

type toastLayerRenderer struct {
	owner *toastLayer
}

func (r *toastLayerRenderer) Layout(size fyne.Size) {
	cards := r.owner.cards
	total := float32(0)
	for _, c := range cards {
		total += c.MinSize().Height
	}
	if len(cards) > 1 {
		total += uikit.Spacing2 * float32(len(cards)-1)
	}
	y := size.Height - uikit.StatusbarHeight - uikit.Spacing4 - total
	if y < uikit.TitlebarHeight+uikit.Spacing2 {
		y = uikit.TitlebarHeight + uikit.Spacing2
	}
	for _, c := range cards {
		ms := c.MinSize()
		if ms.Width > 380 {
			ms.Width = 380
		}
		c.Resize(ms)
		c.Move(fyne.NewPos(size.Width-ms.Width-uikit.Spacing4, y))
		y += ms.Height + uikit.Spacing2
	}
}

func (r *toastLayerRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *toastLayerRenderer) Refresh() {
	r.Layout(r.owner.Size())
	for _, c := range r.owner.cards {
		c.Refresh()
	}
}

func (r *toastLayerRenderer) Objects() []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, len(r.owner.cards))
	for i, c := range r.owner.cards {
		out[i] = c
	}
	return out
}

func (r *toastLayerRenderer) Destroy() {}

type toastCard struct {
	widget.BaseWidget
	cfg    MessageConfig
	layer  *toastLayer
	timer  *time.Timer
	bg     *canvas.Rectangle
	icon   *canvas.Image
	text   *canvas.Text
	render *toastCardRenderer
}

func (c *toastCard) CreateRenderer() fyne.WidgetRenderer {
	if c.render == nil {
		r := &toastCardRenderer{owner: c}
		c.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
		c.icon = canvas.NewImageFromResource(nil)
		c.icon.FillMode = canvas.ImageFillContain
		c.text = textObj(c.cfg.Text, uikit.FS13, color.Black, true)
		c.render = r
		c.apply()
	}
	return c.render
}

func (c *toastCard) apply() {
	r := c.render
	if r == nil {
		return
	}
	p := paletteOfWidget(c)
	iconCol := p.Text2
	iconName := IconInfo
	switch c.cfg.Type {
	case StatusSuccess:
		iconCol, iconName = p.Success, IconCheckCircle
	case StatusWarning:
		iconCol, iconName = p.Warning, IconAlert
	case StatusError:
		iconCol, iconName = p.Error, IconAlert
	}
	c.bg.FillColor = p.MenuBg
	c.bg.StrokeColor = p.Border
	c.bg.StrokeWidth = 1
	c.bg.CornerRadius = uikit.RadiusLG
	c.bg.Refresh()
	c.icon.Resource = IconResource(iconName, iconCol)
	c.icon.Refresh()
	c.text.Color = p.Text
	c.text.Text = c.cfg.Text
	c.text.Refresh()
}

type toastCardRenderer struct {
	owner *toastCard
}

func (r *toastCardRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.bg.Resize(size)
	o.bg.Move(fyne.NewPos(0, 0))
	const iconSize float32 = 16
	o.icon.Resize(fyne.NewSize(iconSize, iconSize))
	o.icon.Move(fyne.NewPos(uikit.Spacing3, (size.Height-iconSize)/2))
	tx := uikit.Spacing3 + iconSize + uikit.Spacing3
	tw := size.Width - tx - uikit.Spacing3
	lineH := measure(o.cfg.Text, uikit.FS13, true).Height
	o.text.Resize(fyne.NewSize(tw, lineH))
	o.text.Move(fyne.NewPos(tx, (size.Height-lineH)/2))
}

func (r *toastCardRenderer) MinSize() fyne.Size {
	tw := measure(r.owner.cfg.Text, uikit.FS13, true).Width
	w := tw + uikit.Spacing3*3 + 16
	if w > 380 {
		w = 380
	}
	return fyne.NewSize(w, 44)
}

func (r *toastCardRenderer) Refresh() {
	r.owner.apply()
	r.Layout(r.owner.Size())
}

func (r *toastCardRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.icon, r.owner.text}
}

func (r *toastCardRenderer) Destroy() {}
