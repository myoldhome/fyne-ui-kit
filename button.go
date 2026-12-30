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

// ButtonType 对应 Ant Design 的按钮类型。
type ButtonType int

const (
	ButtonPrimary ButtonType = iota
	ButtonDefault
	ButtonDashed
	ButtonText
	ButtonLink
	ButtonDangerOutline
)

// ButtonConfig 是 Button 的配置；零值 = 主按钮。
type ButtonConfig struct {
	Text     string
	Type     ButtonType
	Size     Size
	Danger   bool
	Disabled bool
	Loading  bool
	Block    bool // 撑满父容器宽度（示例页用）
	Icon     fyne.Resource
	IconName IconName // 内置线性图标，颜色随按钮文字色自动变化
	OnTapped func()
}

// Button 是自绘的按钮：支持类型、尺寸、危险、禁用、加载态。
type Button struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    ButtonConfig
	hover  bool
	down   bool
	render *buttonRenderer
}

var (
	_ fyne.Tappable      = (*Button)(nil)
	_ desktop.Hoverable  = (*Button)(nil)
	_ desktop.Cursorable = (*Button)(nil)
)

// NewButton 创建按钮。
func NewButton(cfg ButtonConfig) *Button {
	b := &Button{cfg: cfg}
	b.ExtendBaseWidget(b)
	return b
}

func (b *Button) CreateRenderer() fyne.WidgetRenderer {
	if b.render == nil {
		r := &buttonRenderer{owner: b}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
		r.label = textObj("", uikit.FS13, color.Black, false)
		r.icon = canvas.NewImageFromResource(nil)
		r.icon.FillMode = canvas.ImageFillContain
		r.icon.Hide()
		r.spinner = widget.NewActivity()
		r.spinner.Hide()
		b.render = r
		b.apply()
	}
	return b.render
}

func (b *Button) Tapped(*fyne.PointEvent) {
	b.mu.RLock()
	disabled, loading, cb := b.cfg.Disabled, b.cfg.Loading, b.cfg.OnTapped
	b.mu.RUnlock()
	if disabled || loading {
		return
	}
	if cb != nil {
		cb()
	}
}

func (b *Button) MouseIn(*desktop.MouseEvent) {
	b.hover = true
	b.Refresh()
}

func (b *Button) MouseMoved(*desktop.MouseEvent) {}

func (b *Button) MouseOut() {
	b.hover, b.down = false, false
	b.Refresh()
}

func (b *Button) MouseDown(*desktop.MouseEvent) {
	b.down = true
	b.Refresh()
}

func (b *Button) MouseUp(*desktop.MouseEvent) {
	b.down = false
	b.Refresh()
}

