const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

function runtime() {
  const source = fs.readFileSync(path.join(__dirname, "../web/i18n.js"), "utf8");
  const context = vm.createContext({ document: { cookie: "" } });
  vm.runInContext(`${source}\nconst state = { locale: "en" };\nglobalThis.i18nTest = {\n  catalog: localeCatalog,\n  document,\n  normalizeLocale,\n  translateMessage,\n  setLocale(locale) { state.locale = locale; },\n};`, context);
  return context.i18nTest;
}

test("all popup message resources have English and Russian translations", () => {
  const i18n = runtime();
  for (const key of ["编辑服务器", "保存服务器", "访问方式", "生成临时授权", "确认撤销", "预览结果", "确认导入", "放弃未保存的更改吗？已填写的内容将会丢失。"]) {
    assert.notEqual(i18n.catalog.en[key], "", key);
    assert.notEqual(i18n.catalog.ru[key], "", key);
  }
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
