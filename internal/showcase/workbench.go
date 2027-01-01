package showcase

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func presetOf(name string) fyneui.Preset {
	switch name {
	case "blue":
		return fyneui.PresetBlue
	case "green":
		return fyneui.PresetGreen
	case "orange":
		return fyneui.PresetOrange
	case "red":
		return fyneui.PresetRed
	case "gray":
		return fyneui.PresetGray
	}
	return fyneui.PresetDefault
}

func truncateText(s string, fs float32, bold bool, maxW float32) string {
	if maxW <= 0 || measureText(s, fs, bold).Width <= maxW {
		return s
	}
	r := []rune(s)
	for len(r) > 1 {
		r = r[:len(r)-1]
		if measureText(string(r)+"…", fs, bold).Width <= maxW {
			break
		}
	}
	return string(r) + "…"
}

// pageHead 生成页面标题行：20px 主标题 + 右侧操作按钮（对应 Reims 的 .page-head）。
func pageHead(a *App, title string, actions ...fyne.CanvasObject) fyne.CanvasObject {
	t := newThemeText(title, uikit.FS20, true)
	lh := lineHeightOf(title, uikit.FS20, true)
	tw := measureText(title, uikit.FS20, true).Width
	titleBox := newBoxSize(tw+2, 34, padded(0, (34-lh)/2, 0, 0, t))
	var row fyne.CanvasObject
	if len(actions) > 0 {
		row = container.NewBorder(nil, nil, titleBox, fyneui.Row(8, actions...), layout.NewSpacer())
	} else {
		row = titleBox
	}
	return newBoxSize(0, 34, row)
}

// ── 任务卡片 ────────────────────────────────────────────────────────

type taskCard struct {
	widget.BaseWidget
	app       *App
	task      Task
	bg        *canvas.Rectangle
	title     *canvas.Text
	prioBadge *fyneui.Badge
	projBadge *fyneui.Badge
	lateBadge *fyneui.Badge
	avatar    *fyneui.Avatar
	name      *canvas.Text
	cal       *canvas.Image
	due       *canvas.Text
	doneBtn   *fyneui.IconButton
	delBtn    *fyneui.IconButton
	render    *taskCardRenderer
}

func newTaskCard(a *App, t Task) *taskCard {
	c := &taskCard{app: a, task: t}
	c.prioBadge = fyneui.NewBadge(fyneui.BadgeConfig{Text: t.Priority, Soft: true, Preset: presetOf(priorityPreset(t.Priority))})
	c.projBadge = fyneui.NewBadge(fyneui.BadgeConfig{Text: t.Project, Soft: true, Preset: fyneui.PresetDefault})
	if a.isOverdue(t) {
		c.lateBadge = fyneui.NewBadge(fyneui.BadgeConfig{Text: "已逾期", Soft: true, Preset: fyneui.PresetRed})
	}
	c.avatar = fyneui.NewAvatar(fyneui.AvatarConfig{Text: t.Assignee, Size: 20})
	doneIcon := fyneui.IconCheck
	if t.Status == StatusDone {
		doneIcon = fyneui.IconUndo
	}
	c.doneBtn = fyneui.NewIconButton(fyneui.IconButtonConfig{Icon: doneIcon, Size: 14, Box: 24, OnTapped: func() { a.CompleteTask(t.ID) }})
	c.delBtn = fyneui.NewIconButton(fyneui.IconButtonConfig{Icon: fyneui.IconTrash, Size: 14, Box: 24, Danger: true, OnTapped: func() { a.DeleteTask(t.ID) }})
	c.ExtendBaseWidget(c)
	return c
}

func (c *taskCard) CreateRenderer() fyne.WidgetRenderer {
	p := paletteCurrent()
	c.bg = roundRect(p.Card, p.Border, 1, uikit.RadiusMD)
	c.title = solidText(truncateText(c.task.Title, uikit.FS13, false, 250), uikit.FS13, false, p.Text)
	c.name = solidText(c.task.Assignee, uikit.FS12, false, p.Text2)
	c.due = solidText(shortDay(c.task.Due), uikit.FS12, false, p.Text2)
	c.cal = canvas.NewImageFromResource(fyneui.IconResource(fyneui.IconCalendar, p.Text3))
	c.cal.FillMode = canvas.ImageFillContain
	r := &taskCardRenderer{owner: c}
	c.render = r
	c.apply()
	return r
}

func (c *taskCard) apply() {
	p := paletteCurrent()
	c.bg.FillColor = p.Card
	c.bg.StrokeColor = p.Border
	c.bg.StrokeWidth = 1
	c.bg.CornerRadius = uikit.RadiusMD
	c.bg.Refresh()
	if c.task.Status == StatusDone {
		c.title.Color = p.Text3
	} else {
		c.title.Color = p.Text
	}
	c.title.Refresh()
	c.name.Color = p.Text2
	c.due.Color = p.Text2
	c.name.Refresh()
	c.due.Refresh()
	c.cal.Resource = fyneui.IconResource(fyneui.IconCalendar, p.Text3)
	c.cal.Refresh()
	for _, w := range []fyne.CanvasObject{c.prioBadge, c.projBadge, c.avatar, c.doneBtn, c.delBtn} {
		w.Refresh()
	}
	if c.lateBadge != nil {
		c.lateBadge.Refresh()
	}
	if c.render != nil {
		c.render.Layout(c.Size())
	}
}

type taskCardRenderer struct{ owner *taskCard }

const taskCardHeight float32 = 96

func (r *taskCardRenderer) Layout(size fyne.Size) {
	c := r.owner
	w := size.Width
	c.bg.Resize(size)
	c.bg.Move(fyne.NewPos(0, 0))
	lh := lineHeightOf("中", uikit.FS13, false)
	c.title.Resize(fyne.NewSize(w-24, lh))
	c.title.Move(fyne.NewPos(12, 9))

	x := float32(12)
	for _, b := range []*fyneui.Badge{c.prioBadge, c.projBadge, c.lateBadge} {
		if b == nil {
			continue
		}
		ms := b.MinSize()
		b.Resize(ms)
		b.Move(fyne.NewPos(x, 34))
		x += ms.Width + 6
	}
	// 元信息行：头像 + 姓名 + 日历 + 截止日期 + 行内操作
	const metaY float32 = 63
	c.avatar.Resize(fyne.NewSize(20, 20))
	c.avatar.Move(fyne.NewPos(12, metaY))
	nlh := lineHeightOf("中", uikit.FS12, false)
	c.name.Resize(fyne.NewSize(measureText(c.task.Assignee, uikit.FS12, false).Width+1, nlh))
	c.name.Move(fyne.NewPos(38, metaY+(20-nlh)/2))
	dx := float32(38) + measureText(c.task.Assignee, uikit.FS12, false).Width + 10
	const calSize float32 = 12
	c.cal.Resize(fyne.NewSize(calSize, calSize))
	c.cal.Move(fyne.NewPos(dx, metaY+(20-calSize)/2))
	c.due.Resize(fyne.NewSize(measureText(c.due.Text, uikit.FS12, false).Width+1, nlh))
	c.due.Move(fyne.NewPos(dx+calSize+4, metaY+(20-nlh)/2))
	c.delBtn.Resize(fyne.NewSize(24, 24))
	c.delBtn.Move(fyne.NewPos(w-12-24, metaY-2))
	c.doneBtn.Resize(fyne.NewSize(24, 24))
	c.doneBtn.Move(fyne.NewPos(w-12-24-24, metaY-2))
}

