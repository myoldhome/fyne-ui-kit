package fyneui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestFloatButtonInteractions(t *testing.T) {
	tapped := 0
	b := NewFloatButton(FloatButtonConfig{
		Icon:     IconArrowUp,
		Type:     FloatPrimary,
		Badge:    "3",
		OnTapped: func() { tapped++ },
	})
	ms := b.MinSize()
	if ms.Width != 44 || ms.Height != 44 {
		t.Fatalf("圆形悬浮按钮默认应为 44×44，实际 %v", ms)
	}
	w := test.NewWindow(container.NewCenter(b))
	w.Resize(fyne.NewSize(160, 120))
	_ = w.Canvas().Capture()
	b.Tapped(nil)
	if tapped != 1 {
		t.Fatalf("点击应触发一次回调，实际 %d", tapped)
	}
	b.SetBadge("")
	b.SetText("帮助")
	ms2 := b.MinSize()
	if ms2.Width <= ms.Width || ms2.Height != 44 {
		t.Fatalf("胶囊按钮宽度应增加且高度保持 44，实际 %v", ms2)
	}
	if ms2.Width > 120 {
		t.Fatalf("短文字胶囊按钮不应过宽，实际 %v", ms2.Width)
	}
	_ = w.Canvas().Capture()
	b.MouseIn(&desktop.MouseEvent{})
	b.MouseDown(&desktop.MouseEvent{})
	_ = w.Canvas().Capture()
	b.MouseUp(&desktop.MouseEvent{})
	b.MouseOut()
	if b.Cursor() != desktop.PointerCursor {
		t.Fatal("启用态应为手型光标")
	}
	b.SetDisabled(true)
	b.Tapped(nil)
	if tapped != 1 {
		t.Fatal("禁用后点击不应触发回调")
	}
	if b.Cursor() != desktop.DefaultCursor {
		t.Fatal("禁用态应为默认光标")
	}
	b2 := NewFloatButton(FloatButtonConfig{Text: "回到顶部"})
	if b2.MinSize().Height != 44 || b2.MinSize().Width < 60 {
		t.Fatalf("纯文字胶囊尺寸异常：%v", b2.MinSize())
	}
	_ = w.Canvas().Capture()
	w.Close()
}

func TestAnchorSelectionAndItems(t *testing.T) {
	var picked, changed []string
	a := NewAnchor(AnchorConfig{
		Items: []AnchorItem{
			{Key: "base", Title: "基础"},
			{Key: "props", Title: "属性"},
			{Key: "events", Title: "事件"},
		},
		OnSelect: func(k string) { picked = append(picked, k) },
		OnChange: func(k string) { changed = append(changed, k) },
	})
	if a.Active() != "base" {
		t.Fatalf("默认应激活第一项，实际 %q", a.Active())
	}
	w := test.NewWindow(container.NewCenter(a))
	w.Resize(fyne.NewSize(240, 160))
	_ = w.Canvas().Capture()
	a.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(20, anchorRowH+4)}})
	_ = w.Canvas().Capture()
	a.MouseOut()
	// 点击第二项（y 落在第 2 行）。
	a.Tapped(&fyne.PointEvent{Position: fyne.NewPos(30, anchorRowH+6)})
	if a.Active() != "props" || len(picked) != 1 || picked[0] != "props" || len(changed) != 1 {
		t.Fatalf("点击第二项异常：active=%q picked=%v changed=%v", a.Active(), picked, changed)
	}
	// 再次点击同一项：不触发 OnChange，但仍触发 OnSelect。
	a.Tapped(&fyne.PointEvent{Position: fyne.NewPos(30, anchorRowH+6)})
	if len(picked) != 2 || len(changed) != 1 {
		t.Fatalf("重复点击不应触发 OnChange：picked=%d changed=%d", len(picked), len(changed))
	}
	a.SetActive("events")
	if a.Active() != "events" || len(changed) != 2 || changed[1] != "events" {
		t.Fatalf("SetActive 异常：active=%q changed=%v", a.Active(), changed)
	}
	a.SetActive("missing")
	if a.Active() != "events" {
		t.Fatal("SetActive 未知 key 应忽略")
	}
	a.Tapped(&fyne.PointEvent{Position: fyne.NewPos(30, -2)})
	a.Tapped(&fyne.PointEvent{Position: fyne.NewPos(30, 500)})
	a.SetItems([]AnchorItem{{Key: "new1", Title: "新项一"}, {Key: "new2", Title: "新项二"}})
	if a.Active() != "new1" {
		t.Fatalf("SetItems 后激活项不存在应回退第一项，实际 %q", a.Active())
	}
	_ = w.Canvas().Capture()
	w.Close()
}

