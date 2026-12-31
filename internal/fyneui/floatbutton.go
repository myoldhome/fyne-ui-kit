package fyneui

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// FloatButtonType 对应 Ant Design FloatButton 的视觉类型。
type FloatButtonType int

const (
	FloatPrimary FloatButtonType = iota
	FloatDefault
)

// FloatButtonConfig 是悬浮按钮配置。Text 为空时为圆形按钮，否则为胶囊按钮。
type FloatButtonConfig struct {
	Icon     IconName // 默认 IconPlus
	Text     string
	Type     FloatButtonType
	Size     float32 // 高度/圆形直径，默认 44
	Badge    string  // 右上角角标文字；配合 Dot 使用圆点
	Dot      bool    // 仅显示红点
	Disabled bool
	OnTapped func()
}

// FloatButton 是悬浮操作按钮（对应 Ant Design FloatButton）：系统蓝主按钮或中性默认按钮。
type FloatButton struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    FloatButtonConfig
	hover  bool
	down   bool
	render *floatButtonRenderer
}

var (
	_ fyne.Tappable      = (*FloatButton)(nil)
	_ desktop.Hoverable  = (*FloatButton)(nil)
	_ desktop.Cursorable = (*FloatButton)(nil)
)

// NewFloatButton 创建悬浮按钮。
func NewFloatButton(cfg FloatButtonConfig) *FloatButton {
	if cfg.Icon == "" && cfg.Text == "" {
		cfg.Icon = IconPlus
	}
	if cfg.Size <= 0 {
		cfg.Size = 44
	}
	b := &FloatButton{cfg: cfg}
	b.ExtendBaseWidget(b)
	return b
}

// SetIcon 更换图标。
func (b *FloatButton) SetIcon(name IconName) {
	b.mu.Lock()
	b.cfg.Icon = name
	b.mu.Unlock()
	b.Refresh()
}

// SetText 更新文字。
func (b *FloatButton) SetText(s string) {
	b.mu.Lock()
	b.cfg.Text = s
	b.mu.Unlock()
	b.Refresh()
}

// SetBadge 设置角标文字；空字符串隐藏角标。
func (b *FloatButton) SetBadge(s string) {
	b.mu.Lock()
	b.cfg.Badge = s
	if s != "" {
		b.cfg.Dot = false
	}
	b.mu.Unlock()
	b.Refresh()
}

// SetDisabled 切换禁用态。
func (b *FloatButton) SetDisabled(v bool) {
	b.mu.Lock()
	b.cfg.Disabled = v
	b.mu.Unlock()
	b.Refresh()
}

// SetOnTapped 替换点击回调。
func (b *FloatButton) SetOnTapped(cb func()) {
	b.mu.Lock()
	b.cfg.OnTapped = cb
	b.mu.Unlock()
}

func (b *FloatButton) Tapped(*fyne.PointEvent) {
	b.mu.RLock()
	disabled, cb := b.cfg.Disabled, b.cfg.OnTapped
	b.mu.RUnlock()
	if !disabled && cb != nil {
		cb()
	}
}

func (b *FloatButton) MouseIn(*desktop.MouseEvent)    { b.hover = true; b.Refresh() }
func (b *FloatButton) MouseMoved(*desktop.MouseEvent) {}
func (b *FloatButton) MouseOut()                      { b.hover, b.down = false, false; b.Refresh() }
func (b *FloatButton) MouseDown(*desktop.MouseEvent)  { b.down = true; b.Refresh() }
func (b *FloatButton) MouseUp(*desktop.MouseEvent)    { b.down = false; b.Refresh() }
func (b *FloatButton) Cursor() desktop.Cursor {
	b.mu.RLock()
	disabled := b.cfg.Disabled
	b.mu.RUnlock()
	if disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

// CreateRenderer 实现 fyne.Widget。
func (b *FloatButton) CreateRenderer() fyne.WidgetRenderer {
	if b.render == nil {
		r := &floatButtonRenderer{owner: b}
		r.shadow = newRoundRect(color.Transparent, color.Transparent, 0, 0)
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, 0)
		r.icon = canvas.NewImageFromResource(nil)
		r.icon.FillMode = canvas.ImageFillContain
		r.label = textObj("", uikit.FS13, color.White, false)
		r.badgeBg = newRoundRect(color.Transparent, color.Transparent, 0, 999)
		r.badgeText = textObj("", uikit.FS11, color.White, true)
		b.render = r
		r.sync()
	}
	return b.render
}

type floatButtonRenderer struct {
	owner     *FloatButton
	shadow    *canvas.Rectangle
	bg        *canvas.Rectangle
	icon      *canvas.Image
	label     *canvas.Text
	badgeBg   *canvas.Rectangle
	badgeText *canvas.Text
}

func (r *floatButtonRenderer) MinSize() fyne.Size {
	o := r.owner
	o.mu.RLock()
	size := o.cfg.Size
	text := o.cfg.Text
	icon := o.cfg.Icon
	o.mu.RUnlock()
	if size <= 0 {
		size = 44
	}
	if text == "" {
		return fyne.NewSize(size, size)
	}
	w := float32(14 * 2)
	if icon != "" {
		w += 16 + 6
	}
	w += measure(text, uikit.FS13, false).Width
	if w < size {
		w = size
	}
	if w > 280 {
		w = 280
	}
	return fyne.NewSize(w, size)
}

