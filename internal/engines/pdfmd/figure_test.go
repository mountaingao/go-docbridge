package pdfmd

import "testing"

func TestFindFigureRegions(t *testing.T) {
	// 两行正文之间的大块空白就是图表区域，图片应插在下方文字行之前。
	lines := []line{
		{glyphs: []glyph{testGlyph("上", 70, 80, 700, 690)}, top: 700, bottom: 690, left: 70, right: 520},
		{glyphs: []glyph{testGlyph("下", 70, 80, 130, 120)}, top: 130, bottom: 120, left: 70, right: 520},
	}
	regions := findFigureRegions(lines, 595, 842)
	if len(regions) != 1 {
		t.Fatalf("应识别出 1 个图表区域，实际 %d 个", len(regions))
	}
	if regions[0].index != 1 {
		t.Errorf("插入位置错误: %d", regions[0].index)
	}
	if regions[0].top != 690 || regions[0].bottom != 130 {
		t.Errorf("区域边界错误: top=%v bottom=%v", regions[0].top, regions[0].bottom)
	}
}

func TestFindFigureRegionsIgnoresNormalSpacing(t *testing.T) {
	// 正常行距、段落间距不能被当成图表。
	lines := []line{
		{top: 700, bottom: 690, left: 70, right: 520},
		{top: 672, bottom: 662, left: 70, right: 520},
		{top: 640, bottom: 630, left: 70, right: 520},
	}
	if regions := findFigureRegions(lines, 595, 842); len(regions) != 0 {
		t.Fatalf("不应识别出图表区域，实际 %d 个", len(regions))
	}
}

func TestRenderImageBlock(t *testing.T) {
	lines := []line{
		{figure: &figure{dataURI: "data:image/png;base64,AAA"}, top: 500, bottom: 400},
	}
	got := renderBlocks(buildBlocks(lines, 209))
	if got != "![图表](data:image/png;base64,AAA)" {
		t.Errorf("图片块渲染错误: %q", got)
	}
}
