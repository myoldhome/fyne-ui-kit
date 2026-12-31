//go:build windows

package fyneui

import (
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"fyne.io/fyne/v2"
)

var (
	comdlg32             = syscall.NewLazyDLL("comdlg32.dll")
	procGetOpenFileNameW = comdlg32.NewProc("GetOpenFileNameW")
	user32Picker         = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWin = user32Picker.NewProc("GetForegroundWindow")
	procGetWindowPID     = user32Picker.NewProc("GetWindowThreadProcessId")
)

const (
	ofnAllowMultiSelect = 0x00000200
	ofnExplorer         = 0x00080000
	ofnNoChangeDir      = 0x00000008
	ofnFileMustExist    = 0x00001000
	ofnPathMustExist    = 0x00000800
)

// openFileNames 是 Win32 OPENFILENAMEW 的布局，字段顺序和大小与 C 头文件一致。
type openFileNamesW struct {
	StructSize    uint32
	Owner         uintptr
	Instance      uintptr
	Filter        *uint16
	CustomFilter  *uint16
	MaxCustFilter uint32
	FilterIndex   uint32
	File          *uint16
	MaxFile       uint32
	FileTitle     *uint16
	MaxFileTitle  uint32
	InitialDir    *uint16
	Title         *uint16
	Flags         uint32
	FileOffset    uint16
	FileExtension uint16
	DefExt        *uint16
	CustData      uintptr
	Hook          uintptr
	TemplateName  *uint16
	Reserved      unsafe.Pointer
	Reserved2     uint32
	FlagsEx       uint32
}

// openNativeUploadPicker 在当前平台弹出系统文件选择器，并在选中后于 Fyne 主线程回调路径列表。
func openNativeUploadPicker(cfg UploadConfig, onPicked func(paths []string)) {
	go func() {
		// 系统对话框要求调用线程拥有稳定的消息循环。
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		paths := pickFilesWindows(cfg)
		if len(paths) == 0 || onPicked == nil {
			return
		}
		fyne.Do(func() { onPicked(paths) })
	}()
}

func pickFilesWindows(cfg UploadConfig) []string {
	// 多选时缓冲区需要容纳"目录\0文件1\0文件2..."，使用 32768 个 UTF-16 字符。
	buf := make([]uint16, 32768)

	filterBuf := uploadFilterUTF16(cfg.Accept)
	title, titleBuf := utf16Z("选择要上传的文件")

	owner := foregroundWindowOfCurrentProcess()

	ofn := openFileNamesW{
		StructSize:  uint32(unsafe.Sizeof(openFileNamesW{})),
		Owner:       owner,
		Filter:      &filterBuf[0],
		FilterIndex: 1,
		File:        &buf[0],
		MaxFile:     uint32(len(buf)),
		Title:       title,
		Flags:       ofnExplorer | ofnNoChangeDir | ofnFileMustExist | ofnPathMustExist,
	}
	if cfg.Multiple {
		ofn.Flags |= ofnAllowMultiSelect
	}
	ret, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	runtime.KeepAlive(filterBuf)
	runtime.KeepAlive(buf)
	runtime.KeepAlive(titleBuf)
	if ret == 0 {
		return nil
	}
	return parseOpenFileBuffer(buf)
}

// foregroundWindowOfCurrentProcess 返回当前进程的前台窗口；前台属于其他进程（如测试运行器）
// 时返回 0，避免把外部窗口当作模态所有者导致打开失败。
func foregroundWindowOfCurrentProcess() uintptr {
	hwnd, _, _ := procGetForegroundWin.Call()
	if hwnd == 0 {
		return 0
	}
	var pid uint32
	procGetWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid != uint32(syscall.Getpid()) {
		return 0
	}
	return hwnd
}

// uploadFilterUTF16 构造 Win32 过滤器字符串："显示名\0*.pdf;*.docx\0所有文件 (*.*)\0*.*\0\0"。
// 返回值中第二个变量是保持底层 UTF-16 切片不被回收的引用。
func uploadFilterUTF16(accept string) []uint16 {
	exts := parseExtensions(accept)
	if len(exts) == 0 {
		return utf16FilterParts("所有文件 (*.*)", "*.*")
	}
	patterns := make([]string, len(exts))
	for i, e := range exts {
		patterns[i] = "*" + e
	}
	pat := strings.Join(patterns, ";")
	label := "支持的文件 (" + pat + ")"
	return utf16FilterParts(label, pat, "所有文件 (*.*)", "*.*")
}

func utf16FilterParts(pairs ...string) []uint16 {
	var out []uint16
	for _, s := range pairs {
		out = append(out, utf16.Encode([]rune(s))...)
		out = append(out, 0)
	}
	// 双 NUL 结束整个过滤器。
	out = append(out, 0)
	return out
}

func utf16Z(s string) (*uint16, []uint16) {
	buf := append(utf16.Encode([]rune(s)), 0)
	return &buf[0], buf
}

// parseOpenFileBuffer 解析 GetOpenFileNameW 写回的缓冲区：
// 单选时为完整路径；多选时为"目录\0文件名1\0文件名2\0\0"。
func parseOpenFileBuffer(buf []uint16) []string {
	var parts []string
	start := 0
	for i, c := range buf {
		if c != 0 {
			continue
		}
		if i == start {
			break // 连续的 NUL 表示结束
		}
		parts = append(parts, string(utf16.Decode(buf[start:i])))
		start = i + 1
	}
	if len(parts) == 0 {
		return nil
	}
	if len(parts) == 1 {
		return parts
	}
	dir := parts[0]
	out := make([]string, 0, len(parts)-1)
	for _, name := range parts[1:] {
		if strings.HasPrefix(name, dir) || strings.ContainsAny(name, `/\`) {
			out = append(out, name)
		} else {
			out = append(out, dir+`\`+name)
		}
	}
	return out
}
