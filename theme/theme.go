package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	fyneTheme "fyne.io/fyne/v2/theme"
)

// ReimsTheme 实现 fyne.Theme：把 Fyne 内置控件的语义色与尺寸换成 Reims 令牌。
// forced 非 nil 时忽略系统明暗，始终使用指定变体（用于演示页强制切换主题）。
type ReimsTheme struct {
	forced *fyne.ThemeVariant
}

var (
	_ fyne.Theme = (*ReimsTheme)(nil)
)

// New 返回跟随系统明暗的 Reims 主题。
func New() fyne.Theme { return &ReimsTheme{} }

// Light 返回强制浅色的 Reims 主题。
func Light() fyne.Theme {
	v := fyneTheme.VariantLight
	return &ReimsTheme{forced: &v}
}

// Dark 返回强制深色的 Reims 主题。
func Dark() fyne.Theme {
	v := fyneTheme.VariantDark
	return &ReimsTheme{forced: &v}
}

// Forced 返回强制指定变体的主题。
func Forced(v fyne.ThemeVariant) fyne.Theme { return &ReimsTheme{forced: &v} }

func (t *ReimsTheme) variant() fyne.ThemeVariant {
	if t.forced != nil {
		return *t.forced
	}
	if app := fyne.CurrentApp(); app != nil && app.Settings() != nil {
		return app.Settings().ThemeVariant()
	}
	return fyneTheme.VariantLight
}

// Token 返回当前生效的调色板。自定义控件通过它取 Reims 语义色。
func (t *ReimsTheme) Token() Token { return TokenFor(t.variant()) }

// Color 把 Fyne 控件请求的语义色映射到 Reims 令牌。
func (t *ReimsTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	p := t.Token()
	switch name {
	case fyneTheme.ColorNameBackground, fyneTheme.ColorNameHeaderBackground:
		return p.Canvas
	case fyneTheme.ColorNameForeground:
		return p.Text
	case fyneTheme.ColorNamePrimary, fyneTheme.ColorNameHyperlink:
		return p.Accent
	case fyneTheme.ColorNameForegroundOnPrimary:
		return p.AccentText
	case fyneTheme.ColorNameButton, fyneTheme.ColorNameDisabledButton:
		return p.Surface0
	case fyneTheme.ColorNameDisabled:
		return p.Text3
	case fyneTheme.ColorNameError:
		return p.Error
	case fyneTheme.ColorNameForegroundOnError:
		return p.AccentText
	case fyneTheme.ColorNameSuccess:
		return p.Success
	case fyneTheme.ColorNameForegroundOnSuccess:
		return p.AccentText
	case fyneTheme.ColorNameWarning:
		return p.Warning
	case fyneTheme.ColorNameForegroundOnWarning:
		return p.AccentText
	case fyneTheme.ColorNameFocus:
		return p.FocusRing
	case fyneTheme.ColorNameHover:
		return p.Hover
	case fyneTheme.ColorNamePressed:
		return p.Active
	case fyneTheme.ColorNameInputBackground, fyneTheme.ColorNameMenuBackground:
		return p.InputBg
	case fyneTheme.ColorNameInputBorder:
		// Input 组件自绘外框；内部 Fyne Entry 不再画第二层边框。
		return color.Transparent
	case fyneTheme.ColorNameSeparator:
		return p.Border
	case fyneTheme.ColorNamePlaceHolder:
		return p.Text3
	case fyneTheme.ColorNameSelection:
		return p.AccentSoft
	case fyneTheme.ColorNameOverlayBackground:
		return p.Scrim
	case fyneTheme.ColorNameScrollBar:
		return p.BorderStrong
	case fyneTheme.ColorNameScrollBarBackground:
		return color.Transparent
	case fyneTheme.ColorNameShadow:
		return rgba(15, 23, 42, 0.18)
	}
	return p.Text
}

// Font 返回内嵌/系统加载的中文字体；缺失时回退到 Fyne 默认字体。
func (t *ReimsTheme) Font(style fyne.TextStyle) fyne.Resource {
	return fontFor(style)
}

// Icon 沿用 Fyne 内置矢量图标资源。
func (t *ReimsTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return fyneTheme.DefaultTheme().Icon(name)
}

// Size 返回 Reims 的密度参数（4px 栅格）。
func (t *ReimsTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case fyneTheme.SizeNamePadding:
		return 4
	case fyneTheme.SizeNameInnerPadding:
		// 4px 内边距，使 Fyne 原生 Entry 的最小高度不超过 28px，
		// 让 Input / InputNumber 稳定落在 32px 控件高度上。
		return 4
	case fyneTheme.SizeNameText:
		return FS14
	case fyneTheme.SizeNameHeadingText:
		return FS20
	case fyneTheme.SizeNameSubHeadingText:
		return FS16
	case fyneTheme.SizeNameCaptionText:
		return FS12
	case fyneTheme.SizeNameInlineIcon:
		return 16
	case fyneTheme.SizeNameScrollBar:
		return 10
	case fyneTheme.SizeNameScrollBarSmall:
		return 4
	case fyneTheme.SizeNameSeparatorThickness:
		return 1
	case fyneTheme.SizeNameInputBorder:
		// 输入框边框由组件库自绘（Input / InputNumber / Select），关闭 Fyne 原生 Entry 边框，
		// 否则禁用态会按 Fyne 默认规则绘制深色描边。
		return 0
	case fyneTheme.SizeNameInputRadius, fyneTheme.SizeNameSelectionRadius,
		fyneTheme.SizeNameButtonRadius, fyneTheme.SizeNameMenuRadius:
		return RadiusSM
	case fyneTheme.SizeNameCardRadius:
		return RadiusMD
	case fyneTheme.SizeNameDialogRadius:
		return RadiusLG
	case fyneTheme.SizeNamePopupRadius:
		return RadiusMD
	case fyneTheme.SizeNameLineSpacing:
		return 4
	case fyneTheme.SizeNameWindowTitleBarHeight:
		return TitlebarHeight
	}
	return 4
}
