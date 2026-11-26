//go:build windows

package wails

import "syscall"

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	procGetDpiForSystem  = user32.NewProc("GetDpiForSystem")
)

// screenLogicalSize 通过系统 API 获取主屏的逻辑尺寸（DIP）。
// 进程为 Per-Monitor DPI Aware，GetSystemMetrics 返回物理像素，
// 因此需要按系统 DPI 换算成 DIP。
func screenLogicalSize() (int, int, bool) {
	width, _, _ := procGetSystemMetrics.Call(0)  // SM_CXSCREEN
	height, _, _ := procGetSystemMetrics.Call(1) // SM_CYSCREEN
	if width == 0 || height == 0 {
		return 0, 0, false
	}

	dpi := 96.0
	if err := procGetDpiForSystem.Find(); err == nil {
		if value, _, _ := procGetDpiForSystem.Call(); value >= 96 {
			dpi = float64(value)
		}
	}
	return int(float64(width) * 96 / dpi), int(float64(height) * 96 / dpi), true
}
