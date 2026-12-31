package fyneui

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func fakeTask(id int, name string, status TaskStatus, started time.Time) *Task {
	t := &Task{
		runner:    NewTaskRunner(TaskRunnerConfig{}),
		id:        id,
		cfg:       TaskConfig{Name: name, Command: "powershell.exe", Args: []string{"-NoProfile", "script.ps1"}},
		buf:       newLogBuf(1000),
		done:      make(chan struct{}),
		cancel:    make(chan struct{}),
		status:    status,
		startedAt: started,
		exitCode:  -1,
	}
	if status.IsTerminal() {
		t.endedAt = started.Add(1500 * time.Millisecond)
	}
	return t
}

func newPanelInWindow(t *testing.T, cfg TaskPanelConfig) (*TaskPanel, fyne.Window) {
	t.Helper()
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	p := NewTaskPanel(cfg)
	win := test.NewWindow(p)
	win.Resize(fyne.NewSize(640, 320))
	_ = win.Canvas().Capture()
	return p, win
}

func TestTaskPanelEmptyState(t *testing.T) {
	p, win := newPanelInWindow(t, TaskPanelConfig{})
	defer win.Close()
	r := p.render
	if r == nil {
		t.Fatal("renderer 未创建")
	}
	if !r.empty.Visible() {
		t.Fatal("无任务时应显示空态")
	}
	if r.empty.cfg.Text != "暂无任务" {
		t.Fatalf("空态文案 %q，期望 暂无任务", r.empty.cfg.Text)
	}
	if len(r.rows) != 0 || p.Selected() != nil {
		t.Fatal("空面板不应有行或选中项")
	}

	p2, win2 := newPanelInWindow(t, TaskPanelConfig{EmptyText: "还没有后台任务"})
	defer win2.Close()
	if p2.render.empty.cfg.Text != "还没有后台任务" {
		t.Fatalf("自定义空态文案 %q", p2.render.empty.cfg.Text)
	}
}

func TestTaskPanelRowsStatesAndButtons(t *testing.T) {
	now := time.Date(2026, 12, 31, 10, 30, 5, 0, time.Local)
	pending := fakeTask(1, "等待任务", TaskPending, time.Time{})
	running := fakeTask(2, "运行任务", TaskRunning, now)
	ok := fakeTask(3, "成功任务", TaskSucceeded, now)
	failed := fakeTask(4, "失败任务", TaskFailed, now)
	canceled := fakeTask(5, "取消任务", TaskCanceled, now)
	p, win := newPanelInWindow(t, TaskPanelConfig{})
	defer win.Close()
	p.SetTasks([]*Task{pending, running, ok, failed, canceled})
	r := p.render
	if len(r.rows) != 5 {
		t.Fatalf("行数 %d，期望 5", len(r.rows))
	}
	if r.empty.Visible() {
		t.Fatal("有任务后应隐藏空态")
	}
	tok := uikit.TokenLight()
	cases := []struct {
		row      *taskRow
		wantText string
		wantFg   interface{ RGBA() (r, g, b, a uint32) }
		stop     bool
		retry    bool
	}{
		{r.rows[0], "等待中", tok.Text3, true, false},
		{r.rows[1], "运行中", tok.Accent, true, false},
		{r.rows[2], "成功", nil, false, false},
		{r.rows[3], "失败", tok.Error, false, true},
		{r.rows[4], "已取消", tok.Text3, false, true},
	}
	_, successSoft, _, _ := statusColors(tok, StatusSuccess)
	_, errorSoft, _, _ := statusColors(tok, StatusError)
	wantSoft := []interface{ RGBA() (r, g, b, a uint32) }{tok.Track, tok.AccentSoft, successSoft, errorSoft, tok.Track}
	for i, c := range cases {
		row := c.row
		_ = test.WidgetRenderer(row)
		if row.badgeTxt.Text != c.wantText {
			t.Fatalf("第 %d 行徽标文案 %q，期望 %q", i, row.badgeTxt.Text, c.wantText)
		}
		if c.wantFg != nil && row.badgeTxt.Color != c.wantFg {
			t.Fatalf("第 %d 行徽标前景色 %v，期望 %v", i, row.badgeTxt.Color, c.wantFg)
		}
		if row.badgeBg.FillColor != wantSoft[i] {
			t.Fatalf("第 %d 行徽标底色 %v，期望 %v", i, row.badgeBg.FillColor, wantSoft[i])
		}
		if row.stopBtn.Visible() != c.stop {
			t.Fatalf("第 %d 行停止按钮可见性 %v，期望 %v", i, row.stopBtn.Visible(), c.stop)
		}
		if row.retryBtn.Visible() != c.retry {
			t.Fatalf("第 %d 行重试按钮可见性 %v，期望 %v", i, row.retryBtn.Visible(), c.retry)
		}
		if row.name.Color != tok.Text || row.cmd.Color != tok.Text3 || row.start.Color != tok.Text3 || row.dur.Color != tok.Text3 {
			t.Fatalf("第 %d 行文字颜色应取令牌 Text/Text3", i)
		}
	}
	// 开始时间与耗时文本
	if r.rows[0].start.Text != "—" || r.rows[0].dur.Text != "—" {
		t.Fatalf("等待中任务时间/耗时应为 —：%q / %q", r.rows[0].start.Text, r.rows[0].dur.Text)
	}
	if r.rows[2].start.Text != "10:30:05" || r.rows[2].dur.Text != "1.5s" {
		t.Fatalf("成功任务时间/耗时 %q / %q，期望 10:30:05 / 1.5s", r.rows[2].start.Text, r.rows[2].dur.Text)
	}
}

