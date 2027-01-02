"use strict";

const state = {
  section: "servers",
  locale: "en",
  summary: null,
  pendingImportToken: "",
  authorizationPending: false,
  authorizationTimer: null,
  authorizationCountdownTimer: null,
  listOptions: {},
  views: { servers: "list", applications: "list", ai_authorization: "cards" },
  inventoryRequest: 0,
  authorizationResources: [],
  workspaceRevision: "",
  editorPending: false,
  releasingWriter: Promise.resolve(),
};

const modalState = {
  form: null,
  initialSnapshot: "",
  isDirty: false,
  lastEditingControl: null,
  opener: null,
  writer: null,
};

const view = document.querySelector("#view");
const modal = document.querySelector("#modal");
const modalContent = document.querySelector("#modal-content");
const discardDialog = document.querySelector("#discard-dialog");
const toast = document.querySelector("#toast");

function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>"']/g, (character) => ({
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    '"': "&quot;",
    "'": "&#39;",
  })[character]);
}

function formatDate(value) {
  if (!value) return "—";
  const date = new Date(value);
  return Number.isNaN(date.valueOf()) ? value : date.toLocaleString(intlLocale(), { hour12: false });
}

function formatBytes(value) {
  if (value < 1024) return `${value} B`;
  if (value < 1024 * 1024) return `${(value / 1024).toFixed(1)} KB`;
  return `${(value / (1024 * 1024)).toFixed(1)} MB`;
}

async function request(path, options = {}) {
  const headers = new Headers(options.headers || {});
  if (state.workspaceRevision) headers.set("X-Workspace-Revision", state.workspaceRevision);
  if (options.body && !(options.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }
  const response = await fetch(path, { ...options, headers });
  const revision = response.headers?.get("X-Workspace-Revision");
  if (revision && !state.workspaceRevision) state.workspaceRevision = revision;
  if (response.status === 204) return null;
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    const error = new Error(translateError(payload.error || translateMessage("Request failed ({0})", response.status)));
    error.status = response.status;
    throw error;
  }
  return payload;
}

function notify(message, isError = false, duration = 3600) {
  toast.textContent = isError ? translateError(message) : translateMessage(message);
  toast.classList.toggle("is-error", isError);
  toast.classList.add("is-visible");
  window.clearTimeout(notify.timer);
  notify.timer = window.setTimeout(() => toast.classList.remove("is-visible"), duration);
}

async function refreshSummary() {
  try {
    const summary = await request("/api/summary");
    if (summary.language && state.locale !== summary.language) {
      state.locale = normalizeLocale(summary.language);
      document.querySelector("#language-selector").value = state.locale;
      inventoryCollator = new Intl.Collator(intlLocale(), { numeric: true, sensitivity: "base" });
      localizeStaticUI();
    }
    state.summary = summary;
    Object.assign(state.views, summary.views || {});
    if (summary.workspace) {
      const workspace = summary.workspace;
      const name = workspaceDisplayName(workspace);
      document.querySelector("#workspace-name").textContent = name;
      document.querySelector("#workspace-context-name").textContent = name;
      const description = document.querySelector("#workspace-context-description");
      description.textContent = workspace.description || "";
      description.hidden = !workspace.description;
      document.querySelector("#workspace-switcher").title = [workspace.description, workspace.data_dir].filter(Boolean).join("\n");
      document.querySelector("#workspace-context").title = [name, workspace.description, workspace.data_dir].filter(Boolean).join("\n");
      document.title = ["Infra AI Manager", name, workspace.description].filter(Boolean).join(" · ");
    }
    document.querySelector("#app-version").textContent = summary.version || "";
    document.querySelector("#server-count").textContent = summary.servers;
    document.querySelector("#application-count").textContent = summary.applications;
    document.querySelector("#backup-summary").textContent = summary.latest_backup
      ? `${formatDate(summary.latest_backup.created_at)} · ${formatBytes(summary.latest_backup.size)}`
      : translateMessage("No backups yet");
    document.querySelector("#connection-state").textContent = translateMessage("Local service connected");
    document.querySelector("#connection-dot").classList.add("is-online");
  } catch (error) {
    document.querySelector("#connection-state").textContent = translateMessage("Connection failed");
    document.querySelector("#connection-dot").classList.remove("is-online");
    notify(error.message, true);
  }
}

function setSection(section) {
  if (state.authorizationTimer) {
    window.clearTimeout(state.authorizationTimer);
    state.authorizationTimer = null;
  }
  if (state.authorizationCountdownTimer) {
    window.clearInterval(state.authorizationCountdownTimer);
    state.authorizationCountdownTimer = null;
  }
  state.section = section;
  view.innerHTML = "";
  document.querySelectorAll(".nav-item").forEach((button) => {
    button.classList.toggle("is-active", button.dataset.section === section);
    button.ariaCurrent = button.dataset.section === section ? "page" : "false";
  });
  const titles = {
    servers: [translateMessage("Servers"), translateMessage("Add server")],
    applications: [translateMessage("Applications"), translateMessage("Add application")],
    "ai-authorization": [translateMessage("AI authorization"), translateMessage("Generate code")],
    backups: [translateMessage("Backup / restore"), translateMessage("Back up now")],
    workspaces: [translateMessage("Workspaces"), ""],
  };
  document.querySelector("#page-title").textContent = titles[section][0];
  const primaryAction = document.querySelector("#primary-action");
  primaryAction.textContent = titles[section][1];
  primaryAction.hidden = section === "ai-authorization" || section === "workspaces";
  document.querySelector("#summary-strip").hidden = section === "ai-authorization" || section === "workspaces";
  const descriptions = {
    servers: translateMessage("Manage servers, access methods, and deployment information."),
    applications: translateMessage("Organize application access and deployment information with infrastructure links."),
    "ai-authorization": translateMessage("Select resources to grant the current agent temporary credential access."),
    backups: translateMessage("Save inventory snapshots and manage recovery and local storage."),
    workspaces: translateMessage("Register independent inventory directories, open workspaces and configure MCP."),
  };
  document.querySelector("#page-description").textContent = descriptions[section];
  renderSection();
}

async function checkWebView2StorageReminder() {
  try {
    const storage = await request("/api/webview2/storage-reminder", { method: "POST" });
    if (!storage.reminder_due) return;
    const reminder = document.querySelector("#storage-reminder");
    reminder.innerHTML = `<p>${translateMessage("WebView2 storage uses {0} MiB, exceeds 500 MiB, and should be reviewed and cleaned when needed. The same reminder appears at most every 30 days.").replace("{0}", (storage.bytes / (1024 * 1024)).toFixed(1))}</p>
      <div class="storage-reminder-actions"><button class="button button-secondary" type="button" data-storage-details>${translateMessage("View storage and cleanup guidance")}</button><button class="text-button" type="button" data-dismiss-storage>${translateMessage("Dismiss for now")}</button></div>`;
    reminder.hidden = false;
    reminder.querySelector("[data-storage-details]").addEventListener("click", () => {
      setSection("backups");
      reminder.hidden = true;
    });
    reminder.querySelector("[data-dismiss-storage]").addEventListener("click", () => { reminder.hidden = true; });
  } catch (error) {
    console.warn(translateMessage("WebView2 storage reminder check failed"), error.message);
  }
}

async function renderSection() {
  try {
    if (state.section === "workspaces") await renderWorkspaces();
    if (state.section === "servers") await renderServers();
    if (state.section === "applications") await renderApplications();
    if (state.section === "ai-authorization") await renderAIAuthorization();
    if (state.section === "backups") await renderBackups();
  } catch (error) {
    view.innerHTML = `<div class="empty-state"><strong>${htmlMessage("Read failed")}</strong><p>${escapeHTML(error.message)}</p></div>`;
  }
}

const inventoryListConfig = {
  servers: {
    filters: [["status", "Status"], ["environment", "Environment"], ["tags", "Tags"], ["type", "Type"], ["provider", "Provider"], ["region", "Region / facility"], ["rack_position", "Rack position"]],
    sorts: [["name_en", "English name"], ["name_zh", "Chinese name"], ["status", "Status"], ["type", "Type"], ["provider", "Provider"], ["region", "Region / facility"], ["rack_position", "Rack position"], ["operating_system", "Operating system"], ["updated_at", "Last updated"]],
    searchFields: { name_en: "English name", name_zh: "Chinese name", id: "ID", purpose: "Purpose", provider: "Provider", region: "Region / facility", rack_position: "Rack position", serial_number: "Serial number", mac_address: "MAC address", purchase_warranty_info: "Purchase and warranty", public_ipv4: "Public IPv4", public_ipv6: "Public IPv6", private_ip: "Private IP", status: "Status", type: "Type", operating_system: "System", os_version: "System version", owner: "Owner" },
    placeholder: "Name, IP, serial number, MAC, location, or purpose",
    emptyTitle: "No servers",
    emptyHint: "Import an existing Excel inventory or add the first server.",
  },
  applications: {
    filters: [["status", "Status"], ["environment", "Environment"], ["tags", "Tags"], ["server_id", "Server"], ["deployment_mode", "Deployment mode"]],
    sorts: [["name", "Application name"], ["status", "Status"], ["server_name_en", "Server English name"], ["server_name_zh", "Server Chinese name"], ["deployment_mode", "Deployment mode"], ["updated_at", "Last updated"]],
    searchFields: { name: "Application name", id: "ID", purpose: "Purpose", url: "Access address", port: "Port", server_id: "Server ID", server_name_en: "Server English name", server_name_zh: "Server Chinese name", status: "Status", deployment_mode: "Deployment mode", platform: "Platform / image version" },
    placeholder: "Name, purpose, address, port, or server",
    emptyTitle: "No applications",
    emptyHint: "Add an application and link it to a server.",
  },
};

let inventoryCollator = new Intl.Collator(intlLocale(), { numeric: true, sensitivity: "base" });

function defaultInventoryOptions(section) {
  return {
    q: "",
    sort: inventoryListConfig[section].sorts[0][0],
    direction: "asc",
    ...Object.fromEntries(inventoryListConfig[section].filters.map(([field]) => [field, null])),
  };
}

function inventoryFilterChoices(records, field) {
  if (field === "tags") {
    return [...new Set(records.flatMap(record => record.tags?.length ? record.tags : [""]))]
      .sort(inventoryCollator.compare).map(tag => [tag, tag || translateMessage("Not specified")]);
  }
  const choices = new Map();
  for (const record of records) {
    const value = String(record[field] ?? "");
    const label = field === "server_id"
      ? (value ? `${record.server_name_en} / ${record.server_name_zh} (${value})` : translateMessage("No linked server"))
      : (value ? inventoryValueLabel(field, value) : translateMessage("Not specified"));
    choices.set(value, label);
  }
  return [...choices].sort(([left, leftLabel], [right, rightLabel]) => {
    if (!left || !right) return Boolean(right) - Boolean(left);
    return inventoryCollator.compare(leftLabel, rightLabel);
  });
}

function inventorySortHeader(section, field, label, sortLabel = label) {
  sortLabel = translateMessage(sortLabel);
  const options = state.listOptions[section] ||= defaultInventoryOptions(section);
  const active = options.sort === field;
  const directionLabel = options.direction === "desc" ? translateMessage("Descending") : translateMessage("Ascending");
  const indicator = active ? (options.direction === "desc" ? "↓" : "↑") : "↕";
  return `<th aria-sort="${active ? (options.direction === "desc" ? "descending" : "ascending") : "none"}"><button class="inventory-sort-header" type="button" data-sort-field="${field}" data-sort-label="${htmlMessage("By {0}", sortLabel)}" aria-label="${htmlMessage("Sort by {0}{1}", sortLabel, active ? translateMessage(", currently {0}", directionLabel) : "")}"><span>${htmlMessage(label)}</span><span class="sort-indicator" data-sort-indicator aria-hidden="true">${indicator}</span></button></th>`;
}

function renderInventoryControls(section, records) {
  const config = inventoryListConfig[section];
  const options = state.listOptions[section] ||= defaultInventoryOptions(section);
  const filters = config.filters.map(([field, label]) => {
    const choices = inventoryFilterChoices(records, field);
    // Retain an active filter after its last matching record is edited or deleted.
    if (options[field] !== null && !choices.some(([value]) => value === options[field])) {
      choices.push([options[field], options[field] || (field === "server_id" ? translateMessage("No linked server") : translateMessage("Not specified"))]);
    }
    return `<label class="filter-field"><span>${htmlMessage(label)}</span><select name="${field}">
      <option value="">${htmlMessage("All")}</option>${choices.map(([value, text]) => `<option value="${escapeHTML(JSON.stringify(value))}"${options[field] === value ? " selected" : ""}>${escapeHTML(text)}</option>`).join("")}
    </select></label>`;
  }).join("");
  const activeFilterCount = config.filters.filter(([field]) => options[field] !== null).length;
  const hasActiveOptions = Boolean(options.q || activeFilterCount || options.sort !== config.sorts[0][0] || options.direction !== "asc");
  return `<form class="filter-bar inventory-controls" id="inventory-filter" aria-label="${htmlMessage("{0} filters and sorting", section === "servers" ? translateMessage("Servers") : translateMessage("Applications"))}">
    <div class="inventory-toolbar">
      <label class="search-field"><span>${htmlMessage("Search")}</span><input name="q" type="search" value="${escapeHTML(options.q)}" placeholder="${htmlMessage(config.placeholder)}" autocomplete="off"></label>
      <button class="button button-secondary inventory-filter-toggle" type="button" data-toggle-filters aria-expanded="false" aria-controls="inventory-filters"><span>${htmlMessage("Filter")}</span><span class="filter-count" data-inventory-filter-count${activeFilterCount ? "" : " hidden"}>${activeFilterCount || ""}</span></button>
      <label class="filter-field inventory-sort-field"><span>${htmlMessage("Sort")}</span><select name="sort">${config.sorts.map(([field, label]) => `<option value="${field}"${options.sort === field ? " selected" : ""}>${htmlMessage(label)}</option>`).join("")}</select></label>
      <input type="hidden" name="direction" value="${options.direction}">
      <button class="button button-secondary inventory-sort-direction" type="button" data-toggle-direction aria-label="${htmlMessage("Switch to {0}", options.direction === "desc" ? translateMessage("Ascending") : translateMessage("Descending"))}" title="${htmlMessage("Currently {0}", options.direction === "desc" ? translateMessage("Descending") : translateMessage("Ascending"))}">${options.direction === "desc" ? "↓" : "↑"}</button>
      <output id="inventory-count" role="status" aria-live="polite" aria-atomic="true"></output>
    </div>
    <div class="inventory-filter-panel" id="inventory-filters" data-inventory-filter-panel hidden>
      <div class="inventory-filters">${filters}</div>
    </div>
    <div class="inventory-active-filters" data-inventory-chips${hasActiveOptions ? "" : " hidden"}></div>
  </form>`;
}

function inventoryHasActiveOptions(section, options) {
  const config = inventoryListConfig[section];
  return Boolean(options.q || config.filters.some(([field]) => options[field] !== null) || options.sort !== config.sorts[0][0] || options.direction !== "asc");
}

