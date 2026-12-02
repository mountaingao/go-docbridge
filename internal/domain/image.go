package domain

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"docbridge/internal/ports"
)

// 图片相关的领域错误。
var (
	ErrUnsupportedImage       = errors.New("仅支持 SVG / PNG / JPG / WebP 图片")
	ErrUnsupportedImageFormat = errors.New("不支持的图片输出格式")
	ErrInvalidImageSize       = errors.New("输出尺寸或倍率无效")
	ErrImageSourceNotFound    = errors.New("待转换的图片或目录不存在")
	ErrNoImagesInDir          = errors.New("该目录下没有需要转换的图片")
)

// ImageFormat 表示图片转换的目标格式。
type ImageFormat string

const (
	// ImagePNG 是 PNG 位图。
	ImagePNG ImageFormat = "png"
	// ImageJPG 是 JPEG 位图。
	ImageJPG ImageFormat = "jpg"
	// ImageWebP 是 WebP 位图。
	ImageWebP ImageFormat = "webp"
)

// Extension 返回该格式对应的文件扩展名（含点）。
func (f ImageFormat) Extension() string {
	return "." + string(f)
}

// DisplayName 返回用于界面展示的格式名称。
func (f ImageFormat) DisplayName() string {
	switch f {
	case ImagePNG:
		return "PNG"
	case ImageJPG:
		return "JPG"
	case ImageWebP:
		return "WebP"
	default:
		return string(f)
	}
}

// supportedImageExtensions 是可作为输入（以及输出 JPG 的别名）的扩展名。
var supportedImageExtensions = map[string]bool{
	".svg":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".webp": true,
}

// IsSupportedImage 判断文件扩展名是否为支持的图片输入。
func IsSupportedImage(ext string) bool {
	return supportedImageExtensions[strings.ToLower(ext)]
}

// normalizeImageFormat 把用户输入的格式规范化为 ImageFormat，jpeg 视作 jpg。
func normalizeImageFormat(value ImageFormat) (ImageFormat, bool) {
	switch ImageFormat(strings.ToLower(string(value))) {
	case ImagePNG:
		return ImagePNG, true
	case ImageJPG, ImageFormat("jpeg"):
		return ImageJPG, true
	case ImageWebP:
		return ImageWebP, true
	default:
		return "", false
	}
}

// ImageRequest 是图片转换的输入。
type ImageRequest struct {
	// InputPath 是单个图片文件或包含图片的目录（不递归子目录）。
	InputPath string
	Format    ImageFormat
	// Width / Height 是目标像素尺寸，为 0 时按原始比例推导。
	Width  int
	Height int
	// Scale 是按原图倍数缩放，0 或 1 表示不缩放。
	Scale float64
}

// ImageResult 描述一次图片转换的结果，批量时包含多个产物。
type ImageResult struct {
	OutputPaths []string
	OutputDir   string
	Format      ImageFormat
	Warnings    []string
	Count       int
}

