package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// ResultConfig 是结果页配置（对应 Ant Design Result）。
type ResultConfig struct {
	Status   Status // 默认 StatusInfo
	Title    string
	SubTitle string
	Extra    fyne.CanvasObject // 操作区（通常是一排按钮）
	Children fyne.CanvasObject // 底部附加内容（如说明卡片）
}

// Result 是结果反馈页，居中展示状态图标、标题、说明与操作区。
type Result struct {
	widget.BaseWidget
	cfg    ResultConfig
	render *resultRenderer
}

// NewResult 创建结果页。
func NewResult(cfg ResultConfig) *Result {
	r := &Result{cfg: cfg}
	r.ExtendBaseWidget(r)
	return r
}

func resultIconName(s Status) IconName {
	switch s {
	case StatusSuccess:
		return IconCheckCircle
	case StatusError:
		return IconXCircle
	case StatusWarning:
		return IconAlert
	}
	return IconInfo
}

func resultColors(p uikit.Token, s Status) (soft, fg color.Color) {
	switch s {
	case StatusSuccess:
		return p.SuccessSoft, p.Success
	case StatusError:
		return p.ErrorSoft, p.Error
	case StatusWarning:
		return p.WarningSoft, p.Warning
	}
	return p.AccentSoft, p.Accent
}

type resultRenderer struct {
	owner     *Result
	logo      *canvas.Rectangle
	icon      *canvas.Image
	title     *canvas.Text
	subLines  []*canvas.Text
	subText   string
	lastWidth float32
}

func (r *Result) CreateRenderer() fyne.WidgetRenderer {
	rr := &resultRenderer{owner: r}
	rr.logo = newRoundRect(color.Transparent, color.Transparent, 0, 36)
	rr.icon = canvas.NewImageFromResource(nil)
	rr.icon.FillMode = canvas.ImageFillContain
	rr.title = textObj(r.cfg.Title, uikit.FS20, color.Black, true)
	rr.title.Alignment = fyne.TextAlignCenter
	if r.cfg.SubTitle != "" {
		rr.subText = r.cfg.SubTitle
		rr.subLines = rr.buildSubLines(uikit.FS13, 420)
	}
	r.render = rr
	rr.sync()
	return rr
}

func (rr *resultRenderer) buildSubLines(size, maxW float32) []*canvas.Text {
	lines := wrapText(rr.subText, size, false, maxW)
	out := make([]*canvas.Text, 0, len(lines))
	for _, ln := range lines {
		t := textObj(ln, size, color.Black, false)
		t.Alignment = fyne.TextAlignCenter
		out = append(out, t)
	}
	return out
}

func (rr *resultRenderer) sync() {
	p := paletteOfWidget(rr.owner)
	soft, fg := resultColors(p, rr.owner.cfg.Status)
	rr.logo.FillColor = soft
	rr.logo.Refresh()
	rr.icon.Resource = IconResource(resultIconName(rr.owner.cfg.Status), fg)
	rr.icon.Refresh()
	rr.title.Color = p.Text
	rr.title.Refresh()
	for _, t := range rr.subLines {
		t.Color = p.Text2
		t.Refresh()
	}
}

func (r *Result) Refresh() {
	if r.render == nil {
		return
	}
	r.render.sync()
	if r.cfg.Extra != nil {
		r.cfg.Extra.Refresh()
	}
	if r.cfg.Children != nil {
		r.cfg.Children.Refresh()
	}
}

func (r *resultRenderer) Layout(size fyne.Size) {
	res := r.owner
	r.lastWidth = size.Width
	cx := size.Width / 2
	y := float32(0)
	const logoSize float32 = 72
	r.logo.Resize(fyne.NewSize(logoSize, logoSize))
	r.logo.Move(fyne.NewPos(cx-logoSize/2, y))
	r.icon.Resize(fyne.NewSize(36, 36))
	r.icon.Move(fyne.NewPos(cx-18, y+18))
	y += logoSize + 20
	if r.title.Text != "" {
		th := measure(r.title.Text, uikit.FS20, true).Height
		r.title.Resize(fyne.NewSize(size.Width, th))
		r.title.Move(fyne.NewPos(0, y))
		y += th + 10
	}
	if len(r.subLines) > 0 {
		lh := measure("中", uikit.FS13, false).Height
		for _, t := range r.subLines {
			t.Resize(fyne.NewSize(size.Width, lh))
			t.Move(fyne.NewPos(0, y))
			y += lh
		}
		y += 6
	}
	if res.cfg.Extra != nil {
		ex := res.cfg.Extra
		ms := ex.MinSize()
		if ms.Width > size.Width {
			ms.Width = size.Width
		}
		y += 12
		ex.Resize(ms)
		ex.Move(fyne.NewPos(cx-ms.Width/2, y))
		y += ms.Height
	}
	if res.cfg.Children != nil {
		ch := res.cfg.Children
		ms := ch.MinSize()
		if ms.Width > size.Width {
			ms.Width = size.Width
		}
		y += 20
		ch.Resize(ms)
		ch.Move(fyne.NewPos(cx-ms.Width/2, y))
		y += ms.Height
	}
}

func (r *resultRenderer) MinSize() fyne.Size {
	res := r.owner
	h := float32(72 + 20)
	if r.title.Text != "" {
		h += measure(r.title.Text, uikit.FS20, true).Height + 10
	}
	if len(r.subLines) > 0 {
		h += measure("中", uikit.FS13, false).Height * float32(len(r.subLines))
		h += 6
	}
	if res.cfg.Extra != nil {
		h += 12 + res.cfg.Extra.MinSize().Height
	}
	if res.cfg.Children != nil {
		h += 20 + res.cfg.Children.MinSize().Height
	}
	return fyne.NewSize(480, h)
}

func (r *resultRenderer) Refresh() {
	res := r.owner
	p := paletteOfWidget(res)
	// 宽度变化后重新折行
	if res.cfg.SubTitle != "" {
		maxW := r.lastWidth - 40
		if maxW <= 0 || maxW > 420 {
			maxW = 420
		}
		r.subLines = r.buildSubLines(uikit.FS13, maxW)
		for _, t := range r.subLines {
			t.Color = p.Text2
		}
	}
	r.sync()
	r.Layout(res.Size())
}

func (r *resultRenderer) Objects() []fyne.CanvasObject {
	res := r.owner
	objs := []fyne.CanvasObject{r.logo, r.icon, r.title}
	for _, t := range r.subLines {
		objs = append(objs, t)
	}
	if res.cfg.Extra != nil {
		objs = append(objs, res.cfg.Extra)
	}
	if res.cfg.Children != nil {
		objs = append(objs, res.cfg.Children)
	}
	return objs
}

func (r *resultRenderer) Destroy() {}
