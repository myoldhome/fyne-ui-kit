package automation

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newRecordingRegistry(t *testing.T) (*Registry, *int) {
	t.Helper()
	now := time.Unix(1700000000, 0)
	reg := newRegistry(func() time.Time {
		now = now.Add(5 * time.Millisecond)
		return now
	}, 200)
	counter := 0
	_ = reg.Register(Command{
		Name:     "inc",
		Mutating: true,
		InputSchema: objectSchema(map[string]any{
			"delta": map[string]any{"type": "integer"},
		}),
		Handler: func(_ context.Context, args Args) (any, error) {
			counter += args.Int("delta", 1)
			return map[string]any{"counter": counter}, nil
		},
	})
	_ = reg.Register(Command{
		Name: "read",
		Handler: func(_ context.Context, _ Args) (any, error) {
			return map[string]any{"counter": counter}, nil
		},
	})
	_ = reg.Register(Command{
		Name:     "fail",
		Mutating: true,
		Handler: func(_ context.Context, _ Args) (any, error) {
			return nil, Errorf("BAD_STATE", "按录制要求失败")
		},
	})
	reg.SetBaselineHooks(
		func() any { return map[string]any{"counter": counter} },
		func(raw json.RawMessage) error {
			var b struct {
				Counter int `json:"counter"`
			}
			if err := json.Unmarshal(raw, &b); err != nil {
				return err
			}
			counter = b.Counter
			return nil
		},
	)
	if err := RegisterSessionCommands(reg); err != nil {
		t.Fatalf("注册会话命令失败：%v", err)
	}
	return reg, &counter
}

