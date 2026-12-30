package fyneui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestDatePickerConfigOpenPickAndClose(t *testing.T) {
	initial := time.Date(2026, 12, 30, 0, 0, 0, 0, time.Local)
	var picked time.Time
	dp := NewDatePicker(DatePickerConfig{Value: initial, OnChanged: func(v time.Time) { picked = v }})
	if dp.Date().Year() != 2026 || dp.Date().Month() != time.December || dp.Date().Day() != 30 {
		t.Fatalf("初始日期不符：%v", dp.Date())
	}
	w := test.NewWindow(container.NewVBox(dp))
	w.Resize(fyne.NewSize(600, 500))
	defer w.Close()
	_ = w.Canvas().Capture()

	dp.Open()
	if !dp.PopupOpen() || dp.panel == nil {
		t.Fatal("Open 后弹层应打开")
	}
	_ = w.Canvas().Capture()
	panel := dp.panel
	// 面板当前月应为 2026 年 12 月，找到 18 日所在格并点击
	target := -1
	for i, d := range panel.days {
		if d.inMonth && d.date.Day() == 18 {
			target = i
			break
		}
	}
	if target < 0 || target >= len(panel.render.cellRects) {
		t.Fatalf("未找到 18 日日期格，target=%d", target)
	}
	cr := panel.render.cellRects[target]
	panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(cr.x+cr.w/2, cr.y+cr.h/2)})
	if dp.Date().Day() != 18 || dp.Date().Month() != time.December {
		t.Fatalf("点击日期后应选中 12-18，实际 %v", dp.Date())
	}
	if picked.Day() != 18 {
		t.Fatalf("OnChanged 应收到选中日期，实际 %v", picked)
	}
	if dp.PopupOpen() {
		t.Fatal("选中日期后弹层应关闭")
	}

	// 月份切换与今天高亮
	dp.Open()
	_ = w.Canvas().Capture()
	panel = dp.panel
	viewBefore := panel.view
	next := panel.render.nextRect
	panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(next.x+next.w/2, next.y+next.h/2)})
	if !panel.view.Equal(viewBefore.AddDate(0, 1, 0)) {
		t.Fatalf("点击下一月后 view 应加一个月，实际 %v", panel.view)
	}
	prev := panel.render.prevRect
	panel.Tapped(&fyne.PointEvent{Position: fyne.NewPos(prev.x+prev.w/2, prev.y+prev.h/2)})
	if !panel.view.Equal(viewBefore) {
		t.Fatalf("点击上一月后 view 应回到原月，实际 %v", panel.view)
	}
	dp.Close()
	if dp.PopupOpen() {
		t.Fatal("Close 后弹层应关闭")
	}

	// 禁用状态不可打开
	disabled := NewDatePicker(DatePickerConfig{Disabled: true})
	disabled.Open()
	if disabled.PopupOpen() {
		t.Fatal("禁用日期选择器不应打开弹层")
	}
	disabled.Tapped(nil)
	if disabled.PopupOpen() {
		t.Fatal("禁用日期选择器点击不应打开弹层")
	}
	dp.SetDate(time.Time{})
	if !dp.Date().IsZero() {
		t.Fatal("SetDate 零值应清空")
	}
}

