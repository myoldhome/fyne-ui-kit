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

// SegmentedConfig 是分段控件配置（对应 Reims 的 .seg / Ant Design Segmented）。
type SegmentedConfig struct {
	Options   []string
	Selected  int
	FullWidth bool
	OnChanged func(index int)
}

// Segmented 是带滑动滑块的分段控件：轨道取 surface-active，选中项为浮起的浅色滑块。
type Segmented struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    SegmentedConfig
	hover  int
	render *segmentedRenderer
}

var (
	_ fyne.Tappable      = (*Segmented)(nil)
	_ desktop.Hoverable  = (*Segmented)(nil)
	_ desktop.Cursorable = (*Segmented)(nil)
)

// NewSegmented 创建分段控件。
func NewSegmented(cfg SegmentedConfig) *Segmented {
	if cfg.Selected < 0 || cfg.Selected >= len(cfg.Options) {
		cfg.Selected = 0
	}
	s := &Segmented{cfg: cfg, hover: -1}
	// 预先创建渲染器，保证未上屏时也能通过 Tapped 命中条目。
	_ = s.CreateRenderer()
	s.ExtendBaseWidget(s)
	return s
}

// Selected 返回当前选中项索引。
func (s *Segmented) Selected() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.Selected
}

// SetSelected 设置选中项（不触发 OnChanged）。
func (s *Segmented) SetSelected(i int) {
	s.mu.Lock()
	if i >= 0 && i < len(s.cfg.Options) {
		s.cfg.Selected = i
	}
	s.mu.Unlock()
	s.Refresh()
}

// SetOptions 替换选项列表。
func (s *Segmented) SetOptions(opts []string) {
	s.mu.Lock()
	s.cfg.Options = opts
	if s.cfg.Selected >= len(opts) {
		s.cfg.Selected = 0
	}
	s.mu.Unlock()
	if s.render != nil {
		s.render.rebuildTexts()
	}
	s.Refresh()
}

func (s *Segmented) CreateRenderer() fyne.WidgetRenderer {
	if s.render == nil {
		r := &segmentedRenderer{owner: s}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusMD)
		r.thumb = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)
		s.render = r
		r.rebuildTexts()
	}
	return s.render
}

// Tapped 按点击横坐标切换选中项。
func (s *Segmented) Tapped(e *fyne.PointEvent) {
	if s.render == nil || e == nil {
		return
	}
	idx := s.render.indexAt(e.Position.X)
	if idx < 0 {
		return
	}
	s.mu.Lock()
	if idx == s.cfg.Selected {
		s.mu.Unlock()
		return
	}
	s.cfg.Selected = idx
	cb := s.cfg.OnChanged
	s.mu.Unlock()
	s.Refresh()
	if cb != nil {
		cb(idx)
	}
}

func (s *Segmented) MouseIn(e *desktop.MouseEvent) {
	if e == nil || s.render == nil {
		return
	}
	s.setHover(s.render.indexAt(e.Position.X))
}

func (s *Segmented) MouseMoved(e *desktop.MouseEvent) {
	if e == nil || s.render == nil {
		return
	}
	s.setHover(s.render.indexAt(e.Position.X))
}

func (s *Segmented) setHover(idx int) {
	if idx == s.hover {
		return
	}
	s.hover = idx
	s.Refresh()
}

func (s *Segmented) MouseOut() {
	s.hover = -1
	s.Refresh()
}

func (s *Segmented) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (s *Segmented) apply() {
	r := s.render
	if r == nil {
		return
	}
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()
	p := paletteOfWidget(s)

	r.bg.FillColor = p.Active
	r.bg.StrokeColor = color.Transparent
	r.bg.CornerRadius = uikit.RadiusMD
	r.bg.Refresh()

	// 滑块位置由 Layout 计算，这里只同步颜色。
	r.thumb.FillColor = p.SegThumb
	r.thumb.StrokeColor = p.Border
	r.thumb.StrokeWidth = 0.5
	r.thumb.CornerRadius = uikit.RadiusSM
	r.thumb.Refresh()

	r.Layout(s.Size())

	for i, t := range r.texts {
		selected := i == cfg.Selected
		col := p.Text2
		if selected {
			col = p.Text
		} else if i == s.hover {
			col = p.Text
		}
		t.Color = col
		if selected {
			t.TextStyle = fyne.TextStyle{Bold: true}
		} else {
			t.TextStyle = fyne.TextStyle{}
		}
		t.Refresh()
	}
}

