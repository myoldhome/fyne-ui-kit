package fyneui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// ProgressConfig 是进度条配置。Value 范围 0..100。
type ProgressConfig struct {
	Value    float64
	ShowText bool
	Status   Status
	Height   float32
}

// Progress 是细条圆角进度条（对应 Ant Design Progress，line 形态）。
type Progress struct {
	widget.BaseWidget
	cfg    ProgressConfig
	render *progressRenderer
}

// NewProgress 创建进度条。
func NewProgress(cfg ProgressConfig) *Progress {
	if cfg.Value < 0 {
		cfg.Value = 0
	}
	if cfg.Value > 100 {
		cfg.Value = 100
	}
	if cfg.Height <= 0 {
		cfg.Height = 6
	}
	p := &Progress{cfg: cfg}
	p.ExtendBaseWidget(p)
	return p
}

// SetValue 更新进度（0..100）。
func (p *Progress) SetValue(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	p.cfg.Value = v
	p.sync()
	p.Refresh()
}

// Value 返回当前进度。
func (p *Progress) Value() float64 { return p.cfg.Value }

func (p *Progress) CreateRenderer() fyne.WidgetRenderer {
	if p.render == nil {
		r := &progressRenderer{owner: p}
		r.track = newRoundRect(color.Transparent, color.Transparent, 0, p.cfg.Height/2)
		r.bar = newRoundRect(color.Transparent, color.Transparent, 0, p.cfg.Height/2)
		r.txt = textObj("", uikit.FS12, color.Black, false)
		p.render = r
		p.sync()
	}
	return p.render
}

func (p *Progress) sync() {
	r := p.render
	if r == nil {
		return
	}
	tok := paletteOfWidget(p)
	fg, _, _, _ := statusColors(tok, p.cfg.Status)
	if p.cfg.Status == StatusInfo {
		fg = tok.Accent
	}
	r.track.FillColor = tok.Track
	r.track.CornerRadius = p.cfg.Height / 2
	r.bar.FillColor = fg
	r.bar.CornerRadius = p.cfg.Height / 2
	r.txt.Text = fmt.Sprintf("%.0f%%", p.cfg.Value)
	r.txt.Color = tok.Text2
	r.txt.TextSize = uikit.FS12
	r.track.Refresh()
	r.bar.Refresh()
	r.txt.Refresh()
}

type progressRenderer struct {
	owner      *Progress
	track, bar *canvas.Rectangle
	txt        *canvas.Text
}

// textWidth 返回进度条右侧为百分比文字预留的总宽度（间隔 + 最大文字宽度）。
func (r *progressRenderer) textWidth() float32 {
	if !r.owner.cfg.ShowText {
		return 0
	}
	return measure("100%", uikit.FS12, false).Width + uikit.Spacing2
}

func (r *progressRenderer) Layout(size fyne.Size) {
	reserved := r.textWidth()
	barW := size.Width - reserved
	r.track.Resize(fyne.NewSize(barW, r.owner.cfg.Height))
	r.track.Move(fyne.NewPos(0, (size.Height-r.owner.cfg.Height)/2))
	bw := barW
	if r.owner.cfg.Value <= 0 {
		bw = 0
	} else if r.owner.cfg.Value < 100 {
		bw = barW * float32(r.owner.cfg.Value/100)
	}
	r.bar.Resize(fyne.NewSize(bw, r.owner.cfg.Height))
	r.bar.Move(fyne.NewPos(0, (size.Height-r.owner.cfg.Height)/2))
	if r.owner.cfg.ShowText {
		// 进度条与百分比之间留出 Spacing2 间隔，文字在预留区内右对齐到容器右边缘。
		r.txt.Alignment = fyne.TextAlignTrailing
		r.txt.Resize(fyne.NewSize(reserved-uikit.Spacing2, size.Height))
		r.txt.Move(fyne.NewPos(barW+uikit.Spacing2, 0))
	}
}

func (r *progressRenderer) MinSize() fyne.Size {
	return fyne.NewSize(120+r.textWidth(), 20)
}

func (r *progressRenderer) Refresh() {
	r.owner.sync()
	r.track.Refresh()
	r.bar.Refresh()
	r.txt.Refresh()
}

func (r *progressRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.bar, r.txt}
}

func (r *progressRenderer) Destroy() {}