func TestTaskPanelSelectionAndCallbacks(t *testing.T) {
	var selected *Task
	var stopped, retried *Task
	running := fakeTask(1, "运行任务", TaskRunning, time.Now())
	failed := fakeTask(2, "失败任务", TaskFailed, time.Now())
	p, win := newPanelInWindow(t, TaskPanelConfig{
		OnSelect: func(task *Task) { selected = task },
		OnStop:   func(task *Task) { stopped = task },
		OnRetry:  func(task *Task) { retried = task },
	})
	defer win.Close()
	p.SetTasks([]*Task{running, failed})
	row0 := p.render.rows[0]
	_ = test.WidgetRenderer(row0)

	// 点击行选中
	row0.Tapped(&fyne.PointEvent{})
	if p.Selected() != running || selected != running {
		t.Fatalf("点击行后选中应为 running，实际 %v / %v", p.Selected(), selected)
	}
	curRow0 := p.render.rows[0]
	_ = test.WidgetRenderer(curRow0)
	if curRow0.bg.FillColor != uikit.TokenLight().AccentSoft {
		t.Fatalf("选中行背景应为 AccentSoft，实际 %v", curRow0.bg.FillColor)
	}
	// 切换选中到失败任务
	failedRow := p.render.rows[1]
	_ = test.WidgetRenderer(failedRow)
	failedRow.Tapped(&fyne.PointEvent{})
	if p.Selected() != failed || selected != failed {
		t.Fatal("切换选中失败")
	}
	curRow0 = p.render.rows[0]
	curFailedRow := p.render.rows[1]
	_ = test.WidgetRenderer(curRow0)
	_ = test.WidgetRenderer(curFailedRow)
	if curRow0.bg.FillColor == uikit.TokenLight().AccentSoft {
		t.Fatal("旧选中行应取消高亮")
	}
	if curFailedRow.bg.FillColor != uikit.TokenLight().AccentSoft {
		t.Fatalf("新选中行应高亮，实际 %v", curFailedRow.bg.FillColor)
	}
	row0 = curRow0
	failedRow = curFailedRow
	// 按钮回调
	_ = test.WidgetRenderer(row0.stopBtn)
	row0.stopBtn.Tapped(&fyne.PointEvent{})
	if stopped != running {
		t.Fatalf("停止按钮应回调 OnStop(running)，实际 %v", stopped)
	}
	_ = test.WidgetRenderer(failedRow.retryBtn)
	failedRow.retryBtn.Tapped(&fyne.PointEvent{})
	if retried != failed {
		t.Fatalf("重试按钮应回调 OnRetry(failed)，实际 %v", retried)
	}
}

