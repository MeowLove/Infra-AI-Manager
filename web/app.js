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
    const error = new Error(translateError(payload.error || `请求失败（${response.status}）`));
    error.status = response.status;
    throw error;
  }
  return payload;
}

function notify(message, isError = false) {
  toast.textContent = isError ? translateError(message) : translateMessage(message);
  toast.classList.toggle("is-error", isError);
  toast.classList.add("is-visible");
  window.clearTimeout(notify.timer);
  notify.timer = window.setTimeout(() => toast.classList.remove("is-visible"), 3600);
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
      document.querySelector("#workspace-context").title = workspace.data_dir;
      document.title = ["Infra AI Manager", name, workspace.description].filter(Boolean).join(" · ");
    }
    document.querySelector("#app-version").textContent = summary.version || "";
    document.querySelector("#server-count").textContent = summary.servers;
    document.querySelector("#application-count").textContent = summary.applications;
    document.querySelector("#backup-summary").textContent = summary.latest_backup
      ? `${formatDate(summary.latest_backup.created_at)} · ${formatBytes(summary.latest_backup.size)}`
      : translateMessage("尚无备份");
    document.querySelector("#connection-state").textContent = translateMessage("本机服务已连接");
    document.querySelector("#connection-dot").classList.add("is-online");
  } catch (error) {
    document.querySelector("#connection-state").textContent = translateMessage("连接失败");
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
    servers: [translateMessage("服务器"), translateMessage("新增服务器")],
    applications: [translateMessage("应用"), translateMessage("新增应用")],
    "ai-authorization": [translateMessage("AI 授权"), translateMessage("生成授权码")],
    backups: [translateMessage("备份/恢复"), translateMessage("立即备份")],
    workspaces: [translateMessage("工作区"), ""],
  };
  document.querySelector("#page-title").textContent = titles[section][0];
  const primaryAction = document.querySelector("#primary-action");
  primaryAction.textContent = titles[section][1];
  primaryAction.hidden = section === "ai-authorization" || section === "workspaces";
  document.querySelector("#summary-strip").hidden = section === "ai-authorization" || section === "workspaces";
  const descriptions = {
    servers: translateMessage("集中管理服务器、连接方式与部署信息。"),
    applications: translateMessage("关联基础设施，整理应用访问与部署信息。"),
    "ai-authorization": translateMessage("选择资源，为当前 Agent 开放短时凭据访问。"),
    backups: translateMessage("保存台账快照，管理数据恢复与本地存储。"),
    workspaces: translateMessage("登记独立台账目录，打开工作区并配置 MCP。"),
  };
  document.querySelector("#page-description").textContent = descriptions[section];
  renderSection();
}

async function checkWebView2StorageReminder() {
  try {
    const storage = await request("/api/webview2/storage-reminder", { method: "POST" });
    if (!storage.reminder_due) return;
    const reminder = document.querySelector("#storage-reminder");
    reminder.innerHTML = `<p>${translateMessage("WebView2 存储已占用 {0} MiB，超过 500 MiB，建议检查并按需清理。相同提醒至少间隔 30 天。").replace("{0}", (storage.bytes / (1024 * 1024)).toFixed(1))}</p>
      <div class="storage-reminder-actions"><button class="button button-secondary" type="button" data-storage-details>${translateMessage("查看存储与清理指引")}</button><button class="text-button" type="button" data-dismiss-storage>${translateMessage("暂时忽略")}</button></div>`;
    reminder.hidden = false;
    reminder.querySelector("[data-storage-details]").addEventListener("click", () => {
      setSection("backups");
      reminder.hidden = true;
    });
    reminder.querySelector("[data-dismiss-storage]").addEventListener("click", () => { reminder.hidden = true; });
  } catch (error) {
    console.warn(translateMessage("WebView2 存储提醒检查失败"), error.message);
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
    view.innerHTML = `<div class="empty-state"><strong>${htmlMessage("读取失败")}</strong><p>${escapeHTML(error.message)}</p></div>`;
  }
}

