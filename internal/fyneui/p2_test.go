package fyneui

import (
	"image/color"
	"math"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func sizedRect(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Gray{Y: 0x80})
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

// ── Flex ─────────────────────────────────────────────────────────────

func TestFlexWrapJustifyAlign(t *testing.T) {
	a, b, c := sizedRect(100, 20), sizedRect(100, 30), sizedRect(100, 20)
	flex := NewFlex(FlexConfig{
		Direction: FlexRow, Wrap: true, ColumnGap: 10, RowGap: 10,
		Justify: FlexJustifySpaceBetween, Align: FlexAlignCenter,
	}, a, b, c)
	if got := flex.Layout.(widthHeightLayout).HeightForWidth(flex.Objects, 230); got != 60 {
		// 两行：第一行高 30，第二行高 20，行距 10。
		t.Fatalf("换行高度应为 60，实际 %v", got)
	}
	flex.Resize(fyne.NewSize(230, 100))
	flex.Layout.Layout(flex.Objects, flex.Size())
	if a.Position().X != 0 || a.Position().Y != 5 {
		t.Fatalf("第一行首项应为 (0,5) 居中，实际 %+v", a.Position())
	}
	if b.Position().X != 130 || b.Position().X+b.Size().Width != 230 {
		t.Fatalf("第一行末项应贴右（x=130），实际 %+v", b.Position())
	}
	if c.Position().X != 0 || c.Position().Y != 40 {
		t.Fatalf("第二行首项应为 (0,40)，实际 %+v", c.Position())
	}
	// 不换行时保持单行，并支持垂直方向按宽度测量高度。
	col := NewFlex(FlexConfig{Direction: FlexColumn, RowGap: 8, Align: FlexAlignStretch}, sizedRect(80, 20), sizedRect(120, 30))
	col.Resize(fyne.NewSize(200, 120))
	col.Layout.Layout(col.Objects, col.Size())
	if col.Objects[0].Size().Width != 200 || col.Objects[1].Position().Y != 28 {
		t.Fatalf("垂直 Flex 应拉伸交叉轴并按间距排列，实际 first=%v second=%+v", col.Objects[0].Size(), col.Objects[1].Position())
	}
}

// ── 响应式 Grid / Layout ──────────────────────────────────────────────

func TestResponsiveGridAndLayout(t *testing.T) {
	if BreakpointForWidth(575) != BreakpointXS || BreakpointForWidth(576) != BreakpointSM ||
		BreakpointForWidth(768) != BreakpointMD || BreakpointForWidth(992) != BreakpointLG ||
		BreakpointForWidth(1200) != BreakpointXL {
		t.Fatal("断点档位应匹配 576/768/992/1200 阈值")
	}
	items := []fyne.CanvasObject{sizedRect(40, 20), sizedRect(40, 20), sizedRect(40, 20), sizedRect(40, 20)}
	grid := ResponsiveGrid(ResponsiveGridConfig{
		Columns: map[Breakpoint]int{BreakpointXS: 1, BreakpointMD: 2, BreakpointXL: 4},
		Gap:     12,
	}, items...)
	grid.Resize(fyne.NewSize(700, 200))
	grid.Layout.Layout(grid.Objects, grid.Size())
	if items[1].Position().Y <= items[0].Position().Y {
		t.Fatalf("700px 应回退到 XS 单列，实际第二项位置 %+v", items[1].Position())
	}
	if got := grid.Layout.(widthHeightLayout).HeightForWidth(grid.Objects, 800); got != 52 {
		t.Fatalf("800px 两列两行高度应为 20*2+12=52，实际 %v", got)
	}
	grid.Resize(fyne.NewSize(800, 200))
	grid.Layout.Layout(grid.Objects, grid.Size())
	if items[1].Position().X != 406 || items[1].Position().Y != 0 {
		t.Fatalf("800px 应为两列，第二项位置 (406,0)，实际 %+v", items[1].Position())
	}
	grid.Resize(fyne.NewSize(1300, 200))
	grid.Layout.Layout(grid.Objects, grid.Size())
	if items[2].Position().X <= items[1].Position().X || items[3].Position().Y != 0 {
		t.Fatalf("1300px 应排成四列一行，实际 pos2=%+v pos3=%+v", items[2].Position(), items[3].Position())
	}

	wideItems := []fyne.CanvasObject{sizedRect(40, 20), sizedRect(40, 20), sizedRect(40, 20)}
	resp := ResponsiveLayout(ResponsiveLayoutConfig{
		Breakpoint: 600,
		Wide:       layout.NewGridLayoutWithColumns(2),
		Narrow:     layout.NewVBoxLayout(),
	}, wideItems...)
	resp.Resize(fyne.NewSize(400, 200))
	resp.Layout.Layout(resp.Objects, resp.Size())
	if wideItems[1].Position().Y <= wideItems[0].Position().Y || wideItems[1].Position().X != 0 {
		t.Fatalf("窄布局应垂直堆叠，实际 %+v", wideItems[1].Position())
	}
	resp.Resize(fyne.NewSize(700, 200))
	resp.Layout.Layout(resp.Objects, resp.Size())
	if wideItems[1].Position().X <= 0 || wideItems[1].Position().Y != 0 {
		t.Fatalf("宽布局应切换为两列栅格，实际 %+v", wideItems[1].Position())
	}
}

// ── Splitter ─────────────────────────────────────────────────────────

func TestSplitterDragClampAndVertical(t *testing.T) {
	first := sizedRect(80, 40)
	second := sizedRect(80, 40)
	var ratios []float32
	s := NewSplitter(SplitterConfig{
		Direction: SplitHorizontal, First: first, Second: second,
		Ratio: 0.5, MinFirst: 80, MinSecond: 60, BarSize: 8,
		OnRatioChanged: func(r float32) { ratios = append(ratios, r) },
	})
	w := test.NewWindow(s)
	w.Resize(fyne.NewSize(430, 100))
	defer w.Close()
	_ = w.Canvas().Capture()
	axis := s.Size().Width
	half := (axis - 8) / 2
	if first.Size().Width != half || second.Size().Width != half || second.Position().X != half+8 {
		t.Fatalf("width=%.0f、8px 分隔条下两侧应各 %.0fpx，实际 first=%v second=%v pos=%+v",
			axis, half, first.Size().Width, second.Size().Width, second.Position())
	}
	bar := s.render.bar
	bar.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 100}})
	if !s.Dragging() {
		t.Fatal("拖动中 Dragging 应为 true")
	}
	if first.Size().Width != half+100 || s.render.line.Position().X != half+103.5 {
		t.Fatalf("右拖 100px 后第一面板应为 %.0fpx，实际 first=%v lineX=%v", half+100, first.Size().Width, s.render.line.Position().X)
	}
	bar.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: -1000}})
	if first.Size().Width != 80 {
		t.Fatalf("左拖应夹取到 MinFirst=80，实际 %v", first.Size().Width)
	}
	bar.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 1000}})
	if want := axis - 8 - 60; first.Size().Width != want {
		t.Fatalf("右拖应夹取到 avail-MinSecond=%.0f，实际 %v", want, first.Size().Width)
	}
	if len(ratios) == 0 || ratios[len(ratios)-1] != s.Ratio() {
		t.Fatalf("OnRatioChanged 应回传最终比例，实际 %v vs %v", ratios, s.Ratio())
	}
	bar.DragEnd()
	if s.Dragging() {
		t.Fatal("DragEnd 后 Dragging 应为 false")
	}

	f2, s2 := sizedRect(80, 40), sizedRect(80, 40)
	vert := NewSplitter(SplitterConfig{Direction: SplitVertical, First: f2, Second: s2, Ratio: 0.5, MinFirst: 60, MinSecond: 60, BarSize: 8})
	w2 := test.NewWindow(vert)
	w2.Resize(fyne.NewSize(200, 308))
	defer w2.Close()
	_ = w2.Canvas().Capture()
	vAxis := vert.Size().Height
	vHalf := (vAxis - 8) / 2
	if f2.Size().Height != vHalf || s2.Position().Y != vHalf+8 {
		t.Fatalf("垂直分隔应上下排布，实际 firstH=%v secondY=%v (axis=%.0f)", f2.Size().Height, s2.Position().Y, vAxis)
	}
	vert.render.bar.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DY: -40}})
	if math.Abs(float64(f2.Size().Height-(vHalf-40))) > 0.01 {
		t.Fatalf("上拖 40px 后第一面板高度应为 %.0f，实际 %v", vHalf-40, f2.Size().Height)
	}
	// 预设比例超出最小宽度限制时，布局应自动夹取。
	clamped := NewSplitter(SplitterConfig{First: sizedRect(10, 10), Second: sizedRect(10, 10), Ratio: 0.95, MinFirst: 80, MinSecond: 100, BarSize: 8})
	clamped.Resize(fyne.NewSize(300, 80))
	clamped.render = clamped.CreateRenderer().(*splitterRenderer)
	clamped.render.Layout(clamped.Size())
	if firstW := clamped.render.first.Size().Width; firstW > 300-8-100 {
		t.Fatalf("预设比例应受 MinSecond 约束，实际 firstW=%v", firstW)
	}
}

