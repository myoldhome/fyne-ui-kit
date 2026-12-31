package fyneui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func TestBreadcrumbItemsTapAndHover(t *testing.T) {
	hits := 0
	b := NewBreadcrumb(BreadcrumbConfig{
		Items: []BreadcrumbItem{
			{Label: "工作区", OnTapped: func() { hits++ }},
			{Label: "项目", OnTapped: func() { hits += 10 }},
			{Label: "任务列表"},
		},
	})
	if ms := b.MinSize(); ms.Width <= 0 || ms.Height <= 0 {
		t.Fatalf("面包屑尺寸应有效，实际 %v", ms)
	}
	b.Resize(b.MinSize())
	if len(b.render.items) != 3 || len(b.render.seps) != 2 {
		t.Fatalf("应有 3 项与 2 个分隔符，实际 items=%d seps=%d", len(b.render.items), len(b.render.seps))
	}
	r0 := b.render.itemRects[0]
	b.Tapped(&fyne.PointEvent{Position: fyne.NewPos(r0.x+r0.w/2, r0.h/2)})
	if hits != 1 {
		t.Fatalf("点击第一项应触发一次回调，实际 %d", hits)
	}
	// 最后一项没有 OnTapped，不应触发
	last := b.render.itemRects[2]
	b.Tapped(&fyne.PointEvent{Position: fyne.NewPos(last.x+last.w/2, last.h/2)})
	if hits != 1 {
		t.Fatalf("点击当前页不应触发回调，实际 %d", hits)
	}
	b.MouseIn(&desktop.MouseEvent{Position: fyne.NewPos(r0.x+2, r0.h/2)})
	if b.Cursor() != desktop.PointerCursor {
		t.Fatal("悬停可点击项应显示手型光标")
	}
	b.MouseOut()
	if b.Cursor() != desktop.DefaultCursor {
		t.Fatal("移出后应恢复默认光标")
	}
	b.SetItems([]BreadcrumbItem{{Label: "首页"}, {Label: "详情"}})
	if ms := b.MinSize(); ms.Width <= 0 {
		t.Fatal("SetItems 后尺寸应保持有效")
	}
}

func TestCollapseToggleAccordionAndTap(t *testing.T) {
	var changed []string
	c := NewCollapse(CollapseConfig{
		Items: []CollapseItem{
			{Key: "a", Title: "第一项", Content: widget.NewLabel("内容一")},
			{Key: "b", Title: "第二项", Content: widget.NewLabel("内容二")},
		},
		Active:    []string{"a"},
		OnChanged: func(active []string) { changed = append([]string(nil), active...) },
	})
	if got := c.Active(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("初始展开项应为 [a]，实际 %v", got)
	}
	c.Toggle("b")
	if got := c.Active(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("展开 b 后应为 [a b]，实际 %v", got)
	}
	if len(changed) != 2 {
		t.Fatalf("OnChanged 应收到 2 项，实际 %v", changed)
	}
	c.Toggle("a")
	if got := c.Active(); len(got) != 1 || got[0] != "b" {
		t.Fatalf("收起 a 后应为 [b]，实际 %v", got)
	}
	beforeSetActive := len(changed)
	c.SetActive("a", "b")
	if got := c.Active(); len(got) != 2 {
		t.Fatalf("SetActive 后应展开两项，实际 %v", got)
	}
	if len(changed) != beforeSetActive {
		t.Fatal("SetActive 不应触发 OnChanged")
	}

	// 通过点击标题切换
	c.SetActive("a")
	c.Resize(fyne.NewSize(420, 200))
	if len(c.render.headerRects) != 2 || c.render.headerRects[0].w != 420 {
		t.Fatalf("标题命中区布局不符：%+v", c.render.headerRects)
	}
	c.Tapped(&fyne.PointEvent{Position: fyne.NewPos(20, 20)})
	if got := c.Active(); len(got) != 0 {
		t.Fatalf("点击已展开项标题应收起，实际 %v", got)
	}
	r1 := c.render.headerRects[1]
	c.Tapped(&fyne.PointEvent{Position: fyne.NewPos(20, r1.y+r1.h/2)})
	if got := c.Active(); len(got) != 1 || got[0] != "b" {
		t.Fatalf("点击第二项标题应展开 b，实际 %v", got)
	}
	// 展开内容高度应反映在 MinSize 中
	if ms := c.MinSize(); ms.Height <= collapseHeaderH*2 {
		t.Fatalf("存在展开项时高度应大于两个标题，实际 %v", ms.Height)
	}

	acc := NewCollapse(CollapseConfig{
		Items: []CollapseItem{
			{Key: "a", Title: "A", Content: widget.NewLabel("a")},
			{Key: "b", Title: "B", Content: widget.NewLabel("b")},
		},
		Active:    []string{"a", "b"},
		Accordion: true,
	})
	if got := acc.Active(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("手风琴模式初始只应展开首项，实际 %v", got)
	}
	acc.Toggle("b")
	if got := acc.Active(); len(got) != 1 || got[0] != "b" {
		t.Fatalf("手风琴模式切换后只应展开 b，实际 %v", got)
	}
}

