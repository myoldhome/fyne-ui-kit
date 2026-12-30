package fyneui

import (
	"image/color"
	"strconv"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// StepItem 是步骤条的一项。
type StepItem struct {
	Title       string
	Description string
}

// StepsConfig 是步骤条配置。
type StepsConfig struct {
	Items    []StepItem
	Current  int             // 当前步骤索引（从 0 开始）
	Status   Status          // 当前步骤语义状态；默认 StatusInfo（系统蓝）
	OnChange func(index int) // 非空时步骤可点击切换
}

// Steps 是水平步骤条（对应 Ant Design Steps）。
type Steps struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    StepsConfig
	hover  int
	render *stepsRenderer
}

var (
	_ fyne.Tappable      = (*Steps)(nil)
	_ desktop.Hoverable  = (*Steps)(nil)
	_ desktop.Cursorable = (*Steps)(nil)
)

// NewSteps 创建步骤条。
func NewSteps(cfg StepsConfig) *Steps {
	if cfg.Current < 0 {
		cfg.Current = 0
	}
	if len(cfg.Items) > 0 && cfg.Current >= len(cfg.Items) {
		cfg.Current = len(cfg.Items) - 1
	}
	s := &Steps{cfg: cfg, hover: -1}
	s.ExtendBaseWidget(s)
	return s
}

// Current 返回当前步骤索引。
func (s *Steps) Current() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.Current
}

// SetCurrent 设置当前步骤（不触发 OnChange）。
func (s *Steps) SetCurrent(i int) {
	s.mu.Lock()
	if i < 0 {
		i = 0
	}
	if len(s.cfg.Items) > 0 && i >= len(s.cfg.Items) {
		i = len(s.cfg.Items) - 1
	}
	s.cfg.Current = i
	s.mu.Unlock()
	s.Refresh()
}

func (s *Steps) CreateRenderer() fyne.WidgetRenderer {
	if s.render == nil {
		r := &stepsRenderer{owner: s}
		s.render = r
		r.build()
		r.sync()
	}
	return s.render
}

func (s *Steps) indexAt(pos fyne.Position) int {
	if s.render == nil {
		return -1
	}
	s.mu.RLock()
	n := len(s.cfg.Items)
	s.mu.RUnlock()
	for i := 0; i < n && i < len(s.render.colRects); i++ {
		r := s.render.colRects[i]
		if pos.X >= r.x && pos.X <= r.x+r.w && pos.Y >= r.y && pos.Y <= r.y+r.h {
			return i
		}
	}
	return -1
}

func (s *Steps) Tapped(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	s.mu.RLock()
	cur := s.cfg.Current
	cb := s.cfg.OnChange
	s.mu.RUnlock()
	if cb == nil {
		return
	}
	idx := s.indexAt(ev.Position)
	if idx < 0 || idx == cur {
		return
	}
	s.SetCurrent(idx)
	cb(idx)
}

func (s *Steps) MouseIn(e *desktop.MouseEvent) {
	if e == nil {
		return
	}
	idx := -1
	if s.cfg.OnChange != nil {
		idx = s.indexAt(e.Position)
	}
	s.mu.Lock()
	changed := idx != s.hover
	s.hover = idx
	s.mu.Unlock()
	if changed {
		s.Refresh()
	}
}

func (s *Steps) MouseMoved(e *desktop.MouseEvent) { s.MouseIn(e) }

func (s *Steps) MouseOut() {
	if s.hover != -1 {
		s.hover = -1
		s.Refresh()
	}
}

