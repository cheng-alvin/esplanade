// Package mongo provides MongoDB connection lifecycle management and the
// shared data-access primitives for the Esplanade server: client
// construction, health checks, graceful shutdown, error translation, Base
// and BaseAudited documents carrying the shared fields, and a thin generic
// Manager with the common CRUD operations over a single collection.
//
// The Manager is a convenience, not a boundary: callers can always drop to
// the *mongo.Collection it wraps. Filters and updates stay the caller's
// job — build bson.M values from typed parameters, never from raw client
// input — and resource-specific query logic does not belong in this package.
package mongo

import (
	"context"
	"fmt"
	"strings"

	"github.com/cheng-alvin/esplanade/server/config"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// New builds a MongoDB client using the connection, pool, and timeout
// settings from cfg, and confirms connectivity with a bounded ping
// before returning.
//
// In production, cfg.MongoURI must specify TLS — New fails fast rather
// than silently connecting in the clear.
func New(ctx context.Context, cfg *config.Config) (*mongo.Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("%w: config is nil", ErrConfig)
	}

	if cfg.MongoURI == "" {
		return nil, fmt.Errorf("%w: MongoURI is not configured", ErrConfig)
	}

	if cfg.Env == "production" && !hasTLS(cfg.MongoURI) {
		return nil, fmt.Errorf(
			"%w: production environment requires a TLS-enabled connection URI",
			ErrConfig,
		)
	}

	clientOpts := options.Client().
		ApplyURI(cfg.MongoURI).
		SetConnectTimeout(cfg.MongoConnectTimeout).
		SetServerSelectionTimeout(cfg.MongoServerSelectionTimeout).
		SetMaxPoolSize(cfg.MongoMaxPoolSize).
		SetMinPoolSize(cfg.MongoMinPoolSize).
		SetRetryWrites(true)

	client, err := mongo.Connect(clientOpts)
	if err != nil {
		return nil, fmt.Errorf("%w: connecting client: %w", ErrConfig, err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.MongoConnectTimeout)
	defer cancel()

	if err := Ping(pingCtx, client); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("mongo: initial ping failed: %w", err)
	}

	return client, nil
}

// Ping performs a short, bounded health check against the primary. It
// is safe to call frequently, e.g. from a /readyz handler.
func Ping(ctx context.Context, client *mongo.Client) error {
	return client.Ping(ctx, readpref.Primary())
}

func Disconnect(ctx context.Context, client *mongo.Client) error {
	if client == nil {
		return nil
	}
	return client.Disconnect(ctx)
}

func Database(client *mongo.Client, name string) *mongo.Database {
	return client.Database(name)
}

func Collection(db *mongo.Database, name string) *mongo.Collection {
	return db.Collection(name)
}

// hasTLS reports whether uri appears to establish a TLS connection.
// mongodb+srv:// implies TLS by default; a plain mongodb:// URI requires
// an explicit tls=true (or the legacy ssl=true) query parameter.
func hasTLS(uri string) bool {
	if strings.HasPrefix(uri, "mongodb+srv://") {
		return true
	}
	lower := strings.ToLower(uri)
	return strings.Contains(lower, "tls=true") || strings.Contains(lower, "ssl=true")
}
