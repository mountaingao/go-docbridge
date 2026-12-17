<div align="center">

# DocBridge

**本機優先、重視隱私的 Markdown、文件與圖片轉換工具**

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [Deutsch](README.de-DE.md)

![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11-0078D4)
![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8)
![Wails](https://img.shields.io/badge/Wails-v2.13-DF0000)
![License](https://img.shields.io/badge/license-MIT-green)

</div>

DocBridge 是一套以 Go + Wails v2 撰寫的單檔桌面應用程式。它能將 AI 產出的 Markdown 轉成整潔的 Word / PDF / HTML / EPUB，也能把既有的辦公文件反向擷取為 Markdown，還能轉換 SVG / PNG / JPG / WebP 圖片。所有轉換都在本機完成——不上傳、不需要帳號、不蒐集任何資料。

## 功能特色

- **Markdown → Word / PDF / HTML / EPUB**：標題、清單、表格、程式碼區塊、超連結都會保留，Mermaid 圖表會算繪成圖片插入文件。
- **文件 → Markdown**：支援 Word、PDF、PowerPoint、Excel、HTML、EPUB 與 CSV。
- **圖片轉換**：SVG 轉 PNG（本機 Chrome / Edge 算繪，保留透明背景），PNG / JPG / WebP 互轉；可指定寬高或倍率，支援整個目錄批次轉換，產物儲存在來源圖片所在目錄。
- **對圖表友善**：`mermaid` 區塊會呼叫本機 Chrome / Edge 算繪，並以圖片形式嵌入。
- **更好的 Word 排版**：表格鋪滿正文寬度並依內容分配欄寬，圖表會和它的標題留在同一頁。
- **智慧檔名**：檔名優先取文件標題（Front Matter 的 `title`、第一個標題或 Setext 標題），同名檔案自動加序號。
- **5 種介面語言**：English、简体中文、繁體中文、日本語、Deutsch，可隨時切換並在本機記憶。
- **原生檔案對話框**，並記住上次使用的資料夾。
- **100% 本機**：轉換在暫存資料夾中進行，寫入檔案後立即清理。

## 支援的格式

| 方向 | 格式 |
| --- | --- |
| Markdown → | Word `.docx`、PDF `.pdf`、HTML `.html`、EPUB `.epub` |
| → Markdown | Word `.docx`、PDF `.pdf`、PowerPoint `.pptx`、Excel `.xlsx` / `.xls`、HTML `.html` / `.htm`、EPUB `.epub`、CSV `.csv` |
| 圖片 | SVG `.svg` → PNG `.png`；PNG `.png`、JPG `.jpg`、WebP `.webp` 互轉 |

限制說明：

- PDF 擷取**文字層**，並依版面還原標題、清單、表格與程式碼區塊；文字行之間的圖表區域會以 144 DPI 渲染成 PNG 內嵌（data URI）。掃描檔 / 純圖片 PDF 沒有可擷取的文字，本工具不含 OCR。
- SVG 算繪依賴本機 Chrome / Chromium / Edge；缺少瀏覽器時會提示無法算繪。
- 不支援加密或設有密碼的文件。
- 不下載遠端圖片（`http(s)://`），只嵌入本機圖片。

## 下載與執行

**方式一：安裝程式（推薦）**

1. 在 [Releases](https://github.com/mountaingao/go-ai-file-magic/releases) 頁面下載 `DocBridge-amd64-installer.exe`。
2. 執行安裝。預設安裝到 `C:\Program Files (x86)\DocBridge`（Windows 會要求管理員權限），自動建立開始功能表 / 桌面捷徑，內建 `md2` 引擎，缺少 WebView2 執行階段時會自動安裝。
3. 隨時可從 **設定 → 應用程式 → DocBridge** 解除安裝，或執行安裝目錄中的 `uninstall.exe`。

**方式二：免安裝版**

1. 下載 `DocBridge.exe` 放到任意資料夾。
2. 準備 `md2` 引擎：執行 `go install github.com/rapatao/md2@latest`，或把 `md2.exe` 放在 `DocBridge.exe` 同資料夾，或以環境變數 `DOCBRIDGE_MD2` 指定。
3. 直接執行 `DocBridge.exe`，無需安裝。

若要算繪 Mermaid 圖表，請安裝 Chrome / Chromium / Edge；沒有瀏覽器時圖表會退回程式碼區塊並顯示提示。

## 使用方式

**Markdown → Word / PDF / HTML / EPUB**

1. 開啟「Markdown → 文件」分頁。
2. 貼上 Markdown、選擇輸出格式；若文件中有 `./img/flow.png` 這類相對圖片，可指定圖片資源資料夾。
3. 點擊「開始轉換」：已設定預設儲存資料夾時直接儲存，否則選擇儲存位置。預設檔名取自文件標題。

**文件 → Markdown**

1. 開啟「文件 → Markdown」分頁。
2. 選擇檔案，點擊「轉換為 Markdown」：已設定預設儲存資料夾時直接儲存，否則選擇儲存位置。

**圖片轉換**

1. 開啟「圖片轉換」分頁，選擇單一圖片檔案，或點擊「選擇整個目錄」批次轉換（不遞迴子目錄）。
2. 選擇目標格式（PNG / JPG / WebP）；SVG 轉 PNG 會保留透明背景。
3. 可選填寬、高或倍率：留空保持原始尺寸，只填一邊時按比例縮放，倍率會在結果上疊加。
4. 點擊「開始轉換」，產物寫入來源圖片所在目錄，同名檔案自動追加序號。

## 從原始碼建置

需要 Go 1.25+、[Wails CLI v2](https://wails.io/docs/gettingstarted/installation) 與 WebView2 執行階段。

```bash
# 1. 安裝 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 2. 安裝 Markdown 轉換引擎
go install github.com/rapatao/md2@latest

# 3. 複製並建置
git clone https://github.com/mountaingao/go-ai-file-magic.git
cd go-ai-file-magic
wails build -platform windows/amd64
```

產物位於 `build/bin/DocBridge.exe`。前端是純 HTML/CSS/JS，直接內嵌進執行檔，不需要 Node.js 建置。

### 版本號管理

`VERSION` 是唯一的版本來源（目前 `0.9.4`），會內嵌進程式（顯示在底部狀態列），並同步到 `wails.json` 作為 exe / 安裝程式的版本資訊。`build.ps1` 每次建置自動將尾數 +1：

```powershell
.\build.ps1                 # 版本 x.y.z -> x.y.(z+1)，編譯 DocBridge.exe
.\build.ps1 -Nsis           # 同時產生 build/bin/DocBridge-amd64-installer.exe
.\build.ps1 -NoIncrement    # 只編譯，版本不變
.\build.ps1 -Version 1.0.0  # 指定版本編譯
```

建置失敗會自動回滾版本號。直接執行 `wails build` 也可以，只是使用目前版本、不會自增；`wails dev` 不會改動版本號。

產生 Windows 安裝程式前，可先把 `md2` 引擎放進 `build/bin`（選用，會一起打包）：

```powershell
copy %USERPROFILE%\go\bin\md2.exe build\bin\md2.exe
.\build.ps1 -Nsis
# -> build/bin/DocBridge-amd64-installer.exe
# 預設安裝到 C:\Program Files (x86)\DocBridge；如需以目前使用者安裝可加 -installscope user
```

```bash
wails dev          # 熱重載開發
go test ./...      # 單元測試 + 整合測試
```

## 架構

DocBridge 採用六角形（連接埠與適配器）架構，轉換引擎可替換而不影響介面：

```
internal/domain      用例：轉換流程、驗證、預設檔名
internal/ports       出站介面（轉換器、對話框、寫檔、設定）
internal/engines     適配器：md2（CLI）、markitdown（純 Go）與 imageconv（SVG 算繪 + 位圖編解碼）
internal/adapters    Wails 綁定、原生對話框、檔案系統、設定儲存
```

- `domain` 不匯入 Wails 或任何具體引擎。
- `md2` 透過 `os/exec` 以 CLI 方式呼叫；`markitdown` 以內嵌函式庫方式使用。
- `imageconv` 對 SVG 呼叫無介面 Chrome / Edge 截圖，位圖則由純 Go 編解碼；WebP 使用 `gen2brain/webp`（無 CGo）。
- 產生的 `.docx` 會做一次後處理，最佳化表格欄寬並讓圖表與標題保持同頁。

## 隱私

DocBridge 本身不發起任何網路請求。Markdown、圖片與文件始終留在本機；暫存檔寫在系統暫存資料夾，轉換完成後立即刪除。設定（上次資料夾、語言）僅保存在本機。

## 問題排解

DocBridge 會將日誌寫入 `%LOCALAPPDATA%\DocBridge\logs\docbridge.log`（包含版本號、轉換開始/結束、引擎錯誤、panic 與堆疊）。若視窗意外關閉或轉換失敗，請把該檔案附在 Issue 中。

- 已設定預設儲存資料夾時，點擊轉換會**直接儲存**到該資料夾（同名檔案自動加序號）；未設定時才顯示儲存對話框。
- PDF 在本機算繪：含 Mermaid 圖表時使用無介面 Chrome / Chromium / Edge，一般文件使用純 Go 算繪器（無需瀏覽器）。
- PDF 匯入擷取文字層，圖表渲染成 PNG 內嵌；不含 OCR。

## 使用授權

DocBridge 以 [MIT 授權條款](LICENSE) 開源。你可以自由使用（包含商業用途）、修改與再散布，只需保留版權與授權聲明。

第三方元件遵循各自的授權條款（見下文）。其中部分隨程式散布或在執行時呼叫，請同時遵守其條款。

## 致謝

DocBridge 仰賴這些優秀的開源專案：

| 專案 | 用途 | 授權 |
| --- | --- | --- |
| [Wails v2](https://github.com/wailsapp/wails) | 桌面外殼（Go + WebView2） | MIT |
| [md2](https://github.com/rapatao/md2) | Markdown → DOCX / PDF / HTML / EPUB 引擎 | MIT |
| [markitdown](https://github.com/conductor-oss/markitdown) | 文件 → Markdown 擷取（Office、PDF、HTML、EPUB、CSV） | Apache-2.0 |
| [goldmark](https://github.com/yuin/goldmark) | md2 使用的 Markdown 解析器 | MIT |
| [Chroma](https://github.com/alecthomas/chroma) | 產生文件中的程式碼高亮 | MIT |
| [PDFium / go-pdfium](https://github.com/klippa-app/go-pdfium) | PDF 文字擷取（WASM 版本） | MIT / BSD-3-Clause |
| [Excelize](https://github.com/xuri/excelize) | markitdown 使用的 Excel 解析 | BSD-3-Clause |
| [gen2brain/webp](https://github.com/gen2brain/webp) | WebP 圖片編解碼（無 CGo） | MIT |

字型、圖示與圖表算繪依賴系統的 WebView2 / Chrome 引擎。完整相依清單見 `go.sum`，各專案倉庫中有完整的授權條文。

## 參與貢獻

歡迎提交 Issue 與 Pull Request。提交前請先執行 `go test ./...`，並維持六角形邊界（`internal/domain` 中不要匯入具體引擎）。
