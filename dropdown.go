package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// DropdownItem 是下拉菜单项。
type DropdownItem struct {
	Key      string
	Label    string
	Disabled bool
	Divider  bool // 为 true 时渲染为分隔线（忽略其他字段）
}

// DropdownConfig 是下拉菜单配置。
type DropdownConfig struct {
	Label    string
	Items    []DropdownItem
	OnSelect func(key string)
}

// Dropdown 是点按展开的下拉操作菜单（对应 Ant Design Dropdown）。
type Dropdown struct {
	widget.BaseWidget
	cfg   DropdownConfig
	hover bool
	open  bool
	popup *widget.PopUpMenu
	items []*fyne.MenuItem
	bg    *canvas.Rectangle
	text  *canvas.Text
	arrow *canvas.Text
}

var (
	_ fyne.Tappable     = (*Dropdown)(nil)
	_ desktop.Hoverable = (*Dropdown)(nil)
)

// NewDropdown 创建下拉菜单触发器。
func NewDropdown(cfg DropdownConfig) *Dropdown {
	d := &Dropdown{cfg: cfg}
	d.ExtendBaseWidget(d)
	return d
}

func (d *Dropdown) CreateRenderer() fyne.WidgetRenderer {
	d.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
	d.text = textObj(d.cfg.Label, uikit.FS13, color.Black, false)
	d.arrow = textObj("▾", uikit.FS11, color.Black, false)
	d.arrow.Alignment = fyne.TextAlignCenter
	d.apply()
	return &dropdownRenderer{owner: d}
}

func (d *Dropdown) apply() {
	p := paletteOfWidget(d)
	fill, stroke, fg := p.Card, p.BorderStrong, p.Text
	if d.hover || d.open {
		fill, stroke, fg = p.Hover, p.BorderStrong, p.Text
	}
	d.bg.FillColor = fill
	d.bg.StrokeColor = stroke
	d.bg.StrokeWidth = 1
	d.bg.CornerRadius = uikit.RadiusMD
	d.bg.Refresh()
	d.text.Color = fg
	d.text.Refresh()
	d.arrow.Color = p.Text3
	d.arrow.Refresh()
}

func (d *Dropdown) Tapped(*fyne.PointEvent) {
	if d.open {
		return
	}
	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	c := app.Driver().CanvasForObject(d)
	if c == nil {
		return
	}
	var items []*fyne.MenuItem
	for _, it := range d.cfg.Items {
		if it.Divider {
			items = append(items, fyne.NewMenuItemSeparator())
			continue
		}
		item := it
		mi := fyne.NewMenuItem(item.Label, func() {
			if d.cfg.OnSelect != nil {
				d.cfg.OnSelect(item.Key)
			}
		})
		mi.Disabled = item.Disabled
		items = append(items, mi)
	}
	d.items = items
	menu := fyne.NewMenu("", items...)
	pop := widget.NewPopUpMenu(menu, c)
	// 注意：Fyne 的 NewPopUpMenu 默认在 OnDismiss 中调用 Hide()。
	// 覆盖 OnDismiss 时必须显式 Hide，否则点击外部或选中菜单项后
	// 全屏 OverlayContainer 不会被移除，后续所有点击都会被它拦截。
	pop.OnDismiss = func() {
		d.open = false
		if d.popup == pop {
			d.popup = nil
		}
		pop.Hide()
		d.Refresh()
	}
	d.popup = pop
	pop.ShowAtRelativePosition(fyne.NewPos(0, d.Size().Height+4), d)
	d.open = true
	d.Refresh()
}

func (d *Dropdown) MouseIn(*desktop.MouseEvent) {
	d.hover = true
	d.Refresh()
}

func (d *Dropdown) MouseMoved(*desktop.MouseEvent) {}

func (d *Dropdown) MouseOut() {
	d.hover = false
	d.Refresh()
}

type dropdownRenderer struct {
	owner *Dropdown
}

func (r *dropdownRenderer) Layout(size fyne.Size) {
	d := r.owner
	d.bg.Resize(size)
	d.bg.Move(fyne.NewPos(0, 0))
	tw := size.Width - uikit.Spacing3*2 - 12
	d.text.Resize(fyne.NewSize(tw, 20))
	d.text.Move(fyne.NewPos(uikit.Spacing3, (size.Height-20)/2))
	d.arrow.Resize(fyne.NewSize(12, 16))
	d.arrow.Move(fyne.NewPos(size.Width-uikit.Spacing3-12, (size.Height-16)/2))
}

func (r *dropdownRenderer) MinSize() fyne.Size {
	d := r.owner
	w := measure(d.cfg.Label, uikit.FS13, false).Width + uikit.Spacing3*2 + 12 + 6
	return fyne.NewSize(w, 32)
}

func (r *dropdownRenderer) Refresh() { r.owner.apply() }

func (r *dropdownRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.text, r.owner.arrow}
}

func (r *dropdownRenderer) Destroy() {}
