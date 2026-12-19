package devices

import (
	"net/http"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/handler/common"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// Update handles PATCH /api/v1/devices/{id}.
func Update(store *devicedomain.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := requireUserObjectID(w, r)
		if !ok {
			return
		}
		deviceID, err := esmongo.ParseObjectID(r.PathValue("id"))
		if err != nil {
			writeError(w, err)
			return
		}
		var in updateRequest
		if !common.Decode(w, r, &in) {
			return
		}

		device, err := store.Update(r.Context(), userID, deviceID, devicedomain.Changes{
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
		respond.JSON(w, http.StatusOK, newDeviceResponse(device))
	}
}
