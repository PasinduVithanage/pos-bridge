# Browser API v1

- `GET /v1/health` — unauthenticated minimal health response.
- `POST /v1/session` — create an origin-bound session for an approved origin.
- `GET /v1/info`, `/v1/devices`, `/v1/devices/{id}`, `/v1/permissions` — session required.
- `POST /v1/devices/discover`, `/v1/commands` — session required.

Send the token as `Authorization: Bearer <token>`. Command fields include `deviceId`, `capability`, `action`, optional `payload`, `correlationId`, and timeout nanoseconds. Payload schemas will be tightened per adapter before production.

In `ASK_EVERY_TIME`, session creation returns HTTP 403 with a short-lived `requestId`. The request appears in Advanced → Website Access. After one-time approval, retry session creation; that grant is consumed immediately.

