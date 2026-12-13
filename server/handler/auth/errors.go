package auth

import (
	"errors"
	"net/http"

	authroot "github.com/cheng-alvin/esplanade/server/auth"
	emailprovider "github.com/cheng-alvin/esplanade/server/auth/providers/email"
	"github.com/cheng-alvin/esplanade/server/auth/service"
	esmongo "github.com/cheng-alvin/esplanade/server/db/mongo"
	"github.com/cheng-alvin/esplanade/server/devices"
	"github.com/cheng-alvin/esplanade/server/respond"
)

// TODO fix this mess - yes this is a very bad approach, but it is not top priority!

// writeError maps service sentinels onto stable HTTP status and error codes.
// The default branch never leaks internal error text.
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrUserExists):
		respond.ErrorCode(w, http.StatusConflict, "user_exists", "an account with that email already exists")
	case errors.Is(err, emailprovider.ErrInvalidEmail):
		respond.ErrorCode(w, http.StatusBadRequest, "invalid_email", "invalid email address")
	case errors.Is(err, emailprovider.ErrWeakPassword):
		respond.ErrorCode(w, http.StatusBadRequest, "weak_password", "password must be between 8 and 128 characters")
	case errors.Is(err, authroot.ErrInvalidCredentials):
		respond.ErrorCode(w, http.StatusUnauthorized, "invalid_credentials", "invalid email or password")
	case errors.Is(err, service.ErrEmailNotVerified):
		respond.ErrorCode(w, http.StatusForbidden, "email_not_verified", "email verification required")
	case errors.Is(err, service.ErrEmailAlreadyVerified):
		respond.ErrorCode(w, http.StatusBadRequest, "email_already_verified", "email is already verified")
	case errors.Is(err, service.ErrTokenInvalid):
		respond.ErrorCode(w, http.StatusUnauthorized, "invalid_token", "invalid token")
	case errors.Is(err, service.ErrRateLimited):
		respond.ErrorCode(w, http.StatusTooManyRequests, "rate_limited", "too many requests; try again later")
	case errors.Is(err, service.ErrLinkRequired):
		respond.ErrorCode(w, http.StatusConflict, "link_required", "an account with that email already exists; sign in and link Google")
	case errors.Is(err, service.ErrGoogleAlreadyLinked):
		respond.ErrorCode(w, http.StatusConflict, "google_already_linked", "google account already linked")
	case errors.Is(err, service.ErrInvalidGoogleToken):
		respond.ErrorCode(w, http.StatusUnauthorized, "invalid_google_token", "invalid google token")
	case errors.Is(err, service.ErrProviderNotFound):
		respond.ErrorCode(w, http.StatusNotFound, "provider_not_found", "provider not linked")
	case errors.Is(err, service.ErrLastAuthMethod):
		respond.ErrorCode(w, http.StatusConflict, "last_auth_method", "cannot remove the only sign-in method")
	case errors.Is(err, service.ErrUnsupportedProvider):
		respond.ErrorCode(w, http.StatusBadRequest, "unsupported_provider", "unsupported provider")
	case errors.Is(err, devices.ErrInvalidDeviceIdentifier):
		respond.ErrorCode(w, http.StatusBadRequest, "invalid_device_identifier", "invalid device identifier")
	case errors.Is(err, service.ErrUserNotFound), errors.Is(err, esmongo.ErrNotFound):
		respond.ErrorCode(w, http.StatusNotFound, "not_found", "not found")
	default:
		respond.ErrorCode(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
