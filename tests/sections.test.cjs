const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

const source =
  "const localeCatalog = " + fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/locales.json"), "utf8") + ";\n"
  + fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/i18n.js"), "utf8")
  + "\n" + fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/app.js"), "utf8")
  .replace('startApplication();', "")
  .replace('locale: "en",', 'locale: "zh-Hans",')
  .replace("checkWebView2StorageReminder();", "");

function appPage() {
  const view = { innerHTML: "", querySelector() { return {}; }, querySelectorAll() { return []; } };
  const title = { textContent: "" };
  const primaryAction = { textContent: "", addEventListener() {} };
  const buttons = ["servers", "applications", "ai-authorization", "backups"].map((section) => ({
    dataset: { section },
    classList: { toggle() {} },
    addEventListener() {},
  }));
  const modal = { addEventListener() {} };
  const storagePanel = { innerHTML: "" };
  const element = { addEventListener() {}, querySelectorAll() { return []; } };
  const duration = { addEventListener(name, listener) { this[name] = listener; } };
  const customInput = { disabled: true, required: false, focus() { this.focused = true; } };
  const customField = { hidden: true, querySelector() { return customInput; } };
  const context = vm.createContext({
    document: {
      querySelector(selector) {
        return {
          "#view": view,
          "#modal": modal,
          "#modal-content": element,
          "#toast": element,
          "#page-title": title,
          "#primary-action": primaryAction,
          "#webview2-storage": storagePanel,
          "#authorization-duration": duration,
          "#authorization-custom-duration": customField,
        }[selector] || element;
      },
      querySelectorAll(selector) { return selector === ".nav-item" ? buttons : []; },
    },
    Headers,
    FormData: class {},
    fetch: async (url) => ({
      ok: true,
      status: 200,
      json: async () => {
        if (url === "/api/backups") return [];
        if (url === "/api/servers?q=&status=") return [{ id: "srv-test", name_en: "test-server", primary_ip_type: "ipv4", public_ipv4: "192.0.2.10" }];
        if (url === "/api/applications?q=&server_id=" || url === "/api/mcp/authorizations") return [];
        return { bytes: 0, directory: "test/webview2" };
      },
    }),
  });
  vm.runInContext(source, context);
  vm.runInContext("renderSection = async () => {};", context);
  return { context, view, title, primaryAction, duration, customField, customInput };
}

test("workspace switch confirmation appears once after the matching workspace loads", async () => {
  const { context } = appPage();
  const notifications = [];
  context.URLSearchParams = URLSearchParams;
  context.window = {
    location: { hash: "#workspace-switched=extra%3Acompany", pathname: "/", search: "" },
    history: { replaceState(_state, _unused, url) { assert.equal(url, "/"); context.window.location.hash = ""; } },
  };
  context.notify = (...args) => notifications.push(args);
  vm.runInContext('refreshSummary = async () => { state.summary = { workspace: { key: "extra:company", id: "company" } }; };', context);
  await context.startApplication();
  assert.deepEqual(notifications, [["已切换到工作区 company", false, 4000]]);
  await context.startApplication();
  assert.equal(notifications.length, 1);

  context.window.location.hash = "#workspace-switched=extra%3Apersonal";
  await context.startApplication();
  assert.equal(notifications.length, 1);
  assert.equal(context.window.location.hash, "");
});

test("workspace confirmation timer hides the notification after four seconds", () => {
  const { context } = appPage();
  const classes = new Set();
  const toast = context.document.querySelector("#toast");
  toast.classList = {
    add(name) { classes.add(name); },
    remove(name) { classes.delete(name); },
    toggle(name, active) { if (active) classes.add(name); else classes.delete(name); },
  };
  let expire;
  context.window = {
    clearTimeout() {},
    setTimeout(callback, duration) { assert.equal(duration, 4000); expire = callback; },
  };
  context.notify("company <test>", false, 4000);
  assert.equal(toast.textContent, "company <test>");
  assert.ok(classes.has("is-visible"));
  expire();
  assert.equal(classes.has("is-visible"), false);
});

