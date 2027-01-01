package automation

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MaxReplaySteps 是单次回放允许的最大步骤数，避免录制文件造成无界执行。
const MaxReplaySteps = 1000

// RecordedStep 是录制期间成功执行的会修改状态命令。
type RecordedStep struct {
	Index              int            `json:"index"`
	Command            string         `json:"command"`
	Args               map[string]any `json:"args,omitempty"`
	Target             string         `json:"target,omitempty"`
	StateVersionBefore uint64         `json:"stateVersionBefore"`
	StateVersionAfter  uint64         `json:"stateVersionAfter"`
	DurationMs         float64        `json:"durationMs"`
}

// Recording 是一次动作录制：包含可选的界面基线快照与按顺序记录的步骤。
type Recording struct {
	SchemaVersion       int             `json:"schemaVersion"`
	ID                  string          `json:"id"`
	StartedAt           string          `json:"startedAt"`
	StoppedAt           string          `json:"stoppedAt,omitempty"`
	Source              string          `json:"source,omitempty"`
	InitialStateVersion uint64          `json:"initialStateVersion"`
	FinalStateVersion   uint64          `json:"finalStateVersion"`
	Baseline            json.RawMessage `json:"baseline,omitempty"`
	Steps               []RecordedStep  `json:"steps"`
}

// RecordingStatus 描述录制与最近一次回放状态。
type RecordingStatus struct {
	Active              bool          `json:"active"`
	ID                  string        `json:"id,omitempty"`
	StartedAt           string        `json:"startedAt,omitempty"`
	StepCount           int           `json:"stepCount"`
	InitialStateVersion uint64        `json:"initialStateVersion,omitempty"`
	CurrentStateVersion uint64        `json:"currentStateVersion"`
	LastRecordingID     string        `json:"lastRecordingId,omitempty"`
	LastRecordingSteps  int           `json:"lastRecordingSteps,omitempty"`
	LastReplay          *ReplayReport `json:"lastReplay,omitempty"`
}

// ReplayOptions 控制回放行为。
type ReplayOptions struct {
	// Source 是回放子命令的 trace 来源，默认 replay。
	Source string
	// RestoreBaseline 为 true 且录制包含基线时，在回放前调用应用的恢复钩子。
	RestoreBaseline bool
}

// ReplayStepResult 是单步回放结果。
type ReplayStepResult struct {
	Index        int            `json:"index"`
	Command      string         `json:"command"`
	Args         map[string]any `json:"args,omitempty"`
	OK           bool           `json:"ok"`
	StateVersion uint64         `json:"stateVersion"`
	DurationMs   float64        `json:"durationMs"`
	Error        *Error         `json:"error,omitempty"`
}

// ReplayReport 是一次回放的完整报告。
type ReplayReport struct {
	OK                bool               `json:"ok"`
	Total             int                `json:"total"`
	Executed          int                `json:"executed"`
	FailedAt          int                `json:"failedAt,omitempty"`
	RestoredBaseline  bool               `json:"restoredBaseline"`
	InitialVersion    uint64             `json:"initialVersion"`
	FinalStateVersion uint64             `json:"finalStateVersion"`
	Steps             []ReplayStepResult `json:"steps"`
	Error             *Error             `json:"error,omitempty"`
}

func isSessionCommand(name string) bool {
	return strings.HasPrefix(name, "record_") || strings.HasPrefix(name, "replay_")
}

