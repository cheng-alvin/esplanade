package service

import (
	"context"
	"errors"
	"time"

	"github.com/cheng-alvin/esplanade/server/auth"
	emailprovider "github.com/cheng-alvin/esplanade/server/auth/providers/email"
	authrepo "github.com/cheng-alvin/esplanade/server/auth/repository"
	"github.com/cheng-alvin/esplanade/server/auth/token"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"github.com/cheng-alvin/esplanade/server/devices"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// newSession resolves the caller's device, stores the refresh-token session,
// and returns the access/refresh pair. Omitting deviceIdentifier explicitly
// requests onboarding: no lookup is performed and an onboarding token is
// returned instead. A supplied identifier must resolve to an existing device;
// an unknown identifier is rejected as invalid credentials.
func (s *AuthService) newSession(
	ctx context.Context,
	user *authrepo.User,
	deviceIdentifier, userAgent string,
) (*AuthResult, error) {
	if deviceIdentifier == "" {
		required, mintErr := s.mintOnboardingToken(ctx, user)
		if mintErr != nil {
			return nil, mintErr
		}
		return &AuthResult{Onboarding: required}, nil
	}

	deviceID, err := s.devices.FindDevice(ctx, user.ID(), deviceIdentifier)
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return nil, auth.ErrInvalidCredentials
		}
		return nil, err
	}

	pair, err := s.issueSession(ctx, user, deviceID, userAgent)
	if err != nil {
		return nil, err
	}
	return &AuthResult{TokenPair: pair}, nil
}

// issueSession stores a refresh-token session for the user/device and issues
// the access/refresh pair.
func (s *AuthService) issueSession(
	ctx context.Context,
	user *authrepo.User,
	deviceID bson.ObjectID,
	userAgent string,
) (*TokenPair, error) {
	raw, err := token.Generate()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	expiresAt := now.Add(s.cfg.RefreshTokenTTL)
	session := &authrepo.Session{
		UserID:           user.ID(),
		DeviceID:         deviceID,
		RefreshTokenHash: token.Hash(raw),
		UserAgent:        userAgent,
		IssuedAt:         now,
		LastRefreshedAt:  now,
		ExpiresAt:        expiresAt,
	}
	session.PurgeAt = s.purgeDeadline(expiresAt)
	if err := s.sessions.Insert(ctx, session); err != nil {
		return nil, err
	}

	return s.issuePair(user, deviceID.Hex(), raw)
}

// issuePair signs an access token for the user/device and pairs it with the
// supplied refresh token.
func (s *AuthService) issuePair(
	user *authrepo.User,
	deviceID, refreshToken string,
) (*TokenPair, error) {
	access, expiresIn, err := s.issuer.Issue(
		user.ID().Hex(),
		user.Email,
		deviceID,
	)
	if err != nil {
		return nil, err
	}
	pair := &TokenPair{
		AccessToken:  access,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
	}
	return pair, nil
}

// Register creates an email/password account, stores the pending verification
// token on the same document (single write), dispatches the verification
// email, and signs the new device in.
func (s *AuthService) Register(
	ctx context.Context,
	email, password, deviceIdentifier, userAgent string,
) (*AuthResult, error) {
	normalized, err := emailprovider.NormalizeEmail(email)
	if err != nil {
		return nil, err
	}
	if err := emailprovider.ValidatePassword(password); err != nil {
		return nil, err
	}
	if deviceIdentifier != "" {
		if _, err := devices.ValidateIdentifier(deviceIdentifier); err != nil {
			return nil, err
		}
	}

	if _, err := s.users.FindByEmail(ctx, normalized); err == nil {
		return nil, ErrUserExists
	} else if !errors.Is(err, esmongo.ErrNotFound) {
		return nil, err
	}
	if deviceIdentifier != "" {
		return nil, auth.ErrInvalidCredentials
	}

	passwordHash, err := emailprovider.HashPassword(password)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	rawToken, verification, err := s.newVerificationToken(now)
	if err != nil {
		return nil, err
	}

	user := &authrepo.User{
		Email:       normalized,
		DisplayName: localPart(normalized),
		AuthMethods: []authrepo.AuthMethodBSON{
			{AuthMethod: &authrepo.EmailMethod{
				Hash:              passwordHash,
				VerificationToken: verification,

				Verified: false, // Explictly set to false to avoid zero-value ambiguity
			}},
		},
	}
	if err := s.users.Insert(ctx, user); err != nil {
		if errors.Is(err, esmongo.ErrConflict) {
			return nil, ErrUserExists
		}
		return nil, err
	}

	s.sendVerificationEmail(ctx, user.Email, rawToken)
	return s.newSession(ctx, user, deviceIdentifier, userAgent)
}

