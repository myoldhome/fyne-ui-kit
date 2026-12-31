package fyneui

import (
	"fmt"
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

const (
	periodW       float32 = 264
	periodPad     float32 = 12
	periodHeaderH float32 = 30
	periodCellH   float32 = 36
)

// periodPanel 是月份 / 年份选择弹层（供 DatePicker 的 month / year 模式使用）。
type periodPanel struct {
	widget.BaseWidget
	mu           sync.RWMutex
	mode         string // month / year
	anchorYear   int    // month: 当前年；year: 十年段起始年
	selected     time.Time
	disabledDate func(time.Time) bool
	hover        int // 0..n-1；100 上一个；101 下一个；-1
	onPick       func(time.Time)
	render       *periodPanelRenderer
}

var (
	_ fyne.Tappable      = (*periodPanel)(nil)
	_ desktop.Hoverable  = (*periodPanel)(nil)
	_ desktop.Cursorable = (*periodPanel)(nil)
)

func newPeriodPanel(mode string, base, selected time.Time, disabledDate func(time.Time) bool, onPick func(time.Time)) *periodPanel {
	p := &periodPanel{mode: mode, selected: selected, disabledDate: disabledDate, onPick: onPick, hover: -1}
	if mode == "year" {
		p.anchorYear = (base.Year() / 10) * 10
	} else {
		p.anchorYear = base.Year()
	}
	p.ExtendBaseWidget(p)
	return p
}

func (p *periodPanel) cols() int {
	if p.mode == "year" {
		return 5
	}
	return 4
}

func (p *periodPanel) count() int {
	if p.mode == "year" {
		return 10
	}
	return 12
}

func (p *periodPanel) cellDate(i int) time.Time {
	if p.mode == "year" {
		return time.Date(p.anchorYear+i, 1, 1, 0, 0, 0, 0, time.Local)
	}
	return time.Date(p.anchorYear, time.Month(i+1), 1, 0, 0, 0, 0, time.Local)
}

func (p *periodPanel) cellLabel(i int) string {
	if p.mode == "year" {
		return fmt.Sprintf("%d", p.anchorYear+i)
	}
	return fmt.Sprintf("%d月", i+1)
}

func (p *periodPanel) isSelected(i int) bool {
	if p.selected.IsZero() {
		return false
	}
	if p.mode == "year" {
		return p.selected.Year() == p.anchorYear+i
	}
	return p.selected.Year() == p.anchorYear && int(p.selected.Month()) == i+1
}

func (p *periodPanel) cellDisabled(i int) bool {
	return p.disabledDate != nil && p.disabledDate(p.cellDate(i))
}

func (p *periodPanel) shift(delta int) {
	p.mu.Lock()
	if p.mode == "year" {
		p.anchorYear += delta * 10
	} else {
		p.anchorYear += delta
	}
	p.mu.Unlock()
	p.Refresh()
}

func (p *periodPanel) title() string {
	if p.mode == "year" {
		return fmt.Sprintf("%d-%d", p.anchorYear, p.anchorYear+9)
	}
	return fmt.Sprintf("%d年", p.anchorYear)
}

func (p *periodPanel) panelHeight() float32 {
	rows := (p.count() + p.cols() - 1) / p.cols()
	return periodPad + periodHeaderH + 4 + float32(rows)*periodCellH + 10
}

func (p *periodPanel) CreateRenderer() fyne.WidgetRenderer {
	if p.render == nil {
		r := &periodPanelRenderer{owner: p}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
		r.hoverRect = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusMD)
		r.selRect = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusMD)
		r.title = textObj("", uikit.FS13, color.Black, true)
		r.prev = canvas.NewImageFromResource(nil)
		r.prev.FillMode = canvas.ImageFillContain
		r.next = canvas.NewImageFromResource(nil)
		r.next.FillMode = canvas.ImageFillContain
		r.objects = []fyne.CanvasObject{r.bg, r.hoverRect, r.selRect, r.title, r.prev, r.next}
		r.cellTexts = make([]*canvas.Text, p.count())
		for i := range r.cellTexts {
			t := textObj(p.cellLabel(i), uikit.FS13, color.Black, false)
			t.Alignment = fyne.TextAlignCenter
			r.cellTexts[i] = t
			r.objects = append(r.objects, t)
		}
		p.render = r
		r.sync()
	}
	return p.render
}

