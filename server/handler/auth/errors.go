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

// errorMapping binds one sentinel error to the HTTP response it produces.
// writeError walks errorMappings in order, so the first matching sentinel
// wins — exactly the precedence the former switch spelled out.
type errorMapping struct {
	err     error
	status  int
	code    string
	message string
}

// errorMappings is the single place service sentinels become stable HTTP
// status and error codes. Several sentinels deliberately share the
// not_found response, and any error absent from the list falls through to
// a generic 500 that never leaks internal error text.
var errorMappings = []errorMapping{
	{
		err:     service.ErrUserExists,
		status:  http.StatusConflict,
		code:    "user_exists",
		message: "an account with that email already exists",
	},
	{
		err:     emailprovider.ErrInvalidEmail,
		status:  http.StatusBadRequest,
		code:    "invalid_email",
		message: "invalid email address",
	},
	{
		err:     emailprovider.ErrWeakPassword,
		status:  http.StatusBadRequest,
		code:    "weak_password",
		message: "password must be between 8 and 128 characters",
	},
	{
		err:     authroot.ErrInvalidCredentials,
		status:  http.StatusUnauthorized,
		code:    "invalid_credentials",
		message: "invalid email or password",
	},
	{
		err:     service.ErrEmailNotVerified,
		status:  http.StatusForbidden,
		code:    "email_not_verified",
		message: "email verification required",
	},
	{
		err:     service.ErrEmailAlreadyVerified,
		status:  http.StatusBadRequest,
		code:    "email_already_verified",
		message: "email is already verified",
	},
	{
		err:     service.ErrTokenInvalid,
		status:  http.StatusUnauthorized,
		code:    "invalid_token",
		message: "invalid token",
	},
	{
		err:     service.ErrLinkRequired,
		status:  http.StatusConflict,
		code:    "link_required",
		message: "an account with that email already exists; sign in and link Google",
	},
	{
		err:     service.ErrGoogleAlreadyLinked,
		status:  http.StatusConflict,
		code:    "google_already_linked",
		message: "google account already linked",
	},
	{
		err:     service.ErrInvalidGoogleToken,
		status:  http.StatusUnauthorized,
		code:    "invalid_google_token",
		message: "invalid google token",
	},
	{
		err:     service.ErrProviderNotFound,
		status:  http.StatusNotFound,
		code:    "provider_not_found",
		message: "provider not linked",
	},
	{
		err:     service.ErrLastAuthMethod,
		status:  http.StatusConflict,
		code:    "last_auth_method",
		message: "cannot remove the only sign-in method",
	},
	{
		err:     service.ErrUnsupportedProvider,
		status:  http.StatusBadRequest,
		code:    "unsupported_provider",
		message: "unsupported provider",
	},
	{
		err:     devices.ErrInvalidDeviceIdentifier,
		status:  http.StatusBadRequest,
		code:    "invalid_device_identifier",
		message: "invalid device identifier",
	},
	{
		err:     devices.ErrInvalidDevice,
		status:  http.StatusBadRequest,
		code:    "invalid_device",
		message: "invalid device metadata",
	},
	{
		err:     devices.ErrPublicKeySet,
		status:  http.StatusConflict,
		code:    "public_key_set",
		message: "device public key is already set",
	},
	{
		err:     service.ErrUserNotFound,
		status:  http.StatusNotFound,
		code:    "not_found",
		message: "not found",
	},
	{
		err:     esmongo.ErrNotFound,
		status:  http.StatusNotFound,
		code:    "not_found",
		message: "not found",
	},
	{
		err:     esmongo.ErrInvalidID,
		status:  http.StatusNotFound,
		code:    "not_found",
		message: "not found",
	},
}

// writeError maps a service error onto its stable HTTP response. The
// default branch never leaks internal error text.
func writeError(w http.ResponseWriter, err error) {
	for _, mapping := range errorMappings {
		if errors.Is(err, mapping.err) {
			respond.ErrorCode(
				w,
				mapping.status,
				mapping.code,
				mapping.message,
			)
			return
		}
	}
	respond.ErrorCode(
		w,
		http.StatusInternalServerError,
		"internal_error",
		"internal server error",
	)
}
