package main

import (
	"embed"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"docbridge/internal/adapters/config"
	"docbridge/internal/adapters/filesystem"
	wailsadapter "docbridge/internal/adapters/wails"
	"docbridge/internal/domain"
	"docbridge/internal/engines/imageconv"
	markitdownengine "docbridge/internal/engines/markitdown"
	md2engine "docbridge/internal/engines/md2"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed VERSION
var versionFile string

func main() {
	// Windows GUI 进程没有控制台，必须先修好标准流句柄，否则内嵌的 PDFium
	// WebAssembly 运行时无法实例化，所有 PDF 解析都会失败。
	ensureStdio()

	// 日志写入用户缓存目录，窗口启动失败或转换崩溃时可用于排查。
	logFile := openLogFile()
	if logFile != nil {
		defer logFile.Close()
		log.SetOutput(io.MultiWriter(os.Stderr, logFile))
		log.Printf("DocBridge %s starting (log: %s)", strings.TrimSpace(versionFile), logFile.Name())
	}

	// 组装六边形架构：引擎与被驱动适配器注入 domain，GUI 作为驱动适配器。
	md2Runner := md2engine.New()
	toMarkdown := markitdownengine.New()

	service := domain.NewService(
		md2engine.NewDocxConverter(md2Runner),
		md2engine.NewPdfConverter(md2Runner),
		md2engine.NewHTMLConverter(md2Runner),
		md2engine.NewEPUBConverter(md2Runner),
		toMarkdown,
		imageconv.New(),
		wailsadapter.NewDialogs(),
		filesystem.NewWriter(),
		config.NewStore(),
		md2engine.NewDocxConverter(md2Runner),
		toMarkdown,
	)

	app := wailsadapter.NewApp(service, strings.TrimSpace(versionFile))
	lifecycle := wailsadapter.NewLifecycle(app)

	appOptions := &options.App{
		Title:            "DocBridge",
		Width:            1360,
		Height:           860,
		MinWidth:         960,
		MinHeight:        560,
		DisableResize:    false,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 245, G: 246, B: 248, A: 1},
		// 允许把文件/目录拖进窗口。注意不要设置 DisableWebViewDrop：
		// 它会调用 AllowExternalDrag(false)，导致外部拖拽被整体禁用，拖放功能失效。
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop: true,
		},
		OnStartup:  lifecycle.Startup,
		OnDomReady: lifecycle.DomReady,
		Bind:       []interface{}{app},
	}
	if logFile != nil {
		appOptions.Logger = logger.NewFileLogger(logFile.Name())
	}

	if err := wails.Run(appOptions); err != nil {
		log.Printf("wails.Run failed: %v", err)
		log.Fatal(err)
	}
	log.Printf("DocBridge exited")
}

// ensureStdio 保证 os.Stdout / os.Stderr 指向有效句柄。
//
// Wails 在 Windows 上以 -H windowsgui 构建，进程没有控制台，Go 预置的标准流
// 句柄无效（Stat 报 "GetFileType /dev/stdout: The handle is invalid"）。
// markitdown 解析 PDF 时使用 go-pdfium 的 WebAssembly 实现，它会把 os.Stdout /
// os.Stderr 作为 wasm 标准流交给 wazero，而 wazero 建实例前会 Stat 这两个流，
// 句柄无效就会直接导致 PDF 解析失败。这里把无效的标准流重定向到 NUL。
func ensureStdio() {
	stdoutOK := stdioValid(os.Stdout)
	stderrOK := stdioValid(os.Stderr)
	if stdoutOK && stderrOK {
		return
	}

	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		return
	}
	if !stdoutOK {
		os.Stdout = devNull
	}
	if !stderrOK {
		os.Stderr = devNull
	}
}

// stdioValid 判断标准流是否绑定了有效句柄。
func stdioValid(f *os.File) bool {
	_, err := f.Stat()
	return err == nil
}

// openLogFile 在用户缓存目录下创建日志文件，失败时返回 nil（不影响启动）。
func openLogFile() *os.File {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	logDir := filepath.Join(dir, "DocBridge", "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil
	}
	file, err := os.OpenFile(filepath.Join(logDir, "docbridge.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil
	}
	return file
}
