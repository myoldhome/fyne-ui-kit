package fyneui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestInputFocusRingTracksCanvasFocus(t *testing.T) {
	in := NewInput(InputConfig{Placeholder: "任务名称"})
	w := test.NewWindow(in)
	defer w.Close()
	w.Resize(fyne.NewSize(320, 48))
	_ = w.Canvas().Capture()
	accent := paletteOfWidget(in).Accent

	if in.focused {
		t.Fatal("初始状态不应为聚焦")
	}
	w.Canvas().Focus(in.Entry())
	_ = w.Canvas().Capture()
	if !in.focused {
		t.Fatal("点击/聚焦输入框后 in.focused 应为 true")
	}
	if in.render.bg.StrokeColor != accent {
		t.Fatalf("聚焦后边框应为主题蓝，实际 %v", in.render.bg.StrokeColor)
	}
	w.Canvas().Unfocus()
	time.Sleep(20 * time.Millisecond)
	_ = w.Canvas().Capture()
	if in.focused {
		t.Fatal("失焦后 in.focused 应为 false")
	}
	if in.render.bg.StrokeColor == accent {
		t.Fatal("失焦后边框不应保持主题蓝")
	}
}

func TestSearchBoxFocusRingTracksCanvasFocus(t *testing.T) {
	s := NewSearchBox(SearchBoxConfig{Placeholder: "搜索"})
	w := test.NewWindow(s)
	defer w.Close()
	w.Resize(fyne.NewSize(260, 48))
	_ = w.Canvas().Capture()
	accent := paletteOfWidget(s).Accent
	w.Canvas().Focus(s.Entry())
	_ = w.Canvas().Capture()
	if !s.focused {
		t.Fatal("搜索框聚焦后 focused 应为 true")
	}
	if s.render.bg.StrokeColor != accent {
		t.Fatalf("搜索框聚焦后边框应为主题蓝，实际 %v", s.render.bg.StrokeColor)
	}
	w.Canvas().Unfocus()
	time.Sleep(20 * time.Millisecond)
	_ = w.Canvas().Capture()
	if s.focused {
		t.Fatal("搜索框失焦后 focused 应为 false")
	}
}

func TestInputClearActionItemVisibleAndClickable(t *testing.T) {
	in := NewInput(InputConfig{Text: "MES", AllowClear: true})
	w := test.NewWindow(in)
	defer w.Close()
	w.Resize(fyne.NewSize(320, 40))
	_ = w.Canvas().Capture()

	if in.clear == nil || !in.clear.active {
		t.Fatal("有内容时清除按钮应为激活状态")
	}
	if in.clear.render == nil || in.clear.render.img.Resource == nil {
		t.Fatal("清除按钮应作为 Entry ActionItem 真正渲染出来")
	}
	// 点击输入框最右侧的清除图标（通过画布命中，而不是直接调回调）。
	x := 12 + in.entry.Size().Width - in.clear.MinSize().Width + in.clear.MinSize().Width/2
	y := 2 + in.entry.Size().Height/2
	test.TapCanvas(w.Canvas(), fyne.NewPos(x, y))
	_ = w.Canvas().Capture()
	if in.Text() != "" {
		t.Fatalf("点击清除按钮后输入框应清空，实际为 %q", in.Text())
	}
	if in.clear.active || in.clear.render.img.Resource != nil || in.clear.render.img.Image != nil {
		t.Fatal("清空后清除图标应隐藏（Resource 与已解码 Image 都要清空）")
	}

	in.SetText("abc")
	_ = w.Canvas().Capture()
	if !in.clear.active || in.clear.render.img.Resource == nil {
		t.Fatal("重新输入内容后清除图标应恢复显示")
	}
}

func TestInputNumberStepperCanvasClicks(t *testing.T) {
	n := NewInputNumber(InputNumberConfig{Value: 5, Min: 0, Max: 10, Step: 2})
	w := test.NewWindow(n)
	defer w.Close()
	w.Resize(fyne.NewSize(220, 36))
	_ = w.Canvas().Capture()

	up := n.up.Position().Add(fyne.NewPos(n.up.Size().Width/2, n.up.Size().Height/2))
	test.TapCanvas(w.Canvas(), up)
	if n.Value() != 7 {
		t.Fatalf("点击步进上箭头后应为 7，实际 %v", n.Value())
	}
	down := n.down.Position().Add(fyne.NewPos(n.down.Size().Width/2, n.down.Size().Height/2))
	test.TapCanvas(w.Canvas(), down)
	if n.Value() != 5 {
		t.Fatalf("点击步进下箭头后应为 5，实际 %v", n.Value())
	}
}

