package fyneui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// 主题切换后宿主只调用组合控件自身的 Refresh，组合控件必须把刷新传播给调用方传入的子项。
func TestCarouselRefreshPropagatesToChildren(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())

	first := NewCard(CardConfig{Title: "幻灯片 1", Content: widget.NewLabel("甲")})
	second := NewCard(CardConfig{Title: "幻灯片 2", Content: widget.NewLabel("乙")})
	c := NewCarousel(CarouselConfig{Items: []fyne.CanvasObject{first, second}, Width: 480, Height: 240})
	win := test.NewWindow(c)
	defer win.Close()
	win.Resize(fyne.NewSize(480, 240))
	_ = win.Canvas().Capture()

	if first.render == nil || second.render == nil {
		t.Fatal("幻灯片卡片未创建渲染器")
	}
	if first.render.bg.FillColor != uikit.TokenLight().Card {
		t.Fatalf("浅色主题下幻灯片卡片底色应为 TokenLight().Card，实际 %v", first.render.bg.FillColor)
	}

	app.Settings().SetTheme(uikit.Dark())
	c.Refresh()

	if c.render == nil || c.render.bg.FillColor != uikit.TokenDark().Surface1 {
		t.Fatalf("深色主题下走马灯底色应切换为 TokenDark().Surface1，实际 %v", c.render.bg.FillColor)
	}
	for i, card := range []*Card{first, second} {
		if card.render.bg.FillColor != uikit.TokenDark().Card {
			t.Fatalf("深色主题下第 %d 张幻灯片卡片底色应切换为 TokenDark().Card，实际 %v", i+1, card.render.bg.FillColor)
		}
		if card.render.title.Color != uikit.TokenDark().Text {
			t.Fatalf("深色主题下第 %d 张幻灯片标题颜色应切换为 TokenDark().Text，实际 %v", i+1, card.render.title.Color)
		}
	}
	if c.render == nil || c.render.owner.dots == nil || len(c.render.owner.dots.render.objs) == 0 {
		t.Fatal("走马灯指示点未渲染")
	}
	if got := c.render.owner.dots.render.objs[0].FillColor; got != uikit.TokenDark().Accent {
		t.Fatalf("深色主题下激活指示点应切换为 TokenDark().Accent，实际 %v", got)
	}
}

func TestSplitterRefreshPropagatesToPanels(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())

	first := NewCard(CardConfig{Title: "待排程任务", Content: widget.NewLabel("4 项")})
	second := NewCard(CardConfig{Title: "任务详情", Extra: "WO-1042", Content: widget.NewLabel("主控板")})
	s := NewSplitter(SplitterConfig{First: first, Second: second, MinFirst: 120, MinSecond: 120})
	win := test.NewWindow(s)
	defer win.Close()
	win.Resize(fyne.NewSize(640, 240))
	_ = win.Canvas().Capture()

	if first.render == nil || second.render == nil {
		t.Fatal("面板卡片未创建渲染器")
	}
	if first.render.bg.FillColor != uikit.TokenLight().Card {
		t.Fatalf("浅色主题下面板卡片底色应为 TokenLight().Card，实际 %v", first.render.bg.FillColor)
	}

	app.Settings().SetTheme(uikit.Dark())
	s.Refresh()

	for i, card := range []*Card{first, second} {
		if card.render.bg.FillColor != uikit.TokenDark().Card {
			t.Fatalf("深色主题下第 %d 个面板卡片底色应切换为 TokenDark().Card，实际 %v", i+1, card.render.bg.FillColor)
		}
		if card.render.title.Color != uikit.TokenDark().Text {
			t.Fatalf("深色主题下第 %d 个面板标题颜色应切换为 TokenDark().Text，实际 %v", i+1, card.render.title.Color)
		}
	}
	if s.render == nil || s.render.line.FillColor != uikit.TokenDark().Border {
		t.Fatalf("深色主题下分隔线应切换为 TokenDark().Border，实际 %v", s.render.line.FillColor)
	}
}
