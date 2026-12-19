package devices

import (
	"net/http"
	"time"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/handler/common"
	"github.com/cheng-alvin/esplanade/server/respond"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func requireUserObjectID(
	w http.ResponseWriter,
	r *http.Request,
) (bson.ObjectID, bool) {
	userID, ok := common.RequireUserID(w, r)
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
