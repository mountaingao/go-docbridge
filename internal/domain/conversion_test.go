package domain

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"docbridge/internal/ports"
)

// ---------- 测试替身 ----------

type fakeDocumentConverter struct {
	output   ports.ConversionOutput
	err      error
	calls    int
	lastMark []byte
	lastOpts ports.ConvertOptions
}

func (f *fakeDocumentConverter) Convert(_ context.Context, markdown []byte, opts ports.ConvertOptions) (ports.ConversionOutput, error) {
	f.calls++
	f.lastMark = markdown
	f.lastOpts = opts
	return f.output, f.err
}

type fakeToMarkdown struct {
	output ports.ConversionOutput
	err    error
	calls  int
}

func (f *fakeToMarkdown) ConvertFromFile(_ context.Context, _ string) (ports.ConversionOutput, error) {
	f.calls++
	return f.output, f.err
}

type fakePicker struct {
	savePath  string
	saveName  string
	saveDir   string
	filters   []ports.FileFilter
	saveErr   error
	saveCalls int

	openPath string
	openErr  error

	dirPath string
	dirErr  error
}

func (f *fakePicker) SaveFile(_ context.Context, defaultName, defaultDir string, filters []ports.FileFilter) (string, error) {
	f.saveCalls++
	f.saveName = defaultName
	f.saveDir = defaultDir
	f.filters = filters
	return f.savePath, f.saveErr
}

func (f *fakePicker) OpenFile(_ context.Context, _ string, _ []ports.FileFilter) (string, error) {
	return f.openPath, f.openErr
}

func (f *fakePicker) PickDirectory(_ context.Context, _ string) (string, error) {
	return f.dirPath, f.dirErr
}

type fakeWriter struct {
	path string
	data []byte
	err  error
}

func (f *fakeWriter) WriteFile(path string, data []byte) error {
	f.path = path
	f.data = data
	return f.err
}

type fakeSettings struct {
	current ports.Settings
	saves   int
}

func (f *fakeSettings) Load() ports.Settings { return f.current }

func (f *fakeSettings) Save(settings ports.Settings) error {
	f.current = settings
	f.saves++
	return nil
}

type fakeProbe struct {
	infos []ports.EngineInfo
}

func (f *fakeProbe) Probe(context.Context) []ports.EngineInfo { return f.infos }

func newTestService(t *testing.T, docx, pdf *fakeDocumentConverter, toMD *fakeToMarkdown, picker *fakePicker, writer *fakeWriter, settings *fakeSettings, probes ...ports.EngineProbe) *Service {
	t.Helper()
	service := NewService(docx, pdf, &fakeDocumentConverter{}, &fakeDocumentConverter{}, toMD, nil, picker, writer, settings, probes...)
	service.now = func() time.Time { return time.Date(2026, 11, 26, 15, 30, 12, 0, time.Local) }
	return service
}

// ---------- 正向转换 ----------

func TestConvertMarkdownToDocx(t *testing.T) {
	docx := &fakeDocumentConverter{output: ports.ConversionOutput{Data: []byte("docx-bytes"), Warnings: []string{"图表回退为代码块"}}}
	pdf := &fakeDocumentConverter{}
	picker := &fakePicker{savePath: filepath.Join(t.TempDir(), "report.docx")}
	writer := &fakeWriter{}
	missingDir := filepath.Join(t.TempDir(), "missing")
	settings := &fakeSettings{current: ports.Settings{LastOutputDir: missingDir}}

	service := newTestService(t, docx, pdf, &fakeToMarkdown{}, picker, writer, settings)

	result, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{
		Markdown: "# 标题",
		Format:   FormatDocx,
		AssetDir: `C:\assets`,
	})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}

	if docx.calls != 1 || pdf.calls != 0 {
		t.Fatalf("期望只调用 docx 引擎，实际 docx=%d pdf=%d", docx.calls, pdf.calls)
	}
	if string(docx.lastMark) != "# 标题" {
		t.Errorf("Markdown 未完整传给引擎: %q", docx.lastMark)
	}
	if docx.lastOpts.BaseDir != `C:\assets` {
		t.Errorf("资源目录未传给引擎: %q", docx.lastOpts.BaseDir)
	}
	if writer.path != picker.savePath || string(writer.data) != "docx-bytes" {
		t.Errorf("写入内容不正确: path=%q data=%q", writer.path, writer.data)
	}
	if picker.saveName != "标题.docx" {
		t.Errorf("默认文件名应取文档标题: %q", picker.saveName)
	}
	if picker.saveDir != missingDir {
		t.Errorf("应使用上次保存目录作为默认目录: %q", picker.saveDir)
	}
	if len(picker.filters) != 1 || picker.filters[0].Pattern != "*.docx" {
		t.Errorf("保存对话框过滤器不正确: %+v", picker.filters)
	}
	if result.OutputPath != picker.savePath || result.Format != FormatDocx {
		t.Errorf("返回结果不正确: %+v", result)
	}
	if len(result.Warnings) != 1 {
		t.Errorf("警告应透传给界面: %+v", result.Warnings)
	}
	if settings.current.LastOutputDir != filepath.Dir(picker.savePath) || settings.saves != 1 {
		t.Errorf("应记住本次保存目录: %+v saves=%d", settings.current, settings.saves)
	}
}

