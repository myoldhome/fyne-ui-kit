package fyneui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
)

// TaskStatus 是后台任务状态。
type TaskStatus int

const (
	TaskPending TaskStatus = iota
	TaskRunning
	TaskSucceeded
	TaskFailed
	TaskCanceled
)

// String 返回任务状态的中文展示名。
func (s TaskStatus) String() string {
	switch s {
	case TaskPending:
		return "等待中"
	case TaskRunning:
		return "运行中"
	case TaskSucceeded:
		return "成功"
	case TaskFailed:
		return "失败"
	case TaskCanceled:
		return "已取消"
	default:
		return "未知"
	}
}

// IsTerminal 判断状态是否已结束。
func (s TaskStatus) IsTerminal() bool {
	return s == TaskSucceeded || s == TaskFailed || s == TaskCanceled
}

// TaskRunnerConfig 是任务运行器配置。
type TaskRunnerConfig struct {
	MaxConcurrent int                            // 最大并发任务数，<=0 时取 4
	MaxLines      int                            // 每个任务日志缓冲上限，<=0 时取 DefaultLogMaxLines（100,000）
	OnStateChange func(task *Task)               // 任务状态变化回调（经 fyne.Do 投递到 UI 线程）
	OnLine        func(task *Task, line LogLine) // 每个输出行回调（经 fyne.Do 投递到 UI 线程）
	OnExit        func(task *Task)               // 任务结束回调（状态变更后触发，经 fyne.Do 投递）
}

// TaskConfig 描述一个待运行的后台任务。
type TaskConfig struct {
	Name    string   // 展示名；为空时取命令的文件名
	Command string   // 可执行文件名或路径
	Args    []string // 命令行参数
	Dir     string   // 工作目录；为空时继承当前进程目录
	Env     []string // 追加到当前环境之后的环境变量，格式 "KEY=VALUE"
}

// NewDemoTask 构造一个带预设状态的演示任务快照，仅供示例与 Showcase 展示使用（不通过根包导出）。
// 传入的日志行会写入任务独立的环形缓冲；终态任务的 Done 通道已关闭，运行中/等待中任务保持未关闭。
func NewDemoTask(id int, cfg TaskConfig, status TaskStatus, startedAt, endedAt time.Time, exitCode int, lines []LogLine, errMsg string) *Task {
	if cfg.Name == "" {
		cfg.Name = filepath.Base(cfg.Command)
	}
	t := &Task{
		runner:    NewTaskRunner(TaskRunnerConfig{}),
		id:        id,
		cfg:       cfg,
		status:    status,
		startedAt: startedAt,
		endedAt:   endedAt,
		exitCode:  exitCode,
		errMsg:    errMsg,
		buf:       newLogBuf(DefaultLogMaxLines),
		done:      make(chan struct{}),
		cancel:    make(chan struct{}),
	}
	for _, ln := range lines {
		t.buf.append(ln)
		t.lineCount++
	}
	if status.IsTerminal() {
		close(t.done)
	}
	return t
}

// TaskRunner 在后台运行外部命令，收集 stdout / stderr 到独立环形缓冲，并提供取消与重试。
type TaskRunner struct {
	cfg TaskRunnerConfig

	mu      sync.Mutex
	tasks   []*Task
	running int
	nextID  int
	closed  bool
}

// NewTaskRunner 创建任务运行器。
func NewTaskRunner(cfg TaskRunnerConfig) *TaskRunner {
	if cfg.MaxConcurrent <= 0 {
		cfg.MaxConcurrent = 4
	}
	if cfg.MaxLines <= 0 {
		cfg.MaxLines = DefaultLogMaxLines
	}
	return &TaskRunner{cfg: cfg}
}

// MaxConcurrent 返回最大并发数。
func (r *TaskRunner) MaxConcurrent() int { return r.cfg.MaxConcurrent }

// Tasks 返回已提交任务列表的副本（按提交顺序）。
func (r *TaskRunner) Tasks() []*Task {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*Task, len(r.tasks))
	copy(out, r.tasks)
	return out
}

// Run 提交一个任务并返回任务句柄。超过并发上限的任务先进入等待状态，空出槽位后自动开始。
func (r *TaskRunner) Run(cfg TaskConfig) *Task {
	if cfg.Name == "" {
		cfg.Name = filepath.Base(cfg.Command)
		if cfg.Name == "." || cfg.Name == string(filepath.Separator) || cfg.Name == "" {
			cfg.Name = cfg.Command
		}
	}
	r.mu.Lock()
	r.nextID++
	t := &Task{
		runner:   r,
		id:       r.nextID,
		cfg:      cfg,
		status:   TaskPending,
		exitCode: -1,
		buf:      newLogBuf(r.cfg.MaxLines),
		done:     make(chan struct{}),
		cancel:   make(chan struct{}),
	}
	r.tasks = append(r.tasks, t)
	r.mu.Unlock()

	r.dispatchState(t)
	r.schedule()
	return t
}

