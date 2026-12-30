package fyneui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// AlertConfig 是警告提示配置。
type AlertConfig struct {
	Type        Status
	Title       string
	Description string
	Closable    bool
	OnClose     func()
}

// Alert 是页内提示条（对应 Reims 的 .notice / Ant Design Alert）。
type Alert struct {
	widget.BaseWidget
	cfg    AlertConfig
	closed bool
	render *alertRenderer
}

// NewAlert 创建提示条。
func NewAlert(cfg AlertConfig) *Alert {
	a := &Alert{cfg: cfg}
	a.ExtendBaseWidget(a)
	return a
}

func (a *Alert) CreateRenderer() fyne.WidgetRenderer {
	if a.render == nil {
		r := &alertRenderer{owner: a}
		r.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
		r.icon = canvas.NewImageFromResource(nil)
		r.icon.FillMode = canvas.ImageFillContain
		r.title = textObj(a.cfg.Title, uikit.FS13, color.Black, false)
		r.title.TextStyle = fyne.TextStyle{Bold: true}
		r.desc = textObj(a.cfg.Description, uikit.FS13, color.Black, false)
		if a.cfg.Description == "" {
			r.desc.Hide()
		}
		if a.cfg.Closable {
			r.close = newTapIconName(IconX, 12, func() {
				a.closed = true
				a.Hide()
				if a.cfg.OnClose != nil {
					a.cfg.OnClose()
				}
			})
		}
		a.render = r
		a.apply()
	}
	return a.render
}

func alertIconName(s Status) IconName {
	switch s {
	case StatusSuccess:
		return IconCheckCircle
	case StatusWarning, StatusError:
		return IconAlert
	}
	return IconInfo
}

func alertStyle(p uikit.Token, s Status) (bg, border, iconCol, titleCol color.Color) {
	switch s {
	case StatusSuccess:
		return p.SuccessSoft, color.Transparent, p.Success, p.SuccessText
	case StatusWarning:
		return p.WarningSoft, p.NoticeBorder, p.WarningText, p.WarningText
	case StatusError:
		return p.ErrorSoft, p.ErrorBorder, p.ErrorText, p.ErrorText
	}
	return p.AccentSoft, color.Transparent, p.AccentSoftText, p.Text
}

func (a *Alert) apply() {
	r := a.render
	if r == nil {
		return
	}
	p := paletteOfWidget(a)
	bg, border, iconCol, titleCol := alertStyle(p, a.cfg.Type)
	r.bg.FillColor = bg
	r.bg.StrokeColor = border
	if border == color.Transparent || isTransparent(border) {
		r.bg.StrokeWidth = 0
	} else {
		r.bg.StrokeWidth = 1
	}
	r.bg.CornerRadius = uikit.RadiusLG
	r.bg.Refresh()
	r.icon.Resource = IconResource(alertIconName(a.cfg.Type), iconCol)
	r.icon.Refresh()
	r.title.Text = a.cfg.Title
	r.title.Color = titleCol
	r.title.Refresh()
	r.desc.Text = a.cfg.Description
	r.desc.Color = p.Text2
	r.desc.Refresh()
	if r.close != nil {
		r.close.Refresh()
	}
}

func isTransparent(c color.Color) bool {
	_, _, _, a := c.RGBA()
	return a == 0
}

type alertRenderer struct {
	owner *Alert
	bg    *canvas.Rectangle
	icon  *canvas.Image
	title *canvas.Text
	desc  *canvas.Text
	close *tapIcon
}

const (
	alertPadX float32 = 14
	alertPadY float32 = 10
)

func (r *alertRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.bg.Move(fyne.NewPos(0, 0))
	const iconSize float32 = 16
	r.icon.Resize(fyne.NewSize(iconSize, iconSize))
	r.icon.Move(fyne.NewPos(alertPadX, alertPadY+2))
	tx := alertPadX + iconSize + 10
	tw := size.Width - tx - alertPadX
	if r.close != nil {
		r.close.Resize(fyne.NewSize(24, 24))
		r.close.Move(fyne.NewPos(size.Width-24-alertPadX+4, alertPadY-2))
		tw -= 26
	}
	titleH := measure(r.owner.cfg.Title, uikit.FS13, true).Height
	r.title.Resize(fyne.NewSize(tw, titleH))
	r.title.Move(fyne.NewPos(tx, alertPadY-1))
	if r.desc.Visible() {
		descH := measure(r.owner.cfg.Description, uikit.FS13, false).Height
		r.desc.Resize(fyne.NewSize(tw, descH))
		r.desc.Move(fyne.NewPos(tx, alertPadY-1+titleH+1))
	}
}

func (r *alertRenderer) MinSize() fyne.Size {
	cfg := r.owner.cfg
	w := measure(cfg.Title, uikit.FS13, true).Width
	if d := cfg.Description; d != "" {
		if dw := measure(d, uikit.FS13, false).Width; dw > w {
			w = dw
		}
	}
	w += alertPadX*2 + 16 + 10 + 8
	if r.close != nil {
		w += 26
	}
	h := alertPadY*2 + measure(cfg.Title, uikit.FS13, true).Height
	if cfg.Description != "" {
		h += measure(cfg.Description, uikit.FS13, false).Height + 2
	}
	return fyne.NewSize(w, h)
}

func (r *alertRenderer) Refresh() {
	r.owner.apply()
	if r.owner.closed {
		return
	}
	r.Layout(r.owner.Size())
	r.bg.Refresh()
	r.icon.Refresh()
	r.title.Refresh()
	r.desc.Refresh()
}

func (r *alertRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.bg, r.icon, r.title, r.desc}
	if r.close != nil {
		objs = append(objs, r.close)
	}
	return objs
}

func (r *alertRenderer) Destroy() {}
