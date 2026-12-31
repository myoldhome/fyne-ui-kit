package theme

import (
	"image/color"
	"testing"

	fyneTheme "fyne.io/fyne/v2/theme"
)

var (
	benchTokenSink Token
	benchColorSink color.Color
)

func BenchmarkTokenLight(b *testing.B) {
	b.ReportAllocs()
	var t Token
	for i := 0; i < b.N; i++ {
		t = TokenLight()
	}
	benchTokenSink = t
}

func BenchmarkTokenDark(b *testing.B) {
	b.ReportAllocs()
	var t Token
	for i := 0; i < b.N; i++ {
		t = TokenDark()
	}
	benchTokenSink = t
}

func BenchmarkThemeToken(b *testing.B) {
	th := Forced(fyneTheme.VariantLight)
	rt := th.(*ReimsTheme)
	b.ReportAllocs()
	var t Token
	for i := 0; i < b.N; i++ {
		t = rt.Token()
	}
	benchTokenSink = t
}

func BenchmarkThemeColor(b *testing.B) {
	th := Forced(fyneTheme.VariantLight)
	b.ReportAllocs()
	var c color.Color
	for i := 0; i < b.N; i++ {
		c = th.Color(fyneTheme.ColorNameForeground, fyneTheme.VariantLight)
	}
	benchColorSink = c
}
