package main

import (
	"reflect"
	"testing"

	"github.com/myoldhome/fyne-ui-kit/internal/automation"
)

func TestSplitArgsSupportsFlagsAnywhere(t *testing.T) {
	flags, pos := splitArgs([]string{"screenshot", "-out", "shot.png", "--pretty=false", "extra"})
	wantFlags := []string{"-out", "shot.png", "--pretty=false"}
	wantPos := []string{"screenshot", "extra"}
	if !reflect.DeepEqual(flags, wantFlags) || !reflect.DeepEqual(pos, wantPos) {
		t.Fatalf("splitArgs 结果异常：flags=%v pos=%v", flags, pos)
	}
	flags, pos = splitArgs([]string{"set-text", "tasks.search", "--", "-1"})
	if len(flags) != 0 || !reflect.DeepEqual(pos, []string{"set-text", "tasks.search", "-1"}) {
		t.Fatalf("-- 之后应保留为位置参数：flags=%v pos=%v", flags, pos)
	}
	flags, pos = splitArgs([]string{"-out=dir/file.zip", "trace-export"})
	if !reflect.DeepEqual(flags, []string{"-out=dir/file.zip"}) || !reflect.DeepEqual(pos, []string{"trace-export"}) {
		t.Fatalf("-out=value 写法解析异常：flags=%v pos=%v", flags, pos)
	}
}

func TestResolveCommandMappings(t *testing.T) {
	cases := []struct {
		name       string
		cmd        string
		rest       []string
		params     string
		out        string
		wantMethod string
		wantArgs   automation.Args
		wantCode   int
	}{
		{"list-pages", "list-pages", nil, "", "", "ui_list_pages", automation.Args{}, 0},
		{"snapshot", "snapshot", nil, "", "", "ui_snapshot", automation.Args{}, 0},
		{"state", "state", nil, "", "", "ui_get_state", automation.Args{}, 0},
		{"open-page", "open-page", []string{"tasks"}, "", "", "ui_open_page", automation.Args{"key": "tasks"}, 0},
		{"set-theme", "set-theme", []string{"dark"}, "", "", "ui_set_theme", automation.Args{"mode": "dark"}, 0},
		{"click", "click", []string{"nav.kanban"}, "", "", "ui_click", automation.Args{"target": "nav.kanban"}, 0},
		{"set-text", "set-text", []string{"tasks.search", "官网"}, "", "", "ui_set_text", automation.Args{"target": "tasks.search", "value": "官网"}, 0},
		{"select", "select", []string{"tasks.filter", "已完成"}, "", "", "ui_select", automation.Args{"target": "tasks.filter", "value": "已完成"}, 0},
		{"screenshot", "screenshot", nil, "", "", "ui_screenshot", automation.Args{}, 0},
		{"trace-export-default", "trace-export", nil, "", "", "trace_export", automation.Args{"includeScreenshot": true}, 0},
		{"trace-export-dir", "trace-export", nil, "", "./out", "trace_export", automation.Args{"includeScreenshot": true, "dir": "./out"}, 0},
		{"call", "call", []string{"ui_set_theme"}, `{"mode":"dark"}`, "", "ui_set_theme", automation.Args{"mode": "dark"}, 0},
		{"unknown", "nope", nil, "", "", "", nil, 2},
		{"missing-arg", "open-page", nil, "", "", "", nil, 2},
		{"extra-arg", "snapshot", []string{"x"}, "", "", "", nil, 2},
		{"bad-params", "call", []string{"ui_set_theme"}, `[1]`, "", "", nil, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			method, args, code := resolveCommand(tc.cmd, tc.rest, tc.params, tc.out)
			if code != tc.wantCode {
				t.Fatalf("退出码应为 %d，实际 %d", tc.wantCode, code)
			}
			if code != 0 {
				return
			}
			if method != tc.wantMethod || !reflect.DeepEqual(map[string]any(args), map[string]any(tc.wantArgs)) {
				t.Fatalf("解析结果异常：method=%q args=%v，期望 %q / %v", method, args, tc.wantMethod, tc.wantArgs)
			}
		})
	}
}
