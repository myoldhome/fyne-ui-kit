package showcase

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// OpenDemoColorPicker 打开颜色选择器弹层。
func (a *App) OpenDemoColorPicker() {
	if a.colorPickerDemo != nil {
		a.colorPickerDemo.Open()
	}
}

// OpenDemoImagePreview 打开图片全屏预览。
func (a *App) OpenDemoImagePreview() {
	if a.imageDemo != nil {
		a.imageDemo.OpenPreview()
	}
}

// OpenDemoTour 打开漫游引导。
func (a *App) OpenDemoTour() {
	if a.tourDemo != nil {
		a.tourDemo.Open()
	}
}

func demoCoverResource() fyne.Resource {
	const w, h = 480, 270
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	fill := func(x0, y0, x1, y1 int, c color.NRGBA) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if x >= 0 && x < w && y >= 0 && y < h {
					img.SetNRGBA(x, y, c)
				}
			}
		}
	}
	bg := color.NRGBA{246, 248, 251, 255}
	side := color.NRGBA{237, 241, 247, 255}
	white := color.NRGBA{255, 255, 255, 255}
	border := color.NRGBA{226, 231, 239, 255}
	soft := color.NRGBA{233, 238, 246, 255}
	blue := color.NRGBA{0, 122, 255, 255}
	blueSoft := color.NRGBA{214, 232, 255, 255}
	fill(0, 0, w, h, bg)
	fill(0, 0, 84, h, side)
	fill(16, 26, 20, 50, blue)
	fill(30, 30, 68, 37, white)
	fill(30, 47, 58, 53, soft)
	fill(16, 82, 20, 100, blueSoft)
	fill(30, 85, 68, 92, white)
	fill(30, 102, 58, 108, soft)
	fill(16, 128, 20, 146, blueSoft)
	fill(30, 131, 68, 138, white)
	fill(30, 148, 58, 154, soft)
	// top bar
	fill(84, 0, w, 48, white)
	fill(84, 47, w, 48, border)
	fill(104, 19, 148, 29, color.NRGBA{206, 213, 224, 255})
	fill(w-92, 14, w-16, 34, blueSoft)
	fill(w-80, 21, w-28, 27, blue)
	// stat cards
	for i := 0; i < 3; i++ {
		x0 := 104 + i*126
		fill(x0, 68, x0+112, 138, white)
		fill(x0, 67, x0+112, 68, border)
		fill(x0, 137, x0+112, 138, border)
		fill(x0, 67, x0+1, 138, border)
		fill(x0+111, 67, x0+112, 138, border)
		fill(x0+14, 84, x0+52, 92, soft)
		valCol := color.NRGBA{70, 84, 104, 255}
		if i == 0 {
			valCol = blue
		}
		fill(x0+14, 102, x0+72, 112, valCol)
		fill(x0+14, 118, x0+56, 124, soft)
	}
	// chart card
	fill(104, 154, 464, 244, white)
	fill(104, 153, 464, 154, border)
	fill(104, 243, 464, 244, border)
	fill(104, 153, 105, 244, border)
	fill(463, 153, 464, 244, border)
	fill(120, 168, 176, 176, soft)
	bars := []int{24, 38, 30, 48, 42, 56, 34, 50, 62, 44}
	for i, bh := range bars {
		x0 := 126 + i*32
		barCol := blueSoft
		if i%3 == 0 {
			barCol = blue
		}
		fill(x0, 226-bh, x0+16, 226, barCol)
	}
	// small legend dots
	fill(420, 170, 430, 180, blue)
	fill(436, 170, 446, 180, blueSoft)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return fyne.NewStaticResource("demo-cover.png", buf.Bytes())
}

// demoSlide 是走马灯演示用的幻灯片，颜色在刷新时从当前主题令牌解析。
type demoSlide struct {
	widget.BaseWidget
	num   string
	title string
	desc  string
}

func newDemoSlide(num, title, desc string) *demoSlide {
	s := &demoSlide{num: num, title: title, desc: desc}
	s.ExtendBaseWidget(s)
	return s
}

func (s *demoSlide) CreateRenderer() fyne.WidgetRenderer {
	r := &demoSlideRenderer{owner: s}
	r.bg = canvas.NewRectangle(color.Transparent)
	r.bar = canvas.NewRectangle(color.Transparent)
	r.num = fyneuiText(s.num, uikit.FS24, true)
	r.title = fyneuiText(s.title, uikit.FS20, true)
	r.desc = fyneuiText(s.desc, uikit.FS13, false)
	r.sync()
	return r
}

type demoSlideRenderer struct {
	owner *demoSlide
	bg    *canvas.Rectangle
	bar   *canvas.Rectangle
	num   *canvas.Text
	title *canvas.Text
	desc  *canvas.Text
}

