// Package realtime provides an in-memory event broker scoped to individual
// users. Events are ephemeral: there is no persistence, replay, or
// Last-Event-ID recovery, so clients must resynchronize state after reconnecting.
//
// Each subscription has a bounded buffer. When a slow subscriber fills it, the
// broker drops that subscription and closes Done so the stream can reconnect.
// Closing the broker ends every subscription. Events never fan out across users.
package realtime

import (
	"encoding/json"
	"sort"
	"sync"
)

const (
	defaultMaxPayloadBytes       = 16 << 10
	defaultMaxSubscribersPerUser = 16
	subscriptionBuffer           = 16
)

// Config bounds event payloads and per-user subscriptions. Non-positive fields
// select the defaults.
type Config struct {
	MaxPayloadBytes       int
	MaxSubscribersPerUser int
}

// Broker fans events out to per-user subscribers and is safe for concurrent use.
type Broker struct {
	maxPayloadBytes       int
	maxSubscribersPerUser int

	mu     sync.Mutex
	users  map[string]map[*subscriber]struct{}
	closed bool
}

type subscriber struct {
	deviceID string
	events   chan Event
	done     chan struct{}
}

// Subscription is one device's bounded event stream.
type Subscription struct {
	events      <-chan Event
	done        <-chan struct{}
	unsubscribe func()
}

// New constructs an open broker.
func New(cfg Config) *Broker {
	if cfg.MaxPayloadBytes <= 0 {
		cfg.MaxPayloadBytes = defaultMaxPayloadBytes
	}
	if cfg.MaxSubscribersPerUser <= 0 {
		cfg.MaxSubscribersPerUser = defaultMaxSubscribersPerUser
	}
	return &Broker{
		maxPayloadBytes:       cfg.MaxPayloadBytes,
		maxSubscribersPerUser: cfg.MaxSubscribersPerUser,
		users:                 make(map[string]map[*subscriber]struct{}),
	}
}

// Events returns the delivery channel. It remains open; Done signals termination.
func (s *Subscription) Events() <-chan Event {
	return s.events
}

// Done is closed when the subscription is dropped or the broker shuts down.
func (s *Subscription) Done() <-chan struct{} {
	return s.done
}

// Close unregisters the subscription. It is safe to call more than once.
func (s *Subscription) Close() {
	s.unsubscribe()
}

// Subscribe registers one device's stream within exactly one user's registry.
func (b *Broker) Subscribe(userID, deviceID string) (*Subscription, error) {
	if userID == "" {
		return nil, ErrInvalidUser
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, ErrClosed
	}

	subscribers := b.users[userID]
	if len(subscribers) >= b.maxSubscribersPerUser {
		return nil, ErrTooManySubscribers
	}
	if subscribers == nil {
		subscribers = make(map[*subscriber]struct{})
		b.users[userID] = subscribers
	}

	sub := &subscriber{
		deviceID: deviceID,
		events:   make(chan Event, subscriptionBuffer),
		done:     make(chan struct{}),
	}
	subscribers[sub] = struct{}{}

	return &Subscription{
		events: sub.events,
		done:   sub.done,
		unsubscribe: func() {
			b.unsubscribe(userID, sub)
		},
	}, nil
}

// ConnectedDevices returns the user's devices with at least one live stream.
func (b *Broker) ConnectedDevices(userID string) []string {
	b.mu.Lock()
	defer b.mu.Unlock()

	unique := make(map[string]struct{})
	for sub := range b.users[userID] {
		unique[sub.deviceID] = struct{}{}
	}
	devices := make([]string, 0, len(unique))
	for deviceID := range unique {
		devices = append(devices, deviceID)
	}
	sort.Strings(devices)
	return devices
}

// PublishForUser mints an envelope and fans it out only to userID's devices.
// An empty excludeDeviceID includes every device; otherwise all streams for
// that device are skipped. The payload is validated and copied before fan-out.
func (b *Broker) PublishForUser(
	userID, excludeDeviceID, eventType string,
	payload json.RawMessage,
) (Event, error) {
	if userID == "" {
		return Event{}, ErrInvalidUser
	}
	event, err := newEvent(
		excludeDeviceID,
		eventType,
		payload,
		b.maxPayloadBytes,
	)
	if err != nil {
		return Event{}, err
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return Event{}, ErrClosed
	}

	for sub := range b.users[userID] {
		if excludeDeviceID != "" && sub.deviceID == excludeDeviceID {
			continue
		}
		select {
		case sub.events <- event:
		default:
			b.removeLocked(userID, sub)
		}
	}
	return event, nil
}

// Close drops every subscription and rejects new subscriptions and events.
func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.closed = true
	for _, subscribers := range b.users {
		for sub := range subscribers {
			close(sub.done)
		}
	}
	b.users = nil
}

func (b *Broker) unsubscribe(userID string, sub *subscriber) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.removeLocked(userID, sub)
}

func (b *Broker) removeLocked(userID string, sub *subscriber) {
	subscribers, ok := b.users[userID]
	if !ok {
		return
	}
	if _, ok := subscribers[sub]; !ok {
		return
	}
	delete(subscribers, sub)
	close(sub.done)
	if len(subscribers) == 0 {
		delete(b.users, userID)
	}
}
