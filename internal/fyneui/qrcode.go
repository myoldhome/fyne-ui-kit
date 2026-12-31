package fyneui

import (
	"image"
	"image/color"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	qrcode "github.com/skip2/go-qrcode"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// QRCodeConfig 是二维码组件配置（对应 Ant Design QRCode）。
type QRCodeConfig struct {
	Text       string
	Size       float32     // 边长，默认 148
	Level      string      // 容错级别 L / M / Q / H，默认 M
	Foreground color.Color // 可选；默认取主题正文色
	Background color.Color // 可选；默认取主题画布色
}

// QRCode 是本地生成的二维码组件：支持容错级别、主题前景/背景色与动态更新。
type QRCode struct {
	widget.BaseWidget
	mu     sync.RWMutex
	cfg    QRCodeConfig
	matrix [][]bool
	errMsg string
	render *qrRenderer
}

// NewQRCode 创建二维码组件。
func NewQRCode(cfg QRCodeConfig) *QRCode {
	if cfg.Size <= 0 {
		cfg.Size = 148
	}
	cfg.Level = normalizeQRLevel(cfg.Level)
	q := &QRCode{cfg: cfg}
	q.regenerate()
	q.ExtendBaseWidget(q)
	return q
}

func qrRecovery(level string) qrcode.RecoveryLevel {
	switch level {
	case "L":
		return qrcode.Low
	case "Q":
		return qrcode.High
	case "H":
		return qrcode.Highest
	}
	return qrcode.Medium
}

func normalizeQRLevel(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "L":
		return "L"
	case "Q":
		return "Q"
	case "H":
		return "H"
	}
	return "M"
}

// Text 返回当前二维码内容。
func (q *QRCode) Text() string {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.cfg.Text
}

// SetText 更新二维码内容并重新生成；内容过长无法编码时记录错误并清空图案。
func (q *QRCode) SetText(s string) {
	q.mu.Lock()
	q.cfg.Text = s
	q.mu.Unlock()
	q.regenerate()
	q.Refresh()
}

// SetLevel 更新容错级别（L/M/Q/H）。
func (q *QRCode) SetLevel(level string) {
	q.mu.Lock()
	q.cfg.Level = normalizeQRLevel(level)
	q.mu.Unlock()
	q.regenerate()
	q.Refresh()
}

// SetSize 更新二维码边长。
func (q *QRCode) SetSize(size float32) {
	if size <= 0 {
		return
	}
	q.mu.Lock()
	q.cfg.Size = size
	q.mu.Unlock()
	q.Refresh()
}

// regenerate 根据当前配置生成模块矩阵，自动去掉库自带的白边并保留 2 模块静区。
func (q *QRCode) regenerate() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.matrix = nil
	q.errMsg = ""
	text := q.cfg.Text
	if text == "" {
		q.errMsg = "暂无内容"
		return
	}
	code, err := qrcode.New(text, qrRecovery(q.cfg.Level))
	if err != nil {
		q.errMsg = "内容过长，无法生成"
		return
	}
	bitmap := code.Bitmap()
	if len(bitmap) == 0 {
		q.errMsg = "无法生成二维码"
		return
	}
	// 去掉库默认加的四周白边（若存在），由绘制阶段统一添加 2 模块静区。
	if len(bitmap) > 8 && allFalse(bitmap[0]) && allFalse(bitmap[len(bitmap)-1]) &&
		allFalseCol(bitmap, 0) && allFalseCol(bitmap, len(bitmap[0])-1) {
		inner := make([][]bool, len(bitmap)-8)
		for i := 4; i < len(bitmap)-4; i++ {
			row := bitmap[i]
			if len(row) >= 8 {
				inner[i-4] = append([]bool(nil), row[4:len(row)-4]...)
			} else {
				inner[i-4] = append([]bool(nil), row...)
			}
		}
		bitmap = inner
	}
	q.matrix = bitmap
}

