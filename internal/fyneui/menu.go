package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// MenuItem 是导航菜单项。
type MenuItem struct {
	Key       string
	Label     string
	Icon      fyne.Resource // 可选：位图/矢量图标
	IconGlyph string        // 可选：用字符作为图标（Icon 为空时生效）
	Disabled  bool
	Children  []MenuItem // 非空时作为可展开子菜单
}

// MenuConfig 是导航菜单配置。
type MenuConfig struct {
	Items    []MenuItem
	Selected string
	Width    float32 // 默认 224
	OnSelect func(key string)
}

// Menu 是垂直导航菜单（对应 Ant Design Menu 侧边栏形态）。
type Menu struct {
	widget.BaseWidget
	cfg      MenuConfig
	expanded map[string]bool
	rows     []*menuRow
	render   *menuRenderer
}

// NewMenu 创建导航菜单。
func NewMenu(cfg MenuConfig) *Menu {
	if cfg.Width <= 0 {
		cfg.Width = 224
	}
	m := &Menu{cfg: cfg, expanded: map[string]bool{}}
	m.rebuild()
	m.ExtendBaseWidget(m)
	return m
}

// SelectedKey 返回当前选中项。
func (m *Menu) SelectedKey() string { return m.cfg.Selected }

// Select 以代码方式选中某项（仅更新选中态，不触发 OnSelect；用户点击菜单项才会触发）。
func (m *Menu) Select(key string) {
	m.cfg.Selected = key
	for _, r := range m.rows {
		r.setSelected(r.key == key)
	}
}

func (m *Menu) rebuild() {
	m.rows = nil
	var walk func(items []MenuItem, depth int)
	walk = func(items []MenuItem, depth int) {
		for _, it := range items {
			row := newMenuRow(it, depth, m.cfg.Selected == it.Key, m.expanded[it.Key], m)
			m.rows = append(m.rows, row)
			if len(it.Children) > 0 && m.expanded[it.Key] {
				walk(it.Children, depth+1)
			}
		}
	}
	walk(m.cfg.Items, 0)
}

func (m *Menu) toggle(it MenuItem) {
	if len(it.Children) == 0 {
		return
	}
	m.expanded[it.Key] = !m.expanded[it.Key]
	m.rebuild()
	if m.render != nil {
		m.render.relayout()
	}
	m.Refresh()
}

func (m *Menu) selectKey(it MenuItem) {
	m.cfg.Selected = it.Key
	for _, r := range m.rows {
		r.setSelected(r.key == it.Key)
	}
	if m.cfg.OnSelect != nil {
		m.cfg.OnSelect(it.Key)
	}
}

func (m *Menu) CreateRenderer() fyne.WidgetRenderer {
	m.render = &menuRenderer{owner: m}
	return m.render
}

type menuRenderer struct {
	owner *Menu
}

const menuRowH float32 = 34

func (r *menuRenderer) relayout() {
	if r.owner.Size().Width > 0 {
		r.Layout(r.owner.Size())
	}
}

func (r *menuRenderer) Layout(size fyne.Size) {
	y := float32(0)
	for _, row := range r.owner.rows {
		row.Resize(fyne.NewSize(size.Width, menuRowH))
		row.Move(fyne.NewPos(0, y))
		y += menuRowH + 2
	}
}

func (r *menuRenderer) MinSize() fyne.Size {
	h := float32(0)
	for range r.owner.rows {
		h += menuRowH + 2
	}
	return fyne.NewSize(r.owner.cfg.Width, h)
}

func (r *menuRenderer) Refresh() {
	for _, row := range r.owner.rows {
		row.Refresh()
	}
}

func (r *menuRenderer) Objects() []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, len(r.owner.rows))
	for i, row := range r.owner.rows {
		out[i] = row
	}
	return out
}

func (r *menuRenderer) Destroy() {}

type menuRow struct {
	widget.BaseWidget
	key      string
	item     MenuItem
	depth    int
	selected bool
	hover    bool
	expanded bool
	menu     *Menu
	bg       *canvas.Rectangle
	iconImg  *canvas.Image
	iconText *canvas.Text
	label    *canvas.Text
	arrow    *canvas.Text
}

var (
	_ fyne.Tappable     = (*menuRow)(nil)
	_ desktop.Hoverable = (*menuRow)(nil)
)

func newMenuRow(it MenuItem, depth int, selected, expanded bool, menu *Menu) *menuRow {
	r := &menuRow{key: it.Key, item: it, depth: depth, selected: selected, expanded: expanded, menu: menu}
	r.ExtendBaseWidget(r)
	return r
}

func (r *menuRow) setSelected(v bool) {
	if r.selected == v {
		return
	}
	r.selected = v
	r.Refresh()
}

