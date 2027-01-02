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

function modalPage() {
  const modalContent = { replaceChildren() {}, querySelector() { return null; }, querySelectorAll() { return []; } };
  const indicator = { hidden: true };
  const modal = {
    open: true,
    indicator,
    handlers: {},
    classList: new Set(),
    addEventListener(name, handler) { this.handlers[name] = handler; },
    querySelector(selector) { return selector === "[data-modal-unsaved]" ? indicator : null; },
    close() { this.open = false; this.handlers.close?.(); },
  };
  modal.classList.contains = modal.classList.has;
  modal.classList.remove = modal.classList.delete;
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
  return { context, modal, discardDialog, indicator, discardButton, keepButton };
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

test("continue editing restores the previous field and selection", () => {
  const { context, modal, discardDialog, keepButton } = modalPage();
  const form = formWithName("Server");
  const field = {
    name: "notes", type: "textarea", value: "Original notes",
    selectionStart: 1, selectionEnd: 4, selectionDirection: "backward",
    matches: () => true,
    getClientRects: () => [{}],
    focus(options) { this.preventScroll = options.preventScroll; },
    setSelectionRange(...selection) { this.restoredSelection = selection; },
  };
  form.elements.push(field);
  form.contains = (control) => form.elements.includes(control);
  form.addEventListener = (name, handler) => { form[name] = handler; };
  context.bindModalForm(form);
  form.focusin({ target: field });
  field.value = "Edited notes";
  form.input();

  context.requestModalClose();
  assert.equal(discardDialog.open, true);
  keepButton.click();

  assert.equal(modal.open, true);
  assert.equal(discardDialog.open, false);
  assert.equal(field.value, "Edited notes");
  assert.equal(field.preventScroll, true);
  assert.deepEqual(field.restoredSelection, [1, 4, "backward"]);
});

test("an expanded dirty editor closes only through explicit dismissal controls", () => {
  const { context, modal, discardDialog, discardButton } = modalPage();
  const form = formWithName("Server");
  context.bindModalForm(form);
  form.elements[0].value = "Edited server";
  context.updateModalDirtyState();

  modal.classList.add("is-expanded");
  modal.handlers.click({ target: modal });
  assert.equal(modal.open, true);
  assert.equal(discardDialog.open, false);

  modal.handlers.cancel({ preventDefault() {} });
  assert.equal(discardDialog.open, true);
  context.keepEditing();

  modal.classList.remove("is-expanded");
  modal.handlers.click({ target: modal });
  assert.equal(discardDialog.open, true);
  discardButton.click();
  assert.equal(modal.open, false);
});

test("Enter preserves multiline input and IME while explicit shortcuts submit", () => {
  const { context } = modalPage();
  let submitted = 0;
  const form = { querySelector: () => ({ disabled: false }), requestSubmit: () => submitted++ };
  function key(tagName, options = {}) {
    const event = { key: "Enter", target: { tagName, closest: () => form }, prevented: false, preventDefault() { this.prevented = true; }, ...options };
    context.handleFormKeydown(event);
    return event;
  }
  assert.equal(key("TEXTAREA").prevented, false);
  assert.equal(key("INPUT").prevented, true);
  assert.equal(key("INPUT", { isComposing: true }).prevented, false);
  assert.equal(key("INPUT", { keyCode: 229 }).prevented, false);
  assert.equal(key("TEXTAREA", { ctrlKey: true }).prevented, true);
  assert.equal(key("TEXTAREA", { metaKey: true }).prevented, true);
  assert.equal(submitted, 2);
  form.querySelector = () => ({ disabled: true });
  key("TEXTAREA", { ctrlKey: true });
  assert.equal(submitted, 2);
});

test("environment and tag filters combine and search local reference paths", () => {
  const { context } = modalPage();
  const records = [
    { id: "a", name: "First", environment: "production", tags: ["finance", "ops"], references: [{ label: "Runbook", path: "./guides/service.txt" }] },
    { id: "b", name: "Second", environment: "staging", tags: ["finance"], references: [] },
  ];
  const options = context.defaultInventoryOptions("applications");
  options.environment = "production";
  options.tags = "finance";
  options.q = "guides";
  assert.equal(context.selectInventoryRecords("applications", records, options).map(record => record.id).join(), "a");
  options.tags = "fin";
  assert.equal(context.selectInventoryRecords("applications", records, options).length, 0);
  assert.equal(context.inventoryFilterChoices(records, "tags").map(([tag]) => tag).join(), "finance,ops");
});
