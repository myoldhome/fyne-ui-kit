package fyneui

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	fyneTheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func TestTableHeaderSortIconAndCentering(t *testing.T) {
	tbl := NewTable(TableConfig{
		Columns: []Column{
			{Key: "name", Title: "名称", Weight: 2, Sortable: true, Filterable: true},
			{Key: "progress", Title: "进度", Weight: 1, Sortable: true, Editable: true},
		},
		Rows: []TableRow{{"id": "a", "name": "甲", "progress": "10"}, {"id": "b", "name": "乙", "progress": "90"}},
	})
	w := test.NewWindow(tbl)
	w.Resize(fyne.NewSize(600, 300))
	defer w.Close()
	_ = w.Canvas().Capture()

	cell := tbl.header.cells[0]
	if cell.arrow == nil || cell.arrow.Resource == nil {
		t.Fatal("可排序列应显示排序图标")
	}
	if got := cell.arrow.Resource.Name(); !strings.HasPrefix(got, "icon-chevrons-up-down-") {
		t.Fatalf("未排序时应显示 chevrons-up-down 图标，实际 %q", got)
	}
	if cell.arrow.Position().Y != (cell.Size().Height-12)/2 || cell.arrow.Size().Height != 12 {
		t.Fatalf("排序图标应在表头内垂直居中且高 12：pos=%v size=%v", cell.arrow.Position(), cell.arrow.Size())
	}
	tbl.sortBy(0)
	if got := tbl.header.cells[0].arrow.Resource.Name(); !strings.HasPrefix(got, "icon-chevron-up-") {
		t.Fatalf("升序应显示 chevron-up 图标，实际 %q", got)
	}
	tbl.sortBy(0)
	if got := tbl.header.cells[0].arrow.Resource.Name(); !strings.HasPrefix(got, "icon-chevron-down-") {
		t.Fatalf("降序应显示 chevron-down 图标，实际 %q", got)
	}
}

func TestButtonDisabledAndDangerColors(t *testing.T) {
	p := uikit.TokenLight()
	bg, _, fg := buttonColors(p, ButtonConfig{Type: ButtonPrimary, Disabled: true}, false, false, false)
	if bg != p.Surface1 {
		t.Fatalf("禁用主按钮应为中性灰底 Surface1，实际 %v", bg)
	}
	if fg != withAlpha(p.Text3, 0.75) {
		t.Fatalf("禁用主按钮应为灰字 Text3×0.75，实际 %v", fg)
	}
	if bg, _, fg := buttonColors(p, ButtonConfig{Type: ButtonPrimary, Danger: true}, false, false, true); bg != p.ErrorSolid || fg != p.AccentText {
		t.Fatalf("实心危险按钮应用 ErrorSolid 底 + 白字，实际 bg=%v fg=%v", bg, fg)
	}
	if bg, stroke, fg := buttonColors(p, ButtonConfig{Type: ButtonDefault, Danger: true}, false, false, true); bg != p.Card || stroke != p.ErrorBorder || fg != p.ErrorText {
		t.Fatalf("描边危险按钮应使用 ErrorBorder/ErrorText，实际 bg=%v stroke=%v fg=%v", bg, stroke, fg)
	}
}

func TestTableOpenCellEditorAnchorsToCell(t *testing.T) {
	rows := make([]TableRow, 0, 10)
	for i := 0; i < 10; i++ {
		rows = append(rows, TableRow{"id": string(rune('a' + i)), "name": "任务", "progress": "10"})
	}
	tbl := NewTable(TableConfig{
		Columns: []Column{
			{Key: "name", Title: "名称", Weight: 2},
			{Key: "progress", Title: "进度", Weight: 1, Editable: true},
		},
		Rows: rows,
	})
	w := test.NewWindow(tbl)
	w.Resize(fyne.NewSize(600, 300))
	defer w.Close()
	_ = w.Canvas().Capture()

	// cellAnchor 的纵向坐标应等于表头高度 + 之前各条目的「高度 + 列表步长」
	layout := tbl.columnLayout(tbl.tableWidth())
	layoutByCol := map[int]tableColLayout{}
	for _, cl := range layout {
		layoutByCol[cl.colIdx] = cl
	}
	pad := tbl.render.list.Theme().Size(fyneTheme.SizeNamePadding)
	rect, ok := tbl.cellAnchor(2, 1)
	if !ok {
		t.Fatal("第 3 行在可视区内，cellAnchor 应成功")
	}
	wantY := tbl.render.bodyTop() + 2*(uikit.TableRowHeight+pad) - tbl.render.list.GetScrollOffset()
	if rect.y != wantY {
		t.Fatalf("单元格锚点 y 应为 %v，实际 %v（步长 %.1f）", wantY, rect.y, uikit.TableRowHeight+pad)
	}
	if rect.x != layoutByCol[1].x || rect.w != layoutByCol[1].width || rect.h != uikit.TableRowHeight {
		t.Fatalf("单元格锚点矩形不符：%+v 期望列布局 %+v", rect, layoutByCol[1])
	}
	if _, ok := tbl.cellAnchor(9, 1); ok {
		t.Fatal("第 10 行超出可视区，cellAnchor 应返回 false 回退到整表锚点")
	}
	if !tbl.OpenCellEditor("c", "progress") || !tbl.EditPopupOpen() {
		t.Fatal("可视行应能打开单元格编辑弹层")
	}
	tbl.CancelEdit()
	// 滚到后面后，被滚出可视区的行不再返回单元格锚点
	tbl.render.list.ScrollToOffset(2 * (uikit.TableRowHeight + pad))
	_ = w.Canvas().Capture()
	if _, ok := tbl.cellAnchor(0, 1); ok {
		t.Fatal("滚出可视区的行应返回 false")
	}
}

