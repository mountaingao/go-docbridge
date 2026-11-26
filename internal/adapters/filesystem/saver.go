// Package filesystem 提供把转换结果写入磁盘的适配器。
package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
)

// Writer 实现 ports.FileWriter。
type Writer struct{}

// NewWriter 创建文件写入适配器。
func NewWriter() *Writer {
	return &Writer{}
}

// WriteFile 写入文件，必要时创建父目录。
func (w *Writer) WriteFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}
	return nil
}