type periodPanelRenderer struct {
	owner     *periodPanel
	bg        *canvas.Rectangle
	hoverRect *canvas.Rectangle
	selRect   *canvas.Rectangle
	title     *canvas.Text
	prev      *canvas.Image
	next      *canvas.Image
	cellTexts []*canvas.Text
	cellRects []rectBox
	prevRect  rectBox
	nextRect  rectBox
	objects   []fyne.CanvasObject
}

func (r *periodPanelRenderer) sync() {
	p := r.owner
	p.mu.RLock()
	title := p.title()
	hover := p.hover
	sel := -1
	for i := 0; i < p.count(); i++ {
		if p.isSelected(i) {
			sel = i
			break
		}
	}
	disabled := make([]bool, p.count())
	for i := range disabled {
		disabled[i] = p.cellDisabled(i)
	}
	p.mu.RUnlock()
	tok := paletteOfWidget(p)
	r.bg.FillColor = tok.MenuBg
	r.bg.StrokeColor = tok.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusLG
	r.bg.Refresh()
	r.title.Text = title
	r.title.Color = tok.Text
	r.title.Refresh()
	icCol := tok.Text2
	if hover == 100 || hover == 101 {
		icCol = tok.Text
	}
	r.prev.Resource = IconResource(IconChevronLeft, icCol)
	r.next.Resource = IconResource(IconChevronRight, icCol)
	r.prev.Refresh()
	r.next.Refresh()
	for i, t := range r.cellTexts {
		col := tok.Text
		if i == sel {
			col = tok.AccentText
		} else if disabled[i] {
			col = tok.Idle
		}
		t.Color = col
		t.TextStyle = fyne.TextStyle{Bold: i == sel}
		t.Refresh()
	}
	r.syncRects()
}

func (r *periodPanelRenderer) cellRect(i int) rectBox {
	p := r.owner
	cols := p.cols()
	gridW := periodW - periodPad*2
	gap := float32(4)
	cellW := (gridW - gap*float32(cols-1)) / float32(cols)
	y0 := periodPad + periodHeaderH + 4
	return rectBox{
		x: periodPad + float32(i%cols)*(cellW+gap),
		y: y0 + float32(i/cols)*periodCellH,
		w: cellW,
		h: periodCellH,
	}
}

func (r *periodPanelRenderer) syncRects() {
	p := r.owner
	p.mu.RLock()
	count := p.count()
	hover := p.hover
	selected := -1
	for i := 0; i < count; i++ {
		if p.isSelected(i) {
			selected = i
			break
		}
	}
	p.mu.RUnlock()
	r.cellRects = make([]rectBox, count)
	for i := 0; i < count; i++ {
		r.cellRects[i] = r.cellRect(i)
	}
	if selected >= 0 && selected < count {
		cr := r.cellRects[selected]
		r.selRect.FillColor = paletteOfWidget(p).Accent
		r.selRect.Resize(fyne.NewSize(cr.w-12, 28))
		r.selRect.Move(fyne.NewPos(cr.x+6, cr.y+(periodCellH-28)/2))
		r.selRect.Show()
		r.selRect.Refresh()
	} else {
		r.selRect.Hide()
	}
	if hover >= 0 && hover < count {
		cr := r.cellRects[hover]
		if p.cellDisabled(hover) {
			r.hoverRect.Hide()
		} else {
			r.hoverRect.FillColor = paletteOfWidget(p).Hover
			r.hoverRect.Resize(fyne.NewSize(cr.w-12, 28))
			r.hoverRect.Move(fyne.NewPos(cr.x+6, cr.y+(periodCellH-28)/2))
			r.hoverRect.Show()
			r.hoverRect.Refresh()
		}
	} else {
		r.hoverRect.Hide()
	}
	r.Layout(p.Size())
}

