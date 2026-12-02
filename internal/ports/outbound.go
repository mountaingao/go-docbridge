// Package ports 定义 domain 层依赖的外部能力（被驱动端口）。
//
// 端口只描述“需要什么能力”，不关心由谁实现：转换引擎、文件对话框、
// 磁盘写入与配置持久化都在 adapters/ 下提供具体适配器。
// domain 与适配器都只依赖本包中的接口与数据结构，因此互不感知。
package ports

import "context"

// ConvertOptions 是 Markdown 正向转换的可选参数。
type ConvertOptions struct {
	// BaseDir 是相对资源（本地图片等）的解析基准目录，为空时使用进程工作目录。
	BaseDir string
}

// ConversionOutput 是转换引擎的产物。
type ConversionOutput struct {
	Data []byte
	// Warnings 是引擎产生的非致命提示（例如图表无法渲染、回退为代码块）。
	Warnings []string
}

// MarkdownToDocxConverter 将 Markdown 转换为 Word（.docx）字节流。
type MarkdownToDocxConverter interface {
	Convert(ctx context.Context, markdown []byte, opts ConvertOptions) (ConversionOutput, error)
}

// MarkdownToPdfConverter 将 Markdown 转换为 PDF 字节流。
type MarkdownToPdfConverter interface {
	Convert(ctx context.Context, markdown []byte, opts ConvertOptions) (ConversionOutput, error)
}

// MarkdownToHTMLConverter 将 Markdown 转换为单文件 HTML。
type MarkdownToHTMLConverter interface {
	Convert(ctx context.Context, markdown []byte, opts ConvertOptions) (ConversionOutput, error)
}

// MarkdownToEPUBConverter 将 Markdown 转换为 EPUB 电子书。
type MarkdownToEPUBConverter interface {
	Convert(ctx context.Context, markdown []byte, opts ConvertOptions) (ConversionOutput, error)
}

// ToMarkdownConverter 从本地文档文件中提取 Markdown。
type ToMarkdownConverter interface {
	ConvertFromFile(ctx context.Context, filePath string) (ConversionOutput, error)
}

// ImageOptions 是图片转换的可选参数。
type ImageOptions struct {
	// Format 是目标格式：png、jpg 或 webp。
	Format string
	// Width/Height 是目标像素尺寸，为 0 时按原始比例推导。
	Width  int
	Height int
	// Scale 是按原图倍数缩放，0 或 1 表示不缩放。
	Scale float64
}

// ImageConverter 将单个图片文件转换为目标格式并返回产物字节。
type ImageConverter interface {
	ConvertImage(ctx context.Context, filePath string, opts ImageOptions) (ConversionOutput, error)
}

// FileFilter 描述对话框中的文件类型过滤器。
type FileFilter struct {
	DisplayName string
	Pattern     string
}

// FilePicker 提供原生文件对话框能力。
type FilePicker interface {
	// SaveFile 弹出保存对话框并返回用户选择的完整路径，取消时返回空字符串。
	SaveFile(ctx context.Context, defaultName, defaultDir string, filters []FileFilter) (string, error)
	// OpenFile 弹出打开文件对话框，取消时返回空字符串。
	OpenFile(ctx context.Context, defaultDir string, filters []FileFilter) (string, error)
	// PickDirectory 弹出目录选择对话框，取消时返回空字符串。
	PickDirectory(ctx context.Context, defaultDir string) (string, error)
}

// FileWriter 将字节写入磁盘。
type FileWriter interface {
	WriteFile(path string, data []byte) error
}

// Settings 是需要在多次启动之间保留的用户设置。
type Settings struct {
	// LastOutputDir 是上次保存转换结果的目录。
	LastOutputDir string `json:"lastOutputDir"`
	// LastAssetDir 是上次选择的正向转换图片资源目录。
	LastAssetDir string `json:"lastAssetDir"`
	// LastInputDir 是上次打开待转换文档的目录。
	LastInputDir string `json:"lastInputDir"`
}

// SettingsStore 负责设置的读取与持久化。
type SettingsStore interface {
	Load() Settings
	Save(settings Settings) error
}

// EngineInfo 描述一个转换相关组件是否可用。
type EngineInfo struct {
	// Code 是稳定的组件标识（如 md2、browser），供界面做本地化展示。
	Code      string
	Name      string
	Available bool
	Detail    string
}

// EngineProbe 报告转换所需的组件状态。
type EngineProbe interface {
	Probe(ctx context.Context) []EngineInfo
}
