package fyneui

import (
	"fmt"
	"image/color"
	"io"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

const (
	// LogRowHeight 是 LogView 单行固定高度（4px 栅格）。
	LogRowHeight float32 = 24
	// logTimeWidth 是时间列固定宽度。
	logTimeWidth float32 = 96
	// logLevelWidth 是级别列固定宽度。
	logLevelWidth float32 = 48
	// logPadX 是行左右内边距。
	logPadX float32 = 8
)

// LogViewConfig 是日志视图配置。
type LogViewConfig struct {
	MaxLines     int                // 环形缓冲上限，<=0 时取 DefaultLogMaxLines（100,000）
	Follow       bool               // 是否跟随最新日志（默认开启；Paused 为 true 时初始暂停）
	Paused       bool               // 初始暂停跟随（用于需要从历史日志开始浏览的场景）
	LevelFilter  []LogLevel         // 初始级别过滤；空表示不过滤
	EmptyText    string             // 无日志时的空态文案，默认「暂无日志」
	OnLineTapped func(LogLine, int) // 点击某行回调，第二参数为该行在可见列表中的下标
}

// LogView 是实时日志视图：固定行高虚拟滚动、环形缓冲上限、级别过滤、关键字搜索、
// 自动跟随/上翻暂停/回到最新、丢弃提示。
type LogView struct {
	widget.BaseWidget
	cfg          LogViewConfig
	buf          *logBuf
	follow       bool
	render       *logViewRenderer
	emptyTextSet bool
	localeSub    *localeSubscription
}

// NewLogView 创建日志视图。EmptyText 为空时使用当前 locale 的 logview.empty 文案。
func NewLogView(cfg LogViewConfig) *LogView {
	if cfg.MaxLines <= 0 {
		cfg.MaxLines = DefaultLogMaxLines
	}
	textSet := cfg.EmptyText != ""
	if !textSet {
		cfg.EmptyText = LocaleText(LocaleKeyLogViewEmpty)
	}
	v := &LogView{cfg: cfg, buf: newLogBuf(cfg.MaxLines), follow: !cfg.Paused, emptyTextSet: textSet}
	if len(cfg.LevelFilter) > 0 {
		v.buf.setLevelFilter(cfg.LevelFilter...)
	}
	v.ExtendBaseWidget(v)
	return v
}

// Append 追加一条日志。
func (v *LogView) Append(line LogLine) {
	v.beforeChange()
	v.buf.append(line)
	v.afterChange()
}

// AppendLines 批量追加日志。批量写入只触发一次刷新与滚动。
func (v *LogView) AppendLines(lines []LogLine) {
	if len(lines) == 0 {
		return
	}
	v.beforeChange()
	for _, line := range lines {
		v.buf.append(line)
	}
	v.afterChange()
}

// SetLines 重置为给定日志（丢弃计数清零，游标按当前跟随状态回到最新或保留在顶部）。
func (v *LogView) SetLines(lines []LogLine) {
	v.beforeChange()
	v.buf.setLines(lines)
	v.afterChange()
}

// Clear 清空日志与丢弃计数。
func (v *LogView) Clear() {
	v.buf.clear()
	v.afterChange()
}

// SetLevelFilter 设置级别过滤；不传参数表示显示全部级别。
func (v *LogView) SetLevelFilter(levels ...LogLevel) {
	v.beforeChange()
	v.buf.setLevelFilter(levels...)
	v.afterChange()
}

// SetSearch 设置关键字搜索（大小写不敏感子串）；空串清除搜索。
func (v *LogView) SetSearch(keyword string) {
	v.beforeChange()
	v.buf.setSearch(keyword)
	v.afterChange()
}

// SetFollow 主动恢复（true）或暂停（false）自动跟随。恢复时立即滚到底部。
func (v *LogView) SetFollow(follow bool) {
	if v.follow == follow {
		if follow {
			v.scrollToBottom()
		}
		v.syncView()
		return
	}
	v.follow = follow
	if follow {
		v.scrollToBottom()
	}
	v.syncView()
}

// Lines 返回缓冲中全部日志的副本。
func (v *LogView) Lines() []LogLine { return v.buf.lines() }

// FilteredLines 返回经过级别过滤与搜索后的日志副本。
func (v *LogView) FilteredLines() []LogLine { return v.buf.filteredLines() }

// Dropped 返回因超出缓冲上限被丢弃的最旧日志条数。
func (v *LogView) Dropped() int { return v.buf.dropped }

// Export 将当前过滤结果按纯文本写入 w（格式：`2006-01-02 15:04:05.000 [LEVEL] text`），返回写入行数。
func (v *LogView) Export(w io.Writer) (int, error) { return v.buf.export(w) }

// beforeChange 在修改数据前按当前滚动位置判定用户是否上翻：跟随中离开底部则暂停。
func (v *LogView) beforeChange() {
	if v.render != nil {
		v.checkFollowOnScroll()
	}
}

func (v *LogView) afterChange() {
	r := v.render
	if r == nil {
		return
	}
	// sync 内部已完成样式更新与列表刷新；这里只补滚动，避免同一次数据变化触发多轮整表刷新。
	r.sync()
	if v.follow && r.list.Size().Height > 0 {
		r.list.ScrollToBottom()
	}
}

func (v *LogView) scrollToBottom() {
	r := v.render
	if r != nil && r.list.Size().Height > 0 {
		r.list.ScrollToBottom()
	}
}

func (v *LogView) syncView() {
	if v.render != nil {
		v.render.sync()
	}
}

// checkFollowOnScroll 检测用户滚动位置：跟随中离开底部则暂停，暂停中回到底部则恢复。
// 每次数据变化（Append/过滤/SetLines）与主动调 SetFollow 时在 UI 线程调用。
func (v *LogView) checkFollowOnScroll() {
	r := v.render
	if r == nil {
		return
	}
	viewport := r.list.Size().Height
	if viewport <= 0 {
		return
	}
	content := float32(v.buf.visibleLen()) * LogRowHeight
	if content <= viewport+LogRowHeight {
		// 内容不足一屏、无法滚动：不据此改变跟随状态（初始暂停不会被误恢复）。
		return
	}
	if !v.atBottom() {
		if v.follow {
			v.follow = false
			r.sync()
		}
	} else if !v.follow {
		v.follow = true
		r.sync()
	}
}

// atBottom 判断列表当前是否在底部（固定行高下留 1 行容差）。
func (v *LogView) atBottom() bool {
	r := v.render
	if r == nil {
		return true
	}
	n := v.buf.visibleLen()
	if n == 0 {
		return true
	}
	content := float32(n) * LogRowHeight
	viewport := r.list.Size().Height
	if viewport <= 0 || content <= viewport+LogRowHeight {
		return true
	}
	return r.list.GetScrollOffset() >= content-viewport-LogRowHeight
}

// CreateRenderer 创建日志视图渲染器。
func (v *LogView) CreateRenderer() fyne.WidgetRenderer {
	if v.render == nil {
		r := &logViewRenderer{owner: v}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
		r.bannerBg = newRoundRect(color.Transparent, color.Transparent, 0, 0)
		r.bannerText = textObj("", uikit.FS12, color.Black, false)
		r.list = widget.NewList(
			func() int { return v.buf.visibleLen() },
			func() fyne.CanvasObject { return newLogRow(v) },
			func(id widget.ListItemID, o fyne.CanvasObject) {
				row, ok := o.(*logRow)
				if !ok || id < 0 || id >= v.buf.visibleLen() {
					return
				}
				row.setLine(v.buf.lineAt(v.buf.visibleAt(int(id))), int(id))
			},
		)
		r.list.HideSeparators = true
		if !v.emptyTextSet {
			v.cfg.EmptyText = LocaleText(LocaleKeyLogViewEmpty)
		}
		r.empty = NewEmpty(EmptyConfig{Text: v.cfg.EmptyText})
		r.noMatch = NewEmpty(EmptyConfig{Text: LocaleText(LocaleKeyLogViewNoMatch), Detail: LocaleText(LocaleKeyLogViewNoMatchDetail)})
		v.localeSub = subscribeLocaleChange(func() {
			if v.render == nil {
				return
			}
			if !v.emptyTextSet && v.render.empty != nil {
				text := LocaleText(LocaleKeyLogViewEmpty)
				v.cfg.EmptyText = text
				v.render.empty.SetText(text)
			}
			if v.render.noMatch != nil {
				v.render.noMatch.SetText(LocaleText(LocaleKeyLogViewNoMatch))
				v.render.noMatch.SetDetail(LocaleText(LocaleKeyLogViewNoMatchDetail))
			}
		})
		r.jump = NewButton(ButtonConfig{
			Text: "回到最新",
			Size: SizeSmall,
			OnTapped: func() {
				v.SetFollow(true)
			},
		})
		v.render = r
		r.sync()
	}
	return v.render
}

type logViewRenderer struct {
	owner         *LogView
	bg            *canvas.Rectangle
	bannerBg      *canvas.Rectangle
	bannerText    *canvas.Text
	list          *widget.List
	empty         *Empty
	noMatch       *Empty
	jump          *Button
	bannerDropped int
	bannerHidden  bool
}

// bannerHeight 返回丢弃提示条高度（可见时）。
func (r *logViewRenderer) bannerHeight() float32 {
	if r.owner.buf.dropped <= 0 {
		return 0
	}
	return 28
}

func (r *logViewRenderer) sync() {
	if r == nil || r.bg == nil {
		return
	}
	tok := paletteOfWidget(r.owner)
	r.bg.FillColor = tok.Surface0
	r.bg.StrokeColor = tok.Border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = uikit.RadiusMD
	r.bg.Refresh()

	dropped := r.owner.buf.dropped
	if dropped > 0 {
		_, soft, _, text := statusColors(tok, StatusWarning)
		changed := r.bannerDropped != dropped
		r.bannerBg.FillColor = soft
		r.bannerText.Color = text
		if changed {
			r.bannerText.Text = fmt.Sprintf("已达缓冲区上限，已丢弃最早的 %d 条日志（保留最近 %d 条）", dropped, r.owner.buf.count)
			r.bannerDropped = dropped
		}
		if r.bannerHidden {
			r.bannerBg.Show()
			r.bannerText.Show()
			r.bannerHidden = false
		}
		r.bannerBg.Refresh()
		r.bannerText.Refresh()
	} else {
		if !r.bannerHidden {
			r.bannerBg.Hide()
			r.bannerText.Hide()
			r.bannerHidden = true
			r.bannerDropped = 0
		}
	}

	count := r.owner.buf.count
	visible := r.owner.buf.visibleLen()
	if count == 0 {
		r.empty.Show()
		r.noMatch.Hide()
	} else if visible == 0 {
		r.empty.Hide()
		r.noMatch.Show()
	} else {
		r.empty.Hide()
		r.noMatch.Hide()
	}
	if !r.owner.follow && visible > 0 {
		r.jump.Show()
	} else {
		r.jump.Hide()
	}
	r.list.Refresh()
}

func (r *logViewRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	bh := r.bannerHeight()
	x, y := float32(1), float32(1)
	w := size.Width - 2
	h := size.Height - 2
	if bh > 0 {
		r.bannerBg.Resize(fyne.NewSize(w, bh))
		r.bannerBg.Move(fyne.NewPos(x, y))
		r.bannerText.Resize(fyne.NewSize(w-uikit.Spacing3*2, bh))
		r.bannerText.Move(fyne.NewPos(x+uikit.Spacing3, y+(bh-r.bannerText.MinSize().Height)/2))
		y += bh
		h -= bh
	}
	if h < 0 {
		h = 0
	}
	r.list.Resize(fyne.NewSize(w, h))
	r.list.Move(fyne.NewPos(x, y))
	r.empty.Resize(fyne.NewSize(w, h))
	r.empty.Move(fyne.NewPos(x, y))
	r.noMatch.Resize(fyne.NewSize(w, h))
	r.noMatch.Move(fyne.NewPos(x, y))
	bw, bh2 := r.jump.MinSize().Width, r.jump.MinSize().Height
	r.jump.Resize(fyne.NewSize(bw, bh2))
	r.jump.Move(fyne.NewPos(size.Width-bw-uikit.Spacing4, size.Height-bh2-uikit.Spacing4))
}

func (r *logViewRenderer) MinSize() fyne.Size {
	return fyne.NewSize(320, 180)
}

func (r *logViewRenderer) Refresh() {
	r.sync()
	r.bg.Refresh()
}

func (r *logViewRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.bannerBg, r.bannerText, r.list, r.empty, r.noMatch, r.jump}
}