func objectSchema(props map[string]any, required ...string) map[string]any {
	schema := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func cloneArgsMap(a map[string]any) map[string]any {
	if len(a) == 0 {
		return nil
	}
	out := make(map[string]any, len(a))
	for k, v := range a {
		out[k] = v
	}
	return out
}

func cloneRecording(rec Recording) Recording {
	out := rec
	if len(rec.Baseline) > 0 {
		out.Baseline = append(json.RawMessage(nil), rec.Baseline...)
	}
	if rec.Steps != nil {
		out.Steps = make([]RecordedStep, len(rec.Steps))
		for i, step := range rec.Steps {
			cp := step
			cp.Args = cloneArgsMap(step.Args)
			out.Steps[i] = cp
		}
	}
	return out
}

func cloneReplayReport(rep *ReplayReport) *ReplayReport {
	if rep == nil {
		return nil
	}
	out := *rep
	if rep.Steps != nil {
		out.Steps = make([]ReplayStepResult, len(rep.Steps))
		for i, step := range rep.Steps {
			cp := step
			cp.Args = cloneArgsMap(step.Args)
			if step.Error != nil {
				e := *step.Error
				cp.Error = &e
			}
			out.Steps[i] = cp
		}
	}
	if rep.Error != nil {
		e := *rep.Error
		out.Error = &e
	}
	return &out
}

func newRecordingID(now time.Time) string {
	buf := make([]byte, 3)
	if _, err := rand.Read(buf); err == nil {
		return fmt.Sprintf("rec-%s-%s", now.Format("20060102-150405"), hex.EncodeToString(buf))
	}
	return fmt.Sprintf("rec-%s-%06d", now.Format("20060102-150405"), now.UnixNano()%1_000_000)
}

// SetBaselineHooks 设置录制基线钩子：capture 在 record_start 时采集应用状态，
// restore 在 replay_run 恢复基线时调用。两者均在 UI 线程/调用协程上执行。
func (r *Registry) SetBaselineHooks(capture func() any, restore func(json.RawMessage) error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.captureBaseline = capture
	r.restoreBaseline = restore
}

// StartRecording 开始一次新的录制；已有录制在进行时返回 RECORDING_ACTIVE。
func (r *Registry) StartRecording() (Recording, error) {
	r.mu.Lock()
	if r.pending != nil {
		r.mu.Unlock()
		return Recording{}, Errorf("RECORDING_ACTIVE", "已有录制正在进行（%s）", r.pending.ID)
	}
	capture := r.captureBaseline
	r.mu.Unlock()

	var baseline json.RawMessage
	if capture != nil {
		raw, err := json.Marshal(capture())
		if err != nil {
			return Recording{}, Errorf("RECORDING_FAILED", "采集基线状态失败：%v", err)
		}
		baseline = raw
	}

	now := r.clock()
	rec := Recording{
		SchemaVersion: SchemaVersion,
		ID:            newRecordingID(now),
		StartedAt:     now.Format(time.RFC3339Nano),
		Baseline:      baseline,
		Steps:         []RecordedStep{},
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending != nil {
		return Recording{}, Errorf("RECORDING_ACTIVE", "已有录制正在进行（%s）", r.pending.ID)
	}
	rec.InitialStateVersion = r.version
	r.pending = &rec
	return cloneRecording(rec), nil
}

// StopRecording 结束当前录制并保存为最近一次录制；没有录制在进行时返回 RECORDING_NOT_ACTIVE。
func (r *Registry) StopRecording() (Recording, error) {
	now := r.clock()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending == nil {
		return Recording{}, Errorf("RECORDING_NOT_ACTIVE", "当前没有进行中的录制")
	}
	rec := cloneRecording(*r.pending)
	rec.StoppedAt = now.Format(time.RFC3339Nano)
	rec.FinalStateVersion = r.version
	r.pending = nil
	saved := cloneRecording(rec)
	r.lastRecording = &saved
	return rec, nil
}

// CancelRecording 丢弃当前录制，不覆盖最近一次已完成的录制。
func (r *Registry) CancelRecording() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending == nil {
		return Errorf("RECORDING_NOT_ACTIVE", "当前没有进行中的录制")
	}
	r.pending = nil
	return nil
}

// LastRecording 返回最近一次完成录制的副本。
func (r *Registry) LastRecording() (Recording, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.lastRecording == nil {
		return Recording{}, false
	}
	return cloneRecording(*r.lastRecording), true
}

// RecordingStatus 返回录制与最近回放状态。
func (r *Registry) RecordingStatus() RecordingStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	st := RecordingStatus{
		CurrentStateVersion: r.version,
		LastReplay:          cloneReplayReport(r.lastReplay),
	}
	if r.pending != nil {
		st.Active = true
		st.ID = r.pending.ID
		st.StartedAt = r.pending.StartedAt
		st.StepCount = len(r.pending.Steps)
		st.InitialStateVersion = r.pending.InitialStateVersion
	}
	if r.lastRecording != nil {
		st.LastRecordingID = r.lastRecording.ID
		st.LastRecordingSteps = len(r.lastRecording.Steps)
	}
	return st
}

