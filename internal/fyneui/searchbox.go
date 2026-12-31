package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// SearchBoxConfig 是搜索框配置（Reims 的 .search-box：圆角描边 + 前置放大镜）。
type SearchBoxConfig struct {
	Placeholder string
	Text        string
	Width       float32 // 默认 240
	Height      float32 // 默认 30
	OnChanged   func(string)
	OnSubmitted func(string)
}

// SearchBox 是带前置放大镜的搜索输入框。
type SearchBox struct {
	widget.BaseWidget
	cfg     SearchBoxConfig
	entry   *widget.Entry
	body    fyne.CanvasObject
	focused bool
	render  *searchBoxRenderer
}

// NewSearchBox 创建搜索框。
func NewSearchBox(cfg SearchBoxConfig) *SearchBox {
	if cfg.Width <= 0 {
		cfg.Width = 240
	}
	if cfg.Height <= 0 {
		cfg.Height = 30
	}
	s := &SearchBox{cfg: cfg}
	s.entry = widget.NewEntry()
	s.body = wrapBareEntry(s.entry)
	s.entry.SetPlaceHolder(cfg.Placeholder)
	if cfg.Text != "" {
		s.entry.SetText(cfg.Text)
	}
	s.entry.OnChanged = func(v string) {
		s.Refresh()
		if s.cfg.OnChanged != nil {
			s.cfg.OnChanged(v)
		}
	}
	s.entry.OnSubmitted = func(v string) {
		if s.cfg.OnSubmitted != nil {
			s.cfg.OnSubmitted(v)
		}
	}
	s.entry.OnCursorChanged = func() {
		watchEntryFocus(s, s.entry, &s.focused)
	}
	s.ExtendBaseWidget(s)
	return s
}

// Text 返回当前搜索文字。
func (s *SearchBox) Text() string { return s.entry.Text }

// SetText 设置搜索文字（不触发 OnChanged）。
func (s *SearchBox) SetText(v string) {
	s.entry.SetText(v)
	s.Refresh()
}

// Entry 返回内部输入框，便于设置焦点。
func (s *SearchBox) Entry() *widget.Entry { return s.entry }

// Focus 把键盘焦点移到搜索输入框。
func (s *SearchBox) Focus() {
	if s.entry == nil {
		return
	}
	if app := fyne.CurrentApp(); app != nil && app.Driver() != nil {
		if c := app.Driver().CanvasForObject(s); c != nil {
			c.Focus(s.entry)
		}
	}
}

func (s *SearchBox) CreateRenderer() fyne.WidgetRenderer {
	if s.render == nil {
		r := &searchBoxRenderer{owner: s}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
		r.icon = canvas.NewImageFromResource(nil)
		r.icon.FillMode = canvas.ImageFillContain
		s.render = r
		r.sync()
	}
	return s.render
}

type searchBoxRenderer struct {
	owner *SearchBox
	bg    *canvas.Rectangle
	icon  *canvas.Image
}

func (r *searchBoxRenderer) sync() {
	o := r.owner
	p := paletteOfWidget(o)
	fill := p.InputBg
	stroke := p.BorderStrong
	sw := float32(1)
	o.focused = entryFocused(o, o.entry)
	if o.focused {
		stroke = p.Accent
		sw = 1.5
	}
	r.bg.FillColor = fill
	r.bg.StrokeColor = stroke
	r.bg.StrokeWidth = sw
	r.bg.CornerRadius = uikit.RadiusMD
	r.icon.Resource = IconResource(IconSearch, p.Text3)
	r.bg.Refresh()
	r.icon.Refresh()
}

func (r *searchBoxRenderer) Layout(size fyne.Size) {
	o := r.owner
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	const iconSize float32 = 14
	r.icon.Resize(fyne.NewSize(iconSize, iconSize))
	r.icon.Move(fyne.NewPos(10, (size.Height-iconSize)/2))
	// Entry 内部自带约 4px 文本缩进，这里左侧让出图标与间距。
	// 单行 Entry 的文本从内容区顶部开始绘制，因此保持自然高度并在搜索框内垂直居中，
	// 既不会因高度不足出现内部滚动条，也不会在 32px 等较高规格中文字偏上。
	ex := float32(10 + iconSize + 7 - 4)
	bh := o.entry.MinSize().Height
	if bh > size.Height {
		bh = size.Height
	}
	o.body.Resize(fyne.NewSize(size.Width-ex-8, bh))
	o.body.Move(fyne.NewPos(ex, (size.Height-bh)/2))
}

func (r *searchBoxRenderer) MinSize() fyne.Size {
	o := r.owner
	h := o.cfg.Height
	if eh := o.entry.MinSize().Height; eh > h {
		h = eh
	}
	return fyne.NewSize(o.cfg.Width, h)
}

func (r *searchBoxRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
	r.owner.entry.Refresh()
	r.owner.body.Refresh()
}

func (r *searchBoxRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.icon, r.owner.body}
}
func (r *searchBoxRenderer) Destroy() {}
