const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

function runtime(failSave = false) {
  const handlers = [];
  const buttons = ["list", "cards"].map(mode => ({
    dataset: { displayMode: mode },
    attributes: {},
    setAttribute(key, value) { this.attributes[key] = value; },
    addEventListener(name, handler) { handlers.push(handler); },
  }));
  const container = { dataset: { display: "cards" } };
  const view = { querySelectorAll() { return buttons; }, addEventListener() {} };
  const notifications = [];
  const requests = [];
  const context = vm.createContext({ document: { querySelector() { return view; }, querySelectorAll() { return []; } }, requests, notifications });
  const catalog = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/locales.json"), "utf8");
  const i18n = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/i18n.js"), "utf8");
  const app = fs.readFileSync(path.join(__dirname, "../cmd/infra-ai-manager/web/app.js"), "utf8").replace("startApplication();", "");
  vm.runInContext(`const localeCatalog = ${catalog};\n${i18n}\n${app}
    request = async (url, options) => { requests.push({url, payload: JSON.parse(options.body)}); ${failSave ? 'throw new Error("save failed");' : ''} };
    notify = message => notifications.push(message);
  `, context);
  return { context, buttons, handlers, container, requests, notifications };
}

test("display toggles save only their own preference and preserve the current resource DOM", async () => {
  const { context, buttons, handlers, container, requests } = runtime();
  const checkedResource = { checked: true };
  container.resource = checkedResource;
  context.bindViewSwitcher("ai_authorization", container);
  await handlers[0]();
  assert.equal(container.dataset.display, "list");
  assert.equal(container.resource, checkedResource);
  assert.equal(checkedResource.checked, true);
  assert.equal(buttons[0].attributes["aria-pressed"], "true");
  assert.deepEqual(JSON.parse(JSON.stringify(requests)), [{ url: "/api/settings", payload: { views: { ai_authorization: "list" } } }]);
  assert.ok(buttons.every(button => !button.disabled));
});

test("failed preference save keeps the previous view and permits retry", async () => {
  const { context, buttons, handlers, container, notifications } = runtime(true);
  context.bindViewSwitcher("ai_authorization", container);
  await handlers[0]();
  assert.equal(container.dataset.display, "cards");
  assert.deepEqual(notifications, ["save failed"]);
  assert.ok(buttons.every(button => !button.disabled));
});

test("authorization names use the English server name and escape scope content", () => {
  const { context } = runtime();
  const option = context.authorizationOption({ id: "srv-test", name_en: "server.example.test", name_zh: "中文名称" }, "server_ids");
  assert.match(option, /server\.example\.test/);
  assert.doesNotMatch(option, /中文名称/);
  const row = context.authorizationRow({ label: "<script>", scopes: [{ kind: "server", id: "srv-test", name: "server.example.test" }], expires_at: "2099-01-01T00:00:00Z" });
  assert.match(row, /&lt;script&gt;/);
  assert.match(row, /server\.example\.test/);
  assert.match(row, /<details class="authorization-scope-details">/);
});
