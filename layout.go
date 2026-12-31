package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// gapLayout 是按固定间距排布的水平或垂直布局。
type gapLayout struct {
	vertical bool
	gap      float32
}

// widthHeightAware 由需要按可用宽度折行的控件实现（如正文 Text、Card）。
type widthHeightAware interface {
	minHeightForWidth(width float32) float32
}

// widthHeightLayout 由能按给定宽度计算容器高度的布局实现。
type widthHeightLayout interface {
	HeightForWidth(objs []fyne.CanvasObject, width float32) float32
}

// HeightForWidth 按给定宽度计算对象所需高度，使自动换行文本在受限宽度下获得正确行高。
// 无法感知宽度的对象回退到 MinSize().Height。
func HeightForWidth(obj fyne.CanvasObject, width float32) float32 {
	if obj == nil || !obj.Visible() {
		return 0
	}
	if w, ok := obj.(widthHeightAware); ok {
		return w.minHeightForWidth(width)
	}
	if c, ok := obj.(*fyne.Container); ok {
		if l, ok := c.Layout.(widthHeightLayout); ok {
			return l.HeightForWidth(c.Objects, width)
		}
	}
	return obj.MinSize().Height
}

func (g gapLayout) HeightForWidth(objs []fyne.CanvasObject, width float32) float32 {
	if len(objs) == 0 {
		return 0
	}
	if !g.vertical {
		h := float32(0)
		for _, o := range objs {
			if !o.Visible() {
				continue
			}
			if oh := o.MinSize().Height; oh > h {
				h = oh
			}
		}
		return h
	}
	h := float32(0)
	n := 0
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		if n > 0 {
			h += g.gap
		}
		h += HeightForWidth(o, width)
		n++
	}
	return h
}

func (g gapLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	if g.vertical {
		y := float32(0)
		for _, o := range objs {
			if !o.Visible() {
				continue
			}
			h := HeightForWidth(o, size.Width)
			o.Resize(fyne.NewSize(size.Width, h))
			o.Move(fyne.NewPos(0, y))
			y += h + g.gap
		}
		return
	}
	total := float32(0)
	for i, o := range objs {
		if !o.Visible() {
			continue
		}
		if i > 0 {
			total += g.gap
		}
		total += o.MinSize().Width
	}
	x := float32(0)
	for i, o := range objs {
		if !o.Visible() {
			continue
		}
		if i > 0 {
			x += g.gap
		}
		ms := o.MinSize()
		o.Resize(fyne.NewSize(ms.Width, ms.Height))
		o.Move(fyne.NewPos(x, (size.Height-ms.Height)/2))
		x += ms.Width
	}
	_ = total
}

func (g gapLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.Size{}
	}
	if g.vertical {
		w, h := float32(0), float32(0)
		n := 0
		for _, o := range objs {
			if !o.Visible() {
				continue
			}
			ms := o.MinSize()
			if ms.Width > w {
				w = ms.Width
			}
			h += ms.Height
			n++
		}
		if n > 1 {
			h += g.gap * float32(n-1)
		}
		return fyne.NewSize(w, h)
	}
	w, h := float32(0), float32(0)
	n := 0
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		ms := o.MinSize()
		w += ms.Width
		if ms.Height > h {
			h = ms.Height
		}
		n++
	}
	if n > 1 {
		w += g.gap * float32(n-1)
	}
	return fyne.NewSize(w, h)
}

// Row 把子元素按固定间距水平排列（垂直居中）。
func Row(gap float32, items ...fyne.CanvasObject) *fyne.Container {
	return container.New(gapLayout{vertical: false, gap: gap}, items...)
}

// Col 把子元素按固定间距垂直排列（子元素撑满宽度）。
func Col(gap float32, items ...fyne.CanvasObject) *fyne.Container {
	return container.New(gapLayout{vertical: true, gap: gap}, items...)
}

// Space 创建一个高度为 h 的垂直间距占位。
func Space(h float32) fyne.CanvasObject {
	sp := canvas.NewRectangle(color.Transparent)
	sp.SetMinSize(fyne.NewSize(1, h))
	return sp
}

// HSpace 创建一个宽度为 w 的水平占位，可用于把后续元素推到右侧。
func HSpace(w float32) fyne.CanvasObject {
	sp := canvas.NewRectangle(color.Transparent)
	sp.SetMinSize(fyne.NewSize(w, 1))
	return sp
}

// Divider 创建一条 1px 分割线（颜色取 --border）。
func Divider() fyne.CanvasObject {
	d := &dividerWidget{}
	d.ExtendBaseWidget(d)
	return d
}

// DividerText 创建带文字的分割线，如「—— 或者 ——」。
func DividerText(s string) fyne.CanvasObject {
	d := &dividerTextWidget{text: s}
	d.ExtendBaseWidget(d)
	return d
}

type dividerTextWidget struct {
	widget.BaseWidget
	text string
}

func (d *dividerTextWidget) CreateRenderer() fyne.WidgetRenderer {
	r := &dividerTextRenderer{owner: d,
		left:  canvas.NewRectangle(color.Gray{0x80}),
		right: canvas.NewRectangle(color.Gray{0x80}),
		txt:   textObj(d.text, uikit.FS12, color.Black, false),
	}
	r.sync()
	return r
}

type dividerTextRenderer struct {
	owner       *dividerTextWidget
	left, right *canvas.Rectangle
	txt         *canvas.Text
}

