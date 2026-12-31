// Package theme 把 reims-ui-kit 的 CSS 令牌映射为 Fyne 可用的主题与调色板。
//
// 所有原始色值、字号、间距、圆角只在本文件出现一次；组件与示例一律通过
// Token 读取，禁止在其他文件散落写死颜色。
package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	fyneTheme "fyne.io/fyne/v2/theme"
)

// 间距（4px 栅格）。
const (
	Spacing1 float32 = 4
	Spacing2 float32 = 8
	Spacing3 float32 = 12
	Spacing4 float32 = 16
	Spacing5 float32 = 20
	Spacing6 float32 = 24
	Spacing8 float32 = 32
)

// 圆角。
const (
	RadiusSM float32 = 6
	RadiusMD float32 = 8
	RadiusLG float32 = 12
	RadiusXL float32 = 16
)

// 字号（对应 --fs-*）。
const (
	FS11 float32 = 11
	FS12 float32 = 12
	FS13 float32 = 13
	FS14 float32 = 14
	FS15 float32 = 15
	FS16 float32 = 16
	FS18 float32 = 18
	FS20 float32 = 20
	FS24 float32 = 24
)

// 密度与布局常量。
const (
	ControlHeightSM float32 = 28
	ControlHeightMD float32 = 32
	ControlHeightLG float32 = 40
	TableRowHeight  float32 = 34
	TableHeadHeight float32 = 32
	SidebarWidth    float32 = 224
	TitlebarHeight  float32 = 40
	StatusbarHeight float32 = 28
)

// Token 是一套主题下的全部语义色。
type Token struct {
	// 表面
	Canvas   color.Color
	Surface0 color.Color
	Surface1 color.Color
	Card     color.Color
	Sidebar  color.Color
	Chrome   color.Color
	InputBg  color.Color
	MenuBg   color.Color
	Hover    color.Color
	Active   color.Color
	Track    color.Color
	Scrim    color.Color
	Knob     color.Color
	SegThumb color.Color

	// 成员头像/图标瓦片
	TileSlateBg color.Color
	TileSlateFg color.Color

	// 边框
	Border       color.Color
	BorderStrong color.Color

	// 文本
	Text       color.Color
	Text2      color.Color
	Text3      color.Color
	TextCode   color.Color
	AccentText color.Color

	// 强调色（全站唯一系统蓝）
	Accent         color.Color
	AccentHover    color.Color
	AccentSoft     color.Color
	AccentSoftText color.Color
	FocusRing      color.Color

	// 语义色
	Success      color.Color
	SuccessSoft  color.Color
	SuccessText  color.Color
	Warning      color.Color
	WarningSoft  color.Color
	WarningText  color.Color
	Error        color.Color
	ErrorSoft    color.Color
	ErrorBorder  color.Color
	ErrorText    color.Color
	ErrorSolid   color.Color // 实心危险底（对应 --danger-solid），搭配 AccentText 白字
	NoticeSoft   color.Color
	NoticeBorder color.Color
	Idle         color.Color
}

// tokenLight / tokenDark 在包初始化时构建一次：令牌字段是值语义的 color.NRGBA，
// 缓存后可安全共享；避免每次 paletteOfWidget / Theme.Color / Theme.Token 都重新解析
// 十六进制字符串并产生约 40 次接口装箱分配。
var (
	tokenLight = buildTokenLight()
	tokenDark  = buildTokenDark()
)

// TokenLight 返回浅色令牌（取自 reims-tokens.css :root）。
func TokenLight() Token { return tokenLight }

// TokenDark 返回深色令牌（取自 reims-tokens.css :root[data-theme="dark"]）。
func TokenDark() Token { return tokenDark }

// TokenFor 按 Fyne 的明暗变体返回令牌。
func TokenFor(v fyne.ThemeVariant) Token {
	if v == fyneTheme.VariantDark {
		return tokenDark
	}
	return tokenLight
}

