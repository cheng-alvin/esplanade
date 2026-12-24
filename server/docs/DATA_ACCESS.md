# Data Access (MongoDB)

The server talks to MongoDB through the thin `server/db/mongo` package (imported as
`esmongo`) plus per-resource packages that own their documents, typed queries, and
indexes. Driver: `go.mongodb.org/mongo-driver/v2`.

## `db/mongo` primitives

| File | Provides |
| --- | --- |
| `mongo.go` | `New(ctx, cfg)`, `Ping`, `Disconnect`, `Database`, `Collection` |
| `manager.go` | `Manager[T]`, `NewManager[T](collection)`, `ParseObjectID` |
| `base.go` | `Base` (`_id`), `BaseAudited` (audit, soft-delete, TTL fields) |
| `errors.go` | `ErrConfig`, `ErrNotFound`, `ErrConflict`, `ErrInvalidID`, `TranslateError` |

**Connection.** `New` requires `mongo_uri`, refuses a non-TLS URI when `env` is
`production` (`mongodb+srv://` or `tls=true` / `ssl=true`), applies pool and timeout
settings, enables retryable writes, and confirms connectivity with a bounded ping.

**Documents.**

```go
type Base struct {
    ObjectID bson.ObjectID `bson:"_id,omitempty"`
}
type BaseAudited struct {
    Base      `bson:",inline"`
    CreatedAt time.Time  `bson:"created_at"`
    UpdatedAt time.Time  `bson:"updated_at"`
    DeletedAt *time.Time `bson:"deleted_at,omitempty"`
    PurgeAt   time.Time  `bson:"purge_at,omitempty"`
}
```

Embed with `` `bson:",inline"` `` — the BSON codec does not flatten embedded structs
without it. `Base` offers `ID()` and `SetID`; `BaseAudited` adds `SetCreatedAt` and
`SetUpdatedAt`.

**`Manager[T]`** wraps one collection. `Collection()` exposes the raw driver collection
for anything the primitives do not cover.

| Method | Behaviour |
| --- | --- |
| `InsertOne(ctx, *T)` | Sets a fresh `_id` (replacing any set), `created_at` / `updated_at` when the type has the setters, then inserts. Duplicate key → `ErrConflict` |
| `FindOne(ctx, filter, *T)` | Miss → `ErrNotFound` |
| `FindByID(ctx, hexID, *T)` | Bad ID → `ErrInvalidID`; miss → `ErrNotFound` |
| `FindMany(ctx, filter, *[]*T)` | Decodes all matches |
| `UpdateOne(ctx, filter, update)` | No match → `ErrNotFound` |
| `UpdateMany(ctx, filter, update)` | Returns matched count; matching nothing is not an error |
| `DeleteOne` / `DeleteByID` | No match → `ErrNotFound` |
| `DeleteMany` | Returns deleted count |

Filters and updates are caller-built `bson.M` values. Updating `updated_at` is the
caller's job.

## Collections

| Collection | Document | Package | Indexes |
| --- | --- | --- | --- |
| `users` | `User` (audited) | `auth/repository` | unique `email`; unique partial `auth_methods.key` (only where the key exists); sparse `auth_methods.verification_token.token_hash` |
| `sessions` | `Session` (audited fields, mostly hard-deleted) | `auth/repository` | `user_id`; `refresh_token_hash`; sparse `previous_token_hash`; TTL on `purge_at` (0s) |
| `password_reset_tokens` | `PasswordResetToken` | `auth/repository` | `token_hash`; `user_id`; TTL on `purge_at` (0s) |
| `device_onboarding_tokens` | `DeviceOnboardingToken` | `auth/repository` | `token_hash`; `user_id`; TTL on `purge_at` (0s) |
| `devices` | `Device` (audited) | `devices` | unique compound `(user_id, identifier)` |

Each document type has `CollectionName()` and `Indexes()`. `main.go`'s `ensureIndexes`
is the single registry that applies them at startup.

Notable fields: `users` carries `email`, `display_name`, `avatar_url`, `auth_methods`,
and the unmaintained `device_ids` / `device_count`. `sessions` carries `user_id`,
`device_id`, `refresh_token_hash`, `previous_token_hash`, `user_agent`, `issued_at`,
`last_refreshed_at`, `expires_at`, `revoked_at`, `revoked_reason` (`reuse_detected`,
`logout_all`, `password_reset`, `user_inactive`). `password_reset_tokens` carries
`user_id`, `token_hash`, `expires_at`, `used_at`. `devices` carries the immutable
`user_id` and client-generated `identifier`, plus `name`, `platform`, optional `model`,
`os_version`, `app_version`, `capabilities`, and a set-once `public_key`.

## Resource conventions

- **Repository shape.** A resource package defines a repository (or store) holding a
  `*esmongo.Manager[T]`, built in `main.go`'s `buildRepositories` and passed down.
  Repositories add typed queries (`FindByEmail`, `FindByRefreshTokenHash`, …); they do
  not wrap single driver calls for their own sake.
