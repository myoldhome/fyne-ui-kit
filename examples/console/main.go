// Console 是「脚本控制台」示例：选择脚本、填参数与工作目录 → 运行 → 在任务列表中查看多个
// 后台任务状态 → 选中任务联动查看实时日志 → 结果区展示状态、退出码、耗时与输出行数。
//
// 运行（Windows 需要 CGO 与 MinGW-w64 gcc，Linux 需要 gcc 与 X11/Wayland 头文件）：
//
//	go run ./examples/console
package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// submitDebounce 限制连续点击「运行」：间隔小于该值的重复点击直接忽略，避免误触重复提交。
const submitDebounce = 350 * time.Millisecond

type scriptPreset struct {
	Key      string
	Label    string
	Name     string
	Command  string
	ArgsText string
}

// scriptPresets 返回内置演示脚本与「自定义命令」入口（按平台选择 PowerShell / sh）。
func scriptPresets() []scriptPreset {
	if runtime.GOOS == "windows" {
		return []scriptPreset{
			{
				Key:      "demo",
				Label:    "演示：持续输出",
				Name:     "演示：持续输出",
				Command:  "powershell.exe",
				ArgsText: `-NoProfile -Command "1..200 | ForEach-Object { if ($_ % 5 -eq 0) { [Console]::Error.WriteLine('warn: step ' + $_ + ' retry') } else { 'info: step ' + $_ + ' processed' }; Start-Sleep -Milliseconds 30 }"`,
			},
			{
				Key:      "mixed",
				Label:    "演示：告警与错误",
				Name:     "演示：告警与错误",
				Command:  "powershell.exe",
				ArgsText: `-NoProfile -Command "1..80 | ForEach-Object { if ($_ % 6 -eq 0) { [Console]::Error.WriteLine('error: request ' + $_ + ' failed with 503') } elseif ($_ % 3 -eq 0) { [Console]::Error.WriteLine('warn: retry ' + $_ + ' after 200ms') } else { 'info: task ' + $_ + ' done' }; Start-Sleep -Milliseconds 20 }"`,
			},
			{
				Key:      "long",
				Label:    "演示：长时间运行",
				Name:     "演示：长时间运行",
				Command:  "powershell.exe",
				ArgsText: `-NoProfile -Command "$i = 0; while ($true) { $i++; 'heartbeat ' + $i + ' ' + (Get-Date -Format 'HH:mm:ss'); Start-Sleep -Milliseconds 200 }"`,
			},
			{Key: "custom", Label: "自定义命令", Name: "", Command: "", ArgsText: ""},
		}
	}
	return []scriptPreset{
		{
			Key:      "demo",
			Label:    "演示：持续输出",
			Name:     "演示：持续输出",
			Command:  "sh",
			ArgsText: `-c "i=1; while [ $i -le 200 ]; do if [ $((i % 5)) -eq 0 ]; then echo 'warn: step '$i' retry' >&2; else echo 'info: step '$i' processed'; fi; sleep 0.03; i=$((i+1)); done"`,
		},
		{
			Key:      "mixed",
			Label:    "演示：告警与错误",
			Name:     "演示：告警与错误",
			Command:  "sh",
			ArgsText: `-c "i=1; while [ $i -le 80 ]; do if [ $((i % 6)) -eq 0 ]; then echo 'error: request '$i' failed with 503' >&2; elif [ $((i % 3)) -eq 0 ]; then echo 'warn: retry '$i' after 200ms' >&2; else echo 'info: task '$i' done'; fi; sleep 0.02; i=$((i+1)); done"`,
		},
		{
			Key:      "long",
			Label:    "演示：长时间运行",
			Name:     "演示：长时间运行",
			Command:  "sh",
			ArgsText: `-c "i=0; while true; do i=$((i+1)); echo 'heartbeat '$i' '$(date +%H:%M:%S); sleep 0.2; done"`,
		},
		{Key: "custom", Label: "自定义命令", Name: "", Command: "", ArgsText: ""},
	}
}

