package fyneui

import (
	"fmt"
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// IconName 是内置线性图标名（lucide 风格，24 网格，1.75 描边，圆头圆角）。
type IconName string

const (
	IconPanelLeft      IconName = "panel-left"
	IconSearch         IconName = "search"
	IconMoon           IconName = "moon"
	IconSun            IconName = "sun"
	IconMinus          IconName = "minus"
	IconSquare         IconName = "square"
	IconX              IconName = "x"
	IconPlus           IconName = "plus"
	IconCheck          IconName = "check"
	IconCheckCircle    IconName = "check-circle"
	IconInfo           IconName = "info"
	IconAlert          IconName = "alert"
	IconUndo           IconName = "undo"
	IconTrash          IconName = "trash"
	IconGrid           IconName = "grid"
	IconList           IconName = "list"
	IconFlag           IconName = "flag"
	IconUsers          IconName = "users"
	IconCalendar       IconName = "calendar"
	IconFolder         IconName = "folder"
	IconSliders        IconName = "sliders"
	IconDownload       IconName = "download"
	IconChevronDown    IconName = "chevron-down"
	IconChevronRight   IconName = "chevron-right"
	IconChevronLeft    IconName = "chevron-left"
	IconChevronUp      IconName = "chevron-up"
	IconChevronsUpDown IconName = "chevrons-up-down"
	IconFilter         IconName = "filter"
	IconRotateCcw      IconName = "rotate-ccw"
	IconBox            IconName = "box"
	IconType           IconName = "type"
	IconBell           IconName = "bell"
	IconTable          IconName = "table"
	IconMessage        IconName = "message-square"
	IconCompass        IconName = "compass"
	IconInbox          IconName = "inbox"
	IconInput          IconName = "text-cursor-input"
	IconFormCheck      IconName = "check-square"
	IconClock          IconName = "clock"
	IconUpload         IconName = "upload"
	IconFileText       IconName = "file-text"
	IconMore           IconName = "ellipsis"
	IconXCircle        IconName = "x-circle"
	IconStar           IconName = "star"
	IconImage          IconName = "image"
	IconArrowUp        IconName = "arrow-up"
)

// iconPaths 是各图标的 SVG 内部路径（来自 lucide 风格的 24 网格图标）。
var iconPaths = map[IconName]string{
	IconPanelLeft:      `<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M9 3v18"/>`,
	IconSearch:         `<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`,
	IconMoon:           `<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>`,
	IconSun:            `<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/>`,
	IconMinus:          `<path d="M5 12h14"/>`,
	IconSquare:         `<rect width="14" height="14" x="5" y="5" rx="1.5"/>`,
	IconX:              `<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`,
	IconPlus:           `<path d="M5 12h14"/><path d="M12 5v14"/>`,
	IconCheck:          `<path d="M20 6 9 17l-5-5"/>`,
	IconCheckCircle:    `<circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/>`,
	IconInfo:           `<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>`,
	IconAlert:          `<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>`,
	IconUndo:           `<path d="M3 7v6h6"/><path d="M21 17a9 9 0 0 0-9-9 9 9 0 0 0-6 2.3L3 13"/>`,
	IconTrash:          `<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>`,
	IconGrid:           `<rect width="7" height="7" x="3" y="3" rx="1"/><rect width="7" height="7" x="14" y="3" rx="1"/><rect width="7" height="7" x="14" y="14" rx="1"/><rect width="7" height="7" x="3" y="14" rx="1"/>`,
	IconList:           `<path d="M3 12h9"/><path d="M3 6h9"/><path d="M3 18h9"/><path d="M17 12h4"/><path d="M17 6h4"/><path d="M17 18h4"/>`,
	IconFlag:           `<path d="M4 15s1-1 4-1 5 2 8 2 4-1 4-1V3s-1 1-4 1-5-2-8-2-4 1-4 1z"/><path d="M4 22v-7"/>`,
	IconUsers:          `<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>`,
	IconCalendar:       `<rect width="18" height="18" x="3" y="4" rx="2"/><path d="M16 2v4"/><path d="M8 2v4"/><path d="M3 10h18"/>`,
	IconFolder:         `<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`,
	IconSliders:        `<path d="M21 4h-7"/><path d="M10 4H3"/><path d="M21 12h-9"/><path d="M8 12H3"/><path d="M21 20h-5"/><path d="M12 20H3"/><path d="M14 2v4"/><path d="M8 10v4"/><path d="M16 18v4"/>`,
	IconDownload:       `<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>`,
	IconChevronDown:    `<path d="m6 9 6 6 6-6"/>`,
	IconChevronRight:   `<path d="m9 18 6-6-6-6"/>`,
	IconChevronLeft:    `<path d="m15 18-6-6 6-6"/>`,
	IconChevronUp:      `<path d="m18 15-6-6-6 6"/>`,
	IconChevronsUpDown: `<path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/>`,
	IconFilter:         `<polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3"/>`,
	IconRotateCcw:      `<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/>`,
	IconBox:            `<path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16Z"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="M12 22V12"/>`,
	IconType:           `<path d="M4 7V4h16v3"/><path d="M9 20h6"/><path d="M12 4v16"/>`,
	IconBell:           `<path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9"/><path d="M10.3 21a1.94 1.94 0 0 0 3.4 0"/>`,
	IconTable:          `<path d="M12 3v18"/><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M3 9h18"/><path d="M3 15h18"/>`,
	IconMessage:        `<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>`,
	IconCompass:        `<circle cx="12" cy="12" r="10"/><polygon points="16.24 7.76 14.12 14.12 7.76 16.24 9.88 9.88 16.24 7.76"/>`,
	IconInbox:          `<polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>`,
	IconInput:          `<path d="M5 4h1a3 3 0 0 1 3 3 3 3 0 0 1 3-3h1"/><path d="M13 20h-1a3 3 0 0 1-3-3 3 3 0 0 1-3 3H5"/><path d="M5 16H4a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2h1"/><path d="M13 8h7a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2h-7"/><path d="M9 7v10"/>`,
	IconFormCheck:      `<path d="m9 11 3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>`,
	IconClock:          `<circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/>`,
	IconUpload:         `<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><path d="M12 3v12"/>`,
	IconFileText:       `<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8"/><path d="M16 13H8"/><path d="M16 17H8"/>`,
	IconMore:           `<circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/>`,
	IconXCircle:        `<circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/>`,
	IconStar:           `<polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>`,
	IconImage:          `<rect width="18" height="18" x="3" y="3" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"/>`,
	IconArrowUp:        `<path d="m5 12 7-7 7 7"/><path d="M12 19V5"/>`,
}

type iconCacheKey struct {
	name       IconName
	r, g, b, a uint8
}

var (
	iconCacheMu sync.RWMutex
	iconCache   = map[iconCacheKey]fyne.Resource{}
)

// IconResource 按图标名与颜色生成可被 canvas.Image 渲染的 SVG 资源（按名+色缓存）。
func IconResource(name IconName, col color.Color) fyne.Resource {
	body, ok := iconPaths[name]
	if !ok || col == nil {
		body = iconPaths[IconBox]
	}
	n := color.NRGBAModel.Convert(col).(color.NRGBA)
	key := iconCacheKey{name: name, r: n.R, g: n.G, b: n.B, a: n.A}
	iconCacheMu.RLock()
	if res, ok := iconCache[key]; ok {
		iconCacheMu.RUnlock()
		return res
	}
	iconCacheMu.RUnlock()

	opacity := ""
	if n.A < 255 {
		opacity = fmt.Sprintf(` stroke-opacity="%.3g"`, float64(n.A)/255)
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#%02x%02x%02x"%s stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">%s</svg>`,
		n.R, n.G, n.B, opacity, body)
	res := fyne.NewStaticResource(fmt.Sprintf("icon-%s-%02x%02x%02x%02x.svg", name, n.R, n.G, n.B, n.A), []byte(svg))
	iconCacheMu.Lock()
	iconCache[key] = res
	iconCacheMu.Unlock()
	return res
}

// IconConfig 是 Icon 配置；Color 为 nil 时跟随主题（Text2）。
type IconConfig struct {
	Name  IconName
	Size  float32 // 默认 16
	Color color.Color
}

// Icon 是按主题色动态着色的线性图标控件。
type Icon struct {
	widget.BaseWidget
	cfg    IconConfig
	render *iconRenderer
}

// NewIcon 创建图标控件。
func NewIcon(cfg IconConfig) *Icon {
	if cfg.Size <= 0 {
		cfg.Size = 16
	}
	ic := &Icon{cfg: cfg}
	ic.ExtendBaseWidget(ic)
	return ic
}

func (ic *Icon) CreateRenderer() fyne.WidgetRenderer {
	if ic.render == nil {
		r := &iconRenderer{owner: ic}
		r.img = canvas.NewImageFromResource(nil)
		r.img.FillMode = canvas.ImageFillContain
		r.img.SetMinSize(fyne.NewSize(ic.cfg.Size, ic.cfg.Size))
		ic.render = r
		r.sync()
	}
	return ic.render
}

// Refresh 重新解析主题色并刷新图标。
func (ic *Icon) Refresh() { ic.BaseWidget.Refresh() }

type iconRenderer struct {
	owner *Icon
	img   *canvas.Image
}

func (r *iconRenderer) sync() {
	p := paletteOfWidget(r.owner)
	col := r.owner.cfg.Color
	if col == nil {
		col = p.Text2
	}
	r.img.Resource = IconResource(r.owner.cfg.Name, col)
	r.img.Refresh()
}

func (r *iconRenderer) Layout(size fyne.Size) {
	s := r.owner.cfg.Size
	if s > size.Width {
		s = size.Width
	}
	if s > size.Height {
		s = size.Height
	}
	r.img.Resize(fyne.NewSize(s, s))
	r.img.Move(fyne.NewPos((size.Width-s)/2, (size.Height-s)/2))
}

func (r *iconRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.owner.cfg.Size, r.owner.cfg.Size)
}

