package fyneui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func TestTabPillTextCentered(t *testing.T) {
	tabs := NewTabs(TabsConfig{
		Type:  TabPill,
		Items: []TabItem{{Label: "全部"}, {Label: "我负责的"}, {Label: "有风险"}},
	})
	_ = test.WidgetRenderer(tabs)
	tabs.Resize(fyne.NewSize(360, 30))
	_ = test.NewWindow(tabs).Canvas().Capture()
	if len(tabs.header.cells) == 0 {
		t.Fatal("应创建页签单元格")
	}
	for _, c := range tabs.header.cells {
		if c.typ != TabPill {
			continue
		}
		if c.text.Alignment != fyne.TextAlignCenter {
			t.Fatalf("胶囊页签 %q 文字应居中，实际 %v", c.label, c.text.Alignment)
		}
		if c.text.Position().X != 0 || c.text.Size().Width != c.Size().Width {
			t.Fatalf("胶囊页签 %q 文字区域应与胶囊同宽，text x=%v w=%v cell w=%v", c.label, c.text.Position().X, c.text.Size().Width, c.Size().Width)
		}
	}
}

func TestTabLineTextAndInkCentered(t *testing.T) {
	tabs := NewTabs(TabsConfig{
		Type:   TabLine,
		Active: "members",
		Items:  []TabItem{{Key: "detail", Label: "项目详情"}, {Key: "members", Label: "成员"}, {Key: "log", Label: "活动日志"}},
	})
	_ = test.WidgetRenderer(tabs)
	tabs.Resize(fyne.NewSize(360, 36))
	_ = test.NewWindow(tabs).Canvas().Capture()
	if len(tabs.header.cells) == 0 {
		t.Fatal("应创建页签单元格")
	}
	for _, c := range tabs.header.cells {
		if c.text.Alignment != fyne.TextAlignCenter {
			t.Fatalf("下划线页签 %q 文字应居中，实际 %v", c.label, c.text.Alignment)
		}
		if !c.active {
			continue
		}
		lw := measure(c.label, uikit.FS13, true).Width
		if c.line.Size().Width != lw {
			t.Fatalf("下划线宽度应等于文字宽度 %v，实际 %v", lw, c.line.Size().Width)
		}
		wantX := (c.Size().Width - lw) / 2
		if c.line.Position().X != wantX {
			t.Fatalf("下划线应相对页签居中，期望 x=%v，实际 %v", wantX, c.line.Position().X)
		}
	}
}
