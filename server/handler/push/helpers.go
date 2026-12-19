package push

import (
	"encoding/json"
	"net/http"

	authmw "github.com/cheng-alvin/esplanade/server/auth/middleware"
	"github.com/cheng-alvin/esplanade/server/respond"
)

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		respond.ErrorCode(
			w,
			http.StatusBadRequest,
			"invalid_request",
			"invalid request body",
		)
		return false
	}
	return true
}

func requireClaims(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	userID, userOK := authmw.UserIDFrom(r.Context())
	deviceID, deviceOK := authmw.DeviceIDFrom(r.Context())
	if !userOK || !deviceOK || userID == "" || deviceID == "" {
		respond.ErrorCode(
			w,
			http.StatusUnauthorized,
			"invalid_token",
			"authentication required",
		)
		return "", "", false
	}
	return userID, deviceID, true
}
