package md2

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// md2 产出的 docx 有两处排版问题，这里在产物上做一次轻量修补：
//  1. 表格各列等宽（9360/列数），内容多的列被挤得很窄；
//  2. 图片独占一页，与它上方的标题分页。
//
// 修补只改 word/document.xml，不触碰其它 zip 部件。

// docxContentWidth 是 md2 页面内容宽度（9360 twips，Letter + 1 英寸页边距）。
const docxContentWidth = 9360

// minColumnWidth 是每列的最小宽度，避免短列被压成一条缝。
const minColumnWidth = 1000

var (
	tableBlockPattern = regexp.MustCompile(`(?s)<w:tbl>.*?</w:tbl>`)
	tableGridPattern  = regexp.MustCompile(`(?s)<w:tblGrid>.*?</w:tblGrid>`)
	tableRowPattern   = regexp.MustCompile(`(?s)<w:tr>.*?</w:tr>`)
	tableCellPattern  = regexp.MustCompile(`(?s)<w:tc>.*?</w:tc>`)
	cellTextPattern   = regexp.MustCompile(`(?s)<w:t(?:\s[^>]*)?>(.*?)</w:t>`)
	paragraphPattern  = regexp.MustCompile(`(?s)<w:p(?:\s[^>]*)?>.*?</w:p>`)
)

