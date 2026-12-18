const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

const source = fs.readFileSync(path.join(__dirname, "../web/app.js"), "utf8")
  .replace('refreshSummary().then(() => setSection("servers"));', "")
  .replace("checkWebView2StorageReminder();", "");

function serverForm(methods = []) {
  const saveButton = { disabled: false, textContent: "保存服务器" };
  const errorMessage = { hidden: true, scrollIntoView() {} };
  const values = new Map([
    ["name", "Save regression"], ["notes", "Server notes"],
    ["access_0_host", "192.0.2.40"], ["access_0_password", "test-password"],
  ]);
  const form = {
    values,
    addEventListener(name, handler) { this[name] = handler; },
    querySelector(selector) {
      return selector === '[type="submit"]' ? saveButton : errorMessage;
    },
    querySelectorAll() {
      return methods.map((method) => ({
        dataset: { id: method.id || "" },
        querySelector(selector) {
          const suffix = selector.match(/_([a-z_]+)"/)[1];
          return { value: method[suffix] || "", checked: Boolean(method[suffix]) };
        },
      }));
    },
  };
  const element = { addEventListener() {}, querySelectorAll() { return []; } };
  const context = vm.createContext({
    document: { querySelector(selector) { return selector === "#server-form" ? form : element; }, querySelectorAll() { return []; } },
    Headers,
    FormData: class extends Map { constructor(form) { super(form.values); } },
    fetch: async (url, options = {}) => {
      if (!options.method) return { ok: true, json: async () => ({ access_methods: methods }) };
      context.requests.push({ url, ...options, payload: JSON.parse(options.body) });
      return context.response;
    },
    requests: [],
    response: { ok: true, json: async () => ({}) },
    closed: false,
  });
  vm.runInContext(source, context);
  vm.runInContext(`
    openModal = () => {};
    bindAccessMethodEditor = () => {};
    closeModal = () => { closed = true; };
    notify = () => {};
    refreshSummary = async () => {};
    renderSection = async () => {};
  `, context);
  return { context, form, saveButton, errorMessage };
}

for (const id of ["", "srv-existing"]) {
  test(`server form ${id ? "updates" : "creates"} using only API fields`, async () => {
    const methods = [
      { id: "ssh-test", protocol: "SSH", host: "192.0.2.40", port: "2222", auth_mode: "password_and_key", password: "test-password", private_key: "test-key", enabled: true, primary: true },
      { id: "rdp-test", protocol: "RDP", host: "192.0.2.41", port: "3389", enabled: false },
    ];
    const { context, form } = serverForm(methods);
    await context.editServer(id);
    await form.submit({ preventDefault() {} });
    assert.equal(context.requests.length, 1);
    const request = context.requests[0];
    assert.equal(request.url, id ? `/api/servers/${id}` : "/api/servers");
    assert.equal(request.method, id ? "PUT" : "POST");
    assert.equal(request.payload.name, "Save regression");
    assert.equal(request.payload.notes, "Server notes");
    assert.deepEqual(Object.keys(request.payload).filter((key) => key.startsWith("access_")), ["access_methods"]);
    for (const [index, method] of methods.entries()) {
      for (const [key, value] of Object.entries(method)) {
        assert.equal(request.payload.access_methods[index][key], value);
      }
    }
    assert.equal(context.closed, true);
  });
}

test("failed saves show an inline error, retain inputs, and allow retry", async () => {
  const { context, form, saveButton, errorMessage } = serverForm();
  context.response = { ok: false, status: 400, json: async () => ({ error: "Save rejected" }) };
  await context.editServer("srv-existing");
  await form.submit({ preventDefault() {} });
  assert.equal(context.closed, false);
  assert.equal(errorMessage.hidden, false);
  assert.equal(errorMessage.textContent, "Save rejected");
  assert.equal(form.values.get("name"), "Save regression");
  assert.equal(saveButton.disabled, false);
  assert.equal(saveButton.textContent, "保存服务器");
  context.response = { ok: true, json: async () => ({}) };
  await form.submit({ preventDefault() {} });
  assert.equal(errorMessage.hidden, true);
  assert.equal(context.closed, true);
  assert.deepEqual(context.requests[1].payload.access_methods, []);
});

test("duplicate submits wait for the pending save", async () => {
  const { context, form, saveButton } = serverForm();
  let finish;
  context.response = new Promise((resolve) => { finish = resolve; });
  await context.editServer();
  const pending = form.submit({ preventDefault() {} });
  assert.equal(saveButton.disabled, true);
  await form.submit({ preventDefault() {} });
  assert.equal(context.requests.length, 1);
  finish({ ok: true, json: async () => ({}) });
  await pending;
  assert.equal(saveButton.disabled, false);
});

test("collapsed access cards have balanced containers", () => {
  const { context } = serverForm();
  const html = context.accessMethodCard({}, 0);
  assert.equal((html.match(/<div\b/g) || []).length, (html.match(/<\/div>/g) || []).length);
  assert.match(html, /aria-expanded="false"/);
  assert.match(html, /class="access-method-content" hidden/);
});
