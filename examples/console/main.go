// Console 是「脚本控制台」示例：运行一个真实子进程，把 stdout / stderr 以约 25ms 合帧
// 送进 LogView，演示过滤、搜索、跟随、复制与导出。
//
// 运行（Windows 需要 CGO 与 MinGW-w64 gcc，Linux 需要 gcc 与 X11/Wayland 头文件）：
//
//	go run ./examples/console
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

const frameInterval = 25 * time.Millisecond

type consoleApp struct {
	win fyne.Window

	logView     *fyneui.LogView
	cmdInput    *fyneui.Input
	argsInput   *fyneui.Input
	runBtn      *fyneui.Button
	stopBtn     *fyneui.Button
	levelSeg    *fyneui.Segmented
	searchBox   *fyneui.SearchBox
	followSw    *fyneui.Switch
	copyBtn     *fyneui.Button
	exportBtn   *fyneui.Button
	statusLabel *widget.Label

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
	lines   int
	started time.Time
	root    fyne.CanvasObject
}

func newConsoleApp() *consoleApp {
	c := &consoleApp{}
	c.build()
	return c
}

// demoCommand 返回默认演示命令（按平台选择 PowerShell / sh，持续输出约 200 行混合 stdout 与 stderr）。
func demoCommand() (string, string) {
	if runtime.GOOS == "windows" {
		return "powershell.exe", `-NoProfile -Command "1..200 | ForEach-Object { if ($_ % 5 -eq 0) { [Console]::Error.WriteLine('warn: step ' + $_ + ' retry') } else { 'info: step ' + $_ + ' processed' }; Start-Sleep -Milliseconds 30 }"`
	}
	return "sh", `-c "i=1; while [ $i -le 200 ]; do if [ $((i % 5)) -eq 0 ]; then echo 'warn: step '$i' retry' >&2; else echo 'info: step '$i' processed'; fi; sleep 0.03; i=$((i+1)); done"`
}

func (c *consoleApp) build() {
	cmd, args := demoCommand()

	c.logView = fyneui.NewLogView(fyneui.LogViewConfig{
		MaxLines:     100000,
		Follow:       true,
		EmptyText:    "暂无日志，点击「运行」启动脚本",
		OnLineTapped: func(_ fyneui.LogLine, _ int) {},
	})
	c.cmdInput = fyneui.NewInput(fyneui.InputConfig{Text: cmd, Placeholder: "命令或脚本路径，例如 powershell.exe"})
	c.argsInput = fyneui.NewInput(fyneui.InputConfig{Text: args, Placeholder: "命令行参数"})
	c.runBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "运行", Type: fyneui.ButtonPrimary, OnTapped: c.start})
	c.stopBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "停止", Danger: true, Disabled: true, OnTapped: c.stop})
	c.levelSeg = fyneui.NewSegmented(fyneui.SegmentedConfig{
		Options:  []string{"全部", "信息", "警告", "错误"},
		Selected: 0,
		OnChanged: func(i int) {
			switch i {
			case 1:
				c.logView.SetLevelFilter(fyneui.LogInfo)
			case 2:
				c.logView.SetLevelFilter(fyneui.LogWarn)
			case 3:
				c.logView.SetLevelFilter(fyneui.LogError)
			default:
				c.logView.SetLevelFilter()
			}
		},
	})
	c.searchBox = fyneui.NewSearchBox(fyneui.SearchBoxConfig{
		Placeholder: "搜索日志关键字",
		Width:       220,
		OnChanged:   func(s string) { c.logView.SetSearch(s) },
	})
	c.followSw = fyneui.NewSwitch(fyneui.SwitchConfig{Checked: true, OnChanged: func(v bool) {
		c.logView.SetFollow(v)
	}})
	c.copyBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "复制", OnTapped: c.copyLogs})
	c.exportBtn = fyneui.NewButton(fyneui.ButtonConfig{Text: "导出", OnTapped: c.exportLogs})
	c.statusLabel = widget.NewLabel("就绪")

	header := container.NewVBox(
		fyneui.Row(uikit.Spacing3,
			fyneui.Title("脚本控制台", 2),
			fyneui.Text("实时查看子进程的 stdout / stderr", fyneui.TextSecondary),
		),
		fyneui.Divider(),
	)
	cmdRow := container.NewBorder(nil, nil, widget.NewLabel("命令"), fyneui.Row(uikit.Spacing2, c.runBtn, c.stopBtn), c.cmdInput)
	argsRow := container.NewBorder(nil, nil, widget.NewLabel("参数"), nil, c.argsInput)
	tools := container.NewHBox(
		c.levelSeg,
		c.searchBox,
		fyneui.Text("跟随", fyneui.TextSecondary),
		c.followSw,
		fyneui.HSpace(uikit.Spacing2),
		c.copyBtn,
		c.exportBtn,
	)
	top := container.NewVBox(header, cmdRow, argsRow, container.NewPadded(tools))
	bottom := container.NewHBox(c.statusLabel)
	c.root = container.NewBorder(top, container.NewPadded(bottom), nil, nil, container.NewPadded(c.logView))
}

// setWindow 注入宿主窗口（导出对话框需要）。
func (c *consoleApp) setWindow(w fyne.Window) { c.win = w }

func (c *consoleApp) setStatus(s string) {
	if c.statusLabel != nil {
		c.statusLabel.SetText(s)
	}
}