func (r *menuRow) CreateRenderer() fyne.WidgetRenderer {
	r.bg = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM)
	if r.item.Icon != nil {
		r.iconImg = canvas.NewImageFromResource(r.item.Icon)
		r.iconImg.FillMode = canvas.ImageFillContain
		r.iconImg.SetMinSize(fyne.NewSize(16, 16))
	} else if r.item.IconGlyph != "" {
		r.iconText = textObj(r.item.IconGlyph, uikit.FS13, color.Black, false)
		r.iconText.Alignment = fyne.TextAlignCenter
	}
	r.label = textObj(r.item.Label, uikit.FS13, color.Black, false)
	if len(r.item.Children) > 0 {
		r.arrow = textObj("▸", uikit.FS11, color.Black, false)
		if r.expanded {
			r.arrow.Text = "▾"
		}
	}
	r.apply()
	return &menuRowRenderer{owner: r}
}

func (r *menuRow) apply() {
	p := paletteOfWidget(r)
	r.bg.CornerRadius = uikit.RadiusSM
	r.bg.FillColor = color.Transparent
	if r.selected {
		r.bg.FillColor = p.AccentSoft
	} else if r.hover && !r.item.Disabled {
		r.bg.FillColor = p.Hover
	}
	r.bg.Refresh()
	textCol := p.Text2
	if r.selected {
		// 选中行使用浅色 AccentSoft 背景，文字应配 AccentSoftText（主题蓝），
		// 而不是实心主按钮用的白色 AccentText。
		textCol = p.AccentSoftText
	}
	if r.item.Disabled {
		textCol = p.Text3
	}
	r.label.Color = textCol
	r.label.TextStyle = fyne.TextStyle{Bold: r.selected}
	r.label.Refresh()
	if r.iconText != nil {
		r.iconText.Color = textCol
		r.iconText.Refresh()
	}
	if r.iconImg != nil {
		r.iconImg.Translucency = 0
		if r.item.Disabled {
			r.iconImg.Translucency = 0.38
		}
		r.iconImg.Refresh()
	}
	if r.arrow != nil {
		r.arrow.Color = p.Text3
		r.arrow.Refresh()
	}
}

func (r *menuRow) Tapped(*fyne.PointEvent) {
	if r.item.Disabled {
		return
	}
	if len(r.item.Children) > 0 {
		r.menu.toggle(r.item)
		return
	}
	r.menu.selectKey(r.item)
}

func (r *menuRow) MouseIn(*desktop.MouseEvent) {
	r.hover = true
	r.Refresh()
}

func (r *menuRow) MouseMoved(*desktop.MouseEvent) {}

func (r *menuRow) MouseOut() {
	r.hover = false
	r.Refresh()
}

type menuRowRenderer struct {
	owner *menuRow
}

func (r *menuRowRenderer) Layout(size fyne.Size) {
	row := r.owner
	row.bg.Resize(fyne.NewSize(size.Width-4, size.Height-2))
	row.bg.Move(fyne.NewPos(2, 0))
	x := float32(12) + float32(row.depth)*16
	if row.iconImg != nil || row.iconText != nil {
		if row.iconImg != nil {
			row.iconImg.Resize(fyne.NewSize(16, 16))
			row.iconImg.Move(fyne.NewPos(x, (size.Height-16)/2))
		}
		if row.iconText != nil {
			row.iconText.Resize(fyne.NewSize(18, 20))
			row.iconText.Move(fyne.NewPos(x-1, (size.Height-20)/2))
		}
		x += 16 + 8
	}
	tw := size.Width - x - 12
	if row.arrow != nil {
		row.arrow.Resize(fyne.NewSize(14, 16))
		row.arrow.Move(fyne.NewPos(size.Width-12-14, (size.Height-16)/2))
		tw -= 16
	}
	row.label.Resize(fyne.NewSize(tw, 20))
	row.label.Move(fyne.NewPos(x, (size.Height-20)/2))
}

func (r *menuRowRenderer) MinSize() fyne.Size {
	row := r.owner
	w := float32(12) + float32(row.depth)*16
	if row.iconImg != nil || row.iconText != nil {
		w += 16 + 8
	}
	w += measure(row.item.Label, uikit.FS13, true).Width + 12
	if row.arrow != nil {
		w += 16
	}
	return fyne.NewSize(w, menuRowH)
}

func (r *menuRowRenderer) Refresh() { r.owner.apply() }

func (r *menuRowRenderer) Objects() []fyne.CanvasObject {
	row := r.owner
	objs := []fyne.CanvasObject{row.bg}
	if row.iconImg != nil {
		objs = append(objs, row.iconImg)
	}
	if row.iconText != nil {
		objs = append(objs, row.iconText)
	}
	objs = append(objs, row.label)
	if row.arrow != nil {
		objs = append(objs, row.arrow)
	}
	return objs
}

func (r *menuRowRenderer) Destroy() {}
