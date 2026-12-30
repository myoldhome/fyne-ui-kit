package fyneui

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	uikit "gitee.com/oldhome/fyne-ui-kit/theme"
)

// UploadStatus 是上传文件的状态。
type UploadStatus int

const (
	UploadPending UploadStatus = iota
	UploadUploading
	UploadDone
	UploadError
)

// UploadFile 是一个上传文件项。
type UploadFile struct {
	Name    string
	Size    int64 // 字节数
	Status  UploadStatus
	Percent int    // 0-100，仅上传中有效
	Error   string // 失败原因
}

// UploadConfig 是上传组件配置（对应 Ant Design Upload）。
type UploadConfig struct {
	Files     []UploadFile
	Accept    string // 扩展名，逗号分隔，如 ".pdf,.docx,.png"；空为不限
	Multiple  bool
	MaxCount  int    // >0 时限制文件数量
	MaxSizeMB int    // >0 时单文件大小上限（MB）
	Hint      string // 拖拽区副标题
	OnChanged func(files []UploadFile)
}

// Upload 是点击选择 / 拖拽上传区域与文件列表（对应 Ant Design Upload）。
type Upload struct {
	widget.BaseWidget
	cfg    UploadConfig
	files  []UploadFile
	render *uploadRenderer
}

// NewUpload 创建上传组件。
func NewUpload(cfg UploadConfig) *Upload {
	u := &Upload{cfg: cfg}
	u.files = append([]UploadFile(nil), cfg.Files...)
	u.ExtendBaseWidget(u)
	return u
}

// Files 返回当前文件列表副本。
func (u *Upload) Files() []UploadFile {
	out := make([]UploadFile, len(u.files))
	copy(out, u.files)
	return out
}

// SetFiles 替换文件列表并刷新。
func (u *Upload) SetFiles(files []UploadFile) {
	u.files = append([]UploadFile(nil), files...)
	u.refreshViews()
}

// AddFile 添加文件；超过 MaxCount 时返回 false，超过 MaxSizeMB 则标记为失败项。
func (u *Upload) AddFile(name string, size int64) bool {
	if u.cfg.MaxCount > 0 && len(u.files) >= u.cfg.MaxCount {
		return false
	}
	file := UploadFile{Name: name, Size: size, Status: UploadDone, Percent: 100}
	if u.cfg.MaxSizeMB > 0 && size > int64(u.cfg.MaxSizeMB)<<20 {
		file.Status = UploadError
		file.Percent = 0
		file.Error = fmt.Sprintf("超过 %dMB 限制", u.cfg.MaxSizeMB)
	}
	u.files = append(u.files, file)
	u.refreshViews()
	u.emitChanged()
	return true
}

// SetProgress 更新某个文件的上传进度。
func (u *Upload) SetProgress(index int, percent int) {
	if index < 0 || index >= len(u.files) {
		return
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	f := &u.files[index]
	f.Percent = percent
	if percent >= 100 {
		f.Status = UploadDone
	} else {
		f.Status = UploadUploading
	}
	u.refreshViews()
}

// Remove 移除指定文件并触发 OnChanged。
func (u *Upload) Remove(index int) {
	if index < 0 || index >= len(u.files) {
		return
	}
	u.files = append(u.files[:index:index], u.files[index+1:]...)
	u.refreshViews()
	u.emitChanged()
}

// Clear 清空文件列表并触发 OnChanged。
func (u *Upload) Clear() {
	if len(u.files) == 0 {
		return
	}
	u.files = nil
	u.refreshViews()
	u.emitChanged()
}

func (u *Upload) emitChanged() {
	if u.cfg.OnChanged != nil {
		u.cfg.OnChanged(u.Files())
	}
}

func (u *Upload) refreshViews() {
	if u.render != nil {
		u.render.rebuildRows()
		u.render.Layout(u.Size())
	}
	u.Refresh()
}

func (u *Upload) openFilePicker() {
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	type windowLister interface {
		AllWindows() []fyne.Window
	}
	wl, ok := app.Driver().(windowLister)
	if !ok {
		return
	}
	wins := wl.AllWindows()
	if len(wins) == 0 {
		return
	}
	var chosen fyne.URIReadCloser
	fd := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
		if err != nil || rc == nil {
			return
		}
		chosen = rc
		defer chosen.Close()
		u.AddFile(chosen.URI().Name(), 0)
	}, wins[0])
	if exts := parseExtensions(u.cfg.Accept); len(exts) > 0 {
		fd.SetFilter(storage.NewExtensionFileFilter(exts))
	}
	fd.Resize(fyne.NewSize(680, 440))
	fd.Show()
}