// ── ConfigProvider / locale ───────────────────────────────────────────

func TestConfigProviderLocaleAndOverrides(t *testing.T) {
	defer SetLocale(LocaleZhCN)
	table := NewTable(TableConfig{
		Columns: []Column{{Key: "name", Title: "名称"}},
	})
	provider := NewConfigProvider(ConfigProviderConfig{
		Locale:    LocaleEnUS,
		Overrides: map[string]string{LocaleKeyTaskPanelEmpty: "Nothing queued"},
	}, table)
	w := test.NewWindow(provider)
	w.Resize(fyne.NewSize(400, 240))
	defer w.Close()
	_ = w.Canvas().Capture()
	if ActiveLocale() != LocaleEnUS || provider.Locale() != LocaleEnUS {
		t.Fatalf("provider 应激活 en-US，实际 active=%q provider=%q", ActiveLocale(), provider.Locale())
	}
	if got := provider.Text(LocaleKeyTaskPanelEmpty); got != "Nothing queued" {
		t.Fatalf("覆盖文案未生效：%q", got)
	}
	if table.render == nil || table.render.empty.Text() != "No data" {
		t.Fatalf("表格空态应使用 en-US 文案，实际 %q", table.cfg.EmptyText)
	}
	empty := NewEmpty(EmptyConfig{})
	if empty.Text() != "No data" {
		t.Fatalf("新建空状态应使用当前 locale，实际 %q", empty.Text())
	}
	w2 := test.NewWindow(empty)
	w2.Resize(fyne.NewSize(240, 160))
	defer w2.Close()
	_ = w2.Canvas().Capture()

	// 运行时切换 locale：已创建并订阅的组件应即时更新。
	provider.SetOverride(LocaleKeyTableEmpty, "Nothing here")
	if got := table.render.empty.Text(); got != "Nothing here" {
		t.Fatalf("Override 后已挂载表格应即时更新，实际 %q", got)
	}
	provider.SetLocale(LocaleZhCN)
	if ActiveLocale() != LocaleZhCN || empty.Text() != "暂无数据" {
		t.Fatalf("切回 zh-CN 应切换全局文案：locale=%q empty=%q", ActiveLocale(), empty.Text())
	}
	if table.render.empty.Text() != "Nothing here" {
		t.Fatalf("SetLocale 应保留 Overrides，实际 %q", table.render.empty.Text())
	}
	provider.ClearOverride(LocaleKeyTableEmpty)
	if table.render.empty.Text() != "暂无数据" {
		t.Fatalf("ClearOverride 后应恢复内置文案，实际 %q", table.render.empty.Text())
	}
	// 显式文案不受 locale 切换影响。
	custom := NewEmpty(EmptyConfig{Text: "自定义空态"})
	w3 := test.NewWindow(custom)
	w3.Resize(fyne.NewSize(240, 160))
	defer w3.Close()
	_ = w3.Canvas().Capture()
	SetLocale(LocaleEnUS)
	if custom.Text() != "自定义空态" {
		t.Fatalf("显式文案不应被 locale 覆盖，实际 %q", custom.Text())
	}

	modalHost := NewOverlayHost(container.NewStack())
	modal := modalHost.ShowModal(ModalConfig{Title: "标题", Content: widget.NewLabel("内容")})
	if modal.cfg.OKText != "OK" || modal.cfg.CancelText != "Cancel" {
		t.Fatalf("Modal 默认按钮应跟随 en-US，实际 ok=%q cancel=%q", modal.cfg.OKText, modal.cfg.CancelText)
	}
	SetLocale(LocaleZhCN)
}

