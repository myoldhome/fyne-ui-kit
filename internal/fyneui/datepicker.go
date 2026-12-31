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

// DatePickerConfig 是日期选择器配置。
type DatePickerConfig struct {
	Value        time.Time // 零值表示未选择
	Placeholder  string    // 默认「请选择日期 / 请选择月份 / 请选择年份」
	Format       string    // 默认按模式：2006-01-02 / 2006-01 / 2006
	Mode         string    // date（默认）/ month / year
	DisabledDate func(time.Time) bool
	Disabled     bool
	Size         Size
	OnChanged    func(time.Time)
}

// DatePicker 是日期选择器（对应 Ant Design DatePicker）：输入框样式触发 + 日历弹层。
type DatePicker struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    DatePickerConfig
	hover  bool
	popup  *widget.PopUp
	panel  *calendarPanel
	period *periodPanel
	render *datePickerRenderer
}

var (
	_ fyne.Tappable      = (*DatePicker)(nil)
	_ desktop.Hoverable  = (*DatePicker)(nil)
	_ desktop.Cursorable = (*DatePicker)(nil)
)

// NewDatePicker 创建日期选择器。
func NewDatePicker(cfg DatePickerConfig) *DatePicker {
	switch cfg.Mode {
	case "month", "year":
	default:
		cfg.Mode = "date"
	}
	if cfg.Format == "" {
		switch cfg.Mode {
		case "month":
			cfg.Format = "2006-01"
		case "year":
			cfg.Format = "2006"
		default:
			cfg.Format = "2006-01-02"
		}
	}
	if cfg.Placeholder == "" {
		switch cfg.Mode {
		case "month":
			cfg.Placeholder = "请选择月份"
		case "year":
			cfg.Placeholder = "请选择年份"
		default:
			cfg.Placeholder = "请选择日期"
		}
	}
	if cfg.Mode == "date" {
		cfg.Value = dayOnly(cfg.Value)
	}
	d := &DatePicker{cfg: cfg}
	d.ExtendBaseWidget(d)
	return d
}

// Date 返回当前选中的日期（零值表示未选择）。
func (d *DatePicker) Date() time.Time {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.cfg.Value
}

// SetDate 设置日期（不触发 OnChanged）；日期模式下归一为本地零点，与日历格的「按日」比较保持一致。
func (d *DatePicker) SetDate(t time.Time) {
	d.mu.Lock()
	if d.cfg.Mode == "date" {
		t = dayOnly(t)
	}
	d.cfg.Value = t
	d.mu.Unlock()
	d.Refresh()
}

// Clear 清空日期（不触发 OnChanged）。
func (d *DatePicker) Clear() { d.SetDate(time.Time{}) }

// PopupOpen 返回日历弹层是否打开。
func (d *DatePicker) PopupOpen() bool {
	if !popupShowing(d.popup) {
		d.popup = nil
		d.panel = nil
		d.period = nil
	}
	return d.popup != nil
}

// Open 打开日历弹层。
func (d *DatePicker) Open() {
	if d == nil {
		return
	}
	d.mu.RLock()
	disabled := d.cfg.Disabled
	value := d.cfg.Value
	format := d.cfg.Format
	mode := d.cfg.Mode
	disabledDate := d.cfg.DisabledDate
	d.mu.RUnlock()
	if disabled || d.PopupOpen() {
		return
	}
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	c := app.Driver().CanvasForObject(d)
	if c == nil {
		return
	}
	base := value
	if base.IsZero() {
		base = time.Now()
	}
	if mode == "month" || mode == "year" {
		d.period = newPeriodPanel(mode, base, value, disabledDate, func(picked time.Time) {
			d.mu.Lock()
			d.cfg.Value = picked
			cb := d.cfg.OnChanged
			d.mu.Unlock()
			d.Close()
			d.Refresh()
			if cb != nil {
				cb(picked)
			}
		})
		ps := d.period.MinSize()
		pm := widget.NewPopUp(d.period, c)
		pm.Resize(ps)
		d.popup = pm
		pm.ShowAtRelativePosition(popupAnchorPos(d, ps), d)
		d.Refresh()
		return
	}
	d.panel = newCalendarPanel(base, value, format, func(picked time.Time) {
		d.mu.Lock()
		d.cfg.Value = picked
		cb := d.cfg.OnChanged
		d.mu.Unlock()
		d.Close()
		d.Refresh()
		if cb != nil {
			cb(picked)
		}
	})
	d.panel.disabledDate = disabledDate
	pm := widget.NewPopUp(d.panel, c)
	ps := d.panel.MinSize()
	pm.Resize(ps)
	d.popup = pm
	pm.ShowAtRelativePosition(popupAnchorPos(d, ps), d)
	d.Refresh()
}

