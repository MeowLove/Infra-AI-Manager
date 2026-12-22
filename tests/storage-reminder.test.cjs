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

function reminderPage(reminderDue) {
  const actions = {};
  const reminder = {
    hidden: true,
    innerHTML: "",
    querySelector(selector) {
      return { addEventListener(event, handler) { actions[selector] = handler; } };
    },
  };
  const element = { addEventListener() {} };
  const requests = [];
  const warnings = [];
  const context = vm.createContext({
    document: { querySelector(selector) { return selector === "#storage-reminder" ? reminder : element; }, querySelectorAll() { return []; } },
    Headers,
    FormData: class {},
    fetch: async (url, options) => {
      requests.push({ url, options });
      if (reminderDue instanceof Error) throw reminderDue;
      return { ok: true, json: async () => ({ reminder_due: reminderDue, bytes: 501 * 1024 * 1024 }) };
    },
    console: { warn(...args) { warnings.push(args); } },
    selectedSection: "",
  });
  vm.runInContext(source, context);
  vm.runInContext("setSection = (section) => { selectedSection = section; };", context);
  return { context, reminder, actions, requests, warnings };
}

test("a due reminder is non-blocking and can be dismissed", async () => {
  const { context, reminder, actions, requests } = reminderPage(true);
  await context.checkWebView2StorageReminder();
  assert.equal(reminder.hidden, false);
  assert.match(reminder.innerHTML, /501\.0 MiB/);
  assert.match(reminder.innerHTML, /30 天/);
  assert.equal(requests[0].url, "/api/webview2/storage-reminder");
  assert.equal(requests[0].options.method, "POST");
  actions["[data-dismiss-storage]"]();
  assert.equal(reminder.hidden, true);
});

test("reminder links to storage guidance", async () => {
  const { context, reminder, actions } = reminderPage(true);
  await context.checkWebView2StorageReminder();
  actions["[data-storage-details]"]();
  assert.equal(context.selectedSection, "backups");
  assert.equal(reminder.hidden, true);
});

test("a suppressed reminder stays hidden", async () => {
  const { context, reminder } = reminderPage(false);
  await context.checkWebView2StorageReminder();
  assert.equal(reminder.hidden, true);
  assert.equal(reminder.innerHTML, "");
});

test("storage inspection failure is contained", async () => {
  const { context, reminder, warnings } = reminderPage(new Error("Storage unavailable"));
  await context.checkWebView2StorageReminder();
  assert.equal(reminder.hidden, true);
  assert.equal(warnings.length, 1);
});
