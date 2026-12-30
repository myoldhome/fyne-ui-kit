package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// ListItem 是列表的一项。
type ListItem struct {
	Title       string
	Description string
	Meta        string
	Avatar      string // 头像文字（通常取姓名首字）；为空时取 Title 首字
	Extra       fyne.CanvasObject
	Disabled    bool
	OnTapped    func()
}

// ListConfig 是列表配置（对应 Ant Design List）。
type ListConfig struct {
	Items        []ListItem
	Bordered     bool // 是否显示外框与分隔线
	OnItemTapped func(index int, item ListItem)
}

// List 是通用列表，支持头像、描述、元信息、右侧附加内容与行点击。
type List struct {
	widget.BaseWidget
	cfg        ListConfig
	render     *listRenderer
	hoverIndex int
	pressedIdx int
}

var (
	_ fyne.Tappable      = (*List)(nil)
	_ desktop.Hoverable  = (*List)(nil)
	_ desktop.Cursorable = (*List)(nil)
)

// NewList 创建列表。
func NewList(cfg ListConfig) *List {
	l := &List{cfg: cfg, hoverIndex: -1, pressedIdx: -1}
	l.ExtendBaseWidget(l)
	return l
}

type listRow struct {
	item       ListItem
	bg         *canvas.Rectangle
	line       *canvas.Rectangle
	avatar     *canvas.Rectangle
	avatarText *canvas.Text
	titles     []*canvas.Text
	desc       []*canvas.Text
	meta       *canvas.Text
	extra      fyne.CanvasObject
	y          float32
	h          float32
}

type listRenderer struct {
	owner   *List
	bg      *canvas.Rectangle
	rows    []*listRow
	objects []fyne.CanvasObject
	lastW   float32
	totalH  float32
}

const (
	listPadX    float32 = 16
	listPadY    float32 = 12
	listAvatar  float32 = 32
	listAvatarG float32 = 12
)

func (l *List) CreateRenderer() fyne.WidgetRenderer {
	if l.render == nil {
		r := &listRenderer{owner: l}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
		r.rebuild(520)
		l.render = r
	}
	return l.render
}

func (r *listRenderer) rebuild(width float32) {
	r.lastW = width
	r.rows = nil
	r.objects = []fyne.CanvasObject{r.bg}
	y := float32(0)
	if r.owner.cfg.Bordered {
		y = 1
	}
	for i := range r.owner.cfg.Items {
		it := r.owner.cfg.Items[i]
		row := &listRow{item: it, extra: it.Extra, y: y}
		row.bg = newRoundRect(color.Transparent, color.Transparent, 0, 6)
		row.line = canvas.NewRectangle(color.Transparent)
		hasAvatar := it.Avatar != "" || it.Title != ""
		avatarBlock := float32(0)
		avatarStr := it.Avatar
		if avatarStr == "" && it.Title != "" {
			avatarStr = string([]rune(it.Title)[0])
		}
		if hasAvatar && avatarStr != "" {
			avatarBlock = listAvatar + listAvatarG
			row.avatar = newRoundRect(color.Transparent, color.Transparent, 0, listAvatar/2)
			row.avatarText = textObj(avatarStr, uikit.FS13, color.Black, true)
			row.avatarText.Alignment = fyne.TextAlignCenter
		}
		extraW := float32(0)
		if it.Extra != nil {
			extraW = it.Extra.MinSize().Width + 12
		}
		textW := width - listPadX*2 - avatarBlock - extraW
		if textW < 80 {
			textW = 80
		}
		titleLH := measure("中", uikit.FS13, false).Height
		smallLH := measure("中", uikit.FS12, false).Height
		for _, ln := range wrapText(it.Title, uikit.FS13, false, textW) {
			t := textObj(ln, uikit.FS13, color.Black, false)
			row.titles = append(row.titles, t)
		}
		if it.Description != "" {
			for _, ln := range wrapText(it.Description, uikit.FS12, false, textW) {
				t := textObj(ln, uikit.FS12, color.Black, false)
				row.desc = append(row.desc, t)
			}
		}
		if it.Meta != "" {
			row.meta = textObj(it.Meta, uikit.FS12, color.Black, false)
		}
		contentH := float32(len(row.titles)) * titleLH
		if len(row.desc) > 0 {
			contentH += 3 + float32(len(row.desc))*smallLH
		}
		if row.meta != nil {
			contentH += 3 + smallLH
		}
		rowH := contentH + listPadY*2
		if rowH < 56 {
			rowH = 56
		}
		if it.Extra != nil {
			if eh := it.Extra.MinSize().Height + 16; eh > rowH {
				rowH = eh
			}
		}
		row.h = rowH
		y += rowH
		r.rows = append(r.rows, row)
		// 绘制顺序：行背景 → 分隔线 → 头像 → 文本 → Extra
		r.objects = append(r.objects, row.bg, row.line)
		if row.avatar != nil {
			r.objects = append(r.objects, row.avatar, row.avatarText)
		}
		for _, t := range row.titles {
			r.objects = append(r.objects, t)
		}
		for _, t := range row.desc {
			r.objects = append(r.objects, t)
		}
		if row.meta != nil {
			r.objects = append(r.objects, row.meta)
		}
		if row.extra != nil {
			r.objects = append(r.objects, row.extra)
		}
	}
	if r.owner.cfg.Bordered {
		y += 1
	}
	r.totalH = y
	if r.totalH < 8 {
		r.totalH = 8
	}
}

