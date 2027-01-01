# AI 原生自动化与调试

Showcase 除了桌面界面，还内置了一层**语义命令层**：同一个命令注册表同时服务 UI 操作、单元测试、`reims-ctl` 调试 CLI、MCP stdio 桥与后续的内置 AI 助手。Agent 不再依赖截图像素和屏幕坐标，而是读取语义快照、按稳定 ID 操作、读取业务状态，并在失败时导出可复核的追踪包。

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
  Server（127.0.0.1 JSON-RPC + Bearer Token）
  Client / RunMCP（stdio MCP 桥）
  ExportBundle（zip 调试现场）
        │
        ├── cmd/reims-ctl     调试 CLI
        ├── cmd/fyneui-mcp    MCP stdio 桥（供外部 Agent 调用）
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

## 3. 语义命令（共 10 条）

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

### 语义节点 ID

- 全局：`nav.<页面key>`；`titlebar.toggle_sidebar`、`titlebar.search`、`titlebar.toggle_theme`。
- 任务看板：`kanban.newTask`；每条任务 `task.<id>`，以及 `task.<id>.complete`（完成/恢复）、`task.<id>.delete`（仅打开确认框）。
- 任务列表：`tasks.newTask`、`tasks.search`（`set_text`）、`tasks.filter`（`select`，选项：`全部` / `待办` / `进行中` / `已完成` / `已逾期`）。
- 里程碑页：`milestones.newTask`。
- 设置页：`settings.theme`（`light` / `dark` / `system`）、`settings.showDone`（`true` / `false`）。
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
reims-ctl call ui_set_theme -params '{"mode":"dark"}'
```

- 输出默认为缩进 JSON；`-pretty=false` 可压缩输出。
- 业务失败退出码为 `1`，连接/参数错误为 `2`，成功为 `0`，便于脚本判断。
- `screenshot` 会把 PNG 写入 `-out`（缺省 `showcase.png`），只在标准输出打印尺寸、大小与版本。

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
- `tools/list` 直接读取 `rpc.capabilities` 的命令名、描述与 `inputSchema`；当前 10 条语义命令即 10 个 MCP 工具。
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
- **尚未包含（后续阶段）**：Record/Replay 回放、可视化时间线调试面板与内置 AI 助手（Provider 接口、工具循环、人工确认）尚未实现；当前通过 CLI/MCP + `trace_export` 已能完成外部 Agent 调用与事后取证。

## 8. 测试与扩展

```powershell
go test ./internal/automation ./internal/showcase -count=1
go test ./internal/showcase -run 'TestAutomation' -count=1 -v
go test ./internal/fyneui -run 'TestSelectSetValueUpdatesSelection' -count=1
```

- `internal/automation/automation_test.go`：Registry 校验/持久版本/panic 兜底/串行执行/trace 环形裁剪、端点文件生命周期与权限、HTTP 鉴权与 JSON-RPC 协议错误、loopback 限制、自动令牌与客户端错误分支、MCP 协议与工具调用/截图内容/传输失败、追踪包内容、错误包装与数据解码。
- `internal/showcase/automation_test.go`：语义主流程（切页 → 搜索筛选 → 新建任务对话框校验/填表/提交 → 完成与恢复 → 主题切换）、非法输入与动作边界、设置页/顶栏/删除确认、HTTP + `fyne.DoAndWait` 集成与截图/追踪包导出、无画布降级。
- 新增命令：在 `internal/showcase/automation.go` 的 `newAutomationRegistry` 中注册（提供 `InputSchema`、`Mutating` 与 Handler），在 `semanticNodes` 中暴露对应语义节点，并在 `clickNode` / `cmdSetText` / `cmdSelect` 里处理；继续复用 `a.checkNodeAction` 校验节点与动作匹配。
