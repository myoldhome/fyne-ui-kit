package fyneui

import (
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

// CarouselConfig 是走马灯配置（对应 Ant Design Carousel）。
type CarouselConfig struct {
	Items          []fyne.CanvasObject
	Width          float32 // 默认 480
	Height         float32 // 默认 240
	Autoplay       bool
	Interval       time.Duration // 默认 3s
	HideArrows     bool
	HideIndicators bool
	OnChanged      func(index int)
}

// Carousel 是走马灯：全尺寸切换子视图，带左右箭头与底部指示点。
type Carousel struct {
	widget.BaseWidget
	mu      sync.RWMutex
	cfg     CarouselConfig
	index   int
	slides  *fyne.Container
	dots    *carouselDots
	prev    *IconButton
	next    *IconButton
	stopCh  chan struct{}
	started bool
	render  *carouselRenderer
}

// NewCarousel 创建走马灯。Items 中的每项会被拉伸到 Carousel 尺寸（默认 480×240）。
func NewCarousel(cfg CarouselConfig) *Carousel {
	if cfg.Width <= 0 {
		cfg.Width = 480
	}
	if cfg.Height <= 0 {
		cfg.Height = 240
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 3 * time.Second
	}
	items := append([]fyne.CanvasObject(nil), cfg.Items...)
	cfg.Items = items
	c := &Carousel{cfg: cfg}
	c.slides = container.NewStack(items...)
	c.dots = newCarouselDots(len(items), func(i int) { c.SetIndex(i) })
	c.prev = NewIconButton(IconButtonConfig{Icon: IconChevronLeft, Size: 16, Box: 32, OnTapped: c.Prev})
	c.next = NewIconButton(IconButtonConfig{Icon: IconChevronRight, Size: 16, Box: 32, OnTapped: c.Next})
	if cfg.HideArrows {
		c.prev.Hide()
		c.next.Hide()
	}
	if cfg.HideIndicators {
		c.dots.Hide()
	}
	c.ExtendBaseWidget(c)
	// 仅设置初始可见项，不调用 Refresh：构造期触发渲染器会顺带启动自动轮播 goroutine。
	for i, it := range items {
		if i == 0 {
			it.Show()
		} else {
			it.Hide()
		}
	}
	return c
}

// CurrentIndex 返回当前下标。
func (c *Carousel) CurrentIndex() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.index
}

// Len 返回子项数量。
func (c *Carousel) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.cfg.Items)
}

// SetIndex 切换到指定下标（越界回绕），变化时触发 OnChanged。
func (c *Carousel) SetIndex(i int) {
	c.mu.Lock()
	n := len(c.cfg.Items)
	if n == 0 {
		c.mu.Unlock()
		return
	}
	next := ((i % n) + n) % n
	changed := next != c.index
	c.index = next
	cb := c.cfg.OnChanged
	c.mu.Unlock()
	c.applyIndex(next)
	if changed && cb != nil {
		cb(next)
	}
}

// Next 切换到下一项（循环）。
func (c *Carousel) Next() {
	c.SetIndex(c.CurrentIndex() + 1)
}

// Prev 切换到上一项（循环）。
func (c *Carousel) Prev() {
	c.SetIndex(c.CurrentIndex() - 1)
}

// SetItems 替换全部子项并回到第一项。
func (c *Carousel) SetItems(items []fyne.CanvasObject) {
	cp := append([]fyne.CanvasObject(nil), items...)
	c.mu.Lock()
	c.cfg.Items = cp
	c.index = 0
	c.mu.Unlock()
	c.slides.Objects = cp
	for i, it := range cp {
		if i == 0 {
			it.Show()
		} else {
			it.Hide()
		}
	}
	c.slides.Refresh()
	c.dots.SetCount(len(cp))
	c.dots.SetActive(0)
	c.Refresh()
}

// SetAutoplay 开启或关闭自动轮播。
func (c *Carousel) SetAutoplay(on bool) {
	c.mu.Lock()
	c.cfg.Autoplay = on
	c.mu.Unlock()
	if on {
		c.startAutoplay()
	} else {
		c.StopAutoplay()
	}
}

// StopAutoplay 停止自动轮播（可再次 SetAutoplay(true) 恢复）。
func (c *Carousel) StopAutoplay() {
	c.mu.Lock()
	if c.started {
		c.started = false
		close(c.stopCh)
	}
	c.mu.Unlock()
}

