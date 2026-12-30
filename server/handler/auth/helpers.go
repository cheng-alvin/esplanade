package auth

import (
	"net/http"

	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// writeAuthResult answers a credential flow. A full session returns the token
// pair with the flow's success status; an onboarding outcome is a successful
// 202 with the onboarding token for POST /api/v1/devices instead of a session.
func writeAuthResult(
	w http.ResponseWriter,
	status int,
	result *service.AuthResult,
	err error,
) {
	if err != nil {
		writeError(w, err)
		return
	}
	if result == nil {
		respond.ErrorCode(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"internal server error",
		)
		return
	}
	if result.Onboarding != nil {
		respond.JSON(w, http.StatusAccepted, map[string]any{
			"status":           "onboarding_required",
			"onboarding_token": result.Onboarding.Token,
			"expires_in":       result.Onboarding.ExpiresIn,
		})
		return
	}
	if result.TokenPair == nil {
		respond.ErrorCode(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"internal server error",
		)
		return
	}
	respond.JSON(w, status, result.TokenPair)
}

// writeTokenPair answers a session-returning flow such as refresh.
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
