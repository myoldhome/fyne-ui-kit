package fyneui

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

const (
	taskRowHeight  float32 = 56
	taskBadgeWidth float32 = 58
)

// TaskPanelConfig 是任务面板配置。按钮的默认行为直接作用于 Task（停止 / 重试），
// 如需在示例层接管（例如把重试产生的新任务加入列表）可提供回调。
type TaskPanelConfig struct {
	EmptyText string // 无任务时的空态文案，默认「暂无任务」
	OnSelect  func(task *Task)
	OnStop    func(task *Task)
	OnRetry   func(task *Task)
}

// TaskPanel 展示后台任务列表：状态徽标、名称/命令、开始时间、耗时（运行中每秒刷新）、
// 停止/重试操作与选中高亮（AccentSoft）。
type TaskPanel struct {
	widget.BaseWidget
	cfg          TaskPanelConfig
	tasks        []*Task
	selected     *Task
	render       *taskPanelRenderer
	emptyTextSet bool
	localeSub    *localeSubscription
}

// NewTaskPanel 创建任务面板。EmptyText 为空时使用当前 locale 的 taskpanel.empty 文案。
func NewTaskPanel(cfg TaskPanelConfig) *TaskPanel {
	textSet := cfg.EmptyText != ""
	if !textSet {
		cfg.EmptyText = LocaleText(LocaleKeyTaskPanelEmpty)
	}
	p := &TaskPanel{cfg: cfg, emptyTextSet: textSet}
	p.ExtendBaseWidget(p)
	return p
}

// SetTasks 替换任务列表并重建行。
func (p *TaskPanel) SetTasks(tasks []*Task) {
	p.tasks = append([]*Task(nil), tasks...)
	if p.selected != nil {
		found := false
		for _, t := range p.tasks {
			if t == p.selected {
				found = true
				break
			}
		}
		if !found {
			p.selected = nil
		}
	}
	if p.render != nil {
		p.render.rebuild()
	}
}

// RefreshTask 刷新单个任务行的状态、耗时与操作按钮。
func (p *TaskPanel) RefreshTask(task *Task) {
	if p.render == nil {
		return
	}
	p.render.refreshTask(task)
}

// Tasks 返回当前任务列表副本。
func (p *TaskPanel) Tasks() []*Task {
	return append([]*Task(nil), p.tasks...)
}

// Selected 返回当前选中的任务（未选中为 nil）。
func (p *TaskPanel) Selected() *Task { return p.selected }

// Select 以编程方式选中任务并触发 OnSelect 回调；传 nil 清除选中。
func (p *TaskPanel) Select(task *Task) {
	if p.selected == task {
		return
	}
	p.selected = task
	if p.render != nil {
		p.render.rebuild()
	}
	if p.cfg.OnSelect != nil {
		p.cfg.OnSelect(task)
	}
}

// CreateRenderer 创建任务面板渲染器。
func (p *TaskPanel) CreateRenderer() fyne.WidgetRenderer {
	if p.render == nil {
		r := &taskPanelRenderer{owner: p}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
		r.box = container.NewVBox()
		r.scroll = container.NewVScroll(r.box)
		if !p.emptyTextSet {
			p.cfg.EmptyText = LocaleText(LocaleKeyTaskPanelEmpty)
		}
		r.empty = NewEmpty(EmptyConfig{Text: p.cfg.EmptyText})
		p.localeSub = subscribeLocaleChange(func() {
			if p.emptyTextSet || p.render == nil || p.render.empty == nil {
				return
			}
			text := LocaleText(LocaleKeyTaskPanelEmpty)
			p.cfg.EmptyText = text
			p.render.empty.SetText(text)
		})
		p.render = r
		r.rebuild()
		r.startTicker()
	}
	return p.render
}

type taskPanelRenderer struct {
	owner  *TaskPanel
	bg     *canvas.Rectangle
	box    *fyne.Container
	scroll *container.Scroll
	empty  *Empty
	rows   []*taskRow
	stop   chan struct{}
}

func (r *taskPanelRenderer) syncBg() {
	if r.owner == nil {
		return
	}
	tok := paletteOfWidget(r.owner)
	r.bg.FillColor = tok.Surface0
	r.bg.StrokeColor = tok.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusMD
	r.bg.Refresh()
}

