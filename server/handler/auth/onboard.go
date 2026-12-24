package auth

import (
	"errors"
	"net/http"

	"github.com/cheng-alvin/esplanade/server/auth/service"
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/handler"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// Onboard handles POST /api/v1/auth/onboard. It redeems the onboarding token
// minted by a credential flow, registers the device it was bound to, and
// issues the session pair. The device identifier comes from the token, not
// the request body.
func Onboard(svc *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in onboardRequest
		if !handler.Decode(w, r, &in) {
			return
		}

		pair, err := svc.OnboardDevice(
			r.Context(),
			in.OnboardingToken,
			devicedomain.CreateInput{
				Name:         in.Name,
				Platform:     in.Platform,
				Model:        in.Model,
				OSVersion:    in.OSVersion,
				AppVersion:   in.AppVersion,
				Capabilities: in.Capabilities,
				PublicKey:    in.PublicKey,
			},
			userAgent(r),
		)
		if err != nil {
			if errors.Is(err, service.ErrTokenInvalid) {
				respond.ErrorCode(
					w,
					http.StatusBadRequest,
					"invalid_token",
					"invalid or expired onboarding token",
				)
				return
			}
			writeError(w, err)
			return
		}
		respond.JSON(w, http.StatusCreated, pair)
	}
}
