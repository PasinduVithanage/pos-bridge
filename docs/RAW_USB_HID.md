# Raw USB and HID

POS Device Bridge exposes configured raw transports through the normal secured device-command API. Devices are hidden from websites by default and must be enabled from the Devices page.

## HID

Open Settings → Raw HID devices and enter:

- a stable device ID and display name;
- the device type;
- the Windows HID interface path (usually beginning with `\\?\hid#`) or a Linux `/dev/hidraw*` path;
- the exact HID report size, including the report-ID byte when the device uses report IDs.

Use `WRITE_DATA` with `{ "dataBase64": "..." }`. Short payloads are zero-padded to the configured report size. Use `READ_DATA` or `SCAN` with an optional `{ "responseSize": 64 }`. The command result `message` and the `hid.data` event contain base64 data.

Use `START_STREAM` to open a persistent reader and `STOP_STREAM` to cancel it. Alternatively enable **Auto stream** in Settings. Stream reports are published as `hid.data` events with `stream: true`; unplugging publishes `hid.stream_disconnected`, and the adapter retries once per second until the device reconnects or streaming is stopped. Event queues remain bounded.

## Raw USB on Windows

The physical device must already be bound to Microsoft's WinUSB driver. Open Settings → Raw USB / WinUSB devices and enter:

- the WinUSB device interface path;
- the IN pipe ID, such as `0x81`, when reads are required;
- the OUT pipe ID, such as `0x01`, when writes are required;
- a maximum transfer size.

Use `WRITE_DATA` with `{ "dataBase64": "..." }`. Use `READ_DATA` or `SCAN` with an optional `responseSize`. Transfers have a five-second pipe timeout and remain subject to the bridge's command timeout and payload limits.

Raw USB is intentionally available only in the Windows build because it uses the operating system WinUSB API. Linux and macOS builds reject raw-USB configuration instead of falsely reporting a working transport. HID raw paths remain available where the operating system exposes a file-backed HID interface.

## Safety

The bridge does not infer a device protocol. The caller must supply correctly framed reports and pipe data from the hardware vendor's protocol documentation. Raw transports do not interpret payment responses or mark financial transactions approved.
