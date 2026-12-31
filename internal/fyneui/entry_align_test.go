package fyneui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func assertVerticallyCentered(t *testing.T, name string, body fyne.CanvasObject, entryMin, totalH float32) {
	t.Helper()
	wantH := entryMin
	if wantH > totalH-4 {
		wantH = totalH - 4
	}
	wantY := (totalH - wantH) / 2
	if body.Size().Height != wantH || body.Position().Y != wantY {
		t.Fatalf("%s: Entry 应保持自然高度并垂直居中，期望 h=%v y=%v，实际 h=%v y=%v", name, wantH, wantY, body.Size().Height, body.Position().Y)
	}
}

func TestSingleLineEntriesVerticallyCentered(t *testing.T) {
	const h float32 = 32

	// SearchBox（树形搜索框使用 Height: 32）
	s := NewSearchBox(SearchBoxConfig{Placeholder: "搜索节点", Width: 300, Height: h})
	_ = test.WidgetRenderer(s)
	s.render.Layout(fyne.NewSize(300, h))
	assertVerticallyCentered(t, "SearchBox", s.body, s.entry.MinSize().Height, h)

	// Input
	in := NewInput(InputConfig{Placeholder: "请输入"})
	_ = test.WidgetRenderer(in)
	in.render.Layout(fyne.NewSize(240, h))
	assertVerticallyCentered(t, "Input", in.body, in.entry.MinSize().Height, h)

	// InputNumber
	num := NewInputNumber(InputNumberConfig{Value: 128})
	_ = test.WidgetRenderer(num)
	num.render.Layout(fyne.NewSize(200, h))
	assertVerticallyCentered(t, "InputNumber", num.body, num.entry.MinSize().Height, h)

	// 多行文本域保持填满内容区（顶部对齐）
	ta := NewInput(InputConfig{Multiline: true})
	_ = test.WidgetRenderer(ta)
	ta.render.Layout(fyne.NewSize(260, 92))
	if ta.body.Size().Height != 88 || ta.body.Position().Y != 2 {
		t.Fatalf("多行文本域应填满内容区，实际 h=%v y=%v", ta.body.Size().Height, ta.body.Position().Y)
	}
}
