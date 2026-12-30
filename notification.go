package fyneui

import (
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// NotificationConfig 是通知提醒框配置（对应 Ant Design notification）。
type NotificationConfig struct {
	Title       string
	Description string
	Type        Status        // 默认 StatusInfo
	Duration    time.Duration // 0 表示默认 4.5s；负数表示不自动关闭
	ActionText  string
	OnAction    func()
}

// Notification 是一条通知的句柄。
type Notification struct {
	host *OverlayHost
	card *notificationCard
}

// Close 立即关闭这条通知。
func (n *Notification) Close() {
	if n == nil || n.card == nil {
		return
	}
	c := n.card
	n.card = nil
	if c.timer != nil {
		c.timer.Stop()
	}
	if n.host != nil {
		n.host.removeNotification(c)
	}
}

// Notification 在页面右上角弹出一条通知（标题 + 描述 + 可选操作）。
func (h *OverlayHost) Notification(cfg NotificationConfig) *Notification {
	if cfg.Duration == 0 {
		cfg.Duration = 4500 * time.Millisecond
	}
	if h.notes == nil {
		h.notes = &notificationLayer{}
		h.notes.ExtendBaseWidget(h.notes)
		h.stack.add(h.notes)
	}
	card := &notificationCard{cfg: cfg, layer: h.notes, host: h}
	card.ExtendBaseWidget(card)
	h.notes.cards = append(h.notes.cards, card)
	h.notes.Refresh()
	n := &Notification{host: h, card: card}
	if cfg.Duration > 0 {
		card.timer = time.AfterFunc(cfg.Duration, func() {
			fyne.Do(func() { n.Close() })
		})
	}
	return n
}

// NotificationCount 返回当前显示中的通知数量。
func (h *OverlayHost) NotificationCount() int {
	if h == nil || h.notes == nil {
		return 0
	}
	return len(h.notes.cards)
}

// CloseNotifications 关闭全部通知。
func (h *OverlayHost) CloseNotifications() {
	if h == nil || h.notes == nil {
		return
	}
	cards := append([]*notificationCard(nil), h.notes.cards...)
	for _, c := range cards {
		if c.timer != nil {
			c.timer.Stop()
		}
		h.removeNotification(c)
	}
}

func (h *OverlayHost) removeNotification(c *notificationCard) {
	if h.notes == nil {
		return
	}
	h.notes.remove(c)
	if len(h.notes.cards) == 0 {
		h.stack.remove(h.notes)
		h.notes = nil
	}
}

type notificationLayer struct {
	widget.BaseWidget
	cards []*notificationCard
}

func (l *notificationLayer) CreateRenderer() fyne.WidgetRenderer {
	return &notificationLayerRenderer{owner: l}
}

func (l *notificationLayer) remove(c *notificationCard) {
	for i, x := range l.cards {
		if x == c {
			l.cards = append(l.cards[:i], l.cards[i+1:]...)
			break
		}
	}
	l.Refresh()
}

type notificationLayerRenderer struct {
	owner *notificationLayer
}

func (r *notificationLayerRenderer) Layout(size fyne.Size) {
	y := uikit.TitlebarHeight + uikit.Spacing3
	for _, c := range r.owner.cards {
		ms := c.MinSize()
		c.Resize(ms)
		c.Move(fyne.NewPos(size.Width-ms.Width-uikit.Spacing4, y))
		y += ms.Height + uikit.Spacing2
	}
}

func (r *notificationLayerRenderer) MinSize() fyne.Size { return fyne.Size{} }

func (r *notificationLayerRenderer) Refresh() {
	r.Layout(r.owner.Size())
	for _, c := range r.owner.cards {
		c.Refresh()
	}
}

func (r *notificationLayerRenderer) Objects() []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, len(r.owner.cards))
	for i, c := range r.owner.cards {
		out[i] = c
	}
	return out
}

func (r *notificationLayerRenderer) Destroy() {}

const notificationWidth float32 = 340

