package fyneui

import (
	"image/color"
	"strconv"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// ColorPickerConfig 是颜色选择器配置。
type ColorPickerConfig struct {
	Value       color.Color // nil 表示未选择
	Presets     []color.Color
	Placeholder string // 默认“选择颜色”
	Disabled    bool
	AllowClear  bool
	OnChanged   func(color.Color) // 清空时回调 nil
}

// ColorPicker 是颜色选择器（对应 Ant Design ColorPicker）：触发框显示色块与十六进制值，
// 弹层提供色板网格与十六进制输入。未显式传入 Presets 时由主题令牌派生 16 色。
type ColorPicker struct {
	widget.BaseWidget
	mu      sync.RWMutex
	cfg     ColorPickerConfig
	value   color.Color
	hover   bool
	popup   *widget.PopUp
	hex     *Input
	swatch  []*colorSwatch
	popupBg fyne.CanvasObject
	render  *colorPickerRenderer
}

var (
	_ fyne.Tappable      = (*ColorPicker)(nil)
	_ desktop.Hoverable  = (*ColorPicker)(nil)
	_ desktop.Cursorable = (*ColorPicker)(nil)
)

// NewColorPicker 创建颜色选择器。
func NewColorPicker(cfg ColorPickerConfig) *ColorPicker {
	if cfg.Placeholder == "" {
		cfg.Placeholder = "选择颜色"
	}
	c := &ColorPicker{cfg: cfg, value: cfg.Value}
	c.ExtendBaseWidget(c)
	return c
}

// Value 返回当前颜色。
func (c *ColorPicker) Value() color.Color {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.value
}

// SetValue 设置当前颜色（不触发 OnChanged）；nil 表示清空。
func (c *ColorPicker) SetValue(v color.Color) {
	c.mu.Lock()
	c.cfg.Value = v
	c.value = v
	c.mu.Unlock()
	c.Refresh()
	c.refreshPopup()
}

// SetDisabled 切换禁用态。
func (c *ColorPicker) SetDisabled(v bool) {
	c.mu.Lock()
	c.cfg.Disabled = v
	c.mu.Unlock()
	if v {
		c.Close()
	}
	c.Refresh()
}

// SetOnChanged 替换颜色变化回调。
func (c *ColorPicker) SetOnChanged(cb func(color.Color)) {
	c.mu.Lock()
	c.cfg.OnChanged = cb
	c.mu.Unlock()
}

// PopupOpen 返回颜色弹层是否打开。
func (c *ColorPicker) PopupOpen() bool {
	c.mu.RLock()
	pm := c.popup
	c.mu.RUnlock()
	return pm != nil && pm.Visible()
}

// Close 关闭颜色弹层。
func (c *ColorPicker) Close() {
	c.mu.Lock()
	pm := c.popup
	c.popup = nil
	c.hex = nil
	c.mu.Unlock()
	if pm != nil {
		pm.Hide()
	}
}

func (c *ColorPicker) Tapped(ev *fyne.PointEvent) {
	c.mu.RLock()
	disabled := c.cfg.Disabled
	c.mu.RUnlock()
	if disabled {
		return
	}
	if ev != nil && ev.Position.X >= c.Size().Width-28 && c.canClear() {
		c.setColor(nil, true)
		return
	}
	if c.PopupOpen() {
		c.Close()
		return
	}
	c.Open()
}

func (c *ColorPicker) canClear() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cfg.AllowClear && c.value != nil
}

func (c *ColorPicker) setColor(v color.Color, notify bool) {
	c.mu.Lock()
	changed := !colorsEqual(c.value, v)
	c.value = v
	c.cfg.Value = v
	cb := c.cfg.OnChanged
	c.mu.Unlock()
	c.Refresh()
	c.refreshPopup()
	if changed && notify && cb != nil {
		cb(v)
	}
}

func (c *ColorPicker) defaultPresets() []color.Color {
	p := paletteOfWidget(c)
	if c.cfg.Presets != nil {
		return c.cfg.Presets
	}
	return []color.Color{
		p.Accent, p.AccentHover, mixColor(p.Accent, p.Canvas, 0.45), mixColor(p.Accent, p.Text, 0.35),
		p.Success, mixColor(p.Success, p.Canvas, 0.45), mixColor(p.Success, p.Text, 0.35), mixColor(p.Success, p.Warning, 0.5),
		p.Warning, mixColor(p.Warning, p.Canvas, 0.45), mixColor(p.Warning, p.Error, 0.45), p.Error,
		mixColor(p.Error, p.Canvas, 0.45), mixColor(p.Error, p.Accent, 0.5), p.Text2, p.Text3,
	}
}

