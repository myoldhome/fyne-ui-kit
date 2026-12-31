package fyneui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func TestIconResourceAndIconButton(t *testing.T) {
	col := color.NRGBA{R: 0x00, G: 0x7a, B: 0xff, A: 0xff}
	res := IconResource(IconSearch, col)
	if res == nil || !strings.Contains(string(res.Content()), "<svg") || !strings.Contains(string(res.Content()), "#007aff") {
		t.Fatalf("IconResource 应生成带指定描边色的 SVG：%q", string(res.Content()))
	}
	if again := IconResource(IconSearch, col); again != res {
		t.Fatal("同图标同颜色应命中缓存，返回同一资源")
	}

	ic := NewIcon(IconConfig{Name: IconMoon})
	if ms := ic.MinSize(); ms.Width != 16 || ms.Height != 16 {
		t.Fatalf("默认图标尺寸应为 16，实际 %v", ms)
	}

	clicks := 0
	ib := NewIconButton(IconButtonConfig{Icon: IconPlus, Size: 14, Box: 26, OnTapped: func() { clicks++ }})
	if ms := ib.MinSize(); ms.Width != 26 || ms.Height != 26 {
		t.Fatalf("图标按钮点击区应为 26，实际 %v", ms)
	}
	ib.Tapped(&fyne.PointEvent{})
	if clicks != 1 {
		t.Fatalf("点击图标按钮应触发回调，实际 %d", clicks)
	}
	ib.SetDisabled(true)
	ib.Tapped(&fyne.PointEvent{})
	if clicks != 1 {
		t.Fatal("禁用态图标按钮不应触发回调")
	}
	ib.SetIcon(IconTrash)
	ib.SetDisabled(false)
	ib.Tapped(&fyne.PointEvent{})
	if clicks != 2 {
		t.Fatal("恢复可用后图标按钮应再次触发回调")
	}
}

func TestSoftBadgeAndAvatar(t *testing.T) {
	plain := NewBadge(BadgeConfig{Text: "进行中", Soft: true, Preset: PresetBlue})
	if h := plain.MinSize().Height; h != 20 {
		t.Fatalf("浅底徽标高度应为 20，实际 %v", h)
	}
	withDot := NewBadge(BadgeConfig{Text: "进行中", Soft: true, DotBefore: true, Preset: PresetBlue})
	if withDot.MinSize().Width <= plain.MinSize().Width {
		t.Fatal("带前置圆点的徽标应比不带圆点更宽")
	}
	plain.SetText("已完成")
	if plain.MinSize().Width <= 0 {
		t.Fatal("更新文字后徽标宽度应保持有效")
	}

	round := NewAvatar(AvatarConfig{Text: "林工"})
	if ms := round.MinSize(); ms.Width != 20 || ms.Height != 20 {
		t.Fatalf("默认圆形头像应为 20x20，实际 %v", ms)
	}
	square := NewAvatar(AvatarConfig{Text: "陈工", Square: true})
	if ms := square.MinSize(); ms.Width != 32 || ms.Height != 32 {
		t.Fatalf("方形成员瓦片应为 32x32，实际 %v", ms)
	}
	if got := initialOf("奥利普奇智"); got != "奥" {
		t.Fatalf("应取首个字符，实际 %q", got)
	}
}

func TestSolidRedBadgeUsesErrorSolid(t *testing.T) {
	b := NewBadge(BadgeConfig{Text: "9", Preset: PresetRed})
	b.CreateRenderer()
	if b.render == nil || b.render.bg.FillColor != uikit.TokenLight().ErrorSolid {
		t.Fatalf("实心红徽标底色应使用 ErrorSolid，实际 %v", b.render.bg.FillColor)
	}
	f := NewFloatButton(FloatButtonConfig{Icon: IconPlus, Badge: "3"})
	f.CreateRenderer()
	if f.render == nil || f.render.badgeBg.FillColor != uikit.TokenLight().ErrorSolid {
		t.Fatalf("悬浮按钮角标底色应使用 ErrorSolid，实际 %v", f.render.badgeBg.FillColor)
	}
}

