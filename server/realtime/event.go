package realtime

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrClosed             = errors.New("realtime: broker closed")
	ErrInvalidUser        = errors.New("realtime: user id required")
	ErrInvalidTopic       = errors.New("realtime: invalid event topic")
	ErrInvalidEventType   = errors.New("realtime: invalid event type")
	ErrInvalidPayload     = errors.New("realtime: invalid event payload")
	ErrPayloadTooLarge    = errors.New("realtime: event payload too large")
	ErrTooManySubscribers = errors.New("realtime: too many subscribers")
)

// Event is the server-minted envelope delivered to subscribers. DeviceID
// identifies the publisher. Payload is opaque JSON; realtime does not interpret it.
type Event struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	DeviceID  string          `json:"device_id"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}

func newEvent(
	deviceID, eventType string,
	payload json.RawMessage,
	maxPayloadBytes int,
) (Event, error) {
	eventType = strings.TrimSpace(eventType)
	if eventType == "" || utf8.RuneCountInString(eventType) > 64 {
		return Event{}, ErrInvalidEventType
	}
	if len(payload) > maxPayloadBytes {
		return Event{}, ErrPayloadTooLarge
	}
	if !json.Valid(payload) {
		return Event{}, ErrInvalidPayload
	}

	id, err := uuid.NewRandom()
	if err != nil {
		return Event{}, fmt.Errorf("realtime: mint event id: %w", err)
	}
	return Event{
		ID:        id.String(),
		Type:      eventType,
		DeviceID:  deviceID,
		Payload:   bytes.Clone(payload),
		CreatedAt: time.Now().UTC(),
	}, nil
}
