# 参与贡献

感谢关注 fyne-ui-kit。本文说明本地开发环境、常用命令、改动约定与提交规范。

## 开发环境

- Go 1.27.5（版本以 `go.mod` 为准）。
- 启用 CGO（`CGO_ENABLED=1`），Fyne 需要 C 编译器：
  - Windows：MinGW-w64 gcc（MSYS2 UCRT64 或 winlibs），确保 `gcc` 在 `PATH` 中；CI 使用 MSYS2 UCRT64。
  - Linux：`sudo apt-get install -y gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev xvfb`。
  - macOS：安装 Xcode Command Line Tools。

## 常用命令

| 目的 | 命令 |
| --- | --- |
| 编译全部包 | `go build ./...` |
| 静态检查 | `go vet ./...` |
| 运行全部测试（Linux 无头环境加 `xvfb-run -a`） | `go test ./... -count=1` |
| 只跑根部门面、主题与示例测试 | `go test . ./theme ./examples/basic -count=1` |
| 运行最小示例 | `go run ./examples/basic` |
| 启动 Showcase | `go run ./cmd/showcase` |
| 重新生成预览截图 | `go run ./cmd/preview -out docs/screenshots`（单张加 `-only <名称>`） |

首次 `go test` 需要编译并链接 Fyne 的 CGO 依赖，Windows 上可能要数分钟，之后命中构建缓存。

`examples/basic` 支持 `EXAMPLE_SCREENSHOT=<绝对路径> go test ./examples/basic`，把无窗口渲染结果另存为 PNG，便于检查布局。

## 目录与改动约定

- 组件实现与单元测试位于 `internal/fyneui/`；Showcase 位于 `internal/showcase/`；最小可运行示例位于 `examples/`。
- 根目录 `fyneui.go` 是唯一公开门面：新增或调整组件时，同步更新类型别名、常量转发与构造函数包装。漏改会让 `fyneui_test.go` 编译失败。
- 颜色、间距、圆角一律取 `theme.Token` 与 `theme` 常量，不在组件内硬编码颜色字面量。
- 新增组件或配置项需同步更新 `docs/API.md`、`README.md` 的组件总表，并补充相应预览截图。
- 不要提交构建产物；`bin/`、`*.exe` 已在 `.gitignore` 中忽略。

## 测试要求

- 行为修复与新增能力都要有对应单元测试：组件测试放在 `internal/fyneui/`，根包公开门面覆盖放在根目录 `fyneui_test.go`。
- 测试须能在无显示器环境运行（CI 在 Linux 上通过 `xvfb-run` 执行），不要依赖真实窗口或人工操作。
- 像素级回归（居中、间距、重绘时机）优先断言布局数值，可参考 `progress_gap_test.go`、`entry_align_test.go`。

## 提交与版本约定

- 面向使用者的变化写入 `CHANGELOG.md` 的 `[Unreleased]` 段落，发布时再整理为版本小节。
- 版本号遵循语义化版本（`vMAJOR.MINOR.PATCH`），发布时在对应提交打 tag。
- 提交信息建议使用 `feat:`、`fix:`、`docs:`、`refactor:`、`chore:`、`test:` 前缀。
- **默认只提交到本地仓库，不自动推送或打 tag**；需要推送、发布时由维护者明确发起。
- 提交前确认 `go build ./...`、`go vet ./...`、`go test ./... -count=1` 全部通过。

## 问题反馈与 Pull Request

- 缺陷与功能建议请使用仓库的 Issue 模板；缺陷尽量附最小复现代码、版本与操作系统。
- PR 请说明改动目的、影响的组件与验证方式（命令与结果）；涉及界面变化的附改动前后截图。
- 提交贡献即表示同意以 [MIT License](LICENSE) 授权你的改动；如引入第三方代码或资源，请同步更新 [NOTICE.md](NOTICE.md)。
