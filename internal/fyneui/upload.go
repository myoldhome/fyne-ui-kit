package fyneui

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	uikit "github.com/myoldhome/fyne-ui-kit/theme"
)

// UploadStatus 是上传文件的状态。
type UploadStatus int

const (
	UploadPending UploadStatus = iota
	UploadUploading
	UploadDone
	UploadError
	UploadCanceled
)

// UploadFile 是一个上传文件项。
type UploadFile struct {
	Name    string
	Path    string // 本地文件绝对路径；通过系统文件选择器、拖放或 AddPath 添加时填充
	Size    int64  // 字节数
	Status  UploadStatus
	Percent int    // 0-100，仅上传中有效
	Error   string // 失败原因

	token int // 内部唯一标识，用于异步队列按 token 更新进度
}

// UploadConfig 是上传组件配置（对应 Ant Design Upload）。
type UploadConfig struct {
	Files       []UploadFile
	Accept      string // 扩展名，逗号分隔，如 ".pdf,.docx,.png"；空为不限
	Multiple    bool
	MaxCount    int    // >0 时限制文件数量
	MaxSizeMB   int    // >0 时单文件大小上限（MB）
	Hint        string // 拖拽区副标题
	Concurrency int    // UploadFunc 非空时的并发上传数，默认 3

	// UploadFunc 非空时启用异步上传队列：AddFile 后文件进入 Pending 并由队列并发调用。
	// report 可在任意 goroutine 调用以汇报进度（0-100）；返回 error 时标记失败，可 Retry。
	UploadFunc func(file UploadFile, report func(percent int)) error
	OnChanged  func(files []UploadFile)
	OnUploaded func(file UploadFile) // 单个文件上传成功回调
	OnFailed   func(file UploadFile) // 单个文件上传失败回调
}

// Upload 是点击选择 / 拖拽上传区域与文件列表（对应 Ant Design Upload）。
type Upload struct {
	widget.BaseWidget
	mu          sync.Mutex
	cfg         UploadConfig
	files       []UploadFile
	nextToken   int
	queue       []int
	activeToken map[int]bool
	render      *uploadRenderer
}

// NewUpload 创建上传组件。
func NewUpload(cfg UploadConfig) *Upload {
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 3
	}
	u := &Upload{cfg: cfg, activeToken: map[int]bool{}}
	for i := range cfg.Files {
		f := cfg.Files[i]
		u.nextToken++
		f.token = u.nextToken
		u.files = append(u.files, f)
	}
	u.ExtendBaseWidget(u)
	return u
}

// Files 返回当前文件列表副本。
func (u *Upload) Files() []UploadFile {
	u.mu.Lock()
	defer u.mu.Unlock()
	out := make([]UploadFile, len(u.files))
	copy(out, u.files)
	return out
}

// SetFiles 替换文件列表并刷新。
func (u *Upload) SetFiles(files []UploadFile) {
	u.mu.Lock()
	u.files = nil
	u.queue = nil
	for i := range files {
		f := files[i]
		if f.token == 0 {
			u.nextToken++
			f.token = u.nextToken
		}
		u.files = append(u.files, f)
	}
	u.mu.Unlock()
	u.refreshViews()
}

// AddFile 添加文件；超过 MaxCount 或扩展名不符合 Accept 时返回 false，超过 MaxSizeMB 则标记为失败项。
// 配置了 UploadFunc 时文件进入待上传队列，否则保持同步完成行为。
func (u *Upload) AddFile(name string, size int64) bool {
	return u.addFile(name, size, "")
}

// AddPath 按本地文件路径添加文件：自动读取文件名与大小，并在 UploadFile.Path 中保留绝对路径。
func (u *Upload) AddPath(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	abs := path
	if a, err := filepath.Abs(path); err == nil {
		abs = a
	}
	return u.addFile(filepath.Base(path), info.Size(), abs)
}

