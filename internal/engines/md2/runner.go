// Package md2 封装 rapatao/md2 命令行工具，实现 Markdown → Word/PDF 的转换。
//
// md2 只发布 CLI（内部包不可导入），因此适配器通过 os/exec 调用它：
// 在临时目录中写入 Markdown、执行转换、读取产物并清理临时文件。
// 临时文件的细节完全封装在本包内，domain 层不可见。
package md2

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"docbridge/internal/ports"
)

// ErrNotInstalled 表示系统中找不到 md2 可执行文件。
var ErrNotInstalled = errors.New(
	"未找到 md2 转换引擎：请执行 `go install github.com/rapatao/md2@latest`，" +
		"或将 md2 可执行文件放到本程序同目录，或设置环境变量 DOCBRIDGE_MD2 指向它")

// Runner 负责定位并执行 md2 命令。
type Runner struct {
	path string
}

// New 创建 Runner 并尝试定位 md2。定位失败不会报错，
// 而是在实际转换与状态探测时报告不可用。
func New() *Runner {
	return &Runner{path: LocateBinary()}
}

// Path 返回已定位到的 md2 可执行文件路径（可能为空）。
func (r *Runner) Path() string {
	return r.path
}

// Available 报告 md2 是否已定位成功。
func (r *Runner) Available() bool {
	return r.path != ""
}

// LocateBinary 依次在 DOCBRIDGE_MD2、程序所在目录、PATH 中查找 md2。
func LocateBinary() string {
	if custom := strings.TrimSpace(os.Getenv("DOCBRIDGE_MD2")); custom != "" {
		if isExecutable(custom) {
			return custom
		}
		return ""
	}

	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for _, candidate := range []string{
			filepath.Join(dir, "md2.exe"),
			filepath.Join(dir, "md2"),
			filepath.Join(dir, "bin", "md2.exe"),
			filepath.Join(dir, "bin", "md2"),
		} {
			if isExecutable(candidate) {
				return candidate
			}
		}
	}

	if resolved, err := exec.LookPath("md2"); err == nil {
		return resolved
	}
	return ""
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// Probe 报告 md2 与图表渲染所需浏览器的状态。
func (r *Runner) Probe(ctx context.Context) []ports.EngineInfo {
	md2Info := ports.EngineInfo{Code: "md2", Name: "md2"}
	if !r.Available() {
		md2Info.Detail = "未安装或不在此程序的搜索路径中"
	} else if version, err := r.version(ctx); err != nil {
		md2Info.Detail = "无法执行：" + err.Error()
	} else {
		md2Info.Available = true
		md2Info.Detail = version
	}

	browserInfo := ports.EngineInfo{Code: "browser", Name: "图表渲染浏览器"}
	if browser, ok := DetectBrowser(); ok {
		browserInfo.Available = true
		browserInfo.Detail = filepath.Base(browser)
	} else {
		browserInfo.Detail = "未找到 Chrome/Chromium/Edge，Mermaid 图表将回退为代码块"
	}

	return []ports.EngineInfo{md2Info, browserInfo}
}

func (r *Runner) version(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	out, err := newCommand(ctx, r.path, "-version").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// newCommand 构造 md2 命令，并保证子进程不弹出控制台窗口。
func newCommand(ctx context.Context, path string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, path, args...)
	applySysProcAttr(cmd)
	return cmd
}

// convert 调用 md2 完成一次转换并返回产物字节。
func (r *Runner) convert(ctx context.Context, markdown []byte, format string, opts ports.ConvertOptions) (ports.ConversionOutput, error) {
	if !r.Available() {
		return ports.ConversionOutput{}, ErrNotInstalled
	}

	tmpDir, err := os.MkdirTemp("", "docbridge-md2-*")
	if err != nil {
		return ports.ConversionOutput{}, fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	if baseDir := strings.TrimSpace(opts.BaseDir); baseDir != "" {
		// md2 以输入文件所在目录解析相对图片路径，而临时文件在系统临时目录中，
		// 因此先把相对图片暂存到临时目录，再改写 Markdown 中的引用。
		markdown = stageLocalImages(markdown, baseDir, tmpDir)
	}

	inputPath := filepath.Join(tmpDir, "input.md")
	if err := os.WriteFile(inputPath, markdown, 0o600); err != nil {
		return ports.ConversionOutput{}, fmt.Errorf("写入临时 Markdown 失败: %w", err)
	}

	outputPath := filepath.Join(tmpDir, "output."+format)
	args := []string{
		"-f", format,
		"-render", "mermaid",
		"-o", outputPath,
		inputPath,
	}

	cmd := newCommand(ctx, r.path, args...)
	if baseDir := strings.TrimSpace(opts.BaseDir); baseDir != "" {
		cmd.Dir = baseDir
	}

	var stderr bytes.Buffer
	cmd.Stdout = io.Discard
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return ports.ConversionOutput{}, fmt.Errorf("md2 转换失败: %s", failureDetail(stderr.String(), err))
	}

	data, err := os.ReadFile(outputPath)
	if err != nil {
		return ports.ConversionOutput{}, fmt.Errorf("读取转换结果失败: %w", err)
	}
	if err := validateSignature(data, format); err != nil {
		return ports.ConversionOutput{}, err
	}

	// md2 的 docx 表格列宽均分、图片容易与标题分页，这里在产物上修正；
	// 修补失败时保留原始产物，不影响转换成功。
	if format == "docx" {
		if polished, err := polishDocx(data); err == nil {
			data = polished
		}
	}

	return ports.ConversionOutput{Data: data, Warnings: parseWarnings(stderr.String())}, nil
}

