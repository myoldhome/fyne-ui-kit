package fyneui

import (
	"fmt"
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// PaginationConfig 是分页器配置。
type PaginationConfig struct {
	Total    int // 总条数
	PageSize int // 每页条数，默认 10
	Current  int // 当前页（从 1 开始），默认 1
	OnChange func(page int)
}

// Pagination 是分页器（对应 Ant Design Pagination）。
type Pagination struct {
	widget.BaseWidget
	mu       sync.RWMutex
	total    int
	pageSize int
	current  int
	onChange func(page int)
	hoverKey string
	render   *paginationRenderer
}

var (
	_ fyne.Tappable      = (*Pagination)(nil)
	_ desktop.Hoverable  = (*Pagination)(nil)
	_ desktop.Cursorable = (*Pagination)(nil)
)

const (
	paginationBtnH   float32 = 28
	paginationBtnW   float32 = 28
	paginationGap    float32 = 4
	paginationIconSz float32 = 14
)

// NewPagination 创建分页器。
func NewPagination(cfg PaginationConfig) *Pagination {
	if cfg.PageSize <= 0 {
		cfg.PageSize = 10
	}
	if cfg.Total < 0 {
		cfg.Total = 0
	}
	p := &Pagination{total: cfg.Total, pageSize: cfg.PageSize, onChange: cfg.OnChange, hoverKey: ""}
	p.current = clampPage(cfg.Current, p.pageCount())
	p.ExtendBaseWidget(p)
	return p
}

func clampPage(page, pages int) int {
	if pages < 1 {
		pages = 1
	}
	if page < 1 {
		return 1
	}
	if page > pages {
		return pages
	}
	return page
}

// Total 返回总条数。
func (p *Pagination) Total() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.total
}

// PageSize 返回每页条数。
func (p *Pagination) PageSize() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.pageSize
}

// Current 返回当前页。
func (p *Pagination) Current() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.current
}

// PageCount 返回总页数（至少 1）。
func (p *Pagination) PageCount() int { return p.pageCount() }

func pagesOf(total, size int) int {
	if total <= 0 || size <= 0 {
		return 1
	}
	return (total + size - 1) / size
}

func (p *Pagination) pageCount() int {
	p.mu.RLock()
	total, size := p.total, p.pageSize
	p.mu.RUnlock()
	return pagesOf(total, size)
}

// SetTotal 更新总条数与每页条数（不触发 OnChange），必要时夹取当前页。
func (p *Pagination) SetTotal(total, pageSize int) {
	if total < 0 {
		total = 0
	}
	p.mu.Lock()
	p.total = total
	if pageSize > 0 {
		p.pageSize = pageSize
	}
	pages := 1
	if p.total > 0 && p.pageSize > 0 {
		pages = (p.total + p.pageSize - 1) / p.pageSize
	}
	p.current = clampPage(p.current, pages)
	p.mu.Unlock()
	p.Refresh()
}

// SetCurrent 设置当前页（不触发 OnChange）。
func (p *Pagination) SetCurrent(page int) {
	p.mu.Lock()
	p.current = clampPage(page, pagesOf(p.total, p.pageSize))
	p.mu.Unlock()
	p.Refresh()
}

// Change 跳到指定页；合法且不同于当前页时触发 OnChange。
func (p *Pagination) Change(page int) {
	pages := p.PageCount()
	page = clampPage(page, pages)
	p.mu.Lock()
	if page == p.current {
		p.mu.Unlock()
		return
	}
	p.current = page
	cb := p.onChange
	p.mu.Unlock()
	p.Refresh()
	if cb != nil {
		cb(page)
	}
}

func (p *Pagination) CreateRenderer() fyne.WidgetRenderer {
	if p.render == nil {
		p.render = &paginationRenderer{owner: p}
		p.render.rebuild()
	}
	return p.render
}

type paginationSlot struct {
	key  string
	page int // 0 表示省略号
	kind int // 0 页码, 1 上一页, 2 下一页, 3 省略号
}

type paginationHit struct {
	enabled bool
	page    int
	rect    rectBox
}

