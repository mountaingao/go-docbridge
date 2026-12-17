package pdfmd

import "testing"

// glyph 构造测试字形。
func testGlyph(text string, left, right, top, bottom float64) glyph {
	return glyph{text: text, left: left, right: right, top: top, bottom: bottom, size: 209}
}

func TestGroupLinesMergesPunctuation(t *testing.T) {
	// 句点的 top 明显低于正文，旧实现会把它拆到独立行并打乱顺序。
	lines := groupLines([]glyph{
		testGlyph("版", 102, 111, 690.66, 681.38),
		testGlyph("本", 92, 102, 690.54, 681.39),
		testGlyph(".", 309, 310, 683.69, 682.51),
	})
	if len(lines) != 1 {
		t.Fatalf("应聚成 1 行，实际 %d 行", len(lines))
	}
	if got := lines[0].plainText(); got != "本版." {
		t.Errorf("行内顺序错误: %q", got)
	}
}

func TestGroupLinesMergesUnderscore(t *testing.T) {
	// 下划线落在基线下方，与行区间没有重叠，但必须归入同一行。
	lines := groupLines([]glyph{
		testGlyph("a", 90, 94, 286.35, 281.98),
		testGlyph("_", 95, 99, 280.94, 280.36),
	})
	if len(lines) != 1 {
		t.Fatalf("下划线应归入同一行，实际 %d 行", len(lines))
	}
}

func TestGroupLinesKeepsAdjacentLinesSeparate(t *testing.T) {
	// 两行代码之间的引号不能把上下两行粘连在一起。
	lines := groupLines([]glyph{
		testGlyph("\"", 89, 92, 681.36, 679.33),
		testGlyph("a", 93, 97, 680.99, 675.36),
		testGlyph("\"", 89, 92, 670.44, 668.41),
		testGlyph("b", 94, 98, 668.79, 664.42),
	})
	if len(lines) != 2 {
		t.Fatalf("应聚成 2 行，实际 %d 行", len(lines))
	}
	if lines[0].plainText() != "\"a" || lines[1].plainText() != "\"b" {
		t.Errorf("行内容错误: %q / %q", lines[0].plainText(), lines[1].plainText())
	}
}

func TestSplitCellsByColumnGap(t *testing.T) {
	line := line{glyphs: []glyph{
		testGlyph("系统", 73.57, 92.30, 205.88, 196.53),
		testGlyph("TCP", 226.60, 244.66, 205.23, 197.70),
		testGlyph("职责", 379.69, 398.26, 205.32, 196.54),
	}}
	cells := splitCells(line)
	if len(cells) != 3 {
		t.Fatalf("应切成 3 列，实际 %d 列", len(cells))
	}
	if cells[1].plain() != "TCP" {
		t.Errorf("第 2 列内容错误: %q", cells[1].plain())
	}
}

func TestSplitListMarkerRecognizesSymbolBullet(t *testing.T) {
	// Windows 下 Word 的圆点符号落在私用区 U+F0B7。
	line := line{glyphs: []glyph{
		testGlyph("\uf0b7 ", 68.58, 72.31, 431.29, 427.49),
		testGlyph("按", 86.84, 96.84, 431.70, 426.35),
	}}
	marker, rest := splitListMarker(line)
	if marker != "-" {
		t.Fatalf("项目符号未识别: marker=%q", marker)
	}
	if got := concatGlyphs(rest); got != "按" {
		t.Errorf("列表正文错误: %q", got)
	}
}

func TestRenderInlineWrapsMonoRun(t *testing.T) {
	inline := renderInline([]glyph{
		testGlyph("值为 ", 68, 90, 386, 376),
		{text: "1", left: 90, right: 94, top: 385, bottom: 380, size: 209, mono: true},
		{text: "2", left: 94, right: 98, top: 385, bottom: 380, size: 209, mono: true},
	})
	if inline != "值为 `12`" {
		t.Errorf("行内代码渲染错误: %q", inline)
	}
}
