---
name: add-auth-method
description: >
  Add a new sign-in or identity method to the Esplanade Go backend's auth system
  (server/auth/), such as another OAuth/OIDC provider (Apple, GitHub, Microsoft), a
  passkey, or any new entry in users.auth_methods. Use whenever the user wants "sign in
  with X", account linking/unlinking for a new provider, or changes to how users
  authenticate, even if they don't mention auth_methods. Covers the BSON variant
  type, provider verifier, service flows, handlers, routes, and the security rules
  (no auto-linking, subject-based keys) that must hold.
---

# Add an Auth Method

Authentication methods are tagged entries in `users.auth_methods`. A new method touches
the provider verifier, the BSON variant, the user document helpers, the service flows,
the handlers, and the router. The Google method is the reference implementation:
`auth/providers/google/`, `auth/repository/auth_method.go`, `auth/service/google.go`,
`handler/auth/google.go`. Read `server/docs/AUTHENTICATION.md` for the flows these must
stay consistent with.

## Security rules first (they drive the design)

- **Never auto-link by email.** An unknown provider identity whose email matches an
  existing account returns a `link_required` conflict; linking is an explicit,
  authenticated action. Otherwise anyone who controls an email at a weak provider could
  take over the account.
- **Key on a stable subject, not the email.** Emails change; the key is
  `"<method>:<subject>"` and is globally unique (partial unique index on
  `auth_methods.key`).
- **Don't gate on the provider's own "verified" claim** unless you decide to
  deliberately (Google's isn't). A linked external provider counts as a
  verified identity via `User.HasVerifiedAuthMethod`.
- **Failures are non-specific.** Token-level failures map to one sentinel and one 401
  code; infrastructure failures (network, discovery) stay unmapped so they surface as
  500, not as a bad credential.
- **Never remove the last method.** `UnlinkProvider` enforces it; keep new methods
  inside that path.

## Steps

1. **Provider package** `auth/providers/<name>/`: a `Verifier` interface plus a
   concrete implementation returning an `Identity{Subject, Email, ...}`, with a package
   sentinel `ErrTokenInvalid` for token-level failures (mirror `google.go`; do lazy
   network init with its own bounded context so a cancelled request can't poison it).
2. **BSON variant** in `auth/repository/auth_method.go`:
   - `const AuthMethodX AuthMethodType = "x"`.
   - A struct embedding `AuthMethodCommon` (`` `bson:",inline"` ``) plus specific
     fields; implement `Type()` and `Validate()` (return sentinels declared in
     `auth/errors.go`).
   - Register it in `authMethodRegistry`, add it to `singletonAuthMethod` if one per
     user, add an `XAuthMethodKey(subject)` helper, and set the key in
     `prepareAuthMethod`.
3. **User helpers** in `auth/repository/user.go`: an `XMethod()` accessor, a
   `FindByXSubject` calling `FindByAuthMethodKey`, and update `HasVerifiedAuthMethod`'s
   type switch.
4. **Service**: add the type to `knownMethodTypes` in `auth/service/providers.go` (so
   identities, unlink, and "last method" logic see it); add the verifier to
   `service.Deps`; write `auth/service/<name>.go` with `XLogin` and `LinkX` modeled on
   `google.go` (known subject → session; email collision → `ErrLinkRequired`; insert
   conflict → re-resolve once; link conflict → already-linked sentinel). New sentinels go
   in `service/errors.go`.
5. **Handler**: request DTOs in `dto.go`, handlers in `handler/auth/<name>.go`, and
   `errorMappings` entries for new sentinels (unique stable `code`s).
6. **Router**: login route in the open group; link route in the `RequireAuth` group
   (`/api/v1/auth/link/<name>`). Unlinking already works via
   `DELETE /providers/{provider}` once step 4 registers the type.
7. **Wiring**: add config (`client_id` style keys, with `yaml` + `env` tags, documented
   in `config.yaml.example` and `server/docs/CONFIGURATION.md`), construct the verifier
   in `main.go`, pass it through `service.Deps`.
8. **Docs**: update the endpoint, flow, and error-code sections of
   `server/docs/AUTHENTICATION.md`.

## Gotchas

- Sessions need a registered device; a new sign-in method inherits the onboarding
  flow for free because every credential flow routes through `newSession`, which
  mints an onboarding token when `FindDevice` misses (see
  `server/docs/AUTHENTICATION.md`, *Device onboarding*). Don't make `FindDevice`
  create records to work around it.
- Entries with an unrecognised `method` decode to `UnknownMethod` and must survive
  round-trips; never drop or rewrite them.
- `Identities` reports only known types; `UnlinkProvider` returns
  `ErrUnsupportedProvider` for unknown ones.
- Don't run build/vet/tests unless the user asks (AGENTS.md).
