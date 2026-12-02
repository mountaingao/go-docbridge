package domain

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"docbridge/internal/ports"
)

// 领域错误，界面据此给出中文提示。
var (
	ErrEmptyMarkdown     = errors.New("请先粘贴 Markdown 内容")
	ErrUnsupportedFormat = errors.New("不支持的输出格式")
	ErrUnsupportedSource = errors.New("仅支持 Word / PDF / PowerPoint / Excel / HTML / EPUB / CSV 文件")
	ErrSourceNotFound    = errors.New("待转换的文件不存在")
	ErrNoTextLayer       = errors.New("该文档没有可提取的文本层，可能是扫描件或纯图片 PDF（本工具不做 OCR）")
	ErrCanceled          = errors.New("已取消保存")
	ErrEmptyOutput       = errors.New("转换引擎没有返回任何内容")
)

// DocumentConverter 是 GUI 调用 domain 的入站端口。
type DocumentConverter interface {
	ConvertMarkdown(ctx context.Context, req MarkdownRequest) (Result, error)
	ConvertDocument(ctx context.Context, req DocumentRequest) (Result, error)
	ChooseOutputDirectory(ctx context.Context) (string, error)
	ChooseAssetDirectory(ctx context.Context) (string, error)
	PickInputDocument(ctx context.Context) (PickedFile, error)
	CurrentSettings() Settings
	SystemStatus(ctx context.Context) SystemStatus
}

// MarkdownRequest 是 Markdown → Word/PDF 的输入。
type MarkdownRequest struct {
	Markdown string
	Format   TargetFormat
	// AssetDir 为相对图片资源的基准目录，可为空。
	AssetDir string
}

// DocumentRequest 是 Word/PDF → Markdown 的输入。
type DocumentRequest struct {
	InputPath string
}

// Service 实现转换用例，编排引擎、对话框与文件写入。
type Service struct {
	docx     ports.MarkdownToDocxConverter
	pdf      ports.MarkdownToPdfConverter
	html     ports.MarkdownToHTMLConverter
	epub     ports.MarkdownToEPUBConverter
	toMD     ports.ToMarkdownConverter
	images   ports.ImageConverter
	picker   ports.FilePicker
	writer   ports.FileWriter
	settings ports.SettingsStore
	probes   []ports.EngineProbe
	now      func() time.Time
}

// NewService 组装转换用例。probes 用于向界面报告引擎可用性。
func NewService(
	docx ports.MarkdownToDocxConverter,
	pdf ports.MarkdownToPdfConverter,
	html ports.MarkdownToHTMLConverter,
	epub ports.MarkdownToEPUBConverter,
	toMD ports.ToMarkdownConverter,
	images ports.ImageConverter,
	picker ports.FilePicker,
	writer ports.FileWriter,
	settings ports.SettingsStore,
	probes ...ports.EngineProbe,
) *Service {
	return &Service{
		docx:     docx,
		pdf:      pdf,
		html:     html,
		epub:     epub,
		toMD:     toMD,
		images:   images,
		picker:   picker,
		writer:   writer,
		settings: settings,
		probes:   probes,
		now:      time.Now,
	}
}

