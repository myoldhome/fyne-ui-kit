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

// RangePickerConfig 是日期范围选择器配置（对应 Ant Design DatePicker.RangePicker）。
type RangePickerConfig struct {
	Start            time.Time
	End              time.Time
	StartPlaceholder string // 默认「开始日期」
	EndPlaceholder   string // 默认「结束日期」
	Placeholder      string // 可选：整体占位文案，默认由起止占位拼成
	Format           string // 默认 2006-01-02
	Disabled         bool
	Size             Size
	DisabledDate     func(time.Time) bool
	OnChanged        func(start, end time.Time)
}

// RangePicker 是日期范围选择器：第一次点击选择开始日期，第二次点击选择结束日期并关闭。
type RangePicker struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    RangePickerConfig
	hover  bool
	popup  *widget.PopUp
	panel  *calendarPanel
	render *rangePickerRenderer
}

var (
	_ fyne.Tappable      = (*RangePicker)(nil)
	_ desktop.Hoverable  = (*RangePicker)(nil)
	_ desktop.Cursorable = (*RangePicker)(nil)
)

// NewRangePicker 创建日期范围选择器。
func NewRangePicker(cfg RangePickerConfig) *RangePicker {
	if cfg.Format == "" {
		cfg.Format = "2006-01-02"
	}
	if cfg.StartPlaceholder == "" {
		cfg.StartPlaceholder = "开始日期"
	}
	if cfg.EndPlaceholder == "" {
		cfg.EndPlaceholder = "结束日期"
	}
	if cfg.Placeholder == "" {
		cfg.Placeholder = cfg.StartPlaceholder + " ~ " + cfg.EndPlaceholder
	}
	r := &RangePicker{cfg: cfg}
	r.ExtendBaseWidget(r)
	return r
}

// Start 返回开始日期。
func (r *RangePicker) Start() time.Time {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.cfg.Start
}

// End 返回结束日期。
func (r *RangePicker) End() time.Time {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.cfg.End
}

// SetRange 设置起止日期（不触发 OnChanged）。
func (r *RangePicker) SetRange(start, end time.Time) {
	r.mu.Lock()
	r.cfg.Start, r.cfg.End = start, end
	r.mu.Unlock()
	r.Refresh()
}

// Clear 清空范围（不触发 OnChanged）。
func (r *RangePicker) Clear() { r.SetRange(time.Time{}, time.Time{}) }

// SetDisabled 切换禁用态。
func (r *RangePicker) SetDisabled(v bool) {
	r.mu.Lock()
	r.cfg.Disabled = v
	r.mu.Unlock()
	if v {
		r.Close()
	}
	r.Refresh()
}

// PopupOpen 返回弹层是否打开。
func (r *RangePicker) PopupOpen() bool {
	if !popupShowing(r.popup) {
		r.popup = nil
		r.panel = nil
	}
	return r.popup != nil
}

// Close 关闭弹层。
func (r *RangePicker) Close() {
	if r.popup != nil {
		r.popup.Hide()
	}
	wasOpen := r.popup != nil
	r.popup = nil
	r.panel = nil
	if wasOpen {
		r.Refresh()
	}
}

// Open 打开范围日历弹层。
func (r *RangePicker) Open() {
	if r == nil || r.PopupOpen() {
		return
	}
	r.mu.RLock()
	cfg := r.cfg
	r.mu.RUnlock()
	if cfg.Disabled {
		return
	}
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	c := app.Driver().CanvasForObject(r)
	if c == nil {
		return
	}
	base := cfg.Start
	if base.IsZero() {
		base = cfg.End
	}
	if base.IsZero() {
		base = time.Now()
	}
	panel := newCalendarPanel(base, time.Time{}, cfg.Format, nil)
	panel.disabledDate = cfg.DisabledDate
	panel.rangeMode = true
	panel.rangeAnchor = cfg.Start
	panel.rangeStart = cfg.Start
	panel.rangeEnd = cfg.End
	panel.onRange = func(start, end time.Time) {
		r.mu.Lock()
		r.cfg.Start, r.cfg.End = start, end
		cb := r.cfg.OnChanged
		r.mu.Unlock()
		r.Close()
		r.Refresh()
		if cb != nil {
			cb(start, end)
		}
	}
	r.panel = panel
	ps := panel.MinSize()
	pm := widget.NewPopUp(panel, c)
	pm.Resize(ps)
	r.popup = pm
	pm.ShowAtRelativePosition(popupAnchorPos(r, ps), r)
	r.Refresh()
}

