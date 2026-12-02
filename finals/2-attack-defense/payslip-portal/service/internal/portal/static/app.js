"use strict";

const $ = (id) => document.getElementById(id);
const currency = new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" });
const dateFormat = new Intl.DateTimeFormat("en-US", { year: "numeric", month: "short", day: "numeric", timeZone: "UTC" });
const shortMonth = new Intl.DateTimeFormat("en-US", { month: "short", timeZone: "UTC" });
const sections = {
  overview: {
    label: "Overview", id: "section-overview", heading: "overview-title",
    path: "/api/payroll/overview", errorId: "overview-error",
    failureMessage: "Payroll information is unavailable.", render: renderOverview,
  },
  payslips: { label: "Payslips", id: "section-payslips", heading: "payslips-title", load: loadHistory },
  deductions: {
    label: "Deductions", id: "section-deductions", heading: "deductions-title",
    path: "/api/payroll/deductions", errorId: "deductions-error",
    failureMessage: "Deduction details are unavailable.", render: renderDeductions,
  },
  calendar: {
    label: "Pay calendar", id: "section-calendar", heading: "calendar-title",
    path: "/api/payroll/calendar", errorId: "calendar-error",
    failureMessage: "Pay dates are unavailable.",
    render: (data) => renderList(
      "calendar-list",
      Array.isArray(data.pay_calendar) ? data.pay_calendar : [],
      calendarRow,
      "No pay dates are available.",
    ),
  },
  account: {
    label: "Account & help", id: "section-account", heading: "account-title",
    path: "/api/profile", errorId: "profile-error",
    failureMessage: "Profile is unavailable.",
    render: (data) => renderProfile(data.profile || {}),
  },
  hr: { label: "HR templates", id: "hr-section", heading: "template-title" },
};
const sessionState = { generation: 0 };
const historyState = { request: 0 };
const employeePreview = { generation: 0, timer: null, busy: false };
const draftPreview = { generation: 0, url: null };

function valueText(value, fallback = "—") {
  if (value === null || value === undefined || String(value).trim() === "") {
    return fallback;
  }
  return String(value);
}

function setText(id, value, fallback) {
  $(id).textContent = valueText(value, fallback);
}

function money(cents) {
  const number = Number(cents);
  return Number.isFinite(number) ? currency.format(number / 100) : "—";
}

function dateValue(value) {
  const text = valueText(value);
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(text);
  if (!match) {
    return null;
  }

  const date = new Date(0);
  date.setUTCFullYear(Number(match[1]), Number(match[2]) - 1, Number(match[3]));
  if (date.toISOString().slice(0, 10) !== text) {
    return null;
  }
  return date;
}

function displayDate(value) {
  const parsed = dateValue(value);
  return parsed ? dateFormat.format(parsed) : valueText(value);
}

function node(tag, className, textValue) {
  const element = document.createElement(tag);
  if (className) {
    element.className = className;
  }
  if (textValue !== undefined) {
    element.textContent = valueText(textValue);
  }
  return element;
}

function emptyState(textValue) {
  return node("p", "empty-state", textValue);
}

function renderList(id, items, renderItem, emptyMessage, limit = items.length) {
  const rows = items.slice(0, limit).map(renderItem);
  $(id).replaceChildren(...(rows.length ? rows : [emptyState(emptyMessage)]));
}

function message(id, value, kind = "") {
  const element = $(id);
  element.textContent = value;
  element.className = `message${kind ? ` ${kind}` : ""}`;
}

async function request(path, { json, headers, ...options } = {}) {
  const init = { credentials: "same-origin", ...options, headers: new Headers(headers) };
  if (json !== undefined) {
    init.body = JSON.stringify(json);
    if (!init.headers.has("Content-Type")) {
      init.headers.set("Content-Type", "application/json");
    }
  }
  const response = await fetch(path, init);
  if (response.ok) {
    return response;
  }

  const body = await response.json().catch(() => null);
  const detail = body?.error || body?.message || response.statusText || "Request failed";
  throw new Error(valueText(detail, "Request failed"));
}

async function requestJSON(path, options) {
  return (await request(path, options)).json();
}

function showAuthTab(tab) {
  const login = tab === "login";
  $("login-form").hidden = !login;
  $("register-form").hidden = login;
  $("login-tab").classList.toggle("active", login);
  $("register-tab").classList.toggle("active", !login);
  $("login-tab").setAttribute("aria-pressed", String(login));
  $("register-tab").setAttribute("aria-pressed", String(!login));
}

