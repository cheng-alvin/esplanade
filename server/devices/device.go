// Package devices resolves client-generated device identifiers to stable
// device document IDs for session linkage and records devices during onboarding.
package devices

import (
	"context"
	"errors"
	"strings"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const DeviceCollection = "devices"

// maxIdentifierLength keeps the compound unique index key (user_id +
// identifier) well within Mongo's 1024-byte index entry limit.
const maxIdentifierLength = 256

// ErrInvalidDeviceIdentifier indicates a device identifier failed validation.
var ErrInvalidDeviceIdentifier = errors.New("devices: invalid device identifier")

type Device struct {
	esmongo.BaseAudited `bson:",inline"`

	UserID     bson.ObjectID `bson:"user_id"`
	Identifier string        `bson:"identifier"`
}

func (Device) CollectionName() string { return DeviceCollection }

func (Device) Indexes() []mongo.IndexModel {
	return []mongo.IndexModel{{
		Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "identifier", Value: 1}},
		Options: options.Index().SetUnique(true),
	}}
}

func ValidateIdentifier(raw string) (string, error) {
	identifier := strings.TrimSpace(raw)
	if identifier == "" || len(identifier) > maxIdentifierLength {
		return "", ErrInvalidDeviceIdentifier
	}
	return identifier, nil
}

type Store struct {
	manager *esmongo.Manager[Device]
}

func NewStore(manager *esmongo.Manager[Device]) *Store {
	return &Store{manager: manager}
}

// FindDevice returns the ID of the user's non-deleted device with the supplied
// identifier. It never creates a device; an unknown identifier returns
// esmongo.ErrNotFound. Invalid identifiers return
// ErrInvalidDeviceIdentifier.
func (s *Store) FindDevice(
	ctx context.Context,
	userID bson.ObjectID,
	identifier string,
) (bson.ObjectID, error) {
	identifier, err := ValidateIdentifier(identifier)
	if err != nil {
		return bson.ObjectID{}, err
	}

	filter := bson.M{
		"user_id":    userID,
		"identifier": identifier,
		"deleted_at": bson.M{"$exists": false},
	}

	var found Device
	if err := s.manager.FindOne(ctx, filter, &found); err != nil {
		return bson.ObjectID{}, err
	}
	return found.ID(), nil
}

// RegisterDevice creates a device for the user during onboarding and returns
// its ID. A duplicate (user_id, identifier) returns esmongo.ErrConflict.
// Invalid identifiers return ErrInvalidDeviceIdentifier.
func (s *Store) RegisterDevice(
	ctx context.Context,
	userID bson.ObjectID,
	identifier string,
) (bson.ObjectID, error) {
	identifier, err := ValidateIdentifier(identifier)
	if err != nil {
		return bson.ObjectID{}, err
	}

	device := &Device{
		UserID:     userID,
		Identifier: identifier,
	}
	if err := s.manager.InsertOne(ctx, device); err != nil {
		return bson.ObjectID{}, err
	}
	return device.ID(), nil
}
