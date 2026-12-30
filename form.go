package fyneui

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// FormItem 是表单项：标签（可带必填星号）、控件、辅助说明与校验函数。
type FormItem struct {
	Label    string
	Required bool
	Control  fyne.CanvasObject
	Help     string
	Validate func() error
}

// FormLayout 是表单排布方式（对应 Ant Design Form 的 layout）。
type FormLayout int

const (
	FormVertical   FormLayout = iota // 标签在上、控件在下（默认）
	FormHorizontal                   // 标签在左、控件在右
	FormInline                       // 标签与控件同一行并自动换行
)

// Form 是表单容器，负责统一布局和校验提示。
type Form struct {
	widget.BaseWidget
	mu         sync.RWMutex
	items      []FormItem
	errs       []string
	layout     FormLayout
	labelWidth float32
	render     *formRenderer
}

// NewForm 创建表单。
func NewForm(items ...FormItem) *Form {
	f := &Form{items: append([]FormItem(nil), items...), errs: make([]string, len(items)), labelWidth: 96}
	f.ExtendBaseWidget(f)
	return f
}

// SetLayout 设置表单排布方式（FormVertical / FormHorizontal / FormInline）。
func (f *Form) SetLayout(layout FormLayout) {
	f.mu.Lock()
	f.layout = layout
	f.mu.Unlock()
	f.Refresh()
}

// SetLabelWidth 设置横向表单的标签列宽（默认 96px）。
func (f *Form) SetLabelWidth(w float32) {
	if w <= 0 {
		w = 96
	}
	f.mu.Lock()
	f.labelWidth = w
	f.mu.Unlock()
	f.Refresh()
}

// AddItem 追加一个表单项，返回其索引。
func (f *Form) AddItem(it FormItem) int {
	f.mu.Lock()
	f.items = append(f.items, it)
	f.errs = append(f.errs, "")
	idx := len(f.items) - 1
	f.mu.Unlock()
	if f.render != nil {
		f.render.rebuild()
	}
	f.Refresh()
	return idx
}

// RemoveItem 移除指定索引的表单项，返回是否成功。
func (f *Form) RemoveItem(index int) bool {
	f.mu.Lock()
	if index < 0 || index >= len(f.items) {
		f.mu.Unlock()
		return false
	}
	f.items = append(f.items[:index], f.items[index+1:]...)
	f.errs = append(f.errs[:index], f.errs[index+1:]...)
	f.mu.Unlock()
	if f.render != nil {
		f.render.rebuild()
	}
	f.Refresh()
	return true
}

// Count 返回表单项数量。
func (f *Form) Count() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.items)
}

// Item 返回指定索引的表单项（索引越界时返回零值）。
func (f *Form) Item(index int) FormItem {
	f.mu.RLock()
	defer f.mu.RUnlock()
	if index < 0 || index >= len(f.items) {
		return FormItem{}
	}
	return f.items[index]
}

// ResetErrors 清空所有错误信息。
func (f *Form) ResetErrors() {
	f.mu.Lock()
	for i := range f.errs {
		f.errs[i] = ""
	}
	f.mu.Unlock()
	f.Refresh()
}

// Validate 执行所有表单项的校验函数；返回 true 表示全部通过。
// 错误信息会显示在对应控件下方。
func (f *Form) Validate() bool {
	f.mu.RLock()
	items := append([]FormItem(nil), f.items...)
	f.mu.RUnlock()
	errs := make([]string, len(items))
	ok := true
	for i, it := range items {
		if it.Validate != nil {
			if err := it.Validate(); err != nil {
				errs[i] = err.Error()
				ok = false
			}
		}
	}
	f.mu.Lock()
	f.errs = errs
	f.mu.Unlock()
	f.Refresh()
	return ok
}

// Error 返回第 index 项当前的错误信息。
func (f *Form) Error(index int) string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	if index < 0 || index >= len(f.errs) {
		return ""
	}
	return f.errs[index]
}

