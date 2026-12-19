package devices

import (
	"encoding/json"
	"net/http"
	"time"

	authmw "github.com/cheng-alvin/esplanade/server/auth/middleware"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/respond"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// decode parses a JSON request body into v, writing a 400 on failure.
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

// requireUserID returns the authenticated user injected by the auth
// middleware, writing a 401 when it is absent.
func requireUserID(
	w http.ResponseWriter,
	r *http.Request,
) (string, bool) {
	userID, ok := authmw.UserIDFrom(r.Context())
	if !ok {
		respond.ErrorCode(
			w,
			http.StatusUnauthorized,
			"invalid_token",
			"authentication required",
		)
		return "", false
	}
	return userID, true
}

func requireUserObjectID(
	w http.ResponseWriter,
	r *http.Request,
) (bson.ObjectID, bool) {
	userID, ok := requireUserID(w, r)
	if !ok {
		return bson.ObjectID{}, false
	}
	oid, err := esmongo.ParseObjectID(userID)
	if err != nil {
		respond.ErrorCode(
			w,
			http.StatusUnauthorized,
			"invalid_token",
			"invalid token",
		)
		return bson.ObjectID{}, false
	}
	return oid, true
}

func newDeviceResponse(device *devicedomain.Device) deviceResponse {
	return deviceResponse{
		ID:           device.ID().Hex(),
		UserID:       device.UserID.Hex(),
		Identifier:   device.Identifier,
		Name:         device.Name,
		Platform:     device.Platform,
		Model:        device.Model,
		OSVersion:    device.OSVersion,
		AppVersion:   device.AppVersion,
		Capabilities: device.Capabilities,
		PublicKey:    device.PublicKey,
		CreatedAt:    device.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    device.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
