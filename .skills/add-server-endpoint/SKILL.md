---
name: add-server-endpoint
description: >
  Add or change an HTTP endpoint in the Esplanade Go backend (server/): a new
  route, handler, request DTO, or error response. Use whenever the user wants to
  expose something over the API, wire up a route, add a REST endpoint, return a
  new error code, or says things like "the client needs to fetch X", "add a
  GET /something", "let devices call Y", even if they never say "endpoint" or
  "route". Covers the handler, service call, error mapping, and router
  registration. Pair with mongodb-data-access when the endpoint stores or reads
  data, and with add-auth-method when it is a new sign-in method.
---

# Add Server Endpoint

Endpoints in `server/` are layered `handler → service → repository`. Keeping that
split is what lets every error map to one stable `code` the clients can switch on, so
follow the existing shape rather than writing handlers that talk to Mongo directly.
Read `server/docs/ADDING_ENDPOINTS.md` for the long form and
`server/docs/AUTHENTICATION.md` for the route table you will extend.

## 1. Decide the shape

- Resource and verb; path under `/api/v1/` (e.g. `/api/v1/auth/me`).
- Auth need: none, `RequireAuth`, or `OptionalAuth` (`auth/middleware`).
- Does it need new logic (service method) or persistence (see mongodb-data-access)?
- Which failures can occur, and which already have a sentinel in
  `handler/<domain>/errors.go`.

## 2. Service method

Put flow logic in the service (for auth: `auth/service/<feature>.go`, a method on
`*AuthService`). Take `ctx` plus plain values, return domain results or sentinel
errors owned by the package that defines the behaviour (`service.ErrX`,
`esmongo.ErrNotFound`). Never return driver errors' text to callers.

## 3. Handler

Create `handler/<domain>/<feature>.go`. A handler is a constructor that closes over the
dependency:

```go
// Me handles GET /api/v1/auth/me.
func Me(svc *service.AuthService) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        userID, ok := common.RequireUserID(w, r)
        if !ok {
            return
        }
        profile, err := svc.Me(r.Context(), userID)
        if err != nil {
            writeError(w, err)
            return
        }
        respond.JSON(w, http.StatusOK, profile)
    }
}
```

- Request body: add an unexported struct with `json` tags to `dto.go`, then
  `if !common.Decode(w, r, &in) { return }` (writes the 400 for you). Shared handler
  helpers (`common.Decode`, `common.RequireUserID`) live in `handler/common`.
- Path value: `r.PathValue("name")`; query: `r.URL.Query().Get("x")`.
- Errors: `writeError(w, err)` walks the `errorMappings` table (first `errors.Is`
  match wins, otherwise a generic 500 with no internal text). Add an entry for each
  new sentinel with its status, stable snake_case `code`, and message. A handler that
  must answer differently from the table checks the sentinel first and calls
  `respond.ErrorCode` itself.
- Success: `respond.JSON(w, status, v)`; no body: `respond.JSON(w, 204, nil)`.
  Return explicit structs or maps with JSON tags, never raw Mongo documents.
- Use `respond.JSON` / `Error` / `ErrorCode` for every response; never write JSON by
  hand.

For a brand-new domain, create `handler/<domain>/` with its own `dto.go`, `errors.go`,
and — when it needs helpers beyond `handler/common` — a `helpers.go`, mirroring
`handler/auth/`.

## 4. Register the route

In `server/router/router.go`, add a `route{pattern, handler}` to the right
`handleAll(mux, middleware, ...)` group inside `registerAuthRoutes` (or a new
`register<Domain>Routes` called from `New`, guarded by a nil check on its deps
like `auth.Service != nil`):

```go
route{"GET " + authBase + "/me", authh.Me(svc)},
```

Patterns follow Go 1.22+ `ServeMux` syntax: always include the method; `{id}` for a
path parameter. Global middleware (request ID, logging, recovery, CORS, rate limit)
already applies; don't add it per route.

## 5. Wiring a new dependency

If the handler needs something new, construct it in `main.go`, put it on the
router's deps struct (or add a parameter to `router.New`), and close over it in the
handler constructor. No package-level globals.

## 6. Keep the docs true

Update the endpoint and error-code tables in `server/docs/AUTHENTICATION.md` (or the
new domain's doc) in the same change.

## Don't

- Don't modify `middleware/` or `respond/` for a normal endpoint.
- Don't put business logic in a handler or build Mongo filters there.
- Don't run `go vet`/`go build`/tests unless the user asks (AGENTS.md); if they do,
  `make vet` from `server/`.
