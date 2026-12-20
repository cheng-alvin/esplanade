package realtime

import (
	"net/http"

	"github.com/cheng-alvin/esplanade/server/respond"
)

// TopicFunc derives the broker topic for an event request. It writes the
// error response and returns false when the request carries no usable topic.
type TopicFunc func(w http.ResponseWriter, r *http.Request) (string, bool)

// PathTopic derives "<module>/{id}" from the request's {id} path value,
// namespacing the topic per module so different modules' events never share
// a channel.
func PathTopic(module string) TopicFunc {
	return func(w http.ResponseWriter, r *http.Request) (string, bool) {
		id := r.PathValue("id")
		if id == "" {
			respond.ErrorCode(
				w,
				http.StatusBadRequest,
				"invalid_topic",
				"event topic is required",
			)
			return "", false
		}
		return module + "/" + id, true
	}
}