func (u *Upload) addFile(name string, size int64, path string) bool {
	if u.cfg.Accept != "" && !uploadAcceptName(name, u.cfg.Accept) {
		return false
	}
	u.mu.Lock()
	if u.cfg.MaxCount > 0 && len(u.files) >= u.cfg.MaxCount {
		u.mu.Unlock()
		return false
	}
	u.nextToken++
	file := UploadFile{Name: name, Path: path, Size: size, Status: UploadDone, Percent: 100, token: u.nextToken}
	if u.cfg.MaxSizeMB > 0 && size > int64(u.cfg.MaxSizeMB)<<20 {
		file.Status = UploadError
		file.Percent = 0
		file.Error = fmt.Sprintf("超过 %dMB 限制", u.cfg.MaxSizeMB)
	} else if u.cfg.UploadFunc != nil {
		file.Status = UploadPending
		file.Percent = 0
		file.Error = ""
	}
	u.files = append(u.files, file)
	async := file.Status == UploadPending
	token := file.token
	u.mu.Unlock()
	u.refreshViews()
	u.emitChanged()
	if async {
		u.enqueue(token)
	}
	return true
}

func uploadAcceptName(name, accept string) bool {
	exts := parseExtensions(accept)
	if len(exts) == 0 {
		return true
	}
	lower := strings.ToLower(name)
	for _, e := range exts {
		if strings.HasSuffix(lower, strings.ToLower(e)) {
			return true
		}
	}
	return false
}

// HandleDrop 处理拖放进来的文件 URI 列表，返回成功加入队列的文件数量。
func (u *Upload) HandleDrop(uris []fyne.URI) int {
	if len(uris) == 0 {
		return 0
	}
	added := 0
	for i, uri := range uris {
		if i > 0 && !u.cfg.Multiple {
			break
		}
		if uri == nil {
			continue
		}
		path := uri.Path()
		if path != "" {
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				if u.AddPath(path) {
					added++
				}
				continue
			}
		}
		if u.AddFile(uri.Name(), 0) {
			added++
		}
	}
	return added
}

// AttachDrop 把窗口级文件拖放事件接入 Upload。
// 注意：Fyne 只有窗口级 SetOnDropped，调用后会覆盖该窗口已有的拖放回调。
func (u *Upload) AttachDrop(w fyne.Window) {
	if w == nil {
		return
	}
	w.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		u.HandleDrop(uris)
	})
}

// SetProgress 更新某个文件的上传进度（按索引；异步队列内部按 token 更新）。
func (u *Upload) SetProgress(index int, percent int) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	u.mu.Lock()
	if index < 0 || index >= len(u.files) {
		u.mu.Unlock()
		return
	}
	f := &u.files[index]
	if f.Status == UploadCanceled {
		u.mu.Unlock()
		return
	}
	f.Percent = percent
	if percent >= 100 {
		f.Status = UploadDone
	} else {
		f.Status = UploadUploading
	}
	u.mu.Unlock()
	u.refreshViews()
}

// Remove 移除指定文件并触发 OnChanged。
func (u *Upload) Remove(index int) {
	u.mu.Lock()
	if index < 0 || index >= len(u.files) {
		u.mu.Unlock()
		return
	}
	u.files = append(u.files[:index:index], u.files[index+1:]...)
	u.mu.Unlock()
	u.refreshViews()
	u.emitChanged()
}

// Clear 清空文件列表并触发 OnChanged。
func (u *Upload) Clear() {
	u.mu.Lock()
	if len(u.files) == 0 {
		u.mu.Unlock()
		return
	}
	u.files = nil
	u.queue = nil
	u.mu.Unlock()
	u.refreshViews()
	u.emitChanged()
}

// Cancel 取消指定文件的上传；待上传和上传中的文件可取消，取消后可通过 Retry 重新入队。
func (u *Upload) Cancel(index int) bool {
	u.mu.Lock()
	if index < 0 || index >= len(u.files) {
		u.mu.Unlock()
		return false
	}
	f := &u.files[index]
	if f.Status != UploadPending && f.Status != UploadUploading && f.Status != UploadError {
		u.mu.Unlock()
		return false
	}
	f.Status = UploadCanceled
	f.Error = ""
	f.Percent = 0
	u.mu.Unlock()
	u.refreshViews()
	u.emitChanged()
	return true
}

// Retry 重试失败或已取消的文件；未配置 UploadFunc 时直接标记完成。
func (u *Upload) Retry(index int) bool {
	u.mu.Lock()
	if index < 0 || index >= len(u.files) {
		u.mu.Unlock()
		return false
	}
	f := &u.files[index]
	if f.Status != UploadError && f.Status != UploadCanceled {
		u.mu.Unlock()
		return false
	}
	if u.cfg.UploadFunc == nil {
		f.Status = UploadDone
		f.Percent = 100
		f.Error = ""
		u.mu.Unlock()
		u.refreshViews()
		u.emitChanged()
		return true
	}
	f.Status = UploadPending
	f.Percent = 0
	f.Error = ""
	token := f.token
	u.queue = append(u.queue, token)
	u.mu.Unlock()
	u.refreshViews()
	u.emitChanged()
	u.pump()
	return true
}

