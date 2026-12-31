package fyneui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

// Breakpoint 是响应式断点（对齐 Ant Design Grid 断点档位）。
type Breakpoint int

const (
	BreakpointXS Breakpoint = iota // < 576
	BreakpointSM                   // >= 576
	BreakpointMD                   // >= 768
	BreakpointLG                   // >= 992
	BreakpointXL                   // >= 1200
)

// BreakpointWidth 返回断点的起始宽度（px）。
func BreakpointWidth(bp Breakpoint) float32 {
	switch bp {
	case BreakpointSM:
		return 576
	case BreakpointMD:
		return 768
	case BreakpointLG:
		return 992
	case BreakpointXL:
		return 1200
	default:
		return 0
	}
}

// BreakpointForWidth 返回给定宽度命中的最大断点。
func BreakpointForWidth(width float32) Breakpoint {
	switch {
	case width >= BreakpointWidth(BreakpointXL):
		return BreakpointXL
	case width >= BreakpointWidth(BreakpointLG):
		return BreakpointLG
	case width >= BreakpointWidth(BreakpointMD):
		return BreakpointMD
	case width >= BreakpointWidth(BreakpointSM):
		return BreakpointSM
	default:
		return BreakpointXS
	}
}

// ResponsiveGridConfig 是响应式栅格配置。
type ResponsiveGridConfig struct {
	// Columns 为各断点下的列数；未配置的断点回退到更小断点，全部缺失时为 1 列。
	Columns map[Breakpoint]int
	Gap     float32
}

// ResponsiveGrid 创建随可用宽度自动切换列数的栅格容器。
func ResponsiveGrid(cfg ResponsiveGridConfig, items ...fyne.CanvasObject) *fyne.Container {
	return container.New(responsiveGridLayout{cfg: cfg}, items...)
}

type responsiveGridLayout struct {
	cfg ResponsiveGridConfig
}

func (g responsiveGridLayout) columnsFor(width float32) int {
	bp := BreakpointForWidth(width)
	for b := bp; b >= BreakpointXS; b-- {
		if n := g.cfg.Columns[b]; n > 0 {
			return n
		}
	}
	return 1
}

func (g responsiveGridLayout) current(width float32) gridLayout {
	return gridLayout{cols: g.columnsFor(width), gap: g.cfg.Gap}
}

func (g responsiveGridLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	g.current(size.Width).Layout(objs, size)
}

func (g responsiveGridLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	// 最小尺寸按最窄断点（XS）计算，避免窗口缩小时被最小列数撑破。
	cols := g.cfg.Columns[BreakpointXS]
	if cols <= 0 {
		cols = 1
	}
	return (gridLayout{cols: cols, gap: g.cfg.Gap}).MinSize(objs)
}

func (g responsiveGridLayout) HeightForWidth(objs []fyne.CanvasObject, width float32) float32 {
	return g.current(width).HeightForWidth(objs, width)
}

// ResponsiveLayoutConfig 是响应式布局切换配置。
type ResponsiveLayoutConfig struct {
	// Breakpoint 是宽窄布局切换阈值（px），<=0 时默认 768。
	Breakpoint float32
	// Wide 是宽度 >= Breakpoint 时使用的布局，nil 时回退为单行水平布局。
	Wide fyne.Layout
	// Narrow 是宽度 < Breakpoint 时使用的布局，nil 时回退为单列垂直布局。
	Narrow fyne.Layout
}

// ResponsiveLayout 创建按可用宽度在 Wide / Narrow 两套 fyne.Layout 间切换的容器。
func ResponsiveLayout(cfg ResponsiveLayoutConfig, items ...fyne.CanvasObject) *fyne.Container {
	if cfg.Breakpoint <= 0 {
		cfg.Breakpoint = BreakpointWidth(BreakpointMD)
	}
	if cfg.Wide == nil {
		cfg.Wide = layout.NewGridLayout(1)
	}
	if cfg.Narrow == nil {
		cfg.Narrow = layout.NewVBoxLayout()
	}
	return container.New(responsiveLayout{cfg: cfg}, items...)
}

type responsiveLayout struct {
	cfg ResponsiveLayoutConfig
}

func (r responsiveLayout) pick(width float32) fyne.Layout {
	if width >= r.cfg.Breakpoint {
		return r.cfg.Wide
	}
	return r.cfg.Narrow
}

func (r responsiveLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	r.pick(size.Width).Layout(objs, size)
}

func (r responsiveLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return r.cfg.Narrow.MinSize(objs)
}

func (r responsiveLayout) HeightForWidth(objs []fyne.CanvasObject, width float32) float32 {
	l := r.pick(width)
	if wh, ok := l.(widthHeightLayout); ok {
		return wh.HeightForWidth(objs, width)
	}
	return l.MinSize(objs).Height
}
