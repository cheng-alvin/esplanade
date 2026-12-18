# Server Architecture

Module `github.com/cheng-alvin/esplanade/server` (`go 1.27`). Standard-library
`net/http` `ServeMux` routing (method + path patterns), MongoDB via
`go.mongodb.org/mongo-driver/v2`, `zap` logging.

## Package map

```
server/
├── main.go               config → logger → mongo → indexes → repos → services → router → server
├── router/               route registration (health probes + auth/device/realtime routes)
├── handler/              Shared handler helpers (body decode, user preflight)
├── handler/auth/         Auth HTTP handlers, request DTOs, sentinel→HTTP error table
├── handler/devices/      Device HTTP handlers, response DTOs, sentinel→HTTP error table
├── handler/realtime/     SSE stream and event-publish handlers
├── realtime/             concurrent, per-user in-memory event broker
├── auth/
│   ├── errors.go         auth-wide sentinels (ErrInvalidCredentials, auth-method integrity errors)
│   ├── jwt/              HS256 access-token Issuer and Verifier
│   ├── token/            opaque token generation (256-bit) and SHA-256 hashing
│   ├── middleware/       RequireAuth, OptionalAuth, RequireVerifiedEmail, context accessors
│   ├── providers/email/  email normalisation, password policy, argon2id hashing
│   ├── providers/google/ Google OIDC ID-token verification
│   ├── repository/       User, Session, PasswordResetToken, DeviceOnboardingToken documents and typed queries
│   └── service/          AuthService: every auth flow
├── devices/              Device document, validation, FindDevice and owner-scoped CRUD store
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
handler/devices  →  auth/service (onboarding create), devices (owner-scoped CRUD)  →  db/mongo (Manager[T])  →  driver
handler/realtime →  realtime (in-memory broker)
```

- **Handlers** decode JSON, call the auth service, device store, or broker operation, and
  write the result. Failures go through one `errorMappings` table per handler package, so
  every sentinel maps to a stable status and `code`. Anything unmapped becomes a generic
  500 with no internal text.
- **Service** (`AuthService`) owns flow logic. It depends on concrete repositories,
  `email.Sender`, `google.Verifier`, and `*jwt.Issuer`, supplied through `service.Deps`.
- **Repositories** hold a `*esmongo.Manager[T]` and build typed `bson.M` filters.
- **Wiring is explicit.** `main.go` constructs everything; the router receives
  `router.AuthDeps{Service, Verifier}`, `router.DevicesDeps{Store, Verifier}`, and
  `router.RealtimeDeps`; handlers are constructors that close over the service, store,
  or broker. There are no package-level globals.

## Startup (main.go)

1. `config.Load()` and `logging.New(level, env)`.
2. Connect to Mongo (`esmongo.New`, bounded by connect + server-selection timeouts).
3. `ensureIndexes` creates every registered collection's indexes (devices, users,
   sessions, password_reset_tokens, device_onboarding_tokens). A collection not listed
   there never gets its indexes.
4. Require `ESPLANADE_JWT_SECRET` (fatal when empty); warn when no Google client ID.
5. Build repositories, the email sender, the `AuthService`, the realtime broker, the
   router, the middleware chain, and the `http.Server`.
6. Serve; on SIGINT/SIGTERM close the broker to release SSE handlers, shut down within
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

- `users.device_ids` and `users.device_count` exist on the document but nothing
  maintains them.
- `server/Dockerfile` uses `golang:1.23-alpine`, older than `go 1.27` in `go.mod`.
- `main.go` reads `cfg.LogLevel` before checking the config-load error; a failed
  `config.Load()` returns a nil config and would panic instead of exiting cleanly.
- `RequireVerifiedEmail` has no consumer yet (reserved for pairing and transfer routes).
- `attempts_left` on verification tokens is set to 5 but never decremented (no
  code-entry endpoint).
- Rate limiting has no per-account login throttling.