func TestColorPickerHelpers(t *testing.T) {
	cases := []struct {
		in  string
		hex string
		ok  bool
	}{
		{"#fff", "#FFFFFF", true},
		{"007AFF", "#007AFF", true},
		{" #0a84ff ", "#0A84FF", true},
		{"#11223344", "#112233", true},
		{"#12", "", false},
		{"#GGGGGG", "", false},
		{"", "", false},
	}
	for _, tc := range cases {
		col, ok := parseHexColor(tc.in)
		if ok != tc.ok {
			t.Fatalf("parseHexColor(%q) ok=%v want %v", tc.in, ok, tc.ok)
		}
		if ok && colorHex(col) != tc.hex {
			t.Fatalf("parseHexColor(%q)=%s want %s", tc.in, colorHex(col), tc.hex)
		}
	}
	c1 := color.NRGBA{R: 0, G: 122, B: 255, A: 255}
	c2 := color.RGBA{R: 0, G: 122, B: 255, A: 255}
	if !colorsEqual(c1, c2) {
		t.Fatal("不同模型同色应判等")
	}
	if colorsEqual(c1, nil) || !colorsEqual(nil, nil) {
		t.Fatal("nil 颜色判等异常")
	}
}

func TestColorPickerFlow(t *testing.T) {
	var got []color.Color
	p := NewColorPicker(ColorPickerConfig{
		Value:      color.NRGBA{R: 0, G: 122, B: 255, A: 255},
		AllowClear: true,
		OnChanged:  func(c color.Color) { got = append(got, c) },
	})
	if colorHex(p.Value()) != "#007AFF" {
		t.Fatalf("初始值异常：%s", colorHex(p.Value()))
	}
	if p.MinSize().Height != 32 {
		t.Fatalf("触发框高度应为 32，实际 %v", p.MinSize().Height)
	}
	w := test.NewWindow(container.NewCenter(p))
	w.Resize(fyne.NewSize(320, 220))
	_ = w.Canvas().Capture()
	p.Open()
	if !p.PopupOpen() {
		t.Fatal("Open 后弹层应打开")
	}
	if len(p.swatch) != 16 {
		t.Fatalf("默认色板应为 16 色，实际 %d", len(p.swatch))
	}
	_ = w.Canvas().Capture()
	// 点击第 3 个预设色块（与初始蓝色不同）。
	first := p.swatch[2].col
	p.swatch[2].Tapped(nil)
	if !colorsEqual(p.Value(), first) || len(got) != 1 {
		t.Fatalf("点击色块应更新值并回调：value=%s got=%d", colorHex(p.Value()), len(got))
	}
	// 输入十六进制并应用。
	p.hex.SetText("#FF0000")
	p.applyHex(p.hex.Text())
	if colorHex(p.Value()) != "#FF0000" || len(got) != 2 {
		t.Fatalf("应用 #FF0000 异常：%s got=%d", colorHex(p.Value()), len(got))
	}
	// 非法值不改变颜色。
	p.applyHex("not-a-color")
	if colorHex(p.Value()) != "#FF0000" || len(got) != 2 {
		t.Fatal("非法 hex 不应改变颜色")
	}
	_ = w.Canvas().Capture()
	// 点击触发框右侧清除区。
	p.Tapped(&fyne.PointEvent{Position: fyne.NewPos(p.Size().Width-6, 12)})
	if p.Value() != nil || len(got) != 3 || got[2] != nil {
		t.Fatalf("清除应回传 nil，value=%v got=%v", p.Value(), got)
	}
	p.Close()
	if p.PopupOpen() {
		t.Fatal("Close 后弹层应关闭")
	}
	// 禁用后不能打开。
	p.SetDisabled(true)
	p.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 10)})
	if p.PopupOpen() {
		t.Fatal("禁用态不应打开弹层")
	}
	_ = w.Canvas().Capture()
	w.Close()
}

