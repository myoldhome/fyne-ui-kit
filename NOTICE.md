# NOTICE

本组件库在设计与实现中引用了以下第三方项目与资产，特此说明归属与许可。

## 设计令牌与视觉语言

- **Reims-Go** — <https://github.com/Nwflower/Reims-Go>
- **reims-ui-kit** — 由本项目作者维护的 Reims 风格 Web 组件库（`gitee.com/oldhome/reims-ui-kit`）

`theme/tokens.go` 中的颜色、间距、圆角、字号、控件高度、表格行高与壳层尺寸，均取自 `reims-ui-kit/styles/reims-tokens.css` 的浅色 / 深色令牌。本库是面向 Go + Fyne 桌面的独立实现，不包含上述项目的源代码。

## Fyne

- **Fyne** v2.8.5 — <https://fyne.io/> / <https://github.com/fyne-io/fyne>
- 许可：**BSD 3-Clause License**（Copyright (C) 2018 Fyne.io developers）

本库通过 `fyne.io/fyne/v2` 使用 Fyne 的窗口、画布、控件、测试驱动与主题接口，并按 BSD 3-Clause 的要求保留其版权声明与许可声明。使用方在分发二进制时请一并遵守 Fyne 及其传递依赖（GLFW、go-gl、go-text/typesetting 等，见 `go.sum` 与各模块 LICENSE）的许可条款。

## 字体（内嵌）

本库在 `theme/assets/` 目录内嵌以下字体子集，并通过 `go:embed` 编译进二进制：

- `NotoSansSC-Regular.ttf` — Noto Sans SC 常规字重（wght 400）子集
- `NotoSansSC-SemiBold.ttf` — Noto Sans SC SemiBold 字重（wght 600）子集

版权：Copyright 2014-2021 Adobe (http://www.adobe.com/), with Reserved Font Name 'Source'；Copyright 2012 Google Inc. All Rights Reserved。

许可：**SIL Open Font License, Version 1.1**，许可证全文随字体一并存放于 `theme/assets/OFL.txt`。子集由系统安装的 `NotoSansSC-VF.ttf` 实例化并按 GB2312 + ASCII + 常用标点裁剪，仅用于界面文字渲染；未修改字形设计。使用方如再分发二进制，请保留 `theme/assets/OFL.txt` 中的版权与许可声明，不得单独出售字体本身。

`theme/fonts.go` 亦支持使用方通过环境变量 `REIMS_FONT`、`REIMS_FONT_BOLD` 指定外部字体文件覆盖内嵌字体，外部字体的使用与分发受其各自许可约束。

## 图标

- **Lucide** — <https://lucide.dev/>（ISC License）

`internal/fyneui/icons.go` 中的 24×24 网格、1.75 描边线性图标路径参考 Lucide 图标集（经简化后以 SVG 字符串内嵌，按需着色并缓存为 `fyne.StaticResource`）。本库未打包 Lucide 的 JavaScript 包或字体文件。其余通用图标（Spinner 等）来自 Fyne 内置资源，随 Fyne 按 BSD 3-Clause 授权。