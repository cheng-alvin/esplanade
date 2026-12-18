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
		afterID, limit, err := pagination(r)
		if err != nil {
			writeError(w, err)
			return
		}

		found, err := store.ListByUser(
			r.Context(),
			userID,
			afterID,
			int64(limit+1),
		)
		if err != nil {
			writeError(w, err)
			return
		}
		hasMore := len(found) > limit
		if hasMore {
			found = found[:limit]
		}
		items := make([]deviceResponse, 0, len(found))
		for i := range found {
			items = append(items, newDeviceResponse(&found[i]))
		}
		response := listResponse{Items: items}
		if hasMore {
			response.NextCursor = found[len(found)-1].ID().Hex()
		}
		respond.JSON(w, http.StatusOK, response)
	}
}