// Tapped 切换范围弹层。
func (r *RangePicker) Tapped(*fyne.PointEvent) {
	r.mu.RLock()
	disabled := r.cfg.Disabled
	r.mu.RUnlock()
	if disabled {
		return
	}
	if r.PopupOpen() {
		r.Close()
		return
	}
	r.Open()
}

func (r *RangePicker) displayText() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cfg := r.cfg
	switch {
	case cfg.Start.IsZero() && cfg.End.IsZero():
		return cfg.Placeholder
	case !cfg.Start.IsZero() && cfg.End.IsZero():
		return cfg.Start.Format(cfg.Format) + " ~ " + cfg.EndPlaceholder
	case cfg.Start.IsZero() && !cfg.End.IsZero():
		return cfg.StartPlaceholder + " ~ " + cfg.End.Format(cfg.Format)
	default:
		return cfg.Start.Format(cfg.Format) + " ~ " + cfg.End.Format(cfg.Format)
	}
}

func (r *RangePicker) hasValue() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return !r.cfg.Start.IsZero() || !r.cfg.End.IsZero()
}

func (r *RangePicker) CreateRenderer() fyne.WidgetRenderer {
	if r.render == nil {
		rr := &rangePickerRenderer{owner: r}
		rr.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
		rr.txt = textObj("", uikit.FS13, color.Black, false)
		rr.icon = canvas.NewImageFromResource(nil)
		rr.icon.FillMode = canvas.ImageFillContain
		r.render = rr
		rr.sync()
	}
	return r.render
}

func (r *RangePicker) MouseIn(*desktop.MouseEvent)    { r.hover = true; r.Refresh() }
func (r *RangePicker) MouseMoved(*desktop.MouseEvent) {}
func (r *RangePicker) MouseOut()                      { r.hover = false; r.Refresh() }

func (r *RangePicker) Cursor() desktop.Cursor {
	r.mu.RLock()
	disabled := r.cfg.Disabled
	r.mu.RUnlock()
	if disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

type rangePickerRenderer struct {
	owner *RangePicker
	bg    *canvas.Rectangle
	txt   *canvas.Text
	icon  *canvas.Image
}

func (r *rangePickerRenderer) sync() {
	o := r.owner
	o.mu.RLock()
	cfg, hover, pm := o.cfg, o.hover, o.popup
	hasValue := !cfg.Start.IsZero() || !cfg.End.IsZero()
	o.mu.RUnlock()
	open := popupShowing(pm)
	p := paletteOfWidget(o)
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
	text := o.displayText()
	col := p.Text3
	if hasValue {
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

func (r *rangePickerRenderer) Layout(size fyne.Size) {
	o := r.owner
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.icon.Resize(fyne.NewSize(14, 14))
	r.icon.Move(fyne.NewPos(size.Width-uikit.Spacing4-14, (size.Height-14)/2))
	lh := measure("中", o.cfg.Size.FontSize(), false).Height
	r.txt.Resize(fyne.NewSize(size.Width-uikit.Spacing4*2-20, lh))
	r.txt.Move(fyne.NewPos(uikit.Spacing3, (size.Height-lh)/2))
}

func (r *rangePickerRenderer) MinSize() fyne.Size {
	h := r.owner.cfg.Size.Height()
	if h <= 0 {
		h = uikit.ControlHeightMD
	}
	return fyne.NewSize(260, h)
}

func (r *rangePickerRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
	r.bg.Refresh()
}

func (r *rangePickerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.txt, r.icon}
}
func (r *rangePickerRenderer) Destroy() {}
