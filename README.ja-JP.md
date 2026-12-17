<div align="center">

# DocBridge

**ローカル完結・プライバシー重視の Markdown・文書・画像 変換ツール**

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [Deutsch](README.de-DE.md)

![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11-0078D4)
![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8)
![Wails](https://img.shields.io/badge/Wails-v2.13-DF0000)
![License](https://img.shields.io/badge/license-MIT-green)

</div>

DocBridge は Go + Wails v2 で作られた単体ファイルのデスクトップアプリです。AI が生成した Markdown を読みやすい Word / PDF / HTML / EPUB に変換し、既存のオフィス文書を Markdown に逆変換します。さらに SVG / PNG / JPG / WebP 画像の変換にも対応します。変換はすべて手元の PC で完結し、アップロードもアカウントも不要、テレメトリも一切ありません。

## 特長

- **Markdown → Word / PDF / HTML / EPUB**：見出し、リスト、表、コードブロック、リンクを保持し、Mermaid 図は画像として埋め込みます。
- **文書 → Markdown**：Word、PDF、PowerPoint、Excel、HTML、EPUB、CSV に対応。
- **画像変換**：SVG → PNG（ローカルの Chrome / Edge で描画し、透過を保持）、PNG / JPG / WebP の相互変換。幅・高さ・倍率を指定でき、フォルダ単位の一括変換にも対応。結果は元画像と同じフォルダに保存されます。
- **図に強い**：`mermaid` ブロックはローカルの Chrome / Edge で描画して画像として挿入します。
- **Word のレイアウト改善**：表は本文幅いっぱいに広げ、内容に応じて列幅を配分。図は見出しと同じページに収まります。
- **賢いファイル名**：ファイル名は文書タイトル（Front Matter の `title`、最初の見出し、Setext 見出し）から生成し、同名ファイルには連番を付加します。
- **5 言語の UI**：English、简体中文、繁體中文、日本語、Deutsch。いつでも切り替えでき、設定はローカルに保存されます。
- **ネイティブのファイルダイアログ**と、前回使用したフォルダの記憶。
- **100% ローカル**：変換は一時フォルダで行われ、書き込み後にすぐ削除されます。

## 対応フォーマット

| 方向 | フォーマット |
| --- | --- |
| Markdown → | Word `.docx`、PDF `.pdf`、HTML `.html`、EPUB `.epub` |
| → Markdown | Word `.docx`、PDF `.pdf`、PowerPoint `.pptx`、Excel `.xlsx` / `.xls`、HTML `.html` / `.htm`、EPUB `.epub`、CSV `.csv` |
| 画像 | SVG `.svg` → PNG `.png`、PNG `.png`・JPG `.jpg`・WebP `.webp` の相互変換 |

制限事項：

- PDF は**テキストレイヤー**を抽出し、見出し・リスト・表・コードブロックを版面どおり復元します。テキスト行の間にある図表は 144 DPI で PNG に描画して data URI で埋め込みます。スキャン画像だけの PDF はテキストが無く、OCR は搭載していません。
- SVG の描画にはローカルの Chrome / Chromium / Edge が必要です。無い場合は描画できない旨を表示します。
- 暗号化・パスワード保護された文書には対応していません。
- リモート画像（`http(s)://`）はダウンロードせず、ローカル画像のみ埋め込みます。

## ダウンロードと実行

**方法 A：インストーラー（推奨）**

1. [Releases](https://github.com/mountaingao/go-ai-file-magic/releases) から `DocBridge-amd64-installer.exe` をダウンロードします。
2. 実行してインストールします。既定では `C:\Program Files (x86)\DocBridge` にインストールされ（管理者の承認を求められます）、スタートメニュー / デスクトップのショートカットを作成、`md2` エンジンを同梱し、WebView2 ランタイムが無ければ自動で導入します。
3. アンインストールは **設定 → アプリ → DocBridge**、またはインストール先の `uninstall.exe` から行えます。

**方法 B：ポータブル版**

1. `DocBridge.exe` を任意のフォルダに置きます。
2. `md2` エンジンを用意します（`go install github.com/rapatao/md2@latest`、`md2.exe` を同じフォルダに置く、または環境変数 `DOCBRIDGE_MD2` で指定）。
3. `DocBridge.exe` を実行するだけです。インストール不要。

Mermaid 図を描画するには Chrome / Chromium / Edge をインストールしてください。無い場合はコードブロックにフォールバックし、警告を表示します。

## 使い方

**Markdown → Word / PDF / HTML / EPUB**

1. 「Markdown → 文書」タブを開きます。
2. Markdown を貼り付け、出力形式を選びます。`./img/flow.png` のような相対画像がある場合は画像フォルダを指定します。
3. 「変換を開始」をクリックします。保存先フォルダが設定されていれば直接保存され、未設定なら保存先を選びます。既定のファイル名は文書タイトルから作られます。

**文書 → Markdown**

1. 「文書 → Markdown」タブを開きます。
2. ファイルを選択し、「Markdown に変換」をクリックします。保存先フォルダが設定されていれば直接保存され、未設定なら保存先を選びます。

**画像変換**

1. 「画像変換」タブを開き、画像ファイルを 1 つ選ぶか、「フォルダを選択」で一括変換します（サブフォルダは対象外）。
2. 出力形式（PNG / JPG / WebP）を選びます。SVG → PNG は透過を保持します。
3. 任意で幅・高さ・倍率を指定します。空欄なら元のサイズ、片方だけなら縦横比を保って拡大縮小し、倍率はその結果に掛かります。
4. 「変換」をクリックすると、元画像と同じフォルダに保存され、同名の場合は連番が付きます。

## ソースからビルド

必要なもの：Go 1.25 以上、[Wails CLI v2](https://wails.io/docs/gettingstarted/installation)、WebView2 ランタイム。

```bash
# 1. Wails CLI をインストール
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 2. Markdown 変換エンジンをインストール
go install github.com/rapatao/md2@latest

# 3. クローンしてビルド
git clone https://github.com/mountaingao/go-ai-file-magic.git
cd go-ai-file-magic
wails build -platform windows/amd64
```

生成物は `build/bin/DocBridge.exe` です。フロントエンドは素の HTML/CSS/JS を実行ファイルに埋め込むため、Node.js のビルド工程はありません。

### バージョン管理

`VERSION` が唯一のバージョン情報源です（現在 `0.9.4`）。アプリに埋め込まれ（ステータスバーに表示）、`wails.json` にも同期されて exe / インストーラーのバージョンになります。`build.ps1` はビルドごとにパッチ番号を +1 します：

```powershell
.\build.ps1                 # x.y.z -> x.y.(z+1) で DocBridge.exe をビルド
.\build.ps1 -Nsis           # build/bin/DocBridge-amd64-installer.exe も生成
.\build.ps1 -NoIncrement    # バージョンを変えずにビルド
.\build.ps1 -Version 1.0.0  # バージョンを指定してビルド
```

ビルドに失敗した場合はバージョンが自動的に元へ戻ります。`wails build` を直接実行しても現在のバージョンでビルドされ、`wails dev` ではバージョンは変わりません。

Windows インストーラーを作る場合は、先に `md2` エンジンを `build/bin` に置きます（任意、同梱されます）：

```powershell
copy %USERPROFILE%\go\bin\md2.exe build\bin\md2.exe
.\build.ps1 -Nsis
# -> build/bin/DocBridge-amd64-installer.exe
# 既定のインストール先は C:\Program Files (x86)\DocBridge（-installscope user でユーザー単位も可）
```

```bash
wails dev          # ホットリロード開発
go test ./...      # 単体テスト + 統合テスト
```

## アーキテクチャ

DocBridge はヘキサゴナル（ポート＆アダプター）構成で、変換エンジンを差し替えても UI に影響しません：

```
internal/domain      ユースケース：変換フロー、検証、既定ファイル名
internal/ports       出力ポート（コンバーター、ダイアログ、書き込み、設定）
internal/engines     アダプター：md2（CLI）、markitdown（純 Go）、imageconv（SVG 描画 + ビットマップ変換）
internal/adapters    Wails バインディング、ネイティブダイアログ、ファイルシステム、設定保存
```

- `domain` は Wails や特定エンジンを import しません。
- `md2` は `os/exec` 経由の CLI として、`markitdown` はライブラリとして利用します。
- `imageconv` は SVG をヘッドレスの Chrome / Edge でスクリーンショットし、ビットマップは純 Go で変換します。WebP は `gen2brain/webp`（CGo 不要）を使用します。
- 生成した `.docx` は後処理で表の列幅を整え、図を見出しと同じページに保ちます。

## プライバシー

DocBridge 自体はネットワーク通信を行いません。Markdown、画像、文書が PC の外に出ることはなく、一時ファイルは変換後に削除されます。設定（前回のフォルダ、言語）はローカルにのみ保存されます。

## トラブルシューティング

DocBridge は `%LOCALAPPDATA%\DocBridge\logs\docbridge.log` にログを書き出します（バージョン、変換の開始/完了、エンジンエラー、panic とスタックトレース）。ウィンドウが予期せず閉じた場合や変換に失敗した場合は、このファイルを Issue に添付してください。

- 保存先フォルダが設定されている場合、「変換」は**直接保存**します（同名ファイルには連番を付加）。未設定の場合のみ保存ダイアログを表示します。
- PDF はローカルで生成します。Mermaid 図を含む場合はヘッドレスの Chrome / Chromium / Edge、含まない場合は純 Go のレンダラーを使用します（ブラウザ不要）。
- PDF の取り込みはテキスト層を抽出し、図表は PNG として埋め込みます。OCR は含みません。

## ライセンス

DocBridge は [MIT ライセンス](LICENSE) で公開されています。商用利用を含め自由に使用・改変・再配布できます。著作権とライセンス表示を残してください。

サードパーティ製コンポーネントはそれぞれのライセンスに従います（下記参照）。一部は同梱または実行時に利用されるため、それぞれの条件もご確認ください。

## 謝辞

DocBridge は以下の優れたオープンソースプロジェクトに支えられています：

| プロジェクト | 役割 | ライセンス |
| --- | --- | --- |
| [Wails v2](https://github.com/wailsapp/wails) | デスクトップシェル（Go + WebView2） | MIT |
| [md2](https://github.com/rapatao/md2) | Markdown → DOCX / PDF / HTML / EPUB エンジン | MIT |
| [markitdown](https://github.com/conductor-oss/markitdown) | 文書 → Markdown 抽出（Office、PDF、HTML、EPUB、CSV） | Apache-2.0 |
| [goldmark](https://github.com/yuin/goldmark) | md2 が使う Markdown パーサー | MIT |
| [Chroma](https://github.com/alecthomas/chroma) | 生成文書のシンタックスハイライト | MIT |
| [PDFium / go-pdfium](https://github.com/klippa-app/go-pdfium) | PDF テキスト抽出（WASM 版） | MIT / BSD-3-Clause |
| [Excelize](https://github.com/xuri/excelize) | markitdown が使う Excel 解析 | BSD-3-Clause |
| [gen2brain/webp](https://github.com/gen2brain/webp) | WebP 画像のエンコード/デコード（CGo 不要） | MIT |

フォント、アイコン、図の描画はシステムの WebView2 / Chrome エンジンに依存します。依存関係の全量は `go.sum` を、ライセンス全文は各プロジェクトのリポジトリを参照してください。

## コントリビュート

Issue と Pull Request を歓迎します。PR の前に `go test ./...` を実行し、ヘキサゴナル境界（`internal/domain` で具体エンジンを import しない）を保ってください。
