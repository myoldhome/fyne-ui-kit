// Package automation 为桌面 UI 提供可被测试、外部 Agent 与内置 AI 共用的语义命令层：
// 统一命令注册表、结构化结果、动作 trace 以及本地桥接协议。
//
// 该包只依赖标准库，不直接依赖 Fyne；具体 UI 应用（如 Showcase）负责把
// 命令处理函数绑定到自己的状态与控件上。
package automation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// SchemaVersion 是语义快照与追踪包的结构版本。
const SchemaVersion = 1

// Error 是命令层可序列化的业务错误。
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Code + ": " + e.Message
}

// Errorf 创建带稳定错误码的业务错误。
func Errorf(code, format string, args ...any) error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// AsError 把任意错误规范化为 *Error；未知错误归为 INTERNAL_ERROR。
func AsError(err error) *Error {
	if err == nil {
		return nil
	}
	var ae *Error
	if errors.As(err, &ae) {
		return ae
	}
	return &Error{Code: "INTERNAL_ERROR", Message: err.Error()}
}

// Args 是命令的 JSON 对象参数。
type Args map[string]any

// Has 返回参数是否显式存在。
func (a Args) Has(key string) bool {
	if a == nil {
		return false
	}
	_, ok := a[key]
	return ok
}

// String 读取必需字符串参数。
func (a Args) String(key string) (string, error) {
	if a == nil || !a.Has(key) {
		return "", Errorf("INVALID_PARAMS", "缺少参数 %q", key)
	}
	v, ok := a[key].(string)
	if !ok {
		return "", Errorf("INVALID_PARAMS", "参数 %q 必须是字符串", key)
	}
	return v, nil
}

// OptionalString 读取可选字符串参数，缺省或 nil 时返回 def。
func (a Args) OptionalString(key, def string) string {
	if a == nil {
		return def
	}
	v, ok := a[key]
	if !ok || v == nil {
		return def
	}
	if s, ok := v.(string); ok {
		return s
	}
	return def
}

// Bool 读取布尔参数，也接受字符串 "true"/"false"。
func (a Args) Bool(key string, def bool) bool {
	if a == nil {
		return def
	}
	v, ok := a[key]
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "true", "1", "yes":
			return true
		case "false", "0", "no":
			return false
		}
	}
	return def
}

// Int 读取整数参数（JSON 解码后为 float64，也接受直接传入的整型）。
func (a Args) Int(key string, def int) int {
	if a == nil {
		return def
	}
	v, ok := a[key]
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case json.Number:
		if n, err := t.Int64(); err == nil {
			return int(n)
		}
	}
	return def
}

// CloneArgs 返回参数副本，避免调用方后续修改影响 trace。
func CloneArgs(a Args) Args {
	if len(a) == 0 {
		return nil
	}
	out := make(Args, len(a))
	for k, v := range a {
		out[k] = v
	}
	return out
}

// Handler 是命令处理函数。它由应用在 UI 线程上执行（HTTP 服务负责调度）。
type Handler func(ctx context.Context, args Args) (any, error)

// Command 描述一个可被 UI、测试与 Agent 调用的语义命令。
type Command struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Mutating    bool           `json:"mutating"`
	InputSchema map[string]any `json:"inputSchema"`
	Handler     Handler        `json:"-"`
}

// Event 是一条动作 trace 记录。
type Event struct {
	Seq          uint64         `json:"seq"`
	Time         string         `json:"time"`
	Source       string         `json:"source"`
	Command      string         `json:"command"`
	Target       string         `json:"target,omitempty"`
	Args         map[string]any `json:"args,omitempty"`
	OK           bool           `json:"ok"`
	StateVersion uint64         `json:"stateVersion"`
	DurationMs   float64        `json:"durationMs"`
	Error        *Error         `json:"error,omitempty"`
}

// Result 是命令执行的统一结果。
type Result struct {
	OK           bool    `json:"ok"`
	StateVersion uint64  `json:"stateVersion"`
	Data         any     `json:"data,omitempty"`
	Events       []Event `json:"events,omitempty"`
	Error        *Error  `json:"error,omitempty"`
}

// Node 是语义快照中的一个可寻址 UI 节点。
type Node struct {
	ID      string         `json:"id"`
	Role    string         `json:"role"`
	Name    string         `json:"name,omitempty"`
	Value   any            `json:"value,omitempty"`
	Enabled bool           `json:"enabled"`
	Actions []string       `json:"actions,omitempty"`
	Options []string       `json:"options,omitempty"`
	State   map[string]any `json:"state,omitempty"`
}

