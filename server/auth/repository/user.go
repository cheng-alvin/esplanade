// Package repository holds the auth domain's Mongo documents and typed
// queries. Queries call the mongo-driver directly; filters are always built
// internally from typed parameters — never from raw client input.
package repository

import (
	"context"
	"time"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

/// ------------------------------------------------------------------

// TODO ensue MongoDB calls within this file is updated with new changes
// to the repository package as seen in the recent PR (already merged)

// TODO this file repository **has not** been reviewed completely

/// ------------------------------------------------------------------

// UserCollection is the Mongo collection holding user documents.
const UserCollection = "users"

type User struct {
	ObjectID    bson.ObjectID `bson:"_id"`
	Email       string        `bson:"email"`
	DisplayName string        `bson:"display_name"`
	AvatarURL   *string       `bson:"avatar_url"`

	DeviceIDs   []string `bson:"device_ids,omitempty"`
	DeviceCount int      `bson:"device_count"`

	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`

	AuthMethods []AuthMethodBSON `bson:"auth_methods,omitempty"`
}

// User carries its audit fields directly so the persisted schema matches the
// design exactly.
func (u *User) SetID(id bson.ObjectID)   { u.ObjectID = id }
func (u *User) ID() bson.ObjectID        { return u.ObjectID }
func (u *User) SetCreatedAt(t time.Time) { u.CreatedAt = t }
func (u *User) SetUpdatedAt(t time.Time) { u.UpdatedAt = t }

func (u *User) PasswordMethod() *PasswordMethod {
	for _, entry := range u.AuthMethods {
		if method, ok := entry.AuthMethod.(*PasswordMethod); ok {
			return method
		}
	}
	return nil
}

func (u *User) GoogleMethod() *GoogleMethod {
	for _, entry := range u.AuthMethods {
		if method, ok := entry.AuthMethod.(*GoogleMethod); ok {
			return method
		}
	}
	return nil
}

// HasVerifiedAuthMethod reports whether the user has a verified password
// method or a linked Google method, which counts as verified.
func (u *User) HasVerifiedAuthMethod() bool {
	for _, entry := range u.AuthMethods {
		switch method := entry.AuthMethod.(type) {
		case *GoogleMethod:
			return true
		case *PasswordMethod:
			if method.Base().Verified {
				return true
			}
		}
	}
	return false
}

func (User) CollectionName() string { return UserCollection }

func (User) Indexes() []mongo.IndexModel {
	return []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		{
			Keys: bson.D{{Key: "auth_methods.key", Value: 1}},
			Options: options.Index().SetUnique(true).
				SetPartialFilterExpression(bson.M{"auth_methods.key": bson.M{"$exists": true}}),
		},
		{
			Keys:    bson.D{{Key: "auth_methods.verification_token.token_hash", Value: 1}},
			Options: options.Index().SetSparse(true),
		},
	}
}

// UserRepository queries the users collection with typed filters. The
// duplicate-key error from the unique email / auth-method key indexes surfaces
// as esmongo.ErrConflict via TranslateError.
type UserRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(collection *mongo.Collection) *UserRepository {
	return &UserRepository{collection: collection}
}

func (r *UserRepository) Insert(ctx context.Context, user *User) error {
	user.SetID(bson.NewObjectID())
	now := time.Now().UTC()
	user.SetCreatedAt(now)
	user.SetUpdatedAt(now)
	for _, entry := range user.AuthMethods {
		if err := prepareAuthMethod(entry.AuthMethod, now); err != nil {
			return err
		}
	}
	if _, err := r.collection.InsertOne(ctx, user); err != nil {
		return esmongo.TranslateError(err)
	}
	return nil
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*User, error) {
	oid, err := objectID(id)
	if err != nil {
		return nil, err
	}
	return r.findOne(ctx, bson.M{"_id": oid})
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	return r.findOne(ctx, bson.M{"email": email})
}

// FindByAuthMethodKey looks up the user owning a globally unique method key,
// such as GoogleAuthMethodKey(subject).
func (r *UserRepository) FindByAuthMethodKey(ctx context.Context, key string) (*User, error) {
	return r.findOne(ctx, bson.M{"auth_methods.key": key})
}

// FindByGoogleSubject looks up the user owning a Google subject.
func (r *UserRepository) FindByGoogleSubject(ctx context.Context, subject string) (*User, error) {
	return r.FindByAuthMethodKey(ctx, GoogleAuthMethodKey(subject))
}

// FindByVerificationTokenHash looks up the user with a pending verification
// token on their password method.
func (r *UserRepository) FindByVerificationTokenHash(ctx context.Context, hash string) (*User, error) {
	return r.findOne(ctx, bson.M{"auth_methods.verification_token.token_hash": hash})
}

func (r *UserRepository) findOne(ctx context.Context, filter bson.M) (*User, error) {
	var user User
	if err := r.collection.FindOne(ctx, scoped(filter)).Decode(&user); err != nil {
		return nil, esmongo.TranslateError(err)
	}
	return &user, nil
}

// LinkAuthMethod pushes a new method onto the user's auth_methods array. The
// filter rejects a duplicate key or, for singleton kinds, a second entry of the
// same kind; both surface as esmongo.ErrConflict.
func (r *UserRepository) LinkAuthMethod(ctx context.Context, userID string, method AuthMethod) error {
	oid, err := objectID(userID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	if err := prepareAuthMethod(method, now); err != nil {
		return err
	}

	filter := bson.M{"_id": oid}
	guards := make([]bson.M, 0, 2)
	kind := method.Type()
	if singletonAuthMethod(kind) {
		guards = append(guards, bson.M{
			"auth_methods": bson.M{"$elemMatch": bson.M{"method": kind}},
		})
	}
	if key := method.Base().Key; key != "" {
		guards = append(guards, bson.M{
			"auth_methods": bson.M{"$elemMatch": bson.M{"key": key}},
		})
	}
	if len(guards) > 0 {
		filter["$nor"] = guards
	}

	res, err := r.collection.UpdateOne(ctx, scoped(filter), bson.M{
		"$push": bson.M{"auth_methods": AuthMethodBSON{AuthMethod: method}},
		"$set":  bson.M{"updated_at": now},
	})
	if err != nil {
		return esmongo.TranslateError(err)
	}
	if res.MatchedCount == 0 {
		return esmongo.ErrConflict
	}
	return nil
}

// UnlinkAuthMethod pulls the entry with the given id. A zero match means the
// user is missing or the array has only one entry; a match with no modification
// means the id is not present. The update deliberately does not touch
// updated_at: any other change would hide the no-such-entry case.
func (r *UserRepository) UnlinkAuthMethod(ctx context.Context, userID, methodID string) error {
	uoid, err := objectID(userID)
	if err != nil {
		return err
	}
	moid, err := objectID(methodID)
	if err != nil {
		return err
	}

	res, err := r.collection.UpdateOne(ctx,
		scoped(bson.M{"_id": uoid, "auth_methods.1": bson.M{"$exists": true}}),
		bson.M{"$pull": bson.M{"auth_methods": bson.M{"id": moid}}})
	if err != nil {
		return esmongo.TranslateError(err)
	}
	if res.MatchedCount == 0 {
		return esmongo.ErrConflict
	}
	if res.ModifiedCount == 0 {
		return esmongo.ErrNotFound
	}
	return nil
}

// SetPasswordHash replaces the password method's hash. A zero match means the
// user has no password method.
func (r *UserRepository) SetPasswordHash(ctx context.Context, userID, passwordHash string) error {
	oid, err := objectID(userID)
	if err != nil {
		return err
	}

	res, err := r.collection.UpdateOne(ctx,
		scoped(bson.M{"_id": oid, "auth_methods.method": AuthMethodPassword}),
		bson.M{"$set": bson.M{
			"auth_methods.$[m].hash": passwordHash,
			"updated_at":             time.Now().UTC(),
		}},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"m.method": AuthMethodPassword}}))
	if err != nil {
		return esmongo.TranslateError(err)
	}
	if res.MatchedCount == 0 {
		return esmongo.ErrNotFound
	}
	return nil
}

// TouchAuthMethod records a successful sign-in on the entry with the given id.
func (r *UserRepository) TouchAuthMethod(ctx context.Context, userID, methodID string) error {
	uoid, err := objectID(userID)
	if err != nil {
		return err
	}
	moid, err := objectID(methodID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	res, err := r.collection.UpdateOne(ctx,
		scoped(bson.M{"_id": uoid, "auth_methods.id": moid}),
		bson.M{"$set": bson.M{
			"auth_methods.$[m].last_used_at": now,
			"updated_at":                     now,
		}},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"m.id": moid}}))
	if err != nil {
		return esmongo.TranslateError(err)
	}
	if res.MatchedCount == 0 {
		return esmongo.ErrNotFound
	}
	return nil
}

// SetVerificationToken stores a pending verification token on the password
// method.
func (r *UserRepository) SetVerificationToken(ctx context.Context, userID string, tok *EmailVerificationToken) error {
	oid, err := objectID(userID)
	if err != nil {
		return err
	}

	res, err := r.collection.UpdateOne(ctx,
		scoped(bson.M{"_id": oid, "auth_methods.method": AuthMethodPassword}),
		bson.M{"$set": bson.M{
			"auth_methods.$[m].verification_token": tok,
			"updated_at":                           time.Now().UTC(),
		}},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"m.method": AuthMethodPassword}}))
	if err != nil {
		return esmongo.TranslateError(err)
	}
	if res.MatchedCount == 0 {
		return esmongo.ErrNotFound
	}
	return nil
}

// MarkEmailVerified marks the password method verified and clears its pending
// token.
func (r *UserRepository) MarkEmailVerified(ctx context.Context, userID string) error {
	oid, err := objectID(userID)
	if err != nil {
		return err
	}

	res, err := r.collection.UpdateOne(ctx,
		scoped(bson.M{"_id": oid, "auth_methods.method": AuthMethodPassword}),
		bson.M{
			"$set":   bson.M{"auth_methods.$[m].verified": true, "updated_at": time.Now().UTC()},
			"$unset": bson.M{"auth_methods.$[m].verification_token": ""},
		},
		options.UpdateOne().SetArrayFilters([]any{bson.M{"m.method": AuthMethodPassword}}))
	if err != nil {
		return esmongo.TranslateError(err)
	}
	if res.MatchedCount == 0 {
		return esmongo.ErrNotFound
	}
	return nil
}
