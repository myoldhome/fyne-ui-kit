package fyneui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// FormListConfig 是动态表单列表配置（对应 Ant Design Form.List）。
type FormListConfig struct {
	Items     []fyne.CanvasObject // 初始行控件
	AddText   string              // 添加按钮文案，默认「添加一项」
	MinItems  int                 // 最少保留行数
	MaxItems  int                 // 最大行数，0 表示不限制
	NewItem   func(index int) fyne.CanvasObject
	OnAdd     func(index int)
	OnRemove  func(index int, control fyne.CanvasObject)
	OnChanged func(count int)
}

// FormList 是可增删行的动态表单列表。
type FormList struct {
	widget.BaseWidget
	cfg      FormListConfig
	controls []fyne.CanvasObject
	addBtn   *Button
	render   *formListRenderer
}

// NewFormList 创建动态表单列表。
func NewFormList(cfg FormListConfig) *FormList {
	if cfg.AddText == "" {
		cfg.AddText = "添加一项"
	}
	fl := &FormList{cfg: cfg, controls: append([]fyne.CanvasObject(nil), cfg.Items...)}
	fl.addBtn = NewButton(ButtonConfig{
		Text:     cfg.AddText,
		Type:     ButtonDashed,
		Size:     SizeMiddle,
		IconName: IconPlus,
		OnTapped: func() { fl.Add() },
	})
	fl.ExtendBaseWidget(fl)
	return fl
}

// Count 返回当前行数。
func (fl *FormList) Count() int { return len(fl.controls) }

// Controls 返回当前行控件的副本。
func (fl *FormList) Controls() []fyne.CanvasObject {
	return append([]fyne.CanvasObject(nil), fl.controls...)
}

// Add 按 NewItem 工厂新建一行；达到 MaxItems 或未提供 NewItem 时返回 false。
func (fl *FormList) Add() bool {
	if fl.cfg.MaxItems > 0 && len(fl.controls) >= fl.cfg.MaxItems {
		return false
	}
	if fl.cfg.NewItem == nil {
		return false
	}
	ctrl := fl.cfg.NewItem(len(fl.controls))
	if ctrl == nil {
		return false
	}
	return fl.AddItem(ctrl)
}

// AddItem 追加一个已有控件行。
func (fl *FormList) AddItem(ctrl fyne.CanvasObject) bool {
	if ctrl == nil {
		return false
	}
	if fl.cfg.MaxItems > 0 && len(fl.controls) >= fl.cfg.MaxItems {
		return false
	}
	fl.controls = append(fl.controls, ctrl)
	idx := len(fl.controls) - 1
	fl.rebuild()
	if fl.cfg.OnAdd != nil {
		fl.cfg.OnAdd(idx)
	}
	if fl.cfg.OnChanged != nil {
		fl.cfg.OnChanged(len(fl.controls))
	}
	return true
}

// Remove 删除指定行；若低于 MinItems 或索引越界返回 false。
func (fl *FormList) Remove(index int) bool {
	if index < 0 || index >= len(fl.controls) {
		return false
	}
	if len(fl.controls) <= fl.cfg.MinItems {
		return false
	}
	removed := fl.controls[index]
	fl.controls = append(fl.controls[:index], fl.controls[index+1:]...)
	fl.rebuild()
	if fl.cfg.OnRemove != nil {
		fl.cfg.OnRemove(index, removed)
	}
	if fl.cfg.OnChanged != nil {
		fl.cfg.OnChanged(len(fl.controls))
	}
	return true
}

func (fl *FormList) rebuild() {
	if fl.render != nil {
		fl.render.rebuild()
	}
	ms := fl.MinSize()
	if ms.Height > 0 {
		fl.Resize(fyne.NewSize(maxFloat(fl.Size().Width, ms.Width), ms.Height))
	}
	fl.Refresh()
	relayoutParents(fl)
}

