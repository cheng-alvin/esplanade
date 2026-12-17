package service

import (
	"context"
	"errors"
	"time"

	"github.com/cheng-alvin/esplanade/server/auth"
	authrepo "github.com/cheng-alvin/esplanade/server/auth/repository"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
)

// Identities lists the user's linked authentication methods, read straight
// off the already-loaded document. Entries preserved as UnknownMethod are
// not reported.
func (s *AuthService) Identities(
	ctx context.Context,
	userID string,
) ([]authrepo.AuthMethodType, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	identities := make([]authrepo.AuthMethodType, 0, len(user.AuthMethods))
	for _, entry := range user.AuthMethods {
		if entry.AuthMethod == nil {
			return nil, auth.ErrNilAuthMethod
		}
		if methodType := entry.AuthMethod.Type(); knownMethodType(methodType) {
			identities = append(identities, methodType)
		}
	}
	return identities, nil
}

// UnlinkProvider removes a linked method. A provider that is not linked is a
// 404 even when the account has a single method; removing the only method is
// a 409. Removing the email method also invalidates outstanding reset
// tokens and discards any pending verification token with the method. No
// session revocation is needed: sessions authenticate the user, not the
// provider.
func (s *AuthService) UnlinkProvider(ctx context.Context, userID, provider string) error {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	methodType := authrepo.AuthMethodType(provider)
	if !knownMethodType(methodType) {
		return ErrUnsupportedProvider
	}

	linked := 0
	var target authrepo.AuthMethod
	for _, entry := range user.AuthMethods {
		if entry.AuthMethod == nil {
			return auth.ErrNilAuthMethod
		}
		entryType := entry.AuthMethod.Type()
		if !knownMethodType(entryType) {
			return ErrUnsupportedProvider
		}
		linked++
		if entryType == methodType {
			target = entry.AuthMethod
		}
	}
	if target == nil {
		return ErrProviderNotFound
	}
	if linked <= 1 {
		return ErrLastAuthMethod
	}

	if err := s.users.UnlinkAuthMethod(ctx, userID, target.Base().ID.Hex()); err != nil {
		return err
	}
	if methodType == authrepo.AuthMethodEmail {
		_, err := s.resetTokens.InvalidateAllForUser(
			ctx,
			userID,
			s.purgeDeadline(time.Now().UTC()),
		)
		return err
	}
	return nil
}

var knownMethodTypes = map[authrepo.AuthMethodType]struct{}{
	authrepo.AuthMethodEmail:  {},
	authrepo.AuthMethodGoogle: {},
}

func knownMethodType(t authrepo.AuthMethodType) bool {
	_, ok := knownMethodTypes[t]
	return ok
}
