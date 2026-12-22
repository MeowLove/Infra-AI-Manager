const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

const source =
  "const localeCatalog = " + fs.readFileSync(path.join(__dirname, "../web/locales.json"), "utf8") + ";\n"
  + fs.readFileSync(path.join(__dirname, "../web/i18n.js"), "utf8")
  + "\n" + fs.readFileSync(path.join(__dirname, "../web/app.js"), "utf8")
  .replace('startApplication();', "")
  .replace('locale: "en",', 'locale: "zh-Hans",')
  .replace("checkWebView2StorageReminder();", "");

function modalPage() {
  const modalContent = { replaceChildren() {}, querySelector() { return null; }, querySelectorAll() { return []; } };
  const indicator = { hidden: true };
  const modal = {
    open: true,
    indicator,
    handlers: {},
    classList: { toggle() { return false; }, remove() {} },
    addEventListener(name, handler) { this.handlers[name] = handler; },
    querySelector(selector) { return selector === "[data-modal-unsaved]" ? indicator : null; },
    close() { this.open = false; this.handlers.close?.(); },
  };
  const keepButton = { addEventListener(name, handler) { this[name] = handler; }, focus() {} };
  const discardButton = { addEventListener(name, handler) { this[name] = handler; } };
  const discardDialog = {
    open: false,
    handlers: {},
    addEventListener(name, handler) { this.handlers[name] = handler; },
    querySelector(selector) {
      return selector === "[data-keep-editing]" ? keepButton : discardButton;
    },
    showModal() { this.open = true; },
    close() { this.open = false; },
  };
  const element = { addEventListener() {}, querySelectorAll() { return []; } };
  const context = vm.createContext({
    document: {
      activeElement: null,
      querySelector(selector) {
        return {
          "#view": element,
          "#modal": modal,
          "#modal-content": modalContent,
          "#discard-dialog": discardDialog,
          "#toast": element,
          "#primary-action": element,
        }[selector] || element;
      },
      querySelectorAll() { return []; },
    },
    Headers,
    FormData: class {},
    fetch: async () => ({ ok: true, status: 200, json: async () => ({}) }),
    window: { confirm: () => false },
  });
  vm.runInContext(source, context);
  return { context, modal, discardDialog, indicator, discardButton };
}

function formWithName(value) {
  return {
    elements: [
      { name: "name", type: "text", value },
      { name: "enabled", type: "checkbox", checked: true, value: "on" },
    ],
    addEventListener() {},
    querySelector() { return { focus() {} }; },
  };
}

test("clean forms close without confirmation", () => {
  const { context, modal, discardDialog } = modalPage();
  const form = formWithName("Server");
  const modalState = vm.runInContext("modalState", context);
  modalState.form = form;
  modalState.initialSnapshot = context.formSnapshot(form);
  modalState.isDirty = false;

  context.requestModalClose();

  assert.equal(modal.open, false);
  assert.equal(discardDialog.open, false);
});

test("dirty forms stay open until changes are explicitly discarded", () => {
  const { context, modal, discardDialog, indicator, discardButton } = modalPage();
  const form = formWithName("Server");
  const modalState = vm.runInContext("modalState", context);
  modalState.form = form;
  modalState.initialSnapshot = context.formSnapshot(form);
  form.elements[0].value = "Changed server";
  context.updateModalDirtyState();

  assert.equal(modalState.isDirty, true);
  assert.equal(indicator.hidden, false);
  context.requestModalClose();
  assert.equal(modal.open, true);
  assert.equal(discardDialog.open, true);

  discardButton.click();

  assert.equal(modal.open, false);
  assert.equal(discardDialog.open, false);
});
