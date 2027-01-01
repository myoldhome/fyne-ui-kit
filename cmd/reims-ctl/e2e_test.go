package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/myoldhome/fyne-ui-kit/internal/automation"
)

func TestCLIRecordReplayOverHTTP(t *testing.T) {
	reg := automation.NewRegistry()
	var counter atomic.Int64
	if err := reg.Register(automation.Command{
		Name:     "inc",
		Mutating: true,
		Handler: func(context.Context, automation.Args) (any, error) {
			return counter.Add(1), nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	reg.SetBaselineHooks(
		func() any { return map[string]int64{"counter": counter.Load()} },
		func(raw json.RawMessage) error {
			var b struct {
				Counter int64 `json:"counter"`
			}
			if err := json.Unmarshal(raw, &b); err != nil {
				return err
			}
			counter.Store(b.Counter)
			return nil
		},
	)
	if err := automation.RegisterSessionCommands(reg); err != nil {
		t.Fatal(err)
	}
	const token = "e2e-token"
	srv, err := automation.Serve(automation.ServeOptions{
		Registry: reg,
		Addr:     "127.0.0.1:0",
		Token:    token,
		Version:  "e2e",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	base := []string{"-addr", srv.Endpoint().Addr, "-token", token, "-pretty=false"}
	runOK := func(args ...string) {
		t.Helper()
		if code := run(append(append([]string(nil), base...), args...)); code != 0 {
			t.Fatalf("reims-ctl %v 退出码 %d", args, code)
		}
	}

	recPath := filepath.Join(t.TempDir(), "record.json")
	runOK("record-start")
	runOK("call", "inc")
	runOK("call", "inc")
	runOK("record-stop", "-out", recPath)
	if counter.Load() != 2 {
		t.Fatalf("录制阶段计数器应为 2，实际 %d", counter.Load())
	}
	rec, err := automation.LoadRecording(recPath)
	if err != nil {
		t.Fatalf("读取 CLI 保存的录制失败：%v", err)
	}
	if len(rec.Steps) != 2 || rec.Steps[0].Command != "inc" || rec.Steps[1].StateVersionAfter != rec.FinalStateVersion {
		t.Fatalf("录制内容异常：%+v", rec)
	}

	// 漂移现场后通过 CLI 回放文件：恢复基线 0 再执行两步 inc，结果仍为 2。
	runOK("call", "inc")
	if counter.Load() != 3 {
		t.Fatalf("漂移后计数器应为 3，实际 %d", counter.Load())
	}
	runOK("replay", recPath)
	if counter.Load() != 2 {
		t.Fatalf("回放文件后计数器应为 2，实际 %d", counter.Load())
	}
	// 再漂移后 replay-last 同样应恢复到 2，不累积到 4。
	runOK("call", "inc")
	runOK("replay-last")
	if counter.Load() != 2 {
		t.Fatalf("replay-last 后计数器应为 2，实际 %d", counter.Load())
	}

	// 开始后取消：不覆盖最近一次完成的录制。
	runOK("record-start")
	runOK("record-cancel")
	runOK("record-status")
	if _, ok := reg.LastRecording(); !ok {
		t.Fatal("取消录制不应清除最近完成的录制")
	}

	// 回放损坏/缺失文件由 CLI 以参数错误码 2 返回。
	if code := run(append(append([]string(nil), base...), "replay", filepath.Join(t.TempDir(), "missing.json"))); code != 2 {
		t.Fatalf("缺失录制文件应返回退出码 2，实际 %d", code)
	}
}
