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

const servers = [
  { id: "srv-10", name_en: "server-10", name_zh: "上海十号", status: "维护中", type: "云服务器", provider: "Example Cloud", region: "上海", operating_system: "Linux", updated_at: "2026-12-18T12:00:00Z", access_methods: [{ protocol: "SSH", host: "2001:db8::10", port: "2222" }] },
  { id: "srv-2", name_en: "server-2", name_zh: "上海二号", status: "在用", type: "物理服务器", provider: "Example Cloud", region: "上海", updated_at: "2026-12-18T16:00:00+08:00" },
  { id: "srv-1", name_en: "server-1", name_zh: "测试一号", status: "已停用", type: "云服务器", provider: "Other Cloud", region: "北京", updated_at: "2026-12-18T09:00:00Z" },
  { id: "srv-3", name_en: "server-3", name_zh: "空字段", status: "未知", provider: "", region: "", updated_at: "" },
];

const applications = [
  { id: "app-10", name: "app-10", status: "运行中", server_id: "srv-10", server_name_en: "shared-name", server_name_zh: "共享名称", deployment_mode: "Docker", url: "https://example.invalid", updated_at: "2026-12-18T10:00:00Z" },
  { id: "app-2", name: "app-2", status: "维护中", server_id: "srv-2", server_name_en: "shared-name", server_name_zh: "共享名称", deployment_mode: "Docker", port: "8080" },
  { id: "app-1", name: "app-1", status: "运行中", server_id: "", deployment_mode: "", admin_secret: "excluded-test-secret" },
];

function inventoryPage() {
  const controls = new Map();
  const listeners = {};
  const tableListeners = {};
  const panel = { hidden: true };
  const toggle = { attributes: { "aria-expanded": "false" }, setAttribute(name, value) { this.attributes[name] = value; } };
  const filterCount = { hidden: true, textContent: "" };
  const chips = { hidden: true, innerHTML: "" };
  const direction = { attributes: {}, setAttribute(name, value) { this.attributes[name] = value; } };
  const sortButtons = [];
  const form = {
    controls,
    elements: { namedItem(name) { return controls.get(name); } },
    addEventListener(name, handler) { listeners[name] = handler; },
    querySelector(selector) {
      return {
        "[data-inventory-filter-panel]": panel,
        "[data-toggle-filters]": toggle,
        "[data-inventory-filter-count]": filterCount,
        "[data-inventory-chips]": chips,
        "[data-toggle-direction]": direction,
      }[selector];
    },
  };
  const rows = { innerHTML: "" };
  const empty = { hidden: true, innerHTML: "" };
  const count = { textContent: "" };
  const table = {
    addEventListener(name, handler) { tableListeners[name] = handler; },
    querySelectorAll(selector) { return selector === "[data-sort-field]" ? sortButtons : []; },
  };
  const element = { addEventListener() {}, querySelectorAll() { return []; }, classList: { toggle() {} } };
  let html = "";
  const view = {
    dataset: {},
    addEventListener() {},
    querySelectorAll() { return []; },
    querySelector(selector) {
      return { "#inventory-filter": form, ".table-frame": table, "[data-inventory-rows]": rows, "[data-inventory-empty]": empty, "#inventory-count": count }[selector];
    },
    get innerHTML() { return html; },
    set innerHTML(value) {
      html = value;
      if (!value.includes('id="inventory-filter"')) return;
      const options = vm.runInContext("state.listOptions[state.section]", context);
      const filters = vm.runInContext("inventoryListConfig[state.section].filters.map(([field]) => field)", context);
      controls.clear();
      for (const [name, selected] of Object.entries(options)) {
        controls.set(name, { value: filters.includes(name) ? (selected === null ? "" : JSON.stringify(selected)) : selected });
      }
      sortButtons.length = 0;
      for (const match of value.matchAll(/data-sort-field="([^"]+)" data-sort-label="([^"]+)"/g)) {
        const indicator = { textContent: "" };
        const header = { attributes: {}, setAttribute(name, attributeValue) { this.attributes[name] = attributeValue; } };
        sortButtons.push({
          dataset: { sortField: match[1], sortLabel: match[2] },
          attributes: {},
          closest(selector) { return selector === "th" ? header : null; },
          querySelector() { return indicator; },
          setAttribute(name, attributeValue) { this.attributes[name] = attributeValue; },
          header,
          indicator,
        });
      }
    },
  };
  const requests = [];
  const data = { servers, applications };
  const context = vm.createContext({
    document: { querySelector(selector) { return selector === "#view" ? view : element; }, querySelectorAll() { return []; } },
    Headers,
    FormData: class extends Map {
      constructor(target) { super([...target.controls].map(([name, control]) => [name, control.value])); }
    },
    fetch: async (url) => {
      requests.push(url);
      return { ok: true, json: async () => data[url.split("/").pop()] };
    },
  });
  vm.runInContext(source, context);
  return {
    context, view, rows, empty, count, requests, data, form, table, panel, toggle, chips, filterCount, direction, sortButtons,
    options(section) { return vm.runInContext(`state.listOptions.${section}`, context); },
    async render(section) {
      vm.runInContext(`state.section = "${section}"`, context);
      await (section === "servers" ? context.renderServers() : context.renderApplications());
    },
    change(name, value, event = "change", extra = {}) {
      if (name) controls.get(name).value = value;
      listeners[event]({ target: { name }, preventDefault() {}, ...extra });
    },
    click(target, surface = "form") {
      const event = {
        target: { closest(selector) {
          return target.selector === selector || (selector === "[data-toggle-filters]" && target === toggle)
            || (selector === "[data-toggle-direction]" && target === direction)
            || (selector === "[data-sort-field]" && target.dataset?.sortField)
            ? target : null;
        } },
      };
      (surface === "table" ? tableListeners : listeners).click(event);
    },
  };
}

