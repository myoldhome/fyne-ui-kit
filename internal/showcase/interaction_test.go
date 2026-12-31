package showcase

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fyneTheme "fyne.io/fyne/v2/theme"

	fyneui "github.com/myoldhome/fyne-ui-kit"
)

func centerOf(r widgetRect) fyne.Position {
	return fyne.NewPos(r.abs.X+r.size.Width/2, r.abs.Y+r.size.Height/2)
}

// 通过画布坐标点击真实控件，覆盖新建任务对话框的校验、输入、下拉打开与提交链路。
func TestNewTaskModalCanvasInteraction(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))

	app.OpenNewTask()
	_ = w.Canvas().Capture()

	var inputs, selects, modalButtons []widgetRect
	for _, r := range rectsOf(w.Canvas().Content()) {
		switch r.obj.(type) {
		case *fyneui.Input:
			if r.abs.X > 400 && r.abs.Y > 300 && r.abs.X < 900 && r.abs.Y < 520 {
				inputs = append(inputs, r)
			}
		case *fyneui.Select:
			if r.abs.X > 400 && r.abs.Y > 380 && r.abs.X < 900 && r.abs.Y < 520 {
				selects = append(selects, r)
			}
		case *fyneui.Button:
			if r.abs.Y > 500 && r.abs.X > 650 {
				modalButtons = append(modalButtons, r)
			}
		}
	}
	if len(inputs) != 2 {
		t.Fatalf("新建任务对话框应有 2 个输入框（任务名称、截止日期），实际找到 %d 个", len(inputs))
	}
	if len(selects) != 2 {
		t.Fatalf("新建任务对话框应有 2 个下拉（所属项目、负责人），实际找到 %d 个", len(selects))
	}
	if len(modalButtons) != 2 {
		t.Fatalf("新建任务对话框应有 2 个按钮（取消、创建任务），实际找到 %d 个", len(modalButtons))
	}

	// 按坐标从上到下排序：第一个输入框是任务名称。
	titleIn := inputs[0]
	for _, r := range inputs[1:] {
		if r.abs.Y < titleIn.abs.Y {
			titleIn = r
		}
	}
	titleInput, ok := titleIn.obj.(*fyneui.Input)
	if !ok {
		t.Fatalf("任务名称控件类型异常：%T", titleIn.obj)
	}

	// 取消在左、创建任务在右。
	okBtn := modalButtons[0]
	for _, r := range modalButtons[1:] {
		if r.abs.X > okBtn.abs.X {
			okBtn = r
		}
	}

	// 1) 空任务名称提交：应留在对话框并提示错误。
	before := len(app.tasks)
	test.TapCanvas(w.Canvas(), centerOf(okBtn))
	if app.Host().ModalCount() != 1 {
		t.Fatal("空任务名称提交后对话框不应关闭")
	}
	if len(app.tasks) != before {
		t.Fatalf("校验失败不应新增任务，任务数 %d -> %d", before, len(app.tasks))
	}

	// 2) 在聚焦的任务名称输入框中键入内容。
	test.Type(titleInput.Entry(), "验收测试任务")
	if got := titleInput.Text(); got != "验收测试任务" {
		t.Fatalf("键入后任务名称应为「验收测试任务」，实际 %q", got)
	}

	// 3) 点击第一个下拉应打开选项弹层，关闭后继续。
	projectRect := selects[0]
	for _, r := range selects[1:] {
		if r.abs.Y < projectRect.abs.Y || (r.abs.Y == projectRect.abs.Y && r.abs.X < projectRect.abs.X) {
			projectRect = r
		}
	}
	projectSel, ok := projectRect.obj.(*fyneui.Select)
	if !ok {
		t.Fatalf("所属项目控件类型异常：%T", projectRect.obj)
	}
	test.TapCanvas(w.Canvas(), centerOf(projectRect))
	if !projectSel.PopupOpen() {
		t.Fatal("点击所属项目下拉后应打开选项弹层")
	}
	_ = w.Canvas().Capture()
	projectSel.Close()

	// 4) 再次点击创建任务：对话框关闭并新增一条待办任务。
	test.TapCanvas(w.Canvas(), centerOf(okBtn))
	if app.Host().ModalCount() != 0 {
		t.Fatalf("合法提交后对话框应关闭，剩余 %d 个", app.Host().ModalCount())
	}
	if len(app.tasks) != before+1 {
		t.Fatalf("提交后应新增 1 条任务，任务数 %d -> %d", before, len(app.tasks))
	}
	created := app.tasks[0]
	if created.Title != "验收测试任务" {
		t.Fatalf("新增任务名称应为「验收测试任务」，实际 %q", created.Title)
	}
	if created.Project != app.projects[0] {
		t.Fatalf("新增任务默认所属项目应为 %q，实际 %q", app.projects[0], created.Project)
	}
	if created.Status != StatusTodo {
		t.Fatalf("新增任务状态应为待办，实际 %q", created.Status)
	}
}

// 遮罩应吞掉落在侧栏/页面上的点击：关闭对话框但不应触发下层导航。
func TestModalScrimBlocksUnderlyingClick(t *testing.T) {
	app := New(fyneTheme.VariantLight)
	w := test.NewWindow(app.Root())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))

	app.OpenNewTask()
	_ = w.Canvas().Capture()
	if app.Host().ModalCount() != 1 {
		t.Fatal("OpenNewTask 应打开对话框")
	}
	// 侧栏「成员」区域；若遮罩未拦截，会命中侧栏并切页。
	test.TapCanvas(w.Canvas(), fyne.NewPos(80, 200))
	if app.Host().ModalCount() != 0 {
		t.Fatalf("点击遮罩应关闭对话框，剩余 %d 个", app.Host().ModalCount())
	}
	if app.Active() != "kanban" {
		t.Fatalf("遮罩点击不应穿透到侧栏导航，当前页 %q", app.Active())
	}
}
