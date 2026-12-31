package fyneui

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// tableFilterPanel 是表头列筛选弹层：多选值切换，底部提供「清除筛选」。
type tableFilterPanel struct {
	widget.BaseWidget
	mu      sync.RWMutex
	table   *Table
	colKey  string
	options []string
	hover   int
	render  *tableFilterRenderer
}

const tableFilterRowH float32 = 32

var (
	_ fyne.Tappable      = (*tableFilterPanel)(nil)
	_ desktop.Hoverable  = (*tableFilterPanel)(nil)
	_ desktop.Cursorable = (*tableFilterPanel)(nil)
)

func newTableFilterPanel(t *Table, colKey string, options []string) *tableFilterPanel {
	p := &tableFilterPanel{table: t, colKey: colKey, options: append([]string(nil), options...), hover: -1}
	p.ExtendBaseWidget(p)
	return p
}

func (p *tableFilterPanel) minHeight() float32 {
	n := len(p.options)
	if n == 0 {
		return 4 + tableFilterRowH + 8
	}
	// 最多展示 9 项，超出由表头筛选不支持滚动时截断为 9 项；常见列值不会过多。
	if n > 9 {
		n = 9
	}
	return 4 + float32(n)*tableFilterRowH + tableFilterRowH + 4
}

func (p *tableFilterPanel) CreateRenderer() fyne.WidgetRenderer {
	r := &tableFilterRenderer{owner: p}
	p.render = r
	r.rebuild()
	return r
}

type tableFilterRenderer struct {
	owner    *tableFilterPanel
	bg       *canvas.Rectangle
	rowRects []rectBox
	objects  []fyne.CanvasObject
}

func (r *tableFilterRenderer) rebuild() {
	p := r.owner
	p.mu.RLock()
	opts := append([]string(nil), p.options...)
	if len(opts) > 9 {
		opts = opts[:9]
	}
	hover := p.hover
	p.mu.RUnlock()
	pal := paletteOfWidget(p)
	r.bg = newRoundRect(pal.MenuBg, pal.Border, 1, uikit.RadiusLG)
	r.objects = []fyne.CanvasObject{r.bg}
	r.rowRects = nil
	if len(opts) == 0 {
		txt := textObj("无可筛选值", uikit.FS13, pal.Text3, false)
		txt.Move(fyne.NewPos(12, 4+(tableFilterRowH-18)/2))
		r.objects = append(r.objects, txt)
		return
	}
	active := map[string]bool{}
	if p.table != nil {
		for k, v := range p.table.filters[p.colKey] {
			if v {
				active[k] = true
			}
		}
	}
	for i, opt := range opts {
		y := float32(4) + float32(i)*tableFilterRowH
		r.rowRects = append(r.rowRects, rectBox{x: 4, y: y, w: 212, h: tableFilterRowH})
		bg := newRoundRect(pal.MenuBg, pal.Border, 0, uikit.RadiusSM)
		if i == hover {
			bg.FillColor = pal.Hover
		}
		bg.Refresh()
		r.objects = append(r.objects, bg)
		txt := textObj(opt, uikit.FS13, pal.Text, active[opt])
		txt.Move(fyne.NewPos(12, y+(tableFilterRowH-measure(opt, uikit.FS13, false).Height)/2))
		r.objects = append(r.objects, txt)
		if active[opt] {
			chk := canvas.NewImageFromResource(IconResource(IconCheck, pal.Accent))
			chk.FillMode = canvas.ImageFillContain
			chk.Resize(fyne.NewSize(13, 13))
			chk.Move(fyne.NewPos(196, y+(tableFilterRowH-13)/2))
			r.objects = append(r.objects, chk)
		}
	}
	clearY := float32(4) + float32(len(opts))*tableFilterRowH
	r.rowRects = append(r.rowRects, rectBox{x: 4, y: clearY, w: 212, h: tableFilterRowH})
	line := canvas.NewRectangle(pal.Border)
	line.Resize(fyne.NewSize(212, 1))
	line.Move(fyne.NewPos(4, clearY))
	r.objects = append(r.objects, line)
	clear := textObj("清除筛选", uikit.FS13, pal.Accent, false)
	clear.Move(fyne.NewPos(12, clearY+(tableFilterRowH-measure("清除筛选", uikit.FS13, false).Height)/2))
	r.objects = append(r.objects, clear)
}

func (r *tableFilterRenderer) Layout(size fyne.Size) {
	if r.bg != nil {
		r.bg.Resize(size)
		r.bg.Move(fyne.NewPos(0, 0))
	}
	p := r.owner
	n := len(p.options)
	if n > 9 {
		n = 9
	}
	innerW := size.Width - 8
	if len(r.rowRects) == n+1 && n > 0 {
		for i := range r.rowRects {
			y := float32(4) + float32(i)*tableFilterRowH
			r.rowRects[i] = rectBox{x: 4, y: y, w: innerW, h: tableFilterRowH}
		}
	}
}

func (r *tableFilterRenderer) MinSize() fyne.Size {
	return fyne.NewSize(220, r.owner.minHeight())
}

func (r *tableFilterRenderer) Refresh() {
	r.rebuild()
	r.Layout(r.owner.Size())
}

func (r *tableFilterRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *tableFilterRenderer) Destroy()                     {}

func (p *tableFilterPanel) Tapped(ev *fyne.PointEvent) {
	if ev == nil || p.render == nil {
		return
	}
	n := len(p.options)
	if n > 9 {
		n = 9
	}
	if n == 0 {
		return
	}
	y := ev.Position.Y
	idx := -1
	if y >= 4 {
		idx = int((y - 4) / tableFilterRowH)
	}
	if idx < 0 || idx > n {
		return
	}
	if idx == n {
		p.table.ClearFilter(p.colKey)
		p.table.closeFilterPopup()
		return
	}
	p.table.toggleFilterValue(p.colKey, p.options[idx])
	p.Refresh()
}

func (p *tableFilterPanel) updateHover(pos fyne.Position) {
	n := len(p.options)
	if n > 9 {
		n = 9
	}
	idx := -1
	if n > 0 && pos.Y >= 4 {
		i := int((pos.Y - 4) / tableFilterRowH)
		if i >= 0 && i <= n {
			idx = i
		}
	}
	p.mu.Lock()
	changed := idx != p.hover
	p.hover = idx
	p.mu.Unlock()
	if changed {
		p.Refresh()
	}
}

func (p *tableFilterPanel) MouseIn(e *desktop.MouseEvent) {
	if e != nil {
		p.updateHover(e.Position)
	}
}
func (p *tableFilterPanel) MouseMoved(e *desktop.MouseEvent) {
	if e != nil {
		p.updateHover(e.Position)
	}
}
func (p *tableFilterPanel) MouseOut() {
	p.mu.Lock()
	changed := p.hover != -1
	p.hover = -1
	p.mu.Unlock()
	if changed {
		p.Refresh()
	}
}
func (p *tableFilterPanel) Cursor() desktop.Cursor { return desktop.PointerCursor }
