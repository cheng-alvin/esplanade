// Package service orchestrates the authentication flows: credentials,
// sessions and token rotation, email verification, password reset, and
// provider linking.
package service

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/cheng-alvin/esplanade/server/auth/jwt"
	emailprovider "github.com/cheng-alvin/esplanade/server/auth/providers/email"
	"github.com/cheng-alvin/esplanade/server/auth/providers/google"
	authrepo "github.com/cheng-alvin/esplanade/server/auth/repository"
	"github.com/cheng-alvin/esplanade/server/auth/token"
	"github.com/cheng-alvin/esplanade/server/config"
	"github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/email"
	"go.uber.org/zap"
)

// TokenPair is the access/refresh pair returned by the credential flows.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// AuthResult is the successful outcome of a credential flow: either a full
// session token pair or, when the device is not registered yet, a single-use
// onboarding token.
type AuthResult struct {
	TokenPair  *TokenPair
	Onboarding *OnboardingRequired
}

// Profile is the authenticated user's public profile.
type Profile struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	DisplayName   string    `json:"display_name"`
	AvatarURL     *string   `json:"avatar_url"`
	EmailVerified bool      `json:"email_verified"`
	CreatedAt     time.Time `json:"created_at"`
}

// Identity is one linked authentication method.
type Identity struct {
	Provider  string    `json:"provider"`
	CreatedAt time.Time `json:"created_at"`
}

// Deps are the collaborators an AuthService is constructed with.
type Deps struct {
	Config           *config.Config
	Logger           *zap.Logger
	Users            *authrepo.UserRepository
	Sessions         *authrepo.SessionRepository
	ResetTokens      *authrepo.PasswordResetRepository
	OnboardingTokens *authrepo.DeviceOnboardingRepository
	Devices          *devices.Store
	Emails           email.Sender
	Google           google.Verifier
	Issuer           *jwt.Issuer
}

// AuthService orchestrates the authentication flows.
type AuthService struct {
	cfg              *config.Config
	logger           *zap.Logger
	users            *authrepo.UserRepository
	sessions         *authrepo.SessionRepository
	resetTokens      *authrepo.PasswordResetRepository
	onboardingTokens *authrepo.DeviceOnboardingRepository
	devices          *devices.Store
	emails           email.Sender
	google           google.Verifier
	issuer           *jwt.Issuer

	// dummyHash gives the login path a comparable cost when the account or
	// its email method does not exist, so response timing does not reveal
	// which accounts exist.
	dummyHash string
}

func New(deps Deps) *AuthService {
	dummy, _ := emailprovider.HashPassword("esplanade-timing-equalizer")
	return &AuthService{
		cfg:              deps.Config,
		logger:           deps.Logger,
		users:            deps.Users,
		sessions:         deps.Sessions,
		resetTokens:      deps.ResetTokens,
		onboardingTokens: deps.OnboardingTokens,
		devices:          deps.Devices,
		emails:           deps.Emails,
		google:           deps.Google,
		issuer:           deps.Issuer,
		dummyHash:        dummy,
	}
}

// verificationEmailBody is the plain-text verification message. The raw
// literal breaks only at the body's paragraph breaks, so the rendered
// text is unchanged.
const verificationEmailBody = `Hi,

Confirm your Esplanade email address by opening this link:

%s

If the link does not work, enter this code in the app:

%s

This code expires in %s.
`

// sendVerificationEmail composes and dispatches the verification message in
// the background: the request context is detached (WithoutCancel) so a slow
// SMTP provider or a returned response can never cancel the send, and a
// failed send never fails registration.

// TODO rework this function later to use a template and HTML email
func (s *AuthService) sendVerificationEmail(
	ctx context.Context,
	to, rawToken string,
) {
	link := s.actionLink("/verify", rawToken)
	expires := fmt.Sprintf(
		"%.0f hours",
		s.cfg.VerificationTokenTTL.Hours(),
	)
	body := fmt.Sprintf(verificationEmailBody, link, rawToken, expires)
	s.dispatchEmail(
		ctx,
		to,
		"Verify your Esplanade email",
		body,
		"sending verification email",
	)
}

// newVerificationToken mints a raw verification token and its persisted form.
// The attempt budget is reserved for a future code-entry endpoint; nothing
// decrements it yet.
func (s *AuthService) newVerificationToken(
	now time.Time,
) (string, *authrepo.EmailVerificationToken, error) {
	raw, err := token.Generate()
	if err != nil {
		return "", nil, err
	}
	return raw, &authrepo.EmailVerificationToken{
		TokenHash:    token.Hash(raw),
		ExpiresAt:    now.Add(s.cfg.VerificationTokenTTL),
		CreatedAt:    now,
		AttemptsLeft: 5,
	}, nil
}

// localPart returns the part of an address before the first "@".
func localPart(address string) string {
	if at := strings.IndexByte(address, '@'); at >= 0 {
		return address[:at]
	}
	return address
}

// purgeDeadline returns when a document minted at now leaves the
// retention window and becomes eligible for purging.
func (s *AuthService) purgeDeadline(now time.Time) time.Time {
	return now.Add(s.cfg.PurgeRetention)
}

// actionLink builds an app deep link for a one-time token action.
func (s *AuthService) actionLink(path, rawToken string) string {
	base := strings.TrimRight(s.cfg.AppBaseURL, "/")
	return base + path + "?token=" + url.QueryEscape(rawToken)
}

// dispatchEmail sends a one-off message in the background on a context
// detached from the request, so a slow SMTP provider or a returned
// response can never cancel the send. Failures are logged without the
// token or the address; callers pass the log message because failures
// never fail the originating request.
func (s *AuthService) dispatchEmail(
	ctx context.Context,
	to, subject, body, logMessage string,
) {
	sendCtx := context.WithoutCancel(ctx)

	go func() {
		if err := s.emails.Send(sendCtx, to, subject, body); err != nil {
			s.logger.Error(logMessage, zap.Error(err))
		}
	}()
}