function showSection(name, { focusHeading = false, loadData = true } = {}) {
  const selected = sections[name];
  if (!selected || (name === "hr" && $("hr-nav-link").hidden)) {
    return;
  }
  document.querySelectorAll(".content-section").forEach((section) => {
    section.hidden = section.id !== selected.id;
  });
  document.querySelectorAll("[data-section]").forEach((link) => {
    const active = link.dataset.section === name;
    link.classList.toggle("active", active);
    if (active) {
      link.setAttribute("aria-current", "page");
    } else {
      link.removeAttribute("aria-current");
    }
  });
  setText("current-section-name", selected.label);
  if (focusHeading) {
    const heading = $(selected.heading);
    heading.setAttribute("tabindex", "-1");
    heading.focus();
  }
  if (loadData) {
    if (selected.path) {
      void loadSectionData(selected);
    } else if (selected.load) {
      void selected.load();
    }
  }
}

function statusBadge(value) {
  const text = valueText(value);
  const badge = node("span", "status-badge", text);
  const normalized = text.toLowerCase();
  if (normalized === "paid" || normalized === "complete" || normalized === "pending") {
    badge.classList.add(`status-${normalized}`);
  }
  return badge;
}

function recentPayRow(item) {
  const row = node("div", "record-row");
  const main = node("div", "record-main");
  main.append(node("strong", "record-title", item.period));
  main.append(node("span", "record-subtitle", `Paid ${displayDate(item.paid_on)}`));
  row.append(main, node("strong", "record-amount", money(item.net_cents)));
  return row;
}

function calendarRow(item) {
  const row = node("div", "calendar-row");
  const parsed = dateValue(item.date);
  const dateBox = node("div", "calendar-date");
  dateBox.append(node("strong", "", parsed ? String(parsed.getUTCDate()) : "—"));
  dateBox.append(node("span", "", parsed ? shortMonth.format(parsed) : ""));
  const main = node("div", "record-main");
  main.append(node("strong", "record-title", item.label));
  main.append(node("span", "record-subtitle", displayDate(item.date)));
  row.append(dateBox, main, node("span", "status-badge", item.kind));
  return row;
}

function payHistoryRow(item) {
  const row = document.createElement("tr");
  const values = [
    valueText(item.period),
    displayDate(item.paid_on),
    money(item.gross_cents),
    money(item.deductions_cents),
    money(item.net_cents),
  ];
  values.forEach((value, index) => {
    row.append(node("td", index >= 2 ? "numeric" : "", value));
  });

  const statusCell = node("td");
  statusCell.append(statusBadge(item.status));
  row.append(statusCell);

  const previewButton = node("button", "button button-outline history-preview-button", "Preview");
  previewButton.type = "button";
  previewButton.dataset.periodStart = valueText(item.period_start, "");
  previewButton.disabled = employeePreview.busy || !dateValue(item.period_start);
  previewButton.setAttribute("aria-label", `Preview payslip for ${valueText(item.period, "this period")}`);
  previewButton.addEventListener("click", () => {
    void startEmployeePreview(item.period_start, valueText(item.period, "this period"));
  });

  const previewCell = node("td");
  previewCell.append(previewButton);
  row.append(previewCell);
  return row;
}

function renderPayHistory(history) {
  if (history.length) {
    $("pay-history-body").replaceChildren(...history.map(payHistoryRow));
    return;
  }

  const row = document.createElement("tr");
  const cell = node("td", "empty-state", "No pay history is available.");
  cell.colSpan = 7;
  row.append(cell);
  $("pay-history-body").replaceChildren(row);
}

function renderOverview(data) {
  const history = Array.isArray(data.pay_history) ? data.pay_history : [];
  const ytd = data.year_to_date || {};
  const calendar = Array.isArray(data.pay_calendar) ? data.pay_calendar : [];
  const latest = history[0];

  setText("latest-net", latest ? money(latest.net_cents) : "—");
  setText("latest-period", latest ? `${valueText(latest.period)} · ${displayDate(latest.paid_on)}` : "No pay periods available");
  setText("ytd-gross", money(ytd.gross_cents));
  setText("ytd-deductions", money(ytd.deductions_cents));

  renderList("recent-pay-list", history, recentPayRow, "No payslips are available yet.", 3);
  renderList("upcoming-pay-list", calendar, calendarRow, "No pay dates are available.", 3);
}