func parseExtensions(accept string) []string {
	var out []string
	for _, part := range strings.Split(accept, ",") {
		ext := strings.TrimSpace(part)
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		out = append(out, ext)
	}
	return out
}

func formatFileSize(n int64) string {
	if n <= 0 {
		return ""
	}
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)
	switch {
	case n >= gb:
		return fmt.Sprintf("%.1f GB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%.1f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.1f KB", float64(n)/float64(kb))
	}
	return fmt.Sprintf("%d B", n)
}

func ellipsize(s string, fontSize float32, bold bool, maxW float32) string {
	if maxW <= 0 || measure(s, fontSize, bold).Width <= maxW {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && measure(string(r)+"…", fontSize, bold).Width > maxW {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

type uploadRenderer struct {
	owner    *Upload
	dropzone *uploadDropzone
	rows     []*uploadRow
	objects  []fyne.CanvasObject
}

func (u *Upload) CreateRenderer() fyne.WidgetRenderer {
	if u.render == nil {
		r := &uploadRenderer{owner: u}
		r.dropzone = newUploadDropzone(u.cfg.Hint, u.openFilePicker)
		r.rebuildRows()
		u.render = r
	}
	return u.render
}

func (r *uploadRenderer) rebuildRows() {
	u := r.owner
	r.rows = nil
	r.objects = []fyne.CanvasObject{r.dropzone}
	for i := range u.files {
		idx := i
		row := newUploadRow(u.files[i], func() { u.Remove(idx) })
		r.rows = append(r.rows, row)
		r.objects = append(r.objects, row)
	}
}

func (r *uploadRenderer) Layout(size fyne.Size) {
	w := size.Width
	if w <= 0 {
		w = 520
	}
	y := float32(0)
	r.dropzone.Resize(fyne.NewSize(w, 112))
	r.dropzone.Move(fyne.NewPos(0, y))
	y += 112
	if len(r.rows) > 0 {
		y += 8
	}
	for _, row := range r.rows {
		row.Resize(fyne.NewSize(w, 44))
		row.Move(fyne.NewPos(0, y))
		y += 44 + 8
	}
}

func (r *uploadRenderer) MinSize() fyne.Size {
	h := float32(112)
	if len(r.rows) > 0 {
		h += 8 + float32(len(r.rows))*52
	}
	return fyne.NewSize(520, h)
}

func (r *uploadRenderer) Refresh() {
	r.dropzone.Refresh()
	for _, row := range r.rows {
		row.Refresh()
	}
}

func (r *uploadRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *uploadRenderer) Destroy()                     {}

type uploadDropzone struct {
	widget.BaseWidget
	hint     string
	onTap    func()
	hover    bool
	bg       *canvas.Rectangle
	icon     *canvas.Image
	title    *canvas.Text
	hintText *canvas.Text
}

var (
	_ fyne.Tappable      = (*uploadDropzone)(nil)
	_ desktop.Hoverable  = (*uploadDropzone)(nil)
	_ desktop.Cursorable = (*uploadDropzone)(nil)
)

func newUploadDropzone(hint string, onTap func()) *uploadDropzone {
	if hint == "" {
		hint = "支持单个或批量选择文件上传"
	}
	d := &uploadDropzone{hint: hint, onTap: onTap}
	d.ExtendBaseWidget(d)
	return d
}

func (d *uploadDropzone) CreateRenderer() fyne.WidgetRenderer {
	d.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusLG)
	d.icon = canvas.NewImageFromResource(nil)
	d.icon.FillMode = canvas.ImageFillContain
	d.title = textObj("点击选择文件上传", uikit.FS13, color.Black, false)
	d.hintText = textObj(d.hint, uikit.FS12, color.Black, false)
	d.sync()
	return &uploadDropzoneRenderer{owner: d}
}

func (d *uploadDropzone) sync() {
	if d.bg == nil || d.icon == nil {
		return
	}
	p := paletteOfWidget(d)
	if d.hover {
		d.bg.FillColor = p.AccentSoft
		d.bg.StrokeColor = p.Accent
	} else {
		d.bg.FillColor = p.Surface1
		d.bg.StrokeColor = p.Border
	}
	d.bg.Refresh()
	d.icon.Resource = IconResource(IconUpload, p.Accent)
	d.icon.Refresh()
	d.title.Color = p.Text
	d.title.Refresh()
	d.hintText.Color = p.Text3
	d.hintText.Refresh()
}

func (d *uploadDropzone) Refresh() {
	d.sync()
}

func (d *uploadDropzone) Tapped(*fyne.PointEvent) {
	if d.onTap != nil {
		d.onTap()
	}
}
func (d *uploadDropzone) MouseIn(*desktop.MouseEvent) {
	d.hover = true
	d.Refresh()
}
func (d *uploadDropzone) MouseMoved(*desktop.MouseEvent) {}
func (d *uploadDropzone) MouseOut() {
	d.hover = false
	d.Refresh()
}
func (d *uploadDropzone) Cursor() desktop.Cursor { return desktop.PointerCursor }

type uploadDropzoneRenderer struct{ owner *uploadDropzone }

func (r *uploadDropzoneRenderer) Layout(size fyne.Size) {
	d := r.owner
	d.bg.Resize(size)
	d.bg.Move(fyne.NewPos(0, 0))
	cx := size.Width / 2
	d.icon.Resize(fyne.NewSize(24, 24))
	d.icon.Move(fyne.NewPos(cx-12, 22))
	tw := d.title.MinSize().Width
	th := measure(d.title.Text, uikit.FS13, false).Height
	d.title.Resize(fyne.NewSize(tw+2, th))
	d.title.Move(fyne.NewPos(cx-tw/2, 54))
	hw := d.hintText.MinSize().Width
	hh := measure(d.hintText.Text, uikit.FS12, false).Height
	d.hintText.Resize(fyne.NewSize(hw+2, hh))
	d.hintText.Move(fyne.NewPos(cx-hw/2, 76))
}

func (r *uploadDropzoneRenderer) MinSize() fyne.Size { return fyne.NewSize(520, 112) }
func (r *uploadDropzoneRenderer) Refresh() {
	r.owner.sync()
	r.Layout(r.owner.Size())
}
func (r *uploadDropzoneRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	return []fyne.CanvasObject{o.bg, o.icon, o.title, o.hintText}
}
func (r *uploadDropzoneRenderer) Destroy() {}

type uploadRow struct {
	widget.BaseWidget
	file     UploadFile
	onRemove func()
	bg       *canvas.Rectangle
	icon     *canvas.Image
	name     *canvas.Text
	size     *canvas.Text
	status   *canvas.Text
	remove   *tapIcon
	track    *canvas.Rectangle
	fill     *canvas.Rectangle
	render   *uploadRowRenderer
}

func newUploadRow(f UploadFile, onRemove func()) *uploadRow {
	row := &uploadRow{file: f, onRemove: onRemove}
	if onRemove != nil {
		row.remove = newTapIconName(IconX, 12, onRemove)
	}
	row.ExtendBaseWidget(row)
	return row
}

func (row *uploadRow) CreateRenderer() fyne.WidgetRenderer {
	row.bg = newRoundRect(color.Transparent, color.Transparent, 1, uikit.RadiusMD)
	row.icon = canvas.NewImageFromResource(nil)
	row.icon.FillMode = canvas.ImageFillContain
	row.name = textObj(row.file.Name, uikit.FS13, color.Black, false)
	row.size = textObj(formatFileSize(row.file.Size), uikit.FS12, color.Black, false)
	row.size.Alignment = fyne.TextAlignTrailing
	row.status = textObj(uploadStatusText(row.file), uikit.FS12, color.Black, false)
	row.status.Alignment = fyne.TextAlignTrailing
	if row.file.Status == UploadUploading || (row.file.Percent > 0 && row.file.Percent < 100) {
		row.track = newRoundRect(color.Transparent, color.Transparent, 0, 1.5)
		row.fill = newRoundRect(color.Transparent, color.Transparent, 0, 1.5)
	}
	row.sync()
	row.render = &uploadRowRenderer{owner: row}
	return row.render
}

func uploadStatusText(f UploadFile) string {
	switch f.Status {
	case UploadUploading:
		return fmt.Sprintf("上传中 %d%%", f.Percent)
	case UploadDone:
		return "已完成"
	case UploadError:
		if f.Error != "" {
			return f.Error
		}
		return "上传失败"
	}
	return "等待上传"
}

func (row *uploadRow) sync() {
	p := paletteOfWidget(row)
	row.bg.FillColor = p.Card
	row.bg.StrokeColor = p.Border
	row.bg.StrokeWidth = 1
	row.bg.Refresh()
	row.icon.Resource = IconResource(IconFileText, p.Text2)
	row.icon.Refresh()
	row.name.Color = p.Text
	row.name.Refresh()
	row.size.Color = p.Text3
	row.size.Refresh()
	col := p.Text3
	switch row.file.Status {
	case UploadUploading:
		col = p.Accent
	case UploadDone:
		col = p.Success
	case UploadError:
		col = p.Error
	}
	row.status.Color = col
	row.status.Refresh()
	row.status.Text = uploadStatusText(row.file)
	if row.track != nil && row.fill != nil {
		row.track.FillColor = p.Track
		row.track.Refresh()
		row.fill.FillColor = p.Accent
		row.fill.Refresh()
	}
	if row.remove != nil {
		row.remove.Refresh()
	}
}

func (row *uploadRow) Refresh() {
	if row.bg == nil {
		return
	}
	row.sync()
	if row.render != nil {
		row.render.Layout(row.Size())
	}
}

type uploadRowRenderer struct{ owner *uploadRow }

func (r *uploadRowRenderer) Layout(size fyne.Size) {
	row := r.owner
	row.bg.Resize(size)
	row.bg.Move(fyne.NewPos(0, 0))
	const pad float32 = 12
	row.icon.Resize(fyne.NewSize(18, 18))
	row.icon.Move(fyne.NewPos(pad, (size.Height-18)/2))
	th := measure("中", uikit.FS13, false).Height
	sh := measure("中", uikit.FS12, false).Height
	removeW := float32(0)
	if row.remove != nil {
		ms := row.remove.MinSize()
		removeW = ms.Width
		row.remove.Resize(ms)
		row.remove.Move(fyne.NewPos(size.Width-pad-ms.Width+4, (size.Height-ms.Height)/2))
	}
	statusW := float32(0)
	st := row.status.Text
	if st != "" {
		statusW = measure(st, uikit.FS12, false).Width + 2
		row.status.Resize(fyne.NewSize(statusW, sh))
		row.status.Move(fyne.NewPos(size.Width-pad-removeW-statusW, (size.Height-sh)/2))
	}
	szW := float32(0)
	sz := row.size.Text
	if sz != "" {
		szW = measure(sz, uikit.FS12, false).Width + 2
		row.size.Resize(fyne.NewSize(szW, sh))
		row.size.Move(fyne.NewPos(size.Width-pad-removeW-statusW-10-szW, (size.Height-sh)/2))
	}
	nameX := pad + 18 + 10
	nameW := size.Width - nameX - pad - removeW - statusW - 10
	if szW > 0 {
		nameW -= szW + 10
	}
	if nameW < 40 {
		nameW = 40
	}
	row.name.Text = ellipsize(row.file.Name, uikit.FS13, false, nameW)
	row.name.Resize(fyne.NewSize(nameW, th))
	row.name.Move(fyne.NewPos(nameX, (size.Height-th)/2))
	if row.track != nil && row.fill != nil {
		barX := nameX
		barW := size.Width - barX - pad
		row.track.Resize(fyne.NewSize(barW, 3))
		row.track.Move(fyne.NewPos(barX, size.Height-5))
		pct := float32(row.file.Percent) / 100
		if pct < 0 {
			pct = 0
		}
		if pct > 1 {
			pct = 1
		}
		row.fill.Resize(fyne.NewSize(barW*pct, 3))
		row.fill.Move(fyne.NewPos(barX, size.Height-5))
	}
}

func (r *uploadRowRenderer) MinSize() fyne.Size { return fyne.NewSize(520, 44) }
func (r *uploadRowRenderer) Refresh() {
	r.owner.Refresh()
	r.Layout(r.owner.Size())
}
func (r *uploadRowRenderer) Objects() []fyne.CanvasObject {
	o := r.owner
	objs := []fyne.CanvasObject{o.bg, o.icon, o.name, o.size, o.status}
	if o.remove != nil {
		objs = append(objs, o.remove)
	}
	if o.track != nil {
		objs = append(objs, o.track, o.fill)
	}
	return objs
}
func (r *uploadRowRenderer) Destroy() {}
