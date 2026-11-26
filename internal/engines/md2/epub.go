package md2

import (
	"context"

	"docbridge/internal/ports"
)

// EPUBConverter 实现 ports.MarkdownToEPUBConverter。
type EPUBConverter struct {
	runner *Runner
}

// NewEPUBConverter 基于共享的 md2 Runner 构建 EPUB 转换器。
func NewEPUBConverter(runner *Runner) *EPUBConverter {
	return &EPUBConverter{runner: runner}
}

// Convert 将 Markdown 转换为 EPUB 电子书。
func (c *EPUBConverter) Convert(ctx context.Context, markdown []byte, opts ports.ConvertOptions) (ports.ConversionOutput, error) {
	return c.runner.convert(ctx, markdown, "epub", opts)
}