func TestConvertMarkdownToPDF(t *testing.T) {
	docx := &fakeDocumentConverter{}
	pdf := &fakeDocumentConverter{output: ports.ConversionOutput{Data: []byte("%PDF-1.7")}}
	picker := &fakePicker{savePath: filepath.Join(t.TempDir(), "out.pdf")}
	service := newTestService(t, docx, pdf, &fakeToMarkdown{}, picker, &fakeWriter{}, &fakeSettings{})

	result, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "内容", Format: FormatPDF})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if docx.calls != 0 || pdf.calls != 1 {
		t.Fatalf("期望只调用 pdf 引擎，实际 docx=%d pdf=%d", docx.calls, pdf.calls)
	}
	if result.Format != FormatPDF {
		t.Errorf("返回格式不正确: %v", result.Format)
	}
	if picker.filters[0].Pattern != "*.pdf" {
		t.Errorf("PDF 过滤器不正确: %+v", picker.filters)
	}
}

func TestConvertMarkdownFallsBackToTimestampName(t *testing.T) {
	docx := &fakeDocumentConverter{output: ports.ConversionOutput{Data: []byte("docx-bytes")}}
	picker := &fakePicker{savePath: filepath.Join(t.TempDir(), "out.docx")}
	service := newTestService(t, docx, &fakeDocumentConverter{}, &fakeToMarkdown{}, picker, &fakeWriter{}, &fakeSettings{})

	if _, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "只有正文，没有任何标题", Format: FormatDocx}); err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if picker.saveName != "DocBridge_20261126_153012.docx" {
		t.Errorf("无标题时应回退到时间戳文件名: %q", picker.saveName)
	}
}

func TestConvertMarkdownToHTMLAndEPUB(t *testing.T) {
	htmlConverter := &fakeDocumentConverter{output: ports.ConversionOutput{Data: []byte("<!DOCTYPE html><html></html>")}}
	epubConverter := &fakeDocumentConverter{output: ports.ConversionOutput{Data: []byte("PK\x03\x04")}}
	picker := &fakePicker{savePath: filepath.Join(t.TempDir(), "out.html")}
	writer := &fakeWriter{}
	settings := &fakeSettings{}
	service := NewService(
		&fakeDocumentConverter{}, &fakeDocumentConverter{},
		htmlConverter, epubConverter,
		&fakeToMarkdown{}, nil, picker, writer, settings,
	)

	if _, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "# 页面", Format: FormatHTML}); err != nil {
		t.Fatalf("HTML 转换失败: %v", err)
	}
	if htmlConverter.calls != 1 || !strings.HasPrefix(string(writer.data), "<!DOCTYPE html>") {
		t.Errorf("HTML 路由不正确: calls=%d data=%q", htmlConverter.calls, writer.data)
	}
	if picker.filters[0].Pattern != "*.html" {
		t.Errorf("HTML 过滤器不正确: %+v", picker.filters)
	}

	picker.savePath = filepath.Join(t.TempDir(), "book.epub")
	settings.current.LastOutputDir = ""
	if _, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "# 书", Format: FormatEPUB}); err != nil {
		t.Fatalf("EPUB 转换失败: %v", err)
	}
	if epubConverter.calls != 1 {
		t.Errorf("EPUB 路由不正确: calls=%d", epubConverter.calls)
	}
	if picker.filters[0].Pattern != "*.epub" {
		t.Errorf("EPUB 过滤器不正确: %+v", picker.filters)
	}
}

