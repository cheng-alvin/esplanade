package auth

import (
	"errors"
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
// writeError, successful pairs are written with the given status. When the
// credentials are valid but no device exists for the identifier, it writes
// 409 device_onboarding_required with the token for POST /api/v1/auth/onboard.
func writeTokenPair(
	w http.ResponseWriter,
	status int,
	pair *service.TokenPair,
	err error,
) {
	if err != nil {
		var required *service.OnboardingRequired
		if errors.As(err, &required) {
			respond.JSON(w, http.StatusConflict, map[string]any{
				"error":            "device onboarding required",
				"code":             "device_onboarding_required",
				"onboarding_token": required.Token,
				"expires_in":       required.ExpiresIn,
			})
			return
		}
		writeError(w, err)
		return
	}
	respond.JSON(w, status, pair)
}
