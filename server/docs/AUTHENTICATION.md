# Authentication

How the server authenticates users and manages their devices: token model, endpoints,
flows, error codes, security rules, and how to protect a new route. Everything here is
derived from `server/auth/`, `server/devices/`, `server/handler/auth/`,
`server/handler/devices/`, and `server/router/`.

Supported sign-in methods: **email + password** and **Google** (OIDC ID token). A user
can have one of each, stored as entries in `users.auth_methods`.

## Token model

A session is backed by two credentials:

| Credential | Form | Stored as | Lifetime |
| --- | --- | --- | --- |
| Access token | HS256 JWT | nothing (verified statelessly) | `access_token_ttl`, default 15m |
| Refresh token | 32 random bytes, base64url, unpadded | SHA-256 hex on the session document | `refresh_token_ttl`, default 30d, sliding |

Access-token claims: `sub` (user hex ID), `email`, `device_id`, `iat`, `exp`, `jti`. The
credential flows return `{"access_token", "refresh_token", "expires_in"}` where
`expires_in` is the access lifetime in seconds. The JWT secret is
`ESPLANADE_JWT_SECRET`; the server refuses to start without it.

**Refresh rotation.** A refresh token is single-use. Each refresh stores the new hash as
the session's current `refresh_token_hash`, keeps the old one as `previous_token_hash`,
and extends `expires_at` and `purge_at`. The swap is a compare-and-set on the old hash,
so two concurrent refreshes cannot both win.

**Reuse detection.** Presenting a rotated-out token revokes the implicated
session and every other session of that user, then answers 401. There is no grace window:
clients must serialise refresh calls, because a duplicate in-flight refresh signs the
user out everywhere.

**Opaque one-time tokens** (email verification, password reset) use the same mechanics:
256 random bits, only the SHA-256 hash stored, single use. Verification lives 24h, reset
1h.

**Expiry versus purge.** `expires_at` / `revoked_at` / `used_at` are business validity,
checked explicitly on every use. `purge_at` only drives a Mongo TTL index (expire after
0s) and is set to the effective expiry or invalidation moment plus `purge_retention`
(30d). Never use `purge_at` in an authorization check.

## Design rules

- Reuse of a rotated-out refresh token revokes every session of the user (see above).
- A successful password reset revokes all of the user's sessions.
- Email verification is an email/password concept: Google's `email_verified` claim is never gated on, a linked Google method counts as verified, and a Google sign-in never auto-links to an existing email account.
- Verification token `attempts_left` is reserved for a future code-entry endpoint and is never decremented.
- Login equalises timing for unknown accounts with a dummy argon2id verification.

## Endpoints

All paths are under `/api/v1/auth`. Bodies are JSON.

**Open** (no token):

| Route | Body / query | Success |
| --- | --- | --- |
| `POST /register` | `email`, `password`, `device_identifier` | 201 token pair |
| `POST /login` | `email`, `password`, `device_identifier` | 200 token pair |
| `POST /refresh` | `refresh_token` | 200 token pair |
| `GET /verify-email` | query `token` | 200 `{"status":"verified"}` |
| `POST /google` | `id_token`, `device_identifier` | 200 token pair |
| `POST /password/forgot` | `email` | 200 generic message |
| `POST /password/reset` | `token`, `new_password` | 200 `{"status":"password_reset"}` |

**Bearer token required** (`RequireAuth`):

| Route | Body | Success |
| --- | --- | --- |
| `POST /logout` | optional `refresh_token` | 204 |
| `POST /logout-all` | none | 204 |
| `GET /me` | none | 200 profile |
| `GET /identities` | none | 200 `{"identities":["email","google"]}` |
| `DELETE /providers/{provider}` | `provider` is `email` or `google` | 204 |
| `POST /link/google` | `id_token` | 200 `{"status":"linked"}` |

**Optional bearer** (`OptionalAuth`):

| Route | Body | Success |
| --- | --- | --- |
| `POST /resend-verification` | `email` (needed only when unauthenticated) | 200 generic message |

Profile: `id`, `email`, `display_name`, `avatar_url`, `email_verified`, `created_at`.
Health probes (`/healthz`, `/readyz`) are unauthenticated and outside this prefix.

## Device management

All device paths are under `/api/v1/devices`, require a bearer access token through
`RequireAuth`, and only operate on the authenticated user's devices. Bodies are JSON.

