package fyneui

import (
	stdimage "image"
	"image/color"
	"os"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// ImageFit 控制图片在固定尺寸容器内的缩放方式。
type ImageFit int

const (
	// ImageFitContain 保持比例完整显示（默认）。
	ImageFitContain ImageFit = iota
	// ImageFitCover 保持比例铺满并裁切超出部分。
	ImageFitCover
	// ImageFitStretch 拉伸填满（不保持比例）。
	ImageFitStretch
)

// ImageConfig 是图片组件配置（对应 Ant Design Image）。
type ImageConfig struct {
	Resource       fyne.Resource
	File           string
	Image          stdimage.Image // 直接传入已解码图像（可选）
	Width          float32        // 默认 240
	Height         float32        // 默认 160
	Fit            ImageFit
	Alt            string  // 无图占位文字 / 预览底部说明，默认“图片”
	CornerRadius   float32 // 默认 8
	DisablePreview bool    // 禁用点击全屏预览
	OnTapped       func()  // 自定义点击回调；设置后优先于默认预览
}

// Image 是带占位、悬停预览蒙层与全屏预览的图片组件。
type Image struct {
	widget.BaseWidget
	mu      sync.RWMutex
	cfg     ImageConfig
	hover   bool
	popup   *widget.PopUp
	preview *imagePreview
	render  *imageRenderer
}

var (
	_ fyne.Tappable      = (*Image)(nil)
	_ desktop.Hoverable  = (*Image)(nil)
	_ desktop.Cursorable = (*Image)(nil)
)

// NewImage 创建图片组件。
func NewImage(cfg ImageConfig) *Image {
	if cfg.Width <= 0 {
		cfg.Width = 240
	}
	if cfg.Height <= 0 {
		cfg.Height = 160
	}
	if cfg.Alt == "" {
		cfg.Alt = "图片"
	}
	if cfg.CornerRadius <= 0 {
		cfg.CornerRadius = uikit.RadiusMD
	}
	im := &Image{cfg: cfg}
	im.ExtendBaseWidget(im)
	return im
}

// SetResource 替换内存图片资源。
func (im *Image) SetResource(r fyne.Resource) {
	im.mu.Lock()
	im.cfg.Resource = r
	im.cfg.File = ""
	im.cfg.Image = nil
	im.mu.Unlock()
	im.ClosePreview()
	im.Refresh()
}

// SetFile 替换本地图片文件路径（空字符串清空）。
func (im *Image) SetFile(path string) {
	im.mu.Lock()
	im.cfg.File = path
	im.cfg.Resource = nil
	im.cfg.Image = nil
	im.mu.Unlock()
	im.ClosePreview()
	im.Refresh()
}

// SetImage 直接设置已解码图像（空值清空）。
func (im *Image) SetImage(src stdimage.Image) {
	im.mu.Lock()
	im.cfg.Image = src
	im.cfg.Resource = nil
	im.cfg.File = ""
	im.mu.Unlock()
	im.ClosePreview()
	im.Refresh()
}

// SetSize 设置图片固定尺寸。
func (im *Image) SetSize(w, h float32) {
	if w <= 0 || h <= 0 {
		return
	}
	im.mu.Lock()
	im.cfg.Width = w
	im.cfg.Height = h
	im.mu.Unlock()
	im.Refresh()
}

// SetFit 设置缩放模式。
func (im *Image) SetFit(fit ImageFit) {
	im.mu.Lock()
	im.cfg.Fit = fit
	im.mu.Unlock()
	im.Refresh()
}

// SetAlt 设置占位文字与预览说明。
func (im *Image) SetAlt(s string) {
	im.mu.Lock()
	im.cfg.Alt = s
	im.mu.Unlock()
	im.Refresh()
}

// SetOnTapped 设置自定义点击回调。
func (im *Image) SetOnTapped(cb func()) {
	im.mu.Lock()
	im.cfg.OnTapped = cb
	im.mu.Unlock()
}

// Tapped 处理点击：有自定义回调则调用；否则按 DisablePreview 决定是否打开预览。
func (im *Image) Tapped(*fyne.PointEvent) {
	im.mu.RLock()
	cb := im.cfg.OnTapped
	disable := im.cfg.DisablePreview
	im.mu.RUnlock()
	if cb != nil {
		cb()
		return
	}
	if !disable {
		im.OpenPreview()
	}
}

func (im *Image) MouseIn(*desktop.MouseEvent)    { im.hover = true; im.Refresh() }
func (im *Image) MouseMoved(*desktop.MouseEvent) {}
func (im *Image) MouseOut()                      { im.hover = false; im.Refresh() }
func (im *Image) Cursor() desktop.Cursor         { return desktop.PointerCursor }

// MinSize 返回图片固定尺寸。
func (im *Image) MinSize() fyne.Size {
	im.mu.RLock()
	defer im.mu.RUnlock()
	return fyne.NewSize(im.cfg.Width, im.cfg.Height)
}

// PreviewOpen 返回全屏预览是否打开。
func (im *Image) PreviewOpen() bool {
	im.mu.RLock()
	pm := im.popup
	im.mu.RUnlock()
	return pm != nil && pm.Visible()
}

// OpenPreview 打开全屏预览；无可用图片时忽略。
func (im *Image) OpenPreview() {
	im.mu.RLock()
	cfg := im.cfg
	pmOld := im.popup
	im.mu.RUnlock()
	if pmOld != nil {
		pmOld.Hide()
		im.mu.Lock()
		im.popup = nil
		im.preview = nil
		im.mu.Unlock()
	}
	if !imageHasSource(cfg) {
		return
	}
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	c := app.Driver().CanvasForObject(im)
	if c == nil {
		return
	}
	overlay := newImagePreview(vmImageFromConfig(cfg), cfg.Alt, im.ClosePreview)
	size := c.Size()
	overlay.Resize(size)
	pm := widget.NewModalPopUp(overlay, c)
	pm.Resize(size)
	im.mu.Lock()
	im.popup = pm
	im.preview = overlay
	im.mu.Unlock()
	pm.Show()
}

// ClosePreview 关闭全屏预览。
func (im *Image) ClosePreview() {
	im.mu.Lock()
	pm := im.popup
	im.popup = nil
	im.preview = nil
	im.mu.Unlock()
	if pm != nil {
		pm.Hide()
	}
}

func imageHasSource(cfg ImageConfig) bool {
	if cfg.Resource != nil || cfg.Image != nil {
		return true
	}
	if cfg.File == "" {
		return false
	}
	st, err := os.Stat(cfg.File)
	return err == nil && !st.IsDir()
}

func vmImageFromConfig(cfg ImageConfig) *canvas.Image {
	ci := canvas.NewImageFromResource(cfg.Resource)
	if cfg.Resource == nil {
		if cfg.Image != nil {
			ci.Image = cfg.Image
		} else if cfg.File != "" {
			ci.File = cfg.File
		}
	}
	ci.FillMode = imageFillMode(cfg.Fit)
	ci.CornerRadius = cfg.CornerRadius
	return ci
}

func imageFillMode(fit ImageFit) canvas.ImageFill {
	switch fit {
	case ImageFitCover:
		return canvas.ImageFillCover
	case ImageFitStretch:
		return canvas.ImageFillStretch
	default:
		return canvas.ImageFillContain
	}
}

// CreateRenderer 实现 fyne.Widget。
func (im *Image) CreateRenderer() fyne.WidgetRenderer {
	if im.render == nil {
		r := &imageRenderer{owner: im}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
		r.img = canvas.NewImageFromResource(nil)
		r.img.FillMode = canvas.ImageFillContain
		r.placeholderIcon = canvas.NewImageFromResource(nil)
		r.placeholderIcon.FillMode = canvas.ImageFillContain
		r.placeholderText = textObj("", uikit.FS12, color.Gray{Y: 128}, false)
		r.hoverMask = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusMD)
		r.hoverText = textObj("预览", uikit.FS12, color.White, false)
		im.render = r
		r.sync()
	}
	return im.render
}

