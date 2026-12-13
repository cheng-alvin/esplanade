package service

import "errors"

var (
	// ErrUserExists indicates an account with the submitted email already exists.
	ErrUserExists = errors.New("auth: user already exists")

	// ErrUserNotFound indicates the requested user does not exist.
	ErrUserNotFound = errors.New("auth: user not found")

	// ErrEmailNotVerified indicates the account's email address is not verified.
	ErrEmailNotVerified = errors.New("auth: email not verified")

	// ErrEmailAlreadyVerified indicates the account's email is already verified.
	ErrEmailAlreadyVerified = errors.New("auth: email already verified")

	// ErrResetNotSent deliberately hides whether a reset email could be sent.
	ErrResetNotSent = errors.New("auth: reset not sent")

	// ErrTokenInvalid indicates a token failed validation or was consumed.
	ErrTokenInvalid = errors.New("auth: token invalid")

	// ErrRateLimited indicates the request exceeded an endpoint's rate limit.
	ErrRateLimited = errors.New("auth: rate limit exceeded")

	// ErrLinkRequired indicates Google sign-in requires explicit account linking.
	ErrLinkRequired = errors.New("auth: account exists; link required")

	// ErrGoogleAlreadyLinked indicates the Google account is already linked.
	ErrGoogleAlreadyLinked = errors.New("auth: google account already linked")

	// ErrInvalidGoogleToken indicates the Google ID token failed verification.
	ErrInvalidGoogleToken = errors.New("auth: invalid google token")

	// ErrProviderNotFound indicates the provider is not linked to the account.
	ErrProviderNotFound = errors.New("auth: provider not linked")

	// ErrLastAuthMethod indicates unlinking would remove the only sign-in method.
	ErrLastAuthMethod = errors.New("auth: cannot remove the only sign-in method")

	// ErrUnsupportedProvider indicates the provider name is not recognised.
	ErrUnsupportedProvider = errors.New("auth: unsupported provider")
)
