<div align="center">

# DocBridge

**Lokaler Konverter mit Datenschutzfokus für Markdown, Dokumente und Bilder**

[English](README.md) · [简体中文](README.zh-CN.md) · [繁體中文](README.zh-TW.md) · [日本語](README.ja-JP.md) · [Deutsch](README.de-DE.md)

![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11-0078D4)
![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8)
![Wails](https://img.shields.io/badge/Wails-v2.13-DF0000)
![License](https://img.shields.io/badge/license-MIT-green)

</div>

DocBridge ist eine Desktop-Anwendung als einzelne Datei, gebaut mit Go und Wails v2. Sie verwandelt von KI erzeugtes Markdown in saubere Word-, PDF-, HTML- und EPUB-Dokumente, konvertiert bestehende Office-Dokumente zurück in Markdown und wandelt SVG-/PNG-/JPG-/WebP-Bilder um. Alles läuft lokal – kein Upload, kein Konto, keine Telemetrie.

## Funktionen

- **Markdown → Word / PDF / HTML / EPUB**: Überschriften, Listen, Tabellen, Codeblöcke und Links bleiben erhalten; Mermaid-Diagramme werden als Bilder eingebettet.
- **Dokumente → Markdown**: Unterstützt Word, PDF, PowerPoint, Excel, HTML, EPUB und CSV.
- **Bildkonvertierung**: SVG zu PNG (Rendering mit lokalem Chrome / Edge, Transparenz bleibt erhalten), PNG / JPG / WebP untereinander; optional Breite, Höhe oder Skalierung, dazu Stapelverarbeitung ganzer Ordner. Ergebnisse landen neben dem Quellbild.
- **Diagrammfreundlich**: `mermaid`-Blöcke werden mit lokalem Chrome / Edge gerendert und als Bild eingefügt.
- **Besseres Word-Layout**: Tabellen nutzen die volle Textbreite mit inhaltsabhängigen Spaltenbreiten, Diagramme bleiben bei ihrer Überschrift.
- **Intelligente Dateinamen**: Der Dateiname folgt dem Dokumenttitel (Front-Matter `title`, erste Überschrift oder Setext-Titel); gleiche Namen erhalten eine Nummer.
- **5 UI-Sprachen**: English, 简体中文, 繁體中文, 日本語, Deutsch – jederzeit umschaltbar und lokal gespeichert.
- **Native Dateidialoge** und gemerkte zuletzt verwendete Ordner.
- **100 % lokal**: Die Konvertierung erfolgt in einem temporären Ordner, der nach dem Schreiben sofort gelöscht wird.

## Unterstützte Formate

| Richtung | Formate |
| --- | --- |
| Markdown → | Word `.docx`, PDF `.pdf`, HTML `.html`, EPUB `.epub` |
| → Markdown | Word `.docx`, PDF `.pdf`, PowerPoint `.pptx`, Excel `.xlsx` / `.xls`, HTML `.html` / `.htm`, EPUB `.epub`, CSV `.csv` |
| Bilder | SVG `.svg` → PNG `.png`; PNG `.png`, JPG `.jpg` und WebP `.webp` untereinander |

Einschränkungen:

- PDF-Import extrahiert die **Textebene** und stellt Überschriften, Listen, Tabellen und Codeblöcke wieder her; Abbildungen zwischen Textzeilen werden mit 144 DPI als PNG gerendert und als Data-URI eingebettet. Gescannte bzw. reine Bild-PDFs enthalten keinen Text, OCR ist nicht enthalten.
- SVG-Rendering erfordert Chrome / Chromium / Edge; ohne Browser meldet die App, dass nicht gerendert werden kann.
- Verschlüsselte oder passwortgeschützte Dateien werden nicht unterstützt.
- Remote-Bilder (`http(s)://`) werden nicht geladen; nur lokale Bilder werden eingebettet.

## Herunterladen und starten

**Option A – Installer (empfohlen)**

1. Laden Sie `DocBridge-amd64-installer.exe` von der [Releases](https://github.com/mountaingao/go-ai-file-magic/releases)-Seite.
2. Installer ausführen. Die Installation erfolgt standardmäßig nach `C:\Program Files (x86)\DocBridge` (Windows fragt nach Administratorrechten), legt Startmenü-/Desktop-Verknüpfungen an, enthält die `md2`-Engine und installiert bei Bedarf die WebView2 Runtime.
3. Deinstallieren jederzeit über **Einstellungen → Apps → DocBridge** oder `uninstall.exe` im Installationsordner.

**Option B – portabel**

1. `DocBridge.exe` in einen beliebigen Ordner legen.
2. `md2`-Engine bereitstellen (`go install github.com/rapatao/md2@latest`, `md2.exe` neben `DocBridge.exe` legen oder `DOCBRIDGE_MD2` setzen).
3. `DocBridge.exe` starten – keine Installation nötig.

Für Mermaid-Diagramme Chrome / Chromium / Edge installieren. Ohne Browser werden Diagramme als Codeblock mit Hinweis dargestellt.

## Bedienung

**Markdown → Word / PDF / HTML / EPUB**

1. Tab **Markdown → Dokument** öffnen.
2. Markdown einfügen, Ausgabeformat wählen und bei Bedarf den Bildordner für relative Pfade wie `./img/flow.png` angeben.
3. **Konvertieren** klicken: Ist ein Standardordner festgelegt, wird direkt dorthin gespeichert; andernfalls den Speicherort wählen. Der Standardname stammt aus dem Dokumenttitel.

**Dokument → Markdown**

1. Tab **Dokument → Markdown** öffnen.
2. Datei wählen und **In Markdown konvertieren** klicken: Ist ein Standardordner festgelegt, wird direkt dorthin gespeichert; andernfalls den Speicherort wählen.

**Bildkonvertierung**

1. Tab **Bildkonvertierung** öffnen und ein einzelnes Bild wählen oder **Ordner auswählen** für die Stapelverarbeitung (Unterordner werden nicht durchsucht).
2. Zielformat wählen (PNG / JPG / WebP); SVG zu PNG behält die Transparenz.
3. Optional Breite, Höhe oder Skalierung angeben: leer lassen für Originalgröße, eine Seite skaliert proportional, die Skalierung multipliziert das Ergebnis.
4. **Konvertieren** klicken – die Ergebnisse werden neben dem Quellbild gespeichert, bei Namensgleichheit mit Nummer.

## Aus dem Quellcode bauen

Voraussetzungen: Go 1.25+, [Wails CLI v2](https://wails.io/docs/gettingstarted/installation), WebView2 Runtime.

```bash
# 1. Wails CLI installieren
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 2. Markdown-Engine installieren
go install github.com/rapatao/md2@latest

# 3. Klonen und bauen
git clone https://github.com/mountaingao/go-ai-file-magic.git
cd go-ai-file-magic
wails build -platform windows/amd64
```

Das Binary liegt unter `build/bin/DocBridge.exe`. Das Frontend besteht aus reinem HTML/CSS/JS, wird in die Binärdatei eingebettet und benötigt keinen Node.js-Build.

### Versionsverwaltung

`VERSION` ist die einzige Versionsquelle (aktuell `0.9.4`). Sie wird in die App eingebettet (Anzeige in der Statusleiste) und mit `wails.json` synchronisiert, woraus die Versionsinformationen für exe/Installer stammen. `build.ps1` erhöht bei jedem Build die Patch-Nummer:

```powershell
.\build.ps1                 # x.y.z -> x.y.(z+1), baut DocBridge.exe
.\build.ps1 -Nsis           # erzeugt zusätzlich build/bin/DocBridge-amd64-installer.exe
.\build.ps1 -NoIncrement    # baut ohne Versionsänderung
.\build.ps1 -Version 1.0.0  # baut mit expliziter Version
```

Schlägt der Build fehl, wird die Version automatisch zurückgesetzt. Ein direktes `wails build` funktioniert ebenfalls (ohne Erhöhung), `wails dev` ändert die Version nie.

Für den Windows-Installer die `md2`-Engine vorher nach `build/bin` kopieren (optional, wird eingebunden):

```powershell
copy %USERPROFILE%\go\bin\md2.exe build\bin\md2.exe
.\build.ps1 -Nsis
# -> build/bin/DocBridge-amd64-installer.exe
# Standardziel ist C:\Program Files (x86)\DocBridge (-installscope user für Benutzerinstallation)
```

```bash
wails dev          # Entwicklung mit Hot Reload
go test ./...      # Unit- und Integrationstests
```

## Architektur

DocBridge folgt einer hexagonalen Architektur (Ports & Adapter), sodass Konvertierungs-Engines austauschbar sind, ohne die UI zu ändern:

```
internal/domain      Use Cases: Ablauf, Validierung, Standard-Dateinamen
internal/ports       Ausgangs-Interfaces (Konverter, Dialoge, Schreiben, Einstellungen)
internal/engines     Adapter: md2 (CLI), markitdown (reines Go) und imageconv (SVG-Rendering + Bitmap-Codecs)
internal/adapters    Wails-Bindings, native Dialoge, Dateisystem, Einstellungen
```

- `domain` importiert weder Wails noch konkrete Engines.
- `md2` wird als CLI über `os/exec` aufgerufen; `markitdown` ist als Bibliothek eingebettet.
- `imageconv` erzeugt Screenshots von SVG über Headless-Chrome/Edge, Bitmaps werden in reinem Go kodiert; WebP nutzt `gen2brain/webp` (ohne CGo).
- Die erzeugte `.docx` wird einmal nachbearbeitet, um Spaltenbreiten zu verbessern und Diagramme bei ihren Überschriften zu halten.

## Datenschutz

DocBridge selbst stellt keine Netzwerkanfragen. Markdown, Bilder und Dokumente verlassen Ihren Rechner nicht; temporäre Dateien werden nach der Konvertierung gelöscht. Einstellungen (letzte Ordner, Sprache) werden nur lokal gespeichert.

## Fehlersuche

DocBridge schreibt ein Protokoll nach `%LOCALAPPDATA%\DocBridge\logs\docbridge.log` (Version, Konvertierungsstart/-ende, Engine-Fehler, Panics und Stacktraces). Wenn sich das Fenster unerwartet schließt oder eine Konvertierung fehlschlägt, hängen Sie diese Datei bitte an Ihr Issue an.

- Ist ein Standardordner festgelegt, schreibt „Konvertieren“ **direkt** dorthin (gleiche Namen erhalten eine Nummer); der Speichern-Dialog erscheint nur, wenn kein Ordner festgelegt ist.
- PDF wird lokal erzeugt: Dokumente mit Mermaid-Diagrammen über ein Headless-Chrome/Chromium/Edge, einfache Dokumente über einen reinen Go-Renderer (kein Browser nötig).
- PDF-Import extrahiert die Textebene und bettet Abbildungen als PNG ein; kein OCR.

## Lizenz

DocBridge ist unter der [MIT-Lizenz](LICENSE) veröffentlicht. Sie dürfen es frei nutzen (auch kommerziell), ändern und weitergeben – solange Copyright- und Lizenzhinweis erhalten bleiben.

Die Komponenten von Drittanbietern behalten ihre eigenen Lizenzen (siehe unten). Einige werden mitgeliefert oder zur Laufzeit verwendet; beachten Sie daher auch deren Bedingungen.

## Danksagung

DocBridge steht auf den Schultern hervorragender Open-Source-Projekte:

| Projekt | Rolle | Lizenz |
| --- | --- | --- |
| [Wails v2](https://github.com/wailsapp/wails) | Desktop-Shell (Go + WebView2) | MIT |
| [md2](https://github.com/rapatao/md2) | Markdown → DOCX / PDF / HTML / EPUB | MIT |
| [markitdown](https://github.com/conductor-oss/markitdown) | Dokument → Markdown (Office, PDF, HTML, EPUB, CSV) | Apache-2.0 |
| [goldmark](https://github.com/yuin/goldmark) | Markdown-Parser von md2 | MIT |
| [Chroma](https://github.com/alecthomas/chroma) | Syntax-Highlighting in erzeugten Dokumenten | MIT |
| [PDFium / go-pdfium](https://github.com/klippa-app/go-pdfium) | PDF-Textextraktion (WASM-Build) | MIT / BSD-3-Clause |
| [Excelize](https://github.com/xuri/excelize) | Excel-Parsing für markitdown | BSD-3-Clause |
| [gen2brain/webp](https://github.com/gen2brain/webp) | WebP-Kodierung/-Dekodierung (ohne CGo) | MIT |

Schriftarten, Icons und Diagramm-Rendering nutzen die WebView2-/Chrome-Engine des Systems. Die vollständige Abhängigkeitsliste steht in `go.sum`, die vollständigen Lizenztexte in den jeweiligen Repositories.

## Mitwirken

Issues und Pull Requests sind willkommen. Bitte vor einem PR `go test ./...` ausführen und die hexagonalen Grenzen wahren (keine Engine-Imports in `internal/domain`).