func (p *Pagination) slots() []paginationSlot {
	p.mu.RLock()
	cur, pages := p.current, pagesOf(p.total, p.pageSize)
	p.mu.RUnlock()
	out := make([]paginationSlot, 0, 9)
	out = append(out, paginationSlot{key: "prev", kind: 1})
	for _, pg := range paginationPages(cur, pages) {
		if pg == 0 {
			out = append(out, paginationSlot{kind: 3})
		} else {
			out = append(out, paginationSlot{key: fmt.Sprintf("page:%d", pg), page: pg, kind: 0})
		}
	}
	out = append(out, paginationSlot{key: "next", kind: 2})
	return out
}

// paginationPages 返回页码序列，0 表示省略号（最多 7 个页码槽位）。
func paginationPages(current, pages int) []int {
	if pages <= 1 {
		return []int{1}
	}
	if pages <= 7 {
		out := make([]int, pages)
		for i := range out {
			out[i] = i + 1
		}
		return out
	}
	switch {
	case current <= 4:
		return []int{1, 2, 3, 4, 5, 0, pages}
	case current >= pages-3:
		return []int{1, 0, pages - 4, pages - 3, pages - 2, pages - 1, pages}
	default:
		return []int{1, 0, current - 1, current, current + 1, 0, pages}
	}
}

func (p *Pagination) slotAt(pos fyne.Position) (paginationSlot, bool) {
	if p.render == nil {
		return paginationSlot{}, false
	}
	for i, h := range p.render.hits {
		if pos.X >= h.rect.x && pos.X <= h.rect.x+h.rect.w && pos.Y >= h.rect.y && pos.Y <= h.rect.y+h.rect.h {
			if i < len(p.render.slots) {
				return p.render.slots[i], true
			}
		}
	}
	return paginationSlot{}, false
}

// Tapped 处理页码与上一页/下一页点击。
func (p *Pagination) Tapped(ev *fyne.PointEvent) {
	if ev == nil || p.render == nil {
		return
	}
	for i, h := range p.render.hits {
		if !h.enabled || i >= len(p.render.slots) {
			continue
		}
		if ev.Position.X >= h.rect.x && ev.Position.X <= h.rect.x+h.rect.w && ev.Position.Y >= h.rect.y && ev.Position.Y <= h.rect.y+h.rect.h {
			p.Change(h.page)
			return
		}
	}
}

func (p *Pagination) MouseIn(e *desktop.MouseEvent)    { p.updateHover(e) }
func (p *Pagination) MouseMoved(e *desktop.MouseEvent) { p.updateHover(e) }

func (p *Pagination) updateHover(e *desktop.MouseEvent) {
	if e == nil {
		return
	}
	key := ""
	if slot, ok := p.slotAt(e.Position); ok {
		if slot.kind == 0 || slot.kind == 1 || slot.kind == 2 {
			cur := p.Current()
			pages := p.PageCount()
			switch slot.kind {
			case 0:
				if slot.page != cur {
					key = slot.key
				}
			case 1:
				if cur > 1 {
					key = "prev"
				}
			case 2:
				if cur < pages {
					key = "next"
				}
			}
		}
	}
	p.mu.Lock()
	changed := key != p.hoverKey
	p.hoverKey = key
	p.mu.Unlock()
	if changed {
		p.Refresh()
	}
}

func (p *Pagination) MouseOut() {
	p.mu.Lock()
	changed := p.hoverKey != ""
	p.hoverKey = ""
	p.mu.Unlock()
	if changed {
		p.Refresh()
	}
}