func TestTimePickerOpenSelectCommit(t *testing.T) {
	base := time.Date(2026, 12, 30, 10, 30, 0, 0, time.Local)
	var got time.Time
	tp := NewTimePicker(TimePickerConfig{Value: base, MinuteStep: 15, OnChanged: func(v time.Time) { got = v }})
	w := test.NewWindow(container.NewVBox(tp))
	w.Resize(fyne.NewSize(600, 400))
	defer w.Close()
	_ = w.Canvas().Capture()

	tp.Open()
	if !tp.PopupOpen() || tp.panel == nil {
		t.Fatal("Open 后时间弹层应打开")
	}
	_ = w.Canvas().Capture()
	panel := tp.panel
	// 分钟步长 15，应只有 4 个分钟格
	if len(panel.cellsM) != 4 {
		t.Fatalf("MinuteStep=15 应有 4 个分钟格，实际 %d", len(panel.cellsM))
	}
	if len(panel.cellsH) != 24 {
		t.Fatalf("应有 24 个小时格，实际 %d", len(panel.cellsH))
	}
	panel.setHour(9)
	panel.setMinute(45)
	// 尚未确认，不应提交
	if !tp.Time().Equal(base) {
		t.Fatal("未点击确定前不应修改 TimePicker 值")
	}
	test.Tap(panel.btnOK)
	if got.Hour() != 9 || got.Minute() != 45 {
		t.Fatalf("确定后应提交 09:45，实际 %v", got)
	}
	if tp.PopupOpen() {
		t.Fatal("确定后弹层应关闭")
	}
	if tp.Time().Hour() != 9 || tp.Time().Minute() != 45 || tp.Time().Day() != 30 {
		t.Fatalf("Time 应保留日期并更新时分，实际 %v", tp.Time())
	}

	// 此刻按钮会立即提交当前时间
	tp.Open()
	_ = w.Canvas().Capture()
	panel = tp.panel
	test.Tap(panel.btnNow)
	if tp.PopupOpen() {
		t.Fatal("点击此刻后弹层应关闭")
	}
	if tp.Time().IsZero() || got.IsZero() {
		t.Fatal("点击此刻应设置时间并触发回调")
	}
}

func TestTreeExpandSelectAndCheckCascade(t *testing.T) {
	var selected []string
	var lastCheck []string
	tr := NewTree(TreeConfig{
		Checkable:        true,
		DefaultExpandAll: true,
		Nodes: []TreeNode{
			{Key: "a", Title: "A", Children: []TreeNode{
				{Key: "a1", Title: "A1"},
				{Key: "a2", Title: "A2", Children: []TreeNode{{Key: "a2x", Title: "A2X"}}},
			}},
			{Key: "b", Title: "B", Disabled: true},
		},
		OnSelect: func(k string) { selected = append(selected, k) },
		OnCheck:  func(keys []string) { lastCheck = append([]string(nil), keys...) },
	})
	if got := tr.visibleRows(); len(got) != 5 {
		t.Fatalf("全部展开应有 5 行，实际 %d", len(got))
	}
	tr.Resize(fyne.NewSize(320, 200))
	_ = tr.CreateRenderer().(*treeRenderer).Objects()
	tr.render.Layout(fyne.NewSize(320, 200))
	// 点击 A 行文本区域选中
	tr.Tapped(&fyne.PointEvent{Position: fyne.NewPos(180, treeRowH/2)})
	if tr.Selected() != "a" || len(selected) != 1 || selected[0] != "a" {
		t.Fatalf("点击 A 行应选中 a 并触发 OnSelect，selected=%q calls=%v", tr.Selected(), selected)
	}
	// 点击 a 的展开箭头折叠
	row0 := tr.render.rects[0]
	tr.Tapped(&fyne.PointEvent{Position: fyne.NewPos(row0.toggle.x+row0.toggle.w/2, row0.toggle.y+row0.toggle.h/2)})
	if got := tr.visibleRows(); len(got) != 2 {
		t.Fatalf("折叠 A 后应只剩 2 行，实际 %d", len(got))
	}
	tr.CollapseAll()
	if got := tr.visibleRows(); len(got) != 2 {
		t.Fatalf("CollapseAll 后应只有根节点 2 行，实际 %d", len(got))
	}
	tr.ExpandAll()
	if got := tr.visibleRows(); len(got) != 5 {
		t.Fatalf("ExpandAll 后应恢复 5 行，实际 %d", len(got))
	}
	// 勾选 a 应级联勾选全部子节点
	tr.Refresh()
	tr.render.Layout(fyne.NewSize(320, 200))
	rowA := tr.render.rects[0]
	tr.Tapped(&fyne.PointEvent{Position: fyne.NewPos(rowA.check.x+rowA.check.w/2, rowA.check.y+rowA.check.h/2)})
	gotKeys := tr.CheckedKeys()
	if len(gotKeys) != 4 {
		t.Fatalf("勾选 A 应级联勾选 4 个节点，实际 %v", gotKeys)
	}
	if len(lastCheck) != 4 {
		t.Fatalf("OnCheck 应收到级联结果，实际 %v", lastCheck)
	}
	// 再次勾选 a 取消全部
	tr.Refresh()
	tr.render.Layout(fyne.NewSize(320, 200))
	rowA = tr.render.rects[0]
	tr.Tapped(&fyne.PointEvent{Position: fyne.NewPos(rowA.check.x+rowA.check.w/2, rowA.check.y+rowA.check.h/2)})
	if got := tr.CheckedKeys(); len(got) != 0 {
		t.Fatalf("取消勾选 A 应清空子节点，实际 %v", got)
	}
	// 禁用节点不可选中 / 勾选
	tr.SetSelected("a")
	rowB := tr.render.rects[len(tr.render.rects)-1]
	tr.Tapped(&fyne.PointEvent{Position: fyne.NewPos(180, rowB.row.y+rowB.row.h/2)})
	if tr.Selected() != "a" {
		t.Fatalf("禁用节点点击不应改变选中，实际 %q", tr.Selected())
	}
	tr.SetCheckedKeys("a1")
	if got := tr.CheckedKeys(); len(got) != 1 || got[0] != "a1" {
		t.Fatalf("SetCheckedKeys 应只勾选 a1，实际 %v", got)
	}
	// 悬停手型
	tr.hover = 0
	if tr.Cursor() != desktop.PointerCursor {
		t.Fatal("悬停可用节点应显示手型光标")
	}
	tr.MouseOut()
}

