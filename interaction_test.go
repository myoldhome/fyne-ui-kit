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