// relayoutParents 在动态高度变化后通知外层 Container 重新布局，避免下方控件重叠。
func relayoutParents(obj fyne.CanvasObject) {
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	c := app.Driver().CanvasForObject(obj)
	if c == nil || c.Content() == nil {
		return
	}
	var chain []*fyne.Container
	var find func(o fyne.CanvasObject) bool
	find = func(o fyne.CanvasObject) bool {
		if o == obj {
			return true
		}
		ctr, ok := o.(*fyne.Container)
		if !ok {
			return false
		}
		for _, ch := range ctr.Objects {
			if find(ch) {
				chain = append(chain, ctr)
				return true
			}
		}
		return false
	}
	if !find(c.Content()) {
		return
	}
	for _, ctr := range chain {
		if ctr.Layout != nil {
			ctr.Layout.Layout(ctr.Objects, ctr.Size())
		}
	}
}

func (fl *FormList) CreateRenderer() fyne.WidgetRenderer {
	if fl.render == nil {
		fl.render = &formListRenderer{owner: fl}
		fl.render.rebuild()
	}
	return fl.render
}

type formListRenderer struct {
	owner   *FormList
	buttons []*IconButton
}

func (r *formListRenderer) rebuild() {
	fl := r.owner
	r.buttons = make([]*IconButton, len(fl.controls))
	canRemove := len(fl.controls) > fl.cfg.MinItems
	for i := range fl.controls {
		idx := i
		r.buttons[i] = NewIconButton(IconButtonConfig{
			Icon:     IconTrash,
			Size:     14,
			Box:      28,
			Danger:   true,
			Disabled: !canRemove,
			OnTapped: func() { fl.Remove(idx) },
		})
	}
	fl.addBtn.SetDisabled(fl.cfg.MaxItems > 0 && len(fl.controls) >= fl.cfg.MaxItems)
}

func (r *formListRenderer) Layout(size fyne.Size) {
	fl := r.owner
	y := float32(0)
	for i, ctrl := range fl.controls {
		h := ctrl.MinSize().Height
		if h <= 0 {
			h = 32
		}
		ctrl.Resize(fyne.NewSize(size.Width-36, h))
		ctrl.Move(fyne.NewPos(0, y))
		if i < len(r.buttons) {
			r.buttons[i].Resize(fyne.NewSize(28, 28))
			r.buttons[i].Move(fyne.NewPos(size.Width-28, y+(h-28)/2))
		}
		y += h + 8
	}
	if y > 0 {
		y += 4
	}
	fl.addBtn.Resize(fyne.NewSize(minFloat(160, size.Width), 32))
	fl.addBtn.Move(fyne.NewPos(0, y))
}

func (r *formListRenderer) MinSize() fyne.Size {
	fl := r.owner
	w := float32(220)
	h := float32(0)
	for _, ctrl := range fl.controls {
		ms := ctrl.MinSize()
		if ms.Width+36 > w {
			w = ms.Width + 36
		}
		ch := ms.Height
		if ch <= 0 {
			ch = 32
		}
		h += ch + 8
	}
	if h > 0 {
		h += 4
	}
	h += 32
	return fyne.NewSize(w, h)
}

func (r *formListRenderer) Refresh() {
	fl := r.owner
	if len(r.buttons) != len(fl.controls) {
		r.rebuild()
	}
	r.Layout(fl.Size())
	for _, c := range fl.controls {
		c.Refresh()
	}
	fl.addBtn.Refresh()
	for _, b := range r.buttons {
		b.Refresh()
	}
}

func (r *formListRenderer) Objects() []fyne.CanvasObject {
	fl := r.owner
	objs := make([]fyne.CanvasObject, 0, len(fl.controls)*2+1)
	for i, c := range fl.controls {
		objs = append(objs, c)
		if i < len(r.buttons) {
			objs = append(objs, r.buttons[i])
		}
	}
	objs = append(objs, fl.addBtn)
	return objs
}

func (r *formListRenderer) Destroy() {}

func minFloat(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