func (r *taskPanelRenderer) rebuild() {
	r.syncBg()
	r.rows = r.rows[:0]
	objs := make([]fyne.CanvasObject, 0, len(r.owner.tasks))
	for _, task := range r.owner.tasks {
		row := newTaskRow(r.owner, task)
		row.setSelected(r.owner.selected == task)
		r.rows = append(r.rows, row)
		objs = append(objs, row)
	}
	r.box.Objects = objs
	r.box.Refresh()
	if len(objs) == 0 {
		r.empty.Show()
	} else {
		r.empty.Hide()
	}
	r.scroll.Refresh()
}

func (r *taskPanelRenderer) rowOf(task *Task) *taskRow {
	for _, row := range r.rows {
		if row.task == task {
			return row
		}
	}
	return nil
}

func (r *taskPanelRenderer) refreshTask(task *Task) {
	if task == nil {
		r.rebuild()
		return
	}
	if row := r.rowOf(task); row != nil {
		row.sync()
		row.Refresh()
	}
}

func (r *taskPanelRenderer) updateDurations() {
	anyRunning := false
	for _, row := range r.rows {
		if row.task.Status() == TaskRunning {
			anyRunning = true
			row.setDuration(time.Since(row.task.StartedAt()))
		}
	}
	_ = anyRunning
}

func (r *taskPanelRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	inner := fyne.NewSize(size.Width-2, size.Height-2)
	r.scroll.Resize(inner)
	r.scroll.Move(fyne.NewPos(1, 1))
	r.empty.Resize(inner)
	r.empty.Move(fyne.NewPos(1, 1))
}

func (r *taskPanelRenderer) MinSize() fyne.Size {
	return fyne.NewSize(360, 120)
}

func (r *taskPanelRenderer) Refresh() {
	r.syncBg()
	for _, row := range r.rows {
		row.sync()
		row.Refresh()
	}
}

func (r *taskPanelRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.scroll, r.empty}
}

func (r *taskPanelRenderer) Destroy() {
	if r.stop != nil {
		close(r.stop)
		r.stop = nil
	}
	if r.owner != nil && r.owner.localeSub != nil {
		r.owner.localeSub.stop()
		r.owner.localeSub = nil
	}
}

// startTicker 每秒刷新运行中任务的耗时。
func (r *taskPanelRenderer) startTicker() {
	r.stop = make(chan struct{})
	go func(stop chan struct{}) {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				hasRunning := false
				for _, row := range r.rows {
					if row.task.Status() == TaskRunning {
						hasRunning = true
						break
					}
				}
				if !hasRunning {
					continue
				}
				fyne.Do(func() {
					select {
					case <-stop:
						return
					default:
					}
					r.owner.Refresh()
				})
			}
		}
	}(r.stop)
}

// taskStatusColors 返回状态徽标的前景色与浅底色。
func taskStatusColors(tok uikit.Token, s TaskStatus) (fg, soft color.Color) {
	switch s {
	case TaskRunning:
		return tok.Accent, tok.AccentSoft
	case TaskSucceeded:
		fg, soft, _, _ = statusColors(tok, StatusSuccess)
		return fg, soft
	case TaskFailed:
		fg, soft, _, _ = statusColors(tok, StatusError)
		return fg, soft
	case TaskCanceled:
		return tok.Text3, tok.Track
	default:
		return tok.Text3, tok.Track
	}
}

func formatTaskDuration(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	total := int(d.Seconds())
	return fmt.Sprintf("%dm%02ds", total/60, total%60)
}

// taskRow 是任务面板的单行（高 56px）。
type taskRow struct {
	widget.BaseWidget
	panel  *TaskPanel
	task   *Task
	hover  bool
	chosen bool

	bg       *canvas.Rectangle
	badgeBg  *canvas.Rectangle
	badgeTxt *canvas.Text
	name     *canvas.Text
	cmd      *canvas.Text
	start    *canvas.Text
	dur      *canvas.Text
	stopBtn  *Button
	retryBtn *Button

	rawName string
	rawCmd  string
}

var (
	_ fyne.Tappable     = (*taskRow)(nil)
	_ desktop.Hoverable = (*taskRow)(nil)
)

func newTaskRow(p *TaskPanel, task *Task) *taskRow {
	r := &taskRow{panel: p, task: task}
	r.ExtendBaseWidget(r)
	return r
}

