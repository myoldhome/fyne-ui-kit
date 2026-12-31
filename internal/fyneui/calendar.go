package fyneui

import (
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// CalendarConfig 是日历配置（对应 Ant Design Calendar）。
type CalendarConfig struct {
	Value        time.Time            // 选中日期；零值表示未选中
	Month        time.Time            // 当前展示月份；零值取 Value 或当前时间
	DisabledDate func(time.Time) bool // 不可选日期
	OnChanged    func(time.Time)      // 选中日期变化
}

const (
	calendarPad     float32 = 12
	calendarCellW   float32 = 36
	calendarCellH   float32 = 36
	calendarHeaderH float32 = 40
	calendarWeekH   float32 = 28
	calendarRows    int     = 6
	calendarCols    int     = 7
)

// Calendar 是月历组件：周一开头，6 行日期网格，支持选中、今天标记、禁用日期与月份切换。
type Calendar struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    CalendarConfig
	value  time.Time
	month  time.Time // 展示月份的第一天
	hover  int
	render *calendarRenderer
}

var (
	_ fyne.Tappable      = (*Calendar)(nil)
	_ desktop.Hoverable  = (*Calendar)(nil)
	_ desktop.Cursorable = (*Calendar)(nil)
)

// NewCalendar 创建日历。
func NewCalendar(cfg CalendarConfig) *Calendar {
	loc := time.Local
	if !cfg.Value.IsZero() {
		loc = cfg.Value.Location()
	} else if !cfg.Month.IsZero() {
		loc = cfg.Month.Location()
	}
	now := time.Now().In(loc)
	month := cfg.Month
	if month.IsZero() {
		if !cfg.Value.IsZero() {
			month = cfg.Value
		} else {
			month = now
		}
	}
	cal := &Calendar{
		cfg:   cfg,
		value: normalizeDate(cfg.Value, loc),
		month: monthStart(month),
		hover: -1,
	}
	cal.ExtendBaseWidget(cal)
	return cal
}

func normalizeDate(t time.Time, loc *time.Location) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	if loc == nil {
		loc = t.Location()
	}
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

func sameDay(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// Value 返回当前选中日期；可能为零值。
func (c *Calendar) Value() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.value
}

// Month 返回当前展示月份（当月 1 日）。
func (c *Calendar) Month() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.month
}

// SetValue 设置选中日期（不触发 OnChanged）；零值清空。
func (c *Calendar) SetValue(t time.Time) {
	c.mu.Lock()
	loc := c.month.Location()
	c.value = normalizeDate(t, loc)
	if !c.value.IsZero() {
		c.month = monthStart(c.value.In(loc))
	}
	c.mu.Unlock()
	c.Refresh()
}

// SetMonth 切换展示月份。
func (c *Calendar) SetMonth(t time.Time) {
	if t.IsZero() {
		return
	}
	c.mu.Lock()
	c.month = monthStart(t.In(c.month.Location()))
	c.mu.Unlock()
	c.Refresh()
}

// SetDisabledDate 替换不可选日期判定函数。
func (c *Calendar) SetDisabledDate(fn func(time.Time) bool) {
	c.mu.Lock()
	c.cfg.DisabledDate = fn
	c.mu.Unlock()
	c.Refresh()
}

// SetOnChanged 替换日期变化回调。
func (c *Calendar) SetOnChanged(cb func(time.Time)) {
	c.mu.Lock()
	c.cfg.OnChanged = cb
	c.mu.Unlock()
}

// PrevMonth 切到上一月。
func (c *Calendar) PrevMonth() {
	c.mu.Lock()
	c.month = c.month.AddDate(0, -1, 0)
	c.hover = -1
	c.mu.Unlock()
	c.Refresh()
}

// NextMonth 切到下一月。
func (c *Calendar) NextMonth() {
	c.mu.Lock()
	c.month = c.month.AddDate(0, 1, 0)
	c.hover = -1
	c.mu.Unlock()
	c.Refresh()
}

