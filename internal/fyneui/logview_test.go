package fyneui

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func newLogViewInWindow(t *testing.T, cfg LogViewConfig, w, h float32) (*LogView, fyne.Window) {
	t.Helper()
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	v := NewLogView(cfg)
	win := test.NewWindow(v)
	win.Resize(fyne.NewSize(w, h))
	_ = win.Canvas().Capture()
	return v, win
}

func makeLines(n int) []LogLine {
	levels := []LogLevel{LogDebug, LogInfo, LogWarn, LogError}
	base := time.Date(2026, 12, 31, 9, 0, 0, 0, time.Local)
	out := make([]LogLine, n)
	for i := 0; i < n; i++ {
		out[i] = LogLine{
			Time:   base.Add(time.Duration(i) * time.Millisecond),
			Level:  levels[i%len(levels)],
			Source: LogStdout,
			Text:   fmt.Sprintf("message %d", i),
		}
	}
	return out
}

func TestLogViewEmptyStateAndCustomText(t *testing.T) {
	v, win := newLogViewInWindow(t, LogViewConfig{EmptyText: "还没有日志"}, 640, 320)
	defer win.Close()
	r := v.render
	if r == nil {
		t.Fatal("renderer 未创建")
	}
	if !r.empty.Visible() || r.noMatch.Visible() {
		t.Fatalf("空缓冲应显示空态、不显示零命中：empty=%v noMatch=%v", r.empty.Visible(), r.noMatch.Visible())
	}
	if r.empty.cfg.Text != "还没有日志" {
		t.Fatalf("空态文案 %q", r.empty.cfg.Text)
	}
	if r.bannerBg.Visible() || r.jump.Visible() {
		t.Fatal("无丢弃、跟随中时不应显示提示条与回到最新按钮")
	}
	v.Append(LogLine{Time: time.Now(), Level: LogInfo, Text: "first"})
	if r.empty.Visible() {
		t.Fatal("有日志后应隐藏空态")
	}
	if got := r.list.Length(); got != 1 {
		t.Fatalf("列表长度 %d，期望 1", got)
	}
	v.Clear()
	if !r.empty.Visible() {
		t.Fatal("Clear 后应恢复空态")
	}
}

func TestLogViewFilterAndZeroMatchState(t *testing.T) {
	v, win := newLogViewInWindow(t, LogViewConfig{}, 640, 320)
	defer win.Close()
	lines := makeLines(12) // Debug/Info/Warn/Error 各 3 条
	v.AppendLines(lines)
	r := v.render
	if got := r.list.Length(); got != 12 {
		t.Fatalf("未过滤长度 %d，期望 12", got)
	}
	v.SetLevelFilter(LogWarn, LogError)
	if got := r.list.Length(); got != 6 {
		t.Fatalf("过滤后列表长度 %d，期望 6", got)
	}
	v.SetSearch("message 0") // 命中 message 0（Info，被过滤）与 0? 仅有 message 0..9，需验证零命中
	v.SetSearch("zzz-no-such")
	if r.list.Length() != 0 {
		t.Fatalf("零命中列表长度应为 0，实际 %d", r.list.Length())
	}
	if !r.noMatch.Visible() || r.empty.Visible() {
		t.Fatalf("零命中应显示「无匹配日志」：noMatch=%v empty=%v", r.noMatch.Visible(), r.empty.Visible())
	}
	if r.noMatch.cfg.Text != "无匹配日志" {
		t.Fatalf("零命中空态文案 %q", r.noMatch.cfg.Text)
	}
	v.SetSearch("")
	v.SetLevelFilter()
	if r.list.Length() != 12 || r.noMatch.Visible() || r.empty.Visible() {
		t.Fatal("清除过滤与搜索后应恢复全部日志并隐藏空态")
	}
}