function renderInventoryActiveFilters(section, records, options) {
  const config = inventoryListConfig[section];
  const chips = config.filters.filter(([field]) => options[field] !== null).map(([field, label]) => {
    const choice = inventoryFilterChoices(records, field).find(([value]) => value === options[field]);
    const value = choice?.[1] || options[field];
    return `<button class="filter-chip" type="button" data-remove-filter="${field}" aria-label="${htmlMessage("Remove {0} filter: {1}", translateMessage(label), value)}"><span>${htmlMessage(label)}: ${escapeHTML(value)}</span><span aria-hidden="true">×</span></button>`;
  });
  if (!inventoryHasActiveOptions(section, options)) return "";
  return `${chips.join("")}<button class="clear-inventory-filters" type="reset">${htmlMessage("Clear all")}</button>`;
}

function selectInventoryRecords(section, records, options) {
  const config = inventoryListConfig[section];
  const terms = searchTerms(options.q);
  const selected = records.filter((record) => {
    if (!config.filters.every(([field]) => {
      if (options[field] === null) return true;
      if (field === "tags") return (record.tags?.length ? record.tags : [""])
        .some(tag => tag.toLowerCase() === options[field].toLowerCase());
      if (field === "environment") return String(record[field] ?? "").toLowerCase() === options[field].toLowerCase();
      return String(record[field] ?? "") === options[field];
    })) return false;
    if (!terms.length) return true;
    const values = inventorySearchValues(section, record);
    return terms.every((term) => values.some(([, value]) => searchTermMatches(value, term)));
  });
  const direction = options.direction === "desc" ? -1 : 1;
  return selected.sort((left, right) => {
    const leftValue = String(left[options.sort] ?? "").trim();
    const rightValue = String(right[options.sort] ?? "").trim();
    // Missing values stay at the end in either direction.
    if (!leftValue || !rightValue) return Boolean(rightValue) - Boolean(leftValue) || inventoryCollator.compare(left.id, right.id);
    const comparison = options.sort === "updated_at"
      ? Date.parse(leftValue) - Date.parse(rightValue)
      : inventoryCollator.compare(leftValue, rightValue);
    return comparison * direction || inventoryCollator.compare(left.id, right.id);
  });
}

function searchTerms(query) {
  return [...new Set(query.trim().toLowerCase().split(/\p{White_Space}+/u).filter(Boolean))];
}

function searchTermMatches(value, term) {
  const normalized = String(value ?? "").toLowerCase();
  if (normalized.includes(term)) return true;
  const query = Array.from(term);
  if (query.length < 4 || query.length > 128 || !/^[\p{L}\p{Nd}]+$/u.test(term)) return false;
  const words = normalized.match(/[\p{L}\p{Nd}]+/gu) || [];
  return words.some((word) => {
    const characters = Array.from(word);
    if (characters.length > 256 || query.length > characters.length + 1) return false;
    let previousPrevious = Array(query.length + 1).fill(0);
    let previous = Array.from({ length: query.length + 1 }, (_, index) => index);
    let current = Array(query.length + 1).fill(0);
    for (let valueIndex = 0; valueIndex < characters.length; valueIndex++) {
      current[0] = 0;
      for (let queryIndex = 1; queryIndex <= query.length; queryIndex++) {
        const cost = query[queryIndex - 1] === characters[valueIndex] ? 0 : 1;
        current[queryIndex] = Math.min(
          previous[queryIndex] + 1,
          current[queryIndex - 1] + 1,
          previous[queryIndex - 1] + cost,
        );
        if (valueIndex > 0 && queryIndex > 1
          && characters[valueIndex] === query[queryIndex - 2]
          && characters[valueIndex - 1] === query[queryIndex - 1]) {
          current[queryIndex] = Math.min(current[queryIndex], previousPrevious[queryIndex - 2] + 1);
        }
      }
      if (current[query.length] <= 1) return true;
      [previousPrevious, previous, current] = [previous, current, previousPrevious];
    }
    return false;
  });
}

function inventorySearchValues(section, record) {
  const values = Object.entries(inventoryListConfig[section].searchFields).map(([field, label]) => [label, String(record[field] ?? "")]);
  values.push([translateMessage("Environment"), record.environment || ""], [translateMessage("Tags"), (record.tags || []).join(" ")]);
  values.push([translateMessage("Local references"), (record.references || []).map(reference => `${reference.label} ${reference.path}`).join(" ")]);
  if (section === "servers") {
    for (const method of record.access_methods || []) {
      values.push([translateMessage("Access method"), [method.protocol, method.auth_mode, method.host, method.port].join(" ")]);
    }
  }
  return values;
}

function inventoryHighlight(value, terms) {
  const text = String(value ?? "");
  if (!terms.length) return escapeHTML(text);
  const literalTerms = [...terms].sort((left, right) => right.length - left.length)
    .map((term) => term.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));
  const matches = new RegExp(literalTerms.join("|"), "gi");
  let result = "";
  let offset = 0;
  for (const match of text.matchAll(matches)) {
    result += `${escapeHTML(text.slice(offset, match.index))}<mark>${escapeHTML(match[0])}</mark>`;
    offset = match.index + match[0].length;
  }
  return result + escapeHTML(text.slice(offset));
}

function inventoryMatchHint(section, record, terms, displayed) {
  const hiddenTerms = terms.filter((term) => !displayed.some((value) => String(value ?? "").toLowerCase().includes(term)));
  if (!hiddenTerms.length) return "";
  const labels = new Set(inventorySearchValues(section, record)
    .filter(([, value]) => hiddenTerms.some((term) => searchTermMatches(value, term))).map(([label]) => label));
  return labels.size ? `<small class="inventory-match">${htmlMessage("Matching fields: {0}", [...labels].map(label => translateMessage(label)).join(", "))}</small>` : "";
}

function bindInventoryControls(section, records, rowRenderer) {
  const form = view.querySelector("#inventory-filter");
  const table = view.querySelector(".table-frame");
  const options = state.listOptions[section];
  const config = inventoryListConfig[section];
  const update = () => {
    const values = new FormData(form);
    options.q = values.get("q");
    options.sort = values.get("sort");
    options.direction = values.get("direction");
    for (const [field] of config.filters) {
      options[field] = values.get(field) === "" ? null : JSON.parse(values.get(field));
    }
    const selected = selectInventoryRecords(section, records, options);
    const terms = searchTerms(options.q);
    view.querySelector("[data-inventory-rows]").innerHTML = selected.map((record) => rowRenderer(record, terms)).join("");
    const empty = view.querySelector("[data-inventory-empty]");
    empty.hidden = selected.length > 0;
    empty.innerHTML = records.length
      ? `<strong>${htmlMessage("No matches")}</strong><p>${htmlMessage("Adjust the search or filters, or clear all.")}</p>`
      : `<strong>${htmlMessage(config.emptyTitle)}</strong><p>${htmlMessage(config.emptyHint)}</p>`;
    view.querySelector("#inventory-count").textContent = translateMessage("Showing {0} / {1}", selected.length, records.length);
    const filterCount = config.filters.filter(([field]) => options[field] !== null).length;
    const filterCountElement = form.querySelector("[data-inventory-filter-count]");
    filterCountElement.textContent = filterCount || "";
    filterCountElement.hidden = filterCount === 0;
    const chips = form.querySelector("[data-inventory-chips]");
    chips.innerHTML = renderInventoryActiveFilters(section, records, options);
    chips.hidden = !chips.innerHTML;
    const directionButton = form.querySelector("[data-toggle-direction]");
    const directionLabel = options.direction === "desc" ? translateMessage("Descending") : translateMessage("Ascending");
    directionButton.textContent = options.direction === "desc" ? "↓" : "↑";
    directionButton.setAttribute("aria-label", translateMessage("Switch to {0}", options.direction === "desc" ? translateMessage("Ascending") : translateMessage("Descending")));
    directionButton.title = translateMessage("Currently {0}", directionLabel);
    table.querySelectorAll("[data-sort-field]").forEach((button) => {
      const active = button.dataset.sortField === options.sort;
      const header = button.closest("th");
      const indicator = button.querySelector("[data-sort-indicator]");
      header.setAttribute("aria-sort", active ? (options.direction === "desc" ? "descending" : "ascending") : "none");
      indicator.textContent = active ? (options.direction === "desc" ? "↓" : "↑") : "↕";
      button.setAttribute("aria-label", translateMessage("Sort {0}{1}", button.dataset.sortLabel, active ? translateMessage(", currently {0}", directionLabel) : ""));
    });
    if (section === "applications") bindApplicationActions();
  };
  form.addEventListener("input", (event) => {
    if (event.target.name === "q" && !event.isComposing) update();
  });
  form.addEventListener("compositionend", update);
  form.addEventListener("change", (event) => {
    if (event.target.name === "sort") {
      form.elements.namedItem("direction").value = form.elements.namedItem("sort").value === "updated_at" ? "desc" : "asc";
    }
    update();
  });
  form.addEventListener("submit", (event) => { event.preventDefault(); update(); });
  form.addEventListener("click", (event) => {
    const toggleFilters = event.target.closest("[data-toggle-filters]");
    if (toggleFilters) {
      const panel = form.querySelector("[data-inventory-filter-panel]");
      panel.hidden = !panel.hidden;
      toggleFilters.setAttribute("aria-expanded", String(!panel.hidden));
      return;
    }
    const removeFilter = event.target.closest("[data-remove-filter]");
    if (removeFilter) {
      const field = removeFilter.dataset.removeFilter;
      options[field] = null;
      form.elements.namedItem(field).value = "";
      update();
      return;
    }
    const toggleDirection = event.target.closest("[data-toggle-direction]");
    if (toggleDirection) {
      options.direction = options.direction === "desc" ? "asc" : "desc";
      form.elements.namedItem("direction").value = options.direction;
      update();
    }
  });
  table.addEventListener("click", (event) => {
    const sortButton = event.target.closest("[data-sort-field]");
    if (!sortButton) return;
    const field = sortButton.dataset.sortField;
    if (!config.sorts.some(([candidate]) => candidate === field)) return;
    options.direction = options.sort === field && options.direction === "asc" ? "desc" : "asc";
    options.sort = field;
    form.elements.namedItem("sort").value = field;
    form.elements.namedItem("direction").value = options.direction;
    update();
  });
  form.addEventListener("reset", (event) => {
    event.preventDefault();
    Object.assign(options, defaultInventoryOptions(section));
    for (const [name, value] of Object.entries(options)) {
      form.elements.namedItem(name).value = config.filters.some(([field]) => field === name)
        ? "" : value;
    }
    form.querySelector("[data-inventory-filter-panel]").hidden = true;
    form.querySelector("[data-toggle-filters]").setAttribute("aria-expanded", "false");
    update();
  });
  update();
}

function renderViewSwitcher(section) {
  return `<div class="view-switcher" role="group" aria-label="${htmlMessage("Display mode")}">
    ${["list", "cards"].map(mode => `<button class="button button-secondary" type="button" data-display-mode="${mode}" aria-pressed="${state.views[section] === mode}"><svg class="icon" aria-hidden="true"><use href="#icon-${mode === "list" ? "list" : "app"}"/></svg>${htmlMessage(mode === "list" ? "List view" : "Card view")}</button>`).join("")}
  </div>`;
}

function bindViewSwitcher(section, container) {
  const buttons = view.querySelectorAll("[data-display-mode]");
  buttons.forEach(button => button.addEventListener("click", async () => {
    const mode = button.dataset.displayMode;
    buttons.forEach(control => { control.disabled = true; });
    try {
      await request("/api/settings", { method: "PUT", body: JSON.stringify({ views: { [section]: mode } }) });
      state.views[section] = mode;
      container.dataset.display = mode;
      buttons.forEach(control => control.setAttribute("aria-pressed", String(control.dataset.displayMode === mode)));
    } catch (error) {
      notify(error.message, true);
    } finally {
      buttons.forEach(control => { control.disabled = false; });
    }
  }));
}

async function renderServers() {
  const requestID = ++state.inventoryRequest;
  const [records, applications] = await Promise.all([request("/api/servers"), request("/api/applications")]);
  const applicationCounts = new Map();
  for (const application of applications) {
    if (application.server_id) applicationCounts.set(application.server_id, (applicationCounts.get(application.server_id) || 0) + 1);
  }
  for (const server of records) server.application_count = applicationCounts.get(server.id) || 0;
  if (state.section !== "servers" || requestID !== state.inventoryRequest) return;
  view.innerHTML = `
    <div class="view-heading">
      <div><h2>${htmlMessage("Server inventory")}</h2><p>${htmlMessage("Type to search, combine filters, and change sorting.")}</p></div>${renderViewSwitcher("servers")}
    </div>
    ${renderInventoryControls("servers", records)}
    <div class="table-frame inventory-display" data-display="${state.views.servers}">
      <table>
        <thead><tr>${inventorySortHeader("servers", "name_en", translateMessage("Servers"), translateMessage("Server English name"))}${inventorySortHeader("servers", "status", translateMessage("Status"))}<th>${htmlMessage("Primary connection")}</th><th>${htmlMessage("IP address")}</th><th>${htmlMessage("Purpose")}</th>${inventorySortHeader("servers", "type", translateMessage("Type"))}${inventorySortHeader("servers", "operating_system", translateMessage("System"))}<th><span class="sr-only">${htmlMessage("Actions")}</span></th></tr></thead>
        <tbody id="server-rows" data-inventory-rows></tbody>
      </table>
      <div class="empty-state" data-inventory-empty hidden></div>
    </div>`;
  bindInventoryControls("servers", records, serverRow);
  bindViewSwitcher("servers", view.querySelector(".inventory-display"));
  if (!view.dataset.serverActionsBound) {
    view.dataset.serverActionsBound = "true";
    view.addEventListener("click", (event) => {
      const editButton = event.target.closest("[data-edit-server]");
      if (editButton) editServer(editButton.dataset.editServer);
      const deleteButton = event.target.closest("[data-delete-server]");
      if (deleteButton) deleteServer(deleteButton.dataset.deleteServer);
      const copyButton = event.target.closest("[data-copy-text]");
      if (copyButton) copyText(copyButton.dataset.copyText);
      const applicationsButton = event.target.closest("[data-server-applications]");
      if (applicationsButton) {
        const options = state.listOptions.applications ||= defaultInventoryOptions("applications");
        options.server_id = applicationsButton.dataset.serverApplications;
        setSection("applications");
      }
    });
  }
}