| Route | Body / query | Success |
| --- | --- | --- |
| `POST /api/v1/devices` | required `identifier`, `name`, `platform`; optional `model`, `os_version`, `app_version`, `capabilities`, `public_key` | 201 device |
| `GET /api/v1/devices` | optional `after` hex ObjectID cursor and `limit` (default 50, capped at 100) | 200 `{"items":[...],"next_cursor":"..."}`; cursor omitted when no more results |
| `GET /api/v1/devices/{id}` | none | 200 device |
| `PATCH /api/v1/devices/{id}` | any of `name`, `platform`, `model`, `os_version`, `app_version`, `capabilities`, `public_key` | 200 updated device |
| `DELETE /api/v1/devices/{id}` | none | 204, soft delete |

A device response contains `id`, `user_id`, `identifier`, `name`, `platform`, optional
`model`, `os_version`, `app_version`, `capabilities`, `public_key`, `created_at`, and
`updated_at`. IDs are hex ObjectID strings and timestamps are RFC3339. Optional fields
are omitted when empty.

Registration validates all metadata and resurrects a soft-deleted device with the same
`(user_id, identifier)` instead of inserting a duplicate, preserving its stable ID. An
active duplicate returns `device_conflict`. `identifier` and `user_id` are immutable.
Public keys are standard base64 encodings of exactly 32 bytes and are set-once; an
attempt to replace one returns `public_key_set`.

PATCH leaves omitted fields unchanged. JSON `null` is also treated as omitted rather
than clearing a field. Model and version fields can be cleared with an empty string,
and capabilities with an empty array. Listing uses ascending `_id` order and fetches
one extra item to determine `next_cursor`; it never uses skip-based pagination. Malformed
cursors return `invalid_cursor`; malformed or non-positive limits return `invalid_limit`.

Device handlers return `{"error","code"}`. Mapping lives in
`handler/devices/errors.go`:

| code | Status | Cause |
| --- | --- | --- |
| `invalid_request` | 400 | malformed JSON body |
| `invalid_identifier` | 400 | device identifier failed validation |
| `invalid_device` | 400 | name, platform, metadata, capabilities, or public key failed validation |
| `invalid_cursor` | 400 | `after` is not a hex ObjectID |
| `invalid_limit` | 400 | `limit` is malformed or less than 1 |
| `invalid_token` | 401 | bearer token missing, invalid, or has an invalid user ID |
| `device_not_found` | 404 | missing, deleted, malformed, or another user's device ID |
| `device_conflict` | 409 | an active device already uses the identifier |
| `public_key_set` | 409 | device public key is already set |
| `rate_limited` | 429 | per-IP limit exceeded |
| `internal_error` | 500 | anything unmapped; no internal text is returned |

## Flows

**Register.** Normalise the email (trim, lowercase, bare address only, max 254), check
the password (8–128 bytes) and the device identifier (non-empty, max 256), reject an
existing account with 409 (registration is deliberately not enumeration-safe), hash with
argon2id, create the user with an unverified email method and a pending verification
token in one write, send the verification email in the background, then issue a session.

**Login.** Unknown account, no email method, and wrong password all return the same
`invalid_credentials` (with a dummy hash verification to equalise timing). A correct
password on an unverified address returns 403 `email_not_verified` and no session.

**Session issuance.** Resolve the caller's device with `FindDevice(userID, identifier)`,
store a session (user, device, refresh hash, user agent truncated to 512, timestamps),
and sign an access token carrying the device ID. See *Device onboarding gap* below.

**Refresh.** Look up by refresh hash; revoked or expired sessions answer 401; a missing
user revokes the session with reason `user_inactive`; otherwise rotate (compare-and-set)
and issue a pair. A hash that matches no current session is checked against
`previous_token_hash` for reuse detection.

**Logout.** Idempotent, always 204. With a refresh token that belongs to the caller, that
session is deleted; otherwise every session for the caller's `(user, device)` is deleted.

**Logout all.** Marks every unrevoked session revoked (`logout_all`) and pulls `purge_at`
in to now + retention.

**Email verification.** `GET /verify-email?token=` finds the user by token hash, checks
expiry, then atomically marks the email method verified and removes the token. A consumed
token is indistinguishable from garbage. `resend-verification` mints a fresh token
(replacing the old one wholesale): authenticated callers resend to themselves (an
already-verified or Google-linked account gets 400 `email_already_verified`);
unauthenticated callers always get the generic 200 unless the address is malformed.

**Forgot / reset password.** Forgot answers the same generic 200 whether or not the
account (with an email method) exists; malformed emails get 400. It invalidates the
user's outstanding reset tokens, stores a new one (1h), and emails a link. Reset
validates the new password, finds the token by hash, checks unused and unexpired, marks
it used with a compare-and-set (double submit wins once), sets the new hash, and revokes
all sessions.

