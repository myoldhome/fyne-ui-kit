package fyneui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// popupSurface 给弹层内容加一层 MenuBg 圆角卡片底，避免透明内容直接透出页面。
func popupSurface(p uikit.Token, content fyne.CanvasObject) fyne.CanvasObject {
	bg := newRoundRect(p.MenuBg, p.Border, 1, uikit.RadiusLG)
	return container.NewStack(bg, content)
}
