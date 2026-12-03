# QZ migration compatibility subset

`sdk/qz-compat/qz-tray.js` provides a migration layer for common raw-printing applications. It implements `qz.websocket.connect`, `disconnect`, `isActive`, `qz.printers.find`, `qz.configs.create`, and raw `qz.print` data using plain, base64, hexadecimal, arrays, or `Uint8Array` values.

It is not a complete copy of QZ Tray. USB, HID, serial lifecycle, pixel printing, certificate callbacks, printer-status subscriptions, and advanced print configuration throw explicit unsupported errors. Applications must not treat the shim as complete QZ API compatibility.
