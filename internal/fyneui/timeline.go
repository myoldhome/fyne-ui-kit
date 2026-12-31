package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// TimelineItem 是时间轴的一项。
type TimelineItem struct {
	Title       string
	Description string
	Time        string
	Status      Status // 默认 StatusInfo（蓝色）
}

// TimelineConfig 是时间轴配置（对应 Ant Design Timeline）。
type TimelineConfig struct {
	Items []TimelineItem
}

// Timeline 是纵向时间轴。
type Timeline struct {
	widget.BaseWidget
	cfg    TimelineConfig
	render *timelineRenderer
}

// NewTimeline 创建时间轴。
func NewTimeline(cfg TimelineConfig) *Timeline {
	t := &Timeline{cfg: cfg}
	t.ExtendBaseWidget(t)
	return t
}

type timelineRow struct {
	line   *canvas.Rectangle
	dot    *canvas.Rectangle
	titles []*canvas.Text
	time   *canvas.Text
	desc   []*canvas.Text
	y      float32
	h      float32
}

type timelineRenderer struct {
	owner   *Timeline
	rows    []*timelineRow
	objects []fyne.CanvasObject
	lastW   float32
	totalH  float32
}

const timelineRailW float32 = 28

func (r *Timeline) CreateRenderer() fyne.WidgetRenderer {
	if r.render == nil {
		rr := &timelineRenderer{owner: r}
		rr.rebuild(520)
		r.render = rr
	}
	return r.render
}

func (rr *timelineRenderer) rebuild(width float32) {
	rr.lastW = width
	rr.rows = nil
	rr.objects = nil
	contentW := width - timelineRailW
	if contentW < 120 {
		contentW = 120
	}
	y := float32(0)
	lineH := measure("中", uikit.FS12, false).Height
	titleLH := measure("中", uikit.FS13, true).Height
	for i, it := range rr.owner.cfg.Items {
		row := &timelineRow{y: y}
		row.line = canvas.NewRectangle(color.Transparent)
		row.dot = newRoundRect(color.Transparent, color.Transparent, 0, 5)
		row.dot.Resize(fyne.NewSize(10, 10))
		timeW := float32(0)
		if it.Time != "" {
			row.time = textObj(it.Time, uikit.FS12, color.Black, false)
			row.time.Alignment = fyne.TextAlignTrailing
			timeW = measure(it.Time, uikit.FS12, false).Width + 1
		}
		titleW := contentW - timeW - 10
		if titleW < 60 {
			titleW = 60
		}
		for _, ln := range wrapText(it.Title, uikit.FS13, true, titleW) {
			t := textObj(ln, uikit.FS13, color.Black, true)
			row.titles = append(row.titles, t)
			rr.objects = append(rr.objects, t)
		}
		if row.time != nil {
			rr.objects = append(rr.objects, row.time)
		}
		descY := float32(len(row.titles)) * titleLH
		if len(row.titles) > 0 {
			descY += 4
		}
		if it.Description != "" {
			for _, ln := range wrapText(it.Description, uikit.FS12, false, contentW) {
				t := textObj(ln, uikit.FS12, color.Black, false)
				row.desc = append(row.desc, t)
				rr.objects = append(rr.objects, t)
			}
			descY += float32(len(row.desc)) * lineH
		}
		h := descY
		if h < 18 {
			h = 18
		}
		row.h = h
		y += h
		if i < len(rr.owner.cfg.Items)-1 {
			y += 20
		}
		rr.rows = append(rr.rows, row)
		// 连线和圆点放到对象列表最前，保证压在文字下方
		rr.objects = append(rr.objects, row.line)
		rr.objects = append(rr.objects, row.dot)
	}
	rr.totalH = y + 12
	if rr.totalH < 40 {
		rr.totalH = 40
	}
}

func (rr *timelineRenderer) sync() {
	p := paletteOfWidget(rr.owner)
	for i, row := range rr.rows {
		var st Status
		if i < len(rr.owner.cfg.Items) {
			st = rr.owner.cfg.Items[i].Status
		}
		fg, _, _, _ := statusColors(p, st)
		row.dot.FillColor = fg
		row.dot.Refresh()
		row.line.FillColor = p.Border
		row.line.Refresh()
		for _, t := range row.titles {
			t.Color = p.Text
			t.Refresh()
		}
		if row.time != nil {
			row.time.Color = p.Text3
			row.time.Refresh()
		}
		for _, t := range row.desc {
			t.Color = p.Text2
			t.Refresh()
		}
	}
}

func (rr *timelineRenderer) Layout(size fyne.Size) {
	if size.Width != rr.lastW && size.Width > 0 {
		rr.rebuild(size.Width)
		rr.sync()
	}
	contentW := size.Width - timelineRailW
	if contentW < 120 {
		contentW = 120
	}
	titleLH := measure("中", uikit.FS13, true).Height
	lineH := measure("中", uikit.FS12, false).Height
	railCX := float32(5)
	for i, row := range rr.rows {
		dotY := row.y + (titleLH-10)/2
		row.dot.Move(fyne.NewPos(railCX, dotY))
		// 连线从本项圆点下方连接到下一项圆点上方
		if i < len(rr.rows)-1 {
			next := rr.rows[i+1]
			nextDotY := next.y + (titleLH-10)/2
			lineY := dotY + 12
			lineH := nextDotY - lineY - 2
			if lineH < 0 {
				lineH = 0
			}
			row.line.Resize(fyne.NewSize(2, lineH))
			row.line.Move(fyne.NewPos(railCX+4, lineY))
			row.line.Show()
		} else {
			row.line.Hide()
		}
		ty := row.y
		for _, t := range row.titles {
			t.Resize(fyne.NewSize(contentW, titleLH))
			t.Move(fyne.NewPos(timelineRailW, ty))
			ty += titleLH
		}
		if row.time != nil {
			tw := row.time.MinSize().Width
			row.time.Resize(fyne.NewSize(tw+2, titleLH))
			row.time.Move(fyne.NewPos(size.Width-tw-2, row.y))
		}
		dy := row.y + float32(len(row.titles))*titleLH
		if len(row.titles) > 0 {
			dy += 4
		}
		for _, t := range row.desc {
			t.Resize(fyne.NewSize(contentW, lineH))
			t.Move(fyne.NewPos(timelineRailW, dy))
			dy += lineH
		}
	}
}

func (rr *timelineRenderer) MinSize() fyne.Size {
	return fyne.NewSize(520, rr.totalH)
}

func (rr *timelineRenderer) Refresh() {
	rr.sync()
	if w := rr.owner.Size().Width; w > 0 && w != rr.lastW {
		rr.rebuild(w)
		rr.sync()
		rr.Layout(rr.owner.Size())
	}
}

func (rr *timelineRenderer) Objects() []fyne.CanvasObject { return rr.objects }
func (rr *timelineRenderer) Destroy()                     {}