func buildTokenLight() Token {
	return Token{
		Canvas:   hex("#ffffff"),
		Surface0: hex("#ffffff"),
		Surface1: hex("#f7f8fa"),
		Card:     hex("#ffffff"),
		Sidebar:  hex("#f0f4fa"),
		Chrome:   hex("#eef2f8"),
		InputBg:  hex("#ffffff"),
		MenuBg:   hex("#ffffff"),
		Hover:    rgba(15, 23, 42, 0.048),
		Active:   rgba(15, 23, 42, 0.082),
		Track:    rgba(15, 23, 42, 0.10),
		Scrim:    rgba(15, 23, 42, 0.34),
		Knob:     hex("#ffffff"),
		SegThumb: hex("#ffffff"),

		TileSlateBg: rgba(100, 116, 139, 0.10),
		TileSlateFg: hex("#475569"),

		Border:       rgba(15, 23, 42, 0.08),
		BorderStrong: rgba(15, 23, 42, 0.14),

		Text:       hex("#1d1d1f"),
		Text2:      hex("#424247"),
		Text3:      hex("#6e6e73"),
		TextCode:   hex("#2c2c30"),
		AccentText: hex("#ffffff"),

		Accent:         hex("#007aff"),
		AccentHover:    hex("#006be6"),
		AccentSoft:     rgba(0, 122, 255, 0.11),
		AccentSoftText: hex("#0066d6"),
		FocusRing:      rgba(0, 122, 255, 0.30),

		Success:      hex("#28cd41"),
		SuccessSoft:  rgba(40, 205, 65, 0.13),
		SuccessText:  hex("#147426"),
		Warning:      hex("#ff9f0a"),
		WarningSoft:  rgba(255, 159, 10, 0.14),
		WarningText:  hex("#965600"),
		Error:        hex("#ff3b30"),
		ErrorSoft:    rgba(255, 59, 48, 0.10),
		ErrorBorder:  rgba(255, 59, 48, 0.28),
		ErrorText:    hex("#d70015"),
		ErrorSolid:   hex("#d70015"),
		NoticeSoft:   rgba(255, 159, 10, 0.10),
		NoticeBorder: rgba(255, 159, 10, 0.28),
		Idle:         hex("#aeaeb2"),
	}
}

func buildTokenDark() Token {
	return Token{
		Canvas:   hex("#1d1e24"),
		Surface0: hex("#1b1c21"),
		Surface1: hex("#23242b"),
		Card:     hex("#2a2b34"),
		Sidebar:  hex("#17181d"),
		Chrome:   hex("#18191e"),
		InputBg:  rgba(0, 0, 0, 0.28),
		MenuBg:   hex("#2a2b32"),
		Hover:    rgba(255, 255, 255, 0.068),
		Active:   rgba(255, 255, 255, 0.11),
		Track:    rgba(255, 255, 255, 0.14),
		Scrim:    rgba(0, 0, 0, 0.58),
		Knob:     hex("#e2e5ec"),
		SegThumb: hex("#555760"),

		TileSlateBg: rgba(148, 163, 184, 0.14),
		TileSlateFg: hex("#cbd5e1"),

		Border:       rgba(255, 255, 255, 0.085),
		BorderStrong: rgba(255, 255, 255, 0.16),

		Text:       hex("#f5f5f7"),
		Text2:      hex("#c2c2ca"),
		Text3:      hex("#92929c"),
		TextCode:   hex("#d4d6e0"),
		AccentText: hex("#ffffff"),

		Accent:         hex("#0a84ff"),
		AccentHover:    hex("#2492ff"),
		AccentSoft:     rgba(10, 132, 255, 0.20),
		AccentSoftText: hex("#64b0ff"),
		FocusRing:      rgba(10, 132, 255, 0.45),

		Success:      hex("#30d158"),
		SuccessSoft:  rgba(48, 209, 88, 0.16),
		SuccessText:  hex("#30d158"),
		Warning:      hex("#ffd60a"),
		WarningSoft:  rgba(255, 214, 10, 0.15),
		WarningText:  hex("#ffd60a"),
		Error:        hex("#ff453a"),
		ErrorSoft:    rgba(255, 69, 58, 0.15),
		ErrorBorder:  rgba(255, 69, 58, 0.34),
		ErrorText:    hex("#ff8b83"),
		ErrorSolid:   hex("#d70015"),
		NoticeSoft:   rgba(255, 214, 10, 0.10),
		NoticeBorder: rgba(255, 214, 10, 0.28),
		Idle:         hex("#6e6e76"),
	}
}

// hex 把 "#rrggbb" 转成不透明 NRGBA。
func hex(s string) color.NRGBA {
	if len(s) != 7 || s[0] != '#' {
		return color.NRGBA{A: 255}
	}
	parse := func(a, b byte) uint8 {
		v := func(c byte) uint8 {
			switch {
			case c >= '0' && c <= '9':
				return c - '0'
			case c >= 'a' && c <= 'f':
				return c - 'a' + 10
			case c >= 'A' && c <= 'F':
				return c - 'A' + 10
			}
			return 0
		}
		return v(a)<<4 | v(b)
	}
	return color.NRGBA{R: parse(s[1], s[2]), G: parse(s[3], s[4]), B: parse(s[5], s[6]), A: 255}
}

// rgba 组装半透明颜色。
func rgba(r, g, b uint8, a float32) color.NRGBA {
	alpha := uint8(a*255 + 0.5)
	return color.NRGBA{R: r, G: g, B: b, A: alpha}
}