function serverRow(server, terms = []) {
  const address = primaryServerAddress(server) || "—";
  const methods = (server.access_methods || []).filter((method) => method.enabled !== false).map((method) => `${method.protocol}${method.port ? `:${method.port}` : ""}`).join(" · ");
  const primary = (server.access_methods || []).find((method) => method.enabled !== false && method.primary);
  const primaryCommand = primary ? connectionCommand(primary, server) : "";
  const primaryAuthMode = primary?.protocol === "SSH" ? translateMessage(sshAuthModeLabels[primary.auth_mode] || "Authentication method not specified") : "";
  return `<tr>
    <td data-label="${htmlMessage("Servers")}"><strong>${inventoryHighlight(server.name_en, terms)}</strong>${server.name_zh ? `<small>${inventoryHighlight(server.name_zh, terms)}</small>` : ""}<small class="mono">${inventoryHighlight(server.id, terms)}</small>${inventoryMatchHint("servers", server, terms, [server.name_en, server.name_zh, server.id])}</td>
    <td data-label="${htmlMessage("Status")}">${statusChip(server.status)}${resourceBadges(server, terms)}</td>
    <td data-label="${htmlMessage("Primary connection")}" class="connection-cell"><span class="mono connection-summary">${inventoryHighlight(primaryCommand || translateMessage("No primary connection"), terms)}</span>${primary ? `<small>${escapeHTML(primary.protocol)}${primaryAuthMode ? ` · ${escapeHTML(primaryAuthMode)}` : ""}${methods ? ` · ${escapeHTML(methods)}` : ""}</small>` : ""}${primaryCommand && isSSHKeyOnly(primary) ? `<small>${htmlMessage(sshKeyPathHint)}</small>` : ""}</td>
    <td data-label="${htmlMessage("IP address")}" class="mono">${inventoryHighlight(address, terms)}</td>
    <td data-label="${htmlMessage("Purpose")}">${inventoryHighlight(server.purpose || "—", terms)}</td>
    <td data-label="${htmlMessage("Type")}">${inventoryHighlight(inventoryValueLabel("type", server.type) || translateMessage("Type not set"), terms)}</td>
    <td data-label="${htmlMessage("System")}">${inventoryHighlight(server.operating_system || "—", terms)}<small>${inventoryHighlight(server.os_version || "", terms)}</small></td>
    <td data-label="${htmlMessage("Actions")}" class="table-actions"><button class="text-button" type="button" data-server-applications="${escapeHTML(server.id)}">${htmlMessage("Applications ({0})", server.application_count || 0)}</button>${primaryCommand ? `<button class="text-button" type="button" data-copy-text="${escapeHTML(primaryCommand)}" aria-label="${htmlMessage("Copy primary connection details")}">${htmlMessage("Copy connection")}</button>` : ""}<button class="text-button" type="button" data-edit-server="${escapeHTML(server.id)}">${htmlMessage("Details / edit")}</button><button class="text-button text-danger" type="button" data-delete-server="${escapeHTML(server.id)}">${htmlMessage("Delete")}</button></td>
  </tr>`;
}

function resourceBadges(record, terms) {
  const labels = [record.environment, ...(record.tags || [])].filter(Boolean);
  return `<div class="resource-badges">${labels.map(label => `<span class="resource-badge">${inventoryHighlight(label, terms)}</span>`).join("")}${record.writer_active ? `<span class="resource-badge">${htmlMessage("Being edited")}</span>` : ""}</div>`;
}

const sshAuthModeLabels = {
  password: "Password only",
  key: "Key only",
  password_and_key: "Password + key",
};

const sshKeyPathHint = "Replace <private-key-path> with the path to your local private key file.";

function isSSHKeyOnly(method) {
  return method?.protocol === "SSH" && method.auth_mode === "key";
}

function statusChip(status) {
  const active = status === "在用" || status === "运行中";
  return `<span class="status-chip${active ? " status-active" : ""}">${escapeHTML(status ? inventoryValueLabel("status", status) : translateMessage("Not set"))}</span>`;
}

function inventoryValueLabel(field, value) {
  const choices = field === "status" ? [...serverFieldGroups[0].fields.find(([name]) => name === "status")[3], ["运行中", "Running"]]
    : field === "type" ? serverFieldGroups[0].fields.find(([name]) => name === "type")[3] : [];
  const choice = choices.find(([stored]) => stored === value);
  return choice ? translateMessage(choice[1]) : value;
}

const serverFieldGroups = [
  { title: "Basic information", fields: [
    ["name_en", "Server name (English)", "required"], ["name_zh", "Server name (Chinese)", "required"],
    ["status", "Status", "select", [["在用", "Active"], ["维护中", "Maintenance"], ["已停用", "Disabled"], ["已销毁", "Decommissioned"], ["未知", "Unknown"]]],
    ["type", "Type", "select", [["云服务器", "Cloud server"], ["物理服务器", "Physical server"], ["虚拟机", "Virtual machine"], ["网络设备", "Network device"], ["个人电脑", "Personal computer"], ["其他", "Other"]]],
    ["purpose", "Purpose", "textarea"], ["environment", "Environment"], ["tags", "Tags", "tags"], ["primary_ip_type", "Primary IP type", "select", [["ipv4", "Public IPv4"], ["ipv6", "Public IPv6"], ["private", "Private IP"]]],
  ] },
  { title: "Address and location", fields: [
    ["public_ipv4", "Public IPv4"], ["public_ipv6", "Public IPv6"], ["private_ip", "Private IP"],
    ["provider", "Provider"], ["region", "Region / facility"], ["rack_position", "Rack position"],
    ["owner", "Owner"], ["host_server_id", "Host server", "server-select"],
  ] },
  { title: "Asset information", fields: [
    ["serial_number", "Serial number"], ["mac_address", "MAC address"],
    ["purchase_warranty_info", "Purchase and warranty information", "textarea"],
  ] },
  { title: "System and resources", fields: [
    ["operating_system", "Operating system"], ["os_version", "System version"],
    ["cpu_model", "CPU model"], ["cpu", "CPU cores"],
    ["memory_mb", "Memory (MB)"], ["disk_gb", "Disk (GB)"],
  ] },
  { title: "Operations notes", fields: [
    ["backup_location", "Backup location", "local-path"], ["last_verified", "Last verified", "date"],
    ["notes", "Notes", "textarea"],
    ["private_notes", "Private notes", "textarea"],
  ] },
];

function renderFieldGroup(title, fields) {
  return `<section class="form-section"><h3>${escapeHTML(translateMessage(title))}</h3><div class="form-grid">${fields}</div></section>`;
}

function fieldControl(field, record = {}, servers = []) {
  const [name, label, type = "text", choices = [], visibility = ""] = field;
  const value = type === "tags" ? (record.tags || []).join(", ") : normalizeFieldValue(name, record[name] || "");
  const required = type === "required" || name === "primary_ip_type" ? "required" : "";
  if (type === "server-select") {
    const options = [`<option value="">${htmlMessage("None")}</option>`, ...servers.filter((server) => server.id !== record.id).map((server) => {
      const displayName = [server.name_en, server.name_zh].filter(Boolean).join(" · ");
      return `<option value="${escapeHTML(server.id)}" ${server.id === value ? "selected" : ""}>${escapeHTML(displayName)} · ${escapeHTML(server.id)}</option>`;
    })].join("");
    return `<label class="form-field"><span>${escapeHTML(translateMessage(label))}</span><select name="${name}">${options}</select></label>`;
  }
  const inputType = type === "password" || type === "date" ? type : "text";
  const options = new Map(choices.map((option) => Array.isArray(option) ? [option[0], translateMessage(option[1])] : [option, translateMessage(option)]));
  if (value && !options.has(value)) options.set(value, value);
  const control = type === "local-path"
    ? `<div class="local-path-control"><input name="${name}" type="text" value="${escapeHTML(value)}" autocomplete="off"><button class="button button-secondary" type="button" data-pick-path="folder" data-path-target="${name}">${htmlMessage("Choose folder")}</button></div><small class="form-note">${htmlMessage("Relative paths use the executable directory. Paths on another drive remain absolute.")}</small>`
    : type === "select"
      ? `<select name="${name}" ${required}>${options.has("") ? "" : `<option value="" hidden ${value ? "" : "selected"}>${htmlMessage("Select")}</option>`}${[...options].map(([option, label]) => `<option value="${escapeHTML(option)}" ${value === option ? "selected" : ""}>${escapeHTML(label)}</option>`).join("")}</select>`
    : type === "textarea"
    ? `<textarea name="${name}" rows="3">${escapeHTML(value)}</textarea>`
    : type === "password"
    ? `<div class="secret-control"><input name="${name}" type="password" value="${escapeHTML(value)}" ${required} autocomplete="off"><button class="secret-action" type="button" data-secret-action="toggle" data-secret-name="${name}">${htmlMessage("Show")}</button><button class="secret-action" type="button" data-secret-action="copy" data-secret-name="${name}">${htmlMessage("Copy")}</button></div>`
    : `<input name="${name}" type="${inputType}" value="${escapeHTML(type === "date" ? value.slice(0, 10) : value)}" ${required} autocomplete="off">`;
  const visibilityAttribute = visibility ? ` data-field-visibility="${visibility}"` : "";
  const privacyHint = name === "private_notes" ? `<small class="form-note">${htmlMessage("Saved and visible only in the local GUI. It is never provided to the agent through MCP or CLI.")}</small>` : "";
  return `<label class="form-field ${["wide", "textarea", "local-path"].includes(type) ? "field-wide" : ""}"${visibilityAttribute}><span>${escapeHTML(translateMessage(label))}</span>${control}${privacyHint}</label>`;
}

function writerHeaders(writer) {
  return writer ? { "X-Writer-Token": writer.token } : {};
}

function releaseWriter(writer) {
  return request(`/api/writers/${writer.kind}/${encodeURIComponent(writer.id)}`, {
    method: "DELETE", body: JSON.stringify({ token: writer.token }),
  });
}

async function loadResourceEditor(kind, id, force) {
  if (state.editorPending) return null;
  if (modal.open) {
    requestModalClose();
    return null;
  }
  state.editorPending = true;
  let writer = null;
  try {
    await state.releasingWriter;
    if (id) {
      const lock = await request(`/api/writers/${kind}/${encodeURIComponent(id)}`, { method: "POST", body: JSON.stringify({ force }) });
      writer = { kind, id, token: lock.token };
    }
    const [record, servers] = await Promise.all([
      id ? request(`/api/${kind}/${encodeURIComponent(id)}`) : Promise.resolve({}),
      request("/api/servers"),
    ]);
    return { record, servers, writer };
  } catch (error) {
    if (writer) await releaseWriter(writer).catch(releaseError => notify(releaseError.message, true));
    if (error.status === 409 && !writer) {
      openModal(translateMessage("Record locked"), "locked-record-form", `
        <p>${htmlMessage("This record is open in another editor. Locks remain after an unexpected exit.")}</p>
        <div class="modal-actions"><button class="button button-secondary" type="button" data-close>${htmlMessage("Cancel")}</button><button class="button button-primary" type="button" data-takeover>${htmlMessage("Unlock and edit")}</button></div>`);
      modalContent.querySelector("[data-takeover]").addEventListener("click", () => {
        if (!window.confirm(translateMessage("Unlocking prevents the previous editor from saving and may lose unsaved changes. Unlock and edit?"))) return;
        closeModal();
        const edit = kind === "servers" ? editServer : editApplication;
        edit(id, true);
      });
    } else notify(error.message, true);
    return null;
  } finally {
    state.editorPending = false;
  }
}

let referenceIndex = 0;

function referenceRow(reference = {}) {
  const index = referenceIndex++;
  return `<div class="reference-row" data-reference>
    <label class="form-field"><span>${htmlMessage("Reference label")}</span><input name="reference-label-${index}" data-reference-label value="${escapeHTML(reference.label || "")}" maxlength="240"></label>
    <label class="form-field"><span>${htmlMessage("Type")}</span><select name="reference-kind-${index}" data-reference-kind><option value="file"${reference.kind !== "folder" ? " selected" : ""}>${htmlMessage("File")}</option><option value="folder"${reference.kind === "folder" ? " selected" : ""}>${htmlMessage("Folder")}</option></select></label>
    <label class="form-field field-wide"><span>${htmlMessage("Path")}</span><div class="local-path-control"><input name="reference-path-${index}" data-reference-path value="${escapeHTML(reference.path || "")}" required><button type="button" class="button button-secondary" data-pick-reference>${htmlMessage("Choose path")}</button></div></label>
    <label class="reference-sharing"><input type="checkbox" name="reference-shared-${index}" data-reference-shared${reference.share_with_mcp ? " checked" : ""}>${htmlMessage("Share this path with MCP")}</label>
    <button class="text-button text-danger" type="button" data-remove-reference>${htmlMessage("Remove")}</button>
  </div>`;
}

function referenceEditor(references = []) {
  return `<section class="form-section reference-editor"><div class="section-heading"><h3>${htmlMessage("Local references")}</h3><button class="button button-secondary" type="button" data-add-reference>${htmlMessage("Add reference")}</button></div>
    <p class="form-note">${htmlMessage("Save a file or folder path. References are GUI-only by default. Shared paths are visible to MCP. File contents require separately authorized tools.")}</p>
    <div data-reference-list>${(references || []).map(referenceRow).join("")}</div></section>`;
}

function bindResourceEditor(form) {
  form.querySelector("[data-add-reference]").addEventListener("click", () => {
    form.querySelector("[data-reference-list]").insertAdjacentHTML("beforeend", referenceRow());
    updateModalDirtyState();
  });
  form.addEventListener("click", async event => {
    const remove = event.target.closest("[data-remove-reference]");
    if (remove) {
      remove.closest("[data-reference]").remove();
      updateModalDirtyState();
      return;
    }
    const button = event.target.closest("[data-pick-path], [data-pick-reference]");
    if (!button || button.disabled) return;
    const row = button.closest("[data-reference]");
    const input = row ? row.querySelector("[data-reference-path]") : form.elements.namedItem(button.dataset.pathTarget);
    const kind = row ? row.querySelector("[data-reference-kind]").value : button.dataset.pickPath;
    button.disabled = true;
    try {
      const selected = await request("/api/local-paths/select", { method: "POST", body: JSON.stringify({ kind }) });
      if (selected) {
        input.value = selected.path;
        input.dispatchEvent(new Event("input", { bubbles: true }));
      }
    } catch (error) {
      notify(error.message, true);
    } finally {
      button.disabled = false;
    }
  });
}

function collectResourceDetails(form, payload) {
  payload.tags = String(payload.tags || "").split(/[,，\r\n]/).map(tag => tag.trim()).filter(Boolean);
  payload.references = Array.from(form.querySelectorAll("[data-reference]")).map(row => ({
    label: row.querySelector("[data-reference-label]").value,
    kind: row.querySelector("[data-reference-kind]").value,
    path: row.querySelector("[data-reference-path]").value,
    share_with_mcp: row.querySelector("[data-reference-shared]").checked,
  }));
}

function handleFormKeydown(event) {
  if (event.key !== "Enter" || event.isComposing || event.keyCode === 229) return;
  const form = event.target.closest?.("form");
  if (!form) return;
  if (event.ctrlKey || event.metaKey) {
    event.preventDefault();
    const submit = form.querySelector('[type="submit"]');
    if (submit && !submit.disabled) form.requestSubmit();
  } else if (event.target.tagName === "INPUT") {
    event.preventDefault();
  }
}

function normalizeFieldValue(name, value) {
  if (value === "Select") return "";
  return value;
}

