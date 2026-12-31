package showcase

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	fyneTheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func lineHeightOf(s string, fs float32, bold bool) float32 {
	style := fyne.TextStyle{Bold: bold}
	if s == "" {
		s = "中"
	}
	return fyne.MeasureText(s, fs, style).Height
}

func measureText(s string, fs float32, bold bool) fyne.Size {
	return fyne.MeasureText(s, fs, fyne.TextStyle{Bold: bold})
}

func solidText(s string, fs float32, bold bool, col color.Color) *canvas.Text {
	t := canvas.NewText(s, col)
	t.TextSize = fs
	if bold {
		t.TextStyle = fyne.TextStyle{Bold: true}
	}
	return t
}

// themeText 是随当前主题刷新文字颜色的单行标题文本。
// 组件页会缓存复用，静态 canvas.Text 在切换深色主题后不会自动改色，因此用控件承载。
type themeText struct {
	widget.BaseWidget
	text   string
	size   float32
	bold   bool
	txt    *canvas.Text
	render *themeTextRenderer
}

func newThemeText(text string, size float32, bold bool) *themeText {
	t := &themeText{text: text, size: size, bold: bold}
	t.ExtendBaseWidget(t)
	return t
}

func (t *themeText) CreateRenderer() fyne.WidgetRenderer {
	t.txt = solidText(t.text, t.size, t.bold, paletteCurrent().Text)
	t.render = &themeTextRenderer{owner: t}
	return t.render
}

type themeTextRenderer struct{ owner *themeText }

func (r *themeTextRenderer) Layout(size fyne.Size) {
	if r.owner.txt != nil {
		r.owner.txt.Resize(size)
		r.owner.txt.Move(fyne.NewPos(0, 0))
	}
}
func (r *themeTextRenderer) MinSize() fyne.Size {
	return measureText(r.owner.text, r.owner.size, r.owner.bold)
}
func (r *themeTextRenderer) Refresh() {
	o := r.owner
	if o.txt == nil {
		return
	}
	o.txt.Color = paletteCurrent().Text
	o.txt.Refresh()
	r.Layout(o.Size())
}
func (r *themeTextRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.txt}
}
func (r *themeTextRenderer) Destroy() {}

// ── 品牌标 ──────────────────────────────────────────────────────────

type brandMark struct {
	widget.BaseWidget
	size   float32
	bg     *canvas.Rectangle
	letter *canvas.Text
	render *brandMarkRenderer
}

func newBrandMark(size float32) *brandMark {
	b := &brandMark{size: size}
	b.ExtendBaseWidget(b)
	return b
}

func (b *brandMark) CreateRenderer() fyne.WidgetRenderer {
	b.bg = canvas.NewRectangle(color.Transparent)
	b.letter = solidText("R", b.size*0.58, true, color.White)
	b.letter.Alignment = fyne.TextAlignCenter
	r := &brandMarkRenderer{owner: b}
	b.render = r
	b.sync()
	return r
}

func (b *brandMark) sync() {
	p := paletteCurrent()
	b.bg.FillColor = p.Accent
	b.bg.CornerRadius = b.size * 0.27
	b.letter.Color = p.AccentText
	b.bg.Refresh()
	b.letter.Refresh()
}

type brandMarkRenderer struct{ owner *brandMark }

func (r *brandMarkRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.bg.Resize(size)
	o.bg.Move(fyne.NewPos(0, 0))
	lh := lineHeightOf("中", o.letter.TextSize, true)
	o.letter.Resize(fyne.NewSize(size.Width, lh))
	o.letter.Move(fyne.NewPos(0, (size.Height-lh)/2))
}

func (r *brandMarkRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.owner.size, r.owner.size)
}

func (r *brandMarkRenderer) Refresh() {
	r.owner.sync()
	r.Layout(r.owner.Size())
}

func (r *brandMarkRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.letter}
}
func (r *brandMarkRenderer) Destroy() {}

// ── 标题栏命令入口（搜索任务 · Ctrl K）────────────────────────────────

type commandTrigger struct {
	widget.BaseWidget
	text   string
	kbd    string
	width  float32
	height float32
	hover  bool
	onTap  func()
	render *commandTriggerRenderer
}

