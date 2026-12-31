package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fyneTheme "fyne.io/fyne/v2/theme"
)

// bareEntryTheme 让内嵌的 Fyne Entry 不再绘制自己的输入框底色。
// Reims 深色主题的 InputBg 是半透明黑色；若外层自绘输入框与 Entry 各画一层，
// 就会叠出明显的“框中框”。组件统一由外层绘制背景与描边，Entry 只负责文本、
// 光标、选择与滚动。
type bareEntryTheme struct{}

func currentAppTheme() fyne.Theme {
	if app := fyne.CurrentApp(); app != nil && app.Settings() != nil {
		if th := app.Settings().Theme(); th != nil {
			return th
		}
	}
	return fyneTheme.DefaultTheme()
}

func (bareEntryTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == fyneTheme.ColorNameInputBackground || name == fyneTheme.ColorNameInputBorder {
		return color.Transparent
	}
	return currentAppTheme().Color(name, variant)
}

func (bareEntryTheme) Font(style fyne.TextStyle) fyne.Resource {
	return currentAppTheme().Font(style)
}

func (bareEntryTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return currentAppTheme().Icon(name)
}

func (bareEntryTheme) Size(name fyne.ThemeSizeName) float32 {
	return currentAppTheme().Size(name)
}

// wrapBareEntry 用主题覆盖包住内嵌 Entry，避免与外层自绘输入框叠色。
func wrapBareEntry(obj fyne.CanvasObject) *container.ThemeOverride {
	return container.NewThemeOverride(obj, bareEntryTheme{})
}
