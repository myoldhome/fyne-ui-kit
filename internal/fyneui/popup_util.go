package fyneui

import "fyne.io/fyne/v2/widget"

// popupShowing 返回 Fyne 原生浮层是否仍显示在画布上。
// 点击外部时 PopUp 会自行 Hide，但组件持有的指针不会自动清空，
// 各选择器据此识别“已被外部关闭”，避免下一次点击只执行关闭而无响应。
func popupShowing(p *widget.PopUp) bool {
	return p != nil && p.Visible()
}
