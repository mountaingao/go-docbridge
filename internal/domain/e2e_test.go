package domain

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docbridge/internal/adapters/config"
	"docbridge/internal/adapters/filesystem"
	"docbridge/internal/engines/imageconv"
	markitdownengine "docbridge/internal/engines/markitdown"
	md2engine "docbridge/internal/engines/md2"
)

// TestEndToEndMarkdownRoundTrip 使用真实的 md2 与 markitdown 引擎，
// 覆盖“粘贴 Markdown → Word → 再提取回 Markdown”的完整链路。
func TestEndToEndMarkdownRoundTrip(t *testing.T) {
	runner := md2engine.New()
	if !runner.Available() {
		t.Skip("未安装 md2（go install github.com/rapatao/md2@latest），跳过端到端测试")
	}

	dir := t.TempDir()
	picker := &fakePicker{savePath: filepath.Join(dir, "roundtrip.docx")}
	service := NewService(
		md2engine.NewDocxConverter(runner),
		md2engine.NewPdfConverter(runner),
		md2engine.NewHTMLConverter(runner),
		md2engine.NewEPUBConverter(runner),
		markitdownengine.New(),
		imageconv.New(),
		picker,
		filesystem.NewWriter(),
		config.NewStoreAt(filepath.Join(dir, "config.json")),
	)

	ctx := context.Background()
	markdown := "# 端到端测试\n\n这是正文段落。\n\n```mermaid\nflowchart LR\n    A[输入] --> B[输出]\n```\n"

	forward, err := service.ConvertMarkdown(ctx, MarkdownRequest{Markdown: markdown, Format: FormatDocx})
	if err != nil {
		t.Fatalf("正向转换失败: %v", err)
	}
	if info, err := os.Stat(forward.OutputPath); err != nil || info.Size() == 0 {
		t.Fatalf("Word 文件未落盘: %v", err)
	}

	picker.savePath = filepath.Join(dir, "roundtrip.md")
	reverse, err := service.ConvertDocument(ctx, DocumentRequest{InputPath: forward.OutputPath})
	if err != nil {
		t.Fatalf("反向转换失败: %v", err)
	}

	data, err := os.ReadFile(reverse.OutputPath)
	if err != nil {
		t.Fatalf("读取 Markdown 失败: %v", err)
	}
	if !strings.Contains(string(data), "端到端测试") || !strings.Contains(string(data), "这是正文段落") {
		t.Errorf("往返后内容丢失:\n%s", data)
	}

	settings := service.CurrentSettings()
	if settings.OutputDir != dir {
		t.Errorf("应记住最近保存目录，实际: %q", settings.OutputDir)
	}
}

func TestEndToEndHTMLRoundTripAndEPUB(t *testing.T) {
	runner := md2engine.New()
	if !runner.Available() {
		t.Skip("未安装 md2，跳过 HTML/EPUB 端到端测试")
	}

	dir := t.TempDir()
	picker := &fakePicker{savePath: filepath.Join(dir, "page.html")}
	service := NewService(
		md2engine.NewDocxConverter(runner),
		md2engine.NewPdfConverter(runner),
		md2engine.NewHTMLConverter(runner),
		md2engine.NewEPUBConverter(runner),
		markitdownengine.New(),
		imageconv.New(),
		picker,
		filesystem.NewWriter(),
		config.NewStoreAt(filepath.Join(dir, "config.json")),
	)
	ctx := context.Background()

	html, err := service.ConvertMarkdown(ctx, MarkdownRequest{
		Markdown: "# Web 页面\n\nHTML 转换正文。\n",
		Format:   FormatHTML,
	})
	if err != nil {
		t.Fatalf("HTML 转换失败: %v", err)
	}
	data, err := os.ReadFile(html.OutputPath)
	if err != nil || !strings.Contains(strings.ToLower(string(data)), "<html") {
		t.Fatalf("HTML 产物不正确: %v", err)
	}

	picker.savePath = filepath.Join(dir, "page.md")
	reverse, err := service.ConvertDocument(ctx, DocumentRequest{InputPath: html.OutputPath})
	if err != nil {
		t.Fatalf("HTML 反向转换失败: %v", err)
	}
	markdown, err := os.ReadFile(reverse.OutputPath)
	if err != nil || !strings.Contains(string(markdown), "Web 页面") {
		t.Errorf("HTML 往返内容丢失: %v\n%s", err, markdown)
	}

	picker.savePath = filepath.Join(dir, "book.epub")
	epub, err := service.ConvertMarkdown(ctx, MarkdownRequest{Markdown: "# 电子书\n\n章节内容。\n", Format: FormatEPUB})
	if err != nil {
		t.Fatalf("EPUB 转换失败: %v", err)
	}
	epubData, err := os.ReadFile(epub.OutputPath)
	if err != nil || len(epubData) < 4 || string(epubData[:4]) != "PK\x03\x04" {
		t.Fatalf("EPUB 产物不正确: %v", err)
	}
}

func TestEndToEndMarkdownToPDF(t *testing.T) {
	runner := md2engine.New()
	if !runner.Available() {
		t.Skip("未安装 md2，跳过 PDF 端到端测试")
	}

	dir := t.TempDir()
	picker := &fakePicker{savePath: filepath.Join(dir, "report.pdf")}
	service := NewService(
		md2engine.NewDocxConverter(runner),
		md2engine.NewPdfConverter(runner),
		md2engine.NewHTMLConverter(runner),
		md2engine.NewEPUBConverter(runner),
		markitdownengine.New(),
		imageconv.New(),
		picker,
		filesystem.NewWriter(),
		config.NewStoreAt(filepath.Join(dir, "config.json")),
	)

	result, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{
		Markdown: "# PDF 输出测试\n\n- 条目一\n- 条目二\n",
		Format:   FormatPDF,
	})
	if err != nil {
		t.Fatalf("PDF 转换失败: %v", err)
	}

	data, err := os.ReadFile(result.OutputPath)
	if err != nil {
		t.Fatalf("读取 PDF 失败: %v", err)
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatalf("产物不是有效的 PDF")
	}
}
