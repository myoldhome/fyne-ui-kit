# 主题与字体

`theme` 子包（`github.com/myoldhome/fyne-ui-kit/theme`）实现 Fyne 的 `fyne.Theme`：把语义色、字号与密度映射到 Reims 令牌，并提供内嵌中文字体。完整 `Token` 字段与主题包 API 见 [API 参考 · 主题包 API](API.md#主题包-api)。

> 返回 [README](../README.md) · 使用指南见 [使用指南](GUIDE.md) · 组件索引见 [组件总表](COMPONENTS.md)

## 接入与明暗切换

主题子包导入为 `uikit "github.com/myoldhome/fyne-ui-kit/theme"`，Fyne 主题包导入为 `fyneTheme "fyne.io/fyne/v2/theme"`。

```go
a.Settings().SetTheme(uikit.New())   // 跟随系统主题变体
a.Settings().SetTheme(uikit.Light()) // 强制浅色
a.Settings().SetTheme(uikit.Dark())  // 强制深色
```

运行时切换（Showcase 中的做法）：

```go
a.Settings().SetTheme(uikit.Forced(fyneTheme.VariantDark))
a.Settings().SetTheme(uikit.Forced(fyneTheme.VariantLight))
```

自定义控件取色：

```go
p := uikit.TokenFor(fyne.CurrentApp().Settings().ThemeVariant())
p.Accent // 系统蓝
```

### 令牌摘要

| 语义 | 浅色 | 深色 |
| --- | --- | --- |
| 系统蓝 Accent | `#007aff` | `#0a84ff` |
| 画布 Canvas | `#ffffff` | `#1d1e24` |
| 侧栏 Sidebar | `#f0f4fa` | `#17181d` |
| 壳层 Chrome（标题栏/状态栏） | `#eef2f8` | `#18191e` |
| 分区 Surface1（看板列体/表格卡底） | `#f7f8fa` | `#23242b` |
| 卡片 Card | `#ffffff` | `#2a2b34` |
| 弹层 MenuBg | `#ffffff` | `#2a2b32` |
| 分段滑块 SegThumb | `#ffffff` | `#555760` |
| 正文 Text | `#1d1d1f` | `#f5f5f7` |
| 次要文字 Text2 | `#424247` | `#c2c2ca` |
| 占位 Text3 | `#6e6e73` | `#92929c` |
| 成功 / 警告 / 错误 | `#28cd41` / `#ff9f0a` / `#ff3b30` | `#30d158` / `#ffd60a` / `#ff453a` |
| 成功 / 警告 / 错误浅底文字 | `#147426` / `#965600` / `#d70015` | `#30d158` / `#ffd60a` / `#ff8b83` |
| 实心危险底 ErrorSolid（白字） | `#d70015` | `#d70015` |
| 间距 | 4 / 8 / 12 / 16 / 20 / 24 / 32 | 同左 |
| 圆角 | 6 / 8 / 12 / 16 | 同左 |
| 字号 | 11 / 12 / 13 / 14 / 15 / 16 / 18 / 20 / 24 | 同左 |
| 控件高 | 28 / 32 / 40 | 同左 |
| 表格 | 行 34 / 表头 32 | 同左 |
| 壳层 | 侧栏 224 / 标题栏 40 / 状态栏 28 | 同左 |

## 字体说明

Fyne v2 只解析单字体文件（TTF/OTF），不解析 TTC 字体集合。为了让开箱即用且跨平台一致，本库在 `theme/assets/` 内嵌了 **Noto Sans SC 子集**，由 `theme/fonts.go` 通过 `//go:embed` 编译进二进制：

- `NotoSansSC-Regular.ttf`（wght 400，约 2.4MB）与 `NotoSansSC-SemiBold.ttf`（wght 600 用于加粗标题/主按钮，约 2.4MB）。
- 子集由系统 `NotoSansSC-VF.ttf` 实例化并按 GB2312 汉字 + ASCII + 常用标点裁剪，覆盖常规中英文界面文案。
- 许可为 **SIL Open Font License 1.1**，许可证全文见 `theme/assets/OFL.txt`。
- 覆盖方式：设置环境变量 `REIMS_FONT`（常规）与 `REIMS_FONT_BOLD`（粗体）指向任意合法单文件 TTF/OTF 即可替换内嵌字体（例如需要 GBK 生僻字时）。
- `theme.FontStatus()` 返回当前生效的字体状态描述（内嵌子集或外部字体路径），可用于「关于」页。
- 斜体、等宽与符号样式始终使用 Fyne 默认字体（拉丁字符覆盖完整）。
