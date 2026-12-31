package main

import (
	"fmt"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// TestConsoleHelperProcess 是测试用的受控子进程入口：当 CONSOLE_HELPER_MODE 存在时按模式输出并退出。
// 直接 os.Exit，避免测试框架输出混入控制台日志。
func TestConsoleHelperProcess(t *testing.T) {
	mode := os.Getenv("CONSOLE_HELPER_MODE")
	if mode == "" {
		return
	}
	switch mode {
	case "success":
		for i := 1; i <= 18; i++ {
			switch {
			case i%6 == 0:
				fmt.Fprintf(os.Stderr, "error: step %d failed with 503\n", i)
			case i%3 == 0:
				fmt.Fprintf(os.Stderr, "warn: step %d retry after 200ms\n", i)
			default:
				fmt.Printf("info: step %d processed — 加载配置 config/app.yaml 完成 (%d bytes)\n", i, 1024+i)
			}
			time.Sleep(5 * time.Millisecond)
		}
		os.Exit(0)
	case "fail":
		fmt.Println("info: 开始校验发布包 manifest.json")
		fmt.Fprintln(os.Stderr, "warn: 发现 1 个未跟踪文件 dist/tmp.log")
		fmt.Fprintln(os.Stderr, "error: 发布校验失败：版本号不匹配 (want 1.4.2, got 1.4.1)")
		os.Exit(3)
	case "slow":
		fmt.Println("info: 常驻任务已启动，等待停止信号")
		for i := 1; ; i++ {
			fmt.Printf("info: heartbeat %d\n", i)
			time.Sleep(20 * time.Millisecond)
		}
	}
	os.Exit(0)
}

func helperTaskConfig(name, mode string) fyneui.TaskConfig {
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	return fyneui.TaskConfig{
		Name:    name,
		Command: exe,
		Args:    []string{"-test.run=^TestConsoleHelperProcess$"},
		Env:     []string{"CONSOLE_HELPER_MODE=" + mode},
	}
}

func waitTaskDone(t *testing.T, task *fyneui.Task, timeout time.Duration) {
	t.Helper()
	select {
	case <-task.Done():
	case <-time.After(timeout):
		t.Fatalf("等待任务 #%d 结束超时（状态 %v）", task.ID(), task.Status())
	}
}

func waitTaskStatus(t *testing.T, task *fyneui.Task, want fyneui.TaskStatus, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if task.Status() == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("等待任务 #%d 进入 %v 超时，当前 %v", task.ID(), want, task.Status())
}

func sampleConsoleLines() []fyneui.LogLine {
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.Local)
	lines := []fyneui.LogLine{
		{Time: base, Level: fyneui.LogInfo, Source: fyneui.LogStdout, Text: "info: step 1 processed — 加载配置 config/app.yaml 完成"},
		{Time: base.Add(30 * time.Millisecond), Level: fyneui.LogInfo, Source: fyneui.LogStdout, Text: "info: step 2 processed — 连接本地数据源 ok"},
		{Time: base.Add(60 * time.Millisecond), Level: fyneui.LogDebug, Source: fyneui.LogStdout, Text: "debug: 缓存预热 128 项"},
		{Time: base.Add(90 * time.Millisecond), Level: fyneui.LogWarn, Source: fyneui.LogStderr, Text: "warn: step 5 retry — 临时目录不可写，切换备用路径"},
		{Time: base.Add(120 * time.Millisecond), Level: fyneui.LogError, Source: fyneui.LogStderr, Text: "error: step 10 failed — 远程接口返回 503，稍后重试"},
		{Time: base.Add(150 * time.Millisecond), Level: fyneui.LogInfo, Source: fyneui.LogStdout, Text: "info: step 11 processed"},
	}
	for i := 12; i <= 46; i++ {
		ts := base.Add(time.Duration(i) * 30 * time.Millisecond)
		lines = append(lines, fyneui.LogLine{
			Time:   ts,
			Level:  fyneui.LogInfo,
			Source: fyneui.LogStdout,
			Text:   fmt.Sprintf("info: step %d processed — batch record payload written (%d bytes)", i, 1024+i),
		})
	}
	return lines
}

