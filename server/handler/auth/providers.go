package auth

import (
	"net/http"

	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/handler/common"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// Identities handles GET /api/v1/auth/identities.
func Identities(svc *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO implement group middleware membership
		userID, ok := common.RequireUserID(w, r)
		if !ok {
			return
		}

		identities, err := svc.Identities(r.Context(), userID)
		if err != nil {
			writeError(w, err)
			return
		}
		respond.JSON(
			w,
			http.StatusOK,
			map[string]any{"identities": identities},
		)
	}
}

// UnlinkProvider handles DELETE /api/v1/auth/providers/{provider}.
func UnlinkProvider(svc *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO implement group middleware membership
		userID, ok := common.RequireUserID(w, r)
		if !ok {
			return
		}

		provider := r.PathValue("provider")
		if err := svc.UnlinkProvider(
			r.Context(),
			userID,
			provider,
		); err != nil {
			writeError(w, err)
			return
		}
		respond.JSON(w, http.StatusNoContent, nil)
	}
}
