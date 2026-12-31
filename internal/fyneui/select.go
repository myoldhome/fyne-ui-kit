package fyneui

import (
	"image/color"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// SelectOption 是选择器选项。
type SelectOption struct {
	Label    string
	Value    string
	Disabled bool
}

// SelectConfig 是选择器配置。
// Multiple / Searchable / AllowClear 为零值时保持原来的单选弹出菜单行为。
type SelectConfig struct {
	Options     []SelectOption
	Value       string   // 单选值；多选时作为第一个值的兼容写法
	Values      []string // 多选初始值
	Multiple    bool
	Searchable  bool
	AllowClear  bool
	MaxTagCount int // 多选触发框最多展示的标签数，默认 3
	Placeholder string
	Disabled    bool
	Size        Size
	OnChanged   func(string)
	// OnChangedMulti 仅在选择器为 Multiple 时触发；传参为当前选中值的副本。
	OnChangedMulti func([]string)
}

// Select 是下拉选择器（对应 Ant Design Select）。
// 单选且不可搜索时保留原生弹出菜单；多选或可搜索时使用自绘下拉面板。
type Select struct {
	widget.BaseWidget
	mu         sync.RWMutex
	cfg        SelectConfig
	values     []string
	hover      bool
	down       bool
	popup      *widget.PopUpMenu
	items      []*fyne.MenuItem
	drop       *widget.PopUp
	panel      *selectDropdown
	search     *Input
	panelBody  *fyne.Container
	panelScrl  *container.Scroll
	panelWidth float32
	render     *selectRenderer
}

var (
	_ fyne.Tappable      = (*Select)(nil)
	_ desktop.Hoverable  = (*Select)(nil)
	_ desktop.Keyable    = (*Select)(nil)
	_ desktop.Cursorable = (*Select)(nil)
)

// NewSelect 创建选择器。
func NewSelect(cfg SelectConfig) *Select {
	if cfg.MaxTagCount <= 0 {
		cfg.MaxTagCount = 3
	}
	s := &Select{cfg: cfg}
	if cfg.Multiple {
		if len(cfg.Values) > 0 {
			s.values = append([]string(nil), cfg.Values...)
		} else if cfg.Value != "" {
			s.values = []string{cfg.Value}
		}
		if len(s.values) > 0 && cfg.Value == "" {
			cfg.Value = s.values[0]
		}
		s.cfg = cfg
	} else if cfg.Value != "" {
		s.values = []string{cfg.Value}
	}
	s.ExtendBaseWidget(s)
	return s
}

// NewSelectStrings 用字符串切片快速创建选择器。
func NewSelectStrings(options []string, value string, onChanged func(string)) *Select {
	opts := make([]SelectOption, len(options))
	for i, o := range options {
		opts[i] = SelectOption{Label: o, Value: o}
	}
	return NewSelect(SelectConfig{Options: opts, Value: value, OnChanged: onChanged})
}

// Selected 返回当前选中的值；多选时返回第一个选中值。
func (s *Select) Selected() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.values) == 0 {
		return ""
	}
	return s.values[0]
}

// SelectedValues 返回当前选中值的副本。
func (s *Select) SelectedValues() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]string(nil), s.values...)
}

// SetValue 设置当前值（不触发 OnChanged）。多选时等价于只选中一个值。
func (s *Select) SetValue(v string) {
	s.mu.Lock()
	if s.cfg.Multiple {
		if v == "" {
			s.values = nil
		} else {
			s.values = []string{v}
		}
		s.cfg.Values = append([]string(nil), s.values...)
	}
	s.cfg.Value = v
	s.mu.Unlock()
	s.Refresh()
}

// SetValues 设置多选值（不触发 OnChanged）；单选时取第一个值。
func (s *Select) SetValues(vs []string) {
	s.mu.Lock()
	if s.cfg.Multiple {
		s.values = append([]string(nil), vs...)
		s.cfg.Values = append([]string(nil), s.values...)
		if len(s.values) > 0 {
			s.cfg.Value = s.values[0]
		} else {
			s.cfg.Value = ""
		}
	} else {
		s.values = nil
		s.cfg.Value = ""
		if len(vs) > 0 {
			s.values = []string{vs[0]}
			s.cfg.Value = vs[0]
		}
	}
	s.mu.Unlock()
	s.Refresh()
}

// Clear 清空选择（不触发回调）。
func (s *Select) Clear() { s.SetValues(nil) }

// SetOptions 替换选项列表。
func (s *Select) SetOptions(opts []SelectOption) {
	s.mu.Lock()
	s.cfg.Options = opts
	s.mu.Unlock()
	s.Refresh()
}

