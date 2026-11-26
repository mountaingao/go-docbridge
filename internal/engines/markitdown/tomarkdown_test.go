package markitdown_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docbridge/internal/engines/markitdown"
	md2engine "docbridge/internal/engines/md2"
	"docbridge/internal/ports"
)

const fixtureMarkdown = `# Project Background

This document is generated for extraction testing.

| ID | Requirement |
|---|---|
| F-01 | Convert Markdown |

- first item
- second item
`

func requireMD2(t *testing.T) *md2engine.Runner {
	t.Helper()
	runner := md2engine.New()
	if !runner.Available() {
		t.Skip("未安装 md2，跳过依赖真实场景的集成测试")
	}
	return runner
}

func TestConvertDocxToMarkdown(t *testing.T) {
	runner := requireMD2(t)
	ctx := context.Background()

	docx, err := md2engine.NewDocxConverter(runner).Convert(ctx, []byte(fixtureMarkdown), ports.ConvertOptions{})
	if err != nil {
		t.Fatalf("生成测试 docx 失败: %v", err)
	}

	path := filepath.Join(t.TempDir(), "fixture.docx")
	if err := os.WriteFile(path, docx.Data, 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := markitdown.New().ConvertFromFile(ctx, path)
	if err != nil {
		t.Fatalf("提取 Markdown 失败: %v", err)
	}

	markdown := string(out.Data)
	for _, want := range []string{"Project Background", "This document is generated", "first item", "second item"} {
		if !strings.Contains(markdown, want) {
			t.Errorf("提取结果缺少 %q:\n%s", want, markdown)
		}
	}
}

func TestConvertPdfToMarkdown(t *testing.T) {
	runner := requireMD2(t)
	ctx := context.Background()

	pdf, err := md2engine.NewPdfConverter(runner).Convert(ctx, []byte("# Project Background\n\nExtracted from PDF body.\n"), ports.ConvertOptions{})
	if err != nil {
		t.Fatalf("生成测试 PDF 失败: %v", err)
	}

	path := filepath.Join(t.TempDir(), "fixture.pdf")
	if err := os.WriteFile(path, pdf.Data, 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := markitdown.New().ConvertFromFile(ctx, path)
	if err != nil {
		t.Fatalf("提取 Markdown 失败: %v", err)
	}

	// PDF 文本提取会在词之间插入额外空格，先归一化再断言。
	markdown := strings.Join(strings.Fields(string(out.Data)), " ")
	if !strings.Contains(markdown, "Project Background") || !strings.Contains(markdown, "Extracted from PDF") {
		t.Errorf("PDF 文本提取结果不完整:\n%s", markdown)
	}
}

func TestConvertMissingFile(t *testing.T) {
	_, err := markitdown.New().ConvertFromFile(context.Background(), filepath.Join(t.TempDir(), "missing.docx"))
	if err == nil {
		t.Fatal("文件不存在时应返回错误")
	}
}

func TestProbeReportsAvailable(t *testing.T) {
	infos := markitdown.New().Probe(context.Background())
	if len(infos) != 1 || !infos[0].Available {
		t.Fatalf("markitdown 应始终内置可用: %+v", infos)
	}
}
