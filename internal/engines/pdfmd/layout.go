package pdfmd

import (
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// glyph 是 PDFium 给出的一个文本片段（通常是单个字符）。
type glyph struct {
	text   string
	left   float64
	right  float64
	top    float64
	bottom float64
	size   float64
	font   string
	mono   bool
	bold   bool
}

// height 返回字形高度，缺失时给一个下限避免除零。
func (g glyph) height() float64 {
	if h := g.top - g.bottom; h > 0.5 {
		return h
	}
	return 0.5
}

// line 是按基线聚类后的一行，glyphs 已按从左到右排序。
// figure 非空时表示这是一张图表图片（占据一段没有文字的版面）。
type line struct {
	glyphs []glyph
	top    float64
	bottom float64
	left   float64
	right  float64
	figure *figure
}

// grow 合并字形的包围盒。
func (l *line) grow(g glyph) {
	l.top = math.Max(l.top, g.top)
	l.bottom = math.Min(l.bottom, g.bottom)
	l.left = math.Min(l.left, g.left)
	l.right = math.Max(l.right, g.right)
}

// fontSize 返回该行占字符最多的字号。
func (l line) fontSize() float64 {
	counts := map[float64]int{}
	for _, g := range l.glyphs {
		if text := strings.TrimSpace(g.text); text != "" {
			counts[roundSize(g.size)] += utf8.RuneCountInString(text)
		}
	}
	return weightedMode(counts)
}

// plainText 返回不带任何 Markdown 标记的纯文本。
func (l line) plainText() string {
	var b strings.Builder
	for _, g := range l.glyphs {
		b.WriteString(g.text)
	}
	return collapseSpaces(b.String())
}

// groupLines 按垂直区间的重叠把字形聚成行。
//
// 不能用「行首字形的 top 相等」判断：中文标点、引号、下划线的上下边界与
// 正文差别很大，按 top 固定容差会把它们甩到独立行。这里改成判断垂直区间：
// 与行区间有重叠，或与行区间距离很近（下划线落在基线下方）就归入该行。
func groupLines(glyphs []glyph) []line {
	if len(glyphs) == 0 {
		return nil
	}

	sorted := make([]glyph, len(glyphs))
	copy(sorted, glyphs)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].top != sorted[j].top {
			return sorted[i].top > sorted[j].top
		}
		return sorted[i].left < sorted[j].left
	})

	lines := make([]line, 0, len(sorted)/8+1)
	for _, g := range sorted {
		best, bestScore, merged := -1, math.Inf(-1), false
		for i := range lines {
			if score, ok := lineScore(g, lines[i]); ok && score > bestScore {
				best, bestScore, merged = i, score, true
			}
		}
		if merged {
			lines[best].glyphs = append(lines[best].glyphs, g)
			lines[best].grow(g)
			continue
		}
		lines = append(lines, line{
			glyphs: []glyph{g},
			top:    g.top,
			bottom: g.bottom,
			left:   g.left,
			right:  g.right,
		})
	}

	for i := range lines {
		sort.SliceStable(lines[i].glyphs, func(a, b int) bool {
			return lines[i].glyphs[a].left < lines[i].glyphs[b].left
		})
	}
	sort.SliceStable(lines, func(i, j int) bool {
		return lines[i].top > lines[j].top
	})
	return lines
}

// lineScore 计算字形与行的贴合度。
//
// 垂直区间有重叠即归入该行；下划线这类落在基线下方、高度很小的笔画没有
// 重叠，只有「高度远小于行高且贴着行底」时才并入，避免把上下相邻的行粘连。
func lineScore(g glyph, l line) (float64, bool) {
	overlap := math.Min(g.top, l.top) - math.Max(g.bottom, l.bottom)
	if overlap >= 0 {
		return overlap, true
	}
	lineHeight := l.top - l.bottom
	if lineHeight <= 0 {
		return 0, false
	}
	if g.height() <= lineHeight*0.4 && g.bottom >= l.bottom-lineHeight*0.4 {
		return overlap, true
	}
	return 0, false
}

// cell 是表格行里按列间隙切出来的一格。
type cell struct {
	glyphs []glyph
	left   float64
	right  float64
}

// text 渲染单元格内容（保留行内代码，表格里不额外加粗）。
func (c cell) text() string {
	return strings.TrimSpace(renderInlineStyled(c.glyphs, false))
}