func (r *taskCardRenderer) MinSize() fyne.Size {
	return fyne.NewSize(250, taskCardHeight)
}

func (r *taskCardRenderer) Refresh() {
	r.owner.apply()
}

func (r *taskCardRenderer) Objects() []fyne.CanvasObject {
	c := r.owner
	objs := []fyne.CanvasObject{c.bg, c.title, c.prioBadge, c.projBadge}
	if c.lateBadge != nil {
		objs = append(objs, c.lateBadge)
	}
	objs = append(objs, c.avatar, c.name, c.cal, c.due, c.doneBtn, c.delBtn)
	return objs
}
func (r *taskCardRenderer) Destroy() {}

// ── 看板列 ──────────────────────────────────────────────────────────

type kanbanColumn struct {
	widget.BaseWidget
	title      string
	status     string
	tasks      []Task
	bodyBg     *canvas.Rectangle
	titleTxt   *canvas.Text
	countBadge *fyneui.Badge
	cards      []*taskCard
	emptyTxt   *canvas.Text
	render     *kanbanColumnRenderer
}

func newKanbanColumn(a *App, status string, tasks []Task) *kanbanColumn {
	preset := fyneui.PresetDefault
	switch status {
	case StatusDoing:
		preset = fyneui.PresetBlue
	case StatusDone:
		preset = fyneui.PresetGreen
	}
	c := &kanbanColumn{title: status, status: status, tasks: tasks}
	c.countBadge = fyneui.NewBadge(fyneui.BadgeConfig{Text: strconv.Itoa(len(tasks)), Soft: true, Preset: preset})
	for _, t := range tasks {
		c.cards = append(c.cards, newTaskCard(a, t))
	}
	c.ExtendBaseWidget(c)
	return c
}

func (c *kanbanColumn) CreateRenderer() fyne.WidgetRenderer {
	p := paletteCurrent()
	c.bodyBg = roundRect(p.Surface1, p.Border, 1, uikit.RadiusLG)
	c.titleTxt = solidText(c.title, uikit.FS13, true, p.Text2)
	c.emptyTxt = solidText("暂无任务", uikit.FS12, false, p.Text3)
	if len(c.cards) > 0 {
		c.emptyTxt.Hide()
	}
	r := &kanbanColumnRenderer{owner: c}
	c.render = r
	c.apply()
	return r
}

func (c *kanbanColumn) bodyHeight() float32 {
	if len(c.cards) == 0 {
		return 44 + 16
	}
	return float32(len(c.cards))*taskCardHeight + float32(len(c.cards)-1)*8 + 16
}

func (c *kanbanColumn) apply() {
	p := paletteCurrent()
	c.bodyBg.FillColor = p.Surface1
	c.bodyBg.StrokeColor = p.Border
	c.bodyBg.StrokeWidth = 1
	c.bodyBg.CornerRadius = uikit.RadiusLG
	c.bodyBg.Refresh()
	c.titleTxt.Color = p.Text2
	c.titleTxt.Refresh()
	c.emptyTxt.Color = p.Text3
	c.emptyTxt.Refresh()
	c.countBadge.Refresh()
	for _, card := range c.cards {
		card.Refresh()
	}
	if c.render != nil {
		c.render.Layout(c.Size())
	}
}

type kanbanColumnRenderer struct{ owner *kanbanColumn }

func (r *kanbanColumnRenderer) Layout(size fyne.Size) {
	c := r.owner
	w := size.Width
	const headH float32 = 28
	c.titleTxt.Resize(fyne.NewSize(measureText(c.title, uikit.FS13, true).Width+1, lineHeightOf("中", uikit.FS13, true)))
	c.titleTxt.Move(fyne.NewPos(2, (headH-lineHeightOf("中", uikit.FS13, true))/2))
	bm := c.countBadge.MinSize()
	c.countBadge.Resize(bm)
	c.countBadge.Move(fyne.NewPos(2+measureText(c.title, uikit.FS13, true).Width+8, (headH-bm.Height)/2))
	bh := c.bodyHeight()
	c.bodyBg.Resize(fyne.NewSize(w, bh))
	c.bodyBg.Move(fyne.NewPos(0, headH))
	if len(c.cards) == 0 {
		c.emptyTxt.Resize(fyne.NewSize(w, lineHeightOf("中", uikit.FS12, false)))
		c.emptyTxt.Move(fyne.NewPos(12, headH+8+(44-lineHeightOf("中", uikit.FS12, false))/2))
		return
	}
	y := headH + 8
	for _, card := range c.cards {
		card.Resize(fyne.NewSize(w-16, taskCardHeight))
		card.Move(fyne.NewPos(8, y))
		y += taskCardHeight + 8
	}
}

func (r *kanbanColumnRenderer) MinSize() fyne.Size {
	return fyne.NewSize(250, 28+r.owner.bodyHeight())
}

func (r *kanbanColumnRenderer) Refresh() {
	r.owner.apply()
}

func (r *kanbanColumnRenderer) Objects() []fyne.CanvasObject {
	c := r.owner
	objs := []fyne.CanvasObject{c.bodyBg, c.titleTxt, c.countBadge, c.emptyTxt}
	for _, card := range c.cards {
		objs = append(objs, card)
	}
	return objs
}
func (r *kanbanColumnRenderer) Destroy() {}

func buildKanban(a *App) fyne.CanvasObject {
	head := pageHead(a, "任务看板",
		fyneui.NewButton(fyneui.ButtonConfig{Text: "导出任务清单", Type: fyneui.ButtonDefault, IconName: fyneui.IconDownload, OnTapped: a.ExportTasks}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "新建任务", Type: fyneui.ButtonPrimary, IconName: fyneui.IconPlus, OnTapped: a.OpenNewTask}),
	)
	statuses := []string{StatusTodo, StatusDoing, StatusDone}
	if !a.showDone {
		statuses = []string{StatusTodo, StatusDoing}
	}
	cols := make([]fyne.CanvasObject, 0, len(statuses))
	for _, st := range statuses {
		cols = append(cols, newKanbanColumn(a, st, a.tasksByStatus(st)))
	}
	board := fyneui.Grid(len(cols), 16, cols...)
	return pageWrap(920, fyneui.Col(16, head, board))
}

// ── 任务列表 ────────────────────────────────────────────────────────

var taskTableColumns = []string{"任务", "项目", "负责人", "优先级", "截止日期", "状态", "操作"}

var taskFixedWidths = []float32{112, 68, 58, 100, 88, 68}

func taskColWidths(total float32) []float32 {
	ws := make([]float32, 7)
	fixed := float32(0)
	for _, w := range taskFixedWidths {
		fixed += w
	}
	first := total - fixed
	if first < 180 {
		first = 180
	}
	ws[0] = first
	copy(ws[1:], taskFixedWidths)
	return ws
}

