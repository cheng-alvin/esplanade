package auth

import (
	"net/http"

	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/handler/common"
	"github.com/cheng-alvin/esplanade/server/respond"
)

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
