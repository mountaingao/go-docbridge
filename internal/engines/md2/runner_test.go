package md2

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"docbridge/internal/ports"
)

const sampleMarkdown = `# 需求规格说明书

## 1. 背景

| 编号 | 需求 | 优先级 |
|---|---|---|
| F-01 | Markdown 转 Word | P0 |
| F-02 | 保留图表 | P0 |

## 2. 流程

` + "```mermaid\nflowchart TD\n    A[开始] --> B{判断}\n    B -->|是| C[结束]\n```" + `

- 列表项一
- 列表项二
`

func requireRunner(t *testing.T) *Runner {
	t.Helper()
	runner := New()
	if !runner.Available() {
		t.Skip("未安装 md2（go install github.com/rapatao/md2@latest），跳过集成测试")
	}
	return runner
}

func TestProbeReportsEngines(t *testing.T) {
	runner := requireRunner(t)

	infos := runner.Probe(context.Background())
	if len(infos) != 2 {
		t.Fatalf("期望 md2 与浏览器两个状态，实际 %d", len(infos))
	}
	if infos[0].Code != "md2" || infos[1].Code != "browser" {
		t.Errorf("组件标识不正确: %+v", infos)
	}
	if !infos[0].Available || !strings.Contains(infos[0].Detail, "md2") {
		t.Errorf("md2 状态不正确: %+v", infos[0])
	}
}

func TestProbeWithoutBinary(t *testing.T) {
	infos := (&Runner{}).Probe(context.Background())
	if infos[0].Available {
		t.Errorf("找不到可执行文件时不应报告可用: %+v", infos[0])
	}
}

func TestConvertWithoutBinary(t *testing.T) {
	_, err := (&Runner{}).convert(context.Background(), []byte("# x"), "docx", ports.ConvertOptions{})
	if !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("期望 ErrNotInstalled，实际: %v", err)
	}
}

func TestConvertMarkdownToDocx(t *testing.T) {
	runner := requireRunner(t)

	out, err := NewDocxConverter(runner).Convert(context.Background(), []byte(sampleMarkdown), ports.ConvertOptions{})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if !bytes.HasPrefix(out.Data, []byte{'P', 'K', 0x03, 0x04}) {
		t.Fatalf("产物不是有效的 docx")
	}

	files := unzipDocx(t, out.Data)
	document, ok := files["word/document.xml"]
	if !ok {
		t.Fatalf("docx 缺少 word/document.xml")
	}
	if !strings.Contains(document, "需求规格说明书") {
		t.Errorf("标题未写入文档")
	}
	if !strings.Contains(document, "<w:tbl>") {
		t.Errorf("表格未写入文档")
	}
	if !strings.Contains(document, `<w:tblLayout w:type="fixed"/>`) {
		t.Errorf("表格列宽应被修补为固定布局")
	}
	if total := gridTotal(t, document); total != docxContentWidth {
		t.Errorf("表格列宽总和应为 %d，实际 %d", docxContentWidth, total)
	}

	if _, hasBrowser := DetectBrowser(); hasBrowser {
		if !hasMedia(files) {
			t.Errorf("存在浏览器时 Mermaid 图表应内嵌为图片，警告: %v", out.Warnings)
		}
	} else if len(out.Warnings) == 0 {
		t.Errorf("无浏览器时应给出图表回退提示")
	}
}

func TestConvertMarkdownToPDF(t *testing.T) {
	runner := requireRunner(t)

	out, err := NewPdfConverter(runner).Convert(context.Background(), []byte("# 报告\n\n正文内容。\n"), ports.ConvertOptions{})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if !bytes.HasPrefix(out.Data, []byte("%PDF-")) {
		t.Fatalf("产物不是有效的 PDF")
	}
	if len(out.Data) < 1000 {
		t.Errorf("PDF 体积异常: %d 字节", len(out.Data))
	}
}

func TestConvertDocxEmbedsLocalImage(t *testing.T) {
	runner := requireRunner(t)

	dir := t.TempDir()
	writeTinyPNG(t, filepath.Join(dir, "img.png"))

	markdown := "# 图片测试\n\n![示意图](./img.png)\n"
	out, err := NewDocxConverter(runner).Convert(context.Background(), []byte(markdown), ports.ConvertOptions{BaseDir: dir})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}

	files := unzipDocx(t, out.Data)
	if !hasMedia(files) {
		t.Errorf("本地图片未嵌入文档，警告: %v", out.Warnings)
	}
	if !strings.Contains(files["word/document.xml"], "<w:keepNext/>") {
		t.Errorf("图片应与上方标题保持在同一页")
	}
}

// gridTotal 汇总 document.xml 中所有 gridCol 宽度，用于校验表格列宽修正。
func gridTotal(t *testing.T, document string) int {
	t.Helper()
	total := 0
	for _, match := range gridColPattern.FindAllStringSubmatch(document, -1) {
		width, err := strconv.Atoi(match[1])
		if err != nil {
			t.Fatalf("解析列宽失败: %v", err)
		}
		total += width
	}
	return total
}

