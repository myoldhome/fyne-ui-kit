# AI 原生自动化与调试

Showcase 除了桌面界面，还内置了一层**语义命令层**：同一个命令注册表同时服务 UI 操作、单元测试、`reims-ctl` 调试 CLI、MCP stdio 桥、可视化调试面板与内置 AI 助手。Agent 不再依赖截图像素和屏幕坐标，而是读取语义快照、按稳定 ID 操作、读取业务状态，并在失败时导出可复核的追踪包；支持录制/回放与人工确认的修改操作。

## 1. 架构与边界

```text
Fyne UI（按钮 / 快捷键）
        │
        ├── 同一套状态方法与校验（App）
        │
        ▼
internal/showcase/automation.go   ← 注册 Showcase 语义命令与快照
        │
        ▼
internal/automation（纯标准库）
  Registry（命令 / 状态版本 / 串行执行）
  Trace（500 条环形动作记录）
  Recording（录制 / 基线恢复 / 回放）
  Assistant（工具循环 / 人工确认 / OpenAI-compatible Provider）
  Server（127.0.0.1 JSON-RPC + Bearer Token）
  Client / RunMCP（stdio MCP 桥）
  ExportBundle（zip 调试现场）
        │
        ├── cmd/reims-ctl     调试 CLI（含 record-* / replay）
        ├── cmd/fyneui-mcp    MCP stdio 桥（供外部 Agent 调用）
        ├── Showcase 调试面板（设置 → 自动化与 AI → 打开调试面板）
        ├── Showcase 内置助手（设置 → 自动化与 AI → 打开 AI 助手）
        └── 单元测试（无窗口或测试驱动）
```

- **默认关闭**：不传 `-automation` 时 Showcase 不监听任何端口，也不写端点文件。
- **只监听 loopback**：`automation.Serve` 只接受 `127.0.0.1`、`localhost` 或 `::1`；`0.0.0.0:0`、`:0`、局域网地址与域名会被拒绝。
- **令牌保护**：`/health` 与 `/rpc` 都要求 `Authorization: Bearer <token>`；未指定 `-automation-token` 时使用 32 字节随机令牌（64 位十六进制）。
- **端点文件**：默认位于用户缓存目录 `fyne-ui-kit/automation.json`（Windows 为 `%LocalAppData%\fyne-ui-kit\automation.json`，可通过 `-automation-file` 或环境变量 `FYNEUI_AUTOMATION_FILE` 覆盖），内容为 `addr` / `token` / `pid` / `version` / `startedAt`；写入时原子替换，POSIX 权限 `0600`；正常退出时仅在 PID 匹配的情况下删除。
- **危险操作**：任务「删除」节点只打开确认框、不直接删除；设置页「清空已完成」「导出」没有暴露为语义命令，避免 Agent 绕过二次确认或产生意外文件副作用。

## 2. 启动与连接

```powershell
# 启动 Showcase 并开启自动化服务（随机端口 + 随机令牌）
go run ./cmd/showcase -automation 127.0.0.1:0

# 指定固定端口、令牌与端点文件（仅本地调试使用）
go run ./cmd/showcase -automation 127.0.0.1:8765 -automation-token dev-token -automation-file .\automation.json

# 构建常驻工具（不依赖 CGO / Fyne，跨平台编译快）
go build -o bin\fyneui-mcp.exe .\cmd\fyneui-mcp
go build -o bin\reims-ctl.exe .\cmd\reims-ctl
```

`reims-ctl` 与 `fyneui-mcp` 默认读取同一个端点文件（或 `FYNEUI_AUTOMATION_FILE`），也可以用 `-addr` + `-token` 直连。

## 3. 语义命令（共 15 条）

所有命令均返回统一结果包装：

```json
{
  "ok": true,
  "stateVersion": 3,
  "data": {},
  "events": [
    { "seq": 4, "time": "2027-01-01T10:00:00+08:00", "source": "agent", "command": "ui_click", "target": "nav.tasks", "ok": true, "stateVersion": 3, "durationMs": 0.4 }
  ]
}
```

失败时 `ok` 为 `false`，`error` 为 `{code, message}`，`stateVersion` 保持不变。`stateVersion` 只在成功执行会修改界面/业务状态的命令后递增，可用于判断是否需要重新获取快照。