// TestConsolePresetsAndControls 验证脚本预设切换与工具栏（过滤、搜索、跟随、复制）行为。
func TestConsolePresetsAndControls(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	c := newConsoleApp()
	w := test.NewWindow(c.root)
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()
	_ = w.Canvas().Capture()

	// 默认应套用演示脚本
	p, _ := findPreset("demo")
	if c.cmdInput.Text() != p.Command || c.argsInput.Text() != p.ArgsText {
		t.Fatalf("默认预设应填充演示命令，实际命令 %q、参数 %q", c.cmdInput.Text(), c.argsInput.Text())
	}
	if strings.TrimSpace(p.ArgsText) == "" {
		t.Fatal("演示预设参数不应为空")
	}

	// 切换「告警与错误」预设
	c.applyPreset("mixed")
	if !strings.Contains(c.argsInput.Text(), "503") {
		t.Fatalf("mixed 预设参数应包含 503，实际 %q", c.argsInput.Text())
	}
	prevArgs := c.argsInput.Text()
	c.applyPreset("custom")
	if c.argsInput.Text() != prevArgs {
		t.Fatal("切换自定义命令不应覆盖已有参数")
	}
	if !strings.Contains(c.statusLabel.Text, "自定义") {
		t.Fatalf("自定义命令应有提示，实际 %q", c.statusLabel.Text)
	}
	c.applyPreset("demo")
	if got := len(splitArgs(c.argsInput.Text())); got < 3 {
		t.Fatalf("演示脚本参数切分数量异常：%d", got)
	}

	// 工具栏联动 LogView
	c.logView.SetLines(sampleConsoleLines())
	c.logView.SetLevelFilter(fyneui.LogError)
	if got := len(c.logView.FilteredLines()); got != 1 {
		t.Fatalf("Error 过滤后应为 1 行，实际 %d", got)
	}
	c.logView.SetSearch("step 10")
	c.logView.SetSearch("step")
	if got := len(c.logView.FilteredLines()); got != 1 {
		t.Fatalf("Error + 搜索 step 应为 1 行，实际 %d", got)
	}
	c.logView.SetSearch("")
	c.logView.SetLevelFilter()
	if got := len(c.logView.FilteredLines()); got != 41 {
		t.Fatalf("清除过滤后应为 41 行，实际 %d", got)
	}
	c.followSw.SetChecked(false)
	c.copyLogs()
	if !strings.Contains(c.statusLabel.Text, "已复制") {
		t.Fatalf("复制后状态应提示已复制，实际 %q", c.statusLabel.Text)
	}
}

// TestConsoleStartValidationAndDebounce 验证空命令校验、重复点击防抖与自定义命令主路径。
func TestConsoleStartValidationAndDebounce(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	c := newConsoleApp()
	w := test.NewWindow(c.root)
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()
	_ = w.Canvas().Capture()

	c.cmdInput.SetText("   ")
	c.start()
	if !strings.Contains(c.statusLabel.Text, "请输入") {
		t.Fatalf("空命令应提示输入，实际 %q", c.statusLabel.Text)
	}
	if len(c.runner.Tasks()) != 0 {
		t.Fatal("空命令不应提交任务")
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONSOLE_HELPER_MODE", "success")
	c.scriptSel.SetValue("custom")
	c.cmdInput.SetText(exe)
	c.argsInput.SetText(`-test.run=^TestConsoleHelperProcess$`)
	c.dirInput.SetText("")
	c.start()
	tasks := c.runner.Tasks()
	if len(tasks) != 1 {
		t.Fatalf("应提交 1 个任务，实际 %d", len(tasks))
	}
	first := tasks[0]
	// 立即重复点击「运行」应被防抖忽略
	c.start()
	if got := len(c.runner.Tasks()); got != 1 {
		t.Fatalf("防抖期内重复点击不应新增任务，实际 %d 个", got)
	}
	waitTaskDone(t, first, 15*time.Second)
	if first.Status() != fyneui.TaskSucceeded || first.ExitCode() != 0 {
		t.Fatalf("任务应成功退出，状态 %v 退出码 %d", first.Status(), first.ExitCode())
	}
	if c.taskPanel.Selected() != first {
		t.Fatal("提交后应自动选中新任务")
	}
	if got, want := len(c.logView.Lines()), first.LineCount(); got != want || got == 0 {
		t.Fatalf("选中任务的日志行数 %d，期望 %d", got, want)
	}
	if len(c.resultHost.Objects) < 3 {
		t.Fatalf("结果区应包含 Result、Divider、Descriptions，实际 %d 项", len(c.resultHost.Objects))
	}
	if !strings.Contains(c.statusLabel.Text, "成功") {
		t.Fatalf("状态栏应展示成功摘要，实际 %q", c.statusLabel.Text)
	}

	// 失败路径：命令不存在 → TaskFailed 且带原因
	bad := c.runner.Run(fyneui.TaskConfig{Name: "坏命令", Command: "definitely-not-exist-console-xyz"})
	c.taskPanel.SetTasks(c.runner.Tasks())
	waitTaskDone(t, bad, 10*time.Second)
	if bad.Status() != fyneui.TaskFailed {
		t.Fatalf("坏命令应为 Failed，实际 %v", bad.Status())
	}
	if bad.ExitCode() != -1 || bad.ErrorMessage() == "" {
		t.Fatalf("启动失败应带退出码 -1 与原因，实际退出码 %d 原因 %q", bad.ExitCode(), bad.ErrorMessage())
	}
	c.taskPanel.Select(bad)
	if len(c.logView.Lines()) != 0 {
		t.Fatalf("切换选中后应显示该任务日志（空），实际 %d 行", len(c.logView.Lines()))
	}
	if !strings.Contains(c.statusLabel.Text, "失败") {
		t.Fatalf("失败任务摘要应含失败，实际 %q", c.statusLabel.Text)
	}
}

// TestConsoleShutdownStopsRunningTasks 验证关闭窗口前会停止运行中的任务并等待其退出。
func TestConsoleShutdownStopsRunningTasks(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	c := newConsoleApp()
	w := test.NewWindow(c.root)
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()
	_ = w.Canvas().Capture()

	running := c.runner.Run(helperTaskConfig("演示：长时间运行", "slow"))
	c.taskPanel.SetTasks(c.runner.Tasks())
	c.taskPanel.Select(running)
	waitTaskStatus(t, running, fyneui.TaskRunning, 5*time.Second)

	start := time.Now()
	c.shutdown()
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("关闭窗口等待任务停止耗时过长：%v", elapsed)
	}
	if running.Status() != fyneui.TaskCanceled {
		t.Fatalf("关闭后运行中任务应为已取消，实际 %v", running.Status())
	}
	select {
	case <-running.Done():
	default:
		t.Fatal("关闭后任务 Done 应已关闭")
	}
	if !strings.Contains(c.statusLabel.Text, "取消") {
		t.Fatalf("选中任务取消后状态栏应提示取消，实际 %q", c.statusLabel.Text)
	}
}