func (b *Button) Cursor() desktop.Cursor {
	b.mu.RLock()
	disabled := b.cfg.Disabled || b.cfg.Loading
	b.mu.RUnlock()
	if disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

// SetText 更新按钮文字。
func (b *Button) SetText(s string) {
	b.mu.Lock()
	b.cfg.Text = s
	b.mu.Unlock()
	b.Refresh()
}

// SetLoading 切换加载态（加载中不触发点击）。
func (b *Button) SetLoading(v bool) {
	b.mu.Lock()
	b.cfg.Loading = v
	b.mu.Unlock()
	b.Refresh()
}

// SetDisabled 切换禁用态。
func (b *Button) SetDisabled(v bool) {
	b.mu.Lock()
	b.cfg.Disabled = v
	b.mu.Unlock()
	b.Refresh()
}

// SetOnTapped 更换点击回调。
func (b *Button) SetOnTapped(cb func()) {
	b.mu.Lock()
	b.cfg.OnTapped = cb
	b.mu.Unlock()
}

// Refresh 触发按钮重绘。
func (b *Button) Refresh() {
	b.BaseWidget.Refresh()
}

func (b *Button) apply() {
	r := b.render
	if r == nil {
		return
	}
	b.mu.RLock()
	cfg, hover, down := b.cfg, b.hover, b.down
	b.mu.RUnlock()

	p := paletteOfWidget(b)
	enabled := !cfg.Disabled
	loading := cfg.Loading

	bg, stroke, fg := buttonColors(p, cfg, hover, down && hover, enabled)

	// 尺寸与文字
	r.bg.FillColor = bg
	r.bg.StrokeColor = stroke
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusMD
	r.label.Text = cfg.Text
	r.label.TextSize = cfg.Size.FontSize()
	r.label.Color = fg
	bold := cfg.Type == ButtonPrimary
	r.label.TextStyle = fyne.TextStyle{Bold: bold}
	r.bg.Refresh()
	r.label.Refresh()

	hasIcon := cfg.IconName != "" || cfg.Icon != nil
	if hasIcon && !loading {
		if cfg.IconName != "" {
			r.icon.Resource = IconResource(cfg.IconName, fg)
		} else {
			r.icon.Resource = cfg.Icon
		}
		r.icon.Show()
	} else {
		r.icon.Hide()
	}
	if loading && !cfg.Disabled {
		r.spinner.Show()
		r.spinner.Start()
	} else {
		r.spinner.Stop()
		r.spinner.Hide()
	}
	r.Layout(b.Size())
}

func buttonColors(p uikit.Token, cfg ButtonConfig, hover, down, enabled bool) (bg, stroke, fg color.Color) {
	accent := p.Accent
	accentHover := p.AccentHover
	text := p.Text
	if cfg.Danger {
		accent, accentHover, text = p.Error, mixColor(p.Error, color.White, 0.10), p.ErrorText
	}
	if !enabled {
		disabledFg := p.Text3
		if cfg.Danger && cfg.Type != ButtonPrimary {
			disabledFg = withAlpha(p.Error, 0.55)
		}
		switch cfg.Type {
		case ButtonPrimary:
			return withAlpha(accent, 0.38), color.Transparent, withAlpha(p.AccentText, 0.95)
		case ButtonText:
			return color.Transparent, color.Transparent, withAlpha(disabledFg, 0.85)
		case ButtonLink:
			return color.Transparent, color.Transparent, withAlpha(accent, 0.45)
		case ButtonDangerOutline:
			return color.Transparent, withAlpha(p.Error, 0.22), withAlpha(p.ErrorText, 0.5)
		default:
			return color.Transparent, withAlpha(p.BorderStrong, 0.6), withAlpha(disabledFg, 0.75)
		}
	}
	switch cfg.Type {
	case ButtonPrimary:
		bg := accent
		if down {
			bg = withAlpha(accentHover, 0.88)
		} else if hover {
			bg = accentHover
		}
		return bg, color.Transparent, p.AccentText
	case ButtonDefault:
		bg := p.Card
		if cfg.Danger {
			if down {
				bg = withAlpha(p.Error, 0.16)
			} else if hover {
				bg = p.ErrorSoft
			}
			return bg, withAlpha(p.Error, 0.35), p.Error
		}
		if down {
			bg = mixColor(p.Card, p.Active, 1)
		} else if hover {
			bg = mixColor(p.Card, p.Hover, 1)
		}
		return bg, p.BorderStrong, text
	case ButtonDashed:
		var bg color.Color = color.Transparent
		if down {
			bg = p.Active
		} else if hover {
			bg = p.Hover
		}
		// Fyne 画布矩形不支持虚线描边，这里用浅描边 + 透明底近似
		return bg, p.BorderStrong, text
	case ButtonText:
		var bg color.Color = color.Transparent
		if down {
			bg = p.Active
		} else if hover {
			bg = p.Hover
		}
		return bg, color.Transparent, text
	case ButtonDangerOutline:
		var bg color.Color = color.Transparent
		if down {
			bg = withAlpha(p.Error, 0.16)
		} else if hover {
			bg = p.ErrorSoft
		}
		return bg, p.ErrorBorder, p.ErrorText
	default: // ButtonLink
		col := accent
		if hover || down {
			col = accentHover
		}
		return color.Transparent, color.Transparent, col
	}
}

type buttonRenderer struct {
	owner   *Button
	bg      *canvas.Rectangle
	icon    *canvas.Image
	label   *canvas.Text
	spinner *widget.Activity
}

func (r *buttonRenderer) horizontalPadding() float32 {
	switch r.owner.cfg.Size {
	case SizeSmall:
		return uikit.Spacing3 - 2
	case SizeLarge:
		return uikit.Spacing5
	}
	return 13
}

func (r *buttonRenderer) iconSize() float32 {
	switch r.owner.cfg.Size {
	case SizeSmall:
		return 12
	case SizeLarge:
		return 16
	}
	return 14
}

func (r *buttonRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))

	r.owner.mu.RLock()
	cfg := r.owner.cfg
	r.owner.mu.RUnlock()

	fs := cfg.Size.FontSize()
	bold := cfg.Type == ButtonPrimary
	lw := measure(cfg.Text, fs, bold).Width
	hasIcon := cfg.IconName != "" || cfg.Icon != nil
	hasSpin := r.spinner.Visible()
	lead := float32(0)
	leadW := float32(0)
	if hasSpin || (hasIcon && r.icon.Visible()) {
		leadW = r.iconSize()
	}
	if leadW > 0 && cfg.Text != "" {
		lead = leadW + 6
	} else if leadW > 0 {
		lead = leadW
	}
	total := lead + lw
	x := (size.Width - total) / 2
	if x < 4 {
		x = 4
	}
	cy := size.Height / 2
	if hasSpin {
		s := r.iconSize()
		r.spinner.Resize(fyne.NewSize(s, s))
		r.spinner.Move(fyne.NewPos(x, cy-s/2))
	} else if hasIcon && r.icon.Visible() {
		s := r.iconSize()
		r.icon.Resize(fyne.NewSize(s, s))
		r.icon.Move(fyne.NewPos(x, cy-s/2))
	}
	lh := measure(cfg.Text, fs, bold).Height
	r.label.Resize(fyne.NewSize(lw+2, lh))
	r.label.Move(fyne.NewPos(x+lead, cy-lh/2))
}

func (r *buttonRenderer) MinSize() fyne.Size {
	r.owner.mu.RLock()
	cfg := r.owner.cfg
	r.owner.mu.RUnlock()
	fs := cfg.Size.FontSize()
	bold := cfg.Type == ButtonPrimary
	w := measure(cfg.Text, fs, bold).Width + r.horizontalPadding()*2
	if cfg.IconName != "" || cfg.Icon != nil || cfg.Loading {
		if cfg.Text != "" {
			w += r.iconSize() + 6
		} else {
			w += r.iconSize()
		}
	}
	if w < cfg.Size.Height() {
		w = cfg.Size.Height()
	}
	return fyne.NewSize(w, cfg.Size.Height())
}

func (r *buttonRenderer) Refresh() {
	r.owner.apply()
	r.bg.Refresh()
	r.icon.Refresh()
	r.label.Refresh()
}

func (r *buttonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.icon, r.spinner, r.label}
}

func (r *buttonRenderer) Destroy() {}
