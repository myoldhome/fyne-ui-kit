// Showcase 是 fyne-ui-kit 的桌面组件展示程序。
//
// 运行（Windows 需要 CGO 与 MinGW-w64 gcc）：
//
//	go run ./cmd/showcase
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	fyneTheme "fyne.io/fyne/v2/theme"

	"github.com/myoldhome/fyne-ui-kit/internal/showcase"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(uikit.Light())
	w := a.NewWindow("Fyne UI Kit · Reims 风格组件库")
	w.Resize(fyne.NewSize(1280, 800))
	sc := showcase.New(fyneTheme.VariantLight)
	w.SetContent(sc.Root())
	w.CenterOnScreen()
	w.ShowAndRun()
}