func (r *dividerTextRenderer) sync() {
	p := paletteOfWidget(r.owner)
	r.left.FillColor = p.Border
	r.right.FillColor = p.Border
	r.txt.Text = r.owner.text
	r.txt.Color = p.Text3
	r.left.Refresh()
	r.right.Refresh()
	r.txt.Refresh()
}

func (r *dividerTextRenderer) Layout(size fyne.Size) {
	tw := measure(r.owner.text, uikit.FS12, false).Width
	cy := (size.Height - 1) / 2
	x := (size.Width - tw) / 2
	gap := uikit.Spacing3
	r.left.Resize(fyne.NewSize(x-gap, 1))
	r.left.Move(fyne.NewPos(0, cy))
	r.right.Resize(fyne.NewSize(x-gap, 1))
	r.right.Move(fyne.NewPos(size.Width-x+gap, cy))
	r.txt.Resize(fyne.NewSize(tw+2, size.Height))
	r.txt.Move(fyne.NewPos(x, 0))
}

func (r *dividerTextRenderer) MinSize() fyne.Size {
	m := measure(r.owner.text, uikit.FS12, false)
	return fyne.NewSize(m.Width+uikit.Spacing6*2, m.Height)
}

func (r *dividerTextRenderer) Refresh() { r.sync() }
func (r *dividerTextRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.left, r.right, r.txt}
}
func (r *dividerTextRenderer) Destroy() {}

type dividerWidget struct {
	widget.BaseWidget
}

func (d *dividerWidget) CreateRenderer() fyne.WidgetRenderer {
	r := &dividerRenderer{owner: d, line: canvas.NewRectangle(color.Gray{0x80})}
	r.sync()
	return r
}

type dividerRenderer struct {
	owner *dividerWidget
	line  *canvas.Rectangle
}

func (r *dividerRenderer) sync() {
	p := paletteOfWidget(r.owner)
	r.line.FillColor = p.Border
	r.line.StrokeColor = color.Transparent
	r.line.Refresh()
}

func (r *dividerRenderer) Layout(size fyne.Size) {
	r.line.Resize(fyne.NewSize(size.Width, 1))
	r.line.Move(fyne.NewPos(0, (size.Height-1)/2))
}

func (r *dividerRenderer) MinSize() fyne.Size { return fyne.NewSize(8, 1) }
func (r *dividerRenderer) Refresh()           { r.sync() }
func (r *dividerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.line}
}
func (r *dividerRenderer) Destroy() {}

// gridLayout 是带固定间距的等宽栅格。
type gridLayout struct {
	cols int
	gap  float32
}

func (g gridLayout) rows(objs []fyne.CanvasObject) int {
	if g.cols <= 0 || len(objs) == 0 {
		return 0
	}
	return (len(objs) + g.cols - 1) / g.cols
}

func (g gridLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if g.cols <= 0 || len(objs) == 0 {
		return
	}
	cellW := (size.Width - g.gap*float32(g.cols-1)) / float32(g.cols)
	y := float32(0)
	for start := 0; start < len(objs); start += g.cols {
		end := start + g.cols
		if end > len(objs) {
			end = len(objs)
		}
		rowH := float32(0)
		for i := start; i < end; i++ {
			if h := HeightForWidth(objs[i], cellW); h > rowH {
				rowH = h
			}
		}
		for i := start; i < end; i++ {
			col := i - start
			objs[i].Resize(fyne.NewSize(cellW, rowH))
			objs[i].Move(fyne.NewPos(float32(col)*(cellW+g.gap), y))
		}
		y += rowH + g.gap
	}
}

func (g gridLayout) HeightForWidth(objs []fyne.CanvasObject, width float32) float32 {
	if g.cols <= 0 || len(objs) == 0 {
		return 0
	}
	cellW := (width - g.gap*float32(g.cols-1)) / float32(g.cols)
	if cellW < 0 {
		cellW = 0
	}
	totalH := float32(0)
	for start := 0; start < len(objs); start += g.cols {
		end := start + g.cols
		if end > len(objs) {
			end = len(objs)
		}
		rowH := float32(0)
		for i := start; i < end; i++ {
			if h := HeightForWidth(objs[i], cellW); h > rowH {
				rowH = h
			}
		}
		totalH += rowH
		if end < len(objs) {
			totalH += g.gap
		}
	}
	return totalH
}

func (g gridLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if g.cols <= 0 || len(objs) == 0 {
		return fyne.Size{}
	}
	cellW, totalH := float32(0), float32(0)
	rows := g.rows(objs)
	for r := 0; r < rows; r++ {
		rowH := float32(0)
		for c := 0; c < g.cols; c++ {
			i := r*g.cols + c
			if i >= len(objs) {
				break
			}
			ms := objs[i].MinSize()
			if ms.Width > cellW {
				cellW = ms.Width
			}
			if ms.Height > rowH {
				rowH = ms.Height
			}
		}
		totalH += rowH
	}
	if rows > 1 {
		totalH += g.gap * float32(rows-1)
	}
	return fyne.NewSize(cellW*float32(g.cols)+g.gap*float32(g.cols-1), totalH)
}

// Grid 创建等宽 cols 列的栅格布局。
func Grid(cols int, gap float32, items ...fyne.CanvasObject) *fyne.Container {
	return container.New(gridLayout{cols: cols, gap: gap}, items...)
}