func (s *Steps) Cursor() desktop.Cursor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cfg.OnChange != nil && s.hover >= 0 {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

const (
	stepCircleD float32 = 22
	stepTextGap float32 = 8
	stepLineGap float32 = 10
)

type stepsRenderer struct {
	owner     *Steps
	lines     []*canvas.Rectangle
	circles   []*canvas.Rectangle
	numbers   []*canvas.Text
	checks    []*canvas.Image
	titles    []*canvas.Text
	descs     []*canvas.Text
	objects   []fyne.CanvasObject
	colRects  []rectBox
	titleW    []float32
	descW     []float32
	colMin    float32
	descLineH float32
}

func (r *stepsRenderer) build() {
	o := r.owner
	o.mu.RLock()
	items := o.cfg.Items
	o.mu.RUnlock()
	n := len(items)
	r.lines = make([]*canvas.Rectangle, n)
	r.circles = make([]*canvas.Rectangle, n)
	r.numbers = make([]*canvas.Text, n)
	r.checks = make([]*canvas.Image, n)
	r.titles = make([]*canvas.Text, n)
	r.descs = make([]*canvas.Text, n)
	r.objects = r.objects[:0]
	for i := 0; i < n; i++ {
		line := canvas.NewRectangle(color.Transparent)
		circle := newRoundRect(color.Transparent, color.Transparent, 0, stepCircleD/2)
		num := textObj("", uikit.FS12, color.Black, true)
		num.Alignment = fyne.TextAlignCenter
		chk := canvas.NewImageFromResource(nil)
		chk.FillMode = canvas.ImageFillContain
		title := textObj(items[i].Title, uikit.FS13, color.Black, true)
		desc := textObj(items[i].Description, uikit.FS12, color.Black, false)
		r.lines[i] = line
		r.circles[i] = circle
		r.numbers[i] = num
		r.checks[i] = chk
		r.titles[i] = title
		r.descs[i] = desc
		r.objects = append(r.objects, line, circle, num, chk, title, desc)
	}
	r.colRects = make([]rectBox, n)
}

func (r *stepsRenderer) sync() {
	o := r.owner
	o.mu.RLock()
	cfg, hover := o.cfg, o.hover
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	items := cfg.Items
	cur := cfg.Current
	r.titleW = make([]float32, len(items))
	r.descW = make([]float32, len(items))
	r.colMin = 0
	r.descLineH = measure("说明", uikit.FS12, false).Height
	for i, it := range items {
		line := r.lines[i]
		circle := r.circles[i]
		num := r.numbers[i]
		chk := r.checks[i]
		title := r.titles[i]
		desc := r.descs[i]

		done := i < cur
		active := i == cur

		switch {
		case done:
			circle.FillColor = p.AccentSoft
			circle.StrokeColor = color.Transparent
			circle.StrokeWidth = 0
			num.Hide()
			chk.Resource = IconResource(IconCheck, p.Accent)
			chk.Show()
			chk.Refresh()
			title.Color = p.Text
			title.TextStyle = fyne.TextStyle{Bold: true}
			desc.Color = p.Text3
			line.FillColor = p.Accent
		case active:
			fg, _, _, _ := statusColors(p, cfg.Status)
			if cfg.Status == StatusInfo {
				fg = p.Accent
			}
			circle.FillColor = fg
			circle.StrokeColor = color.Transparent
			circle.StrokeWidth = 0
			num.Show()
			num.Text = strconv.Itoa(i + 1)
			num.Color = p.AccentText
			if cfg.Status == StatusWarning {
				num.Color = p.Text
			}
			num.Refresh()
			chk.Hide()
			title.Color = p.Text
			title.TextStyle = fyne.TextStyle{Bold: true}
			desc.Color = p.Text2
			line.FillColor = p.Border
		default:
			circle.FillColor = p.Surface1
			circle.StrokeColor = p.Border
			circle.StrokeWidth = 1
			num.Show()
			num.Text = strconv.Itoa(i + 1)
			num.Color = p.Text3
			num.Refresh()
			chk.Hide()
			title.Color = p.Text2
			title.TextStyle = fyne.TextStyle{}
			desc.Color = p.Text3
			line.FillColor = p.Border
		}
		if cfg.OnChange != nil && hover == i && !active {
			title.Color = p.Accent
		}
		circle.Refresh()
		title.Text = it.Title
		title.Refresh()
		desc.Text = it.Description
		desc.Refresh()
		line.Refresh()

		tw := measure(it.Title, uikit.FS13, true).Width + 2
		dw := measure(it.Description, uikit.FS12, false).Width + 2
		r.titleW[i] = tw
		r.descW[i] = dw
		textW := tw
		if dw > textW {
			textW = dw
		}
		need := stepCircleD + stepTextGap + textW + stepLineGap + 16
		if need > r.colMin {
			r.colMin = need
		}
	}
}

func (r *stepsRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.mu.RLock()
	items := o.cfg.Items
	o.mu.RUnlock()
	n := len(items)
	if n == 0 {
		return
	}
	colW := size.Width / float32(n)
	top := (size.Height - (stepCircleD + 4 + r.descLineH)) / 2
	if top < 0 {
		top = 0
	}
	titleH := measure("步骤", uikit.FS13, true).Height
	for i := range items {
		x0 := float32(i) * colW
		// 连接线位于圆形中心高度，从当前标题末尾延伸到下一列圆形之前。
		line := r.lines[i]
		if i < n-1 {
			lx := x0 + stepCircleD + stepTextGap + r.titleW[i] + stepLineGap
			lw := x0 + colW - 8 - lx
			if lw < 0 {
				lw = 0
			}
			line.Resize(fyne.NewSize(lw, 1))
			line.Move(fyne.NewPos(lx, top+stepCircleD/2))
			line.Show()
		} else {
			line.Hide()
		}
		circle := r.circles[i]
		circle.Resize(fyne.NewSize(stepCircleD, stepCircleD))
		circle.Move(fyne.NewPos(x0, top))
		num := r.numbers[i]
		num.Resize(fyne.NewSize(stepCircleD, stepCircleD))
		num.Move(fyne.NewPos(x0, top+(stepCircleD-measure("1", uikit.FS12, true).Height)/2))
		chk := r.checks[i]
		chk.Resize(fyne.NewSize(12, 12))
		chk.Move(fyne.NewPos(x0+(stepCircleD-12)/2, top+(stepCircleD-12)/2))
		title := r.titles[i]
		title.Resize(fyne.NewSize(r.titleW[i], titleH))
		title.Move(fyne.NewPos(x0+stepCircleD+stepTextGap, top+(stepCircleD-titleH)/2))
		desc := r.descs[i]
		desc.Resize(fyne.NewSize(r.descW[i], r.descLineH))
		desc.Move(fyne.NewPos(x0+stepCircleD+stepTextGap, top+stepCircleD+4))
		r.colRects[i] = rectBox{x: x0, y: 0, w: colW, h: size.Height}
	}
}

func (r *stepsRenderer) MinSize() fyne.Size {
	n := float32(len(r.owner.cfg.Items))
	if n == 0 {
		return fyne.Size{}
	}
	h := stepCircleD + 4 + measure("说明", uikit.FS12, false).Height
	return fyne.NewSize(r.colMin*n, h)
}

func (r *stepsRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
}

func (r *stepsRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *stepsRenderer) Destroy()                     {}
