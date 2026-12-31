package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// DescriptionItem 是描述列表的一项；Span 为占用的列数（默认 1）。
type DescriptionItem struct {
	Label string
	Value string
	Span  int
}

// DescriptionsConfig 是描述列表配置。
type DescriptionsConfig struct {
	Title  string
	Column int // 每行列数，默认 3
	Items  []DescriptionItem
}

// Descriptions 是键值对描述列表（对应 Ant Design Descriptions）。
type Descriptions struct {
	widget.BaseWidget
	cfg    DescriptionsConfig
	render *descriptionsRenderer
}

// NewDescriptions 创建描述列表。
func NewDescriptions(cfg DescriptionsConfig) *Descriptions {
	if cfg.Column <= 0 {
		cfg.Column = 3
	}
	d := &Descriptions{cfg: cfg}
	d.ExtendBaseWidget(d)
	return d
}

func (d *Descriptions) CreateRenderer() fyne.WidgetRenderer {
	if d.render == nil {
		r := &descriptionsRenderer{owner: d}
		r.build()
		d.render = r
		r.sync()
	}
	return d.render
}

type descPlace struct {
	row, col, span int
}

type descriptionsRenderer struct {
	owner   *Descriptions
	bg      *canvas.Rectangle
	title   *canvas.Text
	labels  []*canvas.Text
	values  []*canvas.Text
	places  []descPlace
	rows    int
	objects []fyne.CanvasObject
}

func (r *descriptionsRenderer) build() {
	o := r.owner
	cfg := o.cfg
	r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
	r.title = textObj(cfg.Title, uikit.FS14, color.Black, true)
	r.objects = []fyne.CanvasObject{r.bg}
	if cfg.Title != "" {
		r.objects = append(r.objects, r.title)
	}
	r.labels = make([]*canvas.Text, len(cfg.Items))
	r.values = make([]*canvas.Text, len(cfg.Items))
	r.places = make([]descPlace, len(cfg.Items))
	row, col := 0, 0
	for i, it := range cfg.Items {
		span := it.Span
		if span <= 0 {
			span = 1
		}
		if span > cfg.Column {
			span = cfg.Column
		}
		if col+span > cfg.Column {
			row++
			col = 0
		}
		r.places[i] = descPlace{row: row, col: col, span: span}
		col += span
		if col >= cfg.Column {
			row++
			col = 0
		}
		r.labels[i] = textObj(it.Label, uikit.FS12, color.Black, false)
		r.values[i] = textObj(it.Value, uikit.FS13, color.Black, false)
		r.objects = append(r.objects, r.labels[i], r.values[i])
	}
	if col > 0 {
		row++
	}
	r.rows = row
	if r.rows == 0 {
		r.rows = 1
	}
}

func (r *descriptionsRenderer) sync() {
	o := r.owner
	p := paletteOfWidget(o)
	r.bg.FillColor = p.Surface1
	r.bg.StrokeColor = p.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusLG
	r.bg.Refresh()
	r.title.Text = o.cfg.Title
	r.title.Color = p.Text
	r.title.Refresh()
	for i, it := range o.cfg.Items {
		r.labels[i].Text = it.Label
		r.labels[i].Color = p.Text3
		r.labels[i].Refresh()
		r.values[i].Text = it.Value
		r.values[i].Color = p.Text
		r.values[i].Refresh()
	}
}

func (r *descriptionsRenderer) titleBlock() float32 {
	o := r.owner
	if o.cfg.Title == "" {
		return 0
	}
	return measure(o.cfg.Title, uikit.FS14, true).Height + uikit.Spacing3
}

func (r *descriptionsRenderer) rowHeight() float32 {
	labelH := measure("标签", uikit.FS12, false).Height
	valueH := measure("内容", uikit.FS13, false).Height
	return labelH + 4 + valueH
}

func (r *descriptionsRenderer) Layout(size fyne.Size) {
	o := r.owner
	cfg := o.cfg
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	pad := uikit.Spacing4
	y := pad
	if cfg.Title != "" {
		th := measure(cfg.Title, uikit.FS14, true).Height
		tw := measure(cfg.Title, uikit.FS14, true).Width + 2
		r.title.Resize(fyne.NewSize(tw, th))
		r.title.Move(fyne.NewPos(pad, y))
		y += th + uikit.Spacing3
	}
	innerW := size.Width - pad*2
	cols := cfg.Column
	const gapX float32 = 16
	const gapY float32 = 12
	unitW := (innerW - gapX*float32(cols-1)) / float32(cols)
	if unitW < 40 {
		unitW = 40
	}
	labelH := measure("标签", uikit.FS12, false).Height
	valueH := measure("内容", uikit.FS13, false).Height
	rowH := labelH + 4 + valueH
	for i := range cfg.Items {
		pl := r.places[i]
		x := pad + float32(pl.col)*(unitW+gapX)
		w := unitW*float32(pl.span) + gapX*float32(pl.span-1)
		ry := y + float32(pl.row)*(rowH+gapY)
		lab := r.labels[i]
		lab.Resize(fyne.NewSize(w, labelH))
		lab.Move(fyne.NewPos(x, ry))
		val := r.values[i]
		val.Resize(fyne.NewSize(w, valueH))
		val.Move(fyne.NewPos(x, ry+labelH+4))
	}
}

func (r *descriptionsRenderer) MinSize() fyne.Size {
	o := r.owner
	cfg := o.cfg
	pad := uikit.Spacing4
	labelH := measure("标签", uikit.FS12, false).Height
	valueH := measure("内容", uikit.FS13, false).Height
	rowH := labelH + 4 + valueH
	cellW := float32(72)
	for _, it := range cfg.Items {
		lw := measure(it.Label, uikit.FS12, false).Width + 2
		vw := measure(it.Value, uikit.FS13, false).Width + 2
		span := it.Span
		if span <= 0 {
			span = 1
		}
		if span > cfg.Column {
			span = cfg.Column
		}
		if lw > cellW {
			cellW = lw
		}
		if vw/float32(span) > cellW {
			cellW = vw / float32(span)
		}
	}
	const gapX float32 = 16
	const gapY float32 = 12
	w := pad*2 + float32(cfg.Column)*cellW + gapX*float32(cfg.Column-1)
	h := pad*2 + r.titleBlock() + float32(r.rows)*rowH + gapY*float32(r.rows-1)
	return fyne.NewSize(w, h)
}

func (r *descriptionsRenderer) Refresh() {
	r.sync()
	r.Layout(r.owner.Size())
}

func (r *descriptionsRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *descriptionsRenderer) Destroy()                     {}
