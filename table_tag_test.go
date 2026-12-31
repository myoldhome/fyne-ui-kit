package fyneui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestTableTagTextCentered(t *testing.T) {
	tbl := NewTable(TableConfig{Columns: []Column{{Key: "status", Title: "状态", Weight: 1}}})
	cell := newTableCell(tbl, 0, tbl.cfg.Columns[0])
	cell.Resize(fyne.NewSize(120, 34))
	cell.setEntry(Cell{Text: "进行中", Tag: true, Preset: PresetBlue}, tableEntry{}, false)
	_ = test.NewWindow(cell).Canvas().Capture()
	if cell.txt.Alignment != fyne.TextAlignCenter {
		t.Fatalf("表头以外的标签文字应居中，实际 %v", cell.txt.Alignment)
	}
	if cell.txt.Position().X != cell.bg.Position().X || cell.txt.Size().Width != cell.bg.Size().Width {
		t.Fatalf("标签文字应与胶囊同宽同位，文本 %v/%v 背景 %v/%v", cell.txt.Position(), cell.txt.Size(), cell.bg.Position(), cell.bg.Size())
	}
	// 普通单元格仍遵循列对齐（默认左对齐）。
	cell.setEntry(Cell{Text: "林工"}, tableEntry{}, false)
	if cell.txt.Alignment != fyne.TextAlignLeading {
		t.Fatalf("普通单元格应恢复列对齐，实际 %v", cell.txt.Alignment)
	}
}