// SetDisabled 切换禁用态。
func (s *Select) SetDisabled(v bool) {
	s.mu.Lock()
	s.cfg.Disabled = v
	s.mu.Unlock()
	if v {
		s.Close()
	}
	s.Refresh()
}

// PopupOpen 返回下拉面板是否打开。
// 若浮层已被点击外部等方式关闭，会顺手清理残留引用，
// 避免下一次点击被误判为“再次点击关闭”而毫无反应。
func (s *Select) PopupOpen() bool {
	if s.popup != nil && !s.popup.Visible() {
		s.popup = nil
	}
	if s.drop != nil && !s.drop.Visible() {
		s.drop = nil
		s.panel = nil
		s.search = nil
		s.panelBody = nil
		s.panelScrl = nil
	}
	return s.popup != nil || s.drop != nil
}

// Open 展开下拉面板（等同于点击选择框）。
func (s *Select) Open() { s.Tapped(nil) }

// Close 关闭下拉面板。
func (s *Select) Close() {
	if s.drop != nil {
		s.drop.Hide()
	}
	if s.popup != nil {
		s.popup.Hide()
	}
	s.popup = nil
	s.drop = nil
	s.panel = nil
	s.search = nil
	s.panelBody = nil
	s.panelScrl = nil
	s.Refresh()
}

func (s *Select) label() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cfg.Multiple {
		labels := make([]string, 0, len(s.values))
		for _, v := range s.values {
			for _, o := range s.cfg.Options {
				if o.Value == v {
					labels = append(labels, o.Label)
					break
				}
			}
		}
		return strings.Join(labels, "、")
	}
	for _, o := range s.cfg.Options {
		if o.Value == s.cfg.Value {
			return o.Label
		}
	}
	return ""
}

func (s *Select) CreateRenderer() fyne.WidgetRenderer {
	if s.render == nil {
		r := &selectRenderer{owner: s}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)
		r.txt = textObj("", uikit.FS13, color.Black, false)
		r.arrow = canvas.NewImageFromResource(nil)
		r.arrow.FillMode = canvas.ImageFillContain
		r.clear = canvas.NewImageFromResource(nil)
		r.clear.FillMode = canvas.ImageFillContain
		r.more = textObj("", uikit.FS12, color.Black, false)
		for i := 0; i < 8; i++ {
			r.chipBgs = append(r.chipBgs, newRoundRect(color.Transparent, color.Transparent, 1, 4))
			r.chipTxts = append(r.chipTxts, textObj("", uikit.FS12, color.Black, false))
		}
		s.render = r
		s.apply()
	}
	return s.render
}

func (s *Select) apply() {
	r := s.render
	if r == nil {
		return
	}
	p := paletteOfWidget(s)
	s.mu.RLock()
	cfg, down := s.cfg, s.down
	values := append([]string(nil), s.values...)
	s.mu.RUnlock()

	fill := p.Surface0
	stroke := p.Border
	if cfg.Disabled {
		fill = p.Surface1
		stroke = p.Border
	} else if down || s.PopupOpen() {
		fill = p.Surface1
		stroke = p.Accent
	} else if s.hover {
		fill = p.Surface1
		stroke = p.BorderStrong
	}
	r.bg.FillColor = fill
	r.bg.StrokeColor = stroke
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusSM
	r.bg.Refresh()
	_ = cfg

	singleLabel := ""
	if !cfg.Multiple {
		for _, o := range cfg.Options {
			if o.Value == cfg.Value {
				singleLabel = o.Label
				break
			}
		}
	}
	if cfg.Multiple && len(values) > 0 {
		r.txt.Hide()
		labels := make([]string, 0, len(values))
		for _, v := range values {
			for _, o := range cfg.Options {
				if o.Value == v {
					labels = append(labels, o.Label)
					break
				}
			}
		}
		r.chipLabels = labels
		for i := range r.chipBgs {
			if i < len(labels) {
				r.chipTxts[i].Text = labels[i]
				r.chipTxts[i].TextSize = uikit.FS12
				r.chipTxts[i].Color = p.Text2
				if cfg.Disabled {
					r.chipTxts[i].Color = p.Text3
				}
				r.chipTxts[i].Refresh()
				r.chipBgs[i].FillColor = p.Surface1
				r.chipBgs[i].StrokeColor = p.Border
				r.chipBgs[i].StrokeWidth = 1
				r.chipBgs[i].CornerRadius = 4
				r.chipBgs[i].Refresh()
			}
		}
	} else {
		r.chipLabels = nil
		r.txt.Show()
		if singleLabel == "" {
			r.txt.Text = cfg.Placeholder
			if r.txt.Text == "" {
				r.txt.Text = "请选择"
			}
			r.txt.Color = p.Text3
		} else {
			r.txt.Text = singleLabel
			r.txt.Color = p.Text
			if cfg.Disabled {
				r.txt.Color = p.Text3
			}
		}
		r.txt.TextSize = cfg.Size.FontSize()
		r.txt.Refresh()
	}
	icCol := p.Text3
	if s.PopupOpen() && !cfg.Disabled {
		icCol = p.Accent
	}
	r.arrow.Resource = IconResource(IconChevronDown, icCol)
	r.arrow.Refresh()
	clearCol := p.Text3
	if s.hover {
		clearCol = p.Text2
	}
	r.clear.Resource = IconResource(IconX, clearCol)
	r.clear.Refresh()
	r.more.Color = p.Text3
	r.more.Refresh()
}

