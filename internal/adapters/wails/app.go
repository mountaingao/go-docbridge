package wails

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"docbridge/internal/domain"
)

// conversionTimeout 限制单次转换的耗时，避免引擎异常时界面一直等待。
const conversionTimeout = 5 * time.Minute

// App 是暴露给前端的绑定对象。只做参数转换、调用 domain 用例与错误反馈，
// 不包含任何转换逻辑。
type App struct {
	ctx     context.Context
	svc     *domain.Service
	version string
}

// NewApp 创建 Wails 绑定对象。
func NewApp(svc *domain.Service, version string) *App {
	return &App{ctx: context.Background(), svc: svc, version: version}
}

// Lifecycle 只负责在窗口就绪时注入 context，不参与前端绑定。
type Lifecycle struct {
	app *App
}

// NewLifecycle 创建 Wails 生命周期钩子。
func NewLifecycle(app *App) *Lifecycle {
	return &Lifecycle{app: app}
}

// Startup 由 Wails 在窗口就绪时调用。
func (l *Lifecycle) Startup(ctx context.Context) {
	l.app.ctx = ctx
}

// DomReady 在前端页面加载完成后调用，此时窗口尺寸可以安全调整。
func (l *Lifecycle) DomReady(ctx context.Context) {
	fitWindowToScreen(ctx)
}

// fitWindowToScreen 在不超过屏幕逻辑尺寸的前提下尽量放大默认窗口并居中。
// 高分屏（如 1080p @150%）上固定的 1360x860 会超出屏幕，窗口被系统裁剪后
// 内容被迫滚动，因此这里按屏幕尺寸收敛。Wails 的 ScreenGetAll 在部分
// 环境下不可用，此时退回系统 API 读取。
func fitWindowToScreen(ctx context.Context) {
	screenW, screenH, ok := 0, 0, false
	screens, err := wailsruntime.ScreenGetAll(ctx)
	if err != nil {
		log.Printf("ScreenGetAll failed: %v", err)
	} else if len(screens) > 0 {
		target := screens[0]
		for _, screen := range screens {
			if screen.IsPrimary {
				target = screen
				break
			}
		}
		if target.Size.Width > 0 && target.Size.Height > 0 {
			screenW, screenH, ok = target.Size.Width, target.Size.Height, true
			log.Printf("screen %dx%d (physical %dx%d)", screenW, screenH, target.PhysicalSize.Width, target.PhysicalSize.Height)
		}
	}
	if !ok {
		screenW, screenH, ok = screenLogicalSize()
		if !ok {
			log.Printf("unable to detect screen size, keeping default window size")
			return
		}
		log.Printf("screen %dx%d (system metrics)", screenW, screenH)
	}

	width := min(1360, screenW-60)
	height := min(860, screenH-70)
	log.Printf("window size -> %dx%d", width, height)
	wailsruntime.WindowSetSize(ctx, width, height)
	wailsruntime.WindowCenter(ctx)
}

// SettingsDTO 是界面展示的设置。
type SettingsDTO struct {
	OutputDir string `json:"outputDir"`
	AssetDir  string `json:"assetDir"`
}

// EngineDTO 是转换引擎的状态。
type EngineDTO struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Detail    string `json:"detail"`
}

// BootstrapDTO 是界面初始化所需的全部数据。
type BootstrapDTO struct {
	Version  string      `json:"version"`
	Settings SettingsDTO `json:"settings"`
	Engines  []EngineDTO `json:"engines"`
}

// PickedFileDTO 是用户选中的待转换文档。
type PickedFileDTO struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// ConvertMarkdownDTO 是 Markdown → Word/PDF 的请求。
type ConvertMarkdownDTO struct {
	Markdown string `json:"markdown"`
	Format   string `json:"format"`
	AssetDir string `json:"assetDir"`
}

// ConvertDocumentDTO 是 Word/PDF → Markdown 的请求。
type ConvertDocumentDTO struct {
	InputPath string `json:"inputPath"`
}

// ConvertImageDTO 是图片转换的请求。
type ConvertImageDTO struct {
	InputPath string  `json:"inputPath"`
	Format    string  `json:"format"`
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	Scale     float64 `json:"scale"`
}

// ImageResultDTO 是图片转换的结果，批量时包含多个产物路径。
type ImageResultDTO struct {
	OutputPaths  []string `json:"outputPaths"`
	OutputDir    string   `json:"outputDir"`
	Format       string   `json:"format"`
	Count        int      `json:"count"`
	Warnings     []string `json:"warnings"`
	ErrorCode    string   `json:"errorCode,omitempty"`
	ErrorMessage string   `json:"errorMessage,omitempty"`
}