type segmentedRenderer struct {
	owner *Segmented
	bg    *canvas.Rectangle
	thumb *canvas.Rectangle
	texts []*canvas.Text
	xs    []float32
	ws    []float32
}

const (
	segPad     float32 = 2
	segItemH   float32 = 28 // 加轨道内边距后整体高 32，与输入框/按钮保持一致
	segTextGap float32 = 32 // 每项左右各 16px 内边距
)

func (r *segmentedRenderer) rebuildTexts() {
	r.owner.mu.RLock()
	opts := r.owner.cfg.Options
	r.owner.mu.RUnlock()
	r.texts = make([]*canvas.Text, len(opts))
	r.xs = make([]float32, len(opts))
	r.ws = make([]float32, len(opts))
	for i, label := range opts {
		t := textObj(label, uikit.FS13, color.Black, false)
		t.Alignment = fyne.TextAlignCenter
		r.texts[i] = t
	}
}

// itemWidths 按可用宽度与文本宽度计算每项宽度。
func (r *segmentedRenderer) itemWidths(total float32) []float32 {
	r.owner.mu.RLock()
	n := len(r.owner.cfg.Options)
	full := r.owner.cfg.FullWidth
	opts := r.owner.cfg.Options
	r.owner.mu.RUnlock()
	ws := make([]float32, n)
	if n == 0 {
		return ws
	}
	if full && total > 0 {
		inner := total - segPad*2
		each := inner / float32(n)
		for i := range ws {
			ws[i] = each
		}
		return ws
	}
	for i, label := range opts {
		w := measure(label, uikit.FS13, true).Width + segTextGap
		if w < 48 {
			w = 48
		}
		ws[i] = float32(int(w + 0.5))
	}
	return ws
}

func (r *segmentedRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	ws := r.itemWidths(size.Width)
	x := segPad
	for i, t := range r.texts {
		r.xs[i] = x
		r.ws[i] = ws[i]
		// canvas.Text 在自身高度内自动垂直居中，y 只需对齐滑块顶边，
		// 不能再叠加一次 (segItemH-lineH)/2 偏移。
		t.Resize(fyne.NewSize(ws[i], segItemH))
		t.Move(fyne.NewPos(x, segPad))
		x += ws[i]
	}
	r.owner.mu.RLock()
	sel := r.owner.cfg.Selected
	r.owner.mu.RUnlock()
	if sel >= 0 && sel < len(r.xs) {
		r.thumb.Resize(fyne.NewSize(r.ws[sel], segItemH))
		r.thumb.Move(fyne.NewPos(r.xs[sel], segPad))
	}
}

func (r *segmentedRenderer) MinSize() fyne.Size {
	ws := r.itemWidths(0)
	total := segPad * 2
	for _, w := range ws {
		total += w
	}
	if total < segPad*2 {
		total = segPad * 2
	}
	return fyne.NewSize(total, segItemH+segPad*2)
}

func (r *segmentedRenderer) indexAt(x float32) int {
	for i := range r.xs {
		if x >= r.xs[i] && x < r.xs[i]+r.ws[i] {
			return i
		}
	}
	return -1
}

func (r *segmentedRenderer) Refresh() {
	r.owner.apply()
	r.bg.Refresh()
	r.thumb.Refresh()
	for _, t := range r.texts {
		t.Refresh()
	}
}

func (r *segmentedRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.bg, r.thumb}
	for _, t := range r.texts {
		objs = append(objs, t)
	}
	return objs
}

func (r *segmentedRenderer) Destroy() {}