| 命令 | 修改状态 | 参数 | 说明 |
| --- | --- | --- | --- |
| `ui_list_pages` | 否 | 无 | 列出全部页面（key/label/title/desc/active）、当前页、主题与页面数量 |
| `ui_open_page` | 是 | `key` | 切换页面；未知 key 返回 `PAGE_NOT_FOUND` |
| `ui_set_theme` | 是 | `mode`：`light` / `dark` / `system` | 设置主题模式 |
| `ui_snapshot` | 否 | 无 | 返回语义快照：页面、主题、浮层数量、`nodes`（节点 ID、role、name、value、options、actions、state） |
| `ui_get_state` | 否 | 无 | 返回业务状态：任务明细与统计、项目/成员、筛选条件、新建任务对话框内容、浮层状态 |
| `ui_click` | 是 | `target` | 点击语义节点；节点不在当前快照返回 `NODE_NOT_FOUND`，动作不支持返回 `ACTION_NOT_SUPPORTED` |
| `ui_set_text` | 是 | `target`, `value` | 设置文本节点（任务搜索、新建任务标题/截止日期） |
| `ui_select` | 是 | `target`, `value` | 设置选择节点（状态筛选、主题、显示已完成列、新建任务的项目/负责人/优先级） |
| `ui_screenshot` | 否 | 无 | 截取当前窗口画布，返回 `mimeType` / `base64` / `width` / `height` / `size` |
| `trace_export` | 否 | 可选 `dir`、`includeScreenshot`（默认 `true`） | 导出 `trace-*.zip` 调试现场并返回文件路径与条目 |
| `record_start` | 否 | 无 | 开始录制后续成功的修改命令；已有录制进行中返回 `RECORDING_ACTIVE` |
| `record_stop` | 否 | 无 | 停止录制并返回完整 `Recording`（含基线、步骤与首尾状态版本） |
| `record_cancel` | 否 | 无 | 丢弃当前录制，不覆盖最近一次完成的录制 |
| `record_status` | 否 | 无 | 返回是否录制中、当前步数、最近录制摘要与最近回放报告 |
| `replay_run` | 否（子命令会按需修改状态） | 可选 `recording` 对象、`resetBaseline`（默认 `true`） | 回放录制：默认先恢复基线，再按序执行步骤；未传 `recording` 时回放最近录制；首败停止并返回 `ReplayReport` / `REPLAY_FAILED` |

### 语义节点 ID

- 全局：`nav.<页面key>`；`titlebar.toggle_sidebar`、`titlebar.search`、`titlebar.toggle_theme`。
- 任务看板：`kanban.newTask`；每条任务 `task.<id>`，以及 `task.<id>.complete`（完成/恢复）、`task.<id>.delete`（仅打开确认框）。
- 任务列表：`tasks.newTask`、`tasks.search`（`set_text`）、`tasks.filter`（`select`，选项：`全部` / `待办` / `进行中` / `已完成` / `已逾期`）。
- 里程碑页：`milestones.newTask`。
- 设置页：`settings.theme`（`light` / `dark` / `system`）、`settings.showDone`（`true` / `false`）、`settings.debug`（打开调试面板）、`settings.assistant`（打开内置 AI 助手）。
- 新建任务对话框打开时：`modal.newTask`（对话框信息）、`modal.newTask.title`、`modal.newTask.due`、`modal.newTask.project`、`modal.newTask.assignee`、`modal.newTask.priority`、`modal.newTask.cancel`、`modal.newTask.ok`。

示例操作链路（Agent 只需按语义 ID 操作）：

```text
ui_snapshot
  → 看到 kanban.newTask / nav.settings / task.t1.complete …
ui_click { "target": "kanban.newTask" }
  → 快照新增 modal.newTask.title / project / assignee / due / priority / ok
ui_set_text { "target": "modal.newTask.title", "value": "整理验收清单" }
ui_set_text { "target": "modal.newTask.due", "value": "2027-01-15" }
ui_select { "target": "modal.newTask.assignee", "value": "王工" }
ui_select { "target": "modal.newTask.priority", "value": "高" }
ui_click { "target": "modal.newTask.ok" }
ui_get_state
  → 核对 tasks[0] 与 taskCount / completedCount / stateVersion
```

常见错误码：`INVALID_PARAMS`、`UNKNOWN_COMMAND`、`PAGE_NOT_FOUND`、`NODE_NOT_FOUND`、`ACTION_NOT_SUPPORTED`、`INVALID_OPTION`、`VALIDATION_FAILED`、`NO_CANVAS`、`CAPTURE_FAILED`、`EXPORT_FAILED`、`UNAUTHORIZED`、`CONNECT_FAILED`。

