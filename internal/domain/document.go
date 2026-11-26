package domain

import "strings"

// TargetFormat 表示一次转换的目标格式。
type TargetFormat string

const (
	// FormatDocx 是 Word 文档。
	FormatDocx TargetFormat = "docx"
	// FormatPDF 是 PDF 文档。
	FormatPDF TargetFormat = "pdf"
	// FormatHTML 是单文件 HTML 网页。
	FormatHTML TargetFormat = "html"
	// FormatEPUB 是电子书。
	FormatEPUB TargetFormat = "epub"
	// FormatMarkdown 是 Markdown 文本。
	FormatMarkdown TargetFormat = "markdown"
)

// Extension 返回该格式对应的文件扩展名（含点）。
func (f TargetFormat) Extension() string {
	switch f {
	case FormatDocx:
		return ".docx"
	case FormatPDF:
		return ".pdf"
	case FormatHTML:
		return ".html"
	case FormatEPUB:
		return ".epub"
	case FormatMarkdown:
		return ".md"
	default:
		return ""
	}
}

// DisplayName 返回用于界面展示的格式名称。
func (f TargetFormat) DisplayName() string {
	switch f {
	case FormatDocx:
		return "Word (.docx)"
	case FormatPDF:
		return "PDF"
	case FormatHTML:
		return "HTML"
	case FormatEPUB:
		return "EPUB"
	case FormatMarkdown:
		return "Markdown"
	default:
		return string(f)
	}
}

// IsDocument 判断该格式是否为需要生成本地文件的文档格式。
func (f TargetFormat) IsDocument() bool {
	return f == FormatDocx || f == FormatPDF || f == FormatHTML || f == FormatEPUB
}

// supportedSourceExtensions 是反向转换支持的扩展名。
var supportedSourceExtensions = map[string]bool{
	".docx": true,
	".pdf":  true,
	".pptx": true,
	".xlsx": true,
	".xls":  true,
	".html": true,
	".htm":  true,
	".epub": true,
	".csv":  true,
}

// IsSupportedSource 判断文件扩展名是否可用于反向转换。
func IsSupportedSource(ext string) bool {
	return supportedSourceExtensions[strings.ToLower(ext)]
}

// Result 描述一次成功转换的结果。
type Result struct {
	// OutputPath 是最终写入的完整路径。
	OutputPath string
	// OutputDir 是 OutputPath 所在目录，便于界面记住上次位置。
	OutputDir string
	// Format 是本次产出的格式。
	Format TargetFormat
	// Warnings 是转换过程中可展示给用户的非致命提示。
	Warnings []string
}

// PickedFile 描述用户通过原生对话框选中的待转换文档。
type PickedFile struct {
	Path string
	Name string
	Size int64
}

// Settings 是界面需要展示与编辑的用户设置。
type Settings struct {
	OutputDir string
	AssetDir  string
}

// EngineReport 是界面展示的组件状态。
type EngineReport struct {
	// Code 是稳定的组件标识，界面对应本地化文案。
	Code      string
	Name      string
	Available bool
	Detail    string
}

// SystemStatus 汇总转换引擎与浏览器的可用状态。
type SystemStatus struct {
	Engines []EngineReport
}
