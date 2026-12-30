package service

import (
	"context"
	"errors"
	"time"

	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"

	authrepo "github.com/cheng-alvin/esplanade/server/auth/repository"
	"github.com/cheng-alvin/esplanade/server/auth/token"
	"github.com/cheng-alvin/esplanade/server/devices"
)

// OnboardingRequired is the successful credential-flow outcome when the caller
// explicitly requests onboarding by omitting the device identifier. It carries
// the single-use token that authorizes POST /api/v1/devices.
type OnboardingRequired struct {
	// Token is the raw onboarding token, shown to the client once.
	Token string
	// ExpiresIn is the token lifetime in seconds.
	ExpiresIn int
}

// OnboardingSession pairs the issued session tokens with the created device,
// whose server-generated identifier the client persists for later sign-ins.
type OnboardingSession struct {
	TokenPair *TokenPair
	Device    *devices.Device
}

// mintOnboardingToken issues a single-use onboarding token for the user.
// Outstanding tokens for the user are invalidated first so at most one is
// redeemable at a time.
func (s *AuthService) mintOnboardingToken(
	ctx context.Context,
	user *authrepo.User,
) (*OnboardingRequired, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(s.cfg.OnboardingTokenTTL)

	raw, err := token.Generate()
	if err != nil {
		return nil, err
	}
	if _, err := s.onboardingTokens.InvalidateAllForUser(
		ctx,
		user.ID().Hex(),
		s.purgeDeadline(now),
	); err != nil {
		return nil, err
	}
	record := &authrepo.DeviceOnboardingToken{
		UserID:    user.ID(),
		TokenHash: token.Hash(raw),
		ExpiresAt: expiresAt,
	}
	record.PurgeAt = s.purgeDeadline(expiresAt)
	if err := s.onboardingTokens.Insert(ctx, record); err != nil {
		return nil, err
	}
	return &OnboardingRequired{
		Token:     raw,
		ExpiresIn: int(s.cfg.OnboardingTokenTTL.Seconds()),
	}, nil
}

// OnboardDevice validates the onboarding token minted by a credential flow,
// creates the device with a server-generated identifier, and issues the
// session pair.
func (s *AuthService) OnboardDevice(
	ctx context.Context,
	rawToken string,
	input devices.CreateInput,
	userAgent string,
) (*OnboardingSession, error) {
	record, err := s.onboardingTokens.FindByTokenHash(ctx, token.Hash(rawToken))
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return nil, ErrTokenInvalid
		}
		return nil, err
	}
	now := time.Now().UTC()
	if record.UsedAt != nil || !record.ExpiresAt.After(now) {
		return nil, ErrTokenInvalid
	}

	user, err := s.users.FindByID(ctx, record.UserID.Hex())
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return nil, ErrTokenInvalid
		}
		return nil, err
	}

	// Consume the token before creating the device so concurrent replays
	// cannot both mint separate devices.
	ok, err := s.onboardingTokens.MarkUsed(ctx, record.ID().Hex(), s.purgeDeadline(now))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrTokenInvalid
	}

	device, err := s.devices.Create(ctx, user.ID(), input)
	if err != nil {
		return nil, err
	}
	pair, err := s.issueSession(ctx, user, device.ID(), userAgent)
	if err != nil {
		return nil, err
	}
	return &OnboardingSession{TokenPair: pair, Device: device}, nil
}