func TestRecordingCapturesMutatingStepsAndSkipsControl(t *testing.T) {
	reg, counter := newRecordingRegistry(t)

	if res := reg.Invoke(context.Background(), "test", "inc", Args{"delta": 1}); !res.OK || *counter != 1 {
		t.Fatalf("预置 inc 失败：%+v counter=%d", res, *counter)
	}
	// 非录制状态下的操作不应出现在录制里。
	start := reg.Invoke(context.Background(), "test", "record_start", nil)
	if !start.OK {
		t.Fatalf("record_start 失败：%+v", start)
	}
	startData, _ := start.Data.(map[string]any)
	if startData["active"] != true || startData["initialStateVersion"] != uint64(1) || startData["id"] == "" {
		t.Fatalf("record_start 返回异常：%#v", start.Data)
	}
	again := reg.Invoke(context.Background(), "test", "record_start", nil)
	if again.OK || again.Error == nil || again.Error.Code != "RECORDING_ACTIVE" {
		t.Fatalf("重复开始录制应返回 RECORDING_ACTIVE：%+v", again)
	}

	// 只读与失败命令不进入录制。
	if res := reg.Invoke(context.Background(), "test", "read", nil); !res.OK || *counter != 1 {
		t.Fatalf("read 异常：%+v", res)
	}
	inc := reg.Invoke(context.Background(), "test", "inc", Args{"delta": 2, "target": "counter"})
	if !inc.OK || inc.StateVersion != 2 || *counter != 3 {
		t.Fatalf("录制中的 inc 异常：%+v counter=%d", inc, *counter)
	}
	fail := reg.Invoke(context.Background(), "test", "fail", nil)
	if fail.OK || fail.Error == nil || fail.Error.Code != "BAD_STATE" || reg.Version() != 2 {
		t.Fatalf("录制中的失败命令异常：%+v", fail)
	}

	statusRes := reg.Invoke(context.Background(), "test", "record_status", nil)
	if !statusRes.OK {
		t.Fatalf("record_status 失败：%+v", statusRes)
	}
	var status RecordingStatus
	if err := DecodeData(statusRes.Data, &status); err != nil {
		t.Fatalf("解析状态失败：%v", err)
	}
	if !status.Active || status.StepCount != 1 || status.CurrentStateVersion != 2 || status.LastRecordingID != "" {
		t.Fatalf("录制中状态异常：%+v", status)
	}

	stop := reg.Invoke(context.Background(), "test", "record_stop", nil)
	if !stop.OK {
		t.Fatalf("record_stop 失败：%+v", stop)
	}
	var rec Recording
	if err := DecodeData(stop.Data, &rec); err != nil {
		t.Fatalf("解析录制失败：%v", err)
	}
	if rec.SchemaVersion != SchemaVersion || rec.ID == "" || rec.StartedAt == "" || rec.StoppedAt == "" {
		t.Fatalf("录制元数据缺失：%+v", rec)
	}
	if rec.InitialStateVersion != 1 || rec.FinalStateVersion != 2 || len(rec.Steps) != 1 {
		t.Fatalf("录制版本或步骤异常：%+v", rec)
	}
	step := rec.Steps[0]
	if step.Index != 1 || step.Command != "inc" || step.Target != "counter" || step.Args["delta"] != float64(2) ||
		step.StateVersionBefore != 1 || step.StateVersionAfter != 2 || step.DurationMs <= 0 {
		t.Fatalf("录制步骤异常：%+v", step)
	}
	if !strings.Contains(string(rec.Baseline), `"counter":1`) {
		t.Fatalf("录制应保存开始时的基线：%s", rec.Baseline)
	}
	if stopState := reg.RecordingStatus(); stopState.Active || stopState.LastRecordingID != rec.ID || stopState.LastRecordingSteps != 1 {
		t.Fatalf("停止后的状态异常：%+v", stopState)
	}

	// 未开始录制时停止/取消都应报错；重复开始后取消不应覆盖最近录制。
	if res := reg.Invoke(context.Background(), "test", "record_stop", nil); res.OK || res.Error == nil || res.Error.Code != "RECORDING_NOT_ACTIVE" {
		t.Fatalf("未录制时 stop 应返回 RECORDING_NOT_ACTIVE：%+v", res)
	}
	if res := reg.Invoke(context.Background(), "test", "record_cancel", nil); res.OK || res.Error == nil || res.Error.Code != "RECORDING_NOT_ACTIVE" {
		t.Fatalf("未录制时 cancel 应返回 RECORDING_NOT_ACTIVE：%+v", res)
	}
	if res := reg.Invoke(context.Background(), "test", "record_start", nil); !res.OK {
		t.Fatalf("第二次开始录制失败：%+v", res)
	}
	reg.Invoke(context.Background(), "test", "inc", Args{"delta": 5})
	if res := reg.Invoke(context.Background(), "test", "record_cancel", nil); !res.OK {
		t.Fatalf("record_cancel 失败：%+v", res)
	}
	last, ok := reg.LastRecording()
	if !ok || last.ID != rec.ID || len(last.Steps) != 1 || *counter != 8 {
		t.Fatalf("取消录制不应覆盖最近一次录制：ok=%v last=%+v counter=%d", ok, last, *counter)
	}
	// 变更副本不应污染内部保存的录制。
	last.Steps[0].Command = "hacked"
	if again, _ := reg.LastRecording(); again.Steps[0].Command != "inc" {
		t.Fatalf("LastRecording 应返回深拷贝：%+v", again.Steps[0])
	}
}

