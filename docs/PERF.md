# 性能基线与阈值（PERF）

- 用途：记录「脚本控制台基础能力」（LogView / TaskRunner）的性能实测基线、验收阈值与回归基线。
- 依据：`docs/product/PRD-脚本控制台基础能力.md` §4.5（Q2：先跑 M0 基线，再回填阈值）、`docs/product/实施计划-脚本控制台基础能力-M0-M2.md` §4。
- 状态：M0 基线已回填（2026-12-31）；M1 回归基线、M2 优化记录随里程碑补充。

## 1. 测量环境

| 项 | 值 |
| --- | --- |
| 日期 | 2026-12-31 |
| 操作系统 | Windows（x64，桌面会话） |
| CPU | 13th Gen Intel(R) Core(TM) i5-13500H |
| Go | go1.27.5 windows/amd64 |
| gcc | gcc 16.2.0（MinGW-W64 x86_64-ucrt-posix-seh，Brecht Sanders r3） |
| Fyne | v2.8.5（CGO_ENABLED=1） |
| GOMODCACHE | `C:\Users\my_ol\go\pkg\mod` |
| 环境变量 | `CGO_ENABLED=1`；`PATH` 前置 `C:\Program Files\Go\bin` 与 `C:\Users\my_ol\DoubaoWork\tools\winlibs\mingw64\bin` |

基线健康度：`go build ./...`、`go vet ./...`、`go test ./... -count=1` 全部通过。

## 2. 基线表

| 指标 | 旧 Qt 版（mom_auto2） | fyne-ui-kit 空白窗 | 测量方法 |
| --- | --- | --- | --- |
| 冷启动（到窗口显示） | 待人工补测 | **231 ms**（3 次：231 / 213 / 239，取中位数） | 临时探针 `cmd/perfprobe`：`main` 起点计时到 `w.Show()` 返回，1280×800 空内容、`theme.Light()`，构建后独立进程运行 3 次 |
| 空闲内存（常驻） | 待人工补测 | 工作集 **104.4 MB**（104.4 / 104.3 / 106.2）；私有 **104.8 MB**（104.8 / 104.4 / 107.1） | 同一探针：`w.Show()` 后稳定运行 10 秒，用 `K32GetProcessMemoryInfo` 读 `WorkingSetSize` / `PagefileUsage`，取 3 次中位数 |
| 日志滚动明显卡顿的行/秒 | 待人工补测 | 不适用（原型 2,000 行/秒无卡顿，见 §2.1） | 旧 Qt 版需人工操作 `D:\04-MyProject\ZcodeProjet\mom_auto2\dist\MOMAutoGUI-Lite\MOMAutoGUI-Lite.exe` 观察 |

> 旧 Qt 版基线三项需要人工用秒表 / 任务管理器 / 实际脚本刷日志观察，自动化测量会弹出真实窗口干扰当前桌面，故标记「待人工补测」，补测后回填本表即可，不阻塞 M0-7（H1/H2 已由原型实测判定）。

### 2.1 H1 原型基准（`internal/fyneui/logview_proto_bench_test.go`，M1 起由正式 `BenchmarkLogView*` 替代）

原型：`widget.List` + 三列 `canvas.Text` 行 + 环形缓冲（10 万行上限），无窗口测试驱动（`test.NewApp()`），1280×800 视口未单独设定时以 960×640 窗口为准。

