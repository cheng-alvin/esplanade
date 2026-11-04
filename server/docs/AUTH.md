# Esplanade Authentication — Implementation Contract

> **Status:** adopted for the `auth-implementation/*` branch group.
>
> This document is the **authoritative contract** for that work. It records the adopted
> sprint plan, every decision taken, and the interfaces each branch implements. Where a
> habit, guess, or memory of the original sprint document conflicts with this document,
> **this document wins**.

---

## 1. Scope

Email/password and Google sign-in, registration, sessions (JWT access token + rotating
opaque refresh token), email verification, password reset, provider linking/unlinking.

**Non-goals:** roles/permissions; Google API scopes (Drive, etc.); device
trust/pairing/verification (only a minimal `devices` package for `device_id` resolution
and explicit onboarding registration; device-management endpoints are future work);
Swift/client work (the iOS Keychain note in the original plan describes future client
behavior); automated tests and build/lint execution (the maintainer compiles and tests
manually).

## 2. Adopted decisions

<<<<<<< HEAD
| ID  | Decision                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| D1  | **HS256** access tokens. Secret supplied via `ESPLANADE_JWT_SECRET` (no default, never committed, never logged).                                                                                                                                                                                                                                                                                                                          |
| D2  | Package layout follows existing repo conventions (§5).                                                                                                                                                                                                                                                                                                                                                                                    |
| D3  | Branches are pushed to GitHub; stacked PRs are merged bottom-up.                                                                                                                                                                                                                                                                                                                                                                          |
| D4  | **No tests** (`*_test.go`) and **no build/lint/test/gofmt/tidy execution** in this branch group. Write code that compiles first try.                                                                                                                                                                                                                                                                                                      |
| D5  | New dependencies: `github.com/golang-jwt/jwt/v5` v5.3.1, `github.com/coreos/go-oidc/v3` v3.21.0, `golang.org/x/crypto` (argon2), stdlib `net/smtp`. These are declared on the base branch's `go.mod`; the maintainer runs `go mod tidy` locally before building (pre-existing repo gap: stale `go.sum`).                                                                                                                                  |
| D6  | Sentinel errors are declared by the package that owns the behaviour they represent — never a central errors package, and names never repeat the package (`auth.ErrInvalidCredentials`, not `AuthErrInvalidCredentials`). Authentication failures are deliberately non-specific: `auth.ErrInvalidCredentials` covers an unknown account, a wrong password, and every access-token failure (expired, malformed, tampered, wrong algorithm). |
| R1  | **Strict** refresh-token reuse detection: replay of a rotated-out token revokes **all** of the user's sessions. No grace window.                                                                                                                                                                                                                                                                                                          |
| R2  | A successful password reset revokes all sessions for the user.                                                                                                                                                                                                                                                                                                                                                                            |
| R3  | Rate limiter applies to `resend-verification` and `password/forgot` only (in-memory; single-instance assumption; login limiting deferred).                                                                                                                                                                                                                                                                                                |
| R4  | `sessions` has **no IP field** (the original §3 `ip` mention is dropped).                                                                                                                                                                                                                                                                                                                                                                 |
| R5  | `POST /auth/logout` accepts an optional `refresh_token` body field for exact-session deletion; without it, deletes the sessions for the `(user_id, device_id)` from the access token. Always 204 (idempotent).                                                                                                                                                                                                                            |
| R6  | Verification state lives **only** on the `password` auth-method entry (`verified`). App-level email verification is an email/password-only concept; Google sign-in does **not** gate on Google's `email_verified` claim. `RequireVerifiedEmail` passes when the user has a `google` entry **or** the `password` entry's `verified` is `true`.                                                                                             |
| R7  | Additional indexes: `sessions.refresh_token_hash`, `sessions.previous_token_hash` (sparse), `password_reset_tokens.token_hash`, `password_reset_tokens.user_id`, unique `devices(user_id, identifier)`.                                                                                                                                                                                                                                   |
| R8  | `POST /auth/register` returns **409** for an existing email (registration is not enumeration-safe; only login / forgot / resend are).                                                                                                                                                                                                                                                                                                     |
| R9  | Constants: verification-token TTL 24h; reset-token TTL 1h; resend cap 3/h; `verification_token.attempts_left` is set to 5 and is **never decremented** this sprint (no code-entry endpoint; the field is reserved for a future one).                                                                                                                                                                                                      |
| R11 | `users` is **audited** (the data layer manages `created_at`/`updated_at` and excludes soft-deleted documents directly; soft delete is unused — `status` is the lifecycle field; `User` carries its audit fields directly). `sessions` and `password_reset_tokens` are **lightweight** (no audit fields; hard delete for logout).                                                                                                          |
| R12 | Login performs a dummy password verification when the account is missing or has no `password` method, equalizing response timing.                                                                                                                                                                                                                                                                                                         |
| R13 | Authentication methods are stored as the `users.auth_methods` array of tagged entries (per `Authentication Methods Design.md`): a `method` discriminator selects the payload type through a BSON codec, invariants are enforced by each write's filter, and `auth_methods.key` carries a unique partial index.                                                                                                                            |
=======
| ID | Decision |
|----|----------|
| D1 | **HS256** access tokens. Secret supplied via `ESPLANADE_JWT_SECRET` (no default, never committed, never logged). |
| D2 | Package layout follows existing repo conventions (§5). |
| D3 | Branches are pushed to GitHub; stacked PRs are merged bottom-up. |
| D4 | **No tests** (`*_test.go`) and **no build/lint/test/gofmt/tidy execution** in this branch group. Write code that compiles first try. |
| D5 | New dependencies: `github.com/golang-jwt/jwt/v5` v5.3.1, `github.com/coreos/go-oidc/v3` v3.21.0, `golang.org/x/crypto` (argon2), stdlib `net/smtp`; branch 13 adds `github.com/go-chi/httprate` v0.16.1. These are declared in `go.mod`; the maintainer runs `go mod tidy` locally before building (pre-existing repo gap: stale `go.sum`). |
| R1 | **Strict** refresh-token reuse detection: replay of a rotated-out token revokes **all** of the user's sessions. No grace window. |
| R2 | A successful password reset revokes all sessions for the user. |
| R3 | A general per-IP rate limit (default 100 req/min) applies to every route except `/healthz` and `/readyz` — login included — via global middleware (`github.com/go-chi/httprate`; branch 13 replaces the removed `server/ratelimit`). In-memory, single-instance. |
| R4 | `sessions` has **no IP field** (the original §3 `ip` mention is dropped). |
| R5 | `POST /auth/logout` accepts an optional `refresh_token` body field for exact-session deletion; without it, deletes the sessions for the `(user_id, device_id)` from the access token. Always 204 (idempotent). |
| R6 | `email_verified` exists **only** on `email_auth`. App-level email verification is an email/password-only concept; Google sign-in does **not** gate on Google's `email_verified` claim. `RequireVerifiedEmail` passes when `google_auth` is set **or** `email_auth.email_verified` is `true`. |
| R7 | Additional indexes: `sessions.refresh_token_hash`, `sessions.previous_token_hash` (sparse), `password_reset_tokens.token_hash`, `password_reset_tokens.user_id`, unique `devices(user_id, identifier)`. |
| R8 | `POST /auth/register` returns **409** for an existing email (registration is not enumeration-safe; only login / forgot / resend are). |
| R9 | Constants: verification-token TTL 24h; reset-token TTL 1h; `verification_token.attempts_left` is set to 5 and is **never decremented** this sprint (no code-entry endpoint; the field is reserved for a future one). |
| R11 | `users` is **audited** (the data layer manages `created_at`/`updated_at` and excludes soft-deleted documents directly; soft delete is unused — `status` is the lifecycle field; `User` carries its audit fields directly). `sessions` and `password_reset_tokens` are **lightweight** (no audit fields; hard delete for logout). |
| R12 | Login performs a dummy password verification when the account is missing or has no email auth, equalizing response timing. |
>>>>>>> 5e4785f (feat(ratelimit): replace hand-rolled limiter with go-chi/httprate)

