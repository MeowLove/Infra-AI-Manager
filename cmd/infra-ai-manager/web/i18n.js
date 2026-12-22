"use strict";

const localeOptions = [
  { code: "en", label: "English", intl: "en-US" },
  { code: "zh-Hans", label: "中文", intl: "zh-CN" },
  { code: "ru", label: "Русский", intl: "ru-RU" },
];
function normalizeLocale(code) {
  return localeOptions.some(locale => locale.code === code) ? code : "en";
}

function intlLocale() {
  return localeOptions.find(locale => locale.code === state.locale)?.intl || "en-US";
}

function translateMessage(key, ...values) {
  const messages = localeCatalog[state.locale] || localeCatalog.en;
  const template = messages[key] ?? localeCatalog.en[key] ?? String(key ?? "");
  return template.replace(/\{(\d+)\}/g, (placeholder, index) => index < values.length ? String(values[index] ?? "") : placeholder);
}

function htmlMessage(key, ...values) {
  return escapeHTML(translateMessage(key, ...values));
}

function translateError(message) {
  const source = String(message ?? "");
  if (Object.hasOwn(localeCatalog.en, source)) return translateMessage(source);
  for (const key of Object.keys(localeCatalog.en).sort((left, right) => right.length - left.length)) {
    if (!key.includes("{0}")) continue;
    const indexes = [];
    const pattern = key.split(/(\{\d+\})/).map(part => {
      const placeholder = part.match(/^\{(\d+)\}$/);
      if (placeholder) {
        indexes.push(Number(placeholder[1]));
        return "([\\s\\S]*?)";
      }
      return part.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    }).join("");
    const match = source.match(new RegExp(`^${pattern}$`));
    if (match) {
      const values = [];
      indexes.forEach((index, position) => { values[index] = match[position + 1]; });
      return translateMessage(key, ...values);
    }
  }
  return source;
}

function localizeStaticUI() {
  document.documentElement?.setAttribute("lang", state.locale);
  document.querySelectorAll("[data-i18n]").forEach(element => {
    element.textContent = translateMessage(element.dataset.i18n);
  });
  for (const attribute of ["aria-label", "title", "placeholder"]) {
    document.querySelectorAll(`[data-i18n-${attribute}]`).forEach(element => {
      element.setAttribute(attribute, translateMessage(element.getAttribute(`data-i18n-${attribute}`)));
    });
  }
}

function setupLocaleSelector() {
  const selector = document.querySelector("#language-selector");
  if (!selector || typeof document.createElement !== "function") return;
  selector.replaceChildren(...localeOptions.map(locale => {
    const option = document.createElement("option");
    option.value = locale.code;
    option.textContent = locale.label;
    return option;
  }));
  selector.value = state.locale;
  selector.addEventListener("change", async () => {
    if (!localeOptions.some(locale => locale.code === selector.value)) return;
    const previous = state.locale;
    selector.disabled = true;
    try {
      const settings = await request("/api/settings", { method: "PUT", body: JSON.stringify({ language: selector.value }) });
      state.locale = normalizeLocale(settings.language);
    } catch (error) {
      selector.value = previous;
      notify(error.message, true);
      return;
    } finally { selector.disabled = false; }
    inventoryCollator = new Intl.Collator(intlLocale(), { numeric: true, sensitivity: "base" });
    localizeStaticUI();
    setSection(state.section);
    await refreshSummary();
  });
}

function localizeValidation(control) {
  if (!control.validity || typeof control.setCustomValidity !== "function") return;
  control.setCustomValidity("");
  if (control.validity.valid) return;
  const message = control.validity.valueMissing ? translateMessage("Complete this required field.")
    : control.type === "number" && control.min && control.max
      ? translateMessage("Enter an integer from {0} to {1}.", control.min, control.max)
      : translateMessage("Enter a valid value.");
  control.setCustomValidity(message);
}