// schedule 在并发上限内按提交顺序启动等待中的任务。
func (r *TaskRunner) schedule() {
	for {
		r.mu.Lock()
		if r.closed || r.running >= r.cfg.MaxConcurrent {
			r.mu.Unlock()
			return
		}
		var next *Task
		for _, t := range r.tasks {
			if t.isPending() {
				next = t
				break
			}
		}
		if next == nil {
			r.mu.Unlock()
			return
		}
		if !next.markRunning() {
			r.mu.Unlock()
			continue
		}
		r.running++
		r.mu.Unlock()
		r.dispatchState(next)
		go r.execute(next)
	}
}

// StopAll 取消所有未结束任务（等待中直接取消，运行中走宽限 + 强杀）。
func (r *TaskRunner) StopAll() {
	for _, t := range r.Tasks() {
		t.Stop()
	}
}

func (r *TaskRunner) onTaskFinished() {
	r.mu.Lock()
	if r.running > 0 {
		r.running--
	}
	r.mu.Unlock()
	r.schedule()
}

func runOnUI(fn func()) {
	if fn == nil {
		return
	}
	if fyne.CurrentApp() == nil {
		fn()
		return
	}
	fyne.Do(fn)
}

func (r *TaskRunner) dispatchState(t *Task) {
	cb := r.cfg.OnStateChange
	if cb == nil {
		return
	}
	runOnUI(func() { cb(t) })
}

func (r *TaskRunner) dispatchExit(t *Task) {
	cb := r.cfg.OnExit
	if cb == nil {
		return
	}
	runOnUI(func() { cb(t) })
}

// Task 是一个后台任务的句柄。
type Task struct {
	runner *TaskRunner
	id     int
	cfg    TaskConfig
	buf    *logBuf
	done   chan struct{}
	cancel chan struct{}

	mu           sync.Mutex
	status       TaskStatus
	startedAt    time.Time
	endedAt      time.Time
	exitCode     int
	lineCount    int
	errMsg       string
	forceKilled  bool
	cmd          *exec.Cmd
	cancelClosed bool
}

// ID 返回任务编号（从 1 递增）。
func (t *Task) ID() int { return t.id }

// Config 返回任务配置副本。
func (t *Task) Config() TaskConfig { return t.cfg }

// Status 返回当前任务状态。
func (t *Task) Status() TaskStatus {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.status
}

func (t *Task) isPending() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.status == TaskPending
}

func (t *Task) markRunning() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.status != TaskPending {
		return false
	}
	t.status = TaskRunning
	t.startedAt = time.Now()
	return true
}

// StartedAt 返回任务开始时间（等待中为零值）。
func (t *Task) StartedAt() time.Time {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.startedAt
}

// EndedAt 返回任务结束时间（未结束为零值）。
func (t *Task) EndedAt() time.Time {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.endedAt
}

// Duration 返回任务耗时：运行中为已运行时长，已结束为起止差，等待中为 0。
func (t *Task) Duration() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.startedAt.IsZero() {
		return 0
	}
	if t.endedAt.IsZero() {
		return time.Since(t.startedAt)
	}
	return t.endedAt.Sub(t.startedAt)
}

// ExitCode 返回进程退出码；启动失败或未结束时为 -1（成功为 0）。
func (t *Task) ExitCode() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.exitCode
}

// ErrorMessage 返回失败原因（启动失败或非零退出的错误文本），成功/运行中为空。
func (t *Task) ErrorMessage() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.errMsg
}

// LineCount 返回该任务累计接收的输出行数。
func (t *Task) LineCount() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lineCount
}

// Dropped 返回该任务日志缓冲因超出上限丢弃的最旧行数。
func (t *Task) Dropped() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.buf.dropped
}

// Lines 返回该任务日志缓冲的副本（按时间先后）。
func (t *Task) Lines() []LogLine {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.buf.lines()
}

// ForceKilled 返回任务是否因取消宽限超时被强制终止。
func (t *Task) ForceKilled() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.forceKilled
}

// Done 返回任务结束信号通道（任务进入终态并完成回调投递前关闭）。
func (t *Task) Done() <-chan struct{} { return t.done }

// Stop 请求取消任务：等待中立即变为已取消；运行中立即标记已取消，宽限 300ms 后
// 若进程仍未退出则强制结束整个进程树。
func (t *Task) Stop() {
	t.mu.Lock()
	switch t.status {
	case TaskPending:
		t.status = TaskCanceled
		t.endedAt = time.Now()
		t.mu.Unlock()
		t.runner.dispatchState(t)
		t.runner.dispatchExit(t)
		close(t.done)
		return
	case TaskRunning:
		t.status = TaskCanceled
		if !t.cancelClosed {
			close(t.cancel)
			t.cancelClosed = true
		}
		t.mu.Unlock()
		t.runner.dispatchState(t)
		go t.killAfterGrace()
	default:
		t.mu.Unlock()
	}
}

