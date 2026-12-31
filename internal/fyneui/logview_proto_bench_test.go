package fyneui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"image/color"
	"runtime"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// M0-4 H1 原型探针：用最薄的 widget.List + 三列 canvas.Text 模拟日志视图，
// 只用于测批量追加 / 持续追加 / 过滤搜索 / 内存曲线；M1 起由正式 LogView 基准替代。

type protoRow struct {
	ts, lv, msg *canvas.Text
}

func newProtoRow() *protoRow {
	r := &protoRow{
		ts:  canvas.NewText("", color.NRGBA{A: 255}),
		lv:  canvas.NewText("", color.NRGBA{A: 255}),
		msg: canvas.NewText("", color.NRGBA{A: 255}),
	}
	return r
}

type protoLogView struct {
	buf  *logBuf
	list *widget.List
	win  fyne.Window
	rows int
}

func newProtoLogView(b testing.TB, max int) *protoLogView {
	b.Helper()
	test.NewApp()
	p := &protoLogView{buf: newLogBuf(max)}
	p.list = widget.NewList(
		func() int { return p.buf.visibleLen() },
		func() fyne.CanvasObject {
			r := newProtoRow()
			return container.NewWithoutLayout(r.ts, r.lv, r.msg)
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			if id < 0 || id >= p.buf.visibleLen() {
				return
			}
			line := p.buf.lineAt(p.buf.visibleAt(int(id)))
			row := o.(*fyne.Container)
			r := &protoRow{
				ts:  row.Objects[0].(*canvas.Text),
				lv:  row.Objects[1].(*canvas.Text),
				msg: row.Objects[2].(*canvas.Text),
			}
			r.ts.Text = line.Time.Format("15:04:05.000")
			r.ts.Color = uikit.TokenLight().Text3
			r.lv.Text = line.Level.String()
			r.lv.Color = uikit.TokenLight().Text2
			r.msg.Text = line.Text
			r.msg.Color = uikit.TokenLight().Text
		},
	)
	p.win = test.NewWindow(p.list)
	p.win.Resize(fyne.NewSize(960, 640))
	return p
}

func makeProtoLine(i int) LogLine {
	levels := []LogLevel{LogDebug, LogInfo, LogWarn, LogError}
	return LogLine{
		Time:   time.Now(),
		Level:  levels[i%len(levels)],
		Source: LogStdout,
		Text:   fmt.Sprintf("task step %d: processing record batch with payload ok", i),
	}
}

func BenchmarkProtoList1k(b *testing.B) {
	b.Run("rows_10000", func(b *testing.B) {
		p := newProtoLogView(b, 100000)
		for i := 0; i < 10000; i++ {
			p.buf.append(makeProtoLine(i))
		}
		p.list.Refresh()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			p.list.Refresh()
		}
	})
	b.Run("rows_100000", func(b *testing.B) {
		p := newProtoLogView(b, 100000)
		for i := 0; i < 100000; i++ {
			p.buf.append(makeProtoLine(i))
		}
		p.list.Refresh()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			p.list.Refresh()
		}
	})
}

func BenchmarkProtoAppendBatch5000(b *testing.B) {
	p := newProtoLogView(b, 100000)
	p.list.Refresh()
	line := makeProtoLine(0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := 0; j < 5000; j++ {
			line.Text = fmt.Sprintf("batch line %d processing record with payload ok", j)
			p.buf.append(line)
		}
		p.list.Refresh()
	}
}

func BenchmarkProtoStreamFrame(b *testing.B) {
	// 每帧 33ms，约 2,000 行/秒 → 66 行/帧；-benchtime=303x ≈ 10 秒。
	p := newProtoLogView(b, 100000)
	p.list.Refresh()
	line := makeProtoLine(0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		base := i * 66
		for j := 0; j < 66; j++ {
			line.Text = fmt.Sprintf("stream line %d processing record with payload ok", base+j)
			p.buf.append(line)
		}
		p.list.Refresh()
		p.list.ScrollToBottom()
	}
}

func BenchmarkProtoFilterSearch100k(b *testing.B) {
	p := newProtoLogView(b, 100000)
	for i := 0; i < 100000; i++ {
		p.buf.append(makeProtoLine(i))
	}
	b.Run("filter_warn", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			p.buf.setLevelFilter(LogWarn)
			_ = p.buf.visibleLen()
		}
	})
	b.Run("search_keyword", func(b *testing.B) {
		p.buf.setLevelFilter()
		for i := 0; i < b.N; i++ {
			p.buf.setSearch("payload")
			_ = p.buf.visibleLen()
		}
	})
	b.Run("filter_and_search", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			p.buf.setLevelFilter(LogInfo, LogWarn, LogError)
			p.buf.setSearch("batch")
			_ = p.buf.visibleLen()
		}
	})
}

