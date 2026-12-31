# 性能基线与阈值（PERF）

- 用途：记录「脚本控制台基础能力」（LogView / TaskRunner）的性能实测基线、验收阈值与回归基线。
- 依据：`docs/product/PRD-脚本控制台基础能力.md` §4.5（Q2：先跑 M0 基线，再回填阈值）、`docs/product/实施计划-脚本控制台基础能力-M0-M2.md` §4。
- 状态：M0 基线已回填（2026-12-31）；M1 回归基线、M2-5 控制台示例测量与优化记录已补充（2026-12-31）。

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
| 冷启动 | 1280×800 空白骨架 < 800 ms | **真实窗口（ShowAndRun）口径：空白窗 ≤ 2.5 s、控制台示例 ≤ 2.5 s**（M2-5 实测：空白窗中位数 1.71 s，控制台示例 1.4–2.1 s；M0 的 231 ms 为轻量探针口径，差异见 §6） | §2 空白窗 231 ms（旧口径）；§6 M2-5 真实窗口实测 |
| 空闲内存 | < 80 MB | **空白窗空闲 ≤ 200 MB（M2-5 真实窗口实测 147–162 MB）；控制台示例空闲 ≤ 260 MB（实测 218 MB，12 s 稳定）；控制台示例持续日志运行 ≤ 480 MB（约 13 行/秒、90 s 平台 416 MB）；10 万行突发满载 ≤ 400 MB（实测 359 MB）** | §2 空白窗 104.4 MB（旧口径）；§6 M2-5 复核与优化前后对比 |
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

### 6.1 测量口径（2026-12-31，Windows 桌面会话）

- 构建 `examples/console` 的临时插桩副本（替换 `w.ShowAndRun()` 为 `t0` 计时 → `w.Show()` → `fmt.Printf("SHOW_MS=...")` → `a.Run()`，测量后删除），独立进程运行；用 PowerShell `Start-Process` 启动，按间隔读取 `WorkingSet64`（WS）与 `PrivateMemorySize64`（Private），并打印 Go `runtime.MemStats`（HeapAlloc / HeapSys）与任务 `LineCount()`。
- 三种场景：**空闲**（不提交任务，启动后采样 6 s / 12 s）；**长任务**（PowerShell 每 50 ms 打字心跳，实测约 13 行/秒，采样 90 s）；**10 万行突发**（PowerShell 一次输出 `1..100000` 行，采样至输出结束并稳定）。
- 空白窗基线用同口径临时探针（`app.New` → `w.Show()` 返回，1280×800 空内容）3 次：`SHOW_MS` 1684 / 1711 / 2063 ms（中位数 1711 ms）；启动 6 s 后 WS 161.9 / 148.6 / 147.4 MB（中位数 148.6），Private 145.2 / 143.9 / 143.5 MB（中位数 143.9）。
- **口径差异说明**：M0 记录的 231 ms / 104.4 MB 来自轻量探针，与本次真实窗口 `Show()` 构建（含 `app.New`、图形上下文/驱动初始化与内嵌字体加载）口径不同；同一台机器上当前真实窗口固定成本已是冷启动约 1.4–2.1 s、常驻 WS 约 147–162 MB。因此 M0 回填的「空白窗 < 800 ms、≤ 120 MB」与「控制台示例空闲 ≤ 160 MB」在真实窗口口径下不可达，按计划写明偏差并回填 PRD §4.5 为实测 + 余量（见 6.4）。

### 6.2 首轮实测（优化前）

| 场景 | 时间点 | WS | Private | 说明 |
| --- | --- | --- | --- | --- |
| 控制台示例空闲 | 6 s | 218.8–227.8 MB | 212.3–213.7 MB | 3 次独立运行；空闲已高于原 160 MB 阈值 |
| 带长任务运行 | 8 s | 238.7 MB | 234.9 MB | 心跳任务约 13 行/秒 |
| 10 万行突发 | 4 s | 223.6 MB | 217.4 MB | `LineCount` 快速上涨，UI 明显滞后 |
| 10 万行突发 | 8 s | 331.7 MB | 329.8 MB | 持续增长 |
| 10 万行突发 | 16 s | 411.1 MB | 413.4 MB | 持续增长 |
| 10 万行突发 | 30 s | 627.2 MB | 640.2 MB | 仍在增长，未平台化；超出原 160 MB 阈值约 3.9 倍 |

定位过程：在示例中加 `MemStats` 统计发现，PowerShell 突发后 `TaskRunner` 的 `LineCount` 仅约 2.3 万行/24 s，但 HeapAlloc 以约 10 MB/s 上涨，说明瓶颈不在环形缓冲持有量（10 万行净增约 13 MB，见 §5），而在 **示例层每行调用一次 `LogView.Append`**：每次追加都会触发 `afterChange`（内部 `sync` + 再次 `list.Refresh` + `v.Refresh` 导致 3 次整表刷新）、banner 文本 `fmt.Sprintf` + `Refresh`、以及每行更新可见行文本纹理，UI 线程处理不过来导致回调与分配积压。

