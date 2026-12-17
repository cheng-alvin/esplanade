package auth

import (
	"encoding/json"
	"net/http"

	authmw "github.com/cheng-alvin/esplanade/server/auth/middleware"
	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// decode parses a JSON request body into v, writing a 400 on failure.
// It reports whether decoding succeeded so handlers can return early.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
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

// userAgent returns the request's user agent, truncated to the length
// stored on a session.
func userAgent(r *http.Request) string {
	agent := r.UserAgent()
	if len(agent) > maxUserAgentLength {
		return agent[:maxUserAgentLength]
	}
	return agent
}

// requireUserID returns the authenticated user injected by the auth
// middleware, writing a 401 when it is absent.
func requireUserID(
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

// writeTokenPair answers a credential flow: service errors go through
// writeError, successful pairs are written with the given status.
func writeTokenPair(
	w http.ResponseWriter,
	status int,
	pair *service.TokenPair,
	err error,
) {
	if err != nil {
		writeError(w, err)
		return
	}
	respond.JSON(w, status, pair)
}