func allFalse(row []bool) bool {
	for _, v := range row {
		if v {
			return false
		}
	}
	return true
}

func allFalseCol(m [][]bool, col int) bool {
	for _, row := range m {
		if col < len(row) && row[col] {
			return false
		}
	}
	return true
}

// CreateRenderer 实现 fyne.Widget。
func (q *QRCode) CreateRenderer() fyne.WidgetRenderer {
	if q.render == nil {
		qr := &qrRenderer{owner: q, raster: canvas.NewRaster(nil)}
		qr.errText = textObj("", uikit.FS12, color.Black, false)
		qr.errText.Alignment = fyne.TextAlignCenter
		q.render = qr
		qr.Refresh()
	}
	return q.render
}

type qrRenderer struct {
	owner   *QRCode
	raster  *canvas.Raster
	errText *canvas.Text
}

func (r *qrRenderer) Layout(size fyne.Size) {
	r.raster.Resize(size)
	r.raster.Move(fyne.NewPos(0, 0))
	lh := r.errText.MinSize().Height
	r.errText.Resize(fyne.NewSize(size.Width, lh))
	r.errText.Move(fyne.NewPos(0, (size.Height-lh)/2))
}

func (r *qrRenderer) MinSize() fyne.Size {
	r.owner.mu.RLock()
	s := r.owner.cfg.Size
	r.owner.mu.RUnlock()
	return fyne.NewSize(s, s)
}

func (r *qrRenderer) Refresh() {
	o := r.owner
	p := paletteCurrent()
	o.mu.RLock()
	matrix := o.matrix
	errMsg := o.errMsg
	fg := o.cfg.Foreground
	bg := o.cfg.Background
	o.mu.RUnlock()
	if fg == nil {
		fg = p.Text
	}
	if bg == nil {
		bg = p.Canvas
	}
	fgC := color.NRGBAModel.Convert(fg).(color.NRGBA)
	fgC.A = 255
	bgC := color.NRGBAModel.Convert(bg).(color.NRGBA)
	bgC.A = 255
	const quiet = 2
	rows, cols := len(matrix), 0
	if rows > 0 {
		cols = len(matrix[0])
	}
	r.raster.Generator = func(w, h int) image.Image {
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for i := 0; i < w*h; i++ {
			img.Pix[i*4] = bgC.R
			img.Pix[i*4+1] = bgC.G
			img.Pix[i*4+2] = bgC.B
			img.Pix[i*4+3] = 255
		}
		if rows == 0 || cols == 0 || w <= 0 || h <= 0 {
			return img
		}
		total := cols + quiet*2
		if rows+quiet*2 > total {
			total = rows + quiet*2
		}
		// 保持正方形：取较小边作为模块网格边长，并水平/垂直居中。
		grid := total
		side := w
		if h < side {
			side = h
		}
		if side <= 0 {
			return img
		}
		offX := (w - side) / 2
		offY := (h - side) / 2
		for y := 0; y < side; y++ {
			my := y * grid / side
			if my < quiet || my >= quiet+rows {
				continue
			}
			row := matrix[my-quiet]
			for x := 0; x < side; x++ {
				mx := x * grid / side
				if mx < quiet || mx >= quiet+cols {
					continue
				}
				if mx-quiet < len(row) && row[mx-quiet] {
					px := offX + x
					py := offY + y
					i := (py*w + px) * 4
					img.Pix[i] = fgC.R
					img.Pix[i+1] = fgC.G
					img.Pix[i+2] = fgC.B
					img.Pix[i+3] = 255
				}
			}
		}
		return img
	}
	if errMsg != "" {
		r.errText.Text = errMsg
		r.errText.Color = p.Text3
		r.errText.Show()
	} else {
		r.errText.Hide()
	}
	r.errText.Refresh()
	r.raster.Refresh()
	r.Layout(o.Size())
}

func (r *qrRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.raster, r.errText}
}
func (r *qrRenderer) Destroy() {}