func (u *Upload) emitChanged() {
	if u.cfg.OnChanged != nil {
		u.cfg.OnChanged(u.Files())
	}
}

// ── 异步上传队列 ────────────────────────────────────────────────────

func (u *Upload) enqueue(token int) {
	u.mu.Lock()
	u.queue = append(u.queue, token)
	u.mu.Unlock()
	u.pump()
}

func (u *Upload) pump() {
	if u.cfg.UploadFunc == nil {
		return
	}
	u.mu.Lock()
	var start []UploadFile
	for len(start)+len(u.activeToken) < u.cfg.Concurrency && len(u.queue) > 0 {
		token := u.queue[0]
		u.queue = u.queue[1:]
		if u.activeToken[token] {
			continue
		}
		idx := -1
		for i := range u.files {
			if u.files[i].token == token {
				idx = i
				break
			}
		}
		if idx < 0 || u.files[idx].Status != UploadPending {
			continue
		}
		u.files[idx].Status = UploadUploading
		u.files[idx].Percent = 0
		u.files[idx].Error = ""
		u.activeToken[token] = true
		f := u.files[idx]
		f.token = token
		start = append(start, f)
	}
	u.mu.Unlock()
	if len(start) > 0 {
		u.refreshViews()
		u.emitChanged()
	}
	for _, f := range start {
		file := f
		go u.runUpload(file)
	}
}

func (u *Upload) runUpload(file UploadFile) {
	token := file.token
	var report func(int)
	if u.cfg.UploadFunc != nil {
		report = func(p int) {
			fyne.Do(func() { u.progressToken(token, p) })
		}
		err := u.cfg.UploadFunc(file, report)
		fyne.Do(func() { u.finishToken(token, err) })
		return
	}
	fyne.Do(func() { u.finishToken(token, nil) })
}

func (u *Upload) indexByTokenLocked(token int) int {
	for i := range u.files {
		if u.files[i].token == token {
			return i
		}
	}
	return -1
}

func (u *Upload) progressToken(token int, percent int) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	u.mu.Lock()
	idx := u.indexByTokenLocked(token)
	if idx < 0 {
		u.mu.Unlock()
		return
	}
	f := &u.files[idx]
	if f.Status != UploadUploading && f.Status != UploadPending {
		u.mu.Unlock()
		return
	}
	f.Percent = percent
	u.mu.Unlock()
	u.refreshViews()
}

func (u *Upload) finishToken(token int, err error) {
	u.mu.Lock()
	delete(u.activeToken, token)
	idx := u.indexByTokenLocked(token)
	var done, failed bool
	var fileCopy UploadFile
	if idx >= 0 {
		f := &u.files[idx]
		if f.Status != UploadCanceled {
			if err != nil {
				f.Status = UploadError
				f.Error = err.Error()
				failed = true
			} else {
				f.Status = UploadDone
				f.Percent = 100
				f.Error = ""
				done = true
			}
			fileCopy = *f
		}
	}
	u.mu.Unlock()
	if done || failed {
		u.refreshViews()
		u.emitChanged()
		if done && u.cfg.OnUploaded != nil {
			u.cfg.OnUploaded(fileCopy)
		}
		if failed && u.cfg.OnFailed != nil {
			u.cfg.OnFailed(fileCopy)
		}
	}
	u.pump()
}

func (u *Upload) refreshViews() {
	if u.render != nil {
		u.render.syncFiles()
		u.render.Layout(u.Size())
	}
	u.Refresh()
}

func (u *Upload) openFilePicker() {
	openNativeUploadPicker(u.cfg, func(paths []string) {
		for _, p := range paths {
			u.AddPath(p)
		}
	})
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
	files := u.Files()
	for i := range files {
		idx := i
		row := newUploadRow(files[i], func() { u.Remove(idx) }, func() { u.Retry(idx) })
		r.rows = append(r.rows, row)
		r.objects = append(r.objects, row)
	}
}

