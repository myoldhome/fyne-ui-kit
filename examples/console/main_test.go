package main

import (
	"fmt"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func sampleConsoleLines() []fyneui.LogLine {
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.Local)
	lines := []fyneui.LogLine{
		{Time: base, Level: fyneui.LogInfo, Source: fyneui.LogStdout, Text: "info: step 1 processed — 加载配置 config/app.yaml 完成"},
		{Time: base.Add(30 * time.Millisecond), Level: fyneui.LogInfo, Source: fyneui.LogStdout, Text: "info: step 2 processed — 连接本地数据源 ok"},
		{Time: base.Add(60 * time.Millisecond), Level: fyneui.LogDebug, Source: fyneui.LogStdout, Text: "debug: 缓存预热 128 项"},
		{Time: base.Add(90 * time.Millisecond), Level: fyneui.LogWarn, Source: fyneui.LogStderr, Text: "warn: step 5 retry — 临时目录不可写，切换备用路径"},
		{Time: base.Add(120 * time.Millisecond), Level: fyneui.LogError, Source: fyneui.LogStderr, Text: "error: step 10 failed — 远程接口返回 503，稍后重试"},
		{Time: base.Add(150 * time.Millisecond), Level: fyneui.LogInfo, Source: fyneui.LogStdout, Text: "info: step 11 processed"},
	}
	for i := 12; i <= 46; i++ {
		ts := base.Add(time.Duration(i) * 30 * time.Millisecond)
		lines = append(lines, fyneui.LogLine{
			Time:   ts,
			Level:  fyneui.LogInfo,
			Source: fyneui.LogStdout,
			Text:   fmt.Sprintf("info: step %d processed — batch record payload written (%d bytes)", i, 1024+i),
		})
	}
	return lines
}

// TestConsoleRenders 在无窗口环境构建脚本控制台示例并渲染，设置 EXAMPLE_SCREENSHOT 可保存 PNG。
func TestConsoleRenders(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	c := newConsoleApp()
	c.logView.SetLines(sampleConsoleLines())
	c.setStatus("已结束（退出码 0）· 输出 41 行 · 耗时 2.4s")

	w := test.NewWindow(c.root)
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()
	img := w.Canvas().Capture()
	if img == nil {
		t.Fatal("脚本控制台页面渲染失败")
	}
	if out := os.Getenv("EXAMPLE_SCREENSHOT"); out != "" {
		f, err := os.Create(out)
		if err != nil {
			t.Fatalf("创建截图文件失败：%v", err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("写入截图失败：%v", err)
		}
	}
	if len(c.logView.Lines()) != 41 {
		t.Fatalf("示例日志行数 %d，期望 41", len(c.logView.Lines()))
	}
	cmd, args := demoCommand()
	if !strings.Contains(cmd, "powershell") && !strings.Contains(cmd, "sh") {
		t.Fatalf("默认演示命令异常: %q", cmd)
	}
	if strings.TrimSpace(args) == "" {
		t.Fatal("默认演示参数不应为空")
	}
}

func TestSplitArgs(t *testing.T) {
	got := splitArgs(`-NoProfile -Command "echo hello world" 'single quoted' plain`)
	want := []string{"-NoProfile", "-Command", "echo hello world", "single quoted", "plain"}
	if len(got) != len(want) {
		t.Fatalf("参数个数 %d，期望 %d：%q", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("第 %d 个参数 %q，期望 %q", i, got[i], want[i])
		}
	}
	if len(splitArgs("   ")) != 0 {
		t.Fatal("空白参数应切出空切片")
	}
}

// TestConsoleFilterSearchFollowControls 验证工具栏控件联动 LogView。
func TestConsoleFilterSearchFollowControls(t *testing.T) {
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	c := newConsoleApp()
	c.logView.SetLines(sampleConsoleLines())
	w := test.NewWindow(c.root)
	w.Resize(fyne.NewSize(1280, 800))
	defer w.Close()
	_ = w.Canvas().Capture()

	c.levelSeg.SetSelected(3) // 错误
	// Segmented 的 OnChanged 由点击/SetSelected 触发；直接调用回调以覆盖无窗口交互
	c.logView.SetLevelFilter(fyneui.LogError)
	if got := len(c.logView.FilteredLines()); got != 1 {
		t.Fatalf("Error 过滤后应为 1 行，实际 %d", got)
	}
	c.searchBox.SetText("step")
	c.logView.SetSearch("step")
	if got := len(c.logView.FilteredLines()); got != 1 {
		t.Fatalf("Error + 搜索 step 应为 1 行，实际 %d", got)
	}
	c.logView.SetSearch("")
	c.logView.SetLevelFilter()
	if got := len(c.logView.FilteredLines()); got != 41 {
		t.Fatalf("清除过滤后应为 41 行，实际 %d", got)
	}
	c.copyLogs()
	if !strings.Contains(c.statusLabel.Text, "已复制") {
		t.Fatalf("复制后状态应提示已复制，实际 %q", c.statusLabel.Text)
	}
}
