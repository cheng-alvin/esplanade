package push

import (
	"errors"
	"net/http"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	pushcore "github.com/cheng-alvin/esplanade/server/push"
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
		err:     pushcore.ErrInvalidPlatform,
		status:  http.StatusBadRequest,
		code:    "invalid_platform",
		message: "platform must be apns or fcm",
	},
	{
		err:     pushcore.ErrInvalidToken,
		status:  http.StatusBadRequest,
		code:    "invalid_push_token",
		message: "push registration token is required",
	},
	{
		err:     esmongo.ErrInvalidID,
		status:  http.StatusUnauthorized,
		code:    "invalid_token",
		message: "invalid token",
	},
	{
		err:     esmongo.ErrNotFound,
		status:  http.StatusNotFound,
		code:    "registration_not_found",
		message: "push registration not found",
	},
	{
		err:     esmongo.ErrConflict,
		status:  http.StatusConflict,
		code:    "registration_conflict",
		message: "push registration conflict",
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
