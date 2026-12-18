package devices

import (
	"net/http"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// Delete handles DELETE /api/v1/devices/{id}.
func Delete(store *devicedomain.Store) http.HandlerFunc {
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

		if err := store.SoftDelete(r.Context(), userID, deviceID); err != nil {
			writeError(w, err)
			return
		}
		respond.JSON(w, http.StatusNoContent, nil)
	}
}
