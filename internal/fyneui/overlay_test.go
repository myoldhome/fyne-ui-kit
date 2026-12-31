package fyneui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestOverlayHostBaseAndLayers(t *testing.T) {
	base := widget.NewLabel("页面内容")
	host := NewOverlayHost(base)
	if host.Base() != base {
		t.Fatal("Base 应返回原始内容")
	}
	if host.MinSize() != base.MinSize() {
		t.Fatal("OverlayHost 最小尺寸应与基础内容一致")
	}
	w := test.NewWindow(host)
	w.Resize(fyne.NewSize(800, 600))
	defer w.Close()

	m := host.ShowModal(ModalConfig{Title: "新建项目", Content: widget.NewLabel("表单")})
	if len(host.stack.layers) != 1 {
		t.Fatalf("打开弹窗后应有一层浮层，实际 %d", len(host.stack.layers))
	}
	_ = w.Canvas().Capture() // 触发布局与渲染
	if m.layer.card == nil {
		t.Fatal("弹窗渲染后应创建卡片")
	}
	m.Close()
	if len(host.stack.layers) != 0 {
		t.Fatalf("关闭弹窗后浮层应清空，实际 %d", len(host.stack.layers))
	}
}

func TestModalOKAndCancelCallbacks(t *testing.T) {
	host := NewOverlayHost(widget.NewLabel("页面"))
	w := test.NewWindow(host)
	w.Resize(fyne.NewSize(800, 600))
	defer w.Close()

	ok, cancel := 0, 0
	m := host.ShowModal(ModalConfig{
		Title: "新建项目", Content: widget.NewLabel("内容"),
		OnOK: func() { ok++ }, OnCancel: func() { cancel++ },
	})
	_ = w.Canvas().Capture()
	test.Tap(m.layer.card.btnOK)
	if ok != 1 || cancel != 0 {
		t.Fatalf("点击确定应只触发 OnOK：ok=%d cancel=%d", ok, cancel)
	}
	if len(host.stack.layers) != 0 {
		t.Fatal("点击确定后弹窗应关闭")
	}

	// 点击遮罩 = 取消
	m2 := host.ShowModal(ModalConfig{Title: "编辑", Content: widget.NewLabel("内容"), OnCancel: func() { cancel++ }})
	_ = w.Canvas().Capture()
	m2.layer.Tapped(nil)
	if cancel != 1 {
		t.Fatalf("点击遮罩应触发 OnCancel，实际 %d", cancel)
	}
	if len(host.stack.layers) != 0 {
		t.Fatal("点击遮罩后弹窗应关闭")
	}

	// DisableClose 禁止遮罩关闭，但代码 Close 仍可关闭
	m3 := host.ShowModal(ModalConfig{Title: "必须确认", Content: widget.NewLabel("内容"), DisableClose: true})
	_ = w.Canvas().Capture()
	m3.layer.Tapped(nil)
	if len(host.stack.layers) != 1 {
		t.Fatal("DisableClose 时点击遮罩不应关闭")
	}
	m3.Close()
	if len(host.stack.layers) != 0 {
		t.Fatal("代码 Close 应关闭弹窗")
	}
}

func TestModalContentKeepsFooterGap(t *testing.T) {
	content := Col(12,
		Text("截止日期", TextSecondary), NewInput(InputConfig{Text: "2027-01-07"}),
		Text("优先级", TextSecondary), NewSegmented(SegmentedConfig{Options: []string{"低", "中", "高"}, Selected: 1, FullWidth: true}),
	)
	host := NewOverlayHost(widget.NewLabel("页面"))
	w := test.NewWindow(host)
	w.Resize(fyne.NewSize(800, 600))
	defer w.Close()

	m := host.ShowModal(ModalConfig{Title: "新建任务", Description: "说明", Content: content, Width: 480})
	_ = w.Canvas().Capture()
	card := m.layer.card
	if card.footLine == nil || !card.footLine.Visible() {
		t.Fatal("480px 对话框应显示页脚分割线")
	}
	contentBottom := content.Position().Y + content.Size().Height
	lineY := card.footLine.Position().Y
	if gap := lineY - contentBottom; gap < modalFootGap-0.5 {
		t.Fatalf("内容底边与页脚分割线间距过小：%.2f，期望至少 %.2f", gap, modalFootGap)
	}
	if lineY >= card.btnOK.Position().Y {
		t.Fatalf("页脚分割线应位于按钮上方：line=%.2f btn=%.2f", lineY, card.btnOK.Position().Y)
	}
	if card.btnOK.Position().Y+card.btnOK.Size().Height > card.Size().Height {
		t.Fatal("页脚按钮不应超出弹窗底部")
	}
	m.Close()
}

func TestConfirmDialog(t *testing.T) {
	host := NewOverlayHost(widget.NewLabel("页面"))
	w := test.NewWindow(host)
	w.Resize(fyne.NewSize(800, 600))
	defer w.Close()

	ok := 0
	m := host.Confirm(ConfirmConfig{Title: "删除项目", Message: "删除后不可恢复", Danger: true, OKText: "删除", OnOK: func() { ok++ }})
	_ = w.Canvas().Capture()
	if m.layer == nil || m.layer.card == nil {
		t.Fatal("确认框应创建卡片")
	}
	test.Tap(m.layer.card.btnOK)
	if ok != 1 {
		t.Fatalf("确认框点击确定应触发 OnOK，实际 %d", ok)
	}
	if len(host.stack.layers) != 0 {
		t.Fatal("确认后应关闭")
	}
}

func TestMessageLifecycle(t *testing.T) {
	host := NewOverlayHost(widget.NewLabel("页面"))
	w := test.NewWindow(host)
	w.Resize(fyne.NewSize(800, 600))
	defer w.Close()

	m1 := host.Message(MessageConfig{Text: "保存成功", Type: StatusSuccess, Duration: -1})
	m2 := host.Message(MessageConfig{Text: "同步失败", Type: StatusError, Duration: 2 * time.Second})
	if host.toasts == nil || len(host.toasts.cards) != 2 {
		t.Fatalf("应有 2 条提示，实际 %d", len(host.toasts.cards))
	}
	if m1.card.timer != nil {
		t.Fatal("Duration<0 不应创建自动关闭定时器")
	}
	if m2.card.timer == nil {
		t.Fatal("Duration>0 应创建自动关闭定时器")
	}
	_ = w.Canvas().Capture()

	m1.Close()
	if len(host.toasts.cards) != 1 {
		t.Fatalf("关闭一条后应剩 1 条，实际 %d", len(host.toasts.cards))
	}
	m2.Close()
	if host.toasts != nil {
		t.Fatal("全部关闭后 toast 层应移除")
	}
	for _, l := range host.stack.layers {
		if _, ok := l.(*toastLayer); ok {
			t.Fatal("toast 层应从浮层栈移除")
		}
	}

	// 幂等：重复关闭不 panic
	m1.Close()
	m2.Close()
}