录制/回放错误码：`RECORDING_ACTIVE`、`RECORDING_NOT_ACTIVE`、`RECORDING_NOT_FOUND`、`RECORDING_FAILED`、`RECORDING_INVALID`、`RECORDING_READ_FAILED`、`RECORDING_WRITE_FAILED`、`INVALID_RECORDING_PATH`、`REPLAY_INVALID`、`REPLAY_TOO_LARGE`、`REPLAY_RESET_FAILED`、`REPLAY_FAILED`。

内置助手错误码：`ASSISTANT_CONFIG`、`ASSISTANT_REQUEST_FAILED`、`ASSISTANT_HTTP_ERROR`、`ASSISTANT_BAD_RESPONSE`、`ASSISTANT_PROVIDER_ERROR`、`ASSISTANT_CANCELED`、`ASSISTANT_MAX_STEPS`、`ASSISTANT_CONFIRM_REQUIRED`、`ASSISTANT_CONFIRM_FAILED`、`ASSISTANT_COMMAND_BLOCKED`、`USER_REJECTED`。

### Record / Replay（录制与回放）

- **录制范围**：仅录制**成功**且 `Mutating=true` 的命令（失败/未知/只读命令不录），`source="replay"` 或命令名前缀为 `record_` / `replay_` 的控制命令不录。每条步骤包含 `command`、`args`、`target`、`stateVersionBefore/After`、`durationMs`。
- **基线**：`record_start` 时调用宿主注入的 `captureBaseline` 快照当前状态；Showcase 的基线包含当前页、主题模式、侧栏折叠、看板显示已完成列、筛选条件、任务数据、`nextTaskId` 与新建任务对话框草稿。回放默认先 `restoreBaseline`（关闭浮层、重建页面与对话框状态），再顺序执行步骤，因此重复回放不会累积副作用。
- **限制与失败语义**：单次最多录制 1000 步（`MaxReplaySteps`）；回放遇到空步骤/会话命令返回 `REPLAY_INVALID`，超限返回 `REPLAY_TOO_LARGE`，基线恢复失败返回 `REPLAY_RESET_FAILED`；某个子命令失败时立即停止，报告 `FailedAt`（1 起）、`Executed` 仅计成功步骤，并保留内部错误码。
- **同步执行**：`Registry` 通过 context 令牌复用同一临界区，`replay_run` 在持有执行锁时同步调用子命令而不会死锁；外部 HTTP/CLI/MCP 对回放的调用仍被串行化。
- **文件格式**：`Recording` JSON 字段为 `schemaVersion`、`id`、`startedAt`、`stoppedAt`、`source`、`initialStateVersion`、`finalStateVersion`、`baseline`、`steps`；`SaveRecording` 原子写入且权限 `0600`，`LoadRecording` 校验版本并兼容 schema 0→1。默认录制目录由 `DefaultRecordingDir()` 给出：`FYNEUI_RECORDING_DIR` 优先，否则 `<UserCacheDir>/fyne-ui-kit/recordings`。

## 4. 本地 HTTP JSON-RPC

- `GET /health`：返回 `{ok, pid, version, addr, startedAt}`（需令牌）。
- `POST /rpc`：JSON-RPC 2.0 单条请求，`params` 必须是对象或省略；响应 `result` 为统一结果包装（业务失败仍是 HTTP 200 + `result.ok=false`）；协议错误使用标准错误码（`-32700` / `-32600` / `-32602`）。
- `rpc.capabilities`：返回 `{server, version, commands}` 命令元数据，MCP 的 `tools/list` 与 `Client.ListCommands` 都依赖它。
- 请求头 `X-Automation-Source` 可设置 trace 中的 `source`（默认 `http`；直接测试为 `test` / `direct`），最长取前 64 字节。
- Showcase 启动时把 `Invoke` 绑定到 `fyne.DoAndWait`，所有 HTTP 命令处理函数都在 Fyne UI 线程上执行。

```powershell
$ep = Get-Content "$env:LOCALAPPDATA\fyne-ui-kit\automation.json" | ConvertFrom-Json
Invoke-RestMethod -Method Post -Uri "http://$($ep.addr)/rpc" `
  -Headers @{ Authorization = "Bearer $($ep.token)" } `
  -ContentType 'application/json' `
  -Body '{"jsonrpc":"2.0","id":1,"method":"ui_snapshot","params":{}}'
