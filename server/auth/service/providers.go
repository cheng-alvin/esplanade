package service

import (
	"context"
	"errors"
	"time"

	autherr "github.com/cheng-alvin/esplanade/server/auth/errors"
	authrepo "github.com/cheng-alvin/esplanade/server/auth/repository"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
)

const (
	providerEmail  = "email"
	providerGoogle = "google"
)

// providerMethodType maps an API provider name to its stored auth method type.
func providerMethodType(provider string) (authrepo.AuthMethodType, bool) {
	switch provider {
	case providerEmail:
		return authrepo.AuthMethodPassword, true
	case providerGoogle:
		return authrepo.AuthMethodGoogle, true
	default:
		return "", false
	}
}

// providerName maps a stored auth method type to its API provider name.
func providerName(methodType authrepo.AuthMethodType) (string, bool) {
	switch methodType {
	case authrepo.AuthMethodPassword:
		return providerEmail, true
	case authrepo.AuthMethodGoogle:
		return providerGoogle, true
	default:
		return "", false
	}
}

// Identities lists the user's linked authentication methods, read straight
// off the already-loaded document.
func (s *AuthService) Identities(ctx context.Context, userID string) ([]Identity, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return nil, autherr.ErrUserNotFound
		}
		return nil, err
	}

	identities := make([]Identity, 0, len(user.AuthMethods))
	for _, entry := range user.AuthMethods {
		if entry.AuthMethod == nil {
			continue
		}
		provider, ok := providerName(entry.AuthMethod.Type())
		if !ok {
			continue
		}
		identities = append(identities, Identity{
			Provider:  provider,
			CreatedAt: entry.AuthMethod.Base().CreatedAt,
		})
	}
	return identities, nil
}

// UnlinkProvider removes a linked method. A provider that is not linked is a
// 404 even when the account has a single method; removing the only method is
// a 409. Removing the email method also invalidates outstanding reset tokens
// and discards any pending verification token with the method. No session
// revocation is needed: sessions authenticate the user, not the provider.
func (s *AuthService) UnlinkProvider(ctx context.Context, userID, provider string) error {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return autherr.ErrUserNotFound
		}
		return err
	}

	methodType, ok := providerMethodType(provider)
	if !ok {
		return autherr.ErrUnsupportedProvider
	}

	linked := 0
	var target authrepo.AuthMethod
	for _, entry := range user.AuthMethods {
		if entry.AuthMethod == nil {
			continue
		}
		if _, recognised := providerName(entry.AuthMethod.Type()); !recognised {
			continue
		}
		linked++
		if entry.AuthMethod.Type() == methodType {
			target = entry.AuthMethod
		}
	}
	if target == nil {
		return autherr.ErrProviderNotFound
	}
	if linked <= 1 {
		return autherr.ErrLastAuthMethod
	}

	if err := s.users.UnlinkAuthMethod(ctx, userID, target.Base().ID.Hex()); err != nil {
		return err
	}
	if provider == providerEmail {
		_, err := s.resetTokens.InvalidateAllForUser(ctx, userID, time.Now().UTC().Add(s.cfg.PurgeRetention))
		return err
	}
	return nil
}
