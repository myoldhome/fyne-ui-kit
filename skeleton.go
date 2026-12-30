package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// SkeletonConfig 是骨架屏配置。
//
//   - Height > 0：渲染 Width × Height 的单块占位（图片/封面/输入框）。
//   - Height == 0：渲染文章骨架（可选头像 + 标题 + Lines 行段落），Lines 默认 3。
type SkeletonConfig struct {
	Width     float32 // 默认 320
	Height    float32
	Lines     int
	ShowTitle bool
	Avatar    bool
	Radius    float32 // 单块占位圆角，默认 RadiusLG
}

// Skeleton 是骨架屏占位（对应 Ant Design Skeleton）。
type Skeleton struct {
	widget.BaseWidget
	cfg    SkeletonConfig
	render *skeletonRenderer
}

// NewSkeleton 创建骨架屏。
func NewSkeleton(cfg SkeletonConfig) *Skeleton {
	if cfg.Width <= 0 {
		cfg.Width = 320
	}
	if cfg.Height > 0 {
		cfg.Lines = 0
		if cfg.Radius <= 0 {
			cfg.Radius = uikit.RadiusLG
		}
	} else {
		if cfg.Lines <= 0 {
			cfg.Lines = 3
		}
		if cfg.Radius <= 0 {
			cfg.Radius = uikit.RadiusSM
		}
	}
	s := &Skeleton{cfg: cfg}
	s.ExtendBaseWidget(s)
	return s
}

func (s *Skeleton) CreateRenderer() fyne.WidgetRenderer {
	if s.render == nil {
		r := &skeletonRenderer{owner: s}
		r.block = newRoundRect(color.Transparent, color.Transparent, 0, s.cfg.Radius)
		r.avatar = newRoundRect(color.Transparent, color.Transparent, 0, 20)
		r.title = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM)
		if s.cfg.Height <= 0 {
			for i := 0; i < s.cfg.Lines; i++ {
				r.lines = append(r.lines, newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM))
			}
		}
		s.render = r
		r.sync()
		r.Layout(s.MinSize())
	}
	return s.render
}

const (
	skeletonAvatarSize float32 = 40
	skeletonAvatarGap  float32 = 12
	skeletonTitleH     float32 = 16
	skeletonTitleGap   float32 = 12
	skeletonLineH      float32 = 12
	skeletonLineGap    float32 = 8
)

type skeletonRenderer struct {
	owner  *Skeleton
	block  *canvas.Rectangle
	avatar *canvas.Rectangle
	title  *canvas.Rectangle
	lines  []*canvas.Rectangle
}

func (r *skeletonRenderer) sync() {
	p := paletteOfWidget(r.owner)
	fill := p.Track
	for _, rect := range append([]*canvas.Rectangle{r.block, r.avatar, r.title}, r.lines...) {
		if rect == nil {
			continue
		}
		rect.FillColor = fill
		rect.StrokeColor = color.Transparent
		rect.Refresh()
	}
}

func (r *skeletonRenderer) contentWidth() float32 {
	w := r.owner.cfg.Width
	if r.owner.cfg.Height <= 0 && r.owner.cfg.Avatar {
		w -= skeletonAvatarSize + skeletonAvatarGap
	}
	if w < 40 {
		w = 40
	}
	return w
}

func (r *skeletonRenderer) articleHeight() float32 {
	inTitle := r.owner.cfg.ShowTitle
	inLines := len(r.lines)
	h := float32(0)
	if inTitle {
		h += skeletonTitleH + skeletonTitleGap
	}
	if inLines > 0 {
		h += float32(inLines)*skeletonLineH + float32(inLines-1)*skeletonLineGap
	}
	if r.owner.cfg.Avatar && h < skeletonAvatarSize {
		h = skeletonAvatarSize
	}
	return h
}

func (r *skeletonRenderer) Layout(size fyne.Size) {
	o := r.owner
	cfg := o.cfg
	if cfg.Height > 0 {
		r.block.Show()
		r.avatar.Hide()
		r.title.Hide()
		for _, l := range r.lines {
			l.Hide()
		}
		r.block.Resize(fyne.NewSize(size.Width, size.Height))
		r.block.Move(fyne.NewPos(0, 0))
		return
	}
	r.block.Hide()
	cw := r.contentWidth()
	contentX := float32(0)
	if cfg.Avatar {
		r.avatar.Show()
		r.avatar.Resize(fyne.NewSize(skeletonAvatarSize, skeletonAvatarSize))
		r.avatar.Move(fyne.NewPos(0, 0))
		contentX = skeletonAvatarSize + skeletonAvatarGap
	} else {
		r.avatar.Hide()
	}
	textH := float32(0)
	if cfg.ShowTitle {
		textH += skeletonTitleH + skeletonTitleGap
	}
	if len(r.lines) > 0 {
		textH += float32(len(r.lines))*skeletonLineH + float32(len(r.lines)-1)*skeletonLineGap
	}
	y := float32(0)
	if cfg.Avatar && textH < skeletonAvatarSize {
		y = (skeletonAvatarSize - textH) / 2
	}
	if cfg.ShowTitle {
		r.title.Show()
		r.title.Resize(fyne.NewSize(cw*0.45, skeletonTitleH))
		r.title.Move(fyne.NewPos(contentX, y))
		y += skeletonTitleH + skeletonTitleGap
	} else {
		r.title.Hide()
	}
	for i, l := range r.lines {
		l.Show()
		lw := cw
		if i == len(r.lines)-1 && len(r.lines) > 1 {
			lw = cw * 0.62
		}
		l.Resize(fyne.NewSize(lw, skeletonLineH))
		l.Move(fyne.NewPos(contentX, y))
		y += skeletonLineH + skeletonLineGap
	}
}

func (r *skeletonRenderer) MinSize() fyne.Size {
	cfg := r.owner.cfg
	if cfg.Height > 0 {
		return fyne.NewSize(cfg.Width, cfg.Height)
	}
	return fyne.NewSize(cfg.Width, r.articleHeight())
}

func (r *skeletonRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
}

func (r *skeletonRenderer) Objects() []fyne.CanvasObject {
	out := []fyne.CanvasObject{r.block, r.avatar, r.title}
	for _, l := range r.lines {
		out = append(out, l)
	}
	return out
}

func (r *skeletonRenderer) Destroy() {}
