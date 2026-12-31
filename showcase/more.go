package showcase

import (
	"fmt"

	"fyne.io/fyne/v2"

	fyneui "github.com/myoldhome/fyne-ui-kit"
)

// OpenDemoMentions 在演示输入框中填入「请 @」并打开提及候选弹层。
func (a *App) OpenDemoMentions() {
	if a.mentionsDemo == nil {
		return
	}
	a.mentionsDemo.SetValue("请 @")
	a.mentionsDemo.Open()
}

// CheckDemoTransfer 勾选源列表中的两项，展示启用状态的移动按钮与选中行。
func (a *App) CheckDemoTransfer() {
	if a.transferDemo == nil {
		return
	}
	a.transferDemo.CheckKeys("picking", "eam")
}

// buildMore 是「协作与展示」组件页：Rate / Mentions / Transfer / Watermark / QRCode。
func buildMore(a *App) fyne.CanvasObject {
	rate := fyneui.NewRate(fyneui.RateConfig{
		Value: 4, AllowHalf: true, AllowClear: true,
		OnChanged: func(v float64) {},
	})
	half := fyneui.NewRate(fyneui.RateConfig{Value: 3.5, AllowHalf: true, Disabled: true})
	plain := fyneui.NewRate(fyneui.RateConfig{Value: 4})
	a.rateDemo = rate
	rateBox := fyneui.Col(10,
		fyneui.Row(14, rate, fyneui.Text("可点击 / 半星 / 再次点击清零", fyneui.TextSecondary)),
		fyneui.Row(14, half, fyneui.Text("禁用态展示 3.5", fyneui.TextSecondary)),
		fyneui.Row(14, plain, fyneui.Text("默认 4 分（整星）", fyneui.TextSecondary)),
	)

	mentions := fyneui.NewMentions(fyneui.MentionsConfig{
		Placeholder: "输入 @ 提及成员，例如 @林工",
		Options: []fyneui.MentionOption{
			{Label: "林工", Value: "lin"}, {Label: "陈工", Value: "chen"},
			{Label: "王工", Value: "wang"}, {Label: "赵工", Value: "zhao"},
			{Label: "周工", Value: "zhou"},
		},
		OnChanged:   func(string) {},
		OnMentioned: func(o fyneui.MentionOption) {},
	})
	a.mentionsDemo = mentions
	mentionBox := fyneui.Col(10,
		newBoxSize(340, 0, mentions),
		fyneui.Text("输入 @ 触发候选，↑/↓ 选择，Enter 插入，Esc 关闭", fyneui.TextSecondary),
	)

	transfer := fyneui.NewTransfer(fyneui.TransferConfig{
		Searchable: true,
		Width:      300,
		// 320 高度下列表区约 236px，正好完整展示 5 条带说明的行（5×46），避免底部露出半行。
		Height:     320,
		Titles:     [2]string{"待分配事项", "已分配事项"},
		TargetKeys: []string{"mes", "smt"},
		DataSource: []fyneui.TransferItem{
			{Key: "mes", Label: "MES 工单模块", Description: "林工 · 进行中"},
			{Key: "picking", Label: "领料流程", Description: "陈工 · 进行中"},
			{Key: "smt", Label: "SMT 数据采集", Description: "王工 · 已完成"},
			{Key: "eam", Label: "EAM 设备点检", Description: "赵工 · 待启动"},
			{Key: "wms", Label: "仓储条码改造", Description: "周工 · 有风险"},
			{Key: "trace", Label: "质量追溯", Description: "林工 · 进行中"},
			{Key: "erp", Label: "ERP 接口对账", Description: "陈工 · 已完成"},
		},
		OnChanged: func(keys []string) {},
	})
	a.transferDemo = transfer
	transferBox := fyneui.Col(10,
		transfer,
		fyneui.Text("勾选左侧条目后点击 → 移入右侧，或勾选右侧条目点击 ← 移回；支持搜索与表头全选", fyneui.TextSecondary),
	)

	weekly := fyneui.NewCard(fyneui.CardConfig{
		Title: "MES 二期实施 · 周报",
		Extra: "2026-12-30",
		Content: fyneui.Col(8,
			fyneui.Text("本周完成工单模块联调与领料流程评审，工单模块进度 72%。", fyneui.TextDefault),
			fyneui.Text("下周计划：质量追溯试运行、EAM 设备点检上线与仓储条码改造复测。", fyneui.TextSecondary),
			fyneui.Row(8,
				fyneui.NewTag(fyneui.TagConfig{Text: "进行中", Preset: fyneui.PresetBlue}),
				fyneui.NewTag(fyneui.TagConfig{Text: "内部资料", Preset: fyneui.PresetGray}),
			),
		),
	})
	watermark := fyneui.NewWatermark(fyneui.WatermarkConfig{
		Text:    "奥利普奇智 · 内部资料",
		Content: weekly,
	})
	a.watermarkDemo = watermark

	qr := fyneui.NewQRCode(fyneui.QRCodeConfig{
		Text:  "https://github.com/myoldhome/fyne-ui-kit",
		Size:  132,
		Level: "M",
	})
	a.qrDemo = qr
	qrBox := fyneui.Row(20,
		qr,
		fyneui.Col(8,
			fyneui.Text("扫码访问 fyne-ui-kit 仓库", fyneui.TextDefault),
			fyneui.Text("本地生成，支持 L / M / Q / H 容错级别与前景 / 背景色覆盖。", fyneui.TextSecondary),
			fyneui.Text(fmt.Sprintf("当前尺寸 %.0f px · 内容可随时通过 SetText 更新", qr.MinSize().Width), fyneui.TextSecondary),
		),
	)

	return pageFrame("协作与展示", "评分 Rate、提及 Mentions、穿梭框 Transfer、水印 Watermark 与二维码 QRCode：延续 Reims 令牌与 4px 栅格。",
		fyneui.Grid(2, 16,
			section("评分 Rate", "半星 / 禁用 / 清除", rateBox),
			section("提及 Mentions", "@ 触发候选", mentionBox),
		),
		section("穿梭框 Transfer", "搜索 / 全选 / 移动", transferBox),
		section("水印 Watermark", "旋转平铺低透明度文字", newBoxSize(0, 150, watermark)),
		section("二维码 QRCode", "本地生成 · 容错级别", qrBox),
	)
}