func TestConvertMarkdownRejectsEmptyInput(t *testing.T) {
	docx := &fakeDocumentConverter{}
	service := newTestService(t, docx, &fakeDocumentConverter{}, &fakeToMarkdown{}, &fakePicker{}, &fakeWriter{}, &fakeSettings{})

	if _, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "   \n\t ", Format: FormatDocx}); !errors.Is(err, ErrEmptyMarkdown) {
		t.Fatalf("期望 ErrEmptyMarkdown，实际: %v", err)
	}
	if docx.calls != 0 {
		t.Errorf("输入为空时不应调用引擎")
	}
}

func TestConvertMarkdownRejectsUnsupportedFormat(t *testing.T) {
	service := newTestService(t, &fakeDocumentConverter{}, &fakeDocumentConverter{}, &fakeToMarkdown{}, &fakePicker{}, &fakeWriter{}, &fakeSettings{})

	if _, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "# x", Format: FormatMarkdown}); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("期望 ErrUnsupportedFormat，实际: %v", err)
	}
}

func TestConvertMarkdownCanceled(t *testing.T) {
	docx := &fakeDocumentConverter{output: ports.ConversionOutput{Data: []byte("x")}}
	writer := &fakeWriter{}
	picker := &fakePicker{savePath: ""}
	service := newTestService(t, docx, &fakeDocumentConverter{}, &fakeToMarkdown{}, picker, writer, &fakeSettings{})

	_, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "# x", Format: FormatDocx})
	if !errors.Is(err, ErrCanceled) {
		t.Fatalf("期望 ErrCanceled，实际: %v", err)
	}
	if writer.path != "" {
		t.Errorf("取消保存后不应写文件")
	}
}

func TestConvertMarkdownAppendsExtension(t *testing.T) {
	dir := t.TempDir()
	docx := &fakeDocumentConverter{output: ports.ConversionOutput{Data: []byte("x")}}
	writer := &fakeWriter{}
	picker := &fakePicker{savePath: filepath.Join(dir, "report")}
	service := newTestService(t, docx, &fakeDocumentConverter{}, &fakeToMarkdown{}, picker, writer, &fakeSettings{})

	result, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "# x", Format: FormatDocx})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if result.OutputPath != filepath.Join(dir, "report.docx") {
		t.Errorf("缺少扩展名时应自动补全: %q", result.OutputPath)
	}
}

func TestConvertMarkdownSavesDirectlyWhenOutputDirSet(t *testing.T) {
	dir := t.TempDir()
	docx := &fakeDocumentConverter{output: ports.ConversionOutput{Data: []byte("docx-bytes")}}
	writer := &fakeWriter{}
	picker := &fakePicker{savePath: filepath.Join(t.TempDir(), "unused.docx")}
	settings := &fakeSettings{current: ports.Settings{LastOutputDir: dir}}
	service := newTestService(t, docx, &fakeDocumentConverter{}, &fakeToMarkdown{}, picker, writer, settings)

	result, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "# 报告", Format: FormatDocx})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if picker.saveCalls != 0 {
		t.Errorf("已设置保存目录时不应弹出保存对话框")
	}
	want := filepath.Join(dir, "报告.docx")
	if writer.path != want || result.OutputPath != want {
		t.Errorf("应直接保存到默认目录: writer=%q result=%q", writer.path, result.OutputPath)
	}
}

func TestConvertMarkdownSuffixesDuplicateWhenSavingDirectly(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "报告.docx"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	docx := &fakeDocumentConverter{output: ports.ConversionOutput{Data: []byte("new")}}
	writer := &fakeWriter{}
	settings := &fakeSettings{current: ports.Settings{LastOutputDir: dir}}
	service := newTestService(t, docx, &fakeDocumentConverter{}, &fakeToMarkdown{}, &fakePicker{}, writer, settings)

	if _, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "# 报告", Format: FormatDocx}); err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if want := filepath.Join(dir, "报告 (2).docx"); writer.path != want {
		t.Errorf("同名文件应自动加序号: %q", writer.path)
	}
}

