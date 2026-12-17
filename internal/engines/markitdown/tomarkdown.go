// Package markitdown 封装 conductor-oss/markitdown，实现 Word/PDF → Markdown。
//
// markitdown 是纯 Go 库：PDF 解析通过内嵌的 PDFium WebAssembly 完成，
// 不依赖 CGO、Office 或外部运行时，符合单二进制分发的要求。
package markitdown

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	markitdownlib "github.com/conductor-oss/markitdown"

	"docbridge/internal/engines/pdfmd"
	"docbridge/internal/ports"
)

// Converter 实现 ports.ToMarkdownConverter。
type Converter struct{}

// New 创建反向转换适配器。
func New() *Converter {
	return &Converter{}
}

// ConvertFromFile 读取本地文档并返回提取出的 Markdown。
//
// PDF 走自研的 pdfmd：markitdown 的行聚类对中文排版不友好，会把标点拆成
// 独立行、把表格塌成散行；其余格式仍由 markitdown 处理。
func (c *Converter) ConvertFromFile(ctx context.Context, filePath string) (ports.ConversionOutput, error) {
	if err := ctx.Err(); err != nil {
		return ports.ConversionOutput{}, err
	}
	if _, err := os.Stat(filePath); err != nil {
		return ports.ConversionOutput{}, fmt.Errorf("读取待转换文件失败: %w", err)
	}

	if strings.EqualFold(filepath.Ext(filePath), ".pdf") {
		data, err := pdfmd.Extract(ctx, filePath)
		if err != nil {
			return ports.ConversionOutput{}, fmt.Errorf("解析文档失败: %w", err)
		}
		return ports.ConversionOutput{Data: data}, nil
	}

	result, err := markitdownlib.New().ConvertFile(filePath)
	if err != nil {
		return ports.ConversionOutput{}, fmt.Errorf("解析文档失败: %w", err)
	}

	return ports.ConversionOutput{Data: []byte(result.Markdown)}, nil
}

// Probe 报告反向转换引擎状态。
func (c *Converter) Probe(ctx context.Context) []ports.EngineInfo {
	return []ports.EngineInfo{{
		Code:      "markitdown",
		Name:      "markitdown",
		Available: true,
	}}
}
