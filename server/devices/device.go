// Package devices resolves client-generated device identifiers to stable
// device document IDs for session linkage and manages user-owned devices.
//
// TODO: Track presence with last_seen_at and a heartbeat endpoint.
package devices

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"strings"
	"unicode/utf8"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const DeviceCollection = "devices"

const (
	// maxIdentifierLength keeps the compound unique index key (user_id +
	// identifier) well within Mongo's 1024-byte index entry limit.
	maxIdentifierLength = 256
	maxNameLength        = 128
	maxModelLength       = 64
	maxVersionLength     = 32
	maxCapabilities      = 16
)

const (
	PlatformIOS     = "ios"
	PlatformMacOS   = "macos"
	PlatformWindows = "windows"
	PlatformLinux   = "linux"
	PlatformAndroid = "android"
	PlatformOther   = "other"
)

const (
	CapabilityFileTransfer  = "file_transfer"
	CapabilityClipboardSync = "clipboard_sync"
	CapabilityStatus        = "status"
)

var (
	// ErrInvalidDeviceIdentifier indicates a device identifier failed validation.
	ErrInvalidDeviceIdentifier = errors.New("devices: invalid device identifier")

	// ErrInvalidDevice indicates device metadata failed validation.
	ErrInvalidDevice = errors.New("devices: invalid device")

	// ErrPublicKeySet indicates an attempt to replace a device identity key.
	ErrPublicKeySet = errors.New("devices: public key already set")
)

type Device struct {
	esmongo.BaseAudited `bson:",inline"`

	UserID       bson.ObjectID `bson:"user_id"`
	Identifier   string        `bson:"identifier"`
	Name         string        `bson:"name"`
	Platform     string        `bson:"platform"`
	Model        string        `bson:"model,omitempty"`
	OSVersion    string        `bson:"os_version,omitempty"`
	AppVersion   string        `bson:"app_version,omitempty"`
	Capabilities []string      `bson:"capabilities,omitempty"`
	PublicKey    string        `bson:"public_key,omitempty"`
}

type CreateInput struct {
	Identifier   string
	Name         string
	Platform     string
	Model        string
	OSVersion    string
	AppVersion   string
	Capabilities []string
	PublicKey    string
}

type Changes struct {
	Name         *string
	Platform     *string
	Model        *string
	OSVersion    *string
	AppVersion   *string
	Capabilities *[]string
	PublicKey    *string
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

func normalizeCreateInput(input CreateInput) (CreateInput, error) {
	identifier, err := ValidateIdentifier(input.Identifier)
	if err != nil {
		return CreateInput{}, err
	}
	name, err := normalizeName(input.Name)
	if err != nil {
		return CreateInput{}, err
	}
	if !validPlatform(input.Platform) {
		return CreateInput{}, ErrInvalidDevice
	}
	model, err := normalizeOptional(input.Model, maxModelLength)
	if err != nil {
		return CreateInput{}, err
	}
	osVersion, err := normalizeOptional(input.OSVersion, maxVersionLength)
	if err != nil {
		return CreateInput{}, err
	}
	appVersion, err := normalizeOptional(input.AppVersion, maxVersionLength)
	if err != nil {
		return CreateInput{}, err
	}
	capabilities, err := normalizeCapabilities(input.Capabilities)
	if err != nil {
		return CreateInput{}, err
	}
	if err := validatePublicKey(input.PublicKey); err != nil {
		return CreateInput{}, err
	}

	input.Identifier = identifier
	input.Name = name
	input.Model = model
	input.OSVersion = osVersion
	input.AppVersion = appVersion
	input.Capabilities = capabilities
	return input, nil
}

func normalizeName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return "", ErrInvalidDevice
	}
	return name, nil
}

func normalizeOptional(raw string, maxLength int) (string, error) {
	value := strings.TrimSpace(raw)
	if utf8.RuneCountInString(value) > maxLength {
		return "", ErrInvalidDevice
	}
	return value, nil
}

func validPlatform(platform string) bool {
	switch platform {
	case PlatformIOS, PlatformMacOS, PlatformWindows, PlatformLinux,
		PlatformAndroid, PlatformOther:
		return true
	default:
		return false
	}
}

func normalizeCapabilities(raw []string) ([]string, error) {
	seen := make(map[string]struct{}, len(raw))
	capabilities := make([]string, 0, len(raw))
	for _, capability := range raw {
		if !validCapability(capability) {
			return nil, ErrInvalidDevice
		}
		if _, ok := seen[capability]; ok {
			continue
		}
		seen[capability] = struct{}{}
		capabilities = append(capabilities, capability)
	}
	if len(capabilities) > maxCapabilities {
		return nil, ErrInvalidDevice
	}
	return capabilities, nil
}

func validCapability(capability string) bool {
	switch capability {
	case CapabilityFileTransfer, CapabilityClipboardSync, CapabilityStatus:
		return true
	default:
		return false
	}
}

func validatePublicKey(publicKey string) error {
	if publicKey == "" {
		return nil
	}
	decoded, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil || len(decoded) != ed25519.PublicKeySize {
		return ErrInvalidDevice
	}
	return nil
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