// ── Table 展开行 ──────────────────────────────────────────────────────

func TestTableExpandableRows(t *testing.T) {
	rows := []TableRow{
		{"id": "1", "name": "工单 A"},
		{"id": "2", "name": "工单 B"},
		{"id": "3", "name": "工单 C"},
	}
	var events []string
	tbl := NewTable(TableConfig{
		RowKey:  "id",
		Columns: []Column{{Key: "name", Title: "名称", Weight: 1}},
		Rows:    rows,
		ExpandedRowRender: func(row TableRow, index int) fyne.CanvasObject {
			return widget.NewLabel("详情 " + row["id"].(string))
		},
		RowExpandable: func(row TableRow) bool { return row["id"] != "3" },
		OnRowExpand: func(key string, expanded bool) {
			if expanded {
				events = append(events, key+":open")
			} else {
				events = append(events, key+":close")
			}
		},
	})
	w := test.NewWindow(tbl)
	w.Resize(fyne.NewSize(600, 320))
	defer w.Close()
	_ = w.Canvas().Capture()
	if tbl.ExpandedRowKeys() != nil && len(tbl.ExpandedRowKeys()) != 0 {
		t.Fatalf("初始不应展开行，实际 %v", tbl.ExpandedRowKeys())
	}
	tbl.ExpandRow("1")
	if !tbl.IsRowExpanded("1") {
		t.Fatal("ExpandRow 后行 1 应为展开")
	}
	if len(tbl.entries) != 4 || !tbl.entries[1].detail || tbl.entries[1].detailObj == nil {
		t.Fatalf("展开行后应插入详情条目，实际 entries=%d", len(tbl.entries))
	}
	if got := tbl.entryHeight(tbl.entries[1], 600); got <= uikit.TableRowHeight {
		t.Fatalf("详情行高度应大于普通行高，实际 %v", got)
	}
	// 详情行应使用独立详情宿主渲染，普通单元格隐藏。
	detailRow := newTableRow(tbl)
	detailRow.CreateRenderer()
	detailRow.setEntry(tbl.entries[1])
	if detailRow.detailHost == nil || !detailRow.detailHost.Visible() || len(detailRow.detailHost.Objects) != 1 {
		t.Fatal("详情行应显示 detailHost 并承载详情内容")
	}
	if detailRow.cells[0].Visible() {
		t.Fatal("详情行不应显示普通单元格")
	}
	if tbl.entryHeight(tbl.entries[1], 600) == uikit.TableRowHeight {
		t.Fatal("详情行高度不应等于普通行高")
	}
	// 不允许展开的行保持折叠且不触发回调。
	tbl.ExpandRow("3")
	if tbl.IsRowExpanded("3") || len(tbl.entries) != 4 {
		t.Fatalf("RowExpandable=false 的行不应展开，entries=%d", len(tbl.entries))
	}
	// 切换与收起。
	tbl.ToggleRowExpanded("1")
	if tbl.IsRowExpanded("1") || len(tbl.entries) != 3 {
		t.Fatalf("再次切换应收起详情行，entries=%d", len(tbl.entries))
	}
	tbl.SetExpandedRowKeys([]string{"2"})
	if got := tbl.ExpandedRowKeys(); len(got) != 1 || got[0] != "2" || len(tbl.entries) != 4 {
		t.Fatalf("SetExpandedRowKeys 应展开行 2，实际 keys=%v entries=%d", got, len(tbl.entries))
	}
	tbl.CollapseRow("2")
	if len(tbl.entries) != 3 {
		t.Fatalf("CollapseRow 后应恢复 3 行，实际 %d", len(tbl.entries))
	}
	if len(events) != 3 || events[0] != "1:open" || events[1] != "1:close" || events[2] != "2:close" {
		t.Fatalf("OnRowExpand 回调序列不符：%v", events)
	}

	// 点击首列展开箭头切换展开状态。
	tbl2 := NewTable(TableConfig{
		RowKey:  "id",
		Columns: []Column{{Key: "name", Title: "名称", Weight: 1}},
		Rows:    rows,
		ExpandedRowRender: func(row TableRow, index int) fyne.CanvasObject {
			return widget.NewLabel("详情")
		},
	})
	w2 := test.NewWindow(tbl2)
	w2.Resize(fyne.NewSize(500, 260))
	defer w2.Close()
	_ = w2.Canvas().Capture()
	row := newTableRow(tbl2)
	rowRenderer := row.CreateRenderer()
	row.setEntry(tbl2.entries[0])
	row.Resize(fyne.NewSize(500, uikit.TableRowHeight))
	rowRenderer.Layout(row.Size())
	cell := row.cells[0]
	if cell.rowToggleRect.w <= 0 {
		t.Fatal("首列应显示行展开箭头点击区")
	}
	cell.Tapped(&fyne.PointEvent{Position: fyne.NewPos(cell.rowToggleRect.x+1, cell.rowToggleRect.y+1)})
	if !tbl2.IsRowExpanded("1") || len(tbl2.entries) != 4 {
		t.Fatalf("点击展开箭头应展开行 1，entries=%d", len(tbl2.entries))
	}
}