async function editServer(id = "", force = false) {
  const editing = await loadResourceEditor("servers", id, force);
  if (!editing) return;
  const { record, servers, writer } = editing;
  const [basicFields, networkFields, assetFields, systemFields, operationsFields] = serverFieldGroups.map((group) =>
    renderFieldGroup(group.title, group.fields.map((field) => fieldControl(field, record, servers)).join("")));
  openModal(id ? translateMessage("Edit server") : translateMessage("Add server"), "server-form", `
    ${basicFields}${networkFields}<p class="form-note primary-address-preview" data-primary-address-preview></p>
    <section class="access-method-editor" aria-labelledby="access-method-heading">
      <div class="section-heading"><div><h3 id="access-method-heading">${htmlMessage("Access method")}</h3><p>${htmlMessage("A server can store multiple SSH, RDP, VNC, WinRM, or Web Console connections. Credentials are stored in local SQLite.")}</p></div><button class="button button-secondary" id="add-access-method" type="button">${htmlMessage("Add access method")}</button></div>
      <div id="access-method-list">${(record.access_methods || []).map((method, index) => accessMethodCard(method, index)).join("")}</div>
    </section>
    ${systemFields}${assetFields}${operationsFields}${referenceEditor(record.references)}
    <p class="form-note">${htmlMessage("Press Enter for a new line in multiline fields. Click Save or press Ctrl / Cmd + Enter to save.")}</p>
    <p class="form-note">${htmlMessage("Server and linked-record IDs are generated by the program and cannot be changed. Credentials are stored in local SQLite and require a temporary code generated by the desktop app.")}</p>
    <p class="form-error" role="alert" hidden></p>
    <div class="modal-actions"><button class="button button-secondary" type="button" data-close>${htmlMessage("Cancel")}</button><button class="button button-primary" type="submit">${htmlMessage("Save server")}</button></div>`);
  const form = document.querySelector("#server-form");
  modalState.writer = writer;
  bindResourceEditor(form);
  const updatePrimaryAddressPreview = () => {
    const address = primaryServerAddress(serverAddressFields(form));
    form.querySelector("[data-primary-address-preview]").textContent = address
      ? translateMessage("Primary connection address: {0}", address) : translateMessage("Enter a valid address for the selected primary IP type. Access methods can use this address automatically.");
  };
  form.addEventListener("input", updatePrimaryAddressPreview);
  form.addEventListener("change", updatePrimaryAddressPreview);
  updatePrimaryAddressPreview();
  bindAccessMethodEditor(form);
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const saveButton = form.querySelector('[type="submit"]');
    if (saveButton.disabled) return;
    const errorMessage = form.querySelector('[role="alert"]');
    errorMessage.hidden = true;
    saveButton.disabled = true;
    saveButton.textContent = translateMessage("Saving…");
    try {
      const values = new FormData(form);
      const payload = Object.fromEntries(serverFieldGroups.flatMap((group) =>
        group.fields.map(([name]) => [name, values.get(name)])));
      payload.access_methods = collectAccessMethods(form);
      collectResourceDetails(form, payload);
      await request(id ? `/api/servers/${encodeURIComponent(id)}` : "/api/servers", {
        method: id ? "PUT" : "POST", headers: writerHeaders(writer), body: JSON.stringify(payload),
      });
      closeModal();
      await state.releasingWriter;
      notify(translateMessage("Server saved"));
      await refreshSummary();
      await renderSection();
    } catch (error) {
      errorMessage.textContent = error.message;
      errorMessage.hidden = false;
      errorMessage.scrollIntoView({ block: "nearest" });
    } finally {
      saveButton.disabled = false;
      saveButton.textContent = translateMessage("Save server");
    }
  });
}

const accessProtocols = ["SSH", "RDP", "VNC", "WinRM", "Web Console", "Other"];

function keyField(name, label, content = "", rows, filename) {
  return `<div class="form-field field-wide" data-key-field>
    <div class="key-field-header">
      <label for="${name}">${htmlMessage(label)}</label>
      <div class="key-field-actions">
        <button class="text-button" type="button" data-import-key aria-label="${htmlMessage("Import {0}", label)}">${htmlMessage("Import")}</button>
        <button class="text-button" type="button" data-export-key="${filename}" aria-label="${htmlMessage("Export {0}", label)}" ${content.trim() ? "" : "disabled"}>${htmlMessage("Export")}</button>
        <input type="file" hidden>
      </div>
    </div>
    <textarea id="${name}" name="${name}" rows="${rows}" spellcheck="false">\n${escapeHTML(content)}</textarea>
  </div>`;
}

function accessMethodCard(method = {}, index) {
  const value = (name) => escapeHTML(method[name] ?? "");
  const selectedProtocol = method.protocol || "SSH";
  const selectedAuthMode = method.auth_mode || "password";
  const selectedAddressMode = method.address_mode || (method.host ? "custom" : "primary");
  return `<article class="access-method-card" data-access-method data-id="${value("id")}">
    <div class="access-method-bar"><button class="access-method-summary" type="button" data-toggle-access aria-expanded="false">
      <span class="access-method-heading"><span data-access-heading></span><span class="access-method-target" data-access-target></span><span class="access-method-badges">
        <span class="access-method-badge" data-access-primary hidden>${htmlMessage("Primary")}</span>
        <span class="private-badge" data-private-badge hidden>${htmlMessage("Private · hidden from MCP")}</span>
        <span class="access-method-badge" data-access-disabled hidden>${htmlMessage("Disabled")}</span>
      </span></span>
      <span class="access-method-detail" data-access-detail hidden><span data-access-auth hidden></span><span data-access-notes hidden></span></span>
    </button>
      <div class="access-method-actions"><button class="text-button" type="button" data-copy-connection>${htmlMessage("Copy connection")}</button><button class="text-button" type="button" data-copy-input="access_${index}_username">${htmlMessage("Copy username")}</button><button class="text-button" type="button" data-copy-input="access_${index}_password">${htmlMessage("Copy password")}</button><button class="text-button text-danger" type="button" data-remove-access>${htmlMessage("Delete")}</button></div>
    </div>
    <div class="access-method-content" hidden>
    <div class="form-grid">
      <label class="form-field"><span>${htmlMessage("Protocol")}</span><select name="access_${index}_protocol">${accessProtocols.map((protocol) => `<option value="${escapeHTML(protocol)}" ${selectedProtocol === protocol ? "selected" : ""}>${escapeHTML(protocol)}</option>`).join("")}</select></label>
      <label class="form-field ${selectedProtocol === "SSH" ? "" : "is-hidden"}" data-ssh-auth-field><span>${htmlMessage("SSH authentication")}</span><select name="access_${index}_auth_mode"><option value="password" ${selectedAuthMode === "password" ? "selected" : ""}>${htmlMessage("Password only")}</option><option value="key" ${selectedAuthMode === "key" ? "selected" : ""}>${htmlMessage("Key only")}</option><option value="password_and_key" ${selectedAuthMode === "password_and_key" ? "selected" : ""}>${htmlMessage("Password + key")}</option></select></label>
      <label class="form-field"><span>${htmlMessage("Address source")}</span><select name="access_${index}_address_mode"><option value="primary" ${selectedAddressMode === "primary" ? "selected" : ""}>${htmlMessage("Use server primary IP")}</option><option value="custom" ${selectedAddressMode === "custom" ? "selected" : ""}>${htmlMessage("Custom address")}</option></select></label>
      <label class="form-field" data-custom-address><span>${htmlMessage("Custom address")}</span><input name="access_${index}_host" value="${value("host")}" autocomplete="off"></label>
      <label class="form-field"><span>${htmlMessage("Port")}</span><input name="access_${index}_port" value="${value("port")}" autocomplete="off"></label>
      <label class="form-field"><span>${htmlMessage("Username")}</span><input name="access_${index}_username" value="${value("username")}" autocomplete="off"></label>
      <label class="form-field"><span>${htmlMessage("Password")}</span><div class="secret-control"><input name="access_${index}_password" type="password" value="${value("password")}" autocomplete="off"><button class="secret-action" type="button" data-secret-action="toggle" data-secret-name="access_${index}_password">${htmlMessage("Show")}</button><button class="secret-action" type="button" data-secret-action="copy" data-secret-name="access_${index}_password">${htmlMessage("Copy")}</button></div></label>
      <label class="form-field"><span>${htmlMessage("Domain / workgroup")}</span><input name="access_${index}_domain" value="${value("domain")}" autocomplete="off"></label>
      <label class="form-field"><span>${htmlMessage("Enabled")}</span><input name="access_${index}_enabled" type="checkbox" ${method.enabled !== false ? "checked" : ""}></label>
      <label class="form-field"><span>${htmlMessage("Primary method")}</span><input name="access_${index}_primary" type="checkbox" ${method.primary ? "checked" : ""}></label>
      <label class="form-field field-wide private-access-option"><span><input name="access_${index}_is_private" type="checkbox" ${method.is_private ? "checked" : ""}> ${htmlMessage("Private access method")}</span><small class="form-note">${htmlMessage("This access method is never provided to the agent, including its address, username, password, keys, and notes. Temporary authorization cannot expose it.")}</small></label>
      ${keyField(`access_${index}_public_key`, translateMessage("Public key"), method.public_key ?? "", 2, "public_key.pub")}
      ${keyField(`access_${index}_private_key`, translateMessage("Private key"), method.private_key ?? "", 3, "private_key")}
      <label class="form-field"><span>${htmlMessage("Key passphrase")}</span><div class="secret-control"><input name="access_${index}_key_passphrase" type="password" value="${value("key_passphrase")}" autocomplete="off"><button class="secret-action" type="button" data-secret-action="toggle" data-secret-name="access_${index}_key_passphrase">${htmlMessage("Show")}</button><button class="secret-action" type="button" data-secret-action="copy" data-secret-name="access_${index}_key_passphrase">${htmlMessage("Copy")}</button></div></label>
      <label class="form-field field-wide"><span>${htmlMessage("Notes")}</span><textarea name="access_${index}_notes" rows="2">${value("notes")}</textarea></label>
      <p class="form-note field-wide" data-address-preview></p>
    </div>
    </div>
  </article>`;
}

function primaryServerAddress(server = {}) {
  for (const [type, field] of [["ipv4", "public_ipv4"], ["ipv6", "public_ipv6"], ["private", "private_ip"]]) {
    if (server.primary_ip_type !== type) continue;
    const address = String(server[field] || "").trim();
    const ipv4 = /^(\d{1,3}\.){3}\d{1,3}$/.test(address) && address.split(".").every((part) => Number(part) <= 255 && String(Number(part)) === part);
    const zoneIndex = address.indexOf("%");
    const ipv6Address = zoneIndex < 0 ? address : address.slice(0, zoneIndex);
    let ipv6 = false;
    if (/^[0-9a-f:.]+$/i.test(ipv6Address) && (zoneIndex < 0 || zoneIndex < address.length - 1)) {
      try { ipv6 = ipv6Address.includes(":") && new URL(`http://[${ipv6Address}]/`).hostname.startsWith("["); } catch {}
    }
    if ((type !== "ipv6" && ipv4) || (type !== "ipv4" && ipv6)) return address;
  }
  return "";
}

function accessMethodHost(method, server) {
  return String(method.address_mode === "primary" ? primaryServerAddress(server) : method.host || "").trim();
}

function connectionCommand(method = {}, server = {}) {
  const host = accessMethodHost(method, server);
  const port = String(method.port || "").trim();
  const username = String(method.username || "").trim();
  if (!host) return "";
  const bareHost = host.replace(/^\[(.*)\]$/, "$1");
  const endpointHost = bareHost.includes(":") ? `[${bareHost}]` : bareHost;
  switch (method.protocol) {
    case "SSH": return `ssh${isSSHKeyOnly(method) ? translateMessage(" -i \"<private-key-path>\"") : ""}${port ? ` -p ${port}` : ""} ${username ? `${username}@` : ""}${bareHost}`;
    case "RDP": return `mstsc /v:${endpointHost}${port ? `:${port}` : ""}`;
    case "VNC": return `vnc://${endpointHost}${port ? `:${port}` : ""}`;
    case "WinRM": return `Enter-PSSession -ComputerName ${bareHost}${port ? ` -Port ${port}` : ""}`;
    case "Web Console": return /^https?:\/\//i.test(host) ? host : `https://${endpointHost}${port ? `:${port}` : ""}`;
    default: return `${endpointHost}${port ? `:${port}` : ""}`;
  }
}

function defaultAccessProtocol(operatingSystem = "") {
  return /windows/i.test(String(operatingSystem)) ? "RDP" : "SSH";
}

const accessDefaultPorts = { SSH: "22", RDP: "3389", VNC: "5900", WinRM: "5985", "Web Console": "443" };

function serverAddressFields(form) {
  return Object.fromEntries(["primary_ip_type", "public_ipv4", "public_ipv6", "private_ip", "operating_system"].map((name) => [name, form.querySelector(`[name="${name}"]`)?.value || ""]));
}

function bindAccessMethodEditor(form) {
  const list = form.querySelector("#access-method-list");
  let nextIndex = list.querySelectorAll("[data-access-method]").length;
  const refresh = () => {
    const server = serverAddressFields(form);
    list.querySelectorAll("[data-access-method]").forEach((card, index) => updateAccessMethodPreview(card, server, index));
  };
  const add = () => {
    const index = nextIndex++;
    const protocol = defaultAccessProtocol(serverAddressFields(form).operating_system);
    list.insertAdjacentHTML("beforeend", accessMethodCard({ protocol, port: accessDefaultPorts[protocol], address_mode: "primary", enabled: true, primary: !list.children.length }, index));
    const card = list.lastElementChild;
    bindSecretControls(card);
    bindAccessMethodActions(card);
    bindSSHAuthVisibility(card);
    refresh();
    updateModalDirtyState();
  };
  form.querySelector("#add-access-method").addEventListener("click", add);
  list.addEventListener("click", (event) => {
    const button = event.target.closest("[data-remove-access]");
    if (!button) return;
    button.closest("[data-access-method]").remove();
    refresh();
    updateModalDirtyState();
  });
  list.querySelectorAll("[data-access-method]").forEach((card) => {
    bindAccessMethodActions(card);
    bindSSHAuthVisibility(card);
  });
  const updateOnEdit = (event) => {
    if (/^(access_\d+_(protocol|auth_mode|address_mode|host|port|username|domain|notes|primary|enabled|is_private)|primary_ip_type|public_ipv4|public_ipv6|private_ip)$/.test(event.target.name)) refresh();
  };
  form.addEventListener("input", updateOnEdit);
  form.addEventListener("change", updateOnEdit);
  refresh();
}

function accessMethodValue(card, field) {
  return card.querySelector(`[name$="_${field}"]`)?.value || "";
}

