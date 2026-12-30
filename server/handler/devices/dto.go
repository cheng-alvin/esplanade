// Package devices implements the device-management HTTP endpoints. All
// responses use explicit DTOs and the respond package.
package devices

import (
	devicedomain "github.com/cheng-alvin/esplanade/server/devices"
)

type createRequest struct {
	OnboardingToken string                    `json:"onboarding_token"`
	Name            string                    `json:"name"`
	Platform        devicedomain.Platform     `json:"platform"`
	Model           string                    `json:"model"`
	OSVersion       string                    `json:"os_version"`
	AppVersion      string                    `json:"app_version"`
	Capabilities    []devicedomain.Capability `json:"capabilities"`
	PublicKey       string                    `json:"public_key"`
}

type createResponse struct {
	AccessToken  string         `json:"access_token"`
	RefreshToken string         `json:"refresh_token"`
	ExpiresIn    int            `json:"expires_in"`
	Device       deviceResponse `json:"device"`
}

type updateRequest struct {
	Name         *string                    `json:"name"`
	OSVersion    *string                    `json:"os_version"`
	AppVersion   *string                    `json:"app_version"`
	Capabilities *[]devicedomain.Capability `json:"capabilities"`
	PublicKey    *string                    `json:"public_key"`
}

type deviceResponse struct {
	ID           string                    `json:"id"`
	UserID       string                    `json:"user_id"`
	Identifier   string                    `json:"identifier"`
	Name         string                    `json:"name"`
	Platform     devicedomain.Platform     `json:"platform"`
	Model        string                    `json:"model,omitempty"`
	OSVersion    string                    `json:"os_version,omitempty"`
	AppVersion   string                    `json:"app_version,omitempty"`
	Capabilities []devicedomain.Capability `json:"capabilities,omitempty"`
	PublicKey    string                    `json:"public_key,omitempty"`
	CreatedAt    string                    `json:"created_at"`
	UpdatedAt    string                    `json:"updated_at"`
}

type listResponse struct {
	Items []deviceResponse `json:"items"`
}
