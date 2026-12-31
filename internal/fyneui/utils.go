package fyneui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// tapIcon 是一个只有图标、可点击的小控件；用于清除按钮、弹窗关闭、标签关闭等。
type tapIcon struct {
	widget.BaseWidget
	icon   fyne.Resource
	name   IconName // 非空时按主题色动态渲染内置线性图标
	size   float32
	box    float32
	active bool // 为 false 时只保留占位，不绘制图标也不响应点击
	onTap  func()
	hover  bool
	render *tapIconRenderer
}

var (
	_ fyne.Tappable      = (*tapIcon)(nil)
	_ desktop.Hoverable  = (*tapIcon)(nil)
	_ desktop.Cursorable = (*tapIcon)(nil)
)

func newTapIcon(icon fyne.Resource, size float32, onTap func()) *tapIcon {
	t := &tapIcon{icon: icon, size: size, box: size + 8, active: true, onTap: onTap}
	t.ExtendBaseWidget(t)
	return t
}

// newTapIconName 用内置线性图标创建可点击图标，颜色在刷新时从当前主题解析。
func newTapIconName(name IconName, size float32, onTap func()) *tapIcon {
	t := &tapIcon{name: name, size: size, box: size + 8, active: true, onTap: onTap}
	t.ExtendBaseWidget(t)
	return t
}

// SetActive 控制图标是否显示并响应点击；隐藏时仍保留布局占位，避免 Entry 的
// ActionItem 在渲染器创建后增删导致图标无法出现。
func (t *tapIcon) SetActive(v bool) {
	if t.active == v {
		return
	}
	t.active = v
	if v == false {
		t.hover = false
	}
	t.Refresh()
}

func (t *tapIcon) CreateRenderer() fyne.WidgetRenderer {
	if t.render == nil {
		t.render = &tapIconRenderer{owner: t, img: canvas.NewImageFromResource(nil)}
		t.render.img.FillMode = canvas.ImageFillContain
		t.render.img.SetMinSize(fyne.NewSize(t.size, t.size))
		t.render.sync()
	}
	return t.render
}

func (t *tapIcon) Tapped(*fyne.PointEvent) {
	if t.active && t.onTap != nil {
		t.onTap()
	}
}

func (t *tapIcon) MouseIn(*desktop.MouseEvent)    { t.hover = true; t.Refresh() }
func (t *tapIcon) MouseMoved(*desktop.MouseEvent) {}
func (t *tapIcon) MouseOut()                      { t.hover = false; t.Refresh() }
func (t *tapIcon) Cursor() desktop.Cursor         { return desktop.PointerCursor }

type tapIconRenderer struct {
	owner *tapIcon
	img   *canvas.Image
}

func (r *tapIconRenderer) Layout(size fyne.Size) {
	s := r.owner.size
	r.img.Resize(fyne.NewSize(s, s))
	r.img.Move(fyne.NewPos((size.Width-s)/2, (size.Height-s)/2))
}

func (r *tapIconRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.owner.box, r.owner.box)
}

func (r *tapIconRenderer) sync() {
	o := r.owner
	if !o.active {
		// 仅把 Resource 置 nil 不够：Fyne 的 canvas.Image 会保留上次解码的 Image，
		// 刷新时仍会把旧像素画出来，必须同时清掉 Image。
		r.img.Resource = nil
		r.img.Image = nil
		r.img.Translucency = 0
		r.img.Refresh()
		return
	}
	if o.name != "" {
		p := paletteOfWidget(o)
		col := p.Text3
		if o.hover {
			col = p.Text
		}
		r.img.Resource = IconResource(o.name, col)
		r.img.Translucency = 0
		r.img.Refresh()
		return
	}
	r.img.Resource = o.icon
	if o.hover {
		r.img.Translucency = 0.35
	} else {
		r.img.Translucency = 0
	}
	r.img.Refresh()
}

func (r *tapIconRenderer) Refresh() { r.sync() }

func (r *tapIconRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.img} }
func (r *tapIconRenderer) Destroy()                     {}

// canvasForObject 安全地解析控件所在画布；应用或驱动尚未初始化时返回 nil。
func canvasForObject(o fyne.CanvasObject) fyne.Canvas {
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return nil
	}
	return app.Driver().CanvasForObject(o)
}

// popupAnchorPos 计算弹层相对触发控件的位置：默认向下展开，底部空间不足时向上翻转，
// 并在水平方向尽量不超出画布右边缘。
func popupAnchorPos(anchor fyne.CanvasObject, popupSize fyne.Size) fyne.Position {
	const gap float32 = 4
	ah := anchor.Size().Height
	fallback := fyne.NewPos(0, ah+gap)
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return fallback
	}
	c := app.Driver().CanvasForObject(anchor)
	if c == nil {
		return fallback
	}
	cs := c.Size()
	if cs.Width <= 0 || cs.Height <= 0 {
		return fallback
	}
	ap := app.Driver().AbsolutePositionForObject(anchor)
	return popupPosForAnchor(ap, anchor.Size(), cs, popupSize)
}

// popupPosForAnchor 按锚点（绝对坐标与尺寸）计算弹层相对锚点左上角的位置：
// 默认向下展开；下方放不下且上方放得下时翻转到上方；右侧超出时向左偏移但不越过画布左边缘。
func popupPosForAnchor(anchorAbs fyne.Position, anchorSize, canvasSize, popupSize fyne.Size) fyne.Position {
	const gap float32 = 4
	// 垂直：默认放在锚点下方
	y := anchorSize.Height + gap
	if anchorAbs.Y+anchorSize.Height+gap+popupSize.Height > canvasSize.Height-8 &&
		anchorAbs.Y-gap-popupSize.Height >= 8 {
		y = -popupSize.Height - gap
	}
	// 水平：右侧超出时向左偏移，但不越过画布左边缘
	x := float32(0)
	if anchorAbs.X+popupSize.Width > canvasSize.Width-8 {
		x = canvasSize.Width - 8 - popupSize.Width - anchorAbs.X
		if anchorAbs.X+x < 8 {
			x = 8 - anchorAbs.X
		}
	}
	return fyne.NewPos(x, y)
}

// wrapText 按最大宽度把文本折成多行；显式换行符保留，maxW<=0 时仅按换行拆分。
func wrapText(text string, size float32, bold bool, maxW float32) []string {
	if text == "" {
		return nil
	}
	paragraphs := splitLines(text)
	var out []string
	for _, para := range paragraphs {
		if maxW <= 0 || measure(para, size, bold).Width <= maxW {
			out = append(out, para)
			continue
		}
		runes := []rune(para)
		line := make([]rune, 0, len(runes))
		for _, r := range runes {
			candidate := string(append(append([]rune(nil), line...), r))
			if len(line) > 0 && measure(candidate, size, bold).Width > maxW {
				out = append(out, string(line))
				line = line[:0]
				line = append(line, r)
				continue
			}
			line = append(line, r)
		}
		if len(line) > 0 {
			out = append(out, string(line))
		}
	}
	return out
}

func splitLines(text string) []string {
	var out []string
	cur := make([]rune, 0, len(text))
	for _, r := range text {
		if r == '\n' {
			out = append(out, string(cur))
			cur = cur[:0]
			continue
		}
		cur = append(cur, r)
	}
	out = append(out, string(cur))
	return out
}
