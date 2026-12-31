package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// TooltipConfig 是文字提示配置。
type TooltipConfig struct {
	Text      string
	Placement string // top（默认）/ bottom / left / right
}

// Tooltip 包裹任意触发元素，悬停时在其周围显示一条文字提示（对应 Ant Design Tooltip）。
// 适合包裹文字、徽标、图标等触发元素；交互控件建议把提示直接写在控件文案里或搭配 IconButton。
type Tooltip struct {
	widget.BaseWidget
	content fyne.CanvasObject
	cfg     TooltipConfig
	popup   *widget.PopUp
	render  *tooltipRenderer
}

var (
	_ desktop.Hoverable = (*Tooltip)(nil)
)

// NewTooltip 用触发元素与提示配置创建 Tooltip。
func NewTooltip(content fyne.CanvasObject, cfg TooltipConfig) *Tooltip {
	if cfg.Placement == "" {
		cfg.Placement = "top"
	}
	t := &Tooltip{content: content, cfg: cfg}
	t.ExtendBaseWidget(t)
	return t
}

func (t *Tooltip) CreateRenderer() fyne.WidgetRenderer {
	if t.render == nil {
		t.render = &tooltipRenderer{owner: t}
	}
	return t.render
}

// PopupOpen 返回提示气泡当前是否显示。
func (t *Tooltip) PopupOpen() bool { return t.popup != nil }

// Show 显示提示气泡（通常由悬停触发，也可程序调用）。
func (t *Tooltip) Show() {
	if t == nil || t.popup != nil || t.cfg.Text == "" {
		return
	}
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	c := app.Driver().CanvasForObject(t)
	if c == nil {
		return
	}
	bubble := newTooltipBubble(t.cfg.Text)
	pm := widget.NewPopUp(bubble, c)
	if pm == nil {
		return
	}
	pm.Resize(pm.MinSize())
	ms := pm.MinSize()
	ts := t.Size()
	var rel fyne.Position
	switch t.cfg.Placement {
	case "bottom":
		rel = fyne.NewPos(ts.Width/2-ms.Width/2, ts.Height+6)
	case "left":
		rel = fyne.NewPos(-ms.Width-6, ts.Height/2-ms.Height/2)
	case "right":
		rel = fyne.NewPos(ts.Width+6, ts.Height/2-ms.Height/2)
	default:
		rel = fyne.NewPos(ts.Width/2-ms.Width/2, -ms.Height-6)
	}
	t.popup = pm
	pm.ShowAtRelativePosition(rel, t)
}

// Hide 隐藏提示气泡。
func (t *Tooltip) Hide() {
	if t == nil || t.popup == nil {
		return
	}
	t.popup.Hide()
	t.popup = nil
}

func (t *Tooltip) MouseIn(*desktop.MouseEvent)    { t.Show() }
func (t *Tooltip) MouseMoved(*desktop.MouseEvent) {}
func (t *Tooltip) MouseOut()                      { t.Hide() }

type tooltipRenderer struct {
	owner *Tooltip
}

func (r *tooltipRenderer) Layout(size fyne.Size) {
	if r.owner.content != nil {
		r.owner.content.Resize(size)
		r.owner.content.Move(fyne.NewPos(0, 0))
	}
}

func (r *tooltipRenderer) MinSize() fyne.Size {
	if r.owner.content == nil {
		return fyne.Size{}
	}
	return r.owner.content.MinSize()
}

func (r *tooltipRenderer) Refresh() {
	if r.owner.content != nil {
		r.owner.content.Refresh()
	}
}

func (r *tooltipRenderer) Objects() []fyne.CanvasObject {
	if r.owner.content == nil {
		return nil
	}
	return []fyne.CanvasObject{r.owner.content}
}

func (r *tooltipRenderer) Destroy() {}

// tooltipBubble 是提示气泡本体（随 PopUp 显示）。
type tooltipBubble struct {
	widget.BaseWidget
	text   string
	render *tooltipBubbleRenderer
}

func newTooltipBubble(text string) *tooltipBubble {
	b := &tooltipBubble{text: text}
	b.ExtendBaseWidget(b)
	return b
}

func (b *tooltipBubble) CreateRenderer() fyne.WidgetRenderer {
	if b.render == nil {
		r := &tooltipBubbleRenderer{owner: b}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
		r.txt = textObj("", uikit.FS12, color.Black, false)
		b.render = r
		r.sync()
	}
	return b.render
}

type tooltipBubbleRenderer struct {
	owner *tooltipBubble
	bg    *canvas.Rectangle
	txt   *canvas.Text
}

func (r *tooltipBubbleRenderer) sync() {
	p := paletteOfWidget(r.owner)
	r.bg.FillColor = p.MenuBg
	r.bg.StrokeColor = p.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusMD
	r.bg.Refresh()
	r.txt.Text = r.owner.text
	r.txt.Color = p.Text
	r.txt.Refresh()
}

func (r *tooltipBubbleRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	th := measure(r.owner.text, uikit.FS12, false).Height
	tw := measure(r.owner.text, uikit.FS12, false).Width + 2
	r.txt.Resize(fyne.NewSize(tw, th))
	r.txt.Move(fyne.NewPos((size.Width-tw)/2, (size.Height-th)/2))
}

func (r *tooltipBubbleRenderer) MinSize() fyne.Size {
	m := measure(r.owner.text, uikit.FS12, false)
	return fyne.NewSize(m.Width+uikit.Spacing4, m.Height+uikit.Spacing2+4)
}

func (r *tooltipBubbleRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
}

func (r *tooltipBubbleRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.txt}
}

func (r *tooltipBubbleRenderer) Destroy() {}