// Close 关闭日历弹层。
func (d *DatePicker) Close() {
	if d.popup == nil {
		return
	}
	d.popup.Hide()
	d.popup = nil
	d.panel = nil
	d.period = nil
	d.Refresh()
}

// Tapped 点击触发框切换日历弹层。
func (d *DatePicker) Tapped(*fyne.PointEvent) {
	if d.PopupOpen() {
		d.Close()
		return
	}
	d.Open()
}

func (d *DatePicker) MouseIn(*desktop.MouseEvent)    { d.hover = true; d.Refresh() }
func (d *DatePicker) MouseMoved(*desktop.MouseEvent) {}
func (d *DatePicker) MouseOut()                      { d.hover = false; d.Refresh() }

func (d *DatePicker) Cursor() desktop.Cursor {
	d.mu.RLock()
	disabled := d.cfg.Disabled
	d.mu.RUnlock()
	if disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (d *DatePicker) CreateRenderer() fyne.WidgetRenderer {
	if d.render == nil {
		r := &datePickerRenderer{owner: d}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
		r.txt = textObj("", uikit.FS13, color.Black, false)
		r.icon = canvas.NewImageFromResource(nil)
		r.icon.FillMode = canvas.ImageFillContain
		d.render = r
		r.sync()
	}
	return d.render
}

type datePickerRenderer struct {
	owner *DatePicker
	bg    *canvas.Rectangle
	txt   *canvas.Text
	icon  *canvas.Image
}

func (r *datePickerRenderer) sync() {
	d := r.owner
	d.mu.RLock()
	cfg, hover, pm := d.cfg, d.hover, d.popup
	d.mu.RUnlock()
	open := popupShowing(pm)
	p := paletteOfWidget(d)
	fill := p.MenuBg
	if cfg.Disabled {
		fill = p.Surface1
	}
	border := p.Border
	if open || hover {
		if open {
			border = p.Accent
		} else if !cfg.Disabled {
			border = withAlpha(p.Accent, 0.55)
		}
	}
	r.bg.FillColor = fill
	r.bg.StrokeColor = border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusMD
	r.bg.Refresh()
	text := cfg.Placeholder
	col := p.Text3
	if !cfg.Value.IsZero() {
		text = cfg.Value.Format(cfg.Format)
		col = p.Text
		if cfg.Disabled {
			col = p.Text3
		}
	}
	r.txt.Text = text
	r.txt.TextSize = cfg.Size.FontSize()
	r.txt.Color = col
	r.txt.Refresh()
	icCol := p.Text3
	if open {
		icCol = p.Accent
	}
	r.icon.Resource = IconResource(IconCalendar, icCol)
	r.icon.Refresh()
}

func (r *datePickerRenderer) Layout(size fyne.Size) {
	d := r.owner
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.icon.Resize(fyne.NewSize(14, 14))
	r.icon.Move(fyne.NewPos(size.Width-uikit.Spacing4-14, (size.Height-14)/2))
	lh := measure("中", d.cfg.Size.FontSize(), false).Height
	r.txt.Resize(fyne.NewSize(size.Width-uikit.Spacing4*2-20, lh))
	r.txt.Move(fyne.NewPos(uikit.Spacing3, (size.Height-lh)/2))
}

func (r *datePickerRenderer) MinSize() fyne.Size {
	h := r.owner.cfg.Size.Height()
	if h <= 0 {
		h = uikit.ControlHeightMD
	}
	return fyne.NewSize(200, h)
}

func (r *datePickerRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
	r.bg.Refresh()
}

func (r *datePickerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.txt, r.icon}
}
func (r *datePickerRenderer) Destroy() {}

