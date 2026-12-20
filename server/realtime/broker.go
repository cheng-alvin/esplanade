// Package realtime provides an in-memory event broker scoped to individual
// users and the module-defined topics they subscribe to. Events are
// ephemeral: there is no persistence, replay, or Last-Event-ID recovery, so
// clients must resynchronize state after reconnecting.
//
// Each subscription has a bounded buffer. When a slow subscriber fills it,
// the broker drops that subscription and closes Done so the stream can
// reconnect. Closing the broker ends every subscription. Events never fan
// out across users, and only within the topic they were published to.
package realtime

import (
	"encoding/json"
	"sort"
	"sync"
	"unicode/utf8"
)

const (
	defaultMaxPayloadBytes       = 16 << 10
	defaultMaxSubscribersPerUser = 16
	maxTopicLength               = 512
	subscriptionBuffer           = 16
)

// Config bounds event payloads and per-user subscriptions. Non-positive fields
// select the defaults.
type Config struct {
	MaxPayloadBytes       int
	MaxSubscribersPerUser int
}

// Broker fans events out to per-user, per-topic subscribers and is safe for
// concurrent use.
type Broker struct {
	maxPayloadBytes       int
	maxSubscribersPerUser int

	mu     sync.Mutex
	users  map[string]*userRegistry
	closed bool
}

// userRegistry holds one user's subscriptions. count spans every topic so
// the per-user cap bounds all of a user's module streams together.
type userRegistry struct {
	count  int
	topics map[string]map[*subscriber]struct{}
}

type subscriber struct {
	topic    string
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
		users:                 make(map[string]*userRegistry),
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

// Subscribe registers one device's stream within exactly one user's topic.
// Topics are module-owned and namespaced (see handler/realtime.PathTopic),
// so events of one module or subject never reach another's stream.
func (b *Broker) Subscribe(userID, topic, deviceID string) (*Subscription, error) {
	if userID == "" {
		return nil, ErrInvalidUser
	}
	if err := validateTopic(topic); err != nil {
		return nil, err
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, ErrClosed
	}

	registry := b.users[userID]
	if registry == nil {
		registry = &userRegistry{
			topics: make(map[string]map[*subscriber]struct{}),
		}
		b.users[userID] = registry
	}
	if registry.count >= b.maxSubscribersPerUser {
		return nil, ErrTooManySubscribers
	}

	sub := &subscriber{
		topic:    topic,
		deviceID: deviceID,
		events:   make(chan Event, subscriptionBuffer),
		done:     make(chan struct{}),
	}
	if registry.topics[topic] == nil {
		registry.topics[topic] = make(map[*subscriber]struct{})
	}
	registry.topics[topic][sub] = struct{}{}
	registry.count++

	return &Subscription{
		events: sub.events,
		done:   sub.done,
		unsubscribe: func() {
			b.unsubscribe(userID, sub)
		},
	}, nil
}

// ConnectedDevices returns the user's devices with at least one live stream
// on the topic — the set a publish to that topic already reached over SSE.
func (b *Broker) ConnectedDevices(userID, topic string) []string {
	b.mu.Lock()
	defer b.mu.Unlock()

	registry := b.users[userID]
	if registry == nil {
		return nil
	}
	unique := make(map[string]struct{})
	for sub := range registry.topics[topic] {
		unique[sub.deviceID] = struct{}{}
	}
	devices := make([]string, 0, len(unique))
	for deviceID := range unique {
		devices = append(devices, deviceID)
	}
	sort.Strings(devices)
	return devices
}

// Publish mints an envelope and fans it out only to the user's subscribers
// of topic. An empty excludeDeviceID includes every subscribed device;
// otherwise all streams for that device are skipped. The payload is
// validated and copied before fan-out.
func (b *Broker) Publish(
	userID, topic, excludeDeviceID, eventType string,
	payload json.RawMessage,
) (Event, error) {
	if userID == "" {
		return Event{}, ErrInvalidUser
	}
	if err := validateTopic(topic); err != nil {
		return Event{}, err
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

	registry := b.users[userID]
	if registry == nil {
		return event, nil
	}
	for sub := range registry.topics[topic] {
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
	for _, registry := range b.users {
		for _, subscribers := range registry.topics {
			for sub := range subscribers {
				close(sub.done)
			}
		}
	}
	b.users = nil
}

func validateTopic(topic string) error {
	if topic == "" || utf8.RuneCountInString(topic) > maxTopicLength {
		return ErrInvalidTopic
	}
	return nil
}

func (b *Broker) unsubscribe(userID string, sub *subscriber) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.removeLocked(userID, sub)
}

func (b *Broker) removeLocked(userID string, sub *subscriber) {
	registry, ok := b.users[userID]
	if !ok {
		return
	}
	subscribers, ok := registry.topics[sub.topic]
	if !ok {
		return
	}
	if _, ok := subscribers[sub]; !ok {
		return
	}
	delete(subscribers, sub)
	registry.count--
	close(sub.done)
	if len(subscribers) == 0 {
		delete(registry.topics, sub.topic)
	}
	if registry.count == 0 {
		delete(b.users, userID)
	}
}
