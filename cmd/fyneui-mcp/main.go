// fyneui-mcp 是 Showcase 自动化服务的 MCP stdio 桥：
// 它读取本地端点文件，把 MCP tools/list、tools/call 转发到 Showcase 的 JSON-RPC 服务。
//
// 用法：
//
//	go run ./cmd/fyneui-mcp [-file <automation.json>] [-addr 127.0.0.1:port -token <token>]
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/myoldhome/fyne-ui-kit/internal/automation"
)

func main() {
	fs := flag.NewFlagSet("fyneui-mcp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	file := fs.String("file", "", "Showcase 写入的端点文件路径（缺省读取 FYNEUI_AUTOMATION_FILE 或用户缓存目录）")
	addr := fs.String("addr", "", "直接指定自动化服务地址（需同时提供 -token）")
	token := fs.String("token", "", "直接指定自动化服务令牌")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if fs.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "fyneui-mcp 不接受位置参数")
		os.Exit(2)
	}
	client, err := automation.NewClientFromOptions(*file, *addr, *token)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fyneui-mcp:", err)
		os.Exit(1)
	}
	if err := automation.RunMCP(context.Background(), client, os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "fyneui-mcp:", err)
		os.Exit(1)
	}
}