func TestPaginationPagesAndChange(t *testing.T) {
	cases := []struct {
		cur, pages int
		want       []int
	}{
		{1, 1, []int{1}},
		{1, 5, []int{1, 2, 3, 4, 5}},
		{1, 10, []int{1, 2, 3, 4, 5, 0, 10}},
		{5, 10, []int{1, 0, 4, 5, 6, 0, 10}},
		{10, 10, []int{1, 0, 6, 7, 8, 9, 10}},
	}
	for _, tc := range cases {
		got := paginationPages(tc.cur, tc.pages)
		if len(got) != len(tc.want) {
			t.Fatalf("pages=%d cur=%d 期望 %v，实际 %v", tc.pages, tc.cur, tc.want, got)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("pages=%d cur=%d 期望 %v，实际 %v", tc.pages, tc.cur, tc.want, got)
			}
		}
	}

	changed := -1
	p := NewPagination(PaginationConfig{Total: 25, PageSize: 10, Current: 1, OnChange: func(page int) { changed = page }})
	if p.PageCount() != 3 || p.Current() != 1 || p.PageSize() != 10 || p.Total() != 25 {
		t.Fatalf("初始分页状态不符：count=%d cur=%d", p.PageCount(), p.Current())
	}
	p.Change(2)
	if p.Current() != 2 || changed != 2 {
		t.Fatalf("Change(2) 后应到第 2 页并触发回调，cur=%d changed=%d", p.Current(), changed)
	}
	p.Change(2)
	if changed != 2 {
		t.Fatal("切换到当前页不应重复触发回调")
	}
	p.Change(99)
	if p.Current() != 3 || changed != 3 {
		t.Fatalf("超界页码应夹取到末页，cur=%d changed=%d", p.Current(), changed)
	}
	p.Change(0)
	if p.Current() != 1 || changed != 1 {
		t.Fatalf("页码 0 应夹取到第 1 页，cur=%d", p.Current())
	}
	p.SetTotal(50, 10)
	if p.PageCount() != 5 || p.Total() != 50 {
		t.Fatalf("SetTotal 后应为 5 页，实际 count=%d total=%d", p.PageCount(), p.Total())
	}
	p.SetCurrent(4)
	if p.Current() != 4 {
		t.Fatalf("SetCurrent(4) 后应为 4，实际 %d", p.Current())
	}
	if changed != 1 {
		t.Fatal("SetCurrent 不应触发 OnChange")
	}
	p.SetTotal(0, 10)
	if p.Current() != 1 || p.PageCount() != 1 {
		t.Fatalf("清空数据后应回到第 1 页，实际 cur=%d count=%d", p.Current(), p.PageCount())
	}

	// 点击页码与上一页/下一页
	tapped := -1
	click := NewPagination(PaginationConfig{Total: 50, PageSize: 10, Current: 1, OnChange: func(page int) { tapped = page }})
	click.Resize(click.MinSize())
	findHit := func(kind, page int) rectBox {
		for i, s := range click.render.slots {
			if s.kind == kind && (kind != 0 || s.page == page) {
				return click.render.hits[i].rect
			}
		}
		t.Fatalf("未找到槽位 kind=%d page=%d", kind, page)
		return rectBox{}
	}
	center := func(r rectBox) fyne.Position { return fyne.NewPos(r.x+r.w/2, r.y+r.h/2) }
	click.Tapped(&fyne.PointEvent{Position: center(findHit(0, 3))})
	if click.Current() != 3 || tapped != 3 {
		t.Fatalf("点击页码 3 应跳转，cur=%d tapped=%d", click.Current(), tapped)
	}
	click.Tapped(&fyne.PointEvent{Position: center(findHit(2, 0))})
	if click.Current() != 4 || tapped != 4 {
		t.Fatalf("点击下一页应到第 4 页，cur=%d", click.Current())
	}
	click.Tapped(&fyne.PointEvent{Position: center(findHit(1, 0))})
	if click.Current() != 3 || tapped != 3 {
		t.Fatalf("点击上一页应回到第 3 页，cur=%d", click.Current())
	}
	// 当前页按钮不响应点击
	click.Tapped(&fyne.PointEvent{Position: center(findHit(0, 3))})
	if tapped != 3 {
		t.Fatal("点击当前页不应触发回调")
	}
	click.MouseIn(&desktop.MouseEvent{Position: center(findHit(0, 4))})
	if click.Cursor() != desktop.PointerCursor {
		t.Fatal("悬停页码应显示手型光标")
	}
	click.MouseOut()
	if click.Cursor() != desktop.DefaultCursor {
		t.Fatal("移出后应恢复默认光标")
	}
}

