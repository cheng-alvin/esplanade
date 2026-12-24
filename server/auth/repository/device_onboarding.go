package repository

import (
	"context"
	"time"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// DeviceOnboardingCollection is the Mongo collection holding single-use
// device onboarding tokens.
const DeviceOnboardingCollection = "device_onboarding_tokens"

// DeviceOnboardingToken is a single-use token binding a user and device
// identifier between a credential flow that authenticated the user and the
// onboarding request that registers the device.
type DeviceOnboardingToken struct {
	esmongo.BaseAudited `bson:",inline"`

	UserID           bson.ObjectID `bson:"user_id"`
	DeviceIdentifier string        `bson:"device_identifier"`
	TokenHash        string        `bson:"token_hash"`
	ExpiresAt        time.Time     `bson:"expires_at"`
	UsedAt           *time.Time    `bson:"used_at,omitempty"`
}

func (DeviceOnboardingToken) CollectionName() string {
	return DeviceOnboardingCollection
}

func (DeviceOnboardingToken) Indexes() []mongo.IndexModel {
	return []mongo.IndexModel{
		{Keys: bson.D{{Key: "token_hash", Value: 1}}},
		{Keys: bson.D{{Key: "user_id", Value: 1}}},
		{
			Keys:    bson.D{{Key: "purge_at", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(0),
		},
	}
}

// DeviceOnboardingRepository queries the device onboarding tokens collection
// with typed filters.
type DeviceOnboardingRepository struct {
	manager *esmongo.Manager[DeviceOnboardingToken]
}

func NewDeviceOnboardingRepository(
	manager *esmongo.Manager[DeviceOnboardingToken],
) *DeviceOnboardingRepository {
	return &DeviceOnboardingRepository{manager: manager}
}

func (r *DeviceOnboardingRepository) Insert(
	ctx context.Context,
	token *DeviceOnboardingToken,
) error {
	return r.manager.InsertOne(ctx, token)
}

func (r *DeviceOnboardingRepository) FindByTokenHash(
	ctx context.Context,
	hash string,
) (*DeviceOnboardingToken, error) {
	var token DeviceOnboardingToken
	if err := r.manager.FindOne(ctx, bson.M{"token_hash": hash}, &token); err != nil {
		return nil, err
	}
	return &token, nil
}

// MarkUsed CAS-marks the token used; a false return means it was already
// consumed. Mirrors PasswordResetRepository.MarkUsed.
func (r *DeviceOnboardingRepository) MarkUsed(
	ctx context.Context,
	id string,
	purgeAt time.Time,
) (bool, error) {
	oid, err := esmongo.ParseObjectID(id)
	if err != nil {
		return false, err
	}

	matched, err := r.manager.UpdateMany(
		ctx,
		bson.M{"_id": oid, "used_at": nil},
		consumeUpdate(purgeAt),
	)
	if err != nil {
		return false, err
	}
	return matched > 0, nil
}

// InvalidateAllForUser marks every outstanding token of the user used. The
// credential flows call it before minting a new token so at most one token
// is redeemable at a time.
func (r *DeviceOnboardingRepository) InvalidateAllForUser(
	ctx context.Context,
	userID string,
	purgeAt time.Time,
) (int64, error) {
	oid, err := esmongo.ParseObjectID(userID)
	if err != nil {
		return 0, err
	}

	matched, err := r.manager.UpdateMany(
		ctx,
		bson.M{"user_id": oid, "used_at": nil},
		consumeUpdate(purgeAt),
	)
	if err != nil {
		return 0, err
	}
	return matched, nil
}