func TestReplayRestoresBaselineAndReportsFailure(t *testing.T) {
	reg, counter := newRecordingRegistry(t)
	ctx := context.Background()
	reg.Invoke(ctx, "test", "inc", Args{"delta": 5})

	if res := reg.Invoke(ctx, "test", "record_start", nil); !res.OK {
		t.Fatalf("record_start 失败：%+v", res)
	}
	reg.Invoke(ctx, "test", "inc", Args{"delta": 2})
	reg.Invoke(ctx, "test", "inc", Args{"delta": 3})
	stop := reg.Invoke(ctx, "test", "record_stop", nil)
	var rec Recording
	if err := DecodeData(stop.Data, &rec); err != nil {
		t.Fatalf("解析录制失败：%v", err)
	}
	if len(rec.Steps) != 2 || *counter != 10 {
		t.Fatalf("录制步骤异常：len=%d counter=%d", len(rec.Steps), *counter)
	}

	// 改变现场后直接回放：应先恢复基线 counter=5，再执行 +2 +3 得到 10。
	reg.Invoke(ctx, "test", "inc", Args{"delta": 50})
	beforeVersion := reg.Version()
	report := reg.Replay(ctx, rec)
	if !report.OK || !report.RestoredBaseline || report.Total != 2 || report.Executed != 2 || report.FailedAt != 0 || report.Error != nil {
		t.Fatalf("回放报告异常：%+v", report)
	}
	if *counter != 10 || report.InitialVersion != beforeVersion || report.FinalStateVersion != beforeVersion+2 {
		t.Fatalf("回放状态异常：counter=%d report=%+v beforeVersion=%d", *counter, report, beforeVersion)
	}
	if len(report.Steps) != 2 || !report.Steps[0].OK || report.Steps[0].StateVersion != beforeVersion+1 {
		t.Fatalf("回放步骤结果异常：%+v", report.Steps)
	}

	// 不恢复基线时应基于当前现场继续执行。
	reg.Invoke(ctx, "test", "inc", Args{"delta": 1}) // counter=11
	noRestore := reg.ReplayWithOptions(ctx, rec, ReplayOptions{RestoreBaseline: false})
	if !noRestore.OK || noRestore.RestoredBaseline || *counter != 16 {
		t.Fatalf("不恢复基线回放异常：counter=%d report=%+v", *counter, noRestore)
	}

	// 显式构造一个中途失败的录制：第 2 步 fail，后续步骤不再执行。
	baseline, _ := json.Marshal(map[string]any{"counter": 1})
	failRec := Recording{
		SchemaVersion: SchemaVersion,
		ID:            "rec-fail",
		Baseline:      baseline,
		Steps: []RecordedStep{
			{Index: 1, Command: "inc", Args: map[string]any{"delta": 2}},
			{Index: 2, Command: "fail"},
			{Index: 3, Command: "inc", Args: map[string]any{"delta": 1}},
		},
	}
	failReport := reg.Replay(ctx, failRec)
	if failReport.OK || failReport.Error == nil || failReport.Error.Code != "REPLAY_FAILED" {
		t.Fatalf("失败回放应返回 REPLAY_FAILED：%+v", failReport)
	}
	if failReport.FailedAt != 2 || failReport.Executed != 1 || len(failReport.Steps) != 2 || *counter != 3 {
		t.Fatalf("失败回放停止点异常：counter=%d report=%+v", *counter, failReport)
	}
	if failReport.Steps[1].OK || failReport.Steps[1].Error == nil || failReport.Steps[1].Error.Code != "BAD_STATE" {
		t.Fatalf("失败步骤结果异常：%+v", failReport.Steps[1])
	}
	status := reg.RecordingStatus()
	if status.LastReplay == nil || status.LastReplay.OK || status.LastReplay.FailedAt != 2 {
		t.Fatalf("record_status 应包含最近回放报告：%+v", status)
	}
	// 回放子命令的 trace 来源应为 replay。
	trace := reg.Trace().All()
	foundReplaySource := false
	for _, ev := range trace {
		if ev.Source == "replay" && ev.Command == "inc" {
			foundReplaySource = true
		}
	}
	if !foundReplaySource {
		t.Fatalf("回放子命令应记录 source=replay 的 trace：%+v", trace)
	}

	// 非法录制与边界。
	empty := reg.Replay(ctx, Recording{SchemaVersion: SchemaVersion})
	if empty.OK || empty.Error == nil || empty.Error.Code != "REPLAY_INVALID" {
		t.Fatalf("空录制应返回 REPLAY_INVALID：%+v", empty)
	}
	badVersion := reg.Replay(ctx, Recording{SchemaVersion: 99, Steps: failRec.Steps})
	if badVersion.OK || badVersion.Error == nil || badVersion.Error.Code != "REPLAY_INVALID" {
		t.Fatalf("错误版本应返回 REPLAY_INVALID：%+v", badVersion)
	}
	controlRec := Recording{SchemaVersion: SchemaVersion, Steps: []RecordedStep{{Command: "record_start"}}}
	controlReport := reg.Replay(ctx, controlRec)
	if controlReport.OK || controlReport.FailedAt != 1 || controlReport.Error == nil || controlReport.Error.Code != "REPLAY_INVALID" {
		t.Fatalf("回放控制命令应被拒绝：%+v", controlReport)
	}
	tooMany := Recording{SchemaVersion: SchemaVersion, Steps: make([]RecordedStep, MaxReplaySteps+1)}
	for i := range tooMany.Steps {
		tooMany.Steps[i].Command = "read"
	}
	tooLarge := reg.Replay(ctx, tooMany)
	if tooLarge.OK || tooLarge.Error == nil || tooLarge.Error.Code != "REPLAY_TOO_LARGE" {
		t.Fatalf("超过步数上限应返回 REPLAY_TOO_LARGE：%+v", tooLarge)
	}
}

