// Package handler holds HTTP helpers shared across the handler domains:
// request-body decoding and the authenticated-user preflight.
package handler

import (
	"encoding/json"
	"net/http"

	authmw "github.com/cheng-alvin/esplanade/server/auth/middleware"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// maxUserAgentLength bounds the user agent stored on a session.
const maxUserAgentLength = 512

// UserAgent returns the request's user agent, truncated to the length
// stored on a session.
func UserAgent(r *http.Request) string {
	agent := r.UserAgent()
	if len(agent) > maxUserAgentLength {
		return agent[:maxUserAgentLength]
	}
	return agent
}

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
