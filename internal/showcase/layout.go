package showcase

import (
	"fmt"

	"fyne.io/fyne/v2"

	fyneui "github.com/myoldhome/fyne-ui-kit"
)

// SetDemoLocale 切换「布局与国际化」页的 locale 演示状态（供截图脚本与测试使用）。
func (a *App) SetDemoLocale(locale string) {
	if a.layoutProvider == nil {
		return
	}
	a.layoutProvider.SetLocale(locale)
	if a.layoutLocaleSeg != nil {
		if locale == fyneui.LocaleEnUS {
			a.layoutLocaleSeg.SetSelected(1)
		} else {
			a.layoutLocaleSeg.SetSelected(0)
		}
	}
}

// buildLayout 是「布局与国际化」组件页：Flex、响应式栅格/Layout、Splitter、
// ConfigProvider/locale，以及 Table 的展开行、固定列与列宽持久化。
func buildLayout(a *App) fyne.CanvasObject {
	// ── Flex：自动换行 + 主轴 spaceBetween + 交叉轴居中 ────────────────
	flex := fyneui.NewFlex(fyneui.FlexConfig{
		Direction: fyneui.FlexRow,
		Wrap:      true,
		Gap:       10,
		RowGap:    10,
		ColumnGap: 10,
		Justify:   fyneui.FlexJustifyStart,
		Align:     fyneui.FlexAlignCenter,
	},
		fyneui.NewTag(fyneui.TagConfig{Text: "MES 工单", Preset: fyneui.PresetBlue}),
		fyneui.NewTag(fyneui.TagConfig{Text: "领料审批", Preset: fyneui.PresetGreen}),
		fyneui.NewTag(fyneui.TagConfig{Text: "质量追溯", Preset: fyneui.PresetOrange}),
		fyneui.NewTag(fyneui.TagConfig{Text: "设备点检", Preset: fyneui.PresetGray}),
		fyneui.NewTag(fyneui.TagConfig{Text: "SMT 产线采集", Preset: fyneui.PresetBlue}),
		fyneui.NewTag(fyneui.TagConfig{Text: "库存盘点", Preset: fyneui.PresetGreen}),
		fyneui.NewTag(fyneui.TagConfig{Text: "报表导出", Preset: fyneui.PresetGray}),
		fyneui.NewTag(fyneui.TagConfig{Text: "权限同步", Preset: fyneui.PresetOrange}),
		fyneui.NewButton(fyneui.ButtonConfig{Text: "更多布局项", Type: fyneui.ButtonText}),
	)
	flexSection := section("Flex 弹性布局", "Wrap · 间距 · 对齐",
		fyneui.Col(8,
			fyneui.Text("水平主轴自动换行，RowGap / ColumnGap 独立控制行距与列距，Align 控制交叉轴对齐。", fyneui.TextSecondary),
			newBoxSize(0, 92, flex),
		),
	)

	// ── 响应式 Grid 与 Layout ────────────────────────────────────────
	respGrid := fyneui.ResponsiveGrid(fyneui.ResponsiveGridConfig{
		Columns: map[fyneui.Breakpoint]int{
			fyneui.BreakpointXS: 1,
			fyneui.BreakpointSM: 2,
			fyneui.BreakpointMD: 2,
			fyneui.BreakpointLG: 4,
		},
		Gap: 12,
	},
		fyneui.NewCard(fyneui.CardConfig{Title: "工单", Content: fyneui.Text("按可用宽度自动从 1 列切到 4 列", fyneui.TextSecondary)}),
		fyneui.NewCard(fyneui.CardConfig{Title: "领料", Content: fyneui.Text("断点 576 / 768 / 992 / 1200", fyneui.TextSecondary)}),
		fyneui.NewCard(fyneui.CardConfig{Title: "质量", Content: fyneui.Text("窄窗口不撑破容器宽度", fyneui.TextSecondary)}),
		fyneui.NewCard(fyneui.CardConfig{Title: "设备", Content: fyneui.Text("HeightForWidth 参与外层布局测量", fyneui.TextSecondary)}),
	)
	responsiveSection := section("响应式 Grid 与 Layout", "XS 1 · SM/MD 2 · LG 4",
		fyneui.Col(8,
			fyneui.Text("ResponsiveGrid 按断点切换列数；ResponsiveLayout 可在两套 fyne.Layout 之间切换（如下方 Splitter 左侧为窄布局回退）。", fyneui.TextSecondary),
			respGrid,
		),
	)

	// ── Splitter 分隔面板 ──────────────────────────────────────────────
	leftPane := fyneui.NewCard(fyneui.CardConfig{
		Title: "待排程任务", Extra: "4 项",
		Content: fyneui.Col(6,
			fyneui.Text("工单 WO-1042 · 待领料", fyneui.TextDefault),
			fyneui.Text("工单 WO-1043 · 待质检", fyneui.TextDefault),
			fyneui.Text("工单 WO-1044 · 待入库", fyneui.TextSecondary),
			fyneui.Text("拖动右侧分隔条可调整左右面板比例。", fyneui.TextSecondary),
		),
	})
	rightPane := fyneui.NewCard(fyneui.CardConfig{
		Title: "任务详情", Extra: "WO-1042",
		Content: fyneui.Col(6,
			fyneui.Text("物料：PCB 主控板 × 120", fyneui.TextDefault),
			fyneui.Text("工序：SMT 贴片 → 回流焊 → AOI", fyneui.TextDefault),
			fyneui.Text("负责人：林工 · 计划完成 2026-12-31", fyneui.TextSecondary),
		),
	})
	splitter := fyneui.NewSplitter(fyneui.SplitterConfig{
		Direction: fyneui.SplitHorizontal,
		First:     leftPane,
		Second:    rightPane,
		Ratio:     0.42,
		MinFirst:  180,
		MinSecond: 220,
		BarSize:   8,
	})
	a.layoutSplitterDemo = splitter
	splitterSection := section("Splitter 分隔面板", "拖动中间分隔条 · 最小尺寸约束",
		newBoxSize(0, 184, splitter),
	)

	// ── ConfigProvider 与 locale ──────────────────────────────────────
	emptyDemo := fyneui.NewEmpty(fyneui.EmptyConfig{})
	a.layoutEmptyDemo = emptyDemo
	localeTable := fyneui.NewTable(fyneui.TableConfig{
		Columns: []fyneui.Column{{Key: "name", Title: "名称", Weight: 1}},
	})
	var provider *fyneui.ConfigProvider
	localeSeg := fyneui.NewSegmented(fyneui.SegmentedConfig{
		Options:  []string{"简体中文", "English"},
		Selected: 0,
		OnChanged: func(i int) {
			if provider == nil {
				return
			}
			if i == 1 {
				provider.SetLocale(fyneui.LocaleEnUS)
			} else {
				provider.SetLocale(fyneui.LocaleZhCN)
			}
		},
	})
	a.layoutLocaleSeg = localeSeg
	localeBody := fyneui.Col(10,
		fyneui.Row(10, localeSeg, fyneui.Text("ConfigProvider 激活 locale；Empty / Table 等已挂载组件会即时更新默认文案。", fyneui.TextSecondary)),
		fyneui.Grid(2, 12,
			fyneui.NewCard(fyneui.CardConfig{Title: "Empty 空状态", Content: newBoxSize(0, 112, emptyDemo)}),
			fyneui.NewCard(fyneui.CardConfig{Title: "Table 空态", Content: newBoxSize(0, 112, localeTable)}),
		),
	)
	provider = fyneui.NewConfigProvider(fyneui.ConfigProviderConfig{Locale: fyneui.LocaleZhCN}, localeBody)
	a.layoutProvider = provider
	localeSection := section("ConfigProvider 与 locale 国际化", "zh-CN / en-US · 支持文案覆盖",
		fyneui.Col(10,
			fyneui.Text("内置 zh-CN 与 en-US 两套默认文案，可通过 Overrides 覆盖任意文案键。", fyneui.TextSecondary),
			localeBody,
		),
	)

	// ── Table 展开行 / 固定列 / 列宽持久化 ─────────────────────────────
	preset := func(s string) fyneui.Preset {
		switch s {
		case "进行中":
			return fyneui.PresetBlue
		case "已完成":
			return fyneui.PresetGreen
		default:
			return fyneui.PresetGray
		}
	}
	rows := []fyneui.TableRow{
		{"id": "t1", "name": "工单 WO-1042", "owner": "林工", "status": "进行中", "updated": "12-30"},
		{"id": "t2", "name": "工单 WO-1043", "owner": "陈工", "status": "进行中", "updated": "12-29"},
		{"id": "t3", "name": "工单 WO-1044", "owner": "周工", "status": "已完成", "updated": "12-28"},
	}
	widthStore := fyneui.NewMemoryColumnWidthStore()
	tbl := fyneui.NewTable(fyneui.TableConfig{
		RowKey:     "id",
		TableKey:   "showcase-layout",
		WidthStore: widthStore,
		Columns: []fyneui.Column{
			{Key: "name", Title: "任务", Width: 136, MinWidth: 112, Fixed: fyneui.ColumnFixedLeft, Resizable: true},
			{Key: "owner", Title: "负责人", Weight: 1},
			{Key: "status", Title: "状态", Weight: 1, Render: func(r fyneui.TableRow) fyneui.Cell {
				s := fmt.Sprint(r["status"])
				return fyneui.Cell{Text: s, Tag: true, Preset: preset(s)}
			}},
			{Key: "updated", Title: "更新", Weight: 0.9},
			{Key: "action", Title: "操作", Width: 76, Fixed: fyneui.ColumnFixedRight, Render: func(r fyneui.TableRow) fyneui.Cell {
				return fyneui.Cell{Text: "查看"}
			}},
		},
		Rows:            rows,
		ExpandedRowKeys: []string{"t1"},
		ExpandedRowRender: func(row fyneui.TableRow, index int) fyne.CanvasObject {
			return fyneui.Col(4,
				fyneui.Text(fmt.Sprintf("详情 · 任务编号 %v（行索引 %d）", row["id"], index), fyneui.TextDefault),
				fyneui.Text("展开行独立于树形展开；拖拽列宽后按 TableKey 写入 WidthStore，可在新实例恢复。", fyneui.TextSecondary),
			)
		},
	})
	a.layoutTableDemo = tbl
	tableNote := fyneui.NewCard(fyneui.CardConfig{
		Title: "实现要点",
		Content: fyneui.Col(8,
			fyneui.Text("展开行：ExpandedRowRender + RowExpandable + ExpandedRowKeys，详情行按内容高度参与虚拟列表。", fyneui.TextSecondary),
			fyneui.Text("固定列：Column.Fixed 为 Left / Right，展示顺序归位并恒贴两侧，窄宽度下不被压缩。", fyneui.TextSecondary),
			fyneui.Text("列宽持久化：拖拽 / SetColumnWidth 后写入 ColumnWidthStore（内置 Memory 与 File 两种实现）。", fyneui.TextSecondary),
			fyneui.Text("当前表格：TableKey = showcase-layout，固定列 136px / 76px，行 t1 已展开。", fyneui.TextSecondary),
		),
	})
	tableSection := section("Table 展开行 · 固定列 · 列宽持久化", "窄宽度 520px 演示右侧固定列贴边",
		fyneui.Row(16,
			newBoxSize(520, 260, tbl),
			newPageWidth(330, tableNote),
		),
	)

	return pageFrame("布局与国际化", "Flex 弹性布局、响应式栅格与布局切换、Splitter 分隔面板、ConfigProvider/locale 国际化，以及 Table 的展开行、固定列与列宽持久化。",
		flexSection,
		responsiveSection,
		splitterSection,
		localeSection,
		tableSection,
	)
}
