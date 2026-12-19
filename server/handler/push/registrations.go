package push

import (
	"net/http"

	pushcore "github.com/cheng-alvin/esplanade/server/push"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// PutRegistration handles PUT /api/v1/push/registrations.
func PutRegistration(notifier *pushcore.Notifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, deviceID, ok := requireClaims(w, r)
		if !ok {
			return
		}
		var in registrationRequest
		if !decode(w, r, &in) {
			return
		}
		platform, err := pushcore.ParsePlatform(in.Platform)
		if err != nil {
			writeError(w, err)
			return
		}
		if err := notifier.Register(
			r.Context(),
			userID,
			deviceID,
			platform,
			in.Token,
		); err != nil {
			writeError(w, err)
			return
		}
		respond.JSON(w, http.StatusNoContent, nil)
	}
}

// DeleteRegistration handles DELETE /api/v1/push/registrations/{platform}.
func DeleteRegistration(notifier *pushcore.Notifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, deviceID, ok := requireClaims(w, r)
		if !ok {
			return
		}
		platform, err := pushcore.ParsePlatform(r.PathValue("platform"))
		if err != nil {
			writeError(w, err)
			return
		}
		if err := notifier.Unregister(r.Context(), userID, deviceID, platform); err != nil {
			writeError(w, err)
			return
		}
		respond.JSON(w, http.StatusNoContent, nil)
	}
}
