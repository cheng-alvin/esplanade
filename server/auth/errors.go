// Package auth holds sentinel errors shared across the auth module's
// packages; errors specific to one package are declared in that package.
package auth

import "errors"

// ErrInvalidCredentials indicates authentication failed. Deliberately
// non-specific: an unknown account, a wrong password, and any token failure
// (expired, malformed, tampered) all report the same error.
var ErrInvalidCredentials = errors.New("auth: invalid credentials")

// Auth method payloads are rejected with these sentinels. They report
// programming or stored-data integrity faults, not user input failures.
var (
	ErrNilAuthMethod           = errors.New("auth: nil auth method")
	ErrPasswordMethodKey       = errors.New("auth: password auth method must not have a key")
	ErrGoogleSubjectRequired   = errors.New("auth: google auth method requires a subject")
	ErrUnknownAuthMethod       = errors.New("auth: unknown auth method has no raw BSON")
	ErrAuthMethodDiscriminator = errors.New("auth: auth method discriminator is not valid")
)
