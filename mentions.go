package fyneui

import (
	"strings"
	"sync"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// MentionOption 是提及候选项（对应 Ant Design Mentions 的 options）。
type MentionOption struct {
	Label string
	Value string
}

// MentionsConfig 是提及输入框配置。
type MentionsConfig struct {
	Options     []MentionOption
	Value       string
	Placeholder string
	Disabled    bool
	Size        Size
	OnChanged   func(string)
	OnMentioned func(MentionOption)
}

// Mentions 是支持 @ 触发候选列表的输入框（对应 Ant Design Mentions）。
type Mentions struct {
	widget.BaseWidget
	mu        sync.RWMutex
	cfg       MentionsConfig
	input     *Input
	popup     *widget.PopUp
	panel     *selectDropdown
	scrl      *container.Scroll
	popupW    float32
	triggerAt int // 当前 @ 的字节下标；-1 表示无
	suppress  bool
	render    *mentionsRenderer
}

var (
	_ fyne.Tappable      = (*Mentions)(nil)
	_ desktop.Hoverable  = (*Mentions)(nil)
	_ desktop.Cursorable = (*Mentions)(nil)
)

// NewMentions 创建提及输入框。
func NewMentions(cfg MentionsConfig) *Mentions {
	for i := range cfg.Options {
		if cfg.Options[i].Value == "" {
			cfg.Options[i].Value = cfg.Options[i].Label
		}
	}
	m := &Mentions{cfg: cfg, triggerAt: -1}
	m.input = NewInput(InputConfig{
		Placeholder: cfg.Placeholder,
		Text:        cfg.Value,
		Disabled:    cfg.Disabled,
		Size:        cfg.Size,
		AllowClear:  true,
	})
	m.input.SetOnChanged(func(s string) {
		m.mu.RLock()
		suppress := m.suppress
		cb := m.cfg.OnChanged
		m.mu.RUnlock()
		if suppress {
			return
		}
		if cb != nil {
			cb(s)
		}
		m.updateTrigger(s)
	})
	m.input.setKeyHandler(func(ev *fyne.KeyEvent) bool { return m.handleKey(ev) })
	m.ExtendBaseWidget(m)
	return m
}

// Text 返回当前文本。
func (m *Mentions) Text() string {
	if m.input == nil {
		return ""
	}
	return m.input.Text()
}

// Value 返回当前文本（Ant 风格别名）。
func (m *Mentions) Value() string { return m.Text() }

// SetText 设置文本（不触发 OnChanged / OnMentioned）。
func (m *Mentions) SetText(s string) {
	m.mu.Lock()
	m.suppress = true
	m.mu.Unlock()
	m.input.SetText(s)
	m.mu.Lock()
	m.suppress = false
	m.mu.Unlock()
	m.Close()
}

// SetValue 设置文本（Ant 风格别名）。
func (m *Mentions) SetValue(s string) { m.SetText(s) }

// SetOptions 替换候选项。
func (m *Mentions) SetOptions(opts []MentionOption) {
	for i := range opts {
		if opts[i].Value == "" {
			opts[i].Value = opts[i].Label
		}
	}
	m.mu.Lock()
	m.cfg.Options = append([]MentionOption(nil), opts...)
	m.mu.Unlock()
	if m.PopupOpen() {
		m.updateTrigger(m.Text())
	}
}

// SetDisabled 切换禁用态。
func (m *Mentions) SetDisabled(v bool) {
	m.mu.Lock()
	m.cfg.Disabled = v
	m.mu.Unlock()
	m.input.SetDisabled(v)
	if v {
		m.Close()
	}
	m.Refresh()
}

// PopupOpen 返回候选弹层是否打开。
func (m *Mentions) PopupOpen() bool {
	if !popupShowing(m.popup) {
		m.popup = nil
		m.panel = nil
		m.scrl = nil
	}
	return m.popup != nil
}

// Close 关闭候选弹层。
func (m *Mentions) Close() {
	if m.popup != nil {
		m.popup.Hide()
	}
	m.popup = nil
	m.panel = nil
	m.scrl = nil
	m.mu.Lock()
	m.triggerAt = -1
	m.mu.Unlock()
}

// Open 手动打开候选列表（不依赖 @ 输入）。
func (m *Mentions) Open() {
	m.mu.RLock()
	disabled := m.cfg.Disabled
	opts := append([]MentionOption(nil), m.cfg.Options...)
	m.mu.RUnlock()
	if disabled || len(opts) == 0 {
		return
	}
	m.showOptions(m.mentionOptions(opts), -1)
}

// handleKey 拦截上下选择、回车确认与 Esc 关闭。
func (m *Mentions) handleKey(ev *fyne.KeyEvent) bool {
	if ev == nil || m.panel == nil {
		return false
	}
	switch ev.Name {
	case fyne.KeyDown:
		m.panel.MoveActive(1)
		return true
	case fyne.KeyUp:
		m.panel.MoveActive(-1)
		return true
	case fyne.KeyReturn, fyne.KeyEnter:
		if _, ok := m.panel.ActiveOption(); ok {
			m.panel.PickActive()
			return true
		}
	case fyne.KeyEscape:
		m.Close()
		return true
	}
	return false
}

func (m *Mentions) mentionOptions(opts []MentionOption) []SelectOption {
	out := make([]SelectOption, 0, len(opts))
	for _, o := range opts {
		if o.Label == "" {
			continue
		}
		out = append(out, SelectOption{Label: o.Label, Value: o.Value})
	}
	return out
}

// updateTrigger 解析文本中最后一个未闭合的 @ 查询，并刷新候选列表。
func (m *Mentions) updateTrigger(text string) {
	at := strings.LastIndex(text, "@")
	if at < 0 {
		m.Close()
		return
	}
	tail := text[at+1:]
	// 查询词到第一个空白字符为止。
	end := len(tail)
	for i, r := range tail {
		if unicode.IsSpace(r) {
			end = i
			break
		}
	}
	query := strings.ToLower(tail[:end])
	m.mu.RLock()
	disabled := m.cfg.Disabled
	all := append([]MentionOption(nil), m.cfg.Options...)
	m.mu.RUnlock()
	if disabled {
		return
	}
	filtered := make([]SelectOption, 0, len(all))
	for _, o := range all {
		if o.Label == "" {
			continue
		}
		if query == "" || strings.Contains(strings.ToLower(o.Label), query) || strings.Contains(strings.ToLower(o.Value), query) {
			filtered = append(filtered, SelectOption{Label: o.Label, Value: o.Value})
		}
	}
	if len(filtered) == 0 {
		m.Close()
		return
	}
	if m.PopupOpen() && m.panel != nil {
		m.mu.Lock()
		m.triggerAt = at
		m.mu.Unlock()
		m.panel.SetOptions(filtered)
		m.resizePopup(filtered)
		return
	}
	m.showOptions(filtered, at)
}

func (m *Mentions) showOptions(opts []SelectOption, triggerAt int) {
	if len(opts) == 0 {
		m.Close()
		return
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(m)
	if c == nil {
		return
	}
	panel := newSelectDropdown(opts, map[string]bool{}, false, func(opt SelectOption) {
		m.pick(opt)
	})
	panel.SetOnClose(func() { m.Close() })
	m.panel = panel
	m.mu.Lock()
	m.triggerAt = triggerAt
	m.mu.Unlock()
	w := m.Size().Width
	if w < 220 {
		w = 220
	}
	if w > 360 {
		w = 360
	}
	m.popupW = w
	rows := len(opts)
	panel.Resize(fyne.NewSize(w, float32(rows)*selectRowH+8))
	sc := container.NewVScroll(panel)
	m.scrl = sc
	listH := panel.idealHeight()
	sc.SetMinSize(fyne.NewSize(w, listH))
	pm := widget.NewPopUp(sc, c)
	pm.Resize(fyne.NewSize(w, listH))
	m.popup = pm
	pm.ShowAtRelativePosition(popupAnchorPos(m, fyne.NewSize(w, listH)), m)
}

func (m *Mentions) resizePopup(opts []SelectOption) {
	if m.popup == nil || m.panel == nil || m.scrl == nil {
		return
	}
	w := m.popupW
	if w < 220 {
		w = 220
	}
	n := len(opts)
	if n < 1 {
		n = 1
	}
	fullH := float32(n)*selectRowH + 8
	listH := fullH
	if n > 8 {
		listH = 8*selectRowH + 8
	}
	m.panel.Resize(fyne.NewSize(w, fullH))
	m.scrl.SetMinSize(fyne.NewSize(w, listH))
	m.popup.Resize(fyne.NewSize(w, listH))
	m.popup.ShowAtRelativePosition(popupAnchorPos(m, fyne.NewSize(w, listH)), m)
}

// pick 将候选插入文本：替换从 @ 到当前查询词末尾的片段，并追加空格。
func (m *Mentions) pick(opt SelectOption) {
	text := m.Text()
	m.mu.RLock()
	triggerAt := m.triggerAt
	cbChange := m.cfg.OnChanged
	cbMention := m.cfg.OnMentioned
	m.mu.RUnlock()
	insert := "@" + opt.Label + " "
	var next string
	if triggerAt >= 0 && triggerAt <= len(text) && strings.HasPrefix(text[triggerAt:], "@") {
		tail := text[triggerAt+1:]
		end := len(tail)
		for i, r := range tail {
			if unicode.IsSpace(r) {
				end = i
				break
			}
		}
		next = text[:triggerAt] + insert + tail[end:]
	} else {
		next = text + insert
	}
	m.mu.Lock()
	m.suppress = true
	m.mu.Unlock()
	m.input.SetText(next)
	m.mu.Lock()
	m.suppress = false
	m.mu.Unlock()
	m.Close()
	if cbChange != nil {
		cbChange(next)
	}
	if cbMention != nil {
		cbMention(MentionOption{Label: opt.Label, Value: opt.Value})
	}
}

func (m *Mentions) CreateRenderer() fyne.WidgetRenderer {
	if m.render == nil {
		m.render = &mentionsRenderer{owner: m}
	}
	return m.render
}

func (m *Mentions) Tapped(*fyne.PointEvent)        {}
func (m *Mentions) MouseIn(*desktop.MouseEvent)    {}
func (m *Mentions) MouseMoved(*desktop.MouseEvent) {}
func (m *Mentions) MouseOut()                      {}
func (m *Mentions) Cursor() desktop.Cursor         { return desktop.DefaultCursor }

type mentionsRenderer struct{ owner *Mentions }

func (r *mentionsRenderer) Layout(size fyne.Size) {
	r.owner.input.Resize(size)
	r.owner.input.Move(fyne.NewPos(0, 0))
}
func (r *mentionsRenderer) MinSize() fyne.Size { return r.owner.input.MinSize() }
func (r *mentionsRenderer) Refresh() {
	r.owner.input.Refresh()
	r.Layout(r.owner.Size())
}
func (r *mentionsRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.input}
}
func (r *mentionsRenderer) Destroy() {}