// SetError 手动设置某项错误文字（传空串清除）。
func (f *Form) SetError(index int, msg string) {
	f.mu.Lock()
	if index < 0 || index >= len(f.errs) {
		f.mu.Unlock()
		return
	}
	f.errs[index] = msg
	f.mu.Unlock()
	f.Refresh()
}

func (f *Form) CreateRenderer() fyne.WidgetRenderer {
	if f.render == nil {
		r := &formRenderer{owner: f}
		r.rebuild()
		f.render = r
		f.sync()
	}
	return f.render
}

func (f *Form) apply() { f.sync() }

func (f *Form) sync() {
	r := f.render
	if r == nil {
		return
	}
	p := paletteOfWidget(f)
	f.mu.RLock()
	items := append([]FormItem(nil), f.items...)
	errs := append([]string(nil), f.errs...)
	f.mu.RUnlock()
	if len(r.rows) != len(items) {
		r.rebuild()
	}
	for i := range items {
		if i >= len(r.rows) {
			break
		}
		row := r.rows[i]
		row.label.Color = p.Text2
		row.star.Color = p.Error
		row.msg.TextSize = uikit.FS12
		if i < len(errs) && errs[i] != "" {
			row.msg.Text = errs[i]
			row.msg.Color = p.ErrorText
		} else {
			row.msg.Text = items[i].Help
			row.msg.Color = p.Text3
		}
		if row.msg.Text == "" {
			row.msg.Hide()
		} else {
			row.msg.Show()
		}
		if items[i].Required {
			row.star.Show()
		} else {
			row.star.Hide()
		}
		row.label.Refresh()
		row.star.Refresh()
		row.msg.Refresh()
	}
}

type formRowObjects struct {
	label *canvas.Text
	star  *canvas.Text
	msg   *canvas.Text
}

type formRenderer struct {
	owner *Form
	rows  []formRowObjects
}

func (r *formRenderer) rebuild() {
	r.owner.mu.RLock()
	items := append([]FormItem(nil), r.owner.items...)
	r.owner.mu.RUnlock()
	r.rows = make([]formRowObjects, len(items))
	for i, it := range items {
		row := formRowObjects{
			label: textObj(it.Label, uikit.FS13, color.Black, false),
			star:  textObj("*", uikit.FS13, color.Black, true),
			msg:   textObj("", uikit.FS12, color.Black, false),
		}
		if !it.Required {
			row.star.Hide()
		}
		row.msg.Hide()
		r.rows[i] = row
	}
}

func (r *formRenderer) labelWidth(i int) float32 {
	r.owner.mu.RLock()
	label := ""
	if i >= 0 && i < len(r.owner.items) {
		label = r.owner.items[i].Label
	}
	r.owner.mu.RUnlock()
	return measure(label, uikit.FS13, false).Width + 2
}

func (r *formRenderer) msgHeight(i int) float32 {
	r.owner.mu.RLock()
	defer r.owner.mu.RUnlock()
	if i < 0 || i >= len(r.owner.items) {
		return 0
	}
	it := r.owner.items[i]
	hasErr := i < len(r.owner.errs) && r.owner.errs[i] != ""
	if it.Help == "" && !hasErr {
		return 0
	}
	return measure("", uikit.FS12, false).Height + 2
}

func (r *formRenderer) Layout(size fyne.Size) {
	r.owner.mu.RLock()
	items := append([]FormItem(nil), r.owner.items...)
	layout := r.owner.layout
	labelWidth := r.owner.labelWidth
	r.owner.mu.RUnlock()
	if labelWidth <= 0 {
		labelWidth = 96
	}
	switch layout {
	case FormHorizontal:
		r.layoutHorizontal(items, size, labelWidth)
	case FormInline:
		r.layoutInline(items, size)
	default:
		r.layoutVertical(items, size)
	}
}