func (c *Carousel) startAutoplay() {
	c.mu.Lock()
	if c.started || len(c.cfg.Items) <= 1 {
		c.mu.Unlock()
		return
	}
	c.started = true
	c.stopCh = make(chan struct{})
	interval := c.cfg.Interval
	stop := c.stopCh
	c.mu.Unlock()
	go func() {
		tk := time.NewTicker(interval)
		defer tk.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tk.C:
				fyne.Do(c.Next)
			}
		}
	}()
}

func (c *Carousel) applyIndex(i int) {
	c.mu.RLock()
	items := c.cfg.Items
	index := c.index
	c.mu.RUnlock()
	for j, it := range items {
		if j == index {
			it.Show()
		} else {
			it.Hide()
		}
	}
	if c.slides != nil {
		c.slides.Refresh()
	}
	if c.dots != nil {
		c.dots.SetActive(index)
	}
	_ = i
	if c.render != nil {
		c.render.sync()
	}
	c.Refresh()
}

// MinSize 返回固定尺寸。
func (c *Carousel) MinSize() fyne.Size {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return fyne.NewSize(c.cfg.Width, c.cfg.Height)
}

func (c *Carousel) CreateRenderer() fyne.WidgetRenderer {
	if c.render == nil {
		r := &carouselRenderer{owner: c}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
		c.render = r
		r.sync()
		// 仅在控件真正上屏后才启动自动轮播，避免 NewCarousel 后未显示也常驻 goroutine。
		c.mu.RLock()
		autoplay := c.cfg.Autoplay
		c.mu.RUnlock()
		if autoplay {
			c.startAutoplay()
		}
	}
	return c.render
}

type carouselRenderer struct {
	owner *Carousel
	bg    *canvas.Rectangle
}

func (r *carouselRenderer) MinSize() fyne.Size { return r.owner.MinSize() }

func (r *carouselRenderer) Layout(size fyne.Size) {
	o := r.owner
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.CornerRadius = uikit.RadiusLG

	o.slides.Resize(size)
	o.slides.Move(fyne.NewPos(0, 0))

	// arrows center vertically
	pw := o.prev.MinSize()
	nw := o.next.MinSize()
	o.prev.Resize(pw)
	o.next.Resize(nw)
	o.prev.Move(fyne.NewPos(12, (size.Height-pw.Height)/2))
	o.next.Move(fyne.NewPos(size.Width-12-nw.Width, (size.Height-nw.Height)/2))

	// dots bottom center
	dm := o.dots.MinSize()
	o.dots.Resize(dm)
	o.dots.Move(fyne.NewPos((size.Width-dm.Width)/2, size.Height-dm.Height-10))
}

func (r *carouselRenderer) sync() {
	o := r.owner
	p := paletteOfWidget(o)
	o.mu.RLock()
	hideArrows := o.cfg.HideArrows
	hideDots := o.cfg.HideIndicators
	n := len(o.cfg.Items)
	o.mu.RUnlock()
	r.bg.FillColor = p.Surface1
	r.bg.StrokeColor = p.Border
	r.bg.StrokeWidth = 1
	r.bg.Refresh()
	if hideArrows || n <= 1 {
		o.prev.Hide()
		o.next.Hide()
	} else {
		o.prev.Show()
		o.next.Show()
	}
	if hideDots || n <= 1 {
		o.dots.Hide()
	} else {
		o.dots.Show()
	}
	r.Layout(o.Size())
}

func (r *carouselRenderer) Refresh() {
	o := r.owner
	// 子项（幻灯片、箭头、指示点）是调用方传入的对象，需要显式传播刷新，
	// 否则宿主主题切换后内部配色仍停留在旧主题。
	if o.slides != nil {
		o.slides.Refresh()
	}
	if o.prev != nil {
		o.prev.Refresh()
	}
	if o.next != nil {
		o.next.Refresh()
	}
	if o.dots != nil {
		o.dots.Refresh()
	}
	r.sync()
}

func (r *carouselRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	return []fyne.CanvasObject{r.bg, o.slides, o.prev, o.next, o.dots}
}

func (r *carouselRenderer) Destroy() { r.owner.StopAutoplay() }