// TestConsoleRenders 在无窗口环境构建脚本控制台示例并渲染，设置 EXAMPLE_SCREENSHOT 可保存 PNG。
func TestConsoleRenders(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	c := newConsoleApp()
	w := test.NewWindow(c.root)
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()
	_ = w.Canvas().Capture() // 触发初始布局与 TaskPanel/LogView 渲染器创建

	// 成功任务
	okTask := c.runner.Run(helperTaskConfig("演示：持续输出", "success"))
	c.taskPanel.SetTasks(c.runner.Tasks())
	waitTaskDone(t, okTask, 15*time.Second)
	if okTask.Status() != fyneui.TaskSucceeded {
		t.Fatalf("success 任务应成功，实际 %v", okTask.Status())
	}

	// 失败任务（非零退出码）
	failTask := c.runner.Run(helperTaskConfig("部署：发布校验", "fail"))
	c.taskPanel.SetTasks(c.runner.Tasks())
	waitTaskDone(t, failTask, 15*time.Second)
	if failTask.Status() != fyneui.TaskFailed || failTask.ExitCode() != 3 {
		t.Fatalf("fail 任务应为 Failed(3)，实际 %v(%d)", failTask.Status(), failTask.ExitCode())
	}

	// 运行中任务（保持运行直到关闭窗口）
	runTask := c.runner.Run(helperTaskConfig("演示：长时间运行", "slow"))
	c.taskPanel.SetTasks(c.runner.Tasks())
	waitTaskStatus(t, runTask, fyneui.TaskRunning, 5*time.Second)

	// 选中成功任务：结果区与日志区联动展示其数据
	c.taskPanel.Select(okTask)
	if got, want := len(c.logView.Lines()), okTask.LineCount(); got != want || got == 0 {
		t.Fatalf("选中后日志行数 %d，期望 %d", got, want)
	}
	if len(c.taskPanel.Tasks()) != 3 {
		t.Fatalf("任务面板应有 3 个任务，实际 %d", len(c.taskPanel.Tasks()))
	}

	// 触发一次布局后再截图
	w.Resize(fyne.NewSize(1279, 799))
	w.Resize(fyne.NewSize(1280, 800))
	img := w.Canvas().Capture()
	if img == nil || img.Bounds().Dx() != 1280 || img.Bounds().Dy() != 800 {
		t.Fatal("脚本控制台页面渲染失败")
	}
	if out := os.Getenv("EXAMPLE_SCREENSHOT"); out != "" {
		f, err := os.Create(out)
		if err != nil {
			t.Fatalf("创建截图文件失败：%v", err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("写入截图失败：%v", err)
		}
	}

	// 关闭前应停止仍在运行的任务
	c.shutdown()
	if runTask.Status() != fyneui.TaskCanceled {
		t.Fatalf("关闭后运行中任务应为已取消，实际 %v", runTask.Status())
	}
}

func TestFormatDuration(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "—"},
		{120 * time.Millisecond, "120ms"},
		{2400 * time.Millisecond, "2.4s"},
		{65 * time.Second, "1m05s"},
	}
	for _, c := range cases {
		if got := formatDuration(c.d); got != c.want {
			t.Fatalf("formatDuration(%v)=%q，期望 %q", c.d, got, c.want)
		}
	}
	if got := truncateRunes("一二三四五", 3); got != "一二三…" {
		t.Fatalf("truncateRunes 结果 %q", got)
	}
}
