package md2

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// DetectBrowser 查找 md2 可用于渲染 Mermaid 图表的无头浏览器。
// 顺序与 md2 自身一致：PATH → 常见安装位置 → md2 下载的 chrome-headless-shell 缓存。
func DetectBrowser() (string, bool) {
	names := []string{"chrome", "google-chrome", "chromium", "microsoft-edge", "msedge"}
	for _, name := range names {
		if resolved, err := exec.LookPath(name); err == nil {
			return resolved, true
		}
	}

	for _, candidate := range browserCandidates() {
		if candidate == "" {
			continue
		}
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, true
		}
	}

	if cached, ok := downloadedBrowser(); ok {
		return cached, true
	}
	return "", false
}

func browserCandidates() []string {
	roots := []string{
		os.Getenv("ProgramFiles"),
		os.Getenv("ProgramFiles(x86)"),
		os.Getenv("LocalAppData"),
	}

	var candidates []string
	switch runtime.GOOS {
	case "windows":
		for _, root := range roots {
			if root == "" {
				continue
			}
			candidates = append(candidates,
				filepath.Join(root, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe"),
			)
		}
	case "darwin":
		candidates = append(candidates,
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		)
	default:
		candidates = append(candidates,
			"/usr/bin/google-chrome",
			"/usr/bin/chromium",
			"/usr/bin/chromium-browser",
			"/usr/bin/microsoft-edge",
		)
	}
	return candidates
}

// downloadedBrowser 检查 md2 通过 -allow-download 缓存的 chrome-headless-shell。
func downloadedBrowser() (string, bool) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", false
	}
	root := filepath.Join(cacheDir, "md2", "chrome-headless-shell")
	matches, err := filepath.Glob(filepath.Join(root, "*", "chrome-headless-shell*"))
	if err != nil {
		return "", false
	}
	for _, match := range matches {
		if info, statErr := os.Stat(match); statErr == nil && !info.IsDir() {
			return match, true
		}
	}
	return "", false
}
