//go:build !windows

package fyneui

import (
	"os/exec"
	"syscall"
)

// configureProcessGroup 让子进程成为新进程组组长，便于取消时连同孙进程一起结束。
func configureProcessGroup(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killProcessTree 向进程组发送 SIGKILL，并兜底结束主进程。
func killProcessTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	pgid := -cmd.Process.Pid
	_ = syscall.Kill(pgid, syscall.SIGKILL)
	_ = cmd.Process.Kill()
}
