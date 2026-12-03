const content = document.querySelector("#content");
const toast = document.querySelector("#toast");
const pageNames = {
  overview: "Dashboard", devices: "Devices", printers: "Printers", scanners: "Scanners",
  drivers: "Driver Finder", access: "Website Access", activity: "History", diagnostics: "Diagnostics", settings: "Settings"
};
const state = { page: "overview", devices: [], filter: "all", query: "", toastTimer: null };

const icons = {
  bridge: '<svg viewBox="0 0 24 24"><path d="M5 12h14M12 5v14M7 7l10 10M17 7 7 17"/></svg>',
  device: '<svg viewBox="0 0 24 24"><rect x="4" y="5" width="16" height="11" rx="2"/><path d="M8 20h8M12 16v4"/></svg>',
  globe: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>',
  session: '<svg viewBox="0 0 24 24"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M19 8v6M22 11h-6"/></svg>'
};

function esc(value) {
  return String(value ?? "").replace(/[&<>'"]/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;","'":"&#39;",'"':"&quot;"}[c]));
}

async function api(path, options = {}) {
  const response = await fetch(path, { credentials: "same-origin", ...options, headers: { "Content-Type": "application/json", ...(options.headers || {}) } });
  if (response.status === 401) {
    throw new Error("Dashboard session expired. Reopen POS Device Bridge from the tray.");
  }
  const payload = response.status === 204 ? null : await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(payload?.error || `Request failed (${response.status})`);
  return payload;
}

function showToast(message, error = false) {
  clearTimeout(state.toastTimer);
  toast.textContent = message;
  toast.className = `toast show${error ? " error" : ""}`;
  state.toastTimer = setTimeout(() => { toast.className = "toast"; }, 3800);
}

function heading(title, soft, subtitle, action = "") {
  return `<div class="page-heading"><div><p class="eyebrow">Local hardware service</p><h1>${esc(title)} <span class="soft">${esc(soft)}</span></h1><p class="subtitle">${esc(subtitle)}</p></div>${action}</div>`;
}

function skeleton() {
  return `<div class="content-inner"><div class="page-heading"><div><div class="skeleton" style="width:340px;min-height:48px;border-radius:14px"></div></div></div><div class="stats-grid">${'<div class="card skeleton"></div>'.repeat(4)}</div><div class="card skeleton" style="min-height:290px"></div></div>`;
}

function setActiveNav(page) {
  document.querySelectorAll("[data-page]").forEach(button => button.classList.toggle("active", button.dataset.page === page));
}

function friendlyType(type) {
  return ({ printer: "Printer", scanner: "Scanner", cash_drawer: "Cash drawer", payment_terminal: "Payment terminal" })[type] || type.replaceAll("_", " ");
}

function formatDuration(seconds) {
  if (seconds < 60) return `${seconds}s`;
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m`;
  return `${Math.floor(seconds / 3600)}h ${Math.floor((seconds % 3600) / 60)}m`;
}

function formatTime(value) {
  const date = new Date(value);
  return Number.isNaN(date.valueOf()) ? "—" : new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" }).format(date);
}

function statCard(label, value, note, icon, accent = false) {
  return `<article class="card stat-card${accent ? " accent" : ""}"><div class="stat-top"><span>${esc(label)}</span><span class="stat-icon">${icon}</span></div><div class="stat-value">${esc(value)}</div><div class="stat-note">${esc(note)}</div></article>`;
}

async function renderOverview() {
  const [deviceData, diagnostics, activityData] = await Promise.all([
    api("/internal/v1/devices"), api("/internal/v1/diagnostics"), api("/internal/v1/activity")
  ]);
  state.devices = deviceData.devices || [];
  const devices = state.devices;
  const connected = devices.filter(d => d.connected).length;
  const exposed = devices.filter(d => d.exposeToWebsite).length;
  const counts = ["printer", "scanner", "cash_drawer", "payment_terminal"].map(type => devices.filter(d => d.type === type).length);
  const maxCount = Math.max(1, ...counts);
  const recent = (activityData.events || []).slice(-3).reverse();
  const bars = counts.map((count, index) => `<div class="bar-group"><div class="bar${index === 0 ? " active" : ""}" style="height:${Math.max(18, count / maxCount * 160)}px;flex:0 0 auto"></div><span class="bar-label">${["Print","Scan","Drawer","Pay"][index]}</span></div>`).join("");
  const recentRows = recent.length ? recent.map(event => `<div class="summary-row"><div><div class="summary-name">${esc(event.eventType)}</div><div class="summary-meta">${esc(event.deviceId || "Bridge service")}</div></div><span class="badge off">${esc(formatTime(event.timestamp))}</span></div>`).join("") : `<div class="empty"><strong>No activity yet</strong>Run a TEST device action to create an event.</div>`;

  content.innerHTML = `<div class="content-inner">
    ${heading("Welcome back,", "your bridge is ready", "A clear view of every local POS device, browser permission, and service event.", '<button class="button primary" data-page="devices">Manage devices</button>')}
    <div class="stats-grid">
      ${statCard("Bridge status", "Ready", `Uptime ${formatDuration(diagnostics.uptimeSeconds)}`, icons.bridge, true)}
      ${statCard("Connected devices", `${connected}/${devices.length}`, "Registered on this machine", icons.device)}
      ${statCard("Website enabled", exposed, "Visible to approved origins", icons.globe)}
      ${statCard("Browser sessions", diagnostics.browserSessions, "Active local connections", icons.session)}
    </div>
    <div class="dashboard-grid">
      <article class="card"><div class="card-head"><div><h2>Device portfolio</h2><p>Registered hardware by category</p></div><span class="badge"><span class="dot"></span>${connected} online</span></div><div class="card-body"><div class="chart-wrap">${bars}</div></div></article>
      <div class="stack">
        <article class="card"><div class="card-head"><div><h2>Recent activity</h2><p>Latest bridge events</p></div><button class="button small" data-page="activity">View all</button></div><div class="card-body device-summary">${recentRows}</div></article>
        <article class="card detail-card"><h2>Secure by default</h2><p class="subtitle">Only approved local websites can create sessions. Device visibility is controlled per device.</p><button class="button" data-page="access">Review access</button></article>
      </div>
    </div>
  </div>`;
}

function deviceRows(devices) {
  if (!devices.length) return `<tr><td colspan="5"><div class="empty"><strong>No matching devices</strong>Connect hardware or choose another category.</div></td></tr>`;
  return devices.map(device => {
    const canTest = ["printer", "scanner", "cash_drawer", "payment_terminal"].includes(device.type);
    const search = `${device.name} ${device.id} ${device.type} ${device.status || ""}`.toLowerCase();
    return `<tr data-device-row data-search="${esc(search)}">
      <td><div class="name-cell"><span class="device-icon">${esc(device.type.slice(0,2))}</span><div><div class="name-main">${esc(device.name)}</div><div class="name-sub">${esc(device.id)}</div></div></div></td>
      <td>${esc(friendlyType(device.type))}${device.virtual ? ' <span class="badge off">TEST</span>' : ""}</td>
      <td><span class="badge${device.connected ? "" : " warn"}"><span class="dot"></span>${device.connected ? "Connected" : esc(device.status || "Offline")}</span></td>
      <td><span class="badge ${device.exposeToWebsite ? "" : "off"}">${device.exposeToWebsite ? "Enabled" : "Hidden"}</span></td>
      <td><div class="row-actions">${canTest ? `<button class="button small" data-action="test" data-id="${esc(device.id)}">Test</button>` : ""}<button class="button small ${device.exposeToWebsite ? "danger" : "primary"}" data-action="visibility" data-id="${esc(device.id)}">${device.exposeToWebsite ? "Hide" : "Enable"}</button></div></td>
    </tr>`;
  }).join("");
}

async function renderDevices(initialFilter = state.filter) {
  const data = await api("/internal/v1/devices");
  state.devices = data.devices || [];
  state.filter = initialFilter;
  const filters = [
    ["all", "All devices"], ["printer", "Printers"], ["scanner", "Scanners"],
    ["cash_drawer", "Cash drawers"], ["payment_terminal", "Payment terminals"]
  ];
  const filtered = initialFilter === "all" ? state.devices : state.devices.filter(d => d.type === initialFilter);
  content.innerHTML = `<div class="content-inner">
    ${heading(initialFilter === "all" ? "Your" : friendlyType(initialFilter), initialFilter === "all" ? "connected devices" : "devices", "Find attached hardware, search the device list, and run safe tests from one place.", '<div class="heading-actions"><button class="button" data-page="drivers">Driver finder</button><button class="button primary" data-action="discover">Find devices</button></div>')}
    <article class="card table-card">
      <div class="toolbar"><div class="chips">${filters.map(([key,label]) => `<button class="chip${key === initialFilter ? " active" : ""}" data-filter="${key}">${label}</button>`).join("")}</div><div class="toolbar-tools"><label class="search-box"><span class="sr-only">Search devices</span><svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="11" cy="11" r="7"/><path d="m20 20-4-4"/></svg><input id="device-search" type="search" placeholder="Search devices" value="${esc(state.query)}"></label><span id="shown-count" class="badge off">${filtered.length} shown</span></div></div>
      <div style="overflow:auto"><table class="data-table"><thead><tr><th>Device</th><th>Category</th><th>Status</th><th>Website access</th><th style="text-align:right">Actions</th></tr></thead><tbody>${deviceRows(filtered)}</tbody></table></div>
    </article>
  </div>`;
  applyDeviceSearch();
}

function applyDeviceSearch() {
  const query = state.query.trim().toLowerCase();
  let shown = 0;
  content.querySelectorAll("[data-device-row]").forEach(row => {
    const visible = !query || row.dataset.search.includes(query);
    row.hidden = !visible;
    if (visible) shown++;
  });
  const count = content.querySelector("#shown-count");
  if (count) count.textContent = `${shown} shown`;
}

function driverRows(values) {
  if (!values.length) return `<tr><td colspan="5"><div class="empty"><strong>No matching hardware found</strong>Windows did not report any POS-related or problem devices.</div></td></tr>`;
  return values.map(value => `<tr><td><div class="name-cell"><span class="device-icon">${value.problemCode === 0 ? "OK" : "!"}</span><div><div class="name-main">${esc(value.name)}</div><div class="name-sub">${esc(value.deviceId)}</div></div></div></td><td>${esc(value.manufacturer || "Unknown")}</td><td>${esc(value.class || "Other")}</td><td><span class="badge${value.problemCode === 0 ? "" : " warn"}"><span class="dot"></span>${esc(value.issue)}</span></td><td>${esc(value.status || "Unknown")}</td></tr>`).join("");
}

async function renderDrivers() {
  const data = await api("/internal/v1/drivers");
  const values = data.drivers || [];
  const missing = values.filter(value => value.problemCode === 28).length;
  const attention = values.filter(value => value.problemCode !== 0).length;
  content.innerHTML = `<div class="content-inner">
    ${heading("Windows", "driver finder", "Scan present hardware using Windows device information and identify missing or unhealthy drivers.", '<button class="button primary" data-action="driver-scan">Scan drivers</button>')}
    <div class="driver-summary"><span class="badge"><span class="dot"></span>${values.length} devices checked</span><span class="badge${missing ? " warn" : ""}">${missing} missing drivers</span><span class="badge${attention ? " warn" : ""}">${attention} need attention</span></div>
    <article class="card table-card"><div style="overflow:auto"><table class="data-table"><thead><tr><th>Windows device</th><th>Manufacturer</th><th>Class</th><th>Driver result</th><th>Windows status</th></tr></thead><tbody>${driverRows(values)}</tbody></table></div></article>
  </div>`;
}

async function renderAccess() {
  const access = await api("/internal/v1/permissions");
  const origins = access.approvedOrigins || [];
  const pending = access.pendingRequests || [];
  content.innerHTML = `<div class="content-inner">
    ${heading("Website", "access control", "Keep browser permissions explicit, reviewable, and local to this machine.")}
    <div class="detail-grid">
      <article class="card detail-card"><h2>Permission mode</h2><p class="subtitle">Choose how approved origins request a local browser session.</p><div class="setting-row"><div><strong>Current policy</strong><p>Changes save immediately.</p></div><select id="permission-mode" class="select"><option value="ASK_EVERY_TIME"${access.mode === "ASK_EVERY_TIME" ? " selected" : ""}>Ask every time</option><option value="ALLOW_ALL_TIME"${access.mode === "ALLOW_ALL_TIME" ? " selected" : ""}>Allow all the time</option><option value="DENIED"${access.mode === "DENIED" ? " selected" : ""}>Deny access</option></select></div><button class="button primary" data-action="save-access">Save permission mode</button></article>
      <article class="card detail-card"><h2>Pending requests</h2><p class="subtitle">One-time browser requests waiting for approval.</p>${pending.length ? `<ul class="detail-list">${pending.map(request => `<li><span>${esc(request.origin)}</span><button class="button small primary" data-action="approve" data-id="${esc(request.id)}">Approve once</button></li>`).join("")}</ul>` : `<div class="empty"><strong>No pending requests</strong>New requests will appear here.</div>`}</article>
      <article class="card detail-card" style="grid-column:1/-1"><h2>Approved origins</h2><p class="subtitle">These local web origins are eligible to request a session.</p><ul class="detail-list">${origins.length ? origins.map(origin => `<li><span>${esc(origin)}</span><span class="badge"><span class="dot"></span>Approved</span></li>`).join("") : '<li><span>No origins approved</span></li>'}</ul></article>
    </div>
  </div>`;
}

async function renderActivity() {
  const data = await api("/internal/v1/activity");
  const events = (data.events || []).slice().reverse();
  const rows = events.length ? events.map(event => `<tr><td>${esc(formatTime(event.timestamp))}</td><td><span class="badge"><span class="dot"></span>${esc(event.eventType)}</span></td><td>${esc(event.deviceId || "Bridge service")}</td></tr>`).join("") : `<tr><td colspan="3"><div class="empty"><strong>No activity yet</strong>Events appear after device or browser actions.</div></td></tr>`;
  content.innerHTML = `<div class="content-inner">${heading("Recent", "activity", "A bounded local history of operational events—payloads are not retained.")}<article class="card table-card"><div class="card-head"><div><h2>Event history</h2><p>${events.length} recent events</p></div></div><div style="overflow:auto"><table class="data-table"><thead><tr><th>Time</th><th>Event</th><th>Device</th></tr></thead><tbody>${rows}</tbody></table></div></article></div>`;
}

async function renderDiagnostics() {
  const d = await api("/internal/v1/diagnostics");
  content.innerHTML = `<div class="content-inner">
    ${heading("Service", "diagnostics", "Live, on-demand health information for troubleshooting the local bridge.")}
    <div class="stats-grid">${statCard("Uptime", formatDuration(d.uptimeSeconds), "Since the service started", icons.bridge, true)}${statCard("Memory", `${(d.memoryAllocBytes/1048576).toFixed(1)} MB`, "Allocated Go memory", icons.device)}${statCard("Goroutines", d.goroutines, "Active service routines", icons.session)}${statCard("Event listeners", d.eventSubscribers, "Current subscribers", icons.globe)}</div>
    <article class="card detail-card"><h2>Connection summary</h2><ul class="detail-list"><li><span>Connected devices</span><strong>${d.connectedDevices} of ${d.registeredDevices}</strong></li><li><span>Browser sessions</span><strong>${d.browserSessions}</strong></li><li><span>Event subscribers</span><strong>${d.eventSubscribers}</strong></li><li><span>Local API</span><span class="badge"><span class="dot"></span>Healthy</span></li></ul></article>
  </div>`;
}

function serialRow(value = {}) {
  const option = (key, label) => `<option value="${key}"${value.deviceType === key ? " selected" : ""}>${label}</option>`;
  return `<tr data-serial-row><td><input class="text-input" data-field="name" value="${esc(value.name || "")}" placeholder="Counter scanner"></td><td><input class="text-input" data-field="id" value="${esc(value.id || "")}" placeholder="scanner-counter"></td><td><select class="select compact" data-field="deviceType">${option("printer","Printer")}${option("scanner","Scanner")}${option("cash_drawer","Cash drawer")}${option("payment_terminal","Payment terminal")}</select></td><td><input class="text-input compact" data-field="port" value="${esc(value.port || "COM3")}" placeholder="COM3"></td><td><input class="text-input compact" data-field="baudRate" type="number" value="${esc(value.baudRate || 9600)}"></td><td><select class="select compact" data-field="profile"><option value="raw"${value.profile === "raw" ? " selected" : ""}>Raw</option><option value="escpos"${value.profile === "escpos" ? " selected" : ""}>ESC/POS</option></select></td><td><button class="button small danger" data-action="remove-serial">Remove</button></td></tr>`;
}

function deviceTypeOptions(selected) {
  return [["printer","Printer"],["scanner","Scanner"],["cash_drawer","Cash drawer"],["payment_terminal","Payment terminal"]]
    .map(([key,label]) => `<option value="${key}"${selected === key ? " selected" : ""}>${label}</option>`).join("");
}

function hidRow(value = {}) {
  return `<tr data-hid-row><td><input class="text-input" data-field="name" value="${esc(value.name || "")}" placeholder="USB scanner"></td><td><input class="text-input" data-field="id" value="${esc(value.id || "")}" placeholder="hid-scanner"></td><td><select class="select compact" data-field="deviceType">${deviceTypeOptions(value.deviceType || "scanner")}</select></td><td><input class="text-input" data-field="path" value="${esc(value.path || "")}" placeholder="Device interface path or /dev/hidraw0"></td><td><input class="text-input compact" data-field="reportSize" type="number" min="1" max="65536" value="${esc(value.reportSize || 64)}"></td><td><label class="check-label"><input type="checkbox" data-field="streamOnStart"${value.streamOnStart ? " checked" : ""}> Auto stream</label></td><td><button class="button small danger" data-action="remove-hid">Remove</button></td></tr>`;
}

function usbRow(value = {}) {
  const endpoint = number => number ? `0x${Number(number).toString(16).padStart(2,"0").toUpperCase()}` : "";
  return `<tr data-usb-row><td><input class="text-input" data-field="name" value="${esc(value.name || "")}" placeholder="USB device"></td><td><input class="text-input" data-field="id" value="${esc(value.id || "")}" placeholder="usb-device"></td><td><select class="select compact" data-field="deviceType">${deviceTypeOptions(value.deviceType || "printer")}</select></td><td><input class="text-input" data-field="path" value="${esc(value.path || "")}" placeholder="WinUSB device interface path"></td><td><input class="text-input compact" data-field="inEndpoint" value="${esc(endpoint(value.inEndpoint))}" placeholder="0x81"></td><td><input class="text-input compact" data-field="outEndpoint" value="${esc(endpoint(value.outEndpoint))}" placeholder="0x01"></td><td><input class="text-input compact" data-field="transferSize" type="number" min="1" max="1048576" value="${esc(value.transferSize || 4096)}"></td><td><button class="button small danger" data-action="remove-usb">Remove</button></td></tr>`;
}

async function renderSettings() {
  const selected = document.documentElement.dataset.theme || "light";
  const [serial, hid, usb] = await Promise.all([api("/internal/v1/config/serial"), api("/internal/v1/config/hid"), api("/internal/v1/config/usb")]);
  content.innerHTML = `<div class="content-inner">
    ${heading("App", "settings", "Personalize the dashboard while keeping the bridge fast and local.")}
    <div class="detail-grid">
      <article class="card detail-card"><h2>Appearance</h2><p class="subtitle">The reference-inspired light theme is the default. Dark mode keeps green brand accents.</p><div class="setting-row"><div><strong>Color theme</strong><p>Saved on this computer.</p></div><select id="theme-select" class="select"><option value="light"${selected === "light" ? " selected" : ""}>Forest light</option><option value="dark"${selected === "dark" ? " selected" : ""}>Forest dark</option></select></div></article>
      <article class="card detail-card"><h2>About</h2><p class="subtitle">POS Device Bridge connects explicitly approved browser POS software to supported local hardware.</p><ul class="detail-list"><li><span>API</span><strong>v1</strong></li><li><span>Storage</span><strong>Local only</strong></li><li><span>Service status</span><span class="badge"><span class="dot"></span>Ready</span></li></ul></article>
      <article class="card table-card" style="grid-column:1/-1"><div class="card-head"><div><h2>Serial / COM devices</h2><p>Configure generic Windows serial printers, scanners, drawers, and payment transports.</p></div><button class="button small" data-action="add-serial">Add device</button></div><div style="overflow:auto"><table class="data-table"><thead><tr><th>Name</th><th>ID</th><th>Type</th><th>Port</th><th>Baud</th><th>Profile</th><th></th></tr></thead><tbody id="serial-rows">${(serial.devices || []).map(serialRow).join("")}</tbody></table></div><div class="settings-actions"><p>Defaults: 8 data bits, 1 stop bit, no parity. Payment transports return device responses without claiming transaction approval.</p><button class="button primary" data-action="save-serial">Save serial devices</button></div></article>
      <article class="card table-card" style="grid-column:1/-1"><div class="card-head"><div><h2>Raw HID devices</h2><p>Read, write, and continuously stream HID reports using a Windows interface path or Linux hidraw path.</p></div><button class="button small" data-action="add-hid">Add HID device</button></div><div style="overflow:auto"><table class="data-table"><thead><tr><th>Name</th><th>ID</th><th>Type</th><th>Device path</th><th>Report bytes</th><th>Streaming</th><th></th></tr></thead><tbody id="hid-rows">${(hid.devices || []).map(hidRow).join("")}</tbody></table></div><div class="settings-actions"><p>Auto stream reconnects after unplug/replug and publishes bounded hid.data events. Website access remains disabled until enabled on the Devices page.</p><button class="button primary" data-action="save-hid">Save HID devices</button></div></article>
      <article class="card table-card" style="grid-column:1/-1"><div class="card-head"><div><h2>Raw USB / WinUSB devices</h2><p>Read from an IN pipe and write to an OUT pipe on hardware using the Windows WinUSB driver.</p></div><button class="button small" data-action="add-usb">Add USB device</button></div><div style="overflow:auto"><table class="data-table"><thead><tr><th>Name</th><th>ID</th><th>Type</th><th>Device path</th><th>IN</th><th>OUT</th><th>Max bytes</th><th></th></tr></thead><tbody id="usb-rows">${(usb.devices || []).map(usbRow).join("")}</tbody></table></div><div class="settings-actions"><p>Use pipe IDs such as 0x81 and 0x01. The device must already be bound to WinUSB.</p><button class="button primary" data-action="save-usb">Save USB devices</button></div></article>
    </div>
  </div>`;
}

async function renderPage(page = state.page) {
  state.page = page;
  setActiveNav(page);
  content.innerHTML = skeleton();
  document.title = "POS Device Bridge";
  try {
    if (page === "overview") await renderOverview();
    else if (["devices", "printers", "scanners"].includes(page)) await renderDevices(page === "printers" ? "printer" : page === "scanners" ? "scanner" : state.filter);
    else if (page === "drivers") await renderDrivers();
    else if (page === "access") await renderAccess();
    else if (page === "activity") await renderActivity();
    else if (page === "diagnostics") await renderDiagnostics();
    else if (page === "settings") await renderSettings();
    content.focus({ preventScroll: true });
  } catch (error) {
    document.querySelector("#service-label").textContent = "Needs attention";
    content.innerHTML = `<div class="content-inner">${heading("Unable to load", "this page", error.message, '<button class="button primary" data-action="retry">Try again</button>')}<article class="card empty"><strong>Connection unavailable</strong>Reopen the dashboard from the tray if the session expired.</article></div>`;
    showToast(error.message, true);
  }
}

async function setBusy(button, task) {
  if (!button) return task();
  const label = button.textContent;
  button.disabled = true;
  button.textContent = "Working…";
  try { await task(); } finally { button.disabled = false; button.textContent = label; }
}

content.addEventListener("click", async event => {
  const pageButton = event.target.closest("[data-page]");
  if (pageButton) { renderPage(pageButton.dataset.page); return; }
  const filter = event.target.closest("[data-filter]");
  if (filter) { renderDevices(filter.dataset.filter); return; }
  const action = event.target.closest("[data-action]");
  if (!action) return;
  try {
    if (action.dataset.action === "retry") await renderPage();
    if (action.dataset.action === "discover") await setBusy(action, async () => {
      const result = await api("/internal/v1/devices/discover", { method: "POST" });
      state.devices = result.devices || [];
      showToast(`Device discovery completed. ${state.devices.length} devices registered.`);
      await renderDevices(state.filter);
    });
    if (action.dataset.action === "driver-scan") await setBusy(action, async () => {
      await renderDrivers();
      showToast("Windows driver scan completed.");
    });
    if (action.dataset.action === "visibility") await setBusy(action, async () => {
      const device = state.devices.find(d => d.id === action.dataset.id);
      await api(`/internal/v1/devices/${encodeURIComponent(device.id)}/visibility`, { method: "POST", body: JSON.stringify({ visible: !device.exposeToWebsite }) });
      showToast(`${device.name} is now ${device.exposeToWebsite ? "hidden from" : "enabled for"} websites.`);
      await renderDevices(state.filter);
    });
    if (action.dataset.action === "test") await setBusy(action, async () => {
      const device = state.devices.find(d => d.id === action.dataset.id);
      const commands = { printer: ["PRINT","test_print",{text:"POS Device Bridge test print\n\n"}], scanner: ["SCAN","simulate_scan",{value:"8901234567890",format:"CODE128"}], cash_drawer: ["OPEN_DRAWER","test_open",null], payment_terminal: ["PAYMENT","test_payment",{amount:1,currency:"TEST"}] };
      const [capability, commandAction, payload] = commands[device.type];
      await api("/internal/v1/commands", { method: "POST", body: JSON.stringify({ deviceId: device.id, capability, action: commandAction, payload }) });
      showToast(`${device.name} test completed successfully.`);
    });
    if (action.dataset.action === "approve") await setBusy(action, async () => { await api(`/internal/v1/access/${encodeURIComponent(action.dataset.id)}/approve`, { method: "POST" }); showToast("Browser access approved once."); await renderAccess(); });
    if (action.dataset.action === "save-access") await setBusy(action, async () => {
      const snapshot = await api("/internal/v1/permissions");
      const mode = document.querySelector("#permission-mode").value;
      await api("/internal/v1/permissions", { method: "PUT", body: JSON.stringify({ mode, approvedOrigins: snapshot.approvedOrigins || [] }) });
      showToast("Permission mode updated."); await renderAccess();
    });
    if (action.dataset.action === "add-serial") document.querySelector("#serial-rows").insertAdjacentHTML("beforeend", serialRow());
    if (action.dataset.action === "remove-serial") action.closest("[data-serial-row]").remove();
    if (action.dataset.action === "save-serial") await setBusy(action, async () => {
      const devices = [...document.querySelectorAll("[data-serial-row]")].map(row => {
        const get = name => row.querySelector(`[data-field="${name}"]`).value;
        return { id:get("id").trim(), name:get("name").trim(), deviceType:get("deviceType"), port:get("port").trim(), baudRate:Number(get("baudRate")), dataBits:8, stopBits:1, parity:"NONE", profile:get("profile"), exposeToWebsite:false };
      });
      await api("/internal/v1/config/serial", { method:"PUT", body:JSON.stringify({devices}) });
      showToast(`${devices.length} serial device configurations saved.`); await renderSettings();
    });
    if (action.dataset.action === "add-hid") document.querySelector("#hid-rows").insertAdjacentHTML("beforeend", hidRow());
    if (action.dataset.action === "remove-hid") action.closest("[data-hid-row]").remove();
    if (action.dataset.action === "save-hid") await setBusy(action, async () => {
      const devices = [...document.querySelectorAll("[data-hid-row]")].map(row => {
        const get = name => row.querySelector(`[data-field="${name}"]`).value;
        return { id:get("id").trim(), name:get("name").trim(), deviceType:get("deviceType"), path:get("path").trim(), reportSize:Number(get("reportSize")), streamOnStart:row.querySelector('[data-field="streamOnStart"]').checked, exposeToWebsite:false };
      });
      await api("/internal/v1/config/hid", { method:"PUT", body:JSON.stringify({devices}) });
      showToast(`${devices.length} HID device configurations saved.`); await renderSettings();
    });
    if (action.dataset.action === "add-usb") document.querySelector("#usb-rows").insertAdjacentHTML("beforeend", usbRow());
    if (action.dataset.action === "remove-usb") action.closest("[data-usb-row]").remove();
    if (action.dataset.action === "save-usb") await setBusy(action, async () => {
      const devices = [...document.querySelectorAll("[data-usb-row]")].map(row => {
        const get = name => row.querySelector(`[data-field="${name}"]`).value;
        const parseEndpoint = value => value.trim() ? Number(value.trim()) : 0;
        return { id:get("id").trim(), name:get("name").trim(), deviceType:get("deviceType"), path:get("path").trim(), inEndpoint:parseEndpoint(get("inEndpoint")), outEndpoint:parseEndpoint(get("outEndpoint")), transferSize:Number(get("transferSize")), exposeToWebsite:false };
      });
      await api("/internal/v1/config/usb", { method:"PUT", body:JSON.stringify({devices}) });
      showToast(`${devices.length} USB device configurations saved.`); await renderSettings();
    });
  } catch (error) { showToast(error.message, true); }
});

document.addEventListener("click", event => {
  const pageButton = event.target.closest("[data-page]");
  if (pageButton && !content.contains(pageButton)) renderPage(pageButton.dataset.page);
});

document.querySelector("#refresh").addEventListener("click", () => renderPage());
content.addEventListener("change", event => {
  if (event.target.id === "theme-select") {
    document.documentElement.dataset.theme = event.target.value;
    localStorage.setItem("posbridge-theme", event.target.value);
    showToast("Appearance updated.");
  }
});
content.addEventListener("input", event => {
  if (event.target.id === "device-search") {
    state.query = event.target.value;
    applyDeviceSearch();
  }
});

document.documentElement.dataset.theme = localStorage.getItem("posbridge-theme") || "light";
const requestedPage = location.hash.slice(1);
renderPage(pageNames[requestedPage] ? requestedPage : "overview");
