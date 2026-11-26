//go:build windows

package md2

import (
	"os/exec"
	"syscall"
)

// applySysProcAttr 让 md2 在后台静默运行。
// GUI 程序（DocBridge）启动控制台子进程时，若不指定这些标志，
// Windows 会为 md2 分配并短暂显示一个 DOS 控制台窗口。
func applySysProcAttr(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
