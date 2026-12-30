package fyneui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// RateConfig 是评分组件配置（对应 Ant Design Rate）。
type RateConfig struct {
	Count      int     // 星星数量，默认 5
	Value      float64 // 当前分值
	AllowHalf  bool    // 允许半星
	AllowClear bool    // 再次点击当前分值可清零
	Disabled   bool
	Size       float32 // 单颗星边长，默认 22
	Gap        float32 // 星星间距，默认 6
	OnChanged  func(float64)
}

// Rate 是评分组件：支持半星、只读/禁用、再次点击清除与悬停预览。
type Rate struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    RateConfig
	value  float64
	hover  float64 // -1 表示未悬停
	render *rateRenderer
}

var (
	_ fyne.Tappable      = (*Rate)(nil)
	_ desktop.Hoverable  = (*Rate)(nil)
	_ desktop.Cursorable = (*Rate)(nil)
)

// NewRate 创建评分组件。
func NewRate(cfg RateConfig) *Rate {
	if cfg.Count <= 0 {
		cfg.Count = 5
	}
	if cfg.Size <= 0 {
		cfg.Size = 22
	}
	if cfg.Gap < 0 {
		cfg.Gap = 0
	} else if cfg.Gap == 0 {
		cfg.Gap = 6
	}
	r := &Rate{cfg: cfg, hover: -1}
	r.value = r.normalize(cfg.Value)
	r.ExtendBaseWidget(r)
	return r
}

func (r *Rate) normalize(v float64) float64 {
	if v < 0 {
		v = 0
	}
	if v > float64(r.cfg.Count) {
		v = float64(r.cfg.Count)
	}
	if r.cfg.AllowHalf {
		v = math.Round(v*2) / 2
	} else {
		v = math.Round(v)
	}
	return v
}

// Value 返回当前分值。
func (r *Rate) Value() float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.value
}

// SetValue 设置分值（自动夹取并按是否允许半星取整；不触发 OnChanged）。
func (r *Rate) SetValue(v float64) {
	r.mu.Lock()
	nv := r.normalize(v)
	if nv == r.value {
		r.mu.Unlock()
		return
	}
	r.value = nv
	r.mu.Unlock()
	r.Refresh()
}

// Clear 清零（不触发 OnChanged）。
func (r *Rate) Clear() { r.SetValue(0) }

// SetDisabled 切换禁用态（禁用时不可点击，悬停高亮也不再变化）。
func (r *Rate) SetDisabled(v bool) {
	r.mu.Lock()
	r.cfg.Disabled = v
	if v {
		r.hover = -1
	}
	r.mu.Unlock()
	r.Refresh()
}

// scoreAt 根据横坐标计算候选分值。
func (r *Rate) scoreAt(x float32) float64 {
	step := r.cfg.Size + r.cfg.Gap
	if step <= 0 || x < 0 {
		return 0
	}
	idx := int(x / step)
	if idx < 0 {
		return 0
	}
	if idx >= r.cfg.Count {
		return float64(r.cfg.Count)
	}
	inner := x - float32(idx)*step
	if r.cfg.AllowHalf && inner < r.cfg.Size/2 {
		return float64(idx) + 0.5
	}
	return float64(idx + 1)
}

// Tapped 点击设置分值；开启 AllowClear 时再次点击当前分值清零。
func (r *Rate) Tapped(e *fyne.PointEvent) {
	if e == nil {
		return
	}
	r.mu.RLock()
	disabled := r.cfg.Disabled
	r.mu.RUnlock()
	if disabled {
		return
	}
	v := r.normalize(r.scoreAt(e.Position.X))
	r.mu.Lock()
	if r.cfg.AllowClear && v == r.value {
		v = 0
	}
	changed := v != r.value
	r.value = v
	cb := r.cfg.OnChanged
	r.mu.Unlock()
	r.Refresh()
	if changed && cb != nil {
		cb(v)
	}
}

// MouseIn 鼠标进入时开始悬停预览。
func (r *Rate) MouseIn(e *desktop.MouseEvent) { r.MouseMoved(e) }

// MouseMoved 根据横坐标更新悬停预览分值。
func (r *Rate) MouseMoved(e *desktop.MouseEvent) {
	if e == nil {
		return
	}
	r.mu.Lock()
	if r.cfg.Disabled {
		r.hover = -1
		r.mu.Unlock()
		return
	}
	hv := r.normalize(r.scoreAt(e.Position.X))
	if hv == 0 && e.Position.X >= 0 {
		hv = 0.5
	}
	if hv != r.hover {
		r.hover = hv
		r.mu.Unlock()
		r.Refresh()
		return
	}
	r.mu.Unlock()
}

// MouseOut 清除悬停预览。
func (r *Rate) MouseOut() {
	r.mu.Lock()
	if r.hover != -1 {
		r.hover = -1
		r.mu.Unlock()
		r.Refresh()
		return
	}
	r.mu.Unlock()
}

