package auth

import (
	"errors"
	"net/http"

	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/handler/common"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// ForgotPassword handles POST /api/v1/auth/password/forgot.
func ForgotPassword(svc *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in forgotRequest
		if !common.Decode(w, r, &in) {
			return
		}

		if err := svc.ForgotPassword(r.Context(), in.Email); err != nil {
			switch {
			case errors.Is(err, service.ErrResetNotSent):
				// Enumeration-safe: identical response whether or not the
				// account exists.
			default:
				writeError(w, err)
				return
			}
		}
		respond.JSON(
			w,
			http.StatusOK,
			map[string]string{"message": passResetDefaultResponse},
		)
	}
}

// ResetPassword handles POST /api/v1/auth/password/reset.
func ResetPassword(svc *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in resetRequest
		if !common.Decode(w, r, &in) {
			return
		}

		err := svc.ResetPassword(
			r.Context(),
			in.Token,
			in.NewPassword,
		)
		if err != nil {
			if errors.Is(err, service.ErrTokenInvalid) {
				respond.ErrorCode(
					w,
					http.StatusBadRequest,
					"invalid_token",
					"invalid or expired token",
				)
				return
			}
			writeError(w, err)
			return
		}
		respond.JSON(
			w,
			http.StatusOK,
			map[string]string{"status": "password_reset"},
		)
	}
}
