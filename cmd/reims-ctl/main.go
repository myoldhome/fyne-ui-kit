// reims-ctl 是调试 Showcase 自动化语义命令的轻量 CLI：
// 它通过本地 JSON-RPC 服务读写正在运行的 Showcase，不依赖 GUI 或屏幕坐标。
//
// 示例：
//
//	reims-ctl snapshot
//	reims-ctl open-page tasks
//	reims-ctl set-text tasks.search "官网"
//	reims-ctl click nav.settings
//	reims-ctl screenshot -out show.png
//	reims-ctl trace-export -out ./traces
//	reims-ctl call ui_set_theme -params "{\"mode\":\"dark\"}"
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/myoldhome/fyne-ui-kit/internal/automation"
)

const usageText = `用法：reims-ctl [全局选项] <命令> [参数]

全局选项：
  -file <path>     端点文件（缺省读取 FYNEUI_AUTOMATION_FILE 或用户缓存目录）
  -addr <host:port> 直接连接地址（需同时提供 -token）
  -token <token>   直接连接令牌
  -params <json>   仅 call 命令使用的 JSON 对象参数
  -out <path>      screenshot 输出文件、trace-export 输出目录或 record-stop 录制文件
  -pretty          缩进输出 JSON（默认 true）

命令：
  health                               检查自动化服务是否在线
  list-pages                           列出全部页面与当前页
  snapshot                             输出当前界面语义快照
  state                                输出业务状态与任务列表
  open-page <key>                      切换页面
  set-theme <light|dark|system>        设置主题模式
  click <target>                       点击语义节点
  set-text <target> <value>            设置文本输入节点
  select <target> <value>              设置选择节点
  screenshot                           截图并保存 PNG（-out 指定文件，默认 showcase.png）
  trace-export                         导出调试追踪包 zip（-out 指定目录）
  record-start                         开始录制语义命令
  record-stop                          停止录制（-out 可保存录制 JSON 文件）
  record-status                        查询录制与最近回放状态
  record-cancel                        取消当前录制
  replay <file>                        回放录制文件（默认先恢复录制基线）
  replay-last                          回放最近一次完成的录制
  call <method>                        调用任意已注册命令（配合 -params）
`

