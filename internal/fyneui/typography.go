package fyneui

import (
	"image/color"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func mustParseURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		return &url.URL{}
	}
	return u
}

// TextPreset 是 Typography 的语义样式。
type TextPreset int

const (
	TextDefault TextPreset = iota
	TextSecondary
	TextSuccess
	TextWarning
	TextDanger
	TextDisabled
)

// Title 创建分级标题（level 1..5，对应字号 24/20/16/15/14，粗体）。
func Title(s string, level int) fyne.CanvasObject {
	size := uikit.FS14
	switch level {
	case 1:
		size = uikit.FS24
	case 2:
		size = uikit.FS20
	case 3:
		size = uikit.FS16
	case 4:
		size = uikit.FS15
	}
	// 使用绑定当前主题色的自定义绘制，保证深浅色一致。
	t := &titleWidget{text: s, size: size}
	t.ExtendBaseWidget(t)
	return t
}

type titleWidget struct {
	widget.BaseWidget
	text string
	size float32
}

func (t *titleWidget) CreateRenderer() fyne.WidgetRenderer {
	r := &titleRenderer{owner: t, txt: textObj(t.text, t.size, color.Black, true)}
	r.sync()
	return r
}

func (t *titleWidget) MinSize() fyne.Size { return t.BaseWidget.MinSize() }

type titleRenderer struct {
	owner *titleWidget
	txt   *canvas.Text
}

func (r *titleRenderer) sync() {
	p := paletteOfWidget(r.owner)
	r.txt.Text = r.owner.text
	r.txt.TextSize = r.owner.size
	r.txt.Color = p.Text
	r.txt.Refresh()
}

func (r *titleRenderer) Layout(size fyne.Size) {
	ms := r.MinSize()
	r.txt.Resize(fyne.NewSize(size.Width, ms.Height))
	r.txt.Move(fyne.NewPos(0, 0))
}

func (r *titleRenderer) MinSize() fyne.Size {
	m := measure(r.owner.text, r.owner.size, true)
	return fyne.NewSize(m.Width+2, r.owner.size*1.5)
}

func (r *titleRenderer) Refresh() { r.sync() }
func (r *titleRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.txt}
}
func (r *titleRenderer) Destroy() {}

// Text 创建一段带语义色的正文。
func Text(s string, preset TextPreset) fyne.CanvasObject {
	t := &richText{text: s, preset: preset}
	t.ExtendBaseWidget(t)
	return t
}

type richText struct {
	widget.BaseWidget
	text   string
	preset TextPreset
	render *richTextRenderer
}

func (t *richText) CreateRenderer() fyne.WidgetRenderer {
	r := &richTextRenderer{owner: t, width: -1}
	r.sync()
	t.render = r
	return r
}

// SetText 更新文字。
func (t *richText) SetText(s string) {
	t.text = s
	t.Refresh()
}

// MinSize 返回单行自然尺寸；受限宽度下的换行高度由 minHeightForWidth 与布局器协作计算。
func (t *richText) MinSize() fyne.Size {
	lines := wrapLines(t.text, uikit.FS13, 1e9)
	w := float32(0)
	for _, line := range lines {
		if lw := measure(line, uikit.FS13, false).Width; lw > w {
			w = lw
		}
	}
	return fyne.NewSize(w+2, richTextHeight(len(lines)))
}

func richTextHeight(n int) float32 {
	if n < 1 {
		n = 1
	}
	lineH := measure("中", uikit.FS13, false).Height + 2
	if n == 1 {
		return lineH
	}
	return lineH + float32(n-1)*lineHeight(uikit.FS13)
}

func (t *richText) minHeightForWidth(width float32) float32 {
	if width <= 0 {
		return t.MinSize().Height
	}
	return richTextHeight(len(wrapLines(t.text, uikit.FS13, width)))
}

type richTextRenderer struct {
	owner *richText
	lines []*canvas.Text
	width float32
}

func (r *richTextRenderer) sync() {
	p := paletteOfWidget(r.owner)
	var col color.Color = p.Text
	switch r.owner.preset {
	case TextSecondary:
		col = p.Text2
	case TextSuccess:
		col = p.SuccessText
	case TextWarning:
		col = p.WarningText
	case TextDanger:
		col = p.ErrorText
	case TextDisabled:
		col = p.Text3
	}
	for _, l := range r.lines {
		l.Color = col
		l.Refresh()
	}
}