// validateSignature 校验产物文件头，避免把错误输出当作成功结果返回。
func validateSignature(data []byte, format string) error {
	switch format {
	case "docx", "epub":
		if len(data) < 4 || !bytes.Equal(data[:4], []byte{'P', 'K', 0x03, 0x04}) {
			return fmt.Errorf("md2 返回的内容不是有效的 .%s 文件", format)
		}
	case "pdf":
		if len(data) < 5 || string(data[:5]) != "%PDF-" {
			return errors.New("md2 返回的内容不是有效的 PDF 文件")
		}
	case "html":
		head := bytes.ToLower(data)
		if len(head) > 2048 {
			head = head[:2048]
		}
		if !bytes.Contains(head, []byte("<html")) && !bytes.Contains(head, []byte("<!doctype html")) {
			return errors.New("md2 返回的内容不是有效的 HTML 文件")
		}
	}
	return nil
}

// failureDetail 将 stderr 中 md2 的提示与退出错误合并成可读信息。
func failureDetail(stderr string, runErr error) string {
	if msg := strings.TrimSpace(stderr); msg != "" {
		return msg
	}
	return runErr.Error()
}

// parseWarnings 提取 md2 写入 stderr 的非致命提示（如图表渲染失败回退）。
func parseWarnings(stderr string) []string {
	var warnings []string
	for _, line := range strings.Split(stderr, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "md2:") {
			msg := strings.TrimSpace(strings.TrimPrefix(line, "md2:"))
			// 纯 Go PDF 渲染器遇到复杂内容会自动回退到无头浏览器并成功产出，
			// 这条内部提示对用户没有意义，不展示。
			if strings.HasPrefix(msg, "pure-Go PDF failed") {
				continue
			}
			warnings = append(warnings, msg)
		}
	}
	return warnings
}

var markdownImagePattern = regexp.MustCompile(`!\[([^\]]*)\]\(\s*(<[^>]*>|[^()\s]+)([^)]*)\)`)

// stageLocalImages 把相对图片复制到工作目录并通过相对路径引用。
//
// md2 以输入 Markdown 所在目录解析相对图片，而输入文件位于临时目录；
// 同时它会把 "C:" 这类盘符当作 URL scheme 而忽略绝对路径，
// 因此不能直接改写为绝对路径，只能把图片暂存到临时目录中一并引用。
func stageLocalImages(markdown []byte, baseDir, workDir string) []byte {
	baseDir, err := filepath.Abs(baseDir)
	if err != nil {
		return markdown
	}

	staged := make(map[string]string)

	return markdownImagePattern.ReplaceAllFunc(markdown, func(match []byte) []byte {
		parts := markdownImagePattern.FindSubmatch(match)
		if len(parts) < 4 {
			return match
		}

		destination := string(parts[2])
		if strings.HasPrefix(destination, "<") && strings.HasSuffix(destination, ">") {
			destination = destination[1 : len(destination)-1]
		}
		if !isRelativeAsset(destination) {
			return match
		}

		decoded, decodeErr := url.PathUnescape(destination)
		if decodeErr != nil {
			decoded = destination
		}
		resolved := filepath.Join(baseDir, filepath.FromSlash(decoded))

		relative, ok := staged[resolved]
		if !ok {
			data, readErr := os.ReadFile(resolved)
			if readErr != nil {
				// 读取失败时保留原始引用，由 md2 给出可见的告警并回退为替代文本。
				return match
			}
			relative = filepath.ToSlash(filepath.Join("assets", fmt.Sprintf("%d%s", len(staged)+1, filepath.Ext(resolved))))
			target := filepath.Join(workDir, filepath.FromSlash(relative))
			if mkErr := os.MkdirAll(filepath.Dir(target), 0o755); mkErr != nil {
				return match
			}
			if writeErr := os.WriteFile(target, data, 0o644); writeErr != nil {
				return match
			}
			staged[resolved] = relative
		}

		return []byte("![" + string(parts[1]) + "](" + relative + string(parts[3]) + ")")
	})
}

// isRelativeAsset 判断图片目标是否为需要按资源目录解析的本地相对路径。
func isRelativeAsset(target string) bool {
	if target == "" {
		return false
	}
	lower := strings.ToLower(target)
	for _, prefix := range []string{"data:", "http://", "https://", "//", "#"} {
		if strings.HasPrefix(lower, prefix) {
			return false
		}
	}
	if filepath.IsAbs(target) || (len(target) > 1 && target[1] == ':') {
		return false
	}
	return true
}