func findPreset(key string) (scriptPreset, bool) {
	for _, p := range scriptPresets() {
		if p.Key == key {
			return p, true
		}
	}
	return scriptPreset{}, false
}

type consoleApp struct {
	win fyne.Window

	runner      *fyneui.TaskRunner
	logView     *fyneui.LogView
	taskPanel   *fyneui.TaskPanel
	scriptSel   *fyneui.Select
	cmdInput    *fyneui.Input
	argsInput   *fyneui.Input
	dirInput    *fyneui.Input
	runBtn      *fyneui.Button
	stopAllBtn  *fyneui.Button
	levelSeg    *fyneui.Segmented
	searchBox   *fyneui.SearchBox
	followSw    *fyneui.Switch
	copyBtn     *fyneui.Button
	exportBtn   *fyneui.Button
	statusLabel *widget.Label
	resultHost  *fyne.Container

	mu         sync.Mutex
	lastSubmit time.Time
	root       fyne.CanvasObject

	pendingMu      sync.Mutex
	pendingTask    *fyneui.Task
	pendingLines   []fyneui.LogLine
	flushScheduled bool
}

func newConsoleApp() *consoleApp {
	c := &consoleApp{}
	c.build()
	return c
}

func (c *consoleApp) build() {
	c.logView = fyneui.NewLogView(fyneui.LogViewConfig{
		MaxLines:     100000,
		Follow:       true,
		EmptyText:    "暂无日志，点击「运行」启动脚本",
		OnLineTapped: func(_ fyneui.LogLine, _ int) {},
	})
	c.taskPanel = fyneui.NewTaskPanel(fyneui.TaskPanelConfig{
		EmptyText: "暂无任务",
		OnSelect:  func(task *fyneui.Task) { c.onTaskSelected(task) },
	})
	c.runner = fyneui.NewTaskRunner(fyneui.TaskRunnerConfig{
		MaxConcurrent: 4,
		MaxLines:      100000,
		OnStateChange: c.handleStateChange,
		OnLine:        c.handleLine,
		OnExit:        c.handleExit,
	})

	options := make([]fyneui.SelectOption, 0, 4)
	for _, p := range scriptPresets() {
		options = append(options, fyneui.SelectOption{Label: p.Label, Value: p.Key})
	}
	c.scriptSel = fyneui.NewSelect(fyneui.SelectConfig{
		Options:   options,
		Value:     "demo",
		OnChanged: c.applyPreset,
	})
	c.cmdInput = fyneui.NewInput(fyneui.InputConfig{Placeholder: "命令或脚本路径，例如 powershell.exe"})
	c.argsInput = fyneui.NewInput(fyneui.InputConfig{Placeholder: "命令行参数，支持引号包裹含空格的片段"})
	c.dirInput = fyneui.NewInput(fyneui.InputConfig{Placeholder: "工作目录，留空继承当前进程目录"})
	c.runBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "运行", Type: fyneui.ButtonPrimary, OnTapped: c.start})
	c.stopAllBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "停止全部", Danger: true, Disabled: true, OnTapped: c.stopAll})

	c.levelSeg = fyneui.NewSegmented(fyneui.SegmentedConfig{
		Options:  []string{"全部", "信息", "警告", "错误"},
		Selected: 0,
		OnChanged: func(i int) {
			switch i {
			case 1:
				c.logView.SetLevelFilter(fyneui.LogInfo)
			case 2:
				c.logView.SetLevelFilter(fyneui.LogWarn)
			case 3:
				c.logView.SetLevelFilter(fyneui.LogError)
			default:
				c.logView.SetLevelFilter()
			}
		},
	})
	c.searchBox = fyneui.NewSearchBox(fyneui.SearchBoxConfig{
		Placeholder: "搜索日志关键字",
		Width:       200,
		OnChanged:   func(s string) { c.logView.SetSearch(s) },
	})
	c.followSw = fyneui.NewSwitch(fyneui.SwitchConfig{Checked: true, OnChanged: func(v bool) {
		c.logView.SetFollow(v)
	}})
	c.copyBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "复制", OnTapped: c.copyLogs})
	c.exportBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "导出", OnTapped: c.exportLogs})
	c.statusLabel = widget.NewLabel("就绪")

	c.resultHost = container.NewVBox()
	c.setResultPlaceholder()

	header := container.NewVBox(
		fyneui.Row(uikit.Spacing3,
			fyneui.Title("脚本控制台", 2),
			fyneui.Text("选择脚本 → 填参数 → 运行 → 查看任务状态与实时日志", fyneui.TextSecondary),
		),
		fyneui.Space(uikit.Spacing2),
		fyneui.Divider(),
		fyneui.Space(uikit.Spacing3),
	)

	formContent := container.NewVBox(
		fyneui.HSpace(360), // 固定侧栏宽度
		fyneui.Text("脚本", fyneui.TextSecondary),
		c.scriptSel,
		fyneui.Text("命令", fyneui.TextSecondary),
		c.cmdInput,
		fyneui.Text("参数", fyneui.TextSecondary),
		c.argsInput,
		fyneui.Text("工作目录", fyneui.TextSecondary),
		c.dirInput,
		container.NewHBox(c.runBtn, c.stopAllBtn),
	)
	formCard := fyneui.NewCard(fyneui.CardConfig{Title: "任务配置", Content: formContent})
	taskCard := fyneui.NewCard(fyneui.CardConfig{Title: "任务列表", Content: c.taskPanel})
	sidebar := container.NewBorder(formCard, nil, nil, nil, taskCard)
	sidebarWrap := container.NewBorder(nil, nil, nil, fyneui.HSpace(uikit.Spacing3), sidebar)

	resultCard := fyneui.NewCard(fyneui.CardConfig{Title: "任务结果", Content: c.resultHost})
	logTools := container.NewHBox(
		c.levelSeg,
		c.searchBox,
		fyneui.Text("跟随", fyneui.TextSecondary),
		c.followSw,
		fyneui.HSpace(uikit.Spacing2),
		c.copyBtn,
		c.exportBtn,
	)
	logCard := fyneui.NewCard(fyneui.CardConfig{
		Title:   "实时日志",
		Content: container.NewBorder(logTools, nil, nil, nil, c.logView),
	})
	right := container.NewBorder(resultCard, container.NewPadded(c.statusLabel), nil, nil, logCard)
	content := container.NewBorder(nil, nil, sidebarWrap, nil, right)
	c.root = pad(container.NewBorder(header, nil, nil, nil, content), 16, 12, 16, 12)

	// 初始套用默认演示脚本。
	c.applyPreset("demo")
}

