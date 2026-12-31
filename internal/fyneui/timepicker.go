package fyneui

import (
	"fmt"
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// TimePickerConfig 是时间选择器配置。
type TimePickerConfig struct {
	Value       time.Time // 只使用时分；零值表示未选择
	Placeholder string    // 默认「请选择时间」
	Format      string    // 默认 15:04
	MinuteStep  int       // 分钟步长，默认 1
	Disabled    bool
	Size        Size
	OnChanged   func(time.Time)
}

// TimePicker 是时间选择器（对应 Ant Design TimePicker）：触发框 + 时/分双列弹层。
type TimePicker struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    TimePickerConfig
	hover  bool
	popup  *widget.PopUp
	panel  *timePickerPanel
	render *timePickerRenderer
}

var (
	_ fyne.Tappable      = (*TimePicker)(nil)
	_ desktop.Hoverable  = (*TimePicker)(nil)
	_ desktop.Cursorable = (*TimePicker)(nil)
)

// NewTimePicker 创建时间选择器。
func NewTimePicker(cfg TimePickerConfig) *TimePicker {
	if cfg.Placeholder == "" {
		cfg.Placeholder = "请选择时间"
	}
	if cfg.Format == "" {
		cfg.Format = "15:04"
	}
	if cfg.MinuteStep <= 0 {
		cfg.MinuteStep = 1
	}
	t := &TimePicker{cfg: cfg}
	t.ExtendBaseWidget(t)
	return t
}

// Time 返回当前选中的时间（零值表示未选择）。
func (t *TimePicker) Time() time.Time {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.cfg.Value
}

// SetTime 设置时间（不触发 OnChanged）。
func (t *TimePicker) SetTime(v time.Time) {
	t.mu.Lock()
	t.cfg.Value = v
	t.mu.Unlock()
	t.Refresh()
}

// PopupOpen 返回时间弹层是否打开。
func (t *TimePicker) PopupOpen() bool {
	if !popupShowing(t.popup) {
		t.popup = nil
		t.panel = nil
	}
	return t.popup != nil
}

// Open 打开时间弹层。
func (t *TimePicker) Open() {
	if t == nil {
		return
	}
	t.mu.RLock()
	disabled := t.cfg.Disabled
	value := t.cfg.Value
	step := t.cfg.MinuteStep
	t.mu.RUnlock()
	if disabled || t.PopupOpen() {
		return
	}
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	c := app.Driver().CanvasForObject(t)
	if c == nil {
		return
	}
	base := value
	if base.IsZero() {
		base = time.Now()
	}
	t.panel = newTimePickerPanel(base.Hour(), base.Minute(), step, func(h, m int) {
		date := value
		if date.IsZero() {
			date = time.Now()
		}
		picked := time.Date(date.Year(), date.Month(), date.Day(), h, m, 0, 0, time.Local)
		t.mu.Lock()
		t.cfg.Value = picked
		cb := t.cfg.OnChanged
		t.mu.Unlock()
		t.Close()
		t.Refresh()
		if cb != nil {
			cb(picked)
		}
	})
	pm := widget.NewPopUp(t.panel, c)
	ps := t.panel.MinSize()
	pm.Resize(ps)
	t.popup = pm
	pm.ShowAtRelativePosition(popupAnchorPos(t, ps), t)
}

// Close 关闭时间弹层。
func (t *TimePicker) Close() {
	if t.popup == nil {
		return
	}
	t.popup.Hide()
	t.popup = nil
	t.panel = nil
}

// Tapped 点击触发框切换时间弹层。
func (t *TimePicker) Tapped(*fyne.PointEvent) {
	if t.PopupOpen() {
		t.Close()
		return
	}
	t.Open()
}

func (t *TimePicker) MouseIn(*desktop.MouseEvent)    { t.hover = true; t.Refresh() }
func (t *TimePicker) MouseMoved(*desktop.MouseEvent) {}
func (t *TimePicker) MouseOut()                      { t.hover = false; t.Refresh() }