func TestDrawerOpenCloseCallbacks(t *testing.T) {
	host := NewOverlayHost(widget.NewLabel("页面内容"))
	w := test.NewWindow(host)
	w.Resize(fyne.NewSize(800, 600))
	defer w.Close()

	closed := 0
	d := host.ShowDrawer(DrawerConfig{
		Title:   "任务详情",
		Content: widget.NewLabel("抽屉正文"),
		Footer:  widget.NewLabel("底部操作"),
		Width:   360,
		OnClose: func() { closed++ },
	})
	if host.DrawerCount() != 1 {
		t.Fatalf("打开抽屉后数量应为 1，实际 %d", host.DrawerCount())
	}
	_ = w.Canvas().Capture()
	layer := d.layer
	if layer == nil || layer.panel == nil || layer.panel.close == nil {
		t.Fatal("抽屉应创建面板与关闭按钮")
	}
	if layer.panel.footer == nil || layer.panel.cfg.Placement != "right" {
		t.Fatal("抽屉应保留 Footer 与默认右侧停靠")
	}
	// 面板自身点击不关闭
	layer.panel.Tapped(nil)
	if host.DrawerCount() != 1 {
		t.Fatal("点击面板内部不应关闭抽屉")
	}
	// 点击关闭按钮
	test.Tap(layer.panel.close)
	if host.DrawerCount() != 0 || closed != 1 {
		t.Fatalf("关闭按钮应关闭抽屉并触发 OnClose，count=%d closed=%d", host.DrawerCount(), closed)
	}
	// 点击遮罩关闭
	d2 := host.ShowDrawer(DrawerConfig{Title: "左侧", Placement: "left", HideClose: true, OnClose: func() { closed++ }})
	_ = w.Canvas().Capture()
	if d2.layer.panel.close != nil {
		t.Fatal("HideClose 时不应创建关闭按钮")
	}
	d2.layer.Tapped(nil)
	if host.DrawerCount() != 0 || closed != 2 {
		t.Fatalf("遮罩点击应关闭抽屉并触发 OnClose，count=%d closed=%d", host.DrawerCount(), closed)
	}
	// CloseDrawers 批量关闭
	host.ShowDrawer(DrawerConfig{Title: "A"})
	host.ShowDrawer(DrawerConfig{Title: "B"})
	if host.DrawerCount() != 2 {
		t.Fatal("应同时打开两个抽屉")
	}
	host.CloseDrawers()
	if host.DrawerCount() != 0 {
		t.Fatalf("CloseDrawers 后应清空，实际 %d", host.DrawerCount())
	}
	// 代码 Close 不重复触发
	cnt := 0
	d3 := host.ShowDrawer(DrawerConfig{Title: "C", OnClose: func() { cnt++ }})
	d3.Close()
	d3.Close()
	if cnt != 1 {
		t.Fatalf("重复 Close 只应触发一次 OnClose，实际 %d", cnt)
	}
}

