<div align="center">

# DocBridge

**A local, privacy-first converter for Markdown, documents and images**

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [Deutsch](README.de-DE.md)

![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11-0078D4)
![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8)
![Wails](https://img.shields.io/badge/Wails-v2.13-DF0000)
![License](https://img.shields.io/badge/license-MIT-green)

</div>

DocBridge is a single-file desktop app built with Go + Wails v2. It turns AI-generated Markdown into clean Word / PDF / HTML / EPUB documents, converts existing office documents back into Markdown, and converts SVG / PNG / JPG / WebP images. Everything runs on your machine — no upload, no account, no telemetry.

## Features

- **Markdown → Word / PDF / HTML / EPUB** — headings, lists, tables, code blocks and links are preserved; Mermaid diagrams are rendered as images.
- **Documents → Markdown** — Word, PDF, PowerPoint, Excel, HTML, EPUB and CSV are supported.
- **Image conversion** — SVG to PNG rendered by local Chrome / Edge with transparency preserved; PNG / JPG / WebP interconversion with optional width, height or scale, plus whole-folder batch conversion. Results are written next to the source image.
- **Mermaid & diagram friendly** — fenced `mermaid` blocks are rasterized with your local Chrome / Edge and embedded in the document.
- **Better Word layout** — tables are expanded to the full text width with content-aware column widths, and diagrams stay on the same page as their heading.
- **Smart file names** — names default to the Markdown document title (front matter `title`, first heading, or Setext title); duplicates get a numeric suffix.
- **5 UI languages** — English, 简体中文, 繁體中文, 日本語, Deutsch, switchable at any time and remembered locally.
- **Native file dialogs** and remembered last-used folders.
- **100% local** — conversions are done in a temporary folder that is deleted right after the file is written.

## Supported formats

| Direction | Formats |
| --- | --- |
| Markdown → | Word `.docx`, PDF `.pdf`, HTML `.html`, EPUB `.epub` |
| → Markdown | Word `.docx`, PDF `.pdf`, PowerPoint `.pptx`, Excel `.xlsx` / `.xls`, HTML `.html` / `.htm`, EPUB `.epub`, CSV `.csv` |
| Images | SVG `.svg` → PNG `.png`; PNG `.png`, JPG `.jpg` and WebP `.webp` interconversion |

Limitations:

- PDF import extracts the **text layer** and restores headings, lists, tables and code blocks; figure areas between text lines are rendered to PNG at 144 DPI and embedded as data URIs. Scanned / image-only PDFs have no text to extract, and OCR is not included.
- SVG rendering requires Chrome / Chromium / Edge; without a browser the app reports that it cannot render.
- Encrypted or password-protected files are not supported.
- Remote images (`http(s)://`) are not downloaded; only local images are embedded.

## Download & run

**Option A — installer (recommended)**

1. Download `DocBridge-amd64-installer.exe` from the [Releases](https://github.com/mountaingao/go-ai-file-magic/releases) page.
2. Run it. It installs to `C:\Program Files (x86)\DocBridge` (Windows will ask for administrator approval), creates Start Menu / desktop shortcuts, bundles the `md2` engine and installs the WebView2 runtime if it is missing.
3. Uninstall anytime from **Settings → Apps → DocBridge**, or by running `uninstall.exe` in the install folder.

**Option B — portable**

1. Download `DocBridge.exe` and put it in any folder.
2. Provide the `md2` engine — install it with `go install github.com/rapatao/md2@latest`, or place `md2.exe` next to `DocBridge.exe`, or point `DOCBRIDGE_MD2` at it.
3. Run `DocBridge.exe`. No installation required.

For Mermaid rendering, install Chrome / Chromium / Edge. Without it, diagrams fall back to plain code blocks with a warning.

## Usage

**Markdown → Word / PDF / HTML / EPUB**

1. Open the **Markdown → Document** tab.
2. Paste your Markdown, choose an output format, optionally pick an image asset folder for relative images such as `./img/flow.png`.
3. Click **Convert**: if a default save folder is set, the result is saved there directly; otherwise choose a save location. The default file name comes from the document title.

**Document → Markdown**

1. Open the **Document → Markdown** tab.
2. Choose a document and click **Convert to Markdown**: if a default save folder is set, the result is saved there directly; otherwise pick where to save.

**Image conversion**

1. Open the **Image conversion** tab and choose a single image, or click **Choose a folder** for batch conversion (subfolders are not scanned).
2. Pick the target format (PNG / JPG / WebP); SVG to PNG keeps transparency.
3. Optionally set width, height or scale: leave blank to keep the original size, setting one side scales proportionally, and scale multiplies the result.
4. Click **Convert** — results are written next to the source image, with a numeric suffix on name clashes.

## Build from source

Prerequisites: Go 1.25+, [Wails CLI v2](https://wails.io/docs/gettingstarted/installation), WebView2 runtime.

```bash
# 1. install the Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 2. install the Markdown conversion engine
go install github.com/rapatao/md2@latest

# 3. clone and build
git clone https://github.com/mountaingao/go-ai-file-magic.git
cd go-ai-file-magic
wails build -platform windows/amd64
```

The binary is written to `build/bin/DocBridge.exe`. The frontend is plain HTML/CSS/JS embedded into the binary — no Node.js build step.

### Versioning

`VERSION` is the single source of truth (currently `0.9.4`). It is embedded into the app (shown in the status bar) and synced to `wails.json` for the exe/installer metadata. `build.ps1` bumps the patch number on every build:

```powershell
.\build.ps1                 # x.y.z -> x.y.(z+1), builds DocBridge.exe
.\build.ps1 -Nsis           # also builds build/bin/DocBridge-amd64-installer.exe
.\build.ps1 -NoIncrement    # build without changing the version
.\build.ps1 -Version 1.0.0  # build with an explicit version
```

If the build fails, the version number is rolled back automatically. Running `wails build` directly also works — it uses the current version without bumping, and `wails dev` never bumps.

To produce the Windows installer, put the `md2` engine into `build/bin` first (optional, it gets bundled):

```powershell
copy %USERPROFILE%\go\bin\md2.exe build\bin\md2.exe
.\build.ps1 -Nsis
# -> build/bin/DocBridge-amd64-installer.exe
# installs to C:\Program Files (x86)\DocBridge (use -installscope user for a per-user install)
```

```bash
wails dev          # hot-reload development
go test ./...      # unit + integration tests
```

## Architecture

DocBridge follows a hexagonal (ports and adapters) design so conversion engines can be swapped without touching the UI:

```
internal/domain      use cases: conversion flow, validation, default file names
internal/ports       outbound interfaces (converters, dialogs, writer, settings)
internal/engines     adapters: md2 (CLI), markitdown (pure Go) and imageconv (SVG rendering + bitmap codecs)
internal/adapters    Wails bindings, native dialogs, file system, config store
```

- `domain` never imports Wails or any engine.
- `md2` is used as a CLI through `os/exec`; `markitdown` is embedded as a library.
- `imageconv` screenshots SVG through headless Chrome / Edge, while bitmaps are encoded in pure Go; WebP uses `gen2brain/webp` (no CGo).
- The generated `.docx` is post-processed once to improve table widths and keep diagrams with their headings.

## Privacy

No network requests are made by DocBridge itself. Markdown, images and documents never leave your computer; temporary files are created in the system temp directory and removed after conversion. Settings (last folders, language) are stored locally.

## Troubleshooting

DocBridge writes a log file to `%LOCALAPPDATA%\DocBridge\logs\docbridge.log` (app version, conversion start/finish, engine errors, panics and stack traces). If the window closes unexpectedly or a conversion fails, attach this file to your issue.

- When a default save folder is set, Convert writes **directly** into it (duplicate names get a numeric suffix); the save dialog only appears when no folder is set.
- PDF output is rendered locally: documents with Mermaid diagrams use a headless Chrome / Chromium / Edge, plain documents use a pure-Go renderer (no browser required).
- PDF import extracts the text layer and embeds figures as PNG; OCR is not included.

## License

DocBridge is released under the [MIT License](LICENSE). You may use it freely, including commercially, modify it, and redistribute it — just keep the copyright and license notice.

The third-party components keep their own licenses (see below). Some of them are distributed with DocBridge or required at runtime, so please respect their terms.

## Acknowledgements

DocBridge stands on the shoulders of excellent open-source projects:

| Project | Role | License |
| --- | --- | --- |
| [Wails v2](https://github.com/wailsapp/wails) | Desktop shell (Go + WebView2) | MIT |
| [md2](https://github.com/rapatao/md2) | Markdown → DOCX / PDF / HTML / EPUB engine | MIT |
| [markitdown](https://github.com/conductor-oss/markitdown) | Document → Markdown extraction (Office, PDF, HTML, EPUB, CSV) | Apache-2.0 |
| [goldmark](https://github.com/yuin/goldmark) | Markdown parser used by md2 | MIT |
| [Chroma](https://github.com/alecthomas/chroma) | Syntax highlighting in generated documents | MIT |
| [PDFium / go-pdfium](https://github.com/klippa-app/go-pdfium) | PDF text extraction (WASM build) | MIT / BSD-3-Clause |
| [Excelize](https://github.com/xuri/excelize) | Excel parsing used by markitdown | BSD-3-Clause |
| [gen2brain/webp](https://github.com/gen2brain/webp) | WebP image encoding/decoding (CGo-free) | MIT |

Fonts, icons and diagram rendering rely on the system WebView2 / Chrome engine. See `go.sum` for the full dependency list and each project's repository for the complete license text.

## Contributing

Issues and pull requests are welcome. Please run `go test ./...` before submitting a PR, and keep the hexagonal boundaries intact (no engine imports inside `internal/domain`).
