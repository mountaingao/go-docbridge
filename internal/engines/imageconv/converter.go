// Package imageconv 实现图片转换：SVG 通过无头 Chrome/Edge 光栅化，
// PNG/JPG/WebP 位图用 Go 标准库解码、缩放后重新编码。
package imageconv

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	stddraw "image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gen2brain/webp"
	xdraw "golang.org/x/image/draw"

	"docbridge/internal/engines/md2"
	"docbridge/internal/ports"
)

// ErrNoBrowser 表示系统中没有可用于渲染 SVG 的浏览器。
var ErrNoBrowser = errors.New("未找到 Chrome / Edge，无法把 SVG 渲染为位图")

// maxDimension 限制单边最大像素，避免超大画布耗尽内存。
const maxDimension = 8192

// renderTimeout 限制单张 SVG 的浏览器渲染耗时。
const renderTimeout = 60 * time.Second

// Converter 实现 ports.ImageConverter。
type Converter struct {
	browser string
}

// New 创建图片转换器，并复用 md2 的浏览器探测逻辑定位渲染器。
func New() *Converter {
	browser, _ := md2.DetectBrowser()
	return &Converter{browser: browser}
}

// ConvertImage 转换单个图片文件。
func (c *Converter) ConvertImage(ctx context.Context, filePath string, opts ports.ImageOptions) (ports.ConversionOutput, error) {
	target := strings.ToLower(strings.TrimSpace(opts.Format))
	if target == "" {
		target = "png"
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return ports.ConversionOutput{}, fmt.Errorf("读取图片失败: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	var img image.Image
	var warnings []string

	if ext == ".svg" {
		if c.browser == "" {
			return ports.ConversionOutput{}, ErrNoBrowser
		}
		baseW, baseH := svgIntrinsicSize(data)
		width, height, warning := resolveSize(opts, baseW, baseH)
		if warning != "" {
			warnings = append(warnings, warning)
		}
		rendered, renderErr := c.rasterizeSVG(ctx, data, width, height)
		if renderErr != nil {
			return ports.ConversionOutput{}, renderErr
		}
		img, err = png.Decode(bytes.NewReader(rendered))
		if err != nil {
			return ports.ConversionOutput{}, fmt.Errorf("读取渲染结果失败: %w", err)
		}
	} else {
		img, _, err = image.Decode(bytes.NewReader(data))
		if err != nil {
			return ports.ConversionOutput{}, fmt.Errorf("无法解析图片: %w", err)
		}
		baseW, baseH := imageSize(img)
		width, height, warning := resolveSize(opts, baseW, baseH)
		if warning != "" {
			warnings = append(warnings, warning)
		}
		img = resizeTo(img, width, height)
	}

	encoded, err := encodeImage(img, target)
	if err != nil {
		return ports.ConversionOutput{}, err
	}
	return ports.ConversionOutput{Data: encoded, Warnings: warnings}, nil
}

// encodeImage 按目标格式编码；JPG 不支持透明，先铺白底。
func encodeImage(img image.Image, target string) ([]byte, error) {
	var buf bytes.Buffer
	switch target {
	case "png":
		if err := png.Encode(&buf, img); err != nil {
			return nil, fmt.Errorf("编码 PNG 失败: %w", err)
		}
	case "jpg", "jpeg":
		opaque := flattenOnWhite(img)
		if err := jpeg.Encode(&buf, opaque, &jpeg.Options{Quality: 90}); err != nil {
			return nil, fmt.Errorf("编码 JPG 失败: %w", err)
		}
	case "webp":
		if err := webp.Encode(&buf, img, webp.Options{Quality: 90}); err != nil {
			return nil, fmt.Errorf("编码 WebP 失败: %w", err)
		}
	default:
		return nil, fmt.Errorf("不支持的图片输出格式：%s", target)
	}
	return buf.Bytes(), nil
}

// flattenOnWhite 把带透明通道的图片合成到白色背景上。
func flattenOnWhite(img image.Image) image.Image {
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	stddraw.Draw(dst, dst.Bounds(), image.White, image.Point{}, stddraw.Src)
	stddraw.Draw(dst, dst.Bounds(), img, b.Min, stddraw.Over)
	return dst
}

// imageSize 返回图片的像素宽高。
func imageSize(img image.Image) (float64, float64) {
	b := img.Bounds()
	return float64(b.Dx()), float64(b.Dy())
}

// resizeTo 用 CatmullRom 缩放图片；尺寸不变时原样返回。
func resizeTo(img image.Image, width, height int) image.Image {
	b := img.Bounds()
	if b.Dx() == width && b.Dy() == height {
		return img
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Over, nil)
	return dst
}

// resolveSize 根据原图尺寸与用户参数计算输出像素尺寸。
// 宽高优先，倍率在此基础上相乘；未指定时保持原始尺寸。
func resolveSize(opts ports.ImageOptions, baseW, baseH float64) (int, int, string) {
	if baseW <= 0 || baseH <= 0 {
		baseW, baseH = 1024, 1024
	}

	width, height := float64(opts.Width), float64(opts.Height)
	switch {
	case width > 0 && height == 0:
		height = width * baseH / baseW
	case height > 0 && width == 0:
		width = height * baseW / baseH
	case width <= 0 && height <= 0:
		width, height = baseW, baseH
	}

	scale := opts.Scale
	if scale > 0 && scale != 1 {
		width *= scale
		height *= scale
	}

	w := int(width + 0.5)
	h := int(height + 0.5)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}

	warning := ""
	if w > maxDimension || h > maxDimension {
		ratio := float64(maxDimension) / float64(max(w, h))
		w = int(float64(w)*ratio + 0.5)
		h = int(float64(h)*ratio + 0.5)
		warning = fmt.Sprintf("输出尺寸超过 %dpx，已按比例缩小", maxDimension)
	}
	return w, h, warning
}

const chromePageTemplate = `<!doctype html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;padding:0;background:transparent;overflow:hidden}
img{display:block;width:100vw;height:100vh}
</style></head><body><img src="%s"></body></html>`

// rasterizeSVG 用无头浏览器把 SVG 渲染为指定尺寸的 PNG 字节。
func (c *Converter) rasterizeSVG(ctx context.Context, svg []byte, width, height int) ([]byte, error) {
	dir, err := os.MkdirTemp("", "docbridge-img-*")
	if err != nil {
		return nil, fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(dir)

	dataURL := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(svg)
	pagePath := filepath.Join(dir, "page.html")
	if err := os.WriteFile(pagePath, []byte(fmt.Sprintf(chromePageTemplate, dataURL)), 0o600); err != nil {
		return nil, fmt.Errorf("写入渲染页面失败: %w", err)
	}

	pngPath := filepath.Join(dir, "output.png")
	args := []string{
		"--headless",
		"--disable-gpu",
		"--hide-scrollbars",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--default-background-color=00000000",
		"--force-device-scale-factor=1",
		fmt.Sprintf("--window-size=%d,%d", width, height),
		"--user-data-dir=" + filepath.Join(dir, "profile"),
		"--screenshot=" + pngPath,
		"file:///" + filepath.ToSlash(pagePath),
	}

	renderCtx, cancel := context.WithTimeout(ctx, renderTimeout)
	defer cancel()

	cmd := exec.CommandContext(renderCtx, c.browser, args...)
	applySysProcAttr(cmd)
	var stderr bytes.Buffer
	cmd.Stdout = &stderr
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}
		return nil, fmt.Errorf("浏览器渲染 SVG 失败: %s", detail)
	}

	data, err := os.ReadFile(pngPath)
	if err != nil {
		return nil, errors.New("浏览器没有生成渲染结果")
	}
	if len(data) < 8 || !bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return nil, errors.New("浏览器返回的内容不是有效的 PNG")
	}
	return data, nil
}

