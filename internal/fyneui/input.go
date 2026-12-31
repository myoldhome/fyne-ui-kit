package fyneui

import (
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// InputConfig 是输入框配置。Multiline=true 时表现为多行文本域（TextArea）。
type InputConfig struct {
	Placeholder string
	Text        string
	Password    bool
	Multiline   bool
	Disabled    bool
	Status      Status
	Size        Size
	PrefixIcon  fyne.Resource
	AllowClear  bool
	OnChanged   func(string)
	OnSubmitted func(string)
}

// keyEntry 包装 Fyne Entry，允许组件在按键交给 Entry 前拦截（如上下选择、回车确认、Esc 关闭）。
// 这里用独立的 BaseWidget 包裹内部 Entry，而不是嵌入 *widget.Entry：
// 嵌入会让 Fyne 的渲染器缓存把外层与内层当成两个对象，导致内层文本未被布局而不可见。
type keyEntry struct {
	widget.BaseWidget
	inner  *widget.Entry
	onKey  func(*fyne.KeyEvent) bool
	onRune func(rune) bool
}

func newKeyEntry() *keyEntry {
	k := &keyEntry{inner: widget.NewEntry()}
	k.ExtendBaseWidget(k)
	return k
}

func (k *keyEntry) CreateRenderer() fyne.WidgetRenderer {
	return &keyEntryRenderer{owner: k}
}

type keyEntryRenderer struct {
	owner *keyEntry
}

func (r *keyEntryRenderer) Layout(size fyne.Size) {
	r.owner.inner.Resize(size)
	r.owner.inner.Move(fyne.NewPos(0, 0))
}

func (r *keyEntryRenderer) MinSize() fyne.Size { return r.owner.inner.MinSize() }

func (r *keyEntryRenderer) Refresh() { r.owner.inner.Refresh() }

func (r *keyEntryRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.inner}
}

func (r *keyEntryRenderer) Destroy() {}

func (k *keyEntry) TypedKey(ev *fyne.KeyEvent) {
	if k.onKey != nil && k.onKey(ev) {
		return
	}
	k.inner.TypedKey(ev)
}

func (k *keyEntry) TypedRune(r rune) {
	if k.onRune != nil && k.onRune(r) {
		return
	}
	k.inner.TypedRune(r)
}

func (k *keyEntry) FocusGained() { k.inner.FocusGained() }
func (k *keyEntry) FocusLost()   { k.inner.FocusLost() }

func (k *keyEntry) SetText(s string)           { k.inner.SetText(s) }
func (k *keyEntry) SetPlaceHolder(s string)    { k.inner.SetPlaceHolder(s) }
func (k *keyEntry) Enable()                    { k.inner.Enable() }
func (k *keyEntry) Disable()                   { k.inner.Disable() }
func (k *keyEntry) Disabled() bool             { return k.inner.Disabled() }
func (k *keyEntry) Refresh()                   { k.BaseWidget.Refresh(); k.inner.Refresh() }
func (k *keyEntry) Resize(size fyne.Size)      { k.BaseWidget.Resize(size); k.inner.Resize(size) }
func (k *keyEntry) Move(pos fyne.Position)     { k.BaseWidget.Move(pos); k.inner.Move(fyne.NewPos(0, 0)) }
func (k *keyEntry) MinSize() fyne.Size         { return k.inner.MinSize() }
func (k *keyEntry) TextValue() string          { return k.inner.Text }
func (k *keyEntry) EntryWidget() *widget.Entry { return k.inner }

// setKeyHandler 设置按键拦截函数；返回 true 表示已消费该按键。
func (in *Input) setKeyHandler(fn func(*fyne.KeyEvent) bool) {
	in.entry.onKey = fn
}

// Input 是带圆角描边、状态色、清除按钮的输入框。
type Input struct {
	widget.BaseWidget
	mu      sync.RWMutex
	cfg     InputConfig
	entry   *keyEntry
	body    fyne.CanvasObject
	clear   *tapIcon
	focused bool
	render  *inputRenderer
}

// NewInput 创建输入框。
func NewInput(cfg InputConfig) *Input {
	in := &Input{cfg: cfg}
	in.entry = newKeyEntry()
	if cfg.AllowClear {
		// ActionItem 必须在 Entry 渲染器创建前挂上；之后再往 ActionItem 赋值，
		// Fyne Entry 已缓存的渲染对象列表不会重建，图标不会显示。
		in.clear = newTapIconName(IconX, 12, func() {
			in.entry.SetText("")
			// Entry.SetText 不会触发 OnChanged，这里手动同步清除按钮与焦点状态。
			in.syncClear()
			in.sync()
		})
		in.clear.SetActive(false)
		in.entry.inner.ActionItem = in.clear
	}
	in.body = wrapBareEntry(in.entry)
	in.applyConfig()
	in.ExtendBaseWidget(in)
	return in
}

func (in *Input) applyConfig() {
	e := in.entry.inner
	e.Password = in.cfg.Password
	e.MultiLine = in.cfg.Multiline
	if in.cfg.Multiline {
		e.Wrapping = fyne.TextWrapWord
		e.SetMinRowsVisible(3)
	}
	e.Icon = in.cfg.PrefixIcon
	e.OnChanged = func(s string) {
		in.syncClear()
		if in.cfg.OnChanged != nil {
			in.cfg.OnChanged(s)
		}
	}
	e.OnSubmitted = func(s string) {
		if in.cfg.OnSubmitted != nil {
			in.cfg.OnSubmitted(s)
		}
	}
	// Entry 没有公开的焦点回调；OnCursorChanged 在 FocusGained/FocusLost 时都会触发，
	// 借此刷新外框的聚焦描边，点击输入框后立即有反馈。
	e.OnCursorChanged = func() {
		watchEntryFocus(in, e, &in.focused)
	}
	e.SetPlaceHolder(in.cfg.Placeholder)
	e.SetText(in.cfg.Text)
	in.syncClear()
	if in.cfg.Disabled {
		e.Disable()
	}
}