var (
	_ fyne.Tappable      = (*commandTrigger)(nil)
	_ desktop.Hoverable  = (*commandTrigger)(nil)
	_ desktop.Cursorable = (*commandTrigger)(nil)
)

func newCommandTrigger(text, kbd string, width float32, onTap func()) *commandTrigger {
	c := &commandTrigger{text: text, kbd: kbd, width: width, height: 27, onTap: onTap}
	c.ExtendBaseWidget(c)
	return c
}

func (c *commandTrigger) CreateRenderer() fyne.WidgetRenderer {
	r := &commandTriggerRenderer{owner: c}
	r.bg = canvas.NewRectangle(color.Transparent)
	r.icon = canvas.NewImageFromResource(nil)
	r.icon.FillMode = canvas.ImageFillContain
	r.label = solidText(c.text, uikit.FS12, false, color.Black)
	r.kbdBg = canvas.NewRectangle(color.Transparent)
	r.kbdTxt = canvas.NewText(c.kbd, color.Black)
	r.kbdTxt.TextSize = 10
	r.kbdTxt.TextStyle = fyne.TextStyle{Monospace: true}
	r.kbdTxt.Alignment = fyne.TextAlignCenter
	c.render = r
	r.sync()
	return r
}

func (c *commandTrigger) Tapped(*fyne.PointEvent) {
	if c.onTap != nil {
		c.onTap()
	}
}
func (c *commandTrigger) MouseIn(*desktop.MouseEvent)    { c.hover = true; c.Refresh() }
func (c *commandTrigger) MouseMoved(*desktop.MouseEvent) {}
func (c *commandTrigger) MouseOut()                      { c.hover = false; c.Refresh() }
func (c *commandTrigger) Cursor() desktop.Cursor         { return desktop.PointerCursor }

type commandTriggerRenderer struct {
	owner  *commandTrigger
	bg     *canvas.Rectangle
	icon   *canvas.Image
	label  *canvas.Text
	kbdBg  *canvas.Rectangle
	kbdTxt *canvas.Text
}

func (r *commandTriggerRenderer) sync() {
	o := r.owner
	p := paletteCurrent()
	stroke := p.Border
	if o.hover {
		stroke = p.BorderStrong
	}
	r.bg.FillColor = p.Card
	r.bg.StrokeColor = stroke
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = 7
	r.icon.Resource = fyneui.IconResource(fyneui.IconSearch, p.Text3)
	r.label.Color = p.Text3
	r.kbdBg.FillColor = p.Surface1
	r.kbdBg.StrokeColor = p.Border
	r.kbdBg.StrokeWidth = 1
	r.kbdBg.CornerRadius = 4
	r.kbdTxt.Color = p.Text3
	for _, obj := range []fyne.CanvasObject{r.bg, r.icon, r.label, r.kbdBg, r.kbdTxt} {
		obj.Refresh()
	}
}

func (r *commandTriggerRenderer) Layout(size fyne.Size) {
	o := r.owner
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	const iconSize float32 = 13
	r.icon.Resize(fyne.NewSize(iconSize, iconSize))
	r.icon.Move(fyne.NewPos(10, (size.Height-iconSize)/2))
	lh := lineHeightOf("中", uikit.FS12, false)
	lw := measureText(o.text, uikit.FS12, false).Width
	r.label.Resize(fyne.NewSize(lw+2, lh))
	r.label.Move(fyne.NewPos(30, (size.Height-lh)/2))
	kw := measureText(o.kbd, 10, false).Width + 11
	const kh float32 = 16
	kx := size.Width - 7 - kw
	ky := (size.Height - kh) / 2
	r.kbdBg.Resize(fyne.NewSize(kw, kh))
	r.kbdBg.Move(fyne.NewPos(kx, ky))
	klh := lineHeightOf(o.kbd, 10, false)
	r.kbdTxt.Resize(fyne.NewSize(kw, klh))
	r.kbdTxt.Move(fyne.NewPos(kx, (size.Height-klh)/2))
}

func (r *commandTriggerRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.owner.width, r.owner.height)
}

func (r *commandTriggerRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
}