func (r *taskRow) CreateRenderer() fyne.WidgetRenderer {
	r.bg = newRoundRect(color.Transparent, color.Transparent, 0, 0)
	r.badgeBg = newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM)
	r.badgeTxt = textObj("", uikit.FS11, color.Black, false)
	r.badgeTxt.Alignment = fyne.TextAlignCenter
	r.name = textObj("", uikit.FS13, color.Black, true)
	r.cmd = textObj("", uikit.FS12, color.Black, false)
	r.start = textObj("", uikit.FS12, color.Black, false)
	r.dur = textObj("", uikit.FS12, color.Black, false)
	r.stopBtn = NewButton(ButtonConfig{Text: "停止", Size: SizeSmall, Danger: true, OnTapped: func() {
		if r.panel.cfg.OnStop != nil {
			r.panel.cfg.OnStop(r.task)
		} else {
			r.task.Stop()
		}
	}})
	r.retryBtn = NewButton(ButtonConfig{Text: "重试", Size: SizeSmall, OnTapped: func() {
		if r.panel.cfg.OnRetry != nil {
			r.panel.cfg.OnRetry(r.task)
		} else {
			r.task.Retry()
		}
	}})
	r.sync()
	return &taskRowRenderer{owner: r}
}

func (r *taskRow) setSelected(v bool) {
	r.chosen = v
	r.sync()
	if r.bg != nil {
		r.bg.Refresh()
	}
}

func (r *taskRow) setDuration(d time.Duration) {
	if r.dur == nil {
		return
	}
	r.dur.Text = formatTaskDuration(d)
	r.dur.Refresh()
}

func (r *taskRow) sync() {
	if r.bg == nil || r.task == nil {
		return
	}
	tok := paletteOfWidget(r)
	switch {
	case r.chosen:
		r.bg.FillColor = tok.AccentSoft
	case r.hover:
		r.bg.FillColor = tok.Hover
	default:
		r.bg.FillColor = color.Transparent
	}
	r.bg.Refresh()

	status := r.task.Status()
	fg, soft := taskStatusColors(tok, status)
	r.badgeBg.FillColor = soft
	r.badgeBg.CornerRadius = uikit.RadiusSM
	r.badgeBg.Refresh()
	r.badgeTxt.Text = status.String()
	r.badgeTxt.Color = fg
	r.badgeTxt.Refresh()

	cfg := r.task.Config()
	r.rawName = summarizeTaskText(cfg.Name, 160)
	r.rawCmd = summarizeTaskText(cfg.Command, 400)
	if len(cfg.Args) > 0 {
		r.rawCmd = summarizeTaskText(cfg.Command+" "+joinArgs(cfg.Args), 400)
	}
	r.name.Color = tok.Text
	r.cmd.Color = tok.Text3
	width := r.Size().Width
	if width <= 0 {
		width = 360
	}
	nameW, _ := taskRowNameWidth(width)
	r.applyTextWidths(nameW)

	started := r.task.StartedAt()
	if started.IsZero() {
		r.start.Text = "—"
	} else {
		r.start.Text = started.Format("15:04:05")
	}
	r.start.Color = tok.Text3
	r.start.Refresh()
	r.dur.Color = tok.Text3
	r.setDuration(r.task.Duration())

	if status == TaskRunning || status == TaskPending {
		r.stopBtn.Show()
	} else {
		r.stopBtn.Hide()
	}
	if status == TaskFailed || status == TaskCanceled {
		r.retryBtn.Show()
	} else {
		r.retryBtn.Hide()
	}
}

// applyTextWidths 按可用像素宽度截断名称与命令行，避免窄面板中文字溢出压到相邻列。
func (r *taskRow) applyTextWidths(nameW float32) {
	if r.name == nil || r.cmd == nil {
		return
	}
	if nameW <= 0 {
		r.name.Text = ""
		r.cmd.Text = ""
	} else {
		r.name.Text = ellipsize(r.rawName, uikit.FS13, true, nameW)
		r.cmd.Text = ellipsize(r.rawCmd, uikit.FS12, false, nameW)
	}
	r.name.Refresh()
	r.cmd.Refresh()
}

// taskRowNameWidth 计算名称/命令行列的可用宽度，以及是否展示右侧的起始时间与耗时列。
// 窄面板（<420px）隐藏起始时间与耗时，为名称留出空间；宽面板展示全部列。
func taskRowNameWidth(width float32) (nameW float32, showMeta bool) {
	left := uikit.Spacing3 + taskBadgeWidth + uikit.Spacing3
	const (
		btnW      float32 = 48
		rightPad  float32 = 12
		btnGap    float32 = 8
		metaW     float32 = 64 + 8 + 60
		colGap    float32 = 8
		metaBreak float32 = 420
	)
	if width >= metaBreak {
		metaStart := width - rightPad - btnW - btnGap - metaW
		nameW = metaStart - colGap - left
		showMeta = true
	} else {
		nameW = width - rightPad - btnW - btnGap - left
		showMeta = false
	}
	if nameW < 0 {
		nameW = 0
	}
	return nameW, showMeta
}

