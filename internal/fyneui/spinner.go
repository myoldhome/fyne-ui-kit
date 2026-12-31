package fyneui

import (
	"fyne.io/fyne/v2/widget"
)

// Spin 是加载指示器（对应 Ant Design Spin），内部复用 Fyne Activity，
// 颜色由 Reims 主题的 Primary（系统蓝）着色。
type Spin struct {
	*widget.Activity
}

// NewSpin 创建加载指示器；返回后默认已开始旋转。
func NewSpin() *Spin {
	a := widget.NewActivity()
	a.Start()
	return &Spin{Activity: a}
}

// Stop 停止旋转。
func (s *Spin) Stop() { s.Activity.Stop() }

// Start 重新开始旋转。
func (s *Spin) Start() { s.Activity.Start() }
