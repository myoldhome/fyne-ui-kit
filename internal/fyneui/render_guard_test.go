package fyneui

import (
	"image"
	"testing"
)

// TestRenderAllocationGuards 是渲染热路径的分配回归守卫：
// 水印平铺仅保留输出画布与图块本身 2 次分配；环形进度绘制不得再退回逐像素令牌构造（旧值 46 次）。
func TestRenderAllocationGuards(t *testing.T) {
	const (
		tileW, tileH = 245, 118
		canvasW      = 1280
		canvasH      = 800
	)
	tile := image.NewNRGBA(image.Rect(0, 0, tileW, tileH))
	for i := range tile.Pix {
		tile.Pix[i] = uint8(i)
	}
	wm := &Watermark{tile: tile}
	if got := testing.AllocsPerRun(3, func() { _ = wm.tileImage(canvasW, canvasH) }); got > 2 {
		t.Errorf("Watermark.tileImage 分配应 ≤2 次，实际 %.0f allocs/op", got)
	}

	cp := NewCircleProgress(CircleProgressConfig{Size: 192, StrokeWidth: 12, Value: 60})
	r := &circleProgressRenderer{owner: cp}
	if got := testing.AllocsPerRun(3, func() { _ = r.draw(192, 192) }); got > 4 {
		t.Errorf("circleProgressRenderer.draw 分配应 ≤4 次，实际 %.0f allocs/op", got)
	}
}