func (s *Select) openMenu() {
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()
	if cfg.Disabled || s.PopupOpen() {
		return
	}
	if cfg.Multiple || cfg.Searchable {
		s.openPanel()
		return
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(s)
	if c == nil {
		return
	}
	items := make([]*fyne.MenuItem, 0, len(cfg.Options))
	for _, opt := range cfg.Options {
		opt := opt
		item := fyne.NewMenuItem(opt.Label, func() {
			s.mu.Lock()
			s.cfg.Value = opt.Value
			s.values = []string{opt.Value}
			cb := s.cfg.OnChanged
			s.mu.Unlock()
			s.popup = nil
			s.Refresh()
			if cb != nil {
				cb(opt.Value)
			}
		})
		item.Disabled = opt.Disabled
		item.Checked = opt.Value == cfg.Value
		items = append(items, item)
	}
	s.items = items
	menu := fyne.NewMenu("", items...)
	pm := widget.NewPopUpMenu(menu, c)
	if pm == nil {
		return
	}
	pm.Resize(fyne.NewSize(s.Size().Width, pm.MinSize().Height))
	if prev := pm.OnDismiss; prev != nil {
		pm.OnDismiss = func() {
			prev()
			if s.popup == pm {
				s.popup = nil
			}
			s.Refresh()
		}
	} else {
		pm.OnDismiss = func() {
			if s.popup == pm {
				s.popup = nil
			}
			s.Refresh()
		}
	}
	s.popup = pm
	pm.ShowAtRelativePosition(fyne.NewPos(0, s.Size().Height+2), s)
	s.Refresh()
}

func (s *Select) openPanel() {
	c := fyne.CurrentApp().Driver().CanvasForObject(s)
	if c == nil {
		return
	}
	s.mu.RLock()
	cfg := s.cfg
	values := append([]string(nil), s.values...)
	s.mu.RUnlock()
	selected := map[string]bool{}
	for _, v := range values {
		selected[v] = true
	}
	panel := newSelectDropdown(cfg.Options, selected, cfg.Multiple, func(opt SelectOption) {
		s.pickOption(opt)
	})
	panel.SetOnClose(func() { s.Close() })
	s.panel = panel
	width := s.Size().Width
	if width < 220 {
		width = 220
	}
	s.panelWidth = width
	panel.Resize(fyne.NewSize(width, float32(len(panel.options))*selectRowH+8))
	sc := container.NewVScroll(panel)
	s.panelScrl = sc
	listH := panel.idealHeight()
	sc.SetMinSize(fyne.NewSize(width, listH))
	if cfg.Searchable {
		s.search = NewInput(InputConfig{Placeholder: "搜索选项", AllowClear: true})
		s.search.SetOnChanged(func(q string) {
			if s.panel != nil {
				s.panel.SetFilter(q)
				s.resizePanel()
			}
		})
		s.search.setKeyHandler(func(ev *fyne.KeyEvent) bool {
			return s.panelKey(ev)
		})
		s.panelBody = Col(0, s.search, Divider(), sc)
	} else {
		s.panelBody = Col(0, sc)
	}
	height := listH
	if cfg.Searchable {
		height += 41
	}
	s.panelBody.Resize(fyne.NewSize(width, height))
	pm := widget.NewPopUp(s.panelBody, c)
	pm.Resize(fyne.NewSize(width, height))
	s.drop = pm
	pm.ShowAtRelativePosition(popupAnchorPos(s, fyne.NewSize(width, height)), s)
	if cfg.Searchable {
		c.Focus(s.search.entry)
	} else {
		c.Focus(panel)
	}
	s.Refresh()
}

// panelKey 处理自绘下拉的键盘操作：上下移动、回车选择、Esc 关闭。
func (s *Select) panelKey(ev *fyne.KeyEvent) bool {
	if ev == nil || s.panel == nil {
		return false
	}
	switch ev.Name {
	case fyne.KeyDown:
		s.panel.MoveActive(1)
		return true
	case fyne.KeyUp:
		s.panel.MoveActive(-1)
		return true
	case fyne.KeyReturn, fyne.KeyEnter:
		s.panel.PickActive()
		return true
	case fyne.KeyEscape:
		s.Close()
		return true
	}
	return false
}

// resizePanel 在过滤结果变化后重新计算弹层高度与位置（上限 8 行，超出滚动）。
func (s *Select) resizePanel() {
	if s.drop == nil || s.panel == nil || s.panelBody == nil {
		return
	}
	s.panel.mu.RLock()
	n := len(s.panel.options)
	opts := append([]SelectOption(nil), s.panel.options...)
	s.panel.mu.RUnlock()
	rows := n
	if rows < 1 {
		rows = 1
	}
	fullH := float32(rows)*selectRowH + 8
	listH := float32(n)*selectRowH + 8
	if n > 8 {
		listH = 8*selectRowH + 8
	}
	if listH < selectRowH+8 {
		listH = selectRowH + 8
	}
	w := s.panelWidth
	_ = opts
	s.panel.Resize(fyne.NewSize(w, fullH))
	if s.panelScrl != nil {
		s.panelScrl.SetMinSize(fyne.NewSize(w, listH))
	}
	height := listH
	if s.search != nil {
		height += 41
	}
	s.panelBody.Resize(fyne.NewSize(w, height))
	s.panelBody.Refresh()
	s.drop.Resize(fyne.NewSize(w, height))
	s.drop.ShowAtRelativePosition(popupAnchorPos(s, fyne.NewSize(w, height)), s)
}

func (s *Select) pickOption(opt SelectOption) {
	s.mu.Lock()
	cfg := s.cfg
	if cfg.Multiple {
		found := false
		for i, v := range s.values {
			if v == opt.Value {
				s.values = append(s.values[:i], s.values[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			s.values = append(s.values, opt.Value)
		}
		s.cfg.Values = append([]string(nil), s.values...)
		if len(s.values) > 0 {
			s.cfg.Value = s.values[0]
		} else {
			s.cfg.Value = ""
		}
		cb := s.cfg.OnChangedMulti
		out := append([]string(nil), s.values...)
		s.mu.Unlock()
		if s.panel != nil {
			s.panel.SetSelected(s.values)
		}
		s.Refresh()
		if cb != nil {
			cb(out)
		}
		return
	}
	s.cfg.Value = opt.Value
	s.values = []string{opt.Value}
	cb := s.cfg.OnChanged
	s.mu.Unlock()
	s.Close()
	if cb != nil {
		cb(opt.Value)
	}
}

func (s *Select) clearWithNotify() {
	s.mu.Lock()
	wasEmpty := len(s.values) == 0
	s.values = nil
	s.cfg.Value = ""
	s.cfg.Values = nil
	cb := s.cfg.OnChanged
	cbMulti := s.cfg.OnChangedMulti
	multiple := s.cfg.Multiple
	s.mu.Unlock()
	if wasEmpty {
		return
	}
	if multiple {
		if s.panel != nil {
			s.panel.SetSelected(nil)
		}
		if cbMulti != nil {
			cbMulti([]string{})
		}
	} else if cb != nil {
		cb("")
	}
	s.Refresh()
}

func (s *Select) Tapped(ev *fyne.PointEvent) {
	s.mu.RLock()
	disabled := s.cfg.Disabled
	allowClear := s.cfg.AllowClear
	hasValue := len(s.values) > 0
	s.mu.RUnlock()
	if disabled {
		return
	}
	if allowClear && hasValue && ev != nil && s.render != nil && s.render.clearVisible {
		cr := s.render.clearRect
		if ev.Position.X >= cr.x && ev.Position.X <= cr.x+cr.w && ev.Position.Y >= cr.y && ev.Position.Y <= cr.y+cr.h {
			s.clearWithNotify()
			return
		}
	}
	if s.PopupOpen() {
		s.Close()
		return
	}
	s.openMenu()
}

func (s *Select) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyEscape {
		s.Close()
		return
	}
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeySpace || e.Name == fyne.KeyDown {
		s.openMenu()
	}
}
func (s *Select) TypedRune(rune) {}
func (s *Select) FocusGained()   {}
func (s *Select) FocusLost()     {}
func (s *Select) KeyDown(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyEscape {
		s.Close()
		return
	}
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeySpace || e.Name == fyne.KeyDown {
		s.openMenu()
	}
}
func (s *Select) KeyUp(*fyne.KeyEvent) {}

func (s *Select) MouseIn(*desktop.MouseEvent)    { s.hover = true; s.Refresh() }
func (s *Select) MouseMoved(*desktop.MouseEvent) {}
func (s *Select) MouseOut()                      { s.hover = false; s.Refresh() }
func (s *Select) MouseDown(*desktop.MouseEvent)  { s.down = true; s.Refresh() }
func (s *Select) MouseUp(*desktop.MouseEvent)    { s.down = false; s.Refresh() }
func (s *Select) Cursor() desktop.Cursor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cfg.Disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

type selectRenderer struct {
	owner        *Select
	bg           *canvas.Rectangle
	txt          *canvas.Text
	arrow        *canvas.Image
	clear        *canvas.Image
	more         *canvas.Text
	chipBgs      []*canvas.Rectangle
	chipTxts     []*canvas.Text
	chipLabels   []string
	clearRect    rectBox
	clearVisible bool
}

func (r *selectRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.owner.mu.RLock()
	cfg := r.owner.cfg
	single := !cfg.Multiple || len(r.owner.values) == 0
	hasValue := len(r.owner.values) > 0
	r.owner.mu.RUnlock()
	pad := uikit.Spacing3
	right := float32(16 + 8)
	r.arrow.Resize(fyne.NewSize(12, 12))
	arrowX := size.Width - 8 - 12
	r.arrow.Move(fyne.NewPos(arrowX, (size.Height-12)/2))
	r.clearRect = rectBox{x: arrowX - 22, y: (size.Height - 20) / 2, w: 20, h: 20}
	r.clearVisible = cfg.AllowClear && !cfg.Disabled && hasValue
	if r.clearVisible {
		r.clear.Show()
		r.clear.Resize(fyne.NewSize(12, 12))
		r.clear.Move(fyne.NewPos(r.clearRect.x+4, (size.Height-12)/2))
		right += 20
	} else {
		r.clear.Hide()
	}
	if single {
		r.txt.Resize(fyne.NewSize(size.Width-pad*2-right, size.Height))
		// canvas.Text 会在自身高度内垂直居中，y 保持 0。
		r.txt.Move(fyne.NewPos(pad, 0))
		r.more.Hide()
		for i := range r.chipBgs {
			r.chipBgs[i].Hide()
			r.chipTxts[i].Hide()
		}
		return
	}
	r.txt.Hide()
	avail := size.Width - pad - right
	x := pad
	shown := 0
	maxTag := cfg.MaxTagCount
	if maxTag <= 0 {
		maxTag = 3
	}
	if maxTag > len(r.chipBgs) {
		maxTag = len(r.chipBgs)
	}
	for i, bg := range r.chipBgs {
		if i >= len(r.chipLabels) || shown >= maxTag {
			bg.Hide()
			r.chipTxts[i].Hide()
			continue
		}
		lbl := r.chipLabels[i]
		w := measure(lbl, uikit.FS12, false).Width + 12
		remaining := len(r.chipLabels) - i - 1
		reserve := float32(0)
		if remaining > 0 {
			reserve = 34 // 给 "+N" 留出空间
		}
		if x+w > pad+avail-reserve {
			bg.Hide()
			r.chipTxts[i].Hide()
			continue
		}
		bg.Show()
		bg.Resize(fyne.NewSize(w, 20))
		bg.Move(fyne.NewPos(x, (size.Height-20)/2))
		r.chipTxts[i].Show()
		th := measure(lbl, uikit.FS12, false).Height
		r.chipTxts[i].Resize(fyne.NewSize(w-8, th))
		r.chipTxts[i].Move(fyne.NewPos(x+6, (size.Height-th)/2))
		x += w + 4
		shown++
	}
	if shown < len(r.chipLabels) {
		r.more.Text = "+" + itoa(len(r.chipLabels)-shown)
		r.more.Show()
		th := measure(r.more.Text, uikit.FS12, false).Height
		r.more.Resize(fyne.NewSize(28, th))
		r.more.Move(fyne.NewPos(x+2, (size.Height-th)/2))
	} else {
		r.more.Hide()
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func (r *selectRenderer) MinSize() fyne.Size {
	r.owner.mu.RLock()
	cfg := r.owner.cfg
	r.owner.mu.RUnlock()
	w := float32(160)
	for _, o := range cfg.Options {
		if mw := measure(o.Label, cfg.Size.FontSize(), false).Width + 48; mw > w {
			w = mw
		}
	}
	if cfg.Placeholder != "" {
		if mw := measure(cfg.Placeholder, cfg.Size.FontSize(), false).Width + 48; mw > w {
			w = mw
		}
	}
	return fyne.NewSize(w, cfg.Size.Height())
}

func (r *selectRenderer) Refresh() {
	r.owner.apply()
	r.Layout(r.owner.Size())
	r.bg.Refresh()
	r.txt.Refresh()
	r.arrow.Refresh()
	r.clear.Refresh()
	r.more.Refresh()
	for i := range r.chipBgs {
		r.chipBgs[i].Refresh()
		r.chipTxts[i].Refresh()
	}
}

func (r *selectRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.bg, r.txt}
	for i := range r.chipBgs {
		objs = append(objs, r.chipBgs[i], r.chipTxts[i])
	}
	objs = append(objs, r.more, r.clear, r.arrow)
	return objs
}

func (r *selectRenderer) Destroy() {}

// ── 自绘下拉面板（多选 / 可搜索） ─────────────────────────────────────

const selectRowH float32 = 32

type selectDropdown struct {
	widget.BaseWidget
	mu       sync.RWMutex
	all      []SelectOption
	options  []SelectOption
	selected map[string]bool
	multiple bool
	filter   string
	hover    int
	active   int
	onPick   func(SelectOption)
	onClose  func()
	render   *selectDropdownRenderer
}

var (
	_ fyne.Tappable      = (*selectDropdown)(nil)
	_ fyne.Focusable     = (*selectDropdown)(nil)
	_ desktop.Hoverable  = (*selectDropdown)(nil)
	_ desktop.Cursorable = (*selectDropdown)(nil)
)

func newSelectDropdown(options []SelectOption, selected map[string]bool, multiple bool, onPick func(SelectOption)) *selectDropdown {
	d := &selectDropdown{all: append([]SelectOption(nil), options...), options: append([]SelectOption(nil), options...),
		selected: selected, multiple: multiple, onPick: onPick, hover: -1, active: -1}
	if d.selected == nil {
		d.selected = map[string]bool{}
	}
	d.resetActive()
	d.ExtendBaseWidget(d)
	return d
}

// SetOnClose 设置 Esc 关闭回调。
func (d *selectDropdown) SetOnClose(fn func()) {
	d.mu.Lock()
	d.onClose = fn
	d.mu.Unlock()
}

// resetActive 将键盘高亮定位到当前选中项或首个可用项。
func (d *selectDropdown) resetActive() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.active = -1
	for i, o := range d.options {
		if !o.Disabled && d.selected[o.Value] {
			d.active = i
			return
		}
	}
	for i, o := range d.options {
		if !o.Disabled {
			d.active = i
			return
		}
	}
}

// MoveActive 按方向键移动高亮项，自动跳过禁用项并循环。
func (d *selectDropdown) MoveActive(delta int) {
	d.mu.Lock()
	n := len(d.options)
	if n == 0 {
		d.mu.Unlock()
		return
	}
	idx := d.active
	if idx < 0 || idx >= n {
		if delta > 0 {
			idx = -1
		} else {
			idx = 0
		}
	}
	for step := 0; step < n; step++ {
		idx = (idx + delta) % n
		if idx < 0 {
			idx += n
		}
		if !d.options[idx].Disabled {
			break
		}
	}
	d.active = idx
	d.mu.Unlock()
	d.Refresh()
}

// ActiveOption 返回当前键盘高亮项。
func (d *selectDropdown) ActiveOption() (SelectOption, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.active < 0 || d.active >= len(d.options) || d.options[d.active].Disabled {
		return SelectOption{}, false
	}
	return d.options[d.active], true
}

// PickActive 触发当前高亮项的选择。
func (d *selectDropdown) PickActive() {
	opt, ok := d.ActiveOption()
	if !ok {
		return
	}
	if d.onPick != nil {
		d.onPick(opt)
	}
}

func (d *selectDropdown) FocusGained()   { d.Refresh() }
func (d *selectDropdown) FocusLost()     { d.Refresh() }
func (d *selectDropdown) TypedRune(rune) {}
func (d *selectDropdown) TypedKey(ev *fyne.KeyEvent) {
	if ev == nil {
		return
	}
	switch ev.Name {
	case fyne.KeyDown:
		d.MoveActive(1)
	case fyne.KeyUp:
		d.MoveActive(-1)
	case fyne.KeyReturn, fyne.KeyEnter:
		d.PickActive()
	case fyne.KeyEscape:
		d.mu.RLock()
		fn := d.onClose
		d.mu.RUnlock()
		if fn != nil {
			fn()
		}
	}
}

func (d *selectDropdown) idealHeight() float32 {
	d.mu.RLock()
	n := len(d.options)
	d.mu.RUnlock()
	if n <= 0 {
		return selectRowH + 12
	}
	if n > 8 {
		n = 8
	}
	return float32(n)*selectRowH + 8
}

func (d *selectDropdown) SetFilter(q string) {
	d.mu.Lock()
	d.filter = strings.ToLower(strings.TrimSpace(q))
	q = d.filter
	if q == "" {
		d.options = append([]SelectOption(nil), d.all...)
	} else {
		var out []SelectOption
		for _, o := range d.all {
			if strings.Contains(strings.ToLower(o.Label), q) || strings.Contains(strings.ToLower(o.Value), q) {
				out = append(out, o)
			}
		}
		d.options = out
	}
	d.hover = -1
	d.mu.Unlock()
	d.resetActive()
	d.Refresh()
}

// SetOptions 替换当前展示的选项，并清空过滤条件（AutoComplete 使用）。
func (d *selectDropdown) SetOptions(opts []SelectOption) {
	d.mu.Lock()
	d.all = append([]SelectOption(nil), opts...)
	d.options = append([]SelectOption(nil), opts...)
	d.filter = ""
	d.hover = -1
	d.mu.Unlock()
	d.resetActive()
	d.Refresh()
}

func (d *selectDropdown) SetSelected(values []string) {
	d.mu.Lock()
	d.selected = map[string]bool{}
	for _, v := range values {
		d.selected[v] = true
	}
	d.mu.Unlock()
	d.Refresh()
}

func (d *selectDropdown) CreateRenderer() fyne.WidgetRenderer {
	if d.render == nil {
		d.render = &selectDropdownRenderer{owner: d}
		d.render.rebuild()
	}
	return d.render
}

type selectDropdownRenderer struct {
	owner    *selectDropdown
	bg       *canvas.Rectangle
	rowRects []rectBox
	objects  []fyne.CanvasObject
}

func (r *selectDropdownRenderer) rebuild() {
	d := r.owner
	d.mu.RLock()
	opts := append([]SelectOption(nil), d.options...)
	selected := map[string]bool{}
	for k, v := range d.selected {
		selected[k] = v
	}
	hover := d.hover
	active := d.active
	d.mu.RUnlock()
	p := paletteOfWidget(d)
	r.bg = newRoundRect(p.MenuBg, p.Border, 1, uikit.RadiusLG)
	r.rowRects = make([]rectBox, len(opts))
	r.objects = []fyne.CanvasObject{r.bg}
	for i, opt := range opts {
		y := float32(4) + float32(i)*selectRowH
		r.rowRects[i] = rectBox{x: 4, y: y, w: 212, h: selectRowH}
		bg := newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM)
		if i == hover && !opt.Disabled {
			bg.FillColor = p.Hover
		} else if i == active && !opt.Disabled {
			bg.FillColor = p.Surface1
		}
		bg.Refresh()
		r.objects = append(r.objects, bg)
		textX := float32(12)
		if d.multiple {
			box := newRoundRect(p.MenuBg, p.Border, 1, 4)
			if selected[opt.Value] {
				box.FillColor = p.Accent
				box.StrokeColor = p.Accent
			}
			if opt.Disabled {
				box.FillColor = p.Surface1
			}
			r.objects = append(r.objects, box)
			textX = 36
		} else if selected[opt.Value] {
			chk := canvas.NewImageFromResource(IconResource(IconCheck, p.Accent))
			chk.FillMode = canvas.ImageFillContain
			chk.Move(fyne.NewPos(188, y+(selectRowH-12)/2))
			chk.Resize(fyne.NewSize(12, 12))
			r.objects = append(r.objects, chk)
		}
		col := p.Text
		if opt.Disabled {
			col = p.Text3
		} else if selected[opt.Value] {
			col = p.AccentSoftText
		}
		txt := textObj(opt.Label, uikit.FS13, col, selected[opt.Value])
		txt.Move(fyne.NewPos(textX, y+(selectRowH-measure(opt.Label, uikit.FS13, false).Height)/2))
		r.objects = append(r.objects, txt)
	}
	// 多选勾选图标单独追加，保持底框在下、文字在上。
	for i, opt := range opts {
		if d.multiple && selected[opt.Value] {
			y := float32(4) + float32(i)*selectRowH
			chk := canvas.NewImageFromResource(IconResource(IconCheck, p.AccentText))
			chk.FillMode = canvas.ImageFillContain
			chk.Move(fyne.NewPos(15, y+(selectRowH-12)/2))
			chk.Resize(fyne.NewSize(12, 12))
			r.objects = append(r.objects, chk)
		}
	}
	_ = p
	_ = hover
}

func (r *selectDropdownRenderer) Layout(size fyne.Size) {
	d := r.owner
	d.mu.RLock()
	opts := append([]SelectOption(nil), d.options...)
	selected := map[string]bool{}
	for k, v := range d.selected {
		selected[k] = v
	}
	d.mu.RUnlock()
	innerW := size.Width - 8
	if r.bg != nil {
		r.bg.Resize(size)
		r.bg.Move(fyne.NewPos(0, 0))
	}
	// 逐行重新定位：对象构建顺序为 [bg, (row bg), (box), (chk-left), text, (chk-right)]。
	objIdx := 1
	for i := range opts {
		y := float32(4) + float32(i)*selectRowH
		r.rowRects[i] = rectBox{x: 4, y: y, w: innerW, h: selectRowH}
		bg := r.objects[objIdx].(*canvas.Rectangle)
		bg.Resize(fyne.NewSize(innerW, selectRowH))
		bg.Move(fyne.NewPos(4, y))
		objIdx++
		textX := float32(12)
		if d.multiple {
			box := r.objects[objIdx].(*canvas.Rectangle)
			box.Resize(fyne.NewSize(16, 16))
			box.Move(fyne.NewPos(12, y+(selectRowH-16)/2))
			objIdx++
			textX = 36
		} else {
			// 单选选中时 chk 在 text 之前；未选中没有。
			// rebuild 中单选 chk 插在 text 前，这里按对象类型识别。
			if objIdx < len(r.objects) {
				if img, ok := r.objects[objIdx].(*canvas.Image); ok {
					img.Resize(fyne.NewSize(12, 12))
					img.Move(fyne.NewPos(innerW-16, y+(selectRowH-12)/2))
					objIdx++
				}
			}
		}
		if objIdx < len(r.objects) {
			if txt, ok := r.objects[objIdx].(*canvas.Text); ok {
				txt.Resize(fyne.NewSize(innerW-textX-28, selectRowH))
				txt.Move(fyne.NewPos(textX, y+(selectRowH-measure(txt.Text, uikit.FS13, false).Height)/2))
				objIdx++
			}
		}
	}
	// 多选勾选图标在最后统一追加。
	if d.multiple {
		for i, opt := range opts {
			if selected[opt.Value] && objIdx < len(r.objects) {
				if img, ok := r.objects[objIdx].(*canvas.Image); ok {
					y := float32(4) + float32(i)*selectRowH
					img.Resize(fyne.NewSize(12, 12))
					img.Move(fyne.NewPos(15, y+(selectRowH-12)/2))
					objIdx++
				}
			}
		}
	}
}

func (r *selectDropdownRenderer) MinSize() fyne.Size {
	d := r.owner
	d.mu.RLock()
	n := len(d.options)
	d.mu.RUnlock()
	h := float32(n)*selectRowH + 8
	if h < selectRowH+8 {
		h = selectRowH + 8
	}
	return fyne.NewSize(220, h)
}

func (r *selectDropdownRenderer) Refresh() {
	r.rebuild()
	r.Layout(r.owner.Size())
}

func (r *selectDropdownRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *selectDropdownRenderer) Destroy() {}

func (d *selectDropdown) Tapped(ev *fyne.PointEvent) {
	if ev == nil || d.render == nil {
		return
	}
	d.mu.RLock()
	opts := append([]SelectOption(nil), d.options...)
	d.mu.RUnlock()
	for i, rr := range d.render.rowRects {
		if ev.Position.Y >= rr.y && ev.Position.Y <= rr.y+rr.h {
			if i >= len(opts) || opts[i].Disabled {
				return
			}
			if d.onPick != nil {
				d.onPick(opts[i])
			}
			return
		}
	}
}

func (d *selectDropdown) MouseIn(e *desktop.MouseEvent) {
	if e != nil {
		d.updateHover(e.Position)
	}
}
func (d *selectDropdown) MouseMoved(e *desktop.MouseEvent) {
	if e != nil {
		d.updateHover(e.Position)
	}
}
func (d *selectDropdown) MouseOut() {
	d.mu.Lock()
	changed := d.hover != -1
	d.hover = -1
	d.mu.Unlock()
	if changed {
		d.Refresh()
	}
}

func (d *selectDropdown) updateHover(pos fyne.Position) {
	if d.render == nil {
		return
	}
	idx := -1
	for i, rr := range d.render.rowRects {
		if pos.X >= rr.x && pos.X <= rr.x+rr.w && pos.Y >= rr.y && pos.Y <= rr.y+rr.h {
			idx = i
			break
		}
	}
	d.mu.Lock()
	changed := idx != d.hover
	d.hover = idx
	d.mu.Unlock()
	if changed {
		d.Refresh()
	}
}

func (d *selectDropdown) Cursor() desktop.Cursor {
	d.mu.RLock()
	h := d.hover
	d.mu.RUnlock()
	if h >= 0 && d.render != nil && h < len(d.render.rowRects) {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}
