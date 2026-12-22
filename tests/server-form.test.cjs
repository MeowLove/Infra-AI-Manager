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

function serverForm(methods = []) {
  const saveButton = { disabled: false, textContent: "保存服务器" };
  const errorMessage = { hidden: true, scrollIntoView() {} };
  const values = new Map([
    ["name_en", "Save regression"], ["name_zh", "保存回归测试"], ["notes", "Server notes"],
    ["serial_number", "SN-TEST-123"], ["mac_address", "02:00:00:00:00:01"],
    ["purchase_warranty_info", "Purchased 2026\nWarranty through 2028"], ["rack_position", "Rack A / U12"],
    ["access_0_host", "192.0.2.40"], ["access_0_password", "test-password"],
  ]);
  const form = {
    values,
    addEventListener(name, handler) { this[name] = handler; },
    querySelector(selector) {
      return selector === '[type="submit"]' ? saveButton : errorMessage;
    },
    querySelectorAll(selector) {
      if (selector === "[data-reference]") return [];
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
    URL,
    FormData: class extends Map { constructor(form) { super(form.values); } },
    fetch: async (url, options = {}) => {
      if (url.startsWith("/api/writers/")) return { ok: true, json: async () => ({ token: "test-writer" }) };
      if (!options.method) {
        const value = url === "/api/servers"
          ? [{ id: "srv-host", name_en: "host-server", name_zh: "宿主服务器" }]
          : { access_methods: methods, name_en: "Existing server", name_zh: "现有服务器" };
        return { ok: true, json: async () => value };
      }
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
    bindResourceEditor = () => {};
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
    assert.equal(request.payload.name_en, "Save regression");
    assert.equal(request.payload.name_zh, "保存回归测试");
    assert.equal(request.payload.notes, "Server notes");
    assert.equal(request.payload.serial_number, "SN-TEST-123");
    assert.equal(request.payload.mac_address, "02:00:00:00:00:01");
    assert.equal(request.payload.purchase_warranty_info, "Purchased 2026\nWarranty through 2028");
    assert.equal(request.payload.rack_position, "Rack A / U12");
    assert.deepEqual(Object.keys(request.payload).filter((key) => key.startsWith("access_")), ["access_methods"]);
    for (const [index, method] of methods.entries()) {
      for (const [key, value] of Object.entries(method)) {
        assert.equal(request.payload.access_methods[index][key], value);
      }
    }
    assert.equal(context.closed, true);
  });
}

test("server type choices include personal computers", () => {
  const { context } = serverForm();
  const types = vm.runInContext('serverFieldGroups.flatMap((group) => group.fields).find(([name]) => name === "type")[3]', context);
  assert.ok(types.some(([value, label]) => value === "个人电脑" && label === "Personal computer"));
});

test("failed saves show an inline error, retain inputs, and allow retry", async () => {
  const { context, form, saveButton, errorMessage } = serverForm();
  context.response = { ok: false, status: 400, json: async () => ({ error: "Save rejected" }) };
  await context.editServer("srv-existing");
  await form.submit({ preventDefault() {} });
  assert.equal(context.closed, false);
  assert.equal(errorMessage.hidden, false);
  assert.equal(errorMessage.textContent, "Save rejected");
  assert.equal(form.values.get("name_en"), "Save regression");
  assert.equal(saveButton.disabled, false);
  assert.equal(saveButton.textContent, "保存服务器");
  context.response = { ok: true, json: async () => ({}) };
  await form.submit({ preventDefault() {} });
  assert.equal(errorMessage.hidden, true);
  assert.equal(context.closed, true);
  assert.deepEqual(context.requests[1].payload.access_methods, []);
});

test("application form reports failed saves and keeps the record available for retry", async () => {
  const saveButton = { disabled: false, textContent: "保存应用" };
  const errorMessage = { hidden: true, focused: false, focus() { this.focused = true; } };
  const values = new Map([["name", "search-test"], ["server_id", "srv-test"]]);
  const form = {
    addEventListener(name, handler) { this[name] = handler; },
    querySelector(selector) { return selector === '[type="submit"]' ? saveButton : errorMessage; },
    querySelectorAll() { return []; },
  };
  const context = vm.createContext({
    document: { querySelector(selector) { return selector === "#application-form" ? form : { addEventListener() {}, querySelectorAll() { return []; } }; }, querySelectorAll() { return []; } },
    Headers,
    URL,
    FormData: class extends Map { constructor() { super(values); } },
    fetch: async (url, options = {}) => options.method
      ? (context.requests.push({ url, ...options }), context.response)
      : { ok: true, json: async () => url === "/api/servers" ? [] : { id: "app-test", name: "search-test" } },
    requests: [],
    response: { ok: false, status: 400, json: async () => ({ error: "应用名称不能为空" }) },
  });
  vm.runInContext(source, context);
  vm.runInContext("openModal = () => {}; bindResourceEditor = () => {}; closeModal = () => { closed = true; }; notify = () => {}; refreshSummary = async () => {}; renderSection = async () => {};", context);
  await context.editApplication();
  await form.submit({ preventDefault() {} });
  assert.equal(context.closed, undefined);
  assert.equal(errorMessage.hidden, false);
  assert.equal(errorMessage.focused, true);
  assert.equal(errorMessage.textContent, "应用名称不能为空");
  assert.equal(values.get("name"), "search-test");
  assert.equal(saveButton.disabled, false);
  assert.equal(saveButton.textContent, "保存应用");
  context.response = { ok: true, json: async () => ({}) };
  await form.submit({ preventDefault() {} });
  assert.equal(context.closed, true);
  assert.equal(context.requests[1].url, "/api/applications");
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

test("primary addresses follow the selected family without fallback", () => {
  const { context } = serverForm();
  const server = { primary_ip_type: "ipv6", public_ipv4: "WARP mapping", public_ipv6: "2001:db8::10", private_ip: "10.0.0.10" };
  assert.equal(context.primaryServerAddress(server), "2001:db8::10");
  server.public_ipv6 = "";
  assert.equal(context.primaryServerAddress(server), "");
  server.primary_ip_type = "ipv6";
  for (const invalidAddress of ["::1]/path#[", "fe80::1%", "[2001:db8::1]"]) {
    server.public_ipv6 = invalidAddress;
    assert.equal(context.primaryServerAddress(server), "");
  }
  server.public_ipv6 = "fe80::1%eth0";
  assert.equal(context.primaryServerAddress(server), "fe80::1%eth0");
  server.primary_ip_type = "private";
  assert.equal(context.primaryServerAddress(server), "10.0.0.10");
  server.primary_ip_type = "";
  server.public_ipv6 = "2001:db8::20";
  assert.equal(context.primaryServerAddress(server), "");
  server.primary_ip_type = "ipv4";
  server.public_ipv4 = "999.2.3.4";
  assert.equal(context.primaryServerAddress(server), "");
});

test("connection commands resolve primary IPs and preserve custom targets", () => {
  const { context } = serverForm();
  const server = { primary_ip_type: "ipv6", public_ipv6: "2001:db8::10" };
  const method = { address_mode: "primary", host: "unused.example.test", username: "root", port: "1022" };
  const command = (protocol, port) => context.connectionCommand({ ...method, protocol, port }, server);
  assert.equal(command("SSH", "1022"), "ssh -p 1022 root@2001:db8::10");
  assert.equal(command("RDP", "3389"), "mstsc /v:[2001:db8::10]:3389");
  assert.equal(command("VNC", "5900"), "vnc://[2001:db8::10]:5900");
  assert.equal(command("WinRM", "5985"), "Enter-PSSession -ComputerName 2001:db8::10 -Port 5985");
  assert.equal(command("Web Console", "443"), "https://[2001:db8::10]:443");
  server.public_ipv6 = "2001:db8::20";
  assert.equal(command("SSH", "1022"), "ssh -p 1022 root@2001:db8::20");
  assert.equal(context.connectionCommand({ ...method, protocol: "SSH", address_mode: "custom" }, server), "ssh -p 1022 root@unused.example.test");
  assert.equal(context.connectionCommand({ protocol: "Web Console", address_mode: "custom", host: "https://console.example.test/path", port: "443" }, server), "https://console.example.test/path");
  server.public_ipv6 = "";
  assert.equal(command("SSH", "1022"), "");
});

test("new connections use the current OS suggestion without changing existing methods", () => {
  const { context } = serverForm();
  vm.runInContext(source.slice(source.indexOf("function bindAccessMethodEditor("), source.indexOf("function updateAccessAddressPreview(")), context);
  const fields = { operating_system: "Windows Server 2025" };
  const list = {
    children: [{}],
    querySelectorAll() { return []; },
    insertAdjacentHTML(position, html) { this.html = html; this.children.push({}); },
    lastElementChild: { querySelector() { return { addEventListener() {} }; } },
  };
  const button = { addEventListener(name, handler) { this[name] = handler; } };
  const form = {
    querySelector(selector) {
      if (selector === "#access-method-list") return list;
      if (selector === "#add-access-method") return button;
      const name = selector.match(/name="(.*?)"/)[1];
      return { value: fields[name] || "" };
    },
    addEventListener() {},
  };
  vm.runInContext("bindSecretControls = () => {}; bindAccessMethodActions = () => {}; bindSSHAuthVisibility = () => {};", context);
  context.bindAccessMethodEditor(form);
  assert.equal(list.html, undefined);
  button.click();
  assert.match(list.html, /value="RDP" selected/);
  assert.match(list.html, /_port" value="3389"/);
  assert.match(list.html, /value="primary" selected/);
  fields.operating_system = "Linux";
  button.click();
  assert.match(list.html, /value="SSH" selected/);
  assert.match(list.html, /_port" value="22"/);
});

test("copy connection reads the current form address and mode", () => {
  const { context } = serverForm();
  let copied;
  let click;
  context.copyText = (value) => { copied = value; };
  context.updateAccessAddressPreview = () => {};
  const fields = { primary_ip_type: "ipv6", public_ipv6: "2001:db8::30" };
  const values = { protocol: "SSH", address_mode: "primary", host: "custom.example.test", port: "1022", username: "root" };
  const form = { querySelector(selector) { return { value: fields[selector.match(/name="(.*?)"/)[1]] || "" }; } };
  const card = {
    closest() { return form; },
    querySelectorAll() { return []; },
    querySelector(selector) {
      if (selector === "[data-copy-connection]") return { addEventListener(name, handler) { click = handler; } };
      if (selector === "[data-toggle-access]") return null;
      return { value: values[selector.match(/_([a-z_]+)"/)[1]] || "" };
    },
  };
  context.bindAccessMethodActions(card);
  click();
  assert.equal(copied, "ssh -p 1022 root@2001:db8::30");
  fields.public_ipv6 = "2001:db8::40";
  click();
  assert.equal(copied, "ssh -p 1022 root@2001:db8::40");
  values.address_mode = "custom";
  click();
  assert.equal(copied, "ssh -p 1022 root@custom.example.test");
  values.auth_mode = "key";
  click();
  assert.equal(copied, 'ssh -i "<私钥路径>" -p 1022 root@custom.example.test');
  const row = context.serverRow({ access_methods: [{ ...values, primary: true }] });
  assert.ok(row.includes('data-copy-text="ssh -i &quot;&lt;私钥路径&gt;&quot; -p 1022 root@custom.example.test"'));
  values.auth_mode = "password_and_key";
  click();
  assert.equal(copied, "ssh -p 1022 root@custom.example.test");
});
