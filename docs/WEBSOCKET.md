# WebSocket events

Connect to `/v1/events?token=<session-token>` with the same approved `Origin`. Each connection has a bounded 128-event outgoing queue with drop-oldest overflow. The first event is `bridge.ready`.

Normalized event names include device connection/status, `scanner.scan`, print lifecycle, `drawer.opened`, payment lifecycle, and driver requirements. Clients should reconnect with backoff and must not poll `/devices` every second.