func TestProtoMemoryCurve(t *testing.T) {
	if testing.Short() {
		t.Skip("skip memory probe in short mode")
	}
	p := newProtoLogView(t, 100000)
	line := makeProtoLine(0)
	runtime.GC()
	for _, milestone := range []int{1000, 10000, 50000, 100000} {
		for p.buf.count < milestone {
			line.Text = fmt.Sprintf("memory line %d processing record with payload ok", p.buf.count)
			p.buf.append(line)
		}
		p.list.Refresh()
		runtime.GC()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		fmt.Printf("PROTO_MEM lines=%d heap_alloc_mb=%.2f total_alloc_mb=%.2f\n",
			milestone, float64(ms.HeapAlloc)/(1024*1024), float64(ms.TotalAlloc)/(1024*1024))
	}
}

// TestProtoHelperProcess 是 H2 探针的子进程：约 2,000 行/秒混合 stdout/stderr 输出 10 秒。
func TestProtoHelperProcess(t *testing.T) {
	if os.Getenv("FYNEPROTO_HELPER") != "1" {
		return
	}
	out := bufio.NewWriter(os.Stdout)
	errw := bufio.NewWriter(os.Stderr)
	const total = 20000
	for i := 0; i < total; i++ {
		if i%5 == 0 {
			fmt.Fprintf(errw, "chunk %d: stderr warning event emitted from worker\n", i)
			errw.Flush()
		} else {
			fmt.Fprintf(out, "chunk %d: stdout log event emitted from worker\n", i)
			out.Flush()
		}
		time.Sleep(500 * time.Microsecond)
	}
	os.Exit(0)
}

func TestProtoRealSubprocess(t *testing.T) {
	if testing.Short() {
		t.Skip("skip real subprocess probe in short mode")
	}
	p := newProtoLogView(t, 100000)
	p.list.Refresh()

	cmd := exec.Command(os.Args[0], "-test.run", "^TestProtoHelperProcess$")
	cmd.Env = append(os.Environ(), "FYNEPROTO_HELPER=1")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	linesCh := make(chan LogLine, 4096)
	var wg sync.WaitGroup
	scan := func(r io.Reader, src LogSource, lvl LogLevel) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			linesCh <- LogLine{Time: time.Now(), Level: lvl, Source: src, Text: sc.Text()}
		}
	}
	wg.Add(2)
	go scan(stdout, LogStdout, LogInfo)
	go scan(stderr, LogStderr, LogWarn)
	go func() { wg.Wait(); close(linesCh) }()

	var mu sync.Mutex
	received, frames, uiFlushes := 0, 0, 0
	var uiTime, flushWork time.Duration
	done := make(chan struct{})
	go func() {
		frame := make([]LogLine, 0, 512)
		ticker := time.NewTicker(33 * time.Millisecond)
		defer ticker.Stop()
		flush := func() {
			if len(frame) == 0 {
				return
			}
			batch := append([]LogLine(nil), frame...)
			frame = frame[:0]
			frames++
			t0 := time.Now()
			fyne.Do(func() {
				for _, ln := range batch {
					p.buf.append(ln)
				}
				p.list.Refresh()
				p.list.ScrollToBottom()
				mu.Lock()
				uiFlushes++
				uiTime += time.Since(t0)
				mu.Unlock()
			})
			flushWork += time.Since(t0)
		}
		for {
			select {
			case ln, ok := <-linesCh:
				if !ok {
					flush()
					close(done)
					return
				}
				frame = append(frame, ln)
				mu.Lock()
				received++
				mu.Unlock()
			case <-ticker.C:
				flush()
			}
		}
	}()
	<-done
	err = cmd.Wait()
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("helper failed: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	t.Logf("REAL_PROBE elapsed_ms=%.0f received=%d frames=%d ui_flushes=%d ui_work_ms=%.1f flush_work_ms=%.1f final_lines=%d dropped=%d rate=%.0f/s",
		float64(elapsed.Milliseconds()), received, frames, uiFlushes,
		float64(uiTime.Microseconds())/1000, float64(flushWork.Microseconds())/1000,
		p.buf.count, p.buf.dropped, float64(received)/elapsed.Seconds())
	if received != 20000 {
		t.Fatalf("expected 20000 lines, got %d", received)
	}
}