// ── 日历弹层 ────────────────────────────────────────────────────────

const (
	calW        float32 = 264
	calPad      float32 = 12
	calHeaderH  float32 = 30
	calWeekH    float32 = 20
	calCellH    float32 = 30
	calRows     int     = 6
	calHeight   float32 = calPad + calHeaderH + calWeekH + calCellH*float32(calRows) + 10
	calTitleFS  float32 = uikit.FS13
	calCellSize float32 = 28
)

var calWeekdays = []string{"一", "二", "三", "四", "五", "六", "日"}

type calendarDay struct {
	date    time.Time
	inMonth bool
}

type calendarPanel struct {
	widget.BaseWidget
	mu           sync.RWMutex
	view         time.Time // 当前显示月份的第一天
	selected     time.Time
	today        time.Time
	format       string
	disabledDate func(time.Time) bool
	onPick       func(time.Time)
	days         []calendarDay
	hover        int // 0..41 日期格；100 上一月；101 下一月；-1 无
	rangeMode    bool
	rangeAnchor  time.Time
	rangeStart   time.Time
	rangeEnd     time.Time
	onRange      func(start, end time.Time)
	render       *calendarPanelRenderer
}

var (
	_ fyne.Tappable      = (*calendarPanel)(nil)
	_ desktop.Hoverable  = (*calendarPanel)(nil)
	_ desktop.Cursorable = (*calendarPanel)(nil)
)

func newCalendarPanel(month, selected time.Time, format string, onPick func(time.Time)) *calendarPanel {
	if format == "" {
		format = "2006-01-02"
	}
	now := time.Now()
	p := &calendarPanel{
		view:     time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.Local),
		selected: dayOnly(selected),
		today:    dayOnly(now),
		format:   format,
		onPick:   onPick,
		hover:    -1,
	}
	p.rebuildDays()
	p.ExtendBaseWidget(p)
	return p
}

func dayOnly(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

func (p *calendarPanel) rebuildDays() {
	p.mu.Lock()
	defer p.mu.Unlock()
	first := p.view
	offset := (int(first.Weekday()) + 6) % 7 // 周一为一周起点
	start := first.AddDate(0, 0, -offset)
	days := make([]calendarDay, 0, calRows*7)
	for i := 0; i < calRows*7; i++ {
		d := start.AddDate(0, 0, i)
		days = append(days, calendarDay{date: d, inMonth: d.Month() == first.Month() && d.Year() == first.Year()})
	}
	p.days = days
}

func (p *calendarPanel) shiftMonth(delta int) {
	p.mu.Lock()
	p.view = p.view.AddDate(0, delta, 0)
	p.mu.Unlock()
	p.rebuildDays()
	p.Refresh()
}

func (p *calendarPanel) CreateRenderer() fyne.WidgetRenderer {
	if p.render == nil {
		r := &calendarPanelRenderer{owner: p}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
		r.hoverRect = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusMD)
		r.selRect = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusMD)
		r.endRect = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusMD)
		r.title = textObj("", calTitleFS, color.Black, true)
		r.prev = canvas.NewImageFromResource(nil)
		r.prev.FillMode = canvas.ImageFillContain
		r.next = canvas.NewImageFromResource(nil)
		r.next.FillMode = canvas.ImageFillContain
		r.objects = []fyne.CanvasObject{r.bg}
		r.rangeRects = make([]*canvas.Rectangle, calRows*7)
		for i := range r.rangeRects {
			rr := newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusMD)
			rr.Hide()
			r.rangeRects[i] = rr
			r.objects = append(r.objects, rr)
		}
		r.objects = append(r.objects, r.hoverRect, r.selRect, r.endRect, r.title, r.prev, r.next)
		r.weeks = make([]*canvas.Text, 7)
		for i, w := range calWeekdays {
			t := textObj(w, uikit.FS12, color.Black, false)
			t.Alignment = fyne.TextAlignCenter
			r.weeks[i] = t
			r.objects = append(r.objects, t)
		}
		r.dayTexts = make([]*canvas.Text, calRows*7)
		for i := range r.dayTexts {
			t := textObj("", uikit.FS13, color.Black, false)
			t.Alignment = fyne.TextAlignCenter
			r.dayTexts[i] = t
			r.objects = append(r.objects, t)
		}
		r.cellRects = make([]rectBox, calRows*7)
		p.render = r
		r.sync()
	}
	return p.render
}

