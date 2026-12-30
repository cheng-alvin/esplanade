package router

import (
	"context"
	"net/http"
	"time"

	"github.com/cheng-alvin/esplanade/server/auth/jwt"
	authmw "github.com/cheng-alvin/esplanade/server/auth/middleware"
	"github.com/cheng-alvin/esplanade/server/auth/service"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"github.com/cheng-alvin/esplanade/server/battery"
	"github.com/cheng-alvin/esplanade/server/config"
	"github.com/cheng-alvin/esplanade/server/devices"
	authh "github.com/cheng-alvin/esplanade/server/handler/auth"
	devicesh "github.com/cheng-alvin/esplanade/server/handler/devices"
	batteryh "github.com/cheng-alvin/esplanade/server/handler/battery"
	"github.com/cheng-alvin/esplanade/server/respond"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
)

const (
	healthPath = "/healthz"
	readyPath  = "/readyz"

	// authBase prefixes every auth endpoint; the narrower bases below
	// group related endpoints under it.
	authBase         = "/api/v1/auth"
	authPasswordBase = authBase + "/password"
	devicesBase      = "/api/v1/devices"
)

// readinessTimeout bounds the Mongo ping performed by /readyz — this
// check backs a load balancer / orchestrator probe and should fail fast
// rather than hang.
const readinessTimeout = 2 * time.Second

// AuthDeps are the auth collaborators the router wires into routes. A zero
// value (nil Service) skips auth route registration, mirroring readyz(nil).
type AuthDeps struct {
	Service  *service.AuthService
	Verifier *jwt.Verifier
}

// DevicesDeps are the device collaborators the router wires into routes. A
// zero value (nil Store) skips device route registration.
type DevicesDeps struct {
	Store    *devices.Store
	Verifier *jwt.Verifier
}

// BatteryDeps are the battery collaborators the router wires into routes.
// A zero value (nil Store) skips battery route registration.
type BatteryDeps struct {
	Store     battery.Store
	Directory batteryh.DeviceDirectory
	Limiter   *batteryh.DeviceLimiter
	Config    config.BatteryConfig
	Clock     func() time.Time
	Logger    *zap.Logger
}

// New returns a fully configured *http.ServeMux with all application
// routes registered. mongoClient backs the /readyz endpoint's database
// check; pass nil to omit that check.
func New(
	mongoClient *mongo.Client,
	auth AuthDeps,
	deviceDeps DevicesDeps,
	batteryDeps BatteryDeps,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET "+healthPath, healthz)
	mux.HandleFunc("GET "+readyPath, readyz(mongoClient))

	if auth.Service != nil {
		registerAuthRoutes(mux, auth)
	}
	if deviceDeps.Store != nil {
		registerDevicesRoutes(mux, deviceDeps)
	}
	if batteryDeps.Store != nil {
		registerBatteryRoutes(mux, batteryDeps)
	}

	return mux
}

// route pairs a ServeMux pattern with its handler.
type route struct {
	pattern string
	handler http.Handler
}

// handleAll mounts every route on mux, wrapping each handler in mw when
// mw is non-nil. Routes listed together therefore share one middleware.
func handleAll(
	mux *http.ServeMux,
	mw func(http.Handler) http.Handler,
	routes ...route,
) {
	for _, rt := range routes {
		h := rt.handler
		if mw != nil {
			h = mw(h)
		}
		mux.Handle(rt.pattern, h)
	}
}

// registerAuthRoutes mounts the auth endpoints, grouped by the middleware
// they share: open, token-required, and optionally authenticated.
func registerAuthRoutes(mux *http.ServeMux, auth AuthDeps) {
	svc := auth.Service

	handleAll(mux, nil,
		route{"POST " + authBase + "/register", authh.Register(svc)},
		route{"POST " + authBase + "/login", authh.Login(svc)},
		route{"POST " + authBase + "/refresh", authh.Refresh(svc)},
		route{"GET " + authBase + "/verify-email", authh.VerifyEmail(svc)},
		route{"POST " + authBase + "/google", authh.GoogleLogin(svc)},
		route{
			"POST " + authPasswordBase + "/forgot",
			authh.ForgotPassword(svc),
		},
		route{
			"POST " + authPasswordBase + "/reset",
			authh.ResetPassword(svc),
		},
	)

	handleAll(mux, authmw.RequireAuth(auth.Verifier),
		route{"POST " + authBase + "/logout", authh.Logout(svc)},
		route{"POST " + authBase + "/logout-all", authh.LogoutAll(svc)},
		route{"GET " + authBase + "/me", authh.Me(svc)},
		route{"GET " + authBase + "/identities", authh.Identities(svc)},
		route{
			"DELETE " + authBase + "/providers/{provider}",
			authh.UnlinkProvider(svc),
		},
		route{
			"POST " + authBase + "/link/google",
			authh.LinkGoogle(svc),
		},
	)

	handleAll(mux, authmw.OptionalAuth(auth.Verifier),
		route{
			"POST " + authBase + "/resend-verification",
			authh.ResendVerification(svc),
		},
	)
}

func registerDevicesRoutes(mux *http.ServeMux, deps DevicesDeps) {
	store := deps.Store
	handleAll(mux, authmw.RequireAuth(deps.Verifier),
		route{"POST " + devicesBase, devicesh.Create(store)},
		route{"GET " + devicesBase, devicesh.List(store)},
		route{"GET " + devicesBase + "/{id}", devicesh.Get(store)},
		route{"PATCH " + devicesBase + "/{id}", devicesh.Update(store)},
		route{"DELETE " + devicesBase + "/{id}", devicesh.Delete(store)},
	)
}

func registerBatteryRoutes(mux *http.ServeMux, deps BatteryDeps) {
	handleAll(mux, authmw.RequireAuth(deps.Verifier),
		route{"PUT " + devicesBase + "/{id}/battery", batteryh.Put(deps)},
		route{"GET " + devicesBase + "/{id}/battery", batteryh.Get(deps)},
		route{"GET " + devicesBase + "/battery", batteryh.List(deps)},
	)
}

// healthz is a liveness check: it reports that the process is up,
// independent of any downstream dependency.
func healthz(w http.ResponseWriter, _ *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// readyz is a readiness check, distinct from healthz: it also confirms
// the Mongo connection is reachable, so an orchestrator can hold traffic
// back from an instance that's up but can't yet serve requests.
func readyz(mongoClient *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if mongoClient == nil {
			respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		defer cancel()

		if err := esmongo.Ping(ctx, mongoClient); err != nil {
			respond.Error(
				w,
				http.StatusServiceUnavailable,
				"database unavailable",
			)
			return
		}

		respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}