type tableHeaderRow struct {
	widget.BaseWidget
	bg    *canvas.Rectangle
	line  *canvas.Rectangle
	texts [7]*canvas.Text
}

func newTableHeaderRow() *tableHeaderRow {
	h := &tableHeaderRow{}
	for i, title := range taskTableColumns {
		h.texts[i] = solidText(title, uikit.FS12, false, color.Black)
	}
	h.ExtendBaseWidget(h)
	return h
}

func (h *tableHeaderRow) CreateRenderer() fyne.WidgetRenderer {
	h.bg = canvas.NewRectangle(color.Transparent)
	h.line = canvas.NewRectangle(color.Transparent)
	return &tableHeaderRenderer{owner: h}
}

func (h *tableHeaderRow) sync() {
	p := paletteCurrent()
	h.bg.FillColor = p.Surface1
	h.line.FillColor = p.Border
	h.bg.Refresh()
	h.line.Refresh()
	for _, t := range h.texts {
		t.Color = p.Text3
		t.Refresh()
	}
}

type tableHeaderRenderer struct{ owner *tableHeaderRow }

func (r *tableHeaderRenderer) Layout(size fyne.Size) {
	h := r.owner
	h.bg.Resize(size)
	h.bg.Move(fyne.NewPos(0, 0))
	h.line.Resize(fyne.NewSize(size.Width, 1))
	h.line.Move(fyne.NewPos(0, size.Height-1))
	ws := taskColWidths(size.Width)
	lh := lineHeightOf("中", uikit.FS12, false)
	x := float32(0)
	for i, t := range h.texts {
		tw := measureText(taskTableColumns[i], uikit.FS12, false).Width
		t.Resize(fyne.NewSize(tw+2, lh))
		if i == 6 {
			t.Move(fyne.NewPos(x+ws[i]-14-tw, (size.Height-lh)/2))
		} else {
			t.Move(fyne.NewPos(x+14, (size.Height-lh)/2))
		}
		x += ws[i]
	}
}

func (r *tableHeaderRenderer) MinSize() fyne.Size { return fyne.NewSize(600, uikit.TableHeadHeight) }
func (r *tableHeaderRenderer) Refresh() {
	r.owner.sync()
	r.Layout(r.owner.Size())
}
func (r *tableHeaderRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	out := []fyne.CanvasObject{o.bg, o.line}
	for _, t := range o.texts {
		out = append(out, t)
	}
	return out
}
func (r *tableHeaderRenderer) Destroy() {}

type taskRow struct {
	widget.BaseWidget
	app         *App
	task        Task
	hover       bool
	bg          *canvas.Rectangle
	line        *canvas.Rectangle
	title       *canvas.Text
	project     *canvas.Text
	assignee    *canvas.Text
	prioBadge   *fyneui.Badge
	due         *canvas.Text
	statusBadge *fyneui.Badge
	doneBtn     *fyneui.IconButton
	delBtn      *fyneui.IconButton
	render      *taskRowRenderer
}

var (
	_ desktop.Hoverable = (*taskRow)(nil)
)

func newTaskRow(a *App, t Task) *taskRow {
	eff := a.effectiveStatus(t)
	r := &taskRow{app: a, task: t}
	r.prioBadge = fyneui.NewBadge(fyneui.BadgeConfig{Text: t.Priority, Soft: true, Preset: presetOf(priorityPreset(t.Priority))})
	r.statusBadge = fyneui.NewBadge(fyneui.BadgeConfig{Text: eff, Soft: true, DotBefore: true, Preset: presetOf(statusPreset(eff))})
	doneIcon := fyneui.IconCheck
	if t.Status == StatusDone {
		doneIcon = fyneui.IconUndo
	}
	r.doneBtn = fyneui.NewIconButton(fyneui.IconButtonConfig{Icon: doneIcon, Size: 14, Box: 26, OnTapped: func() { a.CompleteTask(t.ID) }})
	r.delBtn = fyneui.NewIconButton(fyneui.IconButtonConfig{Icon: fyneui.IconTrash, Size: 14, Box: 26, Danger: true, OnTapped: func() { a.DeleteTask(t.ID) }})
	r.ExtendBaseWidget(r)
	return r
}

func (r *taskRow) MouseIn(*desktop.MouseEvent)    { r.hover = true; r.Refresh() }
func (r *taskRow) MouseMoved(*desktop.MouseEvent) {}
func (r *taskRow) MouseOut()                      { r.hover = false; r.Refresh() }

func (r *taskRow) CreateRenderer() fyne.WidgetRenderer {
	p := paletteCurrent()
	r.bg = roundRect(color.Transparent, color.Transparent, 0, 0)
	r.line = canvas.NewRectangle(p.Border)
	r.title = solidText(r.task.Title, uikit.FS13, false, p.Text)
	r.project = solidText(r.task.Project, uikit.FS13, false, p.Text2)
	r.assignee = solidText(r.task.Assignee, uikit.FS13, false, p.Text2)
	r.due = solidText(r.task.Due, uikit.FS13, false, p.Text2)
	rr := &taskRowRenderer{owner: r}
	r.render = rr
	r.apply()
	return rr
}

func (r *taskRow) apply() {
	p := paletteCurrent()
	if r.hover {
		r.bg.FillColor = p.Hover
	} else {
		r.bg.FillColor = color.Transparent
	}
	r.bg.Refresh()
	r.line.FillColor = p.Border
	r.line.Refresh()
	r.title.Color = p.Text
	r.project.Color = p.Text2
	r.assignee.Color = p.Text2
	r.due.Color = p.Text2
	for _, o := range []fyne.CanvasObject{r.title, r.project, r.assignee, r.due, r.prioBadge, r.statusBadge, r.doneBtn, r.delBtn} {
		o.Refresh()
	}
	if r.render != nil {
		r.render.Layout(r.Size())
	}
}

type taskRowRenderer struct{ owner *taskRow }

func (r *taskRowRenderer) Layout(size fyne.Size) {
	row := r.owner
	w := size.Width
	row.bg.Resize(size)
	row.bg.Move(fyne.NewPos(0, 0))
	row.line.Resize(fyne.NewSize(w, 1))
	row.line.Move(fyne.NewPos(0, size.Height-1))
	ws := taskColWidths(w)
	lh := lineHeightOf("中", uikit.FS13, false)
	cy := (size.Height - lh) / 2
	x := float32(0)
	placeText := func(t *canvas.Text, col int, maxW float32) {
		t.Text = truncateText(t.Text, uikit.FS13, false, maxW)
		tw := measureText(t.Text, uikit.FS13, false).Width
		t.Resize(fyne.NewSize(tw+1, lh))
		t.Move(fyne.NewPos(x+14, cy))
		_ = col
	}
	placeText(row.title, 0, ws[0]-28)
	x += ws[0]
	placeText(row.project, 1, ws[1]-24)
	x += ws[1]
	placeText(row.assignee, 2, ws[2]-24)
	x += ws[2]
	pm := row.prioBadge.MinSize()
	row.prioBadge.Resize(pm)
	row.prioBadge.Move(fyne.NewPos(x+14, (size.Height-pm.Height)/2))
	x += ws[3]
	placeText(row.due, 4, ws[4]-18)
	x += ws[4]
	sm := row.statusBadge.MinSize()
	row.statusBadge.Resize(sm)
	row.statusBadge.Move(fyne.NewPos(x+14, (size.Height-sm.Height)/2))
	x += ws[5]
	row.delBtn.Resize(fyne.NewSize(26, 26))
	row.delBtn.Move(fyne.NewPos(x+ws[6]-14-26, (size.Height-26)/2))
	row.doneBtn.Resize(fyne.NewSize(26, 26))
	row.doneBtn.Move(fyne.NewPos(x+ws[6]-14-52, (size.Height-26)/2))
}