async function loadSectionData(section) {
  const generation = sessionState.generation;
  try {
    const data = await requestJSON(section.path);
    if (generation !== sessionState.generation) {
      return;
    }
    section.render(data);
    setLoadError(section.errorId, "");
  } catch (error) {
    if (generation !== sessionState.generation) {
      return;
    }
    setLoadError(section.errorId, `${section.failureMessage} ${error.message}`);
  }
}

function setLoadError(id, textValue) {
  const element = $(id);
  element.textContent = textValue;
  element.hidden = !textValue;
}

function setHistoryYears(years) {
  const select = $("history-year");
  const selected = select.value;
  const all = document.createElement("option");
  all.value = "";
  all.textContent = "All years";
  const options = [all];
  for (const year of years) {
    if (!Number.isInteger(year)) {
      continue;
    }
    const option = document.createElement("option");
    option.value = String(year);
    option.textContent = String(year);
    options.push(option);
  }
  select.replaceChildren(...options);
  if (options.some((option) => option.value === selected)) {
    select.value = selected;
  }
}

async function loadHistory() {
  const serial = ++historyState.request;
  const generation = sessionState.generation;
  const year = $("history-year").value;
  const query = year ? `?year=${encodeURIComponent(year)}` : "";
  try {
    const data = await requestJSON(`/api/payroll/history${query}`);
    if (serial !== historyState.request || generation !== sessionState.generation) {
      return;
    }
    setHistoryYears(Array.isArray(data.available_years) ? data.available_years : []);
    renderPayHistory(Array.isArray(data.pay_history) ? data.pay_history : []);
    setLoadError("pay-history-error", "");
  } catch (error) {
    if (serial !== historyState.request || generation !== sessionState.generation) {
      return;
    }
    setLoadError("pay-history-error", `Pay history is unavailable. ${error.message}`);
  }
}

function deductionRow(item) {
  const row = node("div", "detail-row");
  row.append(node("span", "record-title", item.label));
  row.append(node("strong", "record-amount", money(item.amount_cents)));
  return row;
}

function renderDeductions(data) {
  const totals = data.year_to_date || {};
  const breakdown = Array.isArray(data.deduction_breakdown) ? data.deduction_breakdown : [];
  setText("deductions-ytd", money(totals.deductions_cents));
  setText("ytd-net", money(totals.net_cents));
  renderList("deduction-breakdown", breakdown, deductionRow, "No deduction details are available.");
}

function renderProfile(profile) {
  setText("profile-name", profile.name);
  setText("profile-email", profile.email);
  setText("profile-number", profile.employee_number);
  setText("profile-department", profile.department);
  setText("profile-schedule", profile.pay_schedule);
  setText("profile-location", profile.work_location);
  $("contact-phone").value = profile.phone || "";
  $("contact-address").value = profile.mailing_address || "";
}

function resetPayrollView() {
  historyState.request++;
  $("history-year").value = "";
  setHistoryYears([]);
  for (const id of ["latest-net", "ytd-gross", "ytd-deductions", "deductions-ytd", "ytd-net"]) {
    setText(id, "—");
  }
  setText("latest-period", "Most recent pay period");
  $("recent-pay-list").replaceChildren(emptyState("Loading payroll records…"));
  $("upcoming-pay-list").replaceChildren(emptyState("Loading pay dates…"));
  $("calendar-list").replaceChildren(emptyState("Loading pay dates…"));
  $("deduction-breakdown").replaceChildren(emptyState("Loading deductions…"));
  renderPayHistory([]);
  for (const id of ["overview-error", "pay-history-error", "deductions-error", "calendar-error"]) {
    setLoadError(id, "");
  }
}

function resetAccountView() {
  for (const id of ["profile-name", "profile-email", "profile-number", "profile-department", "profile-schedule", "profile-location"]) {
    setText(id, "—");
  }
  $("contact-form").reset();
  message("contact-status", "");
  setLoadError("profile-error", "");
}

async function loadHRTemplate() {
  const generation = sessionState.generation;
  try {
    const body = await requestJSON("/api/hr/template");
    if (generation === sessionState.generation) {
      $("template-editor").value = body.template || "";
      setText("hr-flag", body.flag);
    }
  } catch (error) {
    if (generation === sessionState.generation) {
      message("template-status", error.message, "error");
    }
  }
}