func (r *Registry) appendRecordedStep(source, method string, args Args, versionBefore, versionAfter uint64, durationMs float64) {
	if source == "replay" || isSessionCommand(method) {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending == nil {
		return
	}
	step := RecordedStep{
		Index:              len(r.pending.Steps) + 1,
		Command:            method,
		Args:               cloneArgsMap(args),
		Target:             args.OptionalString("target", ""),
		StateVersionBefore: versionBefore,
		StateVersionAfter:  versionAfter,
		DurationMs:         durationMs,
	}
	r.pending.Steps = append(r.pending.Steps, step)
}

// Replay 按默认选项回放录制：来源 replay，并在录制包含基线时先恢复基线。
func (r *Registry) Replay(ctx context.Context, rec Recording) ReplayReport {
	return r.ReplayWithOptions(ctx, rec, ReplayOptions{Source: "replay", RestoreBaseline: true})
}

// ReplayWithOptions 顺序重放录制步骤；遇到首个失败步骤即停止，并返回完整报告。
// 该函数可在 replay_run 命令处理函数内调用（通过执行令牌复用外层锁）。
func (r *Registry) ReplayWithOptions(ctx context.Context, rec Recording, opts ReplayOptions) ReplayReport {
	if ctx == nil {
		ctx = context.Background()
	}
	source := strings.TrimSpace(opts.Source)
	if source == "" {
		source = "replay"
	}
	unlock := r.enterExec(ctx)
	defer unlock()
	execCtx := context.WithValue(ctx, execTokenKey{}, r)

	initialVersion := r.Version()
	report := ReplayReport{
		Total:          len(rec.Steps),
		InitialVersion: initialVersion,
		Steps:          make([]ReplayStepResult, 0, len(rec.Steps)),
	}
	finish := func() ReplayReport {
		report.FinalStateVersion = r.Version()
		r.mu.Lock()
		r.lastReplay = cloneReplayReport(&report)
		r.mu.Unlock()
		return report
	}
	fail := func(code, format string, args ...any) ReplayReport {
		ae := AsError(Errorf(code, format, args...))
		report.OK = false
		report.Error = ae
		return finish()
	}
	if rec.SchemaVersion != 0 && rec.SchemaVersion != SchemaVersion {
		return fail("REPLAY_INVALID", "不支持的录制结构版本 %d（当前 %d）", rec.SchemaVersion, SchemaVersion)
	}
	if len(rec.Steps) == 0 {
		return fail("REPLAY_INVALID", "录制不包含任何可回放步骤")
	}
	if len(rec.Steps) > MaxReplaySteps {
		return fail("REPLAY_TOO_LARGE", "录制包含 %d 步，超过上限 %d", len(rec.Steps), MaxReplaySteps)
	}

	if opts.RestoreBaseline && len(rec.Baseline) > 0 {
		r.mu.Lock()
		restore := r.restoreBaseline
		r.mu.Unlock()
		if restore != nil {
			if err := restore(append(json.RawMessage(nil), rec.Baseline...)); err != nil {
				report.FailedAt = 0
				return fail("REPLAY_RESET_FAILED", "恢复录制基线失败：%v", err)
			}
			report.RestoredBaseline = true
		}
	}

	for i, step := range rec.Steps {
		idx := i + 1
		command := strings.TrimSpace(step.Command)
		if command == "" {
			report.FailedAt = idx
			return fail("REPLAY_INVALID", "第 %d 步缺少命令名", idx)
		}
		if isSessionCommand(command) {
			report.FailedAt = idx
			return fail("REPLAY_INVALID", "第 %d 步命令 %q 不允许在回放中执行", idx, command)
		}
		args := CloneArgs(step.Args)
		if args == nil {
			args = Args{}
		}
		res := r.Invoke(execCtx, source, command, args)
		stepResult := ReplayStepResult{
			Index:        idx,
			Command:      command,
			Args:         cloneArgsMap(args),
			OK:           res.OK,
			StateVersion: res.StateVersion,
		}
		if len(res.Events) > 0 {
			stepResult.DurationMs = res.Events[len(res.Events)-1].DurationMs
		}
		if !res.OK {
			stepResult.Error = res.Error
			report.Steps = append(report.Steps, stepResult)
			report.FailedAt = idx
			msg := "未知错误"
			if res.Error != nil {
				msg = fmt.Sprintf("%s：%s", res.Error.Code, res.Error.Message)
			}
			return fail("REPLAY_FAILED", "第 %d 步 %s 失败（%s）", idx, command, msg)
		}
		report.Steps = append(report.Steps, stepResult)
		report.Executed++
	}
	report.OK = true
	return finish()
}

// DefaultRecordingDir 返回默认录制保存目录，可用 FYNEUI_RECORDING_DIR 覆盖。
func DefaultRecordingDir() string {
	if env := strings.TrimSpace(os.Getenv("FYNEUI_RECORDING_DIR")); env != "" {
		return env
	}
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "fyne-ui-kit", "recordings")
}

// SaveRecording 原子写入录制文件（权限 0600）。
func SaveRecording(path string, rec Recording) error {
	if strings.TrimSpace(path) == "" {
		return Errorf("INVALID_RECORDING_PATH", "录制文件路径不能为空")
	}
	if rec.SchemaVersion == 0 {
		rec.SchemaVersion = SchemaVersion
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return Errorf("RECORDING_WRITE_FAILED", "创建录制目录失败：%v", err)
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return Errorf("RECORDING_WRITE_FAILED", "编码录制失败：%v", err)
	}
	data = append(data, '\n')
	tmp := fmt.Sprintf("%s.tmp-%d", path, os.Getpid())
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return Errorf("RECORDING_WRITE_FAILED", "写入录制临时文件失败：%v", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return Errorf("RECORDING_WRITE_FAILED", "替换录制文件失败：%v", err)
	}
	return nil
}

