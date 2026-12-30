package auth

import (
	"net/http"

	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/handler"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// GoogleLogin handles POST /api/v1/auth/google.
func GoogleLogin(svc *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in googleRequest
		if !handler.Decode(w, r, &in) {
			return
		}

		result, err := svc.GoogleLogin(
			r.Context(),
			in.IDToken,
			in.DeviceIdentifier,
			handler.UserAgent(r),
		)
		writeAuthResult(w, http.StatusOK, result, err)
	}
}

// LinkGoogle handles POST /api/v1/auth/link/google.
func LinkGoogle(svc *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := handler.RequireUserID(w, r)
		if !ok {
			return
		}

		var in linkGoogleRequest
		if !handler.Decode(w, r, &in) {
			return
		}

		if err := svc.LinkGoogle(r.Context(), userID, in.IDToken); err != nil {
			writeError(w, err)
			return
		}
		respond.JSON(
			w,
			http.StatusOK,
			map[string]string{"status": "linked"},
		)
	}
}