// Open 在触发框下方打开颜色面板。
func (c *ColorPicker) Open() {
	c.mu.RLock()
	disabled, pm := c.cfg.Disabled, c.popup
	c.mu.RUnlock()
	if disabled {
		return
	}
	if pm != nil {
		pm.Hide()
	}
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	canvasObj := app.Driver().CanvasForObject(c)
	if canvasObj == nil {
		return
	}
	p := paletteOfWidget(c)
	c.mu.Lock()
	cur := c.value
	c.mu.Unlock()

	presets := c.defaultPresets()
	c.swatch = make([]*colorSwatch, len(presets))
	swatchObjs := make([]fyne.CanvasObject, len(presets))
	for i, col := range presets {
		cc := col
		sw := newColorSwatch(cc, colorsEqual(cc, cur), func() {
			c.setColor(cc, true)
		})
		c.swatch[i] = sw
		swatchObjs[i] = sw
	}
	hexText := ""
	if cur != nil {
		hexText = colorHex(cur)
	}
	hexInput := NewInput(InputConfig{
		Placeholder: "#007AFF",
		Text:        hexText,
		AllowClear:  true,
	})
	hexInput.SetOnSubmitted(func(s string) { c.applyHex(s) })
	c.hex = hexInput
	applyBtn := NewButton(ButtonConfig{Text: "应用", Type: ButtonPrimary, Size: SizeSmall, OnTapped: func() {
		c.applyHex(hexInput.Text())
	}})
	hexWrap := container.NewGridWrap(fyne.NewSize(112, uikit.ControlHeightSM), hexInput)
	actions := []fyne.CanvasObject{hexWrap, applyBtn}
	if c.cfg.AllowClear {
		clearBtn := NewButton(ButtonConfig{Text: "清空", Type: ButtonText, Size: SizeSmall, OnTapped: func() {
			c.setColor(nil, true)
		}})
		actions = append(actions, clearBtn)
	}
	grid := Grid(8, 6, swatchObjs...)
	content := Col(12, grid, Row(8, actions...))
	padded := container.NewPadded(content)
	// 使用通用弹层表面（圆角 12、1px 边框、MenuBg 填充）。
	surface := popupSurface(p, padded)
	w := float32(8*24 + 7*6)
	if ms := padded.MinSize().Width; ms > w {
		w = ms
	}
	pad := float32(12)
	ps := fyne.NewSize(w+pad*2, padded.MinSize().Height+pad*2)
	pm2 := widget.NewPopUp(surface, canvasObj)
	pm2.Resize(ps)
	c.mu.Lock()
	c.popup = pm2
	c.popupBg = surface
	c.mu.Unlock()
	pm2.ShowAtRelativePosition(popupAnchorPos(c, ps), c)
	canvasObj.Focus(hexInput.entry)
}

func (c *ColorPicker) applyHex(s string) {
	col, ok := parseHexColor(s)
	if !ok {
		c.mu.RLock()
		in := c.hex
		c.mu.RUnlock()
		if in != nil {
			in.SetStatus(StatusError)
		}
		return
	}
	c.mu.RLock()
	in := c.hex
	c.mu.RUnlock()
	if in != nil {
		in.SetStatus(StatusInfo)
	}
	c.setColor(col, true)
}

func (c *ColorPicker) refreshPopup() {
	c.mu.RLock()
	pm := c.popup
	sw := append([]*colorSwatch(nil), c.swatch...)
	hex := c.hex
	cur := c.value
	allowClear := c.cfg.AllowClear
	c.mu.RUnlock()
	if pm == nil || !pm.Visible() {
		return
	}
	for _, s := range sw {
		s.SetSelected(colorsEqual(s.col, cur))
	}
	if hex != nil {
		txt := ""
		if cur != nil {
			txt = colorHex(cur)
		}
		if hex.Text() != txt {
			hex.SetText(txt)
		}
		hex.SetStatus(StatusInfo)
	}
	_ = allowClear
}