func TestStepsTapAndSetCurrent(t *testing.T) {
	got := -1
	s := NewSteps(StepsConfig{
		Current: 0,
		Items: []StepItem{
			{Title: "需求确认", Description: "确认范围"},
			{Title: "方案设计", Description: "评审方案"},
			{Title: "验收上线", Description: "发布上线"},
		},
		OnChange: func(i int) { got = i },
	})
	s.Resize(fyne.NewSize(720, 80))
	if len(s.render.colRects) != 3 {
		t.Fatalf("应有 3 个步骤列，实际 %d", len(s.render.colRects))
	}
	r2 := s.render.colRects[2]
	s.Tapped(&fyne.PointEvent{Position: fyne.NewPos(r2.x+r2.w/2, r2.h/2)})
	if s.Current() != 2 || got != 2 {
		t.Fatalf("点击第 3 步应切换并回调，cur=%d got=%d", s.Current(), got)
	}
	s.Tapped(&fyne.PointEvent{Position: fyne.NewPos(r2.x+r2.w/2, r2.h/2)})
	if got != 2 {
		t.Fatal("点击当前步骤不应重复触发回调")
	}
	s.SetCurrent(1)
	if s.Current() != 1 || got != 2 {
		t.Fatalf("SetCurrent 不应触发回调，cur=%d got=%d", s.Current(), got)
	}
	r0 := s.render.colRects[0]
	s.Tapped(&fyne.PointEvent{Position: fyne.NewPos(r0.x+r0.w/2, r0.h/2)})
	if s.Current() != 0 || got != 0 {
		t.Fatalf("点击第 1 步应返回 0，cur=%d got=%d", s.Current(), got)
	}
	s.MouseIn(&desktop.MouseEvent{Position: fyne.NewPos(r0.x+4, r0.h/2)})
	if s.Cursor() != desktop.PointerCursor {
		t.Fatal("可切换步骤悬停应显示手型光标")
	}
	s.MouseOut()

	fixed := NewSteps(StepsConfig{Items: []StepItem{{Title: "A"}, {Title: "B"}}, Current: 9})
	if fixed.Current() != 1 {
		t.Fatalf("越界 Current 应收敛到末项，实际 %d", fixed.Current())
	}
	fixed.Resize(fyne.NewSize(400, 60))
	fixed.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 10)})
	if fixed.Current() != 1 {
		t.Fatal("未设置 OnChange 时步骤不应被点击切换")
	}

	// 数字文本区域应与圆形完全重合，由文本自身在区域内垂直/水平居中。
	s.render.Refresh()
	for i, num := range s.render.numbers {
		circle := s.render.circles[i]
		if num.Position() != circle.Position() || num.Size() != circle.Size() {
			t.Fatalf("第 %d 步数字区域应与圆形重合：num pos=%v size=%v, circle pos=%v size=%v",
				i, num.Position(), num.Size(), circle.Position(), circle.Size())
		}
	}
}