test("AI authorization and backups use separate navigation pages", async () => {
  const { context, view, title, primaryAction } = appPage();

  context.setSection("ai-authorization");
  assert.equal(title.textContent, "AI 授权");
  assert.equal(primaryAction.textContent, "生成授权码");
  await context.renderAIAuthorization();
  assert.match(view.innerHTML, /MCP 凭据临时授权/);
  assert.match(view.innerHTML, /data-select-servers="all">全选/);
  assert.match(view.innerHTML, /data-select-servers="invert">反选/);
  assert.match(view.innerHTML, /主要 IP 192\.0\.2\.10/);
  assert.match(view.innerHTML, /value="15" selected>15 分钟/);
  assert.match(view.innerHTML, /value="60">1 小时/);
  assert.match(view.innerHTML, /value="360">6 小时/);
  assert.match(view.innerHTML, /value="720">12 小时/);
  assert.match(view.innerHTML, /value="custom">自定义分钟/);
  assert.match(view.innerHTML, /name="duration_minutes" min="10" max="720" step="1" value="15" disabled/);
  assert.match(context.authorizationRow({ label: "test", expires_at: "2026-12-18T00:00:00Z", code: "abc123" }), /abc123.*复制授权码/s);
  assert.match(context.authorizationRow({ label: "test", expires_at: "2026-12-18T00:00:00Z" }), /data-authorization-countdown="2026-12-18T00:00:00Z"/);
  assert.equal(context.formatAuthorizationCountdown("2026-12-18T01:02:03Z", Date.parse("2026-12-18T00:00:00Z")), "01:02:03");
  assert.doesNotMatch(view.innerHTML, /SQLite 备份|WebView2 存储/);

  context.setSection("backups");
  assert.equal(title.textContent, "备份/恢复");
  assert.equal(primaryAction.textContent, "立即备份");
  await context.renderBackups();
  assert.match(view.innerHTML, /SQLite 备份/);
  assert.match(view.innerHTML, /WebView2 存储/);
  assert.doesNotMatch(view.innerHTML, /MCP 凭据临时授权/);
});

test("custom authorization minutes are enabled only for the custom duration", async () => {
  const { context, duration, customField, customInput } = appPage();
  context.setSection("ai-authorization");
  await context.renderAIAuthorization();

  duration.change({ target: { value: "custom" } });
  assert.equal(customField.hidden, false);
  assert.equal(customInput.disabled, false);
  assert.equal(customInput.required, true);
  assert.equal(customInput.focused, true);

  duration.change({ target: { value: "60" } });
  assert.equal(customField.hidden, true);
  assert.equal(customInput.disabled, true);
  assert.equal(customInput.required, false);
});

test("authorization submission sends the selected integer minutes and rejects invalid custom values", async () => {
  const { context } = appPage();
  vm.runInContext(`
    globalThis.durationFields = { duration: "15", duration_minutes: "73", label: "duration test" };
    globalThis.authorizationRequests = [];
    globalThis.authorizationError = { hidden: true, focus() { this.focused = true; } };
    const submitButton = {};
    const form = { isConnected: true, querySelector() { return submitButton; } };
    const result = { dataset: {}, querySelector() { return { addEventListener() {} }; } };
    const originalQuery = document.querySelector;
    document.querySelector = (selector) => ({
      "#mcp-authorization-form": form,
      "#mcp-authorization-error": authorizationError,
      "#mcp-authorization-result": result,
    }[selector] || originalQuery(selector));
    FormData = class {
      get(name) { return durationFields[name]; }
      getAll(name) { return name === "server_ids" ? ["srv-test"] : []; }
    };
    request = async (url, options) => {
      authorizationRequests.push(JSON.parse(options.body));
      return { id: "test-authorization", code: "synthetic-code", expires_at: "2026-12-21T00:00:00Z" };
    };
    scheduleAuthorizationExpiry = () => {};
    refreshAuthorizationList = async () => {};
  `, context);

  for (const duration of ["15", "60", "360", "720", "custom"]) {
    context.durationFields.duration = duration;
    await context.createMCPAuthorization();
    const payload = context.authorizationRequests.at(-1);
    assert.equal(payload.duration_minutes, duration === "custom" ? 73 : Number(duration));
    assert.equal(typeof payload.duration_minutes, "number");
  }

  const validCount = context.authorizationRequests.length;
  for (const value of ["", "9", "721", "10.5", "invalid"]) {
    context.durationFields.duration_minutes = value;
    await context.createMCPAuthorization();
    assert.equal(context.authorizationRequests.length, validCount);
    assert.equal(context.authorizationError.hidden, false);
    assert.match(context.authorizationError.textContent, /10–720/);
  }
});