**PurgeAt / ExpiresAt semantics (normative):** `ExpiresAt` and `RevokedAt`/`UsedAt` are
business-validity fields, checked explicitly on every use. `PurgeAt` is deletion-only
(TTL index), set to the record's effective expiry/invalidation moment **+ purge retention
(30 days)**, and must never appear in an authorization check. Sliding renewal moves
`ExpiresAt` and `PurgeAt` forward together; early invalidation pulls `PurgeAt` in to
`now + 30d`.

## 3. Branch plan

Canonical stack order (each PR targets the branch above it in this list; the first
targets the base):

<<<<<<< HEAD
| #   | Branch                 | Contents                                                                                                                                                                                                                               |
| --- | ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | `repository-write-ops` | **Closed** — the repository abstraction was removed; the batch update/delete operations are implemented as direct driver calls in the data layer (§7.1).                                                                               |
| 2   | `foundation`           | Config additions (§6); `server/auth/errors`; `server/auth/token`; `server/auth/jwt`; `server/auth/providers/email`; `server/ratelimit`.                                                                                                |
| 3   | `google-verifier`      | `server/auth/providers/google`.                                                                                                                                                                                                        |
| 4   | `device-package`       | `server/devices`; `main.go` ensures the devices indexes.                                                                                                                                                                               |
| 5   | `data-layer`           | `server/auth/repository` (User, Session, PasswordResetToken: documents, the `auth_methods` codec, indexes, typed queries); `main.go` ensures the three auth collections' indexes. Deviates from D4: includes codec tests (design §12). |
| 6   | `email-sender`         | `server/email` (Sender interface, SMTP implementation, dev log sender).                                                                                                                                                                |
| 7   | `service-core`         | `server/auth/service`: service struct + Deps, register/login/refresh/logout/logout-all/me, session machinery.                                                                                                                          |
| 8   | `http-layer`           | `server/handler/auth` (core endpoints, DTOs, error mapping); `server/auth/middleware`; `respond.ErrorCode`; ctx key additions; `router` wiring for core routes; `main.go` assembly.                                                    |
| 9   | `email-verification`   | Service + handler for `verify-email` / `resend-verification`; router routes.                                                                                                                                                           |
| 10  | `password-reset`       | Service + handler for `password/forgot` / `password/reset`; router routes.                                                                                                                                                             |
| 11  | `provider-management`  | Service + handler for `identities` / `DELETE providers/{provider}`; router routes.                                                                                                                                                     |
| 12  | `google-flows`         | Service + handler for `POST /google` / `POST /link/google`; router routes.                                                                                                                                                             |
=======
| # | Branch | Contents |
|---|--------|----------|
| 1 | `repository-write-ops` | **Closed** — the repository abstraction was removed; the batch update/delete operations are implemented as direct driver calls in the data layer (§7.1). |
| 2 | `foundation` | Config additions (§6); `server/auth/errors`; `server/auth/token`; `server/auth/jwt`; `server/auth/providers/email`; `server/ratelimit`. |
| 3 | `google-verifier` | `server/auth/providers/google`. |
| 4 | `device-package` | `server/devices`; `main.go` ensures the devices indexes. |
| 5 | `data-layer` | `server/auth/repository` (User, Session, PasswordResetToken: documents, indexes, typed queries); `main.go` ensures the three auth collections' indexes. |
| 6 | `email-sender` | `server/email` (Sender interface, SMTP implementation, dev log sender). |
| 7 | `service-core` | `server/auth/service`: service struct + Deps, register/login/refresh/logout/logout-all/me, session machinery. |
| 8 | `http-layer` | `server/handler/auth` (core endpoints, DTOs, error mapping); `server/auth/middleware`; `respond.ErrorCode`; ctx key additions; `router` wiring for core routes; `main.go` assembly. |
| 9 | `email-verification` | Service + handler for `verify-email` / `resend-verification`; router routes. |
| 10 | `password-reset` | Service + handler for `password/forgot` / `password/reset`; router routes. |
| 11 | `provider-management` | Service + handler for `identities` / `DELETE providers/{provider}`; router routes. |
| 12 | `google-flows` | Service + handler for `POST /google` / `POST /link/google`; router routes. |
| 13 | `rate-limiting` | General per-IP rate limit middleware via `go-chi/httprate`; removes `server/ratelimit` (branch 2) and the resend config. |
>>>>>>> 5e4785f (feat(ratelimit): replace hand-rolled limiter with go-chi/httprate)

## 4. Collections and documents

Mongo ID type is `bson.ObjectID` (mongo-driver v2 naming; the original plan's
`primitive.ObjectID` spells the same type).

### `users` — audited fields

```go
type AuthMethodKind string

const (
	AuthMethodPassword AuthMethodKind = "password"
	AuthMethodGoogle   AuthMethodKind = "google"
)

type AuthMethodCommon struct {
	ID         bson.ObjectID  `bson:"id"`
	Method     AuthMethodKind `bson:"method"`
	Key        string         `bson:"key,omitempty"` // globally unique lookup (e.g. "google:<subject>"); password entries have none
	Verified   bool           `bson:"verified"`
	CreatedAt  time.Time      `bson:"created_at"`
	LastUsedAt *time.Time     `bson:"last_used_at,omitempty"`
}

type AuthMethod interface {
	Kind() AuthMethodKind
	Common() *AuthMethodCommon
}

type EmailVerificationToken struct {
	TokenHash    string    `bson:"token_hash"`
	ExpiresAt    time.Time `bson:"expires_at"`
	CreatedAt    time.Time `bson:"created_at"`
	AttemptsLeft int       `bson:"attempts_left"`
}

type PasswordMethod struct {
	AuthMethodCommon  `bson:",inline"`
	Hash              string                  `bson:"hash" json:"-"`
	VerificationToken *EmailVerificationToken `bson:"verification_token,omitempty" json:"-"`
}

type GoogleMethod struct {
	AuthMethodCommon `bson:",inline"`
	Subject          string  `bson:"subject"`
	Email            string  `bson:"email"`
	Picture          *string `bson:"picture,omitempty"`
}

// AuthMethodEntry wraps one AuthMethod for BSON; see §7.10.
type AuthMethodEntry struct {
	AuthMethod AuthMethod `bson:"-"`
}

type User struct {
	ID          bson.ObjectID `bson:"_id"`
	Email       string        `bson:"email"` // normalized lowercase; unique
	DisplayName string        `bson:"display_name"`
	AvatarURL   *string       `bson:"avatar_url"`
	Status      string        `bson:"status"` // active | suspended | deleted

	DeviceIDs   []string `bson:"device_ids,omitempty"`
	DeviceCount int      `bson:"device_count"`

	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`

	// Sign-in methods; at least one is required at any time. The method
	// discriminator selects the payload type through the codec's registry;
	// unrecognised kinds round-trip as UnknownMethod (design doc §6).
	AuthMethods []AuthMethodEntry `bson:"auth_methods,omitempty"`
}

// User carries its audit fields directly (no shared base type).
func (u *User) SetID(id bson.ObjectID)   { u.ID = id }
func (u *User) ID() bson.ObjectID        { return u.ID }
func (u *User) SetCreatedAt(t time.Time) { u.CreatedAt = t }
func (u *User) SetUpdatedAt(t time.Time) { u.UpdatedAt = t }

const (
	UserStatusActive    = "active"
	UserStatusSuspended = "suspended"
	UserStatusDeleted   = "deleted"
)
```

Indexes: unique `email`; unique partial `auth_methods.key` (only entries that
have a key); sparse `auth_methods.verification_token.token_hash`.

The array shape, codec, write guards and index rationale are specified in
`Authentication Methods Design.md`; §7.10 is the repository surface over it.

Note: `device_ids` / `device_count` are owned by future device-management; the auth
component never writes them.

### `sessions` — lightweight (no audit fields)

```go
type Session struct {
	ID                bson.ObjectID `bson:"_id"`
	UserID            bson.ObjectID `bson:"user_id"`
	DeviceID          bson.ObjectID `bson:"device_id"`
	RefreshTokenHash  string        `bson:"refresh_token_hash"`
	PreviousTokenHash *string       `bson:"previous_token_hash,omitempty"`
	UserAgent         string        `bson:"user_agent"`
	IssuedAt          time.Time     `bson:"issued_at"`
	LastRefreshedAt   time.Time     `bson:"last_refreshed_at"`
	ExpiresAt         time.Time     `bson:"expires_at"`
	RevokedAt         *time.Time    `bson:"revoked_at,omitempty"`
	RevokedReason     *string       `bson:"revoked_reason,omitempty"`
	PurgeAt           time.Time     `bson:"purge_at"`
}