// killAfterGrace 等待 300ms 宽限期，进程仍未退出则强杀进程树。
func (t *Task) killAfterGrace() {
	timer := time.NewTimer(300 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-t.done:
		return
	case <-timer.C:
	}
	t.mu.Lock()
	if t.status != TaskCanceled {
		t.mu.Unlock()
		return
	}
	cmd := t.cmd
	if cmd != nil && cmd.Process != nil {
		t.forceKilled = true
	}
	t.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		killProcessTree(cmd)
	}
}

// Retry 使用相同配置重新提交一个新任务。
func (t *Task) Retry() *Task {
	return t.runner.Run(t.cfg)
}

// execute 真正启动子进程、读取 stdout/stderr、合帧写缓冲并等待退出。
func (r *TaskRunner) execute(t *Task) {
	cmd := exec.Command(t.cfg.Command, t.cfg.Args...)
	if t.cfg.Dir != "" {
		cmd.Dir = t.cfg.Dir
	}
	if len(t.cfg.Env) > 0 {
		cmd.Env = append(os.Environ(), t.cfg.Env...)
	}
	configureProcessGroup(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		r.finish(t, -1, fmt.Errorf("创建 stdout 管道失败: %w", err))
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		r.finish(t, -1, fmt.Errorf("创建 stderr 管道失败: %w", err))
		return
	}
	if err := cmd.Start(); err != nil {
		r.finish(t, -1, fmt.Errorf("启动失败: %w", err))
		return
	}
	t.mu.Lock()
	t.cmd = cmd
	canceled := t.status == TaskCanceled
	t.mu.Unlock()
	if canceled {
		go t.killAfterGrace()
	}

	linesCh := make(chan LogLine, 2048)
	var wg sync.WaitGroup
	scan := func(rd io.Reader, src LogSource, level LogLevel) {
		defer wg.Done()
		br := bufio.NewReaderSize(rd, 1024*1024)
		for {
			raw, rerr := br.ReadString('\n')
			if len(raw) > 0 {
				text := strings.TrimRight(raw, "\r\n")
				lvl := level
				if src == LogStderr && strings.Contains(strings.ToLower(text), "error") {
					lvl = LogError
				}
				select {
				case linesCh <- LogLine{Time: time.Now(), Level: lvl, Source: src, Text: text}:
				case <-t.done:
					return
				}
			}
			if rerr != nil {
				return
			}
		}
	}
	wg.Add(2)
	go scan(stdout, LogStdout, LogInfo)
	go scan(stderr, LogStderr, LogWarn)

	batcherDone := make(chan struct{})
	go func() {
		defer close(batcherDone)
		frame := make([]LogLine, 0, 256)
		ticker := time.NewTicker(33 * time.Millisecond)
		defer ticker.Stop()
		flush := func() {
			if len(frame) == 0 {
				return
			}
			batch := append([]LogLine(nil), frame...)
			frame = frame[:0]
			runOnUI(func() {
				t.mu.Lock()
				for _, ln := range batch {
					t.buf.append(ln)
					t.lineCount++
				}
				t.mu.Unlock()
				if cb := r.cfg.OnLine; cb != nil {
					for _, ln := range batch {
						cb(t, ln)
					}
				}
			})
		}
		for {
			select {
			case ln, ok := <-linesCh:
				if !ok {
					flush()
					return
				}
				frame = append(frame, ln)
			case <-ticker.C:
				flush()
			}
		}
	}()

	wg.Wait()
	close(linesCh)
	<-batcherDone
	waitErr := cmd.Wait()

	var exitCode int
	var runErr error
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
		runErr = waitErr
	} else {
		exitCode = 0
	}
	r.finish(t, exitCode, runErr)
}

// finish 落地终态并释放并发槽位。
func (r *TaskRunner) finish(t *Task, exitCode int, runErr error) {
	t.mu.Lock()
	t.endedAt = time.Now()
	if t.status != TaskCanceled {
		if runErr != nil {
			t.status = TaskFailed
			t.errMsg = runErr.Error()
		} else {
			t.status = TaskSucceeded
		}
	} else if runErr != nil {
		t.errMsg = runErr.Error()
	}
	if exitCode < 0 && t.status != TaskFailed && t.status != TaskCanceled {
		exitCode = -1
	}
	t.exitCode = exitCode
	t.cmd = nil
	t.mu.Unlock()

	r.dispatchState(t)
	r.dispatchExit(t)
	close(t.done)
	r.onTaskFinished()
}
