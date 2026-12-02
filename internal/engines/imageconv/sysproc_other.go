//go:build !windows

package imageconv

import "os/exec"

// applySysProcAttr 在非 Windows 平台无需额外设置。
func applySysProcAttr(cmd *exec.Cmd) {}
