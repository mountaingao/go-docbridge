// Package wails 是驱动适配器：把 domain 用例暴露给前端，并封装原生对话框。
package wails

import (
	"context"
	"os"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"docbridge/internal/ports"
)

// Dialogs 实现 ports.FilePicker，使用 Wails 提供的原生对话框。
type Dialogs struct{}

// NewDialogs 创建原生对话框适配器。
func NewDialogs() *Dialogs {
	return &Dialogs{}
}

// SaveFile 弹出保存文件对话框。
func (d *Dialogs) SaveFile(ctx context.Context, defaultName, defaultDir string, filters []ports.FileFilter) (string, error) {
	return wailsruntime.SaveFileDialog(ctx, wailsruntime.SaveDialogOptions{
		Title:                "保存转换结果",
		DefaultFilename:      defaultName,
		DefaultDirectory:     existingDir(defaultDir),
		Filters:              convertFilters(filters),
		CanCreateDirectories: true,
	})
}

// OpenFile 弹出打开文件对话框。
func (d *Dialogs) OpenFile(ctx context.Context, defaultDir string, filters []ports.FileFilter) (string, error) {
	return wailsruntime.OpenFileDialog(ctx, wailsruntime.OpenDialogOptions{
		Title:            "选择待转换的文档",
		DefaultDirectory: existingDir(defaultDir),
		Filters:          convertFilters(filters),
	})
}

// PickDirectory 弹出目录选择对话框。
func (d *Dialogs) PickDirectory(ctx context.Context, defaultDir string) (string, error) {
	return wailsruntime.OpenDirectoryDialog(ctx, wailsruntime.OpenDialogOptions{
		Title:                "选择目录",
		DefaultDirectory:     existingDir(defaultDir),
		CanCreateDirectories: true,
	})
}

// existingDir 过滤掉不存在的默认目录：Wails 在默认目录不存在时会直接报错。
func existingDir(dir string) string {
	if dir == "" {
		return ""
	}
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return dir
	}
	return ""
}

func convertFilters(filters []ports.FileFilter) []wailsruntime.FileFilter {
	converted := make([]wailsruntime.FileFilter, 0, len(filters))
	for _, filter := range filters {
		converted = append(converted, wailsruntime.FileFilter{
			DisplayName: filter.DisplayName,
			Pattern:     filter.Pattern,
		})
	}
	return converted
}
