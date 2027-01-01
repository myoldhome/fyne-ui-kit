package automation

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DefaultTraceDir 返回默认的调试追踪包目录，可用 FYNEUI_TRACE_DIR 覆盖。
func DefaultTraceDir() string {
	if env := strings.TrimSpace(os.Getenv("FYNEUI_TRACE_DIR")); env != "" {
		return env
	}
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "fyne-ui-kit", "traces")
}

// ExportBundle 将一次调试现场打包为 zip：meta.json、state.json、trace.jsonl，
// 可选附带 screenshot.png。返回生成的 zip 绝对路径。
func ExportBundle(dir string, meta map[string]any, state any, events []Event, screenshotPNG []byte) (string, error) {
	if strings.TrimSpace(dir) == "" {
		dir = DefaultTraceDir()
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", Errorf("EXPORT_FAILED", "创建追踪目录失败：%v", err)
	}
	now := time.Now()
	name := fmt.Sprintf("trace-%s-%06d.zip", now.Format("20060102-150405"), now.UnixNano()%1_000_000)
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		return "", Errorf("EXPORT_FAILED", "创建追踪包失败：%v", err)
	}
	cleanup := func(err error) (string, error) {
		_ = f.Close()
		_ = os.Remove(path)
		return "", err
	}

	zw := zip.NewWriter(f)
	addJSON := func(entry string, v any) error {
		w, err := zw.Create(entry)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	}

	if meta == nil {
		meta = map[string]any{}
	}
	if _, ok := meta["schemaVersion"]; !ok {
		meta["schemaVersion"] = SchemaVersion
	}
	if _, ok := meta["exportedAt"]; !ok {
		meta["exportedAt"] = now.Format(time.RFC3339Nano)
	}
	if _, ok := meta["eventCount"]; !ok {
		meta["eventCount"] = len(events)
	}
	if err := addJSON("meta.json", meta); err != nil {
		_ = zw.Close()
		return cleanup(Errorf("EXPORT_FAILED", "写入 meta.json 失败：%v", err))
	}
	if state != nil {
		if err := addJSON("state.json", state); err != nil {
			_ = zw.Close()
			return cleanup(Errorf("EXPORT_FAILED", "写入 state.json 失败：%v", err))
		}
	}
	w, err := zw.Create("trace.jsonl")
	if err != nil {
		_ = zw.Close()
		return cleanup(Errorf("EXPORT_FAILED", "写入 trace.jsonl 失败：%v", err))
	}
	for _, ev := range events {
		line, err := json.Marshal(ev)
		if err != nil {
			_ = zw.Close()
			return cleanup(Errorf("EXPORT_FAILED", "编码 trace 事件失败：%v", err))
		}
		if _, err := w.Write(append(line, '\n')); err != nil {
			_ = zw.Close()
			return cleanup(Errorf("EXPORT_FAILED", "写入 trace.jsonl 失败：%v", err))
		}
	}
	if len(screenshotPNG) > 0 {
		w, err := zw.Create("screenshot.png")
		if err != nil {
			_ = zw.Close()
			return cleanup(Errorf("EXPORT_FAILED", "写入 screenshot.png 失败：%v", err))
		}
		if _, err := w.Write(screenshotPNG); err != nil {
			_ = zw.Close()
			return cleanup(Errorf("EXPORT_FAILED", "写入 screenshot.png 失败：%v", err))
		}
	}
	if err := zw.Close(); err != nil {
		return cleanup(Errorf("EXPORT_FAILED", "完成追踪包失败：%v", err))
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return "", Errorf("EXPORT_FAILED", "保存追踪包失败：%v", err)
	}
	return path, nil
}