const inventoryListConfig = {
  servers: {
    filters: [["status", "状态"], ["environment", "环境"], ["tags", "标签"], ["type", "类型"], ["provider", "服务商"], ["region", "地区 / 机房"], ["rack_position", "机柜位置"]],
    sorts: [["name_en", "英文名称"], ["name_zh", "中文名称"], ["status", "状态"], ["type", "类型"], ["provider", "服务商"], ["region", "地区 / 机房"], ["rack_position", "机柜位置"], ["operating_system", "操作系统"], ["updated_at", "最近更新"]],
    searchFields: { name_en: "英文名称", name_zh: "中文名称", id: "ID", purpose: "用途", provider: "服务商", region: "地区 / 机房", rack_position: "机柜位置", serial_number: "序列号", mac_address: "MAC 地址", purchase_warranty_info: "采购与保修", public_ipv4: "公网 IPv4", public_ipv6: "公网 IPv6", private_ip: "内网 IP", status: "状态", type: "类型", operating_system: "系统", os_version: "系统版本", owner: "负责人" },
    placeholder: "名称、IP、序列号、MAC、位置或用途",
    emptyTitle: "暂无服务器",
    emptyHint: "导入现有 Excel 台账，或新增第一台服务器。",
  },
  applications: {
    filters: [["status", "状态"], ["environment", "环境"], ["tags", "标签"], ["server_id", "所属服务器"], ["deployment_mode", "部署方式"]],
    sorts: [["name", "应用名称"], ["status", "状态"], ["server_name_en", "服务器英文名"], ["server_name_zh", "服务器中文名"], ["deployment_mode", "部署方式"], ["updated_at", "最近更新"]],
    searchFields: { name: "应用名称", id: "ID", purpose: "用途", url: "访问地址", port: "端口", server_id: "所属服务器 ID", server_name_en: "服务器英文名", server_name_zh: "服务器中文名", status: "状态", deployment_mode: "部署方式", platform: "平台 / 镜像版本" },
    placeholder: "名称、用途、地址、端口或服务器",
    emptyTitle: "暂无应用",
    emptyHint: "可以新增应用并关联服务器。",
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
      .sort(inventoryCollator.compare).map(tag => [tag, tag || translateMessage("未填写")]);
  }
  const choices = new Map();
  for (const record of records) {
    const value = String(record[field] ?? "");
    const label = field === "server_id"
      ? (value ? `${record.server_name_en} / ${record.server_name_zh} (${value})` : translateMessage("未关联服务器"))
      : (value ? inventoryValueLabel(field, value) : translateMessage("未填写"));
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
  const directionLabel = options.direction === "desc" ? translateMessage("降序") : translateMessage("升序");
  const indicator = active ? (options.direction === "desc" ? "↓" : "↑") : "↕";
  return `<th aria-sort="${active ? (options.direction === "desc" ? "descending" : "ascending") : "none"}"><button class="inventory-sort-header" type="button" data-sort-field="${field}" data-sort-label="${htmlMessage("按{0}", sortLabel)}" aria-label="${htmlMessage("按{0}排序{1}", sortLabel, active ? translateMessage("，当前{0}", directionLabel) : "")}"><span>${htmlMessage(label)}</span><span class="sort-indicator" data-sort-indicator aria-hidden="true">${indicator}</span></button></th>`;
}

function renderInventoryControls(section, records) {
  const config = inventoryListConfig[section];
  const options = state.listOptions[section] ||= defaultInventoryOptions(section);
  const filters = config.filters.map(([field, label]) => {
    const choices = inventoryFilterChoices(records, field);
    // Retain an active filter after its last matching record is edited or deleted.
    if (options[field] !== null && !choices.some(([value]) => value === options[field])) {
      choices.push([options[field], options[field] || (field === "server_id" ? translateMessage("未关联服务器") : translateMessage("未填写"))]);
    }
    return `<label class="filter-field"><span>${htmlMessage(label)}</span><select name="${field}">
      <option value="">${htmlMessage("全部")}</option>${choices.map(([value, text]) => `<option value="${escapeHTML(JSON.stringify(value))}"${options[field] === value ? " selected" : ""}>${escapeHTML(text)}</option>`).join("")}
    </select></label>`;
  }).join("");
  const activeFilterCount = config.filters.filter(([field]) => options[field] !== null).length;
  const hasActiveOptions = Boolean(options.q || activeFilterCount || options.sort !== config.sorts[0][0] || options.direction !== "asc");
  return `<form class="filter-bar inventory-controls" id="inventory-filter" aria-label="${htmlMessage("{0}筛选与排序", section === "servers" ? translateMessage("服务器") : translateMessage("应用"))}">
    <div class="inventory-toolbar">
      <label class="search-field"><span>${htmlMessage("搜索")}</span><input name="q" type="search" value="${escapeHTML(options.q)}" placeholder="${htmlMessage(config.placeholder)}" autocomplete="off"></label>
      <button class="button button-secondary inventory-filter-toggle" type="button" data-toggle-filters aria-expanded="false" aria-controls="inventory-filters"><span>${htmlMessage("筛选")}</span><span class="filter-count" data-inventory-filter-count${activeFilterCount ? "" : " hidden"}>${activeFilterCount || ""}</span></button>
      <label class="filter-field inventory-sort-field"><span>${htmlMessage("排序")}</span><select name="sort">${config.sorts.map(([field, label]) => `<option value="${field}"${options.sort === field ? " selected" : ""}>${htmlMessage(label)}</option>`).join("")}</select></label>
      <input type="hidden" name="direction" value="${options.direction}">
      <button class="button button-secondary inventory-sort-direction" type="button" data-toggle-direction aria-label="${htmlMessage("切换为{0}", options.direction === "desc" ? translateMessage("升序") : translateMessage("降序"))}" title="${htmlMessage("当前{0}", options.direction === "desc" ? translateMessage("降序") : translateMessage("升序"))}">${options.direction === "desc" ? "↓" : "↑"}</button>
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
    return `<button class="filter-chip" type="button" data-remove-filter="${field}" aria-label="${htmlMessage("移除{0}筛选：{1}", translateMessage(label), value)}"><span>${htmlMessage(label)}：${escapeHTML(value)}</span><span aria-hidden="true">×</span></button>`;
  });
  if (!inventoryHasActiveOptions(section, options)) return "";
  return `${chips.join("")}<button class="clear-inventory-filters" type="reset">${htmlMessage("清除全部")}</button>`;
}

function selectInventoryRecords(section, records, options) {
  const config = inventoryListConfig[section];
  const terms = searchTerms(options.q);
  const selected = records.filter((record) => {
    if (!config.filters.every(([field]) => options[field] === null || (field === "tags"
      ? (record.tags?.length ? record.tags : [""]).includes(options[field])
      : String(record[field] ?? "") === options[field]))) return false;
    if (!terms.length) return true;
    const values = inventorySearchValues(section, record);
    return terms.every((term) => values.some(([, value]) => value.toLowerCase().includes(term)));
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
  return [...new Set(query.trim().toLowerCase().split(/\s+/).filter(Boolean))];
}

function inventorySearchValues(section, record) {
  const values = Object.entries(inventoryListConfig[section].searchFields).map(([field, label]) => [label, String(record[field] ?? "")]);
  values.push([translateMessage("环境"), record.environment || ""], [translateMessage("标签"), (record.tags || []).join(" ")]);
  values.push([translateMessage("本地资料引用"), (record.references || []).map(reference => `${reference.label} ${reference.path}`).join(" ")]);
  if (section === "servers") {
    for (const method of record.access_methods || []) {
      values.push([translateMessage("访问方式"), [method.protocol, method.auth_mode, method.host, method.port].join(" ")]);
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
    .filter(([, value]) => hiddenTerms.some((term) => value.toLowerCase().includes(term))).map(([label]) => label));
  return labels.size ? `<small class="inventory-match">${htmlMessage("匹配字段：{0}", [...labels].map(label => translateMessage(label)).join(", "))}</small>` : "";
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
      ? `<strong>${htmlMessage("没有匹配项")}</strong><p>${htmlMessage("请调整搜索词、筛选条件，或点击清除全部。")}</p>`
      : `<strong>${htmlMessage(config.emptyTitle)}</strong><p>${htmlMessage(config.emptyHint)}</p>`;
    view.querySelector("#inventory-count").textContent = translateMessage("显示 {0} / {1} 条", selected.length, records.length);
    const filterCount = config.filters.filter(([field]) => options[field] !== null).length;
    const filterCountElement = form.querySelector("[data-inventory-filter-count]");
    filterCountElement.textContent = filterCount || "";
    filterCountElement.hidden = filterCount === 0;
    const chips = form.querySelector("[data-inventory-chips]");
    chips.innerHTML = renderInventoryActiveFilters(section, records, options);
    chips.hidden = !chips.innerHTML;
    const directionButton = form.querySelector("[data-toggle-direction]");
    const directionLabel = options.direction === "desc" ? translateMessage("降序") : translateMessage("升序");
    directionButton.textContent = options.direction === "desc" ? "↓" : "↑";
    directionButton.setAttribute("aria-label", translateMessage("切换为{0}", options.direction === "desc" ? translateMessage("升序") : translateMessage("降序")));
    directionButton.title = translateMessage("当前{0}", directionLabel);
    table.querySelectorAll("[data-sort-field]").forEach((button) => {
      const active = button.dataset.sortField === options.sort;
      const header = button.closest("th");
      const indicator = button.querySelector("[data-sort-indicator]");
      header.setAttribute("aria-sort", active ? (options.direction === "desc" ? "descending" : "ascending") : "none");
      indicator.textContent = active ? (options.direction === "desc" ? "↓" : "↑") : "↕";
      button.setAttribute("aria-label", translateMessage("{0}排序{1}", button.dataset.sortLabel, active ? translateMessage("，当前{0}", directionLabel) : ""));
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
      <div><h2>${htmlMessage("服务器清单")}</h2><p>${htmlMessage("输入即搜索，可组合筛选并调整排序。")}</p></div>${renderViewSwitcher("servers")}
    </div>
    ${renderInventoryControls("servers", records)}
    <div class="table-frame inventory-display" data-display="${state.views.servers}">
      <table>
        <thead><tr>${inventorySortHeader("servers", "name_en", translateMessage("服务器"), translateMessage("服务器英文名称"))}${inventorySortHeader("servers", "status", translateMessage("状态"))}<th>${htmlMessage("首选连接")}</th><th>${htmlMessage("IP 地址")}</th><th>${htmlMessage("用途")}</th>${inventorySortHeader("servers", "type", translateMessage("类型"))}${inventorySortHeader("servers", "operating_system", translateMessage("系统"))}<th><span class="sr-only">${htmlMessage("操作")}</span></th></tr></thead>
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
  const primaryAuthMode = primary?.protocol === "SSH" ? translateMessage(sshAuthModeLabels[primary.auth_mode] || "认证方式未指定") : "";
  return `<tr>
    <td data-label="${htmlMessage("服务器")}"><strong>${inventoryHighlight(server.name_en, terms)}</strong>${server.name_zh ? `<small>${inventoryHighlight(server.name_zh, terms)}</small>` : ""}<small class="mono">${inventoryHighlight(server.id, terms)}</small>${inventoryMatchHint("servers", server, terms, [server.name_en, server.name_zh, server.id])}</td>
    <td data-label="${htmlMessage("状态")}">${statusChip(server.status)}${resourceBadges(server, terms)}</td>
    <td data-label="${htmlMessage("首选连接")}" class="connection-cell"><span class="mono connection-summary">${inventoryHighlight(primaryCommand || translateMessage("未设置首选连接"), terms)}</span>${primary ? `<small>${escapeHTML(primary.protocol)}${primaryAuthMode ? ` · ${escapeHTML(primaryAuthMode)}` : ""}${methods ? ` · ${escapeHTML(methods)}` : ""}</small>` : ""}${primaryCommand && isSSHKeyOnly(primary) ? `<small>${htmlMessage(sshKeyPathHint)}</small>` : ""}</td>
    <td data-label="${htmlMessage("IP 地址")}" class="mono">${inventoryHighlight(address, terms)}</td>
    <td data-label="${htmlMessage("用途")}">${inventoryHighlight(server.purpose || "—", terms)}</td>
    <td data-label="${htmlMessage("类型")}">${inventoryHighlight(inventoryValueLabel("type", server.type) || translateMessage("未标记类型"), terms)}</td>
    <td data-label="${htmlMessage("系统")}">${inventoryHighlight(server.operating_system || "—", terms)}<small>${inventoryHighlight(server.os_version || "", terms)}</small></td>
    <td data-label="${htmlMessage("操作")}" class="table-actions"><button class="text-button" type="button" data-server-applications="${escapeHTML(server.id)}">${htmlMessage("应用 ({0})", server.application_count || 0)}</button>${primaryCommand ? `<button class="text-button" type="button" data-copy-text="${escapeHTML(primaryCommand)}" aria-label="${htmlMessage("复制首选连接信息")}">${htmlMessage("复制连接")}</button>` : ""}<button class="text-button" type="button" data-edit-server="${escapeHTML(server.id)}">${htmlMessage("详情 / 编辑")}</button><button class="text-button text-danger" type="button" data-delete-server="${escapeHTML(server.id)}">${htmlMessage("删除")}</button></td>
  </tr>`;
}

function resourceBadges(record, terms) {
  const labels = [record.environment, ...(record.tags || [])].filter(Boolean);
  return `<div class="resource-badges">${labels.map(label => `<span class="resource-badge">${inventoryHighlight(label, terms)}</span>`).join("")}${record.writer_active ? `<span class="resource-badge">${htmlMessage("编辑中")}</span>` : ""}</div>`;
}

const sshAuthModeLabels = {
  password: "仅密码",
  key: "仅密钥",
  password_and_key: "密码 + 密钥",
};

const sshKeyPathHint = "请将 <私钥路径> 替换为本机私钥文件的路径。";

function isSSHKeyOnly(method) {
  return method?.protocol === "SSH" && method.auth_mode === "key";
}

function statusChip(status) {
  const active = status === "在用" || status === "运行中";
  return `<span class="status-chip${active ? " status-active" : ""}">${escapeHTML(status ? inventoryValueLabel("status", status) : translateMessage("未标记"))}</span>`;
}

function inventoryValueLabel(field, value) {
  const choices = field === "status" ? ["在用", "运行中", "维护中", "已停用", "已销毁", "未知"]
    : field === "type" ? serverFieldGroups[0].fields.find(([name]) => name === "type")[3] : [];
  return choices.includes(value) ? translateMessage(value) : value;
}

const serverFieldGroups = [
  { title: "基本信息", fields: [
    ["name_en", "服务器名称（英文）", "required"], ["name_zh", "服务器名称（中文）", "required"],
    ["status", "状态", "select", ["在用", "维护中", "已停用", "已销毁", "未知"]],
    ["type", "类型", "select", ["云服务器", "物理服务器", "虚拟机", "网络设备", "个人电脑", "其他"]],
    ["purpose", "用途", "textarea"], ["environment", "环境"], ["tags", "标签", "tags"], ["primary_ip_type", "主要 IP 类型", "select", [["ipv4", "公网 IPv4"], ["ipv6", "公网 IPv6"], ["private", "内网 IP"]]],
  ] },
  { title: "地址与位置", fields: [
    ["public_ipv4", "公网 IPv4"], ["public_ipv6", "公网 IPv6"], ["private_ip", "内网 IP"],
    ["provider", "服务商"], ["region", "地区 / 机房"], ["rack_position", "机柜位置"],
    ["owner", "负责人"], ["host_server_id", "宿主服务器", "server-select"],
  ] },
  { title: "资产信息", fields: [
    ["serial_number", "序列号"], ["mac_address", "MAC 地址"],
    ["purchase_warranty_info", "采购与保修信息", "textarea"],
  ] },
  { title: "系统与资源", fields: [
    ["operating_system", "操作系统"], ["os_version", "系统版本"],
    ["cpu_model", "CPU 型号"], ["cpu", "CPU 核心数"],
    ["memory_mb", "内存（MB）"], ["disk_gb", "磁盘（GB）"],
  ] },
  { title: "运维补充", fields: [
    ["backup_location", "备份位置", "local-path"], ["last_verified", "最后核验日期", "date"],
    ["notes", "备注", "textarea"],
    ["private_notes", "私密备注", "textarea"],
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
    const options = [`<option value="">${htmlMessage("无")}</option>`, ...servers.filter((server) => server.id !== record.id).map((server) => {
      const displayName = [server.name_en, server.name_zh].filter(Boolean).join(" · ");
      return `<option value="${escapeHTML(server.id)}" ${server.id === value ? "selected" : ""}>${escapeHTML(displayName)} · ${escapeHTML(server.id)}</option>`;
    })].join("");
    return `<label class="form-field"><span>${escapeHTML(translateMessage(label))}</span><select name="${name}">${options}</select></label>`;
  }
  const inputType = type === "password" || type === "date" ? type : "text";
  const options = new Map(choices.map((option) => Array.isArray(option) ? [option[0], translateMessage(option[1])] : [option, translateMessage(option)]));
  if (value && !options.has(value)) options.set(value, value);
  const control = type === "local-path"
    ? `<div class="local-path-control"><input name="${name}" type="text" value="${escapeHTML(value)}" autocomplete="off"><button class="button button-secondary" type="button" data-pick-path="folder" data-path-target="${name}">${htmlMessage("选择文件夹")}</button></div><small class="form-note">${htmlMessage("相对路径以程序所在目录为基准。跨盘路径保留绝对路径。")}</small>`
    : type === "select"
      ? `<select name="${name}" ${required}>${options.has("") ? "" : `<option value="" hidden ${value ? "" : "selected"}>${htmlMessage("请选择")}</option>`}${[...options].map(([option, label]) => `<option value="${escapeHTML(option)}" ${value === option ? "selected" : ""}>${escapeHTML(label)}</option>`).join("")}</select>`
    : type === "textarea"
    ? `<textarea name="${name}" rows="3">${escapeHTML(value)}</textarea>`
    : type === "password"
    ? `<div class="secret-control"><input name="${name}" type="password" value="${escapeHTML(value)}" ${required} autocomplete="off"><button class="secret-action" type="button" data-secret-action="toggle" data-secret-name="${name}">${htmlMessage("显示")}</button><button class="secret-action" type="button" data-secret-action="copy" data-secret-name="${name}">${htmlMessage("复制")}</button></div>`
    : `<input name="${name}" type="${inputType}" value="${escapeHTML(type === "date" ? value.slice(0, 10) : value)}" ${required} autocomplete="off">`;
  const visibilityAttribute = visibility ? ` data-field-visibility="${visibility}"` : "";
  const privacyHint = name === "private_notes" ? `<small class="form-note">${htmlMessage("仅在本地 GUI 保存和查看，永不通过 MCP 或 CLI 提供给 Agent。")}</small>` : "";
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
      openModal(translateMessage("条目已锁定"), "locked-record-form", `
        <p>${htmlMessage("该条目已在其他编辑窗口中打开。程序异常退出后，锁定会保留。")}</p>
        <div class="modal-actions"><button class="button button-secondary" type="button" data-close>${htmlMessage("取消")}</button><button class="button button-primary" type="button" data-takeover>${htmlMessage("解除锁定并编辑")}</button></div>`);
      modalContent.querySelector("[data-takeover]").addEventListener("click", () => {
        if (!window.confirm(translateMessage("解除锁定后，原编辑窗口将无法保存，未保存内容可能丢失。确认解除锁定并编辑吗？"))) return;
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
    <label class="form-field"><span>${htmlMessage("资料名称")}</span><input name="reference-label-${index}" data-reference-label value="${escapeHTML(reference.label || "")}" maxlength="240"></label>
    <label class="form-field"><span>${htmlMessage("类型")}</span><select name="reference-kind-${index}" data-reference-kind><option value="file"${reference.kind !== "folder" ? " selected" : ""}>${htmlMessage("文件")}</option><option value="folder"${reference.kind === "folder" ? " selected" : ""}>${htmlMessage("文件夹")}</option></select></label>
    <label class="form-field field-wide"><span>${htmlMessage("路径")}</span><div class="local-path-control"><input name="reference-path-${index}" data-reference-path value="${escapeHTML(reference.path || "")}" required><button type="button" class="button button-secondary" data-pick-reference>${htmlMessage("选择路径")}</button></div></label>
    <label class="reference-sharing"><input type="checkbox" name="reference-shared-${index}" data-reference-shared${reference.share_with_mcp ? " checked" : ""}>${htmlMessage("向 MCP 公开此路径")}</label>
    <button class="text-button text-danger" type="button" data-remove-reference>${htmlMessage("移除")}</button>
  </div>`;
}

function referenceEditor(references = []) {
  return `<section class="form-section reference-editor"><div class="section-heading"><h3>${htmlMessage("本地资料引用")}</h3><button class="button button-secondary" type="button" data-add-reference>${htmlMessage("新增引用")}</button></div>
    <p class="form-note">${htmlMessage("仅保存文件或文件夹路径。默认仅 GUI 可见。公开给 MCP 后，Agent 可读取路径，文件内容需通过另行授权的工具访问。")}</p>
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
  if (value === "请选择") return "";
  return value;
}

async function editServer(id = "", force = false) {
  const editing = await loadResourceEditor("servers", id, force);
  if (!editing) return;
  const { record, servers, writer } = editing;
  const [basicFields, networkFields, assetFields, systemFields, operationsFields] = serverFieldGroups.map((group) =>
    renderFieldGroup(group.title, group.fields.map((field) => fieldControl(field, record, servers)).join("")));
  openModal(id ? translateMessage("编辑服务器") : translateMessage("新增服务器"), "server-form", `
    ${basicFields}${networkFields}<p class="form-note primary-address-preview" data-primary-address-preview></p>
    <section class="access-method-editor" aria-labelledby="access-method-heading">
      <div class="section-heading"><div><h3 id="access-method-heading">${htmlMessage("访问方式")}</h3><p>${htmlMessage("一台服务器可以保存多个 SSH、RDP、VNC、WinRM 或 Web Console 连接。凭据会保存到本机 SQLite。")}</p></div><button class="button button-secondary" id="add-access-method" type="button">${htmlMessage("新增访问方式")}</button></div>
      <div id="access-method-list">${(record.access_methods || []).map((method, index) => accessMethodCard(method, index)).join("")}</div>
    </section>
    ${systemFields}${assetFields}${operationsFields}${referenceEditor(record.references)}
    <p class="form-note">${htmlMessage("多行文本支持 Enter 换行。点击保存或按 Ctrl / Cmd + Enter 保存。")}</p>
    <p class="form-note">${htmlMessage("服务器 ID 和关联记录 ID 由程序生成且不可修改。凭据保存在本机 SQLite 中，读取账号和密码需要桌面程序生成的临时授权码。")}</p>
    <p class="form-error" role="alert" hidden></p>
    <div class="modal-actions"><button class="button button-secondary" type="button" data-close>${htmlMessage("取消")}</button><button class="button button-primary" type="submit">${htmlMessage("保存服务器")}</button></div>`);
  const form = document.querySelector("#server-form");
  modalState.writer = writer;
  bindResourceEditor(form);
  const updatePrimaryAddressPreview = () => {
    const address = primaryServerAddress(serverAddressFields(form));
    form.querySelector("[data-primary-address-preview]").textContent = address
      ? translateMessage("主要连接地址：{0}", address) : translateMessage("请填写与主要 IP 类型对应的有效地址，访问方式可自动使用此地址。");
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
    saveButton.textContent = translateMessage("保存中…");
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
      notify(translateMessage("服务器已保存"));
      await refreshSummary();
      await renderSection();
    } catch (error) {
      errorMessage.textContent = error.message;
      errorMessage.hidden = false;
      errorMessage.scrollIntoView({ block: "nearest" });
    } finally {
      saveButton.disabled = false;
      saveButton.textContent = translateMessage("保存服务器");
    }
  });
}

const accessProtocols = ["SSH", "RDP", "VNC", "WinRM", "Web Console", "Other"];

function keyField(name, label, content = "", rows, filename) {
  return `<div class="form-field field-wide" data-key-field>
    <div class="key-field-header">
      <label for="${name}">${htmlMessage(label)}</label>
      <div class="key-field-actions">
        <button class="text-button" type="button" data-import-key aria-label="${htmlMessage("导入{0}", label)}">${htmlMessage("导入")}</button>
        <button class="text-button" type="button" data-export-key="${filename}" aria-label="${htmlMessage("导出{0}", label)}" ${content.trim() ? "" : "disabled"}>${htmlMessage("导出")}</button>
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
  const summary = `${translateMessage(selectedProtocol)}${selectedProtocol === "SSH" ? ` · ${translateMessage(sshAuthModeLabels[selectedAuthMode] || "认证方式未指定")}` : ""}${method.primary ? translateMessage(" · 首选") : ""}`;
  return `<article class="access-method-card" data-access-method data-id="${value("id")}">
    <div class="access-method-bar"><button class="access-method-summary" type="button" data-toggle-access aria-expanded="false">${escapeHTML(translateMessage("访问方式 {0} · {1}", index + 1, summary))}<span class="private-badge" data-private-badge ${method.is_private ? "" : "hidden"}>${htmlMessage("私有 · MCP 不可见")}</span></button>
      <div class="access-method-actions"><button class="text-button" type="button" data-copy-connection>${htmlMessage("复制连接")}</button><button class="text-button" type="button" data-copy-input="access_${index}_username">${htmlMessage("复制账号")}</button><button class="text-button" type="button" data-copy-input="access_${index}_password">${htmlMessage("复制密码")}</button><button class="text-button text-danger" type="button" data-remove-access>${htmlMessage("删除")}</button></div>
    </div>
    <div class="access-method-content" hidden>
    <div class="form-grid">
      <label class="form-field"><span>${htmlMessage("协议")}</span><select name="access_${index}_protocol">${accessProtocols.map((protocol) => `<option value="${escapeHTML(protocol)}" ${selectedProtocol === protocol ? "selected" : ""}>${escapeHTML(protocol)}</option>`).join("")}</select></label>
      <label class="form-field ${selectedProtocol === "SSH" ? "" : "is-hidden"}" data-ssh-auth-field><span>${htmlMessage("SSH 认证方式")}</span><select name="access_${index}_auth_mode"><option value="password" ${selectedAuthMode === "password" ? "selected" : ""}>${htmlMessage("仅密码")}</option><option value="key" ${selectedAuthMode === "key" ? "selected" : ""}>${htmlMessage("仅密钥")}</option><option value="password_and_key" ${selectedAuthMode === "password_and_key" ? "selected" : ""}>${htmlMessage("密码 + 密钥")}</option></select></label>
      <label class="form-field"><span>${htmlMessage("地址来源")}</span><select name="access_${index}_address_mode"><option value="primary" ${selectedAddressMode === "primary" ? "selected" : ""}>${htmlMessage("使用服务器主要 IP")}</option><option value="custom" ${selectedAddressMode === "custom" ? "selected" : ""}>${htmlMessage("自定义地址")}</option></select></label>
      <label class="form-field" data-custom-address><span>${htmlMessage("自定义地址")}</span><input name="access_${index}_host" value="${value("host")}" autocomplete="off"></label>
      <label class="form-field"><span>${htmlMessage("端口")}</span><input name="access_${index}_port" value="${value("port")}" autocomplete="off"></label>
      <label class="form-field"><span>${htmlMessage("用户名")}</span><input name="access_${index}_username" value="${value("username")}" autocomplete="off"></label>
      <label class="form-field"><span>${htmlMessage("密码")}</span><div class="secret-control"><input name="access_${index}_password" type="password" value="${value("password")}" autocomplete="off"><button class="secret-action" type="button" data-secret-action="toggle" data-secret-name="access_${index}_password">${htmlMessage("显示")}</button><button class="secret-action" type="button" data-secret-action="copy" data-secret-name="access_${index}_password">${htmlMessage("复制")}</button></div></label>
      <label class="form-field"><span>${htmlMessage("域 / 工作组")}</span><input name="access_${index}_domain" value="${value("domain")}" autocomplete="off"></label>
      <label class="form-field"><span>${htmlMessage("启用")}</span><input name="access_${index}_enabled" type="checkbox" ${method.enabled !== false ? "checked" : ""}></label>
      <label class="form-field"><span>${htmlMessage("首选方式")}</span><input name="access_${index}_primary" type="checkbox" ${method.primary ? "checked" : ""}></label>
      <label class="form-field field-wide private-access-option"><span><input name="access_${index}_is_private" type="checkbox" ${method.is_private ? "checked" : ""}> ${htmlMessage("私有访问方式")}</span><small class="form-note">${htmlMessage("整条访问方式永不提供给 Agent，包括地址、账号、密码、密钥和备注。临时授权也不会放行。")}</small></label>
      ${keyField(`access_${index}_public_key`, translateMessage("公钥"), method.public_key ?? "", 2, "public_key.pub")}
      ${keyField(`access_${index}_private_key`, translateMessage("私钥"), method.private_key ?? "", 3, "private_key")}
      <label class="form-field"><span>${htmlMessage("私钥口令")}</span><div class="secret-control"><input name="access_${index}_key_passphrase" type="password" value="${value("key_passphrase")}" autocomplete="off"><button class="secret-action" type="button" data-secret-action="toggle" data-secret-name="access_${index}_key_passphrase">${htmlMessage("显示")}</button><button class="secret-action" type="button" data-secret-action="copy" data-secret-name="access_${index}_key_passphrase">${htmlMessage("复制")}</button></div></label>
      <label class="form-field field-wide"><span>${htmlMessage("备注")}</span><textarea name="access_${index}_notes" rows="2">${value("notes")}</textarea></label>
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

function connectionCommand(method = {}, server = {}) {
  const host = String(method.address_mode === "primary" ? primaryServerAddress(server) : method.host || "").trim();
  const port = String(method.port || "").trim();
  const username = String(method.username || "").trim();
  if (!host) return "";
  const bareHost = host.replace(/^\[(.*)\]$/, "$1");
  const endpointHost = bareHost.includes(":") ? `[${bareHost}]` : bareHost;
  switch (method.protocol) {
    case "SSH": return `ssh${isSSHKeyOnly(method) ? translateMessage(" -i \"<私钥路径>\"") : ""}${port ? ` -p ${port}` : ""} ${username ? `${username}@` : ""}${bareHost}`;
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
  const add = () => {
    const index = nextIndex++;
    const protocol = defaultAccessProtocol(serverAddressFields(form).operating_system);
    list.insertAdjacentHTML("beforeend", accessMethodCard({ protocol, port: accessDefaultPorts[protocol], address_mode: "primary", enabled: true, primary: !list.children.length }, index));
    const card = list.lastElementChild;
    card.querySelector("[data-remove-access]").addEventListener("click", () => {
      card.remove();
      updateModalDirtyState();
    });
    bindSecretControls(card);
    bindAccessMethodActions(card);
    bindSSHAuthVisibility(card);
    updateModalDirtyState();
  };
  form.querySelector("#add-access-method").addEventListener("click", add);
  list.querySelectorAll("[data-remove-access]").forEach((button) => button.addEventListener("click", () => {
    button.closest("[data-access-method]").remove();
    updateModalDirtyState();
  }));
  list.querySelectorAll("[data-access-method]").forEach((card) => {
    bindAccessMethodActions(card);
    bindSSHAuthVisibility(card);
  });
  form.addEventListener("input", () => list.querySelectorAll("[data-access-method]").forEach(updateAccessAddressPreview));
  form.addEventListener("change", () => list.querySelectorAll("[data-access-method]").forEach(updateAccessAddressPreview));
}

function updateAccessAddressPreview(card) {
  const primary = card.querySelector('[name$="_address_mode"]').value === "primary";
  card.querySelector("[data-custom-address]").classList.toggle("is-hidden", primary);
  const host = primary ? primaryServerAddress(serverAddressFields(card.closest("form"))) : card.querySelector('[name$="_host"]').value.trim();
  card.querySelector("[data-address-preview]").textContent = host ? translateMessage("当前连接地址 {0}", host) : primary ? translateMessage("请在所选主要 IP 字段填写有效的单个 IP 地址。") : translateMessage("请填写自定义地址。");
}

function collectAccessMethods(form) {
  return [...form.querySelectorAll("[data-access-method]")].map((card) => {
    const value = (suffix) => card.querySelector(`[name$="_${suffix}"]`)?.value || "";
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
  updateAccessAddressPreview(card);
  card.querySelectorAll("[data-key-field]").forEach(bindKeyField);
  const privacy = card.querySelector('[name$="_is_private"]');
  privacy?.addEventListener?.("change", () => {
    card.querySelector("[data-private-badge]").hidden = !privacy.checked;
  });
  card.querySelector("[data-toggle-access]")?.addEventListener("click", () => {
    const content = card.querySelector(".access-method-content");
    if (content) {
      content.hidden = !content.hidden;
      card.querySelector("[data-toggle-access]")?.setAttribute("aria-expanded", String(!content.hidden));
    }
  });
  card.querySelector("[data-copy-connection]")?.addEventListener("click", () => {
    const value = (suffix) => card.querySelector(`[name$="_${suffix}"]`)?.value || "";
    const server = serverAddressFields(card.closest("form"));
    const method = Object.fromEntries(["protocol", "auth_mode", "address_mode", "host", "port", "username"].map((field) => [field, value(field)]));
    const command = connectionCommand(method, server);
    if (command) copyText(command, isSSHKeyOnly(method) ? translateMessage("已复制。{0}", translateMessage(sshKeyPathHint)) : undefined);
    else notify(translateMessage("请先补全有效的连接地址"), true);
  });
  card.querySelectorAll("[data-copy-input]").forEach((button) => button.addEventListener("click", () => {
    const input = card.querySelector(`[name="${CSS.escape(button.dataset.copyInput)}"]`);
    if (input?.value) copyText(input.value);
    else notify(translateMessage("当前没有可复制的内容"), true);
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
        notify(translateMessage("所选文件没有可导入的内容"), true);
        return;
      }
      if (!field.isConnected || !modal.open || key.value !== previousValue) return;
      key.value = content;
      key.dispatchEvent(new Event("input", { bubbles: true }));
    } catch {
      notify(translateMessage("无法读取密钥文件"), true);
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
      notify(translateMessage("密钥文件已导出"));
      return;
    }
    const url = URL.createObjectURL(new Blob([content], { type: "application/octet-stream" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = filename;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  } catch (error) {
    if (error.name !== "AbortError") notify(translateMessage("无法保存密钥文件"), true);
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

async function copyText(value, successMessage = translateMessage("已复制到剪贴板")) {
  if (!value) {
    notify(translateMessage("当前没有可复制的内容"), true);
    return;
  }
  try {
    await navigator.clipboard.writeText(value);
    notify(successMessage);
  } catch {
    notify(translateMessage("复制失败，请检查桌面应用的剪贴板权限"), true);
  }
}

async function deleteServer(id) {
  if (!window.confirm(translateMessage("删除服务器前会自动创建备份。确认删除这台服务器吗？"))) return;
  await request(`/api/servers/${encodeURIComponent(id)}`, { method: "DELETE" });
  notify(translateMessage("服务器已删除，删除前备份已创建"));
  await refreshSummary();
  await renderSection();
}

async function renderApplications() {
  const requestID = ++state.inventoryRequest;
  const applications = await request("/api/applications");
  if (state.section !== "applications" || requestID !== state.inventoryRequest) return;
  view.innerHTML = `
    <div class="view-heading"><div><h2>${htmlMessage("应用清单")}</h2><p>${htmlMessage("输入即搜索，可按状态、所属服务器和部署方式组合筛选。")}</p></div>${renderViewSwitcher("applications")}</div>
    ${renderInventoryControls("applications", applications)}
    <div class="table-frame inventory-display" data-display="${state.views.applications}">
      <table><thead><tr>${inventorySortHeader("applications", "name", translateMessage("应用"))}${inventorySortHeader("applications", "status", translateMessage("状态"))}<th>${htmlMessage("访问地址")}</th>${inventorySortHeader("applications", "server_name_en", translateMessage("所属服务器"), translateMessage("服务器英文名称"))}<th>${htmlMessage("用途")}</th>${inventorySortHeader("applications", "deployment_mode", translateMessage("部署方式"))}<th><span class="sr-only">${htmlMessage("操作")}</span></th></tr></thead>
      <tbody id="application-rows" data-inventory-rows></tbody></table>
      <div class="empty-state" data-inventory-empty hidden></div>
    </div>`;
  bindInventoryControls("applications", applications, applicationRow);
  bindViewSwitcher("applications", view.querySelector(".inventory-display"));
}

function applicationRow(application, terms = []) {
  return `<tr>
    <td data-label="${htmlMessage("应用")}"><strong>${inventoryHighlight(application.name, terms)}</strong><small class="mono">${inventoryHighlight(application.id, terms)}</small>${inventoryMatchHint("applications", application, terms, [application.name, application.id])}</td>
    <td data-label="${htmlMessage("状态")}">${statusChip(application.status)}${resourceBadges(application, terms)}</td>
    <td data-label="${htmlMessage("访问地址")}" class="mono">${inventoryHighlight(application.url || application.port || "—", terms)}</td>
    <td data-label="${htmlMessage("所属服务器")}">${application.server_id ? `<button class="text-button row-link" type="button" data-open-server="${escapeHTML(application.server_id)}"><strong>${inventoryHighlight(application.server_name_en, terms)}</strong>${application.server_name_zh ? `<small>${inventoryHighlight(application.server_name_zh, terms)}</small>` : ""}</button>` : translateMessage("未关联")}</td>
    <td data-label="${htmlMessage("用途")}">${inventoryHighlight(application.purpose || "—", terms)}</td>
    <td data-label="${htmlMessage("部署方式")}">${inventoryHighlight(application.deployment_mode || "—", terms)}</td>
    <td data-label="${htmlMessage("操作")}" class="table-actions"><button class="text-button" type="button" data-edit-application="${escapeHTML(application.id)}">${htmlMessage("详情 / 编辑")}</button><button class="text-button text-danger" type="button" data-delete-application="${escapeHTML(application.id)}">${htmlMessage("删除")}</button></td>
  </tr>`;
}

function bindApplicationActions() {
  view.querySelectorAll("[data-edit-application]").forEach((button) => button.addEventListener("click", () => editApplication(button.dataset.editApplication)));
  view.querySelectorAll("[data-delete-application]").forEach((button) => button.addEventListener("click", () => deleteApplication(button.dataset.deleteApplication)));
  view.querySelectorAll("[data-open-server]").forEach((button) => button.addEventListener("click", () => editServer(button.dataset.openServer)));
}

const applicationFieldGroups = [
  { title: "基本信息", fields: [
    ["name", "应用名称", "required"], ["status", "状态"], ["environment", "环境"], ["tags", "标签", "tags"], ["server_id", "所属服务器", "server-select"], ["url", "域名 / 访问地址"], ["port", "对外端口"], ["purpose", "用途", "textarea"],
  ] },
  { title: "管理员凭据", fields: [
    ["admin_username", "应用管理员账号"], ["admin_secret", "应用管理员密码", "password"],
  ] },
  { title: "部署信息", fields: [
    ["deployment_mode", "部署方式"], ["platform", "平台 / 镜像版本"], ["data_directory", "数据目录"],
    ["config_directory", "配置目录"], ["dependencies", "数据库 / 关键依赖", "textarea"],
  ] },
  { title: "运维补充", fields: [
    ["backup_method", "备份方式", "textarea"], ["backup_location", "备份位置", "local-path"], ["auto_update", "自动更新"], ["runbook", "部署脚本 / 运行手册", "textarea"],
    ["last_verified", "最后核验日期", "date"], ["notes", "备注", "textarea"],
    ["private_notes", "私密备注", "textarea"],
  ] },
];

async function applicationFieldControl(field, record, servers) {
  const [name, label, type = "text"] = field;
  if (type === "server-select") {
    const options = [`<option value="">${htmlMessage("未关联")}</option>`, ...servers.map((server) => {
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
  openModal(id ? translateMessage("编辑应用") : translateMessage("新增应用"), "application-form", `
    ${controls.join("")}${referenceEditor(record.references)}
    <p class="form-note">${htmlMessage("多行文本支持 Enter 换行。点击保存或按 Ctrl / Cmd + Enter 保存。")}</p>
    <p class="form-note">${htmlMessage("应用账号信息会保存在本机 SQLite 中。MCP 的普通搜索只返回应用元数据，读取账号和密码需要桌面程序生成的临时授权码。")}</p>
    <p class="form-error" role="alert" tabindex="-1" hidden></p>
    <div class="modal-actions"><button class="button button-secondary" type="button" data-close>${htmlMessage("取消")}</button><button class="button button-primary" type="submit">${htmlMessage("保存应用")}</button></div>`);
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
    saveButton.textContent = translateMessage("保存中…");
    try {
      const values = new FormData(form);
      const payload = Object.fromEntries(applicationFieldGroups.flatMap(group => group.fields.map(([name]) => [name, values.get(name)])));
      collectResourceDetails(form, payload);
      await request(id ? `/api/applications/${encodeURIComponent(id)}` : "/api/applications", {
        method: id ? "PUT" : "POST", headers: writerHeaders(writer), body: JSON.stringify(payload),
      });
      closeModal();
      await state.releasingWriter;
      notify(translateMessage("应用已保存"));
      await refreshSummary();
      await renderSection();
    } catch (error) {
      errorMessage.textContent = error.message;
      errorMessage.hidden = false;
      errorMessage.focus();
    } finally {
      saveButton.disabled = false;
      saveButton.textContent = translateMessage("保存应用");
    }
  });
}

async function deleteApplication(id) {
  if (!window.confirm(translateMessage("删除应用记录吗？删除前会自动创建备份。"))) return;
  await request(`/api/applications/${encodeURIComponent(id)}`, { method: "DELETE" });
  notify(translateMessage("应用已删除，删除前备份已创建"));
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
      <h2>${htmlMessage("当前工作区")} · ${escapeHTML(workspaceDisplayName(data.current))}</h2>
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
      <h3>${htmlMessage("已登记工作区")}</h3>
      <div class="workspace-records">${data.workspaces.map(workspace => `
        <article class="workspace-record"><div><strong>${escapeHTML(workspaceDisplayName(workspace))}</strong>${workspace.is_default && workspace.id ? ` <small>${htmlMessage("Default workspace")}</small>` : ""}
          ${workspace.description ? `<p class="workspace-purpose">${escapeHTML(workspace.description)}</p>` : ""}
          ${workspace.needs_initialization ? `<p>${htmlMessage("This default workspace will be initialized when selected.")}</p>` : ""}
          ${workspace.error ? `<p class="form-error">${escapeHTML(translateError(workspace.error))}</p>` : ""}
          <p class="mono">${escapeHTML(workspace.data_dir)}</p><small class="mono">${escapeHTML(workspace.mcp_name)}</small></div>
          <div class="workspace-actions"><button class="button button-secondary" type="button" data-edit-workspace="${escapeHTML(workspace.key)}">${htmlMessage("Edit workspace")}</button>
          ${workspace.is_default ? "" : `<button class="button button-secondary" type="button" data-remove-workspace="${escapeHTML(workspace.key)}">${htmlMessage("Remove registration")}</button>`}
          <button class="button button-secondary" type="button" data-switch-workspace="${escapeHTML(workspace.key)}" ${workspace.key === data.current.key ? "disabled" : ""}>${htmlMessage(workspace.key === data.current.key ? "当前工作区" : "Switch workspace")}</button></div>
        </article>`).join("")}</div>
    </section>
    <details class="recovery-note workspace-panel workspace-editor" id="workspace-editor">
      <summary>${htmlMessage("登记或更新工作区")}</summary>
      <p>${htmlMessage("Register an existing inventory directory. Removing a registration keeps its inventory files.")}</p>
      <p>${htmlMessage("Create a workspace in an empty or new directory. Then switch to it from the registered list.")}</p>
      <form id="workspace-form" class="workspace-form">
        <input type="hidden" name="key" value="${escapeHTML(data.current.key === "unregistered" ? "" : data.current.key)}">
        <label class="form-field"><span>${htmlMessage("Workspace ID")}</span><input name="id" ${data.current.is_default ? "" : "required"} maxlength="48" pattern="[a-z0-9][a-z0-9_-]{0,47}" value="${escapeHTML(data.current.id)}" autocomplete="off" spellcheck="false"></label>
        <p>${htmlMessage("Use lowercase letters, digits, hyphens or underscores. The default workspace ID may be empty.")}</p>
        <label class="form-field"><span>${htmlMessage("数据目录")}</span><input name="data_dir" required ${data.current.is_default ? "readonly" : ""} value="${escapeHTML(data.current.data_dir)}" autocomplete="off" spellcheck="false"></label>
        <p class="form-error" id="workspace-error" role="alert" tabindex="-1" hidden></p>
        <div class="workspace-actions"><button class="button button-primary" type="submit">${htmlMessage("保存工作区")}</button><button class="button button-secondary" type="button" id="new-workspace">${htmlMessage("Register existing workspace")}</button><button class="button button-secondary" type="button" id="create-workspace">${htmlMessage("Create new workspace")}</button></div>
      </form>
    </details>
    <section class="recovery-note workspace-panel">
      <h3>${htmlMessage("当前工作区的 Codex MCP 配置")}</h3>
      <p>${htmlMessage(data.codex_config ? "将以下配置合并到 Codex 的 config.toml。每个工作区使用独立名称和固定数据目录。保存配置后重启 MCP 客户端。" : "Register this directory with an ID to generate its MCP configuration.")}</p>
      <pre class="workspace-config" id="workspace-codex-config">${escapeHTML(data.codex_config)}</pre>
      <button class="button button-secondary" id="copy-workspace-config" type="button" ${data.codex_config ? "" : "hidden"}>${htmlMessage("复制配置")}</button>
      <p>${htmlMessage("项目规则可以指定使用的 MCP 名称。归属不明确时，Agent 应先确认工作区。")}</p>
    </section>`;
  const form = document.querySelector("#workspace-form");
  let createMode = false;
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
      notify(translateMessage("工作区已保存"));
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
    createMode = false;
    document.querySelector("#workspace-editor").open = true;
    form.querySelector('[type="submit"]').textContent = translateMessage("保存工作区");
    form.elements.namedItem("key").value = workspace.key;
    form.elements.namedItem("id").value = workspace.id;
    form.elements.namedItem("id").required = !workspace.is_default;
    const directory = form.elements.namedItem("data_dir");
    directory.value = workspace.data_dir;
    directory.readOnly = workspace.is_default;
    form.elements.namedItem("id").focus();
  }));
  const prepareNewWorkspace = create => {
    createMode = create;
    for (const name of ["key", "id", "data_dir"]) form.elements.namedItem(name).value = "";
    if (!create && data.current.key === "unregistered") form.elements.namedItem("data_dir").value = data.current.data_dir;
    form.elements.namedItem("id").required = true;
    form.elements.namedItem("data_dir").readOnly = false;
    form.querySelector('[type="submit"]').textContent = translateMessage(create ? "Create new workspace" : "Register existing workspace");
    form.elements.namedItem("id").focus();
  };
  document.querySelector("#new-workspace").addEventListener("click", () => prepareNewWorkspace(false));
  document.querySelector("#create-workspace").addEventListener("click", () => prepareNewWorkspace(true));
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
      window.location.hash = "";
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
    <div class="view-heading"><div><h2>${htmlMessage("SQLite 备份")}</h2><p>${htmlMessage("每日保留最近 14 份；删除记录前会另建手动备份。")}</p></div></div>
    <div class="table-frame"><table><thead><tr><th>${htmlMessage("文件")}</th><th>${htmlMessage("类型")}</th><th>${htmlMessage("创建时间")}</th><th>${htmlMessage("大小")}</th><th><span class="sr-only">${htmlMessage("操作")}</span></th></tr></thead>
      <tbody>${backups.map(backupRow).join("")}</tbody></table>
      ${backups.length ? "" : `<div class="empty-state"><strong>${htmlMessage("暂无备份")}</strong><p>${htmlMessage("启动本机台账后会创建每日备份。")}</p></div>`}
    </div>
    <div class="recovery-note"><h3>${htmlMessage("恢复说明")}</h3><p>${htmlMessage("备份包含台账中的密码，并以明文保存。请将下载的备份复制到另一块磁盘或受控存储位置。")}</p><p>${htmlMessage("恢复时先关闭台账程序，再运行项目 README 中的")} <code>-restore</code> ${htmlMessage("命令。恢复前会校验数据库，当前文件会保留为")} <code>.pre-restore</code>。</p></div>
    <div class="recovery-note"><h3>${htmlMessage("WebView2 存储")}</h3><div id="webview2-storage"><p>${htmlMessage("正在统计占用…")}</p></div></div>`;
  const storagePanel = document.querySelector("#webview2-storage");
  try {
    const storage = await request("/api/webview2/storage");
    storagePanel.innerHTML = `<p>${htmlMessage("当前占用 {0} MiB，包含固定用户数据目录和历史遗留目录。", (storage.bytes / (1024 * 1024)).toFixed(1))}</p>
      <p class="mono">${escapeHTML(storage.directory)}</p>
      <p>${htmlMessage("每次启动复用")} <code>profile/</code>${htmlMessage("。总占用超过 500 MiB 时提示，提醒至少间隔 30 天。")}</p>
      <p>${htmlMessage("清理前请关闭所有使用此数据目录的桌面窗口，等待相关 WebView2 进程退出。可先将历史的“进程 ID-随机数”子目录移至受控备份位置，再重新打开程序验证。")}</p>
      <p>${htmlMessage("重建")} <code>profile/</code> ${htmlMessage("会重置浏览器缓存、配置和本地存储。操作范围应限定为上方 WebView2 目录。")}</p>`;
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
    <div class="view-heading"><div><h2>${htmlMessage("MCP 凭据临时授权")}</h2><p>${htmlMessage("勾选允许读取凭据的资源，再将生成的授权码提供给当前 Agent。")}</p></div></div>
    <form id="mcp-authorization-form" class="authorization-form">
      <div class="authorization-layout">
        <section class="authorization-picker" data-display="${state.views.ai_authorization}" aria-labelledby="scope-title">
          <div class="panel-heading"><div><h3 id="scope-title">${htmlMessage("选择授权资源")}</h3><p>${htmlMessage("普通列表和搜索默认可用，凭据按所选资源授权。")}</p></div><span class="selection-count" id="authorization-selection-count" role="status">${htmlMessage("已选 0 项")}</span></div>
          <div class="authorization-toolbar">
            <label class="authorization-search"><span class="sr-only">${htmlMessage("查找资源")}</span><input type="search" id="authorization-search" placeholder="${htmlMessage("名称、用途、IP、位置或关联应用")}" autocomplete="off"></label>
            ${renderViewSwitcher("ai_authorization")}
          </div>
          <section class="authorization-resource-group" aria-labelledby="authorization-servers-title"><div class="authorization-group-heading"><h4 id="authorization-servers-title">${htmlMessage("服务器")} <span id="authorization-server-count">${htmlMessage("显示 {0} / {1} 条", servers.length, servers.length)}</span></h4><div class="authorization-selection-actions"><button class="text-button" type="button" data-select-servers="all">${htmlMessage("全选匹配项")}</button><button class="text-button" type="button" data-select-servers="invert">${htmlMessage("反选匹配项")}</button></div></div><div class="authorization-options">${servers.length ? servers.map((server) => authorizationOption(server, "server_ids")).join("") : `<p class="scope-empty">${htmlMessage("暂无服务器，可在服务器页面新增。")}</p>`}</div></section>
          <section class="authorization-resource-group" aria-labelledby="authorization-applications-title"><div class="authorization-group-heading"><h4 id="authorization-applications-title">${htmlMessage("应用")} <span id="authorization-application-count">${htmlMessage("显示 {0} / {1} 条", applications.length, applications.length)}</span></h4></div><div class="authorization-options">${applications.length ? applications.map((application) => authorizationOption(application, "application_ids")).join("") : `<p class="scope-empty">${htmlMessage("暂无应用，可在应用页面新增。")}</p>`}</div></section>
          <p class="authorization-no-match" id="authorization-no-match" hidden>${htmlMessage("没有匹配的资源，请调整搜索词。")}</p>
        </section>
        <section class="authorization-review" aria-labelledby="authorization-review-title">
          <span class="review-icon" aria-hidden="true"><svg class="icon"><use href="#icon-key"/></svg></span>
          <h3 id="authorization-review-title">${htmlMessage("生成临时授权")}</h3>
          <p>${htmlMessage("Agent 可使用授权码读取所选资源的账号、密码及密钥等凭据。私有访问方式和私密备注始终不会提供给 Agent。")}</p>
          <dl class="authorization-facts"><dt>${htmlMessage("已选范围")}</dt><dd id="authorization-scope-summary">${htmlMessage("尚未选择资源")}</dd><dt>${htmlMessage("访问控制")}</dt><dd>${htmlMessage("随时可以撤销")}</dd></dl>
          <details class="authorization-selected"><summary>${htmlMessage("查看已选资源")}</summary><ul id="authorization-selected-list"></ul></details>
          <label class="form-field"><span>${htmlMessage("授权有效期（从生成时开始）")}</span><select name="duration" id="authorization-duration"><option value="15" selected>${htmlMessage("15 分钟")}</option><option value="60">${htmlMessage("1 小时")}</option><option value="360">${htmlMessage("6 小时")}</option><option value="720">${htmlMessage("12 小时")}</option><option value="custom">${htmlMessage("自定义分钟")}</option></select></label>
          <label class="form-field" id="authorization-custom-duration" hidden><span>${htmlMessage("自定义分钟（10–720 的整数）")}</span><input type="number" name="duration_minutes" min="10" max="720" step="1" value="15" disabled></label>
          <label class="form-field"><span>${htmlMessage("授权用途（选填）")}</span><input name="label" placeholder="${htmlMessage("例如，排查应用连接问题")}" maxlength="80" autocomplete="off"></label>
          <p id="mcp-authorization-error" class="form-error" role="alert" tabindex="-1" hidden></p>
          <button class="button button-primary" id="generate-authorization" type="submit" ${state.authorizationPending ? "disabled" : ""}>${state.authorizationPending ? translateMessage("正在生成…") : translateMessage("生成授权码")}</button>
          <div id="mcp-authorization-result" class="authorization-result" role="status"><p>${htmlMessage("生成后可在当前有效授权列表中查看和复制。授权码仅保存在本机程序内存中，直到到期或撤销。")}</p></div>
        </section>
      </div>
    </form>
    <section class="authorization-history" aria-labelledby="authorization-history-title"><div class="panel-heading"><div><h3 id="authorization-history-title">${htmlMessage("当前有效授权")}</h3><p>${htmlMessage("撤销后，Agent 将无法继续使用对应授权码读取凭据。")}</p></div></div><div id="mcp-authorization-list">${authorizations.length ? authorizations.map(authorizationRow).join("") : `<p class="scope-empty">${htmlMessage("暂无有效授权。生成后可在这里查看范围与到期时间。")}</p>`}</div></section>`;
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
  return `<label class="authorization-option"><input type="checkbox" name="${name}" value="${escapeHTML(resource.id)}"><span class="authorization-resource"><span class="authorization-resource-identity"><strong>${escapeHTML(displayName)}</strong><small class="mono">ID ${escapeHTML(resource.id)}</small></span>${address ? `<small class="authorization-resource-address">${htmlMessage("主要 IP {0}", address)}</small>` : ""}${resource.purpose ? `<small class="authorization-resource-purpose">${htmlMessage("用途")} · ${escapeHTML(resource.purpose)}</small>` : ""}<small data-authorization-match hidden></small></span></label>`;
}