// GoToday 回到当前月份；若今天未被禁用且未选中，则选中今天并回调。
func (c *Calendar) GoToday() {
	now := time.Now().In(c.month.Location())
	c.mu.Lock()
	c.month = monthStart(now)
	c.hover = -1
	disabled := c.cfg.DisabledDate != nil && c.cfg.DisabledDate(now)
	changed := false
	var cb func(time.Time)
	if !disabled {
		today := normalizeDate(now, c.month.Location())
		if !sameDay(c.value, today) {
			c.value = today
			changed = true
		}
		cb = c.cfg.OnChanged
	}
	c.mu.Unlock()
	c.Refresh()
	if changed && cb != nil {
		cb(c.Value())
	}
}

// visibleDays 返回 6×7=42 个日期格（含上下月补位），周一开头。
func (c *Calendar) visibleDays() []time.Time {
	c.mu.RLock()
	m := c.month
	c.mu.RUnlock()
	first := monthStart(m)
	wd := int(first.Weekday()) // Sunday=0
	offset := (wd + 6) % 7     // Monday=0
	start := first.AddDate(0, 0, -offset)
	days := make([]time.Time, calendarRows*calendarCols)
	for i := range days {
		days[i] = start.AddDate(0, 0, i)
	}
	return days
}

func (c *Calendar) Tapped(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	// Calendar 自身是 Tappable，点击会先落到这里而不是渲染器里的子按钮；
	// 因此头部「今天 / 上下月」按布局矩形手动分发，保证可点击。
	if c.tapHeaderControl(ev.Position) {
		return
	}
	x, y := ev.Position.X, ev.Position.Y
	gx := calendarOffsetX(c.Size().Width) + calendarPad
	gy := calendarPad + calendarHeaderH + calendarWeekH
	if x < gx || x >= gx+float32(calendarCols)*calendarCellW || y < gy || y >= gy+float32(calendarRows)*calendarCellH {
		return
	}
	col := int((x - gx) / calendarCellW)
	row := int((y - gy) / calendarCellH)
	if col < 0 || col >= calendarCols || row < 0 || row >= calendarRows {
		return
	}
	days := c.visibleDays()
	dt := days[row*calendarCols+col]
	c.mu.Lock()
	disabled := c.cfg.DisabledDate != nil && c.cfg.DisabledDate(dt)
	if disabled {
		c.mu.Unlock()
		return
	}
	changed := !sameDay(c.value, dt)
	c.value = dt
	c.month = monthStart(dt)
	cb := c.cfg.OnChanged
	c.mu.Unlock()
	c.Refresh()
	if changed && cb != nil {
		cb(dt)
	}
}

// tapHeaderControl 处理日历头部控件的点击区域，命中时执行对应操作并返回 true。
func (c *Calendar) tapHeaderControl(pos fyne.Position) bool {
	r := c.render
	if r == nil {
		return false
	}
	hit := func(o fyne.CanvasObject) bool {
		if o == nil {
			return false
		}
		p := o.Position()
		s := o.Size()
		return pos.X >= p.X && pos.X <= p.X+s.Width && pos.Y >= p.Y && pos.Y <= p.Y+s.Height
	}
	switch {
	case hit(r.next):
		c.NextMonth()
		return true
	case hit(r.prev):
		c.PrevMonth()
		return true
	case hit(r.today):
		c.GoToday()
		return true
	}
	return false
}

func (c *Calendar) dayIndexAt(pos fyne.Position) int {
	gx := calendarOffsetX(c.Size().Width) + calendarPad
	gy := calendarPad + calendarHeaderH + calendarWeekH
	if pos.X < gx || pos.X >= gx+float32(calendarCols)*calendarCellW || pos.Y < gy || pos.Y >= gy+float32(calendarRows)*calendarCellH {
		return -1
	}
	col := int((pos.X - gx) / calendarCellW)
	row := int((pos.Y - gy) / calendarCellH)
	if col < 0 || col >= calendarCols || row < 0 || row >= calendarRows {
		return -1
	}
	return row*calendarCols + col
}

func (c *Calendar) MouseIn(*desktop.MouseEvent) {}
func (c *Calendar) MouseMoved(ev *desktop.MouseEvent) {
	if ev == nil {
		return
	}
	idx := c.dayIndexAt(ev.Position)
	c.mu.Lock()
	changed := c.hover != idx
	c.hover = idx
	c.mu.Unlock()
	if changed {
		c.Refresh()
	}
}
func (c *Calendar) MouseOut() {
	c.mu.Lock()
	changed := c.hover != -1
	c.hover = -1
	c.mu.Unlock()
	if changed {
		c.Refresh()
	}
}
func (c *Calendar) Cursor() desktop.Cursor { return desktop.PointerCursor }