func TestPopupPosForAnchorFlipAndClamp(t *testing.T) {
	canvas := fyne.NewSize(800, 600)
	// 下方空间不足时向上翻转
	pos := popupPosForAnchor(fyne.NewPos(100, 500), fyne.NewSize(100, 32), canvas, fyne.NewSize(200, 96))
	if pos.Y != -100 || pos.X != 0 {
		t.Fatalf("底部不足时应翻转到锚点上方且 x 不偏移，实际 %v", pos)
	}
	// 右侧超出时左移，但不越过左边缘 8px
	pos = popupPosForAnchor(fyne.NewPos(700, 100), fyne.NewSize(100, 32), canvas, fyne.NewSize(200, 96))
	if pos.X != -108 || pos.Y != 36 {
		t.Fatalf("右侧超出应左移 108，实际 %v", pos)
	}
	pos = popupPosForAnchor(fyne.NewPos(10, 100), fyne.NewSize(100, 32), canvas, fyne.NewSize(900, 96))
	if 10+pos.X < 8 {
		t.Fatalf("左边缘应保留 8px，实际绝对 x=%v", 10+pos.X)
	}
}

func TestTableSelectedKeysKeepsHiddenRows(t *testing.T) {
	tbl := NewTable(TableConfig{
		Columns:   []Column{{Key: "name", Title: "名称"}, {Key: "status", Title: "状态", Filterable: true}},
		Rows:      []TableRow{{"id": "a", "name": "甲", "status": "进行中"}, {"id": "b", "name": "乙", "status": "已完成"}},
		Selection: SelectionMulti,
	})
	tbl.selected["a"] = true
	tbl.selected["b"] = true
	tbl.selected["z"] = true
	if got := tbl.SelectedKeys(); strings.Join(got, ",") != "a,b,z" {
		t.Fatalf("未筛选时应按展示顺序返回选中键，实际 %v", got)
	}
	tbl.SetFilter("status", []string{"进行中"})
	got := tbl.SelectedKeys()
	if strings.Join(got, ",") != "a,b,z" {
		t.Fatalf("被筛选隐藏的选中键不应丢失，实际 %v", got)
	}
	tbl.selected["c"] = true
	tbl.selected["d"] = true
	tbl.selected["a"] = false
	got = tbl.SelectedKeys()
	if strings.Join(got, ",") != "b,c,d,z" {
		t.Fatalf("隐藏选中键应按字典序追加，实际 %v", got)
	}
}