type imageRenderer struct {
	owner           *Image
	bg              *canvas.Rectangle
	img             *canvas.Image
	placeholderIcon *canvas.Image
	placeholderText *canvas.Text
	hoverMask       *canvas.Rectangle
	hoverText       *canvas.Text
}

func (r *imageRenderer) sync() {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	hover := o.hover
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	r.bg.FillColor = p.Surface1
	r.bg.StrokeColor = p.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = cfg.CornerRadius
	r.bg.Refresh()

	has := imageHasSource(cfg)
	if has {
		r.img.Show()
		r.img.Resource = cfg.Resource
		r.img.File = ""
		r.img.Image = nil
		if cfg.Resource == nil {
			if cfg.Image != nil {
				r.img.Image = cfg.Image
			} else {
				r.img.File = cfg.File
			}
		}
		r.img.FillMode = imageFillMode(cfg.Fit)
		r.img.CornerRadius = cfg.CornerRadius
		r.img.Refresh()
		r.placeholderIcon.Hide()
		r.placeholderText.Hide()
	} else {
		r.img.Hide()
		r.placeholderIcon.Show()
		r.placeholderIcon.Resource = IconResource(IconImage, p.Text3)
		r.placeholderIcon.Refresh()
		r.placeholderText.Show()
		r.placeholderText.Text = cfg.Alt
		r.placeholderText.Color = p.Text3
		r.placeholderText.Refresh()
	}
	if hover && has && cfg.OnTapped == nil && !cfg.DisablePreview {
		r.hoverMask.Show()
		r.hoverMask.FillColor = withAlpha(color.Black, 0.42)
		r.hoverMask.Refresh()
		r.hoverText.Show()
		r.hoverText.Color = p.AccentText
		r.hoverText.Refresh()
	} else {
		r.hoverMask.Hide()
		r.hoverText.Hide()
	}
	r.Layout(o.Size())
}

func (r *imageRenderer) MinSize() fyne.Size { return r.owner.MinSize() }

