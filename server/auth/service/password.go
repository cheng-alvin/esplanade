package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	emailprovider "github.com/cheng-alvin/esplanade/server/auth/providers/email"
	authrepo "github.com/cheng-alvin/esplanade/server/auth/repository"
	"github.com/cheng-alvin/esplanade/server/auth/token"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
)

// ForgotPassword issues a single-use reset token. Responses are identical
// whether or not the account exists (enumeration-safe).
func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	normalized, err := emailprovider.NormalizeEmail(email)
	if err != nil {
		return err
	}
	user, err := s.users.FindByEmail(ctx, normalized)
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return ErrResetNotSent
		}
		return err
	}
	if user.EmailMethod() == nil {
		return ErrResetNotSent
	}

	now := time.Now().UTC()
	if _, err := s.resetTokens.InvalidateAllForUser(
		ctx,
		user.ID().Hex(),
		s.purgeDeadline(now),
	); err != nil {
		return err
	}

	raw, err := token.Generate()
	if err != nil {
		return err
	}
	expiresAt := now.Add(s.cfg.PasswordResetTokenTTL)
	reset := &authrepo.PasswordResetToken{
		UserID:    user.ID(),
		TokenHash: token.Hash(raw),
		ExpiresAt: expiresAt,
	}
	reset.PurgeAt = s.purgeDeadline(expiresAt)
	if err := s.resetTokens.Insert(ctx, reset); err != nil {
		return err
	}

	s.sendPasswordResetEmail(ctx, user.Email, raw)
	return nil
}

// ResetPassword consumes a reset token (CAS-marked used, so a double submit
// can only win once), sets the new password hash, and revokes every session
// of the user, since a reset must invalidate any session an attacker may hold.
func (s *AuthService) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	if err := emailprovider.ValidatePassword(newPassword); err != nil {
		return err
	}

	reset, err := s.resetTokens.FindByTokenHash(ctx, token.Hash(rawToken))
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return ErrTokenInvalid
		}
		return err
	}

	now := time.Now().UTC()
	if reset.UsedAt != nil || !reset.ExpiresAt.After(now) {
		return ErrTokenInvalid
	}

	user, err := s.users.FindByID(ctx, reset.UserID.Hex())
	if err != nil {
		if errors.Is(err, esmongo.ErrNotFound) {
			return ErrTokenInvalid
		}
		return err
	}
	if user.EmailMethod() == nil {
		return ErrTokenInvalid
	}

	passwordHash, err := emailprovider.HashPassword(newPassword)
	if err != nil {
		return err
	}

	ok, err := s.resetTokens.MarkUsed(
		ctx,
		reset.ID().Hex(),
		s.purgeDeadline(now),
	)
	if err != nil {
		return err
	}
	if !ok {
		return ErrTokenInvalid
	}

	if err := s.users.SetPasswordHash(ctx, user.ID().Hex(), passwordHash); err != nil {
		return err
	}

	_, err = s.sessions.RevokeAllForUser(
		ctx,
		user.ID().Hex(),
		authrepo.RevokedReasonPasswordReset,
		s.purgeDeadline(now),
	)
	return err
}

// passwordResetEmailBody is the plain-text password-reset message. The
// raw literal breaks only at the body's paragraph breaks, so the
// rendered text is unchanged.
const passwordResetEmailBody = `Hi,

Use this link to reset your Esplanade password:

%s

If the link does not work, enter this code in the app:

%s

This code expires in %s. If you did not request this, you can ignore this email.
`

// sendPasswordResetEmail mirrors the verification dispatch: detached context,
// background goroutine, errors logged without the token or the address.
func (s *AuthService) sendPasswordResetEmail(
	ctx context.Context,
	to, rawToken string,
) {
	link := s.actionLink("/reset", rawToken)
	expires := fmt.Sprintf(
		"%.0f minutes",
		s.cfg.PasswordResetTokenTTL.Minutes(),
	)
	body := fmt.Sprintf(passwordResetEmailBody, link, rawToken, expires)
	s.dispatchEmail(
		ctx,
		to,
		"Reset your Esplanade password",
		body,
		"sending password reset email",
	)
}
