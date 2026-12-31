package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// wrapLines 按最大宽度把字符串折成多行。
// 中文按字折行；连续的 ASCII 单词（含连字符、斜杠等内部符号）作为整体参与折行，
// 只有单词本身超过可用宽度时才拆开，避免出现 "AutoComp / lete" 这类断词。
func wrapLines(s string, fontSize float32, maxWidth float32) []string {
	if s == "" {
		return []string{""}
	}
	if maxWidth <= 0 {
		maxWidth = 320
	}
	var lines []string
	var cur, word []rune
	curW := float32(0)
	runeWidth := func(r rune) float32 {
		return fyne.MeasureText(string(r), fontSize, fyne.TextStyle{}).Width
	}
	flush := func() {
		for len(cur) > 0 && (cur[len(cur)-1] == ' ' || cur[len(cur)-1] == '\t') {
			cur = cur[:len(cur)-1]
		}
		lines = append(lines, string(cur))
		cur = cur[:0]
		curW = 0
	}
	flushWord := func() {
		if len(word) == 0 {
			return
		}
		ww := fyne.MeasureText(string(word), fontSize, fyne.TextStyle{}).Width
		switch {
		case curW+ww <= maxWidth:
			cur = append(cur, word...)
			curW += ww
		case ww <= maxWidth:
			if len(cur) > 0 {
				flush()
			}
			cur = append(cur, word...)
			curW = ww
		default:
			// 超长单词退化为按字符折行。
			for _, r := range word {
				rw := runeWidth(r)
				if curW+rw > maxWidth && len(cur) > 0 {
					flush()
				}
				cur = append(cur, r)
				curW += rw
			}
		}
		word = word[:0]
	}
	for _, r := range s {
		switch {
		case r == '\n':
			flushWord()
			flush()
		case r == ' ' || r == '\t':
			flushWord()
			rw := runeWidth(r)
			if len(cur) == 0 {
				continue
			}
			if curW+rw > maxWidth {
				flush()
			} else {
				cur = append(cur, r)
				curW += rw
			}
		case r >= '!' && r <= '~':
			word = append(word, r)
		default:
			flushWord()
			rw := runeWidth(r)
			if curW+rw > maxWidth && len(cur) > 0 {
				flush()
			}
			cur = append(cur, r)
			curW += rw
		}
	}
	flushWord()
	if len(cur) > 0 || len(lines) == 0 {
		flush()
	}
	return lines
}

// wrappedText 是固定最大宽度的多行文本，用于弹窗正文等需要自动换行的场景。
type wrappedText struct {
	widget.BaseWidget
	text     string
	size     float32
	maxWidth float32
	preset   TextPreset
}

func newWrappedText(text string, size, maxWidth float32, preset TextPreset) *wrappedText {
	if size <= 0 {
		size = uikit.FS13
	}
	w := &wrappedText{text: text, size: size, maxWidth: maxWidth, preset: preset}
	w.ExtendBaseWidget(w)
	return w
}

func (w *wrappedText) CreateRenderer() fyne.WidgetRenderer {
	r := &wrappedRenderer{owner: w}
	for _, line := range wrapLines(w.text, w.size, w.maxWidth) {
		t := textObj(line, w.size, color.Black, false)
		r.lines = append(r.lines, t)
	}
	r.sync()
	return r
}

type wrappedRenderer struct {
	owner *wrappedText
	lines []*canvas.Text
}

func lineHeight(size float32) float32 { return float32(int(size*1.3 + 5)) }

func (r *wrappedRenderer) sync() {
	p := paletteOfWidget(r.owner)
	var col color.Color = p.Text
	switch r.owner.preset {
	case TextSecondary:
		col = p.Text2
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

func (r *wrappedRenderer) Layout(size fyne.Size) {
	y := float32(0)
	lh := lineHeight(r.owner.size)
	for _, l := range r.lines {
		l.Resize(fyne.NewSize(size.Width, lh))
		l.Move(fyne.NewPos(0, y))
		y += lh
	}
}

func (r *wrappedRenderer) MinSize() fyne.Size {
	w := float32(0)
	for _, l := range r.lines {
		if lw := measure(l.Text, r.owner.size, false).Width; lw > w {
			w = lw
		}
	}
	return fyne.NewSize(w+2, float32(len(r.lines))*lineHeight(r.owner.size))
}

func (r *wrappedRenderer) Refresh() { r.sync() }

func (r *wrappedRenderer) Objects() []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, len(r.lines))
	for i, l := range r.lines {
		out[i] = l
	}
	return out
}

func (r *wrappedRenderer) Destroy() {}