// pad 为对象添加左/上/右/下内边距。
func pad(obj fyne.CanvasObject, left, top, right, bottom float32) fyne.CanvasObject {
	return container.NewBorder(
		fyneui.Space(top),
		fyneui.Space(bottom),
		fyneui.HSpace(left),
		fyneui.HSpace(right),
		obj,
	)
}

// setWindow 注入宿主窗口（导出对话框需要）。
func (c *consoleApp) setWindow(w fyne.Window) { c.win = w }

func (c *consoleApp) setStatus(s string) {
	if c.statusLabel != nil {
		c.statusLabel.SetText(s)
	}
}

// applyPreset 套用下拉选择的脚本预设：填充命令与参数输入框；「自定义命令」保留用户当前输入。
func (c *consoleApp) applyPreset(key string) {
	p, ok := findPreset(key)
	if !ok {
		return
	}
	if key == "custom" {
		c.setStatus("自定义命令：直接编辑命令、参数与工作目录")
		return
	}
	c.cmdInput.SetText(p.Command)
	c.argsInput.SetText(p.ArgsText)
}

// start 读取表单并提交后台任务；间隔小于 submitDebounce 的重复点击会被忽略。
func (c *consoleApp) start() {
	now := time.Now()
	c.mu.Lock()
	if now.Sub(c.lastSubmit) < submitDebounce {
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()

	command := strings.TrimSpace(c.cmdInput.Text())
	if command == "" {
		c.setStatus("请输入要运行的命令")
		return
	}
	name := filepath.Base(command)
	key := c.scriptSel.Selected()
	if p, ok := findPreset(key); ok && key != "custom" && p.Name != "" {
		name = p.Name
	}
	cfg := fyneui.TaskConfig{
		Name:    name,
		Command: command,
		Args:    splitArgs(c.argsInput.Text()),
		Dir:     strings.TrimSpace(c.dirInput.Text()),
	}

	c.mu.Lock()
	c.lastSubmit = now
	c.mu.Unlock()

	task := c.runner.Run(cfg)
	c.taskPanel.SetTasks(c.runner.Tasks())
	c.taskPanel.Select(task)
	c.updateActionStates()
	c.setStatus(fmt.Sprintf("已提交任务 #%d，共 %d 个任务", task.ID(), len(c.runner.Tasks())))
}

// stopAll 停止所有未结束任务。
func (c *consoleApp) stopAll() {
	active := 0
	for _, t := range c.runner.Tasks() {
		if !t.Status().IsTerminal() {
			active++
		}
	}
	if active == 0 {
		return
	}
	c.runner.StopAll()
	c.updateActionStates()
	c.setStatus(fmt.Sprintf("正在停止 %d 个任务…", active))
}

// shutdown 关闭窗口前停止运行中的任务并等待其退出（最多等待 2 秒）。
func (c *consoleApp) shutdown() {
	c.clearPendingLogs()
	var waiting []*fyneui.Task
	for _, t := range c.runner.Tasks() {
		if !t.Status().IsTerminal() {
			waiting = append(waiting, t)
		}
	}
	if len(waiting) == 0 {
		return
	}
	c.runner.StopAll()
	deadline := time.Now().Add(2 * time.Second)
	for _, t := range waiting {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return
		}
		select {
		case <-t.Done():
		case <-time.After(remaining):
			return
		}
	}
}