func (r *commandTriggerRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	return []fyne.CanvasObject{o.render.bg, o.render.icon, o.render.label, o.render.kbdBg, o.render.kbdTxt}
}
func (r *commandTriggerRenderer) Destroy() {}

// ── 标题栏 ──────────────────────────────────────────────────────────

type titlebar struct {
	widget.BaseWidget
	app       *App
	bg        *canvas.Rectangle
	line      *canvas.Rectangle
	sep       *canvas.Rectangle
	brand     *brandMark
	brandText *canvas.Text
	toggle    *fyneui.IconButton
	cmd       *commandTrigger
	themeBtn  *fyneui.IconButton
	render    *titlebarRenderer
}

func newTitlebar(a *App) *titlebar {
	t := &titlebar{app: a}
	t.toggle = fyneui.NewIconButton(fyneui.IconButtonConfig{Icon: fyneui.IconPanelLeft, Size: 16, Box: 28, OnTapped: a.ToggleSidebar})
	t.brand = newBrandMark(24)
	t.cmd = newCommandTrigger("搜索任务", "Ctrl K", 260, func() { a.FocusSearch() })
	t.themeBtn = fyneui.NewIconButton(fyneui.IconButtonConfig{Icon: fyneui.IconMoon, Size: 14, Box: 28, OnTapped: func() {
		if a.variant == fyneTheme.VariantDark {
			a.SetTheme(fyneTheme.VariantLight)
		} else {
			a.SetTheme(fyneTheme.VariantDark)
		}
	}})
	t.ExtendBaseWidget(t)
	return t
}

func (t *titlebar) update() {
	if t.themeBtn != nil {
		if t.app.variant == fyneTheme.VariantDark {
			t.themeBtn.SetIcon(fyneui.IconSun)
		} else {
			t.themeBtn.SetIcon(fyneui.IconMoon)
		}
	}
	t.Refresh()
}

func (t *titlebar) CreateRenderer() fyne.WidgetRenderer {
	t.bg = canvas.NewRectangle(color.Transparent)
	t.line = canvas.NewRectangle(color.Transparent)
	t.sep = canvas.NewRectangle(color.Transparent)
	t.brandText = solidText("项目工作台", uikit.FS13, true, color.Black)
	r := &titlebarRenderer{owner: t}
	t.render = r
	r.sync()
	return r
}

type titlebarRenderer struct{ owner *titlebar }

func (r *titlebarRenderer) sync() {
	o := r.owner
	p := paletteCurrent()
	o.bg.FillColor = p.Chrome
	o.line.FillColor = p.Border
	o.sep.FillColor = p.BorderStrong
	o.brandText.Color = p.Text
	for _, obj := range []fyne.CanvasObject{o.bg, o.line, o.sep, o.brand, o.brandText, o.toggle, o.cmd, o.themeBtn} {
		obj.Refresh()
	}
}

func (r *titlebarRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.bg.Resize(size)
	o.bg.Move(fyne.NewPos(0, 0))
	o.line.Resize(fyne.NewSize(size.Width, 1))
	o.line.Move(fyne.NewPos(0, size.Height-1))

	cy := (size.Height - 1) / 2
	o.toggle.Resize(fyne.NewSize(28, 28))
	o.toggle.Move(fyne.NewPos(10, cy-14))
	o.sep.Resize(fyne.NewSize(1, 14))
	o.sep.Move(fyne.NewPos(46, cy-7))
	o.brand.Resize(fyne.NewSize(24, 24))
	o.brand.Move(fyne.NewPos(55, cy-12))
	lh := lineHeightOf("中", uikit.FS13, true)
	lw := measureText("项目工作台", uikit.FS13, true).Width
	o.brandText.Resize(fyne.NewSize(lw+2, lh))
	o.brandText.Move(fyne.NewPos(87, cy-lh/2))

	cw := o.cmd.MinSize().Width
	ch := o.cmd.MinSize().Height
	o.cmd.Resize(fyne.NewSize(cw, ch))
	o.cmd.Move(fyne.NewPos((size.Width-cw)/2, cy-ch/2))

	tb := o.themeBtn.MinSize()
	o.themeBtn.Resize(tb)
	o.themeBtn.Move(fyne.NewPos(size.Width-12-tb.Width, cy-tb.Height/2))
}

