package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// BadgeConfig 是徽标配置。
//   - 默认（Soft=false）：实心计数/圆点徽标，Dot=true 时只显示圆点；
//   - Soft=true：浅底胶囊徽标（Reims 的 .badge），可用 DotBefore 在文字左侧加状态圆点。
type BadgeConfig struct {
	Text      string
	Dot       bool
	DotBefore bool
	Soft      bool
	Preset    Preset
}

// Badge 是独立展示的计数/状态徽标。
type Badge struct {
	widget.BaseWidget
	cfg    BadgeConfig
	render *badgeRenderer
}

// NewBadge 创建徽标。
func NewBadge(cfg BadgeConfig) *Badge {
	b := &Badge{cfg: cfg}
	b.ExtendBaseWidget(b)
	return b
}

// SetText 更新文字。
func (b *Badge) SetText(s string) {
	b.cfg.Text = s
	b.Refresh()
}

func (b *Badge) CreateRenderer() fyne.WidgetRenderer {
	if b.render == nil {
		r := &badgeRenderer{owner: b}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 0, 8)
		r.dot = newRoundRect(color.Transparent, color.Transparent, 0, 3)
		r.txt = textObj(b.cfg.Text, uikit.FS11, color.White, false)
		b.render = r
		b.apply()
	}
	return b.render
}

func (b *Badge) apply() {
	r := b.render
	if r == nil {
		return
	}
	p := paletteOfWidget(b)
	cfg := b.cfg
	if cfg.Soft {
		bg, fg := p.Active, p.Text2
		switch cfg.Preset {
		case PresetBlue:
			bg, fg = p.AccentSoft, p.AccentSoftText
		case PresetGreen:
			bg, fg = p.SuccessSoft, p.SuccessText
		case PresetOrange:
			bg, fg = p.WarningSoft, p.WarningText
		case PresetRed:
			bg, fg = p.ErrorSoft, p.ErrorText
		case PresetGray:
			bg, fg = p.Active, p.Text2
		}
		r.bg.FillColor = bg
		r.bg.StrokeColor = color.Transparent
		r.bg.StrokeWidth = 0
		r.txt.Text = cfg.Text
		r.txt.TextSize = 11.5
		r.txt.TextStyle = fyne.TextStyle{}
		r.txt.Color = fg
		if cfg.DotBefore {
			r.dot.FillColor = fg
			r.dot.Show()
		} else {
			r.dot.Hide()
		}
		r.bg.Refresh()
		r.dot.Refresh()
		r.txt.Refresh()
		return
	}

	fg := p.ErrorSolid
	switch cfg.Preset {
	case PresetBlue:
		fg = p.Accent
	case PresetGreen:
		fg = p.Success
	case PresetOrange:
		fg = p.Warning
	case PresetGray:
		fg = p.Text3
	}
	r.bg.FillColor = fg
	r.bg.StrokeColor = color.Transparent
	r.bg.StrokeWidth = 0
	r.txt.Text = cfg.Text
	r.txt.TextSize = uikit.FS11
	r.txt.Color = p.AccentText
	r.dot.Hide()
	r.bg.Refresh()
	r.txt.Refresh()
}

type badgeRenderer struct {
	owner *Badge
	bg    *canvas.Rectangle
	dot   *canvas.Rectangle
	txt   *canvas.Text
}

const (
	badgeSoftHeight float32 = 20
	badgeSoftPadX   float32 = 8
	badgeDotSize    float32 = 6
)

func (r *badgeRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	if r.owner.cfg.Soft {
		r.bg.CornerRadius = size.Height / 2
		lineH := measure("中", 11.5, false).Height
		x := badgeSoftPadX
		if r.owner.cfg.DotBefore {
			r.dot.Resize(fyne.NewSize(badgeDotSize, badgeDotSize))
			r.dot.Move(fyne.NewPos(x, (size.Height-badgeDotSize)/2))
			x += badgeDotSize + 5
		}
		r.txt.Resize(fyne.NewSize(size.Width-x-badgeSoftPadX+1, lineH))
		r.txt.Move(fyne.NewPos(x, (size.Height-lineH)/2))
		return
	}
	if r.owner.cfg.Dot {
		r.bg.CornerRadius = size.Width / 2
		return
	}
	r.txt.Resize(fyne.NewSize(size.Width, size.Height))
	r.txt.Alignment = fyne.TextAlignCenter
	// canvas.Text 在自身尺寸内自动垂直居中，y 保持 0 避免二次下移。
	r.txt.Move(fyne.NewPos(0, 0))
}

func (r *badgeRenderer) MinSize() fyne.Size {
	if r.owner.cfg.Soft {
		tw := measure(r.owner.cfg.Text, 11.5, false).Width
		w := tw + badgeSoftPadX*2 + 1
		if r.owner.cfg.DotBefore {
			w += badgeDotSize + 5
		}
		if w < badgeSoftHeight {
			w = badgeSoftHeight
		}
		return fyne.NewSize(w, badgeSoftHeight)
	}
	if r.owner.cfg.Dot {
		return fyne.NewSize(8, 8)
	}
	tm := measure(r.owner.cfg.Text, uikit.FS11, false)
	w := tm.Width + uikit.Spacing2
	if w < 16 {
		w = 16
	}
	return fyne.NewSize(w, 16)
}

func (r *badgeRenderer) Refresh() {
	r.owner.apply()
	r.Layout(r.owner.Size())
	r.bg.Refresh()
	r.dot.Refresh()
	r.txt.Refresh()
}

func (r *badgeRenderer) Objects() []fyne.CanvasObject {
	if r.owner.cfg.Soft {
		return []fyne.CanvasObject{r.bg, r.dot, r.txt}
	}
	if r.owner.cfg.Dot {
		return []fyne.CanvasObject{r.bg}
	}
	return []fyne.CanvasObject{r.bg, r.txt}
}

func (r *badgeRenderer) Destroy() {}
