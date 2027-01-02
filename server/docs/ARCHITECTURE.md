# Server Architecture

Module `github.com/cheng-alvin/esplanade/server` (`go 1.27`). Standard-library
`net/http` `ServeMux` routing (method + path patterns), MongoDB via
`go.mongodb.org/mongo-driver/v2`, `zap` logging.

## Package map

```
server/
├── main.go               config → logger → mongo → indexes → repos → services → router → server
├── router/               route registration (health probes + auth/battery/push routes)
├── handler/auth/         HTTP handlers, request DTOs, sentinel→HTTP error table
├── handler/realtime/     shared SSE/publish toolkit for module event endpoints
├── handler/battery/      battery module's event endpoints
├── handler/push/         Native push registration handlers and error mapping
├── realtime/             concurrent, per-user per-topic in-memory event broker
├── push/                 Registration store, metadata-only notifier, APNs and FCM senders
├── publisher/            Coordinates event publication: broker fan-out + async push wake-ups
├── auth/
│   ├── errors.go         auth-wide sentinels (ErrInvalidCredentials, auth-method integrity errors)
│   ├── jwt/              HS256 access-token Issuer and Verifier
│   ├── token/            opaque token generation (256-bit) and SHA-256 hashing
│   ├── middleware/       RequireAuth, OptionalAuth, RequireVerifiedEmail, context accessors
│   ├── providers/email/  email normalisation, password policy, argon2id hashing
│   ├── providers/google/ Google OIDC ID-token verification
│   ├── repository/       User, Session, PasswordResetToken documents and typed queries
│   └── service/          AuthService: every auth flow
├── devices/              Device document, identifier validation, FindDevice / RegisterDevice
├── db/mongo/             client lifecycle, Manager[T], Base / BaseAudited, error translation
├── email/                Sender interface, SMTPSender (go-mail), development LogSender
├── middleware/           RequestID, Logging, Recovery, CORS, RateLimit, Chain
├── config/               Config struct, defaults, YAML + env loading
├── respond/              JSON, Error, ErrorCode
├── ctxkey/               typed context keys: RequestID, UserID, DeviceID
└── logging/              zap logger construction
```

## Layering

```
handler/auth     →  auth/service  →  auth/repository, devices  →  db/mongo (Manager[T])  →  driver
handler/battery  →  handler/realtime (toolkit)  →  publisher (publication coordination)
publisher        →  realtime (in-memory broker fan-out)  +  push (async metadata-only wake-ups)
handler/push     →  push          →  db/mongo (Manager[T])                  →  driver
```

- **Handlers** decode JSON, call one service method or publisher operation, and write the
  result. Failures go through one `errorMappings` table, so every sentinel maps to a
  stable status and `code`. Anything unmapped becomes a generic 500 with no internal text.
- **Service** (`AuthService`) owns flow logic. It depends on concrete repositories,
  `email.Sender`, `google.Verifier`, and `*jwt.Issuer`, supplied through `service.Deps`.
- **Repositories** hold a `*esmongo.Manager[T]` and build typed `bson.M` filters.
- **Wiring is explicit.** `main.go` constructs everything; the router receives
  `router.AuthDeps{Service, Verifier}`, `router.BatteryDeps`, and `router.PushDeps`;
  handlers are constructors that close over their dependencies. There are no
  package-level globals. A nil `BatteryDeps.Broker` or `BatteryDeps.Publisher` skips
  battery event routes, and a nil `PushDeps.Notifier` skips registration routes.

## Startup (main.go)

1. `config.Load()` and `logging.New(level, env)`.
2. Connect to Mongo (`esmongo.New`, bounded by connect + server-selection timeouts).
3. `ensureIndexes` creates every registered collection's indexes (devices, users,
   sessions, password_reset_tokens, push_registrations). A collection not listed there
   never gets its indexes.
4. Require `ESPLANADE_JWT_SECRET` (fatal when empty); warn when no Google client ID.
5. Build repositories, the email sender, the `AuthService`, the realtime broker, the
   push notifier, and the publisher that coordinates publication across them. Push
   providers are independently optional: no providers logs a warning and disables
   wake-ups in any environment, while incomplete provider settings are fatal.
   Registrations and SSE remain available without push providers.
6. Build the router, middleware chain, and `http.Server`.
7. Serve; on SIGINT/SIGTERM close the broker to release SSE handlers, shut down within
   `shutdown_timeout`, then disconnect Mongo.

Server limits: `ReadHeaderTimeout` 10s, `ReadTimeout` 30s, `WriteTimeout` 60s,
`IdleTimeout` 120s, `MaxHeaderBytes` 1 MiB. SSE handlers use
`http.ResponseController.SetWriteDeadline` before every write so the global write
timeout does not terminate an idle stream.

## Request pipeline

Global middleware, outermost first (`middleware.Chain`):

1. `RequestID` — honours inbound `X-Request-ID`, else a UUID; echoed on the response.
2. `Logging` — one structured line per request (method, path, status, duration,
   remote, request ID).
3. `Recovery` — recovers panics, logs the stack, answers a plain 500.
4. `CORS` — allow-list from `cors_origins` (`*` allows all); answers preflight with 204.
5. `RateLimit` — per-IP sliding window (`httprate`); `/healthz` and `/readyz` exempt.
   Keys on the transport peer address only; `X-Forwarded-For` is ignored on purpose, so
   behind a proxy every client shares the proxy's bucket until a trusted-proxy
   resolution is added. In-memory, so each replica counts independently.

Per-route middleware (`auth/middleware`) is applied in `router` by route group.

## Response format

- Success: handler-defined JSON, or `204` with no body.
- Error: `{"error": "<message>"}` via `respond.Error`, or
  `{"error": "<message>", "code": "<stable_code>"}` via `respond.ErrorCode`. Clients
  switch on `code` (for example `invalid_token` triggers a refresh).

## Health endpoints

- `GET /healthz` — liveness, always `{"status":"ok"}`.
- `GET /readyz` — readiness; pings Mongo within 2s, `503` with `database unavailable`
  on failure.

## Build and tooling

`Makefile` targets: `build` (`bin/esplanade-server`), `run` (with
`ESPLANADE_ENV=development`), `fmt` (`gofmt -s -w .`), `vet`, `clean`. A multi-stage
`Dockerfile` builds a static binary into an Alpine image running as a non-root user on
port 8080. There is no test suite.

## Known gaps

- **Device onboarding is missing.** Every session is bound to a device, and
  `newSession` only calls `devices.Store.FindDevice`. Nothing calls `RegisterDevice`, so
  for an account with no registered device, register/login/Google sign-in fail with a
  404 `not_found` (after `Register` has already created the user and queued the
  verification email). Session issuance needs a device-registration step.
- `users.device_ids` and `users.device_count` exist on the document but nothing
  maintains them.
- `server/Dockerfile` uses `golang:1.23-alpine`, older than `go 1.27` in `go.mod`.
- `main.go` reads `cfg.LogLevel` before checking the config-load error; a failed
  `config.Load()` returns a nil config and would panic instead of exiting cleanly.
- `RequireVerifiedEmail` has no consumer yet (reserved for pairing and transfer routes).
- `attempts_left` on verification tokens is set to 5 but never decremented (no
  code-entry endpoint).
- Rate limiting has no per-account login throttling.