async function saveContact(event) {
  event.preventDefault();
  const generation = sessionState.generation;
  const button = $("contact-form").querySelector("button[type=submit]");
  button.disabled = true;
  message("contact-status", "Saving contact details…");
  try {
    const data = await requestJSON("/api/profile", {
      method: "PUT",
      json: {
        phone: $("contact-phone").value.trim(),
        mailing_address: $("contact-address").value.trim(),
      },
    });
    if (generation !== sessionState.generation) {
      return;
    }
    renderProfile(data.profile || {});
    message("contact-status", "Contact details saved.", "success");
  } catch (error) {
    if (generation !== sessionState.generation) {
      return;
    }
    message("contact-status", error.message, "error");
  } finally {
    button.disabled = false;
  }
}

function clearEmployeePreview() {
  employeePreview.generation++;
  clearTimeout(employeePreview.timer);
  employeePreview.timer = null;
  setEmployeePreviewBusy(false);
  message("employee-preview-status", "");
  $("employee-pdf-panel").hidden = true;
  setText("employee-pdf-title", "Payslip preview");
  $("employee-pdf-frame").removeAttribute("src");
  $("employee-pdf-link").removeAttribute("href");
}

function clearDraftPreview() {
  draftPreview.generation++;
  $("hr-pdf-panel").hidden = true;
  $("hr-pdf-frame").removeAttribute("src");
  $("hr-pdf-link").removeAttribute("href");
  if (draftPreview.url) {
    URL.revokeObjectURL(draftPreview.url);
  }
  draftPreview.url = null;
}

async function refreshSession() {
  const generation = ++sessionState.generation;
  let user;
  try {
    const body = await requestJSON("/api/me");
    user = body.authenticated ? body.user : null;
  } catch {
    user = null;
  }
  if (generation !== sessionState.generation) {
    return;
  }

  clearEmployeePreview();
  clearDraftPreview();
  resetPayrollView();
  resetAccountView();
  $("template-editor").value = "";
  setText("hr-flag", "—");
  message("template-status", "");
  $("app-view").hidden = true;
  showSection("overview", { loadData: false });
  $("auth-view").hidden = Boolean(user);
  $("app-view").hidden = !user;
  $("account").hidden = !user;
  if (!user) {
    return;
  }

  setText("account-name", user.name || user.email || "Employee");
  setText("account-role", user.role || "employee");
  setText("profile-name", user.name);
  setText("profile-email", user.email);
  const isHR = String(user.role).toLowerCase() === "hr";
  $("hr-nav-link").hidden = !isHR;
  const loads = [loadSectionData(sections.overview)];
  if (isHR) {
    loads.push(loadHRTemplate());
  }
  await Promise.all(loads);
}

async function submitAccount(event, endpoint, statusId) {
  event.preventDefault();
  const form = event.currentTarget;
  const button = form.querySelector("button[type=submit]");
  const body = Object.fromEntries(new FormData(form));
  button.disabled = true;
  message(statusId, endpoint === "/api/register" ? "Creating account…" : "Signing in…");
  try {
    await request(endpoint, { method: "POST", json: body });
    form.reset();
    message(statusId, "");
    await refreshSession();
  } catch (error) {
    message(statusId, error.message, "error");
  } finally {
    button.disabled = false;
  }
}

async function pollEmployeePreview(id, started, generation, periodLabel) {
  if (generation !== employeePreview.generation) {
    return;
  }
  try {
    employeePreview.timer = null;
    const body = await requestJSON(`/api/previews/${encodeURIComponent(id)}`);
    if (generation !== employeePreview.generation) {
      return;
    }
    if (body.state === "ready") {
      const url = `/api/previews/${encodeURIComponent(id)}/pdf`;
      $("employee-pdf-link").href = url;
      $("employee-pdf-frame").src = url;
      $("employee-pdf-panel").hidden = false;
      message("employee-preview-status", `Your payslip preview${periodLabel ? ` for ${periodLabel}` : ""} is ready.`, "success");
      setEmployeePreviewBusy(false);
      return;
    }
    if (body.state === "failed") {
      throw new Error("Could not generate this preview.");
    }
    if (body.state !== "queued") {
      throw new Error("Unknown preview status.");
    }
    if (Date.now() - started > 30000) {
      throw new Error("The preview is taking longer than expected. Please try again.");
    }
    employeePreview.timer = setTimeout(() => pollEmployeePreview(id, started, generation, periodLabel), 800);
  } catch (error) {
    if (generation !== employeePreview.generation) {
      return;
    }
    message("employee-preview-status", error.message, "error");
    setEmployeePreviewBusy(false);
  }
}

