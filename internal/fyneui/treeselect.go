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

// TreeSelectConfig 是树选择器配置（对应 Ant Design TreeSelect）。
type TreeSelectConfig struct {
	Nodes            []TreeNode
	Value            string   // 单选值
	Values           []string // 多选初始值
	Multiple         bool
	Placeholder      string
	Disabled         bool
	Size             Size
	ExpandedKeys     []string
	DefaultExpandAll bool
	OnChanged        func(string)
	OnChangedMulti   func([]string)
}

// TreeSelect 是树形选择器：点击触发框弹出 Tree，单选直接提交，多选复选后点“确定”关闭。
type TreeSelect struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    TreeSelectConfig
	value  string
	values []string
	hover  bool
	popup  *widget.PopUp
	tree   *Tree
	render *treeSelectRenderer
}

var (
	_ fyne.Tappable      = (*TreeSelect)(nil)
	_ desktop.Hoverable  = (*TreeSelect)(nil)
	_ desktop.Cursorable = (*TreeSelect)(nil)
)

// NewTreeSelect 创建树选择器。
func NewTreeSelect(cfg TreeSelectConfig) *TreeSelect {
	if cfg.Placeholder == "" {
		cfg.Placeholder = "请选择"
	}
	t := &TreeSelect{cfg: cfg, value: cfg.Value, values: append([]string(nil), cfg.Values...)}
	if cfg.Multiple && len(t.values) == 0 && cfg.Value != "" {
		t.values = []string{cfg.Value}
	}
	t.ExtendBaseWidget(t)
	return t
}

// Value 返回单选值；多选时返回第一个选中值。
func (t *TreeSelect) Value() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.cfg.Multiple {
		if len(t.values) == 0 {
			return ""
		}
		return t.values[0]
	}
	return t.value
}

// Selected 返回单选值。
func (t *TreeSelect) Selected() string { return t.Value() }

// SelectedValues 返回多选值副本。
func (t *TreeSelect) SelectedValues() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return append([]string(nil), t.values...)
}

// SetValue 设置单选值（不触发回调）；多选时等价于只选一个值。
func (t *TreeSelect) SetValue(v string) {
	t.mu.Lock()
	if t.cfg.Multiple {
		if v == "" {
			t.values = nil
		} else {
			t.values = []string{v}
		}
	} else {
		t.value = v
	}
	t.mu.Unlock()
	t.Refresh()
}

// SetValues 设置多选值（不触发回调）。
func (t *TreeSelect) SetValues(values []string) {
	t.mu.Lock()
	t.values = append([]string(nil), values...)
	if !t.cfg.Multiple && len(values) > 0 {
		t.value = values[0]
	}
	t.mu.Unlock()
	t.Refresh()
}

// Clear 清空选择（不触发回调）。
func (t *TreeSelect) Clear() {
	t.mu.Lock()
	t.value = ""
	t.values = nil
	t.mu.Unlock()
	t.Refresh()
}

// SetDisabled 切换禁用态。
func (t *TreeSelect) SetDisabled(v bool) {
	t.mu.Lock()
	t.cfg.Disabled = v
	t.mu.Unlock()
	if v {
		t.Close()
	}
	t.Refresh()
}

// PopupOpen 返回树弹层是否打开。
func (t *TreeSelect) PopupOpen() bool {
	if !popupShowing(t.popup) {
		t.popup = nil
		t.tree = nil
	}
	return t.popup != nil
}

// Close 关闭树弹层。
func (t *TreeSelect) Close() {
	if t.popup != nil {
		t.popup.Hide()
	}
	t.popup = nil
	t.tree = nil
	t.Refresh()
}