func (r *titlebarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(640, uikit.TitlebarHeight)
}

func (r *titlebarRenderer) Refresh() {
	r.sync()
	o := r.owner
	if o.render != nil {
		o.toggle.Refresh()
		o.cmd.Refresh()
		o.themeBtn.Refresh()
		r.Layout(o.Size())
	}
}

func (r *titlebarRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	return []fyne.CanvasObject{o.bg, o.line, o.sep, o.brand, o.brandText, o.toggle, o.cmd, o.themeBtn}
}
func (r *titlebarRenderer) Destroy() {}

// ── 侧栏导航项 ──────────────────────────────────────────────────────

type navItem struct {
	widget.BaseWidget
	label    string
	icon     fyneui.IconName
	count    string
	selected bool
	hover    bool
	onTap    func()
	render   *navItemRenderer
}

var (
	_ fyne.Tappable      = (*navItem)(nil)
	_ desktop.Hoverable  = (*navItem)(nil)
	_ desktop.Cursorable = (*navItem)(nil)
)

func newNavItem(label string, icon fyneui.IconName, count string, selected bool, onTap func()) *navItem {
	n := &navItem{label: label, icon: icon, count: count, selected: selected, onTap: onTap}
	n.ExtendBaseWidget(n)
	return n
}

func (n *navItem) SetSelected(v bool) {
	if n.selected == v {
		return
	}
	n.selected = v
	n.Refresh()
}

func (n *navItem) SetCount(c string) {
	if n.count == c {
		return
	}
	n.count = c
	n.Refresh()
}

type navItemRenderer struct {
	owner    *navItem
	bg       *canvas.Rectangle
	icon     *canvas.Image
	label    *canvas.Text
	countBg  *canvas.Rectangle
	countTxt *canvas.Text
}

func (n *navItem) Tapped(*fyne.PointEvent) {
	if n.onTap != nil {
		n.onTap()
	}
}
func (n *navItem) MouseIn(*desktop.MouseEvent)    { n.hover = true; n.Refresh() }
func (n *navItem) MouseMoved(*desktop.MouseEvent) {}
func (n *navItem) MouseOut()                      { n.hover = false; n.Refresh() }
func (n *navItem) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (n *navItem) CreateRenderer() fyne.WidgetRenderer {
	r := &navItemRenderer{owner: n}
	r.bg = canvas.NewRectangle(color.Transparent)
	r.icon = canvas.NewImageFromResource(nil)
	r.icon.FillMode = canvas.ImageFillContain
	r.label = solidText(n.label, uikit.FS13, false, color.Black)
	r.countBg = canvas.NewRectangle(color.Transparent)
	r.countTxt = solidText(n.count, uikit.FS11, true, color.Black)
	r.countTxt.Alignment = fyne.TextAlignCenter
	n.render = r
	n.apply()
	return r
}

func (n *navItem) apply() {
	r := n.render
	if r == nil {
		return
	}
	p := paletteCurrent()
	var bg, fg, iconCol color.Color = color.Transparent, p.Text2, p.Text2
	bold := false
	switch {
	case n.selected:
		bg = p.AccentSoft
		fg = p.AccentSoftText
		iconCol = p.AccentSoftText
		bold = true
	case n.hover:
		bg = p.Hover
		fg = p.Text
		iconCol = p.Text
	}
	r.bg.FillColor = bg
	r.bg.CornerRadius = uikit.RadiusSM
	r.bg.Refresh()
	r.icon.Resource = fyneui.IconResource(n.icon, iconCol)
	r.icon.Refresh()
	r.label.Color = fg
	r.label.TextStyle = fyne.TextStyle{Bold: bold}
	r.label.Refresh()
	r.countBg.FillColor = p.Active
	r.countBg.CornerRadius = 9
	r.countBg.Refresh()
	r.countTxt.Color = p.Text2
	r.countTxt.Refresh()
	r.Layout(n.Size())
}