func TestReplayRunCommandThroughRegistry(t *testing.T) {
	reg, counter := newRecordingRegistry(t)
	ctx := context.Background()
	reg.Invoke(ctx, "test", "inc", Args{"delta": 4})

	if res := reg.Invoke(ctx, "test", "record_start", nil); !res.OK {
		t.Fatalf("record_start 失败：%+v", res)
	}
	reg.Invoke(ctx, "test", "inc", Args{"delta": 6})
	stop := reg.Invoke(ctx, "test", "record_stop", nil)
	var rec Recording
	if err := DecodeData(stop.Data, &rec); err != nil {
		t.Fatalf("解析录制失败：%v", err)
	}
	// 模拟现场漂移。
	reg.Invoke(ctx, "test", "inc", Args{"delta": 100})

	// replay_run 在命令处理函数内调用回放，必须复用执行锁而不是死锁。
	res := reg.Invoke(ctx, "test", "replay_run", Args{})
	if !res.OK {
		t.Fatalf("replay_run 失败：%+v", res)
	}
	var report ReplayReport
	if err := DecodeData(res.Data, &report); err != nil {
		t.Fatalf("解析回放报告失败：%v", err)
	}
	if !report.OK || !report.RestoredBaseline || report.Executed != 1 || *counter != 10 {
		t.Fatalf("replay_run 结果异常：counter=%d report=%+v", *counter, report)
	}

	// 传入 recording 对象（JSON 解码后数字为 float64）也可正确回放。
	raw, _ := json.Marshal(rec)
	var obj map[string]any
	_ = json.Unmarshal(raw, &obj)
	reg.Invoke(ctx, "test", "inc", Args{"delta": 5})
	res = reg.Invoke(ctx, "test", "replay_run", Args{"recording": obj})
	if !res.OK {
		t.Fatalf("显式 recording 回放失败：%+v", res)
	}
	if *counter != 10 {
		t.Fatalf("显式 recording 回放后 counter 应为 10，实际 %d", *counter)
	}

	// 失败回放通过命令返回 REPLAY_FAILED，且 record_status 保留失败报告。
	baseline, _ := json.Marshal(map[string]any{"counter": 2})
	badRec := Recording{
		SchemaVersion: SchemaVersion,
		ID:            "rec-bad",
		Baseline:      baseline,
		Steps: []RecordedStep{
			{Index: 1, Command: "inc", Args: map[string]any{"delta": 1}},
			{Index: 2, Command: "fail"},
		},
	}
	raw, _ = json.Marshal(badRec)
	obj = nil
	_ = json.Unmarshal(raw, &obj)
	failed := reg.Invoke(ctx, "test", "replay_run", Args{"recording": obj})
	if failed.OK || failed.Error == nil || failed.Error.Code != "REPLAY_FAILED" || !strings.Contains(failed.Error.Message, "第 2 步") {
		t.Fatalf("失败回放应返回 REPLAY_FAILED 且指出步骤：%+v", failed)
	}
	if *counter != 3 {
		t.Fatalf("失败回放后 counter 应为 3，实际 %d", *counter)
	}
	if st := reg.RecordingStatus(); st.LastReplay == nil || st.LastReplay.OK || st.LastReplay.FailedAt != 2 {
		t.Fatalf("失败回放报告应记录在状态中：%+v", st.LastReplay)
	}
	if res := reg.Invoke(ctx, "test", "replay_run", Args{"recording": "not-an-object"}); res.OK || res.Error == nil || res.Error.Code != "INVALID_PARAMS" {
		t.Fatalf("非法 recording 参数应返回 INVALID_PARAMS：%+v", res)
	}
	if res := reg.Invoke(ctx, "test", "replay_run", Args{"recording": obj, "resetBaseline": false}); res.OK {
		t.Fatalf("resetBaseline=false 仍应因 fail 步骤失败：%+v", res)
	}
}

