package fyneui

import (
	"fmt"
	"io"
	"strings"
	"time"
)

// LogLevel 是日志级别。数值越小越详细。
type LogLevel int

const (
	LogDebug LogLevel = iota
	LogInfo
	LogWarn
	LogError
)

// String 返回级别的大写英文名，用于导出与渲染。
func (l LogLevel) String() string {
	switch l {
	case LogDebug:
		return "DEBUG"
	case LogInfo:
		return "INFO"
	case LogWarn:
		return "WARN"
	case LogError:
		return "ERROR"
	default:
		return "INFO"
	}
}

// LogSource 是日志来源流。
type LogSource int

const (
	LogStdout LogSource = iota
	LogStderr
)

// String 返回来源名。
func (s LogSource) String() string {
	if s == LogStderr {
		return "stderr"
	}
	return "stdout"
}

// LogLine 是一条日志记录。
type LogLine struct {
	Time   time.Time
	Level  LogLevel
	Source LogSource
	Text   string
}

// maxLogTextRunes 是单条日志文本保留的最大 rune 数，超出部分在入缓冲时截断并以「…」结尾。
const maxLogTextRunes = 1024

// truncateLogText 按 rune 安全截断超长文本，尾部加省略号。
func truncateLogText(s string, max int) string {
	if max <= 0 {
		return s
	}
	rs := []rune(s)
	if len(rs) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return string(rs[:max-1]) + "…"
}

// logBuf 是日志环形缓冲 + 过滤/搜索可见索引。非并发安全，由调用方加锁或限定在 UI 线程使用。
type logBuf struct {
	max       int
	ring      []LogLine
	head      int // 缓冲满时指向最旧一条
	count     int
	dropped   int
	levelSet  bool
	levelMask map[LogLevel]bool
	search    string // 已转小写
	visible   []int  // 可见行在逻辑序列（0=最旧）中的下标
	dirty     bool
}

func newLogBuf(max int) *logBuf {
	if max <= 0 {
		max = DefaultLogMaxLines
	}
	return &logBuf{max: max}
}

// DefaultLogMaxLines 是 LogView 默认保留的最大日志行数。
const DefaultLogMaxLines = 100000

// append 追加一条日志；缓冲满时丢弃最旧一条并累计 dropped。返回是否发生了丢弃。
func (b *logBuf) append(line LogLine) bool {
	line.Text = truncateLogText(line.Text, maxLogTextRunes)
	if b.dirty {
		// 过滤条件变更后的增量追加前，先把可见索引同步到当前数据。
		b.rebuildVisible()
	}
	active := b.levelSet || b.search != ""
	dropped := false
	if b.count < b.max {
		if len(b.ring) < b.max {
			b.ring = append(b.ring, line)
		} else {
			// 复用容量：ring 已按 max 预分配时直接写入逻辑尾位置。
			b.ring[b.physical(b.count)] = line
		}
		b.count++
	} else {
		b.ring[b.head] = line
		b.head = (b.head + 1) % b.max
		b.dropped++
		dropped = true
	}
	if !active {
		return dropped
	}
	if dropped {
		// 丢弃的是最旧一条：若它可见，所有可见下标前移一位并去掉 0。
		b.shiftVisibleAfterDrop()
	}
	if b.matches(line) {
		b.visible = append(b.visible, b.count-1)
	}
	return dropped
}

// physical 返回逻辑下标 i 在 ring 中的物理下标。
func (b *logBuf) physical(i int) int {
	if b.count < b.max {
		return i
	}
	return (b.head + i) % b.max
}

// shiftVisibleAfterDrop 处理逻辑序列整体前移一位：旧逻辑下标 i 变为 i-1，被丢弃的 0 号移出。
func (b *logBuf) shiftVisibleAfterDrop() {
	out := b.visible[:0]
	for _, idx := range b.visible {
		if idx == 0 {
			continue
		}
		out = append(out, idx-1)
	}
	b.visible = out
}