func TestLogViewDroppedBannerAndLayout(t *testing.T) {
	v, win := newLogViewInWindow(t, LogViewConfig{MaxLines: 3}, 640, 320)
	defer win.Close()
	v.AppendLines(makeLines(5))
	r := v.render
	if v.Dropped() != 2 {
		t.Fatalf("Dropped=%d，期望 2", v.Dropped())
	}
	if !r.bannerBg.Visible() || !r.bannerText.Visible() {
		t.Fatal("发生丢弃后应显示提示条")
	}
	if !strings.Contains(r.bannerText.Text, "2") || !strings.Contains(r.bannerText.Text, "3") {
		t.Fatalf("提示条文案应包含丢弃数 2 与保留数 3：%q", r.bannerText.Text)
	}
	if r.bannerHeight() != 28 {
		t.Fatalf("提示条高度 %v，期望 28", r.bannerHeight())
	}
	// 重新布局后列表下移一个提示条高度
	r.Layout(fyne.NewSize(640, 320))
	listY := r.list.Position().Y
	if listY != 1+28 {
		t.Fatalf("提示条显示时列表 Y=%v，期望 29", listY)
	}
	if r.list.Size().Height != 320-2-28 {
		t.Fatalf("列表高度 %v，期望 %v", r.list.Size().Height, float32(320-2-28))
	}
	v.SetSearch("no-match")
	r.Layout(fyne.NewSize(640, 320))
	if r.bannerHeight() != 28 {
		t.Fatal("丢弃计数未清零前提示条应持续显示")
	}
	v.Clear()
	if r.bannerBg.Visible() || r.bannerText.Visible() {
		t.Fatal("Clear 后应隐藏提示条")
	}
	r.Layout(fyne.NewSize(640, 320))
	if r.list.Position().Y != 1 {
		t.Fatalf("提示条隐藏后列表 Y=%v，期望 1", r.list.Position().Y)
	}
}

func TestLogViewRowLayoutAndEllipsis(t *testing.T) {
	v := NewLogView(LogViewConfig{})
	row := newLogRow(v)
	renderer := test.WidgetRenderer(row).(*logRowRenderer)
	_ = renderer
	if renderer.MinSize().Height != LogRowHeight {
		t.Fatalf("行最小高度 %v，期望 %v", renderer.MinSize().Height, LogRowHeight)
	}
	longText := strings.Repeat("长日志内容", 40) + "😀tail"
	line := LogLine{
		Time:  time.Date(2026, 12, 31, 14, 5, 6, 789000000, time.Local),
		Level: LogError,
		Text:  longText,
	}
	row.setLine(line, 3)
	renderer.Layout(fyne.NewSize(400, LogRowHeight))

	if row.ts.Text != "14:05:06.789" {
		t.Fatalf("时间格式 %q", row.ts.Text)
	}
	if row.ts.Position().X != logPadX || row.ts.Size().Width != logTimeWidth {
		t.Fatalf("时间列位置/宽度错误: x=%v w=%v", row.ts.Position().X, row.ts.Size().Width)
	}
	wantLevelX := logPadX + logTimeWidth + uikit.Spacing2
	if row.level.Position().X != wantLevelX || row.level.Size().Width != logLevelWidth {
		t.Fatalf("级别列位置/宽度错误: x=%v w=%v", row.level.Position().X, row.level.Size().Width)
	}
	wantMsgX := wantLevelX + logLevelWidth + uikit.Spacing2
	wantMsgW := 400 - wantMsgX - logPadX
	if row.msg.Position().X != wantMsgX || row.msg.Size().Width != wantMsgW {
		t.Fatalf("消息列位置/宽度错误: x=%v w=%v，期望 x=%v w=%v", row.msg.Position().X, row.msg.Size().Width, wantMsgX, wantMsgW)
	}
	if !strings.HasSuffix(row.msg.Text, "…") {
		t.Fatalf("超长消息应以省略号结尾: %q", row.msg.Text)
	}
	if measure(row.msg.Text, uikit.FS12, false).Width > wantMsgW {
		t.Fatalf("截断后文本宽度 %v 仍超过消息列宽 %v", measure(row.msg.Text, uikit.FS12, false).Width, wantMsgW)
	}
	if !strings.HasPrefix(row.msg.Text, "长日志内容") {
		t.Fatalf("截断不应破坏 rune 前缀: %q", row.msg.Text)
	}

	tok := uikit.TokenLight()
	if row.ts.Color != tok.Text3 || row.msg.Color != tok.Text {
		t.Fatal("时间/消息颜色应来自令牌 Text3/Text")
	}
	cases := []struct {
		lvl  LogLevel
		want interface{ RGBA() (r, g, b, a uint32) }
	}{
		{LogDebug, tok.Text3},
		{LogInfo, tok.Text2},
		{LogWarn, tok.Warning},
		{LogError, tok.Error},
	}
	for _, c := range cases {
		row.setLine(LogLine{Time: line.Time, Level: c.lvl, Text: "x"}, 0)
		if row.level.Color != c.want {
			t.Fatalf("级别 %v 颜色 %v，期望 %v", c.lvl, row.level.Color, c.want)
		}
		if row.level.Text != c.lvl.String() {
			t.Fatalf("级别文本 %q，期望 %q", row.level.Text, c.lvl.String())
		}
	}
}

