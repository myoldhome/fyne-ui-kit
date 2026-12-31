package fyneui

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// CascaderOption 是级联选择选项。
type CascaderOption struct {
	Label    string
	Value    string
	Children []CascaderOption
	Disabled bool
}

// CascaderConfig 是级联选择器配置（对应 Ant Design Cascader）。
type CascaderConfig struct {
	Options        []CascaderOption
	Value          []string // 选中路径的值，例如 ["zj", "hz"]
	Placeholder    string
	Disabled       bool
	Size           Size
	ChangeOnSelect bool // 允许选中非叶子节点
	OnChanged      func([]string)
}

// Cascader 是级联选择器：点击逐列展开，叶子节点选中后关闭并回调。
type Cascader struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    CascaderConfig
	value  []string
	hover  bool
	popup  *widget.PopUp
	panel  *cascaderPanel
	render *cascaderRenderer
}

var (
	_ fyne.Tappable      = (*Cascader)(nil)
	_ desktop.Hoverable  = (*Cascader)(nil)
	_ desktop.Cursorable = (*Cascader)(nil)
)

// NewCascader 创建级联选择器。
func NewCascader(cfg CascaderConfig) *Cascader {
	if cfg.Placeholder == "" {
		cfg.Placeholder = "请选择"
	}
	c := &Cascader{cfg: cfg, value: append([]string(nil), cfg.Value...)}
	c.ExtendBaseWidget(c)
	return c
}

// Value 返回当前选中路径值的副本。
func (c *Cascader) Value() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]string(nil), c.value...)
}

// SetValue 设置选中路径（不触发 OnChanged）。
func (c *Cascader) SetValue(values []string) {
	c.mu.Lock()
	c.value = append([]string(nil), values...)
	c.mu.Unlock()
	c.Refresh()
}

// Clear 清空选择（不触发 OnChanged）。
func (c *Cascader) Clear() { c.SetValue(nil) }

// SetOptions 替换选项树。
func (c *Cascader) SetOptions(opts []CascaderOption) {
	c.mu.Lock()
	c.cfg.Options = opts
	c.mu.Unlock()
	c.Refresh()
}

// SetDisabled 切换禁用态。
func (c *Cascader) SetDisabled(v bool) {
	c.mu.Lock()
	c.cfg.Disabled = v
	c.mu.Unlock()
	if v {
		c.Close()
	}
	c.Refresh()
}

// PopupOpen 返回弹层是否打开。
func (c *Cascader) PopupOpen() bool {
	if !popupShowing(c.popup) {
		c.popup = nil
		c.panel = nil
	}
	return c.popup != nil
}

// Close 关闭弹层。
func (c *Cascader) Close() {
	if c.popup != nil {
		c.popup.Hide()
	}
	c.popup = nil
	c.panel = nil
	c.Refresh()
}

// Open 打开级联面板。
func (c *Cascader) Open() {
	if c == nil || c.PopupOpen() {
		return
	}
	c.mu.RLock()
	cfg := c.cfg
	values := append([]string(nil), c.value...)
	c.mu.RUnlock()
	if cfg.Disabled {
		return
	}
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	canvasObj := app.Driver().CanvasForObject(c)
	if canvasObj == nil {
		return
	}
	panel := newCascaderPanel(cfg.Options, values, cfg.ChangeOnSelect, func(path []string) {
		c.mu.Lock()
		c.value = append([]string(nil), path...)
		cb := c.cfg.OnChanged
		c.mu.Unlock()
		c.Close()
		if cb != nil {
			cb(append([]string(nil), path...))
		}
	})
	c.panel = panel
	ps := panel.MinSize()
	pm := widget.NewPopUp(panel, canvasObj)
	pm.Resize(ps)
	panel.onResize = func(next fyne.Size) {
		if c.popup != nil {
			c.popup.Resize(next)
		}
	}
	c.popup = pm
	pm.ShowAtRelativePosition(popupAnchorPos(c, ps), c)
	c.Refresh()
}

// Tapped 切换级联面板。
func (c *Cascader) Tapped(*fyne.PointEvent) {
	c.mu.RLock()
	disabled := c.cfg.Disabled
	c.mu.RUnlock()
	if disabled {
		return
	}
	if c.PopupOpen() {
		c.Close()
		return
	}
	c.Open()
}

func (c *Cascader) label() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	labels := cascaderPathLabels(c.cfg.Options, c.value)
	return joinPath(labels)
}

