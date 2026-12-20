package repository

import (
	"time"

	"github.com/cheng-alvin/esplanade/server/auth"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// AuthMethodType is the discriminator stored on every auth method entry.
type AuthMethodType string

const (
	AuthMethodEmail  AuthMethodType = "email"
	AuthMethodGoogle AuthMethodType = "google"
)

// ParseAuthMethodType converts a raw discriminator string into an
// AuthMethodType. The second return value reports whether the binary
// implements the value; unrecognised input decodes as UnknownMethod rather
// than erroring.
func ParseAuthMethodType(raw string) (AuthMethodType, bool) {
	t := AuthMethodType(raw)
	return t, t.Known()
}

// Known reports whether the discriminator has a concrete AuthMethod type in
// this binary's registry.
func (t AuthMethodType) Known() bool {
	_, ok := authMethodRegistry[t]
	return ok
}

// AuthMethodCommon holds the fields shared by every auth method entry.
type AuthMethodCommon struct {
	ID         bson.ObjectID  `bson:"id" json:"id"`
	Method     AuthMethodType `bson:"method" json:"method"`
	Key        string         `bson:"key,omitempty" json:"key,omitempty"`
	Verified   bool           `bson:"verified" json:"verified"`
	CreatedAt  time.Time      `bson:"created_at" json:"created_at"`
	LastUsedAt *time.Time     `bson:"last_used_at,omitempty" json:"last_used_at,omitempty"`
}

// Base is the single shared accessor: types embedding AuthMethodCommon
// satisfy AuthMethod through method promotion.
func (c *AuthMethodCommon) Base() *AuthMethodCommon { return c }

// AuthMethod is a single authentication method payload.
type AuthMethod interface {
	Type() AuthMethodType
	Base() *AuthMethodCommon
	Validate() error
}

// EmailVerificationToken is the pending verification state of an email
// method. It is replaced or removed rather than retained.
type EmailVerificationToken struct {
	TokenHash    string    `bson:"token_hash" json:"-"`
	ExpiresAt    time.Time `bson:"expires_at" json:"expires_at"`
	CreatedAt    time.Time `bson:"created_at" json:"created_at"`
	AttemptsLeft int       `bson:"attempts_left" json:"attempts_left"`
}

// EmailMethod is the email/password sign-in method. Email entries
// deliberately carry no key; the account is found by email on the user.
type EmailMethod struct {
	AuthMethodCommon  `bson:",inline"`
	Hash              string                  `bson:"hash" json:"-"`
	VerificationToken *EmailVerificationToken `bson:"verification_token,omitempty" json:"-"`
}

func (m *EmailMethod) Type() AuthMethodType { return AuthMethodEmail }

func (m *EmailMethod) Validate() error {
	if m == nil {
		return auth.ErrNilAuthMethod
	}
	if m.Key != "" {
		return auth.ErrEmailMethodKey
	}
	return nil
}

// GoogleMethod is the Google sign-in method. Its key is derived from Subject,
// not Email, because a Google account's email can change.
type GoogleMethod struct {
	AuthMethodCommon `bson:",inline"`
	Subject          string  `bson:"subject" json:"subject"`
	Email            string  `bson:"email" json:"email"`
	Picture          *string `bson:"picture,omitempty" json:"picture,omitempty"`
}

func (m *GoogleMethod) Type() AuthMethodType { return AuthMethodGoogle }

func (m *GoogleMethod) Validate() error {
	if m == nil {
		return auth.ErrNilAuthMethod
	}
	if m.Subject == "" {
		return auth.ErrGoogleSubjectRequired
	}
	return nil
}

// UnknownMethod preserves an entry whose discriminator this binary does not
// recognise, so it can be written back unchanged instead of being dropped.
type UnknownMethod struct {
	AuthMethodCommon `bson:",inline"`
	raw              bson.Raw
}

func (m *UnknownMethod) Type() AuthMethodType { return m.Method }

func (m *UnknownMethod) Validate() error {
	if m == nil {
		return auth.ErrNilAuthMethod
	}
	if len(m.raw) == 0 {
		return auth.ErrUnknownAuthMethod
	}
	return nil
}

func (m *UnknownMethod) UnmarshalBSON(data []byte) error {
	if err := bson.Unmarshal(data, &m.AuthMethodCommon); err != nil {
		return err
	}
	m.raw = append(bson.Raw(nil), data...)
	return nil
}

func (m *UnknownMethod) MarshalBSON() ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, err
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
		return nil, auth.ErrNilAuthMethod
	}
	if err := e.AuthMethod.Validate(); err != nil {
		return nil, err
	}
	e.AuthMethod.Base().Method = e.AuthMethod.Type()
	return bson.Marshal(e.AuthMethod)
}

func (e *AuthMethodBSON) UnmarshalBSON(data []byte) error {
	kindValue := bson.Raw(data).Lookup("method")
	kind, str_ok := kindValue.StringValueOK()

	if !str_ok || kindValue.IsZero() {
		return auth.ErrAuthMethodDiscriminator
	}

	constructor, ok := authMethodRegistry[AuthMethodType(kind)]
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

var authMethodRegistry = map[AuthMethodType]func() AuthMethod{
	AuthMethodEmail:  func() AuthMethod { return &EmailMethod{} },
	AuthMethodGoogle: func() AuthMethod { return &GoogleMethod{} },
}

// GoogleAuthMethodKey returns the globally unique lookup key for a Google
// subject.
func GoogleAuthMethodKey(subject string) string {
	return string(AuthMethodGoogle) + ":" + subject
}

func singletonAuthMethod(kind AuthMethodType) bool {
	switch kind {
	case AuthMethodEmail, AuthMethodGoogle:
		return true
	default:
		return false
	}
}

// prepareAuthMethod validates a method and fills in the fields the repository
// owns.
func prepareAuthMethod(method AuthMethod, now time.Time) error {
	if method == nil {
		return auth.ErrNilAuthMethod
	}
	if _, ok := method.(*UnknownMethod); ok {
		return nil
	}

	if err := method.Validate(); err != nil {
		return err
	}
	if google, ok := method.(*GoogleMethod); ok {
		google.Key = GoogleAuthMethodKey(google.Subject)
	}

	common := method.Base()
	common.Method = method.Type()
	if common.ID.IsZero() {
		common.ID = bson.NewObjectID()
	}
	if common.CreatedAt.IsZero() {
		common.CreatedAt = now
	}
	return nil
}
