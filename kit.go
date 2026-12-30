// Package fyneui 是一套面向 Fyne 的桌面组件库：
// 组件的分类与命名仿 Ant Design，视觉令牌来自 reims-ui-kit（Reims-Go 风格）。
//
// 使用方式：
//
//	app := app.New()
//	app.Settings().SetTheme(theme.New()) // github.com/myoldhome/fyne-ui-kit/theme
//	root := container.NewStack(...)
//	host := fyneui.NewOverlayHost(root)
//	w := app.NewWindow("Demo")
//	w.SetContent(host)
//
// 所有组件统一由 NewXxx(Config) 构造，Config 零值即默认外观。
package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	fyneTheme "fyne.io/fyne/v2/theme"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// Status 是语义状态（对应 Ant Design 的 info / success / warning / error）。
type Status int

const (
	StatusInfo Status = iota
	StatusSuccess
	StatusWarning
	StatusError
)

// Preset 是 Tag / Badge 的色板预设。
type Preset int

const (
	PresetDefault Preset = iota
	PresetBlue
	PresetGreen
	PresetOrange
	PresetRed
	PresetGray
)

// Size 是三档控件尺寸（对应 Ant Design 的 small / middle / large）。
// 零值为 SizeMiddle，保证 Config{} 得到默认（32px）外观。
type Size int

const (
	SizeMiddle Size = iota
	SizeSmall
	SizeLarge
)

// Height 返回该尺寸对应的控件高度（4px 栅格）。
func (s Size) Height() float32 {
	switch s {
	case SizeSmall:
		return uikit.ControlHeightSM
	case SizeLarge:
		return uikit.ControlHeightLG
	}
	return uikit.ControlHeightMD
}

// FontSize 返回该尺寸对应的文字字号。
func (s Size) FontSize() float32 {
	switch s {
	case SizeSmall:
		return uikit.FS12
	case SizeLarge:
		return uikit.FS15
	}
	return uikit.FS13
}

// paletteOf 从给定主题解析 Reims 调色板；非 Reims 主题按当前明暗变体回退到内置令牌，
// 避免回指 paletteCurrent 造成递归。
func paletteOf(t fyne.Theme) uikit.Token {
	if t != nil {
		if p, ok := t.(interface{ Token() uikit.Token }); ok {
			return p.Token()
		}
	}
	if app := fyne.CurrentApp(); app != nil && app.Settings() != nil {
		return uikit.TokenFor(app.Settings().ThemeVariant())
	}
	return uikit.TokenLight()
}

// paletteOfWidget 解析控件当前所在应用的 Reims 调色板。
func paletteOfWidget(_ fyne.Widget) uikit.Token {
	return paletteCurrent()
}

// paletteCurrent 从应用当前主题解析调色板。
func paletteCurrent() uikit.Token {
	app := fyne.CurrentApp()
	if app == nil || app.Settings() == nil {
		return uikit.TokenLight()
	}
	return paletteOf(app.Settings().Theme())
}

// statusColors 返回语义状态的前景、浅底、描边、深文字色。
func statusColors(p uikit.Token, s Status) (fg, soft, border, text color.Color) {
	switch s {
	case StatusSuccess:
		return p.Success, p.SuccessSoft, withAlpha(p.Success, 0.30), p.SuccessText
	case StatusWarning:
		return p.Warning, p.WarningSoft, p.NoticeBorder, p.WarningText
	case StatusError:
		return p.Error, p.ErrorSoft, p.ErrorBorder, p.ErrorText
	}
	return p.Accent, p.AccentSoft, withAlpha(p.Accent, 0.28), p.AccentSoftText
}

// presetColors 返回预设色板的前景/浅底。
func presetColors(p uikit.Token, c Preset) (fg, soft, text color.Color) {
	switch c {
	case PresetBlue:
		return p.Accent, p.AccentSoft, p.AccentSoftText
	case PresetGreen:
		return p.Success, p.SuccessSoft, p.SuccessText
	case PresetOrange:
		return p.Warning, p.WarningSoft, p.WarningText
	case PresetRed:
		return p.Error, p.ErrorSoft, p.ErrorText
	case PresetGray:
		return p.Text3, p.Hover, p.Text2
	}
	return p.Text2, p.Surface1, p.Text2
}

// statusIcon 返回语义状态对应的内置图标。
func statusIcon(s Status) fyne.Resource {
	switch s {
	case StatusSuccess:
		return fyneTheme.ConfirmIcon()
	case StatusWarning:
		return fyneTheme.WarningIcon()
	case StatusError:
		return fyneTheme.ErrorIcon()
	}
	return fyneTheme.InfoIcon()
}

// withAlpha 调整颜色透明度（0..1）。
func withAlpha(c color.Color, a float32) color.Color {
	if a < 0 {
		a = 0
	}
	if a > 1 {
		a = 1
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = uint8(a*255 + 0.5)
	return n
}

// textObj 创建一个画布文本。
func textObj(s string, size float32, col color.Color, bold bool) *canvas.Text {
	t := canvas.NewText(s, col)
	t.TextSize = size
	if bold {
		t.TextStyle = fyne.TextStyle{Bold: true}
	}
	return t
}

// mixColor 把 overlay 按 amount（0..1）叠到不透明的 base 上，返回新的不透明颜色。
func mixColor(base, overlay color.Color, amount float32) color.Color {
	if amount < 0 {
		amount = 0
	}
	if amount > 1 {
		amount = 1
	}
	b := color.NRGBAModel.Convert(base).(color.NRGBA)
	o := color.NRGBAModel.Convert(overlay).(color.NRGBA)
	a := float32(o.A) / 255 * amount
	blend := func(x, y uint8) uint8 {
		return uint8(float32(x)*(1-a) + float32(y)*a + 0.5)
	}
	return color.NRGBA{R: blend(b.R, o.R), G: blend(b.G, o.G), B: blend(b.B, o.B), A: b.A}
}

// newRoundRect 创建带填充/描边/圆角的矩形；fill 或 stroke 可传 color.Transparent。
func newRoundRect(fill, stroke color.Color, strokeW, radius float32) *canvas.Rectangle {
	r := canvas.NewRectangle(fill)
	r.StrokeColor = stroke
	r.StrokeWidth = strokeW
	r.CornerRadius = radius
	return r
}

// measure 返回文本在给定字号/粗体下的宽高。
func measure(s string, size float32, bold bool) fyne.Size {
	style := fyne.TextStyle{Bold: bold}
	if s == "" {
		return fyne.Size{Width: 0, Height: size * 1.4}
	}
	return fyne.MeasureText(s, size, style)
}

// clamp 把 v 限制在 [lo, hi]。
func clamp(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// builtinIcon 按图标名取 Fyne 内置图标资源。
func builtinIcon(name string) fyne.Resource {
	return fyneTheme.DefaultTheme().Icon(fyne.ThemeIconName(name))
}