### 6.3 优化项与前后对比（不改公开 API 与视觉）

1. **示例层按帧合批（`examples/console/main.go`）**：`handleLine` 不再逐行 `LogView.Append`，而是暂存到 pending 队列，按 `logFlushInterval` 定时在 UI 线程用 `AppendLines` 一次写入；切换任务/状态重置/关闭窗口时清空 pending 防重复。先用 33 ms（约 30 帧/秒），再评估为 **100 ms（10 帧/秒）**，肉眼仍为实时滚动，但显著减少每帧文本纹理重建次数。
2. **`LogView.afterChange` 去重（`internal/fyneui/logview.go`）**：只调用一次 `r.sync()`，移除多余的 `r.list.Refresh()` 与 `v.Refresh()`（后者会经 `renderer.Refresh()` 再跑一遍 `sync`）。
3. **`LogView` 丢弃提示条按需刷新**：`dropped` 未变化时不重写 banner 文本；隐藏状态只在首次隐藏时调用 `Hide()`。
4. **`logRow` 去重刷新**：`applyMessage` 只更新文本，不在 `setLine` 与 `sync` 中重复 `Refresh`；行背景透明无需每次刷新。

| 场景 | 优化前 | 33 ms 合批 + LogView 去重 | 100 ms 合批（最终） |
| --- | --- | --- | --- |
| 10 万行突发峰值 WS | 30 s 627.2 MB 且持续增长 | 427.5 MB（16–34 s 平台） | **359.4 MB**（16–24 s 平台） |
| 10 万行突发 HeapAlloc | — | 约 199 MB | **约 146 MB** |
| 10 万行输出完成时间 | 30 s 仍未消化完 | 约 16 s 到 100,000 行 | **约 16 s 到 100,000 行** |
| 长任务（约 13 行/秒） | 8 s 238.7 MB | — | 30 s 314.8 / 334.1 MB（WS/Private）；60 s 406 / 455 MB；**90 s 415.9 / 471.1 MB 平台** |
| 控制台示例空闲 | 218.8–227.8 MB | 218 MB（12 s 稳定） | **218 MB WS / 212.5 MB Private（12 s 稳定）** |
| 控制台示例启动 `SHOW_MS` | — | 1420–2111 ms（多次运行） | 1411–2111 ms（中位数约 1.67 s） |

> 说明：`SHOW_MS` 为进程入口 `t0` 到 `w.Show()` 返回，包含 `app.New`、主题/字体与控件树构建，不等于首帧渲染完成时间；空白探针同口径中位数 1.71 s。长任务 90 s 后 WS 稳定在约 416 MB（GC 后 HeapAlloc 回落至约 111–195 MB、HeapSys 约 215 MB，其余为图形/驱动侧占用），不再随运行时长线性上涨。

### 6.4 结论与阈值回填

- **空闲内存**：控制台示例空闲约 218 MB，其中真实窗口 Fyne 固定成本约 149 MB（空白探针），页面控件与字体等增量约 69 MB；原 160 MB 阈值低于真实窗口固定成本，属于口径问题，已回填 PRD §4.5 为 **空白窗 ≤ 200 MB、控制台示例空闲 ≤ 260 MB**。
- **持续日志 / 突发日志**：优化后 10 万行突发 359 MB（原 627 MB 且未平台）并形成平台；长任务持续 90 s 平台约 416 MB；已回填 PRD §4.5 为 **持续日志运行 ≤ 480 MB、10 万行突发 ≤ 400 MB**（均保留约 10–15% 余量）。
- **冷启动**：真实窗口口径下空白探针 1.71 s、控制台示例 1.41–2.11 s；已回填 PRD §4.5 为 **≤ 2.5 s**，并注明 M0 的 231 ms 为旧轻量探针口径。
- **未改公开 API 与视觉**：本次仅改示例层合批与 `LogView` 内部渲染去重；`LogView` 单测、像素测试与 `examples/console` 测试全部通过。
- **后续可选优化（非本里程碑阻塞）**：如需进一步降低长时间持续流式输出的工作集，可评估将示例层合批间隔按输出速率自适应（如 100–250 ms）、或减少 `widget.List.Refresh` 对不可见行的重复文本纹理创建；当前数字已满足回填后的阈值。

## 7. 热路径微优化（2027-01-01，基线 f7e32ab）

