// Package publisher coordinates event publication across the server's
// independent delivery mechanisms: the realtime broker's in-memory SSE
// fan-out and metadata-only native push wake-ups. It is the single entry
// point for server-side event publishers; the delivery mechanisms stay
// unaware of each other.
package publisher

import (
	"context"
	"encoding/json"
	"time"

	"github.com/cheng-alvin/esplanade/server/push"
	"github.com/cheng-alvin/esplanade/server/realtime"
	"go.uber.org/zap"
)

const wakeDispatchTimeout = 10 * time.Second

// Streams is the realtime-broker surface: where events fan out over SSE and
// where live subscriptions are observed.
type Streams interface {
	Publish(
		userID, topic, excludeDeviceID, eventType string,
		payload json.RawMessage,
	) (realtime.Event, error)
	ConnectedDevices(userID, topic string) []string
}

// WakeNotifier is the push surface: metadata-only wake-ups to a user's
// registered native devices.
type WakeNotifier interface {
	Notify(
		ctx context.Context,
		userID string,
		wake push.Wake,
		excludeDeviceIDs []string,
	) error
}

// Publisher fans each accepted event out through the independent delivery
// mechanisms: synchronously to the streams' SSE subscriptions, and
// asynchronously, best-effort, as push wake-ups.
type Publisher struct {
	streams Streams
	wakes   WakeNotifier
	logger  *zap.Logger
}

// New constructs a publisher. A nil wakes disables wake-up dispatch; a nil
// logger suppresses wake-up failure warnings.
func New(streams Streams, wakes WakeNotifier, logger *zap.Logger) *Publisher {
	return &Publisher{streams: streams, wakes: wakes, logger: logger}
}

// Publish fans the event out through the streams and returns the minted
// envelope. On success it dispatches push wake-ups in the background; the
// caller never waits for them.
func (p *Publisher) Publish(
	userID, topic, excludeDeviceID, eventType string,
	payload json.RawMessage,
) (realtime.Event, error) {
	event, err := p.streams.Publish(
		userID, topic, excludeDeviceID, eventType, payload,
	)
	if err != nil {
		return realtime.Event{}, err
	}
	if p.wakes != nil {
		go p.dispatchWake(userID, topic, excludeDeviceID, event)
	}
	return event, nil
}

func (p *Publisher) dispatchWake(
	userID, topic, publisherDeviceID string,
	event realtime.Event,
) {
	// The request context ends with the 202; bound an independent dispatch instead.
	ctx, cancel := context.WithTimeout(context.Background(), wakeDispatchTimeout)
	defer cancel()

	excluded := append(p.streams.ConnectedDevices(userID, topic), publisherDeviceID)
	wake := push.Wake{EventID: event.ID, EventType: event.Type}
	err := p.wakes.Notify(ctx, userID, wake, excluded)
	if err != nil && p.logger != nil {
		p.logger.Warn("push wake-up delivery failed",
			zap.String("event_id", event.ID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
	}
}
