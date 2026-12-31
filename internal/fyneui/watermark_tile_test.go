package fyneui

import (
	"bytes"
	"image"
	"testing"
)

func refTileImage(tile *image.NRGBA, width, height int) image.Image {
	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	if tile == nil || width <= 0 || height <= 0 {
		return out
	}
	tb := tile.Bounds()
	tw, th := tb.Dx(), tb.Dy()
	if tw <= 0 || th <= 0 {
		return out
	}
	for y := 0; y < height; y++ {
		sy := y % th
		for x := 0; x < width; x++ {
			sx := x % tw
			i := (y*width + x) * 4
			ti := sy*tile.Stride + sx*4
			out.Pix[i] = tile.Pix[ti]
			out.Pix[i+1] = tile.Pix[ti+1]
			out.Pix[i+2] = tile.Pix[ti+2]
			out.Pix[i+3] = tile.Pix[ti+3]
		}
	}
	return out
}

func TestWatermarkTileImageMatchesReference(t *testing.T) {
	cases := []struct {
		name     string
		tw, th   int
		width, h int
	}{
		{"small", 7, 5, 13, 11},
		{"tile_wider", 32, 4, 9, 17},
		{"tile_taller", 3, 32, 17, 9},
		{"exact_multiple", 8, 6, 24, 18},
		{"single_pixel", 1, 1, 5, 5},
		{"zero_width", 8, 8, 0, 10},
		{"zero_height", 8, 8, 10, 0},
		{"full_hd", 245, 118, 1920, 1080},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tile := image.NewNRGBA(image.Rect(0, 0, tc.tw, tc.th))
			for i := range tile.Pix {
				tile.Pix[i] = uint8((i*37 + 11) & 0xff)
			}
			wm := &Watermark{tile: tile}
			got := wm.tileImage(tc.width, tc.h)
			want := refTileImage(tile, tc.width, tc.h)
			gb, gok := got.(*image.NRGBA)
			wb := want.(*image.NRGBA)
			if !gok {
				t.Fatalf("输出类型应为 *image.NRGBA，实际 %T", got)
			}
			if gb.Rect != wb.Rect || gb.Stride != wb.Stride || !bytes.Equal(gb.Pix, wb.Pix) {
				t.Fatalf("平铺结果与参考实现不一致：rect %v/%v stride %d/%d", gb.Rect, wb.Rect, gb.Stride, wb.Stride)
			}
		})
	}

	// 空图块：返回全透明同尺寸画布
	wm := &Watermark{}
	out := wm.tileImage(6, 4).(*image.NRGBA)
	if out.Bounds().Dx() != 6 || out.Bounds().Dy() != 4 {
		t.Fatalf("空图块应返回目标尺寸画布，实际 %v", out.Bounds())
	}
	for i, b := range out.Pix {
		if b != 0 {
			t.Fatalf("空图块画布应全透明，像素 %d = %d", i, b)
		}
	}
}
