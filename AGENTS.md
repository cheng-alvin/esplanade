# AGENTS.md

Guidance for AI coding agents working in the Esplanade repository. This file is
self-contained: it states the rules and points to the docs and skills that hold the
details.

## Project Overview

Esplanade is a cross-platform, local-first device continuity layer: file and photo
transfer, clipboard sync, and device status monitoring that plug into each platform's
native workflows instead of locking users into one ecosystem.

What exists in the repository today:

| Area | Path | State |
| --- | --- | --- |
| Go REST API | `server/` | Auth (email/password, Google, sessions, verification, password reset), device management, Mongo data layer. No tests. |
| Apple client | `apple/` | `EsplanadeCore` Swift package with a BLE peripheral layer; `EsplanadeiOS` and `EsplanadeMacOS` are still Xcode template apps and do not link `EsplanadeCore` yet. |
| Agent skills | `.skills/` | Task playbooks for this repo (see below). |

The README-level picture lives in `server/docs/README.md` (backend) and
`apple/docs/ARCHITECTURE.md` (Apple client). Docs describe the code as built; the code
is the source of truth when they disagree, and the disagreement should be fixed.

## Repository Map

```
.skills/                 agent skills (one folder per skill, each with SKILL.md)
apple/
  Esplanade.xcodeproj    two app targets: EsplanadeiOS, EsplanadeMacOS
  EsplanadeCore/         Swift package (tools 6.3, Swift 6 mode) — BLE peripheral layer
  EsplanadeiOS/          iOS app target (SwiftUI)
  EsplanadeMacOS/        macOS app target (SwiftUI)
  docs/                  Apple client docs
server/
  main.go                startup, wiring, middleware chain, graceful shutdown
  router/                route registration
  handler/               shared handler helpers (decode, require user)
  handler/auth/          auth HTTP handlers, DTOs, error mapping
  handler/devices/       device HTTP handlers, DTOs, error mapping
  auth/                  jwt, token, middleware, providers, repository, service
  devices/               device lookup, validation, and owner-scoped CRUD
  db/mongo/              connection, Manager[T], Base/BaseAudited, error translation
  email/                 SMTP sender and development log sender
  middleware/            RequestID, Logging, Recovery, CORS, RateLimit
  config/ respond/ ctxkey/ logging/
  docs/                  backend docs
```

## Docs and Skills

Read the relevant doc or skill before changing the area it covers.

| Need | Read |
| --- | --- |
| Backend layout, startup, middleware, config | `server/docs/ARCHITECTURE.md`, `server/docs/CONFIGURATION.md` |
| Auth model, endpoints, flows, security rules | `server/docs/AUTHENTICATION.md` |
| Mongo primitives and resource conventions | `server/docs/DATA_ACCESS.md` |
| Add an HTTP endpoint | `.skills/add-server-endpoint/SKILL.md` |
| Add or change Mongo-backed data | `.skills/mongodb-data-access/SKILL.md` |
| Add a sign-in method (OAuth/OIDC provider, etc.) | `.skills/add-auth-method/SKILL.md` |
| Add a BLE GATT service or characteristic | `.skills/ble-peripheral-service/SKILL.md` |
| Apple client layout and BLE layer | `apple/docs/ARCHITECTURE.md` |

Before implementing anything substantial, check `.skills/` for an applicable skill and
follow it; skills encode the established conventions and rank ahead of inferring a
pattern from nearby code. When a skill or doc disagrees with the code, verify against
the code and update the skill or doc in the same change rather than propagating stale
guidance. When a change alters behaviour a doc or skill describes, update that doc or
skill too.

## Editor Tooling

Check whether the built-in editor tools can perform a needed function before using the
command line or writing a script. Prefer them for reading, searching, editing, and
diagnosing the project. Use a command-line tool or script only when the editor tools
are unavailable or insufficient, and for a justifiable reason.

## Execution and Validation

Do not run, build, lint, or test code by default. Execute code or validation commands
only when the human explicitly asks. Available targets when asked: `make build`,
`make run`, `make fmt`, `make vet`, `make clean` (all under `server/`). There is no
test suite yet, and no test target.

## Security Outlook

Security is a foundational constraint:

- **Local-first networking** — device-to-device communication is the default; nothing
  routes through infrastructure the user doesn't control unless there is no alternative.
- **End-to-end encryption** — data in transit between devices is encrypted by design,
  not opt-in.
- **No ecosystem lock-in** — Esplanade never requires a proprietary cloud account or
  gates core functionality behind a vendor's ecosystem.

Default to the more conservative security posture when a design choice isn't fully
specified, and flag (rather than silently resolve) any tradeoff that weakens local-first
or E2E guarantees.

## Go Backend Conventions

Module `github.com/cheng-alvin/esplanade/server`, `go 1.27` in `go.mod`.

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
  `server/docs/AUTHENTICATION.md`);
  `server/Dockerfile` builds with `golang:1.23` while `go.mod` says `go 1.27`; there
  are no automated tests.

## Swift Conventions

