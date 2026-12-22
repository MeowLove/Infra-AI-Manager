const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

function runtime() {
  const source =
    "const localeCatalog = " + fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/locales.json"), "utf8") + ";\n"
    + fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/i18n.js"), "utf8");
  const context = vm.createContext({ document: { cookie: "" } });
  vm.runInContext(`${source}\nconst state = { locale: "en" };\nglobalThis.i18nTest = {\n  catalog: localeCatalog,\n  document,\n  normalizeLocale,\n  translateMessage,\n  translateError,\n  localizeValidation,\n  setLocale(locale) { state.locale = locale; },\n};`, context);
  return context.i18nTest;
}

test("all popup message resources have English and Russian translations", () => {
  const i18n = runtime();
  for (const key of ["编辑服务器", "保存服务器", "访问方式", "生成临时授权", "确认撤销", "预览结果", "确认导入", "放弃未保存的更改吗？已填写的内容将会丢失。"]) {
    assert.notEqual(i18n.catalog.en[key], "", key);
    assert.notEqual(i18n.catalog.ru[key], "", key);
  }
});

test("all supported catalogs have identical keys and placeholders", () => {
  const { catalog } = runtime();
  const expected = Object.keys(catalog.en).sort();
  const placeholders = value => [...value.matchAll(/\{\d+\}/g)].map(match => match[0]).sort();
  for (const [locale, messages] of Object.entries(catalog)) {
    assert.deepEqual(Object.keys(messages).sort(), expected, locale);
    for (const key of expected) {
      assert.ok(messages[key].trim(), `${locale}: ${key}`);
      assert.deepEqual(placeholders(messages[key]), placeholders(key), `${locale}: ${key}`);
    }
  }
});

test("frontend translation calls and static accessibility labels have catalog entries", () => {
  const { catalog } = runtime();
  const app = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/app.js"), "utf8");
  const html = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/index.html"), "utf8");
  const calls = [...app.matchAll(/(?:translateMessage|htmlMessage)\("((?:[^"\\]|\\.)*)"/g)]
    .map(match => JSON.parse(`"${match[1]}"`));
  const attributes = [...html.matchAll(/data-i18n(?:-[\w-]+)?="([^"]*)"/g)].map(match => match[1]);
  for (const key of new Set([...calls, ...attributes])) assert.ok(Object.hasOwn(catalog.en, key), key);
});

