package devices

import (
	"context"
	"errors"
	"time"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Create registers a device or resurrects its soft-deleted document so the
// stable device ID survives re-registration.
func (s *Store) Create(
	ctx context.Context,
	userID bson.ObjectID,
	input CreateInput,
) (*Device, error) {
	input, err := normalizeCreateInput(input)
	if err != nil {
		return nil, err
	}

	device, err := s.resurrect(ctx, userID, input)
	if err == nil || !errors.Is(err, esmongo.ErrNotFound) {
		return device, err
	}

	device = &Device{
		UserID:       userID,
		Identifier:   input.Identifier,
		Name:         input.Name,
		Platform:     input.Platform,
		Model:        input.Model,
		OSVersion:    input.OSVersion,
		AppVersion:   input.AppVersion,
		Capabilities: input.Capabilities,
		PublicKey:    input.PublicKey,
	}
	if err := s.manager.InsertOne(ctx, device); err != nil {
		if !errors.Is(err, esmongo.ErrConflict) {
			return nil, err
		}

		// A concurrent writer won the unique-key race; it may have inserted an
		// already-deleted document that this call can still resurrect.
		resurrected, resurrectErr := s.resurrect(ctx, userID, input)
		if errors.Is(resurrectErr, esmongo.ErrNotFound) {
			return nil, err
		}
		return resurrected, resurrectErr
	}
	return device, nil
}

func (s *Store) resurrect(
	ctx context.Context,
	userID bson.ObjectID,
	input CreateInput,
) (*Device, error) {
	filter := deletedDeviceFilter(userID, input.Identifier)
	if input.PublicKey != "" {
		guardEmptyPublicKey(filter)
	}

	set := bson.M{
		"name":       input.Name,
		"platform":   input.Platform,
		"updated_at": time.Now().UTC(),
	}
	unset := bson.M{"deleted_at": ""}
	setOptional(set, unset, "model", input.Model)
	setOptional(set, unset, "os_version", input.OSVersion)
	setOptional(set, unset, "app_version", input.AppVersion)
	setOptionalCapabilities(set, unset, "capabilities", input.Capabilities)
	if input.PublicKey != "" {
		set["public_key"] = input.PublicKey
	}

	device, err := s.findOneAndUpdate(ctx, filter, updateDocument(set, unset))
	if input.PublicKey == "" || !errors.Is(err, esmongo.ErrNotFound) {
		return device, err
	}

	var existing Device
	lookupErr := s.manager.FindOne(
		ctx,
		deletedDeviceFilter(userID, input.Identifier),
		&existing,
	)
	if lookupErr == nil && existing.PublicKey != "" {
		return nil, ErrPublicKeySet
	}
	if lookupErr != nil && !errors.Is(lookupErr, esmongo.ErrNotFound) {
		return nil, lookupErr
	}
	return nil, err
}

// findOneAndUpdate runs an update and returns the post-update document, with
// driver errors translated to package sentinels.
func (s *Store) findOneAndUpdate(
	ctx context.Context,
	filter, update bson.M,
) (*Device, error) {
	var device Device
	if err := s.manager.Collection().FindOneAndUpdate(
		ctx,
		filter,
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&device); err != nil {
		return nil, esmongo.TranslateError(err)
	}
	return &device, nil
}

// ListByUser returns up to limit active devices in ascending ID order. A zero
// afterID starts at the beginning; otherwise results start after that ID.
func (s *Store) ListByUser(
	ctx context.Context,
	userID, afterID bson.ObjectID,
	limit int64,
) ([]Device, error) {
	if limit < 1 {
		return nil, ErrInvalidDevice
	}
	filter := bson.M{
		"user_id":    userID,
		"deleted_at": bson.M{"$exists": false},
	}
	if afterID != (bson.ObjectID{}) {
		filter["_id"] = bson.M{"$gt": afterID}
	}

	cursor, err := s.manager.Collection().Find(
		ctx,
		filter,
		options.Find().
			SetSort(bson.D{{Key: "_id", Value: 1}}).
			SetLimit(limit),
	)
	if err != nil {
		return nil, esmongo.TranslateError(err)
	}
	var found []Device
	if err := cursor.All(ctx, &found); err != nil {
		return nil, esmongo.TranslateError(err)
	}
	return found, nil
}

func (s *Store) GetByID(
	ctx context.Context,
	userID, deviceID bson.ObjectID,
) (*Device, error) {
	var device Device
	if err := s.manager.FindOne(ctx, ownedActive(userID, deviceID), &device); err != nil {
		return nil, err
	}
	return &device, nil
}

// optionalField normalizes the optional change into set, or unsets the field
// when the change clears the value.
func (n *normalizer) optionalField(
	set, unset bson.M,
	key string,
	value *string,
	maxLength int,
) {
	if value == nil {
		return
	}
	normalized := n.optional(*value, maxLength)
	if n.err != nil {
		return
	}
	setOptional(set, unset, key, normalized)
}

// capabilitiesField normalizes the capabilities change into set, or unsets the
// field when no capabilities remain.
func (n *normalizer) capabilitiesField(set, unset bson.M, key string, value *[]Capability) {
	if value == nil {
		return
	}
	capabilities := n.capabilities(*value)
	if n.err != nil {
		return
	}
	setOptionalCapabilities(set, unset, key, capabilities)
}

// publicKeyField validates the public key change into set, or unsets the field
// when the change clears the value.
func (n *normalizer) publicKeyField(set, unset bson.M, key string, value *string) {
	if value == nil {
		return
	}
	publicKey := n.publicKey(*value)
	if n.err != nil {
		return
	}
	setOptional(set, unset, key, publicKey)
}

// Update applies present changes atomically. Public keys can only be set when
// the stored key is absent or empty.
func (s *Store) Update(
	ctx context.Context,
	userID, deviceID bson.ObjectID,
	changes Changes,
) (*Device, error) {
	n := &normalizer{}
	set := bson.M{"updated_at": time.Now().UTC()}
	unset := bson.M{}
	if changes.Name != nil {
		set["name"] = n.required(*changes.Name, maxNameLength)
	}
	if changes.Platform != nil {
		set["platform"] = n.platform(*changes.Platform)
	}
	n.optionalField(set, unset, "model", changes.Model, maxModelLength)
	n.optionalField(set, unset, "os_version", changes.OSVersion, maxVersionLength)
	n.optionalField(set, unset, "app_version", changes.AppVersion, maxVersionLength)
	n.capabilitiesField(set, unset, "capabilities", changes.Capabilities)
	n.publicKeyField(set, unset, "public_key", changes.PublicKey)
	if n.err != nil {
		return nil, n.err
	}

	filter := ownedActive(userID, deviceID)
	if changes.PublicKey != nil {
		guardEmptyPublicKey(filter)
	}

	device, err := s.findOneAndUpdate(ctx, filter, updateDocument(set, unset))
	if err == nil {
		return device, nil
	}
	if changes.PublicKey == nil || !errors.Is(err, esmongo.ErrNotFound) {
		return nil, err
	}

	existing, lookupErr := s.GetByID(ctx, userID, deviceID)
	if lookupErr != nil {
		return nil, lookupErr
	}
	if existing.PublicKey != "" {
		return nil, ErrPublicKeySet
	}
	return nil, err
}

func (s *Store) SoftDelete(
	ctx context.Context,
	userID, deviceID bson.ObjectID,
) error {
	now := time.Now().UTC()
	return s.manager.UpdateOne(ctx, ownedActive(userID, deviceID), bson.M{
		"$set": bson.M{
			"deleted_at": now,
			"updated_at": now,
		},
	})
}

func ownedActive(userID, deviceID bson.ObjectID) bson.M {
	return bson.M{
		"_id":        deviceID,
		"user_id":    userID,
		"deleted_at": bson.M{"$exists": false},
	}
}

func deletedDeviceFilter(userID bson.ObjectID, identifier string) bson.M {
	return bson.M{
		"user_id":    userID,
		"identifier": identifier,
		"deleted_at": bson.M{"$exists": true},
	}
}

func guardEmptyPublicKey(filter bson.M) {
	filter["$or"] = []bson.M{
		{"public_key": bson.M{"$exists": false}},
		{"public_key": ""},
	}
}

func setOptional(set, unset bson.M, key, value string) {
	if value == "" {
		unset[key] = ""
		return
	}
	set[key] = value
}

func setOptionalCapabilities(set, unset bson.M, key string, capabilities []Capability) {
	if len(capabilities) == 0 {
		unset[key] = ""
		return
	}
	set[key] = capabilities
}

func updateDocument(set, unset bson.M) bson.M {
	update := bson.M{"$set": set}
	if len(unset) > 0 {
		update["$unset"] = unset
	}
	return update
}
