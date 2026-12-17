// Package pdfmd 把 PDF 文本层还原成 Markdown。
//
// markitdown 自带的 PDF 提取按行首字形的 top 值做固定容差聚类，遇到中文排版
// （标点、行内代码与正文基线不一致）会把一行拆成多行并打乱顺序，表格也会
// 塌成散行。这里基于 PDFium 的结构化文本（字形坐标 + 字体信息）重新做行聚类、
// 单元格切分，再还原标题、段落、列表、代码块与表格。
package pdfmd

import (
	"context"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
)

// page 保存一页的字形集合与页面尺寸。
type page struct {
	width  float64
	height float64
	glyphs []glyph
}

var (
	poolOnce sync.Once
	pool     pdfium.Pool
	poolErr  error
)

// Extract 读取 PDF 文本层并还原为 Markdown。
func Extract(ctx context.Context, path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 PDF 失败: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	instance, err := getInstance()
	if err != nil {
		return nil, err
	}
	defer instance.Close()

	doc, err := instance.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		return nil, fmt.Errorf("打开 PDF 失败: %w", err)
	}
	defer instance.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})

	count, err := instance.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil {
		return nil, fmt.Errorf("读取 PDF 页数失败: %w", err)
	}

	pages := make([]page, 0, count.PageCount)
	for i := 0; i < count.PageCount; i++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		p, err := collectPage(instance, doc.Document, i)
		if err != nil {
			return nil, err
		}
		pages = append(pages, p)
	}

	bodySize := detectBodySize(pages)
	// 表格、代码块、段落可能跨页，先把所有页的行拼成一个序列再统一还原。
	var lines []line
	for i, p := range pages {
		pageLines := dropPageNumbers(groupLines(p.glyphs), p.height)
		// 文字层拿不到图，这里把「文字之间的大块空白」按 144DPI 渲染成 PNG 内嵌。
		lines = append(lines, attachFigures(instance, doc.Document, i, p, pageLines)...)
	}
	out := renderBlocks(buildBlocks(lines, bodySize))
	if strings.TrimSpace(out) == "" {
		out = "[No readable text content found in PDF]"
	}
	return []byte(strings.TrimSpace(out) + "\n"), nil
}

// getInstance 复用同一个 PDFium WebAssembly 池，避免每次转换都重新初始化。
func getInstance() (pdfium.Pdfium, error) {
	poolOnce.Do(func() {
		pool, poolErr = webassembly.Init(webassembly.Config{MinIdle: 1, MaxIdle: 1, MaxTotal: 1})
	})
	if poolErr != nil {
		return nil, fmt.Errorf("初始化 PDF 引擎失败: %w", poolErr)
	}
	instance, err := pool.GetInstance(30 * time.Second)
	if err != nil {
		return nil, fmt.Errorf("获取 PDF 引擎实例失败: %w", err)
	}
	return instance, nil
}

// collectPage 读取一页的结构化文本并按字形保存。
func collectPage(instance pdfium.Pdfium, document references.FPDF_DOCUMENT, index int) (page, error) {
	p := page{}
	if size, err := instance.FPDF_GetPageSizeByIndex(&requests.FPDF_GetPageSizeByIndex{
		Document: document,
		Index:    index,
	}); err == nil {
		p.width, p.height = size.Width, size.Height
	}

	structured, err := instance.GetPageTextStructured(&requests.GetPageTextStructured{
		Page: requests.Page{
			ByIndex: &requests.PageByIndex{Document: document, Index: index},
		},
		Mode:                   requests.GetPageTextStructuredModeRects,
		CollectFontInformation: true,
	})
	if err != nil {
		return p, fmt.Errorf("读取 PDF 第 %d 页文本失败: %w", index+1, err)
	}

	for _, r := range structured.Rects {
		if strings.TrimSpace(r.Text) == "" {
			continue
		}
		g := glyph{
			text:   r.Text,
			left:   r.PointPosition.Left,
			right:  r.PointPosition.Right,
			top:    r.PointPosition.Top,
			bottom: r.PointPosition.Bottom,
		}
		if r.FontInformation != nil {
			g.size = r.FontInformation.Size
			g.font = r.FontInformation.Name
			g.bold = r.FontInformation.Weight >= 600 || fontIsBold(g.font)
			g.mono = fontIsMono(g.font)
		}
		p.glyphs = append(p.glyphs, g)
	}
	return p, nil
}

// detectBodySize 用加权众数估计正文字号，作为标题层级与代码块的基准。
func detectBodySize(pages []page) float64 {
	counts := map[float64]int{}
	for _, p := range pages {
		for _, g := range p.glyphs {
			text := strings.TrimSpace(g.text)
			if text == "" || g.mono {
				continue
			}
			counts[roundSize(g.size)] += utf8.RuneCountInString(text)
		}
	}
	return weightedMode(counts)
}

// roundSize 统一字号精度，避免浮点误差把同一种字号拆成多个桶。
func roundSize(size float64) float64 {
	return math.Round(size*2) / 2
}

// weightedMode 返回计数最大的键；计数相同时取较大的字号。
func weightedMode(counts map[float64]int) float64 {
	best, bestCount := 0.0, 0
	for size, count := range counts {
		if count > bestCount || (count == bestCount && size > best) {
			best, bestCount = size, count
		}
	}
	return best
}

// fontIsBold 判断字体名是否表示粗体。
func fontIsBold(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "bold") ||
		strings.Contains(lower, "medi") ||
		strings.HasSuffix(lower, "-bd") ||
		strings.HasSuffix(lower, "bd")
}

// fontIsMono 判断字体名是否表示等宽字体。
func fontIsMono(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "mono") ||
		strings.Contains(lower, "courier") ||
		strings.Contains(lower, "consola") ||
		strings.HasPrefix(lower, "cmtt") ||
		strings.Contains(lower, "typewriter")
}
