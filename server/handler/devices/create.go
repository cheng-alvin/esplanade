package devices

import (
	"net/http"

	authservice "github.com/cheng-alvin/esplanade/server/auth/service"
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/handler"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// Create handles POST /api/v1/devices. It redeems the onboarding token minted
// by a credential flow, creates the device, and issues the session pair.
func Create(svc *authservice.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in createRequest
		if !handler.Decode(w, r, &in) {
			return
		}

		session, err := svc.OnboardDevice(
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
			handler.UserAgent(r),
		)
		if err != nil {
			writeError(w, err)
			return
		}
		respond.JSON(w, http.StatusCreated, createResponse{
			AccessToken:  session.TokenPair.AccessToken,
			RefreshToken: session.TokenPair.RefreshToken,
			ExpiresIn:    session.TokenPair.ExpiresIn,
			Device:       newDeviceResponse(session.Device),
		})
	}
}