func (r *listRenderer) sync() {
	p := paletteOfWidget(r.owner)
	if r.owner.cfg.Bordered {
		r.bg.FillColor = p.Card
		r.bg.StrokeColor = p.Border
		r.bg.StrokeWidth = 1
		r.bg.CornerRadius = uikit.RadiusLG
	} else {
		r.bg.FillColor = color.Transparent
		r.bg.StrokeColor = color.Transparent
		r.bg.StrokeWidth = 0
	}
	r.bg.Refresh()
	for i, row := range r.rows {
		it := row.item
		if !it.Disabled && i == r.owner.hoverIndex {
			row.bg.FillColor = p.Hover
		} else {
			row.bg.FillColor = color.Transparent
		}
		row.bg.Refresh()
		if r.owner.cfg.Bordered && i < len(r.rows)-1 {
			row.line.FillColor = p.Border
		} else {
			row.line.FillColor = color.Transparent
		}
		row.line.Refresh()
		if row.avatar != nil {
			row.avatar.FillColor = p.AccentSoft
			row.avatar.Refresh()
			row.avatarText.Color = p.AccentSoftText
			row.avatarText.Refresh()
		}
		titleCol := p.Text
		descCol := p.Text2
		metaCol := p.Text3
		if it.Disabled {
			titleCol = p.Text3
			descCol = p.Text3
			metaCol = p.Text3
		}
		for _, t := range row.titles {
			t.Color = titleCol
			t.Refresh()
		}
		for _, t := range row.desc {
			t.Color = descCol
			t.Refresh()
		}
		if row.meta != nil {
			row.meta.Color = metaCol
			row.meta.Refresh()
		}
		if row.extra != nil {
			row.extra.Refresh()
		}
	}
}

func (r *listRenderer) Layout(size fyne.Size) {
	if size.Width > 0 && size.Width != r.lastW {
		r.rebuild(size.Width)
		r.sync()
	}
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	titleLH := measure("中", uikit.FS13, false).Height
	smallLH := measure("中", uikit.FS12, false).Height
	for _, row := range r.rows {
		row.bg.Resize(fyne.NewSize(size.Width-2, row.h))
		row.bg.Move(fyne.NewPos(1, row.y))
		if row.line != nil {
			row.line.Resize(fyne.NewSize(size.Width-listPadX*2, 1))
			row.line.Move(fyne.NewPos(listPadX, row.y+row.h-1))
		}
		x := listPadX
		if row.avatar != nil {
			row.avatar.Resize(fyne.NewSize(listAvatar, listAvatar))
			row.avatar.Move(fyne.NewPos(listPadX, row.y+(row.h-listAvatar)/2))
			row.avatarText.Resize(fyne.NewSize(listAvatar, titleLH))
			row.avatarText.Move(fyne.NewPos(listPadX, row.y+(row.h-titleLH)/2))
			x += listAvatar + listAvatarG
		}
		ew := float32(0)
		if row.extra != nil {
			ems := row.extra.MinSize()
			ew = ems.Width + 12
			row.extra.Resize(ems)
			row.extra.Move(fyne.NewPos(size.Width-listPadX-ems.Width, row.y+(row.h-ems.Height)/2))
		}
		textW := size.Width - x - listPadX - ew
		if textW < 40 {
			textW = 40
		}
		contentH := float32(len(row.titles))*titleLH + float32(len(row.desc))*smallLH
		if len(row.desc) > 0 {
			contentH += 3
		}
		if row.meta != nil {
			contentH += 3 + smallLH
		}
		ty := row.y + (row.h-contentH)/2
		for _, t := range row.titles {
			t.Resize(fyne.NewSize(textW, titleLH))
			t.Move(fyne.NewPos(x, ty))
			ty += titleLH
		}
		if len(row.desc) > 0 {
			ty += 3
		}
		for _, t := range row.desc {
			t.Resize(fyne.NewSize(textW, smallLH))
			t.Move(fyne.NewPos(x, ty))
			ty += smallLH
		}
		if row.meta != nil {
			ty += 3
			row.meta.Resize(fyne.NewSize(textW, smallLH))
			row.meta.Move(fyne.NewPos(x, ty))
		}
	}
}

func (r *listRenderer) MinSize() fyne.Size {
	return fyne.NewSize(520, r.totalH)
}

func (r *listRenderer) Refresh() {
	r.sync()
	if w := r.owner.Size().Width; w > 0 && w != r.lastW {
		r.rebuild(w)
		r.sync()
		r.Layout(r.owner.Size())
	}
}

func (r *listRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *listRenderer) Destroy()                     {}

func (l *List) indexAt(pos fyne.Position) int {
	if l.render == nil {
		return -1
	}
	for i, row := range l.render.rows {
		if pos.Y >= row.y && pos.Y < row.y+row.h {
			return i
		}
	}
	return -1
}

func (l *List) Tapped(e *fyne.PointEvent) {
	if e == nil {
		return
	}
	i := l.indexAt(e.Position)
	if i < 0 || i >= len(l.cfg.Items) {
		return
	}
	it := l.cfg.Items[i]
	if it.Disabled {
		return
	}
	if it.OnTapped != nil {
		it.OnTapped()
	}
	if l.cfg.OnItemTapped != nil {
		l.cfg.OnItemTapped(i, it)
	}
}

func (l *List) MouseIn(*desktop.MouseEvent) {}

func (l *List) MouseMoved(e *desktop.MouseEvent) {
	if e == nil {
		return
	}
	i := l.indexAt(e.Position)
	if i >= 0 && i < len(l.cfg.Items) && l.cfg.Items[i].Disabled {
		i = -1
	}
	if i != l.hoverIndex {
		l.hoverIndex = i
		l.Refresh()
	}
}

func (l *List) MouseOut() {
	if l.hoverIndex != -1 {
		l.hoverIndex = -1
		l.Refresh()
	}
}

func (l *List) Cursor() desktop.Cursor {
	if l.hoverIndex >= 0 && l.hoverIndex < len(l.cfg.Items) && !l.cfg.Items[l.hoverIndex].Disabled {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}
