package fyneui

import (
	"fmt"
	"runtime"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func newBenchLogView(b *testing.B, cfg LogViewConfig) (*LogView, fyne.Window) {
	b.Helper()
	app := test.NewApp()
	app.Settings().SetTheme(uikit.Light())
	if cfg.MaxLines == 0 {
		cfg.MaxLines = DefaultLogMaxLines
	}
	v := NewLogView(cfg)
	win := test.NewWindow(v)
	win.Resize(fyne.NewSize(960, 640))
	_ = win.Canvas().Capture()
	return v, win
}

// BenchmarkLogViewAppendBatch5000 测单批 5,000 行 AppendLines + 刷新的 UI 线程耗时。
func BenchmarkLogViewAppendBatch5000(b *testing.B) {
	v, win := newBenchLogView(b, LogViewConfig{MaxLines: 100000})
	defer win.Close()
	batch := makeLines(5000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v.AppendLines(batch)
	}
}

// BenchmarkLogViewStream2000 测 2,000 行/秒持续输出：每次迭代 = 33ms 合帧窗口内的 66 行，
// 用 -benchtime=303x 约等于模拟 10 秒。
func BenchmarkLogViewStream2000(b *testing.B) {
	v, win := newBenchLogView(b, LogViewConfig{MaxLines: 100000})
	defer win.Close()
	frame := makeLines(66)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v.AppendLines(frame)
	}
	b.StopTimer()
	if b.N > 0 {
		b.ReportMetric(66e9/float64(b.Elapsed().Nanoseconds())*float64(b.N), "lines/s")
	}
}

// BenchmarkLogViewFilterSearch100k 测 10 万行缓冲下的级别过滤、关键字搜索与组合过滤耗时。
func BenchmarkLogViewFilterSearch100k(b *testing.B) {
	v, win := newBenchLogView(b, LogViewConfig{MaxLines: 100000})
	defer win.Close()
	v.AppendLines(makeLines(100000))

	b.Run("filter_warn", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			v.SetLevelFilter(LogWarn)
			_ = v.FilteredLines()
		}
	})
	b.Run("search_keyword", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			v.SetLevelFilter()
			v.SetSearch("message 999")
			_ = v.FilteredLines()
		}
	})
	b.Run("filter_and_search", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			v.SetLevelFilter(LogInfo, LogWarn, LogError)
			v.SetSearch("message")
			_ = v.FilteredLines()
		}
	})
}

// BenchmarkLogViewMemoryCurve 记录指定行数写入后（GC 后）的 HeapAlloc 净增量。
// 建议用 -benchtime=1x -benchmem -count=1 运行。
func BenchmarkLogViewMemoryCurve(b *testing.B) {
	for _, n := range []int{1000, 10000, 50000, 100000} {
		b.Run(fmt.Sprintf("lines_%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				v, win := newBenchLogView(b, LogViewConfig{MaxLines: 100000})
				lines := makeLines(n)
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				v.AppendLines(lines)
				runtime.GC()
				runtime.ReadMemStats(&after)
				delta := (int64(after.HeapAlloc) - int64(before.HeapAlloc)) / (1024 * 1024)
				b.ReportMetric(float64(delta), "heapDelta_MB")
				b.ReportMetric(float64(after.HeapAlloc)/(1024*1024), "heapAfter_MB")
				win.Close()
			}
		})
	}
}
