package fyneui

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// SplitDirection 是 Splitter 分隔方向。
type SplitDirection int

const (
	// SplitHorizontal 左右分栏（默认），拖动中间竖向分隔条调整两侧宽度。
	SplitHorizontal SplitDirection = iota
	// SplitVertical 上下分栏，拖动中间横向分隔条调整两侧高度。
	SplitVertical
)

// SplitterConfig 是分隔面板配置。
type SplitterConfig struct {
	Direction      SplitDirection
	First          fyne.CanvasObject // 左侧 / 上方面板
	Second         fyne.CanvasObject // 右侧 / 下方面板
	Ratio          float32           // 第一面板占比 (0,1)，<=0 时默认 0.5
	MinFirst       float32           // 第一面板最小尺寸（px），默认 0
	MinSecond      float32           // 第二面板最小尺寸（px），默认 0
	BarSize        float32           // 分隔条厚度（px），<=0 时默认 8
	OnRatioChanged func(ratio float32)
}

// Splitter 是可拖动分隔面板（对应 Ant Design Splitter）。
type Splitter struct {
	widget.BaseWidget
	mu       sync.RWMutex
	cfg      SplitterConfig
	ratio    float32
	dragging bool
	render   *splitterRenderer
}

// NewSplitter 创建分隔面板；Ratio 会被最小尺寸约束夹取到合法范围。
func NewSplitter(cfg SplitterConfig) *Splitter {
	if cfg.Ratio <= 0 || cfg.Ratio >= 1 {
		cfg.Ratio = 0.5
	}
	if cfg.BarSize <= 0 {
		cfg.BarSize = 8
	}
	if cfg.MinFirst < 0 {
		cfg.MinFirst = 0
	}
	if cfg.MinSecond < 0 {
		cfg.MinSecond = 0
	}
	s := &Splitter{cfg: cfg, ratio: cfg.Ratio}
	s.ExtendBaseWidget(s)
	return s
}

// Direction 返回分隔方向。
func (s *Splitter) Direction() SplitDirection { return s.cfg.Direction }

// Ratio 返回第一面板当前占比。
func (s *Splitter) Ratio() float32 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.ratio
}

// SetRatio 设置第一面板占比（0..1），按最小尺寸约束夹取并触发 OnRatioChanged。
func (s *Splitter) SetRatio(ratio float32) {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	s.mu.Lock()
	if s.ratio == ratio {
		s.mu.Unlock()
		return
	}
	s.ratio = ratio
	cb := s.cfg.OnRatioChanged
	s.mu.Unlock()
	if s.render != nil {
		s.render.applyRatio()
	}
	s.Refresh()
	if cb != nil {
		cb(s.Ratio())
	}
}

// Dragging 返回分隔条是否正在拖动。
func (s *Splitter) Dragging() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.dragging
}

// SetPanels 替换两侧面板内容。
func (s *Splitter) SetPanels(first, second fyne.CanvasObject) {
	s.mu.Lock()
	s.cfg.First = first
	s.cfg.Second = second
	s.mu.Unlock()
	if s.render != nil {
		s.render.setPanels(first, second)
	}
	s.Refresh()
}

func (s *Splitter) setDragging(v bool) {
	s.mu.Lock()
	s.dragging = v
	s.mu.Unlock()
}

// dragBy 根据拖动像素位移更新占比（dx/dy 为主轴位移）。
func (s *Splitter) dragBy(axisLen, delta float32) {
	s.mu.RLock()
	bar := s.cfg.BarSize
	minFirst, minSecond := s.cfg.MinFirst, s.cfg.MinSecond
	ratio := s.ratio
	s.mu.RUnlock()
	avail := axisLen - bar
	if avail <= 0 {
		return
	}
	first := ratio*avail + delta
	first = clampSplitFirst(first, avail, minFirst, minSecond)
	nr := first / avail
	if nr < 0 {
		nr = 0
	}
	if nr > 1 {
		nr = 1
	}
	s.mu.Lock()
	changed := s.ratio != nr
	s.ratio = nr
	cb := s.cfg.OnRatioChanged
	s.mu.Unlock()
	if !changed {
		return
	}
	if s.render != nil {
		s.render.applyRatio()
	}
	s.Refresh()
	if cb != nil {
		cb(s.Ratio())
	}
}