func TestCircleProgressValueAndDraw(t *testing.T) {
	cp := NewCircleProgress(CircleProgressConfig{Value: 150})
	if cp.Value() != 100 {
		t.Fatalf("超界进度应夹取到 100，实际 %v", cp.Value())
	}
	cp.SetValue(-3)
	if cp.Value() != 0 {
		t.Fatalf("负进度应夹取到 0，实际 %v", cp.Value())
	}
	cp.SetValue(42)
	if cp.Value() != 42 {
		t.Fatalf("SetValue(42) 后应为 42，实际 %v", cp.Value())
	}
	if ms := cp.MinSize(); ms.Width != 96 || ms.Height != 96 {
		t.Fatalf("默认外径应为 96，实际 %v", ms)
	}
	if cp.label() != "42%" {
		t.Fatalf("中心文字应为 42%%，实际 %q", cp.label())
	}
	img := cp.render.draw(96, 96)
	opaque := 0
	for y := 0; y < 96; y++ {
		for x := 0; x < 96; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				opaque++
			}
		}
	}
	if opaque == 0 {
		t.Fatal("环形绘制结果不应全透明")
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Fatal("圆环外角应保持透明")
	}

	custom := NewCircleProgress(CircleProgressConfig{Value: 30, Size: 84, StrokeWidth: 6, Text: "完成", Status: StatusSuccess})
	if custom.MinSize().Width != 84 || custom.label() != "完成" {
		t.Fatalf("自定义环图不符：%v label=%q", custom.MinSize(), custom.label())
	}
	hidden := NewCircleProgress(CircleProgressConfig{Value: 60, HideText: true})
	_ = hidden.MinSize()
	if hidden.render.text.Visible() {
		t.Fatal("HideText 时中心文字应隐藏")
	}
}

func TestSkeletonVariants(t *testing.T) {
	art := NewSkeleton(SkeletonConfig{})
	if ms := art.MinSize(); ms.Width != 320 {
		t.Fatalf("默认骨架宽度应为 320，实际 %v", ms.Width)
	}
	if len(art.render.lines) != 3 {
		t.Fatalf("默认应有 3 行段落，实际 %d", len(art.render.lines))
	}
	// 3 行 * 12 + 2 间距 * 8 = 52
	if h := art.MinSize().Height; h != 52 {
		t.Fatalf("3 行文章骨架高度应为 52，实际 %v", h)
	}
	withAvatarTitle := NewSkeleton(SkeletonConfig{Width: 360, Avatar: true, ShowTitle: true, Lines: 2})
	// 标题 16+12 + 2 行 12*2 + 间距 8 = 60
	if h := withAvatarTitle.MinSize().Height; h != 60 {
		t.Fatalf("带标题头像的骨架高度应为 60，实际 %v", h)
	}
	withAvatarTitle.Resize(withAvatarTitle.MinSize())
	if !withAvatarTitle.render.avatar.Visible() || !withAvatarTitle.render.title.Visible() {
		t.Fatal("头像与标题应显示")
	}
	// 最后一行宽度为内容宽度的 62%
	cw := withAvatarTitle.render.contentWidth()
	last := withAvatarTitle.render.lines[len(withAvatarTitle.render.lines)-1]
	if last.Size().Width != cw*0.62 {
		t.Fatalf("末行宽度应为 62%% 内容宽，实际 %v want %v", last.Size().Width, cw*0.62)
	}

	block := NewSkeleton(SkeletonConfig{Width: 180, Height: 92})
	if ms := block.MinSize(); ms.Width != 180 || ms.Height != 92 {
		t.Fatalf("单块占位尺寸应为 180x92，实际 %v", ms)
	}
	block.Resize(block.MinSize())
	if !block.render.block.Visible() {
		t.Fatal("单块占位应显示矩形块")
	}
	if len(block.render.lines) != 0 {
		t.Fatalf("单块占位不应生成段落行，实际 %d", len(block.render.lines))
	}
}