function authorizationSearchValues(resource, name, applications) {
  const values = inventorySearchValues(name === "server_ids" ? "servers" : "applications", resource);
  if (name === "server_ids") {
    for (const application of applications.filter(application => application.server_id === resource.id)) {
      values.push(["关联应用", inventorySearchValues("applications", application).map(([, value]) => value).join(" ")]);
    }
  }
  return values;
}

function authorizationMatches(values, terms) {
  return terms.every(term => values.some(([, value]) => value.toLowerCase().includes(term)));
}

function updateAuthorizationSelection() {
  const form = document.querySelector("#mcp-authorization-form");
  const servers = form.querySelectorAll('[name="server_ids"]:checked').length;
  const applications = form.querySelectorAll('[name="application_ids"]:checked').length;
  document.querySelector("#authorization-selection-count").textContent = translateMessage("已选 {0} 项", servers + applications);
  document.querySelector("#authorization-scope-summary").textContent = servers + applications ? translateMessage("{0} 台服务器 · {1} 个应用", servers, applications) : translateMessage("尚未选择资源");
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
    const labels = entry ? [...new Set(entry.values.filter(([, value]) => terms.some(term => value.toLowerCase().includes(term))).map(([label]) => translateMessage(label)))] : [];
    hint.textContent = translateMessage("匹配字段：{0}", labels.join(", "));
    hint.hidden = !terms.length || !labels.length;
    if (!option.hidden) counts[checkbox.name] += 1;
  });
  document.querySelector("#authorization-no-match").hidden = !terms.length || counts.server_ids + counts.application_ids > 0;
  for (const [name, selector] of [["server_ids", "#authorization-server-count"], ["application_ids", "#authorization-application-count"]]) {
    const total = state.authorizationResources.filter(entry => entry.name === name).length;
    document.querySelector(selector).textContent = translateMessage("显示 {0} / {1} 条", counts[name], total);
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
    errorMessage.textContent = translateMessage("授权时长须为 10–720 的整数分钟");
    errorMessage.hidden = false;
    errorMessage.focus();
    return;
  }
  if (!serverIDs.length && !applicationIDs.length) {
    errorMessage.textContent = translateMessage("请至少选择一台服务器或一个应用");
    errorMessage.hidden = false;
    errorMessage.focus();
    return;
  }
  errorMessage.hidden = true;
  state.authorizationPending = true;
  const submitButton = form.querySelector('[type="submit"]');
  submitButton.disabled = true;
  submitButton.textContent = translateMessage("正在生成…");
  try {
    const result = await request("/api/mcp/authorization", { method: "POST", body: JSON.stringify({ label: formData.get("label"), server_ids: serverIDs, application_ids: applicationIDs, duration_minutes: durationMinutes }) });
    if (!form.isConnected) {
      notify(translateMessage("授权已生成，可在 AI 授权的有效授权列表中查看和复制。"));
      return;
    }
    const resultPanel = document.querySelector("#mcp-authorization-result");
    resultPanel.dataset.authorizationId = result.id;
    resultPanel.dataset.expiresAt = result.expires_at;
    resultPanel.innerHTML = `<h3>${htmlMessage("授权码已生成")}</h3><p>${htmlMessage("本次授权包含 {0} 台服务器、{1} 个应用。", serverIDs.length, applicationIDs.length)}</p><code class="mono authorization-code">${escapeHTML(result.code)}</code><p>${htmlMessage("到期时间 {0}。请将此码提供给当前 Agent。", formatDate(result.expires_at))}</p><p class="authorization-countdown" data-authorization-countdown="${escapeHTML(result.expires_at)}">${authorizationCountdownText(result.expires_at)}</p><button type="button" class="button button-secondary" id="copy-authorization"><svg class="icon" aria-hidden="true"><use href="#icon-copy"/></svg>${htmlMessage("复制授权码")}</button>`;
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
    submitButton.textContent = translateMessage("生成授权码");
    if (state.section === "ai-authorization") {
      const currentButton = document.querySelector("#generate-authorization");
      if (currentButton) {
        currentButton.disabled = false;
        currentButton.textContent = translateMessage("生成授权码");
      }
    }
  }
}