function selectedIDs(page, section, options) {
  return Array.from(page.context.selectInventoryRecords(section, section === "servers" ? servers : applications, {
    ...page.context.defaultInventoryOptions(section), ...options,
  }), (record) => record.id);
}

test("server filtering combines exact data values with case-insensitive metadata and connection search", () => {
  const page = inventoryPage();
  assert.deepEqual(selectedIDs(page, "servers", { status: "维护中", type: "云服务器", provider: "Example Cloud", region: "上海", q: "SHH" }), []);
  assert.deepEqual(selectedIDs(page, "servers", { status: "维护中", type: "云服务器", provider: "Example Cloud", region: "上海", q: "  上海  SSH 2222 2001:db8  " }), ["srv-10"]);
  assert.deepEqual(selectedIDs(page, "servers", { status: "已停用" }), ["srv-1"]);
  assert.deepEqual(selectedIDs(page, "servers", { provider: "" }), ["srv-3"]);
  assert.deepEqual(selectedIDs(page, "servers", { q: "%" }), []);
  assert.deepEqual(selectedIDs(page, "servers", { q: "linux" }), ["srv-10"]);
});

test("server list searches asset metadata and filters and sorts by rack position", () => {
  const page = inventoryPage();
  Object.assign(servers[0], {
    serial_number: "SN-10",
    mac_address: "02:00:00:00:00:10",
    purchase_warranty_info: "Warranty through 2028",
    rack_position: "Rack A / U12",
  });
  for (const q of ["SN-10", "02:00:00:00:00:10", "Warranty 2028"]) {
    assert.deepEqual(selectedIDs(page, "servers", { q }), ["srv-10"]);
  }
  assert.deepEqual(selectedIDs(page, "servers", { rack_position: "Rack A / U12" }), ["srv-10"]);
  assert.deepEqual(selectedIDs(page, "servers", { sort: "rack_position" }), ["srv-10", "srv-1", "srv-2", "srv-3"]);
});