func (p *Pagination) Cursor() desktop.Cursor {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.hoverKey != "" {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

type paginationRenderer struct {
	owner   *Pagination
	slots   []paginationSlot
	hits    []paginationHit
	objects []fyne.CanvasObject
	totalW  float32
}

func (r *paginationRenderer) rebuild() {
	o := r.owner
	o.mu.RLock()
	cur, pages, hover := o.current, pagesOf(o.total, o.pageSize), o.hoverKey
	o.mu.RUnlock()
	p := paletteOfWidget(o)
	r.slots = o.slots()
	r.objects = r.objects[:0]
	r.hits = make([]paginationHit, len(r.slots))
	iconCol := p.Text2
	for i, s := range r.slots {
		enabled := true
		target := s.page
		switch s.kind {
		case 1:
			target = cur - 1
			enabled = cur > 1
		case 2:
			target = cur + 1
			enabled = cur < pages
		case 3:
			enabled = false
		}
		if s.kind == 3 {
			txt := textObj("…", uikit.FS13, p.Text3, false)
			txt.Alignment = fyne.TextAlignCenter
			r.objects = append(r.objects, txt)
			r.hits[i] = paginationHit{enabled: false, rect: rectBox{}}
			continue
		}
		bg := newRoundRect(color.Transparent, color.Transparent, 0, uikit.RadiusSM)
		isActive := s.kind == 0 && s.page == cur
		key := s.key
		if isActive {
			bg.FillColor = p.Accent
		} else if enabled && hover == key {
			bg.FillColor = p.Hover
		}
		bg.Refresh()
		r.objects = append(r.objects, bg)
		switch s.kind {
		case 0:
			col := p.Text2
			if isActive {
				col = p.AccentText
			}
			txt := textObj(fmt.Sprintf("%d", s.page), uikit.FS13, col, isActive)
			txt.Alignment = fyne.TextAlignCenter
			r.objects = append(r.objects, txt)
		case 1:
			img := canvas.NewImageFromResource(IconResource(IconChevronLeft, iconCol))
			img.FillMode = canvas.ImageFillContain
			if !enabled {
				img.Translucency = 0.35
			}
			r.objects = append(r.objects, img)
		case 2:
			img := canvas.NewImageFromResource(IconResource(IconChevronRight, iconCol))
			img.FillMode = canvas.ImageFillContain
			if !enabled {
				img.Translucency = 0.35
			}
			r.objects = append(r.objects, img)
		}
		r.hits[i] = paginationHit{enabled: enabled, page: target, rect: rectBox{}}
	}
	n := float32(len(r.slots))
	if n > 0 {
		r.totalW = n*paginationBtnW + (n-1)*paginationGap
	} else {
		r.totalW = 0
	}
}

func (r *paginationRenderer) Layout(size fyne.Size) {
	o := r.owner
	o.mu.RLock()
	cur := o.current
	o.mu.RUnlock()
	y := (size.Height - paginationBtnH) / 2
	objIdx := 0
	for i, s := range r.slots {
		x := float32(i) * (paginationBtnW + paginationGap)
		if s.kind == 3 {
			txt := r.objects[objIdx].(*canvas.Text)
			objIdx++
			txt.Resize(fyne.NewSize(paginationBtnW, paginationBtnH))
			txt.Move(fyne.NewPos(x, y))
			r.hits[i].rect = rectBox{x: x, y: y, w: paginationBtnW, h: paginationBtnH}
			continue
		}
		bg := r.objects[objIdx].(*canvas.Rectangle)
		objIdx++
		bg.Resize(fyne.NewSize(paginationBtnW, paginationBtnH))
		bg.Move(fyne.NewPos(x, y))
		next := r.objects[objIdx]
		objIdx++
		if s.kind == 0 {
			txt := next.(*canvas.Text)
			txt.Resize(fyne.NewSize(paginationBtnW, paginationBtnH))
			txt.Move(fyne.NewPos(x, y+(paginationBtnH-measure("0", uikit.FS13, false).Height)/2))
		} else {
			img := next.(*canvas.Image)
			img.Resize(fyne.NewSize(paginationIconSz, paginationIconSz))
			img.Move(fyne.NewPos(x+(paginationBtnW-paginationIconSz)/2, y+(paginationBtnH-paginationIconSz)/2))
		}
		r.hits[i].rect = rectBox{x: x, y: y, w: paginationBtnW, h: paginationBtnH}
		if s.kind == 0 && s.page == cur {
			r.hits[i].enabled = false
		}
	}
}

func (r *paginationRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.totalW, paginationBtnH)
}

func (r *paginationRenderer) Refresh() {
	r.rebuild()
	r.Layout(r.owner.Size())
}

func (r *paginationRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *paginationRenderer) Destroy()                     {}