func TestDescriptionsLayoutAndSpan(t *testing.T) {
	d := NewDescriptions(DescriptionsConfig{
		Title: "项目信息",
		Items: []DescriptionItem{
			{Label: "名称", Value: "官网改版"},
			{Label: "负责人", Value: "林工"},
			{Label: "阶段", Value: "联调"},
			{Label: "说明", Value: "跨三列展示的说明文本", Span: 9},
		},
	})
	if ms := d.MinSize(); ms.Width <= 0 || ms.Height <= 0 {
		t.Fatalf("描述列表尺寸应有效，实际 %v", ms)
	}
	if len(d.render.places) != 4 {
		t.Fatalf("应放置 4 个单元格，实际 %d", len(d.render.places))
	}
	if p := d.render.places[3]; p.row != 1 || p.col != 0 || p.span != 3 {
		t.Fatalf("Span 超界应收敛为整行，实际 %+v", p)
	}
	// 第 4 项占满第 2 行
	if d.render.rows != 2 {
		t.Fatalf("应排成 2 行，实际 %d", d.render.rows)
	}
	d.Resize(fyne.NewSize(600, d.MinSize().Height))
	noTitle := NewDescriptions(DescriptionsConfig{Items: []DescriptionItem{{Label: "A", Value: "1"}}})
	if d.MinSize().Height <= noTitle.MinSize().Height {
		t.Fatalf("带标题应比无标题更高：%v vs %v", d.MinSize().Height, noTitle.MinSize().Height)
	}
	// Span 2 + 1 同行
	d2 := NewDescriptions(DescriptionsConfig{
		Column: 3,
		Items: []DescriptionItem{
			{Label: "A", Value: "1"},
			{Label: "B", Value: "2", Span: 2},
			{Label: "C", Value: "3"},
		},
	})
	_ = d2.MinSize()
	if len(d2.render.places) != 3 || d2.render.places[1].span != 2 || d2.render.places[2].row != 1 {
		t.Fatalf("Span 排布不符：%+v", d2.render.places)
	}
}

func TestStatisticValueAndParts(t *testing.T) {
	s := NewStatistic(StatisticConfig{Title: "任务总数", Value: "10", Suffix: "个", Footnote: "覆盖 3 个项目"})
	if s.Value() != "10" {
		t.Fatalf("初始值应为 10，实际 %q", s.Value())
	}
	s.SetValue("12")
	if s.Value() != "12" {
		t.Fatalf("SetValue 后应为 12，实际 %q", s.Value())
	}
	ms := s.MinSize()
	if ms.Width <= 0 || ms.Height <= 0 {
		t.Fatalf("统计数值尺寸应有效，实际 %v", ms)
	}
	if s.render.value.Text != "12" {
		t.Fatalf("渲染主数值应同步为 12，实际 %q", s.render.value.Text)
	}
	if s.render.footnote.Color == nil {
		t.Fatal("脚注颜色应已设置")
	}
	plain := NewStatistic(StatisticConfig{Title: "任务总数", Value: "10"})
	if plain.MinSize().Width >= ms.Width {
		t.Fatal("带前后缀的统计数值应更宽")
	}
	if plain.render.suffix.Visible() || plain.render.footnote.Visible() {
		t.Fatal("未配置的后缀与脚注应隐藏")
	}
	errStat := NewStatistic(StatisticConfig{Title: "逾期", Value: "1", Footnote: "需处理", Status: StatusError})
	_ = errStat.MinSize()
	if errStat.render.footnote.Color == nil {
		t.Fatal("语义状态脚注颜色应已设置")
	}
}

