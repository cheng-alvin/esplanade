package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cheng-alvin/esplanade/server/auth/jwt"
	"github.com/cheng-alvin/esplanade/server/auth/providers/google"
	authrepo "github.com/cheng-alvin/esplanade/server/auth/repository"
	"github.com/cheng-alvin/esplanade/server/auth/service"
	"github.com/cheng-alvin/esplanade/server/config"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/email"
	"github.com/cheng-alvin/esplanade/server/logging"
	"github.com/cheng-alvin/esplanade/server/middleware"
	"github.com/cheng-alvin/esplanade/server/publisher"
	"github.com/cheng-alvin/esplanade/server/push"
	"github.com/cheng-alvin/esplanade/server/realtime"
	"github.com/cheng-alvin/esplanade/server/router"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
)

func main() {
	cfg, configErr := config.Load()
	logger, loggerErr := logging.New(cfg.LogLevel, cfg.Env)

	if loggerErr != nil || configErr != nil {
		fmt.Fprintf(os.Stderr, "Initialization error")
		os.Exit(1)
	}
	defer logger.Sync() //nolint:errcheck

	logger.Info("starting esplanade server",
		zap.String("env", cfg.Env),
		zap.String("addr", cfg.Addr()),
	)

	connectCtx, connectCancel := context.WithTimeout(
		context.Background(),
		cfg.MongoConnectTimeout+cfg.MongoServerSelectionTimeout,
	)
	mongoClient, err := esmongo.New(connectCtx, cfg)
	connectCancel()
	if err != nil {
		logger.Fatal("connecting to mongo", zap.Error(err))
	}
	logger.Info(
		"connected to mongo",
		zap.String("database", cfg.MongoDatabase),
	)

	mongoDB := esmongo.Database(mongoClient, cfg.MongoDatabase)
	ensureIndexes(mongoDB, logger)

	if cfg.JWTSecret == "" {
		logger.Fatal(
			"JWT secret not configured",
			zap.String("env_var", "ESPLANADE_JWT_SECRET"),
		)
	}
	if cfg.GoogleClientID == "" {
		logger.Warn(
			"google client id not configured; google sign-in will be unavailable",
		)
	}

	repos := buildRepositories(mongoDB)

	emailSender, err := email.NewSender(cfg, logger)
	if err != nil {
		logger.Fatal("configuring email sender", zap.Error(err))
	}

	authService := service.New(service.Deps{
		Config:      cfg,
		Logger:      logger,
		Users:       repos.users,
		Sessions:    repos.sessions,
		ResetTokens: repos.resetTokens,
		Devices:     repos.devices,
		Emails:      emailSender,
		Google:      google.New(cfg.GoogleClientID),
		Issuer:      jwt.NewIssuer(cfg.JWTSecret, cfg.AccessTokenTTL),
	})

	eventBroker := realtime.New(realtime.Config{
		MaxPayloadBytes:       cfg.RealtimeMaxPayloadBytes,
		MaxSubscribersPerUser: cfg.RealtimeMaxSubscribersPerUser,
	})
	pushNotifier, err := push.NewNotifier(
		context.Background(),
		cfg,
		repos.pushRegistrations,
		logger,
	)
	if err != nil {
		logger.Fatal("configuring push notifier", zap.Error(err))
	}
	eventPublisher := publisher.New(eventBroker, pushNotifier, logger)

	verifier := jwt.NewVerifier(cfg.JWTSecret)
	mux := router.New(mongoClient, router.AuthDeps{
		Service:  authService,
		Verifier: verifier,
	}, router.BatteryDeps{
		Broker:            eventBroker,
		Publisher:         eventPublisher,
		Verifier:          verifier,
		HeartbeatInterval: cfg.RealtimeHeartbeatInterval,
	}, router.PushDeps{
		Notifier: pushNotifier,
		Verifier: verifier,
	})

	srv := newHTTPServer(cfg, newHandler(cfg, logger, mux))

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	// Exit logic:

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		logger.Info(
			"received shutdown signal",
			zap.String("signal", sig.String()),
		)
	case err := <-errCh:
		logger.Fatal("server error", zap.Error(err))
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		cfg.ShutdownTimeout,
	)
	defer cancel()

	logger.Info(
		"shutting down server",
		zap.Duration("timeout", cfg.ShutdownTimeout),
	)
	// Closing the broker releases SSE handlers before Shutdown waits for them.
	eventBroker.Close()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("server forced to shutdown", zap.Error(err))
	}

	if err := esmongo.Disconnect(ctx, mongoClient); err != nil {
		logger.Error("disconnecting mongo client", zap.Error(err))
	}

	logger.Info("server stopped")
}

