/* POS Device Bridge compatibility subset for applications migrating from QZ.
 * Supported: websocket.connect/disconnect/isActive, printers.find,
 * configs.create, and raw/pixel qz.print. Other QZ APIs intentionally throw. */
(function (root) {
  "use strict";
  const state = { base: "http://127.0.0.1:17321", token: "" };
  const request = async (path, options = {}) => {
    const headers = { "Content-Type": "application/json", ...(options.headers || {}) };
    if (state.token) headers.Authorization = `Bearer ${state.token}`;
    const response = await fetch(state.base + path, { ...options, headers });
    const value = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(value.error || `POS Bridge request failed (${response.status})`);
    return value;
  };
  const bytes = value => {
    if (value instanceof Uint8Array) return value;
    if (Array.isArray(value)) return new Uint8Array(value);
    return new TextEncoder().encode(String(value ?? ""));
  };
  const decode = item => {
    if (item?.flavor === "base64") return Uint8Array.from(atob(item.data), c => c.charCodeAt(0));
    if (item?.flavor === "hex") return new Uint8Array(String(item.data).replace(/0x|\\x|[^0-9a-f]/gi, "").match(/.{1,2}/g)?.map(v => parseInt(v, 16)) || []);
    return bytes(item?.data ?? item);
  };
  const base64 = value => {
    if (value?.flavor === "base64") return String(value.data || "");
    const data = decode(value); let binary = ""; for (const byte of data) binary += String.fromCharCode(byte); return btoa(binary);
  };
  const printOptions = config => {
    const units = config.units === "mm" ? 1 / 25.4 : 1;
    const size = config.size || {};
    const margins = typeof config.margins === "number" ? { top:config.margins, right:config.margins, bottom:config.margins, left:config.margins } : (config.margins || {});
    const duplex = config.duplex === true || config.duplex === "duplex" || config.duplex === "long-edge" ? "long_edge" : config.duplex === "short-edge" || config.duplex === "tumble" ? "short_edge" : config.duplex === false || config.duplex === "one-sided" ? "one_sided" : "default";
    return { pageWidthInches:Number(size.width || 0)*units, pageHeightInches:Number(size.height || 0)*units, marginTopInches:Number(margins.top || 0)*units, marginRightInches:Number(margins.right || 0)*units, marginBottomInches:Number(margins.bottom || 0)*units, marginLeftInches:Number(margins.left || 0)*units, orientation:config.orientation || "portrait", duplex, colorMode:config.colorType === "grayscale" ? "grayscale" : config.colorType === "color" ? "color" : "default", copies:Number(config.copies || 1), scaleFactor:Number(config.scaleContent === false ? 1 : config.scaleFactor || 1), pagesPerSide:Number(config.pagesPerSide || 1), pageRanges:config.pageRanges || "", printBackgrounds:config.rasterize !== false, headerAndFooter:false };
  };
  const unsupported = name => () => Promise.reject(new Error(`${name} is outside the POS Device Bridge QZ compatibility subset`));
  const qz = {
    websocket: {
      connect: async options => { if (options?.host) state.base = `${options.usingSecure === false ? "http" : "https"}://${options.host}:${options.port || 17321}`; const result = await request("/v1/session", { method: "POST" }); state.token = result.token; },
      disconnect: async () => { state.token = ""; },
      isActive: () => Boolean(state.token)
    },
    printers: {
      find: async query => { const values = (await request("/v1/devices")).devices.filter(d => d.type === "printer"); if (query == null) return values.map(d => d.name); const match = values.find(d => d.name === query || d.id === query); if (!match) throw new Error(`Printer not found: ${query}`); return match.name; }
    },
    configs: { create: (printer, options = {}) => ({ printer, ...options }) },
    print: async (config, data) => {
      const devices = (await request("/v1/devices")).devices.filter(d => d.type === "printer");
      const printer = devices.find(d => d.name === config.printer || d.id === config.printer);
      if (!printer) throw new Error(`Printer not found: ${config.printer}`);
      const items = Array.isArray(data) ? data : [data];
      if (items.length === 1 && items[0]?.type === "pixel") {
        const item = items[0]; const format = String(item.format || "image").toLowerCase();
        const capability = format === "pdf" ? "PRINT_PDF" : format === "html" ? "PRINT_HTML" : "PRINT_IMAGE";
        const payload = { format, options:printOptions(config) };
        if (format === "html" && item.flavor !== "base64") payload.text = String(item.data || ""); else payload.dataBase64 = base64(item);
        return request("/v1/commands", { method:"POST", body:JSON.stringify({ deviceId:printer.id, capability, action:"qz_pixel_print", payload }) });
      }
      const parts = items.map(decode); const length = parts.reduce((n, p) => n + p.length, 0); const merged = new Uint8Array(length); let offset = 0; for (const part of parts) { merged.set(part, offset); offset += part.length; }
      let binary = ""; for (const value of merged) binary += String.fromCharCode(value);
      return request("/v1/commands", { method: "POST", body: JSON.stringify({ deviceId: printer.id, capability: "PRINT", action: "qz_raw_print", payload: { dataBase64: btoa(binary) } }) });
    },
    usb: { claimDevice: unsupported("qz.usb"), readData: unsupported("qz.usb"), sendData: unsupported("qz.usb") },
    hid: { claimDevice: unsupported("qz.hid"), readData: unsupported("qz.hid"), sendData: unsupported("qz.hid") },
    serial: { findPorts: unsupported("qz.serial") },
    security: { setCertificatePromise: () => {}, setSignaturePromise: () => {} }
  };
  root.qz = qz;
})(typeof window === "undefined" ? globalThis : window);
