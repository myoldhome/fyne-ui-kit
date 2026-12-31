// Basic 是用根包公开 API 搭出的最小可运行示例：一个带表单校验的任务录入页，
// 提交后写入下方可排序、可筛选的表格，并弹出轻提示；右上角可切换明暗主题。
//
// 运行（Windows 需要 CGO 与 MinGW-w64 gcc，Linux 需要 gcc 与 X11/Wayland 头文件）：
//
//	go run ./examples/basic
package main

import (
	"errors"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(uikit.Light())

	w := a.NewWindow("fyne-ui-kit · 任务示例")
	w.Resize(fyne.NewSize(960, 680))
	w.SetContent(newPage(a))
	w.CenterOnScreen()
	w.ShowAndRun()
}

func newPage(a fyne.App) fyne.CanvasObject {
	var host *fyneui.OverlayHost
	dark := false

	themeToggle := fyneui.NewButton(fyneui.ButtonConfig{
		Text: "切换深色",
		Size: fyneui.SizeSmall,
		OnTapped: func() {
			dark = !dark
			if dark {
				a.Settings().SetTheme(uikit.Dark())
			} else {
				a.Settings().SetTheme(uikit.Light())
			}
		},
	})

	title := fyneui.NewInput(fyneui.InputConfig{
		Placeholder: "请输入任务名称",
		AllowClear:  true,
	})
	owner := fyneui.NewSelect(fyneui.SelectConfig{
		Placeholder: "请选择负责人",
		Options: []fyneui.SelectOption{
			{Label: "林晓", Value: "林晓"},
			{Label: "周航", Value: "周航"},
			{Label: "陈可", Value: "陈可"},
		},
	})

	rows := []fyneui.TableRow{
		{"id": "1", "title": "梳理组件清单", "owner": "林晓", "status": "进行中"},
		{"id": "2", "title": "补充输入框示例", "owner": "周航", "status": "已完成"},
	}

	table := fyneui.NewTable(fyneui.TableConfig{
		RowKey:    "id",
		Rows:      rows,
		EmptyText: "暂无任务",
		Columns: []fyneui.Column{
			{Key: "title", Title: "任务", Weight: 2.4, Sortable: true},
			{Key: "owner", Title: "负责人", Weight: 1, Sortable: true},
			{
				Key: "status", Title: "状态", Weight: 1, Sortable: true, Filterable: true,
				Render: func(row fyneui.TableRow) fyneui.Cell {
					status, _ := row["status"].(string)
					preset := fyneui.PresetBlue
					if status == "已完成" {
						preset = fyneui.PresetGreen
					}
					return fyneui.Cell{Text: status, Tag: true, Preset: preset}
				},
			},
		},
	})

	form := fyneui.NewForm(
		fyneui.FormItem{
			Label: "任务名称", Required: true, Control: title,
			Validate: func() error {
				if strings.TrimSpace(title.Text()) == "" {
					return errors.New("任务名称不能为空")
				}
				return nil
			},
		},
		fyneui.FormItem{Label: "负责人", Control: owner},
	)

	nextID := len(rows) + 1
	add := fyneui.NewButton(fyneui.ButtonConfig{
		Text:     "添加任务",
		Type:     fyneui.ButtonPrimary,
		IconName: fyneui.IconPlus,
		OnTapped: func() {
			if !form.Validate() {
				return
			}
			ownerName := owner.Selected()
			if ownerName == "" {
				ownerName = "未分配"
			}
			rows = append(rows, fyneui.TableRow{
				"id":     fmt.Sprint(nextID),
				"title":  strings.TrimSpace(title.Text()),
				"owner":  ownerName,
				"status": "进行中",
			})
			nextID++
			table.SetRows(rows)
			title.SetText("")
			owner.Clear()
			host.Message(fyneui.MessageConfig{Text: "已添加任务", Type: fyneui.StatusSuccess})
		},
	})

	formCard := fyneui.NewCard(fyneui.CardConfig{
		Title: "新建任务",
		Content: fyneui.Col(uikit.Spacing4,
			form,
			fyneui.Row(uikit.Spacing3, add),
		),
	})
	tableCard := fyneui.NewCard(fyneui.CardConfig{
		Title:   "任务列表",
		Extra:   "表头可排序，状态列可筛选",
		Content: table,
	})

	header := container.NewBorder(nil, nil,
		fyneui.Row(uikit.Spacing3, fyneui.Title("团队任务", 2)),
		themeToggle,
	)

	// 上方表单卡片按内容高度滚动，下方表格卡片占满剩余空间。
	split := container.NewVSplit(
		container.NewVScroll(container.NewVBox(formCard)),
		tableCard,
	)
	split.SetOffset(0.42)

	page := container.NewBorder(
		container.NewVBox(header, fyneui.Divider()),
		nil, nil, nil,
		container.NewPadded(split),
	)

	// 页面根内容交给 OverlayHost 托管，Message / Modal 等页内浮层才有绘制位置。
	host = fyneui.NewOverlayHost(page)
	return host
}
