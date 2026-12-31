package fyneui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"
)

// WatermarkConfig 是水印组件配置（对应 Ant Design Watermark）。
type WatermarkConfig struct {
	Text     string
	Content  fyne.CanvasObject
	FontSize float32     // 默认 14
	Color    color.Color // 默认取主题 Text3
	Opacity  float32     // 默认 0.16
	Rotate   float64     // 旋转角度（度），零值使用默认 -22
	GapX     float32     // 水印单元额外横向间距，默认 96
	GapY     float32     // 水印单元额外纵向间距，默认 64
}

// Watermark 在内容上方平铺低透明度、可旋转的文字水印。
type Watermark struct {
	widget.BaseWidget
	mu      sync.RWMutex
	cfg     WatermarkConfig
	tile    *image.NRGBA
	tileKey string // 最近一次生成图块的参数指纹，参数未变时 Refresh 跳过重建
	render  *watermarkRenderer
}

// NewWatermark 创建水印容器。
func NewWatermark(cfg WatermarkConfig) *Watermark {
	if cfg.FontSize <= 0 {
		cfg.FontSize = 14
	}
	if cfg.Opacity <= 0 {
		cfg.Opacity = 0.16
	}
	if cfg.Opacity > 1 {
		cfg.Opacity = 1
	}
	if cfg.Rotate == 0 {
		cfg.Rotate = -22
	}
	if cfg.GapX == 0 {
		cfg.GapX = 96
	}
	if cfg.GapY == 0 {
		cfg.GapY = 64
	}
	w := &Watermark{cfg: cfg}
	w.ExtendBaseWidget(w)
	return w
}

// SetText 更新水印文字并重绘。
func (w *Watermark) SetText(s string) {
	w.mu.Lock()
	w.cfg.Text = s
	w.mu.Unlock()
	w.Refresh()
}

// SetContent 替换被水印覆盖的内容。
func (w *Watermark) SetContent(content fyne.CanvasObject) {
	w.mu.Lock()
	w.cfg.Content = content
	w.mu.Unlock()
	w.Refresh()
}

// SetOpacity 更新水印透明度（0..1）。
func (w *Watermark) SetOpacity(v float32) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	w.mu.Lock()
	w.cfg.Opacity = v
	w.mu.Unlock()
	w.Refresh()
}

// Text 返回当前水印文字。
func (w *Watermark) Text() string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.cfg.Text
}

// CreateRenderer 实现 fyne.Widget。
func (w *Watermark) CreateRenderer() fyne.WidgetRenderer {
	if w.render == nil {
		r := &watermarkRenderer{owner: w, raster: canvas.NewRaster(nil)}
		w.render = r
		w.buildTile()
		r.raster.Generator = func(width, height int) image.Image {
			return w.tileImage(width, height)
		}
	}
	return w.render
}

// buildTile 将水印文字渲染为带旋转的小图块（tile）；文字/字号/颜色/透明度/角度/间距均未变化时跳过重建。
func (w *Watermark) buildTile() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cfg.Text == "" {
		w.tile = nil
		w.tileKey = ""
		return
	}
	p := paletteCurrent()
	col := w.cfg.Color
	if col == nil {
		col = p.Text3
	}
	col = withAlpha(col, w.cfg.Opacity)
	nc := color.NRGBAModel.Convert(col).(color.NRGBA)
	key := fmt.Sprintf("%s|%.2f|%d,%d,%d,%d|%.2f|%.1f|%.1f", w.cfg.Text, w.cfg.FontSize,
		nc.R, nc.G, nc.B, nc.A, w.cfg.Rotate, w.cfg.GapX, w.cfg.GapY)
	if w.tile != nil && w.tileKey == key {
		return
	}
	face, err := watermarkFace(w.cfg.FontSize)
	if err != nil {
		w.tile = nil
		w.tileKey = ""
		return
	}
	adv := font.MeasureString(face, w.cfg.Text).Ceil()
	metrics := face.Metrics()
	textH := metrics.Ascent.Ceil() + metrics.Descent.Ceil()
	if adv <= 0 || textH <= 0 {
		w.tile = nil
		w.tileKey = ""
		return
	}
	// 先在水平画布上绘制文字。
	src := image.NewRGBA(image.Rect(0, 0, adv, textH))
	d := font.Drawer{
		Dst:  src,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(0, metrics.Ascent.Ceil()),
	}
	d.DrawString(w.cfg.Text)

	rad := w.cfg.Rotate * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	aw, ah := float64(adv), float64(textH)
	bw := int(math.Ceil(math.Abs(aw*cos) + math.Abs(ah*sin)))
	bh := int(math.Ceil(math.Abs(aw*sin) + math.Abs(ah*cos)))
	tw := bw + int(math.Round(float64(w.cfg.GapX)))
	th := bh + int(math.Round(float64(w.cfg.GapY)))
	if tw < 16 {
		tw = 16
	}
	if th < 16 {
		th = 16
	}
	dst := image.NewNRGBA(image.Rect(0, 0, tw, th))
	cx, cy := aw/2, ah/2
	dcx, dcy := float64(tw)/2, float64(th)/2
	mat := f64.Aff3{
		cos, -sin, dcx - cos*cx + sin*cy,
		sin, cos, dcy - sin*cx - cos*cy,
	}
	xdraw.BiLinear.Transform(dst, mat, src, src.Bounds(), xdraw.Over, nil)
	w.tile = dst
	w.tileKey = key
}

