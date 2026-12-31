package fyneui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func TestProgressTextHasGapAfterBar(t *testing.T) {
	p := NewProgress(ProgressConfig{Value: 62, ShowText: true, Height: 4})
	_ = test.WidgetRenderer(p)
	p.render.Layout(fyne.NewSize(240, 20))
	trackRight := p.render.track.Position().X + p.render.track.Size().Width
	labelLeft := p.render.txt.Position().X
	if gap := labelLeft - trackRight; gap != uikit.Spacing2 {
		t.Fatalf("百分比文字与进度条之间应留出 %v 间隔，实际 %v（轨道右 %v，文字左 %v）", uikit.Spacing2, gap, trackRight, labelLeft)
	}
	// 预留区右边缘应与组件右边缘对齐
	if right := p.render.txt.Position().X + p.render.txt.Size().Width; right != 240 {
		t.Fatalf("百分比文字应右对齐到容器右边缘 240，实际 %v", right)
	}
}
