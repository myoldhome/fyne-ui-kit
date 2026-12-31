package fyneui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2/test"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// TestTaskRunnerHelperProcess 是任务运行器测试用的真实子进程入口（通过环境变量选择行为）。
func TestTaskRunnerHelperProcess(t *testing.T) {
	mode := os.Getenv("TASKRUNNER_HELPER_MODE")
	if mode == "" {
		return
	}
	switch mode {
	case "success":
		fmt.Fprintln(os.Stdout, "stdout line 1")
		fmt.Fprintln(os.Stdout, "stdout line 2")
		fmt.Fprintln(os.Stderr, "stderr warn 1")
		time.Sleep(40 * time.Millisecond)
		fmt.Fprintln(os.Stdout, "stdout line 3")
		os.Exit(0)
	case "slow":
		fmt.Fprintln(os.Stdout, "slow task started")
		time.Sleep(120 * time.Millisecond)
		fmt.Fprintln(os.Stdout, "slow task done")
		os.Exit(0)
	case "fail":
		fmt.Fprintln(os.Stdout, "about to fail")
		fmt.Fprintln(os.Stderr, "error: boom")
		os.Exit(3)
	case "hang":
		fmt.Fprintln(os.Stdout, "started hanging")
		time.Sleep(60 * time.Second)
		os.Exit(0)
	case "mixed":
		fmt.Fprintln(os.Stdout, "out 1")
		fmt.Fprintln(os.Stderr, "err warn 2")
		fmt.Fprintln(os.Stdout, strings.Repeat("长", 2*1024*1024/3))
		fmt.Fprintln(os.Stderr, "error: err 3")
		fmt.Fprintln(os.Stdout, "out 4 after long line")
		os.Exit(0)
	case "heartbeat":
		file := os.Getenv("TASKRUNNER_HEARTBEAT_FILE")
		for i := 0; i < 1200; i++ {
			if f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
				_, _ = f.WriteString("x")
				_ = f.Close()
			}
			time.Sleep(50 * time.Millisecond)
		}
		os.Exit(0)
	case "tree":
		child := exec.Command(os.Args[0], "-test.run", "^TestTaskRunnerHelperProcess$")
		child.Env = append(os.Environ(), "TASKRUNNER_HELPER_MODE=heartbeat")
		if err := child.Start(); err != nil {
			fmt.Fprintln(os.Stderr, "error: spawn child failed: "+err.Error())
			os.Exit(2)
		}
		fmt.Fprintln(os.Stdout, "tree parent started")
		time.Sleep(60 * time.Second)
		os.Exit(0)
	}
}

func initTaskTestApp() {
	app := test.NewApp()
	// 与 TestMain 保持一致，避免重置全局主题导致后续依赖 Reims 字体度量的测试失败。
	app.Settings().SetTheme(uikit.New())
}

func helperConfig(mode string) TaskConfig {
	return TaskConfig{
		Name:    "helper-" + mode,
		Command: os.Args[0],
		Args:    []string{"-test.run", "^TestTaskRunnerHelperProcess$"},
		Env:     []string{"TASKRUNNER_HELPER_MODE=" + mode},
	}
}

func waitTaskDone(t *testing.T, task *Task, timeout time.Duration) {
	t.Helper()
	select {
	case <-task.Done():
	case <-time.After(timeout):
		t.Fatalf("任务 %q 在 %v 内未结束（当前状态 %v）", task.Config().Name, timeout, task.Status())
	}
}

func waitTaskStatus(t *testing.T, task *Task, want TaskStatus, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if task.Status() == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("任务 %q 在 %v 内未进入状态 %v（当前 %v）", task.Config().Name, timeout, want, task.Status())
}

