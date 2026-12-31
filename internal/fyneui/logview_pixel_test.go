package fyneui

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func captureView(t *testing.T, v *LogView, w, h float32) image.Image {
	t.Helper()
	win := test.NewWindow(v)
	win.Resize(fyne.NewSize(w, h))
	defer win.Close()
	img := win.Canvas().Capture()
	if img == nil {
		t.Fatal("Canvas().Capture() 返回 nil")
	}
	return img
}

func distinctColors(img image.Image) int {
	set := map[[4]uint32]struct{}{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			r, g, bl, a := img.At(x, y).RGBA()
			set[[4]uint32{r >> 8, g >> 8, bl >> 8, a >> 8}] = struct{}{}
		}
	}
	return len(set)
}

func TestLogViewPixelLightDarkFollowTokens(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	v := NewLogView(LogViewConfig{MaxLines: 100})
	v.AppendLines(makeLines(30))
	// 过滤 + 上翻到非跟随状态，让回到最新按钮出现在截图里
	v.SetLevelFilter(LogDebug, LogInfo, LogWarn)
	win := test.NewWindow(v)
	win.Resize(fyne.NewSize(720, 360))
	_ = win.Canvas().Capture()
	r := v.render
	r.list.ScrollToOffset(0)
	v.checkFollowOnScroll()
	if !r.jump.Visible() {
		t.Fatal("上翻后应显示回到最新按钮")
	}
	light := win.Canvas().Capture()
	if distinctColors(light) < 3 {
		t.Fatalf("浅色日志视图像素过于单一，颜色数 %d", distinctColors(light))
	}
	if r.bg.FillColor != uikit.TokenLight().Surface0 {
		t.Fatalf("浅色容器底色应取 Surface0，实际 %v", r.bg.FillColor)
	}
	if r.bg.StrokeColor != uikit.TokenLight().Border {
		t.Fatalf("浅色边框应取 Border，实际 %v", r.bg.StrokeColor)
	}

	app.Settings().SetTheme(uikit.Dark())
	v.Refresh()
	r.Layout(fyne.NewSize(720, 360))
	_ = win.Canvas().Capture()
	if r.bg.FillColor != uikit.TokenDark().Surface0 {
		t.Fatalf("深色容器底色应切换为 TokenDark().Surface0，实际 %v", r.bg.FillColor)
	}
	dark := win.Canvas().Capture()
	if distinctColors(dark) < 3 {
		t.Fatalf("深色日志视图像素过于单一，颜色数 %d", distinctColors(dark))
	}
	// 同一位置像素应不同
	if light.At(4, 4) == dark.At(4, 4) {
		t.Fatal("深浅色主题切换后像素未变化")
	}
	win.Close()
}

func TestLogViewPixelZeroMatchAndBanner(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	v := NewLogView(LogViewConfig{MaxLines: 5})
	v.AppendLines(makeLines(12)) // 触发丢弃提示条
	v.SetSearch("no-such-line")
	img := captureView(t, v, 640, 320)
	if img.Bounds().Dx() != 640 || img.Bounds().Dy() != 320 {
		t.Fatalf("截图画布尺寸 %v", img.Bounds())
	}
	if distinctColors(img) < 3 {
		t.Fatalf("零命中/丢弃提示条状态像素过于单一，颜色数 %d", distinctColors(img))
	}
	if v.Dropped() != 7 {
		t.Fatalf("Dropped=%d，期望 7", v.Dropped())
	}
}
