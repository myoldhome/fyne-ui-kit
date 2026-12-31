package theme

import (
	"reflect"
	"testing"

	fyneTheme "fyne.io/fyne/v2/theme"
)

func TestCachedTokensMatchFreshBuild(t *testing.T) {
	if !reflect.DeepEqual(TokenLight(), buildTokenLight()) {
		t.Fatal("缓存的浅色令牌与重新构建的令牌不一致")
	}
	if !reflect.DeepEqual(TokenDark(), buildTokenDark()) {
		t.Fatal("缓存的深色令牌与重新构建的令牌不一致")
	}
	if !reflect.DeepEqual(TokenFor(fyneTheme.VariantLight), buildTokenLight()) {
		t.Fatal("TokenFor(VariantLight) 应与浅色令牌一致")
	}
	if !reflect.DeepEqual(TokenFor(fyneTheme.VariantDark), buildTokenDark()) {
		t.Fatal("TokenFor(VariantDark) 应与深色令牌一致")
	}
	// 多次调用返回同值且互不影响（值语义不可变）
	first := TokenLight()
	first.Accent = nil
	if !reflect.DeepEqual(TokenLight(), buildTokenLight()) {
		t.Fatal("调用方修改返回的令牌不应影响后续调用")
	}
	if !reflect.DeepEqual(Forced(fyneTheme.VariantDark).(*ReimsTheme).Token(), buildTokenDark()) {
		t.Fatal("ReimsTheme.Token 应返回缓存的深色令牌")
	}
	if !reflect.DeepEqual(Forced(fyneTheme.VariantLight).(*ReimsTheme).Token(), buildTokenLight()) {
		t.Fatal("ReimsTheme.Token 应返回缓存的浅色令牌")
	}
}