test("sorting uses natural names, chronological timestamps, stable ties, and missing values last", () => {
  const page = inventoryPage();
  assert.deepEqual(selectedIDs(page, "servers", {}), ["srv-1", "srv-2", "srv-3", "srv-10"]);
  assert.deepEqual(selectedIDs(page, "servers", { direction: "desc" }), ["srv-10", "srv-3", "srv-2", "srv-1"]);
  assert.deepEqual(selectedIDs(page, "servers", { sort: "updated_at" }), ["srv-2", "srv-1", "srv-10", "srv-3"]);
  assert.deepEqual(selectedIDs(page, "servers", { sort: "updated_at", direction: "desc" }), ["srv-10", "srv-1", "srv-2", "srv-3"]);
  assert.deepEqual(selectedIDs(page, "servers", { sort: "provider", direction: "desc" }), ["srv-1", "srv-2", "srv-10", "srv-3"]);
  assert.deepEqual(Array.from(servers, (record) => record.id), ["srv-10", "srv-2", "srv-1", "srv-3"]);
});

test("applications filter by linked ID, unlinked state, status, and deployment without searching secrets", () => {
  const page = inventoryPage();
  assert.deepEqual(selectedIDs(page, "applications", { status: "运行中", server_id: "srv-10", deployment_mode: "Docker", q: "共享 example" }), ["app-10"]);
  assert.deepEqual(selectedIDs(page, "applications", { server_id: "srv-2", q: "8080" }), ["app-2"]);
  assert.deepEqual(selectedIDs(page, "applications", { server_id: "" }), ["app-1"]);
  assert.deepEqual(selectedIDs(page, "applications", { q: "excluded-test-secret" }), []);
  assert.deepEqual(selectedIDs(page, "applications", { sort: "server_name_en", direction: "desc" }), ["app-2", "app-10", "app-1"]);
});

test("filter choices distinguish empty values, duplicate names, and escaped labels", () => {
  const page = inventoryPage();
  const choices = page.context.inventoryFilterChoices(applications, "server_id");
  assert.equal(choices.length, 3);
  assert.match(choices.find(([value]) => value === "srv-10")[1], /srv-10/);
  assert.match(choices.find(([value]) => value === "srv-2")[1], /srv-2/);
  assert.equal(choices.find(([value]) => value === "")[1], "未关联服务器");
  const html = page.context.renderInventoryControls("servers", [{ provider: '<script>"&', status: "维护中" }, { provider: "" }, { provider: "未填写" }]);
  assert.match(html, /维护中/);
  assert.doesNotMatch(html, /<script>/);
  assert.match(html, /&lt;script&gt;/);
  assert.match(html, /value="&quot;&quot;"/);
  assert.match(html, /value="&quot;未填写&quot;"/);
});

test("inventory controls stay compact, expose removable filters, and synchronize table sorting", async () => {
  const page = inventoryPage();
  await page.render("servers");
  assert.match(page.view.innerHTML, /class="inventory-toolbar"/);
  assert.match(page.view.innerHTML, /data-inventory-filter-panel hidden/);
  assert.equal(page.panel.hidden, true);
  assert.equal(page.toggle.attributes["aria-expanded"], "false");

  page.click(page.toggle);
  assert.equal(page.panel.hidden, false);
  assert.equal(page.toggle.attributes["aria-expanded"], "true");

  page.change("status", JSON.stringify("维护中"));
  assert.equal(page.filterCount.textContent, 1);
  assert.match(page.chips.innerHTML, /状态: 维护中/);
  assert.equal(page.chips.hidden, false);
  page.click({ selector: "[data-remove-filter]", dataset: { removeFilter: "status" } });
  assert.equal(page.options("servers").status, null);
  assert.equal(page.filterCount.hidden, true);
  assert.equal(page.chips.hidden, true);

  const nameHeader = page.sortButtons.find((button) => button.dataset.sortField === "name_en");
  page.click(nameHeader, "table");
  assert.equal(page.options("servers").sort, "name_en");
  assert.equal(page.options("servers").direction, "desc");
  assert.equal(nameHeader.header.attributes["aria-sort"], "descending");
  assert.equal(nameHeader.indicator.textContent, "↓");
  assert.match(nameHeader.attributes["aria-label"], /当前降序/);

  page.click(page.direction);
  assert.equal(page.options("servers").direction, "asc");
  assert.equal(page.direction.attributes["aria-label"], "切换为降序");
  assert.equal(nameHeader.header.attributes["aria-sort"], "ascending");
  assert.equal(nameHeader.indicator.textContent, "↑");
  page.change(null, null, "reset");
  assert.equal(page.options("servers").sort, "name_en");
  assert.equal(page.options("servers").direction, "asc");
});

