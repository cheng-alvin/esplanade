# Adding Endpoints

How an HTTP endpoint is assembled in this server, using the auth endpoints as the
reference implementation. For persistence, see [DATA_ACCESS.md](./DATA_ACCESS.md); for
protecting a route, see [AUTHENTICATION.md](./AUTHENTICATION.md).

## Anatomy

An endpoint touches up to five places:

1. **Service method** — flow logic (for auth: `auth/service/<feature>.go`).
2. **Handler** — `handler/<domain>/<feature>.go`, a constructor returning
   `http.HandlerFunc`.
3. **DTO** — the request struct in `handler/<domain>/dto.go` (unexported, JSON tags).
4. **Error mapping** — new sentinels added to `errorMappings` in
   `handler/<domain>/errors.go`.
5. **Route** — registered in `router/router.go`.

## Handlers

```go
// Login handles POST /api/v1/auth/login.
func Login(svc *service.AuthService) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var in loginRequest
        if !decode(w, r, &in) {
            return
        }
        pair, err := svc.Login(r.Context(), in.Email, in.Password,
            in.DeviceIdentifier, userAgent(r))
        writeTokenPair(w, http.StatusOK, pair, err)
    }
}
```

Conventions the existing handlers follow:

- The dependency arrives through the constructor; handlers are not methods on a global.
- `decode(w, r, &in)` parses the JSON body and writes a 400 `invalid_request` on failure.
- `requireUserID(w, r)` returns the authenticated user ID or writes a 401 (use it on
  routes behind `RequireAuth`/`OptionalAuth` that need a user).
- Path parameters: `r.PathValue("provider")`. Query parameters: `r.URL.Query().Get(...)`.
- Errors go through `writeError(w, err)`, which walks `errorMappings` with `errors.Is`
  and falls back to a generic 500. Do not compare error strings, and do not write
  internal error text into a response.
- Success uses `respond.JSON(w, status, v)`; a no-content success is
  `respond.JSON(w, http.StatusNoContent, nil)`.
- Responses are explicit maps or service structs with JSON tags (`TokenPair`, `Profile`),
  never raw documents.
- Handlers that intentionally respond differently from the generic table (for example,
  reset/verify answer 400 for an invalid token instead of 401) check the sentinel first
  and call `respond.ErrorCode` directly.

Add a sentinel mapping like:

```go
{
    err:     service.ErrProviderNotFound,
    status:  http.StatusNotFound,
    code:    "provider_not_found",
    message: "provider not linked",
},
```

Mappings are matched in order; the first `errors.Is` match wins.

## Routes

`router.New(mongoClient, auth, battery, push)` registers the health probes and, when
`auth.Service` is non-nil, calls `registerAuthRoutes`. Non-nil battery broker and
publisher dependencies similarly enable the battery event routes; REALTIME.md
describes how a module binds its own event endpoints to the shared publisher and
broker. A non-nil push notifier enables the push registration routes. Routes are
listed as `route{pattern, handler}` values and mounted in groups sharing one
middleware:

```go
handleAll(mux, authmw.RequireAuth(auth.Verifier),
    route{"GET " + authBase + "/me", authh.Me(svc)},
)
```

- Patterns use Go `ServeMux` syntax: `"GET /path"`, `"GET /path/{id}"`,
  `"GET /path/{rest...}"`. Always include the method.
- Path prefixes are constants (`authBase = "/api/v1/auth"`); keep the `/api/v1/` prefix.
- Choose the group by auth need: no middleware (`nil`), `RequireAuth`, or
  `OptionalAuth`. Global middleware (request ID, logging, recovery, CORS, rate limit)
  applies automatically; never add it per route.

### A new resource domain

1. Create `handler/<domain>/` with `dto.go`, `errors.go` (its own `errorMappings` and
   `writeError`), `helpers.go`, and a file per feature.
2. Add the domain's dependencies to the router: a new deps struct (like `AuthDeps`) or
   a new `New` parameter, with a nil check that skips registration when absent, and a
   `register<Domain>Routes` function.
3. Construct the dependency in `main.go` and pass it through `router.New`.
4. If it persists data, add the repository per DATA_ACCESS.md and register its indexes in
   `ensureIndexes`.

## Checklist

- Handler decodes, calls the service, maps errors; no business logic in the handler.
- New sentinels live in the package that owns the behaviour and appear in the error
  table.
- Route is in the right middleware group and uses an explicit method.
- Docs updated: the endpoint table and error codes in AUTHENTICATION.md (or the new
  domain's doc).
- No tests exist in this repo yet; don't run build or lint commands unless asked.
