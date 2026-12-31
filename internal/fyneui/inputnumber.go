package fyneui

import (
	"image/color"
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// InputNumberConfig 是数字输入框配置。
// Min/Max 同时为 0 时视为不限制范围。
type InputNumberConfig struct {
	Value       float64
	Min         float64
	Max         float64
	Step        float64
	Precision   int
	Disabled    bool
	Size        Size
	Placeholder string
	OnChanged   func(float64)
}

// InputNumber 是带上下步进按钮的数字输入框。
type InputNumber struct {
	widget.BaseWidget
	cfg     InputNumberConfig
	value   float64
	focused bool
	entry   *widget.Entry
	body    fyne.CanvasObject
	up      *glyphButton
	down    *glyphButton
	render  *inputNumberRenderer
}

// NewInputNumber 创建数字输入框。
func NewInputNumber(cfg InputNumberConfig) *InputNumber {
	if cfg.Step <= 0 {
		cfg.Step = 1
	}
	if cfg.Min == 0 && cfg.Max == 0 {
		cfg.Min, cfg.Max = -1e9, 1e9
	}
	n := &InputNumber{cfg: cfg, value: n2Clamp(cfg.Value, cfg.Min, cfg.Max)}
	n.entry = widget.NewEntry()
	n.body = wrapBareEntry(n.entry)
	n.entry.SetPlaceHolder(cfg.Placeholder)
	n.entry.SetText(n.format(n.value))
	n.entry.OnChanged = func(s string) {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			if v < n.cfg.Min {
				v = n.cfg.Min
			}
			if v > n.cfg.Max {
				v = n.cfg.Max
			}
			if v != n.value {
				n.value = v
				n.emit()
			}
		}
	}
	n.entry.OnSubmitted = func(s string) { n.commitText(s) }
	n.entry.OnCursorChanged = func() {
		watchEntryFocus(n, n.entry, &n.focused)
	}
	n.up = newGlyphButton("▴", func() { n.StepBy(1) })
	n.down = newGlyphButton("▾", func() { n.StepBy(-1) })
	if cfg.Disabled {
		n.entry.Disable()
	}
	n.ExtendBaseWidget(n)
	return n
}

func n2Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (n *InputNumber) format(v float64) string {
	p := n.cfg.Precision
	if p < 0 {
		p = 0
	}
	return strconv.FormatFloat(v, 'f', p, 64)
}

func (n *InputNumber) emit() {
	if n.cfg.OnChanged != nil {
		n.cfg.OnChanged(n.value)
	}
}

func (n *InputNumber) commitText(s string) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		v = n.value
	}
	v = n2Clamp(v, n.cfg.Min, n.cfg.Max)
	n.SetValue(v)
}

// Value 返回当前数值。
func (n *InputNumber) Value() float64 { return n.value }

// SetValue 设置数值并按 Precision 格式化显示。
func (n *InputNumber) SetValue(v float64) {
	v = n2Clamp(v, n.cfg.Min, n.cfg.Max)
	n.value = v
	n.entry.SetText(n.format(v))
	n.emit()
	n.Refresh()
}

// StepBy 按步长增减（dir=1 加，dir=-1 减）。
func (n *InputNumber) StepBy(dir int) {
	if n.cfg.Disabled {
		return
	}
	v := n.value + float64(dir)*n.cfg.Step
	if n.cfg.Precision > 0 {
		p := math.Pow10(n.cfg.Precision)
		v = math.Round(v*p) / p
	}
	n.SetValue(v)
}

func (n *InputNumber) CreateRenderer() fyne.WidgetRenderer {
	if n.render == nil {
		n.render = &inputNumberRenderer{owner: n, bg: newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)}
		n.apply()
	}
	return n.render
}

func (n *InputNumber) apply() {
	r := n.render
	if r == nil {
		return
	}
	p := paletteOfWidget(n)
	n.focused = entryFocused(n, n.entry)
	r.bg.FillColor = p.InputBg
	if n.cfg.Disabled {
		r.bg.FillColor = p.Surface1
	}
	r.bg.StrokeColor = p.Border
	r.bg.StrokeWidth = 1
	if n.focused && !n.cfg.Disabled {
		r.bg.StrokeColor = p.Accent
		r.bg.StrokeWidth = 1.5
	}
	r.bg.CornerRadius = uikit.RadiusSM
	r.bg.Refresh()
}