func (t *TimePicker) Cursor() desktop.Cursor {
	t.mu.RLock()
	disabled := t.cfg.Disabled
	t.mu.RUnlock()
	if disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (t *TimePicker) CreateRenderer() fyne.WidgetRenderer {
	if t.render == nil {
		r := &timePickerRenderer{owner: t}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
		r.txt = textObj("", uikit.FS13, color.Black, false)
		r.icon = canvas.NewImageFromResource(nil)
		r.icon.FillMode = canvas.ImageFillContain
		t.render = r
		r.sync()
	}
	return t.render
}

type timePickerRenderer struct {
	owner *TimePicker
	bg    *canvas.Rectangle
	txt   *canvas.Text
	icon  *canvas.Image
}

func (r *timePickerRenderer) sync() {
	t := r.owner
	t.mu.RLock()
	cfg, hover, pm := t.cfg, t.hover, t.popup
	t.mu.RUnlock()
	open := popupShowing(pm)
	p := paletteOfWidget(t)
	fill := p.MenuBg
	if cfg.Disabled {
		fill = p.Surface1
	}
	border := p.Border
	if open {
		border = p.Accent
	} else if hover && !cfg.Disabled {
		border = withAlpha(p.Accent, 0.55)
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
	r.icon.Resource = IconResource(IconClock, icCol)
	r.icon.Refresh()
}

func (r *timePickerRenderer) Layout(size fyne.Size) {
	t := r.owner
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.icon.Resize(fyne.NewSize(14, 14))
	r.icon.Move(fyne.NewPos(size.Width-uikit.Spacing4-14, (size.Height-14)/2))
	lh := measure("中", t.cfg.Size.FontSize(), false).Height
	r.txt.Resize(fyne.NewSize(size.Width-uikit.Spacing4*2-20, lh))
	r.txt.Move(fyne.NewPos(uikit.Spacing3, (size.Height-lh)/2))
}

func (r *timePickerRenderer) MinSize() fyne.Size {
	h := r.owner.cfg.Size.Height()
	if h <= 0 {
		h = uikit.ControlHeightMD
	}
	return fyne.NewSize(160, h)
}

func (r *timePickerRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
	r.bg.Refresh()
}

func (r *timePickerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.txt, r.icon}
}
func (r *timePickerRenderer) Destroy() {}

// ── 时间弹层 ────────────────────────────────────────────────────────

const (
	tpW          float32 = 216
	tpH          float32 = 270
	tpPad        float32 = 12
	tpTitleH     float32 = 20
	tpColW       float32 = 92
	tpColGap     float32 = 8
	tpColH       float32 = 182
	tpCellH      float32 = 26
	tpBtnH       float32 = 28
	tpScrollInit int     = 2
)

type timeCell struct {
	widget.BaseWidget
	text     string
	selected bool
	hover    bool
	onTap    func()
	bg       *canvas.Rectangle
	txt      *canvas.Text
}

var (
	_ fyne.Tappable      = (*timeCell)(nil)
	_ desktop.Hoverable  = (*timeCell)(nil)
	_ desktop.Cursorable = (*timeCell)(nil)
)

func newTimeCell(text string, onTap func()) *timeCell {
	c := &timeCell{text: text, onTap: onTap}
	c.ExtendBaseWidget(c)
	return c
}

func (c *timeCell) SetSelected(v bool) {
	if c.selected == v {
		return
	}
	c.selected = v
	c.Refresh()
}

func (c *timeCell) Tapped(*fyne.PointEvent) {
	if c.onTap != nil {
		c.onTap()
	}
}

func (c *timeCell) MouseIn(*desktop.MouseEvent)    { c.hover = true; c.Refresh() }
func (c *timeCell) MouseMoved(*desktop.MouseEvent) {}
func (c *timeCell) MouseOut()                      { c.hover = false; c.Refresh() }
func (c *timeCell) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (c *timeCell) CreateRenderer() fyne.WidgetRenderer {
	if c.bg == nil {
		c.bg = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM)
		c.txt = textObj(c.text, uikit.FS13, color.Black, false)
		c.txt.Alignment = fyne.TextAlignCenter
	}
	return &timeCellRenderer{owner: c}
}

