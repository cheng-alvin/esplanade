package devices

import (
	"errors"
	"net/http"

	authservice "github.com/cheng-alvin/esplanade/server/auth/service"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/respond"
)

type errorMapping struct {
	err     error
	status  int
	code    string
	message string
}

// errorMappings maps store sentinels in order; anything absent falls through
// to a generic 500 without internal error text.
var errorMappings = []errorMapping{
	{
		err:     authservice.ErrTokenInvalid,
		status:  http.StatusBadRequest,
		code:    "invalid_token",
		message: "invalid or expired onboarding token",
	},
	{
		err:     devicedomain.ErrInvalidDeviceIdentifier,
		status:  http.StatusBadRequest,
		code:    "invalid_identifier",
		message: "invalid device identifier",
	},
	{
		err:     devicedomain.ErrInvalidDevice,
		status:  http.StatusBadRequest,
		code:    "invalid_device",
		message: "invalid device metadata",
	},
	{
		err:     devicedomain.ErrPublicKeySet,
		status:  http.StatusConflict,
		code:    "public_key_set",
		message: "device public key is already set",
	},
	{
		err:     esmongo.ErrConflict,
		status:  http.StatusConflict,
		code:    "device_conflict",
		message: "device already exists",
	},
	{
		err:     esmongo.ErrNotFound,
		status:  http.StatusNotFound,
		code:    "device_not_found",
		message: "device not found",
	},
	{
		err:     esmongo.ErrInvalidID,
		status:  http.StatusNotFound,
		code:    "device_not_found",
		message: "device not found",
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
