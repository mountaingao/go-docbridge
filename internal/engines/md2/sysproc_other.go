//go:build !windows

package md2

import "os/exec"

// applySysProcAttr 在非 Windows 平台上无需额外处理。
func applySysProcAttr(cmd *exec.Cmd) {}