// Overlays 记录当前打开的浮层数量。
type Overlays struct {
	Modals        int `json:"modals"`
	Drawers       int `json:"drawers"`
	Popovers      int `json:"popovers"`
	Notifications int `json:"notifications"`
}

// Snapshot 是 UI 的语义快照；Agent 通过语义 ID 而非屏幕坐标操作界面。
type Snapshot struct {
	Kind          string   `json:"kind"`
	SchemaVersion int      `json:"schemaVersion"`
	StateVersion  uint64   `json:"stateVersion"`
	Page          string   `json:"page"`
	PageLabel     string   `json:"pageLabel,omitempty"`
	Theme         string   `json:"theme"`
	ThemeMode     string   `json:"themeMode,omitempty"`
	SidebarHidden bool     `json:"sidebarHidden"`
	Overlays      Overlays `json:"overlays"`
	Nodes         []Node   `json:"nodes"`
	GeneratedAt   string   `json:"generatedAt"`
}

// Trace 是固定容量的动作环形记录。
type Trace struct {
	mu     sync.Mutex
	cap    int
	seq    uint64
	events []Event
}

// NewTrace 创建容量为 capacity 的 trace；capacity <= 0 时使用 500。
func NewTrace(capacity int) *Trace {
	if capacity <= 0 {
		capacity = 500
	}
	return &Trace{cap: capacity}
}

// Add 追加一条事件并分配递增序号；超出容量时丢弃最旧记录。
func (t *Trace) Add(ev Event) Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.seq++
	ev.Seq = t.seq
	if ev.Args != nil {
		ev.Args = CloneArgs(ev.Args)
	}
	t.events = append(t.events, ev)
	if len(t.events) > t.cap {
		t.events = append([]Event(nil), t.events[len(t.events)-t.cap:]...)
	}
	return ev
}

// List 返回序号大于 afterSeq 的事件副本；limit > 0 时截断数量。
func (t *Trace) List(afterSeq uint64, limit int) []Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]Event, 0, len(t.events))
	for _, ev := range t.events {
		if ev.Seq <= afterSeq {
			continue
		}
		out = append(out, cloneEvent(ev))
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

// All 返回当前保留的全部事件副本。
func (t *Trace) All() []Event { return t.List(0, 0) }

// LastError 返回最近一条失败事件，没有时返回 nil。
func (t *Trace) LastError() *Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i := len(t.events) - 1; i >= 0; i-- {
		if !t.events[i].OK {
			ev := cloneEvent(t.events[i])
			return &ev
		}
	}
	return nil
}

// Clear 清空事件列表，但保留序号单调递增。
func (t *Trace) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.events = nil
}

func cloneEvent(ev Event) Event {
	if ev.Args != nil {
		ev.Args = CloneArgs(ev.Args)
	}
	if ev.Error != nil {
		e := *ev.Error
		ev.Error = &e
	}
	return ev
}

// Registry 管理命令、状态版本、trace 与录制回放。
type Registry struct {
	execMu sync.Mutex

	mu       sync.Mutex
	commands map[string]Command
	order    []string
	version  uint64
	trace    *Trace
	clock    func() time.Time

	// 录制与回放状态（受 mu 保护）。
	pending         *Recording
	lastRecording   *Recording
	lastReplay      *ReplayReport
	captureBaseline func() any
	restoreBaseline func(json.RawMessage) error
}

// execTokenKey 标记当前 context 已经由本 Registry 持有执行锁，
// 允许 replay 等受控命令在同一临界区内递归调用子命令而不重复加锁。
type execTokenKey struct{}

// NewRegistry 创建空注册表。
func NewRegistry() *Registry {
	return newRegistry(time.Now, 500)
}

func newRegistry(clock func() time.Time, traceCap int) *Registry {
	return &Registry{
		commands: map[string]Command{},
		trace:    NewTrace(traceCap),
		clock:    clock,
	}
}