function accessMethodTarget(method, host) {
  const username = method.username.trim();
  const domain = method.domain.trim();
  const account = username && domain && !/[\\@]/.test(username) && method.protocol !== "SSH" ? `${domain}\\${username}` : username;
  const port = method.protocol === "Web Console" ? "" : method.port.trim();
  const bareHost = host.replace(/^\[(.*)\]$/, "$1");
  const endpoint = port && bareHost.includes(":") && !bareHost.includes("://") ? `[${bareHost}]` : host;
  const address = host ? `${endpoint}${port ? `:${port}` : ""}` : translateMessage("Address not set");
  const separator = method.protocol === "SSH" && host ? "@" : " @ ";
  return account ? `${account}${separator}${address}` : address;
}

function updateAccessMethodPreview(card, server, index) {
  const method = Object.fromEntries(["protocol", "auth_mode", "address_mode", "host", "port", "username", "domain", "notes"].map((field) => [field, accessMethodValue(card, field)]));
  const primary = method.address_mode === "primary";
  const host = accessMethodHost(method, server);
  card.querySelector("[data-custom-address]").classList.toggle("is-hidden", primary);
  card.querySelector("[data-address-preview]").textContent = host ? translateMessage("Current connection address {0}", host) : primary ? translateMessage("Enter one valid IP address in the selected primary IP field.") : translateMessage("Enter a custom address.");
  card.querySelector("[data-access-heading]").textContent = translateMessage("Access method {0} · {1}", index + 1, translateMessage(method.protocol));
  const target = card.querySelector("[data-access-target]");
  target.title = accessMethodTarget(method, host);
  target.textContent = `· ${target.title}`;
  card.querySelector("[data-access-primary]").hidden = !card.querySelector('[name$="_primary"]').checked;
  card.querySelector("[data-private-badge]").hidden = !card.querySelector('[name$="_is_private"]').checked;
  card.querySelector("[data-access-disabled]").hidden = card.querySelector('[name$="_enabled"]').checked;

  const auth = card.querySelector("[data-access-auth]");
  auth.textContent = method.protocol === "SSH" ? translateMessage(sshAuthModeLabels[method.auth_mode] || "Authentication method not specified") : "";
  auth.hidden = !auth.textContent;
  const notes = card.querySelector("[data-access-notes]");
  notes.textContent = method.notes.trim().split(/\r\n|\r|\n/, 1)[0].trim();
  notes.hidden = !notes.textContent;
  card.querySelector("[data-access-detail]").hidden = auth.hidden && notes.hidden;
}

function collectAccessMethods(form) {
  return [...form.querySelectorAll("[data-access-method]")].map((card) => {
    const value = (suffix) => accessMethodValue(card, suffix);
    return {
      id: card.dataset.id || "",
      protocol: value("protocol"), address_mode: value("address_mode"), host: value("host"), port: value("port"), username: value("username"),
      auth_mode: value("auth_mode"),
      password: value("password"), domain: value("domain"), public_key: value("public_key"),
      private_key: value("private_key"), key_passphrase: value("key_passphrase"), notes: value("notes"),
      enabled: Boolean(card.querySelector('[name$="_enabled"]')?.checked),
      primary: Boolean(card.querySelector('[name$="_primary"]')?.checked),
      is_private: Boolean(card.querySelector('[name$="_is_private"]')?.checked),
    };
  });
}

function bindAccessMethodActions(card) {
  card.querySelectorAll("[data-key-field]").forEach(bindKeyField);
  card.querySelector("[data-toggle-access]")?.addEventListener("click", () => {
    const content = card.querySelector(".access-method-content");
    if (content) {
      content.hidden = !content.hidden;
      card.querySelector("[data-toggle-access]")?.setAttribute("aria-expanded", String(!content.hidden));
    }
  });
  card.querySelector("[data-copy-connection]")?.addEventListener("click", () => {
    const value = (suffix) => accessMethodValue(card, suffix);
    const server = serverAddressFields(card.closest("form"));
    const method = Object.fromEntries(["protocol", "auth_mode", "address_mode", "host", "port", "username"].map((field) => [field, value(field)]));
    const command = connectionCommand(method, server);
    if (command) copyText(command, isSSHKeyOnly(method) ? translateMessage("Copied. {0}", translateMessage(sshKeyPathHint)) : undefined);
    else notify(translateMessage("Complete a valid connection address first"), true);
  });
  card.querySelectorAll("[data-copy-input]").forEach((button) => button.addEventListener("click", () => {
    const input = card.querySelector(`[name="${CSS.escape(button.dataset.copyInput)}"]`);
    if (input?.value) copyText(input.value);
    else notify(translateMessage("There is nothing to copy"), true);
  }));
}

function bindKeyField(field) {
  const key = field.querySelector("textarea");
  const fileInput = field.querySelector('input[type="file"]');
  const importButton = field.querySelector("[data-import-key]");
  const exportButton = field.querySelector("[data-export-key]");
  key.addEventListener("input", () => { exportButton.disabled = !key.value.trim(); });
  importButton.addEventListener("click", () => fileInput.click());
  fileInput.addEventListener("change", async () => {
    const file = fileInput.files[0];
    fileInput.value = "";
    if (!file) return;
    const previousValue = key.value;
    importButton.disabled = true;
    try {
      const content = await file.text();
      if (!content.trim()) {
        notify(translateMessage("The selected file has no importable content"), true);
        return;
      }
      if (!field.isConnected || !modal.open || key.value !== previousValue) return;
      key.value = content;
      key.dispatchEvent(new Event("input", { bubbles: true }));
    } catch {
      notify(translateMessage("Unable to read the key file"), true);
    } finally {
      importButton.disabled = false;
    }
  });
  exportButton.addEventListener("click", () => exportKey(key.value, exportButton.dataset.exportKey));
}

