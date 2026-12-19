const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

const source = fs.readFileSync(path.join(__dirname, "../web/app.js"), "utf8")
  .replace('refreshSummary().then(() => setSection("servers"));', "")
  .replace("checkWebView2StorageReminder();", "");

function appPage() {
  const view = { innerHTML: "" };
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
  return { context, view, title, primaryAction };
}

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
  assert.match(context.authorizationRow({ label: "test", expires_at: "2026-12-18T00:00:00Z", code: "abc123" }), /abc123.*复制授权码/s);
  assert.doesNotMatch(view.innerHTML, /SQLite 备份|WebView2 存储/);

  context.setSection("backups");
  assert.equal(title.textContent, "备份/恢复");
  assert.equal(primaryAction.textContent, "立即备份");
  await context.renderBackups();
  assert.match(view.innerHTML, /SQLite 备份/);
  assert.match(view.innerHTML, /WebView2 存储/);
  assert.doesNotMatch(view.innerHTML, /MCP 凭据临时授权/);
});
