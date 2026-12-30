package theme

import (
	"bytes"
	_ "embed"
	"os"
	"sync"

	"fyne.io/fyne/v2"
	fyneTheme "fyne.io/fyne/v2/theme"
	"github.com/go-text/typesetting/font"
)

// 内嵌字体：Noto Sans SC 的 GB2312 + ASCII 子集（SIL OFL 1.1，许可证见 assets/OFL.txt）。
// 常规与 SemiBold 两份静态字重保证中文排版在任意 Windows 机器上一致。
//
//go:embed assets/NotoSansSC-Regular.ttf
var embeddedRegular []byte

//go:embed assets/NotoSansSC-SemiBold.ttf
var embeddedSemiBold []byte

var (
	fontOnce              sync.Once
	regularFont, boldFont fyne.Resource
	fontDescription       string
)

// fontFor 返回与样式匹配的字体资源。
// 规则：斜体/等宽/符号走 Fyne 默认字体（拉丁为主），常规与粗体走中文字体。
func fontFor(style fyne.TextStyle) fyne.Resource {
	if style.Monospace || style.Symbol || style.Italic {
		return fyneTheme.DefaultTheme().Font(style)
	}
	loadFonts()
	if style.Bold {
		if boldFont != nil {
			return boldFont
		}
	}
	if regularFont != nil {
		return regularFont
	}
	return fyneTheme.DefaultTheme().Font(style)
}

// loadFonts 默认使用内嵌 Noto Sans SC 子集；REIMS_FONT / REIMS_FONT_BOLD 可分别指定单文件
// TTF/OTF 覆盖（Fyne v2 不解析 TTC 字体集合）。
func loadFonts() {
	fontOnce.Do(func() {
		regular := embeddedRegular
		bold := embeddedSemiBold
		fontDescription = "内嵌 Noto Sans SC 子集（常规 + SemiBold）"

		if p := os.Getenv("REIMS_FONT"); p != "" {
			if data := readValid(p); data != nil {
				regular = data
				fontDescription = "内嵌 Noto Sans SC 子集（常规）+ REIMS_FONT 覆盖"
			}
		}
		if p := os.Getenv("REIMS_FONT_BOLD"); p != "" {
			if data := readValid(p); data != nil {
				bold = data
				fontDescription += " + REIMS_FONT_BOLD 覆盖"
			}
		}

		if regular != nil {
			regularFont = fyne.NewStaticResource("reims-regular", regular)
		}
		if bold != nil {
			boldFont = fyne.NewStaticResource("reims-bold", bold)
		} else if regular != nil {
			boldFont = regularFont
		}
	})
}

// readValid 读取并校验一个单文件字体，避免坏字体导致渲染 panic。
func readValid(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return nil
	}
	if _, err := font.ParseTTF(bytes.NewReader(data)); err != nil {
		return nil
	}
	return data
}

// FontStatus 返回当前生效字体的描述，供演示页或排查使用。
func FontStatus() string {
	loadFonts()
	if regularFont == nil {
		return "未加载中文字体（回退 Fyne 默认字体，中文可能缺字形）"
	}
	return fontDescription
}