- 环境：同 §1 同一台机器（13th Gen Intel Core i5-13500H，Windows x64，go1.27.5 windows/amd64，Fyne v2.8.5，`CGO_ENABLED` 默认即可运行测试）；统计工具 `benchstat`（`go install golang.org/x/perf/cmd/benchstat@latest`，`golang.org/x/perf v0.0.0-20261209194708-331cfee220ce`）。
- 合同：每个候选只改一个作用机制，两侧 workload/命令/环境一致；主指标为 `sec/op` 中位数改善（越小越好），门槛为严格正改善且 benchstat 95% 区间判定成立（`p < 0.05`、`n ≥ 6`）；内存与分配数作为 guard；正确性由逐值/逐字节等价 oracle 守卫。
- 原始样本与 benchstat 输出归档：`docs/perf/2027-01-01/`（`baseline-theme.txt` / `candidate1-theme.txt` / `baseline-logview.txt` / `candidate1-logview.txt` / `baseline-render.txt` / `candidate2-watermark.txt` / `baseline-circle.txt` / `candidate3-circle.txt` 及对应 `benchstat-*.txt`）。

### 7.1 候选 1：主题令牌缓存（`theme/tokens.go`）

- 机制：`TokenLight()` / `TokenDark()` 原每次调用逐字段 `hex()`/`rgba()` 构造约 42 个 `color.Color` 接口字段（168 B/op、42 allocs/op），而自定义组件每次 `sync`/刷新都经 `paletteCurrent → paletteOf → Theme.Token()` 取令牌。改为包级变量 `tokenLight` / `tokenDark` 预先构建，`TokenLight()` / `TokenDark()` / `TokenFor()` 直接返回值副本（字段内 `color.Color` 为不可变值，调用方修改返回的 `Token` 字段不影响缓存）；原构建逻辑保留为 `buildTokenLight` / `buildTokenDark` 供 oracle 比较。
- Oracle：`theme/tokens_cache_test.go` `TestCachedTokensMatchFreshBuild` —— `reflect.DeepEqual` 对比缓存值与重新构建值、`TokenFor` 明暗两变体、修改返回的 `Token` 字段后再次查询结果不变、`ReimsTheme.Token()` 命中缓存。
- 命令：`go test ./theme -run '^$' -bench 'BenchmarkToken|BenchmarkTheme' -benchmem -count=6`；端到端：`go test ./internal/fyneui -run '^$' -bench 'BenchmarkLogViewAppendBatch5000|BenchmarkLogViewStream2000' -benchmem -benchtime=20x -count=6`。

| 指标（theme 包） | 基线 | 缓存后 | 变化（benchstat） |
| --- | --- | --- | --- |
| `TokenLight` | 477.15 ns ±18% | 20.92 ns ±11% | **-95.62%** (p=0.002 n=6) |
| `TokenDark` | 501.70 ns ±2% | 21.23 ns ±3% | **-95.77%** (p=0.002 n=6) |
| `ThemeToken` | 549.25 ns ±4% | 17.61 ns ±4% | **-96.79%** (p=0.002 n=6) |
| `ThemeColor` | 557.50 ns ±3% | 23.34 ns ±4% | **-95.81%** (p=0.002 n=6) |
| 内存/分配（上述 4 项） | 168 B/op、42 allocs/op | 0 B/op、0 allocs/op | -100% (p=0.002 n=6) |

LogView 端到端（同一命令，`-benchtime=20x -count=6`）：

| 指标 | 基线 | 缓存后 | 变化（benchstat） |
| --- | --- | --- | --- |
| `LogViewAppendBatch5000` | 455.2 µs ±14% | 382.4 µs ±16% | -15.98% (p=0.015 n=6) |
| `LogViewStream2000` | 182.14 µs ±39% | 95.90 µs ±15% | **-47.35%** (p=0.002 n=6) |
| `LogViewStream2000` 吞吐 | 363.6k lines/s ±28% | 688.4k lines/s ±17% | **+89.32%** (p=0.002 n=6) |
| 分配数（Batch / Stream） | 5502 / 5499.5 allocs/op | 601.5 / 597.5 allocs/op | -89.07% / -89.14% (p=0.002 n=6) |

### 7.2 候选 2：水印平铺按整行 memmove（`internal/fyneui/watermark.go` `tileImage`）

- 机制：原实现逐像素 `x%tw`、`y%th` 取模后逐字节拷 4 字节；改为按行处理：图块行首次出现（`y == y%th`）时把该图块行按 `copy` 平铺铺满整行，其余同相位行直接从已铺好的整行 `copy`。输出仍为 `*image.NRGBA`，画布与图块分配不变（2 allocs/op）。
- Oracle：`internal/fyneui/watermark_tile_test.go` `TestWatermarkTileImageMatchesReference` —— 8 组尺寸/图块组合（小图、图块宽于/高于画布、整倍数、1×1、零宽/零高、1920×1080）与逐像素参考实现逐字节比较，另测空图块全透明画布。
- 命令：`go test ./internal/fyneui -run '^$' -bench 'BenchmarkWatermarkTileImage' -benchmem -count=6`（基线样本为旧代码同命令 `-count=5`）。