type inputNumberRenderer struct {
	owner *InputNumber
	bg    *canvas.Rectangle
}

func (r *inputNumberRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	stepperW := float32(22)
	bh := r.owner.entry.MinSize().Height
	if bh > size.Height-4 {
		bh = size.Height - 4
	}
	r.owner.body.Resize(fyne.NewSize(size.Width-stepperW-entryInset-4, bh))
	r.owner.body.Move(fyne.NewPos(entryInset, (size.Height-bh)/2))
	half := (size.Height - 4) / 2
	r.owner.up.Resize(fyne.NewSize(stepperW, half))
	r.owner.up.Move(fyne.NewPos(size.Width-stepperW-3, 2))
	r.owner.down.Resize(fyne.NewSize(stepperW, half))
	r.owner.down.Move(fyne.NewPos(size.Width-stepperW-3, 2+half))
}

func (r *inputNumberRenderer) MinSize() fyne.Size {
	h := r.owner.cfg.Size.Height()
	if eh := r.owner.entry.MinSize().Height; eh+4 > h {
		h = eh + 4
	}
	return fyne.NewSize(140, h)
}

func (r *inputNumberRenderer) Refresh() {
	r.owner.apply()
	r.bg.Refresh()
	r.owner.entry.Refresh()
	r.owner.body.Refresh()
	r.owner.up.Refresh()
	r.owner.down.Refresh()
}

func (r *inputNumberRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.owner.body, r.owner.up, r.owner.down}
}

func (r *inputNumberRenderer) Destroy() {}

// glyphButton 是一个极小的符号按钮，用于步进器、下拉箭头等。
type glyphButton struct {
	widget.BaseWidget
	glyph string
	onTap func()
	hover bool
	text  *canvas.Text
	bg    *canvas.Rectangle
}

var (
	_ fyne.Tappable      = (*glyphButton)(nil)
	_ desktop.Hoverable  = (*glyphButton)(nil)
	_ desktop.Cursorable = (*glyphButton)(nil)
)

func newGlyphButton(glyph string, onTap func()) *glyphButton {
	g := &glyphButton{glyph: glyph, onTap: onTap}
	g.ExtendBaseWidget(g)
	return g
}

func (g *glyphButton) CreateRenderer() fyne.WidgetRenderer {
	g.bg = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM/2)
	g.text = textObj(g.glyph, 10, color.Black, false)
	g.text.Alignment = fyne.TextAlignCenter
	r := &glyphRenderer{owner: g}
	g.sync()
	return r
}

func (g *glyphButton) sync() {
	if g.text == nil {
		return
	}
	p := paletteOfWidget(g)
	g.text.Color = p.Text3
	if g.hover {
		g.bg.FillColor = p.Hover
		g.text.Color = p.Text
	} else {
		g.bg.FillColor = color.Transparent
	}
	g.bg.Refresh()
	g.text.Refresh()
}

func (g *glyphButton) Tapped(*fyne.PointEvent) {
	if g.onTap != nil {
		g.onTap()
	}
}
func (g *glyphButton) MouseIn(*desktop.MouseEvent)    { g.hover = true; g.sync() }
func (g *glyphButton) MouseMoved(*desktop.MouseEvent) {}
func (g *glyphButton) MouseOut()                      { g.hover = false; g.sync() }
func (g *glyphButton) Cursor() desktop.Cursor         { return desktop.PointerCursor }

type glyphRenderer struct {
	owner *glyphButton
}

func (r *glyphRenderer) Layout(size fyne.Size) {
	g := r.owner
	g.bg.Resize(size)
	g.bg.Move(fyne.NewPos(0, 0))
	g.text.Resize(fyne.NewSize(size.Width, size.Height))
	g.text.Move(fyne.NewPos(0, 0))
}
func (r *glyphRenderer) MinSize() fyne.Size { return fyne.NewSize(18, 14) }
func (r *glyphRenderer) Refresh()           { r.owner.sync() }
func (r *glyphRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.text}
}
func (r *glyphRenderer) Destroy() {}
