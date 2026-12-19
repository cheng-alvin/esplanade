package auth

import (
	"net/http"

	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/handler/common"
)

// Refresh handles POST /api/v1/auth/refresh: rotates the refresh token and
// returns a fresh pair (reuse detection revokes the user's sessions).
func Refresh(svc *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in refreshRequest
		if !common.Decode(w, r, &in) {
			return
		}

		pair, err := svc.Refresh(r.Context(), in.RefreshToken)
		writeTokenPair(w, http.StatusOK, pair, err)
	}
}
