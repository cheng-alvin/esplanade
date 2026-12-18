# Realtime Events

Authenticated devices exchange ephemeral events through an in-memory broker. The
broker is safe for concurrent use and fans an event out only within the publishing
user's registry; a subscriber can never receive events for another user.

## Endpoints

Both routes require a bearer access token and live outside the `/api/v1/auth` prefix.

| Route | Body | Success |
| --- | --- | --- |
| `GET /api/v1/events` | none | `200 text/event-stream` |
| `POST /api/v1/events` | `type`, `payload` | 202 event envelope |

`type` must contain 1–64 characters after trimming whitespace. `payload` must be one
valid JSON value no larger than `realtime_max_payload_bytes`. Publishing excludes every
stream belonging to the publishing device and includes the user's other devices. The
202 response returns the minted envelope even when there are no recipients:

```json
{
  "id": "01933e2d-32d5-4d21-b787-16c2f0f0386f",
  "type": "clipboard.updated",
  "device_id": "publishing-device-id",
  "payload": {"ciphertext": "..."},
  "created_at": "2026-12-18T12:00:00Z"
}
```

Each SSE event has the envelope as its JSON `data` and the envelope ID as its SSE `id`:

```text
id: 01933e2d-32d5-4d21-b787-16c2f0f0386f
data: {"id":"01933e2d-32d5-4d21-b787-16c2f0f0386f","type":"clipboard.updated","device_id":"publishing-device-id","payload":{"ciphertext":"..."},"created_at":"2026-12-18T12:00:00Z"}
```

The stream flushes its headers immediately and sends `: heartbeat` comments at
`realtime_heartbeat_interval`. Native browser `EventSource` cannot set an
`Authorization` header, so browser clients must use fetch-based streaming. Credentials
in query parameters are deliberately unsupported.

## Delivery and limits

- Events have no persistence, replay, or `Last-Event-ID` recovery. Clients must
  resynchronize application state after connecting or reconnecting.
- Each subscription buffers 16 events. If a slow subscriber fills that buffer, the
  broker drops the subscription and closes its `Done` channel, ending the stream so the
  client can reconnect and resynchronize.
- At most 16 streams per user are allowed by default. Excess subscriptions receive 429
  `too_many_subscribers`.
- The broker is process-local. It does not fan out between server replicas, and closing
  it during shutdown ends every stream before `http.Server.Shutdown` waits for handlers.
- Payloads are opaque to the server. Clients must encrypt sensitive payloads end to end;
  the broker cannot verify that a payload is ciphertext.

## Error codes

Errors use the standard `{"error", "code"}` response.

| Code | Status | Cause |
| --- | --- | --- |
| `invalid_request` | 400 | malformed publish JSON body |
| `invalid_event_type` | 400 | empty or over 64 characters |
| `invalid_payload` | 400 | missing or invalid JSON payload |
| `invalid_token` | 401 | missing/invalid bearer token or missing token identity claims |
| `payload_too_large` | 413 | payload exceeds the configured byte limit |
| `too_many_subscribers` | 429 | per-user stream limit reached |
| `realtime_unavailable` | 503 | broker is closed |
| `internal_error` | 500 | unmapped failure; no internal text is returned |
