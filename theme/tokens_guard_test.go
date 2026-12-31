package theme

import (
	"testing"

	fyneTheme "fyne.io/fyne/v2/theme"
)

// TestTokenCacheAllocationGuard 是主题令牌缓存的回归守卫：令牌查询必须零分配，
// 防止刷新/绘制热路径重新退回到逐字段构造 color.Color。
func TestTokenCacheAllocationGuard(t *testing.T) {
	th := Forced(fyneTheme.VariantLight).(*ReimsTheme)
	cases := []struct {
		name string
		fn   func()
	}{
		{"TokenLight", func() { _ = TokenLight() }},
		{"TokenDark", func() { _ = TokenDark() }},
		{"TokenFor", func() { _ = TokenFor(fyneTheme.VariantDark) }},
		{"ReimsTheme.Token", func() { _ = th.Token() }},
		{"ReimsTheme.Color", func() { _ = th.Color(fyneTheme.ColorNamePrimary, fyneTheme.VariantLight) }},
	}
	for _, tc := range cases {
		if got := testing.AllocsPerRun(50, tc.fn); got != 0 {
			t.Errorf("%s 令牌查询应零分配，实际 %.0f allocs/op", tc.name, got)
		}
	}
}