func (r *logViewRenderer) Destroy() {
	if r.owner != nil && r.owner.localeSub != nil {
		r.owner.localeSub.stop()
		r.owner.localeSub = nil
	}
}

// logRow 是日志视图的单行（固定行高 24px）。
type logRow struct {
	widget.BaseWidget
	view  *LogView
	line  LogLine
	index int
	bg    *canvas.Rectangle
	ts    *canvas.Text
	level *canvas.Text
	msg   *canvas.Text
	msgW  float32
}

var _ fyne.Tappable = (*logRow)(nil)

func newLogRow(v *LogView) *logRow {
	r := &logRow{view: v}
	r.ExtendBaseWidget(r)
	return r
}

func (r *logRow) CreateRenderer() fyne.WidgetRenderer {
	r.bg = newRoundRect(color.Transparent, color.Transparent, 0, 0)
	r.ts = textObj("", uikit.FS12, color.Black, false)
	r.level = textObj("", uikit.FS12, color.Black, false)
	r.msg = textObj("", uikit.FS12, color.Black, false)
	r.sync()
	return &logRowRenderer{owner: r}
}

func (r *logRow) setLine(line LogLine, index int) {
	r.line = line
	r.index = index
	if r.ts == nil {
		return
	}
	r.ts.Text = line.Time.Format("15:04:05.000")
	r.level.Text = line.Level.String()
	r.applyMessage()
	r.sync()
}