func TestConvertDocumentSavesDirectlyWhenOutputDirSet(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(t.TempDir(), "规格说明.docx")
	if err := os.WriteFile(input, []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}

	toMD := &fakeToMarkdown{output: ports.ConversionOutput{Data: []byte("# 规格说明")}}
	writer := &fakeWriter{}
	picker := &fakePicker{savePath: filepath.Join(t.TempDir(), "unused.md")}
	settings := &fakeSettings{current: ports.Settings{LastOutputDir: dir}}
	service := newTestService(t, &fakeDocumentConverter{}, &fakeDocumentConverter{}, toMD, picker, writer, settings)

	result, err := service.ConvertDocument(context.Background(), DocumentRequest{InputPath: input})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if picker.saveCalls != 0 {
		t.Errorf("已设置保存目录时不应弹出保存对话框")
	}
	want := filepath.Join(dir, "规格说明.md")
	if writer.path != want || result.OutputPath != want {
		t.Errorf("应直接保存到默认目录: writer=%q result=%q", writer.path, result.OutputPath)
	}
}

func TestConvertMarkdownPropagatesEngineError(t *testing.T) {
	docx := &fakeDocumentConverter{err: errors.New("md2 转换失败")}
	service := newTestService(t, docx, &fakeDocumentConverter{}, &fakeToMarkdown{}, &fakePicker{savePath: "x.docx"}, &fakeWriter{}, &fakeSettings{})

	if _, err := service.ConvertMarkdown(context.Background(), MarkdownRequest{Markdown: "# x", Format: FormatDocx}); err == nil {
		t.Fatal("引擎错误应向上返回")
	}
}

// ---------- 反向转换 ----------

func TestConvertDocumentToMarkdown(t *testing.T) {
	input := filepath.Join(t.TempDir(), "规格说明.docx")
	if err := os.WriteFile(input, []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}

	toMD := &fakeToMarkdown{output: ports.ConversionOutput{Data: []byte("# 规格说明")}}
	writer := &fakeWriter{}
	picker := &fakePicker{savePath: filepath.Join(t.TempDir(), "规格说明.md")}
	settings := &fakeSettings{}
	service := newTestService(t, &fakeDocumentConverter{}, &fakeDocumentConverter{}, toMD, picker, writer, settings)

	result, err := service.ConvertDocument(context.Background(), DocumentRequest{InputPath: input})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if toMD.calls != 1 {
		t.Fatalf("应调用一次反向引擎")
	}
	if string(writer.data) != "# 规格说明" {
		t.Errorf("Markdown 未写入: %q", writer.data)
	}
	if picker.saveName != "规格说明.md" {
		t.Errorf("默认文件名应沿用输入文件名: %q", picker.saveName)
	}
	if result.Format != FormatMarkdown {
		t.Errorf("返回格式不正确: %v", result.Format)
	}
	if settings.current.LastInputDir != filepath.Dir(input) {
		t.Errorf("应记住输入目录: %+v", settings.current)
	}
}

func TestConvertDocumentAcceptsOfficeAndWebFormats(t *testing.T) {
	cases := []string{"deck.pptx", "sheet.xlsx", "legacy.xls", "page.html", "page.htm", "book.epub", "data.csv"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			input := filepath.Join(t.TempDir(), name)
			if err := os.WriteFile(input, []byte("fixture"), 0o644); err != nil {
				t.Fatal(err)
			}
			toMD := &fakeToMarkdown{output: ports.ConversionOutput{Data: []byte("# 内容")}}
			service := newTestService(t, &fakeDocumentConverter{}, &fakeDocumentConverter{}, toMD, &fakePicker{savePath: filepath.Join(t.TempDir(), "out.md")}, &fakeWriter{}, &fakeSettings{})

			if _, err := service.ConvertDocument(context.Background(), DocumentRequest{InputPath: input}); err != nil {
				t.Fatalf("应支持 %s: %v", name, err)
			}
			if toMD.calls != 1 {
				t.Errorf("应调用反向引擎")
			}
		})
	}
}

