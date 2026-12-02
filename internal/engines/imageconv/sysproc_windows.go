//go:build windows

package imageconv

import (
	"os/exec"
	"syscall"
)

// applySysProcAttr 保证子进程不弹出控制台窗口。
func applySysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