// summarizeTaskText 按 rune 截断过长展示文本并追加省略号。
func summarizeTaskText(s string, maxRunes int) string {
	rs := []rune(s)
	if len(rs) <= maxRunes {
		return s
	}
	return string(rs[:maxRunes-1]) + "…"
}

func joinArgs(args []string) string {
	out := ""
	for i, a := range args {
		if i > 0 {
			out += " "
		}
		out += a
	}
	return out
}

func (r *taskRow) Tapped(*fyne.PointEvent) {
	r.panel.Select(r.task)
}

func (r *taskRow) MouseIn(*desktop.MouseEvent) {
	r.hover = true
	r.sync()
	r.bg.Refresh()
}

func (r *taskRow) MouseMoved(*desktop.MouseEvent) {}

func (r *taskRow) MouseOut() {
	r.hover = false
	r.sync()
	r.bg.Refresh()
}

type taskRowRenderer struct {
	owner *taskRow
}

func (r *taskRowRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.bg.Resize(size)
	o.bg.Move(fyne.NewPos(0, 0))

	bh := float32(22)
	bx, by := uikit.Spacing3, (size.Height-bh)/2
	o.badgeBg.Resize(fyne.NewSize(taskBadgeWidth, bh))
	o.badgeBg.Move(fyne.NewPos(bx, by))
	o.badgeTxt.Resize(fyne.NewSize(taskBadgeWidth, bh))
	o.badgeTxt.Move(fyne.NewPos(bx, by+(bh-o.badgeTxt.MinSize().Height)/2))

	left := bx + taskBadgeWidth + uikit.Spacing3
	nameW, showMeta := taskRowNameWidth(size.Width)
	o.applyTextWidths(nameW)
	nl := o.name.MinSize().Height
	o.name.Resize(fyne.NewSize(nameW, nl))
	o.name.Move(fyne.NewPos(left, 10))
	o.cmd.Resize(fyne.NewSize(nameW, o.cmd.MinSize().Height))
	o.cmd.Move(fyne.NewPos(left, 30))

	const btnW float32 = 48
	if showMeta {
		metaStart := size.Width - 12 - btnW - 8 - (64 + 8 + 60)
		o.start.Show()
		o.dur.Show()
		o.start.Resize(fyne.NewSize(64, o.start.MinSize().Height))
		o.start.Move(fyne.NewPos(metaStart, (size.Height-o.start.MinSize().Height)/2))
		durX := metaStart + 64 + uikit.Spacing2
		o.dur.Resize(fyne.NewSize(60, o.dur.MinSize().Height))
		o.dur.Move(fyne.NewPos(durX, (size.Height-o.dur.MinSize().Height)/2))
	} else {
		o.start.Hide()
		o.dur.Hide()
	}

	btnY := (size.Height - uikit.ControlHeightSM) / 2
	retryW := uikit.ControlHeightSM + 16
	stopW := uikit.ControlHeightSM + 16
	retryX := size.Width - 12 - retryW
	stopX := retryX
	if o.retryBtn.Visible() {
		stopX = retryX - uikit.Spacing2 - stopW
	}
	if o.retryBtn.Visible() {
		o.retryBtn.Resize(fyne.NewSize(retryW, uikit.ControlHeightSM))
		o.retryBtn.Move(fyne.NewPos(retryX, btnY))
	}
	if o.stopBtn.Visible() {
		o.stopBtn.Resize(fyne.NewSize(stopW, uikit.ControlHeightSM))
		o.stopBtn.Move(fyne.NewPos(stopX, btnY))
	}
}

func (r *taskRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(260, taskRowHeight)
}

func (r *taskRowRenderer) Refresh() {
	r.owner.sync()
	r.Layout(r.owner.Size())
}

func (r *taskRowRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	return []fyne.CanvasObject{o.bg, o.badgeBg, o.badgeTxt, o.name, o.cmd, o.start, o.dur, o.stopBtn, o.retryBtn}
}

func (r *taskRowRenderer) Destroy() {}