type calendarPanelRenderer struct {
	owner      *calendarPanel
	bg         *canvas.Rectangle
	hoverRect  *canvas.Rectangle
	selRect    *canvas.Rectangle
	endRect    *canvas.Rectangle
	rangeRects []*canvas.Rectangle
	title      *canvas.Text
	prev       *canvas.Image
	next       *canvas.Image
	weeks      []*canvas.Text
	dayTexts   []*canvas.Text
	cellRects  []rectBox
	prevRect   rectBox
	nextRect   rectBox
	objects    []fyne.CanvasObject
}

func (r *calendarPanelRenderer) sync() {
	p := r.owner
	p.mu.RLock()
	view, selected, today, hover := p.view, p.selected, p.today, p.hover
	disabledDate := p.disabledDate
	rangeMode, rangeStart, rangeEnd := p.rangeMode, p.rangeStart, p.rangeEnd
	days := append([]calendarDay(nil), p.days...)
	p.mu.RUnlock()
	tok := paletteOfWidget(p)
	r.bg.FillColor = tok.MenuBg
	r.bg.StrokeColor = tok.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusLG
	r.bg.Refresh()
	r.title.Text = fmt.Sprintf("%d年%d月", view.Year(), int(view.Month()))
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
	for _, w := range r.weeks {
		w.Color = tok.Text3
		w.Refresh()
	}
	r.hoverRect.Hide()
	r.selRect.Hide()
	r.endRect.Hide()
	rs, re := dayOnly(rangeStart), dayOnly(rangeEnd)
	for i, dt := range days {
		if i >= len(r.dayTexts) {
			break
		}
		t := r.dayTexts[i]
		t.Text = fmt.Sprintf("%d", dt.date.Day())
		col := tok.Text
		bold := false
		disabled := disabledDate != nil && disabledDate(dt.date)
		if !dt.inMonth {
			col = tok.Text3
		}
		if dt.date.Equal(today) && !dt.date.Equal(selected) && !disabled {
			col = tok.Accent
			bold = true
		}
		if rangeMode {
			if !re.IsZero() && !dt.date.Before(rs) && !dt.date.After(re) {
				if dt.date.Equal(rs) || dt.date.Equal(re) {
					col = tok.AccentText
					bold = true
				} else {
					col = tok.AccentSoftText
				}
			}
			if !rs.IsZero() && dt.date.Equal(rs) && re.IsZero() {
				col = tok.AccentText
				bold = true
			}
		} else if !selected.IsZero() && dt.date.Equal(selected) {
			col = tok.AccentText
			bold = true
		}
		if disabled && !dt.date.Equal(selected) && !(rangeMode && dt.date.Equal(rs)) {
			col = tok.Idle
			bold = false
		}
		t.Color = col
		t.TextStyle = fyne.TextStyle{Bold: bold}
		t.Refresh()
	}
	// 位置在 Layout 中计算；此处只同步颜色与标题
	_ = hover
}