func TestTaskRunnerSuccessAndStderr(t *testing.T) {
	initTaskTestApp()
	var states []TaskStatus
	var mu sync.Mutex
	lines := make(chan LogLine, 32)
	exited := make(chan *Task, 4)
	r := NewTaskRunner(TaskRunnerConfig{
		OnStateChange: func(task *Task) {
			mu.Lock()
			states = append(states, task.Status())
			mu.Unlock()
		},
		OnLine: func(_ *Task, line LogLine) { lines <- line },
		OnExit: func(task *Task) { exited <- task },
	})
	task := r.Run(helperConfig("success"))
	waitTaskDone(t, task, 15*time.Second)

	if task.Status() != TaskSucceeded {
		t.Fatalf("状态 %v，期望 Succeeded（err=%q）", task.Status(), task.ErrorMessage())
	}
	if task.ExitCode() != 0 {
		t.Fatalf("退出码 %d，期望 0", task.ExitCode())
	}
	if task.LineCount() != 4 {
		t.Fatalf("输出行数 %d，期望 4", task.LineCount())
	}
	got := task.Lines()
	if len(got) != 4 {
		t.Fatalf("缓冲行数 %d，期望 4", len(got))
	}
	stdoutSeen := map[string]bool{}
	stderrCount := 0
	for _, ln := range got {
		if ln.Source == LogStderr {
			stderrCount++
			if ln.Level != LogWarn {
				t.Fatalf("stderr 上行级别应为 Warn: %+v", ln)
			}
			continue
		}
		if ln.Source != LogStdout || ln.Level != LogInfo {
			t.Fatalf("stdout 上行来源/级别不符: %+v", ln)
		}
		stdoutSeen[ln.Text] = true
	}
	for _, want := range []string{"stdout line 1", "stdout line 2", "stdout line 3"} {
		if !stdoutSeen[want] {
			t.Fatalf("缺少 stdout 行 %q：%+v", want, got)
		}
	}
	if stderrCount != 1 {
		t.Fatalf("stderr 行数 %d，期望 1（stderr 必须送达）", stderrCount)
	}
	select {
	case <-exited:
	default:
		t.Fatal("OnExit 未触发")
	}
	var received int
	for len(lines) > 0 {
		<-lines
		received++
	}
	if received != 4 {
		t.Fatalf("OnLine 收到 %d 行，期望 4", received)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []TaskStatus{TaskPending, TaskRunning, TaskSucceeded}
	if len(states) != len(want) {
		t.Fatalf("状态序列 %v，期望 %v", states, want)
	}
	for i := range want {
		if states[i] != want[i] {
			t.Fatalf("状态序列 %v，期望 %v", states, want)
		}
	}
	if task.Duration() <= 0 {
		t.Fatal("成功任务耗时应大于 0")
	}
}

func TestTaskRunnerFailureExitCodeAndCommandNotFound(t *testing.T) {
	initTaskTestApp()
	r := NewTaskRunner(TaskRunnerConfig{})
	t1 := r.Run(helperConfig("fail"))
	waitTaskDone(t, t1, 15*time.Second)
	if t1.Status() != TaskFailed {
		t.Fatalf("非零退出状态 %v，期望 Failed", t1.Status())
	}
	if t1.ExitCode() != 3 {
		t.Fatalf("退出码 %d，期望 3", t1.ExitCode())
	}
	if t1.ErrorMessage() == "" {
		t.Fatal("失败任务应有错误信息")
	}
	if len(t1.Lines()) != 2 {
		t.Fatalf("失败任务仍应保留已输出行，实际 %d", len(t1.Lines()))
	}

	t2 := r.Run(TaskConfig{Name: "bad-cmd", Command: "definitely-not-a-real-command-xyz"})
	waitTaskDone(t, t2, 10*time.Second)
	if t2.Status() != TaskFailed {
		t.Fatalf("命令不存在状态 %v，期望 Failed", t2.Status())
	}
	if !strings.Contains(t2.ErrorMessage(), "启动失败") || t2.ErrorMessage() == "" {
		t.Fatalf("命令不存在应带启动失败原因，实际 %q", t2.ErrorMessage())
	}
	if t2.ExitCode() != -1 {
		t.Fatalf("启动失败退出码 %d，期望 -1", t2.ExitCode())
	}
}

func TestTaskRunnerMixedStreamsAndLongLine(t *testing.T) {
	initTaskTestApp()
	r := NewTaskRunner(TaskRunnerConfig{MaxLines: 100})
	task := r.Run(helperConfig("mixed"))
	waitTaskDone(t, task, 20*time.Second)
	if task.Status() != TaskSucceeded {
		t.Fatalf("状态 %v（err=%q）", task.Status(), task.ErrorMessage())
	}
	if task.LineCount() != 5 {
		t.Fatalf("输出行数 %d，期望 5（2MB 超长行不应中断后续输出）", task.LineCount())
	}
	got := task.Lines()
	if len(got) != 5 {
		t.Fatalf("缓冲行数 %d，期望 5", len(got))
	}
	longSeen := false
	for _, ln := range got {
		if strings.HasPrefix(ln.Text, "长") {
			longSeen = true
			if !utf8.ValidString(ln.Text) {
				t.Fatal("截断后不是合法 UTF-8")
			}
			if n := utf8.RuneCountInString(ln.Text); n != maxLogTextRunes {
				t.Fatalf("超长行截断后 %d rune，期望 %d", n, maxLogTextRunes)
			}
			if !strings.HasSuffix(ln.Text, "…") {
				t.Fatal("超长行应以省略号结尾")
			}
		}
		if ln.Source == LogStderr && strings.Contains(ln.Text, "error") && ln.Level != LogError {
			t.Fatalf("stderr 含 error 应升级为 Error: %+v", ln)
		}
	}
	if !longSeen {
		t.Fatal("未找到超长行")
	}
	foundTail := false
	for _, ln := range got {
		if ln.Text == "out 4 after long line" {
			foundTail = true
		}
	}
	if !foundTail {
		t.Fatal("超长行之后的普通输出丢失")
	}
}

func TestTaskRunnerStopHungWithinGraceAndForceKill(t *testing.T) {
	initTaskTestApp()
	r := NewTaskRunner(TaskRunnerConfig{})
	task := r.Run(helperConfig("hang"))
	waitTaskStatus(t, task, TaskRunning, 10*time.Second)
	// 等首行到达，确认进程已经启动
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) && task.LineCount() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if task.LineCount() == 0 {
		t.Fatal("等待 hang 任务首行输出超时")
	}
	stopAt := time.Now()
	task.Stop()
	if got := task.Status(); got != TaskCanceled {
		t.Fatalf("Stop 后状态应立即变为 Canceled，实际 %v", got)
	}
	if time.Since(stopAt) > 300*time.Millisecond {
		t.Fatalf("取消状态变更超过 300ms：%v", time.Since(stopAt))
	}
	waitTaskDone(t, task, 8*time.Second)
	elapsed := time.Since(stopAt)
	if elapsed > 5*time.Second {
		t.Fatalf("卡死任务取消到退出耗时 %v，过慢", elapsed)
	}
	if !task.ForceKilled() {
		t.Fatal("卡死进程宽限后应被强杀并记录 ForceKilled")
	}
	if task.Status() != TaskCanceled {
		t.Fatalf("强杀后状态 %v，期望 Canceled", task.Status())
	}
	// 终态后再调用 Stop 不应 panic 或改变状态
	task.Stop()
	if task.Status() != TaskCanceled {
		t.Fatalf("终态后 Stop 不应改变状态，实际 %v", task.Status())
	}
}