test("list rows show searchable field matches, linked resource counts, and mobile labels", async () => {
  const page = inventoryPage();
  Object.assign(servers[0], { serial_number: "SN-10", purpose: "Public gateway" });
  await page.render("servers");
  assert.match(page.rows.innerHTML, /data-server-applications="srv-10">应用 \(1\)/);
  assert.match(page.rows.innerHTML, /data-label="操作"/);
  page.change("q", "SN-10", "input");
  assert.match(page.rows.innerHTML, /匹配字段：序列号/);
  assert.doesNotMatch(page.rows.innerHTML, /<mark>SN-10<\/mark>/);
  page.change("q", "gateway", "input");
  assert.match(page.rows.innerHTML, /<mark>gateway<\/mark>/);

  await page.render("applications");
  assert.match(page.rows.innerHTML, /data-label="所属服务器"/);
  assert.match(page.rows.innerHTML, /data-open-server="srv-10"/);
});

test("normal list controls update immediately, retain independent settings on refresh, and reset", async () => {
  const page = inventoryPage();
  await page.render("servers");
  assert.equal(page.count.textContent, "显示 4 / 4 条");
  page.change("q", "上海", "input", { isComposing: true });
  assert.equal(page.count.textContent, "显示 4 / 4 条");
  page.change("q", "上海", "compositionend");
  assert.equal(page.count.textContent, "显示 2 / 4 条");
  page.change("status", JSON.stringify("维护中"));
  assert.equal(page.count.textContent, "显示 1 / 4 条");
  assert.match(page.rows.innerHTML, /server-10/);
  assert.doesNotMatch(page.rows.innerHTML, /server-2/);
  page.change("direction", "desc");
  assert.deepEqual(page.requests, ["/api/servers", "/api/applications"]);
  page.change("direction", "asc");
  page.change("sort", "updated_at");
  assert.equal(page.options("servers").direction, "desc");
  assert.equal(page.options("servers").sort, "updated_at");

  await page.render("applications");
  page.change("server_id", JSON.stringify(""));
  assert.equal(page.count.textContent, "显示 1 / 3 条");
  await page.render("servers");
  assert.equal(page.count.textContent, "显示 1 / 4 条");
  assert.equal(page.options("servers").q, "上海");
  assert.equal(page.options("servers").direction, "desc");
  page.data.servers = servers.filter((record) => record.id !== "srv-10");
  await page.render("servers");
  assert.equal(page.count.textContent, "显示 0 / 3 条");
  assert.equal(page.empty.hidden, false);
  assert.match(page.empty.innerHTML, /没有匹配项/);
  assert.match(page.view.innerHTML, /value="&quot;维护中&quot;" selected/);
  page.change(null, null, "reset");
  assert.equal(page.count.textContent, "显示 3 / 3 条");
  assert.equal(page.empty.hidden, true);
  assert.equal(page.options("servers").q, "");
  assert.equal(page.options("servers").status, null);
  assert.equal(page.options("servers").direction, "asc");
  await page.render("applications");
  assert.equal(page.count.textContent, "显示 1 / 3 条");
  page.change("q", "no match", "submit");
  assert.equal(page.empty.hidden, false);
  page.data.applications = [];
  await page.render("applications");
  assert.equal(page.count.textContent, "显示 0 / 0 条");
  assert.match(page.empty.innerHTML, /暂无应用/);
});

test("a late inventory response cannot replace a newer render", async () => {
  const page = inventoryPage();
  let resolveFirst;
  let calls = 0;
  page.context.fetch = async () => ({
    ok: true,
    json: () => ++calls === 1 ? new Promise((resolve) => { resolveFirst = resolve; }) : Promise.resolve(servers),
  });
  const first = page.render("servers");
  await Promise.resolve();
  await page.render("servers");
  resolveFirst([]);
  await first;
  assert.equal(page.count.textContent, "显示 4 / 4 条");
});
