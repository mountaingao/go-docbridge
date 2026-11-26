package filesystem

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileCreatesParentDirectories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "2026", "11", "report.docx")
	writer := NewWriter()

	if err := writer.WriteFile(path, []byte("content")); err != nil {
		t.Fatalf("写入失败: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取失败: %v", err)
	}
	if string(data) != "content" {
		t.Errorf("内容不一致: %q", data)
	}
}

func TestWriteFileOverwritesExisting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.md")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := NewWriter().WriteFile(path, []byte("new")); err != nil {
		t.Fatalf("写入失败: %v", err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "new" {
		t.Errorf("应覆盖旧内容，实际: %q", data)
	}
}