**Google sign-in.** Verify the ID token (signature, issuer, audience via OIDC discovery,
fetched lazily on first use). Identity is the `sub` claim. Known subject: sign in.
Unknown subject whose email already belongs to an account: 409 `link_required` (no
auto-link). Otherwise create a user with a Google method (display name from the `name`
claim, avatar from `picture`) and sign in; a unique-index race re-resolves once.

**Link Google.** Authenticated. Same subject already linked: no-op 200. Different
subject on this user, or the subject belongs to another user: 409
`google_already_linked`. The Google-reported email may differ from the account email and
is kept on the method.

**Unlink provider.** Unknown provider name: 400. Provider not linked: 404 (even for a
single-method account). Removing the only method: 409 `last_auth_method`. Unlinking
`email` also invalidates outstanding reset tokens. Sessions are not revoked.

## Error codes

Handlers return `{"error", "code"}`. Mapping lives in `handler/auth/errors.go`:

| code | Status | Cause |
| --- | --- | --- |
| `invalid_request` | 400 | malformed JSON body, or missing email on unauthenticated resend |
| `invalid_email` | 400 | email failed normalisation |
| `weak_password` | 400 | password outside 8–128 bytes |
| `invalid_device_identifier` | 400 | empty or over 256 characters |
| `unsupported_provider` | 400 | provider name not `email` / `google` |
| `email_already_verified` | 400 | resend on a verified or Google-linked account |
| `invalid_token` | 400 | verify-email or password-reset token invalid or expired |
| `invalid_token` | 401 | bad/missing bearer token, or invalid/expired/reused refresh token |
| `invalid_credentials` | 401 | wrong login credentials |
| `invalid_google_token` | 401 | Google ID token failed verification |
| `email_not_verified` | 403 | login or gated route before verification |
| `not_found` | 404 | unknown user, missing record, malformed ID |
| `provider_not_found` | 404 | provider not linked |
| `user_exists` | 409 | registering an existing email |
| `link_required` | 409 | Google email matches an existing account |
| `google_already_linked` | 409 | Google account already linked |
| `last_auth_method` | 409 | would remove the only sign-in method |
| `rate_limited` | 429 | per-IP limit exceeded |
| `internal_error` | 500 | anything unmapped; no internal text is returned |

## Device onboarding gap

Sessions require a registered device, and `newSession` only looks one up
(`devices.Store.FindDevice`). The authenticated `POST /api/v1/devices` endpoint lets an
existing session register additional devices, but it cannot bootstrap the first device:
register, login, and Google sign-in still return 404 `not_found` for accounts with no
device (and `Register` will already have created the user). Fixing this requires a
separate initial-onboarding flow, not making `FindDevice` create records.

## Security properties

- Passwords: argon2id (m=19456 KiB, t=2, p=1, 16-byte salt, 32-byte key); verification
  reads parameters from the stored hash, so retuning does not invalidate old hashes.
- Tokens: only hashes persisted; raw values leave the server once.
- Failures are non-specific: `auth.ErrInvalidCredentials` covers every access-token
  failure (expired, malformed, tampered, wrong algorithm) and bad credentials.
- Forgot-password and unauthenticated resend never reveal whether an account exists; the
  rate limiter runs before the handler so a throttle cannot leak it either.
- Verification and reset emails are sent on a context detached from the request; send
  failures are logged without the token or address and never fail the request.
- Verification and reset emails require TLS to the SMTP server; the log-only sender is
  development-only because it prints one-time tokens.

## Protecting a route

In `router.registerAuthRoutes`, routes are grouped by the middleware they share via
`handleAll(mux, middleware, routes...)`.

- `authmw.RequireAuth(verifier)` — rejects missing or invalid bearer tokens (401
  `invalid_token`) and puts the user and device IDs in the request context.
- `authmw.OptionalAuth(verifier)` — passes through when no `Authorization` header is
  present, but a present, invalid token is still rejected (fail closed).
- `authmw.RequireVerifiedEmail(users)` — stack it on `RequireAuth`; answers 403
  `email_not_verified` unless the user has a verified email method or a linked Google
  method. `UserRepository` satisfies `UserFetcher`. Not wired to any route yet.

Read the caller with `authmw.UserIDFrom(ctx)` and `authmw.DeviceIDFrom(ctx)`; handlers
that need the user should use the `requireUserID` helper, which writes the 401.

## Deferred

Per-account login throttling; a shared rate-limit store for multi-instance deployments;
a verification code-entry endpoint; initial device onboarding, pairing, trust, and
presence tracking; a password-change notification email.