func (r *navItemRenderer) Layout(size fyne.Size) {
	o := r.owner
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	const iconSize float32 = 16
	r.icon.Resize(fyne.NewSize(iconSize, iconSize))
	r.icon.Move(fyne.NewPos(12, (size.Height-iconSize)/2))
	lh := lineHeightOf("中", uikit.FS13, false)
	lw := measureText(o.label, uikit.FS13, o.selected).Width
	r.label.Resize(fyne.NewSize(lw+2, lh))
	r.label.Move(fyne.NewPos(38, (size.Height-lh)/2))
	if o.count != "" {
		cw := measureText(o.count, uikit.FS11, true).Width + 12
		if cw < 18 {
			cw = 18
		}
		const ch float32 = 18
		x := size.Width - 8 - cw
		y := (size.Height - ch) / 2
		r.countBg.Resize(fyne.NewSize(cw, ch))
		r.countBg.Move(fyne.NewPos(x, y))
		clh := lineHeightOf("中", uikit.FS11, true)
		r.countTxt.Resize(fyne.NewSize(cw, clh))
		r.countTxt.Move(fyne.NewPos(x, (size.Height-clh)/2))
	}
}

func (r *navItemRenderer) MinSize() fyne.Size { return fyne.NewSize(200, 32) }

func (r *navItemRenderer) Refresh() {
	r.owner.apply()
}

func (r *navItemRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	if o.count != "" {
		return []fyne.CanvasObject{o.render.bg, o.render.icon, o.render.label, o.render.countBg, o.render.countTxt}
	}
	return []fyne.CanvasObject{o.render.bg, o.render.icon, o.render.label}
}
func (r *navItemRenderer) Destroy() {}

// ── 侧栏 ────────────────────────────────────────────────────────────

type sidebar struct {
	widget.BaseWidget
	app       *App
	bg        *canvas.Rectangle
	rightLine *canvas.Rectangle
	footLine  *canvas.Rectangle
	title     *canvas.Text
	plus      *fyneui.IconButton
	headings  []*canvas.Text
	items     []*navItem
	byKey     map[string]*navItem
	tasksItem *navItem
	settings  *navItem
	render    *sidebarRenderer
}

func newSidebar(a *App) *sidebar {
	s := &sidebar{app: a, byKey: map[string]*navItem{}}
	s.plus = fyneui.NewIconButton(fyneui.IconButtonConfig{Icon: fyneui.IconPlus, Size: 15, Box: 26, OnTapped: a.OpenNewTask})
	add := func(key, label string, icon fyneui.IconName, count string, onTap func()) *navItem {
		sel := key == a.active
		it := newNavItem(label, icon, count, sel, onTap)
		s.items = append(s.items, it)
		s.byKey[key] = it
		return it
	}
	s.headings = []*canvas.Text{
		solidText("视图", uikit.FS11, true, color.Black),
		solidText("项目", uikit.FS11, true, color.Black),
		solidText("组件", uikit.FS11, true, color.Black),
	}
	// 视图
	add("kanban", "任务看板", fyneui.IconGrid, "", func() { a.SetPage("kanban") })
	s.tasksItem = add("tasks", "任务列表", fyneui.IconList, strconv.Itoa(a.openCount()), func() { a.SetPage("tasks") })
	add("milestones", "里程碑", fyneui.IconFlag, "", func() { a.SetPage("milestones") })
	add("members", "成员", fyneui.IconUsers, "", func() { a.SetPage("members") })
	// 项目
	for _, proj := range a.projects {
		name := proj
		add("project:"+name, name, fyneui.IconFolder, "", func() { a.SelectProject(name) })
	}
	// 组件
	compIcons := map[string]fyneui.IconName{
		"overview": fyneui.IconBox, "basic": fyneui.IconType, "notice": fyneui.IconBell, "input": fyneui.IconInput,
		"form": fyneui.IconFormCheck, "data": fyneui.IconTable, "feedback": fyneui.IconMessage, "nav": fyneui.IconCompass,
		"advanced": fyneui.IconCompass, "pickers": fyneui.IconSliders, "tablepro": fyneui.IconTable,
		"more": fyneui.IconStar, "extra": fyneui.IconImage,
	}
	for _, p := range ComponentPages {
		key := p.Key
		add(key, p.Label, compIcons[key], "", func() { a.SetPage(key) })
	}
	s.settings = newNavItem("设置", fyneui.IconSliders, "", false, func() { a.SetPage("settings") })
	s.ExtendBaseWidget(s)
	return s
}

