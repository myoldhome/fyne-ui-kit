// Showcase 是 fyne-ui-kit 的桌面组件展示程序。
//
// 运行（Windows 需要 CGO 与 MinGW-w64 gcc）：
//
//	go run ./cmd/showcase
//
// 启用本地自动化语义命令（供 MCP / CLI / 测试 Agent 调用）：
//
//	go run ./cmd/showcase -automation 127.0.0.1:0
//	# 端点与令牌写入用户缓存目录 fyne-ui-kit/automation.json（可用 -automation-file 或
//	# 环境变量 FYNEUI_AUTOMATION_FILE 覆盖）；默认关闭，不监听任何端口。
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	fyneTheme "fyne.io/fyne/v2/theme"

	"github.com/myoldhome/fyne-ui-kit/internal/automation"
	"github.com/myoldhome/fyne-ui-kit/internal/showcase"
	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

const appVersion = "0.1.0"

func main() {
	automationAddr := flag.String("automation", "", "启用本地自动化 JSON-RPC 服务并监听该 loopback 地址，例如 127.0.0.1:0；留空则关闭")
	automationToken := flag.String("automation-token", "", "自动化服务令牌；留空自动生成随机令牌")
	automationFile := flag.String("automation-file", "", "自动化端点文件路径；留空使用默认缓存目录或 FYNEUI_AUTOMATION_FILE")
	flag.Parse()

	a := app.New()
	a.Settings().SetTheme(uikit.Light())
	w := a.NewWindow("Fyne UI Kit · Reims 风格组件库")
	w.Resize(fyne.NewSize(1280, 800))
	sc := showcase.New(fyneTheme.VariantLight)
	uiInvoke := func(fn func()) { fyne.DoAndWait(fn) }
	sc.SetInvoke(uiInvoke)
	w.SetContent(sc.Root())

	if strings.TrimSpace(*automationAddr) != "" {
		path := strings.TrimSpace(*automationFile)
		if path == "" {
			path = automation.DefaultEndpointPath()
		}
		srv, err := automation.Serve(automation.ServeOptions{
			Registry: sc.Automation(),
			Addr:     *automationAddr,
			Token:    *automationToken,
			Version:  appVersion,
			Invoke:   uiInvoke,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "showcase: 启动自动化服务失败：", err)
			os.Exit(1)
		}
		if err := automation.WriteEndpoint(path, srv.Endpoint()); err != nil {
			_ = srv.Close()
			fmt.Fprintln(os.Stderr, "showcase: 写入自动化端点文件失败：", err)
			os.Exit(1)
		}
		defer func() {
			_ = automation.RemoveEndpoint(path, os.Getpid())
			_ = srv.Close()
		}()
	}

	w.CenterOnScreen()
	w.ShowAndRun()
}