func (s *Session) SetID(id bson.ObjectID) { s.ID = id }
func (s *Session) ID() bson.ObjectID      { return s.ID }

const (
	RevokedReasonReuseDetected = "reuse_detected"
	RevokedReasonLogoutAll     = "logout_all"
	RevokedReasonPasswordReset = "password_reset"
	RevokedReasonUserInactive  = "user_inactive"
)
```

Indexes: `user_id`; `refresh_token_hash`; sparse `previous_token_hash`; **TTL** on
`purge_at` (`SetExpireAfterSeconds(0)`).

### `password_reset_tokens` — lightweight (no audit fields)

```go
type PasswordResetToken struct {
	ID        bson.ObjectID `bson:"_id"`
	UserID    bson.ObjectID `bson:"user_id"`
	TokenHash string        `bson:"token_hash"`
	ExpiresAt time.Time     `bson:"expires_at"`
	UsedAt    *time.Time    `bson:"used_at,omitempty"`
	CreatedAt time.Time     `bson:"created_at"`
	PurgeAt   time.Time     `bson:"purge_at"`
}

func (t *PasswordResetToken) SetID(id bson.ObjectID) { t.ID = id }
func (t *PasswordResetToken) ID() bson.ObjectID      { return t.ID }
```

Indexes: `token_hash`; `user_id`; **TTL** on `purge_at`.

### `devices` — audited fields

```go
type Device struct {
	ObjectID  bson.ObjectID `bson:"_id,omitempty"`
	CreatedAt time.Time     `bson:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at"`
	DeletedAt *time.Time    `bson:"deleted_at,omitempty"`

	UserID     bson.ObjectID `bson:"user_id"`
	Identifier string        `bson:"identifier"` // client-generated, opaque
}
```

Index: unique compound `{user_id: 1, identifier: 1}`.

## 5. Package layout and import conventions

```
server/
├── handler/auth/                package auth   (conventionally aliased `authh`)
├── auth/
│   ├── errors.go                package auth — sentinels shared across the module
│   ├── jwt/                     package jwt
│   ├── token/                   package token
│   ├── middleware/              package middleware (conventionally aliased `authmw`)
│   ├── providers/email/         package email (aliased `emailprovider` when next to `server/email`)
│   ├── providers/google/        package google
│   ├── repository/              package repository (conventionally aliased `authrepo`)
│   └── service/                 package service
├── email/                       package email (SMTP sender)
├── devices/                     package devices
```

Existing packages edited: `server/config`, `server/respond`, `server/ctxkey`,
`server/router`, `server/middleware`, `server/main.go`.

## 6. Configuration (branch 2)

All fields follow the existing yaml-tag + `ESPLANADE_`-prefixed env pattern:

<<<<<<< HEAD
| Field                                 | yaml / env                                              | Default                      |
| ------------------------------------- | ------------------------------------------------------- | ---------------------------- |
| `JWTSecret string`                    | `jwt_secret` / `JWT_SECRET`                             | none (secret)                |
| `AccessTokenTTL time.Duration`        | `access_token_ttl` / `ACCESS_TOKEN_TTL`                 | `15m`                        |
| `RefreshTokenTTL time.Duration`       | `refresh_token_ttl` / `REFRESH_TOKEN_TTL`               | `720h`                       |
| `PurgeRetention time.Duration`        | `purge_retention` / `PURGE_RETENTION`                   | `720h`                       |
| `VerificationTokenTTL time.Duration`  | `verification_token_ttl` / `VERIFICATION_TOKEN_TTL`     | `24h`                        |
| `PasswordResetTokenTTL time.Duration` | `password_reset_token_ttl` / `PASSWORD_RESET_TOKEN_TTL` | `1h`                         |
| `AppBaseURL string`                   | `app_base_url` / `APP_BASE_URL`                         | `""` (links become relative) |
| `GoogleClientID string`               | `google_client_id` / `GOOGLE_CLIENT_ID`                 | `""`                         |
| `SMTPHost string`                     | `smtp_host` / `SMTP_HOST`                               | `""` (⇒ dev log sender)      |
| `SMTPPort int`                        | `smtp_port` / `SMTP_PORT`                               | `587`                        |
| `SMTPUsername string`                 | `smtp_username` / `SMTP_USERNAME`                       | `""`                         |
| `SMTPPassword string`                 | `smtp_password` / `SMTP_PASSWORD`                       | none (secret)                |
| `SMTPFrom string`                     | `smtp_from` / `SMTP_FROM`                               | `""`                         |
| `ResendLimit int`                     | `resend_limit` / `RESEND_LIMIT`                         | `3`                          |
| `ResendWindow time.Duration`          | `resend_window` / `RESEND_WINDOW`                       | `1h`                         |
=======
| Field | yaml / env | Default |
|---|---|---|
| `JWTSecret string` | `jwt_secret` / `JWT_SECRET` | none (secret) |
| `AccessTokenTTL time.Duration` | `access_token_ttl` / `ACCESS_TOKEN_TTL` | `15m` |
| `RefreshTokenTTL time.Duration` | `refresh_token_ttl` / `REFRESH_TOKEN_TTL` | `720h` |
| `PurgeRetention time.Duration` | `purge_retention` / `PURGE_RETENTION` | `720h` |
| `VerificationTokenTTL time.Duration` | `verification_token_ttl` / `VERIFICATION_TOKEN_TTL` | `24h` |
| `PasswordResetTokenTTL time.Duration` | `password_reset_token_ttl` / `PASSWORD_RESET_TOKEN_TTL` | `1h` |
| `AppBaseURL string` | `app_base_url` / `APP_BASE_URL` | `""` (links become relative) |
| `GoogleClientID string` | `google_client_id` / `GOOGLE_CLIENT_ID` | `""` |
| `SMTPHost string` | `smtp_host` / `SMTP_HOST` | `""` (⇒ dev log sender) |
| `SMTPPort int` | `smtp_port` / `SMTP_PORT` | `587` |
| `SMTPUsername string` | `smtp_username` / `SMTP_USERNAME` | `""` |
| `SMTPPassword string` | `smtp_password` / `SMTP_PASSWORD` | none (secret) |
| `SMTPFrom string` | `smtp_from` / `SMTP_FROM` | `""` |
| `RateLimitRequests int` | `rate_limit_requests` / `RATE_LIMIT_REQUESTS` | `100` |
| `RateLimitWindow time.Duration` | `rate_limit_window` / `RATE_LIMIT_WINDOW` | `1m` |
>>>>>>> 5e4785f (feat(ratelimit): replace hand-rolled limiter with go-chi/httprate)

`config.yaml.example` gains the non-secret fields with comments; secrets stay
commented out / absent.

## 7. Interface contracts

### 7.1 Batch write operations (branch 1 — closed)

Branch `repository-write-ops` was closed: the repository abstraction was
removed, so no repository primitives exist. The write operations it carried
are implemented as direct mongo-driver calls inside the data layer (§7.10)
and `server/devices` (§7.9):

- batch `$set` updates — session revocation and reset-token invalidation;
- atomic `$set` + `$unset` against one document — email verification and
  provider unlinking;
- batch deletes — per-device logout cleanup.

Audit semantics are preserved: audited filters exclude soft-deleted
documents, audited updates bump `updated_at`, and driver errors are routed
through `esmongo.TranslateError`.

### 7.2 `server/auth/errors` (branch 2)

```go
var (
	ErrUserExists              = errors.New("auth: user already exists")
	ErrUserNotFound            = errors.New("auth: user not found")
	ErrInvalidEmail            = errors.New("auth: invalid email address")
	ErrWeakPassword            = errors.New("auth: password does not meet requirements")
	ErrInvalidCredentials      = errors.New("auth: invalid credentials")
	ErrEmailNotVerified        = errors.New("auth: email not verified")
	ErrEmailAlreadyVerified    = errors.New("auth: email already verified")
	ErrResetNotSent            = errors.New("auth: reset not sent")
	ErrTokenInvalid            = errors.New("auth: token invalid")
	ErrTokenExpired            = errors.New("auth: token expired")
	ErrLinkRequired            = errors.New("auth: account exists; link required")
	ErrGoogleAlreadyLinked     = errors.New("auth: google account already linked")
	ErrInvalidGoogleToken      = errors.New("auth: invalid google token")
	ErrProviderNotFound        = errors.New("auth: provider not linked")
	ErrLastAuthMethod          = errors.New("auth: cannot remove the only sign-in method")
	ErrUnsupportedProvider     = errors.New("auth: unsupported provider")
	ErrInvalidDeviceIdentifier = errors.New("auth: invalid device identifier")
)
```

### 7.3 `server/auth/token` (branch 2)

```go
// Generate returns a new opaque token: 32 bytes from crypto/rand, encoded
// with base64.RawURLEncoding.
func Generate() (string, error)