// LoadRecording 读取并解析录制文件。
func LoadRecording(path string) (Recording, error) {
	if strings.TrimSpace(path) == "" {
		return Recording{}, Errorf("INVALID_RECORDING_PATH", "录制文件路径不能为空")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Recording{}, Errorf("RECORDING_READ_FAILED", "读取录制文件 %s 失败：%v", path, err)
	}
	var rec Recording
	if err := json.Unmarshal(data, &rec); err != nil {
		return Recording{}, Errorf("RECORDING_INVALID", "解析录制文件 %s 失败：%v", path, err)
	}
	if rec.SchemaVersion == 0 {
		rec.SchemaVersion = SchemaVersion
	}
	if rec.SchemaVersion != SchemaVersion {
		return Recording{}, Errorf("RECORDING_INVALID", "录制文件 %s 的结构版本 %d 不受支持（当前 %d）", path, rec.SchemaVersion, SchemaVersion)
	}
	return rec, nil
}

// RegisterSessionCommands 为注册表添加录制/回放会话命令。
// 这些命令应只在应用初始化时调用一次。
func RegisterSessionCommands(reg *Registry) error {
	if reg == nil {
		return Errorf("INVALID_REGISTRY", "Registry 不能为空")
	}
	cmds := []Command{
		{
			Name:        "record_start",
			Description: "开始录制语义命令（记录之后成功的状态修改命令与可选界面基线）；已有录制进行时返回 RECORDING_ACTIVE。",
			InputSchema: objectSchema(map[string]any{}),
			Handler: func(_ context.Context, _ Args) (any, error) {
				rec, err := reg.StartRecording()
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"active":              true,
					"id":                  rec.ID,
					"startedAt":           rec.StartedAt,
					"initialStateVersion": rec.InitialStateVersion,
				}, nil
			},
		},
		{
			Name:        "record_stop",
			Description: "停止当前录制并返回录制对象（id、初始/最终状态版本、基线、steps）；可保存为 JSON 用于回放。",
			InputSchema: objectSchema(map[string]any{}),
			Handler: func(_ context.Context, _ Args) (any, error) {
				rec, err := reg.StopRecording()
				if err != nil {
					return nil, err
				}
				return rec, nil
			},
		},
		{
			Name:        "record_cancel",
			Description: "取消当前进行中的录制，不覆盖最近一次已完成录制。",
			InputSchema: objectSchema(map[string]any{}),
			Handler: func(_ context.Context, _ Args) (any, error) {
				if err := reg.CancelRecording(); err != nil {
					return nil, err
				}
				return map[string]any{"cancelled": true}, nil
			},
		},
		{
			Name:        "record_status",
			Description: "查询录制状态：是否正在录制、当前步骤数、最近一次录制摘要与最近一次回放报告。",
			InputSchema: objectSchema(map[string]any{}),
			Handler: func(_ context.Context, _ Args) (any, error) {
				return reg.RecordingStatus(), nil
			},
		},
		{
			Name:        "replay_run",
			Description: "回放录制：可传入 recording 对象，缺省使用最近一次 record_stop 的录制；默认先恢复录制基线（resetBaseline=true），按顺序执行步骤并在首个失败处停止。",
			InputSchema: objectSchema(map[string]any{
				"recording": map[string]any{
					"type":        "object",
					"description": "录制对象（record_stop 返回的 JSON）；省略时使用当前服务最近一次完成的录制",
				},
				"resetBaseline": map[string]any{
					"type":        "boolean",
					"description": "回放前是否恢复录制时保存的界面基线，默认 true（若无基线钩子则自动跳过）",
				},
			}),
			Handler: func(ctx context.Context, args Args) (any, error) {
				var rec Recording
				if args.Has("recording") && args["recording"] != nil {
					if err := DecodeData(args["recording"], &rec); err != nil {
						return nil, Errorf("INVALID_PARAMS", "recording 参数无效：%v", err)
					}
					if rec.SchemaVersion == 0 {
						rec.SchemaVersion = SchemaVersion
					}
				} else {
					last, ok := reg.LastRecording()
					if !ok {
						return nil, Errorf("RECORDING_NOT_FOUND", "没有可回放的录制，请先 record_start / record_stop 或传入 recording")
					}
					rec = last
				}
				report := reg.ReplayWithOptions(ctx, rec, ReplayOptions{
					Source:          "replay",
					RestoreBaseline: args.Bool("resetBaseline", true),
				})
				if !report.OK {
					ae := report.Error
					if ae == nil {
						ae = &Error{Code: "REPLAY_FAILED", Message: "回放失败"}
					}
					return nil, ae
				}
				return report, nil
			},
		},
	}
	for _, cmd := range cmds {
		if err := reg.Register(cmd); err != nil {
			return err
		}
	}
	return nil
}
