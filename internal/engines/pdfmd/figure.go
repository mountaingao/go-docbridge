package pdfmd

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"math"
	"sort"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
)

// figure 是一张从版面空白区域渲染出来的图表图片。
type figure struct {
	dataURI string
}

// figureRegion 是页面上没有文字、可能存在图形的一块矩形区域（PDF 坐标）。
type figureRegion struct {
	index  int // 图片行插入到 lines[index] 之前
	top    float64
	bottom float64
	left   float64
	right  float64
}

const (
	// figureDPI 图表渲染分辨率，矢量图形在这个精度下依然清晰。
	figureDPI = 144
	// figureMinGapRatio 图表区域的最小高度占页面高度的比例。
	figureMinGapRatio = 0.08
	// figureMinInkRatio 区域里非白色像素的最小占比，用来排除纯空白。
	figureMinInkRatio = 0.002
	// figureMaxBytes 单张图片的大小上限，避免 Markdown 体积失控。
	figureMaxBytes = 2 << 20
)

// attachFigures 找出页面上的图表区域，渲染成 PNG 并作为图片行插回行序列。
func attachFigures(instance pdfium.Pdfium, document references.FPDF_DOCUMENT, pageIndex int, p page, lines []line) []line {
	regions := findFigureRegions(lines, p.width, p.height)
	if len(regions) == 0 {
		return lines
	}

	rendered, err := instance.RenderPageInDPI(&requests.RenderPageInDPI{
		Page: requests.Page{
			ByIndex: &requests.PageByIndex{Document: document, Index: pageIndex},
		},
		DPI: figureDPI,
	})
	if err != nil {
		return lines
	}
	defer rendered.Cleanup()

	figures := make(map[int]line, len(regions))
	for _, region := range regions {
		crop, ok := cropRegion(rendered.Result.Image, rendered.Result.Width, rendered.Result.Height, p, region)
		if !ok {
			continue
		}
		uri, ok := encodeFigure(crop)
		if !ok {
			continue
		}
		figures[region.index] = line{
			figure: &figure{dataURI: uri},
			top:    region.top,
			bottom: region.bottom,
		}
	}
	if len(figures) == 0 {
		return lines
	}

	out := make([]line, 0, len(lines)+len(figures))
	for i, l := range lines {
		if fig, ok := figures[i]; ok {
			out = append(out, fig)
		}
		out = append(out, l)
	}
	return out
}

// findFigureRegions 找出一页里所有「文字行之间的大块空白」，这些位置可能是图表。
func findFigureRegions(lines []line, pageWidth, pageHeight float64) []figureRegion {
	if len(lines) < 2 || pageHeight <= 0 || pageWidth <= 0 {
		return nil
	}
	minGap := math.Max(medianLineHeight(lines)*3, pageHeight*figureMinGapRatio)
	left, right := contentBounds(lines)
	if right-left < pageWidth*0.3 {
		return nil
	}

	var regions []figureRegion
	for i := 1; i < len(lines); i++ {
		if gap := lines[i-1].bottom - lines[i].top; gap >= minGap {
			regions = append(regions, figureRegion{
				index:  i,
				top:    lines[i-1].bottom,
				bottom: lines[i].top,
				left:   left,
				right:  right,
			})
		}
	}
	return regions
}

// contentBounds 返回页面正文的左右边界。
func contentBounds(lines []line) (float64, float64) {
	left, right := math.Inf(1), math.Inf(-1)
	for _, l := range lines {
		if len(l.glyphs) == 0 {
			continue
		}
		left = math.Min(left, l.left)
		right = math.Max(right, l.right)
	}
	if math.IsInf(left, 1) {
		return 0, 0
	}
	return left, right
}

// medianLineHeight 返回文字行的中位高度。
func medianLineHeight(lines []line) float64 {
	heights := make([]float64, 0, len(lines))
	for _, l := range lines {
		if h := l.top - l.bottom; h > 0.5 {
			heights = append(heights, h)
		}
	}
	if len(heights) == 0 {
		return 0
	}
	sort.Float64s(heights)
	return heights[len(heights)/2]
}

// cropRegion 按区域坐标裁剪整页渲染结果。
func cropRegion(img *image.RGBA, width, height int, p page, region figureRegion) (*image.RGBA, bool) {
	if img == nil || p.height <= 0 {
		return nil, false
	}
	scale := float64(height) / p.height // 像素 / 点
	if scale <= 0 {
		return nil, false
	}

	x0 := clampInt(int(region.left*scale), 0, width)
	x1 := clampInt(int(region.right*scale), 0, width)
	y0 := clampInt(int((p.height-region.top)*scale), 0, height)
	y1 := clampInt(int((p.height-region.bottom)*scale), 0, height)
	if x1-x0 < 8 || y1-y0 < 8 {
		return nil, false
	}

	crop, ok := img.SubImage(image.Rect(x0, y0, x1, y1)).(*image.RGBA)
	if !ok || !hasInk(crop) {
		return nil, false
	}
	return crop, true
}

// hasInk 判断裁剪区域里是否有图形内容，纯白区域直接丢弃。
func hasInk(img *image.RGBA) bool {
	b := img.Bounds()
	inked, sampled := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			sampled++
			offset := img.PixOffset(x, y)
			if img.Pix[offset] < 250 || img.Pix[offset+1] < 250 || img.Pix[offset+2] < 250 {
				inked++
			}
		}
	}
	return sampled > 0 && float64(inked)/float64(sampled) >= figureMinInkRatio
}

// encodeFigure 把图片编码成 data URI。
func encodeFigure(img *image.RGBA) (string, bool) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", false
	}
	if buf.Len() > figureMaxBytes {
		return "", false
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), true
}

// clampInt 把值限制在 [low, high]。
func clampInt(v, low, high int) int {
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}
