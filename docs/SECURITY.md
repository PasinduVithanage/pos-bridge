# Security

The API binds only to `127.0.0.1`. Browser sessions use 256-bit random tokens, expire after 30 minutes, are origin-bound, and are capped at 64. CORS reflects only an approved exact origin and never uses `*`. Requests are limited to 1 MiB. Browser device listing, detail, commands, and events enforce the website visibility boundary.

The browser API exposes no shell, process, filesystem, registry, or generic USB operation. Payment adapters must return normalized results and never PIN, CVV, PAN, track, or raw EMV data. The virtual provider emits only a synthetic reference.

The initial approved-origin list contains exact loopback development origins. `ALLOW_ALL_TIME` accepts only origins in that list. `ASK_EVERY_TIME` creates a five-minute request in Advanced and consumes approval for one session only. A separate 256-bit local-admin token protects visibility, diagnostics, and permission endpoints; browser CORS never permits that header. Requests are rate-limited with a bounded per-origin/IP token bucket.

Authenticode publisher validation and an audit viewer remain required before production deployment. Print payloads are capped at 1 MiB, and payment data remains virtual/provider-normalized only.

## Optional signed commands

Set `requireSignedCommands` to `true` and map each approved origin to a base64 Ed25519 public key in `originPublicKeys`. `POST /v1/commands` must then include `X-POSBridge-Timestamp` (Unix seconds) and `X-POSBridge-Signature` (base64). The signed canonical value is:

```text
timestamp + "\n" + method + "\n" + path + "\n" + lowercase_hex_sha256(exact_request_body)
```

The bridge rejects modified bodies, unknown origins, malformed signatures, and timestamps outside a two-minute window. Private keys stay on the POS application's trusted backend and are never stored in the browser or bridge.