func (r *formRenderer) layoutVertical(items []FormItem, size fyne.Size) {
	y := float32(0)
	const labelH float32 = 20
	for i, it := range items {
		if i >= len(r.rows) {
			break
		}
		row := r.rows[i]
		lw := r.labelWidth(i)
		row.label.Resize(fyne.NewSize(lw, labelH))
		row.label.Move(fyne.NewPos(0, y))
		if it.Required {
			row.star.Resize(fyne.NewSize(8, labelH))
			row.star.Move(fyne.NewPos(lw+2, y))
		}
		y += labelH + uikit.Spacing1
		if it.Control != nil {
			ch := it.Control.MinSize().Height
			it.Control.Resize(fyne.NewSize(size.Width, ch))
			it.Control.Move(fyne.NewPos(0, y))
			y += ch + uikit.Spacing1
		}
		if mh := r.msgHeight(i); mh > 0 {
			row.msg.Show()
			row.msg.Resize(fyne.NewSize(size.Width, mh))
			row.msg.Move(fyne.NewPos(0, y))
			y += mh
		} else {
			row.msg.Hide()
		}
		y += uikit.Spacing3
	}
}

func (r *formRenderer) layoutHorizontal(items []FormItem, size fyne.Size, labelWidth float32) {
	if labelWidth > size.Width-120 {
		labelWidth = size.Width - 120
	}
	if labelWidth < 48 {
		labelWidth = 48
	}
	ctrlW := size.Width - labelWidth
	if ctrlW < 0 {
		ctrlW = 0
	}
	y := float32(0)
	const labelH float32 = 20
	for i, it := range items {
		if i >= len(r.rows) {
			break
		}
		row := r.rows[i]
		ctrlH := labelH
		if it.Control != nil {
			ctrlH = it.Control.MinSize().Height
		}
		rowH := ctrlH
		if rowH < labelH {
			rowH = labelH
		}
		labelTextW := measure(it.Label, uikit.FS13, false).Width + 2
		if labelTextW > labelWidth-14 {
			labelTextW = labelWidth - 14
			if labelTextW < 0 {
				labelTextW = 0
			}
		}
		row.label.Resize(fyne.NewSize(labelTextW, labelH))
		row.label.Move(fyne.NewPos(0, y+(rowH-labelH)/2))
		if it.Required {
			row.star.Resize(fyne.NewSize(8, labelH))
			starX := labelTextW + 2
			if starX > labelWidth-8 {
				starX = labelWidth - 8
			}
			row.star.Move(fyne.NewPos(starX, y+(rowH-labelH)/2))
		}
		if it.Control != nil {
			it.Control.Resize(fyne.NewSize(ctrlW, ctrlH))
			it.Control.Move(fyne.NewPos(labelWidth, y))
		}
		y += rowH + uikit.Spacing1
		if mh := r.msgHeight(i); mh > 0 {
			row.msg.Show()
			row.msg.Resize(fyne.NewSize(ctrlW, mh))
			row.msg.Move(fyne.NewPos(labelWidth, y))
			y += mh
		} else {
			row.msg.Hide()
		}
		y += uikit.Spacing3
	}
}

func (r *formRenderer) layoutInline(items []FormItem, size fyne.Size) {
	const gapX float32 = 16
	const gapY float32 = 12
	const labelH float32 = 20
	x, y, rowMax := float32(0), float32(0), float32(0)
	for i, it := range items {
		if i >= len(r.rows) {
			break
		}
		row := r.rows[i]
		lw := measure(it.Label, uikit.FS13, false).Width + 2
		starW := float32(0)
		if it.Required {
			starW = 8
		}
		ctrlW := float32(160)
		ctrlH := labelH
		if it.Control != nil {
			ms := it.Control.MinSize()
			if ms.Width > ctrlW {
				ctrlW = ms.Width
			}
			if ms.Height > ctrlH {
				ctrlH = ms.Height
			}
		}
		msgH := r.msgHeight(i)
		itemW := lw + starW + 4 + ctrlW
		itemH := ctrlH
		if itemH < labelH {
			itemH = labelH
		}
		if x > 0 && x+itemW > size.Width {
			y += rowMax + gapY
			x = 0
			rowMax = 0
		}
		row.label.Resize(fyne.NewSize(lw, labelH))
		row.label.Move(fyne.NewPos(x, y+(itemH-labelH)/2))
		if it.Required {
			row.star.Resize(fyne.NewSize(8, labelH))
			row.star.Move(fyne.NewPos(x+lw+2, y+(itemH-labelH)/2))
		}
		if it.Control != nil {
			it.Control.Resize(fyne.NewSize(ctrlW, ctrlH))
			it.Control.Move(fyne.NewPos(x+lw+starW+4, y))
		}
		if msgH > 0 {
			row.msg.Show()
			row.msg.Resize(fyne.NewSize(ctrlW, msgH))
			row.msg.Move(fyne.NewPos(x+lw+starW+4, y+itemH+2))
		} else {
			row.msg.Hide()
		}
		totalH := itemH + msgH
		if msgH > 0 {
			totalH += 2
		}
		if totalH > rowMax {
			rowMax = totalH
		}
		x += itemW + gapX
	}
}