func TestUploadProgressUpdatesRowInPlace(t *testing.T) {
	u := NewUpload(UploadConfig{Multiple: true})
	w := test.NewWindow(container.NewVBox(u))
	w.Resize(fyne.NewSize(640, 320))
	defer w.Close()
	u.AddFile("a.txt", 512)
	u.AddFile("b.txt", 1024)
	_ = w.Canvas().Capture()
	row0 := u.render.rows[0]
	row1 := u.render.rows[1]

	u.SetProgress(0, 50)
	if u.render.rows[0] != row0 || u.render.rows[1] != row1 {
		t.Fatal("进度更新不应重建行控件")
	}
	if row0.file.Percent != 50 || row0.status.Text != "上传中 50%" {
		t.Fatalf("进度更新后行文本未刷新：percent=%d status=%q", row0.file.Percent, row0.status.Text)
	}
	if row0.track == nil || row0.fill == nil || !row0.track.Visible() || !row0.fill.Visible() {
		t.Fatal("上传中应显示进度条")
	}
	if row0.retry == nil || row0.retry.active {
		t.Fatal("上传中重试图标应常驻但停用")
	}
	u.SetProgress(0, 100)
	if row0.status.Text != "已完成" || row0.track.Visible() {
		t.Fatalf("完成后应隐藏进度条并显示已完成：status=%q", row0.status.Text)
	}
	// 新增文件会改变行数，触发重建
	u.AddFile("c.txt", 2048)
	if len(u.render.rows) != 3 {
		t.Fatalf("新增文件后应重建为 3 行，实际 %d", len(u.render.rows))
	}
}

func TestWatermarkTileCacheReuse(t *testing.T) {
	wm := NewWatermark(WatermarkConfig{Text: "内部资料", Content: widget.NewLabel("内容")})
	w := test.NewWindow(wm)
	w.Resize(fyne.NewSize(400, 240))
	defer w.Close()
	_ = w.Canvas().Capture()
	_ = w.Canvas().Capture()
	first := wm.tile
	if first == nil {
		t.Fatal("水印应生成图块")
	}
	wm.Refresh()
	if wm.tile != first {
		t.Fatal("参数未变化时 Refresh 应复用已有水印图块")
	}
	wm.SetText("机密")
	if wm.tile == first || wm.tile == nil {
		t.Fatal("修改文字后应重建水印图块")
	}
}

func TestDatePickerNormalizesDayOnly(t *testing.T) {
	zone := time.FixedZone("UTC+8", 8*3600)
	dp := NewDatePicker(DatePickerConfig{Value: time.Date(2026, 12, 30, 15, 4, 5, 123, zone)})
	if got := dp.Date(); got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 || got.Nanosecond() != 0 || got.Location() != time.Local {
		t.Fatalf("构造时应归一为本地零点，实际 %v", got)
	}
	dp.SetDate(time.Date(2026, 1, 5, 23, 59, 0, 0, time.Local))
	if got := dp.Date(); got.Year() != 2026 || got.Month() != time.January || got.Day() != 5 || got.Hour() != 0 {
		t.Fatalf("SetDate 应归一为本地零点，实际 %v", got)
	}
}

func TestCalendarCentersWhenWide(t *testing.T) {
	cal := NewCalendar(CalendarConfig{Value: time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local)})
	w := test.NewWindow(cal)
	w.Resize(fyne.NewSize(400, 340))
	defer w.Close()
	_ = w.Canvas().Capture()
	width := cal.Size().Width
	off := calendarOffsetX(width)
	if off <= 0 {
		t.Fatalf("加宽后应有水平居中偏移，实际宽度 %v 偏移 %v", width, off)
	}
	if cal.dayIndexAt(fyne.NewPos(off+calendarPad+calendarCellW/2, calendarPad+calendarHeaderH+calendarWeekH+calendarCellH/2)) != 0 {
		t.Fatal("偏移后第 1 格命中应返回下标 0")
	}
	// 2026-12-01 是周二，周一开头时第 4 格(下标 3)为 12-01，下标 10 为 12-10
	col, row := 10%calendarCols, 10/calendarCols
	x := off + calendarPad + float32(col)*calendarCellW + calendarCellW/2
	y := calendarPad + calendarHeaderH + calendarWeekH + float32(row)*calendarCellH + calendarCellH/2
	cal.Tapped(&fyne.PointEvent{Position: fyne.NewPos(x, y)})
	if got := cal.Value(); got.Day() != 10 || got.Month() != time.December {
		t.Fatalf("偏移后点击应选中 12-10，实际 %v", got)
	}
}

func TestCarouselAutoplayStartsOnlyWhenRendered(t *testing.T) {
	c := NewCarousel(CarouselConfig{
		Items:    []fyne.CanvasObject{widget.NewLabel("一"), widget.NewLabel("二")},
		Autoplay: true, Interval: time.Hour,
	})
	if c.started {
		t.Fatal("仅创建 Carousel 不应启动自动轮播")
	}
	_ = test.WidgetRenderer(c)
	if !c.started {
		t.Fatal("创建渲染器后应启动自动轮播")
	}
	c.StopAutoplay()
	if c.started {
		t.Fatal("StopAutoplay 后应停止")
	}
}
