<div align="center">

# DocBridge

**本地优先、保护隐私的 Markdown、文档与图片转换工具**

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [Deutsch](README.de-DE.md)

![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11-0078D4)
![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8)
![Wails](https://img.shields.io/badge/Wails-v2.13-DF0000)
![License](https://img.shields.io/badge/license-MIT-green)

</div>

DocBridge 是一个用 Go + Wails v2 编写的单文件桌面应用。它把 AI 产出的 Markdown 转成整洁的 Word / PDF / HTML / EPUB，也能把已有的办公文档反向提取为 Markdown，还能转换 SVG / PNG / JPG / WebP 图片。所有转换都在本机完成——不上传、不需要账号、不收集任何数据。

## 功能特性

- **Markdown → Word / PDF / HTML / EPUB**：标题、列表、表格、代码块、超链接都会保留，Mermaid 图表会渲染成图片插入文档。
- **文档 → Markdown**：支持 Word、PDF、PowerPoint、Excel、HTML、EPUB 与 CSV。
- **图片转换**：SVG 转 PNG（本机 Chrome / Edge 渲染，保留透明背景），PNG / JPG / WebP 互转；可指定宽高或倍率，支持整个目录批量转换，产物保存在源图片所在目录。
- **对图表友好**：`mermaid` 代码块会调用本机 Chrome / Edge 渲染，并以图片形式嵌入。
- **更好的 Word 排版**：表格铺满正文宽度并按内容分配列宽，图表会和它的标题留在同一页。
- **智能文件名**：文件名优先取文档标题（Front Matter 的 `title`、第一个标题或 Setext 标题），同名文件自动加序号。
- **5 种界面语言**：English、简体中文、繁體中文、日本語、Deutsch，可随时切换并本地记忆。
- **原生文件对话框**，并记住上次使用的目录。
- **100% 本地**：转换在临时目录中进行，写盘完成后立即清理。

## 支持的格式

| 方向 | 格式 |
| --- | --- |
| Markdown → | Word `.docx`、PDF `.pdf`、HTML `.html`、EPUB `.epub` |
| → Markdown | Word `.docx`、PDF `.pdf`、PowerPoint `.pptx`、Excel `.xlsx` / `.xls`、HTML `.html` / `.htm`、EPUB `.epub`、CSV `.csv` |
| 图片 | SVG `.svg` → PNG `.png`；PNG `.png`、JPG `.jpg`、WebP `.webp` 互转 |

限制说明：

- PDF 提取**文本层**，按版面还原标题、列表、表格与代码块；文字之间的图表区域会按 144 DPI 渲染成 PNG 内嵌（data URI）。扫描件 / 纯图片 PDF 没有可提取的文本，本工具不含 OCR。
- SVG 渲染依赖本机 Chrome / Chromium / Edge；缺少浏览器时会提示无法渲染。
- 不支持加密或带密码的文档。
- 不下载远程图片（`http(s)://`），只嵌入本地图片。

## 下载与运行

**方式一：安装包（推荐）**

1. 在 [Releases](https://github.com/mountaingao/go-ai-file-magic/releases) 页面下载 `DocBridge-amd64-installer.exe`。
2. 双击安装。默认装到 `C:\Program Files (x86)\DocBridge`（Windows 会请求管理员权限），自动创建开始菜单 / 桌面快捷方式，内置 `md2` 引擎，缺少 WebView2 运行时会自动安装。
3. 卸载随时可在 **设置 → 应用 → DocBridge** 中完成，或运行安装目录里的 `uninstall.exe`。

**方式二：免安装版**

1. 下载 `DocBridge.exe` 放到任意目录。
2. 准备 `md2` 引擎：执行 `go install github.com/rapatao/md2@latest`，或把 `md2.exe` 放在 `DocBridge.exe` 同目录，或通过环境变量 `DOCBRIDGE_MD2` 指定。
3. 双击 `DocBridge.exe` 运行，无需安装。

如需渲染 Mermaid 图表，请安装 Chrome / Chromium / Edge；没有浏览器时图表会回退为代码块并给出提示。

## 使用方法

**Markdown → Word / PDF / HTML / EPUB**

1. 打开「Markdown → 文档」标签页。
2. 粘贴 Markdown，选择输出格式；如果文档里有 `./img/flow.png` 这类相对图片，可以指定图片资源目录。
3. 点击「开始转换」：已设置默认保存目录时直接保存，否则选择保存位置。默认文件名取自文档标题。

**文档 → Markdown**

1. 打开「文档 → Markdown」标签页。
2. 选择文件，点击「转换为 Markdown」：已设置默认保存目录时直接保存，否则选择保存位置。

**图片转换**

1. 打开「图片转换」标签页，选择单个图片文件，或点击「选择整个目录」批量转换（不递归子目录）。
2. 选择目标格式（PNG / JPG / WebP）；SVG 转 PNG 会保留透明背景。
3. 可选填写宽、高或倍率：留空保持原始尺寸，只填一边时按比例缩放，倍率在结果上叠加。
4. 点击「开始转换」，产物写入源图片所在目录，同名文件自动追加序号。

## 从源码构建

需要 Go 1.25+、[Wails CLI v2](https://wails.io/docs/gettingstarted/installation) 和 WebView2 运行时。

```bash
# 1. 安装 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 2. 安装 Markdown 转换引擎
go install github.com/rapatao/md2@latest

# 3. 克隆并构建
git clone https://github.com/mountaingao/go-ai-file-magic.git
cd go-ai-file-magic
wails build -platform windows/amd64
```

产物位于 `build/bin/DocBridge.exe`。前端是纯 HTML/CSS/JS，直接内嵌进可执行文件，不需要 Node.js 构建。

### 版本号管理

`VERSION` 是唯一的版本来源（当前 `0.9.4`），会内嵌进程序（显示在底部状态栏），并同步到 `wails.json` 作为 exe / 安装包的版本信息。`build.ps1` 每次构建自动把尾数 +1：

```powershell
.\build.ps1                 # 版本 x.y.z -> x.y.(z+1)，编译 DocBridge.exe
.\build.ps1 -Nsis           # 同时生成 build/bin/DocBridge-amd64-installer.exe
.\build.ps1 -NoIncrement    # 只编译，版本不变
.\build.ps1 -Version 1.0.0  # 指定版本编译
```

构建失败会自动回滚版本号。直接执行 `wails build` 也可以，只是使用当前版本、不会自增；`wails dev` 不会改动版本号。

生成 Windows 安装包前，可先把 `md2` 引擎放进 `build/bin`（可选，会一起打包）：

```powershell
copy %USERPROFILE%\go\bin\md2.exe build\bin\md2.exe
.\build.ps1 -Nsis
# -> build/bin/DocBridge-amd64-installer.exe
# 默认安装到 C:\Program Files (x86)\DocBridge；如需按用户安装可加 -installscope user
```

```bash
wails dev          # 热重载开发
go test ./...      # 单元测试 + 集成测试
```

## 架构

DocBridge 采用六边形（端口与适配器）架构，转换引擎可替换而不影响界面：

```
internal/domain      用例：转换流程、校验、默认文件名
internal/ports       出站接口（转换器、对话框、写文件、设置）
internal/engines     适配器：md2（CLI）、markitdown（纯 Go）与 imageconv（SVG 渲染 + 位图编解码）
internal/adapters    Wails 绑定、原生对话框、文件系统、配置存储
```

- `domain` 不导入 Wails 或任何具体引擎。
- `md2` 通过 `os/exec` 以 CLI 方式调用；`markitdown` 以内嵌库方式使用。
- `imageconv` 对 SVG 调用无头 Chrome / Edge 截图，位图则由纯 Go 编解码；WebP 编码使用 `gen2brain/webp`（无 CGo）。
- 生成的 `.docx` 会做一次后处理，优化表格列宽并让图表与标题保持同页。

## 隐私

DocBridge 自身不发起任何网络请求。Markdown、图片与文档始终留在本机；临时文件写在系统临时目录，转换完成后立即删除。设置（上次目录、语言）仅保存在本地。

## 问题排查

DocBridge 会把日志写入 `%LOCALAPPDATA%\DocBridge\logs\docbridge.log`（包含版本号、转换开始/结束、引擎错误、panic 与堆栈）。如果窗口意外关闭或转换失败，请把该文件附在 Issue 里。

- 已设置默认保存目录时，点击转换会**直接保存**到该目录（同名文件自动加序号）；未设置时才弹出保存对话框。
- PDF 在本机渲染：含 Mermaid 图表时使用无头 Chrome / Chromium / Edge，普通文档使用纯 Go 渲染器（无需浏览器）。
- PDF 导入提取文本层，图表渲染成 PNG 内嵌；不含 OCR。

## 使用协议

DocBridge 基于 [MIT 许可证](LICENSE) 开源。你可以自由使用（包括商业用途）、修改和再分发，只需保留版权与许可声明。

第三方组件遵循各自的许可证（见下文）。其中部分随程序分发或在运行时会调用，请同时遵守它们的条款。

## 致谢

DocBridge 离不开这些优秀的开源项目：

| 项目 | 用途 | 许可证 |
| --- | --- | --- |
| [Wails v2](https://github.com/wailsapp/wails) | 桌面外壳（Go + WebView2） | MIT |
| [md2](https://github.com/rapatao/md2) | Markdown → DOCX / PDF / HTML / EPUB 引擎 | MIT |
| [markitdown](https://github.com/conductor-oss/markitdown) | 文档 → Markdown 提取（Office、HTML、EPUB、CSV） | Apache-2.0 |
| [goldmark](https://github.com/yuin/goldmark) | md2 使用的 Markdown 解析器 | MIT |
| [Chroma](https://github.com/alecthomas/chroma) | 生成文档中的代码高亮 | MIT |
| [PDFium / go-pdfium](https://github.com/klippa-app/go-pdfium) | PDF 文本提取（WASM 版本） | MIT / BSD-3-Clause |
| [Excelize](https://github.com/xuri/excelize) | markitdown 使用的 Excel 解析 | BSD-3-Clause |
| [gen2brain/webp](https://github.com/gen2brain/webp) | WebP 图片编解码（无 CGo） | MIT |

字体、图标与图表渲染依赖系统的 WebView2 / Chrome 引擎。完整依赖列表见 `go.sum`，各项目的仓库中有完整的许可证文本。

## 参与贡献

欢迎提交 Issue 和 Pull Request。提交前请先运行 `go test ./...`，并保持六边形边界（`internal/domain` 中不要导入具体引擎）。
