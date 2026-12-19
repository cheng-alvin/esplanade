package devices

import (
	"net/http"

	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/handler/common"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// Create handles POST /api/v1/devices.
func Create(store *devicedomain.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := requireUserObjectID(w, r)
		if !ok {
			return
		}
		var in createRequest
		if !common.Decode(w, r, &in) {
			return
		}

		device, err := store.Create(r.Context(), userID, devicedomain.CreateInput{
			Identifier:   in.Identifier,
			Name:         in.Name,
			Platform:     in.Platform,
			Model:        in.Model,
			OSVersion:    in.OSVersion,
			AppVersion:   in.AppVersion,
			Capabilities: in.Capabilities,
			PublicKey:    in.PublicKey,
		})
		if err != nil {
			writeError(w, err)
			return
		}
		respond.JSON(w, http.StatusCreated, newDeviceResponse(device))
	}
}
