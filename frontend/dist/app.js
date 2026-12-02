// DocBridge 前端逻辑：只负责界面状态与调用 Go 绑定方法，不含转换逻辑。
(() => {
  "use strict";

  const el = {
    engines: document.getElementById("engines"),
    engineNotice: document.getElementById("engineNotice"),
    langTrigger: document.getElementById("langTrigger"),
    langMenu: document.getElementById("langMenu"),
    langCurrent: document.getElementById("langCurrent"),
    markdown: document.getElementById("markdown"),
    counter: document.getElementById("counter"),
    assetDir: document.getElementById("assetDir"),
    clearAsset: document.getElementById("clearAsset"),
    outputDir: document.getElementById("outputDir"),
    outputDir2: document.getElementById("outputDir2"),
    docName: document.getElementById("docName"),
    docSub: document.getElementById("docSub"),
    imageName: document.getElementById("imageName"),
    imageSub: document.getElementById("imageSub"),
    imageWidth: document.getElementById("imageWidth"),
    imageHeight: document.getElementById("imageHeight"),
    imageScale: document.getElementById("imageScale"),
    statusDot: document.getElementById("statusDot"),
    statusText: document.getElementById("statusText"),
    statusPath: document.getElementById("statusPath"),
    warnings: document.getElementById("warnings"),
    version: document.getElementById("appVersion"),
    convertForward: document.getElementById("convertForward"),
    convertReverse: document.getElementById("convertReverse"),
    convertImage: document.getElementById("convertImage"),
  };

  // 组件标识 → 本地化文案 key
  const ENGINE_KEYS = {
    md2: "engine.md2",
    browser: "engine.browser",
    markitdown: "engine.markitdown",
  };

  // 输出格式 → 转换中的状态文案 key
  const WORKING_KEYS = {
    docx: "status.working.word",
    pdf: "status.working.pdf",
    html: "status.working.html",
    epub: "status.working.epub",
  };

  // 文档 → Markdown 支持拖放的扩展名（与后端 supportedSourceExtensions 保持一致）
  const DOCUMENT_EXTENSIONS = ["docx", "pdf", "pptx", "xlsx", "xls", "html", "htm", "epub", "csv"];

  const STATUS_DOT = {
    idle: "",
    busy: "busy",
    success: "success",
    error: "error",
    warn: "warn",
    canceled: "warn",
  };

  const CHECK_ICON =
    '<svg class="check" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.5 7.5 5.5 10.5 11.5 4"/></svg>';

  const state = {
    outputDir: "",
    assetDir: "",
    document: null,
    image: null,
    busy: false,
    engines: [],
    status: { kind: "idle", key: "status.ready", vars: null, path: "", warnings: [] },
  };

  document.addEventListener("DOMContentLoaded", init);

  function api() {
    const go = window.go || {};
    if (go.wails && go.wails.App) return go.wails.App;
    if (go.main && go.main.App) return go.main.App;
    return null;
  }

  async function init() {
    I18n.apply();
    bindTabs();
    bindForward();
    bindReverse();
    bindImage();
    bindDrop();
    bindLanguage();
    bindExternalLinks();

    el.markdown.addEventListener("input", updateCounter);
    updateCounter();
    renderDocument();
    renderImage();

    window.addEventListener("i18n:change", onLanguageChange);

    if (!api()) {
      setStatus("error", "status.noRuntime");
      return;
    }

    try {
      const boot = await api().GetBootstrap();
      state.outputDir = boot.settings.outputDir || "";
      state.assetDir = boot.settings.assetDir || "";
      state.engines = boot.engines || [];
      if (boot.version) {
        el.version.textContent = "v" + boot.version;
        el.version.title = "DocBridge " + boot.version;
      }
      renderSettings();
      renderEngines();
    } catch (err) {
      setStatus("error", "status.initFailed", { message: errorMessage(err) });
    }
  }

  function onLanguageChange() {
    updateCounter();
    updateLangLabel();
    renderLangMenu();
    renderEngines();
    renderDocument();
    renderImage();
    renderStatus();
  }

  // ---------- 标签页 ----------

  function bindTabs() {
    const tabs = document.querySelectorAll(".tab");
    tabs.forEach((tab) => {
      tab.addEventListener("click", () => {
        tabs.forEach((item) => item.classList.toggle("is-active", item === tab));
        document.querySelectorAll(".panel").forEach((panel) => {
          const active = panel.id === "panel-" + tab.dataset.panel;
          panel.classList.toggle("is-active", active);
          panel.hidden = !active;
        });
      });
    });
  }

  // ---------- 外部链接 ----------
  // WebView2 默认不在系统浏览器打开页面，统一交给 Wails 运行时处理。
  function bindExternalLinks() {
    document.addEventListener("click", (event) => {
      const target = event.target instanceof Element ? event.target : null;
      const link = target && target.closest("a[data-external]");
      if (!link) return;
      event.preventDefault();
      const url = link.getAttribute("href");
      if (!url) return;
      if (window.runtime && typeof window.runtime.BrowserOpenURL === "function") {
        window.runtime.BrowserOpenURL(url);
      }
    });
  }

  // ---------- 语言菜单 ----------

  function bindLanguage() {
    el.langTrigger.addEventListener("click", (event) => {
      event.stopPropagation();
      if (el.langMenu.hidden) {
        openLangMenu();
      } else {
        closeLangMenu();
      }
    });

    document.addEventListener("click", () => closeLangMenu());
    document.addEventListener("keydown", (event) => {
      if (event.key === "Escape") {
        closeLangMenu();
      }
    });

    updateLangLabel();
    renderLangMenu();
  }

  function openLangMenu() {
    renderLangMenu();
    el.langMenu.hidden = false;
    el.langTrigger.setAttribute("aria-expanded", "true");
  }

  function closeLangMenu() {
    el.langMenu.hidden = true;
    el.langTrigger.setAttribute("aria-expanded", "false");
  }

  function updateLangLabel() {
    const language = I18n.languages.find((item) => item.code === I18n.current);
    el.langCurrent.textContent = language ? language.label : I18n.current;
    el.langTrigger.setAttribute("aria-label", I18n.t("lang.label"));
    el.langTrigger.title = I18n.t("lang.label");
  }

  function renderLangMenu() {
    el.langMenu.innerHTML = "";
    I18n.languages.forEach((language) => {
      const item = document.createElement("button");
      item.type = "button";
      item.className = "lang-item" + (language.code === I18n.current ? " is-current" : "");
      item.setAttribute("role", "option");
      item.setAttribute("aria-selected", String(language.code === I18n.current));

      const label = document.createElement("span");
      label.textContent = language.label;
      item.appendChild(label);
      if (language.code === I18n.current) {
        item.insertAdjacentHTML("beforeend", CHECK_ICON);
      }

      item.addEventListener("click", (event) => {
        event.stopPropagation();
        if (I18n.set(language.code)) {
          I18n.apply();
          updateLangLabel();
          renderLangMenu();
        }
        closeLangMenu();
      });
      el.langMenu.appendChild(item);
    });
  }

  // ---------- 正向转换 ----------

  function bindForward() {
    el.convertForward.addEventListener("click", convertForward);

    document.getElementById("pickAsset").addEventListener("click", async () => {
      if (!api()) return;
      try {
        const dir = await api().ChooseAssetDirectory();
        if (dir) {
          state.assetDir = dir;
          renderSettings();
        }
      } catch (err) {
        setStatus("error", "status.initFailed", { message: errorMessage(err) });
      }
    });

    el.clearAsset.addEventListener("click", () => {
      state.assetDir = "";
      renderSettings();
    });

    [document.getElementById("pickOutput"), document.getElementById("pickOutput2")].forEach((button) => {
      button.addEventListener("click", chooseOutputDir);
    });
  }

  async function convertForward() {
    if (state.busy || !api()) return;

    const markdown = el.markdown.value;
    if (!markdown.trim()) {
      setStatus("warn", "status.emptyMarkdown");
      el.markdown.focus();
      return;
    }

    const format = document.querySelector('input[name="format"]:checked').value;
    setBusy(true, WORKING_KEYS[format] || "status.working.word");

    try {
      const result = await api().ConvertMarkdown({
        markdown,
        format,
        assetDir: state.assetDir,
      });
      handleResult(result);
    } catch (err) {
      setStatus("error", "error.conversionFailed", { message: errorMessage(err) });
    } finally {
      setBusy(false);
    }
  }

  // ---------- 反向转换 ----------

  function bindReverse() {
    el.convertReverse.addEventListener("click", convertReverse);

    document.getElementById("pickDoc").addEventListener("click", async () => {
      if (!api()) return;
      try {
        const picked = await api().PickDocument();
        if (!picked || !picked.path) {
          return;
        }
        state.document = picked;
        renderDocument();
        setStatus("idle", "status.selected", { name: picked.name });
      } catch (err) {
        setStatus("error", "error.sourceNotFound");
      }
    });
  }

  async function convertReverse() {
    if (state.busy || !api()) return;

    if (!state.document) {
      setStatus("warn", "status.selectFile");
      return;
    }

    setBusy(true, "status.extracting");
    try {
      const result = await api().ConvertDocument({ inputPath: state.document.path });
      handleResult(result);
    } catch (err) {
      setStatus("error", "error.conversionFailed", { message: errorMessage(err) });
    } finally {
      setBusy(false);
    }
  }

  // ---------- 图片转换 ----------

  function bindImage() {
    el.convertImage.addEventListener("click", convertImage);

    document.getElementById("pickImage").addEventListener("click", async () => {
      if (!api()) return;
      try {
        const picked = await api().PickImageFile();
        if (!picked || !picked.path) {
          return;
        }
        state.image = picked;
        renderImage();
        setStatus("idle", "status.selected", { name: picked.name });
      } catch (err) {
        setStatus("error", "error.imageSourceNotFound");
      }
    });

    document.getElementById("pickImageDir").addEventListener("click", async () => {
      if (!api()) return;
      try {
        const picked = await api().PickImageDirectory();
        if (!picked || !picked.path) {
          return;
        }
        state.image = picked;
        renderImage();
        setStatus("idle", "status.selected", { name: picked.name });
      } catch (err) {
        setStatus("error", "error.imageSourceNotFound");
      }
    });
  }

  async function convertImage() {
    if (state.busy || !api()) return;

    if (!state.image) {
      setStatus("warn", "status.selectImage");
      return;
    }

    const format = document.querySelector('input[name="imageFormat"]:checked').value;
    const options = {
      format,
      width: positiveNumber(el.imageWidth.value),
      height: positiveNumber(el.imageHeight.value),
      scale: positiveNumber(el.imageScale.value),
    };
    const sources =
      Array.isArray(state.image.paths) && state.image.paths.length > 0
        ? state.image.paths
        : [state.image.path];

    setBusy(true, "status.working.image");
    try {
      if (sources.length === 1) {
        const result = await api().ConvertImage({ inputPath: sources[0], ...options });
        handleImageResult(result);
        return;
      }

      // 一次拖入多个文件/目录时逐个转换，汇总结果与警告。
      let total = 0;
      let outputDir = "";
      let failure = null;
      const warnings = [];
      for (const inputPath of sources) {
        const result = await api().ConvertImage({ inputPath, ...options });
        if (!result || result.errorCode) {
          failure = result || failure;
          warnings.push(baseName(inputPath) + "：" + ((result && result.errorMessage) || ""));
          continue;
        }
        total += result.count || 0;
        outputDir = result.outputDir || outputDir;
        (result.warnings || []).forEach((warning) => warnings.push(warning));
      }
      if (total === 0) {
        handleImageResult(failure || { errorCode: "conversionFailed" });
        return;
      }
      setStatus("success", "status.imageDone", { count: total }, outputDir, warnings);
    } catch (err) {
      setStatus("error", "error.conversionFailed", { message: errorMessage(err) });
    } finally {
      setBusy(false);
    }
  }

  function handleImageResult(result) {
    if (!result) return;
    if (result.errorCode) {
      const key = "error." + result.errorCode;
      setStatus("error", I18n.has(key) ? key : "error.conversionFailed", {
        message: result.errorMessage || "",
      });
      return;
    }
    const path = result.outputDir || (result.outputPaths && result.outputPaths[0]) || "";
    setStatus("success", "status.imageDone", { count: result.count || 0 }, path, result.warnings);
  }

  // ---------- 拖放 ----------

  // bindDrop 启用“把文件/目录拖进窗口”：只有带 --wails-drop-target 的元素会接收拖放。
  function bindDrop() {
    const runtime = window.runtime;
    if (!runtime || typeof runtime.OnFileDrop !== "function") return;

    runtime.OnFileDrop((x, y, paths) => {
      if (!Array.isArray(paths) || paths.length === 0) return;
      const target = document.elementFromPoint(x, y);
      const dropzone = target && target.closest ? target.closest(".dropzone") : null;
      if (!dropzone) return;

      if (dropzone.id === "pickImage") {
        applyImagePaths(paths);
      } else if (dropzone.id === "pickDoc") {
        applyDocumentPaths(paths);
      }
    }, true);
  }

  function applyImagePaths(paths) {
    const items = paths.filter(Boolean);
    if (items.length === 0) return;
    state.image = { path: items[0], name: baseName(items[0]), size: 0, paths: items };
    renderImage();
    setStatus("idle", "status.selected", { name: state.image.name });
  }

  function applyDocumentPaths(paths) {
    const path = paths.filter(Boolean)[0];
    if (!path) return;
    if (!DOCUMENT_EXTENSIONS.includes(extensionOf(path))) {
      setStatus("error", "error.unsupportedSource");
      return;
    }
    state.document = { path, name: baseName(path), size: 0 };
    renderDocument();
    setStatus("idle", "status.selected", { name: state.document.name });
  }

  // ---------- 结果处理 ----------

  function handleResult(result) {
    if (result.canceled) {
      setStatus("canceled", "status.canceled");
      return;
    }
    if (result.errorCode) {
      const key = "error." + result.errorCode;
      setStatus("error", I18n.has(key) ? key : "error.conversionFailed", {
        message: result.errorMessage || "",
      });
      return;
    }
    state.outputDir = result.outputDir || state.outputDir;
    renderSettings();
    setStatus("success", "status.done", null, result.outputPath, result.warnings);
  }

  async function chooseOutputDir() {
    if (!api()) return;
    try {
      const dir = await api().ChooseOutputDirectory();
      if (dir) {
        state.outputDir = dir;
        renderSettings();
      }
    } catch (err) {
      setStatus("error", "status.initFailed", { message: errorMessage(err) });
    }
  }

  // ---------- 渲染 ----------

  function renderSettings() {
    el.assetDir.value = state.assetDir;
    el.clearAsset.hidden = !state.assetDir;
    el.outputDir.value = state.outputDir;
    el.outputDir2.value = state.outputDir;
  }

  function renderDocument() {
    if (!state.document) {
      el.docName.textContent = I18n.t("reverse.pickTitle");
      el.docSub.textContent = I18n.t("reverse.pickSub");
      return;
    }
    el.docName.textContent = state.document.name;
    el.docSub.textContent = state.document.path + " · " + formatSize(state.document.size);
  }

  function renderImage() {
    if (!state.image) {
      el.imageName.textContent = I18n.t("image.pickTitle");
      el.imageSub.textContent = I18n.t("image.pickSub");
      return;
    }
    const count = Array.isArray(state.image.paths) ? state.image.paths.length : 1;
    el.imageName.textContent = state.image.name;
    if (count > 1) {
      el.imageSub.textContent = I18n.t("image.multiCount", { count }) + " · " + state.image.path;
    } else if (state.image.size) {
      el.imageSub.textContent = state.image.path + " · " + formatSize(state.image.size);
    } else {
      el.imageSub.textContent = state.image.path;
    }
  }

  function renderEngines() {
    el.engines.innerHTML = "";
    const missing = [];

    state.engines.forEach((engine) => {
      const chip = document.createElement("span");
      chip.className = "chip " + (engine.available ? "ok" : "missing");
      chip.title = engine.available ? engine.detail || "" : I18n.t("engine.unavailable");
      chip.innerHTML = "<i></i>";
      chip.appendChild(document.createTextNode(engineLabel(engine)));
      el.engines.appendChild(chip);

      if (!engine.available) {
        missing.push(engine);
      }
    });

    if (missing.length === 0) {
      el.engineNotice.hidden = true;
      el.engineNotice.textContent = "";
      return;
    }

    const messages = missing.map((engine) => {
      if (engine.code === "md2") return I18n.t("notice.md2");
      if (engine.code === "browser") return I18n.t("notice.browser");
      return I18n.t("notice.generic", {
        name: engineLabel(engine),
        detail: engine.detail || "",
      });
    });

    el.engineNotice.textContent = messages.join(" ");
    el.engineNotice.hidden = false;
  }

  function engineLabel(engine) {
    const key = ENGINE_KEYS[engine.code];
    return key ? I18n.t(key) : engine.name || engine.code || "";
  }

  function updateCounter() {
    const length = el.markdown.value.length;
    el.counter.textContent = I18n.t("editor.counter", {
      count: length.toLocaleString(I18n.current),
    });
  }

  // ---------- 状态栏 ----------

  function setBusy(busy, statusKey) {
    state.busy = busy;
    [el.convertForward, el.convertReverse, el.convertImage].forEach((button) => {
      button.disabled = busy;
      const spinner = button.querySelector(".spinner");
      if (spinner) spinner.hidden = !busy;
    });
    if (statusKey) {
      setStatus(busy ? "busy" : "idle", statusKey);
    }
  }

  function setStatus(kind, key, vars, path, warnings) {
    state.status = {
      kind,
      key,
      vars: vars || null,
      path: path || "",
      warnings: Array.isArray(warnings) ? warnings.filter(Boolean) : [],
    };
    renderStatus();
  }

  function renderStatus() {
    const status = state.status;
    el.statusDot.className = "status-dot " + (STATUS_DOT[status.kind] || "");
    el.statusText.textContent = I18n.t(status.key, status.vars || undefined);
    el.statusPath.textContent = status.path;
    el.statusPath.title = status.path;

    if (status.warnings.length > 0) {
      el.warnings.hidden = false;
      el.warnings.textContent = I18n.t("status.warnPrefix", {
        warnings: status.warnings.join(listSeparator()),
      });
      el.warnings.title = status.warnings.join("\n");
    } else {
      el.warnings.hidden = true;
      el.warnings.textContent = "";
      el.warnings.title = "";
    }
  }

  function listSeparator() {
    return /^(zh|ja)/.test(I18n.current) ? "；" : "; ";
  }

  // ---------- 工具 ----------

  function errorMessage(err) {
    if (!err) return I18n.t("error.unknown");
    const text = typeof err === "string" ? err : err.message || JSON.stringify(err);
    return String(text).replace(/^Error:\s*/, "");
  }

  // positiveNumber 把输入框内容转成正数，留空或非法时返回 0（交给后端按默认规则处理）。
  function positiveNumber(value) {
    const parsed = parseFloat(value);
    return Number.isFinite(parsed) && parsed > 0 ? parsed : 0;
  }

  // baseName / extensionOf 从 Windows 或 POSIX 路径中取文件名与扩展名。
  function baseName(path) {
    const parts = String(path).split(/[\\/]/);
    return parts[parts.length - 1] || String(path);
  }

  function extensionOf(path) {
    const name = baseName(path);
    const index = name.lastIndexOf(".");
    return index > 0 ? name.slice(index + 1).toLowerCase() : "";
  }

  function formatSize(bytes) {
    if (!bytes || bytes < 0) return "0 B";
    const units = ["B", "KB", "MB", "GB"];
    let value = bytes;
    let index = 0;
    while (value >= 1024 && index < units.length - 1) {
      value /= 1024;
      index += 1;
    }
    return (index === 0 ? value : value.toFixed(1)) + " " + units[index];
  }
})();