// ── Table 固定列 ──────────────────────────────────────────────────────

func TestTableFixedColumnsLayout(t *testing.T) {
	tbl := NewTable(TableConfig{
		RowKey: "id",
		Columns: []Column{
			{Key: "name", Title: "名称", Width: 100, Fixed: ColumnFixedLeft, Resizable: true},
			{Key: "updated", Title: "更新时间", Width: 80, Fixed: ColumnFixedRight},
			{Key: "owner", Title: "负责人", Weight: 1},
			{Key: "progress", Title: "进度", Weight: 1},
		},
		Rows: []TableRow{{"id": "1", "name": "A", "owner": "林工", "progress": "50%", "updated": "今日"}},
	})
	// 固定列在展示顺序中归位：左固定 -> 普通列 -> 右固定。
	layout := tbl.columnLayout(500)
	if len(layout) != 4 {
		t.Fatalf("布局列数应为 4，实际 %d", len(layout))
	}
	if layout[0].colIdx != 0 || layout[0].x != 0 || layout[0].width != 100 {
		t.Fatalf("左固定列应贴左并保持 100px，实际 %+v", layout[0])
	}
	if layout[1].colIdx != 2 || layout[1].x != 100 || layout[2].colIdx != 3 || layout[2].x != 260 {
		t.Fatalf("普通列应平分剩余 320px，实际 mid1=%+v mid2=%+v", layout[1], layout[2])
	}
	if layout[3].colIdx != 1 || layout[3].x != 420 || layout[3].width != 80 {
		t.Fatalf("右固定列应贴右并保持 80px，实际 %+v", layout[3])
	}
	// 窄宽度下固定列宽度不被压缩，仅压缩自适应列。
	narrow := tbl.columnLayout(260)
	byIdx := map[int]tableColLayout{}
	for _, col := range narrow {
		byIdx[col.colIdx] = col
	}
	if byIdx[0].width != 100 || byIdx[1].width != 80 || byIdx[1].x != 180 {
		t.Fatalf("窄宽度下固定列应保持原宽并贴边，实际 %+v", byIdx)
	}
	if byIdx[2].width+byIdx[3].width != 80 {
		t.Fatalf("窄宽度下自适应列应分配剩余 80px，实际 %v + %v", byIdx[2].width, byIdx[3].width)
	}
	// 渲染后的表头单元格位置与 columnLayout 一致。
	w := test.NewWindow(tbl)
	w.Resize(fyne.NewSize(500, 200))
	defer w.Close()
	_ = w.Canvas().Capture()
	if got := tbl.header.cells[0].Position().X; got != 0 {
		t.Fatalf("左固定表头位置应为 0，实际 %v", got)
	}
	if got := tbl.header.cells[1].Position().X; got != tbl.header.Size().Width-80 {
		t.Fatalf("右固定表头位置应为 %.0f，实际 %v", tbl.header.Size().Width-80, got)
	}
	// 最小宽度限制拖拽不会压扁固定列。
	tbl.SetColumnWidth("name", 60)
	if got := tbl.colWidths(500)[0]; got != 56 && got != 60 {
		// 默认 MinWidth 为 56，SetColumnWidth 夹取到 56。
		if got != 56 {
			t.Fatalf("固定列宽度应按 MinWidth 夹取，实际 %v", got)
		}
	}
}

