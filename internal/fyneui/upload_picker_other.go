//go:build !windows

package fyneui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
)

// openNativeUploadPicker 在非 Windows 平台回退到 Fyne 内置文件选择对话框。
func openNativeUploadPicker(cfg UploadConfig, onPicked func(paths []string)) {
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
	fd := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
		if err != nil || rc == nil {
			return
		}
		defer rc.Close()
		path := rc.URI().Path()
		if path == "" {
			path = rc.URI().Name()
		}
		if onPicked != nil {
			onPicked([]string{path})
		}
	}, wins[0])
	if exts := parseExtensions(cfg.Accept); len(exts) > 0 {
		fd.SetFilter(storage.NewExtensionFileFilter(exts))
	}
	fd.Resize(fyne.NewSize(680, 440))
	fd.Show()
}