func TestPopoverAndPopconfirm(t *testing.T) {
	anchor := NewButton(ButtonConfig{Text: "锚点按钮", Type: ButtonDefault})
	host := NewOverlayHost(container.NewCenter(anchor))
	w := test.NewWindow(host)
	w.Resize(fyne.NewSize(800, 600))
	defer w.Close()
	_ = w.Canvas().Capture()

	closed := 0
	p := host.ShowPopover(PopoverConfig{
		Anchor:    anchor,
		Content:   widget.NewLabel("气泡内容"),
		Placement: "bottom",
		Width:     220,
		OnClose:   func() { closed++ },
	})
	if host.PopoverCount() != 1 || !p.PopupOpen() {
		t.Fatal("打开后应有一个气泡且处于显示状态")
	}
	_ = w.Canvas().Capture()
	if p.layer == nil || p.layer.card == nil {
		t.Fatal("气泡应创建卡片")
	}
	if p.layer.card.MinSize().Width < 220 {
		t.Fatalf("气泡应遵守最小宽度，实际 %v", p.layer.card.MinSize().Width)
	}
	p.layer.Tapped(nil)
	if host.PopoverCount() != 0 || closed != 1 || p.PopupOpen() {
		t.Fatalf("点击外部应关闭气泡并触发 OnClose，count=%d closed=%d", host.PopoverCount(), closed)
	}

	// Popconfirm：确定触发 OnConfirm，不触发 OnCancel
	confirm, cancel := 0, 0
	pc := host.ShowPopconfirm(anchor, PopconfirmConfig{
		Title:       "归档项目",
		Description: "归档后只读。",
		OKText:      "归档",
		Danger:      true,
		OnConfirm:   func() { confirm++ },
		OnCancel:    func() { cancel++ },
	})
	if host.PopoverCount() != 1 {
		t.Fatal("Popconfirm 应复用气泡层")
	}
	_ = w.Canvas().Capture()
	btnOK, _ := popconfirmButtons(t, pc)
	test.Tap(btnOK)
	if confirm != 1 || cancel != 0 || host.PopoverCount() != 0 {
		t.Fatalf("确定应只触发 OnConfirm：confirm=%d cancel=%d count=%d", confirm, cancel, host.PopoverCount())
	}

	// 取消触发 OnCancel
	pc2 := host.ShowPopconfirm(anchor, PopconfirmConfig{
		Title: "确认", OnConfirm: func() { confirm++ }, OnCancel: func() { cancel++ },
	})
	_ = w.Canvas().Capture()
	_, cancelBtn := popconfirmButtons(t, pc2)
	test.Tap(cancelBtn)
	if confirm != 1 || cancel != 1 || host.PopoverCount() != 0 {
		t.Fatalf("取消应只触发 OnCancel：confirm=%d cancel=%d count=%d", confirm, cancel, host.PopoverCount())
	}

	// 外部点击触发 OnCancel
	host.ShowPopconfirm(anchor, PopconfirmConfig{Title: "确认", OnConfirm: func() { confirm++ }, OnCancel: func() { cancel++ }})
	_ = w.Canvas().Capture()
	host.ClosePopovers()
	if cancel != 2 || host.PopoverCount() != 0 {
		t.Fatalf("ClosePopovers 应触发 OnCancel 并清空：cancel=%d count=%d", cancel, host.PopoverCount())
	}
}

func popconfirmButtons(t *testing.T, pc *Popover) (*Button, *Button) {
	t.Helper()
	if pc == nil || pc.layer == nil || pc.layer.card == nil {
		t.Fatal("Popconfirm 尚未渲染")
	}
	var btns []*Button
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		switch v := o.(type) {
		case *Button:
			btns = append(btns, v)
		case *fyne.Container:
			for _, child := range v.Objects {
				walk(child)
			}
		}
	}
	walk(pc.layer.card.content)
	if len(btns) != 2 {
		t.Fatalf("Popconfirm 应包含取消/确定两个按钮，实际 %d", len(btns))
	}
	return btns[1], btns[0]
}