func (in *Input) CreateRenderer() fyne.WidgetRenderer {
	if in.render == nil {
		in.render = &inputRenderer{owner: in, bg: newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusSM)}
		in.apply()
	}
	return in.render
}

// SetText 设置文本。
func (in *Input) SetText(s string) {
	in.entry.SetText(s)
	in.syncClear()
}

// Text 返回当前文本。
func (in *Input) Text() string { return in.entry.TextValue() }

// SetStatus 设置校验/语义状态（如 StatusError 变红框）。
func (in *Input) SetStatus(s Status) {
	in.mu.Lock()
	in.cfg.Status = s
	in.mu.Unlock()
	in.Refresh()
}

// SetDisabled 切换禁用态。
func (in *Input) SetDisabled(v bool) {
	in.mu.Lock()
	in.cfg.Disabled = v
	in.mu.Unlock()
	if v {
		in.entry.Disable()
	} else {
		in.entry.Enable()
	}
	in.Refresh()
}

// SetPlaceholder 更新占位提示。
func (in *Input) SetPlaceholder(s string) {
	in.entry.SetPlaceHolder(s)
}

// Entry 返回内部 Fyne Entry，便于需要精细控制时使用。
func (in *Input) Entry() *widget.Entry { return in.entry.EntryWidget() }

// SetOnChanged 替换文本变化回调。
func (in *Input) SetOnChanged(cb func(string)) {
	in.mu.Lock()
	in.cfg.OnChanged = cb
	in.mu.Unlock()
}

// SetOnSubmitted 替换回车提交回调。
func (in *Input) SetOnSubmitted(cb func(string)) {
	in.mu.Lock()
	in.cfg.OnSubmitted = cb
	in.mu.Unlock()
}

func (in *Input) sync() { in.Refresh() }

func (in *Input) syncClear() {
	if in.clear == nil {
		return
	}
	in.clear.SetActive(in.entry.TextValue() != "")
	in.Refresh()
}

func (in *Input) apply() {
	r := in.render
	if r == nil {
		return
	}
	p := paletteOfWidget(in)
	in.mu.RLock()
	cfg := in.cfg
	in.mu.RUnlock()
	focused := entryFocused(in, in.entry.inner)
	in.focused = focused
	fill := p.InputBg
	stroke := p.Border
	sw := float32(1)
	switch {
	case cfg.Disabled:
		fill = p.Surface1
		stroke = p.Border
	case cfg.Status == StatusError:
		stroke = p.Error
	case cfg.Status == StatusWarning:
		stroke = p.Warning
	case focused:
		stroke = p.Accent
		sw = 1.5
	}
	r.bg.FillColor = fill
	r.bg.StrokeColor = stroke
	r.bg.StrokeWidth = sw
	r.bg.CornerRadius = uikit.RadiusSM
	r.bg.Refresh()
}

type inputRenderer struct {
	owner *Input
	bg    *canvas.Rectangle
}

// entryInset 由组件背景内边距(6) + Fyne Entry 内边距(4) 组成约 10px 文本缩进。
const entryInset float32 = 6

func (r *inputRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	if r.owner.cfg.Multiline {
		r.owner.body.Resize(fyne.NewSize(size.Width-entryInset*2, size.Height-4))
		r.owner.body.Move(fyne.NewPos(entryInset, 2))
		return
	}
	// 单行输入框把 Entry 保持在其自然高度并垂直居中：
	// Fyne Entry 的文本始终从内容区顶部开始绘制，Entry 被拉高后文字会偏上。
	bh := r.owner.entry.MinSize().Height
	if bh > size.Height-4 {
		bh = size.Height - 4
	}
	r.owner.body.Resize(fyne.NewSize(size.Width-entryInset*2, bh))
	r.owner.body.Move(fyne.NewPos(entryInset, (size.Height-bh)/2))
}

func (r *inputRenderer) MinSize() fyne.Size {
	h := r.owner.cfg.Size.Height()
	w := float32(180)
	if r.owner.cfg.Multiline {
		h = 92
		w = 260
	}
	// 确保不低于内部 Entry 的最小高度，避免内容被裁掉。
	if eh := r.owner.entry.MinSize().Height; eh+4 > h && !r.owner.cfg.Multiline {
		h = eh + 4
	}
	return fyne.NewSize(w, h)
}

func (r *inputRenderer) Refresh() {
	r.owner.apply()
	r.bg.Refresh()
	r.owner.entry.Refresh()
	r.owner.body.Refresh()
}

func (r *inputRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.owner.body}
}

func (r *inputRenderer) Destroy() {}

// watchEntryFocus 在 Entry 的焦点/光标回调中同步外框的聚焦状态。
// 失焦回调发生时 FocusManager 尚未把当前焦点置空，因此再延后一拍核对一次。
func watchEntryFocus(owner fyne.Widget, e fyne.Focusable, focused *bool) {
	check := func() {
		if entryFocused(owner, e) != *focused {
			owner.Refresh()
		}
	}
	check()
	time.AfterFunc(2*time.Millisecond, func() {
		if app := fyne.CurrentApp(); app != nil && app.Driver() != nil {
			fyne.Do(check)
		}
	})
}

// entryFocused 通过画布当前焦点判断 Entry 是否获得焦点（不包装 Entry，避免嵌套渲染异常）。
func entryFocused(owner fyne.Widget, e fyne.Focusable) bool {
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return false
	}
	c := app.Driver().CanvasForObject(owner)
	if c == nil {
		return false
	}
	return c.Focused() == e
}
