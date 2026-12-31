//go:build windows

package fyneui

import (
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
)

func decodeUTF16Filter(buf []uint16) []string {
	var out []string
	start := 0
	for i, c := range buf {
		if c == 0 {
			if i == start {
				break
			}
			out = append(out, string(utf16.Decode(buf[start:i])))
			start = i + 1
		}
	}
	return out
}

func TestUploadFilterUTF16(t *testing.T) {
	parts := decodeUTF16Filter(uploadFilterUTF16(".pdf, .docx"))
	if len(parts) != 4 {
		t.Fatalf("过滤器应为 4 段（支持文件标签/模式 + 所有文件标签/模式），实际 %q", parts)
	}
	if parts[0] != "支持的文件 (*.pdf;*.docx)" || parts[1] != "*.pdf;*.docx" {
		t.Fatalf("过滤器内容不符：%q", parts)
	}
	if parts[2] != "所有文件 (*.*)" || parts[3] != "*.*" {
		t.Fatalf("应包含所有文件兜底项：%q", parts)
	}
	all := decodeUTF16Filter(uploadFilterUTF16(""))
	if len(all) != 2 || all[0] != "所有文件 (*.*)" {
		t.Fatalf("空 Accept 应只有所有文件项，实际 %q", all)
	}
}

func TestParseOpenFileBuffer(t *testing.T) {
	one := append(utf16.Encode([]rune(`C:\docs\a.pdf`)), 0, 0)
	if got := parseOpenFileBuffer(one); len(got) != 1 || got[0] != `C:\docs\a.pdf` {
		t.Fatalf("单选应返回完整路径，实际 %q", got)
	}
	multi := []uint16{}
	for _, s := range []string{`C:\docs`, "a.pdf", "b.docx"} {
		multi = append(multi, utf16.Encode([]rune(s))...)
		multi = append(multi, 0)
	}
	multi = append(multi, 0)
	got := parseOpenFileBuffer(multi)
	want := []string{`C:\docs\a.pdf`, `C:\docs\b.docx`}
	if len(got) != len(want) {
		t.Fatalf("多选应解析出 %d 个路径，实际 %q", len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("第 %d 个路径应为 %q，实际 %q", i, want[i], got[i])
		}
	}
}

func TestAddPathFillsPathAndSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "需求说明.pdf")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	u := NewUpload(UploadConfig{Accept: ".pdf"})
	if !u.AddPath(path) {
		t.Fatal("AddPath 应接受存在的文件")
	}
	fs := u.Files()
	if len(fs) != 1 || fs[0].Name != "需求说明.pdf" || fs[0].Size != 5 || fs[0].Path != path {
		t.Fatalf("应填充文件名、大小与路径，实际 %+v", fs)
	}
	if u.AddPath(filepath.Join(dir, "不存在.pdf")) {
		t.Fatal("不存在的文件不应加入")
	}
	if u.AddPath(dir) {
		t.Fatal("目录不应作为文件加入")
	}
}
