package fyneui

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

func TestTextAutoWrapsInConstrainedColumn(t *testing.T) {
	long := "通过 NewItem 工厂添加输入行，支持 MinItems / MaxItems 限制与 OnAdd / OnRemove / OnChanged 回调。"
	body, ok := Text(long, TextSecondary).(*richText)
	if !ok {
		t.Fatal("Text 应返回可自动换行的正文控件")
	}
	block := Grid(2, 20,
		Space(200),
		Col(8,
			Text("动态增删表单行", TextDefault),
			body,
			Text("行数到达上限时「添加」按钮自动禁用；只剩最小行数时删除按钮禁用。", TextSecondary),
		),
	)
	card := NewCard(CardConfig{Title: "动态表单 FormList", Content: block})
	w := test.NewWindow(card)
	defer w.Close()
	w.Resize(fyne.NewSize(900, 500))
	_ = w.Canvas().Capture()

	if body.render == nil || len(body.render.lines) < 2 {
		t.Fatalf("受限宽度下长文本应自动换行成多行，实际行数=%d", len(body.render.lines))
	}
	if body.MinSize().Width <= body.Size().Width {
		t.Fatalf("测试应处于受限宽度场景：自然宽 %.1f，实际宽 %.1f", body.MinSize().Width, body.Size().Width)
	}
	for i, l := range body.render.lines {
		if lw := measure(l.Text, uikit.FS13, false).Width; lw > body.Size().Width+1 {
			t.Fatalf("第 %d 行仍超出可用宽度：行宽 %.1f > 容器宽 %.1f（%q）", i, lw, body.Size().Width, l.Text)
		}
	}
	wantH := richTextHeight(len(body.render.lines))
	if math.Abs(float64(body.Size().Height-wantH)) > 1 {
		t.Fatalf("换行后文本高度应为 %.1f，实际 %.1f", wantH, body.Size().Height)
	}
	if got := card.minHeightForWidth(card.Size().Width); card.Size().Height+1 < got {
		t.Fatalf("卡片高度应容纳换行文本：卡片 %.1f < 预期 %.1f", card.Size().Height, got)
	}
	if bottom := body.Position().Y + body.Size().Height; bottom > card.Size().Height {
		t.Fatalf("换行文本底部 %.1f 超出卡片高度 %.1f", bottom, card.Size().Height)
	}
}

func TestWrapLinesKeepsEnglishWordsTogether(t *testing.T) {
	// 列宽约 270px 时，"AutoComplete" 应整体换到下一行，而不是断成 AutoComp/lete。
	lines := wrapLines("Input · SearchBox · Select · AutoComplete", uikit.FS13, 270)
	if len(lines) != 2 {
		t.Fatalf("应折为 2 行，实际 %d 行：%q", len(lines), lines)
	}
	if lines[1] != "AutoComplete" {
		t.Fatalf("英文单词应整体换行，实际第二行为 %q（全部 %q）", lines[1], lines)
	}
	if lines[0] != "Input · SearchBox · Select ·" {
		t.Fatalf("第一行应在分隔符后断开，实际 %q", lines[0])
	}
	// 超长单词退化为按字符折行，不能溢出宽度。
	longWord := wrapLines("Supercalifragilisticexpialidocious", uikit.FS13, 80)
	if len(longWord) < 2 {
		t.Fatalf("超长单词应折成多行，实际 %q", longWord)
	}
	for _, line := range longWord {
		if w := measure(line, uikit.FS13, false).Width; w > 81 {
			t.Fatalf("超长单词折行后仍溢出：%.1f（%q）", w, line)
		}
	}
}

func TestTextReflowsWhenWidthChanges(t *testing.T) {
	body := Text("这是一段用于验证宽度变化后重新折行的中文文本，宽度变窄时应增加行数，变宽后恢复较少行数。", TextDefault).(*richText)
	w := test.NewWindow(Col(8, body))
	defer w.Close()
	w.Resize(fyne.NewSize(420, 200))
	_ = w.Canvas().Capture()
	wideLines := len(body.render.lines)
	if wideLines < 2 {
		t.Fatalf("420px 宽下应至少两行，实际 %d", wideLines)
	}
	w.Resize(fyne.NewSize(160, 200))
	_ = w.Canvas().Capture()
	narrowLines := len(body.render.lines)
	if narrowLines <= wideLines {
		t.Fatalf("变窄后行数应增加：wide=%d narrow=%d", wideLines, narrowLines)
	}
	w.Resize(fyne.NewSize(420, 200))
	_ = w.Canvas().Capture()
	if got := len(body.render.lines); got != wideLines {
		t.Fatalf("变宽后应恢复原行数：want %d got %d", wideLines, got)
	}
}