async function exportKey(content, filename) {
  if (!content.trim()) return;
  try {
    if (typeof window.showSaveFilePicker === "function") {
      const file = await window.showSaveFilePicker({ suggestedName: filename });
      const writer = await file.createWritable();
      await writer.write(content);
      await writer.close();
      notify(translateMessage("Key file exported"));
      return;
    }
    const url = URL.createObjectURL(new Blob([content], { type: "application/octet-stream" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = filename;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  } catch (error) {
    if (error.name !== "AbortError") notify(translateMessage("Unable to save the key file"), true);
  }
}

function bindSSHAuthVisibility(card) {
  const protocol = card.querySelector('[name$="_protocol"]');
  const authField = card.querySelector("[data-ssh-auth-field]");
  let previousProtocol = protocol?.value;
  protocol?.addEventListener("change", () => {
    authField?.classList.toggle("is-hidden", protocol.value !== "SSH");
    const port = card.querySelector('[name$="_port"]');
    if (!port.value || port.value === accessDefaultPorts[previousProtocol]) port.value = accessDefaultPorts[protocol.value] || "";
    previousProtocol = protocol.value;
  });
}

async function copyText(value, successMessage = translateMessage("Copied to clipboard")) {
  if (!value) {
    notify(translateMessage("There is nothing to copy"), true);
    return;
  }
  try {
    await navigator.clipboard.writeText(value);
    notify(successMessage);
  } catch {
    notify(translateMessage("Copy failed. Check desktop clipboard permissions."), true);
  }
}

async function deleteServer(id) {
  if (!window.confirm(translateMessage("A backup is created before deletion. Delete this server?"))) return;
  await request(`/api/servers/${encodeURIComponent(id)}`, { method: "DELETE" });
  notify(translateMessage("Server deleted. A pre-delete backup was created."));
  await refreshSummary();
  await renderSection();
}

async function renderApplications() {
  const requestID = ++state.inventoryRequest;
  const applications = await request("/api/applications");
  if (state.section !== "applications" || requestID !== state.inventoryRequest) return;
  view.innerHTML = `
    <div class="view-heading"><div><h2>${htmlMessage("Application inventory")}</h2><p>${htmlMessage("Type to search, then filter by status, server, or deployment mode.")}</p></div>${renderViewSwitcher("applications")}</div>
    ${renderInventoryControls("applications", applications)}
    <div class="table-frame inventory-display" data-display="${state.views.applications}">
      <table><thead><tr>${inventorySortHeader("applications", "name", translateMessage("Applications"))}${inventorySortHeader("applications", "status", translateMessage("Status"))}<th>${htmlMessage("Access address")}</th>${inventorySortHeader("applications", "server_name_en", translateMessage("Server"), translateMessage("Server English name"))}<th>${htmlMessage("Purpose")}</th>${inventorySortHeader("applications", "deployment_mode", translateMessage("Deployment mode"))}<th><span class="sr-only">${htmlMessage("Actions")}</span></th></tr></thead>
      <tbody id="application-rows" data-inventory-rows></tbody></table>
      <div class="empty-state" data-inventory-empty hidden></div>
    </div>`;
  bindInventoryControls("applications", applications, applicationRow);
  bindViewSwitcher("applications", view.querySelector(".inventory-display"));
}

function applicationRow(application, terms = []) {
  return `<tr>
    <td data-label="${htmlMessage("Applications")}"><strong>${inventoryHighlight(application.name, terms)}</strong><small class="mono">${inventoryHighlight(application.id, terms)}</small>${inventoryMatchHint("applications", application, terms, [application.name, application.id])}</td>
    <td data-label="${htmlMessage("Status")}">${statusChip(application.status)}${resourceBadges(application, terms)}</td>
    <td data-label="${htmlMessage("Access address")}" class="mono">${inventoryHighlight(application.url || application.port || "—", terms)}</td>
    <td data-label="${htmlMessage("Server")}">${application.server_id ? `<button class="text-button row-link" type="button" data-open-server="${escapeHTML(application.server_id)}"><strong>${inventoryHighlight(application.server_name_en, terms)}</strong>${application.server_name_zh ? `<small>${inventoryHighlight(application.server_name_zh, terms)}</small>` : ""}</button>` : translateMessage("Unlinked")}</td>
    <td data-label="${htmlMessage("Purpose")}">${inventoryHighlight(application.purpose || "—", terms)}</td>
    <td data-label="${htmlMessage("Deployment mode")}">${inventoryHighlight(application.deployment_mode || "—", terms)}</td>
    <td data-label="${htmlMessage("Actions")}" class="table-actions"><button class="text-button" type="button" data-edit-application="${escapeHTML(application.id)}">${htmlMessage("Details / edit")}</button><button class="text-button text-danger" type="button" data-delete-application="${escapeHTML(application.id)}">${htmlMessage("Delete")}</button></td>
  </tr>`;
}

function bindApplicationActions() {
  view.querySelectorAll("[data-edit-application]").forEach((button) => button.addEventListener("click", () => editApplication(button.dataset.editApplication)));
  view.querySelectorAll("[data-delete-application]").forEach((button) => button.addEventListener("click", () => deleteApplication(button.dataset.deleteApplication)));
  view.querySelectorAll("[data-open-server]").forEach((button) => button.addEventListener("click", () => editServer(button.dataset.openServer)));
}

const applicationFieldGroups = [
  { title: "Basic information", fields: [
    ["name", "Application name", "required"], ["status", "Status"], ["environment", "Environment"], ["tags", "Tags", "tags"], ["server_id", "Server", "server-select"], ["url", "Domain / access URL"], ["port", "Public port"], ["purpose", "Purpose", "textarea"],
  ] },
  { title: "Administrator credentials", fields: [
    ["admin_username", "Application admin username"], ["admin_secret", "Application admin password", "password"],
  ] },
  { title: "Deployment information", fields: [
    ["deployment_mode", "Deployment mode"], ["platform", "Platform / image version"], ["data_directory", "Data directory"],
    ["config_directory", "Configuration directory"], ["dependencies", "Database / key dependencies", "textarea"],
  ] },
  { title: "Operations notes", fields: [
    ["backup_method", "Backup method", "textarea"], ["backup_location", "Backup location", "local-path"], ["auto_update", "Automatic updates"], ["runbook", "Deployment script / runbook", "textarea"],
    ["last_verified", "Last verified", "date"], ["notes", "Notes", "textarea"],
    ["private_notes", "Private notes", "textarea"],
  ] },
];

async function applicationFieldControl(field, record, servers) {
  const [name, label, type = "text"] = field;
  if (type === "server-select") {
    const options = [`<option value="">${htmlMessage("Unlinked")}</option>`, ...servers.map((server) => {
      const displayName = [server.name_en, server.name_zh].filter(Boolean).join(" · ");
      const address = primaryServerAddress(server);
      return `<option value="${escapeHTML(server.id)}" ${server.id === record.server_id ? "selected" : ""}>${escapeHTML(displayName)}${address ? ` · ${escapeHTML(address)}` : ""} · ${escapeHTML(server.id)}</option>`;
    })].join("");
    return `<label class="form-field"><span>${escapeHTML(translateMessage(label))}</span><select name="server_id">${options}</select></label>`;
  }
  return fieldControl(field, record);
}

async function editApplication(id = "", force = false) {
  const editing = await loadResourceEditor("applications", id, force);
  if (!editing) return;
  const { record, servers, writer } = editing;
  const controls = await Promise.all(applicationFieldGroups.map(async (group) => {
    const fields = await Promise.all(group.fields.map((field) => applicationFieldControl(field, record, servers)));
    return renderFieldGroup(group.title, fields.join(""));
  }));
  openModal(id ? translateMessage("Edit application") : translateMessage("Add application"), "application-form", `
    ${controls.join("")}${referenceEditor(record.references)}
    <p class="form-note">${htmlMessage("Press Enter for a new line in multiline fields. Click Save or press Ctrl / Cmd + Enter to save.")}</p>
    <p class="form-note">${htmlMessage("Application credentials are stored in local SQLite. Normal MCP search returns application metadata. Reading usernames and passwords requires a temporary code generated by the desktop app.")}</p>
    <p class="form-error" role="alert" tabindex="-1" hidden></p>
    <div class="modal-actions"><button class="button button-secondary" type="button" data-close>${htmlMessage("Cancel")}</button><button class="button button-primary" type="submit">${htmlMessage("Save application")}</button></div>`);
  const form = document.querySelector("#application-form");
  modalState.writer = writer;
  bindResourceEditor(form);
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const saveButton = form.querySelector('[type="submit"]');
    if (saveButton.disabled) return;
    const errorMessage = form.querySelector('[role="alert"]');
    errorMessage.hidden = true;
    saveButton.disabled = true;
    saveButton.textContent = translateMessage("Saving…");
    try {
      const values = new FormData(form);
      const payload = Object.fromEntries(applicationFieldGroups.flatMap(group => group.fields.map(([name]) => [name, values.get(name)])));
      collectResourceDetails(form, payload);
      await request(id ? `/api/applications/${encodeURIComponent(id)}` : "/api/applications", {
        method: id ? "PUT" : "POST", headers: writerHeaders(writer), body: JSON.stringify(payload),
      });
      closeModal();
      await state.releasingWriter;
      notify(translateMessage("Application saved"));
      await refreshSummary();
      await renderSection();
    } catch (error) {
      errorMessage.textContent = error.message;
      errorMessage.hidden = false;
      errorMessage.focus();
    } finally {
      saveButton.disabled = false;
      saveButton.textContent = translateMessage("Save application");
    }
  });
}

async function deleteApplication(id) {
  if (!window.confirm(translateMessage("Delete this application record? A backup is created first."))) return;
  await request(`/api/applications/${encodeURIComponent(id)}`, { method: "DELETE" });
  notify(translateMessage("Application deleted. A pre-delete backup was created."));
  await refreshSummary();
  await renderSection();
}

function workspaceDisplayName(workspace) {
  if (workspace.key === "unregistered") return translateMessage("Unregistered workspace");
  return workspace.id || translateMessage("Default workspace");
}

async function renderWorkspaces() {
  const data = await request("/api/workspaces");
  if (state.section !== "workspaces") return;
  view.innerHTML = `
    <section class="recovery-note workspace-panel">
      <h2>${htmlMessage("Current workspace")} · ${escapeHTML(workspaceDisplayName(data.current))}</h2>
      ${data.current.description ? `<p class="workspace-purpose">${escapeHTML(data.current.description)}</p>` : ""}
      <p class="mono">${escapeHTML(data.current.data_dir)}</p>
      <p>${htmlMessage("Switch workspaces in this window. Each MCP process keeps its own fixed inventory.")}</p>
      <p>${htmlMessage("The default workspace uses data/ beside the executable.")}</p>
      ${data.startup_selection ? `<p>${htmlMessage("The GUI -data-dir argument selects the initial workspace. The default entry stays fixed.")}</p>` : ""}
      ${data.current.key === "unregistered" ? `<p>${htmlMessage("Register this directory with an ID to generate its MCP configuration.")}</p>` : ""}
      <p class="mono">${escapeHTML(data.config_path)}</p>
      <details class="workspace-editor"><summary>${htmlMessage("Edit workspace description")}</summary>
        <form id="workspace-description-form" class="workspace-form">
          <label class="form-field"><span>${htmlMessage("Workspace description")}</span><input name="description" maxlength="240" value="${escapeHTML(data.current.description)}" autocomplete="off"></label>
          <p>${htmlMessage("The description is stored in this workspace database and included in its backups.")}</p>
          <p class="form-error" role="alert" tabindex="-1" hidden></p>
          <button class="button button-primary" type="submit">${htmlMessage("Save description")}</button>
        </form>
      </details>
    </section>
    <section class="recovery-note workspace-panel">
      <h3>${htmlMessage("Registered workspaces")}</h3>
      <div class="workspace-records">${data.workspaces.map(workspace => `
        <article class="workspace-record"><div><strong>${escapeHTML(workspaceDisplayName(workspace))}</strong>${workspace.is_default && workspace.id ? ` <small>${htmlMessage("Default workspace")}</small>` : ""}
          ${workspace.description ? `<p class="workspace-purpose">${escapeHTML(workspace.description)}</p>` : ""}
          ${workspace.needs_initialization ? `<p>${htmlMessage("This default workspace will be initialized when selected.")}</p>` : ""}
          ${workspace.error ? `<p class="form-error">${escapeHTML(translateError(workspace.error))}</p>` : ""}
          <p class="mono">${escapeHTML(workspace.data_dir)}</p><small class="mono">${escapeHTML(workspace.mcp_name)}</small></div>
          <div class="workspace-actions"><button class="button button-secondary" type="button" data-edit-workspace="${escapeHTML(workspace.key)}">${htmlMessage("Edit workspace")}</button>
          ${workspace.is_default ? "" : `<button class="button button-secondary" type="button" data-remove-workspace="${escapeHTML(workspace.key)}">${htmlMessage("Remove registration")}</button>`}
          <button class="button button-secondary" type="button" data-switch-workspace="${escapeHTML(workspace.key)}" ${workspace.key === data.current.key ? "disabled" : ""}>${htmlMessage(workspace.key === data.current.key ? "Current workspace" : "Switch workspace")}</button></div>
        </article>`).join("")}</div>
    </section>
    <details class="recovery-note workspace-panel workspace-editor" id="workspace-editor">
      <summary>${htmlMessage("Register or update a workspace")}</summary>
      <p>${htmlMessage("Register an existing inventory directory. Removing a registration keeps its inventory files.")}</p>
      <p>${htmlMessage("Create a workspace in an empty or new directory. Then switch to it from the registered list.")}</p>
      <form id="workspace-form" class="workspace-form">
        <input type="hidden" name="key" value="${escapeHTML(data.current.key === "unregistered" ? "" : data.current.key)}">
        <fieldset class="workspace-mode"><legend>${htmlMessage("Workspace operation")}</legend>
          <label><input type="radio" name="workspace-mode" value="register" checked><span>${htmlMessage("Register existing workspace")}</span></label>
          <label><input type="radio" name="workspace-mode" value="create"><span>${htmlMessage("Create new workspace")}</span></label>
        </fieldset>
        <label class="form-field"><span>${htmlMessage("Workspace ID")}</span><input name="id" ${data.current.is_default ? "" : "required"} maxlength="48" pattern="[a-z0-9][a-z0-9_-]{0,47}" value="${escapeHTML(data.current.id)}" autocomplete="off" spellcheck="false"></label>
        <p>${htmlMessage("Use lowercase letters, digits, hyphens or underscores. The default workspace ID may be empty.")}</p>
        <label class="form-field"><span>${htmlMessage("Data directory")}</span><input name="data_dir" required ${data.current.is_default ? "readonly" : ""} value="${escapeHTML(data.current.data_dir)}" autocomplete="off" spellcheck="false"></label>
        <p class="form-error" id="workspace-error" role="alert" tabindex="-1" hidden></p>
        <div class="workspace-actions"><button class="button button-primary" type="submit">${htmlMessage("Register existing workspace")}</button></div>
      </form>
    </details>
    <section class="recovery-note workspace-panel">
      <h3>${htmlMessage("Codex MCP configuration for this workspace")}</h3>
      <p>${htmlMessage(data.codex_config ? "Merge this configuration into Codex config.toml. Each workspace uses a distinct binding name and a fixed data directory. Restart the MCP client after saving the configuration." : "Register this directory with an ID to generate its MCP configuration.")}</p>
      <pre class="workspace-config" id="workspace-codex-config">${escapeHTML(data.codex_config)}</pre>
      <button class="button button-secondary" id="copy-workspace-config" type="button" ${data.codex_config ? "" : "hidden"}>${htmlMessage("Copy configuration")}</button>
      <p>${htmlMessage("Project rules can specify the MCP binding to use. The agent should confirm the workspace when ownership is unclear.")}</p>
    </section>`;
  const form = document.querySelector("#workspace-form");
  let createMode = false;
  const updateWorkspaceMode = create => {
    createMode = create;
    form.querySelector('[type="submit"]').textContent = translateMessage(create ? "Create new workspace" : form.elements.namedItem("key").value ? "Save workspace" : "Register existing workspace");
  };
  const descriptionForm = document.querySelector("#workspace-description-form");
  descriptionForm.addEventListener("submit", async event => {
    event.preventDefault();
    const button = descriptionForm.querySelector('[type="submit"]');
    const errorMessage = descriptionForm.querySelector('[role="alert"]');
    errorMessage.hidden = true;
    button.disabled = true;
    try {
      await request("/api/workspace/description", { method: "PUT", body: JSON.stringify({
        description: new FormData(descriptionForm).get("description"), expected_description: data.current.description,
      }) });
      await refreshSummary();
      await renderWorkspaces();
    } catch (error) {
      errorMessage.textContent = error.message;
      errorMessage.hidden = false;
      errorMessage.focus();
    } finally { button.disabled = false; }
  });
  form.addEventListener("submit", async event => {
    event.preventDefault();
    const button = form.querySelector('[type="submit"]');
    const errorMessage = document.querySelector("#workspace-error");
    errorMessage.hidden = true;
    button.disabled = true;
    try {
      const payload = Object.fromEntries(new FormData(form));
      const key = payload.key;
      delete payload.key;
      if (key === "default") delete payload.data_dir;
      await request(key ? `/api/workspaces/${encodeURIComponent(key)}` : createMode ? "/api/workspaces/create" : "/api/workspaces", {
        method: key ? "PUT" : "POST", headers: { "If-Match": data.config_revision }, body: JSON.stringify(payload),
      });
      notify(translateMessage("Workspace saved"));
      window.location.hash = "workspaces";
      window.location.reload();
    } catch (error) {
      errorMessage.textContent = error.message;
      errorMessage.hidden = false;
      errorMessage.focus();
    } finally {
      button.disabled = false;
    }
  });
  document.querySelectorAll("[data-edit-workspace]").forEach(button => button.addEventListener("click", () => {
    const workspace = data.workspaces.find(workspace => workspace.key === button.dataset.editWorkspace);
    form.querySelector('[name="workspace-mode"][value="register"]').checked = true;
    document.querySelector("#workspace-editor").open = true;
    form.elements.namedItem("key").value = workspace.key;
    updateWorkspaceMode(false);
    form.elements.namedItem("id").value = workspace.id;
    form.elements.namedItem("id").required = !workspace.is_default;
    const directory = form.elements.namedItem("data_dir");
    directory.value = workspace.data_dir;
    directory.readOnly = workspace.is_default;
    form.elements.namedItem("id").focus();
  }));
  form.querySelectorAll('[name="workspace-mode"]').forEach(option => option.addEventListener("change", () => {
    const create = option.value === "create";
    for (const name of ["key", "id", "data_dir"]) form.elements.namedItem(name).value = "";
    if (!create && data.current.key === "unregistered") form.elements.namedItem("data_dir").value = data.current.data_dir;
    form.elements.namedItem("id").required = true;
    form.elements.namedItem("data_dir").readOnly = false;
    updateWorkspaceMode(create);
    document.querySelector("#workspace-error").hidden = true;
    form.elements.namedItem("id").focus();
  }));
  document.querySelectorAll("[data-remove-workspace]").forEach(button => button.addEventListener("click", async () => {
    if (!window.confirm(translateMessage("Remove this workspace registration? Its inventory files will be kept."))) return;
    button.disabled = true;
    try {
      await request(`/api/workspaces/${encodeURIComponent(button.dataset.removeWorkspace)}`, { method: "DELETE", headers: { "If-Match": data.config_revision } });
      window.location.hash = "workspaces";
      window.location.reload();
    } catch (error) { notify(error.message, true); button.disabled = false; }
  }));
  document.querySelectorAll("[data-switch-workspace]").forEach(button => button.addEventListener("click", async () => {
    button.disabled = true;
    try {
      await request("/api/workspaces/switch", { method: "POST", body: JSON.stringify({ key: button.dataset.switchWorkspace }) });
      window.location.hash = `workspace-switched=${encodeURIComponent(button.dataset.switchWorkspace)}`;
      window.location.reload();
    } catch (error) {
      notify(error.message, true);
    } finally {
      button.disabled = false;
    }
  }));
  document.querySelector("#copy-workspace-config").addEventListener("click", () => copyText(data.codex_config));
}

async function renderBackups() {
  const backups = await request("/api/backups");
  if (state.section !== "backups") return;
  view.innerHTML = `
    <div class="view-heading"><div><h2>${htmlMessage("SQLite backups")}</h2><p>${htmlMessage("Keep the latest 14 daily backups. A manual backup is created before deleting records.")}</p></div></div>
    <div class="table-frame"><table><thead><tr><th>${htmlMessage("File")}</th><th>${htmlMessage("Type")}</th><th>${htmlMessage("Created")}</th><th>${htmlMessage("Size")}</th><th><span class="sr-only">${htmlMessage("Actions")}</span></th></tr></thead>
      <tbody>${backups.map(backupRow).join("")}</tbody></table>
      ${backups.length ? "" : `<div class="empty-state"><strong>${htmlMessage("No backups")}</strong><p>${htmlMessage("A daily backup is created after the local inventory starts.")}</p></div>`}
    </div>
    <div class="recovery-note"><h3>${htmlMessage("Recovery instructions")}</h3><p>${htmlMessage("Backups contain inventory passwords and are stored as plain text. Copy downloaded backups to another disk or a controlled storage location.")}</p><p>${htmlMessage("Before recovery, close the inventory app and run the README command")} <code>-restore</code> ${htmlMessage(". The database is checked before recovery. The current file is retained as")} <code>.pre-restore</code>。</p></div>
    <div class="recovery-note"><h3>${htmlMessage("WebView2 storage")}</h3><div id="webview2-storage"><p>${htmlMessage("Calculating usage…")}</p></div></div>`;
  const storagePanel = document.querySelector("#webview2-storage");
  try {
    const storage = await request("/api/webview2/storage");
    storagePanel.innerHTML = `<p>${htmlMessage("Current usage is {0} MiB, including the fixed user-data directory and legacy directories.", (storage.bytes / (1024 * 1024)).toFixed(1))}</p>
      <p class="mono">${escapeHTML(storage.directory)}</p>
      <p>${htmlMessage("Each launch reuses")} <code>profile/</code>${htmlMessage(". Usage above 500 MiB triggers a reminder, at least 30 days apart.")}</p>
      <p>${htmlMessage("Before cleanup, close desktop windows using this directory and wait for their WebView2 processes to exit. Move legacy process-ID folders to a controlled backup location, then reopen the app to verify.")}</p>
      <p>${htmlMessage("Rebuilding")} <code>profile/</code> ${htmlMessage("resets browser cache, configuration, and local storage. Limit cleanup to the WebView2 directory above.")}</p>`;
  } catch (error) {
    storagePanel.innerHTML = `<p class="form-error">${escapeHTML(error.message)}</p>`;
  }
}

async function renderAIAuthorization() {
  const [servers, applications, authorizations] = await Promise.all([
    request("/api/servers?q=&status="),
    request("/api/applications?q=&server_id="),
    request("/api/mcp/authorizations"),
  ]);
  if (state.section !== "ai-authorization") return;
  state.authorizationResources = [
    ...servers.map(resource => ({ resource, name: "server_ids", values: authorizationSearchValues(resource, "server_ids", applications) })),
    ...applications.map(resource => ({ resource, name: "application_ids", values: authorizationSearchValues(resource, "application_ids", applications) })),
  ];
  view.innerHTML = `
    <div class="view-heading"><div><h2>${htmlMessage("Temporary MCP credential authorization")}</h2><p>${htmlMessage("Select resources whose credentials may be read, then provide the generated code to the current agent.")}</p></div></div>
    <form id="mcp-authorization-form" class="authorization-form">
      <div class="authorization-layout">
        <section class="authorization-picker" data-display="${state.views.ai_authorization}" aria-labelledby="scope-title">
          <div class="panel-heading"><div><h3 id="scope-title">${htmlMessage("Select authorization resources")}</h3><p>${htmlMessage("Normal lists and search are available by default. Credentials are authorized per selected resource.")}</p></div><span class="selection-count" id="authorization-selection-count" role="status">${htmlMessage("0 selected")}</span></div>
          <div class="authorization-toolbar">
            <label class="authorization-search"><span class="sr-only">${htmlMessage("Find resources")}</span><input type="search" id="authorization-search" placeholder="${htmlMessage("Name, purpose, IP, location or linked application")}" autocomplete="off"></label>
            ${renderViewSwitcher("ai_authorization")}
          </div>
          <section class="authorization-resource-group" aria-labelledby="authorization-servers-title"><div class="authorization-group-heading"><h4 id="authorization-servers-title">${htmlMessage("Servers")} <span id="authorization-server-count">${htmlMessage("Showing {0} / {1}", servers.length, servers.length)}</span></h4><div class="authorization-selection-actions"><button class="text-button" type="button" data-select-servers="all">${htmlMessage("Select all matches")}</button><button class="text-button" type="button" data-select-servers="invert">${htmlMessage("Invert matching selection")}</button></div></div><div class="authorization-options">${servers.length ? servers.map((server) => authorizationOption(server, "server_ids")).join("") : `<p class="scope-empty">${htmlMessage("No servers. Add one from the Servers page.")}</p>`}</div></section>
          <section class="authorization-resource-group" aria-labelledby="authorization-applications-title"><div class="authorization-group-heading"><h4 id="authorization-applications-title">${htmlMessage("Applications")} <span id="authorization-application-count">${htmlMessage("Showing {0} / {1}", applications.length, applications.length)}</span></h4></div><div class="authorization-options">${applications.length ? applications.map((application) => authorizationOption(application, "application_ids")).join("") : `<p class="scope-empty">${htmlMessage("No applications. Add one from the Applications page.")}</p>`}</div></section>
          <p class="authorization-no-match" id="authorization-no-match" hidden>${htmlMessage("No matching resources. Adjust the search terms.")}</p>
        </section>
        <section class="authorization-review" aria-labelledby="authorization-review-title">
          <span class="review-icon" aria-hidden="true"><svg class="icon"><use href="#icon-key"/></svg></span>
          <h3 id="authorization-review-title">${htmlMessage("Generate temporary authorization")}</h3>
          <p>${htmlMessage("The agent can use the code to read usernames, passwords, keys, and other credentials for selected resources. Private access methods and notes are never provided.")}</p>
          <dl class="authorization-facts"><dt>${htmlMessage("Selected scope")}</dt><dd id="authorization-scope-summary">${htmlMessage("No resources selected")}</dd><dt>${htmlMessage("Access control")}</dt><dd>${htmlMessage("Can be revoked at any time")}</dd></dl>
          <details class="authorization-selected"><summary>${htmlMessage("Review selected resources")}</summary><ul id="authorization-selected-list"></ul></details>
          <label class="form-field"><span>${htmlMessage("Authorization duration, starting when generated")}</span><select name="duration" id="authorization-duration"><option value="15" selected>${htmlMessage("15 minutes")}</option><option value="60">${htmlMessage("1 hour")}</option><option value="360">${htmlMessage("6 hours")}</option><option value="720">${htmlMessage("12 hours")}</option><option value="custom">${htmlMessage("Custom minutes")}</option></select></label>
          <label class="form-field" id="authorization-custom-duration" hidden><span>${htmlMessage("Custom minutes (integer from 10 to 720)")}</span><input type="number" name="duration_minutes" min="10" max="720" step="1" value="15" disabled></label>
          <label class="form-field"><span>${htmlMessage("Authorization purpose (optional)")}</span><input name="label" placeholder="${htmlMessage("For example, troubleshoot an application connection")}" maxlength="80" autocomplete="off"></label>
          <p id="mcp-authorization-error" class="form-error" role="alert" tabindex="-1" hidden></p>
          <button class="button button-primary" id="generate-authorization" type="submit" ${state.authorizationPending ? "disabled" : ""}>${state.authorizationPending ? translateMessage("Generating…") : translateMessage("Generate code")}</button>
          <div id="mcp-authorization-result" class="authorization-result" role="status"><p>${htmlMessage("After generation, view and copy the code in the active authorization list. The code stays only in local program memory until expiry or revocation.")}</p></div>
        </section>
      </div>
    </form>
    <section class="authorization-history" aria-labelledby="authorization-history-title"><div class="panel-heading"><div><h3 id="authorization-history-title">${htmlMessage("Current active authorizations")}</h3><p>${htmlMessage("After revocation, the agent cannot use that code to read credentials.")}</p></div></div><div id="mcp-authorization-list">${authorizations.length ? authorizations.map(authorizationRow).join("") : `<p class="scope-empty">${htmlMessage("No active authorizations. After generation, view scopes and expiry here.")}</p>`}</div></section>`;
  bindViewSwitcher("ai_authorization", view.querySelector(".authorization-picker"));
  const form = document.querySelector("#mcp-authorization-form");
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    createMCPAuthorization();
  });
  form.addEventListener("change", updateAuthorizationSelection);
  document.querySelector("#authorization-duration").addEventListener("change", (event) => {
    const custom = event.target.value === "custom";
    const field = document.querySelector("#authorization-custom-duration");
    const input = field.querySelector("input");
    field.hidden = !custom;
    input.disabled = !custom;
    input.required = custom;
    if (custom) input.focus();
  });
  document.querySelector("#authorization-search").addEventListener("input", filterAuthorizationOptions);
  document.querySelectorAll("[data-select-servers]").forEach((button) => button.addEventListener("click", () => {
    document.querySelectorAll('.authorization-option input[name="server_ids"]').forEach((checkbox) => {
      if (checkbox.closest(".authorization-option").hidden) return;
      checkbox.checked = button.dataset.selectServers === "all" || !checkbox.checked;
    });
    updateAuthorizationSelection();
  }));
  document.querySelector("#mcp-authorization-list").addEventListener("click", (event) => {
    const button = event.target.closest("[data-revoke-authorization]");
    const confirm = event.target.closest("[data-confirm-revoke]");
    const cancel = event.target.closest("[data-cancel-revoke]");
    const copy = event.target.closest("[data-copy-authorization]");
    if (copy) copyText(copy.dataset.copyAuthorization);
    if (button) {
      button.hidden = true;
      const actions = button.nextElementSibling;
      actions.hidden = false;
      actions.querySelector("[data-cancel-revoke]").focus();
    }
    if (cancel) {
      const actions = cancel.parentElement;
      actions.hidden = true;
      actions.previousElementSibling.hidden = false;
      actions.previousElementSibling.focus();
    }
    if (confirm) revokeMCPAuthorization(confirm);
  });
  scheduleAuthorizationExpiry(authorizations);
}