func joinPath(labels []string) string {
	out := ""
	for i, l := range labels {
		if i > 0 {
			out += " / "
		}
		out += l
	}
	return out
}

func cascaderPathLabels(options []CascaderOption, values []string) []string {
	var out []string
	cur := options
	for _, v := range values {
		found := false
		for _, o := range cur {
			if o.Value == v {
				out = append(out, o.Label)
				cur = o.Children
				found = true
				break
			}
		}
		if !found {
			break
		}
	}
	return out
}

func (c *Cascader) CreateRenderer() fyne.WidgetRenderer {
	if c.render == nil {
		r := &cascaderRenderer{owner: c}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)
		r.txt = textObj("", uikit.FS13, color.Black, false)
		r.arrow = canvas.NewImageFromResource(nil)
		r.arrow.FillMode = canvas.ImageFillContain
		c.render = r
		r.sync()
	}
	return c.render
}

func (c *Cascader) apply() { c.render.sync() }

func (c *Cascader) MouseIn(*desktop.MouseEvent)    { c.hover = true; c.Refresh() }
func (c *Cascader) MouseMoved(*desktop.MouseEvent) {}
func (c *Cascader) MouseOut()                      { c.hover = false; c.Refresh() }
func (c *Cascader) Cursor() desktop.Cursor {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.cfg.Disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

type cascaderRenderer struct {
	owner *Cascader
	bg    *canvas.Rectangle
	txt   *canvas.Text
	arrow *canvas.Image
}

func (r *cascaderRenderer) sync() {
	c := r.owner
	c.mu.RLock()
	cfg, hover, pm := c.cfg, c.hover, c.popup
	labels := cascaderPathLabels(cfg.Options, c.value)
	c.mu.RUnlock()
	open := popupShowing(pm)
	p := paletteOfWidget(c)
	fill := p.Surface0
	stroke := p.Border
	if cfg.Disabled {
		fill = p.Surface1
		stroke = p.Border
	} else if open {
		fill = p.Surface1
		stroke = p.Accent
	} else if hover {
		fill = p.Surface1
		stroke = p.BorderStrong
	}
	r.bg.FillColor = fill
	r.bg.StrokeColor = stroke
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusSM
	r.bg.Refresh()
	if len(labels) == 0 {
		r.txt.Text = cfg.Placeholder
		r.txt.Color = p.Text3
	} else {
		r.txt.Text = joinPath(labels)
		r.txt.Color = p.Text
		if cfg.Disabled {
			r.txt.Color = p.Text3
		}
	}
	r.txt.TextSize = cfg.Size.FontSize()
	r.txt.Refresh()
	icCol := p.Text3
	if open {
		icCol = p.Accent
	}
	r.arrow.Resource = IconResource(IconChevronDown, icCol)
	r.arrow.Refresh()
}

func (r *cascaderRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	pad := uikit.Spacing3
	r.arrow.Resize(fyne.NewSize(12, 12))
	r.arrow.Move(fyne.NewPos(size.Width-8-12, (size.Height-12)/2))
	lh := measure("中", r.owner.cfg.Size.FontSize(), false).Height
	r.txt.Resize(fyne.NewSize(size.Width-pad*2-24, lh))
	r.txt.Move(fyne.NewPos(pad, (size.Height-lh)/2))
}

func (r *cascaderRenderer) MinSize() fyne.Size {
	h := r.owner.cfg.Size.Height()
	if h <= 0 {
		h = uikit.ControlHeightMD
	}
	return fyne.NewSize(220, h)
}

func (r *cascaderRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
	r.bg.Refresh()
}
func (r *cascaderRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.txt, r.arrow}
}
func (r *cascaderRenderer) Destroy() {}

// ── 级联弹层 ────────────────────────────────────────────────────────

const (
	cascColW float32 = 168
	cascRowH float32 = 32
	cascPad  float32 = 4
)

type cascaderPanel struct {
	widget.BaseWidget
	mu       sync.RWMutex
	root     []CascaderOption
	active   []int
	hoverCol int
	hoverRow int
	changeOn bool
	onPick   func([]string)
	onResize func(fyne.Size)
	render   *cascaderPanelRenderer
}

var (
	_ fyne.Tappable      = (*cascaderPanel)(nil)
	_ desktop.Hoverable  = (*cascaderPanel)(nil)
	_ desktop.Cursorable = (*cascaderPanel)(nil)
)

