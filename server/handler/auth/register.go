package auth

import (
	"net/http"

	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/handler"
)

// Register handles POST /api/v1/auth/register.
func Register(svc *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in registerRequest
		if !handler.Decode(w, r, &in) {
			return
		}

		result, err := svc.Register(
			r.Context(),
			in.Email,
			in.Password,
			in.DeviceIdentifier,
			handler.UserAgent(r),
		)
		writeAuthResult(w, http.StatusCreated, result, err)
	}
}