func TestReplayRunWithoutLastRecording(t *testing.T) {
	reg, _ := newRecordingRegistry(t)
	res := reg.Invoke(context.Background(), "test", "replay_run", nil)
	if res.OK || res.Error == nil || res.Error.Code != "RECORDING_NOT_FOUND" {
		t.Fatalf("没有录制时 replay_run 应返回 RECORDING_NOT_FOUND：%+v", res)
	}
}

func TestRecordingFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "demo.json")
	rec := Recording{
		SchemaVersion:       SchemaVersion,
		ID:                  "rec-file",
		StartedAt:           "2027-01-01T10:00:00+08:00",
		StoppedAt:           "2027-01-01T10:00:05+08:00",
		InitialStateVersion: 2,
		FinalStateVersion:   4,
		Baseline:            json.RawMessage(`{"counter":7}`),
		Steps: []RecordedStep{
			{Index: 1, Command: "inc", Args: map[string]any{"delta": 1}, StateVersionBefore: 2, StateVersionAfter: 3},
			{Index: 2, Command: "ui_click", Args: map[string]any{"target": "nav.tasks"}, Target: "nav.tasks", StateVersionBefore: 3, StateVersionAfter: 4},
		},
	}
	if err := SaveRecording(path, rec); err != nil {
		t.Fatalf("SaveRecording 失败：%v", err)
	}
	got, err := LoadRecording(path)
	if err != nil {
		t.Fatalf("LoadRecording 失败：%v", err)
	}
	if got.ID != rec.ID || got.SchemaVersion != SchemaVersion || len(got.Steps) != 2 ||
		got.Steps[0].Command != "inc" || got.Steps[1].Target != "nav.tasks" ||
		!strings.Contains(strings.Join(strings.Fields(string(got.Baseline)), ""), `"counter":7`) {
		t.Fatalf("录制往返内容异常：%+v", got)
	}
	if info, err := os.Stat(path); err != nil || info.Size() == 0 {
		t.Fatalf("录制文件未正确写入：%v %v", info, err)
	}
	if _, err := LoadRecording(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("读取不存在的录制应失败")
	}
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte("{not json"), 0o600)
	if _, err := LoadRecording(bad); err == nil || AsError(err).Code != "RECORDING_INVALID" {
		t.Fatalf("损坏录制应返回 RECORDING_INVALID：%v", err)
	}
	old := filepath.Join(dir, "old.json")
	_ = os.WriteFile(old, []byte(`{"schemaVersion":99,"steps":[]}`), 0o600)
	if _, err := LoadRecording(old); err == nil || AsError(err).Code != "RECORDING_INVALID" {
		t.Fatalf("未知版本录制应返回 RECORDING_INVALID：%v", err)
	}
	if err := SaveRecording("", rec); err == nil {
		t.Fatal("空路径保存应失败")
	}
	if _, err := LoadRecording(""); err == nil {
		t.Fatal("空路径读取应失败")
	}
}

func TestRegisterSessionCommandsValidation(t *testing.T) {
	if err := RegisterSessionCommands(nil); err == nil {
		t.Fatal("nil Registry 应返回错误")
	}
	reg := NewRegistry()
	if err := RegisterSessionCommands(reg); err != nil {
		t.Fatalf("首次注册失败：%v", err)
	}
	if err := RegisterSessionCommands(reg); err == nil || AsError(err).Code != "DUPLICATE_COMMAND" {
		t.Fatalf("重复注册会话命令应返回 DUPLICATE_COMMAND：%v", err)
	}
	names := []string{"record_start", "record_stop", "record_cancel", "record_status", "replay_run"}
	got := reg.Commands()
	if len(got) != len(names) {
		t.Fatalf("会话命令数量应为 %d，实际 %d", len(names), len(got))
	}
	for i, name := range names {
		if got[i].Name != name || got[i].InputSchema == nil {
			t.Fatalf("第 %d 条会话命令异常：%+v", i, got[i])
		}
	}
}