// tileImage 按目标尺寸平铺水印图块。
func (w *Watermark) tileImage(width, height int) image.Image {
	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	w.mu.RLock()
	tile := w.tile
	w.mu.RUnlock()
	if tile == nil || width <= 0 || height <= 0 {
		return out
	}
	tb := tile.Bounds()
	tw, th := tb.Dx(), tb.Dy()
	if tw <= 0 || th <= 0 {
		return out
	}
	rowBytes := width * 4
	srcStride := tile.Stride
	// 按整行 memmove 平铺代替逐像素取模与 4 字节赋值：首次出现的图块行铺满整行，
	// 其余同相位行直接从已铺好的行整行复制（同一图块行内容完全一致）。
	for y := 0; y < height; y++ {
		sy := y % th
		dst := out.Pix[y*out.Stride : y*out.Stride+rowBytes]
		if y == sy {
			src := tile.Pix[sy*srcStride : sy*srcStride+tw*4]
			for n := 0; n < width; {
				n += copy(dst[n*4:], src) / 4
			}
		} else {
			copy(dst, out.Pix[sy*out.Stride:sy*out.Stride+rowBytes])
		}
	}
	return out
}

// watermarkFontCache 缓存已解析的 opentype 字体（解析 2.4MB 内嵌 CJK 字体开销大，
// 不同字号/实例可共享同一 *opentype.Font；每个实例仍单独 NewFace 以保证并发安全）。
var (
	watermarkFontMu    sync.Mutex
	watermarkFontCache = map[string]*opentype.Font{}
)

func watermarkFont(res fyne.Resource) (*opentype.Font, error) {
	if res == nil {
		return nil, fmt.Errorf("watermark: 缺少字体资源")
	}
	key := fmt.Sprintf("%s|%d", res.Name(), len(res.Content()))
	watermarkFontMu.Lock()
	defer watermarkFontMu.Unlock()
	if parsed, ok := watermarkFontCache[key]; ok {
		return parsed, nil
	}
	parsed, err := opentype.Parse(res.Content())
	if err != nil {
		return nil, err
	}
	watermarkFontCache[key] = parsed
	return parsed, nil
}

func watermarkFace(size float32) (font.Face, error) {
	app := fyne.CurrentApp()
	if app == nil || app.Settings() == nil {
		return nil, fmt.Errorf("watermark: 当前应用未初始化")
	}
	theme := app.Settings().Theme()
	if theme == nil {
		return nil, fmt.Errorf("watermark: 当前主题为空")
	}
	res := theme.Font(fyne.TextStyle{})
	parsed, err := watermarkFont(res)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    float64(size),
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

type watermarkRenderer struct {
	owner  *Watermark
	raster *canvas.Raster
}

func (r *watermarkRenderer) Layout(size fyne.Size) {
	r.owner.mu.RLock()
	content := r.owner.cfg.Content
	r.owner.mu.RUnlock()
	if content != nil {
		content.Resize(size)
		content.Move(fyne.NewPos(0, 0))
	}
	r.raster.Resize(size)
	r.raster.Move(fyne.NewPos(0, 0))
}

func (r *watermarkRenderer) MinSize() fyne.Size {
	r.owner.mu.RLock()
	content := r.owner.cfg.Content
	r.owner.mu.RUnlock()
	if content != nil {
		return content.MinSize()
	}
	return fyne.NewSize(0, 0)
}

func (r *watermarkRenderer) Refresh() {
	o := r.owner
	o.buildTile()
	r.raster.Refresh()
	o.mu.RLock()
	content := o.cfg.Content
	o.mu.RUnlock()
	if content != nil {
		content.Refresh()
	}
	r.Layout(o.Size())
}

func (r *watermarkRenderer) Objects() []fyne.CanvasObject {
	r.owner.mu.RLock()
	content := r.owner.cfg.Content
	r.owner.mu.RUnlock()
	if content != nil {
		return []fyne.CanvasObject{content, r.raster}
	}
	return []fyne.CanvasObject{r.raster}
}

func (r *watermarkRenderer) Destroy() {}