func (r *calendarPanelRenderer) cellRect(i int) rectBox {
	gridX := calPad
	cellW := (calW - calPad*2) / 7
	y0 := calPad + calHeaderH + calWeekH
	return rectBox{
		x: gridX + float32(i%7)*cellW,
		y: y0 + float32(i/7)*calCellH,
		w: cellW,
		h: calCellH,
	}
}

func (r *calendarPanelRenderer) Layout(size fyne.Size) {
	p := r.owner
	r.bg.Resize(fyne.NewSize(calW, calHeight))
	r.bg.Move(fyne.NewPos(0, 0))
	th := measure("2026年12月", calTitleFS, true).Height
	tw := measure(r.title.Text, calTitleFS, true).Width + 4
	r.title.Resize(fyne.NewSize(tw, th))
	r.title.Move(fyne.NewPos((calW-tw)/2, calPad+(calHeaderH-th)/2))
	r.prevRect = rectBox{x: calPad, y: calPad, w: 28, h: calHeaderH}
	r.nextRect = rectBox{x: calW - calPad - 28, y: calPad, w: 28, h: calHeaderH}
	r.prev.Resize(fyne.NewSize(14, 14))
	r.prev.Move(fyne.NewPos(r.prevRect.x+7, r.prevRect.y+(calHeaderH-14)/2))
	r.next.Resize(fyne.NewSize(14, 14))
	r.next.Move(fyne.NewPos(r.nextRect.x+7, r.nextRect.y+(calHeaderH-14)/2))
	weekY := calPad + calHeaderH
	cellW := (calW - calPad*2) / 7
	wh := measure("日", uikit.FS12, false).Height
	for i, w := range r.weeks {
		w.Resize(fyne.NewSize(cellW, wh))
		w.Move(fyne.NewPos(calPad+float32(i)*cellW, weekY+(calWeekH-wh)/2))
	}
	lh := measure("1", uikit.FS13, false).Height
	for i, t := range r.dayTexts {
		cr := r.cellRect(i)
		r.cellRects[i] = cr
		t.Resize(fyne.NewSize(cellW, lh))
		t.Move(fyne.NewPos(cr.x, cr.y+(calCellH-lh)/2))
	}
	p.mu.RLock()
	selected, hover, days := p.selected, p.hover, append([]calendarDay(nil), p.days...)
	rangeMode, rangeStart, rangeEnd := p.rangeMode, p.rangeStart, p.rangeEnd
	p.mu.RUnlock()
	tok := paletteOfWidget(p)
	if hover >= 0 && hover < len(days) {
		cr := r.cellRect(hover)
		r.hoverRect.FillColor = tok.Hover
		r.hoverRect.Resize(fyne.NewSize(calCellSize, calCellSize))
		r.hoverRect.Move(fyne.NewPos(cr.x+(cr.w-calCellSize)/2, cr.y+(calCellH-calCellSize)/2))
		r.hoverRect.Show()
		r.hoverRect.Refresh()
	}
	for i, rr := range r.rangeRects {
		rr.Hide()
		if rangeMode && i < len(days) {
			rs, re := dayOnly(rangeStart), dayOnly(rangeEnd)
			dt := days[i].date
			if !re.IsZero() && !dt.Before(rs) && !dt.After(re) && !dt.Equal(rs) && !dt.Equal(re) {
				cr := r.cellRect(i)
				rr.FillColor = tok.AccentSoft
				rr.Resize(fyne.NewSize(cr.w, calCellSize))
				rr.Move(fyne.NewPos(cr.x, cr.y+(calCellH-calCellSize)/2))
				rr.Show()
			}
		}
	}
	if rangeMode {
		rs, re := dayOnly(rangeStart), dayOnly(rangeEnd)
		drawEnd := func(d time.Time, rect *canvas.Rectangle) {
			if d.IsZero() {
				rect.Hide()
				return
			}
			for i, dt := range days {
				if dt.date.Equal(d) {
					cr := r.cellRect(i)
					rect.FillColor = tok.Accent
					rect.Resize(fyne.NewSize(calCellSize, calCellSize))
					rect.Move(fyne.NewPos(cr.x+(cr.w-calCellSize)/2, cr.y+(calCellH-calCellSize)/2))
					rect.Show()
					rect.Refresh()
					return
				}
			}
			rect.Hide()
		}
		drawEnd(rs, r.selRect)
		drawEnd(re, r.endRect)
	} else {
		r.endRect.Hide()
		if !selected.IsZero() {
			for i, dt := range days {
				if dt.date.Equal(selected) {
					cr := r.cellRect(i)
					r.selRect.FillColor = tok.Accent
					r.selRect.Resize(fyne.NewSize(calCellSize, calCellSize))
					r.selRect.Move(fyne.NewPos(cr.x+(cr.w-calCellSize)/2, cr.y+(calCellH-calCellSize)/2))
					r.selRect.Show()
					r.selRect.Refresh()
					break
				}
			}
		}
	}
}