| 场景 | 命令 | 实测（中位数） | 说明 |
| --- | --- | --- | --- |
| `widget.List` 1 万行整表 `Refresh()` | `-bench BenchmarkProtoList1k/rows_10000 -benchtime=10x -count=3` | 0.157 ms/op | 虚拟滚动：耗时与总行数无关 |
| `widget.List` 10 万行整表 `Refresh()` | `-bench BenchmarkProtoList1k/rows_100000 -benchtime=10x -count=3` | 0.164 ms/op | 同上，仅渲染可见行 |
| 单批 5,000 行追加 + `Refresh()` | `-bench BenchmarkProtoAppendBatch5000 -benchtime=10x -count=3` | **2.06 ms/op**（2.06 / 1.98 / 2.30） | 约 2.4M 行/秒；2.98 MB/op、18,831 allocs/op |
| 持续 2,000 行/秒（33 ms 一帧 × 66 行，303 帧 ≈ 10 秒） | `-bench BenchmarkProtoStreamFrame -benchtime=303x` | **0.155 ms/帧**（10 秒模拟总 CPU 约 47 ms） | 折算每帧远低于 16.7 ms 预算；每帧 98 KB/op、7,879 allocs/op |
| 10 万行级别过滤（仅 Warn） | `-bench BenchmarkProtoFilterSearch100k/filter_warn -benchtime=10x -count=3` | **0.95 ms/op** | 重建可见索引 |
| 10 万行关键字搜索（`payload`，大小写不敏感） | `-bench BenchmarkProtoFilterSearch100k/search_keyword -benchtime=10x -count=3` | **11.1 ms/op**（12.7 / 10.8 / 11.1） | 0 alloc/op（仅扫描） |
| 10 万行级别 + 关键字组合 | `-bench BenchmarkProtoFilterSearch100k/filter_and_search -benchtime=10x -count=3` | **9.3 ms/op** | |
| 内存曲线（HeapAlloc，GC 后） | `go test ./internal/fyneui -run TestProtoMemoryCurve -v` | 1,000 行 46.76 MB → 1 万行 47.89 MB → 5 万行 52.95 MB → 10 万行 59.15 MB | 相对 1,000 行，10 万行净增 **12.4 MB**（约 130 B/行）；上限固定后可复用环，不随运行时长上涨 |

**H1 结论：通过。** 单批 5,000 行约 2 ms、持续 2,000 行/秒每帧约 0.16 ms、10 万行过滤 < 1 ms、搜索约 11 ms，均远低于阈值；10 万行内存净增 12.4 MB。M1 直接采用 `widget.List` 虚拟滚动方案，无需降级为自绘 `fyne.Scrollable`。

### 2.2 H2 真实子进程链路探针（`TestProtoRealSubprocess`）

- 链路：`exec.Command` 启动真实子进程（测试二进制辅助进程），约每 0.5 ms 交替写 stdout / stderr（1:4，20,000 行，Windows 定时器粒度使实际耗时 20.0 秒、约 1,000 行/秒）→ 两个 `bufio.Scanner`（缓冲 1 MB）→ 合并 channel → 33 ms 合帧 → `fyne.Do` 追加原形缓冲 + `widget.List.Refresh()` + `ScrollToBottom()`。
- 实测：接收 **20,000 / 20,000 行，0 丢行**；595 帧；`fyne.Do` 回调累计 UI 耗时 **128.2 ms**（平均 0.22 ms/帧）；端到端耗时 19,969 ms（由子进程输出节奏主导）。

**H2 结论：通过。** 真实子进程 + 1 MB 扫描缓冲 + 33 ms 合帧链路无阻塞、无丢行，UI 线程每帧追加成本约 0.2 ms，与合成数据同量级。

## 3. 验收阈值（回填 PRD §4.5，8 项）