func (r *demoSlideRenderer) sync() {
	p := paletteCurrent()
	r.bg.FillColor = p.Surface1
	r.bg.StrokeColor = p.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusLG
	r.bg.Refresh()
	r.bar.FillColor = p.Accent
	r.bar.CornerRadius = 2
	r.bar.Refresh()
	r.num.Color = p.Accent
	r.num.Refresh()
	r.title.Color = p.Text
	r.title.Refresh()
	r.desc.Color = p.Text2
	r.desc.Refresh()
	r.Layout(r.owner.Size())
}

func (r *demoSlideRenderer) MinSize() fyne.Size { return fyne.NewSize(320, 160) }

func (r *demoSlideRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	left := float32(48)
	top := size.Height * 0.22
	r.bar.Resize(fyne.NewSize(4, 40))
	r.bar.Move(fyne.NewPos(left, top+8))

	numW := fyne.MeasureText(r.num.Text, uikit.FS24, fyne.TextStyle{Bold: true}).Width
	r.num.Resize(fyne.NewSize(numW+2, fyne.MeasureText(r.num.Text, uikit.FS24, fyne.TextStyle{Bold: true}).Height))
	r.num.Move(fyne.NewPos(left+16, top))

	r.title.Resize(fyne.NewSize(size.Width-left*2, 28))
	r.title.Move(fyne.NewPos(left+16, top+42))
	r.desc.Resize(fyne.NewSize(size.Width-left*2, 20))
	r.desc.Move(fyne.NewPos(left+16, top+78))
}

func (r *demoSlideRenderer) Refresh() { r.sync() }

func (r *demoSlideRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.bar, r.num, r.title, r.desc}
}

func (r *demoSlideRenderer) Destroy() {}