func TestTooltipShowHide(t *testing.T) {
	// 无内容时不显示
	empty := NewTooltip(NewBadge(BadgeConfig{Text: "x", Soft: true}), TooltipConfig{})
	empty.Show()
	if empty.PopupOpen() {
		t.Fatal("无提示文字时不应弹出气泡")
	}

	tip := NewTooltip(NewBadge(BadgeConfig{Text: "悬停查看", Soft: true, Preset: PresetBlue}), TooltipConfig{Text: "提示内容"})
	if tip.cfg.Placement != "top" {
		t.Fatalf("默认位置应为 top，实际 %q", tip.cfg.Placement)
	}
	w := test.NewWindow(container.NewVBox(tip))
	defer w.Close()
	w.Resize(fyne.NewSize(320, 200))
	_ = w.Canvas().Capture()

	tip.MouseIn(&desktop.MouseEvent{})
	if !tip.PopupOpen() {
		t.Fatal("悬停后提示气泡应显示")
	}
	tip.MouseOut()
	if tip.PopupOpen() {
		t.Fatal("移出后提示气泡应隐藏")
	}
	tip.Show()
	if !tip.PopupOpen() {
		t.Fatal("Show() 后提示气泡应显示")
	}
	tip.Hide()
	if tip.PopupOpen() {
		t.Fatal("Hide() 后提示气泡应隐藏")
	}
	tip.Hide() // 幂等
}

func TestNotificationOverlay(t *testing.T) {
	host := NewOverlayHost(widget.NewLabel("page"))
	w := test.NewWindow(container.NewStack(host))
	defer w.Close()
	w.Resize(fyne.NewSize(900, 620))

	actioned := 0
	n1 := host.Notification(NotificationConfig{
		Title:       "同步完成",
		Description: "3 条产线数据已同步，1 条任务因截止日期已过被标记为已逾期。",
		Type:        StatusSuccess,
		Duration:    -1,
	})
	n2 := host.Notification(NotificationConfig{
		Title:       "接口异常",
		Description: "订单接口连续 2 次超时。",
		Type:        StatusWarning,
		Duration:    -1,
		ActionText:  "查看",
		OnAction:    func() { actioned++ },
	})
	_ = w.Canvas().Capture()
	if host.NotificationCount() != 2 {
		t.Fatalf("应有 2 条通知，实际 %d", host.NotificationCount())
	}
	cards := host.notes.cards
	hostW := host.notes.Size().Width
	c0, c1 := cards[0], cards[1]
	if c0.Position().Y != uikit.TitlebarHeight+uikit.Spacing3 {
		t.Fatalf("通知应贴标题栏下方，实际 y=%.1f", c0.Position().Y)
	}
	if c0.Position().X+c0.Size().Width < hostW-16-2 || c0.Position().X+c0.Size().Width > hostW-16+1 {
		t.Fatalf("通知应贴右 16，实际 right=%.1f hostW=%.1f", c0.Position().X+c0.Size().Width, hostW)
	}
	if c1.Position().Y <= c0.Position().Y {
		t.Fatal("第二张通知应堆叠在第一张下方")
	}
	if c0.Size().Width != 340 {
		t.Fatalf("通知宽度应为 340，实际 %.1f", c0.Size().Width)
	}

	// 点击操作文本
	if c1.actionRect.w <= 0 {
		t.Fatal("操作文本命中区应有有效宽度")
	}
	c1.Tapped(&fyne.PointEvent{Position: fyne.NewPos(c1.actionRect.x+2, c1.actionRect.y+2)})
	if actioned != 1 {
		t.Fatalf("点击操作应触发 OnAction，实际 %d", actioned)
	}
	// 点击关闭图标
	cr := c0.closeRect
	c0.Tapped(&fyne.PointEvent{Position: fyne.NewPos(cr.x+cr.w/2, cr.y+cr.h/2)})
	if host.NotificationCount() != 1 {
		t.Fatalf("点击关闭后应剩 1 条，实际 %d", host.NotificationCount())
	}
	// 句柄关闭（幂等）
	n2.Close()
	if host.NotificationCount() != 0 {
		t.Fatalf("Close 后应无通知，实际 %d", host.NotificationCount())
	}
	n2.Close()
	n1.Close()

	host.Notification(NotificationConfig{Title: "A", Description: "a", Duration: -1})
	host.Notification(NotificationConfig{Title: "B", Description: "b", Duration: -1})
	if host.NotificationCount() != 2 {
		t.Fatalf("应新增 2 条通知，实际 %d", host.NotificationCount())
	}
	host.CloseNotifications()
	if host.NotificationCount() != 0 {
		t.Fatalf("CloseNotifications 后应为 0，实际 %d", host.NotificationCount())
	}
}
