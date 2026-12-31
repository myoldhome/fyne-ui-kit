package fyneui

import (
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// AutoCompleteConfig 是自动完成输入框配置（对应 Ant Design AutoComplete）。
type AutoCompleteConfig struct {
	Options     []string
	Value       string
	Placeholder string
	Disabled    bool
	Size        Size
	OnChanged   func(string)
	OnSelected  func(string)
}

// AutoComplete 是带下拉候选列表的输入框。
type AutoComplete struct {
	widget.BaseWidget
	mu       sync.RWMutex
	cfg      AutoCompleteConfig
	input    *Input
	popup    *widget.PopUp
	panel    *selectDropdown
	scrl     *container.Scroll
	popupW   float32
	suppress bool
	render   *autoCompleteRenderer
}

var (
	_ fyne.Tappable      = (*AutoComplete)(nil)
	_ desktop.Hoverable  = (*AutoComplete)(nil)
	_ desktop.Cursorable = (*AutoComplete)(nil)
)

// NewAutoComplete 创建自动完成输入框。
func NewAutoComplete(cfg AutoCompleteConfig) *AutoComplete {
	a := &AutoComplete{cfg: cfg}
	a.input = NewInput(InputConfig{
		Placeholder: cfg.Placeholder,
		Text:        cfg.Value,
		Disabled:    cfg.Disabled,
		Size:        cfg.Size,
		AllowClear:  true,
	})
	a.input.SetOnChanged(func(s string) {
		a.mu.RLock()
		suppress := a.suppress
		cb := a.cfg.OnChanged
		a.mu.RUnlock()
		if suppress {
			return
		}
		if cb != nil {
			cb(s)
		}
		a.updateSuggestions(s)
	})
	a.input.SetOnSubmitted(func(s string) {
		a.mu.RLock()
		cb := a.cfg.OnSelected
		a.mu.RUnlock()
		a.Close()
		if cb != nil {
			cb(s)
		}
	})
	a.input.setKeyHandler(func(ev *fyne.KeyEvent) bool { return a.handleKey(ev) })
	a.ExtendBaseWidget(a)
	return a
}

// handleKey 在输入框内拦截上下键选择候选、回车确认与 Esc 关闭。
func (a *AutoComplete) handleKey(ev *fyne.KeyEvent) bool {
	if ev == nil || a.panel == nil {
		return false
	}
	switch ev.Name {
	case fyne.KeyDown:
		a.panel.MoveActive(1)
		return true
	case fyne.KeyUp:
		a.panel.MoveActive(-1)
		return true
	case fyne.KeyReturn, fyne.KeyEnter:
		if _, ok := a.panel.ActiveOption(); ok {
			a.panel.PickActive()
			return true
		}
	case fyne.KeyEscape:
		a.Close()
		return true
	}
	return false
}

// Text 返回当前输入文本。
func (a *AutoComplete) Text() string {
	if a.input == nil {
		return ""
	}
	return a.input.Text()
}

// SetText 设置输入文本（不触发 OnChanged / OnSelected）。
func (a *AutoComplete) SetText(s string) {
	a.mu.Lock()
	a.suppress = true
	a.mu.Unlock()
	a.input.SetText(s)
	a.mu.Lock()
	a.suppress = false
	a.mu.Unlock()
	a.Close()
}

// SetOptions 替换候选列表。
func (a *AutoComplete) SetOptions(opts []string) {
	a.mu.Lock()
	a.cfg.Options = append([]string(nil), opts...)
	a.mu.Unlock()
	if a.PopupOpen() {
		a.updateSuggestions(a.Text())
	}
}

// SetDisabled 切换禁用态。
func (a *AutoComplete) SetDisabled(v bool) {
	a.mu.Lock()
	a.cfg.Disabled = v
	a.mu.Unlock()
	a.input.SetDisabled(v)
	if v {
		a.Close()
	}
	a.Refresh()
}

// PopupOpen 返回候选弹层是否打开。
func (a *AutoComplete) PopupOpen() bool {
	if !popupShowing(a.popup) {
		a.popup = nil
		a.panel = nil
		a.scrl = nil
	}
	return a.popup != nil
}

// Open 打开候选列表。
func (a *AutoComplete) Open() {
	a.mu.RLock()
	disabled := a.cfg.Disabled
	out := append([]string(nil), a.cfg.Options...)
	a.mu.RUnlock()
	if disabled {
		return
	}
	a.showOptions(out)
}

// Close 关闭候选列表。
func (a *AutoComplete) Close() {
	if a.popup != nil {
		a.popup.Hide()
	}
	a.popup = nil
	a.panel = nil
	a.scrl = nil
}

func (a *AutoComplete) filtered(q string) []SelectOption {
	a.mu.RLock()
	opts := append([]string(nil), a.cfg.Options...)
	a.mu.RUnlock()
	q = strings.ToLower(strings.TrimSpace(q))
	out := make([]SelectOption, 0, len(opts))
	for _, o := range opts {
		if q == "" || strings.Contains(strings.ToLower(o), q) {
			out = append(out, SelectOption{Label: o, Value: o})
		}
	}
	return out
}

func (a *AutoComplete) updateSuggestions(q string) {
	if strings.TrimSpace(q) == "" {
		a.Close()
		return
	}
	a.mu.RLock()
	disabled := a.cfg.Disabled
	a.mu.RUnlock()
	if disabled {
		return
	}
	opts := a.filtered(q)
	if len(opts) == 0 {
		a.Close()
		return
	}
	if a.PopupOpen() && a.panel != nil {
		a.panel.SetOptions(opts)
		a.resizePopup(opts)
		return
	}
	a.showOptionsPane(opts)
}

func (a *AutoComplete) showOptions(s []string) {
	opts := make([]SelectOption, 0, len(s))
	for _, o := range s {
		opts = append(opts, SelectOption{Label: o, Value: o})
	}
	if len(opts) == 0 {
		a.Close()
		return
	}
	a.showOptionsPane(opts)
}

func (a *AutoComplete) showOptionsPane(opts []SelectOption) {
	c := fyne.CurrentApp().Driver().CanvasForObject(a)
	if c == nil {
		return
	}
	selected := map[string]bool{}
	if t := a.Text(); t != "" {
		selected[t] = true
	}
	panel := newSelectDropdown(opts, selected, false, func(opt SelectOption) {
		a.mu.Lock()
		a.suppress = true
		cbSel := a.cfg.OnSelected
		cbChange := a.cfg.OnChanged
		a.mu.Unlock()
		a.input.SetText(opt.Label)
		a.mu.Lock()
		a.suppress = false
		a.mu.Unlock()
		a.Close()
		if cbChange != nil {
			cbChange(opt.Label)
		}
		if cbSel != nil {
			cbSel(opt.Label)
		}
	})
	panel.SetOnClose(func() { a.Close() })
	a.panel = panel
	w := a.Size().Width
	if w < 220 {
		w = 220
	}
	a.popupW = w
	rows := len(opts)
	if rows < 1 {
		rows = 1
	}
	panel.Resize(fyne.NewSize(w, float32(rows)*selectRowH+8))
	sc := container.NewVScroll(panel)
	a.scrl = sc
	listH := panel.idealHeight()
	sc.SetMinSize(fyne.NewSize(w, listH))
	pm := widget.NewPopUp(sc, c)
	pm.Resize(fyne.NewSize(w, listH))
	a.popup = pm
	pm.ShowAtRelativePosition(popupAnchorPos(a, fyne.NewSize(w, listH)), a)
}

func (a *AutoComplete) resizePopup(opts []SelectOption) {
	if a.popup == nil || a.panel == nil || a.scrl == nil {
		return
	}
	w := a.popupW
	if w < 220 {
		w = 220
	}
	n := len(opts)
	rows := n
	if rows < 1 {
		rows = 1
	}
	fullH := float32(rows)*selectRowH + 8
	listH := float32(n)*selectRowH + 8
	if n > 8 {
		listH = 8*selectRowH + 8
	}
	if listH < selectRowH+8 {
		listH = selectRowH + 8
	}
	a.panel.Resize(fyne.NewSize(w, fullH))
	a.scrl.SetMinSize(fyne.NewSize(w, listH))
	a.popup.Resize(fyne.NewSize(w, listH))
	a.popup.ShowAtRelativePosition(popupAnchorPos(a, fyne.NewSize(w, listH)), a)
}

func (a *AutoComplete) CreateRenderer() fyne.WidgetRenderer {
	if a.render == nil {
		a.render = &autoCompleteRenderer{owner: a}
	}
	return a.render
}

func (a *AutoComplete) Tapped(*fyne.PointEvent)        {}
func (a *AutoComplete) MouseIn(*desktop.MouseEvent)    {}
func (a *AutoComplete) MouseMoved(*desktop.MouseEvent) {}
func (a *AutoComplete) MouseOut()                      {}
func (a *AutoComplete) Cursor() desktop.Cursor         { return desktop.DefaultCursor }

type autoCompleteRenderer struct{ owner *AutoComplete }

func (r *autoCompleteRenderer) Layout(size fyne.Size) {
	r.owner.input.Resize(size)
	r.owner.input.Move(fyne.NewPos(0, 0))
}
func (r *autoCompleteRenderer) MinSize() fyne.Size { return r.owner.input.MinSize() }
func (r *autoCompleteRenderer) Refresh() {
	r.owner.input.Refresh()
	r.Layout(r.owner.Size())
}
func (r *autoCompleteRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.input}
}
func (r *autoCompleteRenderer) Destroy() {}
