package realtime

import (
	"encoding/json"
	"net/http"

	realtimecore "github.com/cheng-alvin/esplanade/server/realtime"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// Publisher is the broker surface used by the publish handler.
type Publisher interface {
	PublishForUser(
		userID, excludeDeviceID, eventType string,
		payload json.RawMessage,
	) (realtimecore.Event, error)
}

// Publish handles POST /api/v1/events.
func Publish(publisher Publisher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := requireUserID(w, r)
		if !ok {
			return
		}
		deviceID, ok := requireDeviceID(w, r)
		if !ok {
			return
		}

		var in publishRequest
		if !decode(w, r, &in) {
			return
		}
		event, err := publisher.PublishForUser(
			userID,
			deviceID,
			in.Type,
			in.Payload,
		)
		if err != nil {
			writeError(w, err)
			return
		}
		respond.JSON(w, http.StatusAccepted, event)
	}
}