```

## 5. 调试 CLI（reims-ctl）

```powershell
reims-ctl health
reims-ctl list-pages
reims-ctl snapshot
reims-ctl state
reims-ctl open-page tasks
reims-ctl set-text tasks.search "官网"
reims-ctl select tasks.filter 已完成
reims-ctl click nav.kanban
reims-ctl click kanban.newTask
reims-ctl set-text modal.newTask.title "自动化验收任务"
reims-ctl click modal.newTask.ok
reims-ctl screenshot -out .\showcase.png
reims-ctl trace-export -out .\traces
reims-ctl record-start
reims-ctl click nav.kanban
reims-ctl record-stop -out .\recording.json
reims-ctl record-status
reims-ctl open-page settings
reims-ctl replay .\recording.json
reims-ctl replay-last
reims-ctl record-cancel
reims-ctl call ui_set_theme -params '{"mode":"dark"}'
```

- 输出默认为缩进 JSON；`-pretty=false` 可压缩输出。
- 业务失败退出码为 `1`，连接/参数错误为 `2`，成功为 `0`，便于脚本判断。
- `screenshot` 会把 PNG 写入 `-out`（缺省 `showcase.png`），只在标准输出打印尺寸、大小与版本；`record-stop -out <file>` 把完整录制 JSON 写入指定文件，并打印 `{ok,path,id,stepCount,stateVersion}` 摘要。
- `replay <file>` 读取录制文件后调用 `replay_run`；文件缺失/JSON 损坏等参数错误退出码为 `2`，回放失败退出码为 `1`；`replay-last` 回放服务端最近一次完成的录制。

## 6. MCP stdio 桥（fyneui-mcp）

Showcase 在 Windows 上通常以 `-H windowsgui` 构建，没有可靠 stdout；因此 MCP 使用独立控制台程序 `cmd/fyneui-mcp` 作为桥，通过本地 HTTP 连接已开启自动化的 Showcase。

在 MCP 客户端的通用服务器配置中注册（路径替换为实际构建产物或 `go run` 命令）：

```json
{
  "mcpServers": {
    "fyne-ui-kit-showcase": {
      "command": "D:\\08-AiProject\\fyne-ui-kit\\bin\\fyneui-mcp.exe",
      "args": []
    }
  }
}
```

- 协议：stdio 上每行一条 JSON-RPC 消息，stdout 只输出协议响应；支持 `initialize`、`notifications/initialized`、`ping`、`tools/list`、`tools/call`。
- `tools/list` 直接读取 `rpc.capabilities` 的命令名、描述与 `inputSchema`；当前 15 条语义命令（10 条界面命令 + 5 条 `record_*` / `replay_run` 会话命令）即 15 个 MCP 工具。
- `tools/call` 业务失败以 `isError: true` 的 text 内容返回；未知工具返回 JSON-RPC `-32602`。
- `ui_screenshot` 返回 image 内容（`mimeType: image/png` + base64）和一段尺寸/事件元数据 text 内容，不把 base64 重复放进文本。
- 使用前须先启动带 `-automation` 参数的 Showcase；如果端点文件过期或服务未启动，工具调用会返回 `CONNECT_FAILED` 的 `isError` 结果，不会伪装成功。

## 7. 调试取证（Trace 与追踪包）

- **动作时间线**：Registry 为每次命令调用（含未知命令、业务失败、panic 兜底）记录 `seq`、`time`、`source`、`command`、`target`、`args`、`ok`、`stateVersion`、`durationMs`、`error`；容量 500 条环形缓冲，超出丢弃最旧记录但序号单调递增。
- **失败取证**：失败事件带 `error.code/message`，`Trace.LastError()` 可定位最近失败；`ui_click` 等写操作失败时状态版本不变。
- **追踪包**：`trace_export` 调用 `automation.ExportBundle`，生成 `trace-YYYYMMDD-HHMMSS-xxxxxx.zip`，包含：
  - `meta.json`：`app`、`schemaVersion`、`exportedAt`、`page`、`stateVersion`、`eventCount`；
  - `state.json`：`ui_get_state` 同构业务状态快照；
  - `trace.jsonl`：导出前保留的全部事件，每行一条 JSON；
  - `screenshot.png`：画布可用时附带的当前截图（无画布时自动跳过并在结果中返回 `screenshot: false`）。
- **确定性测试**：`internal/automation` 测试使用注入时钟校验时间与序号；`internal/showcase/automation_test.go` 固定 `today=2026-12-30` 避免日期漂移。
- **当前覆盖**：语义命令层、本地 JSON-RPC、MCP 桥、CLI、追踪包、Record/Replay、可视化调试面板与内置 AI 助手均已实现。当前不包含：流式模型输出、多模态图片输入（`ui_screenshot` 的 base64 在助手工具结果中会被截断为占位说明）、跨重启的任务数据持久化。

## 8. 可视化调试面板

设置页「自动化与 AI」→「打开调试面板」（语义节点 `settings.debug`）会打开右侧抽屉，与外部 Agent 共用同一套 `automation.Registry` 命令：

- **动作时间线**：复用 `LogView`（最近 500 条），展示 `#seq 命令 目标 v版本 耗时 src=来源`，失败事件标记为错误级别并附 `CODE: message`。
- **状态摘要**：显示当前 `stateVersion`、页面与主题；录制中显示录制 ID/步数/起始版本；空闲时显示最近录制；最近回放显示成功步数/总数/基线恢复或失败步骤与错误。
- **操作按钮**：开始录制（`record_start`）、停止录制（`record_stop`）、取消录制（`record_cancel`）、回放最近录制（`replay_run` 空参数，恢复基线）、保存录制（写入 `DefaultRecordingDir()`，文件名 `record-<id>.json`）、导出追踪包（`trace_export`）、刷新时间线；按当前状态禁用不可用按钮。
- **测试钩子**：`internal/showcase/debugpanel_test.go` 通过 `settings.debug` 节点打开面板并触发按钮，校验录制/停止/时间线/保存/导出/回放/去重打开/关闭清理，全部写入临时目录（`FYNEUI_RECORDING_DIR` / `FYNEUI_TRACE_DIR`）。

