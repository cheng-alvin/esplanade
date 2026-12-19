// Package push stores native push registrations and delivers metadata-only
// wake-ups through APNs and FCM.
package push

import (
	"context"
	"errors"
	"strings"
	"time"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const RegistrationCollection = "push_registrations"

const maxTokenLength = 4096

type Platform string

const (
	PlatformAPNS Platform = "apns"
	PlatformFCM  Platform = "fcm"
)

var (
	ErrInvalidPlatform = errors.New("push: invalid platform")
	ErrInvalidToken    = errors.New("push: invalid registration token")
)

type PushRegistration struct {
	esmongo.BaseAudited `bson:",inline"`

	UserID   bson.ObjectID `bson:"user_id"`
	DeviceID string        `bson:"device_id"`
	Platform Platform      `bson:"platform"`
	Token    string        `bson:"token"`
}

func (PushRegistration) CollectionName() string { return RegistrationCollection }

func (PushRegistration) Indexes() []mongo.IndexModel {
	return []mongo.IndexModel{{
		Keys: bson.D{
			{Key: "user_id", Value: 1},
			{Key: "device_id", Value: 1},
			{Key: "platform", Value: 1},
		},
		Options: options.Index().SetUnique(true).
			SetPartialFilterExpression(bson.M{"deleted_at": nil}),
	}}
}

func ParsePlatform(raw string) (Platform, error) {
	platform := Platform(strings.TrimSpace(raw))
	switch platform {
	case PlatformAPNS, PlatformFCM:
		return platform, nil
	default:
		return "", ErrInvalidPlatform
	}
}

type RegistrationStore struct {
	manager *esmongo.Manager[PushRegistration]
}

func NewRegistrationStore(
	manager *esmongo.Manager[PushRegistration],
) *RegistrationStore {
	return &RegistrationStore{manager: manager}
}

// Replace updates the active token for a user/device/platform, inserting one
// when absent. A concurrent duplicate insert is retried as an update.
func (s *RegistrationStore) Replace(
	ctx context.Context,
	userID, deviceID string,
	platform Platform,
	token string,
) error {
	oid, err := esmongo.ParseObjectID(userID)
	if err != nil {
		return err
	}
	if _, err := ParsePlatform(string(platform)); err != nil {
		return err
	}
	token = strings.TrimSpace(token)
	if token == "" || len(token) > maxTokenLength {
		return ErrInvalidToken
	}

	filter := scoped(bson.M{
		"user_id":   oid,
		"device_id": deviceID,
		"platform":  platform,
	})
	for range 2 {
		err = s.manager.UpdateOne(ctx, filter, tokenUpdate(token))
		if err == nil {
			return nil
		}
		if !errors.Is(err, esmongo.ErrNotFound) {
			return err
		}

		registration := &PushRegistration{
			UserID:   oid,
			DeviceID: deviceID,
			Platform: platform,
			Token:    token,
		}
		err = s.manager.InsertOne(ctx, registration)
		if err == nil {
			return nil
		}
		if !errors.Is(err, esmongo.ErrConflict) {
			return err
		}
	}
	return esmongo.ErrConflict
}

func (s *RegistrationStore) FindActiveForUser(
	ctx context.Context,
	userID string,
) ([]*PushRegistration, error) {
	oid, err := esmongo.ParseObjectID(userID)
	if err != nil {
		return nil, err
	}
	var registrations []*PushRegistration
	if err := s.manager.FindMany(ctx, scoped(bson.M{
		"user_id": oid,
	}), &registrations); err != nil {
		return nil, err
	}
	return registrations, nil
}

func (s *RegistrationStore) Delete(
	ctx context.Context,
	userID, deviceID string,
	platform Platform,
) error {
	oid, err := esmongo.ParseObjectID(userID)
	if err != nil {
		return err
	}
	if _, err := ParsePlatform(string(platform)); err != nil {
		return err
	}
	return s.manager.UpdateOne(ctx, scoped(bson.M{
		"user_id":   oid,
		"device_id": deviceID,
		"platform":  platform,
	}), deleteUpdate())
}

// Invalidate soft-deletes a stale vendor token only if it has not since been
// replaced by a newer registration.
func (s *RegistrationStore) Invalidate(
	ctx context.Context,
	id bson.ObjectID,
	token string,
) error {
	return s.manager.UpdateOne(ctx, scoped(bson.M{
		"_id":   id,
		"token": token,
	}), deleteUpdate())
}

func tokenUpdate(token string) bson.M {
	return bson.M{"$set": bson.M{
		"token":      token,
		"updated_at": time.Now().UTC(),
	}}
}

func deleteUpdate() bson.M {
	now := time.Now().UTC()
	return bson.M{"$set": bson.M{
		"deleted_at": now,
		"updated_at": now,
	}}
}

func scoped(filter bson.M) bson.M {
	filter["deleted_at"] = bson.M{"$exists": false}
	return filter
}