func TestTaskRunnerStopKillsProcessTree(t *testing.T) {
	initTaskTestApp()
	dir := t.TempDir()
	beat := filepath.Join(dir, "heartbeat.txt")
	cfg := helperConfig("tree")
	cfg.Env = append(cfg.Env, "TASKRUNNER_HEARTBEAT_FILE="+beat)
	r := NewTaskRunner(TaskRunnerConfig{})
	task := r.Run(cfg)

	// 等孙进程开始写心跳文件
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if info, err := os.Stat(beat); err == nil && info.Size() > 0 {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	info, err := os.Stat(beat)
	if err != nil || info.Size() == 0 {
		t.Fatal("孙进程心跳文件未生成，无法验证进程树强杀")
	}

	task.Stop()
	waitTaskDone(t, task, 10*time.Second)
	time.Sleep(150 * time.Millisecond)
	before, err := os.Stat(beat)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(700 * time.Millisecond)
	after, err := os.Stat(beat)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() != before.Size() {
		t.Fatalf("强杀后孙进程仍在写心跳：%d -> %d 字节", before.Size(), after.Size())
	}
	if task.Status() != TaskCanceled {
		t.Fatalf("树任务状态 %v，期望 Canceled", task.Status())
	}
}

func TestTaskRunnerConcurrencyLimitAndExitStates(t *testing.T) {
	initTaskTestApp()
	var cur, maxCur int32
	var finished int32
	doneCh := make(chan *Task, 16)
	r := NewTaskRunner(TaskRunnerConfig{
		MaxConcurrent: 4,
		OnStateChange: func(task *Task) {
			switch task.Status() {
			case TaskRunning:
				c := atomic.AddInt32(&cur, 1)
				for {
					m := atomic.LoadInt32(&maxCur)
					if c <= m || atomic.CompareAndSwapInt32(&maxCur, m, c) {
						break
					}
				}
			case TaskSucceeded, TaskFailed, TaskCanceled:
				atomic.AddInt32(&cur, -1)
				atomic.AddInt32(&finished, 1)
			}
		},
		OnExit: func(task *Task) { doneCh <- task },
	})
	if r.MaxConcurrent() != 4 {
		t.Fatalf("默认最大并发 %d，期望 4", r.MaxConcurrent())
	}
	var tasks []*Task
	for i := 0; i < 10; i++ {
		tasks = append(tasks, r.Run(helperConfig("slow")))
	}
	// 提交后应观察到等待中（超过并发上限）的任务
	sawPending := false
	for _, task := range tasks {
		if task.Status() == TaskPending {
			sawPending = true
		}
	}
	if !sawPending && atomic.LoadInt32(&maxCur) < 4 {
		t.Log("任务启动很快，未捕获到 Pending 快照（非失败）")
	}
	deadline := time.After(30 * time.Second)
	for i := 0; i < 10; i++ {
		select {
		case <-doneCh:
		case <-deadline:
			t.Fatalf("并发任务未在 30s 内全部完成，已完成 %d", atomic.LoadInt32(&finished))
		}
	}
	for i, task := range tasks {
		waitTaskDone(t, task, 2*time.Second)
		if task.Status() != TaskSucceeded {
			t.Fatalf("第 %d 个任务状态 %v，期望 Succeeded", i, task.Status())
		}
	}
	if m := atomic.LoadInt32(&maxCur); m > 4 {
		t.Fatalf("并发峰值 %d 超过上限 4", m)
	}
	if len(r.Tasks()) != 10 {
		t.Fatalf("Tasks() 数量 %d，期望 10", len(r.Tasks()))
	}
}

func TestTaskRunnerConcurrencyEightSupported(t *testing.T) {
	initTaskTestApp()
	var cur, maxCur int32
	exited := make(chan *Task, 8)
	r := NewTaskRunner(TaskRunnerConfig{
		MaxConcurrent: 8,
		OnStateChange: func(task *Task) {
			switch task.Status() {
			case TaskRunning:
				c := atomic.AddInt32(&cur, 1)
				for {
					m := atomic.LoadInt32(&maxCur)
					if c <= m || atomic.CompareAndSwapInt32(&maxCur, m, c) {
						break
					}
				}
			case TaskSucceeded, TaskFailed, TaskCanceled:
				atomic.AddInt32(&cur, -1)
			}
		},
		OnExit: func(task *Task) { exited <- task },
	})
	tasks := make([]*Task, 8)
	for i := range tasks {
		tasks[i] = r.Run(helperConfig("slow"))
	}
	for i := 0; i < 8; i++ {
		select {
		case <-exited:
		case <-time.After(30 * time.Second):
			t.Fatalf("并发 8 任务未在 30s 内完成，已退出 %d", i)
		}
	}
	for i, task := range tasks {
		waitTaskDone(t, task, 2*time.Second)
		if task.Status() != TaskSucceeded {
			t.Fatalf("第 %d 个任务状态 %v，期望 Succeeded", i, task.Status())
		}
	}
	if m := atomic.LoadInt32(&maxCur); m != 8 {
		t.Fatalf("并发 8 任务峰值应为 8，实际 %d", m)
	}
}

func TestTaskRunnerStopPendingTask(t *testing.T) {
	initTaskTestApp()
	exited := make(chan *Task, 4)
	r := NewTaskRunner(TaskRunnerConfig{
		MaxConcurrent: 1,
		OnExit:        func(task *Task) { exited <- task },
	})
	first := r.Run(helperConfig("hang"))
	waitTaskStatus(t, first, TaskRunning, 10*time.Second)
	second := r.Run(helperConfig("success"))
	if second.Status() != TaskPending {
		t.Fatalf("并发已满时新任务应为 Pending，实际 %v", second.Status())
	}
	second.Stop()
	if second.Status() != TaskCanceled {
		t.Fatalf("等待中任务 Stop 后应为 Canceled，实际 %v", second.Status())
	}
	select {
	case <-second.Done():
	default:
		t.Fatal("等待中任务取消后 Done 应关闭")
	}
	select {
	case <-exited:
	case <-time.After(2 * time.Second):
		t.Fatal("等待中任务取消应触发 OnExit")
	}
	if second.StartedAt().IsZero() == false {
		t.Fatal("取消的等待任务不应有开始时间")
	}
	first.Stop()
	waitTaskDone(t, first, 8*time.Second)
}

func TestTaskRunnerRetry(t *testing.T) {
	initTaskTestApp()
	r := NewTaskRunner(TaskRunnerConfig{})
	orig := r.Run(helperConfig("fail"))
	waitTaskDone(t, orig, 15*time.Second)
	if orig.Status() != TaskFailed {
		t.Fatalf("原始任务状态 %v，期望 Failed", orig.Status())
	}
	// 重试提交新任务，配置一致但独立缓冲
	retry := orig.Retry()
	if retry == orig || retry.ID() == orig.ID() {
		t.Fatal("Retry 应返回新的任务句柄")
	}
	if retry.Config().Name != orig.Config().Name || retry.Config().Command != orig.Config().Command {
		t.Fatal("Retry 应沿用原任务配置")
	}
	waitTaskDone(t, retry, 15*time.Second)
	if retry.Status() != TaskFailed || retry.ExitCode() != 3 {
		t.Fatalf("重试任务状态 %v 退出码 %d，期望 Failed/3", retry.Status(), retry.ExitCode())
	}
	if retry.ID() == orig.ID() {
		t.Fatal("重试任务 ID 应递增")
	}
}