type notificationCard struct {
	widget.BaseWidget
	mu         sync.RWMutex
	cfg        NotificationConfig
	layer      *notificationLayer
	host       *OverlayHost
	timer      *time.Timer
	hoverClose bool
	hoverAct   bool
	bg         *canvas.Rectangle
	icon       *canvas.Image
	closeImg   *canvas.Image
	title      *canvas.Text
	descLines  []*canvas.Text
	action     *canvas.Text
	closeRect  rectBox
	actionRect rectBox
	render     *notificationCardRenderer
}

var (
	_ fyne.Tappable      = (*notificationCard)(nil)
	_ desktop.Hoverable  = (*notificationCard)(nil)
	_ desktop.Cursorable = (*notificationCard)(nil)
)

type notificationCardRenderer struct {
	owner *notificationCard
}

func (c *notificationCard) CreateRenderer() fyne.WidgetRenderer {
	if c.render == nil {
		r := &notificationCardRenderer{owner: c}
		c.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
		c.icon = canvas.NewImageFromResource(nil)
		c.icon.FillMode = canvas.ImageFillContain
		c.closeImg = canvas.NewImageFromResource(nil)
		c.closeImg.FillMode = canvas.ImageFillContain
		c.title = textObj(c.cfg.Title, uikit.FS13, color.Black, true)
		for range c.descWrap() {
			c.descLines = append(c.descLines, textObj("", uikit.FS12, color.Black, false))
		}
		c.action = textObj(c.cfg.ActionText, uikit.FS12, color.Black, false)
		c.render = r
		r.sync()
	}
	return c.render
}

func (c *notificationCard) descWrap() []string {
	const padX float32 = 14
	const iconSize float32 = 16
	const iconGap float32 = 8
	descW := notificationWidth - padX*2 - iconSize - iconGap
	return wrapText(c.cfg.Description, uikit.FS12, false, descW)
}

func (c *notificationCard) actionH() float32 {
	if c.cfg.ActionText == "" {
		return 0
	}
	return measure(c.cfg.ActionText, uikit.FS12, false).Height
}

func (c *notificationCard) apply() {
	r := c.render
	if r == nil {
		return
	}
	p := paletteOfWidget(c)
	iconCol, iconName := p.Text2, IconInfo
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
	closeCol := p.Text3
	if c.hoverClose {
		closeCol = p.Text
	}
	c.closeImg.Resource = IconResource(IconX, closeCol)
	c.closeImg.Refresh()
	c.title.Text = c.cfg.Title
	c.title.Color = p.Text
	c.title.Refresh()
	lines := c.descWrap()
	for i, txt := range c.descLines {
		if i < len(lines) {
			txt.Text = lines[i]
			txt.Show()
		} else {
			txt.Hide()
		}
		txt.Color = p.Text2
		txt.Refresh()
	}
	if c.cfg.ActionText != "" {
		c.action.Show()
		c.action.Text = c.cfg.ActionText
		c.action.Color = p.Accent
		if c.hoverAct {
			c.action.Color = p.AccentHover
		}
		c.action.Refresh()
	} else {
		c.action.Hide()
	}
}

func (r *notificationCardRenderer) sync() { r.owner.apply() }