func (c *ColorPicker) MouseIn(*desktop.MouseEvent)    { c.hover = true; c.Refresh() }
func (c *ColorPicker) MouseMoved(*desktop.MouseEvent) {}
func (c *ColorPicker) MouseOut()                      { c.hover = false; c.Refresh() }
func (c *ColorPicker) Cursor() desktop.Cursor {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.cfg.Disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

// MinSize 返回触发框尺寸：默认高 32、宽 180。
func (c *ColorPicker) MinSize() fyne.Size {
	return fyne.NewSize(180, uikit.ControlHeightMD)
}

// CreateRenderer 实现 fyne.Widget。
func (c *ColorPicker) CreateRenderer() fyne.WidgetRenderer {
	if c.render == nil {
		r := &colorPickerRenderer{owner: c}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)
		r.block = newRoundRect(color.Transparent, color.Transparent, 1, 4)
		r.text = textObj("", uikit.FS13, color.Black, false)
		r.clear = canvas.NewImageFromResource(nil)
		r.clear.FillMode = canvas.ImageFillContain
		r.clear.Hide()
		c.render = r
		r.sync()
	}
	return c.render
}

type colorPickerRenderer struct {
	owner *ColorPicker
	bg    *canvas.Rectangle
	block *canvas.Rectangle
	text  *canvas.Text
	clear *canvas.Image
}

func (r *colorPickerRenderer) Layout(size fyne.Size) {
	p := paletteOfWidget(r.owner)
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.CornerRadius = uikit.RadiusSM
	r.block.Resize(fyne.NewSize(16, 16))
	r.block.Move(fyne.NewPos(8, (size.Height-16)/2))
	r.block.CornerRadius = 4
	txtW := size.Width - 34
	if r.clear.Visible() {
		txtW = size.Width - 58
	}
	lh := measure(r.text.Text, uikit.FS13, false).Height
	r.text.Resize(fyne.NewSize(txtW, lh))
	r.text.Move(fyne.NewPos(32, (size.Height-lh)/2))
	if r.clear.Visible() {
		is := float32(14)
		r.clear.Resize(fyne.NewSize(is, is))
		r.clear.Move(fyne.NewPos(size.Width-24, (size.Height-is)/2))
	}
	_ = p
}

func (r *colorPickerRenderer) MinSize() fyne.Size { return r.owner.MinSize() }

func (r *colorPickerRenderer) sync() {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	val := o.value
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	border := p.Border
	bg := p.Surface0
	if cfg.Disabled {
		bg = p.Surface1
	} else if o.hover {
		border = p.BorderStrong
	}
	r.bg.FillColor = bg
	r.bg.StrokeColor = border
	r.bg.StrokeWidth = 1
	r.bg.Refresh()
	if val == nil {
		r.block.FillColor = p.Surface1
		r.block.StrokeColor = p.Border
		r.text.Text = cfg.Placeholder
		r.text.Color = p.Text3
		r.clear.Hide()
	} else {
		r.block.FillColor = val
		r.block.StrokeColor = withAlpha(p.Text, 0.12)
		r.text.Text = colorHex(val)
		r.text.Color = p.Text
		if cfg.Disabled {
			r.text.Color = p.Text3
		}
		if cfg.AllowClear && !cfg.Disabled {
			r.clear.Show()
			r.clear.Resource = IconResource(IconX, p.Text3)
			r.clear.Refresh()
		} else {
			r.clear.Hide()
		}
	}
	r.block.Refresh()
	r.text.Refresh()
	r.Layout(o.Size())
}

func (r *colorPickerRenderer) Refresh() { r.sync() }

func (r *colorPickerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.block, r.text, r.clear}
}

func (r *colorPickerRenderer) Destroy() {}

// ── 色块 ────────────────────────────────────────────────────────────

type colorSwatch struct {
	widget.BaseWidget
	col      color.Color
	selected bool
	hover    bool
	onTap    func()
	render   *colorSwatchRenderer
}

var (
	_ fyne.Tappable      = (*colorSwatch)(nil)
	_ desktop.Hoverable  = (*colorSwatch)(nil)
	_ desktop.Cursorable = (*colorSwatch)(nil)
)

func newColorSwatch(col color.Color, selected bool, onTap func()) *colorSwatch {
	s := &colorSwatch{col: col, selected: selected, onTap: onTap}
	s.ExtendBaseWidget(s)
	return s
}

func (s *colorSwatch) SetSelected(v bool) {
	if s.selected == v {
		return
	}
	s.selected = v
	s.Refresh()
}