// buildExtra 是「引导与媒体」组件页：ColorPicker / Calendar / Carousel / Anchor / Image / FloatButton / Tour。
func buildExtra(a *App) fyne.CanvasObject {
	value := color.NRGBA{R: 0, G: 122, B: 255, A: 255}
	picker := fyneui.NewColorPicker(fyneui.ColorPickerConfig{
		Value:      value,
		AllowClear: true,
		OnChanged:  func(color.Color) {},
	})
	pickerEmpty := fyneui.NewColorPicker(fyneui.ColorPickerConfig{
		Placeholder: "选择主题色",
		AllowClear:  true,
		OnChanged:   func(color.Color) {},
	})
	a.colorPickerDemo = picker
	colorBox := fyneui.Col(12,
		fyneui.Row(14, picker, fyneui.Text("初始：系统蓝 #007AFF", fyneui.TextSecondary)),
		fyneui.Row(14, pickerEmpty, fyneui.Text("未选择态", fyneui.TextSecondary)),
		fyneui.Text("点击触发框打开面板；支持 16 色预设、十六进制输入与右侧 × 清空。", fyneui.TextSecondary),
	)

	cal := fyneui.NewCalendar(fyneui.CalendarConfig{
		Value: time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local),
		DisabledDate: func(d time.Time) bool {
			wd := d.Weekday()
			return wd == time.Saturday || wd == time.Sunday
		},
		OnChanged: func(time.Time) {},
	})
	a.calendarDemo = cal
	calBox := fyneui.Row(20, cal, fyneui.Col(10,
		fyneui.Text("2026 年 12 月", fyneui.TextDefault),
		fyneui.Text("周一开头 · 6 行网格", fyneui.TextSecondary),
		fyneui.Text("周末日期不可选（置灰）", fyneui.TextSecondary),
		fyneui.Text("蓝底为选中，蓝描边为今天", fyneui.TextSecondary),
		fyneui.Text("点击「今天」回到当前月份", fyneui.TextSecondary),
	))

	carousel := fyneui.NewCarousel(fyneui.CarouselConfig{
		Items: []fyne.CanvasObject{
			newDemoSlide("01", "MES 工单看板", "工单进度、领料状态与异常提醒集中呈现"),
			newDemoSlide("02", "EAM 设备点检", "按班组排程点检，异常自动生成维修单"),
			newDemoSlide("03", "质量追溯", "从原料批次到成品条码的完整链路"),
		},
		Width:     820,
		Height:    260,
		OnChanged: func(int) {},
	})
	a.carouselDemo = carousel
	carouselBox := fyneui.Col(10,
		carousel,
		fyneui.Text("支持左右箭头、底部指示点、循环切换与可选自动播放（SetAutoplay）。", fyneui.TextSecondary),
	)

	anchor := fyneui.NewAnchor(fyneui.AnchorConfig{
		Items: []fyneui.AnchorItem{
			{Key: "overview", Title: "概览"},
			{Key: "install", Title: "安装"},
			{Key: "usage", Title: "快速开始"},
			{Key: "theme", Title: "主题定制"},
			{Key: "api", Title: "API 参考"},
		},
		Width:    200,
		OnSelect: func(string) {},
		OnChange: func(string) {},
	})
	a.anchorDemo = anchor
	anchorBox := fyneui.Col(10,
		anchor,
		fyneui.Text("左侧细轨 + 系统蓝指示条；点击切换并回调 OnSelect / OnChange。", fyneui.TextSecondary),
	)

	img := fyneui.NewImage(fyneui.ImageConfig{
		Resource: demoCoverResource(),
		Width:    360,
		Height:   200,
		Alt:      "项目工作台预览",
	})
	a.imageDemo = img
	imageBox := fyneui.Col(10,
		img,
		fyneui.Text("点击图片打开全屏预览；支持 Resource / File / image.Image、占位与 Fit 模式。", fyneui.TextSecondary),
	)

	floatPrimary := fyneui.NewFloatButton(fyneui.FloatButtonConfig{
		Icon: fyneui.IconArrowUp, Type: fyneui.FloatPrimary, Badge: "3", OnTapped: func() {},
	})
	floatDefault := fyneui.NewFloatButton(fyneui.FloatButtonConfig{
		Icon: fyneui.IconPlus, Type: fyneui.FloatDefault, OnTapped: func() {},
	})
	floatPill := fyneui.NewFloatButton(fyneui.FloatButtonConfig{
		Icon: fyneui.IconMessage, Text: "帮助", Type: fyneui.FloatPrimary, OnTapped: func() {},
	})
	floatDot := fyneui.NewFloatButton(fyneui.FloatButtonConfig{
		Icon: fyneui.IconBell, Type: fyneui.FloatDefault, Dot: true, OnTapped: func() {},
	})
	floatDisabled := fyneui.NewFloatButton(fyneui.FloatButtonConfig{
		Icon: fyneui.IconPlus, Type: fyneui.FloatPrimary, Disabled: true,
	})
	floatBox := fyneui.Col(12,
		fyneui.Row(16, floatPrimary, floatDefault, floatPill, floatDot, floatDisabled),
		fyneui.Text("圆形 / 胶囊；支持角标文字、红点、悬停与禁用态。", fyneui.TextSecondary),
		fyneui.Text("实际使用时通过容器叠放在内容区域右下角。", fyneui.TextSecondary),
	)

	target1 := fyneui.NewButton(fyneui.ButtonConfig{Text: "新建任务", Type: fyneui.ButtonPrimary, Size: fyneui.SizeSmall})
	target2 := fyneui.NewButton(fyneui.ButtonConfig{Text: "导出报表", Type: fyneui.ButtonDefault, Size: fyneui.SizeSmall})
	tour := fyneui.NewTour(fyneui.TourConfig{
		Steps: []fyneui.TourStep{
			{Title: "新建任务", Description: "点击这里新建任务，设置负责人和截止日期。", Target: target1},
			{Title: "导出报表", Description: "筛选完成后导出当前视图，便于周会汇报。", Target: target2},
		},
		OnFinish: func() {},
		OnClose:  func() {},
	})
	a.tourDemo = tour
	tourStart := fyneui.NewButton(fyneui.ButtonConfig{
		Text: "开始引导", Type: fyneui.ButtonPrimary, Size: fyneui.SizeSmall,
		OnTapped: func() { tour.Open() },
	})
	tourBox := fyneui.Col(12,
		fyneui.Row(10, tourStart, target1, target2),
		fyneui.Text("点击「开始引导」：气泡锚定目标控件，显示步骤进度。", fyneui.TextSecondary),
		fyneui.Text("提供上一步 / 下一步 / 完成与关闭回调。", fyneui.TextSecondary),
	)

	return pageFrame("引导与媒体", "颜色选择、日历、走马灯、锚点、图片预览、悬浮按钮与漫游引导：延续 Reims 令牌与 4px 栅格。",
		fyneui.Grid(2, 16,
			section("颜色选择 ColorPicker", "预设 / 十六进制 / 清空", colorBox),
			section("日历 Calendar", "周一开头 / 禁用日期", calBox),
		),
		section("走马灯 Carousel", "箭头 / 指示点 / 循环切换", carouselBox),
		fyneui.Grid(2, 16,
			section("锚点 Anchor", "纵向导航 / 当前指示", anchorBox),
			section("图片 Image", "占位 / 预览 / Fit", imageBox),
		),
		fyneui.Grid(2, 16,
			section("悬浮按钮 FloatButton", "圆形 / 胶囊 / 角标", floatBox),
			section("漫游引导 Tour", "目标锚定 / 步骤进度", tourBox),
		),
	)
}