func TestTaskPanelRefreshTaskAndDurationTickerUpdate(t *testing.T) {
	running := fakeTask(1, "长任务", TaskRunning, time.Now().Add(-2*time.Second))
	p, win := newPanelInWindow(t, TaskPanelConfig{})
	defer win.Close()
	p.SetTasks([]*Task{running})
	row := p.render.rows[0]
	_ = test.WidgetRenderer(row)
	if !row.stopBtn.Visible() || row.retryBtn.Visible() {
		t.Fatal("运行中行应显示停止、隐藏重试")
	}
	// 每秒刷新逻辑：把开始时间改到过去 3.2 秒后触发一次面板刷新（ticker 走的就是 owner.Refresh）
	running.mu.Lock()
	running.startedAt = time.Now().Add(-3200 * time.Millisecond)
	running.mu.Unlock()
	p.Refresh()
	if row.dur.Text != "3.2s" {
		t.Fatalf("刷新耗时文本 %q，期望 3.2s", row.dur.Text)
	}
	// 任务失败后 RefreshTask 更新徽标与按钮
	running.mu.Lock()
	running.status = TaskFailed
	running.endedAt = time.Now()
	running.mu.Unlock()
	p.RefreshTask(running)
	if row.badgeTxt.Text != "失败" {
		t.Fatalf("RefreshTask 后徽标文案 %q，期望 失败", row.badgeTxt.Text)
	}
	if row.stopBtn.Visible() || !row.retryBtn.Visible() {
		t.Fatal("失败行应隐藏停止、显示重试")
	}
	// 重新 SetTasks 移除选中项时应清空选中
	p.Select(running)
	if p.Selected() != running {
		t.Fatal("Select 应设置选中项")
	}
	p.SetTasks(nil)
	if p.Selected() != nil {
		t.Fatal("任务被移除后应清空选中项")
	}
	if !p.render.empty.Visible() {
		t.Fatal("清空任务后应显示空态")
	}
	if len(p.render.rows) != 0 {
		t.Fatal("清空任务后不应保留行")
	}
}

func TestTaskPanelRowLayoutAndDefaults(t *testing.T) {
	task := fakeTask(1, "布局任务", TaskFailed, time.Date(2026, 12, 31, 9, 0, 0, 0, time.Local))
	p, win := newPanelInWindow(t, TaskPanelConfig{})
	defer win.Close()
	p.SetTasks([]*Task{task})
	row := p.render.rows[0]
	renderer := test.WidgetRenderer(row).(*taskRowRenderer)
	if renderer.MinSize().Height != taskRowHeight || taskRowHeight != 56 {
		t.Fatalf("行高 %v，期望 56", renderer.MinSize().Height)
	}
	renderer.Layout(fyne.NewSize(640, taskRowHeight))

	// 徽标尺寸与左侧位置
	if row.badgeBg.Position().X != uikit.Spacing3 || row.badgeBg.Size().Width != taskBadgeWidth {
		t.Fatalf("徽标位置/宽度错误: x=%v w=%v", row.badgeBg.Position().X, row.badgeBg.Size().Width)
	}
	if row.badgeBg.Size().Height != 22 || row.badgeBg.CornerRadius != uikit.RadiusSM {
		t.Fatalf("徽标高度/圆角错误: %v / %v", row.badgeBg.Size().Height, row.badgeBg.CornerRadius)
	}
	// 名称/命令行在徽标右侧
	wantLeft := uikit.Spacing3 + taskBadgeWidth + uikit.Spacing3
	if row.name.Position().X != wantLeft || row.cmd.Position().X != wantLeft {
		t.Fatalf("名称/命令行起点错误: %v / %v，期望 %v", row.name.Position().X, row.cmd.Position().X, wantLeft)
	}
	if row.name.Size().Height <= 0 || row.name.Size().Width <= 0 {
		t.Fatalf("名称布局尺寸非法: %v", row.name.Size())
	}
	if row.cmd.Text != "powershell.exe -NoProfile script.ps1" {
		t.Fatalf("命令行文本 %q", row.cmd.Text)
	}
	// 重试按钮可见并位于右侧内边距 12 处
	if !row.retryBtn.Visible() {
		t.Fatal("失败行应显示重试按钮")
	}
	right := row.retryBtn.Position().X + row.retryBtn.Size().Width
	if right != 640-12 {
		t.Fatalf("重试按钮右边缘 %v，期望 628", right)
	}
	// 行高超过 320 窗口时滚动容器应能容纳
	p.SetTasks([]*Task{task, task, task, task, task, task})
	if p.render.box.MinSize().Height < 5*taskRowHeight {
		t.Fatalf("6 行内容高度 %v 过小", p.render.box.MinSize().Height)
	}
}