function authorizationOption(resource, name) {
  const displayName = (name === "server_ids" ? resource.name_en : resource.name) || resource.id;
  const address = name === "server_ids" ? primaryServerAddress(resource) : "";
  return `<label class="authorization-option"><input type="checkbox" name="${name}" value="${escapeHTML(resource.id)}"><span class="authorization-resource"><span class="authorization-resource-identity"><strong>${escapeHTML(displayName)}</strong><small class="mono">ID ${escapeHTML(resource.id)}</small></span>${address ? `<small class="authorization-resource-address">${htmlMessage("Primary IP {0}", address)}</small>` : ""}${resource.purpose ? `<small class="authorization-resource-purpose">${htmlMessage("Purpose")} · ${escapeHTML(resource.purpose)}</small>` : ""}<small data-authorization-match hidden></small></span></label>`;
}

function authorizationSearchValues(resource, name, applications) {
  const values = inventorySearchValues(name === "server_ids" ? "servers" : "applications", resource);
  if (name === "server_ids") {
    for (const application of applications.filter(application => application.server_id === resource.id)) {
      values.push(["Linked application", inventorySearchValues("applications", application).map(([, value]) => value).join(" ")]);
    }
  }
  return values;
}

function authorizationMatches(values, terms) {
  return terms.every(term => values.some(([, value]) => searchTermMatches(value, term)));
}

function updateAuthorizationSelection() {
  const form = document.querySelector("#mcp-authorization-form");
  const servers = form.querySelectorAll('[name="server_ids"]:checked').length;
  const applications = form.querySelectorAll('[name="application_ids"]:checked').length;
  document.querySelector("#authorization-selection-count").textContent = translateMessage("{0} selected", servers + applications);
  document.querySelector("#authorization-scope-summary").textContent = servers + applications ? translateMessage("{0} servers · {1} applications", servers, applications) : translateMessage("No resources selected");
  document.querySelector("#mcp-authorization-error").hidden = true;
  document.querySelector("#authorization-selected-list").innerHTML = [...form.querySelectorAll('.authorization-option input:checked')].map(checkbox => {
    const option = checkbox.closest(".authorization-option");
    return `<li>${escapeHTML(option.querySelector("strong").textContent)} <small class="mono">${escapeHTML(checkbox.value)}</small></li>`;
  }).join("");
}

function filterAuthorizationOptions(event) {
  const terms = searchTerms(event.target.value);
  const counts = { server_ids: 0, application_ids: 0 };
  document.querySelectorAll(".authorization-option").forEach((option) => {
    const checkbox = option.querySelector("input");
    const entry = state.authorizationResources.find(entry => entry.name === checkbox.name && entry.resource.id === checkbox.value);
    option.hidden = !entry || !authorizationMatches(entry.values, terms);
    const hint = option.querySelector("[data-authorization-match]");
    const labels = entry ? [...new Set(entry.values.filter(([, value]) => terms.some(term => searchTermMatches(value, term))).map(([label]) => translateMessage(label)))] : [];
    hint.textContent = translateMessage("Matching fields: {0}", labels.join(", "));
    hint.hidden = !terms.length || !labels.length;
    if (!option.hidden) counts[checkbox.name] += 1;
  });
  document.querySelector("#authorization-no-match").hidden = !terms.length || counts.server_ids + counts.application_ids > 0;
  for (const [name, selector] of [["server_ids", "#authorization-server-count"], ["application_ids", "#authorization-application-count"]]) {
    const total = state.authorizationResources.filter(entry => entry.name === name).length;
    document.querySelector(selector).textContent = translateMessage("Showing {0} / {1}", counts[name], total);
  }
}

async function createMCPAuthorization() {
  const form = document.querySelector("#mcp-authorization-form");
  if (!form || state.authorizationPending) return;
  const formData = new FormData(form);
  const serverIDs = formData.getAll("server_ids");
  const applicationIDs = formData.getAll("application_ids");
  const errorMessage = document.querySelector("#mcp-authorization-error");
  const duration = formData.get("duration");
  const durationMinutes = Number(duration === "custom" ? formData.get("duration_minutes") : duration);
  if (!Number.isInteger(durationMinutes) || durationMinutes < 10 || durationMinutes > 720) {
    errorMessage.textContent = translateMessage("Authorization duration must be an integer from 10 to 720 minutes.");
    errorMessage.hidden = false;
    errorMessage.focus();
    return;
  }
  if (!serverIDs.length && !applicationIDs.length) {
    errorMessage.textContent = translateMessage("Select at least one server or application.");
    errorMessage.hidden = false;
    errorMessage.focus();
    return;
  }
  errorMessage.hidden = true;
  state.authorizationPending = true;
  const submitButton = form.querySelector('[type="submit"]');
  submitButton.disabled = true;
  submitButton.textContent = translateMessage("Generating…");
  try {
    const result = await request("/api/mcp/authorization", { method: "POST", body: JSON.stringify({ label: formData.get("label"), server_ids: serverIDs, application_ids: applicationIDs, duration_minutes: durationMinutes }) });
    if (!form.isConnected) {
      notify(translateMessage("Authorization generated. View and copy it in the active AI authorization list."));
      return;
    }
    const resultPanel = document.querySelector("#mcp-authorization-result");
    resultPanel.dataset.authorizationId = result.id;
    resultPanel.dataset.expiresAt = result.expires_at;
    resultPanel.innerHTML = `<h3>${htmlMessage("Authorization code generated")}</h3><p>${htmlMessage("This authorization includes {0} servers and {1} applications.", serverIDs.length, applicationIDs.length)}</p><code class="mono authorization-code">${escapeHTML(result.code)}</code><p>${htmlMessage("Expires {0}. Provide this code to the current agent.", formatDate(result.expires_at))}</p><p class="authorization-countdown" data-authorization-countdown="${escapeHTML(result.expires_at)}">${authorizationCountdownText(result.expires_at)}</p><button type="button" class="button button-secondary" id="copy-authorization"><svg class="icon" aria-hidden="true"><use href="#icon-copy"/></svg>${htmlMessage("Copy authorization code")}</button>`;
    resultPanel.querySelector("#copy-authorization").addEventListener("click", () => copyText(result.code));
    scheduleAuthorizationExpiry([{ expires_at: result.expires_at }]);
    await refreshAuthorizationList(form);
  } catch (error) {
    if (!form.isConnected) return;
    errorMessage.textContent = error.message;
    errorMessage.hidden = false;
  } finally {
    state.authorizationPending = false;
    submitButton.disabled = false;
    submitButton.textContent = translateMessage("Generate code");
    if (state.section === "ai-authorization") {
      const currentButton = document.querySelector("#generate-authorization");
      if (currentButton) {
        currentButton.disabled = false;
        currentButton.textContent = translateMessage("Generate code");
      }
    }
  }
}

async function refreshAuthorizationList(form) {
  try {
    const current = await request("/api/mcp/authorizations");
    if (!form?.isConnected) return;
    document.querySelector("#mcp-authorization-list").innerHTML = current.length ? current.map(authorizationRow).join("") : `<p class="scope-empty">${htmlMessage("No active authorizations.")}</p>`;
    scheduleAuthorizationExpiry(current);
  } catch (error) {
    if (form?.isConnected) notify(translateMessage("Failed to refresh the authorization list, {0}", error.message), true);
  }
}

function scheduleAuthorizationExpiry(authorizations) {
  if (state.authorizationTimer) window.clearTimeout(state.authorizationTimer);
  state.authorizationTimer = null;
  scheduleAuthorizationCountdown();
  if (!authorizations.length) return;
  const expires = Math.min(...authorizations.map((authorization) => new Date(authorization.expires_at).valueOf()));
  state.authorizationTimer = window.setTimeout(() => {
    if (state.section !== "ai-authorization") return;
    const result = document.querySelector("#mcp-authorization-result");
    if (result.dataset.expiresAt && new Date(result.dataset.expiresAt).valueOf() <= Date.now()) {
      result.innerHTML = `<p>${htmlMessage("The authorization code expired. Select resources and generate a new authorization.")}</p>`;
      delete result.dataset.expiresAt;
    }
    refreshAuthorizationList(document.querySelector("#mcp-authorization-form"));
  }, Math.max(0, expires - Date.now()) + 100);
}

function formatAuthorizationCountdown(expiresAt, now = Date.now()) {
  const remainingSeconds = Math.max(0, Math.ceil((new Date(expiresAt).valueOf() - now) / 1000));
  const hours = Math.floor(remainingSeconds / 3600);
  const minutes = Math.floor((remainingSeconds % 3600) / 60);
  const seconds = remainingSeconds % 60;
  return [hours, minutes, seconds].map((value) => String(value).padStart(2, "0")).join(":");
}

function authorizationCountdownText(expiresAt, now = Date.now()) {
  const expiry = new Date(expiresAt).valueOf();
  return !Number.isFinite(expiry) || expiry <= now
    ? translateMessage("Expired")
    : translateMessage("Remaining {0}", formatAuthorizationCountdown(expiresAt, now));
}

