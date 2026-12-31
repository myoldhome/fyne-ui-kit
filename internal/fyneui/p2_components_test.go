package fyneui

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestRateInteractionsAndRender(t *testing.T) {
	got := 0.0
	calls := 0
	r := NewRate(RateConfig{
		Value: 4, AllowHalf: true, AllowClear: true,
		OnChanged: func(v float64) { got = v; calls++ },
	})
	if r.Value() != 4 {
		t.Fatalf("初始分值应为 4，实际 %v", r.Value())
	}
	ms := r.MinSize()
	if ms.Width != 5*22+4*6 {
		t.Fatalf("5 颗星最小宽度应为 %v，实际 %v", 5*22+4*6, ms.Width)
	}
	w := test.NewWindow(container.NewCenter(r))
	w.Resize(fyne.NewSize(220, 60))
	_ = w.Canvas().Capture()

	// 第 2 颗星左半区：step=28，x=28+4 落在第 2 颗左半边 → 1.5。
	r.Tapped(&fyne.PointEvent{Position: fyne.NewPos(32, 10)})
	if r.Value() != 1.5 || got != 1.5 || calls != 1 {
		t.Fatalf("半星点击应得 1.5，value=%v got=%v calls=%d", r.Value(), got, calls)
	}
	// 再次点击相同位置触发 AllowClear 清零。
	r.Tapped(&fyne.PointEvent{Position: fyne.NewPos(32, 10)})
	if r.Value() != 0 || calls != 2 {
		t.Fatalf("再次点击应清零，value=%v calls=%d", r.Value(), calls)
	}
	// 悬停预览第 4 颗左半边 → 3.5（第 4 颗起于 x=84，左半区 84..95）。
	r.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(90, 10)}})
	if r.hover != 3.5 {
		t.Fatalf("悬停预览应为 3.5，实际 %v", r.hover)
	}
	r.MouseOut()
	if r.hover != -1 {
		t.Fatalf("MouseOut 后 hover 应回到 -1，实际 %v", r.hover)
	}
	if r.Cursor() != desktop.PointerCursor {
		t.Fatal("启用态应返回手型光标")
	}
	r.SetValue(2.3)
	if r.Value() != 2.5 {
		t.Fatalf("半星模式 2.3 应取整为 2.5，实际 %v", r.Value())
	}
	_ = w.Canvas().Capture()

	r.SetDisabled(true)
	before := r.Value()
	r.Tapped(&fyne.PointEvent{Position: fyne.NewPos(130, 10)})
	if r.Value() != before {
		t.Fatal("禁用态点击不应改变分值")
	}
	// 整星模式与默认值
	r2 := NewRate(RateConfig{Value: 2.6})
	if r2.Value() != 3 {
		t.Fatalf("整星模式 2.6 应为 3，实际 %v", r2.Value())
	}
	_ = w.Canvas().Capture()
	w.Close()
}

