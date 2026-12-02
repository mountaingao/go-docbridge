package domain

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docbridge/internal/ports"
)

// fakeImageConverter 记录调用并返回固定产物。
type fakeImageConverter struct {
	calls  []string
	opts   []ports.ImageOptions
	failOn string
}

func (f *fakeImageConverter) ConvertImage(_ context.Context, filePath string, opts ports.ImageOptions) (ports.ConversionOutput, error) {
	f.calls = append(f.calls, filePath)
	f.opts = append(f.opts, opts)
	if f.failOn != "" && filepath.Base(filePath) == f.failOn {
		return ports.ConversionOutput{}, errors.New("模拟渲染失败")
	}
	return ports.ConversionOutput{Data: []byte("image-bytes")}, nil
}

func newImageTestService(t *testing.T, images *fakeImageConverter, writer *fakeWriter) *Service {
	t.Helper()
	return NewService(
		&fakeDocumentConverter{}, &fakeDocumentConverter{}, &fakeDocumentConverter{}, &fakeDocumentConverter{},
		&fakeToMarkdown{}, images, &fakePicker{}, writer, &fakeSettings{},
	)
}

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatalf("创建测试文件失败: %v", err)
	}
}

func TestConvertSingleImage(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "icon.svg")
	touch(t, src)

	images := &fakeImageConverter{}
	writer := &fakeWriter{}
	service := newImageTestService(t, images, writer)

	result, err := service.ConvertImage(context.Background(), ImageRequest{
		InputPath: src,
		Format:    ImagePNG,
		Width:     128,
		Scale:     1.5,
	})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if result.Count != 1 || result.OutputPaths[0] != filepath.Join(dir, "icon.png") {
		t.Fatalf("产物路径不正确: %+v", result)
	}
	if len(images.calls) != 1 || images.opts[0].Format != "png" || images.opts[0].Width != 128 || images.opts[0].Scale != 1.5 {
		t.Errorf("引擎参数不正确: calls=%v opts=%+v", images.calls, images.opts)
	}
	if string(writer.data) != "image-bytes" {
		t.Errorf("写入内容不正确: %q", writer.data)
	}
}

func TestConvertImageDirectorySkipsSameFormat(t *testing.T) {
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "a.png"))
	touch(t, filepath.Join(dir, "b.svg"))
	touch(t, filepath.Join(dir, "c.jpg"))
	touch(t, filepath.Join(dir, "note.txt"))

	images := &fakeImageConverter{}
	service := newImageTestService(t, images, &fakeWriter{})

	result, err := service.ConvertImage(context.Background(), ImageRequest{InputPath: dir, Format: ImagePNG})
	if err != nil {
		t.Fatalf("批量转换失败: %v", err)
	}
	if result.Count != 2 {
		t.Fatalf("期望转换 2 个文件，实际 %d: %+v", result.Count, result.OutputPaths)
	}
	for _, output := range result.OutputPaths {
		if !strings.HasSuffix(output, ".png") {
			t.Errorf("产物扩展名不正确: %s", output)
		}
	}
	if len(images.calls) != 2 {
		t.Fatalf("引擎调用次数 = %d，期望 2", len(images.calls))
	}
}

func TestConvertImageDirectoryResizesSameFormat(t *testing.T) {
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "a.png"))

	images := &fakeImageConverter{}
	service := newImageTestService(t, images, &fakeWriter{})

	result, err := service.ConvertImage(context.Background(), ImageRequest{InputPath: dir, Format: ImagePNG, Width: 64})
	if err != nil {
		t.Fatalf("批量转换失败: %v", err)
	}
	if result.Count != 1 || !strings.HasSuffix(result.OutputPaths[0], "a (2).png") {
		t.Fatalf("同名产物应追加序号: %+v", result.OutputPaths)
	}
}

func TestConvertImageErrors(t *testing.T) {
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "note.txt"))
	empty := t.TempDir()

	service := newImageTestService(t, &fakeImageConverter{}, &fakeWriter{})
	ctx := context.Background()

	cases := []struct {
		name string
		req  ImageRequest
		want error
	}{
		{"不支持的输入格式", ImageRequest{InputPath: filepath.Join(dir, "note.txt"), Format: ImagePNG}, ErrUnsupportedImage},
		{"不存在的路径", ImageRequest{InputPath: filepath.Join(dir, "missing.svg"), Format: ImagePNG}, ErrImageSourceNotFound},
		{"不支持的输出格式", ImageRequest{InputPath: empty, Format: "bmp"}, ErrUnsupportedImageFormat},
		{"无效尺寸", ImageRequest{InputPath: empty, Format: ImagePNG, Width: -1}, ErrInvalidImageSize},
		{"目录中没有图片", ImageRequest{InputPath: empty, Format: ImagePNG}, ErrNoImagesInDir},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := service.ConvertImage(ctx, tc.req); !errors.Is(err, tc.want) {
				t.Errorf("错误 = %v，期望 %v", err, tc.want)
			}
		})
	}
}

func TestConvertImageDirectoryPartialFailure(t *testing.T) {
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "good.svg"))
	touch(t, filepath.Join(dir, "bad.svg"))

	images := &fakeImageConverter{failOn: "bad.svg"}
	service := newImageTestService(t, images, &fakeWriter{})

	result, err := service.ConvertImage(context.Background(), ImageRequest{InputPath: dir, Format: ImagePNG})
	if err != nil {
		t.Fatalf("部分失败时应返回成功结果: %v", err)
	}
	if result.Count != 1 || len(result.Warnings) == 0 {
		t.Fatalf("期望 1 个产物并带警告，实际 %+v", result)
	}
	if !strings.Contains(result.Warnings[0], "bad.svg") {
		t.Errorf("警告未指明失败文件: %v", result.Warnings)
	}
}
