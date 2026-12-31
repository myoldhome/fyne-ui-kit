package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// TagConfig 是标签配置。
type TagConfig struct {
	Text     string
	Preset   Preset
	Closable bool
	OnClose  func()
}

// Tag 是展示型标签（对应 Ant Design Tag），可选可关闭。
type Tag struct {
	widget.BaseWidget
	cfg    TagConfig
	render *tagRenderer
}

// NewTag 创建标签。
func NewTag(cfg TagConfig) *Tag {
	t := &Tag{cfg: cfg}
	t.ExtendBaseWidget(t)
	return t
}

// SetText 更新标签文字。
func (t *Tag) SetText(s string) {
	t.cfg.Text = s
	t.Refresh()
}

func (t *Tag) CreateRenderer() fyne.WidgetRenderer {
	if t.render == nil {
		r := &tagRenderer{owner: t}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)
		r.txt = textObj(t.cfg.Text, uikit.FS12, color.Black, false)
		if t.cfg.Closable {
			r.close = newTapIconName(IconX, 10, func() {
				if t.cfg.OnClose != nil {
					t.cfg.OnClose()
				}
			})
		}
		t.render = r
		t.apply()
	}
	return t.render
}

func (t *Tag) apply() {
	r := t.render
	if r == nil {
		return
	}
	p := paletteOfWidget(t)
	_, soft, text := presetColors(p, t.cfg.Preset)
	r.bg.FillColor = soft
	r.bg.StrokeColor = withAlpha(text, 0.22)
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusSM
	r.txt.Text = t.cfg.Text
	r.txt.Color = text
	r.bg.Refresh()
	r.txt.Refresh()
	if r.close != nil {
		r.close.Refresh()
	}
}

type tagRenderer struct {
	owner *Tag
	bg    *canvas.Rectangle
	txt   *canvas.Text
	close *tapIcon
}

const tagHeight float32 = 22

func (r *tagRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	padX := uikit.Spacing2
	fs := uikit.FS12
	tm := measure(r.owner.cfg.Text, fs, false)
	h := size.Height
	r.txt.Resize(fyne.NewSize(tm.Width+2, h))
	// canvas.Text 会在更高的自身尺寸内自动垂直居中，这里 y 保持 0，
	// 否则会叠加一次偏移导致文字下沉并被标签底边裁切。
	r.txt.Move(fyne.NewPos(padX, 0))
	if r.close != nil {
		r.close.Resize(fyne.NewSize(18, 18))
		r.close.Move(fyne.NewPos(size.Width-18-uikit.Spacing1, (h-18)/2))
	}
}

func (r *tagRenderer) MinSize() fyne.Size {
	tm := measure(r.owner.cfg.Text, uikit.FS12, false)
	w := tm.Width + uikit.Spacing2*2
	if r.close != nil {
		w += 18
	}
	return fyne.NewSize(w, tagHeight)
}

func (r *tagRenderer) Refresh() {
	r.owner.apply()
	r.bg.Refresh()
	r.txt.Refresh()
	if r.close != nil {
		r.close.Refresh()
	}
}

func (r *tagRenderer) Objects() []fyne.CanvasObject {
	if r.close != nil {
		return []fyne.CanvasObject{r.bg, r.txt, r.close}
	}
	return []fyne.CanvasObject{r.bg, r.txt}
}

func (r *tagRenderer) Destroy() {}