func (r *calendarPanelRenderer) MinSize() fyne.Size {
	return fyne.NewSize(calW, calHeight)
}

func (r *calendarPanelRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
	r.bg.Refresh()
	r.hoverRect.Refresh()
	r.selRect.Refresh()
}

func (r *calendarPanelRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}
func (r *calendarPanelRenderer) Destroy() {}

func (p *calendarPanel) Tapped(ev *fyne.PointEvent) {
	if ev == nil || p.render == nil {
		return
	}
	pos := ev.Position
	inRect := func(r rectBox) bool {
		return pos.X >= r.x && pos.X <= r.x+r.w && pos.Y >= r.y && pos.Y <= r.y+r.h
	}
	if inRect(p.render.prevRect) {
		p.shiftMonth(-1)
		return
	}
	if inRect(p.render.nextRect) {
		p.shiftMonth(1)
		return
	}
	for i, cr := range p.render.cellRects {
		if inRect(cr) && i < len(p.days) {
			dt := p.days[i].date
			if p.disabledDate != nil && p.disabledDate(dt) {
				return
			}
			if p.rangeMode {
				p.mu.Lock()
				if p.rangeAnchor.IsZero() || !p.rangeEnd.IsZero() {
					p.rangeAnchor = dt
					p.rangeStart = dt
					p.rangeEnd = time.Time{}
					p.mu.Unlock()
					p.Refresh()
					return
				}
				a, b := p.rangeAnchor, dt
				if b.Before(a) {
					a, b = b, a
				}
				p.rangeStart, p.rangeEnd = a, b
				cb := p.onRange
				p.mu.Unlock()
				p.Refresh()
				if cb != nil {
					cb(a, b)
				}
				return
			}
			if p.onPick != nil {
				p.onPick(dt)
			}
			return
		}
	}
}

func (p *calendarPanel) MouseIn(e *desktop.MouseEvent)    { p.updateHover(e) }
func (p *calendarPanel) MouseMoved(e *desktop.MouseEvent) { p.updateHover(e) }

func (p *calendarPanel) updateHover(e *desktop.MouseEvent) {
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
	changed := idx != p.hover
	p.hover = idx
	p.mu.Unlock()
	if changed {
		p.Refresh()
	}
}

func (p *calendarPanel) MouseOut() {
	p.mu.Lock()
	changed := p.hover != -1
	p.hover = -1
	p.mu.Unlock()
	if changed {
		p.Refresh()
	}
}

func (p *calendarPanel) Cursor() desktop.Cursor {
	p.mu.RLock()
	h := p.hover
	p.mu.RUnlock()
	if h >= 0 {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}