func TestTaskPanelNarrowRowLayout(t *testing.T) {
	task := fakeTask(1, "一个很长很长的任务名称用于验证窄面板中的截断显示", TaskRunning, time.Now())
	task.cfg = TaskConfig{
		Name:    "一个很长很长的任务名称用于验证窄面板中的截断显示",
		Command: "powershell.exe",
		Args:    []string{"-NoProfile", "-Command", "1..200 | ForEach-Object { 'info: step ' + $_ }"},
	}
	p, win := newPanelInWindow(t, TaskPanelConfig{})
	defer win.Close()
	p.SetTasks([]*Task{task})
	row := p.render.rows[0]
	renderer := test.WidgetRenderer(row).(*taskRowRenderer)
	renderer.Layout(fyne.NewSize(360, taskRowHeight))

	if row.start.Visible() || row.dur.Visible() {
		t.Fatal("窄面板（<420px）应隐藏起始时间与耗时列")
	}
	if row.name.Size().Width <= 0 {
		t.Fatalf("窄面板名称列宽应大于 0，实际 %v", row.name.Size().Width)
	}
	if row.stopBtn.Position().X+row.stopBtn.Size().Width != 360-12 {
		t.Fatalf("停止按钮右边缘 %v，期望 348", row.stopBtn.Position().X+row.stopBtn.Size().Width)
	}
	if strings.HasSuffix(row.name.Text, "…") == false {
		t.Fatalf("超长名称应截断并追加省略号，实际 %q", row.name.Text)
	}
	if measure(row.name.Text, uikit.FS13, true).Width > row.name.Size().Width+1 {
		t.Fatalf("名称截断后宽度 %v 超出列宽 %v", measure(row.name.Text, uikit.FS13, true).Width, row.name.Size().Width)
	}
	if measure(row.cmd.Text, uikit.FS12, false).Width > row.cmd.Size().Width+1 {
		t.Fatalf("命令行截断后宽度 %v 超出列宽 %v", measure(row.cmd.Text, uikit.FS12, false).Width, row.cmd.Size().Width)
	}

	// 宽面板恢复完整列
	renderer.Layout(fyne.NewSize(640, taskRowHeight))
	if !row.start.Visible() || !row.dur.Visible() {
		t.Fatal("宽面板应展示起始时间与耗时列")
	}
}

func TestTaskPanelDefaultActionButtons(t *testing.T) {
	// 未配置 OnStop/OnRetry 时按钮直接作用于 Task
	task := fakeTask(1, "默认动作", TaskPending, time.Now())
	task.runner = NewTaskRunner(TaskRunnerConfig{})
	p, win := newPanelInWindow(t, TaskPanelConfig{})
	defer win.Close()
	p.SetTasks([]*Task{task})
	row := p.render.rows[0]
	_ = test.WidgetRenderer(row.stopBtn)
	// Pending 任务点击停止会直接取消（终态 Canceled 且不 panic）
	row.stopBtn.Tapped(&fyne.PointEvent{})
	if task.Status() != TaskCanceled {
		t.Fatalf("默认停止动作后状态 %v，期望 Canceled", task.Status())
	}

	failed := fakeTask(2, "默认重试", TaskFailed, time.Now())
	failed.cfg = TaskConfig{Name: "默认重试", Command: "definitely-not-exist-retry-xyz"}
	runner := NewTaskRunner(TaskRunnerConfig{})
	failed.runner = runner
	p.SetTasks([]*Task{failed})
	retryRow := p.render.rows[0]
	_ = test.WidgetRenderer(retryRow.retryBtn)
	retryRow.retryBtn.Tapped(&fyne.PointEvent{})
	tasks := runner.Tasks()
	if len(tasks) != 1 || tasks[0] == failed {
		t.Fatalf("默认重试动作应向 runner 提交新任务，实际 %d 个", len(tasks))
	}
	if tasks[0].Config().Name != failed.Config().Name {
		t.Fatal("重试任务应沿用原配置")
	}
	// 重试提交的命令不存在，应快速失败结束
	waitTaskDone(t, tasks[0], 10*time.Second)
	if tasks[0].Status() != TaskFailed {
		t.Fatalf("默认重试任务状态 %v，期望 Failed", tasks[0].Status())
	}
}