func clampSplitFirst(first, avail, minFirst, minSecond float32) float32 {
	if minFirst+minSecond > avail {
		// 最小尺寸之和超过可用空间时优先保证第一面板最小值，再夹取剩余空间。
		if minFirst > avail {
			return avail
		}
		if first < minFirst {
			return minFirst
		}
		if second := avail - first; second < minSecond {
			return maxFloat(minFirst, avail-minSecond)
		}
		return first
	}
	if first < minFirst {
		first = minFirst
	}
	if maxFirst := avail - minSecond; first > maxFirst {
		first = maxFirst
	}
	if first < 0 {
		first = 0
	}
	if first > avail {
		first = avail
	}
	return first
}

func (s *Splitter) axisLength() float32 {
	if s.cfg.Direction == SplitVertical {
		if s.Size().Height > 0 {
			return s.Size().Height
		}
		return 320
	}
	if s.Size().Width > 0 {
		return s.Size().Width
	}
	return 600
}

// paneFirst 返回在给定主轴长度下第一面板实际尺寸。
func (s *Splitter) splitFirst(axisLen float32) float32 {
	s.mu.RLock()
	bar, ratio, minFirst, minSecond := s.cfg.BarSize, s.ratio, s.cfg.MinFirst, s.cfg.MinSecond
	s.mu.RUnlock()
	avail := axisLen - bar
	if avail < 0 {
		avail = 0
	}
	return clampSplitFirst(ratio*avail, avail, minFirst, minSecond)
}

func (s *Splitter) CreateRenderer() fyne.WidgetRenderer {
	r := &splitterRenderer{owner: s}
	r.bar = newSplitterBar(s)
	r.bg = canvas.NewRectangle(color.Transparent)
	r.line = canvas.NewRectangle(color.Gray{0x80})
	r.setPanels(s.cfg.First, s.cfg.Second)
	s.render = r
	r.sync()
	return r
}

type splitterRenderer struct {
	owner         *Splitter
	bg            *canvas.Rectangle
	line          *canvas.Rectangle
	bar           *splitterBar
	first, second fyne.CanvasObject
}

func (r *splitterRenderer) setPanels(first, second fyne.CanvasObject) {
	r.first, r.second = first, second
}

func (r *splitterRenderer) applyRatio() {
	s := r.owner
	s.mu.Lock()
	axis := float32(0)
	if s.cfg.Direction == SplitVertical {
		axis = s.Size().Height
	} else {
		axis = s.Size().Width
	}
	if axis > 0 {
		avail := axis - s.cfg.BarSize
		if avail > 0 {
			first := clampSplitFirst(s.ratio*avail, avail, s.cfg.MinFirst, s.cfg.MinSecond)
			s.ratio = first / avail
		}
	}
	s.mu.Unlock()
	r.Layout(s.Size())
}

func (r *splitterRenderer) sync() {
	p := paletteOfWidget(r.owner)
	r.bg.FillColor = color.Transparent
	r.bg.Refresh()
	r.line.FillColor = p.Border
	r.line.Refresh()
	if r.bar != nil {
		r.bar.sync()
	}
}

func (r *splitterRenderer) Layout(size fyne.Size) {
	s := r.owner
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	barSize := s.cfg.BarSize
	first := s.splitFirst(func() float32 {
		if s.cfg.Direction == SplitVertical {
			return size.Height
		}
		return size.Width
	}())
	if s.cfg.Direction == SplitVertical {
		secondH := size.Height - first - barSize
		if secondH < 0 {
			secondH = 0
		}
		if r.first != nil {
			r.first.Resize(fyne.NewSize(size.Width, first))
			r.first.Move(fyne.NewPos(0, 0))
		}
		if r.second != nil {
			r.second.Resize(fyne.NewSize(size.Width, secondH))
			r.second.Move(fyne.NewPos(0, first+barSize))
		}
		r.bar.Resize(fyne.NewSize(size.Width, barSize))
		r.bar.Move(fyne.NewPos(0, first))
		r.line.Resize(fyne.NewSize(size.Width, 1))
		r.line.Move(fyne.NewPos(0, first+(barSize-1)/2))
		return
	}
	secondW := size.Width - first - barSize
	if secondW < 0 {
		secondW = 0
	}
	if r.first != nil {
		r.first.Resize(fyne.NewSize(first, size.Height))
		r.first.Move(fyne.NewPos(0, 0))
	}
	if r.second != nil {
		r.second.Resize(fyne.NewSize(secondW, size.Height))
		r.second.Move(fyne.NewPos(first+barSize, 0))
	}
	r.bar.Resize(fyne.NewSize(barSize, size.Height))
	r.bar.Move(fyne.NewPos(first, 0))
	r.line.Resize(fyne.NewSize(1, size.Height))
	r.line.Move(fyne.NewPos(first+(barSize-1)/2, 0))
}

