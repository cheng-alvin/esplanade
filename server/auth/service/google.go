package service

import (
	"context"
	"errors"
	"strings"

	"github.com/cheng-alvin/esplanade/server/auth/providers/google"
	authrepo "github.com/cheng-alvin/esplanade/server/auth/repository"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
)

// GoogleLogin exchanges a verified Google ID token for a session. Identity
// comes from the sub claim; per R6 the email_verified claim is never gated
// on, and an unknown subject whose email matches an existing account is NOT
// auto-linked — the caller must sign in and link explicitly.
func (s *AuthService) GoogleLogin(
	ctx context.Context,
	idToken, deviceIdentifier, userAgent string,
) (*TokenPair, error) {
	identity, err := s.verifyGoogle(ctx, idToken)
	if err != nil {
		return nil, err
	}
	email := normalizeGoogleEmail(identity.Email)

	user, err := s.users.FindByGoogleSubject(ctx, identity.Subject)
	switch {
	case err == nil:
		return s.newSession(ctx, user, deviceIdentifier, userAgent)

	case !errors.Is(err, esmongo.ErrNotFound):
		return nil, err
	}

	if _, err := s.users.FindByEmail(ctx, email); err == nil {
		return nil, ErrLinkRequired
	} else if !errors.Is(err, esmongo.ErrNotFound) {
		return nil, err
	}

	user = &authrepo.User{
		Email:       email,
		DisplayName: googleDisplayName(identity.Name, email),
		AvatarURL:   picturePointer(identity.Picture),
		AuthMethods: []authrepo.AuthMethodBSON{
			{AuthMethod: &authrepo.GoogleMethod{
				Subject: identity.Subject,
				Email:   email,
				Picture: picturePointer(identity.Picture),
			}},
		},
	}
	if err := s.users.Insert(ctx, user); err != nil {
		if errors.Is(err, esmongo.ErrConflict) {
			// Re-resolve once: a concurrent sign-in or registration won the
			// unique index between the lookup and the insert.
			if existing, ferr := s.users.FindByGoogleSubject(ctx, identity.Subject); ferr == nil {
				return s.newSession(ctx, existing, deviceIdentifier, userAgent)
			}
			if _, ferr := s.users.FindByEmail(ctx, email); ferr == nil {
				return nil, ErrLinkRequired
			}
		}
		return nil, err
	}

	return s.newSession(ctx, user, deviceIdentifier, userAgent)
}

// LinkGoogle attaches a Google account to the authenticated user. Linking is
// only ever explicit (R6); the Google-reported email may differ from the
// account email and is kept on the Google method.
func (s *AuthService) LinkGoogle(ctx context.Context, userID, idToken string) error {
	identity, err := s.verifyGoogle(ctx, idToken)
	if err != nil {
		return err
	}
	email := normalizeGoogleEmail(identity.Email)

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	if existing := user.GoogleMethod(); existing != nil {
		if existing.Subject == identity.Subject {
			return nil
		}
		return ErrGoogleAlreadyLinked
	}

	if _, err := s.users.FindByGoogleSubject(ctx, identity.Subject); err == nil {
		return ErrGoogleAlreadyLinked
	} else if !errors.Is(err, esmongo.ErrNotFound) {
		return err
	}

	method := &authrepo.GoogleMethod{
		Subject: identity.Subject,
		Email:   email,
		Picture: picturePointer(identity.Picture),
	}
	if err := s.users.LinkAuthMethod(ctx, user.ID().Hex(), method); err != nil {
		if errors.Is(err, esmongo.ErrConflict) {
			return ErrGoogleAlreadyLinked
		}
		return err
	}
	return nil
}

// verifyGoogle verifies an ID token and maps token-level failures onto the
// API sentinel; infrastructure failures (discovery/network) propagate
// unchanged so they surface as a 500 rather than a credential rejection.
func (s *AuthService) verifyGoogle(
	ctx context.Context,
	rawIDToken string,
) (*google.Identity, error) {
	if rawIDToken == "" {
		return nil, ErrInvalidGoogleToken
	}
	identity, err := s.google.Verify(ctx, rawIDToken)
	if err != nil {
		if errors.Is(err, google.ErrTokenInvalid) {
			return nil, ErrInvalidGoogleToken
		}
		return nil, err
	}
	return identity, nil
}

// normalizeGoogleEmail canonicalises the address Google reports on an
// ID token: surrounding whitespace dropped, case folded.
func normalizeGoogleEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func googleDisplayName(name, email string) string {
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		return trimmed
	}
	return localPart(email)
}

func picturePointer(picture string) *string {
	if picture == "" {
		return nil
	}
	return &picture
}