// Register 注册命令；重名、空名称或空处理器返回错误。
func (r *Registry) Register(cmd Command) error {
	if strings.TrimSpace(cmd.Name) == "" {
		return Errorf("INVALID_COMMAND", "命令名称不能为空")
	}
	if cmd.Handler == nil {
		return Errorf("INVALID_COMMAND", "命令 %q 缺少处理函数", cmd.Name)
	}
	if cmd.InputSchema == nil {
		cmd.InputSchema = map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.commands[cmd.Name]; exists {
		return Errorf("DUPLICATE_COMMAND", "命令 %q 已注册", cmd.Name)
	}
	r.commands[cmd.Name] = cmd
	r.order = append(r.order, cmd.Name)
	return nil
}

// Commands 返回按注册顺序排列的命令描述（不含处理函数）。
func (r *Registry) Commands() []Command {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Command, 0, len(r.order))
	for _, name := range r.order {
		cmd := r.commands[name]
		cmd.Handler = nil
		out = append(out, cmd)
	}
	return out
}

// Lookup 返回指定命令的描述副本。
func (r *Registry) Lookup(name string) (Command, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cmd, ok := r.commands[name]
	if !ok {
		return Command{}, false
	}
	cmd.Handler = nil
	return cmd, true
}

// Version 返回当前状态版本。
func (r *Registry) Version() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.version
}

// Trace 返回动作 trace。
func (r *Registry) Trace() *Trace { return r.trace }

// enterExec 获取执行锁；若 context 已携带本 Registry 的执行令牌（回放子命令），
// 则复用外层临界区，避免重复加锁死锁。
func (r *Registry) enterExec(ctx context.Context) func() {
	if ctx != nil && ctx.Value(execTokenKey{}) == r {
		return func() {}
	}
	r.execMu.Lock()
	return r.execMu.Unlock
}

// Invoke 同步执行一条命令并记录 trace。
// 命令串行执行，保证状态版本、副作用与 trace 顺序一致。
func (r *Registry) Invoke(ctx context.Context, source, method string, args Args) Result {
	if ctx == nil {
		ctx = context.Background()
	}
	if source == "" {
		source = "direct"
	}
	if args == nil {
		args = Args{}
	}
	unlock := r.enterExec(ctx)
	defer unlock()
	execCtx := context.WithValue(ctx, execTokenKey{}, r)

	start := r.clock()
	r.mu.Lock()
	cmd, ok := r.commands[method]
	version := r.version
	r.mu.Unlock()

	if !ok {
		ae := AsError(Errorf("UNKNOWN_COMMAND", "未知命令 %q", method))
		ev := r.trace.Add(Event{
			Time:         start.Format(time.RFC3339Nano),
			Source:       source,
			Command:      method,
			Args:         CloneArgs(args),
			OK:           false,
			StateVersion: version,
			DurationMs:   elapsedMs(start, r.clock()),
			Error:        ae,
		})
		return Result{OK: false, StateVersion: version, Events: []Event{ev}, Error: ae}
	}

	versionBefore := version
	data, err := safeCall(execCtx, cmd.Handler, args)
	duration := elapsedMs(start, r.clock())
	if err != nil {
		ae := AsError(err)
		ev := r.trace.Add(Event{
			Time:         start.Format(time.RFC3339Nano),
			Source:       source,
			Command:      method,
			Target:       args.OptionalString("target", ""),
			Args:         CloneArgs(args),
			OK:           false,
			StateVersion: version,
			DurationMs:   duration,
			Error:        ae,
		})
		return Result{OK: false, StateVersion: version, Events: []Event{ev}, Error: ae}
	}

	if cmd.Mutating {
		r.mu.Lock()
		r.version++
		version = r.version
		r.mu.Unlock()
	}
	ev := r.trace.Add(Event{
		Time:         start.Format(time.RFC3339Nano),
		Source:       source,
		Command:      method,
		Target:       args.OptionalString("target", ""),
		Args:         CloneArgs(args),
		OK:           true,
		StateVersion: version,
		DurationMs:   duration,
	})
	if cmd.Mutating {
		r.appendRecordedStep(source, method, args, versionBefore, version, duration)
	}
	return Result{OK: true, StateVersion: version, Data: data, Events: []Event{ev}}
}

func safeCall(ctx context.Context, h Handler, args Args) (data any, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = Errorf("INTERNAL_ERROR", "命令处理异常：%v", rec)
		}
	}()
	return h(ctx, args)
}

func elapsedMs(start, end time.Time) float64 {
	d := end.Sub(start)
	return float64(d.Microseconds()) / 1000.0
}

// MarshalJSONString 将任意值编码为紧凑 JSON 文本，便于日志与协议桥接。
func MarshalJSONString(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%q", fmt.Sprint(v))
	}
	return string(b)
}
