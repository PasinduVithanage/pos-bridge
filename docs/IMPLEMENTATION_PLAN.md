# Implementation plan and status

- Complete: core models, registry, bounded queues, event bus, atomic configuration, bounded logging.
- Complete: localhost API, explicit-origin CORS, one-time/remembered permissions, persistent visibility/capability enforcement, rate limiting, protected admin endpoints, WebSocket transport.
- Complete: six TEST/VIRTUAL adapters and command/event flow.
- Complete foundation: streamed HTTPS/SHA-256 driver download, catalog matching, and explicit INF helper.
- Complete foundation: lightweight native Advanced UI with all navigation destinations, live Devices/Website Access/Activity/Diagnostics, explicit device tests, persisted visibility, one-time approval, and theme selection.
- Implemented: Windows hardware notifications, spooler RAW adapter, configured ESC/POS TCP with backoff, ESC/POS image/barcode/QR/feed/cut encoding, printer-attached drawers, and configurable Windows COM request/response adapters.
- Implemented: an API-backed Capability Status page that compares this exact build with QZ Tray without converting detected hardware into false support claims.
- Next: driver-rendered PDF/HTML, direct HID/raw-USB endpoint access, signed commands, trusted TLS/WSS, provider-specific payment plugins, and Authenticode publisher verification.

Each physical adapter must add focused tests and benchmarks before being enabled by default.