func (r *logRow) sync() {
	if r.ts == nil {
		return
	}
	tok := paletteOfWidget(r)
	r.ts.Color = tok.Text3
	r.ts.Refresh()
	switch r.line.Level {
	case LogDebug:
		r.level.Color = tok.Text3
	case LogInfo:
		r.level.Color = tok.Text2
	case LogWarn:
		r.level.Color = tok.Warning
	case LogError:
		r.level.Color = tok.Error
	default:
		r.level.Color = tok.Text2
	}
	r.level.Refresh()
	r.msg.Color = tok.Text
	r.msg.Refresh()
}

// applyMessage 按当前消息区宽度对文本做 rune 安全截断并追加省略号（Q7）。
func (r *logRow) applyMessage() {
	if r.msg == nil {
		return
	}
	r.msg.Text = ellipsizeLogText(r.line.Text, r.msgW, uikit.FS12)
}

func (r *logRow) Tapped(*fyne.PointEvent) {
	if r.view != nil && r.view.cfg.OnLineTapped != nil {
		r.view.cfg.OnLineTapped(r.line, r.index)
	}
}

type logRowRenderer struct {
	owner *logRow
}

func (r *logRowRenderer) Layout(size fyne.Size) {
	r.owner.bg.Resize(size)
	r.owner.bg.Move(fyne.NewPos(0, 0))
	tsW := logTimeWidth
	lvW := logLevelWidth
	msgX := logPadX + tsW + uikit.Spacing2 + lvW + uikit.Spacing2
	msgW := size.Width - msgX - logPadX
	if msgW < 0 {
		msgW = 0
	}
	lineH := r.owner.ts.MinSize().Height
	y := (size.Height - lineH) / 2
	r.owner.ts.Resize(fyne.NewSize(tsW, lineH))
	r.owner.ts.Move(fyne.NewPos(logPadX, y))
	r.owner.level.Resize(fyne.NewSize(lvW, lineH))
	r.owner.level.Move(fyne.NewPos(logPadX+tsW+uikit.Spacing2, y))
	r.owner.msgW = msgW
	r.owner.applyMessage()
	if r.owner.msgW >= 0 {
		r.owner.msg.Refresh()
	}
	lh := r.owner.msg.MinSize().Height
	ly := (size.Height - lh) / 2
	r.owner.msg.Resize(fyne.NewSize(msgW, lh))
	r.owner.msg.Move(fyne.NewPos(msgX, ly))
}

// ellipsizeLogText 在 maxWidth 像素内对超宽文本做 rune 安全截断，尾部补「…」。
func ellipsizeLogText(s string, maxWidth, size float32) string {
	if maxWidth <= 0 {
		return ""
	}
	if measure(s, size, false).Width <= maxWidth {
		return s
	}
	rs := []rune(s)
	lo, hi := 0, len(rs)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if measure(string(rs[:mid])+"…", size, false).Width <= maxWidth {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if lo <= 0 {
		return "…"
	}
	return string(rs[:lo]) + "…"
}

func (r *logRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(240, LogRowHeight)
}

func (r *logRowRenderer) Refresh() {
	r.owner.sync()
}

func (r *logRowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.owner.bg, r.owner.ts, r.owner.level, r.owner.msg}
}

func (r *logRowRenderer) Destroy() {}
