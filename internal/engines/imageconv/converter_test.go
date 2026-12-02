package imageconv

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"docbridge/internal/ports"
)

func writePNG(t *testing.T, path string, width, height int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 30, B: 40, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("生成测试 PNG 失败: %v", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("写入测试 PNG 失败: %v", err)
	}
}

func decodeSize(t *testing.T, data []byte) (int, int) {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("解码产物失败: %v", err)
	}
	b := img.Bounds()
	return b.Dx(), b.Dy()
}

func TestConvertBitmapFormats(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "source.png")
	writePNG(t, src, 40, 20)

	converter := New()

	cases := []struct {
		name          string
		target        string
		opts          ports.ImageOptions
		wantW, wantH  int
		signature     []byte
		signatureName string
	}{
		{"PNG 按宽度等比缩放", "png", ports.ImageOptions{Width: 100}, 100, 50, []byte{0x89, 'P', 'N', 'G'}, "PNG"},
		{"JPG 按高度等比缩放", "jpg", ports.ImageOptions{Height: 10}, 20, 10, []byte{0xFF, 0xD8}, "JPEG"},
		{"WebP 按倍率缩放", "webp", ports.ImageOptions{Scale: 2}, 80, 40, []byte("RIFF"), "WebP"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := tc.opts
			opts.Format = tc.target
			out, err := converter.ConvertImage(context.Background(), src, opts)
			if err != nil {
				t.Fatalf("转换失败: %v", err)
			}
			if !bytes.HasPrefix(out.Data, tc.signature) {
				t.Fatalf("产物不是 %s 格式", tc.signatureName)
			}
			width, height := decodeSize(t, out.Data)
			if width != tc.wantW || height != tc.wantH {
				t.Errorf("尺寸 = %dx%d，期望 %dx%d", width, height, tc.wantW, tc.wantH)
			}
		})
	}
}

func TestConvertSVG(t *testing.T) {
	if New().browser == "" {
		t.Skip("未安装 Chrome / Edge，跳过 SVG 渲染测试")
	}

	dir := t.TempDir()
	src := filepath.Join(dir, "icon.svg")
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 50">` +
		`<rect x="10" y="10" width="80" height="30" fill="#e11"/></svg>`
	if err := os.WriteFile(src, []byte(svg), 0o600); err != nil {
		t.Fatalf("写入测试 SVG 失败: %v", err)
	}

	out, err := New().ConvertImage(context.Background(), src, ports.ImageOptions{Format: "png", Width: 200})
	if err != nil {
		t.Fatalf("SVG 转换失败: %v", err)
	}
	width, height := decodeSize(t, out.Data)
	if width != 200 || height != 100 {
		t.Errorf("SVG 渲染尺寸 = %dx%d，期望 200x100", width, height)
	}

	img, _, err := image.Decode(bytes.NewReader(out.Data))
	if err != nil {
		t.Fatalf("解码渲染结果失败: %v", err)
	}
	if _, _, _, alpha := img.At(0, 0).RGBA(); alpha != 0 {
		t.Errorf("SVG 背景应为透明，实际 alpha=%d", alpha)
	}
}

func TestResolveSize(t *testing.T) {
	cases := []struct {
		name       string
		opts       ports.ImageOptions
		baseW      float64
		baseH      float64
		wantW      int
		wantH      int
		wantWarned bool
	}{
		{"保持原始尺寸", ports.ImageOptions{}, 100, 50, 100, 50, false},
		{"只给宽度", ports.ImageOptions{Width: 300}, 100, 50, 300, 150, false},
		{"只给高度", ports.ImageOptions{Height: 25}, 100, 50, 50, 25, false},
		{"宽高加减倍率", ports.ImageOptions{Width: 100, Scale: 1.5}, 100, 50, 150, 75, false},
		{"超出上限被限制", ports.ImageOptions{Width: 20000}, 100, 50, 8192, 4096, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			width, height, warning := resolveSize(tc.opts, tc.baseW, tc.baseH)
			if width != tc.wantW || height != tc.wantH {
				t.Errorf("尺寸 = %dx%d，期望 %dx%d", width, height, tc.wantW, tc.wantH)
			}
			if (warning != "") != tc.wantWarned {
				t.Errorf("警告 = %q，期望是否有警告=%v", warning, tc.wantWarned)
			}
		})
	}
}

func TestSVGIntrinsicSize(t *testing.T) {
	cases := []struct {
		name  string
		svg   string
		wantW float64
		wantH float64
	}{
		{"宽高属性", `<svg width="24" height="16"></svg>`, 24, 16},
		{"px 单位", `<svg width="48px" height="32px"></svg>`, 48, 32},
		{"回退 viewBox", `<svg viewBox="0 0 120 60"></svg>`, 120, 60},
		{"未知尺寸", `<svg></svg>`, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			width, height := svgIntrinsicSize([]byte(tc.svg))
			if width != tc.wantW || height != tc.wantH {
				t.Errorf("尺寸 = %vx%v，期望 %vx%v", width, height, tc.wantW, tc.wantH)
			}
		})
	}
}
