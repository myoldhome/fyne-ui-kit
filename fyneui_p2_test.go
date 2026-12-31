package fyneui_test

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
)

func TestFacadeP2LayoutLocaleAndTable(t *testing.T) {
	defer fyneui.SetLocale(fyneui.LocaleZhCN)

	a := canvas.NewRectangle(color.Gray{Y: 0x80})
	a.SetMinSize(fyne.NewSize(60, 20))
	b := canvas.NewRectangle(color.Gray{Y: 0x80})
	b.SetMinSize(fyne.NewSize(60, 20))
	flex := fyneui.NewFlex(fyneui.FlexConfig{Direction: fyneui.FlexRow, Wrap: true, Justify: fyneui.FlexJustifySpaceBetween, Align: fyneui.FlexAlignCenter, Gap: 8}, a, b)
	if flex == nil || flex.MinSize().Width <= 0 {
		t.Fatal("Flex 门面构造失败")
	}
	grid := fyneui.ResponsiveGrid(fyneui.ResponsiveGridConfig{Columns: map[fyneui.Breakpoint]int{
		fyneui.BreakpointXS: 1, fyneui.BreakpointMD: 2, fyneui.BreakpointXL: 3,
	}, Gap: 8}, a, b)
	if grid == nil || fyneui.BreakpointWidth(fyneui.BreakpointMD) != 768 || fyneui.BreakpointForWidth(1200) != fyneui.BreakpointXL {
		t.Fatal("响应式 Grid 门面或断点函数不符")
	}
	rl := fyneui.ResponsiveLayout(fyneui.ResponsiveLayoutConfig{Breakpoint: 600}, a, b)
	if rl == nil {
		t.Fatal("ResponsiveLayout 门面构造失败")
	}

	splitter := fyneui.NewSplitter(fyneui.SplitterConfig{Direction: fyneui.SplitVertical, First: a, Second: b, Ratio: 0.4, BarSize: 8})
	if splitter == nil || splitter.Direction() != fyneui.SplitVertical {
		t.Fatal("Splitter 门面构造失败")
	}
	if splitter.Ratio() < 0.39 || splitter.Ratio() > 0.41 {
		t.Fatalf("Splitter 初始比例异常：%v", splitter.Ratio())
	}

	empty := fyneui.NewEmpty(fyneui.EmptyConfig{})
	provider := fyneui.NewConfigProvider(fyneui.ConfigProviderConfig{
		Locale:    fyneui.LocaleEnUS,
		Overrides: map[string]string{fyneui.LocaleKeyEmptyDefault: "Nothing yet"},
	}, empty)
	if provider.Text(fyneui.LocaleKeyEmptyDefault) != "Nothing yet" || fyneui.ActiveLocale() != fyneui.LocaleEnUS {
		t.Fatalf("ConfigProvider 门面 locale/覆盖不符：locale=%q text=%q", fyneui.ActiveLocale(), provider.Text(fyneui.LocaleKeyEmptyDefault))
	}
	if fyneui.LocaleText(fyneui.LocaleKeyTaskPanelEmpty) != "No tasks" {
		t.Fatalf("en-US 内置文案不符：%q", fyneui.LocaleText(fyneui.LocaleKeyTaskPanelEmpty))
	}
	fyneui.SetLocale(fyneui.LocaleZhCN)
	if fyneui.ActiveLocale() != fyneui.LocaleZhCN {
		t.Fatal("SetLocale 未切回 zh-CN")
	}

	store := fyneui.NewMemoryColumnWidthStore()
	expandedRender := func(row fyneui.TableRow, index int) fyne.CanvasObject { return widget.NewLabel("详情") }
	tbl := fyneui.NewTable(fyneui.TableConfig{
		RowKey: "id", TableKey: "facade", WidthStore: store,
		Columns: []fyneui.Column{
			{Key: "name", Title: "名称", Width: 120, Fixed: fyneui.ColumnFixedLeft, Resizable: true},
			{Key: "owner", Title: "负责人", Weight: 1},
			{Key: "op", Title: "操作", Width: 80, Fixed: fyneui.ColumnFixedRight},
		},
		Rows:              []fyneui.TableRow{{"id": "1", "name": "A", "owner": "林工"}},
		ExpandedRowKeys:   []string{"1"},
		ExpandedRowRender: expandedRender,
	})
	if !tbl.IsRowExpanded("1") || len(tbl.ExpandedRowKeys()) != 1 {
		t.Fatal("Table 展开行门面状态不符")
	}
	if !tbl.SetColumnWidth("name", 160) || store.LoadWidths("facade")["name"] != 160 {
		t.Fatalf("Table 列宽持久化失败：%v", store.LoadWidths("facade"))
	}

	w := test.NewWindow(provider)
	w.Resize(fyne.NewSize(320, 200))
	defer w.Close()
	_ = w.Canvas().Capture()
}
