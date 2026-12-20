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
	maxNameLength       = 128
	maxModelLength      = 64
	maxVersionLength    = 32
	maxCapabilities     = 16
)

// Platform enumerates the platforms a device can report.
type Platform string

const (
	PlatformIOS     Platform = "ios"
	PlatformMacOS   Platform = "macos"
	PlatformWindows Platform = "windows"
	PlatformLinux   Platform = "linux"
	PlatformAndroid Platform = "android"
	PlatformOther   Platform = "other"
)

// Capability enumerates the features a device can advertise.
type Capability string

const (
	CapabilityFileTransfer  Capability = "file_transfer"
	CapabilityClipboardSync Capability = "clipboard_sync"
	CapabilityStatus        Capability = "status"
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
	Platform     Platform     `bson:"platform"`
	Model        string        `bson:"model,omitempty"`
	OSVersion    string        `bson:"os_version,omitempty"`
	AppVersion   string        `bson:"app_version,omitempty"`
	Capabilities []Capability `bson:"capabilities,omitempty"`
	PublicKey    string        `bson:"public_key,omitempty"`
}

type CreateInput struct {
	Identifier   string
	Name         string
	Platform     Platform
	Model        string
	OSVersion    string
	AppVersion   string
	Capabilities []Capability
	PublicKey    string
}

// Changes is the mutable subset of Device; platform and model are fixed at
// registration.
type Changes struct {
	Name         *string
	OSVersion    *string
	AppVersion   *string
	Capabilities *[]Capability
	PublicKey    *string
}

func (Device) CollectionName() string { return DeviceCollection }

func (Device) Indexes() []mongo.IndexModel {
	return []mongo.IndexModel{{
		Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "identifier", Value: 1}},
		Options: options.Index().SetUnique(true),
	}}
}

// ValidateIdentifier trims and validates a client-generated device identifier.
func ValidateIdentifier(raw string) (string, error) {
	identifier := strings.TrimSpace(raw)
	if identifier == "" || len(identifier) > maxIdentifierLength {
		return "", ErrInvalidDeviceIdentifier
	}
	return identifier, nil
}

// normalizer validates device fields in sequence and keeps the first error so
// callers can normalize a whole input without per-field error checks.
type normalizer struct {
	err error
}

// identifier trims and validates a device identifier.
func (n *normalizer) identifier(raw string) string {
	if n.err != nil {
		return ""
	}
	identifier, err := ValidateIdentifier(raw)
	if err != nil {
		n.err = err
		return ""
	}
	return identifier
}

// required trims raw and requires a non-empty value of at most maxLength runes.
func (n *normalizer) required(raw string, maxLength int) string {
	value := n.optional(raw, maxLength)
	if n.err == nil && value == "" {
		n.err = ErrInvalidDevice
	}
	return value
}

// optional trims raw and allows an empty value of at most maxLength runes.
func (n *normalizer) optional(raw string, maxLength int) string {
	if n.err != nil {
		return ""
	}
	value := strings.TrimSpace(raw)
	if utf8.RuneCountInString(value) > maxLength {
		n.err = ErrInvalidDevice
		return ""
	}
	return value
}

// platform requires one of the known platform values.
func (n *normalizer) platform(raw Platform) Platform {
	if n.err != nil {
		return ""
	}
	if !validPlatform(raw) {
		n.err = ErrInvalidDevice
		return ""
	}
	return raw
}

// capabilities validates and deduplicates capability values.
func (n *normalizer) capabilities(raw []Capability) []Capability {
	if n.err != nil {
		return nil
	}
	seen := make(map[Capability]struct{}, len(raw))
	unique := make([]Capability, 0, len(raw))
	for _, capability := range raw {
		if !validCapability(capability) {
			n.err = ErrInvalidDevice
			return nil
		}
		if _, ok := seen[capability]; !ok {
			seen[capability] = struct{}{}
			unique = append(unique, capability)
		}
	}
	if len(unique) > maxCapabilities {
		n.err = ErrInvalidDevice
		return nil
	}
	return unique
}

// publicKey validates an optional base64 Ed25519 public key.
func (n *normalizer) publicKey(raw string) string {
	if n.err != nil {
		return ""
	}
	if raw == "" {
		return ""
	}
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(decoded) != ed25519.PublicKeySize {
		n.err = ErrInvalidDevice
		return ""
	}
	return raw
}

func validPlatform(platform Platform) bool {
	switch platform {
	case PlatformIOS, PlatformMacOS, PlatformWindows, PlatformLinux,
		PlatformAndroid, PlatformOther:
		return true
	default:
		return false
	}
}

func validCapability(capability Capability) bool {
	switch capability {
	case CapabilityFileTransfer, CapabilityClipboardSync, CapabilityStatus:
		return true
	default:
		return false
	}
}

func normalizeCreateInput(input CreateInput) (CreateInput, error) {
	n := &normalizer{}
	input.Identifier = n.identifier(input.Identifier)
	input.Name = n.required(input.Name, maxNameLength)
	input.Platform = n.platform(input.Platform)
	input.Model = n.optional(input.Model, maxModelLength)
	input.OSVersion = n.optional(input.OSVersion, maxVersionLength)
	input.AppVersion = n.optional(input.AppVersion, maxVersionLength)
	input.Capabilities = n.capabilities(input.Capabilities)
	input.PublicKey = n.publicKey(input.PublicKey)
	return input, n.err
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