// Open 打开树弹层。
func (t *TreeSelect) Open() {
	if t == nil || t.PopupOpen() {
		return
	}
	t.mu.RLock()
	cfg := t.cfg
	value := t.value
	values := append([]string(nil), t.values...)
	t.mu.RUnlock()
	if cfg.Disabled {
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
	treeCfg := TreeConfig{
		Nodes:            cfg.Nodes,
		ExpandedKeys:     cfg.ExpandedKeys,
		DefaultExpandAll: cfg.DefaultExpandAll,
		SelectedKey:      value,
		Checkable:        cfg.Multiple,
		CheckedKeys:      values,
	}
	if cfg.Multiple {
		treeCfg.OnCheck = func(keys []string) {
			t.mu.Lock()
			t.values = append([]string(nil), keys...)
			cb := t.cfg.OnChangedMulti
			t.mu.Unlock()
			t.Refresh()
			if cb != nil {
				cb(append([]string(nil), keys...))
			}
		}
	} else {
		treeCfg.OnSelect = func(key string) {
			t.mu.Lock()
			t.value = key
			cb := t.cfg.OnChanged
			t.mu.Unlock()
			t.Close()
			if cb != nil {
				cb(key)
			}
		}
	}
	tree := NewTree(treeCfg)
	t.tree = tree
	width := t.Size().Width
	if width < 260 {
		width = 260
	}
	ms := tree.MinSize()
	viewH := ms.Height + 8
	maxH := float32(7 * treeRowH)
	if viewH > maxH {
		viewH = maxH
	}
	tree.Resize(fyne.NewSize(width, ms.Height))
	sc := container.NewVScroll(tree)
	sc.SetMinSize(fyne.NewSize(width, viewH))
	content := fyne.CanvasObject(sc)
	totalH := viewH + 8
	if cfg.Multiple {
		done := NewButton(ButtonConfig{
			Text:     LocaleText(LocaleKeyCommonOK),
			Type:     ButtonPrimary,
			Size:     SizeSmall,
			OnTapped: func() { t.Close() },
		})
		footer := Row(8, HSpace(width-done.MinSize().Width-4), done)
		content = Col(0, sc, Divider(), footer)
		totalH += 48
	}
	content = popupSurface(paletteOfWidget(t), content)
	pm := widget.NewPopUp(content, c)
	pm.Resize(fyne.NewSize(width, totalH))
	t.popup = pm
	pm.ShowAtRelativePosition(popupAnchorPos(t, fyne.NewSize(width, totalH)), t)
	t.Refresh()
}

// Tapped 切换树弹层。
func (t *TreeSelect) Tapped(*fyne.PointEvent) {
	t.mu.RLock()
	disabled := t.cfg.Disabled
	t.mu.RUnlock()
	if disabled {
		return
	}
	if t.PopupOpen() {
		t.Close()
		return
	}
	t.Open()
}

func treeNodeTitle(nodes []TreeNode, key string) string {
	for _, n := range nodes {
		if n.Key == key {
			return n.Title
		}
		if s := treeNodeTitle(n.Children, key); s != "" {
			return s
		}
	}
	return ""
}

func (t *TreeSelect) label() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.cfg.Multiple {
		labels := make([]string, 0, len(t.values))
		for _, k := range t.values {
			if s := treeNodeTitle(t.cfg.Nodes, k); s != "" {
				labels = append(labels, s)
			}
		}
		return strings.Join(labels, "、")
	}
	if t.value == "" {
		return ""
	}
	return treeNodeTitle(t.cfg.Nodes, t.value)
}

func (t *TreeSelect) CreateRenderer() fyne.WidgetRenderer {
	if t.render == nil {
		r := &treeSelectRenderer{owner: t}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)
		r.txt = textObj("", uikit.FS13, color.Black, false)
		r.arrow = canvas.NewImageFromResource(nil)
		r.arrow.FillMode = canvas.ImageFillContain
		t.render = r
		r.sync()
	}
	return t.render
}

func (t *TreeSelect) MouseIn(*desktop.MouseEvent)    { t.hover = true; t.Refresh() }
func (t *TreeSelect) MouseMoved(*desktop.MouseEvent) {}
func (t *TreeSelect) MouseOut()                      { t.hover = false; t.Refresh() }
func (t *TreeSelect) Cursor() desktop.Cursor {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.cfg.Disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

type treeSelectRenderer struct {
	owner *TreeSelect
	bg    *canvas.Rectangle
	txt   *canvas.Text
	arrow *canvas.Image
}

func (r *treeSelectRenderer) sync() {
	t := r.owner
	t.mu.RLock()
	cfg, hover, pm := t.cfg, t.hover, t.popup
	lbl := ""
	if cfg.Multiple {
		labels := make([]string, 0, len(t.values))
		for _, k := range t.values {
			if s := treeNodeTitle(cfg.Nodes, k); s != "" {
				labels = append(labels, s)
			}
		}
		lbl = strings.Join(labels, "、")
	} else if t.value != "" {
		lbl = treeNodeTitle(cfg.Nodes, t.value)
	}
	t.mu.RUnlock()
	open := popupShowing(pm)
	p := paletteOfWidget(t)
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
	if lbl == "" {
		r.txt.Text = cfg.Placeholder
		r.txt.Color = p.Text3
	} else {
		r.txt.Text = lbl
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

func (r *treeSelectRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	pad := uikit.Spacing3
	r.arrow.Resize(fyne.NewSize(12, 12))
	r.arrow.Move(fyne.NewPos(size.Width-8-12, (size.Height-12)/2))
	lh := measure("中", r.owner.cfg.Size.FontSize(), false).Height
	r.txt.Resize(fyne.NewSize(size.Width-pad*2-24, lh))
	r.txt.Move(fyne.NewPos(pad, (size.Height-lh)/2))
}

func (r *treeSelectRenderer) MinSize() fyne.Size {
	h := r.owner.cfg.Size.Height()
	if h <= 0 {
		h = uikit.ControlHeightMD
	}
	return fyne.NewSize(220, h)
}

func (r *treeSelectRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
	r.bg.Refresh()
}
func (r *treeSelectRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.txt, r.arrow}
}
func (r *treeSelectRenderer) Destroy() {}
