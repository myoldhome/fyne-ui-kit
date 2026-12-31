// Preview 使用 Fyne 测试驱动离屏渲染 Showcase，并把各页面截图写入 docs/screenshots/ 目录。
//
//	go run ./cmd/preview -out docs/screenshots
package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fyneTheme "fyne.io/fyne/v2/theme"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	"github.com/myoldhome/fyne-ui-kit/internal/showcase"
)

type shot struct {
	Name    string
	Page    string
	Dark    bool
	Action  string // "", "modal", "confirm", "message", "dropdown-open", "newtask", "delete", "notification", "tooltip"
	ScrollY float32
}

var shots = []shot{
	{"kanban-light", "kanban", false, "", 0},
	{"kanban-dark", "kanban", true, "", 0},
	{"tasks-light", "tasks", false, "", 0},
	{"tasks-dark", "tasks", true, "", 0},
	{"milestones-light", "milestones", false, "", 0},
	{"members-light", "members", false, "", 0},
	{"settings-light", "settings", false, "", 0},
	{"settings-dark", "settings", true, "", 0},
	{"newtask-modal-light", "kanban", false, "newtask", 0},
	{"delete-confirm-light", "tasks", false, "delete", 0},
	{"message-dark", "tasks", true, "message", 0},
	{"overview-light", "overview", false, "", 0},
	{"overview-dark", "overview", true, "", 0},
	{"basic-light", "basic", false, "", 0},
	{"notice-light", "notice", false, "", 0},
	{"input-light", "input", false, "", 0},
	{"form-light", "form", false, "", 0},
	{"data-light", "data", false, "", 0},
	{"feedback-modal-light", "feedback", false, "modal", 0},
	{"nav-light", "nav", false, "", 0},
	{"advanced-light", "advanced", false, "", 0},
	{"advanced-dark", "advanced", true, "", 0},
	{"advanced-collect-light", "advanced", false, "", 700},
	{"advanced-tree-light", "advanced", false, "", 1350},
	{"advanced-upload-light", "advanced", false, "", 1650},
	{"advanced-list-light", "advanced", false, "", 2000},
	{"advanced-timeline-light", "advanced", false, "", 2300},
	{"advanced-result-light", "advanced", false, "", 2650},
	{"tooltip-light", "advanced", false, "tooltip", 760},
	{"input-datetime-light", "input", false, "", 430},
	{"datepicker-open", "input", false, "datepicker", 430},
	{"timepicker-open", "input", false, "timepicker", 430},
	{"drawer-light", "feedback", false, "drawer", 0},
	{"popconfirm-light", "feedback", false, "popconfirm", 0},
	{"popover-light", "feedback", false, "popover", 0},
	{"notification-light", "tasks", false, "notification", 0},
	{"pickers-light", "pickers", false, "", 0},
	{"pickers-dark", "pickers", true, "", 0},
	{"pickers-bottom-light", "pickers", false, "", 600},
	{"select-open", "pickers", false, "select", 0},
	{"autocomplete-open", "pickers", false, "autocomplete", 0},
	{"cascader-open", "pickers", false, "cascader", 0},
	{"treeselect-open", "pickers", false, "treeselect", 0},
	{"monthpicker-open", "pickers", false, "monthpicker", 0},
	{"rangepicker-open", "pickers", false, "rangepicker", 0},
	{"data-filter-open", "data", false, "tablefilter", 0},
	{"tablepro-light", "tablepro", false, "", 0},
	{"tablepro-dark", "tablepro", true, "", 0},
	{"tablepro-filter-open", "tablepro", false, "tableprofilter", 0},
	{"more-light", "more", false, "", 0},
	{"more-dark", "more", true, "", 0},
	{"mentions-open", "more", false, "mentions", 0},
	{"transfer-selected", "more", false, "transferselected", 0},
	{"more-bottom-light", "more", false, "", 760},
	{"extra-light", "extra", false, "", 0},
	{"extra-dark", "extra", true, "", 0},
	{"colorpicker-open", "extra", false, "colorpicker", 0},
	{"extra-carousel-light", "extra", false, "", 430},
	{"extra-bottom-light", "extra", false, "", 900},
	{"image-preview", "extra", false, "imagepreview", 0},
	{"tour-open", "extra", false, "tour", 900},
	{"console-light", "console", false, "", 0},
	{"console-dark", "console", true, "", 0},
	{"console-states-light", "console", false, "", 360},
	{"layout-light", "layout", false, "", 0},
	{"layout-dark", "layout", true, "", 0},
	{"layout-en-light", "layout", false, "layoutlocale", 620},
	{"layout-table-light", "layout", false, "", 850},
}