func TestConvertDocumentNoTextLayer(t *testing.T) {
	input := filepath.Join(t.TempDir(), "scan.pdf")
	if err := os.WriteFile(input, []byte("%PDF-1.7"), 0o644); err != nil {
		t.Fatal(err)
	}
	toMD := &fakeToMarkdown{output: ports.ConversionOutput{Data: []byte(" \n\t ")}}
	picker := &fakePicker{savePath: filepath.Join(t.TempDir(), "scan.md")}
	service := newTestService(t, &fakeDocumentConverter{}, &fakeDocumentConverter{}, toMD, picker, &fakeWriter{}, &fakeSettings{})

	_, err := service.ConvertDocument(context.Background(), DocumentRequest{InputPath: input})
	if !errors.Is(err, ErrNoTextLayer) {
		t.Fatalf("期望 ErrNoTextLayer，实际: %v", err)
	}
}

func TestConvertDocumentRejectsUnsupportedSource(t *testing.T) {
	input := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(input, []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	service := newTestService(t, &fakeDocumentConverter{}, &fakeDocumentConverter{}, &fakeToMarkdown{}, &fakePicker{}, &fakeWriter{}, &fakeSettings{})

	if _, err := service.ConvertDocument(context.Background(), DocumentRequest{InputPath: input}); !errors.Is(err, ErrUnsupportedSource) {
		t.Fatalf("期望 ErrUnsupportedSource，实际: %v", err)
	}
}

func TestConvertDocumentMissingFile(t *testing.T) {
	service := newTestService(t, &fakeDocumentConverter{}, &fakeDocumentConverter{}, &fakeToMarkdown{}, &fakePicker{}, &fakeWriter{}, &fakeSettings{})

	if _, err := service.ConvertDocument(context.Background(), DocumentRequest{InputPath: "not-exist.pdf"}); !errors.Is(err, ErrSourceNotFound) {
		t.Fatalf("期望 ErrSourceNotFound，实际: %v", err)
	}
}

// ---------- 设置与状态 ----------

func TestChooseOutputDirectory(t *testing.T) {
	dir := t.TempDir()
	picker := &fakePicker{dirPath: dir}
	settings := &fakeSettings{}
	service := newTestService(t, &fakeDocumentConverter{}, &fakeDocumentConverter{}, &fakeToMarkdown{}, picker, &fakeWriter{}, settings)

	chosen, err := service.ChooseOutputDirectory(context.Background())
	if err != nil {
		t.Fatalf("选择目录失败: %v", err)
	}
	if chosen != dir || settings.current.LastOutputDir != dir {
		t.Errorf("目录未记住: chosen=%q settings=%+v", chosen, settings.current)
	}
}

func TestChooseAssetDirectoryCanceled(t *testing.T) {
	settings := &fakeSettings{}
	service := newTestService(t, &fakeDocumentConverter{}, &fakeDocumentConverter{}, &fakeToMarkdown{}, &fakePicker{dirPath: ""}, &fakeWriter{}, settings)

	chosen, err := service.ChooseAssetDirectory(context.Background())
	if err != nil || chosen != "" {
		t.Fatalf("取消选择应返回空值: chosen=%q err=%v", chosen, err)
	}
	if settings.saves != 0 {
		t.Errorf("取消选择不应写入设置")
	}
}

func TestSystemStatusAggregatesProbes(t *testing.T) {
	probeA := &fakeProbe{infos: []ports.EngineInfo{
		{Code: "md2", Name: "md2", Available: true, Detail: "md2 0.10.2"},
		{Code: "browser", Name: "图表渲染浏览器", Available: false},
	}}
	probeB := &fakeProbe{infos: []ports.EngineInfo{{Code: "markitdown", Name: "markitdown", Available: true}}}
	service := newTestService(t, &fakeDocumentConverter{}, &fakeDocumentConverter{}, &fakeToMarkdown{}, &fakePicker{}, &fakeWriter{}, &fakeSettings{}, probeA, probeB)

	status := service.SystemStatus(context.Background())
	if len(status.Engines) != 3 {
		t.Fatalf("期望聚合 3 个组件状态，实际 %d", len(status.Engines))
	}
	if status.Engines[0].Code != "md2" {
		t.Errorf("组件标识应透传: %+v", status.Engines[0])
	}
	if status.Engines[1].Available {
		t.Errorf("浏览器状态应透传为不可用")
	}
}