// calendarOffsetX 返回日历固定内容区在给定宽度内的水平居中偏移（宽度不足时为 0）。
func calendarOffsetX(width float32) float32 {
	fixed := calendarPad*2 + float32(calendarCols)*calendarCellW
	if width > fixed {
		return (width - fixed) / 2
	}
	return 0
}

// MinSize 返回固定尺寸：276 × 308。
func (c *Calendar) MinSize() fyne.Size {
	return fyne.NewSize(calendarPad*2+float32(calendarCols)*calendarCellW, calendarPad*2+calendarHeaderH+calendarWeekH+float32(calendarRows)*calendarCellH)
}

// CreateRenderer 实现 fyne.Widget。
func (c *Calendar) CreateRenderer() fyne.WidgetRenderer {
	if c.render == nil {
		r := &calendarRenderer{owner: c}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
		r.title = textObj("", uikit.FS14, color.Black, true)
		for i := range r.weekdays {
			r.weekdays[i] = textObj("", uikit.FS12, color.Gray{Y: 128}, false)
		}
		for i := range r.dayBg {
			r.dayBg[i] = newRoundRect(color.Transparent, color.Transparent, 0, 14)
			r.dayText[i] = textObj("", uikit.FS13, color.Black, false)
		}
		r.today = NewButton(ButtonConfig{Text: "今天", Type: ButtonLink, Size: SizeSmall, OnTapped: c.GoToday})
		r.prev = NewIconButton(IconButtonConfig{Icon: IconChevronLeft, Size: 16, Box: 28, OnTapped: c.PrevMonth})
		r.next = NewIconButton(IconButtonConfig{Icon: IconChevronRight, Size: 16, Box: 28, OnTapped: c.NextMonth})
		c.render = r
		r.sync()
	}
	return c.render
}

type calendarRenderer struct {
	owner    *Calendar
	bg       *canvas.Rectangle
	title    *canvas.Text
	weekdays [calendarCols]*canvas.Text
	dayBg    [calendarRows * calendarCols]*canvas.Rectangle
	dayText  [calendarRows * calendarCols]*canvas.Text
	today    *Button
	prev     *IconButton
	next     *IconButton
}

func (r *calendarRenderer) sync() {
	o := r.owner
	o.mu.RLock()
	month := o.month
	value := o.value
	disabledFn := o.cfg.DisabledDate
	hover := o.hover
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	r.bg.FillColor = p.Card
	r.bg.StrokeColor = p.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusLG
	r.bg.Refresh()

	r.title.Text = month.Format("2006年1月")
	r.title.Color = p.Text
	r.title.Refresh()

	labels := [calendarCols]string{"一", "二", "三", "四", "五", "六", "日"}
	for i, s := range labels {
		r.weekdays[i].Text = s
		r.weekdays[i].Color = p.Text3
		r.weekdays[i].Refresh()
	}

	days := o.visibleDays()
	now := time.Now().In(month.Location())
	for i, dt := range days {
		bg := r.dayBg[i]
		tx := r.dayText[i]
		inMonth := dt.Month() == month.Month() && dt.Year() == month.Year()
		disabled := disabledFn != nil && disabledFn(dt)
		selected := sameDay(dt, value)
		isToday := sameDay(dt, now)
		bg.StrokeWidth = 0
		bg.StrokeColor = color.Transparent
		switch {
		case selected:
			bg.FillColor = p.Accent
			bg.Show()
			tx.Color = p.AccentText
			tx.TextStyle = fyne.TextStyle{Bold: true}
		case disabled:
			bg.FillColor = color.Transparent
			bg.Hide()
			tx.Color = p.Text3
			tx.TextStyle = fyne.TextStyle{}
		case i == hover:
			bg.FillColor = p.Hover
			bg.Show()
			tx.Color = p.Text
			tx.TextStyle = fyne.TextStyle{}
		default:
			bg.FillColor = color.Transparent
			bg.Hide()
			if !inMonth {
				tx.Color = p.Text3
			} else if isToday {
				tx.Color = p.Accent
				tx.TextStyle = fyne.TextStyle{Bold: true}
			} else {
				tx.Color = p.Text
				tx.TextStyle = fyne.TextStyle{}
			}
		}
		if isToday && !selected {
			bg.Show()
			bg.FillColor = color.Transparent
			bg.StrokeColor = p.Accent
			bg.StrokeWidth = 1
			if !inMonth {
				bg.StrokeColor = p.BorderStrong
			}
		}
		bg.Refresh()
		tx.Text = itoaDay(dt.Day())
		tx.Refresh()
	}
	r.Layout(o.Size())
}

