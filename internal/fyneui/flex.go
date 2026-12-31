package fyneui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// FlexDirection 是 Flex 主轴方向（对应 Ant Design Flex vertical）。
type FlexDirection int

const (
	// FlexRow 水平主轴（默认）。
	FlexRow FlexDirection = iota
	// FlexColumn 垂直主轴（对应 vertical）。
	FlexColumn
)

// FlexAlign 是 Flex 交叉轴对齐方式。
type FlexAlign int

const (
	// FlexAlignStretch 拉伸填满交叉轴（默认）。
	FlexAlignStretch FlexAlign = iota
	FlexAlignStart
	FlexAlignCenter
	FlexAlignEnd
)

// FlexJustify 是 Flex 主轴排列方式。
type FlexJustify int

const (
	FlexJustifyStart FlexJustify = iota
	FlexJustifyCenter
	FlexJustifyEnd
	FlexJustifySpaceBetween
	FlexJustifySpaceAround
)

// FlexConfig 是 Flex 布局配置。
type FlexConfig struct {
	Direction FlexDirection // 主轴方向，默认 FlexRow
	Wrap      bool          // 水平主轴时是否自动换行
	Justify   FlexJustify   // 主轴排列，默认 FlexJustifyStart
	Align     FlexAlign     // 交叉轴对齐，默认 FlexAlignStretch
	Gap       float32       // 主轴与交叉轴间距的简写；<=0 时按 0 处理
	RowGap    float32       // 多行之间的垂直间距；>0 时覆盖 Gap
	ColumnGap float32       // 主轴方向的水平间距；>0 时覆盖 Gap
}

func normalizeFlexConfig(cfg FlexConfig) FlexConfig {
	if cfg.Gap < 0 {
		cfg.Gap = 0
	}
	if cfg.ColumnGap <= 0 {
		cfg.ColumnGap = cfg.Gap
	}
	if cfg.RowGap <= 0 {
		cfg.RowGap = cfg.Gap
	}
	if cfg.Direction != FlexColumn {
		cfg.Direction = FlexRow
	}
	if cfg.Align < FlexAlignStretch || cfg.Align > FlexAlignEnd {
		cfg.Align = FlexAlignStretch
	}
	if cfg.Justify < FlexJustifyStart || cfg.Justify > FlexJustifySpaceAround {
		cfg.Justify = FlexJustifyStart
	}
	return cfg
}

// Flex 创建弹性布局容器。水平方向支持换行、主轴对齐/两端/环绕分配与交叉轴拉伸；
// 垂直方向支持按可用宽度测量换行文本高度，并结合 Wrap（仅水平）按可用宽度计算高度。
func NewFlex(cfg FlexConfig, items ...fyne.CanvasObject) *fyne.Container {
	return container.New(flexLayout{cfg: normalizeFlexConfig(cfg)}, items...)
}

type flexLayout struct {
	cfg FlexConfig
}

type flexLine struct {
	items []int
}

func visibleIndexes(objs []fyne.CanvasObject) []int {
	out := make([]int, 0, len(objs))
	for i, o := range objs {
		if o != nil && o.Visible() {
			out = append(out, i)
		}
	}
	return out
}

func (f flexLayout) lines(objs []fyne.CanvasObject, width float32) []flexLine {
	vis := visibleIndexes(objs)
	if len(vis) == 0 {
		return nil
	}
	if f.cfg.Direction == FlexColumn || !f.cfg.Wrap {
		return []flexLine{{items: vis}}
	}
	if width < 0 {
		width = 0
	}
	lines := make([]flexLine, 0, 1)
	cur := flexLine{}
	used := float32(0)
	for _, idx := range vis {
		w := objs[idx].MinSize().Width
		if len(cur.items) > 0 && used+f.cfg.ColumnGap+w > width {
			lines = append(lines, cur)
			cur = flexLine{}
			used = 0
		}
		if len(cur.items) > 0 {
			used += f.cfg.ColumnGap
		}
		cur.items = append(cur.items, idx)
		used += w
	}
	if len(cur.items) > 0 {
		lines = append(lines, cur)
	}
	return lines
}

func (f flexLayout) flexMainGap() float32 {
	if f.cfg.Direction == FlexColumn {
		return f.cfg.RowGap
	}
	return f.cfg.ColumnGap
}

func (f flexLayout) flexCrossGap() float32 {
	if f.cfg.Direction == FlexColumn {
		return f.cfg.ColumnGap
	}
	return f.cfg.RowGap
}

func (f flexLayout) FlexHeightForWidth(objs []fyne.CanvasObject, width float32) float32 {
	vis := visibleIndexes(objs)
	if len(vis) == 0 {
		return 0
	}
	if f.cfg.Direction == FlexColumn {
		gap := f.cfg.RowGap
		total := gap * float32(maxInt(0, len(vis)-1))
		for _, idx := range vis {
			total += HeightForWidth(objs[idx], width)
		}
		return total
	}
	lines := f.lines(objs, width)
	if len(lines) == 0 {
		return 0
	}
	total := f.cfg.RowGap * float32(maxInt(0, len(lines)-1))
	for _, line := range lines {
		rowH := float32(0)
		for _, idx := range line.items {
			ms := objs[idx].MinSize()
			if ms.Height > rowH {
				rowH = ms.Height
			}
		}
		total += rowH
	}
	return total
}