// Hash returns the hex-encoded SHA-256 digest of the raw token. This is the
// only form that is ever persisted.
func Hash(raw string) string
```

### 7.4 `server/auth/jwt` (branch 2)

```go
type Claims struct {
	UserID    string
	Email     string
	DeviceID  string
	JTI       string
	IssuedAt  time.Time
	ExpiresAt time.Time
}

type Issuer struct{ /* secret []byte; ttl time.Duration */ }
func NewIssuer(secret string, ttl time.Duration) *Issuer

// Issue returns the signed token and the lifetime in seconds (for expires_in).
func (i *Issuer) Issue(userID, email, deviceID string) (string, int, error)

type Verifier struct{ /* secret []byte */ }
func NewVerifier(secret string) *Verifier

// Verify returns auth.ErrInvalidCredentials for every failure: expiry, bad
// signature, malformed input, and wrong algorithm are deliberately
// indistinguishable.
func (v *Verifier) Verify(raw string) (*Claims, error)
```

Implementation notes (no compiler available — follow exactly):

```go
import jwtlib "github.com/golang-jwt/jwt/v5"

type claims struct {
	Email    string `json:"email"`
	DeviceID string `json:"device_id"`
	jwtlib.RegisteredClaims
}
// Issue: claims{Email, DeviceID, RegisteredClaims{Subject: userID,
//   IssuedAt: jwtlib.NewNumericDate(now), ExpiresAt: jwtlib.NewNumericDate(now.Add(ttl)),
//   ID: uuid.NewString()}}; jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, c).SignedString(secret)
// Verify: jwtlib.ParseWithClaims(raw, &claims{}, func(t *jwtlib.Token) (any, error) {
//   if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok { return nil, auth.ErrInvalidCredentials }
//   return secret, nil
// }, jwtlib.WithValidMethods([]string{"HS256"}))
//   - parse error or !token.Valid -> auth.ErrInvalidCredentials
```

`jti` uses `github.com/google/uuid` (already in the module graph).
JSON claims on the wire: `sub`, `email`, `device_id`, `iat`, `exp`, `jti`.

### 7.5 `server/auth/providers/email` (branch 2)

```go
const (
	MinPasswordLength = 8
	MaxPasswordLength = 128
	MaxEmailLength    = 254
)

// NormalizeEmail trims, lowercases, validates via net/mail.ParseAddress and
// returns the bare address. Display-name forms ("Name <a@b>") and inputs
// longer than MaxEmailLength are rejected with ErrInvalidEmail.
func NormalizeEmail(raw string) (string, error)

// ValidatePassword enforces 8..128 bytes, returning ErrWeakPassword otherwise.
func ValidatePassword(plain string) error

// HashPassword returns a PHC-format argon2id string:
//   $argon2id$v=19$m=19456,t=2,p=1$<b64raw(salt16)>$<b64raw(key32)>
// salt = 16 bytes from crypto/rand; key = 32 bytes.
func HashPassword(plain string) (string, error)

// VerifyPassword recomputes the hash from the encoded parameters and compares
// with subtle.ConstantTimeCompare. Malformed encodings return false.
func VerifyPassword(plain, encoded string) bool
```

argon2id parameters: time = 2, memory = 19456 KiB, threads = 1, keyLen = 32.
Use `golang.org/x/crypto/argon2.IDKey` and `encoding/base64.RawStdEncoding`.

### 7.6 `server/auth/providers/google` (branch 3)

```go
type Identity struct {
	Subject       string
	Email         string
	EmailVerified bool // captured but NOT used for gating (R6)
	Name          string
	Picture       string
}

type Verifier interface {
	Verify(ctx context.Context, rawIDToken string) (*Identity, error)
}

type OIDCVerifier struct{ /* clientID; lazy sync.Once init */ }
func New(clientID string) *OIDCVerifier
func (v *OIDCVerifier) Verify(ctx context.Context, rawIDToken string) (*Identity, error)
```

- Lazy initialization on first `Verify` (so the server starts without network):
  `sync.Once` performing `oidc.NewProvider(ctx, "https://accounts.google.com")` with a
  bounded context (10s, derived from `context.Background()`, not the request), then
  `provider.Verifier(&oidc.Config{ClientID: clientID})`. Store the resulting provider,
  verifier, and error on the struct (guard with a mutex).
- `Verify` uses `verifier.Verify(ctx, rawIDToken)` then `idToken.Claims(&claims)` with
  `var claims struct { Email string `json:"email"`; EmailVerified bool `json:"email_verified"`; Name string `json:"name"`; Picture string `json:"picture"` }`.
- Failure semantics: **token-level** failures (verify error, claims decode, empty
  subject) return `auth.ErrInvalidCredentials` (wrapped with detail) — the same
  deliberately non-specific error as every other token failure. Discovery/network
  failures return the raw wrapped error (the service maps that to a 500).
- Library: `github.com/coreos/go-oidc/v3/oidc`.

### 7.7 `server/email` (branch 6)

```go
type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}

// NewSender returns an SMTP sender when cfg.SMTPHost is set, otherwise a
// development log sender (warn-level log including the body, so the
// maintainer can copy verification/reset links locally without SMTP).
func NewSender(cfg *config.Config, logger *zap.Logger) Sender
```

- Library: `github.com/wneessen/go-mail` builds the MIME message
  (`mail.NewMsg`, `text/plain` body) and drives the SMTP session via
  `DialAndSendWithContext`.
- `mail.SMTPAuthPlain` only when username is non-empty.
- Port 465: implicit TLS (`mail.WithSSL`). Other ports: STARTTLS is mandatory
  (`mail.TLSMandatory`) — bodies carry one-time tokens, so no plaintext
  fallback. 10s connection timeout.
- Never log credentials. The dev log sender logs the body (documented as
  development-only convenience).

### 7.8 `server/middleware` rate limiting (branch 13; replaces `server/ratelimit`)

```go
// RateLimit caps requests per client IP over a sliding window. Non-positive
// values fall back to the defaults; health probes are exempt.
func RateLimit(requests int, window time.Duration) Middleware
```

`github.com/go-chi/httprate` sliding-window counter, keyed by the canonicalized
transport-level peer IP (`RemoteAddr`; forwarding headers are not trusted). Over-limit
requests get `429` `rate_limited` plus `X-RateLimit-*` / `Retry-After` headers.
In-memory, single instance; documented limitation.

### 7.9 `server/devices` (branch 4)

```go
const DeviceCollection = "devices"