test("application-owned GUI and native error messages have translations", () => {
  const { catalog } = runtime();
  const files = ["api.go", "main.go", "models.go", "workspace.go", "workspace_gui.go", "workspace_store.go", "store.go", "restore.go", "webview2_storage.go", "import_store.go", "xlsx.go", "resource_api.go", "resource_details.go", "record_locks.go", "path_picker_windows.go"];
  const internalMessages = new Set(["load embedded web assets: {0}", "expected application/json", "request contains trailing data", "missing archive entry", "{0}"]);
  for (const file of files) {
    const source = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager", file), "utf8");
    const patterns = [/(?:errors\.New|fmt\.Errorf)\("((?:[^"\\]|\\.)*)"/g, /writeError\(w, [^,]+, "((?:[^"\\]|\\.)*)"/g];
    for (const pattern of patterns) {
      for (const match of source.matchAll(pattern)) {
        let index = 0;
        const key = JSON.parse(`"${match[1]}"`).replace(/%[-+#.\d]*[a-zA-Z]/g, () => `{${index++}}`);
        if (internalMessages.has(key)) continue;
        if (key === "未找到{0}表头行") {
          for (const sheet of ["服务器", "应用"]) assert.ok(Object.hasOwn(catalog.en, key.replace("{0}", sheet)));
          continue;
        }
        assert.ok(Object.hasOwn(catalog.en, key), `${file}: ${key}`);
      }
    }
  }
});

test("error templates translate application text and preserve diagnostic parameters", () => {
  const i18n = runtime();
  i18n.setLocale("zh-Hans");
  assert.equal(i18n.translateError("open read-only SQLite database: C:\\demo\\servers.sqlite"), "以只读方式打开 SQLite 数据库: C:\\demo\\servers.sqlite");
  i18n.setLocale("ru");
  assert.equal(i18n.translateError("invalid config.json: unexpected EOF"), "Недопустимый config.json: unexpected EOF");
  i18n.setLocale("en");
  assert.equal(i18n.translateError('未知参数 "-unknown"'), 'Unknown argument "-unknown"');
});

test("validation feedback follows the selected locale", () => {
  const i18n = runtime();
  const control = { validity: { valueMissing: true, valid: false }, setCustomValidity(message) { this.message = message; } };
  for (const locale of ["en", "zh-Hans", "ru"]) {
    i18n.setLocale(locale);
    i18n.localizeValidation(control);
    assert.equal(control.message, i18n.catalog[locale]["必填字段不能为空"]);
  }
});

test("workspace descriptions preserve user text that matches a translation key", async () => {
  const catalog = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/locales.json"), "utf8");
  const i18n = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/i18n.js"), "utf8");
  const app = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/app.js"), "utf8").replace("startApplication();", "");
  const view = { innerHTML: "" };
  const element = { addEventListener() {}, querySelectorAll() { return []; } };
  const workspace = { id: "company", key: "extra:company", description: "服务器", data_dir: "C:\\demo", mcp_name: "infra-ai-manager-company" };
  const context = vm.createContext({
    document: { querySelector(selector) { return selector === "#view" ? view : element; }, querySelectorAll() { return []; } },
    Headers,
    fetch: async () => ({ ok: true, json: async () => ({ current: workspace, workspaces: [workspace], codex_config: "# demo", config_path: "C:\\demo\\config.json" }) }),
  });
  vm.runInContext(`const localeCatalog = ${catalog};\n${i18n}\n${app}\nstate.section = "workspaces";`, context);
  await context.renderWorkspaces();
  assert.match(view.innerHTML, /<p class="workspace-purpose">服务器<\/p>/);
  assert.doesNotMatch(view.innerHTML, /<p class="workspace-purpose">Servers<\/p>/);
});

test("workspace headers retain authored descriptions and clear them when switching to an empty description", async () => {
  const elements = new Map();
  const element = selector => {
    if (!elements.has(selector)) elements.set(selector, { addEventListener() {}, classList: { add() {}, remove() {} } });
    return elements.get(selector);
  };
  const workspace = { id: "company", key: "extra:company", description: "服务器 <company>", data_dir: "C:\\demo" };
  const context = vm.createContext({
    document: { querySelector: element, querySelectorAll() { return []; } },
    Headers,
    fetch: async () => ({ ok: true, json: async () => ({ language: "en", workspace }) }),
  });
  const catalog = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/locales.json"), "utf8");
  const i18n = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/i18n.js"), "utf8");
  const app = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/app.js"), "utf8").replace("startApplication();", "");
  vm.runInContext(`const localeCatalog = ${catalog};\n${i18n}\n${app}`, context);
  await context.refreshSummary();
  assert.equal(element("#workspace-context-name").textContent, "company");
  assert.equal(element("#workspace-context-description").textContent, workspace.description);
  assert.equal(element("#workspace-context-description").hidden, false);
  assert.equal(context.document.title, "Infra AI Manager · company · 服务器 <company>");
  workspace.description = "";
  await context.refreshSummary();
  assert.equal(element("#workspace-context-description").textContent, "");
  assert.equal(element("#workspace-context-description").hidden, true);
  assert.equal(context.document.title, "Infra AI Manager · company");
});

test("startup reminders load after the configured language", () => {
  const app = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/app.js"), "utf8");
  const startup = app.slice(app.indexOf("async function startApplication()"));
  assert.ok(startup.indexOf("await refreshSummary();") < startup.indexOf("checkWebView2StorageReminder();"));
});

test("popup messages switch with the selected locale", () => {
  const i18n = runtime();
  i18n.setLocale("en");
  assert.equal(i18n.translateMessage("编辑服务器"), "Edit server");
  i18n.setLocale("ru");
  assert.equal(i18n.translateMessage("编辑服务器"), "Изменить сервер");
});

test("configuration language accepts supported values and defaults to English independently of cookies", () => {
  const i18n = runtime();
  assert.equal(i18n.normalizeLocale(), "en");
  i18n.document.cookie = "infra-ai-manager-locale=ru";
  assert.equal(i18n.normalizeLocale("zh-Hans"), "zh-Hans");
  assert.equal(i18n.normalizeLocale("ru"), "ru");
  i18n.document.cookie = "infra-ai-manager-locale=fr";
  assert.equal(i18n.normalizeLocale("fr"), "en");
  assert.equal(i18n.translateMessage("编辑服务器"), "Edit server");
});