func (s *sidebar) update() {
	if s.tasksItem != nil {
		s.tasksItem.SetCount(strconv.Itoa(s.app.openCount()))
	}
	for key, it := range s.byKey {
		it.SetSelected(key == s.app.active)
	}
	s.settings.SetSelected(s.app.active == "settings")
	s.Refresh()
}

func (s *sidebar) CreateRenderer() fyne.WidgetRenderer {
	s.bg = canvas.NewRectangle(color.Transparent)
	s.rightLine = canvas.NewRectangle(color.Transparent)
	s.footLine = canvas.NewRectangle(color.Transparent)
	s.title = solidText("工作区", uikit.FS13, true, color.Black)
	r := &sidebarRenderer{owner: s}
	s.render = r
	s.sync()
	return r
}

func (s *sidebar) sync() {
	p := paletteCurrent()
	s.bg.FillColor = p.Sidebar
	s.rightLine.FillColor = p.Border
	s.footLine.FillColor = p.Border
	s.title.Color = p.Text
	for _, h := range s.headings {
		h.Color = p.Text3
	}
	for _, obj := range []fyne.CanvasObject{s.bg, s.rightLine, s.footLine, s.title, s.plus, s.settings} {
		obj.Refresh()
	}
	for _, h := range s.headings {
		h.Refresh()
	}
	for _, it := range s.items {
		it.Refresh()
	}
}

type sidebarRenderer struct {
	owner *sidebar
	ys    []float32
}

func (r *sidebarRenderer) Layout(size fyne.Size) {
	s := r.owner
	s.bg.Resize(size)
	s.bg.Move(fyne.NewPos(0, 0))
	s.rightLine.Resize(fyne.NewSize(1, size.Height))
	s.rightLine.Move(fyne.NewPos(size.Width-1, 0))

	const padX float32 = 8
	const headH float32 = 26
	s.title.Resize(fyne.NewSize(120, lineHeightOf("中", uikit.FS13, true)))
	s.title.Move(fyne.NewPos(10, 10+(headH-lineHeightOf("中", uikit.FS13, true))/2))
	pb := s.plus.MinSize()
	s.plus.Resize(pb)
	s.plus.Move(fyne.NewPos(size.Width-padX-pb.Width, 10+(headH-pb.Height)/2))

	y := float32(40)
	itemW := size.Width - padX*2
	counts := []int{4, len(s.app.projects), len(ComponentPages)}
	// 页面较多时压缩行距，保证所有导航项位于底部「设置」分隔线之上。
	const groupHeadH float32 = 22
	const groupGap float32 = 4
	contentTop := y
	contentBottom := size.Height - 8 - 32 - 8
	totalItems := 0
	for _, cnt := range counts {
		totalItems += cnt
	}
	step := float32(34)
	avail := contentBottom - contentTop - float32(len(counts))*(groupHeadH+groupGap)
	if totalItems > 0 && avail/float32(totalItems) < step {
		step = avail / float32(totalItems)
	}
	itemH := step - 2
	if itemH > 32 {
		itemH = 32
	}
	if itemH < 22 {
		itemH = 22
	}
	idx := 0
	for gi, cnt := range counts {
		if gi >= len(s.headings) {
			break
		}
		h := s.headings[gi]
		h.Resize(fyne.NewSize(120, lineHeightOf("中", uikit.FS11, true)))
		h.Move(fyne.NewPos(18, y+(groupHeadH-lineHeightOf("中", uikit.FS11, true))/2))
		y += groupHeadH
		for i := 0; i < cnt && idx < len(s.items); i++ {
			it := s.items[idx]
			idx++
			it.Resize(fyne.NewSize(itemW, itemH))
			it.Move(fyne.NewPos(padX, y))
			y += step
		}
		y += groupGap
	}

	const itemHFooter float32 = 32
	settingY := size.Height - 8 - itemHFooter
	s.settings.Resize(fyne.NewSize(itemW, itemHFooter))
	s.settings.Move(fyne.NewPos(padX, settingY))
	s.footLine.Resize(fyne.NewSize(itemW, 1))
	s.footLine.Move(fyne.NewPos(padX, settingY-8))
}

