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

function runtime() {
  const elements = new Map();
  const placeholder = { addEventListener() {}, querySelectorAll() { return []; } };
  const options = [];
  const context = vm.createContext({
    document: {
      querySelector(selector) {
        if (!elements.has(selector)) elements.set(selector, { ...placeholder });
        return elements.get(selector);
      },
      querySelectorAll(selector) { return selector === ".authorization-option" ? options : []; },
    },
  });
  vm.runInContext(source, context);
  const server = { id: "srv-test", name_en: "compute", name_zh: "计算", purpose: "量化业务", public_ipv4: "192.0.2.10", private_ip: "10.0.0.8", public_ipv6: "2001:db8::8", provider: "Example Cloud" };
  const application = { id: "app-test", name: "策略平台", purpose: "业务分析", server_id: server.id };
  return { context, elements, options, server, application };
}

test("authorization search covers inventory fields and linked application metadata", () => {
  const { context, server, application } = runtime();
  const values = context.authorizationSearchValues(server, "server_ids", [application]);
  for (const query of ["量化", "10.0.0.8", "2001:db8::8", "策略平台", "example CLOUD", "compute 分析"]) {
    assert.equal(context.authorizationMatches(values, context.searchTerms(query)), true, query);
  }
  assert.equal(context.authorizationMatches(values, context.searchTerms("compute missing")), false);
  assert.match(context.authorizationOption(application, "application_ids"), /策略平台/);
  assert.match(context.authorizationOption(server, "server_ids"), /量化业务/);
  assert.equal(context.authorizationMatches(values, context.searchTerms("unsearchable-password")), false);
});

test("GUI and authorization search share the Go matching contract", () => {
  const { context } = runtime();
  const cases = JSON.parse(fs.readFileSync(path.join(__dirname, "search-cases.json"), "utf8"));
  for (const check of cases) {
    const values = check.values.map(value => ["Test field", value]);
    assert.equal(context.authorizationMatches(values, context.searchTerms(check.query)), check.match, check.name);
  }
  const application = { id: "fuzzy-app", name: "Finance service", environment: "Production", tags: ["Finance"] };
  const options = context.defaultInventoryOptions("applications");
  options.q = "FIN prodution";
  options.environment = "PRODUCTION";
  options.tags = "finance";
  assert.equal(context.selectInventoryRecords("applications", [application], options).length, 1);
  assert.match(context.inventoryMatchHint("applications", application, context.searchTerms(options.q), [application.name]), /环境/);
  const linkedValues = context.authorizationSearchValues({ id: "linked-server" }, "server_ids", [{ ...application, server_id: "linked-server" }]);
  assert.equal(context.authorizationMatches(linkedValues, context.searchTerms("FIN prodution")), true);
});

test("authorization filtering preserves checked hidden items and reports counts and reasons", () => {
  const { context, elements, options, server, application } = runtime();
  const entries = [{ resource: server, name: "server_ids", values: context.authorizationSearchValues(server, "server_ids", [application]) }];
  const hidden = { id: "other", name_en: "unrelated" };
  entries.push({ resource: hidden, name: "server_ids", values: context.authorizationSearchValues(hidden, "server_ids", []) });
  context.entries = entries;
  vm.runInContext("state.authorizationResources = entries;", context);
  for (const entry of entries) {
    const checkbox = { name: "server_ids", value: entry.resource.id, checked: true };
    const hint = {};
    options.push({ hidden: false, checkbox, hint, querySelector(selector) { return selector === "input" ? checkbox : hint; } });
  }
  context.filterAuthorizationOptions({ target: { value: "策略平台" } });
  assert.equal(options[0].hidden, false);
  assert.match(options[0].hint.textContent, /关联应用/);
  assert.equal(options[1].hidden, true);
  assert.equal(options[1].checkbox.checked, true);
  assert.equal(elements.get("#authorization-server-count").textContent, "显示 1 / 2 条");
  context.filterAuthorizationOptions({ target: { value: "" } });
  assert.equal(options.every(option => !option.hidden), true);
  assert.equal(elements.get("#authorization-server-count").textContent, "显示 2 / 2 条");
});
