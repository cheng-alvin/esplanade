package realtime

import (
	"encoding/json"
	"net/http"

	realtimecore "github.com/cheng-alvin/esplanade/server/realtime"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// EventPublisher is the publication surface used by the publish handler.
type EventPublisher interface {
	Publish(
		userID, topic, excludeDeviceID, eventType string,
		payload json.RawMessage,
	) (realtimecore.Event, error)
}

// Publish accepts an event for the topic the TopicFunc derives from the
// request and delegates delivery to the publisher, which coordinates the
// broker fan-out and any wake-up dispatch; modules bind it to their own
// "POST .../events" route.
func Publish(publisher EventPublisher, topic TopicFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := requireUserID(w, r)
		if !ok {
			return
		}
		deviceID, ok := requireDeviceID(w, r)
		if !ok {
			return
		}
		name, ok := topic(w, r)
		if !ok {
			return
		}

		var in publishRequest
		if !decode(w, r, &in) {
			return
		}
		event, err := publisher.Publish(
			userID,
			name,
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