func (r *sidebarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(uikit.SidebarWidth, 640)
}

func (r *sidebarRenderer) Refresh() {
	r.owner.sync()
	r.Layout(r.owner.Size())
}

func (r *sidebarRenderer) Objects() []fyne.CanvasObject {
	s := r.owner
	objs := []fyne.CanvasObject{s.bg, s.rightLine, s.footLine, s.title, s.plus}
	for _, h := range s.headings {
		objs = append(objs, h)
	}
	for _, it := range s.items {
		objs = append(objs, it)
	}
	objs = append(objs, s.settings)
	return objs
}
func (r *sidebarRenderer) Destroy() {}

// ── 状态栏 ──────────────────────────────────────────────────────────

type statusBar struct {
	widget.BaseWidget
	app      *App
	bg       *canvas.Rectangle
	line     *canvas.Rectangle
	labels   [3]*canvas.Text
	values   [3]*canvas.Text
	barTrack *canvas.Rectangle
	barFill  *canvas.Rectangle
	seps     [2]*canvas.Rectangle
	syncLbl  *canvas.Text
	syncVal  *canvas.Text
	render   *statusBarRenderer
}

func newStatusBar(a *App) *statusBar {
	s := &statusBar{app: a}
	s.ExtendBaseWidget(s)
	return s
}

func (s *statusBar) CreateRenderer() fyne.WidgetRenderer {
	s.bg = canvas.NewRectangle(color.Transparent)
	s.line = canvas.NewRectangle(color.Transparent)
	names := [3]string{"进行中", "已逾期", "本周截止"}
	for i := range names {
		s.labels[i] = solidText(names[i], uikit.FS12, false, color.Black)
		s.values[i] = solidText("0", uikit.FS12, false, color.Black)
	}
	s.barTrack = canvas.NewRectangle(color.Transparent)
	s.barFill = canvas.NewRectangle(color.Transparent)
	for i := range s.seps {
		s.seps[i] = canvas.NewRectangle(color.Transparent)
	}
	s.syncLbl = solidText("同步于", uikit.FS12, false, color.Black)
	s.syncVal = solidText("", uikit.FS12, false, color.Black)
	r := &statusBarRenderer{owner: s}
	s.render = r
	s.updateValues()
	s.sync()
	return r
}

func (s *statusBar) update() {
	if s.render == nil {
		return
	}
	s.updateValues()
	s.Refresh()
}

func (s *statusBar) updateValues() {
	doing, overdue, week := s.app.counts()
	s.values[0].Text = strconv.Itoa(doing)
	s.values[1].Text = strconv.Itoa(overdue)
	s.values[2].Text = strconv.Itoa(week)
	s.syncVal.Text = s.app.syncAt.Format("01-02 15:04")
	for i := range s.values {
		s.values[i].Refresh()
	}
	s.syncVal.Refresh()
}

func (s *statusBar) ratio() float32 {
	doing, _, _ := s.app.counts()
	open := s.app.openCount()
	if open <= 0 {
		return 0
	}
	return float32(doing) / float32(open)
}

func (s *statusBar) sync() {
	p := paletteCurrent()
	s.bg.FillColor = p.Chrome
	s.line.FillColor = p.Border
	for i := range s.labels {
		s.labels[i].Color = p.Text3
		s.values[i].Color = p.Text2
		s.labels[i].Refresh()
		s.values[i].Refresh()
	}
	s.barTrack.FillColor = p.Active
	s.barTrack.CornerRadius = 2
	s.barTrack.Refresh()
	s.barFill.FillColor = p.Accent
	s.barFill.CornerRadius = 2
	s.barFill.Refresh()
	for i := range s.seps {
		s.seps[i].FillColor = p.BorderStrong
		s.seps[i].Refresh()
	}
	s.syncLbl.Color = p.Text3
	s.syncVal.Color = p.Text2
	s.bg.Refresh()
	s.line.Refresh()
	s.syncLbl.Refresh()
	s.syncVal.Refresh()
}

