package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// CardConfig 是卡片配置：标题、右上角辅助文字、主体内容。
type CardConfig struct {
	Title   string
	Extra   string
	Content fyne.CanvasObject
	Padding float32
}

// Card 是带圆角描边的容器卡片（对应 Ant Design Card）。
type Card struct {
	widget.BaseWidget
	cfg    CardConfig
	render *cardRenderer
}

// NewCard 创建卡片。
func NewCard(cfg CardConfig) *Card {
	if cfg.Padding <= 0 {
		cfg.Padding = uikit.Spacing4
	}
	c := &Card{cfg: cfg}
	c.ExtendBaseWidget(c)
	return c
}

// SetContent 替换卡片主体内容。
func (c *Card) SetContent(obj fyne.CanvasObject) {
	c.cfg.Content = obj
	if c.render != nil {
		c.render.rebuild()
	}
	c.Refresh()
}

func (c *Card) CreateRenderer() fyne.WidgetRenderer {
	if c.render == nil {
		r := &cardRenderer{owner: c}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
		r.title = textObj(c.cfg.Title, uikit.FS14, color.Black, true)
		r.extra = textObj(c.cfg.Extra, uikit.FS12, color.Black, false)
		r.headLine = canvas.NewRectangle(color.Transparent)
		r.rebuild()
		c.render = r
		c.apply()
	}
	return c.render
}

func (c *Card) apply() {
	r := c.render
	if r == nil {
		return
	}
	p := paletteOfWidget(c)
	r.bg.FillColor = p.Card
	r.bg.StrokeColor = p.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusLG
	r.title.Text = c.cfg.Title
	r.title.Color = p.Text
	r.title.TextSize = uikit.FS14
	r.extra.Text = c.cfg.Extra
	r.extra.Color = p.Text3
	r.extra.TextSize = uikit.FS12
	r.headLine.FillColor = p.Border
	r.bg.Refresh()
	r.title.Refresh()
	r.extra.Refresh()
	r.headLine.Refresh()
}

type cardRenderer struct {
	owner    *Card
	bg       *canvas.Rectangle
	title    *canvas.Text
	extra    *canvas.Text
	headLine *canvas.Rectangle
	content  fyne.CanvasObject
}

func (r *cardRenderer) rebuild() {
	r.content = r.owner.cfg.Content
	// 内容对象的显隐由布局控制
	if r.content != nil {
		r.content.Show()
	}
}

func (r *cardRenderer) headerHeight() float32 {
	if r.owner.cfg.Title == "" && r.owner.cfg.Extra == "" {
		return 0
	}
	return 22
}

func (r *cardRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	pad := r.owner.cfg.Padding
	y := pad
	if hh := r.headerHeight(); hh > 0 {
		r.title.Resize(fyne.NewSize(size.Width-pad*2, hh))
		r.title.Move(fyne.NewPos(pad, y))
		if r.owner.cfg.Extra != "" {
			ew := measure(r.owner.cfg.Extra, uikit.FS12, false).Width + 2
			r.extra.Resize(fyne.NewSize(ew, hh))
			r.extra.Move(fyne.NewPos(size.Width-pad-ew, y))
		}
		y += hh + uikit.Spacing2
		r.headLine.Resize(fyne.NewSize(size.Width-pad*2, 1))
		r.headLine.Move(fyne.NewPos(pad, y))
		y += 1 + uikit.Spacing3
	} else if r.headerHeight() == 0 && r.owner.cfg.Title != "" {
		// title 有值但高度计算命中不到的情况不会发生
	}
	if r.content != nil {
		cw := size.Width - pad*2
		ch := size.Height - y - pad
		if cw < 0 {
			cw = 0
		}
		if ch < 0 {
			ch = 0
		}
		r.content.Resize(fyne.NewSize(cw, ch))
		r.content.Move(fyne.NewPos(pad, y))
	}
}

func (r *cardRenderer) MinSize() fyne.Size {
	pad := r.owner.cfg.Padding
	w, h := float32(140), pad*2
	if r.content != nil {
		ms := r.content.MinSize()
		if ms.Width+pad*2 > w {
			w = ms.Width + pad*2
		}
		h += ms.Height
	}
	if hh := r.headerHeight(); hh > 0 {
		hw := measure(r.owner.cfg.Title, uikit.FS14, true).Width + 4
		if r.owner.cfg.Extra != "" {
			hw += measure(r.owner.cfg.Extra, uikit.FS12, false).Width + uikit.Spacing3
		}
		if hw+pad*2 > w {
			w = hw + pad*2
		}
		h += hh + uikit.Spacing2 + 1 + uikit.Spacing3
	}
	return fyne.NewSize(w, h)
}

func (c *Card) minHeightForWidth(width float32) float32 {
	pad := c.cfg.Padding
	innerW := width - pad*2
	if innerW < 0 {
		innerW = 0
	}
	h := pad * 2
	if c.cfg.Title != "" || c.cfg.Extra != "" {
		h += 22 + uikit.Spacing2 + 1 + uikit.Spacing3
	}
	if c.cfg.Content != nil {
		h += HeightForWidth(c.cfg.Content, innerW)
	}
	return h
}

func (r *cardRenderer) Refresh() {
	r.owner.apply()
	r.bg.Refresh()
	r.title.Refresh()
	r.extra.Refresh()
	r.headLine.Refresh()
	if r.content != nil {
		r.content.Refresh()
	}
}

func (r *cardRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.bg, r.headLine, r.title, r.extra}
	if r.content != nil {
		objs = append(objs, r.content)
	}
	return objs
}

func (r *cardRenderer) Destroy() {}
