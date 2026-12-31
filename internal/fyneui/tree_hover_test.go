package fyneui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
)

// 悬停切换只应原地更新行背景与箭头，不能重建整棵可见行的对象，
// 否则鼠标划过多行时会反复分配纹理并造成卡顿。
func TestTreeHoverUpdatesInPlace(t *testing.T) {
	tr := NewTree(TreeConfig{
		Checkable:        true,
		DefaultExpandAll: true,
		Nodes: []TreeNode{
			{Key: "a", Title: "A", Children: []TreeNode{
				{Key: "a1", Title: "A1"},
				{Key: "a2", Title: "A2"},
			}},
			{Key: "b", Title: "B"},
		},
	})
	tr.Resize(fyne.NewSize(320, 160))
	_ = tr.CreateRenderer().(*treeRenderer)
	r := tr.render
	if r == nil || len(r.objects) == 0 {
		t.Fatal("Tree 渲染器未初始化")
	}
	before := append([]fyne.CanvasObject(nil), r.objects...)
	bg1 := r.bgs[1]

	tr.updateHover(fyne.NewPos(120, treeRowH*1.5))
	if len(r.objects) != len(before) {
		t.Fatalf("悬停不应重建行对象，对象数 %d → %d", len(before), len(r.objects))
	}
	for i := range before {
		if r.objects[i] != before[i] {
			t.Fatalf("悬停不应替换第 %d 个行对象", i)
		}
	}
	if r.bgs[1] != bg1 {
		t.Fatal("悬停应复用原背景对象")
	}
	if got, want := r.bgs[1].FillColor, paletteOfWidget(tr).Hover; got != want {
		t.Fatalf("悬停行背景 = %v，期望 %v", got, want)
	}

	tr.MouseOut()
	if got := r.bgs[1].FillColor; got != color.Transparent {
		t.Fatalf("移出后悬停行背景应恢复透明，实际 %v", got)
	}
}
