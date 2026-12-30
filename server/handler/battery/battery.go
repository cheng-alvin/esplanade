package battery

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/cheng-alvin/esplanade/server/auth/middleware"
	"github.com/cheng-alvin/esplanade/server/battery"
	"github.com/cheng-alvin/esplanade/server/config"
	"github.com/cheng-alvin/esplanade/server/respond"
	"go.uber.org/zap"
)

var errRateLimited = errors.New("rate limited")

// Deps holds the dependencies for battery handlers.
type Deps struct {
	Store     battery.Store
	Directory DeviceDirectory
	Limiter   *DeviceLimiter
	Config    config.BatteryConfig
	Clock     func() time.Time
	Logger    *zap.Logger
}

// Put handles PUT /api/v1/devices/{id}/battery.
func Put(deps Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := middleware.PrincipalFrom(r.Context())
		if !ok {
			respond.ErrorCode(w, http.StatusUnauthorized, "invalid_token", "authentication required")
			return
		}
		if principal.Bootstrap {
			respond.ErrorCode(w, http.StatusForbidden, "bootstrap_session", "bootstrap sessions not allowed")
			return
		}
		if principal.DeviceID == "" {
			respond.ErrorCode(w, http.StatusForbidden, "no_device", "device binding required")
			return
		}

		callerDeviceID := principal.DeviceID
		targetDeviceID := r.PathValue("id")

		// Rate limit by caller device ID
		if !deps.Limiter.Allow(callerDeviceID) {
			w.Header().Set("Retry-After", "1")
			respond.Error(w, http.StatusTooManyRequests, "too many requests; try again later")
			return
		}

		// Cap body size
		maxBody := 2*int64(deps.Config.MaxPayloadBytes) + 1024
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)

		var in putRequest
		if !decode(w, r, &in) {
			return
		}

		// Decode and validate payload
		decoded, err := base64.StdEncoding.DecodeString(in.Payload)
		if err != nil {
			respond.ErrorCode(w, http.StatusBadRequest, "invalid_payload", "invalid base64 payload")
			return
		}
		if len(decoded) > deps.Config.MaxPayloadBytes {
			respond.Error(w, http.StatusRequestEntityTooLarge, "payload too large")
			return
		}
		if len(decoded) == 0 {
			respond.Error(w, http.StatusBadRequest, "empty payload")
			return
		}
		if in.TS <= 0 {
			respond.ErrorCode(w, http.StatusBadRequest, "invalid_ts", "ts must be greater than 0")
			return
		}

		// Future timestamp check
		now := deps.Clock()
		maxFuture := now.Add(deps.Config.MaxFutureSkew)
		if time.UnixMilli(in.TS).After(maxFuture) {
			respond.JSON(w, http.StatusUnprocessableEntity, map[string]string{
				"error":       "timestamp too far in the future",
				"server_time": now.Format(time.RFC3339),
			})
			return
		}

		// Ownership check if relaying for another device
		relayed := callerDeviceID != targetDeviceID
		if relayed {
			owns, err := deps.Directory.Owns(r.Context(), principal.UserID, targetDeviceID)
			if err != nil {
				deps.Logger.Warn("directory lookup failed", zap.Error(err))
				respond.Error(w, http.StatusInternalServerError, "internal server error")
				return
			}
			if !owns {
				respond.Error(w, http.StatusNotFound, "device not found")
				return
			}
		}

		rec := battery.Record{
			UserID:    principal.UserID,
			DeviceID:  targetDeviceID,
			TS:        in.TS,
			Payload:   decoded,
			RelayedBy: callerDeviceID,
		}
		if !relayed {
			rec.RelayedBy = ""
		}

		result, err := deps.Store.Merge(r.Context(), rec)
		if err != nil {
			deps.Logger.Warn("merge failed", zap.Error(err))
			respond.Error(w, http.StatusInternalServerError, "internal server error")
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		respond.JSON(w, http.StatusOK, putResponse{
			Applied:   result.Applied,
			CurrentTS: result.CurrentTS,
		})
	}
}

// Get handles GET /api/v1/devices/{id}/battery.
func Get(deps Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := middleware.PrincipalFrom(r.Context())
		if !ok {
			respond.ErrorCode(w, http.StatusUnauthorized, "invalid_token", "authentication required")
			return
		}
		if principal.Bootstrap {
			respond.ErrorCode(w, http.StatusForbidden, "bootstrap_session", "bootstrap sessions not allowed")
			return
		}
		if principal.DeviceID == "" {
			respond.ErrorCode(w, http.StatusForbidden, "no_device", "device binding required")
			return
		}

		userID := principal.UserID
		deviceID := r.PathValue("id")

		rec, ok, err := deps.Store.Get(r.Context(), userID, deviceID)
		if err != nil {
			deps.Logger.Warn("get failed", zap.Error(err))
			respond.Error(w, http.StatusInternalServerError, "internal server error")
			return
		}
		if !ok {
			respond.Error(w, http.StatusNotFound, "no battery state")
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		now := deps.Clock()
		stale := now.Sub(rec.ReceivedAt) > deps.Config.StaleAfter
		respond.JSON(w, http.StatusOK, deviceResponse{
			DeviceID:   rec.DeviceID,
			TS:         rec.TS,
			Payload:    base64.StdEncoding.EncodeToString(rec.Payload),
			ReceivedAt: rec.ReceivedAt,
			Stale:      stale,
			Relayed:    rec.RelayedBy != "",
		})
	}
}

// List handles GET /api/v1/devices/battery.
func List(deps Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := middleware.PrincipalFrom(r.Context())
		if !ok {
			respond.ErrorCode(w, http.StatusUnauthorized, "invalid_token", "authentication required")
			return
		}
		if principal.Bootstrap {
			respond.ErrorCode(w, http.StatusForbidden, "bootstrap_session", "bootstrap sessions not allowed")
			return
		}
		if principal.DeviceID == "" {
			respond.ErrorCode(w, http.StatusForbidden, "no_device", "device binding required")
			return
		}

		records, err := deps.Store.ListByUser(r.Context(), principal.UserID)
		if err != nil {
			deps.Logger.Warn("list failed", zap.Error(err))
			respond.Error(w, http.StatusInternalServerError, "internal server error")
			return
		}

		now := deps.Clock()
		devices := make([]deviceResponse, len(records))
		for i, rec := range records {
			stale := now.Sub(rec.ReceivedAt) > deps.Config.StaleAfter
			devices[i] = deviceResponse{
				DeviceID:   rec.DeviceID,
				TS:         rec.TS,
				Payload:    base64.StdEncoding.EncodeToString(rec.Payload),
				ReceivedAt: rec.ReceivedAt,
				Stale:      stale,
				Relayed:    rec.RelayedBy != "",
			}
		}

		w.Header().Set("Cache-Control", "no-store")
		respond.JSON(w, http.StatusOK, listResponse{
			Devices:    devices,
			ServerTime: now,
		})
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		respond.ErrorCode(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return false
	}
	return true
}