## 9. 内置 AI 助手

内置助手把自然语言转成语义命令调用，默认使用 OpenAI-compatible `/chat/completions` 接口，不硬编码任何密钥或模型。

- **配置（环境变量）**：
  - `FYNEUI_AI_MODEL`（或回退 `OPENAI_MODEL`）**必填**；未配置时打开面板会明确提示 `ASSISTANT_CONFIG`，不会发起网络请求。
  - `FYNEUI_AI_BASE_URL`（或 `OPENAI_BASE_URL`）：默认 `https://api.openai.com/v1`；兼容带 `/v1` 或完整 `/chat/completions` 的地址；必须是 http(s) URL。
  - `FYNEUI_AI_API_KEY`（或 `OPENAI_API_KEY`）：可选；配置后以 `Authorization: Bearer` 发送，本地无鉴权服务可留空；界面只显示「已配置密钥」，不显示密钥内容。
- **Provider 接口**：`internal/automation` 定义 `ChatProvider`、`ChatRequest` / `ChatResponse`、`ChatMessage`、`ToolDefinition` 与 `OpenAIConfig` / `OpenAIProvider`；默认 HTTP 超时 60s，请求体携带 `model`、`messages`、`tools` 和 `tool_choice:"auto"`；对非 2xx、畸形 JSON、空 `choices`、200 内嵌错误与上下文取消返回稳定错误码。
- **工具循环**：`NewAssistant(AssistantConfig)` 默认最多 8 轮（`DefaultAssistantMaxSteps`），每轮把 `Registry.Commands()` 转换为工具定义（默认过滤 `record_*` / `replay_*` 会话命令），模型返回 `tool_calls` 后逐个解析参数并执行，把 `{ok,stateVersion,data|error}` 作为 `tool` 消息回传，直到模型返回最终文本；超过轮数返回 `ASSISTANT_MAX_STEPS` 并保留已执行步骤与完整历史；`Reset()` 清空历史保留 system 提示。
- **人工确认**：只读命令自动执行；`Mutating=true` 命令必须先调用 `ConfirmFunc`（`ConfirmRequest` 含步骤、调用 ID、命令、描述与参数），返回 `false` 时回传 `USER_REJECTED` 且不执行、不写 trace、不递增版本；未配置确认回调返回 `ASSISTANT_CONFIRM_REQUIRED`；Showcase 默认在 UI 线程弹出「确认 AI 修改操作」确认框，拒绝/关闭确认框等同拒绝。
- **安全与结果裁剪**：助手调用命令的 `source` 为 `assistant`，会进入 Trace 并受当前录制状态记录；默认禁止调用录制/回放等会话控制命令（`ASSISTANT_COMMAND_BLOCKED`），需 `AllowSessionCommands: true` 才开放；工具结果经 `sanitizeToolData` 截断超过 2048 字符的字段（如截图 base64）与超过 200 项的数组，整体超过 `MaxToolResultBytes`（默认 16KB）时替换为占位说明，保证上下文可控。
- **Showcase 集成**：设置页「自动化与 AI」→「打开 AI 助手」（语义节点 `settings.assistant`）打开右侧抽屉；顶部显示模型/接口/密钥状态，中部为对话与工具调用记录，底部为多行指令输入、发送、清空对话、关闭按钮；命令执行与确认框通过 `App.SetInvoke`（`cmd/showcase` 绑定 `fyne.DoAndWait`）调度到 Fyne UI 线程；运行中禁用发送与清空。