// ResultDTO 是一次转换的结果。
type ResultDTO struct {
	Canceled   bool     `json:"canceled"`
	OutputPath string   `json:"outputPath"`
	OutputDir  string   `json:"outputDir"`
	Format     string   `json:"format"`
	Warnings   []string `json:"warnings"`
	// ErrorCode 是可供界面本地化的错误标识，ErrorMessage 是原始错误详情。
	ErrorCode    string `json:"errorCode,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
}

// GetBootstrap 返回设置与引擎状态。
func (a *App) GetBootstrap() BootstrapDTO {
	settings := a.svc.CurrentSettings()
	status := a.svc.SystemStatus(a.ctx)

	engines := make([]EngineDTO, 0, len(status.Engines))
	for _, engine := range status.Engines {
		engines = append(engines, EngineDTO{
			Code:      engine.Code,
			Name:      engine.Name,
			Available: engine.Available,
			Detail:    engine.Detail,
		})
	}

	return BootstrapDTO{
		Version:  a.version,
		Settings: SettingsDTO{OutputDir: settings.OutputDir, AssetDir: settings.AssetDir},
		Engines:  engines,
	}
}

// ChooseOutputDirectory 打开目录选择框，返回用户选择的默认保存目录。
func (a *App) ChooseOutputDirectory() (string, error) {
	return a.svc.ChooseOutputDirectory(a.ctx)
}

// ChooseAssetDirectory 打开目录选择框，返回相对图片资源的基准目录。
func (a *App) ChooseAssetDirectory() (string, error) {
	return a.svc.ChooseAssetDirectory(a.ctx)
}

// PickDocument 打开文件选择框，返回待转换的 Word/PDF 文件。
func (a *App) PickDocument() (PickedFileDTO, error) {
	picked, err := a.svc.PickInputDocument(a.ctx)
	if err != nil {
		return PickedFileDTO{}, err
	}
	return PickedFileDTO{Path: picked.Path, Name: picked.Name, Size: picked.Size}, nil
}

// PickImageFile 打开文件选择框，返回待转换的图片文件。
func (a *App) PickImageFile() (PickedFileDTO, error) {
	picked, err := a.svc.PickImageFile(a.ctx)
	if err != nil {
		return PickedFileDTO{}, err
	}
	return PickedFileDTO{Path: picked.Path, Name: picked.Name, Size: picked.Size}, nil
}

// PickImageDirectory 打开目录选择框，返回包含图片的目录。
func (a *App) PickImageDirectory() (PickedFileDTO, error) {
	picked, err := a.svc.PickImageDirectory(a.ctx)
	if err != nil {
		return PickedFileDTO{}, err
	}
	return PickedFileDTO{Path: picked.Path, Name: picked.Name, Size: picked.Size}, nil
}

// ConvertImage 转换单个图片或整个目录中的图片，产物写入源文件所在目录。
func (a *App) ConvertImage(req ConvertImageDTO) (dto ImageResultDTO, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("panic in ConvertImage: %v\n%s", recovered, debug.Stack())
			dto = ImageResultDTO{ErrorCode: "conversionFailed", ErrorMessage: fmt.Sprint(recovered)}
			err = nil
		}
	}()

	ctx, cancel := context.WithTimeout(a.ctx, conversionTimeout)
	defer cancel()

	log.Printf("convert image: %s -> %s (%dx%d scale=%.2f)", req.InputPath, req.Format, req.Width, req.Height, req.Scale)
	result, convErr := a.svc.ConvertImage(ctx, domain.ImageRequest{
		InputPath: req.InputPath,
		Format:    domain.ImageFormat(req.Format),
		Width:     req.Width,
		Height:    req.Height,
		Scale:     req.Scale,
	})
	if convErr != nil {
		log.Printf("convert image failed: %v", convErr)
		return ImageResultDTO{ErrorCode: errorCode(convErr), ErrorMessage: convErr.Error()}, nil
	}

	dto = ImageResultDTO{
		OutputPaths: result.OutputPaths,
		OutputDir:   result.OutputDir,
		Format:      string(result.Format),
		Count:       result.Count,
		Warnings:    result.Warnings,
	}
	log.Printf("convert image done: %d file(s) in %s", dto.Count, dto.OutputDir)
	return dto, nil
}

// ConvertMarkdown 执行 Markdown → Word/PDF：已设置保存目录时直接落盘，
// 否则弹出保存对话框。转换失败通过 ErrorCode 返回而非 error，以便界面按当前语言展示提示。
func (a *App) ConvertMarkdown(req ConvertMarkdownDTO) (dto ResultDTO, err error) {
	// 兜底捕获 panic，避免引擎异常直接结束进程（界面表现为“闪退”）。
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("panic in ConvertMarkdown: %v\n%s", recovered, debug.Stack())
			dto = ResultDTO{ErrorCode: "conversionFailed", ErrorMessage: fmt.Sprint(recovered)}
			err = nil
		}
	}()

	ctx, cancel := context.WithTimeout(a.ctx, conversionTimeout)
	defer cancel()

	log.Printf("convert markdown -> %s (%d chars)", req.Format, len(req.Markdown))
	result, convErr := a.svc.ConvertMarkdown(ctx, domain.MarkdownRequest{
		Markdown: req.Markdown,
		Format:   domain.TargetFormat(req.Format),
		AssetDir: req.AssetDir,
	})
	if convErr != nil {
		log.Printf("convert markdown -> %s failed: %v", req.Format, convErr)
	}
	dto = a.toResultDTO(result, convErr)
	if convErr == nil && dto.ErrorCode == "" && !dto.Canceled {
		log.Printf("convert markdown -> %s done: %s (%d warnings)", req.Format, dto.OutputPath, len(dto.Warnings))
	}
	return dto, nil
}

// ConvertDocument 执行 Word/PDF → Markdown：已设置保存目录时直接落盘，
// 否则弹出保存对话框。
func (a *App) ConvertDocument(req ConvertDocumentDTO) (dto ResultDTO, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("panic in ConvertDocument: %v\n%s", recovered, debug.Stack())
			dto = ResultDTO{ErrorCode: "conversionFailed", ErrorMessage: fmt.Sprint(recovered)}
			err = nil
		}
	}()

	ctx, cancel := context.WithTimeout(a.ctx, conversionTimeout)
	defer cancel()

	log.Printf("convert document -> markdown: %s", req.InputPath)
	result, convErr := a.svc.ConvertDocument(ctx, domain.DocumentRequest{InputPath: req.InputPath})
	if convErr != nil {
		log.Printf("convert document -> markdown failed: %v", convErr)
	}
	dto = a.toResultDTO(result, convErr)
	if convErr == nil && dto.ErrorCode == "" && !dto.Canceled {
		log.Printf("convert document -> markdown done: %s", dto.OutputPath)
	}
	return dto, nil
}

// toResultDTO 把领域结果映射为前端 DTO；取消保存用 Canceled 表达，
// 已知错误映射为稳定的错误码，未知错误附带原始信息。
func (a *App) toResultDTO(result domain.Result, err error) ResultDTO {
	if errors.Is(err, domain.ErrCanceled) {
		return ResultDTO{Canceled: true}
	}
	if err != nil {
		return ResultDTO{ErrorCode: errorCode(err), ErrorMessage: err.Error()}
	}
	return ResultDTO{
		OutputPath: result.OutputPath,
		OutputDir:  result.OutputDir,
		Format:     string(result.Format),
		Warnings:   result.Warnings,
	}
}

// errorCode 将领域错误映射为前端可本地化的稳定标识。
func errorCode(err error) string {
	switch {
	case errors.Is(err, domain.ErrEmptyMarkdown):
		return "emptyMarkdown"
	case errors.Is(err, domain.ErrUnsupportedFormat):
		return "unsupportedFormat"
	case errors.Is(err, domain.ErrUnsupportedSource):
		return "unsupportedSource"
	case errors.Is(err, domain.ErrSourceNotFound):
		return "sourceNotFound"
	case errors.Is(err, domain.ErrNoTextLayer):
		return "noTextLayer"
	case errors.Is(err, domain.ErrEmptyOutput):
		return "emptyOutput"
	case errors.Is(err, domain.ErrUnsupportedImage):
		return "unsupportedImage"
	case errors.Is(err, domain.ErrUnsupportedImageFormat):
		return "unsupportedImageFormat"
	case errors.Is(err, domain.ErrInvalidImageSize):
		return "invalidImageSize"
	case errors.Is(err, domain.ErrImageSourceNotFound):
		return "imageSourceNotFound"
	case errors.Is(err, domain.ErrNoImagesInDir):
		return "noImagesInDir"
	default:
		return "conversionFailed"
	}
}