// Cursor 在可交互且启用时显示手型光标。
func (r *Rate) Cursor() desktop.Cursor {
	r.mu.RLock()
	disabled := r.cfg.Disabled
	r.mu.RUnlock()
	if disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

// CreateRenderer 实现 fyne.Widget。
func (r *Rate) CreateRenderer() fyne.WidgetRenderer {
	rr := &rateRenderer{owner: r}
	n := r.cfg.Count
	rr.outlines = make([]*canvas.Image, n)
	rr.fills = make([]*canvas.Image, n)
	rr.objs = make([]fyne.CanvasObject, 0, n*2)
	for i := 0; i < n; i++ {
		outline := canvas.NewImageFromResource(nil)
		outline.FillMode = canvas.ImageFillContain
		fill := canvas.NewImageFromResource(nil)
		fill.FillMode = canvas.ImageFillContain
		rr.outlines[i] = outline
		rr.fills[i] = fill
		rr.objs = append(rr.objs, outline, fill)
	}
	r.render = rr
	rr.Refresh()
	return rr
}

type rateRenderer struct {
	owner    *Rate
	outlines []*canvas.Image
	fills    []*canvas.Image
	objs     []fyne.CanvasObject
}

func (rr *rateRenderer) Layout(size fyne.Size) {
	o := rr.owner
	sz := o.cfg.Size
	for i := range rr.outlines {
		x := float32(i) * (sz + o.cfg.Gap)
		y := (size.Height - sz) / 2
		rr.outlines[i].Move(fyne.NewPos(x, y))
		rr.outlines[i].Resize(fyne.NewSize(sz, sz))
		rr.fills[i].Move(fyne.NewPos(x, y))
		rr.fills[i].Resize(fyne.NewSize(sz, sz))
	}
}

func (rr *rateRenderer) MinSize() fyne.Size {
	o := rr.owner
	w := float32(o.cfg.Count)*o.cfg.Size + float32(o.cfg.Count-1)*o.cfg.Gap
	if o.cfg.Count <= 0 {
		w = 0
	}
	return fyne.NewSize(w, o.cfg.Size)
}

func (rr *rateRenderer) Refresh() {
	o := rr.owner
	p := paletteCurrent()
	o.mu.RLock()
	hover := o.hover
	val := o.value
	cfg := o.cfg
	o.mu.RUnlock()
	display := val
	if hover >= 0 {
		display = hover
	}
	edge := p.Idle
	if cfg.Disabled {
		edge = p.BorderStrong
	}
	edgeRes := IconResource(IconStar, edge)
	fullRes := starFillResource(int(math.Round(float64(cfg.Size))), p.Warning, false)
	halfRes := starFillResource(int(math.Round(float64(cfg.Size))), p.Warning, true)
	for i := 0; i < len(rr.outlines); i++ {
		rr.outlines[i].Resource = edgeRes
		rr.outlines[i].Refresh()
		idx := float64(i + 1)
		var res fyne.Resource
		if display >= idx {
			res = fullRes
		} else if cfg.AllowHalf && display >= idx-0.5 {
			res = halfRes
		}
		if res == nil {
			rr.fills[i].Hide()
		} else {
			rr.fills[i].Resource = res
			rr.fills[i].Show()
			rr.fills[i].Refresh()
		}
	}
	if o.Size().Width > 0 {
		rr.Layout(o.Size())
	}
}

func (rr *rateRenderer) Objects() []fyne.CanvasObject { return rr.objs }
func (rr *rateRenderer) Destroy()                     {}

var (
	starCacheMu sync.Mutex
	starCache   = map[starKey]fyne.Resource{}
)

type starKey struct {
	size int
	col  uint32
	half bool
}

// starPoints 是 lucide star 多边形在 24×24 网格中的顶点。
var starPoints = [10][2]float64{
	{12, 2}, {15.09, 8.26}, {22, 9.27}, {17, 14.14}, {18.18, 21.02},
	{12, 17.77}, {5.82, 21.02}, {7, 14.14}, {2, 9.27}, {8.91, 8.26},
}

// starFillResource 生成实心星（或左半边半星）PNG 资源，使用 4× 超采样抗锯齿。
func starFillResource(size int, col color.Color, half bool) fyne.Resource {
	if size < 8 {
		size = 8
	}
	if size > 96 {
		size = 96
	}
	n := color.NRGBAModel.Convert(col).(color.NRGBA)
	n.A = 255
	key := starKey{size: size, col: uint32(n.R)<<16 | uint32(n.G)<<8 | uint32(n.B), half: half}
	starCacheMu.Lock()
	if res, ok := starCache[key]; ok {
		starCacheMu.Unlock()
		return res
	}
	starCacheMu.Unlock()

	const ss = 4
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := float64(size) / 24
	pts := make([][2]float64, len(starPoints))
	for i, pt := range starPoints {
		pts[i] = [2]float64{pt[0] * scale, pt[1] * scale}
	}
	halfX := 12 * scale
	inv := 1.0 / (ss * ss)
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			inside := 0
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					x := float64(px) + (float64(sx)+0.5)/ss
					y := float64(py) + (float64(sy)+0.5)/ss
					if half && x > halfX {
						continue
					}
					if pointInPolygon(x, y, pts) {
						inside++
					}
				}
			}
			if inside > 0 {
				n.A = uint8(float64(inside) * inv * 255)
				img.SetNRGBA(px, py, n)
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	res := fyne.NewStaticResource("reims-rate-star", buf.Bytes())
	starCacheMu.Lock()
	starCache[key] = res
	starCacheMu.Unlock()
	return res
}

func pointInPolygon(x, y float64, pts [][2]float64) bool {
	inside := false
	j := len(pts) - 1
	for i := 0; i < len(pts); i++ {
		xi, yi := pts[i][0], pts[i][1]
		xj, yj := pts[j][0], pts[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			inside = !inside
		}
		j = i
	}
	return inside
}