// ensureIndexes creates every resource's declared indexes. Index
// definitions live beside their document types; a collection registered
// here but defined elsewhere would silently never be applied, so this
// list is the single startup registry.
func ensureIndexes(db *mongo.Database, logger *zap.Logger) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	indexes := []struct {
		collection string
		models     []mongo.IndexModel
	}{
		{devices.DeviceCollection, devices.Device{}.Indexes()},
		{authrepo.UserCollection, authrepo.User{}.Indexes()},
		{authrepo.SessionCollection, authrepo.Session{}.Indexes()},
		{
			authrepo.PasswordResetCollection,
			authrepo.PasswordResetToken{}.Indexes(),
		},
		{push.RegistrationCollection, push.PushRegistration{}.Indexes()},
	}
	for _, index := range indexes {
		coll := esmongo.Collection(db, index.collection)
		if _, err := coll.Indexes().
			CreateMany(ctx, index.models); err != nil {
			logger.Fatal(
				"ensuring mongo indexes",
				zap.String("collection", index.collection),
				zap.Error(err),
			)
		}
	}
}

// repositories bundles the stores built over one database.
type repositories struct {
	users             *authrepo.UserRepository
	sessions          *authrepo.SessionRepository
	resetTokens       *authrepo.PasswordResetRepository
	devices           *devices.Store
	pushRegistrations *push.RegistrationStore
}

// buildRepositories constructs every persistent resource store over db.
func buildRepositories(db *mongo.Database) repositories {
	userRepo := authrepo.NewUserRepository(
		esmongo.NewManager[authrepo.User](
			esmongo.Collection(db, authrepo.UserCollection),
		),
	)
	sessionRepo := authrepo.NewSessionRepository(
		esmongo.NewManager[authrepo.Session](
			esmongo.Collection(db, authrepo.SessionCollection),
		),
	)
	resetRepo := authrepo.NewPasswordResetRepository(
		esmongo.NewManager[authrepo.PasswordResetToken](
			esmongo.Collection(
				db,
				authrepo.PasswordResetCollection,
			),
		),
	)
	deviceStore := devices.NewStore(
		esmongo.NewManager[devices.Device](
			esmongo.Collection(db, devices.DeviceCollection),
		),
	)
	pushRegistrationStore := push.NewRegistrationStore(
		esmongo.NewManager[push.PushRegistration](
			esmongo.Collection(db, push.RegistrationCollection),
		),
	)

	return repositories{
		users:             userRepo,
		sessions:          sessionRepo,
		resetTokens:       resetRepo,
		devices:           deviceStore,
		pushRegistrations: pushRegistrationStore,
	}
}

// newHandler wraps mux in the global middleware chain. Order matters:
// the first entry is the outermost wrapper.
func newHandler(
	cfg *config.Config,
	logger *zap.Logger,
	mux http.Handler,
) http.Handler {
	return middleware.Chain(
		mux,
		middleware.RequestID,
		middleware.Logging(logger),
		middleware.Recovery(logger),
		middleware.CORS(cfg.CORSOrigins),
		middleware.RateLimit(
			cfg.RateLimitRequests,
			cfg.RateLimitWindow,
		),
	)
}

// newHTTPServer assembles the server with its timeouts and header cap.
func newHTTPServer(
	cfg *config.Config,
	handler http.Handler,
) *http.Server {
	return &http.Server{
		Addr:              cfg.Addr(),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MiB
	}
}