// HeightForWidth 实现 widthHeightLayout，供嵌套 Col/Grid/Flex 计算高度。
func (f flexLayout) HeightForWidth(objs []fyne.CanvasObject, width float32) float32 {
	return f.FlexHeightForWidth(objs, width)
}

func (f flexLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	vis := visibleIndexes(objs)
	if len(vis) == 0 {
		return
	}
	if f.cfg.Direction == FlexColumn {
		f.layoutColumn(objs, vis, size)
		return
	}
	lines := f.lines(objs, size.Width)
	y := float32(0)
	for li, line := range lines {
		if li > 0 {
			y += f.cfg.RowGap
		}
		n := len(line.items)
		widths := make([]float32, n)
		heights := make([]float32, n)
		lineW, lineH := float32(0), float32(0)
		for i, idx := range line.items {
			ms := objs[idx].MinSize()
			widths[i] = ms.Width
			heights[i] = ms.Height
			lineW += ms.Width
			if ms.Height > lineH {
				lineH = ms.Height
			}
		}
		if n > 1 {
			lineW += f.cfg.ColumnGap * float32(n-1)
		}
		extra := size.Width - lineW
		if extra < 0 {
			extra = 0
		}
		start, between := float32(0), f.cfg.ColumnGap
		switch f.cfg.Justify {
		case FlexJustifyCenter:
			start = extra / 2
		case FlexJustifyEnd:
			start = extra
		case FlexJustifySpaceBetween:
			if n > 1 {
				between += extra / float32(n-1)
			}
		case FlexJustifySpaceAround:
			between += extra / float32(n)
			start = extra / float32(n) / 2
		}
		x := start
		for i, idx := range line.items {
			h := heights[i]
			oy := float32(0)
			switch f.cfg.Align {
			case FlexAlignStretch:
				h = lineH
			case FlexAlignCenter:
				oy = (lineH - h) / 2
			case FlexAlignEnd:
				oy = lineH - h
			}
			objs[idx].Resize(fyne.NewSize(widths[i], h))
			objs[idx].Move(fyne.NewPos(x, y+oy))
			x += widths[i] + between
		}
		y += lineH
	}
}

func (f flexLayout) layoutColumn(objs []fyne.CanvasObject, vis []int, size fyne.Size) {
	n := len(vis)
	heights := make([]float32, n)
	totalH := float32(0)
	for i, idx := range vis {
		h := HeightForWidth(objs[idx], size.Width)
		if h <= 0 {
			h = objs[idx].MinSize().Height
		}
		heights[i] = h
		totalH += h
	}
	if n > 1 {
		totalH += f.cfg.RowGap * float32(n-1)
	}
	extra := size.Height - totalH
	if extra < 0 {
		extra = 0
	}
	start, between := float32(0), f.cfg.RowGap
	switch f.cfg.Justify {
	case FlexJustifyCenter:
		start = extra / 2
	case FlexJustifyEnd:
		start = extra
	case FlexJustifySpaceBetween:
		if n > 1 {
			between += extra / float32(n-1)
		}
	case FlexJustifySpaceAround:
		between += extra / float32(n)
		start = extra / float32(n) / 2
	}
	y := start
	for i, idx := range vis {
		msW := objs[idx].MinSize().Width
		w := msW
		ox := float32(0)
		switch f.cfg.Align {
		case FlexAlignStretch:
			w = size.Width
		case FlexAlignCenter:
			ox = (size.Width - msW) / 2
		case FlexAlignEnd:
			ox = size.Width - msW
		}
		objs[idx].Resize(fyne.NewSize(w, heights[i]))
		objs[idx].Move(fyne.NewPos(ox, y))
		y += heights[i] + between
	}
}

func (f flexLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	vis := visibleIndexes(objs)
	if len(vis) == 0 {
		return fyne.Size{}
	}
	if f.cfg.Direction == FlexColumn {
		w, h := float32(0), float32(0)
		for i, idx := range vis {
			ms := objs[idx].MinSize()
			if ms.Width > w {
				w = ms.Width
			}
			h += ms.Height
			if i > 0 {
				h += f.cfg.RowGap
			}
		}
		return fyne.NewSize(w, h)
	}
	w, h := float32(0), float32(0)
	for i, idx := range vis {
		ms := objs[idx].MinSize()
		if f.cfg.Wrap {
			// 换行布局的最小宽度取最宽子项，避免容器被强制撑出视口。
			if ms.Width > w {
				w = ms.Width
			}
		} else {
			w += ms.Width
			if i > 0 {
				w += f.cfg.ColumnGap
			}
		}
		if ms.Height > h {
			h = ms.Height
		}
	}
	return fyne.NewSize(w, h)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
