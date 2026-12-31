package fyneui

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
)

// refCircleProgressDraw 是环形进度逐像素全扫描的参考实现（环带裁剪前）。
func refCircleProgressDraw(r *circleProgressRenderer, w, h int) image.Image {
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
	for y := 0; y < h; y++ {
		dy := float64(y) + 0.5 - cy
		for x := 0; x < w; x++ {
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
	return img
}

func TestCircleProgressDrawMatchesReference(t *testing.T) {
	cases := []struct {
		name string
		cfg  CircleProgressConfig
		w, h int
	}{
		{"size64_value0", CircleProgressConfig{Size: 64, StrokeWidth: 8, Value: 0}, 64, 64},
		{"size64_value355", CircleProgressConfig{Size: 64, StrokeWidth: 8, Value: 35.5}, 64, 64},
		{"size96_value50", CircleProgressConfig{Size: 96, StrokeWidth: 8, Value: 50}, 96, 96},
		{"size96_value100", CircleProgressConfig{Size: 96, StrokeWidth: 8, Value: 100}, 96, 96},
		{"size192_value73_error", CircleProgressConfig{Size: 192, StrokeWidth: 14, Value: 73, Status: StatusError}, 192, 192},
		{"thin_stroke", CircleProgressConfig{Size: 64, StrokeWidth: 1, Value: 20}, 64, 64},
		{"huge_stroke", CircleProgressConfig{Size: 64, StrokeWidth: 300, Value: 60}, 64, 64},
		{"non_square", CircleProgressConfig{Size: 64, StrokeWidth: 6, Value: 42}, 80, 48},
		{"odd_size", CircleProgressConfig{Size: 55, StrokeWidth: 5, Value: 88}, 55, 55},
		{"tiny", CircleProgressConfig{Size: 10, StrokeWidth: 2, Value: 25}, 5, 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cp := NewCircleProgress(tc.cfg)
			r := &circleProgressRenderer{owner: cp}
			got := r.draw(tc.w, tc.h).(*image.NRGBA)
			want := refCircleProgressDraw(r, tc.w, tc.h).(*image.NRGBA)
			if got.Rect != want.Rect || got.Stride != want.Stride || !bytes.Equal(got.Pix, want.Pix) {
				t.Fatalf("环带裁剪结果与参考实现不一致（rect %v/%v stride %d/%d）", got.Rect, want.Rect, got.Stride, want.Stride)
			}
		})
	}
}