func containsTask(list []*fyneui.Task, target *fyneui.Task) bool {
	for _, t := range list {
		if t == target {
			return true
		}
	}
	return false
}

func (c *consoleApp) updateActionStates() {
	active := 0
	for _, t := range c.runner.Tasks() {
		if !t.Status().IsTerminal() {
			active++
		}
	}
	if c.stopAllBtn != nil {
		c.stopAllBtn.SetDisabled(active == 0)
	}
}

// handleStateChange 在任务状态变化时刷新面板行、结果区与当前选中的日志（由 TaskRunner 投递到 UI 线程）。
func (c *consoleApp) handleStateChange(task *fyneui.Task) {
	if !containsTask(c.taskPanel.Tasks(), task) {
		c.taskPanel.SetTasks(c.runner.Tasks())
		if task.Status() == fyneui.TaskPending {
			c.taskPanel.Select(task)
		}
	} else {
		c.taskPanel.RefreshTask(task)
	}
	c.updateActionStates()
	sel := c.taskPanel.Selected()
	if sel == task {
		c.showResult(task)
		c.clearPendingLogs()
		c.logView.SetLines(task.Lines())
		c.setStatus(c.taskSummary(task))
	}
}

// logFlushInterval 是示例层日志合帧间隔：高频输出时把多行合并为一次 LogView.AppendLines，
// 避免逐行触发整表刷新导致 UI 线程积压与内存上涨。
const logFlushInterval = 100 * time.Millisecond