| 项 | PRD 初始建议 | M0 回填后阈值 | 实测依据 |
| --- | --- | --- | --- |
| 日志批量追加 | 单批 5,000 行 UI 线程阻塞 < 50 ms | **< 50 ms**（保持；实测约 2 ms，余量 > 20 倍） | §2.1 单批 5,000 行 2.06 ms |
| 持续日志速率 | 2,000 行/秒滚动/交互不卡顿 | **2,000 行/秒时每帧（33 ms 合帧）UI 追加 + Refresh < 16 ms，0 丢行** | §2.1 0.155 ms/帧；§2.2 0.22 ms/帧、0 丢行 |
| 日志缓冲 | 默认上限可配置（如 10 万行），常驻内存可控 | **默认 100,000 行可配；10 万行缓冲 HeapAlloc 净增 ≤ 30 MB，达到上限后不再增长（`Dropped()` 递增）** | §2.1 10 万行净增 12.4 MB |
| 过滤 / 搜索 | 10 万行内响应 < 200 ms | **< 200 ms**（保持；实测过滤 0.95 ms、搜索 11.1 ms） | §2.1 过滤/搜索 |
| 任务取消 | 300 ms 内生效，超时给提示 | **取消后 300 ms 内状态变更；300 ms 宽限后仍未退出则强杀进程树** | 未在 M0 测量，M2-1 单测验收 |
| 冷启动 | 1280×800 空白骨架 < 800 ms | **< 800 ms**（保持；空白窗实测 231 ms，为 Fyne 固定初始化成本） | §2 空白窗冷启动 |
| 空闲内存 | < 80 MB | **空白窗空闲 ≤ 120 MB（实测 104.4 MB）；控制台示例空闲（含 10 万行日志）≤ 160 MB（M2-5 实测复核，超出则记录偏差并回填）** | §2 空白窗 104.4 MB；原 80 MB 低于 Fyne 空白窗固定成本，按实测 + 约 15% 余量回填 |
| 表格滚动 | Table 1 万行滚动流畅 | **不设单独数值阈值**：复用现有 `widget.List` 虚拟滚动，以原型 1 万 / 10 万行整表 Refresh 0.16 ms 佐证 | §2.1 List Refresh |

## 4. GO / NO-GO 评审（M0-7）

- H1（虚拟化追加能否扛住高频追加）：**GO** — 见 §2.1 结论。
- H2（真实子进程链路是否成为瓶颈）：**GO** — 见 §2.2 结论。
- 决策：按 M1 原方案推进（`widget.List` 固定行高 + 环形缓冲 + 33 ms 合帧 + `fyne.Do`），不启用备选降级方案；`docs/PERF.md` 阈值已回填，PRD §4.5 状态改为【已确认】。
- 遗留：旧 Qt 版三项基线待人工补测（不阻塞推进）；M2-5 需复核控制台示例空闲内存。

## 5. 回归基线（M1-5 起填写）

正式基准文件：`internal/fyneui/logview_bench_test.go`（M0 的原型探针已完成使命并删除）。命令：

```powershell
go test ./internal/fyneui -run '^$' -bench 'BenchmarkLogView' -benchmem -count=3
go test ./internal/fyneui -run '^$' -bench 'BenchmarkLogViewMemoryCurve' -benchmem -count=1 -benchtime=1x
```

2026-12-31 实测（960×640 视口、无窗口测试驱动；`-benchtime=10x -count=3` 取中位数）：

| 基准 | 实测 | 对照阈值 |
| --- | --- | --- |
| `BenchmarkLogViewAppendBatch5000` | **0.57 ms/op**（0.57 / 0.50 / 0.57），1.68 MB/op、8,590 allocs/op | < 50 ms，达标（余量约 87 倍） |
| `BenchmarkLogViewStream2000`（66 行/帧 = 2,000 行/秒） | **0.276 ms/帧**（0.259 / 0.283 / 0.276），折算 23–26 万行/秒；10 秒 303 帧约 84 ms CPU | < 16 ms/帧，达标 |
| `BenchmarkLogViewFilterSearch100k/filter_warn` | **1.14 ms/op** | < 200 ms，达标 |
| `BenchmarkLogViewFilterSearch100k/search_keyword` | **6.65 ms/op** | < 200 ms，达标 |
| `BenchmarkLogViewFilterSearch100k/filter_and_search` | **6.37 ms/op** | < 200 ms，达标 |
| `BenchmarkLogViewMemoryCurve`（heapAfter_MB） | 1,000 行 98.88 → 1 万行 99.76 → 5 万行 103.9 → 10 万行 111.9；10 万行相对 1,000 行净增 **13.0 MB** | ≤ 30 MB，达标 |

说明：内存绝对值包含 Fyne 测试驱动与内嵌字体的固定占用；判定看同一进程内随行数增长的净增量。

## 6. 优化记录（M2-5 起填写）

待 M2-5 测量控制台示例冷启动 / 空闲内存 / 带任务运行时内存后回填。