func (r *richTextRenderer) ensureLines(width float32) {
	if width < 1 {
		width = 1
	}
	if r.width == width && len(r.lines) > 0 {
		return
	}
	r.width = width
	wrapped := wrapLines(r.owner.text, uikit.FS13, width)
	for len(r.lines) < len(wrapped) {
		r.lines = append(r.lines, textObj("", uikit.FS13, color.Black, false))
	}
	r.lines = r.lines[:len(wrapped)]
	for i, line := range wrapped {
		r.lines[i].Text = line
		r.lines[i].TextSize = uikit.FS13
	}
	r.sync()
}

func (r *richTextRenderer) Layout(size fyne.Size) {
	r.ensureLines(size.Width)
	lineH := measure("中", uikit.FS13, false).Height + 2
	stride := lineH
	if len(r.lines) > 1 {
		stride = lineHeight(uikit.FS13)
	}
	for i, l := range r.lines {
		l.Resize(fyne.NewSize(size.Width, lineH))
		l.Move(fyne.NewPos(0, float32(i)*stride))
	}
}

func (r *richTextRenderer) MinSize() fyne.Size {
	return r.owner.MinSize()
}

func (r *richTextRenderer) Refresh() {
	if r.owner.render == r && r.width >= 0 {
		// 文本或主题变化时按当前宽度重新折行并刷新颜色。
		cur := r.width
		r.width = -1
		r.ensureLines(cur)
	}
	r.sync()
}

func (r *richTextRenderer) Objects() []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, len(r.lines))
	for i, l := range r.lines {
		out[i] = l
	}
	return out
}
func (r *richTextRenderer) Destroy() {}

// Paragraph 创建自动换行的段落。
func Paragraph(s string) *widget.Label {
	l := widget.NewLabel(s)
	l.Wrapping = fyne.TextWrapWord
	return l
}

// Link 创建跳转链接（系统浏览器打开）。
func Link(s, url string) *widget.Hyperlink {
	return widget.NewHyperlink(s, mustParseURL(url))
}

// ActionLink 创建点击式链接（不跳转，执行回调）。
func ActionLink(s string, onTap func()) *Button {
	return NewButton(ButtonConfig{Text: s, Type: ButtonLink, OnTapped: onTap})
}

// Code 创建等宽代码文本块。
func Code(s string) fyne.CanvasObject {
	code := &codeBlock{text: s}
	code.ExtendBaseWidget(code)
	return code
}

type codeBlock struct {
	widget.BaseWidget
	text string
}

func (c *codeBlock) CreateRenderer() fyne.WidgetRenderer {
	r := &codeRenderer{owner: c}
	r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)
	r.txt = textObj(c.text, uikit.FS12, color.Black, false)
	r.txt.TextStyle = fyne.TextStyle{Monospace: true}
	r.sync()
	return r
}

type codeRenderer struct {
	owner *codeBlock
	bg    *canvas.Rectangle
	txt   *canvas.Text
}

func (r *codeRenderer) sync() {
	p := paletteOfWidget(r.owner)
	r.bg.FillColor = p.Surface1
	r.bg.StrokeColor = p.Border
	r.bg.StrokeWidth = 1
	r.bg.Refresh()
	r.txt.Text = r.owner.text
	r.txt.Color = p.TextCode
	r.txt.Refresh()
}

func (r *codeRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	pad := uikit.Spacing3
	r.txt.Resize(fyne.NewSize(size.Width-pad*2, size.Height-pad*2))
	r.txt.Move(fyne.NewPos(pad, pad))
}

func (r *codeRenderer) MinSize() fyne.Size {
	m := measure(r.owner.text, uikit.FS12, false)
	return fyne.NewSize(m.Width+uikit.Spacing3*2+4, m.Height+uikit.Spacing3*2)
}

func (r *codeRenderer) Refresh() { r.sync() }
func (r *codeRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.txt}
}
func (r *codeRenderer) Destroy() {}