- BLE code is `@MainActor`-isolated throughout; preserve that when extending
  `PeripheralServiceManager`, `PeripheralService`, `PeripheralCharacteristic`, or
  `BasePeripheralCharacteristic`.
- `EsplanadeCore` builds in Swift 6 language mode; the app targets use
  `SWIFT_DEFAULT_ACTOR_ISOLATION = MainActor`. Keep new core code strict-concurrency
  clean. Core types are currently internal — add `public` deliberately when an app
  target needs a type.
- Use `os.Logger` with subsystem `com.cheng-alvin.EsplanadeCore` and a per-component
  category; no `print`.
- iOS design philosophy: deliberate minimalism. No filler UI (quick actions, stat
  cards, tips banners); favor native iOS interaction patterns; embrace empty space.
- Carry the "What → Where" interaction model (select content, then select a destination
  device) into other screens where it fits instead of reinventing the flow per feature.
- The app targets use Xcode file-system-synchronized groups: files added under
  `EsplanadeiOS/` or `EsplanadeMacOS/` join the target automatically, so don't edit
  `project.pbxproj` to add source files.

## Coding Style: Comments

Keep comments to a minimum. They document, and cover the few cases below; they are not
a running narration of the code.

- **Documentation comments** (Go doc comments, Swift `///`) go on exported or public
  declarations whose purpose, parameters, or behavior isn't clear from the signature.
  Keep them short; never restate the name.
- **In function bodies, comment only when:**
  1. the code does something not obvious from reading it (a hidden side effect, an
     unusual edge case, a rejected simpler approach, an ordering or concurrency
     requirement), explaining _why_;
  2. something is unfinished, marked `TODO`; or
  3. something is critically important, such as a constraint where a mistake would
     cause a security flaw, data loss, or a hard-to-find bug.
- **Do not** comment what the next line obviously does.
- Tooling directives (`//nolint`, `// MARK:`) are exempt.
- A comment that would only explain _what_ is happening belongs in the chat response, a
  docs file, or a skill — not in source.
- When editing existing code, remove drive-by explanatory comments that no longer earn
  their place; don't leave stale commentary behind.
- Prefer self-explanatory code (clear naming, small functions) over compensating
  comments.

## Code Quality and Reviewability

Every change is read by a human reviewer. Treat every convention in this file and in
`.skills/` as a requirement, not a suggestion.

- **Follow all applicable guidelines.** Don't leave a convention for the reviewer to
  enforce.
- **Self-review before handing off.** Re-read the full diff as a reviewer would; remove
  dead code, unused imports, debug output, and stale commentary.
- **Write code already formatted** (`gofmt` style for Go, standard Swift style) without
  running a formatter; see Execution and Validation.
- **Keep code concise.** Short direct lines, small functions; wrap long expressions;
  drop unnecessary variables, wrappers, and abstraction layers. Clarity over cleverness.
- **Keep diffs focused.** No formatting churn, drive-by refactors, or unrelated edits.
- **Flag uncertainty instead of guessing.** If a requirement is ambiguous or two
  guidelines conflict, say so in the chat response.

## Dependencies: Prefer Established Libraries

Don't hand-roll what an established library or platform framework provides —
cryptography, parsing, encoding, concurrency primitives, networking protocols, and
date/time handling in particular.

- **Look before you write:** standard library, then platform frameworks (Go stdlib;
  Apple CryptoKit, Network, CoreBluetooth), then widely adopted third-party libraries.
- **Reuse what the project already depends on.** Current server dependencies:
  `argon2id` (password hashing), `env/v11` (env config), `go-oidc/v3` (Google ID
  tokens), `httprate` (rate limiting), `golang-jwt/jwt/v5` (access tokens), `uuid`,
  `go-mail` (SMTP), `mongo-driver/v2`, `zap` (logging), `yaml.v3`.
- **Vet every new dependency:** actively maintained, widely adopted, permissively
  licensed, few transitive dependencies. Never add one that requires a proprietary cloud
  account or routes data through third-party infrastructure; flag any that weakens
  local-first or E2E guarantees.
- **Make additions visible:** declare it in `go.mod` or `Package.swift`, and state its
  name, purpose, and why it beat the alternatives in the chat response. Leave
  `go mod tidy` and package resolution to the human unless asked.
- **Hand-roll only with a reason**, stated in the chat response.

## Branching & PR Policy for Agent Output

Agent-generated code goes on a dedicated task-grouped branch; the `vibes/` prefix is
optional.

- Break work into small, focused branches and pull requests, each a discrete reviewable
  change.
- For dependent changes, use stacked pull requests: the bottom branch targets the trunk
  (usually `main`), each next branch targets the one below it, lower branches hold
  foundations, and the stack merges bottom-up.

Name branches `<task>/<topic>` with a reserved `<task>/main` base for the task group,
e.g. `mongo-implementation/main`, `mongo-implementation/indexes`. Git cannot hold both
`task` and `task/...`, so the task name is a namespace only; feature branches are based
on `<task>/main` and never replace it.

Never push agent-generated commits directly to `main` or to a human-owned feature
branch. After human review, the human decides whether to rename, merge, or reorganize.