func main() {
	out := flag.String("out", "docs/screenshots", "输出目录")
	only := flag.String("only", "", "只生成指定名称的截图（调试用）")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "mkdir:", err)
		os.Exit(1)
	}
	_ = test.NewApp()

	for _, s := range shots {
		if *only != "" && *only != s.Name {
			continue
		}
		variant := fyneTheme.VariantLight
		if s.Dark {
			variant = fyneTheme.VariantDark
		}
		sc := showcase.New(variant)
		w := test.NewWindow(sc.Root())
		w.Resize(fyne.NewSize(1280, 800))
		sc.SetPage(s.Page)
		// 让 Fyne 完成一次布局后再滚动或弹出浮层。
		w.Resize(fyne.NewSize(1280, 800))
		time.Sleep(30 * time.Millisecond)
		if s.ScrollY > 0 {
			sc.SetScrollY(s.ScrollY)
			time.Sleep(30 * time.Millisecond)
		}

		switch s.Action {
		case "modal":
			sc.ShowDemoModal()
		case "confirm":
			sc.ShowDemoConfirm()
		case "message":
			sc.ShowDemoMessage(fyneui.StatusSuccess)
		case "newtask":
			sc.OpenNewTask()
		case "delete":
			sc.DeleteTask("t1")
		case "notification":
			sc.ShowDemoNotification()
		case "tooltip":
			sc.ShowDemoTooltip()
		case "drawer":
			sc.ShowDemoDrawer()
		case "popconfirm":
			sc.ShowDemoPopconfirm()
		case "popover":
			sc.ShowDemoPopover()
		case "datepicker":
			sc.OpenDemoDatePicker()
		case "timepicker":
			sc.OpenDemoTimePicker()
		case "select":
			sc.OpenDemoSelect()
		case "autocomplete":
			sc.OpenDemoAutoComplete()
		case "cascader":
			sc.OpenDemoCascader()
		case "treeselect":
			sc.OpenDemoTreeSelect()
		case "monthpicker":
			sc.OpenDemoMonthPicker()
		case "rangepicker":
			sc.OpenDemoRangePicker()
		case "tablefilter":
			sc.OpenDemoDataFilter()
		case "tableprofilter":
			sc.OpenDemoTableFilter()
		case "mentions":
			sc.OpenDemoMentions()
		case "transferselected":
			sc.CheckDemoTransfer()
		case "colorpicker":
			sc.OpenDemoColorPicker()
		case "imagepreview":
			sc.OpenDemoImagePreview()
		case "tour":
			sc.OpenDemoTour()
		case "layoutlocale":
			sc.SetDemoLocale(fyneui.LocaleEnUS)
		}

		time.Sleep(60 * time.Millisecond)
		img := w.Canvas().Capture()
		if img == nil {
			fmt.Fprintf(os.Stderr, "%s: capture returned nil\n", s.Name)
			os.Exit(1)
		}
		path := filepath.Join(*out, s.Name+".png")
		f, err := os.Create(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "create:", err)
			os.Exit(1)
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			fmt.Fprintln(os.Stderr, "encode:", err)
			os.Exit(1)
		}
		f.Close()
		b := img.Bounds()
		fmt.Printf("%s %dx%d\n", path, b.Dx(), b.Dy())
	}
}
