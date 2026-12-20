package realtime

import (
	"errors"
	"net/http"

	realtimecore "github.com/cheng-alvin/esplanade/server/realtime"
	"github.com/cheng-alvin/esplanade/server/respond"
)

type errorMapping struct {
	err     error
	status  int
	code    string
	message string
}

var errorMappings = []errorMapping{
	{
		err:     realtimecore.ErrInvalidUser,
		status:  http.StatusUnauthorized,
		code:    "invalid_token",
		message: "authentication required",
	},
	{
		err:     realtimecore.ErrInvalidTopic,
		status:  http.StatusBadRequest,
		code:    "invalid_topic",
		message: "event topic must contain between 1 and 512 characters",
	},
	{
		err:     realtimecore.ErrInvalidEventType,
		status:  http.StatusBadRequest,
		code:    "invalid_event_type",
		message: "event type must contain between 1 and 64 characters",
	},
	{
		err:     realtimecore.ErrInvalidPayload,
		status:  http.StatusBadRequest,
		code:    "invalid_payload",
		message: "event payload must be valid JSON",
	},
	{
		err:     realtimecore.ErrPayloadTooLarge,
		status:  http.StatusRequestEntityTooLarge,
		code:    "payload_too_large",
		message: "event payload exceeds the size limit",
	},
	{
		err:     realtimecore.ErrTooManySubscribers,
		status:  http.StatusTooManyRequests,
		code:    "too_many_subscribers",
		message: "too many active event streams",
	},
	{
		err:     realtimecore.ErrClosed,
		status:  http.StatusServiceUnavailable,
		code:    "realtime_unavailable",
		message: "realtime service unavailable",
	},
}

func writeError(w http.ResponseWriter, err error) {
	for _, mapping := range errorMappings {
		if errors.Is(err, mapping.err) {
			respond.ErrorCode(
				w,
				mapping.status,
				mapping.code,
				mapping.message,
			)
			return
		}
	}
	respond.ErrorCode(
		w,
		http.StatusInternalServerError,
		"internal_error",
		"internal server error",
	)
}