// start 启动子进程并把输出合帧写入 LogView。
func (c *consoleApp) start() {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return
	}
	command := strings.TrimSpace(c.cmdInput.Text())
	if command == "" {
		c.mu.Unlock()
		c.setStatus("请输入要运行的命令")
		return
	}
	args := splitArgs(c.argsInput.Text())
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, command, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		c.mu.Unlock()
		c.setStatus("启动失败：" + err.Error())
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		c.mu.Unlock()
		c.setStatus("启动失败：" + err.Error())
		return
	}
	if err := cmd.Start(); err != nil {
		cancel()
		c.mu.Unlock()
		c.setStatus("启动失败：" + err.Error())
		return
	}
	c.running = true
	c.cancel = cancel
	c.lines = 0
	c.started = time.Now()
	c.mu.Unlock()

	c.logView.Clear()
	c.runBtn.SetDisabled(true)
	c.stopBtn.SetDisabled(false)
	c.setStatus("运行中…")

	lineCh := make(chan fyneui.LogLine, 2048)
	var wg sync.WaitGroup
	scan := func(r io.Reader, src fyneui.LogSource, level fyneui.LogLevel) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			text := sc.Text()
			lvl := level
			if src == fyneui.LogStderr && strings.Contains(strings.ToLower(text), "error") {
				lvl = fyneui.LogError
			}
			lineCh <- fyneui.LogLine{Time: time.Now(), Level: lvl, Source: src, Text: text}
		}
	}
	wg.Add(2)
	go scan(stdout, fyneui.LogStdout, fyneui.LogInfo)
	go scan(stderr, fyneui.LogStderr, fyneui.LogWarn)
	go func() {
		wg.Wait()
		close(lineCh)
	}()

	// 合帧：约 25ms 一帧批量写入，避免高频日志逐行刷 UI。
	done := make(chan struct{})
	go func() {
		frame := make([]fyneui.LogLine, 0, 512)
		ticker := time.NewTicker(frameInterval)
		defer ticker.Stop()
		flush := func() {
			if len(frame) == 0 {
				return
			}
			batch := append([]fyneui.LogLine(nil), frame...)
			frame = frame[:0]
			c.mu.Lock()
			c.lines += len(batch)
			c.mu.Unlock()
			fyne.Do(func() { c.logView.AppendLines(batch) })
		}
		for {
			select {
			case line, ok := <-lineCh:
				if !ok {
					flush()
					close(done)
					return
				}
				frame = append(frame, line)
			case <-ticker.C:
				flush()
			}
		}
	}()

	go func() {
		<-done
		err := cmd.Wait()
		cancel()
		c.mu.Lock()
		c.running = false
		lines := c.lines
		elapsed := time.Since(c.started)
		c.mu.Unlock()
		code := 0
		msg := "已结束"
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				code = exitErr.ExitCode()
				msg = fmt.Sprintf("已结束（退出码 %d）", code)
			} else {
				msg = "已结束：" + err.Error()
			}
		} else {
			msg = "已结束（退出码 0）"
		}
		summary := fmt.Sprintf("%s · 输出 %d 行 · 耗时 %.1fs", msg, lines, elapsed.Seconds())
		fyne.Do(func() {
			c.runBtn.SetDisabled(false)
			c.stopBtn.SetDisabled(true)
			c.setStatus(summary)
		})
	}()
}

// stop 终止当前运行的子进程。
func (c *consoleApp) stop() {
	c.mu.Lock()
	cancel := c.cancel
	running := c.running
	c.mu.Unlock()
	if !running || cancel == nil {
		return
	}
	cancel()
	fyne.Do(func() { c.setStatus("正在停止…") })
}

func (c *consoleApp) copyLogs() {
	var sb strings.Builder
	n, err := c.logView.Export(&sb)
	if err != nil {
		c.setStatus("复制失败：" + err.Error())
		return
	}
	if fyne.CurrentApp() != nil {
		fyne.CurrentApp().Clipboard().SetContent(sb.String())
	}
	c.setStatus(fmt.Sprintf("已复制 %d 行到剪贴板", n))
}

func (c *consoleApp) exportLogs() {
	if c.win == nil {
		c.setStatus("当前没有可用窗口，无法打开导出对话框")
		return
	}
	dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		if err != nil {
			c.setStatus("导出失败：" + err.Error())
			return
		}
		if wc == nil {
			return
		}
		defer wc.Close()
		n, werr := c.logView.Export(wc)
		if werr != nil {
			c.setStatus("导出失败：" + werr.Error())
			return
		}
		c.setStatus(fmt.Sprintf("已导出 %d 行到 %s", n, wc.URI().Name()))
	}, c.win).Show()
}

// splitArgs 按空白切分参数，支持单/双引号包裹含空格的片段。
func splitArgs(s string) []string {
	var args []string
	var cur strings.Builder
	var quote rune
	inToken := false
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
			inToken = true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if inToken {
				args = append(args, cur.String())
				cur.Reset()
				inToken = false
			}
		default:
			cur.WriteRune(r)
			inToken = true
		}
	}
	if inToken {
		args = append(args, cur.String())
	}
	return args
}

func main() {
	a := app.New()
	a.Settings().SetTheme(uikit.Light())
	w := a.NewWindow("脚本控制台 · fyne-ui-kit")
	c := newConsoleApp()
	c.setWindow(w)
	w.Resize(fyne.NewSize(1280, 800))
	w.SetContent(c.root)
	w.CenterOnScreen()
	w.SetOnClosed(func() {
		c.mu.Lock()
		cancel := c.cancel
		running := c.running
		c.mu.Unlock()
		if running && cancel != nil {
			cancel()
			time.Sleep(320 * time.Millisecond)
		}
	})
	w.ShowAndRun()
}