func (r *periodPanelRenderer) Layout(size fyne.Size) {
	p := r.owner
	h := p.panelHeight()
	r.bg.Resize(fyne.NewSize(periodW, h))
	r.bg.Move(fyne.NewPos(0, 0))
	th := measure("2026年", calTitleFS, true).Height
	tw := measure(r.title.Text, calTitleFS, true).Width + 4
	r.title.Resize(fyne.NewSize(tw, th))
	r.title.Move(fyne.NewPos((periodW-tw)/2, periodPad+(periodHeaderH-th)/2))
	r.prevRect = rectBox{x: periodPad, y: periodPad, w: 28, h: periodHeaderH}
	r.nextRect = rectBox{x: periodW - periodPad - 28, y: periodPad, w: 28, h: periodHeaderH}
	r.prev.Resize(fyne.NewSize(14, 14))
	r.prev.Move(fyne.NewPos(r.prevRect.x+7, r.prevRect.y+(periodHeaderH-14)/2))
	r.next.Resize(fyne.NewSize(14, 14))
	r.next.Move(fyne.NewPos(r.nextRect.x+7, r.nextRect.y+(periodHeaderH-14)/2))
	lh := measure("12月", uikit.FS13, false).Height
	for i, cr := range r.cellRects {
		if i < len(r.cellTexts) {
			r.cellTexts[i].Resize(fyne.NewSize(cr.w, lh))
			r.cellTexts[i].Move(fyne.NewPos(cr.x, cr.y+(periodCellH-lh)/2))
		}
	}
}

func (r *periodPanelRenderer) MinSize() fyne.Size {
	p := r.owner
	return fyne.NewSize(periodW, p.panelHeight())
}

func (r *periodPanelRenderer) Refresh() {
	r.sync()
	r.bg.Refresh()
	r.hoverRect.Refresh()
	r.selRect.Refresh()
}

func (r *periodPanelRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *periodPanelRenderer) Destroy()                     {}

func (p *periodPanel) Tapped(ev *fyne.PointEvent) {
	if ev == nil || p.render == nil {
		return
	}
	in := func(r rectBox) bool {
		return ev.Position.X >= r.x && ev.Position.X <= r.x+r.w && ev.Position.Y >= r.y && ev.Position.Y <= r.y+r.h
	}
	if in(p.render.prevRect) {
		p.shift(-1)
		return
	}
	if in(p.render.nextRect) {
		p.shift(1)
		return
	}
	for i, cr := range p.render.cellRects {
		if !in(cr) {
			continue
		}
		if p.cellDisabled(i) {
			return
		}
		dt := p.cellDate(i)
		if p.onPick != nil {
			p.onPick(dt)
		}
		return
	}
}

func (p *periodPanel) MouseIn(e *desktop.MouseEvent)    { p.updateHover(e) }
func (p *periodPanel) MouseMoved(e *desktop.MouseEvent) { p.updateHover(e) }
func (p *periodPanel) MouseOut() {
	p.mu.Lock()
	changed := p.hover != -1
	p.hover = -1
	p.mu.Unlock()
	if changed {
		p.Refresh()
	}
}

func (p *periodPanel) updateHover(e *desktop.MouseEvent) {
	if e == nil || p.render == nil {
		return
	}
	pos := e.Position
	in := func(r rectBox) bool {
		return pos.X >= r.x && pos.X <= r.x+r.w && pos.Y >= r.y && pos.Y <= r.y+r.h
	}
	idx := -1
	if in(p.render.prevRect) {
		idx = 100
	} else if in(p.render.nextRect) {
		idx = 101
	} else {
		for i, cr := range p.render.cellRects {
			if in(cr) {
				idx = i
				break
			}
		}
	}
	p.mu.Lock()
	changed := p.hover != idx
	p.hover = idx
	p.mu.Unlock()
	if changed {
		p.Refresh()
	}
}

func (p *periodPanel) Cursor() desktop.Cursor {
	p.mu.RLock()
	h := p.hover
	p.mu.RUnlock()
	if h >= 0 && h < p.count() && p.cellDisabled(h) {
		return desktop.DefaultCursor
	}
	if h >= 0 {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}