func (r *formRenderer) MinSize() fyne.Size {
	r.owner.mu.RLock()
	items := append([]FormItem(nil), r.owner.items...)
	layout := r.owner.layout
	labelWidth := r.owner.labelWidth
	r.owner.mu.RUnlock()
	if labelWidth <= 0 {
		labelWidth = 96
	}
	const labelH float32 = 20
	switch layout {
	case FormHorizontal:
		w, h := float32(labelWidth+180), float32(0)
		for i, it := range items {
			if it.Control != nil {
				if cw := labelWidth + it.Control.MinSize().Width; cw > w {
					w = cw
				}
				h += it.Control.MinSize().Height + uikit.Spacing1
			} else {
				h += labelH + uikit.Spacing1
			}
			h += r.msgHeight(i) + uikit.Spacing3
		}
		return fyne.NewSize(w, h)
	case FormInline:
		w, h := float32(0), float32(0)
		for i, it := range items {
			lw := measure(it.Label, uikit.FS13, false).Width + 10
			cw := float32(160)
			ch := labelH
			if it.Control != nil {
				if it.Control.MinSize().Width > cw {
					cw = it.Control.MinSize().Width
				}
				if it.Control.MinSize().Height > ch {
					ch = it.Control.MinSize().Height
				}
			}
			iw := lw + cw
			if i > 0 {
				w += 16
			}
			w += iw
			ih := ch + r.msgHeight(i)
			if ih > h {
				h = ih
			}
		}
		return fyne.NewSize(w, h)
	default:
		w, h := float32(220), float32(0)
		for i, it := range items {
			if lw := r.labelWidth(i) + 10; lw > w {
				w = lw
			}
			h += labelH + uikit.Spacing1
			if it.Control != nil {
				if cw := it.Control.MinSize().Width; cw > w {
					w = cw
				}
				h += it.Control.MinSize().Height + uikit.Spacing1
			}
			h += r.msgHeight(i) + uikit.Spacing3
		}
		return fyne.NewSize(w, h)
	}
}

func (r *formRenderer) Refresh() {
	r.owner.mu.RLock()
	items := append([]FormItem(nil), r.owner.items...)
	r.owner.mu.RUnlock()
	if len(r.rows) != len(items) {
		r.rebuild()
	}
	r.owner.sync()
	r.Layout(r.owner.Size())
	for i := range items {
		if items[i].Control != nil {
			items[i].Control.Refresh()
		}
	}
}

func (r *formRenderer) Objects() []fyne.CanvasObject {
	r.owner.mu.RLock()
	items := append([]FormItem(nil), r.owner.items...)
	r.owner.mu.RUnlock()
	var objs []fyne.CanvasObject
	for i, it := range items {
		if i >= len(r.rows) {
			break
		}
		row := r.rows[i]
		objs = append(objs, row.label, row.star)
		if it.Control != nil {
			objs = append(objs, it.Control)
		}
		objs = append(objs, row.msg)
	}
	return objs
}

func (r *formRenderer) Destroy() {}
