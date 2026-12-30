package auth

import (
	"net/http"

	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/handler"
)

// Login handles POST /api/v1/auth/login.
func Login(svc *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in loginRequest
		if !handler.Decode(w, r, &in) {
			return
		}

		pair, err := svc.Login(
			r.Context(),
			in.Email,
			in.Password,
			in.DeviceIdentifier,
			handler.UserAgent(r),
		)
		writeTokenPair(w, http.StatusOK, pair, err)
	}
}
