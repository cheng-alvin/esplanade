package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	pushcore "github.com/cheng-alvin/esplanade/server/push"
	realtimecore "github.com/cheng-alvin/esplanade/server/realtime"
	"github.com/cheng-alvin/esplanade/server/respond"
	"go.uber.org/zap"
)

const pushDispatchTimeout = 10 * time.Second

// Publisher is the broker surface used by the publish handler.
type Publisher interface {
	Publish(
		userID, topic, excludeDeviceID, eventType string,
		payload json.RawMessage,
	) (realtimecore.Event, error)
	ConnectedDevices(userID, topic string) []string
}

// Notifier is the push surface used by the publish handler.
type Notifier interface {
	Notify(
		ctx context.Context,
		userID string,
		wake pushcore.Wake,
		excludeDeviceIDs []string,
	) error
}

// Publish accepts an event for the topic the TopicFunc derives from the
// request and fans it out to the user's other devices subscribed to that
// topic; modules bind it to their own "POST .../events" route.
func Publish(
	publisher Publisher,
	notifier Notifier,
	logger *zap.Logger,
	topic TopicFunc,
) http.HandlerFunc {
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
		if notifier != nil {
			go dispatchPush(publisher, notifier, logger, userID, name, deviceID, event)
		}
		respond.JSON(w, http.StatusAccepted, event)
	}
}

func dispatchPush(
	publisher Publisher,
	notifier Notifier,
	logger *zap.Logger,
	userID, topic, publisherDeviceID string,
	event realtimecore.Event,
) {
	// The request context ends with the 202; bound an independent dispatch instead.
	ctx, cancel := context.WithTimeout(context.Background(), pushDispatchTimeout)
	defer cancel()

	excluded := append(publisher.ConnectedDevices(userID, topic), publisherDeviceID)
	wake := pushcore.Wake{EventID: event.ID, EventType: event.Type}
	if err := notifier.Notify(ctx, userID, wake, excluded); err != nil && logger != nil {
		logger.Warn("push wake-up delivery failed",
			zap.String("event_id", event.ID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
	}
}