func (r *iconRenderer) Refresh() { r.sync() }
func (r *iconRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.img}
}
func (r *iconRenderer) Destroy() {}

// IconButtonConfig 是只有线性图标的方形按钮配置。
type IconButtonConfig struct {
	Icon     IconName
	Size     float32 // 图标尺寸，默认 16
	Box      float32 // 点击区边长，默认 28
	Color    color.Color
	Danger   bool // 悬停时图标变红、背景为错误浅底
	Disabled bool
	OnTapped func()
}

// IconButton 是自绘的图标按钮（悬停浅底、按下加深），用于标题栏、工具条与行操作。
type IconButton struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    IconButtonConfig
	hover  bool
	down   bool
	render *iconButtonRenderer
}

var (
	_ fyne.Tappable      = (*IconButton)(nil)
	_ desktop.Hoverable  = (*IconButton)(nil)
	_ desktop.Cursorable = (*IconButton)(nil)
)

// NewIconButton 创建图标按钮。
func NewIconButton(cfg IconButtonConfig) *IconButton {
	if cfg.Size <= 0 {
		cfg.Size = 16
	}
	if cfg.Box <= 0 {
		cfg.Box = 28
	}
	b := &IconButton{cfg: cfg}
	b.ExtendBaseWidget(b)
	return b
}