func (r *taskRowRenderer) MinSize() fyne.Size { return fyne.NewSize(600, 40) }
func (r *taskRowRenderer) Refresh()           { r.owner.apply() }
func (r *taskRowRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	return []fyne.CanvasObject{o.bg, o.line, o.title, o.project, o.assignee, o.prioBadge, o.due, o.statusBadge, o.doneBtn, o.delBtn}
}
func (r *taskRowRenderer) Destroy() {}

type emptyRow struct {
	widget.BaseWidget
	text   *canvas.Text
	render *emptyRowRenderer
}

func newEmptyRow(msg string) *emptyRow {
	e := &emptyRow{}
	e.ExtendBaseWidget(e)
	_ = msg
	return e
}

func (e *emptyRow) CreateRenderer() fyne.WidgetRenderer {
	e.text = solidText("没有符合条件的任务", uikit.FS13, false, color.Black)
	return &emptyRowRenderer{owner: e}
}

type emptyRowRenderer struct{ owner *emptyRow }

func (r *emptyRowRenderer) Layout(size fyne.Size) {
	r.owner.text.Color = paletteCurrent().Text3
	lh := lineHeightOf("中", uikit.FS13, false)
	r.owner.text.Resize(fyne.NewSize(size.Width, lh))
	r.owner.text.Move(fyne.NewPos(0, (size.Height-lh)/2))
	r.owner.text.Refresh()
}
func (r *emptyRowRenderer) MinSize() fyne.Size { return fyne.NewSize(600, 96) }
func (r *emptyRowRenderer) Refresh() {
	r.owner.text.Color = paletteCurrent().Text3
	r.owner.text.Refresh()
	r.Layout(r.owner.Size())
}
func (r *emptyRowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.text}
}
func (r *emptyRowRenderer) Destroy() {}

type taskTable struct {
	widget.BaseWidget
	app        *App
	rows       []Task // 全部筛选结果
	visible    []Task // 当前页渲染的行
	page       int
	pageSize   int
	bg         *canvas.Rectangle
	header     *tableHeaderRow
	rowsCol    *fyne.Container
	footerLine *canvas.Rectangle
	footerText *canvas.Text
	pagination *fyneui.Pagination
	render     *taskTableRenderer
}

func newTaskTable(a *App) *taskTable {
	t := &taskTable{app: a, page: 1, pageSize: 8}
	t.header = newTableHeaderRow()
	t.pagination = fyneui.NewPagination(fyneui.PaginationConfig{
		Total:    0,
		PageSize: t.pageSize,
		Current:  1,
		OnChange: func(p int) {
			t.page = p
			t.renderPage()
			if t.render != nil {
				t.render.Layout(t.Size())
			}
			t.Refresh()
		},
	})
	t.rowsCol = fyneui.Col(0)
	t.ExtendBaseWidget(t)
	return t
}

// setRows 更新筛选结果并重置到有效页（不主动重置页码，越界时自动夹取）。
func (t *taskTable) setRows(rows []Task) {
	t.rows = rows
	pages := (len(rows) + t.pageSize - 1) / t.pageSize
	if pages < 1 {
		pages = 1
	}
	if t.page > pages {
		t.page = pages
	}
	if t.page < 1 {
		t.page = 1
	}
	if t.pagination != nil {
		t.pagination.SetTotal(len(rows), t.pageSize)
		t.pagination.SetCurrent(t.page)
	}
	t.renderPage()
}

// Page 返回当前页码（从 1 开始）。
func (t *taskTable) Page() int { return t.page }

// renderPage 渲染当前页的任务行。
func (t *taskTable) renderPage() {
	start := (t.page - 1) * t.pageSize
	if start < 0 {
		start = 0
	}
	end := start + t.pageSize
	if start > len(t.rows) {
		start = len(t.rows)
	}
	if end > len(t.rows) {
		end = len(t.rows)
	}
	t.visible = append([]Task(nil), t.rows[start:end]...)
	children := make([]fyne.CanvasObject, 0, len(t.visible))
	if len(t.visible) == 0 {
		children = append(children, newEmptyRow("没有符合条件的任务"))
	}
	for _, task := range t.visible {
		children = append(children, newTaskRow(t.app, task))
	}
	t.rowsCol.Objects = children
	t.rowsCol.Refresh()
	if t.footerText != nil {
		t.updateFooter()
	}
	if t.render != nil {
		t.render.Layout(t.Size())
	}
	t.Refresh()
}

func (t *taskTable) updateFooter() {
	t.footerText.Text = fmt.Sprintf("共 %d 个任务 · 已完成 %d 个", t.app.openCount()+t.app.completedCount(), t.app.completedCount())
	if len(t.rows) != t.app.openCount()+t.app.completedCount() {
		t.footerText.Text = fmt.Sprintf("筛选出 %d 个任务 · 共 %d 个", len(t.rows), t.app.openCount()+t.app.completedCount())
	}
	t.footerText.Refresh()
}

func (t *taskTable) CreateRenderer() fyne.WidgetRenderer {
	p := paletteCurrent()
	t.bg = roundRect(p.Surface1, p.Border, 1, uikit.RadiusLG)
	t.footerLine = canvas.NewRectangle(p.Border)
	t.footerText = solidText("", uikit.FS12, false, p.Text3)
	t.updateFooter()
	r := &taskTableRenderer{owner: t}
	t.render = r
	t.apply()
	return r
}

func (t *taskTable) rowsHeight() float32 {
	if len(t.visible) == 0 {
		return 96
	}
	return float32(len(t.visible)) * 40
}

func (t *taskTable) apply() {
	p := paletteCurrent()
	t.bg.FillColor = p.Surface1
	t.bg.StrokeColor = p.Border
	t.bg.StrokeWidth = 1
	t.bg.CornerRadius = uikit.RadiusLG
	t.bg.Refresh()
	t.footerLine.FillColor = p.Border
	t.footerLine.Refresh()
	t.footerText.Color = p.Text3
	t.footerText.Refresh()
	t.header.Refresh()
	if t.pagination != nil {
		t.pagination.Refresh()
	}
	for _, child := range t.rowsCol.Objects {
		child.Refresh()
	}
	if t.render != nil {
		t.render.Layout(t.Size())
	}
}

type taskTableRenderer struct{ owner *taskTable }