func itoaDay(day int) string {
	if day >= 10 {
		return string([]byte{byte('0' + day/10), byte('0' + day%10)})
	}
	return string([]byte{byte('0' + day)})
}

func (r *calendarRenderer) MinSize() fyne.Size { return r.owner.MinSize() }

func (r *calendarRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	// 内容区固定宽度，控件被拉宽时整体水平居中（Tapped / dayIndexAt 使用同一偏移）。
	off := calendarOffsetX(size.Width)
	// header
	lh := measure(r.title.Text, uikit.FS14, true).Height
	r.title.Resize(fyne.NewSize(measure(r.title.Text, uikit.FS14, true).Width+2, lh))
	r.title.Move(fyne.NewPos(off+calendarPad, calendarPad+(calendarHeaderH-lh)/2))
	// right controls: today, prev, next
	nextSz := r.next.MinSize()
	prevSz := r.prev.MinSize()
	todaySz := r.today.MinSize()
	r.next.Resize(nextSz)
	r.prev.Resize(prevSz)
	r.today.Resize(todaySz)
	nextW := nextSz.Width
	prevW := prevSz.Width
	todayW := todaySz.Width
	right := off + calendarPad + float32(calendarCols)*calendarCellW
	nextX := right - nextW
	prevX := nextX - prevW
	todayX := prevX - todayW + 4
	cy := calendarPad + (calendarHeaderH-nextSz.Height)/2
	r.next.Move(fyne.NewPos(nextX, cy))
	r.prev.Move(fyne.NewPos(prevX, cy))
	r.today.Move(fyne.NewPos(todayX, calendarPad+(calendarHeaderH-todaySz.Height)/2))
	// weekdays
	wy := calendarPad + calendarHeaderH
	for i := 0; i < calendarCols; i++ {
		t := r.weekdays[i]
		tw := measure(t.Text, uikit.FS12, false).Width
		th := measure(t.Text, uikit.FS12, false).Height
		t.Resize(fyne.NewSize(tw+2, th))
		t.Move(fyne.NewPos(off+calendarPad+float32(i)*calendarCellW+(calendarCellW-tw)/2, wy+(calendarWeekH-th)/2))
	}
	// days
	gy := calendarPad + calendarHeaderH + calendarWeekH
	circle := float32(28)
	for i := 0; i < calendarRows*calendarCols; i++ {
		col := i % calendarCols
		row := i / calendarCols
		cx := off + calendarPad + float32(col)*calendarCellW + calendarCellW/2
		cy := gy + float32(row)*calendarCellH + calendarCellH/2
		bg := r.dayBg[i]
		bg.Resize(fyne.NewSize(circle, circle))
		bg.Move(fyne.NewPos(cx-circle/2, cy-circle/2))
		tx := r.dayText[i]
		tw := measure(tx.Text, uikit.FS13, false).Width
		th := measure(tx.Text, uikit.FS13, false).Height
		tx.Resize(fyne.NewSize(tw+2, th))
		tx.Move(fyne.NewPos(cx-(tw+2)/2+1, cy-th/2))
	}
}

func (r *calendarRenderer) Refresh() { r.sync() }

func (r *calendarRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, 4+calendarCols+calendarRows*calendarCols*2)
	objs = append(objs, r.bg, r.title)
	for i := range r.weekdays {
		objs = append(objs, r.weekdays[i])
	}
	for i := range r.dayBg {
		objs = append(objs, r.dayBg[i])
	}
	for i := range r.dayText {
		objs = append(objs, r.dayText[i])
	}
	objs = append(objs, r.today, r.prev, r.next)
	return objs
}

func (r *calendarRenderer) Destroy() {}
