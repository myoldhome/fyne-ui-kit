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
}

func (t *richText) CreateRenderer() fyne.WidgetRenderer {
	r := &richTextRenderer{owner: t, txt: textObj(t.text, uikit.FS13, color.Black, false)}
	r.sync()
	return r
}

// SetText 更新文字。
func (t *richText) SetText(s string) {
	t.text = s
	t.Refresh()
}

type richTextRenderer struct {
	owner *richText
	txt   *canvas.Text
}

func (r *richTextRenderer) sync() {
	p := paletteOfWidget(r.owner)
	r.txt.Text = r.owner.text
	r.txt.TextSize = uikit.FS13
	switch r.owner.preset {
	case TextSecondary:
		r.txt.Color = p.Text2
	case TextSuccess:
		r.txt.Color = p.SuccessText
	case TextWarning:
		r.txt.Color = p.WarningText
	case TextDanger:
		r.txt.Color = p.ErrorText
	case TextDisabled:
		r.txt.Color = p.Text3
	default:
		r.txt.Color = p.Text
	}
	r.txt.Refresh()
}

func (r *richTextRenderer) Layout(size fyne.Size) {
	r.txt.Resize(fyne.NewSize(size.Width, r.MinSize().Height))
	r.txt.Move(fyne.NewPos(0, 0))
}

func (r *richTextRenderer) MinSize() fyne.Size {
	m := measure(r.owner.text, uikit.FS13, false)
	return fyne.NewSize(m.Width+2, m.Height+2)
}

func (r *richTextRenderer) Refresh() { r.sync() }
func (r *richTextRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.txt}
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
