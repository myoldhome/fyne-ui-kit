package showcase

import (
	"image"
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fyneTheme "fyne.io/fyne/v2/theme"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

type widgetRect struct {
	obj  fyne.CanvasObject
	abs  fyne.Position
	size fyne.Size
}

func collectWidgetRects(obj fyne.CanvasObject, off fyne.Position, out *[]widgetRect) {
	if obj == nil {
		return
	}
	pos := off.Add(obj.Position())
	*out = append(*out, widgetRect{obj: obj, abs: pos, size: obj.Size()})
	var children []fyne.CanvasObject
	switch co := obj.(type) {
	case *fyne.Container:
		children = co.Objects
	case fyne.Widget:
		if r := test.WidgetRenderer(co); r != nil {
			children = r.Objects()
		}
	}
	for _, c := range children {
		collectWidgetRects(c, pos, out)
	}
}

func rectsOf(root fyne.CanvasObject) []widgetRect {
	var out []widgetRect
	collectWidgetRects(root, fyne.Position{}, &out)
	return out
}

func sameRGB(a, b color.Color) bool {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	return ar == br && ag == bg && ab == bb
}

func countTitlePixels(img image.Image, r widgetRect, bright bool) int {
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.abs.X)))
	y0 := int(math.Floor(float64(r.abs.Y)))
	x1 := int(math.Ceil(float64(r.abs.X + r.size.Width)))
	y1 := int(math.Ceil(float64(r.abs.Y + r.size.Height)))
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			r8, g8, b8 := cr>>8, cg>>8, cb>>8
			lum := (r8*299 + g8*587 + b8*114) / 1000
			if bright && lum > 170 {
				n++
			}
			if !bright && lum < 110 {
				n++
			}
		}
	}
	return n
}

// 组件页会缓存复用，切换深浅主题后标题必须跟随令牌重新着色并在截图中可见。
func TestComponentPageTitlesFollowTheme(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))

	check := func(want color.Color, bright bool, label string) {
		t.Helper()
		for _, p := range ComponentPages {
			app.SetPage(p.Key)
			img := w.Canvas().Capture()
			if img == nil {
				t.Fatalf("%s：页面 %q 截图失败", label, p.Key)
			}
			found := 0
			for _, r := range rectsOf(w.Canvas().Content()) {
				tt, ok := r.obj.(*themeText)
				if !ok {
					continue
				}
				found++
				if tt.txt == nil {
					t.Fatalf("%s：页面 %q 标题未创建文本对象", label, p.Key)
				}
				if !sameRGB(tt.txt.Color, want) {
					t.Fatalf("%s：页面 %q 标题颜色未更新为当前主题令牌，实际 %v", label, p.Key, tt.txt.Color)
				}
				if n := countTitlePixels(img, r, bright); n < 30 {
					t.Fatalf("%s：页面 %q 标题区域可见像素不足（%d），标题可能被背景吞没", label, p.Key, n)
				}
			}
			if found == 0 {
				t.Fatalf("%s：页面 %q 未找到主题感知标题", label, p.Key)
			}
		}
	}

	check(uikit.TokenLight().Text, false, "浅色主题")

	app.SetTheme(fyneTheme.VariantDark)
	check(uikit.TokenDark().Text, true, "深色主题")

	app.SetTheme(fyneTheme.VariantLight)
	check(uikit.TokenLight().Text, false, "切回浅色主题")
}

func nearWhiteRatio(img image.Image, r widgetRect) float64 {
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.abs.X)))
	y0 := int(math.Floor(float64(r.abs.Y)))
	x1 := int(math.Ceil(float64(r.abs.X + r.size.Width)))
	y1 := int(math.Ceil(float64(r.abs.Y + r.size.Height)))
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	total, white := 0, 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			total++
			if cr>>8 > 228 && cg>>8 > 228 && cb>>8 > 228 {
				white++
			}
		}
	}
	if total == 0 {
		return 0
	}
	return float64(white) / float64(total)
}

// 主题切换前已构建并缓存的复合组件页（走马灯、分隔面板）整块背景应随主题变深，
// 不应残留大块浅色卡片/幻灯片。
func TestCachedCompositePagesFollowTheme(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 900))

	// 先在浅色主题下访问并触发渲染，使组件页与其内部控件被缓存。
	app.SetPage("extra")
	_ = w.Canvas().Capture()
	app.SetPage("layout")
	_ = w.Canvas().Capture()

	app.SetTheme(fyneTheme.VariantDark)

	cases := []struct {
		key   string
		name  string
		match func(fyne.CanvasObject) bool
	}{
		{"extra", "Carousel", func(o fyne.CanvasObject) bool { _, ok := o.(*fyneui.Carousel); return ok }},
		{"layout", "Splitter", func(o fyne.CanvasObject) bool { _, ok := o.(*fyneui.Splitter); return ok }},
	}
	for _, tc := range cases {
		app.SetPage(tc.key)
		img := w.Canvas().Capture()
		if img == nil {
			t.Fatalf("页面 %q 截图失败", tc.key)
		}
		var target *widgetRect
		for _, r := range rectsOf(w.Canvas().Content()) {
			if tc.match(r.obj) {
				rr := r
				target = &rr
				break
			}
		}
		if target == nil {
			t.Fatalf("页面 %q 未找到 %s 控件", tc.key, tc.name)
		}
		if target.size.Width < 200 || target.size.Height < 100 {
			t.Fatalf("页面 %q 的 %s 布局尺寸异常：%v", tc.key, tc.name, target.size)
		}
		if ratio := nearWhiteRatio(img, *target); ratio > 0.10 {
			t.Fatalf("深色主题下页面 %q 的 %s 仍有 %.1f%% 近白像素，疑似内部子项未随主题刷新", tc.key, tc.name, ratio*100)
		}
	}
}
