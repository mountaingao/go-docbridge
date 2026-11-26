//go:build !windows

package wails

// screenLogicalSize 在非 Windows 平台不提供系统级回退，由 Wails 的屏幕信息负责。
func screenLogicalSize() (int, int, bool) {
	return 0, 0, false
}
