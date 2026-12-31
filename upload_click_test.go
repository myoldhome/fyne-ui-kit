package fyneui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

func TestUploadRemoveIconCanvasClick(t *testing.T) {
	u := NewUpload(UploadConfig{MaxCount: 5, MaxSizeMB: 10})
	w := test.NewWindow(container.NewVBox(u))
	w.Resize(fyne.NewSize(640, 320))
	defer w.Close()
	_ = w.Canvas().Capture()
	u.AddFile("a.txt", 512)
	_ = w.Canvas().Capture()
	if len(u.render.rows) != 1 {
		t.Fatalf("应有 1 行，实际 %d", len(u.render.rows))
	}
	icon := u.render.rows[0].remove
	if icon == nil || !icon.active {
		t.Fatalf("已完成行应显示移除图标：%+v", icon)
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(icon)
	sz := icon.Size()
	test.TapCanvas(w.Canvas(), fyne.NewPos(pos.X+sz.Width/2, pos.Y+sz.Height/2))
	if len(u.Files()) != 0 {
		t.Fatalf("点击移除图标后文件应清空，实际 %d", len(u.Files()))
	}
}