type timeCellRenderer struct{ owner *timeCell }

func (r *timeCellRenderer) sync() {
	c := r.owner
	p := paletteOfWidget(c)
	var fill color.Color = color.Transparent
	col := p.Text
	bold := false
	if c.selected {
		fill = p.Accent
		col = p.AccentText
		bold = true
	} else if c.hover {
		fill = p.Hover
	}
	c.bg.FillColor = fill
	c.bg.CornerRadius = uikit.RadiusSM
	c.bg.Refresh()
	c.txt.Text = c.text
	c.txt.Color = col
	c.txt.TextStyle = fyne.TextStyle{Bold: bold}
	c.txt.Refresh()
}

func (r *timeCellRenderer) Layout(size fyne.Size) {
	c := r.owner
	c.bg.Resize(size)
	c.bg.Move(fyne.NewPos(0, 0))
	lh := measure("0", uikit.FS13, false).Height
	c.txt.Resize(fyne.NewSize(size.Width, lh))
	c.txt.Move(fyne.NewPos(0, (size.Height-lh)/2))
}

func (r *timeCellRenderer) MinSize() fyne.Size { return fyne.NewSize(tpColW, tpCellH) }
func (r *timeCellRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
}
func (r *timeCellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.txt}
}
func (r *timeCellRenderer) Destroy() {}

type timePickerPanel struct {
	widget.BaseWidget
	hour, minute int
	step         int
	onCommit     func(h, m int)

	bg       *canvas.Rectangle
	title    *canvas.Text
	scrollH  *container.Scroll
	scrollM  *container.Scroll
	cellsH   []*timeCell
	cellsM   []*timeCell
	btnNow   *Button
	btnOK    *Button
	scrolled bool
	render   *timePanelRenderer
}

func newTimePickerPanel(hour, minute, step int, onCommit func(h, m int)) *timePickerPanel {
	if step <= 0 {
		step = 1
	}
	p := &timePickerPanel{hour: hour, minute: minute, step: step, onCommit: onCommit}
	p.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
	p.title = textObj("选择时间", uikit.FS13, color.Black, true)
	// 小时列
	objsH := make([]fyne.CanvasObject, 0, 24)
	for h := 0; h < 24; h++ {
		hv := h
		cell := newTimeCell(fmt.Sprintf("%02d", h), func() { p.setHour(hv) })
		p.cellsH = append(p.cellsH, cell)
		objsH = append(objsH, cell)
	}
	p.scrollH = container.NewScroll(Col(0, objsH...))
	// 分钟列
	objsM := make([]fyne.CanvasObject, 0, 60)
	for m := 0; m < 60; m += step {
		mv := m
		cell := newTimeCell(fmt.Sprintf("%02d", m), func() { p.setMinute(mv) })
		p.cellsM = append(p.cellsM, cell)
		objsM = append(objsM, cell)
	}
	if len(p.cellsM) == 0 {
		cell := newTimeCell("00", func() { p.setMinute(0) })
		p.cellsM = append(p.cellsM, cell)
		objsM = append(objsM, cell)
	}
	p.scrollM = container.NewScroll(Col(0, objsM...))
	p.btnNow = NewButton(ButtonConfig{Text: "此刻", Type: ButtonText, Size: SizeSmall, OnTapped: func() {
		now := time.Now()
		p.setHour(now.Hour())
		p.setMinute(now.Minute())
		if p.onCommit != nil {
			p.onCommit(p.hour, p.minute)
		}
	}})
	p.btnOK = NewButton(ButtonConfig{Text: LocaleText(LocaleKeyCommonOK), Type: ButtonPrimary, Size: SizeSmall, OnTapped: func() {
		if p.onCommit != nil {
			p.onCommit(p.hour, p.minute)
		}
	}})
	p.ExtendBaseWidget(p)
	p.syncSelection()
	return p
}

func (p *timePickerPanel) setHour(h int) {
	p.hour = h
	p.syncSelection()
}

