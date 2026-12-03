# POS Bridge

POS Bridge is an event-driven Windows, macOS, and Linux utility that connects an explicitly approved local browser POS to supported hardware adapters. The same secured localhost API, web dashboard, bounded queues/logging, permissions, and TEST/VIRTUAL devices are shared across platforms.

## Download

- [Download the latest Windows installer](https://github.com/PasinduVithanage/pos-bridge/releases/latest/download/pos-bridge-setup.exe)
- [View all releases and platform downloads](https://github.com/PasinduVithanage/pos-bridge/releases)

## Development

```powershell
cd "D:\Github\POS software\pos-device-bridge"
.\scripts\check.ps1
.\scripts\test.ps1
.\scripts\build.ps1
.\scripts\start.ps1 -UI
```

Stop development processes with `./scripts/stop.ps1`. Normal development does not require Administrator privileges. Driver installation is a separate, explicit, verified helper flow and may trigger UAC through Windows when invoked by a trusted caller.

If local scripts are blocked by the machine's execution policy, use a per-process invocation such as `powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\test.ps1`; this does not change the system policy.

## Current support

- Local API: `http://127.0.0.1:17321/v1`
- Events: `ws://127.0.0.1:17321/v1/events`
- Virtual receipt/invoice printers, barcode/QR scanners, cash drawer, and payment terminal
- Windows printer-queue discovery and CUPS printer discovery on macOS/Linux; physical queues start website-hidden
- Configurable ESC/POS TCP printers with bounded queues and 1/2/5/10/30/60-second failure backoff
- ESC/POS TCP image rasterization (PNG/JPEG/GIF), Code 128, QR, paper feed, and paper cut operations
- Configurable Windows COM ports and macOS/Linux `/dev` serial printers, scanners, cash drawers, and payment transports
- Optional Ed25519 signatures for browser commands, bound to origin, timestamp, method, path, and request body
- A documented QZ migration shim for connection, printer lookup/configuration, and RAW printing
- Cash drawers wired through a printer's RJ11/DK port: configure a `cashDrawers` entry pointing at a `networkPrinters` ID (or a discovered Windows printer queue ID) and pin, and `OPEN_DRAWER` sends a real ESC/POS pulse (`ESC p`) through that printer
- Native Windows Advanced shell with System, Light, and Dark preference persistence
- Live Devices, Website Access, and Diagnostics pages backed by a protected local-admin token
- TypeScript SDK under `sdk/typescript`

Windows spooler RAW printing, WebView2-rendered PDF/HTML/image printing, advanced driver print settings, configured ESC/POS TCP printing, ESC/POS raster/barcode/QR operations, generic COM transport, continuous raw HID streams, Windows WinUSB pipe transfers, and printer-attached cash drawer pulses are implemented. Payment-provider semantics still require authorized provider adapters. See [Pixel printing](docs/PIXEL_PRINTING.md), [Raw USB and HID](docs/RAW_USB_HID.md), [Architecture](docs/ARCHITECTURE.md), [Security](docs/SECURITY.md), and [Troubleshooting](docs/TROUBLESHOOTING.md).

