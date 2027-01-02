# Realtime Events

Authenticated devices exchange ephemeral events through an in-memory broker. The
broker is safe for concurrent use and fans an event out only within the publishing
user's registry; a subscriber can never receive events for another user.

There is no master events endpoint. Each module that needs realtime updates
defines its own event endpoints in its own handler package and binds them to the
shared broker, so a stream only ever receives the events of the module and
subject it asked for.

## How modules add events

- `realtime/` is the broker: per-user, per-topic, in-memory. It is purely a
  subscription and presence source — SSE fan-out and nothing else.
- `handler/realtime/` is the shared toolkit: the SSE `Stream` and `Publish`
  handlers, `TopicFunc` topic derivation, and the error table.
- `publisher/` coordinates publication across the independent delivery
  mechanisms: it fans each accepted event out through the broker and dispatches
  asynchronous push wake-ups. Server-side publishers call this entry point.
- A module owns its endpoint by binding the toolkit at its own path with its own
  topic namespace. `handler/battery/` serves `/api/v1/battery/{id}/events` with
  topics `battery/{id}`. Topics are namespaced per module, so identical subject
  ids in different modules never share a channel.

## Battery endpoints

Both routes require a bearer access token and live outside the `/api/v1/auth`
prefix. `{id}` identifies the battery subject — the device whose battery is
being reported or monitored. The broker is ephemeral and does not verify that
the subject exists.

| Route | Body | Success |
| --- | --- | --- |
| `GET /api/v1/battery/{id}/events` | none | `200 text/event-stream` |
| `POST /api/v1/battery/{id}/events` | `type`, `payload` | 202 event envelope |

`type` must contain 1–64 characters after trimming whitespace. `payload` must be one
valid JSON value no larger than `realtime_max_payload_bytes`. Publishing excludes every
stream belonging to the publishing device and includes the user's other devices
subscribed to the same subject. The 202 response returns the minted envelope even when
there are no recipients:

```json
{
  "id": "01933e2d-32d5-4d21-b787-16c2f0f0386f",
  "type": "battery.level",
  "device_id": "publishing-device-id",
  "payload": {"level_percent": 87},
  "created_at": "2026-12-18T12:00:00Z"
}
```

Each SSE event has the envelope as its JSON `data` and the envelope ID as its SSE `id`:

```text
id: 01933e2d-32d5-4d21-b787-16c2f0f0386f
data: {"id":"01933e2d-32d5-4d21-b787-16c2f0f0386f","type":"battery.level","device_id":"publishing-device-id","payload":{"level_percent":87},"created_at":"2026-12-18T12:00:00Z"}
```

The stream flushes its headers immediately and sends `: heartbeat` comments at
`realtime_heartbeat_interval`. Native browser `EventSource` cannot set an
`Authorization` header, so browser clients must use fetch-based streaming. Credentials
in query parameters are deliberately unsupported.

## Native push registration

iOS and Android devices register their vendor routing token through these authenticated
routes. Web devices do not register and continue to use SSE only.

| Route | Body | Success |
| --- | --- | --- |
| `PUT /api/v1/push/registrations` | `platform`, `token` | `204` |
| `DELETE /api/v1/push/registrations/{platform}` | none | `204` |

`platform` is `apns` or `fcm`. The user and device identities come only from verified
JWT claims; neither is accepted from the request body or path. A registration token
must be non-empty after trimming and at most 4096 bytes. Registering the same
user/device/platform replaces its active token. Deletion soft-deletes the active
registration and returns 404 `registration_not_found` when none exists. A later PUT
creates a fresh active registration.

## Push wake-ups

After accepting an event, the publisher dispatches native wake-ups asynchronously —
a separate delivery mechanism from the SSE fan-out, which already happened through
the broker. The 202 response never waits for a database lookup or vendor response.
Dispatch has a 10-second bound, and failures are logged rather than added to the
response. For each active registration, the notifier skips the publishing device and
devices with a live stream for the event's topic at dispatch time, then sends through
the configured platform provider.

**Wake-ups contain routing metadata only: `event_id` and `event_type`. They never
contain the event payload or any of its content.** APNs receives a background
`content-available` notification with those two additional fields; FCM receives a
data-only message containing those two fields. Apple and Google infrastructure is in
the delivery path, so clients must not place ciphertext or plaintext event content in
a wake-up. A wake-up tells a native client to reconnect and resynchronize; it is not an
event-content transport.

Delivery is best-effort and does not add persistence or replay. APNs may delay or
coalesce background notifications. Vendor responses reporting an unregistered,
expired, mismatched, or otherwise invalid device token cause a conditional soft delete:
the registration is removed only if its token has not since been replaced.

Both providers are optional. With neither configured, startup logs a warning in every
environment and wake-up delivery is disabled while SSE and registration endpoints
remain available. Incomplete configuration for an enabled provider prevents startup;
see [CONFIGURATION.md](./CONFIGURATION.md).

## Delivery and limits

- Events have no persistence, replay, or `Last-Event-ID` recovery. Clients must
  resynchronize application state after connecting or reconnecting.
- Events are scoped by topic: a publish reaches only the user's streams
  subscribed to the same module and subject. Modules never receive each other's
  events.
- Each subscription buffers 16 events. If a slow subscriber fills that buffer, the
  broker drops the subscription and closes its `Done` channel, ending the stream so the
  client can reconnect and resynchronize.
- At most 16 streams per user are allowed by default, counted across every module
  and topic. Excess subscriptions receive 429 `too_many_subscribers`.
- Topics are at most 512 characters including the module namespace.
- The broker is process-local. It does not fan out between server replicas, and closing
  it during shutdown ends every stream before `http.Server.Shutdown` waits for handlers.
- Payloads are opaque to the server. Clients must encrypt sensitive payloads end to end;
  the broker cannot verify that a payload is ciphertext.

## Error codes

Errors use the standard `{"error", "code"}` response.

| Code | Status | Cause |
| --- | --- | --- |
| `invalid_request` | 400 | malformed publish or registration JSON body |
| `invalid_event_type` | 400 | empty or over 64 characters |
| `invalid_payload` | 400 | missing or invalid JSON payload |
| `invalid_topic` | 400 | missing subject, or topic over 512 characters |
| `invalid_platform` | 400 | platform is not `apns` or `fcm` |
| `invalid_push_token` | 400 | registration token is empty or over 4096 bytes |
| `invalid_token` | 401 | missing/invalid bearer token or missing token identity claims |
| `registration_not_found` | 404 | DELETE found no active registration |
| `registration_conflict` | 409 | concurrent registration replacement could not complete |
| `payload_too_large` | 413 | payload exceeds the configured byte limit |
| `too_many_subscribers` | 429 | per-user stream limit reached |
| `realtime_unavailable` | 503 | broker is closed |
| `internal_error` | 500 | unmapped failure; no internal text is returned |
