package devices

import (
	"net/http"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// Get handles GET /api/v1/devices/{id}.
func Get(store *devicedomain.Store) http.HandlerFunc {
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

		device, err := store.GetByID(r.Context(), userID, deviceID)
		if err != nil {
			writeError(w, err)
			return
		}
		respond.JSON(w, http.StatusOK, newDeviceResponse(device))
	}
}