func TestLogViewRowTapCallback(t *testing.T) {
	var gotLine LogLine
	gotIndex := -1
	v := NewLogView(LogViewConfig{OnLineTapped: func(l LogLine, idx int) {
		gotLine = l
		gotIndex = idx
	}})
	row := newLogRow(v)
	_ = test.WidgetRenderer(row)
	line := LogLine{Time: time.Now(), Level: LogWarn, Text: "click me"}
	row.setLine(line, 7)
	row.Tapped(&fyne.PointEvent{})
	if gotIndex != 7 || gotLine.Text != "click me" {
		t.Fatalf("点击回调收到 index=%d line=%+v", gotIndex, gotLine)
	}
}

func TestLogViewFollowPauseAndReturnToLatest(t *testing.T) {
	v, win := newLogViewInWindow(t, LogViewConfig{}, 640, 320)
	defer win.Close()
	v.AppendLines(makeLines(200))
	r := v.render
	if !v.follow {
		t.Fatal("默认应处于跟随状态")
	}
	if !v.atBottom() {
		t.Fatalf("追加后应滚到底部：offset=%v content=%v viewport=%v", r.list.GetScrollOffset(), 200*LogRowHeight, r.list.Size().Height)
	}
	if r.jump.Visible() {
		t.Fatal("跟随中不应显示回到最新按钮")
	}

	// 模拟用户上翻到顶部
	r.list.ScrollToOffset(0)
	v.checkFollowOnScroll()
	if v.follow {
		t.Fatal("上翻离开底部后应暂停跟随")
	}
	if !r.jump.Visible() {
		t.Fatal("暂停跟随后应显示回到最新按钮")
	}
	// 暂停期间追加不应强制滚底
	v.Append(LogLine{Time: time.Now(), Level: LogInfo, Text: "while paused"})
	if off := r.list.GetScrollOffset(); off > LogRowHeight {
		t.Fatalf("暂停期间追加不应滚到底部，offset=%v", off)
	}

	// 点击回到最新按钮：恢复跟随并滚到底部
	_ = test.WidgetRenderer(r.jump)
	r.jump.Tapped(&fyne.PointEvent{})
	if !v.follow {
		t.Fatal("点击回到最新后应恢复跟随")
	}
	if r.jump.Visible() {
		t.Fatal("恢复跟随后应隐藏回到最新按钮")
	}
	if !v.atBottom() {
		t.Fatalf("恢复跟随后应位于底部：offset=%v", r.list.GetScrollOffset())
	}

	// 手动滚回底部也应恢复跟随
	r.list.ScrollToOffset(0)
	v.checkFollowOnScroll()
	if v.follow {
		t.Fatal("再次上翻应暂停跟随")
	}
	r.list.ScrollToOffset(100000)
	v.checkFollowOnScroll()
	if !v.follow || r.jump.Visible() {
		t.Fatalf("滚回底部应自动恢复跟随：follow=%v jumpVisible=%v", v.follow, r.jump.Visible())
	}

	// SetFollow(false) 主动暂停、SetFollow(true) 主动恢复
	v.SetFollow(false)
	if v.follow || !r.jump.Visible() {
		t.Fatal("SetFollow(false) 后应暂停并显示按钮")
	}
	v.SetFollow(true)
	if !v.follow || !v.atBottom() {
		t.Fatal("SetFollow(true) 后应恢复并滚底")
	}

	// Paused 初始暂停
	v2 := NewLogView(LogViewConfig{Paused: true})
	win2 := test.NewWindow(v2)
	win2.Resize(fyne.NewSize(640, 320))
	defer win2.Close()
	v2.AppendLines(makeLines(50))
	r2 := v2.render
	if v2.follow {
		t.Fatal("Paused 配置应初始暂停跟随")
	}
	if !r2.jump.Visible() {
		t.Fatal("初始暂停且有日志时应显示回到最新按钮")
	}
}