- **Typed filters only.** Build every `bson.M` filter from typed parameters inside the
  resource package, never from raw request input — this is the NoSQL-injection boundary.
  Convert string IDs with `esmongo.ParseObjectID`.
- **Soft delete.** Audited resources set `deleted_at` instead of removing documents, and
  every read and update filters with `"deleted_at": {"$exists": false}`. `auth/repository`
  does this with its `scoped(filter)` helper for `users`. Sessions and reset tokens are
  handled by revocation plus TTL (and hard delete on logout) instead.
- **TTL.** Store `purge_at` on the document and declare a TTL index with
  `SetExpireAfterSeconds(0)`. `purge_at` is deletion-only; business validity uses
  explicit fields (`expires_at`, `revoked_at`, `used_at`).
- **Atomic guards.** Race-sensitive transitions use a filter that includes the expected
  state and check the matched count (`SessionRepository.Rotate`,
  `PasswordResetRepository.MarkUsed`), rather than read-then-write.
- **Lookups never create.** `Find*` returns `ErrNotFound` on a miss; creation is a
  separate explicit method (`FindDevice` vs `Store.Create`).
- **Errors.** `Manager` translates driver errors itself; code using the raw collection
  calls `esmongo.TranslateError`. Raw driver errors and filters never reach handlers or
  response bodies.
- **Pagination.** Use an `_id` cursor (`_id > afterID` with a sort and limit via the raw
  collection), not skip/limit.

## Devices

`Device` embeds `BaseAudited` and keeps the unique compound `(user_id, identifier)`
index. `user_id` and `identifier` are immutable, and `platform` and `model` are fixed
at registration — `Update` cannot change them. Names are trimmed and must contain
1–128 characters; platforms are one of `ios`, `macos`, `windows`, `linux`, `android`, or
`other`. Optional model, OS-version, and app-version strings are limited to 64, 32, and
32 characters respectively. Capabilities are deduplicated and limited to 16 entries;
supported values are `file_transfer`, `clipboard_sync`, and `status`. A public key, when
present, is standard base64 encoding of exactly 32 bytes (an Ed25519 public key) and can
only be set while the stored value is absent or empty. Devices do not currently carry
server-side presence timestamps.

`Store.Create` validates the complete device and first attempts an atomic resurrection
of a soft-deleted `(user_id, identifier)` document. Resurrection clears `deleted_at`,
refreshes metadata and `updated_at`, and preserves `created_at` and the device ID so
sessions and tokens keep their existing device linkage. If no deleted document matches,
it inserts; a duplicate-key race triggers one resurrection retry before surfacing
`esmongo.ErrConflict`. The set-once public-key guard also applies during resurrection.

`ListByUser` returns every active device for the user in ascending `_id` order through
the raw collection. `GetByID`, `Update`, and `SoftDelete` scope every operation by both owner and
device ID, so a missing device and another user's device are indistinguishable. All
active-device reads and updates exclude soft-deleted documents. Updates change only
supplied fields and bump `updated_at`; deletion sets `deleted_at` and `updated_at`
atomically. `FindDevice` remains the side-effect-free lookup used during session
issuance.

## Discriminated subdocuments: `users.auth_methods`

`auth_methods` is an array of tagged entries. Each entry has common fields (`id`,
`method`, `key`, `verified`, `created_at`, `last_used_at`) plus type-specific ones
(`EmailMethod`: `hash`, `verification_token`; `GoogleMethod`: `subject`, `email`,
`picture`).

- `AuthMethodBSON` wraps one entry. Marshalling writes the discriminator from the
  concrete type's `Type()` (never trusting a caller-set value) after `Validate()`.
  Unmarshalling reads `method` and allocates from `authMethodRegistry`.
- An unrecognised discriminator decodes to `UnknownMethod`, which keeps the raw BSON and
  re-encodes it unchanged, so mixed-version deployments never destroy data they cannot
  read.
- The driver cannot decode into an interface, so slices hold `[]AuthMethodBSON`.
- `key` is globally unique (`google:<subject>`); email entries carry no key. Uniqueness
  comes from the partial unique index, but array invariants (one entry per kind) cannot
  come from an index, so `LinkAuthMethod` enforces them in the update filter with
  `$nor` + `$elemMatch` and reports a zero match as `ErrConflict`.
- Single entries are targeted with `arrayFilters` (`auth_methods.$[m]…`), keyed by the
  entry's `id` or discriminator.
- `UnlinkAuthMethod` refuses to remove the last entry (`auth_methods.1` must exist).

## Security rules

- Never pass a client-controlled map into a filter.
- `mongo_uri` and credentials come from `ESPLANADE_MONGO_URI` or a secret store; never
  commit them or add a real value to `config.yaml.example`.
- Don't bypass the production TLS check in `esmongo.New`.
- The database user needs `readWrite` on the application database only.
- Never log whole documents on error.