type Device struct {
	ObjectID  bson.ObjectID `bson:"_id,omitempty"`
	CreatedAt time.Time     `bson:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at"`
	DeletedAt *time.Time    `bson:"deleted_at,omitempty"`

	UserID     bson.ObjectID `bson:"user_id"`
	Identifier string        `bson:"identifier"`
}

func (Device) CollectionName() string        { return DeviceCollection }
func (Device) Indexes() []mongo.IndexModel   { /* unique {user_id:1, identifier:1} */ }

// ValidateIdentifier trims and enforces a non-empty identifier of at most
// 256 characters. Returns the trimmed value.
func ValidateIdentifier(raw string) (string, error)

type Store struct{ /* *mongo.Collection; audited fields managed by the store */ }
func NewStore(collection *mongo.Collection) *Store

// FindDevice returns the stable ID of the user's non-deleted device with the
// supplied identifier. It never creates a device; an unknown identifier
// returns esmongo.ErrNotFound. Invalid identifiers return
// devices.ErrInvalidDeviceIdentifier.
func (s *Store) FindDevice(ctx context.Context, userID bson.ObjectID, identifier string) (bson.ObjectID, error)

// RegisterDevice creates a device document during device onboarding and returns
// its ID. A duplicate (userID, identifier) returns esmongo.ErrConflict. Invalid
// identifiers return devices.ErrInvalidDeviceIdentifier.
func (s *Store) RegisterDevice(ctx context.Context, userID bson.ObjectID, identifier string) (bson.ObjectID, error)
```

Device creation is explicit. Authentication resolves existing devices with
`FindDevice` and never creates one on a lookup miss; `RegisterDevice` belongs to
device onboarding, not account registration. Neither method maintains
`users.device_ids` / `users.device_count` (future device-management owns those).

### 7.10 `server/auth/repository` (branch 5)

Collection-name constants: `UserCollection = "users"`, `SessionCollection = "sessions"`,
`PasswordResetCollection = "password_reset_tokens"`.

Documents and indexes per §4 (`CollectionName()` / `Indexes()` implemented on the value
types, registered in `main.go`'s startup index loop). All filters are built internally
from typed parameters — no raw client input ever reaches a Mongo filter. All methods
return `esmongo` sentinels (`TranslateError` is applied at each driver call).

`User.AuthMethods` is `[]AuthMethodEntry`. The wrapper's BSON codec (a `method`
discriminator registry, `UnknownMethod` byte-for-byte round-trip) and the per-entry
helpers (`FirstAuthMethod`/`AllAuthMethods`, `GoogleAuthMethodKey`) live in
`auth_method.go` per the design doc.

```go
type UserRepository struct{ /* *mongo.Collection; audited fields managed directly */ }
func NewUserRepository(collection *mongo.Collection) *UserRepository

func (r *UserRepository) Insert(ctx, u *User) error
func (r *UserRepository) FindByID(ctx context.Context, id string) (*User, error)          // hex string
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*User, error)    // normalized input
func (r *UserRepository) FindByAuthMethodKey(ctx context.Context, key string) (*User, error) // e.g. GoogleAuthMethodKey(subject)
func (r *UserRepository) FindByGoogleSubject(ctx context.Context, subject string) (*User, error)
func (r *UserRepository) FindByVerificationTokenHash(ctx context.Context, hash string) (*User, error)
func (r *UserRepository) LinkAuthMethod(ctx context.Context, id string, method AuthMethod) error // $push; the filter rejects a duplicate key and, for singleton kinds, a second entry of the kind ⇒ ErrConflict
func (r *UserRepository) UnlinkAuthMethod(ctx context.Context, id, methodID string) error        // $pull; refuses the last entry (ErrConflict) or an absent id (ErrNotFound)
func (r *UserRepository) TouchAuthMethod(ctx context.Context, id, methodID string) error         // sets last_used_at on the entry
func (r *UserRepository) SetVerificationToken(ctx context.Context, id string, tok *EmailVerificationToken) error // stored on the password entry; bumps users.updated_at
func (r *UserRepository) MarkEmailVerified(ctx context.Context, id string) error          // sets verified=true on the password entry, unsets its verification_token
func (r *UserRepository) SetPasswordHash(ctx context.Context, id string, passwordHash string) error // zero match ⇒ ErrNotFound (no password method)

type SessionRepository struct{ /* *mongo.Collection; no audit fields */ }
func NewSessionRepository(collection *mongo.Collection) *SessionRepository

func (r *SessionRepository) Insert(ctx context.Context, s *Session) error
func (r *SessionRepository) FindByID(ctx context.Context, id string) (*Session, error)
func (r *SessionRepository) FindByRefreshTokenHash(ctx context.Context, hash string) (*Session, error)
func (r *SessionRepository) FindByPreviousTokenHash(ctx context.Context, hash string) (*Session, error)

// Rotate atomically replaces the refresh hash only if it still matches
// expectedRefreshHash (CAS): filter {_id, refresh_token_hash: expected}.
// Sets refresh_token_hash, previous_token_hash (= expected), expires_at,
// purge_at, last_refreshed_at = now. Returns false when no document matched
// (concurrent rotation).
func (r *SessionRepository) Rotate(ctx context.Context, id, expectedRefreshHash, newRefreshHash string, expiresAt, purgeAt time.Time) (bool, error)

// Revoke sets revoked_at=now, revoked_reason, purge_at on the given session.
func (r *SessionRepository) Revoke(ctx context.Context, id, reason string, purgeAt time.Time) error

// RevokeAllForUser revokes every not-yet-revoked session of the user
// (filter {user_id, revoked_at: nil}) and returns the count affected.
func (r *SessionRepository) RevokeAllForUser(ctx context.Context, userID, reason string, purgeAt time.Time) (int64, error)

func (r *SessionRepository) Delete(ctx context.Context, id string) error
// DeleteForUserDevice permanently deletes all sessions for (user_id, device_id); returns the count.
func (r *SessionRepository) DeleteForUserDevice(ctx context.Context, userID, deviceID string) (int64, error)

type PasswordResetRepository struct{ /* *mongo.Collection; no audit fields */ }
func NewPasswordResetRepository(collection *mongo.Collection) *PasswordResetRepository

func (r *PasswordResetRepository) Insert(ctx context.Context, t *PasswordResetToken) error
func (r *PasswordResetRepository) FindByTokenHash(ctx context.Context, hash string) (*PasswordResetToken, error)

// MarkUsed CAS-marks the token used (filter {_id, used_at: nil}), sets
// used_at=now and purge_at; returns false when already used.
func (r *PasswordResetRepository) MarkUsed(ctx context.Context, id string, purgeAt time.Time) (bool, error)

// InvalidateAllForUser marks every unused token of the user used (used_at=now,
// purge_at) and returns the count.
func (r *PasswordResetRepository) InvalidateAllForUser(ctx context.Context, userID string, purgeAt time.Time) (int64, error)
```

### 7.11 `server/auth/service` (branch 7, extended later)

```go
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

type Profile struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	DisplayName   string    `json:"display_name"`
	AvatarURL     *string   `json:"avatar_url"`
	Status        string    `json:"status"`
	EmailVerified bool      `json:"email_verified"` // R6 combined notion
	CreatedAt     time.Time `json:"created_at"`
}

type Identity struct {
	Provider  string    `json:"provider"`
	CreatedAt time.Time `json:"created_at"`
}

type Deps struct {
	Config      *config.Config
	Logger      *zap.Logger
	Users       *authrepo.UserRepository
	Sessions    *authrepo.SessionRepository
	ResetTokens *authrepo.PasswordResetRepository
	Devices     *devices.Store
	Emails      email.Sender
	Google      google.Verifier
	Issuer      *jwt.Issuer
}

