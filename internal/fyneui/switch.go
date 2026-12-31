package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// SwitchConfig 是开关配置。
type SwitchConfig struct {
	Checked   bool
	Disabled  bool
	OnChanged func(bool)
}

// Switch 是自绘的开关（对应 Ant Design Switch）。
type Switch struct {
	widget.BaseWidget
	cfg    SwitchConfig
	hover  bool
	render *switchRenderer
}

var (
	_ fyne.Tappable      = (*Switch)(nil)
	_ desktop.Hoverable  = (*Switch)(nil)
	_ desktop.Cursorable = (*Switch)(nil)
)

// NewSwitch 创建开关。
func NewSwitch(cfg SwitchConfig) *Switch {
	s := &Switch{cfg: cfg}
	s.ExtendBaseWidget(s)
	return s
}

// Checked 返回是否开启。
func (s *Switch) Checked() bool { return s.cfg.Checked }

// SetChecked 设置开关状态（不触发回调）。
func (s *Switch) SetChecked(v bool) {
	s.cfg.Checked = v
	s.Refresh()
}

// SetDisabled 切换禁用态。
func (s *Switch) SetDisabled(v bool) {
	s.cfg.Disabled = v
	s.Refresh()
}

func (s *Switch) Tapped(*fyne.PointEvent) {
	if s.cfg.Disabled {
		return
	}
	s.cfg.Checked = !s.cfg.Checked
	s.Refresh()
	if s.cfg.OnChanged != nil {
		s.cfg.OnChanged(s.cfg.Checked)
	}
}

func (s *Switch) MouseIn(*desktop.MouseEvent)    { s.hover = true; s.Refresh() }
func (s *Switch) MouseMoved(*desktop.MouseEvent) {}
func (s *Switch) MouseOut()                      { s.hover = false; s.Refresh() }
func (s *Switch) Cursor() desktop.Cursor {
	if s.cfg.Disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (s *Switch) CreateRenderer() fyne.WidgetRenderer {
	if s.render == nil {
		r := &switchRenderer{owner: s}
		r.track = newRoundRect(color.Transparent, color.Transparent, 0, 10)
		r.knob = newRoundRect(color.White, color.Transparent, 0, 8)
		s.render = r
		s.apply()
	}
	return s.render
}

func (s *Switch) apply() {
	r := s.render
	if r == nil {
		return
	}
	p := paletteOfWidget(s)
	track := p.BorderStrong
	if s.cfg.Checked {
		track = p.Accent
		if s.hover {
			track = p.AccentHover
		}
	} else if s.hover {
		track = p.Text3
	}
	if s.cfg.Disabled {
		track = withAlpha(track, 0.35)
	}
	r.track.FillColor = track
	r.track.CornerRadius = 10
	r.knob.FillColor = p.Knob
	if s.cfg.Disabled {
		r.knob.FillColor = withAlpha(p.Knob, 0.7)
	}
	r.track.Refresh()
	r.knob.Refresh()
}

type switchRenderer struct {
	owner *Switch
	track *canvas.Rectangle
	knob  *canvas.Rectangle
}

const (
	switchW float32 = 36
	switchH float32 = 20
	knobSz  float32 = 16
)

func (r *switchRenderer) Layout(size fyne.Size) {
	r.track.Resize(fyne.NewSize(switchW, switchH))
	r.track.Move(fyne.NewPos(0, (size.Height-switchH)/2))
	x := float32(2)
	if r.owner.cfg.Checked {
		x = switchW - knobSz - 2
	}
	r.knob.Resize(fyne.NewSize(knobSz, knobSz))
	r.knob.Move(fyne.NewPos(x, (size.Height-knobSz)/2))
}

func (r *switchRenderer) MinSize() fyne.Size { return fyne.NewSize(switchW, switchH) }

func (r *switchRenderer) Refresh() {
	r.owner.apply()
	// 开关圆点位置由 Checked 决定，状态切换后必须重新布局才能滑到右侧/左侧。
	r.Layout(r.owner.Size())
	r.track.Refresh()
	r.knob.Refresh()
}

func (r *switchRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.knob}
}

func (r *switchRenderer) Destroy() {}