type statusBarRenderer struct{ owner *statusBar }

func (r *statusBarRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.bg.Resize(size)
	o.bg.Move(fyne.NewPos(0, 0))
	o.line.Resize(fyne.NewSize(size.Width, 1))
	o.line.Move(fyne.NewPos(0, 0))
	lh := lineHeightOf("中", uikit.FS12, false)
	cy := (size.Height - lh) / 2

	const barW float32 = 34
	const barH float32 = 4
	x := float32(14)
	for i := 0; i < 3; i++ {
		lw := measureText(o.labels[i].Text, uikit.FS12, false).Width
		o.labels[i].Resize(fyne.NewSize(lw+1, lh))
		o.labels[i].Move(fyne.NewPos(x, cy))
		x += lw + 6
		vw := measureText(o.values[i].Text, uikit.FS12, false).Width
		o.values[i].Resize(fyne.NewSize(vw+1, lh))
		o.values[i].Move(fyne.NewPos(x, cy))
		x += vw + 10
		if i == 0 {
			o.barTrack.Resize(fyne.NewSize(barW, barH))
			o.barTrack.Move(fyne.NewPos(x, (size.Height-barH)/2))
			fw := barW * o.ratio()
			if fw > 0 && fw < 2 {
				fw = 2
			}
			o.barFill.Resize(fyne.NewSize(fw, barH))
			o.barFill.Move(fyne.NewPos(x, (size.Height-barH)/2))
			x += barW + 10
		}
		if i < 2 {
			o.seps[i].Resize(fyne.NewSize(1, 10))
			o.seps[i].Move(fyne.NewPos(x, (size.Height-10)/2))
			x += 10
		}
	}
	slw := measureText(o.syncLbl.Text, uikit.FS12, false).Width
	svw := measureText(o.syncVal.Text, uikit.FS12, false).Width
	svx := size.Width - 12 - svw
	o.syncVal.Resize(fyne.NewSize(svw+1, lh))
	o.syncVal.Move(fyne.NewPos(svx, cy))
	o.syncLbl.Resize(fyne.NewSize(slw+1, lh))
	o.syncLbl.Move(fyne.NewPos(svx-5-slw, cy))
}

func (r *statusBarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(420, uikit.StatusbarHeight)
}

func (r *statusBarRenderer) Refresh() {
	r.owner.sync()
	r.Layout(r.owner.Size())
}

func (r *statusBarRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	objs := []fyne.CanvasObject{o.bg, o.line}
	for i := 0; i < 3; i++ {
		objs = append(objs, o.labels[i], o.values[i])
		if i == 0 {
			objs = append(objs, o.barTrack, o.barFill)
		}
		if i < 2 {
			objs = append(objs, o.seps[i])
		}
	}
	objs = append(objs, o.syncLbl, o.syncVal)
	return objs
}
func (r *statusBarRenderer) Destroy() {}

// ── 应用外壳布局 ────────────────────────────────────────────────────

// shellLayout 把标题栏、侧栏、状态栏与主滚动区拼成 Reims 工作台外壳：
// 标题栏与状态栏横贯整窗，侧栏夹在两者之间且不加额外内边距。
type shellLayout struct{}

func (shellLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) < 4 {
		return
	}
	top, left, center, bottom := objs[0], objs[1], objs[2], objs[3]
	top.Resize(fyne.NewSize(size.Width, uikit.TitlebarHeight))
	top.Move(fyne.NewPos(0, 0))
	bottom.Resize(fyne.NewSize(size.Width, uikit.StatusbarHeight))
	bottom.Move(fyne.NewPos(0, size.Height-uikit.StatusbarHeight))
	bodyH := size.Height - uikit.TitlebarHeight - uikit.StatusbarHeight
	leftW := float32(0)
	if left != nil && left.Visible() {
		leftW = uikit.SidebarWidth
		left.Resize(fyne.NewSize(leftW, bodyH))
		left.Move(fyne.NewPos(0, uikit.TitlebarHeight))
	}
	center.Resize(fyne.NewSize(size.Width-leftW, bodyH))
	center.Move(fyne.NewPos(leftW, uikit.TitlebarHeight))
}

func (shellLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(960, 620)
}