func (r *taskTableRenderer) Layout(size fyne.Size) {
	t := r.owner
	w := size.Width
	rh := t.rowsHeight()
	footY := uikit.TableHeadHeight + rh
	totalH := footY + 36
	t.bg.Resize(fyne.NewSize(w, totalH))
	t.bg.Move(fyne.NewPos(0, 0))
	t.header.Resize(fyne.NewSize(w, uikit.TableHeadHeight))
	t.header.Move(fyne.NewPos(0, 0))
	t.rowsCol.Resize(fyne.NewSize(w, rh))
	t.rowsCol.Move(fyne.NewPos(0, uikit.TableHeadHeight))
	t.footerLine.Resize(fyne.NewSize(w, 1))
	t.footerLine.Move(fyne.NewPos(0, footY))
	lh := lineHeightOf("中", uikit.FS12, false)
	tw := measureText(t.footerText.Text, uikit.FS12, false).Width
	t.footerText.Resize(fyne.NewSize(tw+2, lh))
	t.footerText.Move(fyne.NewPos(14, footY+(36-lh)/2))
	if t.pagination != nil {
		pw, ph := t.pagination.MinSize().Width, t.pagination.MinSize().Height
		t.pagination.Resize(fyne.NewSize(pw, ph))
		t.pagination.Move(fyne.NewPos(w-14-pw, footY+(36-ph)/2))
	}
}

func (r *taskTableRenderer) MinSize() fyne.Size {
	return fyne.NewSize(600, uikit.TableHeadHeight+r.owner.rowsHeight()+36)
}

func (r *taskTableRenderer) Refresh() {
	r.owner.apply()
}

func (r *taskTableRenderer) Objects() []fyne.CanvasObject {
	t := r.owner
	return []fyne.CanvasObject{t.bg, t.header, t.rowsCol, t.footerLine, t.footerText, t.pagination}
}
func (r *taskTableRenderer) Destroy() {}

type tasksView struct {
	app          *App
	root         fyne.CanvasObject
	projectBadge *fyneui.Badge
	clearBtn     *fyneui.Button
	search       *fyneui.SearchBox
	seg          *fyneui.Segmented
	table        *taskTable
}

var taskStatusOptions = []string{"全部", StatusTodo, StatusDoing, StatusDone, StatusLate}

func newTasksView(a *App) *tasksView {
	v := &tasksView{app: a}
	p := paletteCurrent()
	titleTxt := solidText("任务列表", uikit.FS20, true, p.Text)
	lh := lineHeightOf("任务列表", uikit.FS20, true)
	tw := measureText("任务列表", uikit.FS20, true).Width
	titleBox := newBoxSize(tw+2, 34, padded(0, (34-lh)/2, 0, 0, titleTxt))

	badgeText := a.filterProject
	if badgeText == "" {
		badgeText = "全部项目"
	}
	v.projectBadge = fyneui.NewBadge(fyneui.BadgeConfig{Text: badgeText, Soft: true, Preset: fyneui.PresetDefault})
	v.clearBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "显示全部项目", Type: fyneui.ButtonDefault, OnTapped: func() { a.SetPage("tasks") }})
	left := fyneui.Row(8, titleBox, v.projectBadge, v.clearBtn)
	actions := fyneui.Row(8, fyneui.NewButton(fyneui.ButtonConfig{Text: "新建任务", Type: fyneui.ButtonPrimary, IconName: fyneui.IconPlus, OnTapped: a.OpenNewTask}))
	head := newBoxSize(0, 34, container.NewBorder(nil, nil, left, actions, layout.NewSpacer()))

	v.search = fyneui.NewSearchBox(fyneui.SearchBoxConfig{
		Placeholder: "搜索任务、项目或负责人",
		Text:        a.query,
		Width:       240,
		Height:      32,
		OnChanged: func(val string) {
			a.query = val
			v.updateRows()
		},
	})
	selIdx := 0
	for i, opt := range taskStatusOptions {
		if opt == a.statusFilter {
			selIdx = i
		}
	}
	v.seg = fyneui.NewSegmented(fyneui.SegmentedConfig{
		Options:  taskStatusOptions,
		Selected: selIdx,
		OnChanged: func(i int) {
			if i >= 0 && i < len(taskStatusOptions) {
				a.statusFilter = taskStatusOptions[i]
				v.updateRows()
			}
		},
	})
	toolbar := newBoxSize(0, 32, container.NewBorder(nil, nil, newBoxSize(240, 32, v.search), v.seg, layout.NewSpacer()))

	v.table = newTaskTable(a)
	content := fyneui.Col(16, head, fyneui.Col(12, toolbar, v.table))
	v.root = pageWrap(920, content)
	v.syncChrome()
	v.table.setRows(v.filtered())
	return v
}

// Root 返回页面根对象。
func (v *tasksView) Root() fyne.CanvasObject { return v.root }

