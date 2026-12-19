package auth

import (
	"net/http"

	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// userAgent returns the request's user agent, truncated to the length
// stored on a session.
func userAgent(r *http.Request) string {
	agent := r.UserAgent()
	if len(agent) > maxUserAgentLength {
		return agent[:maxUserAgentLength]
	}
	return agent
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
