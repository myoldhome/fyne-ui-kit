package fyneui

import (
	"bytes"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func logLineAt(i int, lvl LogLevel) LogLine {
	return LogLine{
		Time:  time.Date(2026, 12, 31, 10, 0, i, 0, time.UTC),
		Level: lvl,
		Text:  "line " + string(rune('0'+i%10)),
	}
}

func TestLogBufRingDropAndDropped(t *testing.T) {
	b := newLogBuf(3)
	if b.visibleLen() != 0 || len(b.lines()) != 0 {
		t.Fatal("新建缓冲应为空")
	}
	for i := 0; i < 5; i++ {
		b.append(LogLine{Text: strings.Repeat("x", 1) + string(rune('a'+i))})
	}
	if b.count != 3 || b.dropped != 2 {
		t.Fatalf("保留 %d 条、丢弃 %d 条，期望 3/2", b.count, b.dropped)
	}
	lines := b.lines()
	if len(lines) != 3 {
		t.Fatalf("Lines 长度 %d，期望 3", len(lines))
	}
	if lines[0].Text != "xc" || lines[2].Text != "xe" {
		t.Fatalf("应保留最新 3 条 c/d/e，实际 %q..%q", lines[0].Text, lines[2].Text)
	}
}

func TestLogBufFilterSearchAndZeroHit(t *testing.T) {
	b := newLogBuf(10)
	b.append(LogLine{Level: LogDebug, Text: "debug start"})
	b.append(LogLine{Level: LogInfo, Text: "info Ready"})
	b.append(LogLine{Level: LogWarn, Text: "warn READY timeout"})
	b.append(LogLine{Level: LogError, Text: "error failed"})

	b.setLevelFilter(LogWarn, LogError)
	if got := b.visibleLen(); got != 2 {
		t.Fatalf("Warn+Error 过滤后应有 2 条，实际 %d", got)
	}
	if got := b.filteredLines(); len(got) != 2 || got[0].Level != LogWarn || got[1].Level != LogError {
		t.Fatalf("过滤结果不符: %+v", got)
	}

	b.setSearch("ready") // 大小写不敏感
	if got := b.visibleLen(); got != 1 {
		t.Fatalf("过滤 + 搜索 ready 应命中 1 条，实际 %d", got)
	}
	if idx := b.visibleAt(0); idx != 2 {
		t.Fatalf("命中逻辑下标应为 2，实际 %d", idx)
	}

	b.setLevelFilter() // 清除级别过滤
	b.setSearch("READY")
	if got := b.visibleLen(); got != 2 {
		t.Fatalf("仅搜索 READY 应命中 2 条，实际 %d", got)
	}

	b.setSearch("not-exist")
	if got := b.visibleLen(); got != 0 {
		t.Fatalf("零命中应为 0，实际 %d", got)
	}
	if got := b.filteredLines(); len(got) != 0 {
		t.Fatalf("零命中有结果: %+v", got)
	}

	b.setSearch("")
	if got := b.visibleLen(); got != 4 {
		t.Fatalf("清除过滤搜索应显示全部 4 条，实际 %d", got)
	}
}

func TestLogBufFilterWithDropKeepsVisibleIndices(t *testing.T) {
	b := newLogBuf(4)
	b.setLevelFilter(LogWarn)
	levels := []LogLevel{LogInfo, LogWarn, LogInfo, LogWarn, LogWarn, LogWarn}
	for i, lv := range levels {
		b.append(LogLine{Level: lv, Text: "n" + string(rune('0'+i))})
	}
	// 缓冲保留最新 4 条：Info, Warn, Warn, Warn → 可见 3 条
	vis := b.filteredLines()
	if len(vis) != 3 {
		t.Fatalf("丢旧后可见条数 %d，期望 3", len(vis))
	}
	for _, ln := range vis {
		if ln.Level != LogWarn {
			t.Fatalf("可见结果混入非 Warn: %+v", ln)
		}
	}
	if vis[0].Text != "n3" || vis[2].Text != "n5" {
		t.Fatalf("可见文本应为 n3..n5，实际 %q..%q", vis[0].Text, vis[2].Text)
	}
	// 追加非匹配行不应影响可见集合
	b.append(LogLine{Level: LogInfo, Text: "tail"})
	if b.visibleLen() != 3 {
		t.Fatalf("追加不匹配行后可见条数 %d，期望 3", b.visibleLen())
	}
}

func TestLogBufTruncateRunes(t *testing.T) {
	long := strings.Repeat("日", maxLogTextRunes+500) + "😀"
	b := newLogBuf(5)
	b.append(LogLine{Text: long})
	got := b.visibleAt(0)
	_ = got
	text := b.lines()[0].Text
	if !utf8.ValidString(text) {
		t.Fatal("截断后不是合法 UTF-8")
	}
	if runes := []rune(text); len(runes) != maxLogTextRunes {
		t.Fatalf("截断后 rune 数 %d，期望 %d", len(runes), maxLogTextRunes)
	}
	if !strings.HasSuffix(text, "…") {
		t.Fatalf("截断后应以省略号结尾: %q", text[len(text)-12:])
	}
	if got := truncateLogText("abc", 10); got != "abc" {
		t.Fatalf("未超长不应截断: %q", got)
	}
	if got := truncateLogText("abcdef", 4); got != "abc…" {
		t.Fatalf("rune 截断结果 %q，期望 abc…", got)
	}
}

func TestLogBufSetLinesAndClear(t *testing.T) {
	b := newLogBuf(3)
	for i := 0; i < 5; i++ {
		b.append(LogLine{Text: "old"})
	}
	if b.dropped != 2 {
		t.Fatalf("前置丢弃计数 %d，期望 2", b.dropped)
	}
	b.setLines([]LogLine{{Text: "a"}, {Text: "b"}})
	if b.count != 2 || b.dropped != 0 {
		t.Fatalf("SetLines 后 count=%d dropped=%d，期望 2/0", b.count, b.dropped)
	}
	if lines := b.lines(); len(lines) != 2 || lines[1].Text != "b" {
		t.Fatalf("SetLines 结果不符: %+v", lines)
	}
	// 超出上限的 SetLines 保留最新并记录丢弃数
	b.setLines([]LogLine{{Text: "1"}, {Text: "2"}, {Text: "3"}, {Text: "4"}})
	if b.count != 3 || b.dropped != 1 {
		t.Fatalf("超限 SetLines 后 count=%d dropped=%d，期望 3/1", b.count, b.dropped)
	}
	b.clear()
	if b.count != 0 || b.dropped != 0 || b.visibleLen() != 0 {
		t.Fatalf("Clear 后状态未清零: count=%d dropped=%d visible=%d", b.count, b.dropped, b.visibleLen())
	}
	b.setLines(nil)
	if b.count != 0 || b.dropped != 0 {
		t.Fatalf("SetLines(nil) 后应为空")
	}
}

func TestLogBufExport(t *testing.T) {
	b := newLogBuf(10)
	ts := time.Date(2026, 12, 31, 8, 9, 10, 123000000, time.Local)
	b.append(LogLine{Time: ts, Level: LogInfo, Text: "first"})
	b.append(LogLine{Time: ts, Level: LogError, Text: "second"})
	b.append(LogLine{Time: ts, Level: LogInfo, Text: "third"})
	b.setLevelFilter(LogError)
	var buf bytes.Buffer
	n, err := b.export(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("导出过滤结果应 1 行，实际 %d", n)
	}
	want := ts.Format("2006-01-02 15:04:05.000") + " [ERROR] second\n"
	if buf.String() != want {
		t.Fatalf("导出内容 %q，期望 %q", buf.String(), want)
	}
	b.setLevelFilter()
	buf.Reset()
	n, _ = b.export(&buf)
	if n != 3 || strings.Count(buf.String(), "\n") != 3 {
		t.Fatalf("导出全部应 3 行，实际 %d", n)
	}
}