func (r *floatButtonRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.mu.RLock()
	text := o.cfg.Text
	icon := o.cfg.Icon
	o.mu.RUnlock()
	radius := size.Height / 2
	r.shadow.Resize(size)
	r.shadow.Move(fyne.NewPos(0, 2))
	r.shadow.CornerRadius = radius
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.CornerRadius = radius

	if text == "" {
		is := size.Height * 0.42
		if is > 22 {
			is = 22
		}
		if icon == "" {
			r.icon.Hide()
		} else {
			r.icon.Show()
			r.icon.Resize(fyne.NewSize(is, is))
			r.icon.Move(fyne.NewPos((size.Width-is)/2, (size.Height-is)/2))
		}
		r.label.Hide()
	} else {
		r.label.Show()
		r.label.Text = text
		lh := measure(text, uikit.FS13, false).Height
		tw := measure(text, uikit.FS13, false).Width
		if icon != "" {
			is := float32(16)
			r.icon.Show()
			r.icon.Resize(fyne.NewSize(is, is))
			total := is + 6 + tw
			x := (size.Width - total) / 2
			r.icon.Move(fyne.NewPos(x, (size.Height-is)/2))
			r.label.Resize(fyne.NewSize(tw+2, lh))
			r.label.Move(fyne.NewPos(x+is+6, (size.Height-lh)/2))
		} else {
			r.icon.Hide()
			r.label.Resize(fyne.NewSize(tw+2, lh))
			r.label.Move(fyne.NewPos((size.Width-tw)/2, (size.Height-lh)/2))
		}
	}
	r.layoutBadge(size)
}

func (r *floatButtonRenderer) layoutBadge(size fyne.Size) {
	o := r.owner
	o.mu.RLock()
	badge, dot := o.cfg.Badge, o.cfg.Dot
	o.mu.RUnlock()
	if badge == "" && !dot {
		r.badgeBg.Hide()
		r.badgeText.Hide()
		return
	}
	r.badgeBg.Show()
	if dot {
		r.badgeText.Hide()
		r.badgeBg.Resize(fyne.NewSize(8, 8))
		r.badgeBg.Move(fyne.NewPos(size.Width-9, 3))
		r.badgeBg.CornerRadius = 4
		return
	}
	tw := measure(badge, uikit.FS11, true).Width
	w := tw + 10
	if w < 18 {
		w = 18
	}
	h := float32(18)
	r.badgeBg.Resize(fyne.NewSize(w, h))
	r.badgeBg.Move(fyne.NewPos(size.Width-w/2-2, -4))
	r.badgeBg.CornerRadius = h / 2
	r.badgeText.Show()
	r.badgeText.Text = badge
	lh := measure(badge, uikit.FS11, true).Height
	r.badgeText.Resize(fyne.NewSize(tw+2, lh))
	r.badgeText.Move(fyne.NewPos(size.Width-w/2-2+(w-tw)/2, -4+(h-lh)/2))
}

func (r *floatButtonRenderer) sync() {
	o := r.owner
	o.mu.RLock()
	cfg := o.cfg
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	radius := cfg.Size / 2
	r.bg.CornerRadius = radius
	r.shadow.CornerRadius = radius
	var bg, fg, stroke, shadowCol color.Color
	if cfg.Disabled {
		bg, fg, stroke = p.Surface1, p.Text3, p.Border
		shadowCol = color.Transparent
	} else if cfg.Type == FloatPrimary {
		bg = p.Accent
		if o.down {
			bg = mixColor(p.Accent, p.Text, 0.16)
		} else if o.hover {
			bg = p.AccentHover
		}
		fg = p.AccentText
		stroke = color.Transparent
		shadowCol = withAlpha(p.Accent, 0.24)
	} else {
		bg = p.Card
		if o.down {
			bg = p.Active
		} else if o.hover {
			bg = p.Hover
		}
		fg = p.Text
		stroke = p.Border
		shadowCol = withAlpha(p.Text, 0.10)
	}
	r.bg.FillColor = bg
	r.bg.StrokeColor = stroke
	r.bg.StrokeWidth = 1
	r.bg.Refresh()
	r.shadow.FillColor = shadowCol
	r.shadow.Refresh()
	r.label.Color = fg
	r.label.Refresh()
	if cfg.Icon != "" {
		r.icon.Resource = IconResource(cfg.Icon, fg)
		r.icon.Refresh()
	}
	badgeShown := cfg.Dot || cfg.Badge != ""
	if badgeShown {
		r.badgeBg.FillColor = p.ErrorSolid
		r.badgeBg.Refresh()
		r.badgeText.Color = p.AccentText
		r.badgeText.Refresh()
	}
	r.Layout(o.Size())
}

func (r *floatButtonRenderer) Refresh() { r.sync() }

func (r *floatButtonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.shadow, r.bg, r.icon, r.label, r.badgeBg, r.badgeText}
}

func (r *floatButtonRenderer) Destroy() {}