// ConvertImage 转换单个图片或整个目录中的图片，产物写入源文件所在目录。
func (s *Service) ConvertImage(ctx context.Context, req ImageRequest) (ImageResult, error) {
	path := strings.TrimSpace(req.InputPath)
	if path == "" {
		return ImageResult{}, ErrImageSourceNotFound
	}
	info, err := os.Stat(path)
	if err != nil {
		return ImageResult{}, ErrImageSourceNotFound
	}

	format, ok := normalizeImageFormat(req.Format)
	if !ok {
		return ImageResult{}, ErrUnsupportedImageFormat
	}
	if req.Width < 0 || req.Height < 0 || req.Scale < 0 {
		return ImageResult{}, ErrInvalidImageSize
	}
	if s.images == nil {
		return ImageResult{}, ErrUnsupportedImageFormat
	}

	opts := ports.ImageOptions{
		Format: string(format),
		Width:  req.Width,
		Height: req.Height,
		Scale:  req.Scale,
	}

	if !info.IsDir() {
		if !IsSupportedImage(filepath.Ext(path)) {
			return ImageResult{}, ErrUnsupportedImage
		}
		out, err := s.images.ConvertImage(ctx, path, opts)
		if err != nil {
			return ImageResult{}, err
		}
		dest := uniquePath(filepath.Dir(path), strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))+format.Extension())
		if err := s.writer.WriteFile(dest, out.Data); err != nil {
			return ImageResult{}, fmt.Errorf("写入文件失败: %w", err)
		}
		return ImageResult{
			OutputPaths: []string{dest},
			OutputDir:   filepath.Dir(dest),
			Format:      format,
			Warnings:    out.Warnings,
			Count:       1,
		}, nil
	}

	sources, err := collectImages(path, format, req)
	if err != nil {
		return ImageResult{}, err
	}

	result := ImageResult{Format: format}
	var firstErr error
	for _, src := range sources {
		out, convErr := s.images.ConvertImage(ctx, src, opts)
		if convErr != nil {
			if firstErr == nil {
				firstErr = convErr
			}
			result.Warnings = append(result.Warnings, fmt.Sprintf("%s：%v", filepath.Base(src), convErr))
			continue
		}
		dest := uniquePath(filepath.Dir(src), strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))+format.Extension())
		if writeErr := s.writer.WriteFile(dest, out.Data); writeErr != nil {
			if firstErr == nil {
				firstErr = writeErr
			}
			result.Warnings = append(result.Warnings, fmt.Sprintf("%s：写入失败: %v", filepath.Base(src), writeErr))
			continue
		}
		result.OutputPaths = append(result.OutputPaths, dest)
		result.Warnings = append(result.Warnings, out.Warnings...)
	}

	result.Count = len(result.OutputPaths)
	if result.Count == 0 {
		if firstErr != nil {
			return ImageResult{}, fmt.Errorf("图片转换失败: %w", firstErr)
		}
		return ImageResult{}, ErrNoImagesInDir
	}
	result.OutputDir = filepath.Dir(result.OutputPaths[0])
	return result, nil
}

// collectImages 列出目录中可转换的图片；已是指定格式且未要求缩放的文件跳过。
func collectImages(dir string, format ImageFormat, req ImageRequest) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, ErrImageSourceNotFound
	}

	var sources []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if !IsSupportedImage(ext) {
			continue
		}
		if ext == format.Extension() && req.Width == 0 && req.Height == 0 && req.Scale <= 1 {
			continue
		}
		sources = append(sources, filepath.Join(dir, entry.Name()))
	}
	if len(sources) == 0 {
		return nil, ErrNoImagesInDir
	}
	sort.Strings(sources)
	return sources, nil
}

// PickImageFile 让用户选择单个待转换图片。
func (s *Service) PickImageFile(ctx context.Context) (PickedFile, error) {
	path, err := s.picker.OpenFile(ctx, s.settings.Load().LastInputDir, []ports.FileFilter{
		{DisplayName: "图片 (*.svg; *.png; *.jpg; *.jpeg; *.webp)", Pattern: "*.svg;*.png;*.jpg;*.jpeg;*.webp"},
		{DisplayName: "SVG (*.svg)", Pattern: "*.svg"},
		{DisplayName: "PNG (*.png)", Pattern: "*.png"},
		{DisplayName: "JPEG (*.jpg; *.jpeg)", Pattern: "*.jpg;*.jpeg"},
		{DisplayName: "WebP (*.webp)", Pattern: "*.webp"},
	})
	if err != nil {
		return PickedFile{}, fmt.Errorf("打开文件对话框失败: %w", err)
	}
	if path == "" {
		return PickedFile{}, nil
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return PickedFile{}, ErrImageSourceNotFound
	}
	s.updateSettings(func(set *ports.Settings) { set.LastInputDir = filepath.Dir(path) })
	return PickedFile{Path: path, Name: filepath.Base(path), Size: info.Size()}, nil
}

// PickImageDirectory 让用户选择包含图片的目录。
func (s *Service) PickImageDirectory(ctx context.Context) (PickedFile, error) {
	dir, err := s.picker.PickDirectory(ctx, s.settings.Load().LastInputDir)
	if err != nil {
		return PickedFile{}, fmt.Errorf("打开目录对话框失败: %w", err)
	}
	if dir == "" {
		return PickedFile{}, nil
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return PickedFile{}, ErrImageSourceNotFound
	}
	s.updateSettings(func(set *ports.Settings) { set.LastInputDir = filepath.Dir(dir) })
	return PickedFile{Path: dir, Name: filepath.Base(dir)}, nil
}