// polishDocx 重写 docx 包内的 document.xml，改善表格列宽与图片分页。
// 解析失败时抛错，由调用方决定是否回退到原始产物。
func polishDocx(data []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		if f.Name == "word/document.xml" {
			content = []byte(polishDocumentXML(string(content)))
		}
		w, err := zw.Create(f.Name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(content); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// polishDocumentXML 对 document.xml 做表格列宽与图片保持的修补。
func polishDocumentXML(doc string) string {
	doc = widenTables(doc)
	return keepImagesWithPreviousParagraph(doc)
}

// widenTables 按各列内容宽度按比例分配整页宽度，让长文本列不再被挤窄。
func widenTables(doc string) string {
	tableSpans := tableBlockPattern.FindAllStringIndex(doc, -1)
	if len(tableSpans) == 0 {
		return doc
	}

	var out strings.Builder
	last := 0
	for _, span := range tableSpans {
		out.WriteString(doc[last:span[0]])
		out.WriteString(widenTable(doc[span[0]:span[1]]))
		last = span[1]
	}
	out.WriteString(doc[last:])
	return out.String()
}

// widenTable 重写单个表格的宽度信息。
func widenTable(table string) string {
	widths := columnWidths(table)
	if len(widths) == 0 {
		return table
	}

	total := 0
	for _, w := range widths {
		total += w
	}

	table = strings.Replace(table,
		`<w:tblW w:w="0" w:type="auto"/>`,
		fmt.Sprintf(`<w:tblW w:w="%d" w:type="dxa"/>`, total), 1)
	if !strings.Contains(table, "<w:tblLayout") {
		table = strings.Replace(table, `</w:tblBorders>`,
			`</w:tblBorders><w:tblLayout w:type="fixed"/>`, 1)
	}

	var grid strings.Builder
	grid.WriteString("<w:tblGrid>")
	for _, w := range widths {
		fmt.Fprintf(&grid, `<w:gridCol w:w="%d"/>`, w)
	}
	grid.WriteString("</w:tblGrid>")
	table = tableGridPattern.ReplaceAllLiteralString(table, grid.String())

	col := 0
	table = tableCellPattern.ReplaceAllStringFunc(table, func(cell string) string {
		width := widths[col%len(widths)]
		col++
		return strings.Replace(cell,
			`<w:tcW w:w="0" w:type="auto"/>`,
			fmt.Sprintf(`<w:tcW w:w="%d" w:type="dxa"/>`, width), 1)
	})
	return table
}

// columnWidths 计算表格每列应有的宽度（twips），总和为整页内容宽度。
func columnWidths(table string) []int {
	var maxima []int
	for _, row := range tableRowPattern.FindAllString(table, -1) {
		for i, cell := range tableCellPattern.FindAllString(row, -1) {
			width := displayWidth(cellText(cell))
			if i >= len(maxima) {
				maxima = append(maxima, width)
			} else if width > maxima[i] {
				maxima[i] = width
			}
		}
	}
	if len(maxima) == 0 {
		return nil
	}

	// 每列先保留最小宽度，剩余宽度按内容长度分配。
	if len(maxima)*minColumnWidth >= docxContentWidth {
		widths := make([]int, len(maxima))
		for i := range widths {
			widths[i] = docxContentWidth / len(maxima)
		}
		widths[len(widths)-1] += docxContentWidth - widths[0]*len(widths)
		return widths
	}

	remaining := docxContentWidth - len(maxima)*minColumnWidth
	weights := make([]int, len(maxima))
	sumWeights := 0
	for i, w := range maxima {
		weights[i] = w + 2
		sumWeights += weights[i]
	}

	widths := make([]int, len(maxima))
	assigned := 0
	for i := range widths {
		widths[i] = minColumnWidth + remaining*weights[i]/sumWeights
		assigned += widths[i]
	}
	widths[len(widths)-1] += docxContentWidth - assigned
	return widths
}

// cellText 提取单元格里的纯文本。
func cellText(cell string) string {
	var text strings.Builder
	for _, m := range cellTextPattern.FindAllStringSubmatch(cell, -1) {
		if len(m) > 1 {
			text.WriteString(xmlUnescape(m[1]))
		}
	}
	return text.String()
}

// displayWidth 按半角字符估算显示宽度，中日韩等宽字符按 2 计。
func displayWidth(text string) int {
	width := 0
	for _, r := range text {
		switch {
		case r == '\u3000':
			width += 2
		case r > 0x2E80:
			width += 2
		default:
			width++
		}
	}
	return width
}

// keepImagesWithPreviousParagraph 给图片所在段落的上一段加 keepNext，
// 让标题与图片留在同一页，而不是图片被推到下一页。
func keepImagesWithPreviousParagraph(doc string) string {
	paragraphs := paragraphPattern.FindAllStringIndex(doc, -1)
	if len(paragraphs) == 0 {
		return doc
	}
	tableSpans := tableBlockPattern.FindAllStringIndex(doc, -1)

	type insertion struct {
		at   int
		text string
	}
	var insertions []insertion

	for i := 1; i < len(paragraphs); i++ {
		current := doc[paragraphs[i][0]:paragraphs[i][1]]
		if !strings.Contains(current, "<w:drawing") {
			continue
		}
		if inSpans(paragraphs[i][0], tableSpans) || inSpans(paragraphs[i-1][0], tableSpans) {
			continue
		}
		if at, text, ok := keepNextInsertion(paragraphs[i-1][0], doc[paragraphs[i-1][0]:paragraphs[i-1][1]]); ok {
			insertions = append(insertions, insertion{at: at, text: text})
		}
	}
	if len(insertions) == 0 {
		return doc
	}

	// 按段落顺序前向插入。
	var out strings.Builder
	last := 0
	for _, ins := range insertions {
		out.WriteString(doc[last:ins.at])
		out.WriteString(ins.text)
		last = ins.at
	}
	out.WriteString(doc[last:])
	return out.String()
}

// keepNextInsertion 计算在段落中插入 <w:keepNext/> 的位置与文本。
// 已有 keepNext 或段落结构异常时返回 ok=false。
func keepNextInsertion(offset int, paragraph string) (int, string, bool) {
	if strings.Contains(paragraph, "<w:keepNext") {
		return 0, "", false
	}
	if openEnd := strings.Index(paragraph, "<w:pPr>"); openEnd >= 0 {
		at := offset + openEnd + len("<w:pPr>")
		if style := strings.Index(paragraph[openEnd:], "<w:pStyle"); style >= 0 {
			if end := strings.Index(paragraph[openEnd+style:], "/>"); end >= 0 {
				at = offset + openEnd + style + end + len("/>")
			}
		}
		return at, "<w:keepNext/>", true
	}
	// 没有 pPr：在段落的开始标签后补一个只含 keepNext 的 pPr。
	open := strings.Index(paragraph, ">")
	if open < 0 {
		return 0, "", false
	}
	return offset + open + 1, "<w:pPr><w:keepNext/></w:pPr>", true
}

// inSpans 判断位置是否落在给定的区间内。
func inSpans(pos int, spans [][]int) bool {
	for _, span := range spans {
		if pos >= span[0] && pos < span[1] {
			return true
		}
	}
	return false
}

// xmlUnescape 还原单元格文本中的 XML 实体。
var xmlUnescapes = strings.NewReplacer(
	"&lt;", "<",
	"&gt;", ">",
	"&quot;", `"`,
	"&apos;", "'",
	"&amp;", "&",
)

func xmlUnescape(text string) string {
	return xmlUnescapes.Replace(text)
}