async function refreshAuthorizationList(form) {
  try {
    const current = await request("/api/mcp/authorizations");
    if (!form?.isConnected) return;
    document.querySelector("#mcp-authorization-list").innerHTML = current.length ? current.map(authorizationRow).join("") : `<p class="scope-empty">${htmlMessage("暂无有效授权。")}</p>`;
    scheduleAuthorizationExpiry(current);
  } catch (error) {
    if (form?.isConnected) notify(translateMessage("授权列表刷新失败，{0}", error.message), true);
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
      result.innerHTML = `<p>${htmlMessage("授权码已过期。可重新选择资源并生成授权。")}</p>`;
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
    ? translateMessage("已到期")
    : translateMessage("剩余 {0}", formatAuthorizationCountdown(expiresAt, now));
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
    <div class="authorization-grant-heading"><div><h4>${escapeHTML(authorization.label || translateMessage("未命名授权"))}</h4><p>${htmlMessage("{0} 台服务器 · {1} 个应用", servers, applications)}</p></div><span class="authorization-countdown" data-authorization-countdown="${escapeHTML(authorization.expires_at)}">${authorizationCountdownText(authorization.expires_at)}</span></div>
    <p>${htmlMessage("Expires at {0}", formatDate(authorization.expires_at))}</p>
    <details class="authorization-scope-details"><summary>${htmlMessage("查看已选资源")}</summary><ul>${scopes.map(scope => `<li><span>${htmlMessage(scope.kind === "server" ? "服务器" : "应用")}</span><div><strong>${escapeHTML(scope.name)}</strong><small class="mono">${escapeHTML(scope.id)}</small></div></li>`).join("") || `<li>${htmlMessage("范围已删除")}</li>`}</ul></details>
    <div class="authorization-grant-footer"><div class="authorization-grant-code">${authorization.code ? `<code class="mono authorization-code">${escapeHTML(authorization.code)}</code><button class="text-button" type="button" data-copy-authorization="${escapeHTML(authorization.code)}">${htmlMessage("复制授权码")}</button>` : `<small>${htmlMessage("The code is available only in the GUI process that created it.")}</small>`}</div>
    <div><button class="text-button text-danger" type="button" data-revoke-authorization>${htmlMessage("撤销")}</button><div class="authorization-revoke-actions" hidden><button class="text-button" type="button" data-cancel-revoke>${htmlMessage("取消")}</button><button class="text-button text-danger" type="button" data-confirm-revoke="${escapeHTML(authorization.id)}">${htmlMessage("确认撤销")}</button></div></div></div>
  </article>`;
}

async function revokeMCPAuthorization(button) {
  const id = button.dataset.confirmRevoke;
  button.disabled = true;
  try {
    await request(`/api/mcp/authorizations/${encodeURIComponent(id)}`, { method: "DELETE" });
    notify(translateMessage("授权已撤销"));
    const form = document.querySelector("#mcp-authorization-form");
    const result = document.querySelector("#mcp-authorization-result");
    if (result?.dataset.authorizationId === id) {
      result.innerHTML = `<p>${htmlMessage("此授权已撤销。可重新选择资源并生成授权。")}</p>`;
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
  return `<tr><td><strong class="mono">${escapeHTML(backup.name)}</strong></td><td>${backup.kind === "daily" ? translateMessage("每日") : translateMessage("手动")}</td><td>${escapeHTML(formatDate(backup.created_at))}</td><td>${formatBytes(backup.size)}</td><td><a class="text-button" href="/api/backups/${encodeURIComponent(backup.name)}" download>${htmlMessage("下载")}</a></td></tr>`;
}

async function createBackup() {
  await request("/api/backups", { method: "POST" });
  notify(translateMessage("备份已创建并通过完整性检查"));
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
  const applications = preview.applications.map((application) => `<tr><td>${escapeHTML(application.name)}</td><td class="mono">${escapeHTML(application.id)}</td><td>${escapeHTML(application.server_id || translateMessage("未关联"))}</td><td>${escapeHTML(application.url || "—")}</td></tr>`).join("");
  document.querySelector("#import-result").innerHTML = `
    <div class="import-preview">
      <div class="preview-heading"><strong>${htmlMessage("预览结果")}</strong><span>${htmlMessage("{0} 台服务器 · {1} 个应用", preview.server_count, preview.application_count)}</span></div>
      <p class="form-note">${htmlMessage("下表显示工作簿中的来源 ID。确认导入后，新记录会由程序生成 ID，并自动重映射服务器层级和应用关联。")}</p>
      ${warnings ? `<ul class="warning-list">${warnings}</ul>` : ""}
      <details><summary>${htmlMessage("服务器（{0}）", preview.server_count)}</summary><div class="preview-table"><table><thead><tr><th>${htmlMessage("名称")}</th><th>${htmlMessage("来源 ID")}</th><th>${htmlMessage("状态")}</th><th>${htmlMessage("公网 IPv4")}</th></tr></thead><tbody>${servers}</tbody></table></div></details>
      <details><summary>${htmlMessage("应用（{0}）", preview.application_count)}</summary><div class="preview-table"><table><thead><tr><th>${htmlMessage("名称")}</th><th>${htmlMessage("来源 ID")}</th><th>${htmlMessage("来源服务器 ID")}</th><th>${htmlMessage("访问地址")}</th></tr></thead><tbody>${applications}</tbody></table></div></details>
      <div class="modal-actions"><button class="button button-secondary" id="cancel-import" type="button">${htmlMessage("取消预览")}</button><button class="button button-primary" id="commit-import" type="button">${htmlMessage("确认导入")}</button></div>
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
  document.querySelector("#import-result").innerHTML = `<div class="success-panel"><strong>${htmlMessage("导入完成")}</strong><p>${htmlMessage("新增 {0} 台服务器、{1} 个应用，跳过 {2} 条记录。", result.servers_added, result.applications_added, result.skipped)}</p></div>`;
  notify(translateMessage("工作簿数据已导入"));
  await refreshSummary();
}

function openModal(title, formID, body) {
  modalState.opener = document.activeElement;
  modalContent.innerHTML = `<form id="${formID}" class="record-form"><div class="modal-heading"><div><p class="eyebrow">${htmlMessage("INFRASTRUCTURE INVENTORY")}</p><h2 id="modal-title">${escapeHTML(translateMessage(title))}</h2><p class="modal-unsaved" data-modal-unsaved hidden>${htmlMessage("未保存")}</p></div><div class="modal-heading-actions"><button class="button button-secondary modal-expand" type="button" data-expand-modal aria-pressed="false">${htmlMessage("展开")}</button><button class="icon-button" type="button" data-close aria-label="${htmlMessage("关闭")}">×</button></div></div>${body}</form>`;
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
  modalState.initialSnapshot = formSnapshot(form);
  modalState.isDirty = false;
  form.addEventListener("input", updateModalDirtyState);
  form.addEventListener("change", updateModalDirtyState);
}

function toggleModalSize(event) {
  const expanded = modal.classList.toggle("is-expanded");
  event.currentTarget.ariaPressed = String(expanded);
  event.currentTarget.textContent = expanded ? translateMessage("还原") : translateMessage("展开");
  event.currentTarget.title = expanded ? translateMessage("还原编辑窗口大小") : translateMessage("展开编辑窗口");
}

function closeDiscardDialog() {
  if (discardDialog?.open) discardDialog.close();
}

function keepEditing() {
  closeDiscardDialog();
  modalState.form?.querySelector("input, select, textarea")?.focus();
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
  if (window.confirm(translateMessage("放弃未保存的更改吗？已填写的内容将会丢失。"))) discardChanges();
}

function bindSecretControls(container) {
  container.querySelectorAll("[data-secret-action]").forEach((button) => {
    button.addEventListener("click", async () => {
      const input = container.querySelector(`[name="${CSS.escape(button.dataset.secretName)}"]`);
      if (!input) return;
      if (button.dataset.secretAction === "toggle") {
        const visible = input.type === "text";
        input.type = visible ? "password" : "text";
        button.textContent = visible ? translateMessage("显示") : translateMessage("隐藏");
        return;
      }
      if (!input.value) {
        notify(translateMessage("当前没有可复制的内容"), true);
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
          notify(translateMessage("复制失败，请手动选择并复制"), true);
          return;
        }
      }
      const originalText = button.textContent;
      button.textContent = translateMessage("已复制");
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
  if (event.target === modal) requestModalClose();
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
  checkWebView2StorageReminder();
}
startApplication();