function setEmployeePreviewBusy(busy) {
  employeePreview.busy = busy;
  $("employee-preview-button").disabled = busy;
  document.querySelectorAll(".history-preview-button").forEach((button) => {
    button.disabled = busy || !dateValue(button.dataset.periodStart);
  });
}

async function startEmployeePreview(periodStart = "", periodLabel = "") {
  if (employeePreview.busy) {
    return;
  }
  clearEmployeePreview();
  const generation = employeePreview.generation;
  setEmployeePreviewBusy(true);
  message("employee-preview-status", `Preparing your payslip${periodLabel ? ` for ${periodLabel}` : ""}…`);
  setText("employee-pdf-title", `Payslip preview${periodLabel ? ` · ${periodLabel}` : ""}`);
  if (periodStart) {
    $("employee-preview-status").scrollIntoView({ block: "center" });
  }
  try {
    const options = periodStart ? { method: "POST", json: { period_start: periodStart } } : { method: "POST" };
    const body = await requestJSON("/api/previews", options);
    if (generation !== employeePreview.generation) {
      return;
    }
    if (!body.id) {
      throw new Error("The preview did not start.");
    }
    await pollEmployeePreview(body.id, Date.now(), generation, periodLabel);
  } catch (error) {
    if (generation !== employeePreview.generation) {
      return;
    }
    message("employee-preview-status", error.message, "error");
    setEmployeePreviewBusy(false);
  }
}

async function saveTemplate() {
  const generation = sessionState.generation;
  const button = $("template-save-button");
  button.disabled = true;
  message("template-status", "Saving template…");
  try {
    await request("/api/hr/template", {
      method: "PUT",
      json: { template: $("template-editor").value },
    });
    if (generation !== sessionState.generation) {
      return;
    }
    message("template-status", "Template saved.", "success");
  } catch (error) {
    if (generation !== sessionState.generation) {
      return;
    }
    message("template-status", error.message, "error");
  } finally {
    button.disabled = false;
  }
}

async function previewTemplate() {
  const generation = ++draftPreview.generation;
  const button = $("template-preview-button");
  button.disabled = true;
  message("template-status", "Generating draft preview…");
  $("hr-pdf-panel").hidden = true;
  try {
    const response = await request("/api/hr/template/preview", {
      method: "POST",
      json: { template: $("template-editor").value },
    });
    const blob = await response.blob();
    if (generation !== draftPreview.generation) {
      return;
    }
    if (draftPreview.url) {
      URL.revokeObjectURL(draftPreview.url);
    }
    draftPreview.url = URL.createObjectURL(blob);
    $("hr-pdf-link").href = draftPreview.url;
    $("hr-pdf-frame").src = draftPreview.url;
    $("hr-pdf-panel").hidden = false;
    message("template-status", "Draft preview is ready.", "success");
  } catch (error) {
    if (generation !== draftPreview.generation) {
      return;
    }
    message("template-status", error.message, "error");
  } finally {
    button.disabled = false;
  }
}

$("today-label").textContent = new Intl.DateTimeFormat("en-US", { year: "numeric", month: "long", day: "numeric" }).format(new Date());
document.querySelectorAll("[data-section]").forEach((link) => {
  link.addEventListener("click", () => showSection(link.dataset.section));
});
document.querySelectorAll("[data-open-section]").forEach((button) => {
  button.addEventListener("click", () => showSection(button.dataset.openSection, { focusHeading: true }));
});
$("history-year").addEventListener("change", () => void loadHistory());
$("contact-form").addEventListener("submit", saveContact);
$("login-tab").addEventListener("click", () => showAuthTab("login"));
$("register-tab").addEventListener("click", () => showAuthTab("register"));
$("login-form").addEventListener("submit", (event) => submitAccount(event, "/api/login", "login-status"));
$("register-form").addEventListener("submit", (event) => submitAccount(event, "/api/register", "register-status"));
$("logout-button").addEventListener("click", async () => {
  try {
    await request("/api/logout", { method: "POST" });
  } finally {
    await refreshSession();
  }
});
$("employee-preview-button").addEventListener("click", () => void startEmployeePreview());
$("template-save-button").addEventListener("click", saveTemplate);
$("template-preview-button").addEventListener("click", previewTemplate);
refreshSession();