func newCascaderPanel(options []CascaderOption, selected []string, changeOnSelect bool, onPick func([]string)) *cascaderPanel {
	p := &cascaderPanel{root: options, changeOn: changeOnSelect, onPick: onPick, hoverCol: -1, hoverRow: -1}
	// 根据当前值恢复展开路径（只保留有子节点或完整匹配的层级）。
	cur := options
	for _, v := range selected {
		idx := -1
		for i, o := range cur {
			if o.Value == v {
				idx = i
				break
			}
		}
		if idx < 0 {
			break
		}
		p.active = append(p.active, idx)
		cur = cur[idx].Children
		if len(cur) == 0 {
			break
		}
	}
	p.ExtendBaseWidget(p)
	return p
}

func (p *cascaderPanel) columns() [][]CascaderOption {
	cols := [][]CascaderOption{p.root}
	cur := p.root
	for _, idx := range p.active {
		if idx < 0 || idx >= len(cur) {
			break
		}
		if len(cur[idx].Children) == 0 {
			break
		}
		cols = append(cols, cur[idx].Children)
		cur = cur[idx].Children
	}
	return cols
}

func (p *cascaderPanel) pathFor(cols [][]CascaderOption, col, row int) ([]string, []CascaderOption) {
	vals := make([]string, 0, col+1)
	opts := make([]CascaderOption, 0, col+1)
	for i := 0; i <= col; i++ {
		if i >= len(cols) {
			break
		}
		idx := p.active[i]
		if i == col {
			idx = row
		}
		if idx < 0 || idx >= len(cols[i]) {
			break
		}
		opts = append(opts, cols[i][idx])
		vals = append(vals, cols[i][idx].Value)
	}
	return vals, opts
}

func (p *cascaderPanel) CreateRenderer() fyne.WidgetRenderer {
	if p.render == nil {
		p.render = &cascaderPanelRenderer{owner: p}
		p.render.rebuild()
	}
	return p.render
}

type cascaderPanelRenderer struct {
	owner   *cascaderPanel
	bg      *canvas.Rectangle
	divs    []*canvas.Rectangle
	rects   [][]rectBox
	objects []fyne.CanvasObject
}

func (r *cascaderPanelRenderer) rebuild() {
	p := r.owner
	p.mu.RLock()
	cols := p.columns()
	active := append([]int(nil), p.active...)
	hcol, hrow := p.hoverCol, p.hoverRow
	p.mu.RUnlock()
	tok := paletteOfWidget(p)
	r.bg = newRoundRect(tok.MenuBg, tok.Border, 1, uikit.RadiusLG)
	r.objects = []fyne.CanvasObject{r.bg}
	r.divs = nil
	r.rects = make([][]rectBox, len(cols))
	maxRows := 0
	for c, opts := range cols {
		if len(opts) > maxRows {
			maxRows = len(opts)
		}
		r.rects[c] = make([]rectBox, len(opts))
		if c > 0 {
			d := canvas.NewRectangle(tok.Border)
			r.divs = append(r.divs, d)
			r.objects = append(r.objects, d)
		}
		for i, opt := range opts {
			x := cascPad + float32(c)*cascColW
			y := cascPad + float32(i)*cascRowH
			r.rects[c][i] = rectBox{x: x, y: y, w: cascColW, h: cascRowH}
			bg := newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM)
			selected := c < len(active) && active[c] == i
			if selected {
				bg.FillColor = tok.AccentSoft
			} else if c == hcol && i == hrow && !opt.Disabled {
				bg.FillColor = tok.Hover
			}
			bg.Move(fyne.NewPos(x+2, y))
			bg.Resize(fyne.NewSize(cascColW-4, cascRowH))
			r.objects = append(r.objects, bg)
			col := tok.Text
			if opt.Disabled {
				col = tok.Text3
			} else if selected {
				col = tok.AccentSoftText
			}
			txt := textObj(opt.Label, uikit.FS13, col, selected)
			lh := measure(opt.Label, uikit.FS13, selected).Height
			txt.Move(fyne.NewPos(x+12, y+(cascRowH-lh)/2))
			r.objects = append(r.objects, txt)
			if len(opt.Children) > 0 {
				ic := canvas.NewImageFromResource(IconResource(IconChevronRight, tok.Text3))
				ic.FillMode = canvas.ImageFillContain
				ic.Move(fyne.NewPos(x+cascColW-20, y+(cascRowH-12)/2))
				ic.Resize(fyne.NewSize(12, 12))
				r.objects = append(r.objects, ic)
			}
		}
	}
	_ = maxRows
}

