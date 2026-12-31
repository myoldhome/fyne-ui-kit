package showcase

import (
	"fmt"

	"fyne.io/fyne/v2"

	fyneui "github.com/myoldhome/fyne-ui-kit"
)

// OpenDemoDataFilter 打开数据展示页表格的「状态」列筛选弹层。
func (a *App) OpenDemoDataFilter() bool {
	if a.dataTableDemo == nil {
		return false
	}
	return a.dataTableDemo.OpenColumnFilter("status")
}

// OpenDemoTableFilter 打开高级表格的「状态」列筛选弹层（供截图与测试使用）。
func (a *App) OpenDemoTableFilter() bool {
	if a.tableProDemo == nil {
		return false
	}
	return a.tableProDemo.OpenColumnFilter("status")
}

// CloseDemoTableFilter 关闭高级表格的列筛选弹层。
func (a *App) CloseDemoTableFilter() {
	if a.tableProDemo != nil {
		a.tableProDemo.CloseColumnFilter()
	}
}

// buildTablePro 是「高级表格与树」组件页（第二批 Ant Design 对齐能力）。
func buildTablePro(a *App) fyne.CanvasObject {
	preset := func(s string) fyneui.Preset {
		switch s {
		case "进行中":
			return fyneui.PresetBlue
		case "已完成":
			return fyneui.PresetGreen
		case "风险":
			return fyneui.PresetRed
		default:
			return fyneui.PresetGray
		}
	}
	rows := []fyneui.TableRow{
		{"id": "p1", "name": "MES 二期实施", "status": "进行中", "owner": "林工", "progress": "72%", "updated": "2026-12-28", "children": []fyneui.TableRow{
			{"id": "t1", "name": "工单模块", "status": "进行中", "owner": "林工", "progress": "72%", "updated": "2026-12-28"},
			{"id": "t2", "name": "领料流程", "status": "进行中", "owner": "陈工", "progress": "58%", "updated": "2026-12-27"},
			{"id": "t3", "name": "质量追溯", "status": "风险", "owner": "周工", "progress": "35%", "updated": "2026-12-25"},
		}},
		{"id": "p2", "name": "SMT 产线数据采集", "status": "已完成", "owner": "王工", "progress": "100%", "updated": "2026-12-20"},
		{"id": "p3", "name": "EAM 设备点检", "status": "待启动", "owner": "赵工", "progress": "0%", "updated": "2026-12-26"},
	}
	table := fyneui.NewTable(fyneui.TableConfig{
		RowKey:           "id",
		Selection:        fyneui.SelectionMulti,
		TreeChildrenKey:  "children",
		DefaultExpandAll: true,
		Columns: []fyneui.Column{
			{Key: "name", Title: "项目 / 任务", Weight: 2.2, Sortable: true, Filterable: true, Resizable: true, MinWidth: 180},
			{Key: "status", Title: "状态", Weight: 1.0, Filterable: true, Render: func(r fyneui.TableRow) fyneui.Cell {
				s := fmt.Sprint(r["status"])
				return fyneui.Cell{Text: s, Tag: true, Preset: preset(s)}
			}},
			{Key: "owner", Title: "负责人", Weight: 0.9, Filterable: true},
			{Key: "progress", Title: "进度", Weight: 0.8, Editable: true},
			{Key: "updated", Title: "更新时间", Weight: 1.2},
		},
		Rows: rows,
		Summary: func(rs []fyneui.TableRow) fyneui.TableRow {
			return fyneui.TableRow{"name": fmt.Sprintf("共 %d 个节点", len(rs)), "owner": "—", "progress": "—", "updated": "—"}
		},
		OnSelectionChanged: func(keys []string) {},
	})
	a.tableProDemo = table
	tableBox := newBoxSize(0, 34*6+34+32+28, table)

	nodes := []fyneui.TreeNode{
		{Key: "mes", Title: "MES 二期实施", Children: []fyneui.TreeNode{
			{Key: "mes-orders", Title: "工单模块", Children: []fyneui.TreeNode{
				{Key: "mes-orders-list", Title: "任务列表"},
				{Key: "mes-orders-schedule", Title: "工序调度"},
			}},
			{Key: "mes-picking", Title: "领料流程"},
			{Key: "mes-trace", Title: "质量追溯"},
		}},
		{Key: "smt", Title: "SMT 产线数据采集", Children: []fyneui.TreeNode{
			{Key: "smt-oee", Title: "OEE 看板"},
			{Key: "smt-check", Title: "设备点检"},
		}},
	}
	tree := fyneui.NewTree(fyneui.TreeConfig{
		Checkable:        true,
		SelectedKey:      "mes-picking",
		ExpandedKeys:     []string{"mes", "mes-orders", "smt"},
		CheckedKeys:      []string{"mes-orders-list", "mes-picking"},
		Nodes:            nodes,
		CheckStrictly:    false,
		DefaultExpandAll: false,
	})
	a.treeProDemo = tree
	search := fyneui.NewSearchBox(fyneui.SearchBoxConfig{
		Placeholder: "搜索节点（如：工单、设备）",
		Width:       300,
		Height:      32,
		OnChanged: func(q string) {
			tree.SetSearch(q)
		},
	})
	treeBox := fyneui.Col(10, search, tree)

	upload := fyneui.NewUpload(fyneui.UploadConfig{
		Accept:    ".pdf,.docx,.xlsx,.png",
		Multiple:  true,
		MaxCount:  6,
		MaxSizeMB: 10,
		Hint:      "支持点击选择与窗口级拖放；失败 / 已取消项可点击重试图标",
		Files: []fyneui.UploadFile{
			{Name: "MES 需求规格说明书.docx", Size: 1887436, Status: fyneui.UploadDone, Percent: 100},
			{Name: "产线接口清单.xlsx", Size: 839680, Status: fyneui.UploadUploading, Percent: 64},
			{Name: "现场照片-工位.png", Size: 24 * 1024 * 1024, Status: fyneui.UploadError, Error: "超过 10MB 限制"},
			{Name: "旧版接口文档.pdf", Size: 512 * 1024, Status: fyneui.UploadCanceled},
		},
	})
	uploadBox := newBoxSize(0, 112+8+4*52, upload)

	return pageFrame("高级表格与树", "树形数据表格、列筛选弹层、列宽拖拽、双击编辑单元格、汇总行；树形控件半选 / 父节点回写 / 严格模式 / 搜索过滤 / 懒加载；上传队列取消 / 重试 / 拖放。",
		section("树形表格 Table", "树形 · 筛选 · 列宽 · 编辑 · 汇总", tableBox),
		fyneui.Grid(2, 12,
			section("树形控件 Tree", "半选 / 搜索", treeBox),
			section("上传 Upload", "取消 / 重试 / 拖放", uploadBox),
		),
	)
}