var (
	svgTagPattern  = regexp.MustCompile(`(?is)<svg\b[^>]*>`)
	svgAttrPattern = regexp.MustCompile(`(?i)\b(width|height|viewBox)\s*=\s*["']([^"']*)["']`)
	lengthPattern  = regexp.MustCompile(`^\s*([0-9]*\.?[0-9]+)\s*(px)?\s*$`)
)

// svgIntrinsicSize 解析 SVG 根元素的宽高；缺失时退回 viewBox，仍无法确定则返回 0。
func svgIntrinsicSize(data []byte) (float64, float64) {
	tag := svgTagPattern.Find(data)
	if tag == nil {
		return 0, 0
	}

	attrs := make(map[string]string, 3)
	for _, match := range svgAttrPattern.FindAllSubmatch(tag, -1) {
		attrs[strings.ToLower(string(match[1]))] = string(match[2])
	}

	width, height := parseLength(attrs["width"]), parseLength(attrs["height"])
	if width > 0 && height > 0 {
		return width, height
	}

	fields := strings.Fields(attrs["viewbox"])
	if len(fields) == 4 {
		vbW, errW := strconv.ParseFloat(fields[2], 64)
		vbH, errH := strconv.ParseFloat(fields[3], 64)
		if errW == nil && errH == nil && vbW > 0 && vbH > 0 {
			if width <= 0 {
				width = vbW
			}
			if height <= 0 {
				height = vbH
			}
			return width, height
		}
	}
	return 0, 0
}

// parseLength 只接受纯数字或 px 单位，其余（百分比、cm 等）视为未知。
func parseLength(value string) float64 {
	match := lengthPattern.FindStringSubmatch(value)
	if match == nil {
		return 0
	}
	parsed, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0
	}
	return parsed
}
