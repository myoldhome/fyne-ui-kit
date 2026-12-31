package theme

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	fyneTheme "fyne.io/fyne/v2/theme"
)

func sameColor(a, b color.Color) bool {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

func TestTokenPalettes(t *testing.T) {
	light, dark := TokenLight(), TokenDark()
	if !sameColor(light.Accent, color.NRGBA{R: 0x00, G: 0x7a, B: 0xff, A: 0xff}) {
		t.Fatalf("浅色系统蓝应为 #007aff，实际 %v", light.Accent)
	}
	if !sameColor(dark.Accent, color.NRGBA{R: 0x0a, G: 0x84, B: 0xff, A: 0xff}) {
		t.Fatalf("深色系统蓝应为 #0a84ff，实际 %v", dark.Accent)
	}
	if !sameColor(light.Text, color.NRGBA{R: 0x1d, G: 0x1d, B: 0x1f, A: 0xff}) {
		t.Fatalf("浅色正文色应为 #1d1d1f，实际 %v", light.Text)
	}
	if !sameColor(dark.Canvas, color.NRGBA{R: 0x1d, G: 0x1e, B: 0x24, A: 0xff}) {
		t.Fatalf("深色画布应为 #1d1e24，实际 %v", dark.Canvas)
	}
	if sameColor(light.Canvas, dark.Canvas) || sameColor(light.Accent, dark.Accent) {
		t.Fatal("浅色与深色令牌必须可区分")
	}
	if !sameColor(light.SuccessText, color.NRGBA{R: 0x14, G: 0x74, B: 0x26, A: 0xff}) {
		t.Fatalf("浅色成功文字应为 #147426，实际 %v", light.SuccessText)
	}
	if !sameColor(light.WarningText, color.NRGBA{R: 0x96, G: 0x56, B: 0x00, A: 0xff}) {
		t.Fatalf("浅色警告文字应为 #965600，实际 %v", light.WarningText)
	}
	solid := color.NRGBA{R: 0xd7, G: 0x00, B: 0x15, A: 0xff}
	if !sameColor(light.ErrorSolid, solid) || !sameColor(dark.ErrorSolid, solid) {
		t.Fatalf("实心危险底明暗主题均应为 #d70015，实际浅色 %v / 深色 %v", light.ErrorSolid, dark.ErrorSolid)
	}
	if FS18 != 18 {
		t.Fatalf("FS18 应为 18，实际 %v", FS18)
	}
	if !sameColor(TokenFor(fyneTheme.VariantLight).Accent, light.Accent) {
		t.Fatal("TokenFor(VariantLight) 应返回浅色令牌")
	}
	if !sameColor(TokenFor(fyneTheme.VariantDark).Accent, dark.Accent) {
		t.Fatal("TokenFor(VariantDark) 应返回深色令牌")
	}
}

func TestReimsThemeColorAndSize(t *testing.T) {
	lt := Light()
	if !sameColor(lt.Color(fyneTheme.ColorNamePrimary, fyneTheme.VariantDark), TokenLight().Accent) {
		t.Fatal("强制浅色主题应忽略传入 variant，Primary 始终为浅色系统蓝")
	}
	if !sameColor(lt.Color(fyneTheme.ColorNameForeground, fyneTheme.VariantLight), TokenLight().Text) {
		t.Fatal("Foreground 应映射到 Text")
	}
	if c := lt.Color(fyneTheme.ColorNameInputBorder, fyneTheme.VariantLight); !sameColor(c, color.Transparent) {
		t.Fatalf("InputBorder 应为透明（由组件自绘），实际 %v", c)
	}

	dt := Dark()
	if !sameColor(dt.Color(fyneTheme.ColorNameBackground, fyneTheme.VariantLight), TokenDark().Canvas) {
		t.Fatal("强制深色主题 Background 应为深色画布")
	}
	if !sameColor(dt.Color(fyneTheme.ColorNameDisabled, fyneTheme.VariantDark), TokenDark().Text3) {
		t.Fatal("Disabled 应映射到 Text3")
	}

	// 尺寸令牌
	if got := lt.Size(fyneTheme.SizeNamePadding); got != 4 {
		t.Fatalf("Padding 应为 4，实际 %v", got)
	}
	if got := lt.Size(fyneTheme.SizeNameText); got != FS14 {
		t.Fatalf("Text 字号应为 14，实际 %v", got)
	}
	if got := lt.Size(fyneTheme.SizeNameInputBorder); got != 0 {
		t.Fatalf("InputBorder 宽度应为 0（由组件自绘），实际 %v", got)
	}
	if got := lt.Size(fyneTheme.SizeNameInputRadius); got != RadiusSM {
		t.Fatalf("InputRadius 应为 %v，实际 %v", RadiusSM, got)
	}
	if got := lt.Size(fyneTheme.SizeNameCardRadius); got != RadiusMD {
		t.Fatalf("CardRadius 应为 %v，实际 %v", RadiusMD, got)
	}
	if got := lt.Size(fyneTheme.SizeNameDialogRadius); got != RadiusLG {
		t.Fatalf("DialogRadius 应为 %v，实际 %v", RadiusLG, got)
	}
	if got := lt.Size(fyneTheme.SizeNameSeparatorThickness); got != 1 {
		t.Fatalf("分隔线宽度应为 1，实际 %v", got)
	}
}

func TestThemeConstructorsAndFonts(t *testing.T) {
	if New() == nil || Light() == nil || Dark() == nil || Forced(fyneTheme.VariantDark) == nil {
		t.Fatal("主题构造函数不应返回 nil")
	}
	th := Light()
	if th.Font(fyne.TextStyle{}) == nil {
		t.Fatal("常规字体资源不应为 nil")
	}
	if th.Font(fyne.TextStyle{Bold: true}) == nil {
		t.Fatal("粗体字体资源不应为 nil")
	}
	if th.Font(fyne.TextStyle{Monospace: true}) == nil {
		t.Fatal("等宽字体资源不应为 nil")
	}
	if th.Icon(fyneTheme.IconNameHome) == nil {
		t.Fatal("图标资源不应为 nil")
	}
	if FontStatus() == "" {
		t.Fatal("FontStatus 不应为空")
	}
}