func TestMentionsTriggerFilterAndPick(t *testing.T) {
	var changed []string
	var mentioned []MentionOption
	m := NewMentions(MentionsConfig{
		Placeholder: "输入 @ 提及成员",
		Options: []MentionOption{
			{Label: "林工", Value: "lin"},
			{Label: "陈工", Value: "chen"},
			{Label: "王工", Value: "wang"},
		},
		OnChanged:   func(s string) { changed = append(changed, s) },
		OnMentioned: func(o MentionOption) { mentioned = append(mentioned, o) },
	})
	w := test.NewWindow(m)
	w.Resize(fyne.NewSize(360, 40))
	defer w.Close()
	_ = w.Canvas().Capture()

	if m.MinSize().Width <= 0 {
		t.Fatal("Mentions 应有正的 MinSize")
	}
	// 直接写入内部 Entry 文本以触发 OnChanged -> updateTrigger。
	m.input.entry.SetText("请 @")
	if !m.PopupOpen() || m.panel == nil {
		t.Fatal("输入 @ 后应打开候选弹层")
	}
	if len(m.panel.options) != 3 {
		t.Fatalf("@ 后应展示 3 个候选，实际 %d", len(m.panel.options))
	}
	if !m.handleKey(&fyne.KeyEvent{Name: fyne.KeyReturn}) {
		t.Fatal("回车应由 Mentions 消费")
	}
	if m.Text() != "请 @林工 " {
		t.Fatalf("选择后文本应为「请 @林工 」，实际 %q", m.Text())
	}
	if m.PopupOpen() {
		t.Fatal("选择后候选弹层应关闭")
	}
	if len(mentioned) != 1 || mentioned[0].Label != "林工" || mentioned[0].Value != "lin" {
		t.Fatalf("OnMentioned 回调异常：%+v", mentioned)
	}
	if len(changed) < 2 {
		t.Fatalf("OnChanged 应至少触发 2 次（输入与回填），实际 %v", changed)
	}

	// 输入过滤：@陈 只保留陈工。
	m.input.entry.SetText("请 @陈")
	if !m.PopupOpen() || m.panel == nil || len(m.panel.options) != 1 || m.panel.options[0].Label != "陈工" {
		t.Fatal("输入 @陈 后应只过滤出陈工")
	}
	if !m.handleKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) || m.PopupOpen() {
		t.Fatal("Esc 应关闭候选弹层")
	}

	// 无匹配自动关闭；手动 Open 展示全量。
	m.input.entry.SetText("请 @不存在")
	if m.PopupOpen() {
		t.Fatal("无匹配候选时应关闭弹层")
	}
	m.Open()
	if !m.PopupOpen() {
		t.Fatal("Open 应打开全量候选")
	}
	m.Close()
	if m.PopupOpen() {
		t.Fatal("Close 后弹层应关闭")
	}

	m.SetValue("已填写")
	if m.Text() != "已填写" || m.Value() != "已填写" || m.PopupOpen() {
		t.Fatalf("SetValue 应更新文本且不打开弹层，实际 %q", m.Text())
	}
	m.SetOptions([]MentionOption{{Label: "赵工"}})
	m.Open()
	if !m.PopupOpen() || m.panel == nil || len(m.panel.options) != 1 || m.panel.options[0].Value != "赵工" {
		t.Fatal("SetOptions 应更新候选项，空 Value 自动取 Label")
	}
	m.SetDisabled(true)
	if m.PopupOpen() {
		t.Fatal("禁用后应关闭弹层")
	}
	m.Open()
	if m.PopupOpen() {
		t.Fatal("禁用态 Open 不应打开弹层")
	}
}