// syncFiles 在文件数量与顺序未变时只原位刷新各行（进度回调高频触发，避免整表重建），
// 仅在增删/重排时重建行控件。
func (r *uploadRenderer) syncFiles() {
	files := r.owner.Files()
	rebuild := len(files) != len(r.rows)
	if !rebuild {
		for i := range files {
			if r.rows[i].file.token != files[i].token {
				rebuild = true
				break
			}
		}
	}
	if rebuild {
		r.rebuildRows()
		return
	}
	for i := range files {
		r.rows[i].update(files[i])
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
	d.hintText = textObj("", uikit.FS12, color.Black, false)
	d.hintText.Text = d.hint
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
	onRetry  func()
	bg       *canvas.Rectangle
	icon     *canvas.Image
	name     *canvas.Text
	size     *canvas.Text
	status   *canvas.Text
	remove   *tapIcon
	retry    *tapIcon
	track    *canvas.Rectangle
	fill     *canvas.Rectangle
	render   *uploadRowRenderer
}

func newUploadRow(f UploadFile, onRemove func(), onRetry func()) *uploadRow {
	row := &uploadRow{file: f, onRemove: onRemove, onRetry: onRetry}
	if onRemove != nil {
		row.remove = newTapIconName(IconX, 12, onRemove)
	}
	if onRetry != nil {
		// 重试图标常驻占位，按状态启用/停用，避免进度更新时重建行控件。
		row.retry = newTapIconName(IconRotateCcw, 12, onRetry)
		row.retry.SetActive(f.Status == UploadError || f.Status == UploadCanceled)
	}
	row.ExtendBaseWidget(row)
	return row
}

// update 原位刷新行数据（文件名/大小/状态/进度）。
func (row *uploadRow) update(f UploadFile) {
	row.file = f
	if row.size != nil {
		row.size.Text = formatFileSize(f.Size)
	}
	row.Refresh()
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
	row.track = newRoundRect(color.Transparent, color.Transparent, 0, 1.5)
	row.fill = newRoundRect(color.Transparent, color.Transparent, 0, 1.5)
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
	case UploadCanceled:
		return "已取消"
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
		if row.file.Status == UploadUploading || (row.file.Percent > 0 && row.file.Percent < 100) {
			row.track.Show()
			row.fill.Show()
		} else {
			row.track.Hide()
			row.fill.Hide()
		}
		row.track.FillColor = p.Track
		row.track.Refresh()
		row.fill.FillColor = p.Accent
		row.fill.Refresh()
	}
	if row.remove != nil {
		row.remove.Refresh()
	}
	if row.retry != nil {
		row.retry.SetActive(row.file.Status == UploadError || row.file.Status == UploadCanceled)
		row.retry.Refresh()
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
	iconsW := float32(0)
	x := size.Width - pad
	if row.remove != nil {
		ms := row.remove.MinSize()
		iconsW += ms.Width
		row.remove.Resize(ms)
		x -= ms.Width
		row.remove.Move(fyne.NewPos(x+4, (size.Height-ms.Height)/2))
	}
	if row.retry != nil {
		ms := row.retry.MinSize()
		iconsW += ms.Width
		x -= ms.Width
		row.retry.Resize(ms)
		row.retry.Move(fyne.NewPos(x+4, (size.Height-ms.Height)/2))
	}
	statusW := float32(0)
	st := row.status.Text
	if st != "" {
		statusW = measure(st, uikit.FS12, false).Width + 2
		row.status.Resize(fyne.NewSize(statusW, sh))
		row.status.Move(fyne.NewPos(size.Width-pad-iconsW-statusW, (size.Height-sh)/2))
	}
	szW := float32(0)
	sz := row.size.Text
	if sz != "" {
		szW = measure(sz, uikit.FS12, false).Width + 2
		row.size.Resize(fyne.NewSize(szW, sh))
		row.size.Move(fyne.NewPos(size.Width-pad-iconsW-statusW-10-szW, (size.Height-sh)/2))
	}
	nameX := pad + 18 + 10
	nameW := size.Width - nameX - pad - iconsW - statusW - 10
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
	if o.retry != nil {
		objs = append(objs, o.retry)
	}
	if o.track != nil {
		objs = append(objs, o.track, o.fill)
	}
	return objs
}
func (r *uploadRowRenderer) Destroy() {}
