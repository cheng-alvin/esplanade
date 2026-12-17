// Package repository holds the auth domain's Mongo documents and typed
// queries. Data access builds on the shared Mongo primitives; filters are
// always built internally from typed parameters — never from raw client input.
package repository

import (
	"context"
	"time"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// UserCollection is the Mongo collection holding user documents.
const UserCollection = "users"

type User struct {
	esmongo.BaseAudited `bson:",inline"`

	Email       string  `bson:"email"`
	DisplayName string  `bson:"display_name"`
	AvatarURL   *string `bson:"avatar_url"`

	DeviceIDs   []string `bson:"device_ids,omitempty"`
	DeviceCount int      `bson:"device_count"`

	AuthMethods []AuthMethodBSON `bson:"auth_methods,omitempty"`
}

func (u *User) EmailMethod() *EmailMethod {
	for _, entry := range u.AuthMethods {
		if method, ok := entry.AuthMethod.(*EmailMethod); ok {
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

// HasVerifiedAuthMethod reports whether the user has a verified email
// method or a linked Google method, which counts as verified.
func (u *User) HasVerifiedAuthMethod() bool {
	for _, entry := range u.AuthMethods {
		switch method := entry.AuthMethod.(type) {
		case *GoogleMethod:
			return true
		case *EmailMethod:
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
	manager *esmongo.Manager[User]
}

func NewUserRepository(manager *esmongo.Manager[User]) *UserRepository {
	return &UserRepository{manager: manager}
}

func (r *UserRepository) Insert(ctx context.Context, user *User) error {
	now := time.Now().UTC()
	for _, entry := range user.AuthMethods {
		if err := prepareAuthMethod(entry.AuthMethod, now); err != nil {
			return err
		}
	}
	return r.manager.InsertOne(ctx, user)
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*User, error) {
	oid, err := esmongo.ParseObjectID(id)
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
// token on their email method.
func (r *UserRepository) FindByVerificationTokenHash(
	ctx context.Context,
	hash string,
) (*User, error) {
	return r.findOne(ctx, bson.M{"auth_methods.verification_token.token_hash": hash})
}

func (r *UserRepository) findOne(ctx context.Context, filter bson.M) (*User, error) {
	var user User
	if err := r.manager.FindOne(ctx, scoped(filter), &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// LinkAuthMethod pushes a new method onto the user's auth_methods array. The
// filter rejects a duplicate key or, for singleton kinds, a second entry of the
// same kind; both surface as esmongo.ErrConflict.
func (r *UserRepository) LinkAuthMethod(
	ctx context.Context,
	userID string,
	method AuthMethod,
) error {
	oid, err := esmongo.ParseObjectID(userID)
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

	res, err := r.manager.Collection().UpdateOne(ctx, scoped(filter), bson.M{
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
	uoid, err := esmongo.ParseObjectID(userID)
	if err != nil {
		return err
	}
	moid, err := esmongo.ParseObjectID(methodID)
	if err != nil {
		return err
	}

	res, err := r.manager.Collection().UpdateOne(ctx,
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

// SetPasswordHash replaces the email method's hash. A zero match means the
// user has no email method.
func (r *UserRepository) SetPasswordHash(
	ctx context.Context,
	userID, passwordHash string,
) error {
	oid, err := esmongo.ParseObjectID(userID)
	if err != nil {
		return err
	}

	return r.updateEmailMethod(ctx, oid, bson.M{
		"$set": bson.M{
			"auth_methods.$[m].hash": passwordHash,
			"updated_at":             time.Now().UTC(),
		},
	})
}

// updateEmailMethod applies update to the user's email auth-method entry.
// The array filter targets the entry by its discriminator, so callers
// only supply the update document (including any updated_at bump). A zero
// match means the user has no email method.
func (r *UserRepository) updateEmailMethod(
	ctx context.Context,
	oid bson.ObjectID,
	update bson.M,
) error {
	arrayFilters := []any{bson.M{"m.method": AuthMethodEmail}}
	opts := options.UpdateOne().SetArrayFilters(arrayFilters)

	res, err := r.manager.Collection().UpdateOne(
		ctx,
		scoped(bson.M{
			"_id":                 oid,
			"auth_methods.method": AuthMethodEmail,
		}),
		update,
		opts,
	)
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
	uoid, err := esmongo.ParseObjectID(userID)
	if err != nil {
		return err
	}
	moid, err := esmongo.ParseObjectID(methodID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	arrayFilters := []any{bson.M{"m.id": moid}}
	opts := options.UpdateOne().SetArrayFilters(arrayFilters)

	res, err := r.manager.Collection().UpdateOne(ctx,
		scoped(bson.M{"_id": uoid, "auth_methods.id": moid}),
		bson.M{"$set": bson.M{
			"auth_methods.$[m].last_used_at": now,
			"updated_at":                     now,
		}},
		opts)
	if err != nil {
		return esmongo.TranslateError(err)
	}
	if res.MatchedCount == 0 {
		return esmongo.ErrNotFound
	}
	return nil
}

// SetVerificationToken stores a pending verification token on the email
// method.
func (r *UserRepository) SetVerificationToken(
	ctx context.Context,
	userID string,
	tok *EmailVerificationToken,
) error {
	oid, err := esmongo.ParseObjectID(userID)
	if err != nil {
		return err
	}

	return r.updateEmailMethod(ctx, oid, bson.M{
		"$set": bson.M{
			"auth_methods.$[m].verification_token": tok,
			"updated_at":                           time.Now().UTC(),
		},
	})
}

// MarkEmailVerified marks the email method verified and clears its pending
// token.
func (r *UserRepository) MarkEmailVerified(
	ctx context.Context,
	userID string,
) error {
	oid, err := esmongo.ParseObjectID(userID)
	if err != nil {
		return err
	}

	return r.updateEmailMethod(ctx, oid, bson.M{
		"$set": bson.M{
			"auth_methods.$[m].verified": true,
			"updated_at":                 time.Now().UTC(),
		},
		"$unset": bson.M{
			"auth_methods.$[m].verification_token": "",
		},
	})
}