func TestLogViewSetLinesResetsAndScrolls(t *testing.T) {
	v, win := newLogViewInWindow(t, LogViewConfig{MaxLines: 10}, 640, 320)
	defer win.Close()
	v.AppendLines(makeLines(15))
	r := v.render
	if v.Dropped() != 5 {
		t.Fatalf("前置 Dropped=%d，期望 5", v.Dropped())
	}
	v.SetLines(makeLines(4))
	if v.Dropped() != 0 {
		t.Fatalf("SetLines 后 Dropped=%d，期望 0", v.Dropped())
	}
	if r.list.Length() != 4 {
		t.Fatalf("SetLines 后列表长度 %d，期望 4", r.list.Length())
	}
	if !v.follow || r.bannerBg.Visible() {
		t.Fatal("SetLines 后应保持跟随且隐藏丢弃提示")
	}

	// 过滤状态下 SetLines：可见长度受过滤影响
	v.SetLevelFilter(LogError)
	v.SetLines(makeLines(4)) // 4 条中仅 1 条 Error
	if r.list.Length() != 1 {
		t.Fatalf("SetLines + Error 过滤后长度 %d，期望 1", r.list.Length())
	}
	v.SetLevelFilter()
	if r.list.Length() != 4 {
		t.Fatalf("清除过滤后长度 %d，期望 4", r.list.Length())
	}
}

func TestLogViewLinesFilteredExportThroughView(t *testing.T) {
	v := NewLogView(LogViewConfig{})
	lines := makeLines(8)
	v.AppendLines(lines)
	if got := len(v.Lines()); got != 8 {
		t.Fatalf("Lines 长度 %d", got)
	}
	v.SetLevelFilter(LogWarn, LogError)
	v.SetSearch("message")
	if got := len(v.FilteredLines()); got != 4 {
		t.Fatalf("FilteredLines 长度 %d，期望 4", got)
	}
	var buf bytes.Buffer
	n, err := v.Export(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if n != 4 || strings.Count(buf.String(), "\n") != 4 {
		t.Fatalf("Export 行数 %d，期望 4", n)
	}
	if !strings.Contains(buf.String(), "[WARN]") || strings.Contains(buf.String(), "[DEBUG]") {
		t.Fatalf("Export 内容应只含过滤后级别: %s", buf.String())
	}
	// AppendLines 空切片为无操作
	v.AppendLines(nil)
	if v.Dropped() != 0 {
		t.Fatal("空切片追加不应产生变化")
	}
}
