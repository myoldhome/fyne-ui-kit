package fyneui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// OverlayHost 是页内浮层的宿主：页面根内容放在它里面，
// Modal / Confirm / Message 都以覆盖层形式绘制在页面之上，而不是弹出系统窗口。
//
//	host := fyneui.NewOverlayHost(page)
//	host.ShowModal(...)
//	host.Message(...)
type OverlayHost struct {
	widget.BaseWidget
	base   fyne.CanvasObject
	stack  *layerStack
	toasts *toastLayer
	notes  *notificationLayer
	render *overlayHostRenderer
}

// NewOverlayHost 用页面根内容创建浮层宿主。
func NewOverlayHost(base fyne.CanvasObject) *OverlayHost {
	h := &OverlayHost{base: base, stack: newLayerStack()}
	h.ExtendBaseWidget(h)
	return h
}

func (h *OverlayHost) CreateRenderer() fyne.WidgetRenderer {
	if h.render == nil {
		h.render = &overlayHostRenderer{owner: h}
	}
	return h.render
}

// Base 返回被包裹的页面根内容。
func (h *OverlayHost) Base() fyne.CanvasObject { return h.base }

// ModalCount 返回当前打开着的对话框数量（不含轻提示）。
func (h *OverlayHost) ModalCount() int {
	n := 0
	if h == nil || h.stack == nil {
		return 0
	}
	for _, l := range h.stack.layers {
		if _, ok := l.(*modalLayer); ok {
			n++
		}
	}
	return n
}

// CloseModals 关闭全部对话框，并按普通取消处理（触发 OnCancel）。
func (h *OverlayHost) CloseModals() {
	if h == nil || h.stack == nil {
		return
	}
	layers := append([]fyne.CanvasObject(nil), h.stack.layers...)
	for _, l := range layers {
		if ml, ok := l.(*modalLayer); ok {
			h.dismissModal(ml, true)
		}
	}
}

type overlayHostRenderer struct {
	owner *OverlayHost
}

func (r *overlayHostRenderer) Layout(size fyne.Size) {
	r.owner.base.Resize(size)
	r.owner.base.Move(fyne.NewPos(0, 0))
	r.owner.stack.Resize(size)
	r.owner.stack.Move(fyne.NewPos(0, 0))
}

func (r *overlayHostRenderer) MinSize() fyne.Size { return r.owner.base.MinSize() }

func (r *overlayHostRenderer) Refresh() {
	r.owner.base.Refresh()
	r.owner.stack.Refresh()
}

func (r *overlayHostRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.base, r.owner.stack}
}

func (r *overlayHostRenderer) Destroy() {}

// layerStack 管理叠在页面之上的多层全屏控件。
type layerStack struct {
	widget.BaseWidget
	layers []fyne.CanvasObject
	render *layerStackRenderer
}

func newLayerStack() *layerStack {
	l := &layerStack{}
	l.ExtendBaseWidget(l)
	return l
}

func (l *layerStack) CreateRenderer() fyne.WidgetRenderer {
	l.render = &layerStackRenderer{owner: l}
	return l.render
}

func (l *layerStack) relayout() {
	if l.render != nil {
		l.render.Layout(l.Size())
		l.render.Refresh()
		return
	}
	l.Refresh()
}

func (l *layerStack) add(o fyne.CanvasObject) {
	l.layers = append(l.layers, o)
	l.relayout()
}

func (l *layerStack) remove(o fyne.CanvasObject) {
	for i, x := range l.layers {
		if x == o {
			l.layers = append(l.layers[:i], l.layers[i+1:]...)
			break
		}
	}
	l.relayout()
}

type layerStackRenderer struct {
	owner *layerStack
}

func (r *layerStackRenderer) Layout(size fyne.Size) {
	for _, o := range r.owner.layers {
		o.Resize(size)
		o.Move(fyne.NewPos(0, 0))
	}
}

func (r *layerStackRenderer) MinSize() fyne.Size { return fyne.Size{} }

func (r *layerStackRenderer) Refresh() {
	for _, o := range r.owner.layers {
		o.Refresh()
	}
}

func (r *layerStackRenderer) Objects() []fyne.CanvasObject { return r.owner.layers }
func (r *layerStackRenderer) Destroy()                     {}

var _ = canvas.NewRectangle