func (p *timePickerPanel) setMinute(m int) {
	p.minute = m
	p.syncSelection()
}

func (p *timePickerPanel) syncSelection() {
	for i, c := range p.cellsH {
		c.SetSelected(i == p.hour)
	}
	for _, c := range p.cellsM {
		var val int
		_, _ = fmt.Sscanf(c.text, "%d", &val)
		c.SetSelected(val == p.minute)
	}
}

func (p *timePickerPanel) pickMinuteCellIndex() int {
	for i, c := range p.cellsM {
		var val int
		_, _ = fmt.Sscanf(c.text, "%d", &val)
		if val == p.minute {
			return i
		}
	}
	return -1
}

func (p *timePickerPanel) CreateRenderer() fyne.WidgetRenderer {
	if p.render == nil {
		p.render = &timePanelRenderer{owner: p}
	}
	return p.render
}

type timePanelRenderer struct{ owner *timePickerPanel }

func (r *timePanelRenderer) Layout(size fyne.Size) {
	p := r.owner
	p.bg.Resize(fyne.NewSize(tpW, tpH))
	p.bg.Move(fyne.NewPos(0, 0))
	th := measure("选择时间", uikit.FS13, true).Height
	p.title.Resize(fyne.NewSize(tpW-tpPad*2, th))
	p.title.Move(fyne.NewPos(tpPad, tpPad))
	colY := tpPad + tpTitleH + 8
	p.scrollH.Resize(fyne.NewSize(tpColW, tpColH))
	p.scrollH.Move(fyne.NewPos(tpPad, colY))
	p.scrollM.Resize(fyne.NewSize(tpColW, tpColH))
	p.scrollM.Move(fyne.NewPos(tpPad+tpColW+tpColGap, colY))
	if !p.scrolled {
		p.scrolled = true
		offH := float32(p.hour-tpScrollInit) * tpCellH
		if offH < 0 {
			offH = 0
		}
		p.scrollH.Offset = fyne.NewPos(0, offH)
		p.scrollH.Refresh()
		idxM := p.pickMinuteCellIndex()
		if idxM < 0 {
			idxM = 0
		}
		offM := float32(idxM-tpScrollInit) * tpCellH
		if offM < 0 {
			offM = 0
		}
		p.scrollM.Offset = fyne.NewPos(0, offM)
		p.scrollM.Refresh()
	}
	btnY := colY + tpColH + 12
	okW, okH := p.btnOK.MinSize().Width, p.btnOK.MinSize().Height
	p.btnOK.Resize(fyne.NewSize(okW, okH))
	p.btnOK.Move(fyne.NewPos(tpW-tpPad-okW, btnY+(tpBtnH-okH)/2))
	nowW, nowH := p.btnNow.MinSize().Width, p.btnNow.MinSize().Height
	p.btnNow.Resize(fyne.NewSize(nowW, nowH))
	p.btnNow.Move(fyne.NewPos(tpW-tpPad-okW-8-nowW, btnY+(tpBtnH-nowH)/2))
}

func (r *timePanelRenderer) MinSize() fyne.Size { return fyne.NewSize(tpW, tpH) }

func (r *timePanelRenderer) Refresh() {
	p := r.owner
	tok := paletteOfWidget(p)
	p.bg.FillColor = tok.MenuBg
	p.bg.StrokeColor = tok.Border
	p.bg.StrokeWidth = 1
	p.bg.CornerRadius = uikit.RadiusLG
	p.bg.Refresh()
	p.title.Color = tok.Text
	p.title.Refresh()
	p.btnNow.Refresh()
	p.btnOK.Refresh()
	for _, c := range p.cellsH {
		c.Refresh()
	}
	for _, c := range p.cellsM {
		c.Refresh()
	}
	r.Layout(p.Size())
}

func (r *timePanelRenderer) Objects() []fyne.CanvasObject {
	p := r.owner
	return []fyne.CanvasObject{p.bg, p.title, p.scrollH, p.scrollM, p.btnNow, p.btnOK}
}
func (r *timePanelRenderer) Destroy() {}
