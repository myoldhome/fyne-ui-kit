package showcase

import (
	"time"

	"fyne.io/fyne/v2"

	fyneui "github.com/myoldhome/fyne-ui-kit"
	impl "github.com/myoldhome/fyne-ui-kit/internal/fyneui"
)

// demoLogLine 生成一条演示日志，stderr 对应警告/错误级别。
func demoLogLine(ts time.Time, level fyneui.LogLevel, text string) fyneui.LogLine {
	src := fyneui.LogStdout
	if level == fyneui.LogWarn || level == fyneui.LogError {
		src = fyneui.LogStderr
	}
	return fyneui.LogLine{Time: ts, Level: level, Source: src, Text: text}
}

func demoRunningLines(start time.Time, n int) []fyneui.LogLine {
	out := make([]fyneui.LogLine, 0, n)
	for i := 1; i <= n; i++ {
		ts := start.Add(time.Duration(i) * 450 * time.Millisecond)
		switch {
		case i%11 == 0:
			out = append(out, demoLogLine(ts, fyneui.LogError, "error: 写入批次失败：数据库连接超时，准备重试"))
		case i%6 == 0:
			out = append(out, demoLogLine(ts, fyneui.LogWarn, "warn: 工单 customer_code 为空，已跳过该行"))
		case i%4 == 0:
			out = append(out, demoLogLine(ts, fyneui.LogDebug, "debug: 批次字段映射 48 条完成"))
		default:
			out = append(out, demoLogLine(ts, fyneui.LogInfo, "info: 已同步工单到本地暂存表 · 批次耗时 180ms"))
		}
	}
	return out
}

func demoTaskLines(kind string, base time.Time) []fyneui.LogLine {
	switch kind {
	case "failed":
		return []fyneui.LogLine{
			demoLogLine(base, fyneui.LogInfo, "info: 读取 release/manifest.json 完成"),
			demoLogLine(base.Add(400*time.Millisecond), fyneui.LogInfo, "info: 校验签名与产物哈希…"),
			demoLogLine(base.Add(900*time.Millisecond), fyneui.LogWarn, "warn: 发现 1 个未跟踪文件 dist/tmp.log"),
			demoLogLine(base.Add(1400*time.Millisecond), fyneui.LogError, "error: 发布校验失败：版本号不匹配 (want 1.4.2, got 1.4.1)"),
			demoLogLine(base.Add(1600*time.Millisecond), fyneui.LogError, "error: 退出码 3，已中止发布流程"),
		}
	case "succeeded":
		lines := make([]fyneui.LogLine, 0, 12)
		for i := 1; i <= 12; i++ {
			ts := base.Add(time.Duration(i) * 300 * time.Millisecond)
			text := "info: 汇总车间 " + string(rune('A'+i%4)) + " 产量数据完成"
			if i == 12 {
				text = "info: 报表已导出 output/monthly_2026-12.xlsx"
			}
			lines = append(lines, demoLogLine(ts, fyneui.LogInfo, text))
		}
		return lines
	case "canceled":
		return []fyneui.LogLine{
			demoLogLine(base, fyneui.LogInfo, "info: 连接旧版数据库 10.0.0.12 …"),
			demoLogLine(base.Add(500*time.Millisecond), fyneui.LogInfo, "info: 开始迁移 migrate_v1.py（预计 40 分钟）"),
			demoLogLine(base.Add(900*time.Millisecond), fyneui.LogWarn, "warn: 收到停止请求，等待当前事务回滚"),
		}
	}
	return nil
}

func demoFilteredLines(base time.Time, n int) []fyneui.LogLine {
	out := make([]fyneui.LogLine, 0, n)
	for i := 1; i <= n; i++ {
		ts := base.Add(time.Duration(i) * 300 * time.Millisecond)
		switch {
		case i%4 == 0:
			out = append(out, demoLogLine(ts, fyneui.LogError, "error: request failed with 503, retry scheduled"))
		case i%3 == 0:
			out = append(out, demoLogLine(ts, fyneui.LogWarn, "warn: step retry after 200ms"))
		default:
			out = append(out, demoLogLine(ts, fyneui.LogInfo, "info: step processed"))
		}
	}
	return out
}

