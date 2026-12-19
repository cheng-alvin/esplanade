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
	PublishForUser(
		userID, excludeDeviceID, eventType string,
		payload json.RawMessage,
	) (realtimecore.Event, error)
	ConnectedDevices(userID string) []string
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

// Publish handles POST /api/v1/events.
func Publish(
	publisher Publisher,
	notifier Notifier,
	logger *zap.Logger,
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
		if notifier != nil {
			go dispatchPush(publisher, notifier, logger, userID, deviceID, event)
		}
		respond.JSON(w, http.StatusAccepted, event)
	}
}

func dispatchPush(
	publisher Publisher,
	notifier Notifier,
	logger *zap.Logger,
	userID, publisherDeviceID string,
	event realtimecore.Event,
) {
	// The request context ends with the 202; bound an independent dispatch instead.
	ctx, cancel := context.WithTimeout(context.Background(), pushDispatchTimeout)
	defer cancel()

	excluded := append(publisher.ConnectedDevices(userID), publisherDeviceID)
	wake := pushcore.Wake{EventID: event.ID, EventType: event.Type}
	if err := notifier.Notify(ctx, userID, wake, excluded); err != nil && logger != nil {
		logger.Warn("push wake-up delivery failed",
			zap.String("event_id", event.ID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
	}
}
