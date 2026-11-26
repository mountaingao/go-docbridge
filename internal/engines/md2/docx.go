package md2

import (
	"context"

	"docbridge/internal/ports"
)

// DocxConverter 实现 ports.MarkdownToDocxConverter。
type DocxConverter struct {
	runner *Runner
}

// NewDocxConverter 基于共享的 md2 Runner 构建 Word 转换器。
func NewDocxConverter(runner *Runner) *DocxConverter {
	return &DocxConverter{runner: runner}
}

// Convert 将 Markdown 转换为 .docx 字节流，Mermaid 图表会被渲染为内嵌 PNG。
func (c *DocxConverter) Convert(ctx context.Context, markdown []byte, opts ports.ConvertOptions) (ports.ConversionOutput, error) {
	return c.runner.convert(ctx, markdown, "docx", opts)
}

// Probe 报告 md2 与浏览器的可用状态。
func (c *DocxConverter) Probe(ctx context.Context) []ports.EngineInfo {
	return c.runner.Probe(ctx)
}
