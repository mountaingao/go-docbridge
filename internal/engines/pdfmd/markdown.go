package pdfmd

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

// blockKind 是渲染树的块类型。
type blockKind int

const (
	blockHeading blockKind = iota
	blockParagraph
	blockList
	blockCode
	blockTable
	blockImage
)

// block 是一段待渲染的 Markdown 块。
type block struct {
	kind    blockKind
	level   int
	text    string
	items   []listItem
	code    string
	lang    string
	headers []string
	rows    [][]string
}

// listItem 是列表中的一项，marker 形如 "1." 或 "-"。
type listItem struct {
	marker string
	text   string
}

// dropPageNumbers 去掉页眉页脚里只由数字组成的页码行。
func dropPageNumbers(lines []line, pageHeight float64) []line {
	if pageHeight <= 0 {
		return lines
	}
	kept := lines[:0]
	for _, l := range lines {
		text := l.plainText()
		edge := l.top > pageHeight*0.92 || l.top < pageHeight*0.08
		if edge && isPageNumber(text) {
			continue
		}
		kept = append(kept, l)
	}
	return kept
}

// isPageNumber 判断文本是否只是 1~3 位页码。
func isPageNumber(text string) bool {
	if text == "" || utf8.RuneCountInString(text) > 3 {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// buildBlocks 把行序列切成标题、段落、列表、代码块与表格。
func buildBlocks(lines []line, bodySize float64) []block {
	medianGap := bodyLineGap(lines, bodySize)
	var blocks []block

	for i := 0; i < len(lines); {
		l := lines[i]
		if l.figure != nil {
			blocks = append(blocks, block{kind: blockImage, text: "图表", code: l.figure.dataURI})
			i++
			continue
		}
		if l.plainText() == "" {
			i++
			continue
		}

		if isCodeLine(l, bodySize) {
			j := i
			for j < len(lines) && isCodeLine(lines[j], bodySize) {
				j++
			}
			blocks = append(blocks, makeCodeBlock(lines[i:j]))
			i = j
			continue
		}

		if level := headingLevel(l, bodySize); level > 0 {
			blocks = append(blocks, block{kind: blockHeading, level: level, text: l.plainText()})
			i++
			continue
		}

		if len(splitCells(l)) >= 2 {
			if table, next, ok := buildTable(lines, i, bodySize); ok {
				blocks = append(blocks, table)
				i = next
				continue
			}
		}

		if marker, rest := splitListMarker(l); marker != "" {
			item, next := buildList(lines, i, marker, rest, bodySize, medianGap)
			blocks = append(blocks, item)
			i = next
			continue
		}

		paragraph, next := buildParagraph(lines, i, bodySize, medianGap)
		blocks = append(blocks, paragraph)
		i = next
	}
	return blocks
}

// isCodeLine 判断整行是否等宽字体代码。代码里的中文串会用正文字体，
// 所以允许少量非等宽字形。
func isCodeLine(l line, bodySize float64) bool {
	total, mono := 0, 0
	for _, g := range l.glyphs {
		if strings.TrimSpace(g.text) == "" {
			continue
		}
		total++
		if g.mono {
			mono++
		}
	}
	if total == 0 || float64(mono)/float64(total) < 0.7 {
		return false
	}
	// 表格行里也可能整格都是行内代码，用列间隙把表格排除掉。
	if hasWideGap(l) {
		return false
	}
	return bodySize <= 0 || l.fontSize() <= bodySize*1.05
}

// headingLevel 按字号相对正文的比例推断标题层级，0 表示正文。
func headingLevel(l line, bodySize float64) int {
	if bodySize <= 0 {
		return 0
	}
	switch ratio := l.fontSize() / bodySize; {
	case ratio >= 1.7:
		return 1
	case ratio >= 1.33:
		return 2
	case ratio >= 1.12:
		return 3
	default:
		return 0
	}
}

// bodyLineGap 估计正文行间距，用于区分换行与段落间隔。
func bodyLineGap(lines []line, bodySize float64) float64 {
	var gaps []float64
	for i := 1; i < len(lines); i++ {
		prev, cur := lines[i-1], lines[i]
		if bodySize > 0 &&
			(math.Abs(prev.fontSize()-bodySize) > bodySize*0.05 || math.Abs(cur.fontSize()-bodySize) > bodySize*0.05) {
			continue
		}
		if gap := prev.bottom - cur.top; gap > 0 {
			gaps = append(gaps, gap)
		}
	}
	if len(gaps) == 0 {
		return 0
	}
	sort.Float64s(gaps)
	return gaps[len(gaps)/2]
}

// buildParagraph 收集连续正文行并合并成一个段落。
func buildParagraph(lines []line, start int, bodySize float64, medianGap float64) (block, int) {
	text := renderInline(lines[start].glyphs)
	i := start + 1
	for i < len(lines) {
		if !isParagraphContinuation(lines[i-1], lines[i], bodySize, medianGap) {
			break
		}
		text = joinInline(text, renderInline(lines[i].glyphs))
		i++
	}
	return block{kind: blockParagraph, text: strings.TrimSpace(text)}, i
}

// isParagraphContinuation 判断某行是否仍是上一段正文的续行。
func isParagraphContinuation(prev, cur line, bodySize float64, medianGap float64) bool {
	if cur.figure != nil || cur.plainText() == "" || isCodeLine(cur, bodySize) || headingLevel(cur, bodySize) > 0 {
		return false
	}
	if len(splitCells(cur)) >= 2 {
		return false
	}
	if marker, _ := splitListMarker(cur); marker != "" {
		return false
	}
	if medianGap > 0 {
		gap := prev.bottom - cur.top
		if gap > medianGap*1.9 {
			return false
		}
	}
	return true
}

// splitListMarker 识别「1. 」「- 」这类列表标记，返回标记和剩余字形。
func splitListMarker(l line) (string, []glyph) {
	runes := []rune(strings.TrimLeft(l.plainText(), " "))
	if len(runes) == 0 {
		return "", nil
	}

	var marker string
	width := 0 // 标记及其后空白占用的字符数
	switch {
	case len(runes) >= 2 && isBullet(runes[0]) && runes[1] == ' ':
		marker = "-"
		width = 1
	default:
		digits := 0
		for digits < len(runes) && runes[digits] >= '0' && runes[digits] <= '9' {
			digits++
		}
		if digits == 0 || digits > 3 || digits+1 >= len(runes) {
			return "", nil
		}
		if runes[digits] != '.' && runes[digits] != '、' && runes[digits] != ')' {
			return "", nil
		}
		width = digits + 1
		marker = string(runes[:digits]) + "."
	}

	// 跳过标记后的空白
	for width < len(runes) && runes[width] == ' ' {
		width++
	}
	return marker, dropRunes(l.glyphs, width)
}

// isBullet 判断字符是否是项目符号。Windows 下 Symbol 字体的圆点落在私用区
// （如 U+F0B7），需要一并识别。
func isBullet(r rune) bool {
	switch r {
	case '-', '*', '•', '·', '◦', '▪', '●', '○':
		return true
	}
	return r >= 0xF000 && r <= 0xF0FF
}

// dropRunes 去掉开头 n 个字符对应的字形，必要时截断首个字形。
func dropRunes(glyphs []glyph, n int) []glyph {
	for i, g := range glyphs {
		count := utf8.RuneCountInString(g.text)
		if n >= count {
			n -= count
			continue
		}
		out := make([]glyph, 0, len(glyphs)-i)
		if n > 0 {
			cut := 0
			for j := 0; j < len(g.text); j++ {
				if cut == n {
					g.text = g.text[j:]
					g.left += (g.right - g.left) * float64(n) / float64(count)
					break
				}
				cut++
			}
		}
		out = append(out, g)
		return append(out, glyphs[i+1:]...)
	}
	return nil
}

// buildList 收集一个列表块，包括换行后的续行。
func buildList(lines []line, start int, marker string, rest []glyph, bodySize float64, medianGap float64) (block, int) {
	first := listItem{marker: marker, text: renderInline(rest)}
	items := []listItem{first}
	contentLeft := lines[start].left
	i := start + 1
	for i < len(lines) {
		cur := lines[i]
		// 标题、代码块、表格、图表都会终止列表，避免把下一节当成列表项。
		if cur.figure != nil || headingLevel(cur, bodySize) > 0 || isCodeLine(cur, bodySize) || len(splitCells(cur)) >= 2 {
			break
		}
		if nextMarker, nextRest := splitListMarker(cur); nextMarker != "" {
			items = append(items, listItem{marker: nextMarker, text: renderInline(nextRest)})
			i++
			continue
		}
		if cur.plainText() == "" {
			break
		}
		// 续行：缩进与列表正文一致，且不是新段落
		if cur.left < contentLeft-2 || (medianGap > 0 && lines[i-1].bottom-cur.top > medianGap*1.9) {
			break
		}
		last := &items[len(items)-1]
		last.text = joinInline(last.text, renderInline(cur.glyphs))
		i++
	}
	return block{kind: blockList, items: items}, i
}

// buildTable 从 start 开始拼一张表，返回表格块和下一行下标。
//
// 列基准取自表头，后续行按「字形落在哪一列」分配单元格，这样即使某个单元格
// 内容写满整列、与相邻列只隔很小间隙，也不会被误切。
func buildTable(lines []line, start int, bodySize float64) (block, int, bool) {
	first := splitCells(lines[start])
	if len(first) < 2 || !looksLikeTable(lines, start) {
		return block{}, start, false
	}
	cols := cellLefts(first)
	tableFont := lines[start].fontSize()
	rows := [][]string{rowFromGlyphs(lines[start].glyphs, cols)}

	i := start + 1
	for i < len(lines) {
		l := lines[i]
		if headingLevel(l, bodySize) > 0 {
			break
		}
		cells := splitCells(l)
		if len(cells) == 0 || columnOf(cells[0].left, cols) < 0 {
			break
		}

		if columnOf(cells[0].left, cols) == 0 {
			if !hasWideGap(l) {
				// 单元格内容可能在列内换行回第一列，需要接到上一行首列；
				// 正文段落同样从第一列开始，用右边距与字号区分。
				if !isColumnContinuation(l, cols, tableFont) || len(rows) == 0 {
					break
				}
				last := rows[len(rows)-1]
				last[0] = joinInline(last[0], strings.TrimSpace(renderInlineStyled(l.glyphs, false)))
				i++
				continue
			}
			// 新的一行：必须能覆盖整张表的列
			if !fitsColumns(cells, cols) {
				break
			}
			rows = append(rows, rowFromGlyphs(l.glyphs, cols))
			i++
			continue
		}

		// 续行：单元格内容在列内换行，接到上一行对应列
		if hasWideGap(l) || len(rows) == 0 {
			break
		}
		last := rows[len(rows)-1]
		for k, text := range rowFromGlyphs(l.glyphs, cols) {
			if text != "" {
				last[k] = joinInline(last[k], text)
			}
		}
		i++
	}

	if len(cols) < 2 || len(rows) < 2 {
		return block{}, start, false
	}
	return block{kind: blockTable, headers: rows[0], rows: rows[1:]}, i, true
}

// isColumnContinuation 判断一行是否是首列单元格内容的折行。
func isColumnContinuation(l line, cols []float64, tableFont float64) bool {
	if l.left < cols[0]-2 || l.left > cols[0]+12 {
		return false
	}
	if len(cols) > 1 && l.right > cols[1]-4 {
		return false
	}
	return tableFont <= 0 || math.Abs(l.fontSize()-tableFont) <= tableFont*0.1
}

// looksLikeTable 用下一行确认当前多单元格行不是普通正文。
func looksLikeTable(lines []line, start int) bool {
	if start+1 >= len(lines) {
		return false
	}
	cells := splitCells(lines[start])
	cols := cellLefts(cells)
	next := splitCells(lines[start+1])
	if len(next) == 0 {
		return false
	}
	if columnOf(next[0].left, cols) > 0 && !hasWideGap(lines[start+1]) {
		return true
	}
	return columnOf(next[0].left, cols) == 0 && hasWideGap(lines[start+1]) && fitsColumns(next, cols)
}

// hasWideGap 判断一行里是否存在明显的列间隙，正文不会出现这种间隙。
func hasWideGap(l line) bool {
	threshold := 3 * medianGlyphHeight(l.glyphs)
	if threshold < 6 {
		threshold = 6
	}
	for i := 1; i < len(l.glyphs); i++ {
		if l.glyphs[i].left-l.glyphs[i-1].right > threshold {
			return true
		}
	}
	return false
}

// cellLefts 取单元格左边界作为列基准。
func cellLefts(cells []cell) []float64 {
	lefts := make([]float64, 0, len(cells))
	for _, c := range cells {
		lefts = append(lefts, c.left)
	}
	return lefts
}

// columnOf 返回字形左边界所在的列号，找不到返回 -1。
func columnOf(left float64, cols []float64) int {
	best := -1
	for i, col := range cols {
		if left+10 >= col {
			best = i
		}
	}
	return best
}

// fitsColumns 判断一行的单元格是否能连续覆盖整张表的列。
func fitsColumns(cells []cell, cols []float64) bool {
	if len(cells) == len(cols) {
		return true
	}
	if len(cells) > len(cols) {
		return false
	}
	prevEnd := -1
	merged := false
	for _, c := range cells {
		start := columnOf(c.left, cols)
		end := columnOf(c.right, cols)
		if start < 0 || end < start {
			return false
		}
		if start > prevEnd+1 {
			return false
		}
		if end > start {
			merged = true
		}
		prevEnd = end
	}
	return merged && prevEnd == len(cols)-1
}

// rowFromGlyphs 按列基准把字形分配到各列，返回每列的 Markdown 文本。
func rowFromGlyphs(glyphs []glyph, cols []float64) []string {
	buckets := make([][]glyph, len(cols))
	for _, g := range glyphs {
		if col := columnOf(g.left, cols); col >= 0 {
			buckets[col] = append(buckets[col], g)
		}
	}
	row := make([]string, len(cols))
	for i, bucket := range buckets {
		row[i] = strings.TrimSpace(renderInlineStyled(bucket, false))
	}
	return row
}

// makeCodeBlock 把连续等宽字体行渲染成代码块，保留相对缩进。
//
// PDF 里过长的代码行会被折行，折行后仍回到行首缩进；这里按括号深度把
// 这类续行拼回上一行。
func makeCodeBlock(lines []line) block {
	base := math.Inf(1)
	for _, l := range lines {
		base = math.Min(base, l.left)
	}
	advance := monoAdvance(lines)
	if advance <= 0 {
		advance = 1
	}

	type codeLine struct {
		indent int
		text   string
	}
	entries := make([]codeLine, 0, len(lines))
	for _, l := range lines {
		indent := int(math.Round((l.left - base) / advance))
		if indent < 0 {
			indent = 0
		}
		if indent > 8 {
			indent = 8
		}
		entries = append(entries, codeLine{
			indent: indent,
			text:   strings.TrimRight(concatGlyphs(l.glyphs), " "),
		})
	}

	var b strings.Builder
	depth := 0
	for i, entry := range entries {
		text := entry.text
		if i > 0 && entry.indent == 0 && depth > 0 {
			// 折行续写：拼回上一行
			prev := strings.TrimRight(b.String(), "\n")
			b.Reset()
			b.WriteString(prev)
			if strings.HasSuffix(prev, ",") || strings.HasSuffix(prev, ":") {
				b.WriteString(" ")
			}
			b.WriteString(strings.TrimLeft(text, " "))
		} else {
			b.WriteString(strings.Repeat(" ", entry.indent))
			b.WriteString(text)
		}
		b.WriteString("\n")
		depth += bracketDelta(text)
		if depth < 0 {
			depth = 0
		}
	}

	code := strings.TrimRight(b.String(), "\n")
	return block{kind: blockCode, code: code, lang: codeLanguage(code)}
}

// bracketDelta 统计一行里未闭合的括号数量（忽略字符串内的括号）。
func bracketDelta(line string) int {
	depth := 0
	inString := false
	escaped := false
	for _, r := range line {
		switch {
		case escaped:
			escaped = false
		case r == '\\':
			escaped = true
		case r == '"':
			inString = !inString
		case inString:
		case r == '{' || r == '[':
			depth++
		case r == '}' || r == ']':
			depth--
		}
	}
	return depth
}

// concatGlyphs 直接拼接字形文本，保留原始空格。
func concatGlyphs(glyphs []glyph) string {
	var b strings.Builder
	for _, g := range glyphs {
		b.WriteString(g.text)
	}
	return b.String()
}

// monoAdvance 估计等宽字体的字符步进宽度。
func monoAdvance(lines []line) float64 {
	var diffs []float64
	for _, l := range lines {
		for i := 1; i < len(l.glyphs); i++ {
			if d := l.glyphs[i].left - l.glyphs[i-1].left; d > 0.5 && d < 30 {
				diffs = append(diffs, d)
			}
		}
	}
	if len(diffs) == 0 {
		return 0
	}
	sort.Float64s(diffs)
	return diffs[len(diffs)/2]
}

// codeLanguage 根据首字符猜测代码块语言。
func codeLanguage(code string) string {
	trimmed := strings.TrimSpace(code)
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return "json"
	}
	return ""
}

// renderBlocks 把块序列渲染成 Markdown 文本。
func renderBlocks(blocks []block) string {
	parts := make([]string, 0, len(blocks))
	for _, b := range blocks {
		switch b.kind {
		case blockHeading:
			parts = append(parts, strings.Repeat("#", b.level)+" "+b.text)
		case blockParagraph:
			if text := strings.TrimSpace(b.text); text != "" {
				parts = append(parts, text)
			}
		case blockList:
			parts = append(parts, renderList(b.items))
		case blockCode:
			parts = append(parts, "```"+b.lang+"\n"+b.code+"\n```")
		case blockTable:
			parts = append(parts, renderTable(b.headers, b.rows))
		case blockImage:
			parts = append(parts, "!["+b.text+"]("+b.code+")")
		}
	}
	return strings.Join(parts, "\n\n")
}

// renderList 渲染列表，每项一行。
func renderList(items []listItem) string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		lines = append(lines, item.marker+" "+strings.TrimSpace(item.text))
	}
	return strings.Join(lines, "\n")
}

// renderTable 渲染 GitHub 风格表格。
func renderTable(headers []string, rows [][]string) string {
	var b strings.Builder
	b.WriteString("| " + strings.Join(escapeCells(headers), " | ") + " |\n")
	sep := make([]string, len(headers))
	for i := range sep {
		sep[i] = "---"
	}
	b.WriteString("| " + strings.Join(sep, " | ") + " |")
	for _, row := range rows {
		b.WriteString("\n| " + strings.Join(escapeCells(row), " | ") + " |")
	}
	return b.String()
}

// escapeCells 去掉单元格内的换行并转义竖线。
func escapeCells(cells []string) []string {
	out := make([]string, len(cells))
	for i, c := range cells {
		c = strings.ReplaceAll(c, "\n", " ")
		out[i] = strings.ReplaceAll(c, "|", "\\|")
	}
	return out
}