func New(deps Deps) *AuthService
```

Methods, introduced by branch:

- **7** `Register(ctx, email, password, deviceIdentifier, userAgent string) (*TokenPair, error)`
- **7** `Login(ctx, email, password, deviceIdentifier, userAgent string) (*TokenPair, error)`
- **7** `Refresh(ctx, refreshToken string) (*TokenPair, error)`
- **7** `Logout(ctx, userID, deviceID, refreshToken string) error`
- **7** `LogoutAll(ctx, userID string) error`
- **7** `Me(ctx, userID string) (*Profile, error)`
- **9** `VerifyEmail(ctx, rawToken string) error`
- **9** `ResendVerification(ctx, userID, email string) error`
- **10** `ForgotPassword(ctx, email string) error`
- **10** `ResetPassword(ctx, rawToken, newPassword string) error`
- **11** `Identities(ctx, userID string) ([]Identity, error)`
- **11** `UnlinkProvider(ctx, userID, provider string) error`
- **12** `GoogleLogin(ctx, idToken, deviceIdentifier, userAgent string) (*TokenPair, error)`
- **12** `LinkGoogle(ctx, userID, idToken string) error`

Shared helpers (branch 7, `service.go` / `sessions.go`):

- `newSession(ctx, user *authrepo.User, deviceIdentifier, userAgent string) (*TokenPair, error)` —
  validates the device identifier, resolves an existing device with
  `Devices.FindDevice` (a lookup miss is surfaced, never filled by creating a
  device), generates the refresh token, inserts the `Session` doc
  (`IssuedAt`/`LastRefreshedAt` = now, `ExpiresAt` = now + RefreshTokenTTL,
  `PurgeAt` = ExpiresAt + PurgeRetention), issues the access token
  (`Issuer.Issue(user.ID.Hex(), user.Email, deviceID.Hex())`).
- `newVerificationToken(now) (raw string, tok *EmailVerificationToken, err error)` —
  24h TTL, `AttemptsLeft` 5.
- `sendVerificationEmail(ctx, to, raw string)` — composes the message
  (`{AppBaseURL}/verify?token={url-escaped}` + raw token as a manual-entry code) and
  dispatches in a goroutine using `context.WithoutCancel(ctx)`; logs send errors only
  (never the token or email body) via `s.logger.Error`.
- `normalizeEmail` wrapper; `dummyHash` generated once in `New` via
  `emailprovider.HashPassword` (timing equalization, R12).
- Email copy is defined in the service (subjects: "Verify your Esplanade email",
  "Reset your Esplanade password").

Services depend on the concrete data-layer/verifier types above; handlers depend on the
concrete `*AuthService` (no interface extraction this sprint — mockability is only
needed once tests exist).

### 7.12 `server/auth/middleware` + context keys (branch 8)

`server/ctxkey` gains `UserID` and `DeviceID` keys (same `key` type).

```go
type UserFetcher interface {
	FindByID(ctx context.Context, id string) (*authrepo.User, error)
}

func RequireAuth(verifier *jwt.Verifier) func(http.Handler) http.Handler
func OptionalAuth(verifier *jwt.Verifier) func(http.Handler) http.Handler
func RequireVerifiedEmail(users UserFetcher) func(http.Handler) http.Handler

func UserIDFrom(ctx context.Context) (string, bool)
func DeviceIDFrom(ctx context.Context) (string, bool)
```

- Parses `Authorization: Bearer <token>` (case-insensitive `bearer` via
  `strings.Fields`; anything else is malformed).
- `RequireAuth`: missing/malformed or any verification failure
  (`auth.ErrInvalidCredentials`) ⇒ 401 `invalid_credentials`.
  Injects `UserID`/`DeviceID` into the context.
- `OptionalAuth`: absent header ⇒ continue unauthenticated; present but invalid ⇒ 401
  (fail closed).
- `RequireVerifiedEmail`: reads `UserID` from the context (must be stacked on
  `RequireAuth`), loads the user, passes when the user has a `google` entry or
  the `password` entry's `verified` is `true` (R6); otherwise 403 `email_not_verified`. On
  `esmongo.ErrNotFound` ⇒ 401 `invalid_credentials`; other errors ⇒ 500 `internal_error`.
  Ships without a consumer this sprint (future pairing/transfer endpoints).

### 7.13 `server/respond` (branch 8)

```go
// ErrorCode writes {"error": message, "code": code}.
func ErrorCode(w http.ResponseWriter, status int, code, message string)
```

`Error` and `JSON` keep their current behavior.

### 7.14 `server/handler/auth` (branch 8, extended by 9–12)

Package `auth`; conventionally imported as `authh`. Handler constructors take
`*service.AuthService` and return `http.HandlerFunc`. All responses go through
`respond`. `r.UserAgent()` is truncated to 512 bytes before use.

Error mapping helper (`errors.go`) — `writeError(w, err)`. Sentinels are declared
by the package that owns the behaviour: `auth.ErrInvalidCredentials` (auth),
`emailprovider.ErrInvalidEmail` / `emailprovider.ErrWeakPassword` (email provider),
the flow sentinels in `service`, and `devices.ErrInvalidDeviceIdentifier`:

<<<<<<< HEAD
| Error                                    | Status | code                                                                 |
| ---------------------------------------- | ------ | -------------------------------------------------------------------- |
| `ErrUserExists`                          | 409    | `user_exists`                                                        |
| `emailprovider.ErrInvalidEmail`          | 400    | `invalid_email`                                                      |
| `emailprovider.ErrWeakPassword`          | 400    | `weak_password`                                                      |
| `auth.ErrInvalidCredentials`             | 401    | `invalid_credentials`                                                |
| `ErrEmailNotVerified`                    | 403    | `email_not_verified`                                                 |
| `ErrEmailAlreadyVerified`                | 400    | `email_already_verified`                                             |
| `ErrRateLimited`                         | 429    | `rate_limited`                                                       |
| `ErrLinkRequired`                        | 409    | `link_required`                                                      |
| `ErrGoogleAlreadyLinked`                 | 409    | `google_already_linked`                                              |
| `ErrInvalidGoogleToken`                  | 401    | `invalid_google_token`                                               |
| `ErrProviderNotFound`                    | 404    | `provider_not_found`                                                 |
| `ErrLastAuthMethod`                      | 409    | `last_auth_method`                                                   |
| `ErrUnsupportedProvider`                 | 400    | `unsupported_provider`                                               |
| `ErrInvalidDeviceIdentifier`             | 400    | `invalid_device_identifier`                                          |
| `ErrUserNotFound`, `esmongo.ErrNotFound` | 404    | `not_found`                                                          |
| default                                  | 500    | `internal_error` ("internal server error"; never leak `err.Error()`) |
=======
| Error | Status | code |
|---|---|---|
| `ErrUserExists` | 409 | `user_exists` |
| `ErrInvalidEmail` | 400 | `invalid_email` |
| `ErrWeakPassword` | 400 | `weak_password` |
| `ErrInvalidCredentials` | 401 | `invalid_credentials` |
| `ErrEmailNotVerified` | 403 | `email_not_verified` |
| `ErrEmailAlreadyVerified` | 400 | `email_already_verified` |
| `ErrTokenExpired` | 401 | `token_expired` |
| `ErrTokenInvalid` | 401 | `invalid_token` |
| `ErrLinkRequired` | 409 | `link_required` |
| `ErrGoogleAlreadyLinked` | 409 | `google_already_linked` |
| `ErrInvalidGoogleToken` | 401 | `invalid_google_token` |
| `ErrProviderNotFound` | 404 | `provider_not_found` |
| `ErrLastAuthMethod` | 409 | `last_auth_method` |
| `ErrUnsupportedProvider` | 400 | `unsupported_provider` |
| `ErrInvalidDeviceIdentifier` | 400 | `invalid_device_identifier` |
| `ErrUserNotFound`, `esmongo.ErrNotFound` | 404 | `not_found` |
| default | 500 | `internal_error` ("internal server error"; never leak `err.Error()`) |
>>>>>>> 5e4785f (feat(ratelimit): replace hand-rolled limiter with go-chi/httprate)

`auth.ErrInvalidCredentials` covers login failures and every access-token and
refresh-token failure: there are no separate `token_expired` / `invalid_token`
codes. Exception: `verify-email` and `password/reset` map their token failures
(`auth.ErrInvalidCredentials`) to **400** `invalid_token` with message "invalid or
expired token" before falling through to the generic mapper.

`429 rate_limited` no longer originates from a service sentinel: the global
`middleware.RateLimit` (branch 13) rejects over-limit requests before the handler with the
same JSON contract (`respond.ErrorCode`).

Generic enumeration-safe message (identical for forgot & unauthenticated resend):
`"If an account exists for that email address, a message has been sent."`

DTOs:

```go
// requests
registerRequest      { email, password, device_identifier }
loginRequest         { email, password, device_identifier }
refreshRequest       { refresh_token }
logoutRequest        { refresh_token }        // body optional
resendRequest        { email }                // optional when authenticated
forgotRequest        { email }
resetRequest         { token, new_password }
googleRequest        { id_token, device_identifier }
linkGoogleRequest    { id_token }
```

Response bodies: `TokenPair` as-is; `Profile` as-is; verify ⇒ `{"status":"verified"}`;
reset ⇒ `{"status":"password_reset"}`; link ⇒ `{"status":"linked"}`; identities ⇒
`{"identities":[...]}`; logout/logout-all/unlink ⇒ 204 with no body.

### 7.15 Router and main wiring (branch 8)

```go
// server/router
type AuthDeps struct {
	Service  *service.AuthService
	Verifier *jwt.Verifier
	Users    *authrepo.UserRepository
}

