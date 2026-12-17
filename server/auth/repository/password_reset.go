package repository

import (
	"context"
	"time"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// PasswordResetCollection is the Mongo collection holding single-use password
// reset tokens.
const PasswordResetCollection = "password_reset_tokens"

type PasswordResetToken struct {
	esmongo.BaseAudited `bson:",inline"`

	UserID    bson.ObjectID `bson:"user_id"`
	TokenHash string        `bson:"token_hash"`
	ExpiresAt time.Time     `bson:"expires_at"`
	UsedAt    *time.Time    `bson:"used_at,omitempty"`
}

func (PasswordResetToken) CollectionName() string { return PasswordResetCollection }

func (PasswordResetToken) Indexes() []mongo.IndexModel {
	return []mongo.IndexModel{
		{Keys: bson.D{{Key: "token_hash", Value: 1}}},
		{Keys: bson.D{{Key: "user_id", Value: 1}}},
		{
			Keys: bson.D{{Key: "purge_at", Value: 1}},
			Options: options.Index().
				SetExpireAfterSeconds(0),
		},
	}
}

// PasswordResetRepository queries the password reset tokens collection with
// typed filters.
type PasswordResetRepository struct {
	manager *esmongo.Manager[PasswordResetToken]
}

func NewPasswordResetRepository(
	manager *esmongo.Manager[PasswordResetToken],
) *PasswordResetRepository {
	return &PasswordResetRepository{manager: manager}
}

func (r *PasswordResetRepository) Insert(ctx context.Context, token *PasswordResetToken) error {
	return r.manager.InsertOne(ctx, token)
}

func (r *PasswordResetRepository) FindByTokenHash(
	ctx context.Context,
	hash string,
) (*PasswordResetToken, error) {
	var token PasswordResetToken
	if err := r.manager.FindOne(ctx, bson.M{"token_hash": hash}, &token); err != nil {
		return nil, err
	}
	return &token, nil
}

// MarkUsed CAS-marks the token used; a false return means it was already
// consumed. The nil filter value matches both missing and null used_at.
func (r *PasswordResetRepository) MarkUsed(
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

// InvalidateAllForUser marks every unused token of the user used, pulling each
// purge_at in to the provided time.
func (r *PasswordResetRepository) InvalidateAllForUser(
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

// consumeUpdate builds the $set document shared by MarkUsed and
// InvalidateAllForUser.
func consumeUpdate(purgeAt time.Time) bson.M {
	return bson.M{
		"$set": bson.M{
			"used_at":  time.Now().UTC(),
			"purge_at": purgeAt,
		},
	}
}