func demoHeartbeatLines(base time.Time, n int) []fyneui.LogLine {
	out := make([]fyneui.LogLine, 0, n)
	for i := 1; i <= n; i++ {
		ts := base.Add(time.Duration(i) * 500 * time.Millisecond)
		out = append(out, demoLogLine(ts, fyneui.LogInfo, "info: heartbeat 同步任务运行正常"))
	}
	return out
}

// buildConsole 是「脚本控制台」组件页：TaskPanel 任务列表 + LogView 实时日志、
// 级别过滤/关键字搜索与上拉暂停/缓冲上限演示。
func buildConsole(a *App) fyne.CanvasObject {
	base := time.Date(2026, 12, 31, 9, 12, 0, 0, time.Local)
	runBase := time.Now().Add(-20 * time.Second)
	runningLines := demoRunningLines(runBase, 32)

	mainLog := fyneui.NewLogView(fyneui.LogViewConfig{
		MaxLines:     100000,
		Follow:       true,
		EmptyText:    "该任务暂无日志",
		OnLineTapped: func(fyneui.LogLine, int) {},
	})
	levelSeg := fyneui.NewSegmented(fyneui.SegmentedConfig{
		Options:  []string{"全部", "信息", "警告", "错误"},
		Selected: 0,
		OnChanged: func(i int) {
			switch i {
			case 1:
				mainLog.SetLevelFilter(fyneui.LogInfo)
			case 2:
				mainLog.SetLevelFilter(fyneui.LogWarn)
			case 3:
				mainLog.SetLevelFilter(fyneui.LogError)
			default:
				mainLog.SetLevelFilter()
			}
		},
	})
	searchBox := fyneui.NewSearchBox(fyneui.SearchBoxConfig{
		Placeholder: "搜索当前任务日志",
		Width:       156,
		OnChanged:   func(s string) { mainLog.SetSearch(s) },
	})
	followSw := fyneui.NewSwitch(fyneui.SwitchConfig{Checked: true, OnChanged: func(v bool) {
		mainLog.SetFollow(v)
	}})

	panel := fyneui.NewTaskPanel(fyneui.TaskPanelConfig{
		EmptyText: "暂无任务",
		OnSelect: func(task *fyneui.Task) {
			if task == nil {
				mainLog.Clear()
				return
			}
			mainLog.SetLines(task.Lines())
		},
	})

	running := impl.NewDemoTask(1, fyneui.TaskConfig{
		Name: "MES 工单同步", Command: "python", Args: []string{"sync_orders.py", "--site", "漳州厂"},
	}, fyneui.TaskRunning, time.Now().Add(-42*time.Second), time.Time{}, -1, runningLines, "")
	failed := impl.NewDemoTask(2, fyneui.TaskConfig{
		Name: "发布包校验", Command: "powershell.exe", Args: []string{"-File", "verify_release.ps1"},
	}, fyneui.TaskFailed, base, base.Add(4200*time.Millisecond), 3, demoTaskLines("failed", base), "exit status 3")
	succeeded := impl.NewDemoTask(3, fyneui.TaskConfig{
		Name: "月度产量报表", Command: "python", Args: []string{"export_monthly.py", "--month", "2026-12"},
	}, fyneui.TaskSucceeded, base.Add(-6*time.Minute), base.Add(-6*time.Minute+12800*time.Millisecond), 0, demoTaskLines("succeeded", base.Add(-6*time.Minute)), "")
	canceled := impl.NewDemoTask(4, fyneui.TaskConfig{
		Name: "旧版数据迁移", Command: "python", Args: []string{"migrate_v1.py"},
	}, fyneui.TaskCanceled, base.Add(-15*time.Minute), base.Add(-15*time.Minute+8600*time.Millisecond), -9, demoTaskLines("canceled", base.Add(-15*time.Minute)), "")
	pending := impl.NewDemoTask(5, fyneui.TaskConfig{
		Name: "夜间盘点脚本", Command: "python", Args: []string{"stock_take.py", "--warehouse", "A1"},
	}, fyneui.TaskPending, time.Time{}, time.Time{}, -1, nil, "")

	tasks := []*fyneui.Task{running, failed, succeeded, canceled, pending}
	panel.SetTasks(tasks)
	panel.Select(running)
	if len(mainLog.Lines()) == 0 {
		mainLog.SetLines(runningLines)
	}

	a.consolePanel = panel
	a.consoleLog = mainLog
	a.consoleLevelSeg = levelSeg
	a.consoleSearch = searchBox
	a.consoleTasks = tasks

	// 过滤与搜索演示：预置「警告」+ 关键字 retry。
	filterLog := fyneui.NewLogView(fyneui.LogViewConfig{Follow: true, EmptyText: "暂无日志"})
	filterLog.SetLines(demoFilteredLines(base, 48))
	filterLog.SetLevelFilter(fyneui.LogWarn)
	filterLog.SetSearch("retry")

	filterSeg := fyneui.NewSegmented(fyneui.SegmentedConfig{
		Options:  []string{"全部", "信息", "警告", "错误"},
		Selected: 2,
		OnChanged: func(i int) {
			switch i {
			case 1:
				filterLog.SetLevelFilter(fyneui.LogInfo)
			case 2:
				filterLog.SetLevelFilter(fyneui.LogWarn)
			case 3:
				filterLog.SetLevelFilter(fyneui.LogError)
			default:
				filterLog.SetLevelFilter()
			}
		},
	})
	filterSearch := fyneui.NewSearchBox(fyneui.SearchBoxConfig{
		Placeholder: "关键字搜索",
		Text:        "retry",
		Width:       156,
		OnChanged:   func(s string) { filterLog.SetSearch(s) },
	})

	// 上拉暂停 + 缓冲上限演示：暂停跟随（初始显示顶部历史）并触发丢弃提示条。
	pausedLog := fyneui.NewLogView(fyneui.LogViewConfig{MaxLines: 40, Paused: true, EmptyText: "暂无日志"})
	pausedLog.SetLines(demoHeartbeatLines(base, 64))

	a.consoleFilterLog = filterLog
	a.consoleFilterSeg = filterSeg
	a.consoleFilterSearch = filterSearch
	a.consolePausedLog = pausedLog

	mainToolbar := fyneui.Row(8, levelSeg, searchBox)
	mainFollow := fyneui.Row(8, fyneui.Text("跟随", fyneui.TextSecondary), followSw, fyneui.Text("选中任务后日志联动切换", fyneui.TextSecondary))
	mainCol := fyneui.Col(8, mainToolbar, mainFollow, newBoxSize(0, 218, mainLog))
	topRow := fyneui.Row(16,
		newBoxSize(430, 306, panel),
		newBoxSize(0, 306, mainCol),
	)

	filterCol := fyneui.Col(8,
		fyneui.Row(8, filterSeg, filterSearch),
		newBoxSize(0, 196, filterLog),
	)
	pausedCol := fyneui.Col(8,
		fyneui.Text("离开底部自动暂停并显示「回到最新」；缓冲上限 40 行，超出后丢弃最旧日志。", fyneui.TextSecondary),
		newBoxSize(0, 196, pausedLog),
	)

	return pageFrame("脚本控制台", "TaskPanel 任务列表与 LogView 实时日志：运行中 / 失败 / 已取消 / 等待中状态、级别过滤、关键字搜索与上拉暂停。",
		section("任务列表与实时日志", "选中任务联动日志", topRow),
		fyneui.Grid(2, 16,
			section("级别过滤与搜索", "警告 + retry", filterCol),
			section("上拉暂停与缓冲上限", "暂停跟随 / 丢弃提示", pausedCol),
		),
	)
}