// handleLine 将选中任务的新增日志行暂存，按帧批量写入 LogView。
func (c *consoleApp) handleLine(task *fyneui.Task, line fyneui.LogLine) {
	if c.taskPanel.Selected() != task {
		return
	}
	c.pendingMu.Lock()
	if c.pendingTask != task {
		c.pendingTask = task
		c.pendingLines = c.pendingLines[:0]
	}
	c.pendingLines = append(c.pendingLines, line)
	schedule := !c.flushScheduled
	c.flushScheduled = true
	c.pendingMu.Unlock()
	if schedule {
		time.AfterFunc(logFlushInterval, func() {
			fyne.Do(c.flushPendingLogs)
		})
	}
}

// flushPendingLogs 在 UI 线程把暂存的日志行一次性追加到 LogView。
func (c *consoleApp) flushPendingLogs() {
	c.pendingMu.Lock()
	task := c.pendingTask
	lines := c.pendingLines
	c.pendingTask = nil
	c.pendingLines = nil
	c.flushScheduled = false
	c.pendingMu.Unlock()
	if task == nil || len(lines) == 0 {
		return
	}
	if c.taskPanel.Selected() != task {
		return
	}
	c.logView.AppendLines(lines)
}

// clearPendingLogs 丢弃尚未刷新的暂存日志（切换任务或整表重置时避免重复追加）。
func (c *consoleApp) clearPendingLogs() {
	c.pendingMu.Lock()
	c.pendingTask = nil
	c.pendingLines = nil
	c.pendingMu.Unlock()
}

// handleExit 在任务结束后刷新行、结果区与状态栏。
func (c *consoleApp) handleExit(task *fyneui.Task) {
	c.taskPanel.RefreshTask(task)
	c.updateActionStates()
	if c.taskPanel.Selected() == task {
		c.showResult(task)
		c.setStatus(c.taskSummary(task))
	}
}

func (c *consoleApp) onTaskSelected(task *fyneui.Task) {
	c.clearPendingLogs()
	if task == nil {
		c.setResultPlaceholder()
		c.logView.Clear()
		return
	}
	c.showResult(task)
	c.logView.SetLines(task.Lines())
	c.setStatus(c.taskSummary(task))
}

func (c *consoleApp) taskSummary(task *fyneui.Task) string {
	code := "—"
	if task.Status() == fyneui.TaskFailed && task.ExitCode() < 0 {
		code = "启动失败"
	} else if task.ExitCode() >= 0 {
		code = strconv.Itoa(task.ExitCode())
	}
	summary := fmt.Sprintf("任务 #%d · %s · 退出码 %s · 耗时 %s · 输出 %d 行",
		task.ID(), task.Status().String(), code, formatDuration(task.Duration()), task.LineCount())
	if d := task.Dropped(); d > 0 {
		summary += fmt.Sprintf(" · 丢弃最旧 %d 行", d)
	}
	return summary
}

func (c *consoleApp) setResultPlaceholder() {
	c.resultHost.Objects = []fyne.CanvasObject{
		fyneui.Text("暂无任务结果，点击「运行」提交脚本", fyneui.TextSecondary),
	}
	c.resultHost.Refresh()
}

