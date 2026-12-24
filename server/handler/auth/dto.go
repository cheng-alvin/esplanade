// Package auth implements the authentication HTTP endpoints. Handlers depend
// on the service layer and translate its sentinels into stable HTTP error
// codes; all responses go through the respond package.
package auth

import (
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
)

// passResetDefaultResponse is the enumeration-safe response for forgot-password
// and unauthenticated resend-verification: identical whether or not the
// account exists.
const passResetDefaultResponse = "If an account exists for that email address, a message has been sent."

// maxUserAgentLength bounds the user agent stored on a session.
const maxUserAgentLength = 512

type registerRequest struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	DeviceIdentifier string `json:"device_identifier"`
}

type loginRequest struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	DeviceIdentifier string `json:"device_identifier"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type logoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type resendRequest struct {
	Email string `json:"email"`
}

type forgotRequest struct {
	Email string `json:"email"`
}

type resetRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type googleRequest struct {
	IDToken          string `json:"id_token"`
	DeviceIdentifier string `json:"device_identifier"`
}

type linkGoogleRequest struct {
	IDToken string `json:"id_token"`
}

type onboardRequest struct {
	OnboardingToken string                    `json:"onboarding_token"`
	Name            string                    `json:"name"`
	Platform        devicedomain.Platform     `json:"platform"`
	Model           string                    `json:"model"`
	OSVersion       string                    `json:"os_version"`
	AppVersion      string                    `json:"app_version"`
	Capabilities    []devicedomain.Capability `json:"capabilities"`
	PublicKey       string                    `json:"public_key"`
}