## 10. 测试与扩展

```powershell
go test ./internal/automation ./internal/showcase -count=1
go test ./internal/showcase -run 'TestAutomation|TestAssistantDrawer' -count=1 -v
go test ./cmd/reims-ctl -count=1
go test ./internal/fyneui -run 'TestSelectSetValueUpdatesSelection' -count=1
```

- `internal/automation/automation_test.go`：Registry 校验/持久版本/panic 兜底/串行执行/trace 环形裁剪、端点文件生命周期与权限、HTTP 鉴权与 JSON-RPC 协议错误、loopback 限制、自动令牌与客户端错误分支、MCP 协议与工具调用/截图内容/传输失败、追踪包内容、错误包装与数据解码。
- `internal/automation/recording_test.go`：录制只捕获成功的 Mutating 命令并跳过控制命令、回放恢复基线与首败停止/失败步报告、`replay_run` 经注册表调用、无最近录制错误、录制文件往返与坏文件错误、会话命令重复注册校验。
- `internal/automation/assistant_test.go`：工具循环与 tool 消息 ID 对应、事件序列与 `Invoke` 注入、修改命令确认/拒绝/回调失败/未配置确认回调、会话命令默认拦截与显式放开、最大轮数/Provider 错误/取消/无效参数/未知工具、工具结果字段截断与整体字节上限。
- `internal/automation/openai_test.go`：OpenAI-compatible 请求路径/方法/鉴权/请求体与工具 schema、无密钥与完整端点地址、配置校验与默认值、HTTP 错误/畸形响应/空 choices/200 内嵌错误/传输失败/取消、环境变量优先级与配置摘要不泄露密钥。
- `internal/showcase/automation_test.go`：语义主流程（切页 → 搜索筛选 → 新建任务对话框校验/填表/提交 → 完成与恢复 → 主题切换）、非法输入与动作边界、设置页/顶栏/删除确认、HTTP + `fyne.DoAndWait` 集成与截图/追踪包导出、无画布降级。
- `internal/showcase/recording_test.go`：Showcase 录制/回放（含对话框草稿基线恢复）、重复回放不累积副作用、保存/加载后显式回放、无录制/空录制/损坏文件错误与版本不变。
- `internal/showcase/debugpanel_test.go`：设置页 `settings.debug` 打开调试抽屉、按钮控制录制/停止/取消/回放/保存/导出、时间线内容与状态文本、重复打开去重与关闭清理。
- `internal/showcase/assistant_ui_test.go`：助手抽屉只读工具循环与工具过滤、修改操作确认/拒绝与 trace/版本断言、未配置模型降级提示、默认确认框取消流程、清空对话与空白输入。
- `cmd/reims-ctl/main_test.go`：CLI 命令映射、参数解析与录制文件读取错误分支。
- `cmd/reims-ctl/e2e_test.go`：真实 `Serve` HTTP 服务 + CLI `run` 的录制/保存/漂移/回放/回放最近录制/取消/缺失文件端到端测试。
- 新增命令：在 `internal/showcase/automation.go` 的 `newAutomationRegistry` 中注册（提供 `InputSchema`、`Mutating` 与 Handler），在 `semanticNodes` 中暴露对应语义节点，并在 `clickNode` / `cmdSetText` / `cmdSelect` 里处理；录制/回放会话命令由 `automation.RegisterSessionCommands(reg)` 统一注册，宿主只需通过 `SetBaselineHooks` 提供基线采集与恢复。
