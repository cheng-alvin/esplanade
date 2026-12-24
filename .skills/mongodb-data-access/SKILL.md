---
name: mongodb-data-access
description: >
  Work with MongoDB in the Esplanade Go backend (server/): add a new collection or
  resource, define a document type, write typed queries or atomic updates, declare
  indexes, TTL expiry, soft deletes, or debug how the server talks to the database.
  Use whenever the user wants to store, query, update, or delete something
  persistent, touches server/db/mongo/, auth/repository/ or devices/, or mentions
  users, sessions, password_reset_tokens, device_onboarding_tokens, devices, audit
  fields, purge_at, or
  NoSQL-injection safety. Builds on the thin esmongo Manager/Base/BaseAudited
  primitives; do not introduce a heavier repository framework.
---

# MongoDB Data Access

The server keeps persistence close to the driver: `server/db/mongo` (imported as
`esmongo`) provides the connection, error translation, and a thin generic
`Manager[T]`; each resource package owns its document, typed queries, and indexes.
Staying thin matters because every layer added between handler and driver is another
place a raw client value can slip into a filter. Full reference:
`server/docs/DATA_ACCESS.md`.

## Primitives you compose

- `esmongo.Base` — `_id`; `esmongo.BaseAudited` — `_id`, `created_at`, `updated_at`,
  `deleted_at`, `purge_at`. Embed with `` `bson:",inline"` `` (the codec does not
  flatten embedded structs otherwise).
- `esmongo.Manager[T]` — `InsertOne`, `FindOne`, `FindByID`, `FindMany`, `UpdateOne`,
  `UpdateMany` (returns matched count), `DeleteOne`, `DeleteByID`, `DeleteMany`,
  `Collection()` for the raw driver collection. `InsertOne` fills `_id` and audit
  timestamps.
- Errors: `esmongo.ErrNotFound`, `ErrConflict` (duplicate key), `ErrInvalidID`,
  `ErrConfig`; `TranslateError` for raw-collection calls. `ParseObjectID` for string IDs.

## Adding a resource

Mirror `auth/repository/session.go` or `devices/device.go`.

1. **Document type** embedding `esmongo.BaseAudited` (or `esmongo.Base` when you don't
   need audit/soft-delete/TTL), with `bson` tags, plus:
   ```go
   const WidgetCollection = "widgets"
   func (Widget) CollectionName() string { return WidgetCollection }
   func (Widget) Indexes() []mongo.IndexModel { /* keys, unique, TTL on purge_at */ }
   ```
2. **Repository/store** holding `manager *esmongo.Manager[Widget]` with a
   `NewWidgetRepository(manager)` constructor and typed methods (`FindByOwner`,
   `Insert`, …). Methods wrap a repeated query or an atomic guard, not a single driver
   call for its own sake.
3. **Wire in `main.go`:** add the collection and `Widget{}.Indexes()` to
   `ensureIndexes` (an unlisted collection silently never gets its indexes), and build
   the repository in `buildRepositories` via
   `esmongo.NewManager[Widget](esmongo.Collection(db, WidgetCollection))`.
4. Inject it where needed (service `Deps`, then handlers) — see add-server-endpoint.

## Rules that keep this safe

- **Typed filters only.** Build `bson.M` filters inside the resource package from typed
  parameters. Never accept a map or operator from the request — this is the
  NoSQL-injection boundary. Convert string IDs with `esmongo.ParseObjectID`.
- **Lookups never create.** `Find*` returns `esmongo.ErrNotFound` on a miss. Creation is
  a separate explicit method (`FindDevice` vs `Store.Create`).
- **Soft delete.** For audited resources, set `deleted_at` (and `updated_at`) instead of
  removing, and exclude `"deleted_at": {"$exists": false}` from every read and update
  (`auth/repository`'s `scoped(filter)` does this for users). Sessions and reset tokens
  use revocation plus TTL instead.
- **TTL.** Store `purge_at` and index it with `SetExpireAfterSeconds(0)`. `purge_at` is
  deletion-only: authorization checks use explicit fields (`expires_at`, `revoked_at`,
  `used_at`). Compute it as effective expiry + `cfg.PurgeRetention`.
- **Atomic transitions.** For race-prone state changes put the expected state in the
  filter and check the matched count (`SessionRepository.Rotate`,
  `PasswordResetRepository.MarkUsed`) instead of read-then-write.
- **Updates bump `updated_at`** themselves; `UpdateOne` reports `ErrNotFound` on no match.
- **Pagination:** `_id` cursor via the raw collection (`_id > afterID`, sort, limit);
  never skip/limit.
- **Errors never leak:** handlers see sentinels, not driver errors, filters, or index
  names. Don't log whole documents.
- **Secrets/TLS:** `ESPLANADE_MONGO_URI` from env or a secret store; never hardcode.
  `esmongo.New` refuses non-TLS URIs in production — don't work around it. The DB user
  is `readWrite` on the app database only.

## Array-of-variants fields

For a field holding several concrete types chosen by a discriminator
(`users.auth_methods`), don't hand-roll type switches. Use the `AuthMethodBSON` wrapper
pattern in `auth/repository/auth_method.go` (registry, `UnknownMethod` pass-through,
invariants enforced in each write's filter with `$nor` + `$elemMatch`, `arrayFilters`
keyed by the entry `id`). To add a new variant, use the add-auth-method skill.

## Don't

- Don't add domain methods to `Manager`, or a repository layer that only repeats
  `Manager` calls.
- Don't use a package-level client or collection.
- Don't hard-delete audited documents where a soft delete is intended.
- Don't run `go vet`/build/tests unless the user asks (AGENTS.md); `make vet` from
  `server/` if they do.
