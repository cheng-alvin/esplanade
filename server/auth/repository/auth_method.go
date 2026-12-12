package repository

import (
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AuthMethodKind is the discriminator stored on every auth method entry.
type AuthMethodKind string

const (
	AuthMethodPassword AuthMethodKind = "password"
	AuthMethodGoogle   AuthMethodKind = "google"
)

// AuthMethodCommon holds the fields shared by every auth method entry.
type AuthMethodCommon struct {
	ID         bson.ObjectID  `bson:"id" json:"id"`
	Method     AuthMethodKind `bson:"method" json:"method"`
	Key        string         `bson:"key,omitempty" json:"key,omitempty"`
	Verified   bool           `bson:"verified" json:"verified"`
	CreatedAt  time.Time      `bson:"created_at" json:"created_at"`
	LastUsedAt *time.Time     `bson:"last_used_at,omitempty" json:"last_used_at,omitempty"`
}

// AuthMethod is a single authentication method payload.
type AuthMethod interface {
	Kind() AuthMethodKind
	Common() *AuthMethodCommon
}

// EmailVerificationToken is the pending verification state of a password
// method. It is replaced or removed rather than retained.
type EmailVerificationToken struct {
	TokenHash    string    `bson:"token_hash" json:"-"`
	ExpiresAt    time.Time `bson:"expires_at" json:"expires_at"`
	CreatedAt    time.Time `bson:"created_at" json:"created_at"`
	AttemptsLeft int       `bson:"attempts_left" json:"attempts_left"`
}

// PasswordMethod is the email/password sign-in method. Password entries
// deliberately carry no key; the account is found by email on the user.
type PasswordMethod struct {
	AuthMethodCommon  `bson:",inline"`
	Hash              string                  `bson:"hash" json:"-"`
	VerificationToken *EmailVerificationToken `bson:"verification_token,omitempty" json:"-"`
}

func (m *PasswordMethod) Kind() AuthMethodKind      { return AuthMethodPassword }
func (m *PasswordMethod) Common() *AuthMethodCommon { return &m.AuthMethodCommon }

// GoogleMethod is the Google sign-in method. Its key is derived from Subject,
// not Email, because a Google account's email can change.
type GoogleMethod struct {
	AuthMethodCommon `bson:",inline"`
	Subject          string  `bson:"subject" json:"subject"`
	Email            string  `bson:"email" json:"email"`
	Picture          *string `bson:"picture,omitempty" json:"picture,omitempty"`
}

func (m *GoogleMethod) Kind() AuthMethodKind      { return AuthMethodGoogle }
func (m *GoogleMethod) Common() *AuthMethodCommon { return &m.AuthMethodCommon }

// UnknownMethod preserves an entry whose discriminator this binary does not
// recognise, so it can be written back unchanged instead of being dropped.
type UnknownMethod struct {
	AuthMethodCommon `bson:",inline"`
	raw              bson.Raw
}

func (m *UnknownMethod) Kind() AuthMethodKind      { return m.Method }
func (m *UnknownMethod) Common() *AuthMethodCommon { return &m.AuthMethodCommon }

func (m *UnknownMethod) UnmarshalBSON(data []byte) error {
	if err := bson.Unmarshal(data, &m.AuthMethodCommon); err != nil {
		return err
	}
	m.raw = append(bson.Raw(nil), data...)
	return nil
}

func (m *UnknownMethod) MarshalBSON() ([]byte, error) {
	if len(m.raw) == 0 {
		return nil, fmt.Errorf("repository: unknown auth method has no raw BSON")
	}
	return append([]byte(nil), m.raw...), nil
}

// AuthMethodBSON is the BSON wrapper for one AuthMethod. The driver
// cannot decode into the interface directly, so this type owns the
// discriminator and the concrete-type registry.

// The discriminator identifies the concrete AuthMethod type, while the
// registry maps it to a constructor so BSON can be decoded into the
// correct implementation.
type AuthMethodBSON struct {
	AuthMethod AuthMethod `bson:"-"`
}

func (e AuthMethodBSON) MarshalBSON() ([]byte, error) {
	if e.AuthMethod == nil {
		return nil, fmt.Errorf("repository: nil auth method")
	}
	common := e.AuthMethod.Common()
	if common == nil {
		return nil, fmt.Errorf("repository: auth method has no common fields")
	}
	common.Method = e.AuthMethod.Kind()
	return bson.Marshal(e.AuthMethod)
}

func (e *AuthMethodBSON) UnmarshalBSON(data []byte) error {
	kindValue := bson.Raw(data).Lookup("method")
	kind, str_ok := kindValue.StringValueOK()

	if !str_ok || kindValue.IsZero() {
		return fmt.Errorf("repository: auth method discriminator is not valid")
	}

	constructor, ok := authMethodRegistry[AuthMethodKind(kind)]
	if !ok {
		unknown := &UnknownMethod{}
		if err := bson.Unmarshal(data, unknown); err != nil {
			return err
		}
		e.AuthMethod = unknown
		return nil
	}

	method := constructor()
	if err := bson.Unmarshal(data, method); err != nil {
		return err
	}
	e.AuthMethod = method
	return nil
}

var authMethodRegistry = map[AuthMethodKind]func() AuthMethod{
	AuthMethodPassword: func() AuthMethod { return &PasswordMethod{} },
	AuthMethodGoogle:   func() AuthMethod { return &GoogleMethod{} },
}

// GoogleAuthMethodKey returns the globally unique lookup key for a Google
// subject.
func GoogleAuthMethodKey(subject string) string {
	return string(AuthMethodGoogle) + ":" + subject
}

// FirstAuthMethod returns the first entry of type T, if the user has one.
func FirstAuthMethod[T AuthMethod](methods []AuthMethodBSON) (T, bool) {
	var zero T
	for _, entry := range methods {
		if method, ok := entry.AuthMethod.(T); ok {
			return method, true
		}
	}
	return zero, false
}

// AllAuthMethods returns every entry of type T.
func AllAuthMethods[T AuthMethod](methods []AuthMethodBSON) []T {
	matches := make([]T, 0)
	for _, entry := range methods {
		if method, ok := entry.AuthMethod.(T); ok {
			matches = append(matches, method)
		}
	}
	return matches
}

func singletonAuthMethod(kind AuthMethodKind) bool {
	switch kind {
	case AuthMethodPassword, AuthMethodGoogle:
		return true
	default:
		return false
	}
}

// prepareAuthMethod fills in the fields the repository owns and enforces the
// per-kind invariants that are not expressible in the array shape.
func prepareAuthMethod(method AuthMethod, now time.Time) error {
	if method == nil {
		return fmt.Errorf("repository: nil auth method")
	}
	if _, ok := method.(*UnknownMethod); ok {
		return nil
	}
	if password, ok := method.(*PasswordMethod); ok && password.Key != "" {
		return fmt.Errorf("repository: password auth method must not have a key")
	}
	if google, ok := method.(*GoogleMethod); ok {
		if google.Subject == "" {
			return fmt.Errorf("repository: google auth method requires a subject")
		}
		google.Key = GoogleAuthMethodKey(google.Subject)
	}

	// TODO Update these fields will be handled by the 
	// MonoDB package in the future once this merge is done.
	
	common := method.Common()
	common.Method = method.Kind()
	if common.ID.IsZero() {
		common.ID = bson.NewObjectID()
	}
	if common.CreatedAt.IsZero() {
		common.CreatedAt = now
	}
	return nil
}
