package fyneui

import (
	"fmt"
	"image"
	"testing"
)

var benchImageSink image.Image

// BenchmarkWatermarkTileImage 测 1280×800 / 1920×1080 画布上按图块平铺水印的耗时。
func BenchmarkWatermarkTileImage(b *testing.B) {
	wm := NewWatermark(WatermarkConfig{Text: "内部资料 · 禁止外传", FontSize: 14})
	wm.buildTile()
	if wm.tile == nil {
		b.Fatal("水印图块未生成")
	}
	for _, sz := range []struct {
		name string
		w, h int
	}{{"1280x800", 1280, 800}, {"1920x1080", 1920, 1080}} {
		b.Run(sz.name, func(b *testing.B) {
			b.ReportAllocs()
			var img image.Image
			for i := 0; i < b.N; i++ {
				img = wm.tileImage(sz.w, sz.h)
			}
			benchImageSink = img
		})
	}
}

// BenchmarkCircleProgressDraw 测环形进度栅格绘制耗时（按外径分组）。
func BenchmarkCircleProgressDraw(b *testing.B) {
	for _, sz := range []int{64, 96, 192} {
		b.Run(fmt.Sprintf("size_%d", sz), func(b *testing.B) {
			c := NewCircleProgress(CircleProgressConfig{Value: 68, Size: float32(sz)})
			r := c.CreateRenderer().(*circleProgressRenderer)
			b.ReportAllocs()
			var img image.Image
			for i := 0; i < b.N; i++ {
				img = r.draw(sz, sz)
			}
			benchImageSink = img
		})
	}
}