func TestResultRenderAllStatuses(t *testing.T) {
	for _, st := range []Status{StatusInfo, StatusSuccess, StatusWarning, StatusError} {
		extra := NewButton(ButtonConfig{Text: "查看详情", Type: ButtonPrimary})
		r := NewResult(ResultConfig{
			Status:   st,
			Title:    "提交成功",
			SubTitle: "这是一段较长的结果说明，用于验证自动换行与居中布局是否正常工作，长度需要足够触发折行。",
			Extra:    extra,
			Children: widget.NewLabel("附加内容"),
		})
		ms := r.MinSize()
		if ms.Width != 480 || ms.Height <= 72 {
			t.Fatalf("Result 最小尺寸异常：%v", ms)
		}
		w := test.NewWindow(container.NewVBox(r))
		w.Resize(fyne.NewSize(640, 460))
		_ = w.Canvas().Capture()
		r.Resize(fyne.NewSize(640, ms.Height))
		_ = w.Canvas().Capture()
		if r.render == nil || len(r.render.subLines) == 0 {
			t.Fatalf("状态 %d 应创建渲染器与副标题行", st)
		}
		w.Close()
	}
}

func TestTimelineLayoutAndWrap(t *testing.T) {
	tl := NewTimeline(TimelineConfig{Items: []TimelineItem{
		{Title: "需求确认", Time: "2026-12-20", Status: StatusSuccess, Description: "确认范围与验收标准。"},
		{Title: "开发联调", Time: "2026-12-28", Status: StatusInfo, Description: "MES 网关正在联调，订单接口超时重试策略待验证，描述需要足够长以触发自动换行。"},
		{Title: "验收上线", Status: StatusWarning},
	}})
	w := test.NewWindow(container.NewVBox(tl))
	w.Resize(fyne.NewSize(720, 420))
	defer w.Close()
	_ = w.Canvas().Capture()
	if ms := tl.MinSize(); ms.Width != 520 || ms.Height <= 80 {
		t.Fatalf("Timeline 最小尺寸异常：%v", ms)
	}
	tl.Resize(fyne.NewSize(360, tl.MinSize().Height))
	_ = w.Canvas().Capture()
	if tl.render == nil || len(tl.render.rows) != 3 {
		t.Fatalf("时间轴应有 3 行，实际 %d", len(tl.render.rows))
	}
	// 窄宽度下长描述应产生多行
	if len(tl.render.rows[1].desc) < 2 {
		t.Fatalf("窄宽度下描述应折行，实际 %d 行", len(tl.render.rows[1].desc))
	}
	empty := NewTimeline(TimelineConfig{})
	if ms := empty.MinSize(); ms.Height < 40 {
		t.Fatalf("空时间轴最小高度应兜底，实际 %v", ms)
	}
}

func TestListTapHoverAndDisabled(t *testing.T) {
	var tapped []int
	itemTap := 0
	list := NewList(ListConfig{
		Bordered: true,
		Items: []ListItem{
			{Avatar: "林", Title: "林工", Description: "项目经理 · 负责 MES 二期实施与验收", Meta: "10 分钟前",
				Extra:    NewTag(TagConfig{Text: "进行中", Preset: PresetBlue}),
				OnTapped: func() { itemTap++ }},
			{Avatar: "陈", Title: "陈工", Description: "实施顾问"},
			{Avatar: "赵", Title: "赵工（已停用）", Description: "归档成员", Disabled: true},
		},
		OnItemTapped: func(index int, item ListItem) { tapped = append(tapped, index) },
	})
	w := test.NewWindow(container.NewVBox(list))
	w.Resize(fyne.NewSize(640, 420))
	defer w.Close()
	_ = w.Canvas().Capture()
	if list.render == nil || len(list.render.rows) != 3 {
		t.Fatalf("列表应有 3 行，实际 %d", len(list.render.rows))
	}
	if ms := list.MinSize(); ms.Width != 520 || ms.Height < 160 {
		t.Fatalf("List 最小尺寸异常：%v", ms)
	}
	rows := list.render.rows
	// 点击第一行
	list.Tapped(&fyne.PointEvent{Position: fyne.NewPos(60, rows[0].y+rows[0].h/2)})
	if itemTap != 1 || len(tapped) != 1 || tapped[0] != 0 {
		t.Fatalf("点击第一行应触发项回调与 OnItemTapped：itemTap=%d tapped=%v", itemTap, tapped)
	}
	// 点击禁用行不触发
	list.Tapped(&fyne.PointEvent{Position: fyne.NewPos(60, rows[2].y+rows[2].h/2)})
	if len(tapped) != 1 {
		t.Fatalf("禁用行不应触发点击，实际 %v", tapped)
	}
	// 悬停第二行与光标
	list.MouseMoved(&desktop.MouseEvent{Position: fyne.NewPos(60, rows[1].y+rows[1].h/2)})
	if list.hoverIndex != 1 || list.Cursor() != desktop.PointerCursor {
		t.Fatalf("悬停第二行应高亮并显示手型，hover=%d", list.hoverIndex)
	}
	list.MouseMoved(&desktop.MouseEvent{Position: fyne.NewPos(60, rows[2].y+rows[2].h/2)})
	if list.hoverIndex != -1 {
		t.Fatalf("悬停禁用行应取消高亮，实际 %d", list.hoverIndex)
	}
	list.MouseOut()
	// 空列表
	empty := NewList(ListConfig{})
	if ms := empty.MinSize(); ms.Width != 520 || ms.Height < 8 {
		t.Fatalf("空列表最小尺寸异常：%v", ms)
	}
}