func (r *cascaderPanelRenderer) Layout(size fyne.Size) {
	p := r.owner
	p.mu.RLock()
	cols := p.columns()
	p.mu.RUnlock()
	width := size.Width
	height := size.Height
	if width <= 0 {
		width = float32(len(cols))*cascColW + cascPad*2
	}
	if height <= 0 {
		rows := 1
		for _, c := range cols {
			if len(c) > rows {
				rows = len(c)
			}
		}
		height = float32(rows)*cascRowH + cascPad*2
	}
	r.bg.Resize(fyne.NewSize(width, height))
	r.bg.Move(fyne.NewPos(0, 0))
	for c, d := range r.divs {
		x := cascPad + float32(c+1)*cascColW
		d.Resize(fyne.NewSize(1, height-cascPad*2))
		d.Move(fyne.NewPos(x, cascPad))
	}
}

func (r *cascaderPanelRenderer) MinSize() fyne.Size {
	p := r.owner
	p.mu.RLock()
	cols := p.columns()
	p.mu.RUnlock()
	rows := 1
	for _, c := range cols {
		if len(c) > rows {
			rows = len(c)
		}
	}
	return fyne.NewSize(float32(len(cols))*cascColW+cascPad*2, float32(rows)*cascRowH+cascPad*2)
}

func (r *cascaderPanelRenderer) Refresh() {
	r.rebuild()
	r.Layout(r.owner.Size())
}
func (r *cascaderPanelRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}
func (r *cascaderPanelRenderer) Destroy() {}

func (p *cascaderPanel) Tapped(ev *fyne.PointEvent) {
	if ev == nil || p.render == nil {
		return
	}
	for c, rows := range p.render.rects {
		for i, rr := range rows {
			if ev.Position.X < rr.x || ev.Position.X > rr.x+rr.w || ev.Position.Y < rr.y || ev.Position.Y > rr.y+rr.h {
				continue
			}
			p.mu.Lock()
			cols := p.columns()
			if i >= len(cols[c]) || cols[c][i].Disabled {
				p.mu.Unlock()
				return
			}
			opt := cols[c][i]
			next := append([]int(nil), p.active[:minInt(c, len(p.active))]...)
			next = append(next, i)
			p.active = next
			p.mu.Unlock()
			if len(opt.Children) > 0 {
				if p.changeOn {
					vals, _ := p.pathFor(cols, c, i)
					if p.onPick != nil {
						p.onPick(vals)
					}
					return
				}
				if p.onResize != nil {
					p.onResize(p.MinSize())
				}
				p.Refresh()
				return
			}
			vals, _ := p.pathFor(cols, c, i)
			if p.onPick != nil {
				p.onPick(vals)
			}
			return
		}
	}
}

func (p *cascaderPanel) MouseIn(e *desktop.MouseEvent)    { p.updateHover(e) }
func (p *cascaderPanel) MouseMoved(e *desktop.MouseEvent) { p.updateHover(e) }
func (p *cascaderPanel) MouseOut() {
	p.mu.Lock()
	changed := p.hoverCol != -1 || p.hoverRow != -1
	p.hoverCol, p.hoverRow = -1, -1
	p.mu.Unlock()
	if changed {
		p.Refresh()
	}
}

func (p *cascaderPanel) updateHover(e *desktop.MouseEvent) {
	if e == nil || p.render == nil {
		return
	}
	c, row := -1, -1
	for ci, rows := range p.render.rects {
		for i, rr := range rows {
			if e.Position.X >= rr.x && e.Position.X <= rr.x+rr.w && e.Position.Y >= rr.y && e.Position.Y <= rr.y+rr.h {
				c, row = ci, i
				break
			}
		}
	}
	p.mu.Lock()
	changed := p.hoverCol != c || p.hoverRow != row
	p.hoverCol, p.hoverRow = c, row
	p.mu.Unlock()
	if changed {
		p.Refresh()
	}
}

func (p *cascaderPanel) Cursor() desktop.Cursor {
	p.mu.RLock()
	h := p.hoverCol
	p.mu.RUnlock()
	if h >= 0 {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