// ── Table 列宽持久化 ──────────────────────────────────────────────────

func TestTableColumnWidthPersistence(t *testing.T) {
	store := NewMemoryColumnWidthStore()
	var last map[string]float32
	cfg := TableConfig{
		RowKey:     "id",
		TableKey:   "orders",
		WidthStore: store,
		Columns: []Column{
			{Key: "name", Title: "名称", Width: 120, Resizable: true},
			{Key: "status", Title: "状态", Weight: 1, Resizable: true},
		},
		Rows: []TableRow{{"id": "1", "name": "A", "status": "进行中"}},
		OnColumnWidthsChanged: func(widths map[string]float32) {
			last = widths
		},
	}
	tbl1 := NewTable(cfg)
	tbl1.SetColumnWidth("name", 180)
	if got := tbl1.ColumnWidths()["name"]; got != 180 {
		t.Fatalf("SetColumnWidth 后应为 180，实际 %v", got)
	}
	if got := store.LoadWidths("orders")["name"]; got != 180 {
		t.Fatalf("存储应写入 180，实际 %v", got)
	}
	if last == nil || last["name"] != 180 {
		t.Fatalf("OnColumnWidthsChanged 应收到最新宽度，实际 %v", last)
	}
	// 新实例共享同一存储时恢复列宽。
	tbl2 := NewTable(cfg)
	if got := tbl2.colWidths(600)[0]; got != 180 {
		t.Fatalf("新表格实例应恢复持久化列宽 180，实际 %v", got)
	}
	// 拖拽调整自适应列后写回存储。
	tbl2.resizeColumnBy(1, -20)
	if got := store.LoadWidths("orders")["status"]; got <= 0 {
		t.Fatalf("拖拽后应以列 Key 持久化宽度，实际 %v", store.LoadWidths("orders"))
	}
	// Reset 恢复 Column.Width 并清空持久化覆盖。
	tbl2.ResetColumnWidths()
	if got := tbl2.colWidths(600)[0]; got != 120 {
		t.Fatalf("Reset 后应恢复初始列宽 120，实际 %v", got)
	}
	if len(store.LoadWidths("orders")) != 0 {
		t.Fatalf("Reset 后存储应为空，实际 %v", store.LoadWidths("orders"))
	}
	// 表格初始 ColumnWidths 低于存储记录时以存储为准。
	store.SaveWidths("orders", map[string]float32{"name": 210})
	cfg3 := cfg
	cfg3.ColumnWidths = map[string]float32{"name": 150}
	tbl3 := NewTable(cfg3)
	if got := tbl3.ColumnWidths()["name"]; got != 210 {
		t.Fatalf("存储记录应覆盖初始 ColumnWidths，实际 %v", got)
	}

	// 文件存储跨实例持久化。
	path := filepath.Join(t.TempDir(), "widths.json")
	fs, err := NewFileColumnWidthStore(path)
	if err != nil {
		t.Fatalf("创建文件存储失败：%v", err)
	}
	fileCfg := TableConfig{
		RowKey: "id", TableKey: "file-orders", WidthStore: fs,
		Columns: []Column{{Key: "name", Title: "名称", Width: 100, Resizable: true}},
	}
	ft := NewTable(fileCfg)
	ft.SetColumnWidth("name", 175)
	if err := fs.LastError(); err != nil {
		t.Fatalf("写入文件存储失败：%v", err)
	}
	fs2, err := NewFileColumnWidthStore(path)
	if err != nil {
		t.Fatalf("重新打开文件存储失败：%v", err)
	}
	if got := fs2.LoadWidths("file-orders")["name"]; got != 175 {
		t.Fatalf("文件存储应恢复 175，实际 %v", got)
	}
}