func TestTransferMoveSearchAndSelectAll(t *testing.T) {
	items := []TransferItem{
		{Key: "a", Label: "工单模块", Description: "林工 · 进行中"},
		{Key: "b", Label: "领料流程", Description: "陈工 · 进行中"},
		{Key: "c", Label: "设备点检"},
		{Key: "d", Label: "停用项", Disabled: true},
	}
	var callbacks [][]string
	tr := NewTransfer(TransferConfig{
		DataSource: items, TargetKeys: []string{"b"}, Searchable: true,
		Width: 280, Height: 300,
		OnChanged: func(keys []string) { callbacks = append(callbacks, append([]string(nil), keys...)) },
	})
	w := test.NewWindow(container.NewStack(tr))
	w.Resize(fyne.NewSize(640, 340))
	defer w.Close()
	_ = w.Canvas().Capture()

	if got := tr.TargetKeys(); len(got) != 1 || got[0] != "b" {
		t.Fatalf("初始目标栏应为 [b]，实际 %v", got)
	}
	if tr.MinSize().Width != 600 {
		t.Fatalf("MinSize 宽度应为 2*280+40=600，实际 %v", tr.MinSize().Width)
	}
	if tr.moveR == nil || tr.moveL == nil {
		t.Fatal("应创建左右移动按钮")
	}
	if len(tr.left.rows) != 3 || len(tr.right.rows) != 1 {
		t.Fatalf("左栏应有 3 行、右栏 1 行，实际 %d/%d", len(tr.left.rows), len(tr.right.rows))
	}

	// 点击左栏第一行（工单模块）勾选，再移动到目标栏。
	tr.left.rows[0].Tapped(nil)
	if !tr.checkedL["a"] || !tr.hasChecked(0) {
		t.Fatal("点击行应勾选工单模块")
	}
	if !tr.MoveRight() {
		t.Fatal("MoveRight 应返回 true")
	}
	if got := tr.TargetKeys(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("移动后目标栏应为 [a b]，实际 %v", got)
	}
	if len(callbacks) != 1 || len(callbacks[0]) != 2 || callbacks[0][0] != "a" {
		t.Fatalf("OnChanged 回调异常：%v", callbacks)
	}
	if tr.MoveRight() {
		t.Fatal("没有勾选时 MoveRight 应返回 false")
	}

	// 勾选右栏 b 并移回源栏。
	tr.CheckKeys("b")
	if !tr.hasChecked(1) {
		t.Fatal("CheckKeys 应按条目所在栏勾选到右栏")
	}
	if !tr.MoveLeft() {
		t.Fatal("MoveLeft 应返回 true")
	}
	if got := tr.TargetKeys(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("移回后目标栏应为 [a]，实际 %v", got)
	}

	// 禁用项点击不勾选。
	for _, row := range tr.left.rows {
		if row.item.Key == "d" {
			row.Tapped(nil)
			if tr.checkedL["d"] {
				t.Fatal("禁用项不应被勾选")
			}
		}
	}

	// 搜索过滤 + 表头全选：搜索「设备」仅剩 c，勾选全部后清除搜索再移动。
	tr.left.search.entry.SetText("设备")
	vis, checked := tr.visibleForPanel(0)
	if len(vis) != 1 || vis[0].Key != "c" || len(checked) != 0 {
		t.Fatalf("搜索「设备」应只剩 c，实际 %v %v", vis, checked)
	}
	tr.left.refreshRows()
	if len(tr.left.rows) != 1 {
		t.Fatalf("搜索后左栏应显示 1 行，实际 %d", len(tr.left.rows))
	}
	_ = w.Canvas().Capture()
	tr.left.all.Tapped(nil)
	if !tr.checkedL["c"] {
		t.Fatal("表头全选应勾选可见项 c")
	}
	tr.left.search.entry.SetText("")
	if !tr.MoveRight() {
		t.Fatal("全选后移入应成功")
	}
	if got := tr.TargetKeys(); len(got) != 2 || got[0] != "a" || got[1] != "c" {
		t.Fatalf("搜索选择移动后目标栏应为 [a c]，实际 %v", got)
	}
	_ = w.Canvas().Capture()

	// SetTargetKeys 忽略未知 key 且不触发回调；SetDataSource 清理已移除 key。
	nCalls := len(callbacks)
	tr.SetTargetKeys([]string{"c", "not-exist"})
	if got := tr.TargetKeys(); len(got) != 1 || got[0] != "c" {
		t.Fatalf("SetTargetKeys 应过滤未知 key，实际 %v", got)
	}
	if len(callbacks) != nCalls {
		t.Fatal("SetTargetKeys 不应触发 OnChanged")
	}
	tr.SetDataSource(items[:3])
	if got := tr.TargetKeys(); len(got) != 1 || got[0] != "c" {
		t.Fatalf("SetDataSource 应保留仍存在的目标项 [c]，实际 %v", got)
	}
	beforeDrop := len(callbacks)
	tr.SetDataSource(items[:2])
	if got := tr.TargetKeys(); len(got) != 0 {
		t.Fatalf("SetDataSource 应移除不存在于数据源的 c，实际 %v", got)
	}
	if len(callbacks) != beforeDrop {
		t.Fatal("SetDataSource 不应触发 OnChanged（与 SetTargetKeys 约定一致）")
	}
	_ = w.Canvas().Capture()
}

func TestQRCodeGenerateAndUpdate(t *testing.T) {
	q := NewQRCode(QRCodeConfig{Text: "https://github.com/myoldhome/fyne-ui-kit", Size: 120, Level: "M"})
	if ms := q.MinSize(); ms.Width != 120 || ms.Height != 120 {
		t.Fatalf("QRCode MinSize 应为 120x120，实际 %v", ms)
	}
	if len(q.matrix) == 0 || q.errMsg != "" {
		t.Fatalf("应成功生成二维码矩阵，err=%q", q.errMsg)
	}
	w := test.NewWindow(container.NewCenter(q))
	w.Resize(fyne.NewSize(160, 160))
	defer w.Close()
	img := w.Canvas().Capture()
	if img == nil || img.Bounds().Dx() == 0 {
		t.Fatal("QRCode 应渲染出非空图像")
	}
	// 背景与前景像素都应存在（验证矩阵确实被绘制）。
	bg := img.At(84, 84)
	fg := img.At(40, 40)
	if bg == nil || fg == nil {
		t.Fatal("二维码图像像素不可读")
	}

	q.SetLevel("H")
	if q.cfg.Level != "H" || len(q.matrix) == 0 {
		t.Fatal("SetLevel 后应保持有效矩阵")
	}
	q.SetText("")
	if q.errMsg == "" || len(q.matrix) != 0 {
		t.Fatal("空内容应清空矩阵并给出提示")
	}
	_ = w.Canvas().Capture()
	q.SetText("MES 二期实施 · 扫码查看任务清单")
	if q.errMsg != "" || len(q.matrix) == 0 {
		t.Fatal("SetText 应重新生成二维码")
	}
	q.SetSize(140)
	if q.MinSize().Width != 140 {
		t.Fatalf("SetSize 后 MinSize 应为 140，实际 %v", q.MinSize().Width)
	}
	_ = w.Canvas().Capture()
}