function updateAuthorizationCountdowns() {
  document.querySelectorAll("[data-authorization-countdown]").forEach((element) => {
    element.textContent = authorizationCountdownText(element.dataset.authorizationCountdown);
  });
}

function scheduleAuthorizationCountdown() {
  if (state.authorizationCountdownTimer) window.clearInterval(state.authorizationCountdownTimer);
  state.authorizationCountdownTimer = null;
  if (!document.querySelectorAll("[data-authorization-countdown]").length) return;
  updateAuthorizationCountdowns();
  state.authorizationCountdownTimer = window.setInterval(updateAuthorizationCountdowns, 1000);
}

function authorizationRow(authorization) {
  const scopes = authorization.scopes || [];
  const servers = scopes.filter(scope => scope.kind === "server").length;
  const applications = scopes.filter(scope => scope.kind === "application").length;
  return `<article class="authorization-row">
    <div class="authorization-grant-heading"><div><h4>${escapeHTML(authorization.label || translateMessage("Unnamed authorization"))}</h4><p>${htmlMessage("{0} servers · {1} applications", servers, applications)}</p></div><span class="authorization-countdown" data-authorization-countdown="${escapeHTML(authorization.expires_at)}">${authorizationCountdownText(authorization.expires_at)}</span></div>
    <p>${htmlMessage("Expires at {0}", formatDate(authorization.expires_at))}</p>
    <details class="authorization-scope-details"><summary>${htmlMessage("Review selected resources")}</summary><ul>${scopes.map(scope => `<li><span>${htmlMessage(scope.kind === "server" ? "Servers" : "Applications")}</span><div><strong>${escapeHTML(scope.name)}</strong><small class="mono">${escapeHTML(scope.id)}</small></div></li>`).join("") || `<li>${htmlMessage("Scope deleted")}</li>`}</ul></details>
    <div class="authorization-grant-footer"><div class="authorization-grant-code">${authorization.code ? `<code class="mono authorization-code">${escapeHTML(authorization.code)}</code><button class="text-button" type="button" data-copy-authorization="${escapeHTML(authorization.code)}">${htmlMessage("Copy authorization code")}</button>` : `<small>${htmlMessage("The code is available only in the GUI process that created it.")}</small>`}</div>
    <div><button class="text-button text-danger" type="button" data-revoke-authorization>${htmlMessage("Revoke")}</button><div class="authorization-revoke-actions" hidden><button class="text-button" type="button" data-cancel-revoke>${htmlMessage("Cancel")}</button><button class="text-button text-danger" type="button" data-confirm-revoke="${escapeHTML(authorization.id)}">${htmlMessage("Confirm revoke")}</button></div></div></div>
  </article>`;
}

async function revokeMCPAuthorization(button) {
  const id = button.dataset.confirmRevoke;
  button.disabled = true;
  try {
    await request(`/api/mcp/authorizations/${encodeURIComponent(id)}`, { method: "DELETE" });
    notify(translateMessage("Authorization revoked"));
    const form = document.querySelector("#mcp-authorization-form");
    const result = document.querySelector("#mcp-authorization-result");
    if (result?.dataset.authorizationId === id) {
      result.innerHTML = `<p>${htmlMessage("This authorization was revoked. Select resources and generate a new authorization.")}</p>`;
      delete result.dataset.expiresAt;
      delete result.dataset.authorizationId;
    }
    if (form) await refreshAuthorizationList(form);
  } catch (error) {
    notify(error.message, true);
  } finally {
    button.disabled = false;
  }
}

function backupRow(backup) {
  return `<tr><td><strong class="mono">${escapeHTML(backup.name)}</strong></td><td>${backup.kind === "daily" ? translateMessage("Daily") : translateMessage("Manual")}</td><td>${escapeHTML(formatDate(backup.created_at))}</td><td>${formatBytes(backup.size)}</td><td><a class="text-button" href="/api/backups/${encodeURIComponent(backup.name)}" download>${htmlMessage("Download")}</a></td></tr>`;
}

async function createBackup() {
  await request("/api/backups", { method: "POST" });
  notify(translateMessage("Backup created and passed the integrity check"));
  await refreshSummary();
  await renderBackups();
}

async function previewImport(event) {
  event.preventDefault();
  const formData = new FormData(event.currentTarget);
  const preview = await request("/api/import/preview", { method: "POST", body: formData });
  state.pendingImportToken = preview.token;
  const warnings = preview.warnings.map((warning) => `<li>${escapeHTML(translateError(warning))}</li>`).join("");
  const servers = preview.servers.map((server) => `<tr><td><strong>${escapeHTML(server.name_en)}</strong>${server.name_zh ? `<small>${escapeHTML(server.name_zh)}</small>` : ""}</td><td class="mono">${escapeHTML(server.id)}</td><td>${escapeHTML(server.status)}</td><td>${escapeHTML(server.public_ipv4 || "—")}</td></tr>`).join("");
  const applications = preview.applications.map((application) => `<tr><td>${escapeHTML(application.name)}</td><td class="mono">${escapeHTML(application.id)}</td><td>${escapeHTML(application.server_id || translateMessage("Unlinked"))}</td><td>${escapeHTML(application.url || "—")}</td></tr>`).join("");
  document.querySelector("#import-result").innerHTML = `
    <div class="import-preview">
      <div class="preview-heading"><strong>${htmlMessage("Preview")}</strong><span>${htmlMessage("{0} servers · {1} applications", preview.server_count, preview.application_count)}</span></div>
      <p class="form-note">${htmlMessage("The table shows source IDs from the workbook. After confirmation, the program generates IDs and remaps server hierarchy and application links.")}</p>
      ${warnings ? `<ul class="warning-list">${warnings}</ul>` : ""}
      <details><summary>${htmlMessage("Servers ({0})", preview.server_count)}</summary><div class="preview-table"><table><thead><tr><th>${htmlMessage("Name")}</th><th>${htmlMessage("Source ID")}</th><th>${htmlMessage("Status")}</th><th>${htmlMessage("Public IPv4")}</th></tr></thead><tbody>${servers}</tbody></table></div></details>
      <details><summary>${htmlMessage("Applications ({0})", preview.application_count)}</summary><div class="preview-table"><table><thead><tr><th>${htmlMessage("Name")}</th><th>${htmlMessage("Source ID")}</th><th>${htmlMessage("Source server ID")}</th><th>${htmlMessage("Access address")}</th></tr></thead><tbody>${applications}</tbody></table></div></details>
      <div class="modal-actions"><button class="button button-secondary" id="cancel-import" type="button">${htmlMessage("Cancel preview")}</button><button class="button button-primary" id="commit-import" type="button">${htmlMessage("Confirm import")}</button></div>
    </div>`;
  document.querySelector("#cancel-import").addEventListener("click", () => {
    state.pendingImportToken = "";
    document.querySelector("#import-result").replaceChildren();
  });
  document.querySelector("#commit-import").addEventListener("click", commitImport);
}

async function commitImport() {
  if (!state.pendingImportToken) return;
  const result = await request("/api/import/commit", {
    method: "POST", body: JSON.stringify({ token: state.pendingImportToken }),
  });
  state.pendingImportToken = "";
  document.querySelector("#import-result").innerHTML = `<div class="success-panel"><strong>${htmlMessage("Import complete")}</strong><p>${htmlMessage("Added {0} servers and {1} applications. Skipped {2} records.", result.servers_added, result.applications_added, result.skipped)}</p></div>`;
  notify(translateMessage("Workbook data imported"));
  await refreshSummary();
}

function openModal(title, formID, body) {
  modalState.opener = document.activeElement;
  modalContent.innerHTML = `<form id="${formID}" class="record-form"><div class="modal-heading"><div><p class="eyebrow">${htmlMessage("INFRASTRUCTURE INVENTORY")}</p><h2 id="modal-title">${escapeHTML(translateMessage(title))}</h2><p class="modal-unsaved" data-modal-unsaved hidden>${htmlMessage("Unsaved")}</p></div><div class="modal-heading-actions"><button class="button button-secondary modal-expand" type="button" data-expand-modal aria-pressed="false">${htmlMessage("Expand")}</button><button class="icon-button" type="button" data-close aria-label="${htmlMessage("Close")}">×</button></div></div>${body}</form>`;
  bindModalForm(modalContent.querySelector("form"));
  modal.showModal();
  modalContent.querySelectorAll("[data-close]").forEach((button) => button.addEventListener("click", requestModalClose));
  modalContent.querySelector("[data-expand-modal]").addEventListener("click", toggleModalSize);
  bindSecretControls(modalContent);
}

function formSnapshot(form) {
  if (!form?.elements) return "";
  return JSON.stringify(Array.from(form.elements)
    .filter((control) => control.name)
    .map((control) => ({
      name: control.name,
      type: control.type || "",
      value: control.type === "checkbox" || control.type === "radio"
        ? Boolean(control.checked)
        : String(control.value ?? ""),
    })));
}

function updateModalDirtyState() {
  if (!modalState.form) return;
  modalState.isDirty = formSnapshot(modalState.form) !== modalState.initialSnapshot;
  const indicator = modal.querySelector("[data-modal-unsaved]");
  if (indicator) indicator.hidden = !modalState.isDirty;
}

function bindModalForm(form) {
  modalState.form = form;
  modalState.lastEditingControl = null;
  modalState.initialSnapshot = formSnapshot(form);
  modalState.isDirty = false;
  form.addEventListener("focusin", (event) => {
    if (event.target.matches('input:not([type="button"]):not([type="submit"]), select, textarea')) {
      modalState.lastEditingControl = event.target;
    }
  });
  form.addEventListener("input", updateModalDirtyState);
  form.addEventListener("change", updateModalDirtyState);
}

function toggleModalSize(event) {
  const expanded = modal.classList.toggle("is-expanded");
  event.currentTarget.ariaPressed = String(expanded);
  event.currentTarget.textContent = expanded ? translateMessage("Restore") : translateMessage("Expand");
  event.currentTarget.title = expanded ? translateMessage("Restore edit window size") : translateMessage("Expand edit window");
}

function closeDiscardDialog() {
  if (discardDialog?.open) discardDialog.close();
}

function keepEditing() {
  const control = modalState.lastEditingControl;
  const selection = control?.selectionStart == null ? null : [control.selectionStart, control.selectionEnd, control.selectionDirection];
  closeDiscardDialog();
  if (!control || !modalState.form?.contains(control) || control.disabled || !control.getClientRects().length) return;
  control.focus({ preventScroll: true });
  if (selection) control.setSelectionRange(...selection);
}

function discardChanges() {
  closeDiscardDialog();
  modalState.isDirty = false;
  closeModal();
}

function requestModalClose() {
  if (!modal.open) return;
  if (modalState.form?.querySelector('[type="submit"]')?.disabled) return;
  if (!modalState.isDirty) {
    closeModal();
    return;
  }
  if (discardDialog?.showModal) {
    if (!discardDialog.open) discardDialog.showModal();
    discardDialog.querySelector("[data-keep-editing]")?.focus();
    return;
  }
  if (window.confirm(translateMessage("Discard unsaved changes? Your entered changes will be lost."))) discardChanges();
  else keepEditing();
}

function bindSecretControls(container) {
  container.querySelectorAll("[data-secret-action]").forEach((button) => {
    button.addEventListener("click", async () => {
      const input = container.querySelector(`[name="${CSS.escape(button.dataset.secretName)}"]`);
      if (!input) return;
      if (button.dataset.secretAction === "toggle") {
        const visible = input.type === "text";
        input.type = visible ? "password" : "text";
        button.textContent = visible ? translateMessage("Show") : translateMessage("Hide");
        return;
      }
      if (!input.value) {
        notify(translateMessage("There is nothing to copy"), true);
        return;
      }
      try {
        await navigator.clipboard.writeText(input.value);
      } catch {
        const temporary = document.createElement("textarea");
        temporary.value = input.value;
        temporary.style.position = "fixed";
        temporary.style.opacity = "0";
        container.appendChild(temporary);
        temporary.select();
        const copied = document.execCommand("copy");
        temporary.remove();
        if (!copied) {
          notify(translateMessage("Copy failed. Select and copy the text manually."), true);
          return;
        }
      }
      const originalText = button.textContent;
      button.textContent = translateMessage("Copied");
      window.setTimeout(() => { button.textContent = originalText; }, 1400);
    });
  });
}

function closeModal() {
  releaseModalWriter();
  if (modal.open) modal.close();
}

function releaseModalWriter() {
  const writer = modalState.writer;
  modalState.writer = null;
  if (writer) state.releasingWriter = releaseWriter(writer).catch(error => notify(error.message, true));
}

document.querySelectorAll(".nav-item").forEach((button) => button.addEventListener("click", () => setSection(button.dataset.section)));
document.querySelector("#workspace-switcher").addEventListener("click", () => setSection("workspaces"));
document.querySelector("#workspace-context").addEventListener("click", () => setSection("workspaces"));
document.querySelector("#primary-action").addEventListener("click", () => {
  if (state.section === "servers") editServer();
  if (state.section === "applications") editApplication();
  if (state.section === "backups") createBackup();
});
modal.addEventListener("click", (event) => {
  if (event.target === modal && !modal.classList.contains("is-expanded")) requestModalClose();
});
modal.addEventListener("cancel", (event) => {
  event.preventDefault();
  requestModalClose();
});
modal.addEventListener("close", () => {
  releaseModalWriter();
  closeDiscardDialog();
  modal.classList.remove("is-expanded");
  modalContent.replaceChildren();
  const opener = modalState.opener;
  modalState.form = null;
  modalState.lastEditingControl = null;
  modalState.initialSnapshot = "";
  modalState.isDirty = false;
  modalState.opener = null;
  opener?.focus?.();
});

discardDialog?.addEventListener("click", (event) => {
  if (event.target === discardDialog) keepEditing();
});
discardDialog?.addEventListener("cancel", (event) => {
  event.preventDefault();
  keepEditing();
});
discardDialog?.querySelector?.("[data-keep-editing]")?.addEventListener("click", keepEditing);
discardDialog?.querySelector?.("[data-discard-changes]")?.addEventListener("click", discardChanges);

setupLocaleSelector();
localizeStaticUI();
document.addEventListener?.("invalid", event => localizeValidation(event.target), true);
document.addEventListener?.("input", event => event.target.setCustomValidity?.(""));
document.addEventListener?.("keydown", handleFormKeydown);
async function startApplication() {
  await refreshSummary();
  setSection(window.location.hash === "#workspaces" ? "workspaces" : "servers");
  const switchedWorkspace = new URLSearchParams(window.location.hash.slice(1)).get("workspace-switched");
  if (switchedWorkspace) {
    window.history.replaceState(null, "", window.location.pathname + window.location.search);
    if (switchedWorkspace === state.summary?.workspace?.key) {
      notify(translateMessage("Switched to workspace {0}", workspaceDisplayName(state.summary.workspace)), false, 4000);
    }
  }
  checkWebView2StorageReminder();
}
startApplication();