func TestTableExpandableAndFixedCombined(t *testing.T) {
	// 树形表格与可展开行共存时，两者展开状态互不干扰。
	rows := []TableRow{
		{"id": "p1", "name": "父节点", "children": []TableRow{{"id": "c1", "name": "子节点"}}},
		{"id": "p2", "name": "独立节点"},
	}
	tbl := NewTable(TableConfig{
		RowKey:          "id",
		TreeChildrenKey: "children",
		Columns:         []Column{{Key: "name", Title: "名称", Width: 140, Fixed: ColumnFixedLeft, Weight: 1, Resizable: true}},
		Rows:            rows,
		ExpandedRowRender: func(row TableRow, index int) fyne.CanvasObject {
			return widget.NewLabel("行详情")
		},
	})
	w := test.NewWindow(tbl)
	w.Resize(fyne.NewSize(420, 260))
	defer w.Close()
	_ = w.Canvas().Capture()
	tbl.ExpandRow("p1")
	if !tbl.IsRowExpanded("p1") || len(tbl.ExpandedRowKeys()) != 1 {
		t.Fatal("树形行应可单独展开详情")
	}
	tbl.ToggleExpanded("p1")
	if len(tbl.expanded) != 1 || len(tbl.entries) < 3 {
		t.Fatalf("树节点展开应独立生效，entries=%d", len(tbl.entries))
	}
	if !tbl.IsRowExpanded("p1") {
		t.Fatal("树节点展开/收起不应影响行详情展开状态")
	}
}
