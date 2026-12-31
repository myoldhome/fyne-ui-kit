//go:build windows

package fyneui

import (
	"os/exec"
	"strconv"
	"syscall"
)

// configureProcessGroup 在 Windows 下无需额外进程组配置：强杀时用 taskkill /T 覆盖整棵进程树。
func configureProcessGroup(_ *exec.Cmd) {}

// killProcessTree 用 taskkill /T /F 强制结束进程及其子进程树，并兜底结束主进程。
func killProcessTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	pid := cmd.Process.Pid
	kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid))
	kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = kill.Run()
	_ = cmd.Process.Kill()
}
