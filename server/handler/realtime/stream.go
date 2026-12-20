package realtime

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	realtimecore "github.com/cheng-alvin/esplanade/server/realtime"
)

const (
	defaultHeartbeatInterval = 30 * time.Second
	streamWriteTimeout       = time.Minute
)

// Subscriber is the broker surface used by the stream handler.
type Subscriber interface {
	Subscribe(userID, topic, deviceID string) (*realtimecore.Subscription, error)
}

// Stream serves an SSE stream of the events published to the topic the
// TopicFunc derives from the request; modules bind it to their own
// "GET .../events" route. Native browser EventSource cannot set an
// Authorization header, so browsers must use fetch-based streaming; credentials
// in query parameters are deliberately unsupported.
func Stream(
	subscriber Subscriber,
	heartbeatInterval time.Duration,
	topic TopicFunc,
) http.HandlerFunc {
	if heartbeatInterval <= 0 {
		heartbeatInterval = defaultHeartbeatInterval
	}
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

		subscription, err := subscriber.Subscribe(userID, name, deviceID)
		if err != nil {
			writeError(w, err)
			return
		}
		defer subscription.Close()

		controller := http.NewResponseController(w)
		if err := controller.SetWriteDeadline(
			time.Now().Add(streamWriteTimeout),
		); err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		if err := controller.Flush(); err != nil {
			return
		}

		heartbeat := time.NewTicker(heartbeatInterval)
		defer heartbeat.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-subscription.Done():
				return
			case <-heartbeat.C:
				if err := writeAndFlush(
					w,
					controller,
					[]byte(": heartbeat\n\n"),
				); err != nil {
					return
				}
			case event := <-subscription.Events():
				if err := writeEvent(w, controller, event); err != nil {
					return
				}
			}
		}
	}
}

func writeEvent(
	w http.ResponseWriter,
	controller *http.ResponseController,
	event realtimecore.Event,
) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("encoding realtime event: %w", err)
	}
	message := []byte("id: " + event.ID + "\ndata: " + string(payload) + "\n\n")
	return writeAndFlush(w, controller, message)
}

func writeAndFlush(
	w http.ResponseWriter,
	controller *http.ResponseController,
	message []byte,
) error {
	if err := controller.SetWriteDeadline(
		time.Now().Add(streamWriteTimeout),
	); err != nil {
		return err
	}
	if _, err := w.Write(message); err != nil {
		return err
	}
	return controller.Flush()
}