// plain 返回单元格纯文本，便于识别页码、列表编号等。
func (c cell) plain() string {
	var b strings.Builder
	for _, g := range c.glyphs {
		b.WriteString(g.text)
	}
	return collapseSpaces(b.String())
}

// splitCells 按明显的水平间隙把一行切成单元格。
func splitCells(l line) []cell {
	if len(l.glyphs) == 0 {
		return nil
	}
	threshold := 3 * medianGlyphHeight(l.glyphs)
	if threshold < 6 {
		threshold = 6
	}

	var cells []cell
	start := 0
	for i := 1; i < len(l.glyphs); i++ {
		if l.glyphs[i].left-l.glyphs[i-1].right > threshold {
			cells = append(cells, newCell(l.glyphs[start:i]))
			start = i
		}
	}
	cells = append(cells, newCell(l.glyphs[start:]))
	return cells
}

// newCell 用一组连续字形构造单元格。
func newCell(glyphs []glyph) cell {
	c := cell{glyphs: glyphs, left: glyphs[0].left, right: glyphs[0].right}
	for _, g := range glyphs[1:] {
		c.left = math.Min(c.left, g.left)
		c.right = math.Max(c.right, g.right)
	}
	return c
}

// medianGlyphHeight 返回行内字形的中位高度，作为切分单元格的尺度。
func medianGlyphHeight(glyphs []glyph) float64 {
	heights := make([]float64, 0, len(glyphs))
	for _, g := range glyphs {
		heights = append(heights, g.height())
	}
	sort.Float64s(heights)
	return heights[len(heights)/2]
}

// renderInline 把字形还原成带行内格式的 Markdown。
func renderInline(glyphs []glyph) string {
	return renderInlineStyled(glyphs, true)
}

// renderInlineStyled 渲染行内内容；emphasis 为 false 时忽略粗体/斜体标记。
func renderInlineStyled(glyphs []glyph, emphasis bool) string {
	type run struct {
		text       string
		mono, bold bool
		italic     bool
	}
	var runs []run
	for _, g := range glyphs {
		if g.text == "" {
			continue
		}
		r := run{text: g.text, mono: g.mono, bold: g.bold, italic: fontIsItalic(g.font)}
		if len(runs) > 0 {
			prev := &runs[len(runs)-1]
			if prev.mono == r.mono && prev.bold == r.bold && prev.italic == r.italic {
				prev.text += r.text
				continue
			}
		}
		runs = append(runs, r)
	}

	var b strings.Builder
	for _, r := range runs {
		core := strings.TrimSpace(r.text)
		if core == "" {
			b.WriteString(r.text)
			continue
		}
		idx := strings.Index(r.text, core)
		b.WriteString(r.text[:idx])
		switch {
		case r.mono:
			b.WriteString(codeSpan(core))
		case !emphasis:
			b.WriteString(core)
		case r.bold && r.italic:
			b.WriteString("***" + core + "***")
		case r.bold:
			b.WriteString("**" + core + "**")
		case r.italic:
			b.WriteString("*" + core + "*")
		default:
			b.WriteString(core)
		}
		b.WriteString(r.text[idx+len(core):])
	}
	return b.String()
}

// codeSpan 生成行内代码，内容含反引号时用双反引号包裹。
func codeSpan(text string) string {
	if strings.Contains(text, "`") {
		return "``" + text + "``"
	}
	return "`" + text + "`"
}

// fontIsItalic 判断字体名是否表示斜体。
func fontIsItalic(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "ital") ||
		strings.Contains(lower, "obli") ||
		strings.HasSuffix(lower, "-it")
}

// collapseSpaces 把连续空白压缩成一个空格并去掉首尾空白。
func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// joinInline 按中英文规则拼接两段被换行截断的文本。
func joinInline(a, b string) string {
	a = strings.TrimRight(a, " ")
	b = strings.TrimLeft(b, " ")
	switch {
	case a == "":
		return b
	case b == "":
		return a
	}
	last, _ := utf8.DecodeLastRuneInString(a)
	first, _ := utf8.DecodeRuneInString(b)
	if isCJK(last) || isCJK(first) {
		return a + b
	}
	return a + " " + b
}

// isCJK 判断字符是否属于中日韩文字或中文标点。
func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) ||
		unicode.Is(unicode.Hangul, r) ||
		(r >= 0x3000 && r <= 0x303F) || // 中文标点
		(r >= 0xFF00 && r <= 0xFFEF) // 全角符号
}
