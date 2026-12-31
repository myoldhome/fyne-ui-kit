package fyneui

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// SliderConfig 是滑块配置。
type SliderConfig struct {
	Min       float64
	Max       float64
	Value     float64
	Step      float64
	OnChanged func(float64)
}

// Slider 是 Reims 风格的滑块：4px 圆角轨道 + 系统蓝已选段 + 圆形滑块。
type Slider struct {
	widget.BaseWidget
	Min, Max, Step, Value float64
	OnChanged             func(float64)
}

// NewSlider 创建滑块。
func NewSlider(cfg SliderConfig) *Slider {
	if cfg.Max <= cfg.Min {
		cfg.Max = cfg.Min + 100
	}
	if cfg.Step <= 0 {
		cfg.Step = 1
	}
	s := &Slider{Min: cfg.Min, Max: cfg.Max, Step: cfg.Step, OnChanged: cfg.OnChanged}
	s.Value = clampSlider(cfg.Value, cfg.Min, cfg.Max)
	s.ExtendBaseWidget(s)
	return s
}

// SetValue 设置当前值（自动夹取到 [Min, Max] 并按 Step 取整）。
func (s *Slider) SetValue(v float64) {
	old := s.Value
	s.Value = s.snap(v)
	if s.Value == old {
		return
	}
	s.Refresh()
	if s.OnChanged != nil {
		s.OnChanged(s.Value)
	}
}

func (s *Slider) snap(v float64) float64 {
	v = clampSlider(v, s.Min, s.Max)
	if s.Step > 0 {
		v = s.Min + math.Round((v-s.Min)/s.Step)*s.Step
	}
	if v > s.Max {
		v = s.Max
	}
	if v < s.Min {
		v = s.Min
	}
	return v
}

func clampSlider(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (s *Slider) ratio() float32 {
	if s.Max <= s.Min {
		return 0
	}
	return float32((s.Value - s.Min) / (s.Max - s.Min))
}

func (s *Slider) setRatio(r float32) {
	if r < 0 {
		r = 0
	}
	if r > 1 {
		r = 1
	}
	s.SetValue(s.Min + float64(r)*(s.Max-s.Min))
}

// Tapped 支持点击轨道直接定位。
func (s *Slider) Tapped(e *fyne.PointEvent) {
	w := s.Size().Width
	if w <= 0 {
		return
	}
	s.setRatio((e.Position.X - sliderInset) / (w - sliderInset*2))
}

// Dragged 支持拖动滑块。
func (s *Slider) Dragged(e *fyne.DragEvent) {
	s.Tapped(&e.PointEvent)
}

// DragEnd 实现 fyne.Draggable。
func (s *Slider) DragEnd() {}

// CreateRenderer 实现 fyne.Widget。
func (s *Slider) CreateRenderer() fyne.WidgetRenderer {
	r := &sliderRenderer{
		s:     s,
		track: canvas.NewRectangle(nil),
		bar:   canvas.NewRectangle(nil),
		thumb: canvas.NewCircle(nil),
	}
	r.track.CornerRadius = 2
	r.bar.CornerRadius = 2
	return r
}

const (
	sliderInset  = float32(7)
	sliderHeight = float32(20)
	sliderLineH  = float32(4)
	sliderThumbD = float32(14)
)

type sliderRenderer struct {
	s     *Slider
	track *canvas.Rectangle
	bar   *canvas.Rectangle
	thumb *canvas.Circle
}

func (r *sliderRenderer) Layout(size fyne.Size) {
	p := paletteCurrent()
	r.track.FillColor = p.BorderStrong
	r.bar.FillColor = p.Accent
	r.thumb.FillColor = p.Accent

	cy := size.Height / 2
	railW := size.Width - sliderInset*2
	if railW < 0 {
		railW = 0
	}
	r.track.Move(fyne.NewPos(sliderInset, cy-sliderLineH/2))
	r.track.Resize(fyne.NewSize(railW, sliderLineH))

	activeW := railW * r.s.ratio()
	r.bar.Move(fyne.NewPos(sliderInset, cy-sliderLineH/2))
	r.bar.Resize(fyne.NewSize(activeW, sliderLineH))

	r.thumb.Move(fyne.NewPos(sliderInset+activeW-sliderThumbD/2, cy-sliderThumbD/2))
	r.thumb.Resize(fyne.NewSize(sliderThumbD, sliderThumbD))
}

func (r *sliderRenderer) MinSize() fyne.Size {
	return fyne.NewSize(200, sliderHeight)
}

func (r *sliderRenderer) Refresh() {
	p := paletteCurrent()
	r.track.FillColor = p.BorderStrong
	r.bar.FillColor = p.Accent
	r.thumb.FillColor = p.Accent
	if r.s.Size().Width > 0 {
		r.Layout(r.s.Size())
	}
}

func (r *sliderRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.bar, r.thumb}
}

func (r *sliderRenderer) Destroy() {}
