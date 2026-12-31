package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// EmptyConfig 是空状态配置。
type EmptyConfig struct {
	Text   string // 主文案，默认「暂无数据」
	Detail string // 辅助说明，可空
}

// Empty 是空状态占位（对应 Ant Design Empty）。
type Empty struct {
	widget.BaseWidget
	cfg       EmptyConfig
	textSet   bool
	render    *emptyRenderer
	localeSub *localeSubscription
}

// NewEmpty 创建空状态。Text 为空时使用当前 locale 的 empty.default 文案。
func NewEmpty(cfg EmptyConfig) *Empty {
	textSet := cfg.Text != ""
	if !textSet {
		cfg.Text = LocaleText(LocaleKeyEmptyDefault)
	}
	e := &Empty{cfg: cfg, textSet: textSet}
	e.ExtendBaseWidget(e)
	return e
}

// SetText 更新空状态主文案。
func (e *Empty) SetText(text string) {
	e.textSet = text != ""
	e.cfg.Text = text
	e.apply()
	if e.render != nil {
		e.render.title.Text = text
		e.render.title.Refresh()
		e.Refresh()
	}
}

// SetDetail 更新空状态辅助说明。
func (e *Empty) SetDetail(detail string) {
	e.cfg.Detail = detail
	e.Refresh()
}

// Text 返回当前主文案。
func (e *Empty) Text() string { return e.cfg.Text }

func (e *Empty) CreateRenderer() fyne.WidgetRenderer {
	if e.render == nil {
		if !e.textSet {
			e.cfg.Text = LocaleText(LocaleKeyEmptyDefault)
		}
		r := &emptyRenderer{owner: e}
		r.mark = canvas.NewImageFromResource(nil)
		r.mark.FillMode = canvas.ImageFillContain
		r.title = textObj(e.cfg.Text, uikit.FS13, color.Black, false)
		r.title.Alignment = fyne.TextAlignCenter
		r.detail = textObj(e.cfg.Detail, uikit.FS12, color.Black, false)
		r.detail.Alignment = fyne.TextAlignCenter
		e.render = r
		e.apply()
		e.localeSub = subscribeLocaleChange(func() {
			if e.textSet {
				return
			}
			e.cfg.Text = LocaleText(LocaleKeyEmptyDefault)
			if e.render != nil {
				e.render.title.Text = e.cfg.Text
				e.render.title.Refresh()
			}
		})
	}
	return e.render
}

func (e *Empty) apply() {
	r := e.render
	if r == nil {
		return
	}
	p := paletteOfWidget(e)
	r.mark.Resource = IconResource(IconInbox, withAlpha(p.Text3, 0.6))
	r.title.Color = p.Text2
	r.detail.Color = p.Text3
	r.mark.Refresh()
	r.title.Refresh()
	r.detail.Refresh()
}

type emptyRenderer struct {
	owner         *Empty
	mark          *canvas.Image
	title, detail *canvas.Text
}

func (r *emptyRenderer) Layout(size fyne.Size) {
	cy := size.Height / 2
	total := float32(44 + 18)
	if r.owner.cfg.Detail != "" {
		total += 18
	}
	y := cy - total/2
	r.mark.Resize(fyne.NewSize(32, 32))
	r.mark.Move(fyne.NewPos((size.Width-32)/2, y+3))
	y += 44
	r.title.Resize(fyne.NewSize(size.Width, 18))
	r.title.Move(fyne.NewPos(0, y))
	y += 18
	if r.owner.cfg.Detail != "" {
		r.detail.Resize(fyne.NewSize(size.Width, 18))
		r.detail.Move(fyne.NewPos(0, y))
	}
}

func (r *emptyRenderer) MinSize() fyne.Size {
	h := float32(44 + 18)
	if r.owner.cfg.Detail != "" {
		h += 18
	}
	return fyne.NewSize(180, h+24)
}

func (r *emptyRenderer) Refresh() {
	r.owner.apply()
	r.mark.Refresh()
	r.title.Refresh()
	r.detail.Refresh()
}

func (r *emptyRenderer) Objects() []fyne.CanvasObject {
	if r.owner.cfg.Detail == "" {
		return []fyne.CanvasObject{r.mark, r.title}
	}
	return []fyne.CanvasObject{r.mark, r.title, r.detail}
}

func (r *emptyRenderer) Destroy() {
	if r.owner != nil && r.owner.localeSub != nil {
		r.owner.localeSub.stop()
		r.owner.localeSub = nil
	}
}
