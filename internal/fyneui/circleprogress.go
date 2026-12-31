package fyneui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// CircleProgressConfig 是环形进度配置。Value 范围 0..100。
type CircleProgressConfig struct {
	Value       float64
	Size        float32 // 外径，默认 96
	StrokeWidth float32 // 环宽，默认 8
	Status      Status  // 默认 StatusInfo（系统蓝）
	Text        string  // 中心文字覆盖（可选）；为空时显示百分比
	HideText    bool    // 隐藏中心文字
}

// CircleProgress 是环形进度（对应 Ant Design Progress type="circle"）。
type CircleProgress struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    CircleProgressConfig
	render *circleProgressRenderer
}

// NewCircleProgress 创建环形进度。
func NewCircleProgress(cfg CircleProgressConfig) *CircleProgress {
	if cfg.Size <= 0 {
		cfg.Size = 96
	}
	if cfg.StrokeWidth <= 0 {
		cfg.StrokeWidth = 8
	}
	cfg.Value = clampPercent(cfg.Value)
	c := &CircleProgress{cfg: cfg}
	c.ExtendBaseWidget(c)
	return c
}

func clampPercent(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// Value 返回当前进度。
func (c *CircleProgress) Value() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cfg.Value
}

// SetValue 更新进度（0..100）。
func (c *CircleProgress) SetValue(v float64) {
	c.mu.Lock()
	c.cfg.Value = clampPercent(v)
	c.mu.Unlock()
	c.Refresh()
}

func (c *CircleProgress) CreateRenderer() fyne.WidgetRenderer {
	if c.render == nil {
		r := &circleProgressRenderer{owner: c}
		r.raster = canvas.NewRaster(func(w, h int) image.Image { return r.draw(w, h) })
		r.raster.SetMinSize(fyne.NewSize(c.cfg.Size, c.cfg.Size))
		r.text = textObj("", uikit.FS16, color.Black, true)
		r.text.Alignment = fyne.TextAlignCenter
		c.render = r
		r.sync()
	}
	return c.render
}

func (c *CircleProgress) label() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.cfg.Text != "" {
		return c.cfg.Text
	}
	return fmt.Sprintf("%.0f%%", c.cfg.Value)
}

type circleProgressRenderer struct {
	owner  *CircleProgress
	raster *canvas.Raster
	text   *canvas.Text
	side   float32
}

func (r *circleProgressRenderer) sync() {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	r.text.Text = r.owner.label()
	r.text.Color = p.Text
	r.text.TextSize = uikit.FS16
	if cfg.Size >= 112 {
		r.text.TextSize = uikit.FS20
	}
	if cfg.HideText {
		r.text.Hide()
	} else {
		r.text.Show()
	}
	r.text.Refresh()
	r.raster.Refresh()
}

// draw 生成环形像素图（抗锯齿由 1px 覆盖率过渡实现）。
func (r *circleProgressRenderer) draw(w, h int) image.Image {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	o.mu.RUnlock()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	if w <= 0 || h <= 0 {
		return img
	}
	p := paletteOfWidget(o)
	fg, _, _, _ := statusColors(p, cfg.Status)
	if cfg.Status == StatusInfo {
		fg = p.Accent
	}
	fgC := color.NRGBAModel.Convert(withAlpha(fg, 1)).(color.NRGBA)
	trackC := color.NRGBAModel.Convert(p.Track).(color.NRGBA)

	d := float64(w)
	if h < w {
		d = float64(h)
	}
	scale := d / float64(cfg.Size)
	strokePx := float64(cfg.StrokeWidth) * scale
	if strokePx < 1 {
		strokePx = 1
	}
	radius := d/2 - strokePx/2 - 1.5*scale
	if radius < 0 {
		radius = 0
	}
	cx, cy := float64(w)/2, float64(h)/2
	frac := cfg.Value / 100
	sweep := frac * 2 * math.Pi
	// 按行只扫描环形包围带（含抗锯齿过渡外沿），并跳开内孔；边界留 1px 余量，
	// 保证参与计算的像素集合包含原逻辑中所有 signed < 0.5 的像素，结果逐字节一致。
	ro := radius + strokePx/2 + 0.5
	ri := radius - strokePx/2 - 0.5
	for y := 0; y < h; y++ {
		dy := float64(y) + 0.5 - cy
		ady := math.Abs(dy)
		if ady >= ro {
			continue
		}
		outerDx := math.Sqrt(ro*ro - dy*dy)
		x0 := clampInt(int(math.Floor(cx-outerDx-0.5))-1, 0, w-1)
		x1 := clampInt(int(math.Ceil(cx+outerDx-0.5))+1, 0, w-1)
		if x0 > x1 {
			continue
		}
		segs := [2][2]int{{x0, x1}}
		nseg := 1
		if ri > 0 && ady < ri {
			innerDx := math.Sqrt(ri*ri - dy*dy)
			holeL := int(math.Floor(cx-innerDx-0.5)) + 2
			holeR := int(math.Ceil(cx+innerDx-0.5)) - 2
			if holeL <= holeR {
				segs = [2][2]int{{x0, holeL - 1}, {holeR + 1, x1}}
				nseg = 2
			}
		}
		for s := 0; s < nseg; s++ {
			for x := segs[s][0]; x <= segs[s][1]; x++ {
				dx := float64(x) + 0.5 - cx
				dist := math.Hypot(dx, dy)
				signed := math.Abs(dist-radius) - strokePx/2
				if signed >= 0.5 {
					continue
				}
				cov := 0.5 - signed
				if cov > 1 {
					cov = 1
				}
				if cov <= 0 {
					continue
				}
				var c color.NRGBA
				on := false
				if frac >= 1 {
					on = true
				} else if frac > 0 {
					angle := math.Atan2(dx, -dy)
					if angle < 0 {
						angle += 2 * math.Pi
					}
					on = angle <= sweep
				}
				if on {
					c = fgC
				} else {
					c = trackC
				}
				a := float64(c.A) / 255 * cov
				img.SetNRGBA(x, y, color.NRGBA{R: c.R, G: c.G, B: c.B, A: uint8(a*255 + 0.5)})
			}
		}
	}
	return img
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (r *circleProgressRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	o.mu.RUnlock()
	d := size.Width
	if size.Height < d {
		d = size.Height
	}
	if d <= 0 {
		return
	}
	ox := (size.Width - d) / 2
	oy := (size.Height - d) / 2
	r.raster.Resize(fyne.NewSize(d, d))
	r.raster.Move(fyne.NewPos(ox, oy))
	lbl := r.owner.label()
	th := measure(lbl, r.text.TextSize, true).Height
	tw := measure(lbl, r.text.TextSize, true).Width + 4
	r.text.Resize(fyne.NewSize(tw, th))
	r.text.Move(fyne.NewPos(ox+(d-tw)/2, oy+(d-th)/2))
	_ = cfg
}

func (r *circleProgressRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.owner.cfg.Size, r.owner.cfg.Size)
}

func (r *circleProgressRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
}

func (r *circleProgressRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.raster, r.text}
}

func (r *circleProgressRenderer) Destroy() {}