// setLines 重置缓冲为给定行，丢弃计数清零。
func (b *logBuf) setLines(lines []LogLine) {
	b.ring = b.ring[:0]
	b.head = 0
	b.count = 0
	b.dropped = 0
	b.visible = b.visible[:0]
	for _, line := range lines {
		b.append(line)
	}
	b.dropped = 0
	if len(lines) > b.max {
		b.dropped = len(lines) - b.max
	}
	b.dirty = false
}

// clear 清空缓冲并清零丢弃计数。
func (b *logBuf) clear() {
	b.ring = b.ring[:0]
	b.head = 0
	b.count = 0
	b.dropped = 0
	b.visible = b.visible[:0]
	b.dirty = false
}

// lines 返回缓冲中所有行的副本（按时间先后）。
func (b *logBuf) lines() []LogLine {
	out := make([]LogLine, b.count)
	for i := 0; i < b.count; i++ {
		out[i] = b.ring[b.physical(i)]
	}
	return out
}

// lineAt 返回逻辑下标 i 的行。
func (b *logBuf) lineAt(i int) LogLine {
	return b.ring[b.physical(i)]
}

func (b *logBuf) matches(line LogLine) bool {
	if b.levelSet && !b.levelMask[line.Level] {
		return false
	}
	if b.search == "" {
		return true
	}
	return strings.Contains(strings.ToLower(line.Text), b.search)
}

func (b *logBuf) rebuildVisible() {
	b.visible = b.visible[:0]
	if !b.levelSet && b.search == "" {
		b.dirty = false
		return
	}
	for i := 0; i < b.count; i++ {
		if b.matches(b.lineAt(i)) {
			b.visible = append(b.visible, i)
		}
	}
	b.dirty = false
}

// visibleIndices 返回可见行的逻辑下标列表。
func (b *logBuf) visibleIndices() []int {
	if !b.levelSet && b.search == "" {
		// 无过滤：可见即全体，返回 nil 表示直通，避免 O(n) 分配。
		return nil
	}
	if b.dirty {
		b.rebuildVisible()
	}
	return b.visible
}

// visibleLen 返回过滤后的可见行数。
func (b *logBuf) visibleLen() int {
	if !b.levelSet && b.search == "" {
		return b.count
	}
	if b.dirty {
		b.rebuildVisible()
	}
	return len(b.visible)
}

// visibleAt 返回第 i 条可见行在缓冲中的逻辑下标。
func (b *logBuf) visibleAt(i int) int {
	if !b.levelSet && b.search == "" {
		return i
	}
	if b.dirty {
		b.rebuildVisible()
	}
	return b.visible[i]
}

func (b *logBuf) filteredLines() []LogLine {
	if !b.levelSet && b.search == "" {
		return b.lines()
	}
	if b.dirty {
		b.rebuildVisible()
	}
	out := make([]LogLine, len(b.visible))
	for i, idx := range b.visible {
		out[i] = b.lineAt(idx)
	}
	return out
}

// setLevelFilter 设置级别过滤；传入空表示不过滤。
func (b *logBuf) setLevelFilter(levels ...LogLevel) {
	if len(levels) == 0 {
		b.levelSet = false
		b.levelMask = nil
	} else {
		b.levelSet = true
		b.levelMask = make(map[LogLevel]bool, len(levels))
		for _, l := range levels {
			b.levelMask[l] = true
		}
	}
	b.dirty = true
}

// setSearch 设置关键字搜索（大小写不敏感子串）；空串表示不搜索。
func (b *logBuf) setSearch(keyword string) {
	b.search = strings.ToLower(keyword)
	b.dirty = true
}

// export 将当前过滤后的日志按纯文本写入 w，返回写入行数。
func (b *logBuf) export(w io.Writer) (int, error) {
	lines := b.filteredLines()
	for i, line := range lines {
		ts := line.Time.Format("2006-01-02 15:04:05.000")
		if _, err := fmt.Fprintf(w, "%s [%s] %s\n", ts, line.Level.String(), line.Text); err != nil {
			return i, err
		}
	}
	return len(lines), nil
}