func (s *colorSwatch) Tapped(*fyne.PointEvent) {
	if s.onTap != nil {
		s.onTap()
	}
}
func (s *colorSwatch) MouseIn(*desktop.MouseEvent)    { s.hover = true; s.Refresh() }
func (s *colorSwatch) MouseMoved(*desktop.MouseEvent) {}
func (s *colorSwatch) MouseOut()                      { s.hover = false; s.Refresh() }
func (s *colorSwatch) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (s *colorSwatch) MinSize() fyne.Size { return fyne.NewSize(24, 24) }

func (s *colorSwatch) CreateRenderer() fyne.WidgetRenderer {
	if s.render == nil {
		r := &colorSwatchRenderer{owner: s}
		r.ring = newRoundRect(color.Transparent, color.Transparent, 2, 8)
		r.fill = newRoundRect(color.Transparent, color.Transparent, 1, 6)
		r.check = canvas.NewImageFromResource(nil)
		r.check.FillMode = canvas.ImageFillContain
		s.render = r
		r.sync()
	}
	return s.render
}

type colorSwatchRenderer struct {
	owner *colorSwatch
	ring  *canvas.Rectangle
	fill  *canvas.Rectangle
	check *canvas.Image
}

func (r *colorSwatchRenderer) Layout(size fyne.Size) {
	r.ring.Resize(size)
	r.ring.Move(fyne.NewPos(0, 0))
	r.ring.CornerRadius = 8
	pad := float32(3)
	r.fill.Resize(fyne.NewSize(size.Width-pad*2, size.Height-pad*2))
	r.fill.Move(fyne.NewPos(pad, pad))
	r.fill.CornerRadius = 5
	is := float32(12)
	r.check.Resize(fyne.NewSize(is, is))
	r.check.Move(fyne.NewPos((size.Width-is)/2, (size.Height-is)/2))
}

func (r *colorSwatchRenderer) MinSize() fyne.Size { return fyne.NewSize(24, 24) }

func (r *colorSwatchRenderer) sync() {
	o := r.owner
	p := paletteOfWidget(o)
	r.ring.FillColor = color.Transparent
	if o.selected {
		r.ring.StrokeColor = p.Accent
		r.ring.StrokeWidth = 2
		r.ring.Show()
	} else if o.hover {
		r.ring.StrokeColor = p.BorderStrong
		r.ring.StrokeWidth = 1
		r.ring.Show()
	} else {
		r.ring.Hide()
	}
	r.ring.Refresh()
	r.fill.FillColor = o.col
	r.fill.StrokeColor = withAlpha(p.Text, 0.12)
	r.fill.StrokeWidth = 1
	r.fill.Refresh()
	if o.selected {
		r.check.Show()
		r.check.Resource = IconResource(IconCheck, contrastOn(o.col, p))
		r.check.Refresh()
	} else {
		r.check.Hide()
	}
	r.Layout(o.Size())
}

func (r *colorSwatchRenderer) Refresh() { r.sync() }

func (r *colorSwatchRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.ring, r.fill, r.check}
}

func (r *colorSwatchRenderer) Destroy() {}

// ── 颜色工具 ────────────────────────────────────────────────────────

func colorsEqual(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return uint8(ar>>8) == uint8(br>>8) && uint8(ag>>8) == uint8(bg>>8) &&
		uint8(ab>>8) == uint8(bb>>8) && uint8(aa>>8) == uint8(ba>>8)
}

func contrastOn(c color.Color, p uikit.Token) color.Color {
	r, g, b, _ := c.RGBA()
	lum := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 65535.0
	if lum > 0.62 {
		return p.Text
	}
	return p.AccentText
}

func colorHex(c color.Color) string {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	return "#" + hexByte(n.R) + hexByte(n.G) + hexByte(n.B)
}

const hexDigits = "0123456789ABCDEF"

func hexByte(v uint8) string {
	return string([]byte{hexDigits[v>>4], hexDigits[v&0x0f]})
}

// parseHexColor 解析 #RGB / #RRGGBB / #RRGGBBAA。
func parseHexColor(s string) (color.Color, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "#")
	switch len(s) {
	case 3:
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	case 6:
	case 8:
	default:
		return nil, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return nil, false
	}
	if len(s) == 8 {
		return color.NRGBA{R: uint8(v >> 24), G: uint8(v >> 16), B: uint8(v >> 8), A: uint8(v)}, true
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, true
}