func TestUploadFileManagement(t *testing.T) {
	var changed [][]UploadFile
	u := NewUpload(UploadConfig{
		MaxCount:  2,
		MaxSizeMB: 1,
		OnChanged: func(files []UploadFile) { changed = append(changed, files) },
	})
	w := test.NewWindow(container.NewVBox(u))
	w.Resize(fyne.NewSize(640, 320))
	defer w.Close()
	_ = w.Canvas().Capture()
	if ms := u.MinSize(); ms.Width != 520 || ms.Height != 112 {
		t.Fatalf("空 Upload 最小尺寸应为 520x112，实际 %v", ms)
	}
	if !u.AddFile("a.txt", 512) {
		t.Fatal("添加第一个文件应成功")
	}
	if !u.AddFile("b.txt", 2*1024*1024) {
		t.Fatal("添加超限文件应保留为失败项")
	}
	files := u.Files()
	if len(files) != 2 {
		t.Fatalf("应有 2 个文件，实际 %d", len(files))
	}
	if files[1].Status != UploadError || files[1].Error == "" {
		t.Fatalf("超过 MaxSizeMB 的文件应标记为失败：%+v", files[1])
	}
	if u.AddFile("c.txt", 10) {
		t.Fatal("超过 MaxCount 应返回 false")
	}
	if len(changed) != 2 {
		t.Fatalf("两次成功添加应各触发一次 OnChanged，实际 %d", len(changed))
	}
	// 复制语义
	files[0].Name = "改名"
	if u.Files()[0].Name != "a.txt" {
		t.Fatal("Files 应返回副本")
	}
	// 进度更新
	u.SetProgress(0, 50)
	if f := u.Files()[0]; f.Status != UploadUploading || f.Percent != 50 {
		t.Fatalf("SetProgress 应更新为上传中，实际 %+v", f)
	}
	u.SetProgress(0, 100)
	if f := u.Files()[0]; f.Status != UploadDone || f.Percent != 100 {
		t.Fatalf("SetProgress 到 100 应为已完成，实际 %+v", f)
	}
	_ = w.Canvas().Capture()
	if u.render == nil || len(u.render.rows) != 2 {
		t.Fatalf("Upload 渲染器应有 2 行，实际 %d", len(u.render.rows))
	}
	// Remove 触发 OnChanged
	u.Remove(1)
	if len(u.Files()) != 1 || len(changed) != 3 {
		t.Fatalf("Remove 后文件数或回调数不符：files=%d changed=%d", len(u.Files()), len(changed))
	}
	// Clear 触发 OnChanged
	u.Clear()
	if len(u.Files()) != 0 || len(changed) != 4 {
		t.Fatalf("Clear 后应为空且触发回调：changed=%d", len(changed))
	}
	// 超限标记（MaxCount=0 时仍允许添加）
	u2 := NewUpload(UploadConfig{MaxSizeMB: 1})
	if !u2.AddFile("big.bin", 2*1024*1024) {
		t.Fatal("无数量限制时应添加超限文件为失败项")
	}
	if u2.Files()[0].Status != UploadError {
		t.Fatalf("应标记失败：%+v", u2.Files()[0])
	}
	// SetFiles 替换
	u2.SetFiles([]UploadFile{{Name: "x.pdf", Status: UploadDone, Percent: 100}})
	if len(u2.Files()) != 1 || u2.Files()[0].Name != "x.pdf" {
		t.Fatalf("SetFiles 应替换列表：%+v", u2.Files())
	}
}
