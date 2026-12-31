## 改动说明

<!-- 说明这个 PR 解决了什么问题、改了什么；关联 Issue 请写 Closes #123。 -->

## 改动类型

- [ ] 缺陷修复
- [ ] 新组件 / 新能力
- [ ] 文档或示例
- [ ] 重构 / 构建 / CI

## 影响的组件

<!-- 列出涉及的组件或包，如 Table、Select、theme、cmd/preview。 -->

## 验证方式

<!-- 贴出执行的命令与结果；涉及界面变化请附改动前后截图。 -->

```powershell
go build ./...
go vet ./...
go test ./... -count=1
```

- [ ] 已通过 `go build ./...`、`go vet ./...`、`go test ./... -count=1`
- [ ] 已补充或更新对应单元测试（行为修复附回归用例）
- [ ] 已同步更新根包门面 `fyneui.go`（类型别名、常量、构造函数）
- [ ] 已更新 `docs/API.md`、`README.md` 组件总表与 `CHANGELOG.md` 的 `[Unreleased]`
- [ ] 涉及界面变化时已更新 `docs/screenshots/` 中的预览截图
- [ ] 未在本次提交中夹带无关改动或构建产物