// ConvertMarkdown 将 Markdown 转换为 Word/PDF：已设置保存目录时直接落盘，
// 否则请用户选择保存位置。
func (s *Service) ConvertMarkdown(ctx context.Context, req MarkdownRequest) (Result, error) {
	if strings.TrimSpace(req.Markdown) == "" {
		return Result{}, ErrEmptyMarkdown
	}
	if !req.Format.IsDocument() {
		return Result{}, ErrUnsupportedFormat
	}

	opts := ports.ConvertOptions{BaseDir: strings.TrimSpace(req.AssetDir)}

	// 默认文件名优先取 Markdown 文档标题，便于用户直接认出内容。
	title := markdownTitle(req.Markdown)
	if title == "" {
		title = fmt.Sprintf("DocBridge_%s", s.now().Format("20060102_150405"))
	}
	dest, err := s.resolveDestination(ctx, title+req.Format.Extension(), s.settings.Load().LastOutputDir, []ports.FileFilter{
		{DisplayName: req.Format.DisplayName(), Pattern: "*" + req.Format.Extension()},
	})
	if err != nil {
		return Result{}, err
	}
	dest = ensureExtension(dest, req.Format.Extension())

	var out ports.ConversionOutput
	switch req.Format {
	case FormatDocx:
		out, err = s.docx.Convert(ctx, []byte(req.Markdown), opts)
	case FormatPDF:
		out, err = s.pdf.Convert(ctx, []byte(req.Markdown), opts)
	case FormatHTML:
		out, err = s.html.Convert(ctx, []byte(req.Markdown), opts)
	case FormatEPUB:
		out, err = s.epub.Convert(ctx, []byte(req.Markdown), opts)
	}
	if err != nil {
		return Result{}, err
	}
	if len(out.Data) == 0 {
		return Result{}, ErrEmptyOutput
	}

	if err := s.writer.WriteFile(dest, out.Data); err != nil {
		return Result{}, fmt.Errorf("写入文件失败: %w", err)
	}

	dir := filepath.Dir(dest)
	s.updateSettings(func(set *ports.Settings) { set.LastOutputDir = dir })

	return Result{OutputPath: dest, OutputDir: dir, Format: req.Format, Warnings: out.Warnings}, nil
}

// ConvertDocument 将 Word/PDF 提取为 Markdown：已设置保存目录时直接落盘，
// 否则请用户选择保存位置。
func (s *Service) ConvertDocument(ctx context.Context, req DocumentRequest) (Result, error) {
	path := strings.TrimSpace(req.InputPath)
	if path == "" {
		return Result{}, ErrSourceNotFound
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return Result{}, ErrSourceNotFound
	}
	if ext := strings.ToLower(filepath.Ext(path)); !IsSupportedSource(ext) {
		return Result{}, ErrUnsupportedSource
	}

	defaultName := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) + FormatMarkdown.Extension()
	dest, err := s.resolveDestination(ctx, defaultName, s.settings.Load().LastOutputDir, []ports.FileFilter{
		{DisplayName: FormatMarkdown.DisplayName(), Pattern: "*" + FormatMarkdown.Extension()},
	})
	if err != nil {
		return Result{}, err
	}
	dest = ensureExtension(dest, FormatMarkdown.Extension())

	out, err := s.toMD.ConvertFromFile(ctx, path)
	if err != nil {
		return Result{}, err
	}
	if strings.TrimSpace(string(out.Data)) == "" {
		return Result{}, ErrNoTextLayer
	}

	if err := s.writer.WriteFile(dest, out.Data); err != nil {
		return Result{}, fmt.Errorf("写入文件失败: %w", err)
	}

	dir := filepath.Dir(dest)
	s.updateSettings(func(set *ports.Settings) {
		set.LastOutputDir = dir
		set.LastInputDir = filepath.Dir(path)
	})

	return Result{OutputPath: dest, OutputDir: dir, Format: FormatMarkdown, Warnings: out.Warnings}, nil
}

// ChooseOutputDirectory 让用户选择默认保存目录并记住它。
func (s *Service) ChooseOutputDirectory(ctx context.Context) (string, error) {
	dir, err := s.picker.PickDirectory(ctx, s.settings.Load().LastOutputDir)
	if err != nil {
		return "", fmt.Errorf("打开目录对话框失败: %w", err)
	}
	if dir == "" {
		return "", nil
	}
	s.updateSettings(func(set *ports.Settings) { set.LastOutputDir = dir })
	return dir, nil
}

// ChooseAssetDirectory 让用户选择相对图片资源的基准目录并记住它。
func (s *Service) ChooseAssetDirectory(ctx context.Context) (string, error) {
	dir, err := s.picker.PickDirectory(ctx, s.settings.Load().LastAssetDir)
	if err != nil {
		return "", fmt.Errorf("打开目录对话框失败: %w", err)
	}
	if dir == "" {
		return "", nil
	}
	s.updateSettings(func(set *ports.Settings) { set.LastAssetDir = dir })
	return dir, nil
}