func TestCalendarSelectionAndNavigation(t *testing.T) {
	fixed := time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)
	var got []time.Time
	cal := NewCalendar(CalendarConfig{
		Value: fixed,
		OnChanged: func(d time.Time) {
			got = append(got, d)
		},
		DisabledDate: func(d time.Time) bool { return d.Day() == 15 },
	})
	if cal.Value().Year() != 2026 || cal.Value().Month() != time.December || cal.Value().Day() != 10 {
		t.Fatalf("初始日期异常：%v", cal.Value())
	}
	if cal.MinSize().Width != 276 || cal.MinSize().Height != 308 {
		t.Fatalf("日历尺寸应为 276×308，实际 %v", cal.MinSize())
	}
	w := test.NewWindow(container.NewCenter(cal))
	w.Resize(fyne.NewSize(360, 380))
	_ = w.Canvas().Capture()
	// 计算 2026-12-12 所在格并点击。
	days := cal.visibleDays()
	target := time.Date(2026, 12, 12, 0, 0, 0, 0, time.Local)
	idx := -1
	for i, d := range days {
		if sameDay(d, target) {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("未找到 2026-12-12 日期格")
	}
	cellPos := func(i int) fyne.Position {
		col := i % calendarCols
		row := i / calendarCols
		return fyne.NewPos(calendarPad+float32(col)*calendarCellW+calendarCellW/2,
			calendarPad+calendarHeaderH+calendarWeekH+float32(row)*calendarCellH+calendarCellH/2)
	}
	cal.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: cellPos(idx)}})
	_ = w.Canvas().Capture()
	cal.Tapped(&fyne.PointEvent{Position: cellPos(idx)})
	if cal.Value().Day() != 12 || len(got) != 1 || got[0].Day() != 12 {
		t.Fatalf("点击 12 日异常：value=%v got=%v", cal.Value(), got)
	}
	// 禁用日 15 号不可选。
	disIdx := -1
	for i, d := range days {
		if d.Day() == 15 && d.Month() == time.December {
			disIdx = i
		}
	}
	cal.Tapped(&fyne.PointEvent{Position: cellPos(disIdx)})
	if cal.Value().Day() != 12 || len(got) != 1 {
		t.Fatal("禁用日期不应被选中")
	}
	cal.NextMonth()
	if cal.Month().Month() != time.January || cal.Month().Year() != 2027 {
		t.Fatalf("下一月应为 2027-01，实际 %v", cal.Month())
	}
	cal.PrevMonth()
	cal.PrevMonth()
	if cal.Month().Month() != time.November || cal.Month().Year() != 2026 {
		t.Fatalf("上一月应为 2026-11，实际 %v", cal.Month())
	}
	cal.GoToday()
	now := time.Now()
	if cal.Month().Month() != now.Month() || cal.Value().Day() != now.Day() {
		t.Fatalf("GoToday 应回到今天并选中：month=%v value=%v", cal.Month(), cal.Value())
	}
	cal.SetValue(time.Time{})
	if !cal.Value().IsZero() {
		t.Fatal("SetValue 零值应清空")
	}
	cal.SetValue(fixed)
	cal.SetDisabledDate(func(d time.Time) bool { return true })
	before := cal.Value()
	cal.GoToday()
	if !sameDay(cal.Value(), before) {
		t.Fatal("今天被禁用时 GoToday 不应选中")
	}
	_ = w.Canvas().Capture()
	w.Close()
}

func TestCalendarCanvasClicks(t *testing.T) {
	fixed := time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)
	cal := NewCalendar(CalendarConfig{Value: fixed})
	w := test.NewWindow(container.NewCenter(cal))
	defer w.Close()
	w.Resize(fyne.NewSize(360, 380))
	_ = w.Canvas().Capture()

	pos := cal.Position()
	tapLocal := func(local fyne.Position) {
		test.TapCanvas(w.Canvas(), fyne.NewPos(pos.X+local.X, pos.Y+local.Y))
	}
	tapChild := func(obj fyne.CanvasObject) {
		cp := obj.Position()
		cs := obj.Size()
		tapLocal(fyne.NewPos(cp.X+cs.Width/2, cp.Y+cs.Height/2))
	}

	// 点击日期格 12 日
	days := cal.visibleDays()
	idx := -1
	for i, d := range days {
		if d.Day() == 12 && d.Month() == time.December {
			idx = i
			break
		}
	}
	col := idx % calendarCols
	row := idx / calendarCols
	tapLocal(fyne.NewPos(calendarPad+float32(col)*calendarCellW+calendarCellW/2,
		calendarPad+calendarHeaderH+calendarWeekH+float32(row)*calendarCellH+calendarCellH/2))
	if cal.Value().Day() != 12 {
		t.Fatalf("画布点击 12 日未生效，value=%v", cal.Value())
	}

	// 点击上一月 / 下一月 / 今天
	month := cal.Month()
	tapChild(cal.render.next)
	if !cal.Month().Equal(month.AddDate(0, 1, 0)) {
		t.Fatalf("点击下一月未生效：month=%v", cal.Month())
	}
	tapChild(cal.render.prev)
	if !cal.Month().Equal(month) {
		t.Fatalf("点击上一月未生效：month=%v", cal.Month())
	}
	tapChild(cal.render.today)
	now := time.Now()
	if cal.Month().Month() != now.Month() || cal.Value().Day() != now.Day() {
		t.Fatalf("点击今天未生效：month=%v value=%v", cal.Month(), cal.Value())
	}
}

