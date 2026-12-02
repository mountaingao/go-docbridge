// DocBridge 界面文案与语言切换。
// 文案随前端资源一起打包，无需网络请求；语言选择会保存在本地。
(() => {
  "use strict";

  const LANGUAGES = [
    { code: "zh-CN", label: "简体中文" },
    { code: "zh-TW", label: "繁體中文" },
    { code: "en-US", label: "English" },
    { code: "ja-JP", label: "日本語" },
    { code: "de-DE", label: "Deutsch" },
  ];

  const MESSAGES = {
    "zh-CN": {
      "app.subtitle": "Markdown、文档与图片的本地转换",
      "nav.forward": "Markdown → 文档",
      "nav.reverse": "文档 → Markdown",
      "nav.image": "图片转换",
      "image.pickTitle": "选择一个图片文件",
      "image.pickSub": "支持 SVG、PNG、JPG、WebP；可选择整个目录批量转换，或直接把文件 / 目录拖到这里",
      "image.pickDir": "选择整个目录",
      "image.multiCount": "{count} 个项目",
      "image.format": "目标格式",
      "image.size": "输出尺寸",
      "image.optional": "可选",
      "image.width": "宽",
      "image.height": "高",
      "image.scale": "倍率",
      "image.auto": "自动",
      "image.sizeHint": "留空保持原始尺寸；只填宽或高时按比例缩放；倍率会在此基础上叠加。",
      "image.hint": "结果保存在源图片所在目录，同名文件自动追加序号。",
      "action.image": "开始转换",
      "status.working.image": "正在转换图片…",
      "status.imageDone": "已转换 {count} 张图片",
      "status.selectImage": "请先选择图片文件或目录",
      "error.unsupportedImage": "仅支持 SVG、PNG、JPG、WebP 图片。",
      "error.unsupportedImageFormat": "不支持的图片输出格式。",
      "error.invalidImageSize": "输出尺寸或倍率无效。",
      "error.imageSourceNotFound": "待转换的图片或目录不存在。",
      "error.noImagesInDir": "该目录下没有需要转换的图片。",
      "engine.md2": "md2",
      "engine.browser": "图表渲染浏览器",
      "engine.markitdown": "markitdown",
      "engine.unavailable": "不可用",
      "editor.title": "Markdown 内容",
      "editor.counter": "{count} 字符",
      "editor.placeholder": "在此粘贴 AI 产出的 Markdown 文档…\n\n标题、列表、表格、代码块、超链接都会保留；```mermaid 代码块会被渲染成图表插入文档。",
      "format.label": "输出格式",
      "asset.label": "图片资源目录",
      "asset.optional": "可选",
      "asset.placeholder": "未指定，使用程序工作目录",
      "asset.pick": "选择",
      "asset.clear": "清除资源目录",
      "asset.hint": "Markdown 中 ./img.png 这类相对路径的查找基准。",
      "output.label": "默认保存目录",
      "output.placeholder": "未指定，每次转换时选择",
      "output.change": "更改",
      "output.hint": "已设置目录时，点击转换会直接保存到该目录；未设置时仍会弹出保存对话框。",
      "action.forward": "开始转换",
      "action.reverse": "转换为 Markdown",
      "reverse.pickTitle": "选择一个文档文件",
      "reverse.pickSub": "支持 Word、PDF、PowerPoint、Excel、HTML、EPUB 与 CSV；也可以直接把文件拖到这里",
      "reverse.hint": "PDF 只做文本提取，扫描件或纯图片 PDF 会提示无文本层。",
      "status.ready": "就绪",
      "footer.author": "作者：MountainGao",
      "footer.copyright": "© 2026 MountainGao · MIT 开源协议",
      "status.working.word": "正在生成 Word 文档…",
      "status.working.pdf": "正在生成 PDF…",
      "status.working.html": "正在生成 HTML…",
      "status.working.epub": "正在生成 EPUB…",
      "status.extracting": "正在提取 Markdown…",
      "status.done": "转换完成",
      "status.canceled": "已取消保存",
      "status.emptyMarkdown": "请先粘贴 Markdown 内容",
      "status.selectFile": "请先选择一个 Word 或 PDF 文件",
      "status.selected": "已选择 {name}",
      "status.initFailed": "初始化失败：{message}",
      "status.noRuntime": "未检测到 Wails 运行时，请通过 DocBridge 桌面程序启动",
      "status.warnPrefix": "提示：{warnings}",
      "notice.md2": "未找到 md2 转换引擎：请执行 go install github.com/rapatao/md2@latest，或将 md2.exe 放到本程序同目录。",
      "notice.browser": "未找到 Chrome / Edge：Mermaid 图表将回退为代码块显示。",
      "notice.generic": "{name} 不可用：{detail}",
      "error.emptyMarkdown": "请先粘贴 Markdown 内容。",
      "error.unsupportedFormat": "不支持的输出格式。",
      "error.unsupportedSource": "仅支持 Word、PDF、PowerPoint、Excel、HTML、EPUB 与 CSV；也可以直接把文件拖到这里 文件。",
      "error.sourceNotFound": "待转换的文件不存在。",
      "error.noTextLayer": "该文档没有可提取的文本层，可能是扫描件或纯图片 PDF（本工具不做 OCR）。",
      "error.emptyOutput": "转换引擎没有返回任何内容。",
      "error.conversionFailed": "转换失败：{message}",
      "error.unknown": "未知错误",
      "lang.label": "语言",
    },
    "zh-TW": {
      "app.subtitle": "Markdown、文件與圖片的本機轉換",
      "nav.forward": "Markdown → 文件",
      "nav.reverse": "文件 → Markdown",
      "nav.image": "圖片轉換",
      "image.pickTitle": "選擇一個圖片檔案",
      "image.pickSub": "支援 SVG、PNG、JPG、WebP；可選擇整個目錄批次轉換，或直接把檔案 / 目錄拖到這裡",
      "image.pickDir": "選擇整個目錄",
      "image.multiCount": "{count} 個項目",
      "image.format": "目標格式",
      "image.size": "輸出尺寸",
      "image.optional": "選填",
      "image.width": "寬",
      "image.height": "高",
      "image.scale": "倍率",
      "image.auto": "自動",
      "image.sizeHint": "留空保持原始尺寸；只填寬或高時按比例縮放；倍率會在此基礎上疊加。",
      "image.hint": "結果儲存在來源圖片所在目錄，同名檔案自動追加序號。",
      "action.image": "開始轉換",
      "status.working.image": "正在轉換圖片…",
      "status.imageDone": "已轉換 {count} 張圖片",
      "status.selectImage": "請先選擇圖片檔案或目錄",
      "error.unsupportedImage": "僅支援 SVG、PNG、JPG、WebP 圖片。",
      "error.unsupportedImageFormat": "不支援的圖片輸出格式。",
      "error.invalidImageSize": "輸出尺寸或倍率無效。",
      "error.imageSourceNotFound": "待轉換的圖片或目錄不存在。",
      "error.noImagesInDir": "該目錄下沒有需要轉換的圖片。",
      "engine.md2": "md2",
      "engine.browser": "圖表轉譯瀏覽器",
      "engine.markitdown": "markitdown",
      "engine.unavailable": "無法使用",
      "editor.title": "Markdown 內容",
      "editor.counter": "{count} 字元",
      "editor.placeholder": "在此貼上 AI 產出的 Markdown 文件…\n\n標題、清單、表格、程式碼區塊、超連結都會保留；```mermaid 程式碼區塊會轉為圖表插入文件。",
      "format.label": "輸出格式",
      "asset.label": "圖片資源目錄",
      "asset.optional": "選填",
      "asset.placeholder": "未指定，使用程式工作目錄",
      "asset.pick": "選擇",
      "asset.clear": "清除資源目錄",
      "asset.hint": "Markdown 中 ./img.png 這類相對路徑的查找基準。",
      "output.label": "預設儲存目錄",
      "output.placeholder": "未指定，每次轉換時選擇",
      "output.change": "更改",
      "output.hint": "已設定目錄時，點擊轉換會直接儲存到該目錄；未設定時仍會彈出儲存對話框。",
      "action.forward": "開始轉換",
      "action.reverse": "轉換為 Markdown",
      "reverse.pickTitle": "選擇一個文件",
      "reverse.pickSub": "支援 Word、PDF、PowerPoint、Excel、HTML、EPUB 與 CSV；也可以直接把檔案拖到這裡",
      "reverse.hint": "PDF 只做文字擷取，掃描檔或純圖片 PDF 會提示無文字層。",
      "status.ready": "就緒",
      "footer.author": "作者：MountainGao",
      "footer.copyright": "© 2026 MountainGao · MIT 開源授權",
      "status.working.word": "正在產生 Word 文件…",
      "status.working.pdf": "正在產生 PDF…",
      "status.working.html": "正在產生 HTML…",
      "status.working.epub": "正在產生 EPUB…",
      "status.extracting": "正在擷取 Markdown…",
      "status.done": "轉換完成",
      "status.canceled": "已取消儲存",
      "status.emptyMarkdown": "請先貼上 Markdown 內容",
      "status.selectFile": "請先選擇一個 Word 或 PDF 檔案",
      "status.selected": "已選擇 {name}",
      "status.initFailed": "初始化失敗：{message}",
      "status.noRuntime": "未偵測到 Wails 執行環境，請透過 DocBridge 桌面程式啟動",
      "status.warnPrefix": "提示：{warnings}",
      "notice.md2": "找不到 md2 轉換引擎：請執行 go install github.com/rapatao/md2@latest，或將 md2.exe 放到本程式同目錄。",
      "notice.browser": "找不到 Chrome / Edge：Mermaid 圖表將退回程式碼顯示。",
      "notice.generic": "{name} 無法使用：{detail}",
      "error.emptyMarkdown": "請先貼上 Markdown 內容。",
      "error.unsupportedFormat": "不支援的輸出格式。",
      "error.unsupportedSource": "僅支援 Word、PDF、PowerPoint、Excel、HTML、EPUB 與 CSV；也可以直接把檔案拖到這裡 檔案。",
      "error.sourceNotFound": "待轉換的檔案不存在。",
      "error.noTextLayer": "該文件沒有可擷取的文字層，可能是掃描檔或純圖片 PDF（本工具不做 OCR）。",
      "error.emptyOutput": "轉換引擎沒有回傳任何內容。",
      "error.conversionFailed": "轉換失敗：{message}",
      "error.unknown": "未知錯誤",
      "lang.label": "語言",
    },
    "en-US": {
      "app.subtitle": "Convert Markdown, documents and images, entirely on your device",
      "nav.forward": "Markdown to Document",
      "nav.reverse": "Document to Markdown",
      "nav.image": "Image conversion",
      "image.pickTitle": "Choose an image",
      "image.pickSub": "Supports SVG, PNG, JPG and WebP; choose a folder for bulk conversion, or drop files/folders here",
      "image.pickDir": "Choose a folder",
      "image.multiCount": "{count} items",
      "image.format": "Target format",
      "image.size": "Output size",
      "image.optional": "Optional",
      "image.width": "Width",
      "image.height": "Height",
      "image.scale": "Scale",
      "image.auto": "Auto",
      "image.sizeHint": "Leave blank to keep the original size. Set only one side to scale proportionally; scale multiplies the result.",
      "image.hint": "Results are written next to the source image; name clashes get a numeric suffix.",
      "action.image": "Convert",
      "status.working.image": "Converting images…",
      "status.imageDone": "Converted {count} image(s)",
      "status.selectImage": "Choose an image file or folder first",
      "error.unsupportedImage": "Only SVG, PNG, JPG and WebP images are supported.",
      "error.unsupportedImageFormat": "Unsupported image output format.",
      "error.invalidImageSize": "Invalid output size or scale.",
      "error.imageSourceNotFound": "The selected image or folder does not exist.",
      "error.noImagesInDir": "No images to convert in this folder.",
      "engine.md2": "md2",
      "engine.browser": "Diagram renderer",
      "engine.markitdown": "markitdown",
      "engine.unavailable": "Unavailable",
      "editor.title": "Markdown",
      "editor.counter": "{count} characters",
      "editor.placeholder": "Paste the Markdown produced by your AI assistant…\n\nHeadings, lists, tables, code blocks and links are preserved; ```mermaid blocks are rendered as diagrams.",
      "format.label": "Output format",
      "asset.label": "Image folder",
      "asset.optional": "Optional",
      "asset.placeholder": "Not set — uses the working directory",
      "asset.pick": "Choose",
      "asset.clear": "Clear image folder",
      "asset.hint": "Base folder for relative paths such as ./img.png.",
      "output.label": "Default save folder",
      "output.placeholder": "Not set — choose on each save",
      "output.change": "Change",
      "output.hint": "If a folder is set, Convert saves there directly; otherwise a save dialog appears.",
      "action.forward": "Convert",
      "action.reverse": "Convert to Markdown",
      "reverse.pickTitle": "Choose a document",
      "reverse.pickSub": "Supports Word, PDF, PowerPoint, Excel, HTML, EPUB and CSV — or drop a file here",
      "reverse.hint": "PDF is text extraction only. Scanned or image-only PDFs are reported as having no text layer.",
      "status.ready": "Ready",
      "footer.author": "Author: MountainGao",
      "footer.copyright": "© 2026 MountainGao · MIT License",
      "status.working.word": "Generating Word document…",
      "status.working.pdf": "Generating PDF…",
      "status.working.html": "Generating HTML…",
      "status.working.epub": "Generating EPUB…",
      "status.extracting": "Extracting Markdown…",
      "status.done": "Done",
      "status.canceled": "Save canceled",
      "status.emptyMarkdown": "Paste some Markdown first",
      "status.selectFile": "Choose a Word or PDF file first",
      "status.selected": "Selected {name}",
      "status.initFailed": "Initialization failed: {message}",
      "status.noRuntime": "Wails runtime not detected. Launch the DocBridge desktop app.",
      "status.warnPrefix": "Note: {warnings}",
      "notice.md2": "md2 engine not found. Run go install github.com/rapatao/md2@latest, or place md2.exe next to this app.",
      "notice.browser": "Chrome or Edge not found. Mermaid diagrams will fall back to code blocks.",
      "notice.generic": "{name} is unavailable: {detail}",
      "error.emptyMarkdown": "Paste some Markdown first.",
      "error.unsupportedFormat": "Unsupported output format.",
      "error.unsupportedSource": "Only Word, PDF, PowerPoint, Excel, HTML, EPUB and CSV files are supported.",
      "error.sourceNotFound": "The selected file does not exist.",
      "error.noTextLayer": "This document has no extractable text layer. It may be a scan or an image-only PDF, and OCR is not supported.",
      "error.emptyOutput": "The conversion engine returned no content.",
      "error.conversionFailed": "Conversion failed: {message}",
      "error.unknown": "Unknown error",
      "lang.label": "Language",
    },
    "ja-JP": {
      "app.subtitle": "Markdown・文書・画像をデバイス上で変換",
      "nav.forward": "Markdown → 文書",
      "nav.reverse": "文書 → Markdown",
      "nav.image": "画像変換",
      "image.pickTitle": "画像ファイルを選択",
      "image.pickSub": "SVG、PNG、JPG、WebP に対応。フォルダを選ぶか、ここにファイル／フォルダをドロップして一括変換できます",
      "image.pickDir": "フォルダを選択",
      "image.multiCount": "{count} 件",
      "image.format": "出力形式",
      "image.size": "出力サイズ",
      "image.optional": "任意",
      "image.width": "幅",
      "image.height": "高さ",
      "image.scale": "倍率",
      "image.auto": "自動",
      "image.sizeHint": "空欄なら元のサイズを維持します。片方だけ指定すると縦横比を保って拡大縮小し、倍率はその結果に掛かります。",
      "image.hint": "結果は元画像と同じフォルダに保存され、同名の場合は連番が付きます。",
      "action.image": "変換",
      "status.working.image": "画像を変換しています…",
      "status.imageDone": "{count} 枚の画像を変換しました",
      "status.selectImage": "先に画像ファイルまたはフォルダを選択してください",
      "error.unsupportedImage": "対応している画像は SVG、PNG、JPG、WebP のみです。",
      "error.unsupportedImageFormat": "対応していない画像出力形式です。",
      "error.invalidImageSize": "出力サイズまたは倍率が無効です。",
      "error.imageSourceNotFound": "変換する画像またはフォルダが見つかりません。",
      "error.noImagesInDir": "このフォルダに変換する画像がありません。",
      "engine.md2": "md2",
      "engine.browser": "図表レンダラー",
      "engine.markitdown": "markitdown",
      "engine.unavailable": "利用不可",
      "editor.title": "Markdown",
      "editor.counter": "{count} 文字",
      "editor.placeholder": "AI が生成した Markdown をここに貼り付けてください…\n\n見出し、リスト、表、コードブロック、リンクはそのまま保持されます。```mermaid ブロックは図として挿入されます。",
      "format.label": "出力形式",
      "asset.label": "画像フォルダ",
      "asset.optional": "任意",
      "asset.placeholder": "未指定（作業ディレクトリを使用）",
      "asset.pick": "選択",
      "asset.clear": "画像フォルダをクリア",
      "asset.hint": "./img.png などの相対パスを解決する基準フォルダです。",
      "output.label": "既定の保存先",
      "output.placeholder": "未指定（保存時に選択）",
      "output.change": "変更",
      "output.hint": "保存先フォルダが設定されている場合は直接保存し、未設定の場合のみ保存ダイアログを表示します。",
      "action.forward": "変換",
      "action.reverse": "Markdown に変換",
      "reverse.pickTitle": "文書ファイルを選択",
      "reverse.pickSub": "Word、PDF、PowerPoint、Excel、HTML、EPUB、CSV に対応。ここにファイルをドロップすることもできます",
      "reverse.hint": "PDF はテキスト抽出のみです。スキャンした PDF などはテキスト層がない旨を表示します。",
      "status.ready": "準備完了",
      "footer.author": "作者：MountainGao",
      "footer.copyright": "© 2026 MountainGao · MIT ライセンス",
      "status.working.word": "Word 文書を生成しています…",
      "status.working.pdf": "PDF を生成しています…",
      "status.working.html": "HTML を生成しています…",
      "status.working.epub": "EPUB を生成しています…",
      "status.extracting": "Markdown を抽出しています…",
      "status.done": "完了",
      "status.canceled": "保存をキャンセルしました",
      "status.emptyMarkdown": "先に Markdown を貼り付けてください",
      "status.selectFile": "先に Word または PDF ファイルを選択してください",
      "status.selected": "{name} を選択しました",
      "status.initFailed": "初期化に失敗しました：{message}",
      "status.noRuntime": "Wails ランタイムが見つかりません。DocBridge デスクトップアプリから起動してください。",
      "status.warnPrefix": "ヒント：{warnings}",
      "notice.md2": "md2 エンジンが見つかりません。go install github.com/rapatao/md2@latest を実行するか、md2.exe をこのアプリの隣に配置してください。",
      "notice.browser": "Chrome / Edge が見つかりません。Mermaid 図はコードブロックとして表示されます。",
      "notice.generic": "{name} は利用できません：{detail}",
      "error.emptyMarkdown": "先に Markdown を貼り付けてください。",
      "error.unsupportedFormat": "対応していない出力形式です。",
      "error.unsupportedSource": "対応形式は Word、PDF、PowerPoint、Excel、HTML、EPUB、CSV のみです。",
      "error.sourceNotFound": "変換するファイルが見つかりません。",
      "error.noTextLayer": "この文書には抽出可能なテキスト層がありません。スキャンまたは画像のみの PDF の可能性があります（OCR 非対応）。",
      "error.emptyOutput": "変換エンジンが内容を返しませんでした。",
      "error.conversionFailed": "変換に失敗しました：{message}",
      "error.unknown": "不明なエラー",
      "lang.label": "言語",
    },
    "de-DE": {
      "app.subtitle": "Markdown, Dokumente und Bilder – vollständig lokal umwandeln",
      "nav.forward": "Markdown → Dokument",
      "nav.reverse": "Dokument → Markdown",
      "nav.image": "Bildkonvertierung",
      "image.pickTitle": "Bild auswählen",
      "image.pickSub": "Unterstützt SVG, PNG, JPG und WebP; Ordner wählbar oder Dateien/Ordner hierher ziehen",
      "image.pickDir": "Ordner auswählen",
      "image.multiCount": "{count} Elemente",
      "image.format": "Zielformat",
      "image.size": "Ausgabegröße",
      "image.optional": "Optional",
      "image.width": "Breite",
      "image.height": "Höhe",
      "image.scale": "Skalierung",
      "image.auto": "Auto",
      "image.sizeHint": "Leer lassen, um die Originalgröße zu behalten. Nur eine Seite angeben, um proportional zu skalieren; die Skalierung wird darauf angewendet.",
      "image.hint": "Ergebnisse werden neben dem Quellbild gespeichert; bei Namensgleichheit wird eine Nummer angehängt.",
      "action.image": "Umwandeln",
      "status.working.image": "Bilder werden umgewandelt …",
      "status.imageDone": "{count} Bild(er) umgewandelt",
      "status.selectImage": "Bitte zuerst ein Bild oder einen Ordner auswählen",
      "error.unsupportedImage": "Nur SVG-, PNG-, JPG- und WebP-Bilder werden unterstützt.",
      "error.unsupportedImageFormat": "Nicht unterstütztes Bild-Ausgabeformat.",
      "error.invalidImageSize": "Ungültige Ausgabegröße oder Skalierung.",
      "error.imageSourceNotFound": "Das ausgewählte Bild oder der Ordner existiert nicht.",
      "error.noImagesInDir": "In diesem Ordner gibt es keine Bilder zum Umwandeln.",
      "engine.md2": "md2",
      "engine.browser": "Diagramm-Renderer",
      "engine.markitdown": "markitdown",
      "engine.unavailable": "Nicht verfügbar",
      "editor.title": "Markdown",
      "editor.counter": "{count} Zeichen",
      "editor.placeholder": "Fügen Sie hier das Markdown aus Ihrer KI-Unterhaltung ein …\n\nÜberschriften, Listen, Tabellen, Codeblöcke und Links bleiben erhalten. ```mermaid-Blöcke werden als Diagramme eingebettet.",
      "format.label": "Ausgabeformat",
      "asset.label": "Bildordner",
      "asset.optional": "Optional",
      "asset.placeholder": "Nicht festgelegt – Arbeitsverzeichnis wird verwendet",
      "asset.pick": "Auswählen",
      "asset.clear": "Bildordner entfernen",
      "asset.hint": "Basisordner für relative Pfade wie ./img.png.",
      "output.label": "Standard-Speicherort",
      "output.placeholder": "Nicht festgelegt – beim Speichern auswählen",
      "output.change": "Ändern",
      "output.hint": "Ist ein Ordner festgelegt, wird direkt dort gespeichert; andernfalls erscheint der Speichern-Dialog.",
      "action.forward": "Umwandeln",
      "action.reverse": "In Markdown umwandeln",
      "reverse.pickTitle": "Dokument auswählen",
      "reverse.pickSub": "Unterstützt Word, PDF, PowerPoint, Excel, HTML, EPUB und CSV – oder Datei hierher ziehen",
      "reverse.hint": "PDF wird nur als Text extrahiert. Gescannte oder reine Bild-PDFs werden als „keine Textebene“ gemeldet.",
      "status.ready": "Bereit",
      "footer.author": "Autor: MountainGao",
      "footer.copyright": "© 2026 MountainGao · MIT-Lizenz",
      "status.working.word": "Word-Dokument wird erstellt …",
      "status.working.pdf": "PDF wird erstellt …",
      "status.working.html": "HTML wird erstellt …",
      "status.working.epub": "EPUB wird erstellt …",
      "status.extracting": "Markdown wird extrahiert …",
      "status.done": "Fertig",
      "status.canceled": "Speichern abgebrochen",
      "status.emptyMarkdown": "Bitte zuerst Markdown einfügen",
      "status.selectFile": "Bitte zuerst eine Word- oder PDF-Datei auswählen",
      "status.selected": "{name} ausgewählt",
      "status.initFailed": "Initialisierung fehlgeschlagen: {message}",
      "status.noRuntime": "Wails-Laufzeit nicht gefunden. Bitte die DocBridge-Desktop-App starten.",
      "status.warnPrefix": "Hinweis: {warnings}",
      "notice.md2": "md2-Engine nicht gefunden. Führen Sie go install github.com/rapatao/md2@latest aus oder legen Sie md2.exe neben diese App.",
      "notice.browser": "Chrome oder Edge nicht gefunden. Mermaid-Diagramme werden als Codeblöcke angezeigt.",
      "notice.generic": "{name} ist nicht verfügbar: {detail}",
      "error.emptyMarkdown": "Bitte zuerst Markdown einfügen.",
      "error.unsupportedFormat": "Nicht unterstütztes Ausgabeformat.",
      "error.unsupportedSource": "Nur Word-, PDF-, PowerPoint-, Excel-, HTML-, EPUB- und CSV-Dateien werden unterstützt.",
      "error.sourceNotFound": "Die ausgewählte Datei existiert nicht.",
      "error.noTextLayer": "Dieses Dokument enthält keine extrahierbare Textebene. Möglicherweise ein Scan oder eine reine Bild-PDF (keine OCR).",
      "error.emptyOutput": "Die Konvertierungs-Engine hat keinen Inhalt geliefert.",
      "error.conversionFailed": "Umwandlung fehlgeschlagen: {message}",
      "error.unknown": "Unbekannter Fehler",
      "lang.label": "Sprache",
    },
  };

  const DEFAULT_LANGUAGE = "zh-CN";
  const STORAGE_KEY = "docbridge.language";

  let current = DEFAULT_LANGUAGE;

  function has(code) {
    return Object.prototype.hasOwnProperty.call(MESSAGES, code);
  }

  function normalize(code) {
    if (!code) return "";
    if (has(code)) return code;
    const lower = String(code).toLowerCase();
    if (lower.startsWith("zh")) {
      return lower.includes("tw") || lower.includes("hk") || lower.includes("hant") ? "zh-TW" : "zh-CN";
    }
    if (lower.startsWith("en")) return "en-US";
    if (lower.startsWith("ja")) return "ja-JP";
    if (lower.startsWith("de")) return "de-DE";
    return "";
  }

  function detect() {
    try {
      const stored = normalize(localStorage.getItem(STORAGE_KEY));
      if (stored) return stored;
    } catch (err) {
      /* 本地存储不可用时忽略 */
    }
    const candidates = navigator.languages || [navigator.language];
    for (const candidate of candidates) {
      const matched = normalize(candidate);
      if (matched) return matched;
    }
    return DEFAULT_LANGUAGE;
  }

  function lookup(key) {
    const table = MESSAGES[current] || {};
    if (Object.prototype.hasOwnProperty.call(table, key)) return table[key];
    const fallback = MESSAGES[DEFAULT_LANGUAGE];
    if (Object.prototype.hasOwnProperty.call(fallback, key)) return fallback[key];
    return key;
  }

  function t(key, vars) {
    let text = lookup(key);
    if (vars) {
      text = text.replace(/\{(\w+)\}/g, (match, name) =>
        Object.prototype.hasOwnProperty.call(vars, name) ? String(vars[name]) : match
      );
    }
    return text;
  }

  function apply(root) {
    const scope = root || document;
    document.documentElement.lang = current;
    scope.querySelectorAll("[data-i18n]").forEach((node) => {
      node.textContent = t(node.getAttribute("data-i18n"));
    });
    scope.querySelectorAll("[data-i18n-placeholder]").forEach((node) => {
      node.setAttribute("placeholder", t(node.getAttribute("data-i18n-placeholder")));
    });
    scope.querySelectorAll("[data-i18n-title]").forEach((node) => {
      node.setAttribute("title", t(node.getAttribute("data-i18n-title")));
    });
  }

  function set(code) {
    const next = normalize(code);
    if (!next || next === current) {
      return false;
    }
    current = next;
    try {
      localStorage.setItem(STORAGE_KEY, current);
    } catch (err) {
      /* 本地存储不可用时忽略 */
    }
    apply();
    window.dispatchEvent(new CustomEvent("i18n:change", { detail: { language: current } }));
    return true;
  }

  current = detect();

  window.I18n = {
    languages: LANGUAGES,
    get current() {
      return current;
    },
    t,
    has,
    set,
    apply,
    detect,
  };
})();
