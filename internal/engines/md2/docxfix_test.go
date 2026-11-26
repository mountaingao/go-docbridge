package md2

import (
	"archive/zip"
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// 与 md2 实际产出一致的表格片段：三列等宽、内容长度差异明显。
const sampleTable = `<w:tbl><w:tblPr><w:tblW w:w="0" w:type="auto"/><w:tblBorders>` +
	`<w:top w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
	`<w:bottom w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
	`</w:tblBorders></w:tblPr><w:tblGrid>` +
	`<w:gridCol w:w="3120"/><w:gridCol w:w="3120"/><w:gridCol w:w="3120"/>` +
	`</w:tblGrid>` +
	`<w:tr><w:tc><w:tcPr><w:tcW w:w="0" w:type="auto"/></w:tcPr><w:p><w:r><w:t>字段</w:t></w:r></w:p></w:tc>` +
	`<w:tc><w:tcPr><w:tcW w:w="0" w:type="auto"/></w:tcPr><w:p><w:r><w:t>说明</w:t></w:r></w:p></w:tc>` +
	`<w:tc><w:tcPr><w:tcW w:w="0" w:type="auto"/></w:tcPr><w:p><w:r><w:t>备注</w:t></w:r></w:p></w:tc></w:tr>` +
	`<w:tr><w:tc><w:tcPr><w:tcW w:w="0" w:type="auto"/></w:tcPr><w:p><w:r><w:t>订单号</w:t></w:r></w:p></w:tc>` +
	`<w:tc><w:tcPr><w:tcW w:w="0" w:type="auto"/></w:tcPr><w:p><w:r><w:t>用于唯一标识一笔订单，长度固定为 32 位</w:t></w:r></w:p></w:tc>` +
	`<w:tc><w:tcPr><w:tcW w:w="0" w:type="auto"/></w:tcPr><w:p><w:r><w:t>必填</w:t></w:r></w:p></w:tc></w:tr>` +
	`</w:tbl><w:p/>`

var gridColPattern = regexp.MustCompile(`<w:gridCol w:w="(\d+)"/>`)

func TestWidenTableDistributesWidthByContent(t *testing.T) {
	result := widenTables(sampleTable)

	if strings.Contains(result, `<w:tblW w:w="0" w:type="auto"/>`) {
		t.Errorf("表宽应改为固定值: %s", result)
	}
	if !strings.Contains(result, `<w:tblLayout w:type="fixed"/>`) {
		t.Errorf("应使用固定布局以便 Word 遵守列宽")
	}

	matches := gridColPattern.FindAllStringSubmatch(result, -1)
	if len(matches) != 3 {
		t.Fatalf("列数应为 3，实际 %d", len(matches))
	}
	widths := make([]int, len(matches))
	total := 0
	for i, m := range matches {
		widths[i], _ = strconv.Atoi(m[1])
		total += widths[i]
	}
	if total != docxContentWidth {
		t.Errorf("列宽总和应为 %d，实际 %d", docxContentWidth, total)
	}
	if widths[1] <= widths[0] || widths[1] <= widths[2] {
		t.Errorf("内容最多的列应更宽，实际 %v", widths)
	}
	if widths[0] < minColumnWidth || widths[2] < minColumnWidth {
		t.Errorf("短列不应小于最小宽度，实际 %v", widths)
	}
	if n := strings.Count(result, `<w:tcW w:w="0" w:type="auto"/>`); n != 0 {
		t.Errorf("单元格宽度应写入具体值，剩余 %d 个 auto", n)
	}
}

const sampleImageDocument = `<w:body>` +
	`<w:p><w:pPr><w:pStyle w:val="Heading2"/></w:pPr><w:r><w:t>流程图</w:t></w:r></w:p>` +
	`<w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:drawing><wp:inline/></w:drawing></w:r></w:p>` +
	`</w:body>`

func TestKeepImagesWithPreviousParagraph(t *testing.T) {
	result := keepImagesWithPreviousParagraph(sampleImageDocument)

	want := `<w:p><w:pPr><w:pStyle w:val="Heading2"/><w:keepNext/></w:pPr>`
	if !strings.Contains(result, want) {
		t.Errorf("图片前的标题应加上 keepNext，实际: %s", result)
	}
	if strings.Count(result, "<w:keepNext/>") != 1 {
		t.Errorf("只应改动图片上一段")
	}
}

func TestKeepImagesIgnoresParagraphsWithoutImages(t *testing.T) {
	doc := `<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>标题</w:t></w:r></w:p><w:p><w:r><w:t>正文</w:t></w:r></w:p>`
	if got := keepImagesWithPreviousParagraph(doc); got != doc {
		t.Errorf("没有图片时不应修改文档: %s", got)
	}
}

func TestPolishDocxRewritesDocumentPart(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("创建 zip 条目失败: %v", err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("写入 zip 条目失败: %v", err)
		}
	}
	write("[Content_Types].xml", "<Types/>")
	write("word/document.xml", "<w:document><w:body>"+sampleTable+sampleImageDocument+"</w:body></w:document>")
	write("word/styles.xml", "<w:styles/>")
	if err := zw.Close(); err != nil {
		t.Fatalf("关闭 zip 失败: %v", err)
	}

	polished, err := polishDocx(buf.Bytes())
	if err != nil {
		t.Fatalf("修补失败: %v", err)
	}

	parts := unzipDocx(t, polished)
	if _, ok := parts["word/styles.xml"]; !ok {
		t.Errorf("其它部件应保持不变")
	}
	doc := parts["word/document.xml"]
	if !strings.Contains(doc, `<w:tblLayout w:type="fixed"/>`) {
		t.Errorf("表格列宽未修补: %s", doc)
	}
	if !strings.Contains(doc, "<w:keepNext/>") {
		t.Errorf("图片未与标题保持同页: %s", doc)
	}
}

func TestPolishDocxRejectsBrokenZip(t *testing.T) {
	if _, err := polishDocx([]byte("not a zip")); err == nil {
		t.Errorf("非法 zip 应返回错误")
	}
}