func TestConvertMarkdownToHTMLAndEPUB(t *testing.T) {
	runner := requireRunner(t)
	markdown := []byte("# Web 页面\n\n| 编号 | 内容 |\n|---|---|\n| 1 | 表格 |\n")

	html, err := NewHTMLConverter(runner).Convert(context.Background(), markdown, ports.ConvertOptions{})
	if err != nil {
		t.Fatalf("HTML 转换失败: %v", err)
	}
	lower := bytes.ToLower(html.Data)
	if !bytes.Contains(lower, []byte("<html")) || !bytes.Contains(html.Data, []byte("Web 页面")) {
		t.Errorf("HTML 产物内容不正确")
	}

	epub, err := NewEPUBConverter(runner).Convert(context.Background(), markdown, ports.ConvertOptions{})
	if err != nil {
		t.Fatalf("EPUB 转换失败: %v", err)
	}
	if !bytes.HasPrefix(epub.Data, []byte{'P', 'K', 0x03, 0x04}) || len(epub.Data) < 1000 {
		t.Errorf("EPUB 产物不是有效的压缩包，长度 %d", len(epub.Data))
	}
}

func TestValidateSignatureRejectsMismatch(t *testing.T) {
	cases := []struct {
		format string
		data   string
		ok     bool
	}{
		{"docx", "PK\x03\x04rest", true},
		{"docx", "not a zip", false},
		{"pdf", "%PDF-1.7", true},
		{"pdf", "PK\x03\x04", false},
		{"html", "<!DOCTYPE html><html></html>", true},
		{"html", "plain text", false},
		{"epub", "PK\x03\x04", true},
		{"epub", "%PDF-", false},
	}
	for _, test := range cases {
		err := validateSignature([]byte(test.data), test.format)
		if test.ok && err != nil {
			t.Errorf("%s 应通过校验: %v", test.format, err)
		}
		if !test.ok && err == nil {
			t.Errorf("%s 应校验失败: %q", test.format, test.data)
		}
	}
}

func TestParseWarnings(t *testing.T) {
	stderr := "md2: cannot render mermaid diagram: boom\r\nwrote out.docx\nmd2: remote image skipped\n"
	warnings := parseWarnings(stderr)
	if len(warnings) != 2 {
		t.Fatalf("期望解析 2 条提示，实际: %+v", warnings)
	}
	if warnings[0] != "cannot render mermaid diagram: boom" {
		t.Errorf("提示内容不正确: %q", warnings[0])
	}
}

func TestStageLocalImages(t *testing.T) {
	base := t.TempDir()
	work := t.TempDir()
	writeTinyPNG(t, filepath.Join(base, "img", "x.png"))
	writeTinyPNG(t, filepath.Join(base, "my img.png"))

	input := "![a](./img/x.png)\n![b](https://e.com/x.png)\n![c](C:\\pics\\x.png)\n![d](./my%20img.png)\n"
	got := string(stageLocalImages([]byte(input), base, work))

	if !strings.Contains(got, "![a](assets/1.png)") {
		t.Errorf("相对路径应被暂存并改写:\n%s", got)
	}
	if !strings.Contains(got, "![d](assets/2.png)") {
		t.Errorf("含空格的相对路径也应被改写:\n%s", got)
	}
	if !strings.Contains(got, "https://e.com/x.png") {
		t.Errorf("远程图片不应被改写:\n%s", got)
	}
	if !strings.Contains(got, `![c](C:\pics\x.png)`) {
		t.Errorf("带盘符的绝对路径不应被改写:\n%s", got)
	}

	staged, err := os.ReadFile(filepath.Join(work, "assets", "1.png"))
	if err != nil || len(staged) == 0 {
		t.Errorf("暂存图片未写入工作目录: %v", err)
	}
}

func writeTinyPNG(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for x := 0; x < 8; x++ {
		for y := 0; y < 8; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 30), G: uint8(y * 30), B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func unzipDocx(t *testing.T, data []byte) map[string]string {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("解析 docx 失败: %v", err)
	}
	files := make(map[string]string, len(reader.File))
	for _, file := range reader.File {
		if strings.HasPrefix(file.Name, "word/media/") {
			files[file.Name] = "binary"
			continue
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatalf("打开 %s 失败: %v", file.Name, err)
		}
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(rc); err != nil {
			rc.Close()
			t.Fatalf("读取 %s 失败: %v", file.Name, err)
		}
		rc.Close()
		files[file.Name] = buf.String()
	}
	return files
}

func hasMedia(files map[string]string) bool {
	for name := range files {
		if strings.HasPrefix(name, "word/media/") {
			return true
		}
	}
	return false
}
