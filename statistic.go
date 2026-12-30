package fyneui

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// StatisticConfig 是统计数值配置。
type StatisticConfig struct {
	Title    string
	Value    string
	Prefix   string // 数值前缀（如 ¥）
	Suffix   string // 数值后缀（如 个 / %）
	Footnote string // 底部说明
	Status   Status // 仅影响 Footnote 颜色；默认 Text3
}

// Statistic 是统计数值（对应 Ant Design Statistic）。
type Statistic struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    StatisticConfig
	render *statisticRenderer
}

// NewStatistic 创建统计数值。
func NewStatistic(cfg StatisticConfig) *Statistic {
	s := &Statistic{cfg: cfg}
	s.ExtendBaseWidget(s)
	return s
}

// SetValue 更新主数值。
func (s *Statistic) SetValue(v string) {
	s.mu.Lock()
	s.cfg.Value = v
	s.mu.Unlock()
	s.Refresh()
}

// Value 返回主数值。
func (s *Statistic) Value() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.Value
}

func (s *Statistic) CreateRenderer() fyne.WidgetRenderer {
	if s.render == nil {
		r := &statisticRenderer{owner: s}
		r.title = textObj("", uikit.FS12, color.Black, false)
		r.prefix = textObj("", uikit.FS14, color.Black, false)
		r.value = textObj("", uikit.FS24, color.Black, true)
		r.suffix = textObj("", uikit.FS13, color.Black, false)
		r.footnote = textObj("", uikit.FS12, color.Black, false)
		s.render = r
		r.sync()
	}
	return s.render
}

type statisticRenderer struct {
	owner    *Statistic
	title    *canvas.Text
	prefix   *canvas.Text
	value    *canvas.Text
	suffix   *canvas.Text
	footnote *canvas.Text
}

func (r *statisticRenderer) sync() {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	r.title.Text = cfg.Title
	r.title.Color = p.Text3
	r.prefix.Text = cfg.Prefix
	r.prefix.Color = p.Text2
	r.value.Text = cfg.Value
	r.value.Color = p.Text
	r.suffix.Text = cfg.Suffix
	r.suffix.Color = p.Text3
	r.footnote.Text = cfg.Footnote
	footCol := p.Text3
	if cfg.Status != StatusInfo {
		_, _, _, footCol = statusColors(p, cfg.Status)
	}
	r.footnote.Color = footCol
	setShown(r.title, cfg.Title != "")
	setShown(r.prefix, cfg.Prefix != "")
	setShown(r.suffix, cfg.Suffix != "")
	setShown(r.footnote, cfg.Footnote != "")
	for _, t := range []*canvas.Text{r.title, r.prefix, r.value, r.suffix, r.footnote} {
		t.Refresh()
	}
}

func setShown(o fyne.CanvasObject, show bool) {
	if show {
		o.Show()
	} else {
		o.Hide()
	}
}

func (r *statisticRenderer) blocks() (titleH, valueH, footH float32, titleY, valueY, footY float32) {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	o.mu.RUnlock()
	y := float32(0)
	if cfg.Title != "" {
		titleH = measure(cfg.Title, uikit.FS12, false).Height
		titleY = y
		y += titleH + 4
	}
	valueY = y
	valueH = measure("0", uikit.FS24, true).Height
	y += valueH
	if cfg.Footnote != "" {
		footY = y + 4
		footH = measure(cfg.Footnote, uikit.FS12, false).Height
	}
	return
}

func (r *statisticRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	o.mu.RUnlock()
	_, valueH, _, titleY, valueY, footY := r.blocks()
	if cfg.Title != "" {
		th := measure(cfg.Title, uikit.FS12, false).Height
		tw := measure(cfg.Title, uikit.FS12, false).Width + 2
		r.title.Resize(fyne.NewSize(tw, th))
		r.title.Move(fyne.NewPos(0, titleY))
	}
	x := float32(0)
	if cfg.Prefix != "" {
		ph := measure(cfg.Prefix, uikit.FS14, false).Height
		pw := measure(cfg.Prefix, uikit.FS14, false).Width + 2
		r.prefix.Resize(fyne.NewSize(pw, ph))
		r.prefix.Move(fyne.NewPos(x, valueY+valueH-ph-3))
		x += pw + 3
	}
	vw := measure(cfg.Value, uikit.FS24, true).Width + 2
	r.value.Resize(fyne.NewSize(vw, valueH))
	r.value.Move(fyne.NewPos(x, valueY))
	x += vw
	if cfg.Suffix != "" {
		sh := measure(cfg.Suffix, uikit.FS13, false).Height
		sw := measure(cfg.Suffix, uikit.FS13, false).Width + 2
		r.suffix.Resize(fyne.NewSize(sw, sh))
		r.suffix.Move(fyne.NewPos(x+4, valueY+valueH-sh-3))
		x += 4 + sw
	}
	if cfg.Footnote != "" {
		fh := measure(cfg.Footnote, uikit.FS12, false).Height
		fw := measure(cfg.Footnote, uikit.FS12, false).Width + 2
		r.footnote.Resize(fyne.NewSize(fw, fh))
		r.footnote.Move(fyne.NewPos(0, footY))
	}
}

func (r *statisticRenderer) MinSize() fyne.Size {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	o.mu.RUnlock()
	titleH, valueH, footH, _, _, footY := r.blocks()
	w := float32(0)
	if cfg.Title != "" {
		if tw := measure(cfg.Title, uikit.FS12, false).Width + 2; tw > w {
			w = tw
		}
	}
	rowW := float32(0)
	if cfg.Prefix != "" {
		rowW += measure(cfg.Prefix, uikit.FS14, false).Width + 3 + 2
	}
	rowW += measure(cfg.Value, uikit.FS24, true).Width + 2
	if cfg.Suffix != "" {
		rowW += 4 + measure(cfg.Suffix, uikit.FS13, false).Width + 2
	}
	if rowW > w {
		w = rowW
	}
	if cfg.Footnote != "" {
		if fw := measure(cfg.Footnote, uikit.FS12, false).Width + 2; fw > w {
			w = fw
		}
	}
	totalH := float32(0)
	if cfg.Title != "" {
		totalH += titleH + 4
	}
	totalH += valueH
	if cfg.Footnote != "" {
		totalH = footY + footH
	}
	if w < 24 {
		w = 24
	}
	return fyne.NewSize(w, totalH)
}

func (r *statisticRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
}

func (r *statisticRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.title, r.prefix, r.value, r.suffix, r.footnote}
}

func (r *statisticRenderer) Destroy() {}
