# AGENTS.md — server/

Guidance for working in `server/`, the Go REST API. The root [`AGENTS.md`](../AGENTS.md) holds cross-cutting rules; this file adds server specifics.

## Module and toolchain

- Module `github.com/cheng-alvin/esplanade/server`, `go 1.27` (see `go.mod`).
- Makefile targets: `make build`, `make run`, `make fmt`, `make vet`, `make clean`. There is no test suite yet and no test target.

## Layout

```
main.go             startup, wiring, middleware chain, graceful shutdown
router/             route registration
handler/            shared handler helpers
handler/auth/       auth HTTP handlers, DTOs, error mapping
handler/devices/    device HTTP handlers, DTOs, error mapping
auth/               jwt, token, middleware, providers, repository, service
devices/            device lookup, validation, and owner-scoped CRUD
db/mongo/           connection, Manager[T], Base/BaseAudited, error translation
email/              SMTP sender and development log sender
middleware/         RequestID, Logging, Recovery, CORS, RateLimit
config/ respond/ ctxkey/ logging/
docs/               backend docs
```

## Conventions

- **Match existing patterns** before writing new code: yaml tags plus `env:` tags on
  config structs with the `ESPLANADE_` prefix, the middleware order in `main.go`
  (`RequestID → Logging → Recovery → CORS → RateLimit`, outermost first), and the
  graceful shutdown sequence.
- **Responses** go through `respond.JSON`, `respond.Error`, or `respond.ErrorCode`
  (stable `code` for clients) — never raw JSON writes.
- **Layering:** handler (`handler/<domain>`) → service (`auth/service`) → repository
  (`auth/repository`, `devices`) → `esmongo.Manager[T]`. Handlers decode, call the
  service, and translate sentinel errors via the package's `errorMappings` table.
- **Dependency wiring is explicit:** build in `main.go`, pass down through
  `router.New`, close over in handler constructors (`func X(svc *service.AuthService)
  http.HandlerFunc`). No package-level globals for clients, stores, or config.
- **MongoDB:** build on the thin `db/mongo` primitives — `esmongo.Manager[T]`, `Base`,
  `BaseAudited`. Resource packages build typed `bson.M` filters from typed parameters
  (never from raw client input), own soft deletes (`deleted_at`) and TTL (`purge_at`),
  and declare `CollectionName()` and `Indexes()`; new collections are registered in
  `main.go`'s `ensureIndexes`. Don't add domain methods to `Manager`.
- **Lookups are side-effect free:** a `Find*` never inserts on a miss. Split lookup from
  creation (`FindDevice` vs `Store.Create`); records are created by an explicit
  operation, not implicitly during authentication.
- **Errors:** route Mongo driver errors through `esmongo.TranslateError`. Sentinel
  errors belong to the package that owns the behaviour (`auth.ErrInvalidCredentials`,
  `esmongo.ErrNotFound`, `service.ErrTokenInvalid`) — no central errors package, no
  names that repeat the package. Compare with `errors.Is`. Never put internal error
  text in a response.
- **Secrets:** `ESPLANADE_MONGO_URI`, `ESPLANADE_JWT_SECRET`, and SMTP credentials come
  from the environment or a secret store, never from committed files or logs. Tokens
  are stored only as SHA-256 hashes.
- **Known gaps (don't paper over them):** device registration requires an existing
  session, so session issuance cannot succeed for a fresh account (see
  `docs/AUTHENTICATION.md`); `Dockerfile` builds with `golang:1.23` while `go.mod`
  says `go 1.27`.

## Dependencies

Current server dependencies: `argon2id` (password hashing), `env/v11` (env config),
`go-oidc/v3` (Google ID tokens), `httprate` (rate limiting), `golang-jwt/jwt/v5`
(access tokens), `uuid`, `go-mail` (SMTP), `mongo-driver/v2`, `zap` (logging),
`yaml.v3`. Prefer reusing these before adding anything new (see the root AGENTS.md
dependency rules).

Docs: `docs/README.md`, `docs/ARCHITECTURE.md`, `docs/CONFIGURATION.md`,
`docs/AUTHENTICATION.md`, `docs/DATA_ACCESS.md`.