func TestCarouselNavigationAndItems(t *testing.T) {
	labels := []fyne.CanvasObject{
		widget.NewLabel("第一张"), widget.NewLabel("第二张"), widget.NewLabel("第三张"),
	}
	var changed []int
	c := NewCarousel(CarouselConfig{
		Items: labels, Width: 400, Height: 200,
		OnChanged: func(i int) { changed = append(changed, i) },
	})
	if c.Len() != 3 || c.CurrentIndex() != 0 {
		t.Fatalf("初始状态异常：len=%d idx=%d", c.Len(), c.CurrentIndex())
	}
	if ms := c.MinSize(); ms.Width != 400 || ms.Height != 200 {
		t.Fatalf("轮播尺寸应为 400×200，实际 %v", ms)
	}
	w := test.NewWindow(container.NewCenter(c))
	w.Resize(fyne.NewSize(480, 280))
	_ = w.Canvas().Capture()
	if labels[0].Visible() == false || labels[1].Visible() || labels[2].Visible() {
		t.Fatal("初始应仅显示第 1 项")
	}
	c.Next()
	if c.CurrentIndex() != 1 || labels[0].Visible() || !labels[1].Visible() {
		t.Fatalf("Next 应切到第 2 项：idx=%d", c.CurrentIndex())
	}
	c.Prev()
	c.Prev()
	if c.CurrentIndex() != 2 {
		t.Fatalf("Prev 越界应回绕到 2，实际 %d", c.CurrentIndex())
	}
	c.SetIndex(4)
	if c.CurrentIndex() != 1 {
		t.Fatalf("SetIndex(4) 应回绕到 1，实际 %d", c.CurrentIndex())
	}
	if len(changed) != 4 {
		t.Fatalf("OnChanged 应触发 4 次，实际 %v", changed)
	}
	c.SetIndex(1)
	if len(changed) != 4 {
		t.Fatal("相同下标不应触发 OnChanged")
	}
	c.dots.Tapped(&fyne.PointEvent{Position: fyne.NewPos(c.dots.Size().Width-2, 8)})
	if c.CurrentIndex() != 2 {
		t.Fatalf("点击末尾指示点应切到最后一项，实际 %d", c.CurrentIndex())
	}
	_ = w.Canvas().Capture()
	c.SetItems([]fyne.CanvasObject{widget.NewLabel("新一"), widget.NewLabel("新二")})
	if c.Len() != 2 || c.CurrentIndex() != 0 {
		t.Fatalf("SetItems 应重置到 2 项/第 1 项，实际 len=%d idx=%d", c.Len(), c.CurrentIndex())
	}
	c2 := NewCarousel(CarouselConfig{Items: labels[:2], HideArrows: true, HideIndicators: true})
	if c2.prev.Visible() || c2.next.Visible() || c2.dots.Visible() {
		t.Fatal("HideArrows/HideIndicators 应隐藏对应控件")
	}
	_ = w.Canvas().Capture()
	w.Close()
}

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 0, G: 122, B: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImagePlaceholderResourceAndPreview(t *testing.T) {
	img := NewImage(ImageConfig{Alt: "项目封面", Width: 200, Height: 120})
	if ms := img.MinSize(); ms.Width != 200 || ms.Height != 120 {
		t.Fatalf("图片尺寸应为 200×120，实际 %v", ms)
	}
	w := test.NewWindow(container.NewCenter(img))
	w.Resize(fyne.NewSize(320, 220))
	_ = w.Canvas().Capture()
	// 无图点击打开预览应无效。
	img.OpenPreview()
	if img.PreviewOpen() {
		t.Fatal("无图时不应打开预览")
	}
	pngBytes := tinyPNG(t)
	res := fyne.NewStaticResource("cover.png", pngBytes)
	img.SetResource(res)
	_ = w.Canvas().Capture()
	img.OpenPreview()
	if !img.PreviewOpen() {
		t.Fatal("有图时 OpenPreview 应打开预览")
	}
	_ = w.Canvas().Capture()
	img.ClosePreview()
	if img.PreviewOpen() {
		t.Fatal("ClosePreview 后应关闭")
	}
	// 自定义点击回调优先于默认预览。
	clicked := 0
	img.SetOnTapped(func() { clicked++ })
	img.Tapped(nil)
	if clicked != 1 || img.PreviewOpen() {
		t.Fatalf("自定义 OnTapped 应优先：clicked=%d preview=%v", clicked, img.PreviewOpen())
	}
	img.SetOnTapped(nil)
	img.SetFit(ImageFitCover)
	if img.cfg.Fit != ImageFitCover {
		t.Fatal("SetFit 未生效")
	}
	// 传入已解码图像。
	raw := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	img.SetImage(raw)
	if img.cfg.Image != raw || img.cfg.Resource != nil {
		t.Fatal("SetImage 应替换图像来源")
	}
	// 本地文件路径。
	tmp := t.TempDir() + "/cover.png"
	if err := os.WriteFile(tmp, pngBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	img.SetFile(tmp)
	if img.cfg.File != tmp {
		t.Fatal("SetFile 未生效")
	}
	_ = w.Canvas().Capture()
	img.SetSize(160, 90)
	if img.MinSize().Width != 160 || img.MinSize().Height != 90 {
		t.Fatalf("SetSize 未生效：%v", img.MinSize())
	}
	// DisablePreview 且无回调时不打开预览。
	img.SetOnTapped(nil)
	img2 := NewImage(ImageConfig{Resource: res, DisablePreview: true})
	w2 := test.NewWindow(container.NewCenter(img2))
	w2.Resize(fyne.NewSize(320, 220))
	_ = w2.Canvas().Capture()
	img2.Tapped(nil)
	if img2.PreviewOpen() {
		t.Fatal("DisablePreview 时点击不应打开预览")
	}
	w2.Close()
	w.Close()
}

func TestTourFlow(t *testing.T) {
	target1 := NewButton(ButtonConfig{Text: "新建任务", Type: ButtonPrimary})
	target2 := widget.NewLabel("项目列表")
	root := container.NewVBox(target1, target2)
	w := test.NewWindow(root)
	w.Resize(fyne.NewSize(520, 360))
	var changes []int
	finished, closed := 0, 0
	tour := NewTour(TourConfig{
		Steps: []TourStep{
			{Title: "第一步", Description: "点击这里新建任务，开始你的第一个项目。", Target: target1},
			{Title: "第二步", Description: "在这里查看项目列表。", Target: target2},
		},
		OnChange: func(i int) { changes = append(changes, i) },
		OnFinish: func() { finished++ },
		OnClose:  func() { closed++ },
	})
	if tour.Len() != 2 || tour.Current() != 0 {
		t.Fatalf("Tour 初始状态异常：len=%d cur=%d", tour.Len(), tour.Current())
	}
	tour.Open()
	if !tour.PopupOpen() || tour.Current() != 0 {
		t.Fatal("Open 后应显示第 1 步")
	}
	if len(changes) != 1 || changes[0] != 0 {
		t.Fatalf("Open 应回调 OnChange(0)：%v", changes)
	}
	_ = w.Canvas().Capture()
	tour.Prev()
	if tour.Current() != 0 {
		t.Fatal("第一步 Prev 应忽略")
	}
	tour.Next()
	if tour.Current() != 1 || len(changes) != 2 || changes[1] != 1 {
		t.Fatalf("Next 应到第 2 步：cur=%d changes=%v", tour.Current(), changes)
	}
	_ = w.Canvas().Capture()
	tour.Next()
	if tour.PopupOpen() || finished != 1 || closed != 0 {
		t.Fatalf("最后一步 Next 应完成并关闭：open=%v finished=%d closed=%d", tour.PopupOpen(), finished, closed)
	}
	// 重新打开后主动关闭。
	tour.Open()
	tour.Close()
	if tour.PopupOpen() || closed != 1 || finished != 1 {
		t.Fatalf("手动 Close 应触发 OnClose：open=%v closed=%d finished=%d", tour.PopupOpen(), closed, finished)
	}
	// 目标为空时居中显示。
	tour.SetSteps([]TourStep{{Title: "居中步骤", Description: "没有锚点目标时居中显示。"}})
	tour.Open()
	if !tour.PopupOpen() {
		t.Fatal("无目标步骤也应能打开")
	}
	_ = w.Canvas().Capture()
	tour.Close()
	w.Close()
}