func (r *imageRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	o.mu.RUnlock()
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.CornerRadius = cfg.CornerRadius
	r.img.Resize(size)
	r.img.Move(fyne.NewPos(0, 0))
	r.img.CornerRadius = cfg.CornerRadius
	iconSize := float32(28)
	r.placeholderIcon.Resize(fyne.NewSize(iconSize, iconSize))
	r.placeholderIcon.Move(fyne.NewPos((size.Width-iconSize)/2, size.Height/2-iconSize-4))
	tw := measure(r.placeholderText.Text, uikit.FS12, false).Width
	th := measure(r.placeholderText.Text, uikit.FS12, false).Height
	r.placeholderText.Resize(fyne.NewSize(tw+2, th))
	r.placeholderText.Move(fyne.NewPos((size.Width-tw)/2, size.Height/2+6))
	r.hoverMask.Resize(size)
	r.hoverMask.Move(fyne.NewPos(0, 0))
	r.hoverMask.CornerRadius = cfg.CornerRadius
	r.hoverText.Resize(fyne.NewSize(measure("预览", uikit.FS12, false).Width+2, measure("预览", uikit.FS12, false).Height))
	r.hoverText.Move(fyne.NewPos((size.Width-measure("预览", uikit.FS12, false).Width)/2, (size.Height-measure("预览", uikit.FS12, false).Height)/2))
}

func (r *imageRenderer) Refresh() { r.sync() }

func (r *imageRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.img, r.placeholderIcon, r.placeholderText, r.hoverMask, r.hoverText}
}

func (r *imageRenderer) Destroy() {}

// ── 全屏预览浮层 ────────────────────────────────────────────────────

type imagePreview struct {
	widget.BaseWidget
	img      *canvas.Image
	caption  *canvas.Text
	closeImg *canvas.Image
	hint     *canvas.Text
	onClose  func()
}

var _ fyne.Tappable = (*imagePreview)(nil)

func newImagePreview(src *canvas.Image, caption string, onClose func()) *imagePreview {
	p := &imagePreview{img: src, caption: textObj(caption, uikit.FS13, color.White, false), closeImg: canvas.NewImageFromResource(nil), hint: textObj("点击任意位置关闭", uikit.FS12, color.White, false), onClose: onClose}
	p.img.FillMode = canvas.ImageFillContain
	p.img.CornerRadius = 0
	p.closeImg.FillMode = canvas.ImageFillContain
	p.ExtendBaseWidget(p)
	return p
}

func (p *imagePreview) Tapped(*fyne.PointEvent) {
	if p.onClose != nil {
		p.onClose()
	}
}

func (p *imagePreview) CreateRenderer() fyne.WidgetRenderer {
	r := &imagePreviewRenderer{owner: p}
	r.bg = canvas.NewRectangle(withAlpha(color.Black, 0.86))
	r.bg.CornerRadius = 0
	r.sync()
	return r
}

type imagePreviewRenderer struct {
	owner *imagePreview
	bg    *canvas.Rectangle
}

func (r *imagePreviewRenderer) sync() {
	o := r.owner
	o.closeImg.Resource = IconResource(IconX, color.White)
	o.closeImg.Refresh()
	o.caption.Color = color.White
	o.caption.Refresh()
	o.hint.Color = withAlpha(color.White, 0.65)
	o.hint.Refresh()
	r.Layout(o.Size())
}

func (r *imagePreviewRenderer) MinSize() fyne.Size { return fyne.NewSize(320, 240) }

func (r *imagePreviewRenderer) Layout(size fyne.Size) {
	o := r.owner
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	// image occupies canvas minus 48px margins, leaving caption at bottom
	margin := float32(48)
	iw := size.Width - margin*2
	ih := size.Height - margin*2 - 24
	if iw < 1 {
		iw = 1
	}
	if ih < 1 {
		ih = 1
	}
	o.img.Resize(fyne.NewSize(iw, ih))
	o.img.Move(fyne.NewPos(margin, margin))
	is := float32(22)
	o.closeImg.Resize(fyne.NewSize(is, is))
	o.closeImg.Move(fyne.NewPos(size.Width-40, 20))
	// caption bottom center
	cw := measure(o.caption.Text, uikit.FS13, false).Width
	ch := measure(o.caption.Text, uikit.FS13, false).Height
	o.caption.Resize(fyne.NewSize(cw+2, ch))
	o.caption.Move(fyne.NewPos((size.Width-cw)/2, size.Height-38))
	hw := measure(o.hint.Text, uikit.FS12, false).Width
	hh := measure(o.hint.Text, uikit.FS12, false).Height
	o.hint.Resize(fyne.NewSize(hw+2, hh))
	o.hint.Move(fyne.NewPos((size.Width-hw)/2, size.Height-22))
}

func (r *imagePreviewRenderer) Refresh() { r.sync() }

func (r *imagePreviewRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	return []fyne.CanvasObject{r.bg, o.img, o.caption, o.closeImg, o.hint}
}

func (r *imagePreviewRenderer) Destroy() {}
