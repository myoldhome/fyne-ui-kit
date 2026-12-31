package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// AvatarConfig 是头像/首字瓦片配置。
// Square=false 为圆形首字头像（任务卡、表格）；Square=true 为圆角方形成员瓦片（成员列表）。
type AvatarConfig struct {
	Text   string
	Size   float32 // 默认 20（圆形）/ 32（方形）
	Square bool
	Preset Preset // 仅方形瓦片生效，默认 Slate
}

// Avatar 是首字头像（对应 Reims 的 .avatar / .tile-badge）。
type Avatar struct {
	widget.BaseWidget
	cfg    AvatarConfig
	render *avatarRenderer
}

// NewAvatar 创建头像。
func NewAvatar(cfg AvatarConfig) *Avatar {
	if cfg.Size <= 0 {
		if cfg.Square {
			cfg.Size = 32
		} else {
			cfg.Size = 20
		}
	}
	a := &Avatar{cfg: cfg}
	a.ExtendBaseWidget(a)
	return a
}

// SetText 更新文字（取首字显示）。
func (a *Avatar) SetText(s string) {
	a.cfg.Text = s
	a.Refresh()
}

func (a *Avatar) CreateRenderer() fyne.WidgetRenderer {
	if a.render == nil {
		r := &avatarRenderer{owner: a}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, 10)
		r.txt = textObj("", uikit.FS11, color.Black, false)
		r.txt.Alignment = fyne.TextAlignCenter
		a.render = r
		a.apply()
	}
	return a.render
}

func initialOf(s string) string {
	for _, r := range s {
		return string(r)
	}
	return ""
}

func (a *Avatar) apply() {
	r := a.render
	if r == nil {
		return
	}
	p := paletteOfWidget(a)
	size := a.cfg.Size
	bg := p.TileSlateBg
	fg := p.TileSlateFg
	var stroke color.Color = color.Transparent
	sw := float32(0)
	radius := size / 2
	if a.cfg.Square {
		radius = uikit.RadiusMD
		if a.cfg.Preset != PresetDefault {
			_, soft, text := presetColors(p, a.cfg.Preset)
			bg, fg = soft, text
		}
	} else {
		stroke = p.Border
		sw = 1
	}
	r.bg.FillColor = bg
	r.bg.StrokeColor = stroke
	r.bg.StrokeWidth = sw
	r.bg.CornerRadius = radius
	r.txt.Text = initialOf(a.cfg.Text)
	fs := uikit.FS11
	if size >= 32 {
		fs = uikit.FS13
	} else if size >= 26 {
		fs = uikit.FS12
	}
	r.txt.TextSize = fs
	r.txt.Color = fg
	r.bg.Refresh()
	r.txt.Refresh()
}

type avatarRenderer struct {
	owner *Avatar
	bg    *canvas.Rectangle
	txt   *canvas.Text
}

func (r *avatarRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	lineH := measure("中", r.txt.TextSize, false).Height
	r.txt.Resize(fyne.NewSize(size.Width, lineH))
	r.txt.Move(fyne.NewPos(0, (size.Height-lineH)/2))
}

func (r *avatarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.owner.cfg.Size, r.owner.cfg.Size)
}

func (r *avatarRenderer) Refresh() {
	r.owner.apply()
	r.Layout(r.owner.Size())
}

func (r *avatarRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.txt}
}
func (r *avatarRenderer) Destroy() {}
