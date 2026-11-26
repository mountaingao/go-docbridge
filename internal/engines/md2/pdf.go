package md2

import (
	"context"

	"docbridge/internal/ports"
)

// PdfConverter 实现 ports.MarkdownToPdfConverter。
type PdfConverter struct {
	runner *Runner
}

// NewPdfConverter 基于共享的 md2 Runner 构建 PDF 转换器。
func NewPdfConverter(runner *Runner) *PdfConverter {
	return &PdfConverter{runner: runner}
}

// Convert 将 Markdown 转换为 PDF 字节流。
func (c *PdfConverter) Convert(ctx context.Context, markdown []byte, opts ports.ConvertOptions) (ports.ConversionOutput, error) {
	return c.runner.convert(ctx, markdown, "pdf", opts)
}
