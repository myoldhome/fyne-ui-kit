package main

import (
	"image/png"
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// TestNewPageRenders 在无窗口环境下构建并渲染示例页面，保证示例与公开 API 保持同步。
// 设置环境变量 EXAMPLE_SCREENSHOT=<绝对路径> 时会把渲染结果另存为 PNG，便于人工检查布局。
func TestNewPageRenders(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	w := test.NewWindow(newPage(app))
	w.Resize(fyne.NewSize(960, 680))
	defer w.Close()

	img := w.Canvas().Capture()
	if img == nil {
		t.Fatal("示例页面渲染失败")
	}
	if out := os.Getenv("EXAMPLE_SCREENSHOT"); out != "" {
		f, err := os.Create(out)
		if err != nil {
			t.Fatalf("创建截图文件失败：%v", err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("写入截图失败：%v", err)
		}
	}
}
