// Package devices resolves client-generated device identifiers to stable
// device document IDs for session linkage and records devices during onboarding.
package devices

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

const DeviceCollection = "devices"

// maxIdentifierLength keeps the compound unique index key (user_id +
// identifier) well within Mongo's 1024-byte index entry limit.
const maxIdentifierLength = 256

// ErrInvalidDeviceIdentifier indicates a device identifier failed validation.
var ErrInvalidDeviceIdentifier = errors.New("devices: invalid device identifier")

type Device struct {
	ObjectID  bson.ObjectID `bson:"_id,omitempty"`
	CreatedAt time.Time     `bson:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at"`
	DeletedAt *time.Time    `bson:"deleted_at,omitempty"`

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
	collection *mongo.Collection
}

func NewStore(collection *mongo.Collection) *Store {
	return &Store{collection: collection}
}

// TODO potentially need to be abstracted into the shared MongoDB primitive package

// FindDevice returns the ID of the user's non-deleted device with the supplied
// identifier. It never creates a device; an unknown identifier returns
// esmongo.ErrNotFound. Invalid identifiers return
// ErrInvalidDeviceIdentifier.
func (s *Store) FindDevice(ctx context.Context, userID bson.ObjectID, identifier string) (bson.ObjectID, error) {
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
	if err := s.collection.FindOne(ctx, filter).Decode(&found); err != nil {
		return bson.ObjectID{}, esmongo.TranslateError(err)
	}
	return found.ObjectID, nil
}

// RegisterDevice creates a device for the user during onboarding and returns
// its ID. A duplicate (user_id, identifier) returns esmongo.ErrConflict.
// Invalid identifiers return ErrInvalidDeviceIdentifier.
func (s *Store) RegisterDevice(ctx context.Context, userID bson.ObjectID, identifier string) (bson.ObjectID, error) {
	identifier, err := ValidateIdentifier(identifier)
	if err != nil {
		return bson.ObjectID{}, err
	}

	now := time.Now().UTC()
	device := &Device{
		ObjectID:   bson.NewObjectID(),
		CreatedAt:  now,
		UpdatedAt:  now,
		UserID:     userID,
		Identifier: identifier,
	}
	if _, err := s.collection.InsertOne(ctx, device); err != nil {
		return bson.ObjectID{}, esmongo.TranslateError(err)
	}
	return device.ObjectID, nil
}