func (v *tasksView) filtered() []Task {
	a := v.app
	q := strings.ToLower(strings.TrimSpace(a.query))
	out := make([]Task, 0, len(a.tasks))
	for _, t := range a.tasks {
		if a.filterProject != "" && t.Project != a.filterProject {
			continue
		}
		if a.statusFilter == StatusLate {
			if !a.isOverdue(t) {
				continue
			}
		} else if a.statusFilter != "" && a.statusFilter != "全部" && t.Status != a.statusFilter {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(t.Title+t.Project+t.Assignee), q) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// syncFilter 同步筛选控件与页头，并刷新行。
func (v *tasksView) syncFilter() {
	if v.search != nil && v.search.Text() != v.app.query {
		v.search.SetText(v.app.query)
	}
	if v.seg != nil {
		for i, opt := range taskStatusOptions {
			if opt == v.app.statusFilter {
				v.seg.SetSelected(i)
			}
		}
	}
	v.syncChrome()
	v.updateRows()
}

func (v *tasksView) syncChrome() {
	if v.app.filterProject != "" {
		v.projectBadge.SetText(v.app.filterProject)
		v.projectBadge.Show()
		v.clearBtn.Show()
	} else {
		v.projectBadge.Hide()
		v.clearBtn.Hide()
	}
}

func (v *tasksView) updateRows() {
	if v.table != nil {
		v.table.page = 1
		v.table.setRows(v.filtered())
	}
}

func buildTasks(a *App) fyne.CanvasObject { return a.tasksView.Root() }

// ── 通用列表卡片 ────────────────────────────────────────────────────

type listCard struct {
	widget.BaseWidget
	rows   []fyne.CanvasObject
	rowHs  []float32
	padY   float32
	inset  float32
	bg     *canvas.Rectangle
	lines  []*canvas.Rectangle
	render *listCardRenderer
}

func newListCard(rows []fyne.CanvasObject, rowHs []float32, inset float32) *listCard {
	l := &listCard{rows: rows, rowHs: rowHs, padY: 4, inset: inset}
	l.ExtendBaseWidget(l)
	return l
}

func (l *listCard) totalHeight() float32 {
	h := l.padY * 2
	for _, rh := range l.rowHs {
		h += rh
	}
	return h
}

func (l *listCard) CreateRenderer() fyne.WidgetRenderer {
	p := paletteCurrent()
	l.bg = roundRect(p.Surface1, p.Border, 1, uikit.RadiusLG)
	l.lines = make([]*canvas.Rectangle, 0, len(l.rows))
	for i := 0; i < len(l.rows)-1; i++ {
		l.lines = append(l.lines, canvas.NewRectangle(p.Border))
	}
	return &listCardRenderer{owner: l}
}

type listCardRenderer struct{ owner *listCard }

func (r *listCardRenderer) Layout(size fyne.Size) {
	l := r.owner
	p := paletteCurrent()
	l.bg.FillColor = p.Surface1
	l.bg.StrokeColor = p.Border
	l.bg.StrokeWidth = 1
	l.bg.CornerRadius = uikit.RadiusLG
	l.bg.Refresh()
	l.bg.Resize(size)
	l.bg.Move(fyne.NewPos(0, 0))
	y := l.padY
	lineIdx := 0
	for i, row := range l.rows {
		rh := l.rowHs[i]
		row.Resize(fyne.NewSize(size.Width, rh))
		row.Move(fyne.NewPos(0, y))
		y += rh
		if i < len(l.lines) {
			ln := l.lines[lineIdx]
			ln.FillColor = p.Border
			ln.Resize(fyne.NewSize(size.Width-l.inset*2, 1))
			ln.Move(fyne.NewPos(l.inset, y))
			ln.Refresh()
			lineIdx++
		}
	}
}

func (r *listCardRenderer) MinSize() fyne.Size {
	l := r.owner
	w := float32(400)
	for _, row := range l.rows {
		if mw := row.MinSize().Width; mw > w {
			w = mw
		}
	}
	return fyne.NewSize(w, l.totalHeight())
}

func (r *listCardRenderer) Refresh() {
	r.owner.bg.FillColor = paletteCurrent().Surface1
	r.owner.bg.Refresh()
	for _, row := range r.owner.rows {
		row.Refresh()
	}
	r.Layout(r.owner.Size())
}

func (r *listCardRenderer) Objects() []fyne.CanvasObject {
	l := r.owner
	objs := []fyne.CanvasObject{l.bg}
	for _, ln := range l.lines {
		objs = append(objs, ln)
	}
	objs = append(objs, l.rows...)
	return objs
}
func (r *listCardRenderer) Destroy() {}

// ── 里程碑 ──────────────────────────────────────────────────────────

type milestoneRow struct {
	widget.BaseWidget
	m      Milestone
	title  *canvas.Text
	sub    *canvas.Text
	track  *canvas.Rectangle
	bar    *canvas.Rectangle
	pct    *canvas.Text
	pillBg *canvas.Rectangle
	pillTx *canvas.Text
	dot    *canvas.Rectangle
	render *milestoneRowRenderer
}

func newMilestoneRow(m Milestone) *milestoneRow {
	r := &milestoneRow{m: m}
	r.ExtendBaseWidget(r)
	return r
}

func (r *milestoneRow) CreateRenderer() fyne.WidgetRenderer {
	p := paletteCurrent()
	r.title = solidText(r.m.Title, uikit.FS13, true, p.Text)
	r.sub = solidText(joinNonEmpty(r.m.Project, "截止 "+shortDay(r.m.Due), fmt.Sprintf("前置任务 %d 个", r.m.Preconds)), uikit.FS12, false, p.Text3)
	r.track = roundRect(p.Track, color.Transparent, 0, 2)
	r.bar = roundRect(p.Accent, color.Transparent, 0, 2)
	r.pct = solidText(fmt.Sprintf("%.0f%%", r.m.Progress), uikit.FS12, false, p.Text2)
	r.pillBg = roundRect(p.AccentSoft, color.Transparent, 0, 10)
	r.dot = roundRect(p.AccentSoftText, color.Transparent, 0, 3)
	r.pillTx = solidText("进行中", 11.5, false, p.AccentSoftText)
	rr := &milestoneRowRenderer{owner: r}
	r.render = rr
	rr.Layout(r.Size())
	return rr
}

type milestoneRowRenderer struct{ owner *milestoneRow }

func (r *milestoneRowRenderer) Layout(size fyne.Size) {
	o := r.owner
	w, h := size.Width, size.Height
	const pillH float32 = 20
	pillW := measureText("进行中", 11.5, false).Width + 11 + 5 + 6 + 12
	pillX := w - 16 - pillW
	pillY := (h - pillH) / 2
	o.pillBg.Resize(fyne.NewSize(pillW, pillH))
	o.pillBg.Move(fyne.NewPos(pillX, pillY))
	o.dot.Resize(fyne.NewSize(6, 6))
	o.dot.Move(fyne.NewPos(pillX+8, pillY+(pillH-6)/2))
	plh := lineHeightOf("中", 11.5, false)
	o.pillTx.Resize(fyne.NewSize(measureText("进行中", 11.5, false).Width+1, plh))
	o.pillTx.Move(fyne.NewPos(pillX+8+6+5, pillY+(pillH-plh)/2))

	pctW := float32(30)
	barW := float32(96)
	pctX := pillX - 12 - pctW
	barX := pctX - 8 - barW
	lh12 := lineHeightOf("中", uikit.FS12, false)
	o.pct.Alignment = fyne.TextAlignTrailing
	o.pct.Resize(fyne.NewSize(pctW, lh12))
	o.pct.Move(fyne.NewPos(pctX, (h-lh12)/2))
	o.pct.Refresh()
	o.track.Resize(fyne.NewSize(barW, 4))
	o.track.Move(fyne.NewPos(barX, (h-4)/2))
	fw := barW * float32(o.m.Progress/100)
	if fw < 0 {
		fw = 0
	}
	if fw > barW {
		fw = barW
	}
	o.bar.Resize(fyne.NewSize(fw, 4))
	o.bar.Move(fyne.NewPos(barX, (h-4)/2))

	maxTextW := barX - 16 - 12
	lh13 := lineHeightOf("中", uikit.FS13, true)
	title := truncateText(o.m.Title, uikit.FS13, true, maxTextW)
	o.title.Text = title
	o.title.Resize(fyne.NewSize(measureText(title, uikit.FS13, true).Width+1, lh13))
	o.title.Move(fyne.NewPos(16, 10))
	sub := truncateText(o.sub.Text, uikit.FS12, false, maxTextW)
	o.sub.Text = sub
	o.sub.Resize(fyne.NewSize(measureText(sub, uikit.FS12, false).Width+1, lh12))
	o.sub.Move(fyne.NewPos(16, 30))
}

func (r *milestoneRowRenderer) MinSize() fyne.Size { return fyne.NewSize(520, 58) }
func (r *milestoneRowRenderer) Refresh() {
	p := paletteCurrent()
	o := r.owner
	o.title.Color = p.Text
	o.sub.Color = p.Text3
	o.pct.Color = p.Text2
	o.track.FillColor = p.Track
	o.bar.FillColor = p.Accent
	o.pillBg.FillColor = p.AccentSoft
	o.dot.FillColor = p.AccentSoftText
	o.pillTx.Color = p.AccentSoftText
	for _, obj := range []fyne.CanvasObject{o.title, o.sub, o.pct, o.track, o.bar, o.pillBg, o.dot, o.pillTx} {
		obj.Refresh()
	}
	r.Layout(o.Size())
}
func (r *milestoneRowRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	return []fyne.CanvasObject{o.track, o.bar, o.pct, o.pillBg, o.dot, o.pillTx, o.title, o.sub}
}
func (r *milestoneRowRenderer) Destroy() {}

func sectionLabel(s string) *canvas.Text {
	return solidText(s, uikit.FS12, true, paletteCurrent().Text2)
}

func buildMilestones(a *App) fyne.CanvasObject {
	head := pageHead(a, "里程碑",
		fyneui.NewButton(fyneui.ButtonConfig{Text: "新建任务", Type: fyneui.ButtonPrimary, IconName: fyneui.IconPlus, OnTapped: a.OpenNewTask}),
	)
	rows := make([]fyne.CanvasObject, 0, len(a.milestones))
	rowHs := make([]float32, 0, len(a.milestones))
	for _, m := range a.milestones {
		rows = append(rows, newMilestoneRow(m))
		rowHs = append(rowHs, 58)
	}
	card := newListCard(rows, rowHs, 16)
	secHead := fyneui.Row(6, sectionLabel("进行中"), solidText(strconv.Itoa(len(a.milestones)), uikit.FS12, false, paletteCurrent().Text3))
	info := fyneui.NewAlert(fyneui.AlertConfig{
		Type:        fyneui.StatusInfo,
		Title:       "里程碑用于把任务聚合到阶段目标",
		Description: "进度由阶段内已完成任务占比计算；逾期任务会在任务列表中标记为「已逾期」。",
	})
	return pageWrap(780, fyneui.Col(16, head, fyneui.Col(8, secHead, card), info))
}

// ── 成员 ────────────────────────────────────────────────────────────

type memberRow struct {
	widget.BaseWidget
	m         Member
	total     int
	doing     int
	avatarBg  *canvas.Rectangle
	avatarTxt *canvas.Text
	name      *canvas.Text
	role      *canvas.Text
	pill1Bg   *canvas.Rectangle
	pill1Txt  *canvas.Text
	pill2Bg   *canvas.Rectangle
	pill2Txt  *canvas.Text
	pill1W    float32
	pill2W    float32
	render    *memberRowRenderer
}

func newMemberRow(m Member, total, doing int) *memberRow {
	r := &memberRow{m: m, total: total, doing: doing}
	r.ExtendBaseWidget(r)
	return r
}

func (r *memberRow) CreateRenderer() fyne.WidgetRenderer {
	r.avatarBg = canvas.NewRectangle(color.Transparent)
	r.avatarTxt = solidText("", uikit.FS13, true, color.Black)
	r.avatarTxt.Alignment = fyne.TextAlignCenter
	r.name = solidText(r.m.Name, 13.5, true, color.Black)
	r.role = solidText(r.m.Role, uikit.FS12, false, color.Black)
	r.pill1Bg = canvas.NewRectangle(color.Transparent)
	r.pill1Txt = solidText(fmt.Sprintf("%d 个任务", r.total), 11.5, false, color.Black)
	r.pill2Bg = canvas.NewRectangle(color.Transparent)
	r.pill2Txt = solidText(fmt.Sprintf("%d 个进行中", r.doing), 11.5, false, color.Black)
	// 预先算出尺寸缓存
	r.pill1W = measureText(r.pill1Txt.Text, 11.5, false).Width + 16
	r.pill2W = measureText(r.pill2Txt.Text, 11.5, false).Width + 16
	return &memberRowRenderer{owner: r}
}

type memberRowRenderer struct{ owner *memberRow }

// pill1W/pill2W 存在 memberRow 上（见下方字段补丁）。
func (r *memberRowRenderer) Layout(size fyne.Size) {
	o := r.owner
	w, h := size.Width, size.Height
	o.avatarBg.Resize(fyne.NewSize(32, 32))
	o.avatarBg.Move(fyne.NewPos(16, (h-32)/2))
	alh := lineHeightOf("中", uikit.FS13, true)
	o.avatarTxt.Resize(fyne.NewSize(32, alh))
	o.avatarTxt.Move(fyne.NewPos(16, (h-alh)/2))
	lh13 := lineHeightOf("中", 13.5, true)
	o.name.Resize(fyne.NewSize(measureText(o.m.Name, 13.5, true).Width+1, lh13))
	o.name.Move(fyne.NewPos(60, 10))
	lh12 := lineHeightOf("中", uikit.FS12, false)
	o.role.Resize(fyne.NewSize(measureText(o.m.Role, uikit.FS12, false).Width+1, lh12))
	o.role.Move(fyne.NewPos(60, 30))

	const pillH float32 = 20
	py := (h - pillH) / 2
	p2x := w - 16 - o.pill2W
	o.pill2Bg.Resize(fyne.NewSize(o.pill2W, pillH))
	o.pill2Bg.Move(fyne.NewPos(p2x, py))
	plh := lineHeightOf("中", 11.5, false)
	o.pill2Txt.Resize(fyne.NewSize(measureText(o.pill2Txt.Text, 11.5, false).Width+1, plh))
	o.pill2Txt.Move(fyne.NewPos(p2x+8, py+(pillH-plh)/2))
	p1x := p2x - 6 - o.pill1W
	o.pill1Bg.Resize(fyne.NewSize(o.pill1W, pillH))
	o.pill1Bg.Move(fyne.NewPos(p1x, py))
	o.pill1Txt.Resize(fyne.NewSize(measureText(o.pill1Txt.Text, 11.5, false).Width+1, plh))
	o.pill1Txt.Move(fyne.NewPos(p1x+8, py+(pillH-plh)/2))
}

func (r *memberRowRenderer) MinSize() fyne.Size { return fyne.NewSize(520, 56) }

func (r *memberRowRenderer) Refresh() {
	p := paletteCurrent()
	o := r.owner
	o.avatarBg.FillColor = p.TileSlateBg
	o.avatarBg.CornerRadius = uikit.RadiusMD
	o.avatarBg.Refresh()
	o.avatarTxt.Text = initialOfText(o.m.Name)
	o.avatarTxt.Color = p.TileSlateFg
	o.avatarTxt.Refresh()
	o.name.Color = p.Text
	o.role.Color = p.Text3
	o.name.Refresh()
	o.role.Refresh()
	o.pill1Bg.FillColor = p.Active
	o.pill1Bg.CornerRadius = 10
	o.pill1Txt.Color = p.Text2
	o.pill1Bg.Refresh()
	o.pill1Txt.Refresh()
	if o.doing > 0 {
		o.pill2Bg.FillColor = p.AccentSoft
		o.pill2Txt.Color = p.AccentSoftText
	} else {
		o.pill2Bg.FillColor = p.Active
		o.pill2Txt.Color = p.Text2
	}
	o.pill2Bg.CornerRadius = 10
	o.pill2Bg.Refresh()
	o.pill2Txt.Refresh()
	r.Layout(o.Size())
}

func (r *memberRowRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	return []fyne.CanvasObject{o.avatarBg, o.avatarTxt, o.name, o.role, o.pill1Bg, o.pill1Txt, o.pill2Bg, o.pill2Txt}
}
func (r *memberRowRenderer) Destroy() {}

func initialOfText(s string) string {
	for _, ch := range s {
		return string(ch)
	}
	return ""
}

func buildMembers(a *App) fyne.CanvasObject {
	head := pageHead(a, "成员")
	rows := make([]fyne.CanvasObject, 0, len(a.members))
	rowHs := make([]float32, 0, len(a.members))
	for _, m := range a.members {
		total, doing := a.memberStats(m.Name)
		rows = append(rows, newMemberRow(m, total, doing))
		rowHs = append(rowHs, 56)
	}
	card := newListCard(rows, rowHs, 16)
	secHead := fyneui.Row(6, sectionLabel("当前项目成员"), solidText(strconv.Itoa(len(a.members)), uikit.FS12, false, paletteCurrent().Text3))
	note := fyneui.Text("「进行中」统计的是该成员名下状态为进行中的任务数。", fyneui.TextSecondary)
	return pageWrap(780, fyneui.Col(16, head, fyneui.Col(8, secHead, card), note))
}

// ── 设置 ────────────────────────────────────────────────────────────

type settingRow struct {
	widget.BaseWidget
	title   string
	desc    string
	control fyne.CanvasObject
	rowH    float32
	titleTx *canvas.Text
	descTx  *canvas.Text
	render  *settingRowRenderer
}

func newSettingRow(title, desc string, control fyne.CanvasObject, rowH float32) *settingRow {
	if rowH <= 0 {
		rowH = 62
	}
	r := &settingRow{title: title, desc: desc, control: control, rowH: rowH}
	r.ExtendBaseWidget(r)
	return r
}

func (r *settingRow) CreateRenderer() fyne.WidgetRenderer {
	p := paletteCurrent()
	r.titleTx = solidText(r.title, uikit.FS13, true, p.Text)
	r.descTx = solidText(r.desc, uikit.FS12, false, p.Text3)
	rr := &settingRowRenderer{owner: r}
	r.render = rr
	return rr
}

type settingRowRenderer struct{ owner *settingRow }

func (r *settingRowRenderer) Layout(size fyne.Size) {
	o := r.owner
	cw, ch := float32(0), float32(0)
	if o.control != nil {
		ms := o.control.MinSize()
		cw, ch = ms.Width, ms.Height
		o.control.Resize(ms)
		o.control.Move(fyne.NewPos(size.Width-16-cw, (size.Height-ch)/2))
	}
	maxW := size.Width - 16 - cw - 24 - 16
	if maxW < 80 {
		maxW = 80
	}
	lh13 := lineHeightOf("中", uikit.FS13, true)
	title := truncateText(o.title, uikit.FS13, true, maxW)
	o.titleTx.Text = title
	o.titleTx.Resize(fyne.NewSize(measureText(title, uikit.FS13, true).Width+1, lh13))
	o.titleTx.Move(fyne.NewPos(16, 13))
	lh12 := lineHeightOf("中", uikit.FS12, false)
	desc := truncateText(o.desc, uikit.FS12, false, maxW)
	o.descTx.Text = desc
	o.descTx.Resize(fyne.NewSize(measureText(desc, uikit.FS12, false).Width+1, lh12))
	o.descTx.Move(fyne.NewPos(16, 33))
}

func (r *settingRowRenderer) MinSize() fyne.Size { return fyne.NewSize(520, r.owner.rowH) }

func (r *settingRowRenderer) Refresh() {
	p := paletteCurrent()
	o := r.owner
	o.titleTx.Color = p.Text
	o.descTx.Color = p.Text3
	o.titleTx.Refresh()
	o.descTx.Refresh()
	if o.control != nil {
		o.control.Refresh()
	}
	r.Layout(o.Size())
}

func (r *settingRowRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	if o.control != nil {
		return []fyne.CanvasObject{o.titleTx, o.descTx, o.control}
	}
	return []fyne.CanvasObject{o.titleTx, o.descTx}
}
func (r *settingRowRenderer) Destroy() {}

func buildSettings(a *App) fyne.CanvasObject {
	head := pageHead(a, "设置")

	themeIdx := 0
	switch a.themeMode {
	case "dark":
		themeIdx = 1
	case "system":
		themeIdx = 2
	}
	themeSeg := fyneui.NewSegmented(fyneui.SegmentedConfig{
		Options:  []string{"浅色", "深色", "跟随系统"},
		Selected: themeIdx,
		OnChanged: func(i int) {
			switch i {
			case 0:
				a.SetThemeMode("light")
			case 1:
				a.SetThemeMode("dark")
			case 2:
				a.SetThemeMode("system")
			}
		},
	})
	showDoneSw := fyneui.NewSwitch(fyneui.SwitchConfig{
		Checked: a.showDone,
		OnChanged: func(v bool) {
			a.showDone = v
		},
	})
	appearance := newListCard([]fyne.CanvasObject{
		newSettingRow("主题", "跟随系统时，系统切换深浅色会立即生效。", themeSeg, 62),
		newSettingRow("看板显示已完成列", "关闭后，已完成任务只在任务列表中保留。", showDoneSw, 62),
	}, []float32{62, 62}, 16)

	completed := a.completedCount()
	exportBtn := fyneui.NewButton(fyneui.ButtonConfig{Text: "导出…", Type: fyneui.ButtonDefault, IconName: fyneui.IconDownload, OnTapped: a.ExportTasks})
	clearBtn := fyneui.NewButton(fyneui.ButtonConfig{Text: "清空…", Type: fyneui.ButtonDangerOutline, Disabled: completed == 0, OnTapped: a.ClearCompleted})
	data := newListCard([]fyne.CanvasObject{
		newSettingRow("导出任务清单", "以 JSON 导出全部任务，可用于备份或迁移。", exportBtn, 62),
		newSettingRow("清空已完成任务", "删除所有状态为已完成的任务，不可恢复。", clearBtn, 62),
	}, []float32{62, 62}, 16)

	debugBtn := fyneui.NewButton(fyneui.ButtonConfig{Text: "打开调试面板", Type: fyneui.ButtonDefault, OnTapped: a.ShowAutomationDrawer})
	assistantBtn := fyneui.NewButton(fyneui.ButtonConfig{Text: "打开 AI 助手", Type: fyneui.ButtonDefault, OnTapped: a.ShowAssistantDrawer})
	debugCard := newListCard([]fyne.CanvasObject{
		newSettingRow("自动化调试", "查看语义动作时间线、录制回放、保存录制与导出追踪包。", debugBtn, 62),
		newSettingRow("内置 AI 助手", "用自然语言驱动语义命令；修改操作执行前需人工确认。", assistantBtn, 62),
	}, []float32{62, 62}, 16)
	note := fyneui.Text("任务数据保存在当前会话内存中，重启应用后恢复为示例数据。", fyneui.TextSecondary)
	return pageWrap(780, fyneui.Col(16, head,
		fyneui.Col(8, sectionLabel("外观"), appearance),
		fyneui.Col(8, sectionLabel("数据"), data),
		fyneui.Col(8, sectionLabel("自动化与 AI"), debugCard),
		note,
	))
}

// roundRect 创建带填充、描边与圆角的矩形（showcase 内部使用，fyncui 的同名实现未导出）。
func roundRect(fill, stroke color.Color, strokeWidth, radius float32) *canvas.Rectangle {
	r := canvas.NewRectangle(fill)
	r.StrokeColor = stroke
	r.StrokeWidth = strokeWidth
	r.CornerRadius = radius
	return r
}
