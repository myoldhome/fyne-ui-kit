package fyneui

import (
	"fmt"
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// TourStep 是引导步骤：目标控件、标题与说明。
type TourStep struct {
	Title       string
	Description string
	Target      fyne.CanvasObject // 气泡锚定的目标；为空时居中展示
}

// TourConfig 是漫游引导配置（对应 Ant Design Tour）。
type TourConfig struct {
	Steps    []TourStep
	Width    float32 // 气泡宽度，默认 320
	OnChange func(index int)
	OnFinish func()
	OnClose  func()
}

// Tour 是分步引导气泡：按目标控件定位，提供进度、上一步/下一步/完成与关闭。
type Tour struct {
	mu     sync.Mutex
	cfg    TourConfig
	index  int
	popup  *widget.PopUp
	active bool
}

// NewTour 创建引导。
func NewTour(cfg TourConfig) *Tour {
	if cfg.Width <= 0 {
		cfg.Width = 320
	}
	cfg.Steps = append([]TourStep(nil), cfg.Steps...)
	return &Tour{cfg: cfg}
}

// Current 返回当前步骤下标。
func (t *Tour) Current() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.index
}

// Len 返回步骤数。
func (t *Tour) Len() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.cfg.Steps)
}

// PopupOpen 返回引导气泡是否打开。
func (t *Tour) PopupOpen() bool {
	t.mu.Lock()
	pm := t.popup
	t.mu.Unlock()
	return pm != nil && pm.Visible()
}

// SetSteps 替换步骤列表；若正在显示则回到第一步重新展示。
func (t *Tour) SetSteps(steps []TourStep) {
	cp := append([]TourStep(nil), steps...)
	t.mu.Lock()
	t.cfg.Steps = cp
	t.index = 0
	active := t.active
	t.mu.Unlock()
	if active {
		t.show(0)
	}
}

// Open 打开引导并从第一步开始。
func (t *Tour) Open() {
	t.mu.Lock()
	n := len(t.cfg.Steps)
	t.index = 0
	t.mu.Unlock()
	if n == 0 {
		return
	}
	t.show(0)
}

// Close 关闭引导；若由用户主动关闭则触发 OnClose。
func (t *Tour) Close() {
	t.closeWith(true)
}

func (t *Tour) closeWith(notify bool) {
	t.mu.Lock()
	pm := t.popup
	t.popup = nil
	t.active = false
	cb := t.cfg.OnClose
	t.mu.Unlock()
	if pm != nil {
		pm.Hide()
	}
	if notify && cb != nil {
		cb()
	}
}

// Prev 上一步；已在第一步时忽略。
func (t *Tour) Prev() {
	t.mu.Lock()
	if t.index <= 0 || len(t.cfg.Steps) == 0 {
		t.mu.Unlock()
		return
	}
	next := t.index - 1
	t.mu.Unlock()
	t.show(next)
}

// Next 下一步；最后一步时完成并关闭，触发 OnFinish。
func (t *Tour) Next() {
	t.mu.Lock()
	n := len(t.cfg.Steps)
	if t.index+1 >= n {
		cb := t.cfg.OnFinish
		t.mu.Unlock()
		t.closeWith(false)
		if cb != nil {
			cb()
		}
		return
	}
	next := t.index + 1
	t.mu.Unlock()
	t.show(next)
}

func (t *Tour) show(idx int) {
	t.mu.Lock()
	n := len(t.cfg.Steps)
	if n == 0 || idx < 0 || idx >= n {
		t.mu.Unlock()
		return
	}
	t.index = idx
	t.active = true
	old := t.popup
	t.popup = nil
	step := t.cfg.Steps[idx]
	width := t.cfg.Width
	prevCb := t.cfg.OnChange
	t.mu.Unlock()
	if old != nil {
		old.Hide()
	}

	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	var canvasObj fyne.Canvas
	if step.Target != nil {
		canvasObj = app.Driver().CanvasForObject(step.Target)
	}
	if canvasObj == nil {
		wins := app.Driver().AllWindows()
		if len(wins) == 0 {
			return
		}
		canvasObj = wins[len(wins)-1].Canvas()
	}
	if canvasObj == nil {
		return
	}
	p := paletteCurrent()
	if tw, ok := step.Target.(fyne.Widget); ok && tw != nil {
		p = paletteOfWidget(tw)
	}
	innerW := width - 32
	content := t.buildCard(idx, n, step, innerW, p)
	card := NewCard(CardConfig{Content: content, Padding: 16})
	ps := card.MinSize()
	if ps.Width < width {
		ps.Width = width
	}
	ps = fyne.NewSize(width, card.MinSize().Height)
	pm := widget.NewPopUp(card, canvasObj)
	pm.Resize(ps)
	t.mu.Lock()
	t.popup = pm
	t.mu.Unlock()
	if step.Target != nil {
		pm.ShowAtRelativePosition(popupAnchorPos(step.Target, ps), step.Target)
	} else {
		cs := canvasObj.Size()
		pm.ShowAtPosition(fyne.NewPos((cs.Width-ps.Width)/2, (cs.Height-ps.Height)/2))
	}
	if prevCb != nil {
		prevCb(idx)
	}
}

func (t *Tour) buildCard(idx, total int, step TourStep, innerW float32, p uikit.Token) fyne.CanvasObject {
	progress := textObj(fmt.Sprintf("%d / %d", idx+1, total), uikit.FS12, p.Text3, false)
	closeBtn := NewIconButton(IconButtonConfig{Icon: IconX, Size: 14, Box: 24, OnTapped: t.Close})
	header := Row(8, progress, HSpace(maxF(0, innerW-progress.MinSize().Width-closeBtn.MinSize().Width-8)), closeBtn)
	// 上面的 Row 以 MinSize 排布，用固定间距模拟右对齐。
	headerTitle := tourWrapText(step.Title, uikit.FS16, true, innerW, p.Text)
	desc := tourWrapText(step.Description, uikit.FS13, false, innerW, p.Text2)
	prevBtn := NewButton(ButtonConfig{Text: "上一步", Type: ButtonDefault, Size: SizeSmall, OnTapped: t.Prev, Disabled: idx == 0})
	nextText := "下一步"
	if idx == total-1 {
		nextText = "完成"
	}
	nextBtn := NewButton(ButtonConfig{Text: nextText, Type: ButtonPrimary, Size: SizeSmall, OnTapped: t.Next})
	spacerW := innerW - prevBtn.MinSize().Width - nextBtn.MinSize().Width - 8
	footer := Row(8, prevBtn, HSpace(maxF(0, spacerW)), nextBtn)
	items := make([]fyne.CanvasObject, 0, 6)
	items = append(items, header)
	if headerTitle != nil {
		items = append(items, headerTitle)
	}
	if desc != nil {
		items = append(items, desc)
	}
	items = append(items, footer)
	return Col(12, items...)
}

func tourWrapText(text string, size float32, bold bool, maxW float32, col color.Color) fyne.CanvasObject {
	if text == "" {
		return nil
	}
	lines := wrapLines(text, size, maxW)
	objs := make([]fyne.CanvasObject, len(lines))
	for i, ln := range lines {
		objs[i] = textObj(ln, size, col, bold)
	}
	return Col(4, objs...)
}

func maxF(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
