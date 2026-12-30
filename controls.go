package fyneui

import (
	"fyne.io/fyne/v2/widget"
)

// CheckboxConfig 是多选框配置。
type CheckboxConfig struct {
	Text      string
	Checked   bool
	Disabled  bool
	OnChanged func(bool)
}

// NewCheckbox 创建多选框（复用 Fyne Check，外观由 Reims 主题统一着色）。
func NewCheckbox(cfg CheckboxConfig) *widget.Check {
	c := widget.NewCheck(cfg.Text, cfg.OnChanged)
	c.Checked = cfg.Checked
	if cfg.Disabled {
		c.Disable()
	}
	return c
}

// RadioConfig 是单选框组配置。
type RadioConfig struct {
	Options    []string
	Selected   string
	Horizontal bool
	Disabled   bool
	OnChanged  func(string)
}

// NewRadio 创建单选框组（复用 Fyne RadioGroup）。
func NewRadio(cfg RadioConfig) *widget.RadioGroup {
	r := widget.NewRadioGroup(cfg.Options, cfg.OnChanged)
	r.Selected = cfg.Selected
	r.Horizontal = cfg.Horizontal
	if cfg.Disabled {
		r.Disable()
	}
	return r
}