func New(mongoClient *mongo.Client, auth AuthDeps) *http.ServeMux
```

`New` keeps the health/readiness routes, registers auth routes per §8, and skips auth
routes entirely when `auth.Service == nil` (mirrors the existing `readyz(nil)` pattern).

`main.go` assembly (after `EnsureIndexes`): fatal when `cfg.JWTSecret == ""`; warn when
`cfg.GoogleClientID == ""`; construct repositories, `devices.Store`, `jwt.Issuer`,
`jwt.Verifier`, `email.NewSender`, `google.New`, then
`service.New(service.Deps{...})`, then
`mux := router.New(mongoClient, router.AuthDeps{Service: authService, Verifier: verifier, Users: userRepo})`.
The global middleware chain gains `middleware.RateLimit(cfg.RateLimitRequests, cfg.RateLimitWindow)`
(branch 13), applied after CORS so preflights and 429 headers keep working.

Collection construction via `esmongo.Collection(mongoDB, authrepo.UserCollection)` etc.

## 8. Endpoints and normative flows

Routes are added by the branch that implements the endpoint (branch 8 registers the core
set; branches 9–12 append theirs):

| Branch | Route                                                                                        |
| ------ | -------------------------------------------------------------------------------------------- |
| 8      | `POST /api/v1/auth/register` → `authh.Register(svc)`                                         |
| 8      | `POST /api/v1/auth/login` → `authh.Login(svc)`                                               |
| 8      | `POST /api/v1/auth/refresh` → `authh.Refresh(svc)`                                           |
| 8      | `POST /api/v1/auth/logout` → `RequireAuth(...)(authh.Logout(svc))`                           |
| 8      | `POST /api/v1/auth/logout-all` → `RequireAuth(...)(authh.LogoutAll(svc))`                    |
| 8      | `GET /api/v1/auth/me` → `RequireAuth(...)(authh.Me(svc))`                                    |
| 9      | `GET /api/v1/auth/verify-email` → `authh.VerifyEmail(svc)`                                   |
| 9      | `POST /api/v1/auth/resend-verification` → `OptionalAuth(...)(authh.ResendVerification(svc))` |
| 10     | `POST /api/v1/auth/password/forgot` → `authh.ForgotPassword(svc)`                            |
| 10     | `POST /api/v1/auth/password/reset` → `authh.ResetPassword(svc)`                              |
| 11     | `GET /api/v1/auth/identities` → `RequireAuth(...)(authh.Identities(svc))`                    |
| 11     | `DELETE /api/v1/auth/providers/{provider}` → `RequireAuth(...)(authh.UnlinkProvider(svc))`   |
| 12     | `POST /api/v1/auth/google` → `authh.GoogleLogin(svc)`                                        |
| 12     | `POST /api/v1/auth/link/google` → `RequireAuth(...)(authh.LinkGoogle(svc))`                  |

Account authentication never creates a device. The `device_identifier` in auth
requests resolves an existing device (`FindDevice`); device registration
(`RegisterDevice`) is an explicit onboarding step.

### Register (branch 7)

1. `NormalizeEmail` (⇒ `ErrInvalidEmail`), `ValidatePassword` (⇒ `ErrWeakPassword`),
   `devices.ValidateIdentifier` (⇒ `ErrInvalidDeviceIdentifier`).
2. `FindByEmail` — found ⇒ `ErrUserExists`.
3. Hash the password; generate the verification token (`newVerificationToken`).
4. Build the `User`: `Status` active; `DisplayName` = email local part; one `password`
   entry with `Verified: false`, the password hash, and the pending token; `ID`
   and `created_at` are assigned by `Insert` (`prepareAuthMethod`).
5. `Insert` — `esmongo.ErrConflict` ⇒ `ErrUserExists` (race).
6. Dispatch the verification email asynchronously (failure never fails registration).
7. `newSession` ⇒ `*TokenPair`.

### Login (branch 7)

1. `NormalizeEmail`; `FindByEmail`.
2. Not found, no `password` entry, or failed `VerifyPassword` ⇒ dummy `VerifyPassword` call
   (R12) then `ErrInvalidCredentials`.
3. `Status != active` ⇒ `ErrInvalidCredentials`.
4. Password method `Verified != true` ⇒ `ErrEmailNotVerified` (no session issued).
5. `newSession` ⇒ `*TokenPair`.

### Refresh (branch 7) — exact semantics

1. `hash := token.Hash(raw)`; `FindByRefreshTokenHash`.
2. **Case A** — hash matches the current token: require `RevokedAt == nil` and
   `ExpiresAt.After(now)` (explicit checks; found-but-invalid ⇒ 401
   `auth.ErrInvalidCredentials`, no state change). Load the user (missing / not active
   ⇒ `Revoke` session with reason `user_inactive`, `auth.ErrInvalidCredentials`).
   Generate a new refresh token; `Rotate` (CAS):
   `ExpiresAt = now + RefreshTokenTTL`, `PurgeAt = ExpiresAt + PurgeRetention`.
   Rotation CAS miss ⇒ re-classify (see step 4). Issue a fresh access token from the
   current user row and session device. Return the new pair.
3. **Case B** — hash matches `previous_token_hash` of a session (or step 2's CAS miss
   re-classifies to this): **reuse detected** — `Revoke(session, "reuse_detected", now+PurgeRetention)`
   and `RevokeAllForUser(userID, "reuse_detected", now+PurgeRetention)`; return
   `auth.ErrInvalidCredentials`.
4. **Case C** — neither: `auth.ErrInvalidCredentials`, no state changes.

Authorization checks always read `ExpiresAt`/`RevokedAt` explicitly; `PurgeAt` is never
consulted for validity.

### Logout (branch 7)

- `refresh_token` present: hash it; if a session matches and `UserID == caller`, delete
  it (hard delete).
- Otherwise (or no match): delete every session for `(userID, deviceID)` from the
  access token (skip when deviceID is empty).
- Always succeed (204); idempotent.

### Logout all (branch 7)

- `RevokeAllForUser(userID, "logout_all", now+PurgeRetention)`. 204.

### Me (branch 7)

- Load user ⇒ `Profile`; `EmailVerified` = the user has a `google` entry or the `password` entry's `verified` is `true` (R6).

### Verify email (branch 9)

1. Hash the incoming token; `FindByVerificationTokenHash` — miss ⇒ `auth.ErrInvalidCredentials`.
2. Token `ExpiresAt.After(now)` must hold (explicit) ⇒ else `auth.ErrInvalidCredentials`.
3. `MarkEmailVerified` (single atomic update: `verified=true` on the `password`
   entry, unset its `verification_token`). A consumed token no longer resolves — a
   second click is indistinguishable from garbage (accepted tradeoff).
4. 200 `{"status":"verified"}`.

### Resend verification (branch 9)

<<<<<<< HEAD
- **Authenticated**: load user; no `password` entry or it is already verified
  (including Google-linked per R6) ⇒ `ErrEmailAlreadyVerified`. Rate-limit key
  `"resend:"+user.Email` ⇒ `ErrRateLimited`. Issue a new token via
  `SetVerificationToken` (replaces the token wholesale) + async email.
- **Unauthenticated**: normalize the submitted email; apply the limiter first
  (uniformly ⇒ no existence leak); then, when the account exists with an unverified
  `password` entry, issue + send; always return 200 with the generic message.
=======
- **Authenticated**: load user; `EmailAuth == nil` or already verified (including
  Google-linked per R6) ⇒ `ErrEmailAlreadyVerified`. Issue a new token via
  `SetVerificationToken` (replaces the token wholesale) + async email.
- **Unauthenticated**: normalize the submitted email; the global rate limit runs before
  the handler (uniformly ⇒ no existence leak); then, when the account exists with an
  unverified `EmailAuth`, issue + send; always return 200 with the generic message.
>>>>>>> 5e4785f (feat(ratelimit): replace hand-rolled limiter with go-chi/httprate)
- `attempts_left` remains at its default 5 (R9).

### Forgot password (branch 10)

1. Normalize email (⇒ 400 `invalid_email` for malformed input).
<<<<<<< HEAD
2. Limiter key `"forgot:"+email` ⇒ `ErrRateLimited`.
3. Lookup; missing user or no `password` entry ⇒ return 200 generic (no account probing).
4. Invalidate all outstanding unused tokens (`InvalidateAllForUser`), insert the new
=======
2. Lookup; missing user or no `EmailAuth` ⇒ return 200 generic (no account probing).
3. Invalidate all outstanding unused tokens (`InvalidateAllForUser`), insert the new
>>>>>>> 5e4785f (feat(ratelimit): replace hand-rolled limiter with go-chi/httprate)
   reset token (1h TTL, `PurgeAt = ExpiresAt + PurgeRetention`), async email. 200
   generic.

### Reset password (branch 10)

1. `ValidatePassword(new)` ⇒ `ErrWeakPassword`.
2. Hash; `FindByTokenHash` ⇒ miss ⇒ `auth.ErrInvalidCredentials`.
3. `UsedAt != nil` or expired (explicit) ⇒ `auth.ErrInvalidCredentials`.
4. Load user; missing or no `password` entry ⇒ `auth.ErrInvalidCredentials`.
5. `MarkUsed` CAS — false ⇒ `auth.ErrInvalidCredentials` (double-submit safe).
6. `SetPasswordHash`; `RevokeAllForUser(userID, "password_reset", now+PurgeRetention)`
   (R2).
7. 200 `{"status":"password_reset"}`.

### Identities (branch 11)

- Read from the loaded user's `auth_methods` array in order: a `password` entry yields
  `provider: "email"`, a `google` entry yields `provider: "google"`; each carries its
  `created_at`. 200
  `{"identities":[...]}`.

### Unlink provider (branch 11)

1. `provider` ∈ {`email`, `google`} ⇒ else `ErrUnsupportedProvider`.
2. Load user; resolve the entry for the provider (the `password` entry for `email`,
   the `google` entry by kind) ⇒ absent ⇒ `ErrProviderNotFound` (checked before the
   count — a not-linked provider is a 404 even when the user has a single method).
3. `len(auth_methods) <= 1` ⇒ `ErrLastAuthMethod`.
4. `UnlinkAuthMethod(ctx, userID, entryID)` (atomic `$pull`; the repository's own
   filter refuses removing the last entry). Unlinking `email` also discards any
   pending verification token implicitly and invalidates outstanding reset tokens
   (`InvalidateAllForUser`).
5. 204. No session revocation (sessions authenticate the user, not the provider).

### Google login (branch 12)

1. `Google.Verify` — token-level failure ⇒ `ErrInvalidGoogleToken`; infrastructure
   failure propagates (500).
2. Require non-empty subject and email (email lowercased/trimmed).
3. `FindByGoogleSubject(subject)`:
   - found ⇒ status must be active ⇒ `newSession`.
   - `esmongo.ErrNotFound` ⇒ continue.
4. `FindByEmail(email)` found ⇒ **`ErrLinkRequired`** (409; no session, no auto-linking).
5. Otherwise create the user: `DisplayName` from the Google `name` claim (fallback:
   email local part), `AvatarURL` from `picture` when non-empty, and a `google`
   `auth_methods` entry with subject/normalized email/picture
   (`Key = GoogleAuthMethodKey(subject)`). `Insert` conflict ⇒ re-resolve once (subject
   ⇒ treat as login; email ⇒ `ErrLinkRequired`; else propagate). A new user does not
   create a device; device onboarding is a separate step.
6. `newSession` resolves an existing device and never creates one.

### Link Google (branch 12)

1. Verify the ID token as above.
2. Load the user. Already linked: same subject ⇒ no-op 200 `{"status":"linked"}`;
   different subject ⇒ `ErrGoogleAlreadyLinked`.
3. `FindByGoogleSubject` — linked to a different user ⇒ `ErrGoogleAlreadyLinked`.
4. `LinkAuthMethod` with a `google` entry (duplicate ⇒ `esmongo.ErrConflict` ⇒
   `ErrGoogleAlreadyLinked`). 200 `{"status":"linked"}`.
   The Google-reported email may differ from the account email (the entry keeps it
   separately); no `email_verified` gating (R6).

## 9. Constants

<<<<<<< HEAD
| Constant                 | Value                                         |
| ------------------------ | --------------------------------------------- |
| Access token TTL         | 15m (`expires_in: 900`)                       |
| Refresh token TTL        | 30d sliding (each rotation extends)           |
| Purge retention          | 30d past effective expiry/invalidation        |
| Verification token TTL   | 24h; `attempts_left` 5                        |
| Password reset token TTL | 1h                                            |
| Resend rate limit        | 3 per hour per email (also applies to forgot) |
| Argon2id                 | m=19456 KiB, t=2, p=1, keyLen=32, salt=16     |
=======
| Constant | Value |
|---|---|
| Access token TTL | 15m (`expires_in: 900`) |
| Refresh token TTL | 30d sliding (each rotation extends) |
| Purge retention | 30d past effective expiry/invalidation |
| Verification token TTL | 24h; `attempts_left` 5 |
| Password reset token TTL | 1h |
| Rate limit | 100 requests/min per IP, all routes except health probes |
| Argon2id | m=19456 KiB, t=2, p=1, keyLen=32, salt=16 |
>>>>>>> 5e4785f (feat(ratelimit): replace hand-rolled limiter with go-chi/httprate)

## 10. Operational notes

- **Build gap:** `go mod tidy` must be run locally before the server compiles
  (pre-existing `go.sum` gap; new deps are declared on the base branch). Do not run it
  as part of this branch group.
- **No automated validation** in this branch group: no tests, no `go build`/`go vet`/
  `gofmt` execution by agents. Correctness is enforced by careful contract adherence and
  review.
- Manual QA suggestions: register→verify→login→refresh→reuse-detection→logout flows;
  forgot→reset (sessions revoked); google login (link-required path); unlink constraints.

## 11. Deferred / flagged

- Per-account login throttling (lockouts, attempt counters) — the general per-IP limit
  covers login, but distributed credential stuffing needs per-account controls.
- In-memory rate limiter — single-instance assumption; each replica counts
  independently, so a shared store is needed for multi-instance deployments.
- `ResendVerification` manual code entry: no code-entry endpoint exists; `attempts_left`
  cannot be decremented this sprint (documented in R9).
- `RequireVerifiedEmail` ships without a consumer (future pairing/transfer endpoints).
- `users.device_ids` / `users.device_count` are not maintained yet (future
  device-management).
- Device onboarding is not implemented yet: authentication resolves existing devices
  with `FindDevice`; `RegisterDevice` is the explicit registration surface for future
  device-management endpoints.
- Password-change notification email and `sessions.ip` were flagged and deliberately
  excluded.