// ── 指示点 ──────────────────────────────────────────────────────────

type carouselDots struct {
	widget.BaseWidget
	mu     sync.RWMutex
	count  int
	active int
	onPick func(int)
	render *carouselDotsRenderer
}

var (
	_ fyne.Tappable      = (*carouselDots)(nil)
	_ desktop.Cursorable = (*carouselDots)(nil)
)

const (
	dotSize    float32 = 6
	dotActiveW float32 = 16
	dotGap     float32 = 6
	dotHitH    float32 = 16
)

func newCarouselDots(count int, onPick func(int)) *carouselDots {
	d := &carouselDots{count: count, onPick: onPick}
	d.ExtendBaseWidget(d)
	return d
}

func (d *carouselDots) SetCount(n int) {
	d.mu.Lock()
	d.count = n
	if d.active >= n {
		d.active = 0
	}
	d.mu.Unlock()
	d.Refresh()
}

func (d *carouselDots) SetActive(i int) {
	d.mu.Lock()
	changed := d.active != i
	d.active = i
	d.mu.Unlock()
	if changed {
		d.Refresh()
	}
}

func (d *carouselDots) Tapped(ev *fyne.PointEvent) {
	if ev == nil {
		return
	}
	d.mu.RLock()
	n := d.count
	cb := d.onPick
	total := dotWidth(n)
	d.mu.RUnlock()
	if n == 0 || cb == nil {
		return
	}
	off := (d.Size().Width - total) / 2
	x := ev.Position.X - off
	if x < 0 || x > total {
		return
	}
	pos := float32(0)
	for i := 0; i < n; i++ {
		w := dotSize
		if i == d.Current() {
			w = dotActiveW
		}
		if x >= pos && x <= pos+w {
			cb(i)
			return
		}
		pos += w + dotGap
	}
}

func (d *carouselDots) Current() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.active
}

func (d *carouselDots) Cursor() desktop.Cursor { return desktop.PointerCursor }

func dotWidth(n int) float32 {
	if n <= 0 {
		return 0
	}
	return float32(n)*dotSize + float32(n-1)*dotGap + (dotActiveW - dotSize)
}

func (d *carouselDots) MinSize() fyne.Size {
	d.mu.RLock()
	n := d.count
	d.mu.RUnlock()
	w := dotWidth(n)
	if w < 1 {
		w = 1
	}
	return fyne.NewSize(w, dotHitH)
}

func (d *carouselDots) CreateRenderer() fyne.WidgetRenderer {
	if d.render == nil {
		d.render = &carouselDotsRenderer{owner: d}
		d.render.sync()
	}
	return d.render
}

type carouselDotsRenderer struct {
	owner *carouselDots
	objs  []*canvas.Rectangle
}

func (r *carouselDotsRenderer) sync() {
	o := r.owner
	o.mu.RLock()
	n, active := o.count, o.active
	o.mu.RUnlock()
	if len(r.objs) != n {
		r.objs = make([]*canvas.Rectangle, n)
		for i := range r.objs {
			r.objs[i] = newRoundRect(color.Transparent, color.Transparent, 0, 3)
		}
	}
	p := paletteOfWidget(o)
	for i, rc := range r.objs {
		if i == active {
			rc.FillColor = p.Accent
		} else {
			rc.FillColor = withAlpha(p.Text, 0.35)
		}
		rc.Refresh()
	}
	r.Layout(o.Size())
}

func (r *carouselDotsRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.mu.RLock()
	n, active := o.count, o.active
	o.mu.RUnlock()
	total := dotWidth(n)
	x := (size.Width - total) / 2
	y := (size.Height - dotSize) / 2
	for i, rc := range r.objs {
		w := dotSize
		if i == active {
			w = dotActiveW
		}
		rc.Resize(fyne.NewSize(w, dotSize))
		rc.Move(fyne.NewPos(x, y))
		rc.CornerRadius = dotSize / 2
		x += w + dotGap
	}
}

func (r *carouselDotsRenderer) MinSize() fyne.Size { return r.owner.MinSize() }
func (r *carouselDotsRenderer) Refresh()           { r.sync() }
func (r *carouselDotsRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, len(r.objs))
	for i, rc := range r.objs {
		objs[i] = rc
	}
	return objs
}
func (r *carouselDotsRenderer) Destroy() {}
