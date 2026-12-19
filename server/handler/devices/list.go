package devices

import (
	"net/http"

	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// List handles GET /api/v1/devices.
func List(store *devicedomain.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := requireUserObjectID(w, r)
		if !ok {
			return
		}
		found, err := store.ListByUser(r.Context(), userID)
		if err != nil {
			writeError(w, err)
			return
		}
		items := make([]deviceResponse, 0, len(found))
		for i := range found {
			items = append(items, newDeviceResponse(&found[i]))
		}
		respond.JSON(w, http.StatusOK, listResponse{Items: items})
	}
}