| 场景 | 基线 | 优化后 | 变化（benchstat） |
| --- | --- | --- | --- |
| 1280×800 | 3966.4 µs | 618.5 µs ±14% | **-84.41%** (p=0.004 n=5+6) |
| 1920×1080 | 8.029 ms | 1.337 ms ±3% | **-83.35%** (p=0.004 n=5+6) |
| B/op / allocs | 3.906 MiB / 7.914 MiB、2 allocs | 同左 | 无变化 |

> 基线仅 5 个样本时 benchstat 不给置信区间（显示 `± ∞`），表中按点估计与 p 值记录；`B/op` 的 p 差异为固定上下文的 1–2 字节噪声。

### 7.3 候选 3：环形进度按环带裁剪扫描（`internal/fyneui/circleprogress.go` `draw`）

- 机制：原实现每个像素都算 `math.Hypot`/`math.Atan2`，绝大多数像素落在环形（含 0.5px 抗锯齿外沿）之外被跳过。改为逐行按外半径 `radius + stroke/2 + 0.5` 求水平扫描区间，并在内孔半径 `radius - stroke/2 - 0.5 > 0` 时把该行拆成左右两段跳过内孔；区间边界外扩 1px 余量，保证原逻辑中所有 `signed < 0.5` 的像素仍参与计算，且仍沿用 `Hypot`/`Atan2` 原公式，输出逐字节一致。
- Oracle：`internal/fyneui/circleprogress_band_test.go` `TestCircleProgressDrawMatchesReference` —— 10 组配置（0/35.5/50/73/100 进度、细环/超粗环使 radius 夹到 0、非正方画布、奇数尺寸、5px 极小图、错误状态）与逐像素全扫描参考实现逐字节比较。
- 命令：`go test ./internal/fyneui -run '^$' -bench 'BenchmarkCircleProgressDraw' -benchmem -count=6`；基线为已含候选 1 令牌缓存的旧 `draw`（单变量对比）。

| 场景 | 基线（含候选 1） | 环带裁剪后 | 变化（benchstat） |
| --- | --- | --- | --- |
| size_64 | 42.47 µs ±18% | 33.17 µs ±19% | **-21.90%** (p=0.002 n=6) |
| size_96 | 85.07 µs ±5% | 57.06 µs ±4% | **-32.93%** (p=0.002 n=6) |
| size_192 | 264.9 µs ±4% | 136.3 µs ±3% | **-48.53%** (p=0.002 n=6) |
| B/op、allocs | 16.07/40.07/144.1 KiB、4 allocs/op | 同左 | 无变化 |

> 与 f7e32ab 基线合计：size_192 由 257–285 µs、46 allocs/op 降至约 136 µs、4 allocs/op。

### 7.4 裁决、守卫与恢复

- 裁决：候选 1、2、3 在 oracle 逐字节等价、分配 guard 通过且 benchstat 区间判定成立的前提下 **ACCEPT**（候选 1 的端到端 LogView 收益为同合同 n=6 测量；候选 2 基线 n=5 无置信区间，仅以 p 值与点估计记录）。
- 回归守卫（确定性分配门禁，随 `go test ./...` 运行）：
  - `theme/tokens_guard_test.go` `TestTokenCacheAllocationGuard`：`TokenLight` / `TokenDark` / `TokenFor` / `ReimsTheme.Token` / `ReimsTheme.Color` 均须 `0 allocs/op`（`testing.AllocsPerRun`）。
  - `internal/fyneui/render_guard_test.go` `TestRenderAllocationGuards`：`Watermark.tileImage(1280×800)` ≤ 2 allocs/op、`circleProgressRenderer.draw(192×192)` ≤ 4 allocs/op（退回逐像素令牌构造时为 46）。
  - 代理指标关系：分配守卫只兜底「重新引入逐项分配」这一已证实机制，替换时序主指标；若再次修改 `theme/tokens.go`、`tileImage` 平铺循环或 `draw` 扫描范围，需重跑本节完整基准命令并用 benchstat 对比，不得仅凭分配守卫放行。
- 生效范围与未验证项：测量仅在同一台 Windows 桌面机器、无窗口测试驱动下完成；未做真实窗口帧率与 4K/高 DPI 屏端到端测量；候选 2/3 的收益仅覆盖对应基准 workload，不外推到未测尺寸。
- 恢复：三个候选均为独立文件局部改动，可分别 `git revert` 对应提交或还原 `theme/tokens.go`、`internal/fyneui/watermark.go` 的 `tileImage` 段、`internal/fyneui/circleprogress.go` 的 `draw` 环带裁剪段；oracle 与守卫测试可保留。