func (b *IconButton) CreateRenderer() fyne.WidgetRenderer {
	if b.render == nil {
		r := &iconButtonRenderer{owner: b}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM)
		r.img = canvas.NewImageFromResource(nil)
		r.img.FillMode = canvas.ImageFillContain
		b.render = r
		b.apply()
	}
	return b.render
}

func (b *IconButton) apply() {
	r := b.render
	if r == nil {
		return
	}
	b.mu.RLock()
	cfg, hover, down := b.cfg, b.hover, b.down
	b.mu.RUnlock()
	p := paletteOfWidget(b)
	col := cfg.Color
	if col == nil {
		col = p.Text2
	}
	if cfg.Danger && (hover || down) {
		col = p.ErrorText
	}
	var bg color.Color = color.Transparent
	switch {
	case cfg.Disabled:
		col = withAlpha(col, 0.4)
	case down:
		if cfg.Danger {
			bg = p.ErrorSoft
		} else {
			bg = p.Active
		}
		if cfg.Color == nil {
			col = p.Text
		}
	case hover:
		if cfg.Danger {
			bg = p.ErrorSoft
		} else {
			bg = p.Hover
		}
		if cfg.Color == nil {
			col = p.Text
		}
	}
	r.bg.FillColor = bg
	r.bg.CornerRadius = uikit.RadiusSM
	r.bg.Refresh()
	r.img.Resource = IconResource(cfg.Icon, col)
	r.img.Refresh()
}

func (b *IconButton) Tapped(*fyne.PointEvent) {
	b.mu.RLock()
	disabled, cb := b.cfg.Disabled, b.cfg.OnTapped
	b.mu.RUnlock()
	if disabled || cb == nil {
		return
	}
	cb()
}

func (b *IconButton) MouseIn(*desktop.MouseEvent)    { b.hover = true; b.Refresh() }
func (b *IconButton) MouseMoved(*desktop.MouseEvent) {}
func (b *IconButton) MouseOut()                      { b.hover, b.down = false, false; b.Refresh() }
func (b *IconButton) MouseDown(*desktop.MouseEvent)  { b.down = true; b.Refresh() }
func (b *IconButton) MouseUp(*desktop.MouseEvent)    { b.down = false; b.Refresh() }
func (b *IconButton) Cursor() desktop.Cursor {
	b.mu.RLock()
	disabled := b.cfg.Disabled
	b.mu.RUnlock()
	if disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

// SetDisabled 切换禁用态。
func (b *IconButton) SetDisabled(v bool) {
	b.mu.Lock()
	b.cfg.Disabled = v
	b.mu.Unlock()
	b.Refresh()
}

// SetIcon 更换图标。
func (b *IconButton) SetIcon(name IconName) {
	b.mu.Lock()
	b.cfg.Icon = name
	b.mu.Unlock()
	b.Refresh()
}

// SetOnTapped 更换点击回调。
func (b *IconButton) SetOnTapped(cb func()) {
	b.mu.Lock()
	b.cfg.OnTapped = cb
	b.mu.Unlock()
}

type iconButtonRenderer struct {
	owner *IconButton
	bg    *canvas.Rectangle
	img   *canvas.Image
}

func (r *iconButtonRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	s := r.owner.cfg.Size
	r.img.Resize(fyne.NewSize(s, s))
	r.img.Move(fyne.NewPos((size.Width-s)/2, (size.Height-s)/2))
}

func (r *iconButtonRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.owner.cfg.Box, r.owner.cfg.Box)
}

func (r *iconButtonRenderer) Refresh() {
	r.owner.apply()
	r.Layout(r.owner.Size())
}

func (r *iconButtonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.img}
}
func (r *iconButtonRenderer) Destroy() {}