// PickInputDocument 让用户选择待转换的 Word/PDF 文件。
func (s *Service) PickInputDocument(ctx context.Context) (PickedFile, error) {
	path, err := s.picker.OpenFile(ctx, s.settings.Load().LastInputDir, []ports.FileFilter{
		{DisplayName: "Word (*.docx)", Pattern: "*.docx"},
		{DisplayName: "PDF (*.pdf)", Pattern: "*.pdf"},
		{DisplayName: "PowerPoint (*.pptx)", Pattern: "*.pptx"},
		{DisplayName: "Excel (*.xlsx; *.xls)", Pattern: "*.xlsx"},
		{DisplayName: "Excel 97-2003 (*.xls)", Pattern: "*.xls"},
		{DisplayName: "HTML (*.html; *.htm)", Pattern: "*.html"},
		{DisplayName: "HTML (*.htm)", Pattern: "*.htm"},
		{DisplayName: "EPUB (*.epub)", Pattern: "*.epub"},
		{DisplayName: "CSV (*.csv)", Pattern: "*.csv"},
	})
	if err != nil {
		return PickedFile{}, fmt.Errorf("打开文件对话框失败: %w", err)
	}
	if path == "" {
		return PickedFile{}, nil
	}

	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return PickedFile{}, ErrSourceNotFound
	}
	s.updateSettings(func(set *ports.Settings) { set.LastInputDir = filepath.Dir(path) })

	return PickedFile{Path: path, Name: filepath.Base(path), Size: info.Size()}, nil
}

// CurrentSettings 返回界面需要展示的设置。
func (s *Service) CurrentSettings() Settings {
	cur := s.settings.Load()
	return Settings{OutputDir: cur.LastOutputDir, AssetDir: cur.LastAssetDir}
}

// SystemStatus 汇总所有引擎的可用状态。
func (s *Service) SystemStatus(ctx context.Context) SystemStatus {
	var reports []EngineReport
	for _, probe := range s.probes {
		for _, info := range probe.Probe(ctx) {
			reports = append(reports, EngineReport{
				Code:      info.Code,
				Name:      info.Name,
				Available: info.Available,
				Detail:    info.Detail,
			})
		}
	}
	return SystemStatus{Engines: reports}
}

func (s *Service) updateSettings(mutate func(*ports.Settings)) {
	cur := s.settings.Load()
	mutate(&cur)
	_ = s.settings.Save(cur)
}

// resolveDestination 决定转换结果的落盘路径。
// 已设置默认保存目录且目录存在时直接返回路径，不再弹出保存对话框；
// 未设置或目录已失效时才退回原生保存对话框（取消时返回 ErrCanceled）。
//
// 直接保存同样发生在转换之前：PDF 的图表渲染会启动无头浏览器，
// 若在原生对话框打开期间有浏览器进程退出，WebView2 会因 MoveFocus
// 失败而直接终止进程（窗口“闪退”）。
func (s *Service) resolveDestination(ctx context.Context, name, defaultDir string, filters []ports.FileFilter) (string, error) {
	if dir := strings.TrimSpace(defaultDir); dir != "" {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return uniquePath(dir, name), nil
		}
	}
	dest, err := s.picker.SaveFile(ctx, name, defaultDir, filters)
	if err != nil {
		return "", fmt.Errorf("打开保存对话框失败: %w", err)
	}
	if dest == "" {
		return "", ErrCanceled
	}
	return dest, nil
}

// uniquePath 在直接保存时避免覆盖已有文件：同名时追加 (2)、(3)…
func uniquePath(dir, name string) string {
	dest := filepath.Join(dir, name)
	if _, err := os.Stat(dest); err != nil {
		return dest
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 2; ; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
		if _, err := os.Stat(candidate); err != nil {
			return candidate
		}
	}
}

// ensureExtension 保证文件名带有目标扩展名。
func ensureExtension(path, ext string) string {
	if strings.EqualFold(filepath.Ext(path), ext) {
		return path
	}
	return strings.TrimSuffix(path, filepath.Ext(path)) + ext
}