// Login verifies email/password credentials. Unknown accounts, accounts
// without an email method, and wrong passwords all return the same sentinel;
// a dummy hash verification equalizes timing. A valid password for an
// unverified email address does not issue a session.
func (s *AuthService) Login(
	ctx context.Context,
	email, password, deviceIdentifier, userAgent string,
) (*AuthResult, error) {
	normalized, err := emailprovider.NormalizeEmail(email)
	if err != nil {
		return nil, err
	}

	user, err := s.users.FindByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			emailprovider.VerifyPassword(password, s.dummyHash)
			return nil, auth.ErrInvalidCredentials
		}
		return nil, err
	}
	method := user.EmailMethod()
	if method == nil {
		emailprovider.VerifyPassword(password, s.dummyHash)
		return nil, auth.ErrInvalidCredentials
	}
	if !emailprovider.VerifyPassword(password, method.Hash) {
		return nil, auth.ErrInvalidCredentials
	}
	if !method.Verified {
		return nil, ErrEmailNotVerified
	}

	return s.newSession(ctx, user, deviceIdentifier, userAgent)
}

// Refresh rotates the refresh token: the presented token's hash must match
// the session's current hash, validity is checked explicitly (revocation and
// expiry), the rotation is a CAS so a concurrent refresh cannot mint two
// current tokens, and any replay of a rotated-out token revokes every session
// of the user.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	hash := token.Hash(refreshToken)
	now := time.Now().UTC()

	session, err := s.sessions.FindByRefreshTokenHash(ctx, hash)
	switch {
	case err == nil:
		if session.RevokedAt != nil || !session.ExpiresAt.After(now) {
			return nil, ErrTokenInvalid
		}

		user, err := s.users.FindByID(ctx, session.UserID.Hex())
		if err != nil {
			if !errors.Is(err, esmongo.ErrNotFound) {
				return nil, err
			}
			_ = s.sessions.Revoke(
				ctx,
				session.ID().Hex(),
				authrepo.RevokedReasonUserInactive,
				s.purgeDeadline(now),
			)
			return nil, ErrTokenInvalid
		}

		newRaw, err := token.Generate()
		if err != nil {
			return nil, err
		}
		expiresAt := now.Add(s.cfg.RefreshTokenTTL)
		ok, err := s.sessions.Rotate(
			ctx,
			session.ID().Hex(),
			hash,
			token.Hash(newRaw),
			expiresAt,
			s.purgeDeadline(expiresAt),
		)
		if err != nil {
			return nil, err
		}
		if !ok {
			// A concurrent refresh won the CAS; classify the presented
			// token against the rotation history like any other replay.
			return nil, s.handleReuseDetection(ctx, hash)
		}
		return s.issuePair(user, session.DeviceID.Hex(), newRaw)

	case errors.Is(err, esmongo.ErrNotFound):
		return nil, s.handleReuseDetection(ctx, hash)

	default:
		return nil, err
	}
}

// handleReuseDetection treats a rotated-out token presented again as
// interception, so the implicated session and all of the user's other
// sessions are revoked before the 401 is returned. Revocation errors must not
// mask the 401.
func (s *AuthService) handleReuseDetection(ctx context.Context, hash string) error {
	session, err := s.sessions.FindByPreviousTokenHash(ctx, hash)
	if err != nil {
		return ErrTokenInvalid
	}

	purgeAt := s.purgeDeadline(time.Now().UTC())
	_ = s.sessions.Revoke(
		ctx,
		session.ID().Hex(),
		authrepo.RevokedReasonReuseDetected,
		purgeAt,
	)
	_, _ = s.sessions.RevokeAllForUser(
		ctx,
		session.UserID.Hex(),
		authrepo.RevokedReasonReuseDetected,
		purgeAt,
	)
	return ErrTokenInvalid
}

// Logout is idempotent: when the refresh token identifies the caller's
// session, that session is deleted; otherwise every session for the caller's
// device is deleted.
func (s *AuthService) Logout(ctx context.Context, userID, deviceID, refreshToken string) error {
	if refreshToken != "" {
		hash := token.Hash(refreshToken)
		session, err := s.sessions.FindByRefreshTokenHash(ctx, hash)
		if err == nil && session.UserID.Hex() == userID {
			_ = s.sessions.Delete(ctx, session.ID().Hex())
			return nil
		}
	}

	if deviceID != "" {
		_, _ = s.sessions.DeleteForUserDevice(ctx, userID, deviceID)
	}
	return nil
}

// LogoutAll revokes every session of the user ("sign out of all devices").
func (s *AuthService) LogoutAll(ctx context.Context, userID string) error {
	_, err := s.sessions.RevokeAllForUser(
		ctx,
		userID,
		authrepo.RevokedReasonLogoutAll,
		s.purgeDeadline(time.Now().UTC()),
	)
	return err
}