func (r *splitterRenderer) MinSize() fyne.Size {
	s := r.owner
	fw, fh := float32(0), float32(0)
	sw, sh := float32(0), float32(0)
	if r.first != nil {
		ms := r.first.MinSize()
		fw, fh = ms.Width, ms.Height
	}
	if r.second != nil {
		ms := r.second.MinSize()
		sw, sh = ms.Width, ms.Height
	}
	if s.cfg.Direction == SplitVertical {
		w := maxFloat(fw, sw)
		h := maxFloat(fh, s.cfg.MinFirst) + s.cfg.BarSize + maxFloat(sh, s.cfg.MinSecond)
		return fyne.NewSize(maxFloat(w, 96), h)
	}
	w := maxFloat(fw, s.cfg.MinFirst) + s.cfg.BarSize + maxFloat(sw, s.cfg.MinSecond)
	h := maxFloat(fh, sh)
	return fyne.NewSize(maxFloat(w, 96), maxFloat(h, 48))
}

func (r *splitterRenderer) Refresh() {
	// 两侧面板由调用方传入，需要显式刷新才能在主题切换后更新内部配色。
	if r.first != nil {
		r.first.Refresh()
	}
	if r.second != nil {
		r.second.Refresh()
	}
	if r.bar != nil {
		r.bar.Refresh()
	}
	r.sync()
	r.Layout(r.owner.Size())
}

func (r *splitterRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.bg}
	if r.first != nil {
		objs = append(objs, r.first)
	}
	if r.second != nil {
		objs = append(objs, r.second)
	}
	objs = append(objs, r.bar, r.line)
	return objs
}

func (r *splitterRenderer) Destroy() {}

// splitterBar 是分隔条拖动手柄。
type splitterBar struct {
	widget.BaseWidget
	splitter *Splitter
	hover    bool
	bg       *canvas.Rectangle
}

var (
	_ fyne.Draggable     = (*splitterBar)(nil)
	_ desktop.Hoverable  = (*splitterBar)(nil)
	_ desktop.Cursorable = (*splitterBar)(nil)
)

func newSplitterBar(s *Splitter) *splitterBar {
	b := &splitterBar{splitter: s}
	b.ExtendBaseWidget(b)
	return b
}

func (b *splitterBar) CreateRenderer() fyne.WidgetRenderer {
	b.bg = canvas.NewRectangle(color.Transparent)
	b.sync()
	return &splitterBarRenderer{owner: b}
}

func (b *splitterBar) sync() {
	if b.bg == nil {
		return
	}
	p := paletteOfWidget(b)
	if b.hover || b.splitter.Dragging() {
		b.bg.FillColor = p.AccentSoft
	} else {
		b.bg.FillColor = color.Transparent
	}
	b.bg.Refresh()
}

func (b *splitterBar) Dragged(ev *fyne.DragEvent) {
	if ev == nil {
		return
	}
	b.splitter.setDragging(true)
	axis := b.splitter.axisLength()
	if b.splitter.cfg.Direction == SplitVertical {
		b.splitter.dragBy(axis, ev.Dragged.DY)
		return
	}
	b.splitter.dragBy(axis, ev.Dragged.DX)
}

func (b *splitterBar) DragEnd() {
	b.splitter.setDragging(false)
	b.sync()
}

func (b *splitterBar) MouseIn(*desktop.MouseEvent) {
	b.hover = true
	b.sync()
}
func (b *splitterBar) MouseMoved(*desktop.MouseEvent) {}
func (b *splitterBar) MouseOut() {
	b.hover = false
	b.sync()
}
func (b *splitterBar) Cursor() desktop.Cursor {
	if b.splitter.cfg.Direction == SplitVertical {
		return desktop.VResizeCursor
	}
	return desktop.HResizeCursor
}

type splitterBarRenderer struct{ owner *splitterBar }

func (r *splitterBarRenderer) Layout(size fyne.Size) {
	if r.owner.bg != nil {
		r.owner.bg.Resize(size)
		r.owner.bg.Move(fyne.NewPos(0, 0))
	}
}

func (r *splitterBarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.owner.splitter.cfg.BarSize, r.owner.splitter.cfg.BarSize)
}

func (r *splitterBarRenderer) Refresh() {
	r.owner.sync()
	r.Layout(r.owner.Size())
}

func (r *splitterBarRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg}
}

func (r *splitterBarRenderer) Destroy() {}