func TestSegmentedTapAndSelect(t *testing.T) {
	changed := -1
	seg := NewSegmented(SegmentedConfig{
		Options:  []string{"全部", "待办", "进行中"},
		Selected: 0,
		OnChanged: func(i int) {
			changed = i
		},
	})
	size := seg.MinSize()
	if size.Height != 32 {
		t.Fatalf("分段控件高度应为 32，实际 %v", size.Height)
	}
	seg.Resize(size)
	seg.render.Layout(size)
	if len(seg.render.xs) != 3 {
		t.Fatalf("应布局 3 个分段，实际 %d", len(seg.render.xs))
	}
	for i, txt := range seg.render.texts {
		if txt.Position().Y != segPad {
			t.Fatalf("第 %d 段文字应与滑块顶边对齐（y=%.1f），实际 y=%.1f", i, segPad, txt.Position().Y)
		}
	}
	// 点击第三段
	ev := &fyne.PointEvent{Position: fyne.NewPos(seg.render.xs[2]+3, 10)}
	seg.Tapped(ev)
	if seg.Selected() != 2 || changed != 2 {
		t.Fatalf("点击第三段后选中应为 2，实际 selected=%d changed=%d", seg.Selected(), changed)
	}
	// 再点同一段不重复触发
	seg.Tapped(ev)
	if changed != 2 {
		t.Fatal("点击已选中段不应再次触发回调")
	}
	seg.SetSelected(1)
	if seg.Selected() != 1 {
		t.Fatalf("SetSelected 后应为 1，实际 %d", seg.Selected())
	}
	if changed != 2 {
		t.Fatal("SetSelected 不应触发 OnChanged")
	}

	full := NewSegmented(SegmentedConfig{Options: []string{"浅色", "深色", "跟随系统"}, FullWidth: true})
	full.Resize(fyne.NewSize(240, 32))
	full.render.Layout(fyne.NewSize(240, 32))
	widths := full.render.ws
	if widths[0] != widths[1] || widths[1] != widths[2] {
		t.Fatalf("FullWidth 分段应等宽，实际 %v", widths)
	}
}

func TestSearchBoxCallbacks(t *testing.T) {
	got := ""
	sb := NewSearchBox(SearchBoxConfig{
		Placeholder: "搜索任务",
		Width:       240,
		OnChanged:   func(s string) { got = s },
	})
	if ms := sb.MinSize(); ms.Width != 240 {
		t.Fatalf("搜索框宽度应为 240，实际 %v", ms.Width)
	}
	sb.SetText("接口")
	if sb.Text() != "接口" {
		t.Fatalf("Text 应为「接口」，实际 %q", sb.Text())
	}
	// 模拟用户输入触发 OnChanged
	sb.Entry().OnChanged("官网")
	if got != "官网" {
		t.Fatalf("OnChanged 应收到「官网」，实际 %q", got)
	}
	sb.Focus() // 无画布时也不应 panic
}

func TestModalValidateDisableAndCloseAll(t *testing.T) {
	host := NewOverlayHost(widget.NewLabel("page"))
	w := test.NewWindow(container.NewStack(host))
	defer w.Close()
	w.Resize(fyne.NewSize(800, 600))

	allow := false
	clicks := 0
	cancels := 0
	m := host.ShowModal(ModalConfig{
		Title:       "新建任务",
		Description: "任务会出现在「待办」列。",
		Content:     widget.NewLabel("body"),
		Width:       480,
		Validate:    func() bool { return allow },
		OnOK:        func() { clicks++ },
		OnCancel:    func() { cancels++ },
	})
	if host.ModalCount() != 1 {
		t.Fatalf("应打开 1 个对话框，实际 %d", host.ModalCount())
	}
	m.layer.card.btnOK.Tapped(&fyne.PointEvent{})
	if clicks != 0 || host.ModalCount() != 1 {
		t.Fatal("Validate 返回 false 时不应关闭对话框")
	}
	allow = true
	m.layer.card.btnOK.Tapped(&fyne.PointEvent{})
	if clicks != 1 || host.ModalCount() != 0 {
		t.Fatalf("校验通过后应关闭并触发 OnOK，clicks=%d modals=%d", clicks, host.ModalCount())
	}
	if cancels != 0 {
		t.Fatal("通过确定关闭不应触发 OnCancel")
	}

	host.ShowModal(ModalConfig{Title: "不可确定", Content: widget.NewLabel("x"), DisableOK: true})
	host.CloseModals()
	if host.ModalCount() != 0 {
		t.Fatalf("CloseModals 后应无对话框，实际 %d", host.ModalCount())
	}
}

func TestToastAnchorsBottomRight(t *testing.T) {
	host := NewOverlayHost(widget.NewLabel("page"))
	w := test.NewWindow(container.NewStack(host))
	defer w.Close()
	w.Resize(fyne.NewSize(800, 600))
	host.Message(MessageConfig{Text: "保存成功", Type: StatusSuccess, Duration: -1})
	_ = w.Canvas().Capture()
	if host.toasts == nil || len(host.toasts.cards) != 1 {
		t.Fatal("应存在 1 条轻提示")
	}
	card := host.toasts.cards[0]
	pos, size := card.Position(), card.Size()
	layerW, layerH := host.toasts.Size().Width, host.toasts.Size().Height
	if pos.X+size.Width < layerW-16-2 || pos.X+size.Width > layerW-16+1 {
		t.Fatalf("轻提示应贴右（距右 16），实际 right=%.1f layerW=%.1f", pos.X+size.Width, layerW)
	}
	wantY := layerH - uikit.StatusbarHeight - 16 - size.Height
	if pos.Y < wantY-2 || pos.Y > wantY+2 {
		t.Fatalf("轻提示应贴右下（bottom 距底 16+状态栏），实际 y=%.1f want≈%.1f", pos.Y, wantY)
	}
	host.toasts.cards[0].layer.remove(card)
}