func (r *notificationCardRenderer) Layout(size fyne.Size) {
	c := r.owner
	c.bg.Resize(size)
	c.bg.Move(fyne.NewPos(0, 0))
	const padX float32 = 14
	const iconSize float32 = 16
	const iconGap float32 = 8
	titleH := measure(c.cfg.Title, uikit.FS13, true).Height
	descH := measure("通", uikit.FS12, false).Height
	y := float32(12)
	c.icon.Resize(fyne.NewSize(iconSize, iconSize))
	c.icon.Move(fyne.NewPos(padX, y+(titleH-iconSize)/2))
	tx := padX + iconSize + iconGap
	tw := measure(c.cfg.Title, uikit.FS13, true).Width + 2
	c.title.Resize(fyne.NewSize(tw, titleH))
	c.title.Move(fyne.NewPos(tx, y))
	const closeSz float32 = 12
	c.closeImg.Resize(fyne.NewSize(closeSz, closeSz))
	c.closeImg.Move(fyne.NewPos(size.Width-padX-closeSz, y+(titleH-closeSz)/2))
	c.closeRect = rectBox{x: size.Width - padX - 20, y: y - 6, w: 28, h: titleH + 12}
	y += titleH
	if len(c.descLines) > 0 {
		y += 6
		descW := size.Width - padX*2 - iconSize - iconGap
		for _, txt := range c.descLines {
			if !txt.Visible() {
				continue
			}
			txt.Resize(fyne.NewSize(descW, descH))
			txt.Move(fyne.NewPos(tx, y))
			y += descH
		}
	}
	if c.cfg.ActionText != "" {
		y += 8
		ah := c.actionH()
		aw := measure(c.cfg.ActionText, uikit.FS12, false).Width + 2
		c.action.Resize(fyne.NewSize(aw, ah))
		c.action.Move(fyne.NewPos(tx, y))
		c.actionRect = rectBox{x: tx, y: y - 4, w: aw, h: ah + 8}
	}
}

func (r *notificationCardRenderer) MinSize() fyne.Size {
	c := r.owner
	titleH := measure(c.cfg.Title, uikit.FS13, true).Height
	descH := measure("通", uikit.FS12, false).Height
	h := float32(12)*2 + titleH
	if lines := c.descWrap(); len(lines) > 0 {
		h += 6 + float32(len(lines))*descH
	}
	if c.cfg.ActionText != "" {
		h += 8 + c.actionH()
	}
	return fyne.NewSize(notificationWidth, h)
}

func (r *notificationCardRenderer) Refresh() {
	r.owner.apply()
	r.Layout(r.owner.Size())
}

func (r *notificationCardRenderer) Objects() []fyne.CanvasObject {
	c := r.owner
	out := []fyne.CanvasObject{c.bg, c.icon, c.closeImg, c.title}
	for _, t := range c.descLines {
		out = append(out, t)
	}
	out = append(out, c.action)
	return out
}

func (r *notificationCardRenderer) Destroy() {}

func (c *notificationCard) inRect(pos fyne.Position, r rectBox) bool {
	return pos.X >= r.x && pos.X <= r.x+r.w && pos.Y >= r.y && pos.Y <= r.y+r.h
}

func (c *notificationCard) Tapped(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	if c.inRect(ev.Position, c.closeRect) {
		if c.timer != nil {
			c.timer.Stop()
		}
		if c.host != nil {
			c.host.removeNotification(c)
		} else if c.layer != nil {
			c.layer.remove(c)
		}
		return
	}
	if c.cfg.ActionText != "" && c.inRect(ev.Position, c.actionRect) {
		if cb := c.cfg.OnAction; cb != nil {
			cb()
		}
	}
}

func (c *notificationCard) MouseIn(e *desktop.MouseEvent)    { c.updateHover(e) }
func (c *notificationCard) MouseMoved(e *desktop.MouseEvent) { c.updateHover(e) }

func (c *notificationCard) updateHover(e *desktop.MouseEvent) {
	if e == nil {
		return
	}
	hc := c.inRect(e.Position, c.closeRect)
	ha := c.cfg.ActionText != "" && c.inRect(e.Position, c.actionRect)
	c.mu.Lock()
	changed := hc != c.hoverClose || ha != c.hoverAct
	c.hoverClose, c.hoverAct = hc, ha
	c.mu.Unlock()
	if changed {
		c.Refresh()
	}
}

func (c *notificationCard) MouseOut() {
	c.mu.Lock()
	changed := c.hoverClose || c.hoverAct
	c.hoverClose, c.hoverAct = false, false
	c.mu.Unlock()
	if changed {
		c.Refresh()
	}
}

func (c *notificationCard) Cursor() desktop.Cursor {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.hoverClose || c.hoverAct {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}