func TestInputNumberFocusRingTracksCanvasFocus(t *testing.T) {
	n := NewInputNumber(InputNumberConfig{Value: 3})
	w := test.NewWindow(n)
	defer w.Close()
	w.Resize(fyne.NewSize(220, 48))
	_ = w.Canvas().Capture()
	accent := paletteOfWidget(n).Accent
	w.Canvas().Focus(n.entry)
	_ = w.Canvas().Capture()
	if !n.focused || n.render.bg.StrokeColor != accent {
		t.Fatalf("数字输入框聚焦后应显示主题蓝描边，focused=%v", n.focused)
	}
	w.Canvas().Unfocus()
	time.Sleep(20 * time.Millisecond)
	_ = w.Canvas().Capture()
	if n.focused {
		t.Fatal("数字输入框失焦后 focused 应为 false")
	}
}

func TestSelectReopensAfterDismiss(t *testing.T) {
	sel := NewSelect(SelectConfig{
		Options: []SelectOption{{Label: "林工", Value: "lin"}, {Label: "陈工", Value: "chen"}},
		Value:   "lin",
	})
	w := test.NewWindow(sel)
	defer w.Close()
	w.Resize(fyne.NewSize(300, 60))
	_ = w.Canvas().Capture()

	sel.Open()
	if !sel.PopupOpen() || sel.popup == nil {
		t.Fatal("首次点击应打开下拉菜单")
	}
	// 模拟用户点击菜单外部：Fyne PopUpMenu 通过 Dismiss -> OnDismiss 关闭。
	sel.popup.OnDismiss()
	if sel.PopupOpen() {
		t.Fatal("菜单关闭后 PopupOpen 应为 false")
	}
	// 关闭后第一次点击必须重新打开，而不是被当成再次点击而直接返回。
	sel.Tapped(nil)
	if !sel.PopupOpen() {
		t.Fatal("菜单关闭后再次点击应重新打开，而不是无响应")
	}
	sel.Close()

	// 即使浮层被外部直接 Hide（未经过 OnDismiss 回调），也不应残留失效引用。
	sel.Open()
	sel.popup.Hide()
	if sel.PopupOpen() {
		t.Fatal("浮层隐藏后 PopupOpen 应识别并清理残留引用")
	}
	sel.Tapped(nil)
	if !sel.PopupOpen() {
		t.Fatal("浮层被外部隐藏后再次点击应重新打开")
	}
	sel.Close()
}

func TestSelectPanelReopensAfterDismiss(t *testing.T) {
	sel := NewSelect(SelectConfig{
		Multiple: true,
		Options:  []SelectOption{{Label: "林工", Value: "lin"}, {Label: "陈工", Value: "chen"}},
	})
	w := test.NewWindow(sel)
	defer w.Close()
	w.Resize(fyne.NewSize(300, 60))
	_ = w.Canvas().Capture()

	sel.Open()
	if sel.drop == nil || !sel.PopupOpen() {
		t.Fatal("多选下拉应打开自绘面板")
	}
	sel.drop.Hide()
	if sel.PopupOpen() {
		t.Fatal("面板隐藏后 PopupOpen 应清理残留引用")
	}
	sel.Tapped(nil)
	if sel.drop == nil || !sel.PopupOpen() {
		t.Fatal("面板关闭后再次点击应重新打开")
	}
	sel.Close()
}

func TestSelectInModalOpensMenu(t *testing.T) {
	sel := NewSelect(SelectConfig{
		Options: []SelectOption{{Label: "官网改版 2.0", Value: "web"}, {Label: "数据平台迁移", Value: "data"}},
		Value:   "web",
	})
	host := NewOverlayHost(widget.NewLabel("页面"))
	w := test.NewWindow(host)
	defer w.Close()
	w.Resize(fyne.NewSize(900, 620))
	_ = w.Canvas().Capture()
	content := Col(12, NewInput(InputConfig{Placeholder: "任务名称"}), sel)
	host.ShowModal(ModalConfig{Title: "新建任务", Content: content, Width: 480})
	_ = w.Canvas().Capture()
	sel.Tapped(nil)
	if !sel.PopupOpen() {
		t.Fatal("弹窗内选择框点击后应打开下拉菜单")
	}
	sel.Close()
}

func TestDatePickerReopensAfterExternalDismiss(t *testing.T) {
	dp := NewDatePicker(DatePickerConfig{Placeholder: "选择日期"})
	w := test.NewWindow(dp)
	defer w.Close()
	w.Resize(fyne.NewSize(280, 60))
	_ = w.Canvas().Capture()

	dp.Open()
	if !dp.PopupOpen() || dp.popup == nil {
		t.Fatal("首次点击应打开日历弹层")
	}
	dp.popup.Hide()
	if dp.PopupOpen() {
		t.Fatal("日历被外部隐藏后 PopupOpen 应清理残留引用")
	}
	dp.Tapped(nil)
	if !dp.PopupOpen() {
		t.Fatal("日历关闭后再次点击应重新打开，而不是无响应")
	}
	dp.Close()
}