type screenshotData struct {
	MimeType string `json:"mimeType"`
	Base64   string `json:"base64"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Size     int    `json:"size"`
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(argv []string) int {
	fs := flag.NewFlagSet("reims-ctl", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usageText) }
	file := fs.String("file", "", "端点文件路径")
	addr := fs.String("addr", "", "直接连接地址")
	token := fs.String("token", "", "直接连接令牌")
	params := fs.String("params", "", "call 命令的 JSON 对象参数")
	out := fs.String("out", "", "screenshot 输出文件或 trace-export 输出目录")
	pretty := fs.Bool("pretty", true, "缩进输出 JSON")
	flagArgs, positional := splitArgs(argv)
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	args := positional
	if len(args) == 0 {
		fs.Usage()
		return 2
	}
	cmd := args[0]
	if cmd == "help" {
		fmt.Print(usageText)
		return 0
	}
	rest := args[1:]

	client, err := automation.NewClientFromOptions(*file, *addr, *token)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reims-ctl:", err)
		return 2
	}
	ctx := context.Background()
	if cmd == "health" {
		if len(rest) != 0 {
			return usageError("health 不接受参数")
		}
		if err := client.Health(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "reims-ctl:", err)
			return 2
		}
		printJSON(map[string]any{"ok": true}, *pretty)
		return 0
	}

	method, callArgs, code := resolveCommand(cmd, rest, *params, *out)
	if code != 0 {
		return code
	}
	res, err := client.Invoke(ctx, method, callArgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reims-ctl:", err)
		return 2
	}
	if cmd == "screenshot" {
		return saveScreenshot(res, *out, *pretty)
	}
	if cmd == "record-stop" {
		return saveRecordStop(res, *out, *pretty)
	}
	printJSON(res, *pretty)
	if !res.OK {
		return 1
	}
	return 0
}

func resolveCommand(cmd string, rest []string, params, out string) (string, automation.Args, int) {
	switch cmd {
	case "list-pages", "pages":
		if len(rest) != 0 {
			return "", nil, usageError("list-pages 不接受参数")
		}
		return "ui_list_pages", automation.Args{}, 0
	case "snapshot":
		if len(rest) != 0 {
			return "", nil, usageError("snapshot 不接受参数")
		}
		return "ui_snapshot", automation.Args{}, 0
	case "state":
		if len(rest) != 0 {
			return "", nil, usageError("state 不接受参数")
		}
		return "ui_get_state", automation.Args{}, 0
	case "open-page":
		if len(rest) != 1 {
			return "", nil, usageError("open-page 需要 1 个参数：<key>")
		}
		return "ui_open_page", automation.Args{"key": rest[0]}, 0
	case "set-theme":
		if len(rest) != 1 {
			return "", nil, usageError("set-theme 需要 1 个参数：<light|dark|system>")
		}
		return "ui_set_theme", automation.Args{"mode": rest[0]}, 0
	case "click":
		if len(rest) != 1 {
			return "", nil, usageError("click 需要 1 个参数：<target>")
		}
		return "ui_click", automation.Args{"target": rest[0]}, 0
	case "set-text":
		if len(rest) != 2 {
			return "", nil, usageError("set-text 需要 2 个参数：<target> <value>")
		}
		return "ui_set_text", automation.Args{"target": rest[0], "value": rest[1]}, 0
	case "select":
		if len(rest) != 2 {
			return "", nil, usageError("select 需要 2 个参数：<target> <value>")
		}
		return "ui_select", automation.Args{"target": rest[0], "value": rest[1]}, 0
	case "screenshot":
		if len(rest) != 0 {
			return "", nil, usageError("screenshot 不接受位置参数，使用 -out 指定文件")
		}
		return "ui_screenshot", automation.Args{}, 0
	case "trace-export":
		if len(rest) != 0 {
			return "", nil, usageError("trace-export 不接受位置参数，使用 -out 指定目录")
		}
		args := automation.Args{"includeScreenshot": true}
		if strings.TrimSpace(out) != "" {
			args["dir"] = out
		}
		return "trace_export", args, 0
	case "record-start":
		if len(rest) != 0 {
			return "", nil, usageError("record-start 不接受参数")
		}
		return "record_start", automation.Args{}, 0
	case "record-stop":
		if len(rest) != 0 {
			return "", nil, usageError("record-stop 不接受位置参数，使用 -out 指定录制文件")
		}
		return "record_stop", automation.Args{}, 0
	case "record-status":
		if len(rest) != 0 {
			return "", nil, usageError("record-status 不接受参数")
		}
		return "record_status", automation.Args{}, 0
	case "record-cancel":
		if len(rest) != 0 {
			return "", nil, usageError("record-cancel 不接受参数")
		}
		return "record_cancel", automation.Args{}, 0
	case "replay":
		if len(rest) != 1 {
			return "", nil, usageError("replay 需要 1 个参数：<录制文件 JSON>")
		}
		rec, err := automation.LoadRecording(rest[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "reims-ctl:", err)
			return "", nil, 2
		}
		return "replay_run", automation.Args{"recording": rec}, 0
	case "replay-last":
		if len(rest) != 0 {
			return "", nil, usageError("replay-last 不接受位置参数")
		}
		return "replay_run", automation.Args{}, 0
	case "call":
		if len(rest) != 1 {
			return "", nil, usageError("call 需要 1 个参数：<method>")
		}
		callArgs := automation.Args{}
		if strings.TrimSpace(params) != "" {
			if err := json.Unmarshal([]byte(params), &callArgs); err != nil {
				return "", nil, usageError("解析 -params 失败：" + err.Error())
			}
		}
		return rest[0], callArgs, 0
	default:
		return "", nil, usageError("未知命令：" + cmd)
	}
}

func saveScreenshot(res automation.Result, out string, pretty bool) int {
	if !res.OK {
		printJSON(res, pretty)
		return 1
	}
	var shot screenshotData
	if err := automation.DecodeData(res.Data, &shot); err != nil {
		fmt.Fprintln(os.Stderr, "reims-ctl:", err)
		return 2
	}
	raw, err := base64.StdEncoding.DecodeString(shot.Base64)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reims-ctl: 截图 base64 解码失败：", err)
		return 2
	}
	if strings.TrimSpace(out) == "" {
		out = "showcase.png"
	}
	if dir := filepath.Dir(out); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "reims-ctl: 创建截图目录失败：", err)
			return 2
		}
	}
	if err := os.WriteFile(out, raw, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "reims-ctl: 保存截图失败：", err)
		return 2
	}
	abs, _ := filepath.Abs(out)
	printJSON(map[string]any{
		"ok":           true,
		"path":         abs,
		"mimeType":     shot.MimeType,
		"width":        shot.Width,
		"height":       shot.Height,
		"size":         shot.Size,
		"stateVersion": res.StateVersion,
	}, pretty)
	return 0
}

func saveRecordStop(res automation.Result, out string, pretty bool) int {
	if !res.OK {
		printJSON(res, pretty)
		return 1
	}
	if strings.TrimSpace(out) == "" {
		printJSON(res, pretty)
		return 0
	}
	var rec automation.Recording
	if err := automation.DecodeData(res.Data, &rec); err != nil {
		fmt.Fprintln(os.Stderr, "reims-ctl:", err)
		return 2
	}
	if err := automation.SaveRecording(out, rec); err != nil {
		fmt.Fprintln(os.Stderr, "reims-ctl:", err)
		return 2
	}
	abs, _ := filepath.Abs(out)
	printJSON(map[string]any{
		"ok":           true,
		"path":         abs,
		"id":           rec.ID,
		"stepCount":    len(rec.Steps),
		"stateVersion": res.StateVersion,
	}, pretty)
	return 0
}

func usageError(msg string) int {
	fmt.Fprintln(os.Stderr, "reims-ctl:", msg)
	fmt.Fprint(os.Stderr, usageText)
	return 2
}

// splitArgs 允许全局选项出现在命令之前或之后；`--` 之后的内容一律视为位置参数。
func splitArgs(argv []string) (flagArgs, positional []string) {
	valueFlags := map[string]bool{
		"-file": true, "--file": true,
		"-addr": true, "--addr": true,
		"-token": true, "--token": true,
		"-params": true, "--params": true,
		"-out": true, "--out": true,
	}
	endFlags := false
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		if endFlags {
			positional = append(positional, arg)
			continue
		}
		if arg == "--" {
			endFlags = true
			continue
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flagArgs = append(flagArgs, arg)
			if !strings.Contains(arg, "=") && valueFlags[arg] && i+1 < len(argv) {
				i++
				flagArgs = append(flagArgs, argv[i])
			}
			continue
		}
		positional = append(positional, arg)
	}
	return flagArgs, positional
}

func printJSON(v any, pretty bool) {
	enc := json.NewEncoder(os.Stdout)
	if pretty {
		enc.SetIndent("", "  ")
	}
	_ = enc.Encode(v)
}
