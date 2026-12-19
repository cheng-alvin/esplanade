// Package common holds HTTP handler helpers shared across handler domains:
// request-body decoding and the authenticated-user preflight.
package common

import (
	"encoding/json"
	"net/http"

	authmw "github.com/cheng-alvin/esplanade/server/auth/middleware"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// Decode parses a JSON request body into v, writing a 400 on failure.
// It reports whether decoding succeeded so handlers can return early.
func Decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		respond.ErrorCode(
			w,
			http.StatusBadRequest,
			"invalid_request",
			"invalid request body",
		)
		return false
	}
	return true
}

// RequireUserID returns the authenticated user injected by the auth
// middleware, writing a 401 when it is absent.
func RequireUserID(
	w http.ResponseWriter,
	r *http.Request,
) (string, bool) {
	userID, ok := authmw.UserIDFrom(r.Context())
	if !ok {
		respond.ErrorCode(
			w,
			http.StatusUnauthorized,
			"invalid_token",
			"authentication required",
		)
		return "", false
	}
	return userID, true
}
