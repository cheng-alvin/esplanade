// Package battery binds the battery module's event endpoints to the shared
// realtime toolkit. Events are scoped to a single battery subject, so a
// stream only receives updates for the subject it follows.
package battery

import (
	"net/http"
	"time"

	realtimeh "github.com/cheng-alvin/esplanade/server/handler/realtime"
	realtimecore "github.com/cheng-alvin/esplanade/server/realtime"
	"go.uber.org/zap"
)

const topicModule = "battery"

// Stream handles GET /api/v1/battery/{id}/events.
func Stream(broker *realtimecore.Broker, heartbeat time.Duration) http.HandlerFunc {
	return realtimeh.Stream(broker, heartbeat, realtimeh.PathTopic(topicModule))
}

// Publish handles POST /api/v1/battery/{id}/events.
func Publish(
	broker *realtimecore.Broker,
	notifier realtimeh.Notifier,
	logger *zap.Logger,
) http.HandlerFunc {
	return realtimeh.Publish(broker, notifier, logger, realtimeh.PathTopic(topicModule))
}