// showResult 重建结果区：Result 展示状态与标题，Descriptions 展示退出码、耗时、输出行数等明细。
func (c *consoleApp) showResult(task *fyneui.Task) {
	status := task.Status()
	var (
		resultStatus fyneui.Status
		title        string
		subtitle     string
	)
	switch status {
	case fyneui.TaskPending:
		resultStatus, title, subtitle = fyneui.StatusInfo, "等待运行", "排队中，空闲后将自动开始"
	case fyneui.TaskRunning:
		resultStatus, title, subtitle = fyneui.StatusInfo, "正在运行", "已运行 "+formatDuration(task.Duration())
	case fyneui.TaskSucceeded:
		resultStatus, title, subtitle = fyneui.StatusSuccess, "运行成功", "任务已正常结束"
	case fyneui.TaskFailed:
		resultStatus, title = fyneui.StatusError, "运行失败"
		if msg := task.ErrorMessage(); msg != "" {
			subtitle = truncateRunes(msg, 72)
		} else {
			subtitle = "退出码 " + strconv.Itoa(task.ExitCode())
		}
	case fyneui.TaskCanceled:
		resultStatus, title, subtitle = fyneui.StatusWarning, "已取消", "任务被停止"
		if task.ForceKilled() {
			subtitle = "已停止：超过宽限时间，进程树被强制结束"
		}
	}

	exitText := "—"
	if task.Status() == fyneui.TaskFailed && task.ExitCode() < 0 {
		exitText = "启动失败"
	} else if task.ExitCode() >= 0 {
		exitText = strconv.Itoa(task.ExitCode())
	}
	lineText := fmt.Sprintf("%d 行", task.LineCount())
	if d := task.Dropped(); d > 0 {
		lineText = fmt.Sprintf("%d 行（丢弃最旧 %d 行）", task.LineCount(), d)
	}
	desc := fyneui.NewDescriptions(fyneui.DescriptionsConfig{
		Column: 4,
		Items: []fyneui.DescriptionItem{
			{Label: "状态", Value: status.String()},
			{Label: "退出码", Value: exitText},
			{Label: "耗时", Value: formatDuration(task.Duration())},
			{Label: "输出行数", Value: lineText},
		},
	})
	res := fyneui.NewResult(fyneui.ResultConfig{
		Status:   resultStatus,
		Title:    title,
		SubTitle: subtitle,
	})
	c.resultHost.Objects = []fyne.CanvasObject{res, fyneui.Divider(), desc}
	c.resultHost.Refresh()
}

func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	m := int(d / time.Minute)
	s := int((d % time.Minute) / time.Second)
	return fmt.Sprintf("%dm%02ds", m, s)
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

func (c *consoleApp) copyLogs() {
	var sb strings.Builder
	n, err := c.logView.Export(&sb)
	if err != nil {
		c.setStatus("复制失败：" + err.Error())
		return
	}
	if fyne.CurrentApp() != nil {
		fyne.CurrentApp().Clipboard().SetContent(sb.String())
	}
	c.setStatus(fmt.Sprintf("已复制 %d 行到剪贴板", n))
}

func (c *consoleApp) exportLogs() {
	if c.win == nil {
		c.setStatus("当前没有可用窗口，无法打开导出对话框")
		return
	}
	dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		if err != nil {
			c.setStatus("导出失败：" + err.Error())
			return
		}
		if wc == nil {
			return
		}
		defer wc.Close()
		n, werr := c.logView.Export(wc)
		if werr != nil {
			c.setStatus("导出失败：" + werr.Error())
			return
		}
		c.setStatus(fmt.Sprintf("已导出 %d 行到 %s", n, wc.URI().Name()))
	}, c.win).Show()
}

// splitArgs 按空白切分参数，支持单/双引号包裹含空格的片段。
func splitArgs(s string) []string {
	var args []string
	var cur strings.Builder
	var quote rune
	inToken := false
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
			inToken = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if inToken {
				args = append(args, cur.String())
				cur.Reset()
				inToken = false
			}
		default:
			cur.WriteRune(r)
			inToken = true
		}
	}
	if inToken {
		args = append(args, cur.String())
	}
	return args
}

func main() {
	a := app.New()
	a.Settings().SetTheme(uikit.Light())
	w := a.NewWindow("脚本控制台 · fyne-ui-kit")
	c := newConsoleApp()
	c.setWindow(w)
	w.Resize(fyne.NewSize(1280, 800))
	w.SetContent(c.root)
	w.CenterOnScreen()
	w.SetOnClosed(func() {
		c.shutdown()
	})
	w.ShowAndRun()
}
