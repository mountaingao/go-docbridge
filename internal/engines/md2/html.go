package md2

import (
	"context"

	"docbridge/internal/ports"
)

// HTMLConverter 实现 ports.MarkdownToHTMLConverter。
type HTMLConverter struct {
	runner *Runner
}

// NewHTMLConverter 基于共享的 md2 Runner 构建 HTML 转换器。
func NewHTMLConverter(runner *Runner) *HTMLConverter {
	return &HTMLConverter{runner: runner}
}

// Convert 将 Markdown 转换为单文件 HTML（本地图片以内联 data URI 嵌入）。
func (c *HTMLConverter) Convert(ctx context.Context, markdown []byte, opts ports.ConvertOptions) (ports.ConversionOutput, error) {
	return c.runner.convert(ctx, markdown, "html", opts)
}