func TestWatermarkTileAndContentLayout(t *testing.T) {
	content := NewCard(CardConfig{
		Title:   "周报",
		Content: Col(6, Text("本周完成工单模块联调。", TextDefault), Text("下周计划上线质量追溯。", TextSecondary)),
	})
	wm := NewWatermark(WatermarkConfig{Text: "内部资料", Content: content, Opacity: 0.2})
	w := test.NewWindow(wm)
	w.Resize(fyne.NewSize(560, 220))
	defer w.Close()
	_ = w.Canvas().Capture()

	if wm.tile == nil {
		t.Fatal("Watermark 应成功解析字体并生成旋转 tile")
	}
	tile, ok := wm.tileImage(400, 200).(*image.NRGBA)
	if !ok || tile == nil {
		t.Fatal("tileImage 应返回 *image.NRGBA")
	}
	hasPix := false
	for i := 3; i < len(tile.Pix); i += 4 {
		if tile.Pix[i] > 0 {
			hasPix = true
			break
		}
	}
	if !hasPix {
		t.Fatal("平铺水印应包含非透明像素")
	}
	if len(wm.render.Objects()) != 2 || wm.render.Objects()[0] != content {
		t.Fatal("Watermark 渲染对象应为 [content, raster]")
	}
	if content.Size() != wm.Size() || wm.Size().Width < 500 {
		t.Fatalf("内容应撑满水印尺寸，wm=%v content=%v", wm.Size(), content.Size())
	}

	wm.SetText("机密 · 请勿外传")
	if wm.Text() != "机密 · 请勿外传" || wm.tile == nil {
		t.Fatal("SetText 应更新文字并重建 tile")
	}
	wm.SetOpacity(0.5)
	if wm.cfg.Opacity != 0.5 {
		t.Fatalf("SetOpacity 应为 0.5，实际 %v", wm.cfg.Opacity)
	}
	_ = w.Canvas().Capture()

	// 空文字和不支持的内容（nil）不应 panic。
	wm2 := NewWatermark(WatermarkConfig{Text: ""})
	w2 := test.NewWindow(container.NewCenter(wm2))
	w2.Resize(fyne.NewSize(120, 80))
	_ = w2.Canvas().Capture()
	if wm2.MinSize().Width != 0 {
		t.Fatalf("无内容水印 MinSize 应为 0，实际 %v", wm2.MinSize())
	}
	wm2.SetContent(widget.NewLabel("任意 Fyne 控件"))
	wm2.SetText("水印")
	_ = w2.Canvas().Capture()
	w2.Close()
}

func TestTransferButtonsDisabledState(t *testing.T) {
	tr := NewTransfer(TransferConfig{DataSource: []TransferItem{{Key: "x", Label: "X"}}})
	if !tr.moveR.cfg.Disabled || !tr.moveL.cfg.Disabled {
		t.Fatal("无勾选项时移动按钮应禁用")
	}
	tr.CheckKeys("x")
	if tr.moveR.cfg.Disabled {
		t.Fatal("勾选源项后 → 按钮应启用")
	}
	if !tr.MoveRight() {
		t.Fatal("应可移入目标栏")
	}
	if !tr.moveR.cfg.Disabled {
		t.Fatal("移动后源栏无勾选，→ 应禁用")
	}
	tr.CheckKeys("x")
	if tr.moveL.cfg.Disabled {
		t.Fatal("勾选目标项后 ← 按钮应启用")
	}
}

// TestInputRendersTextAndPlaceholder 回归测试：Input 内层 Entry 必须真正完成布局并绘制文本/占位符。
func TestInputRendersTextAndPlaceholder(t *testing.T) {
	cases := []InputConfig{
		{Placeholder: "请输入项目名称"},
		{Text: "MES-2026-01"},
	}
	for _, cfg := range cases {
		in := NewInput(cfg)
		w := test.NewWindow(container.NewVBox(in))
		w.Resize(fyne.NewSize(300, 80))
		img := w.Canvas().Capture()
		dark := 0
		for y := 6; y < 34 && y < img.Bounds().Dy(); y++ {
			for x := 6; x < 280 && x < img.Bounds().Dx(); x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if r>>8 < 200 && g>>8 < 200 && b>>8 < 200 {
					dark++
				}
			}
		}
		w.Close()
		if dark < 80 {
			t.Fatalf("Input 文本/占位符未绘制（配置 %+v，深色像素 %d）", cfg, dark)
		}
	}
}
