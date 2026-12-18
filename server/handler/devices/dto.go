// Package devices implements the authenticated device-management HTTP
// endpoints. All responses use explicit DTOs and the respond package.
package devices

type createRequest struct {
	Identifier   string   `json:"identifier"`
	Name         string   `json:"name"`
	Platform     string   `json:"platform"`
	Model        string   `json:"model"`
	OSVersion    string   `json:"os_version"`
	AppVersion   string   `json:"app_version"`
	Capabilities []string `json:"capabilities"`
	PublicKey    string   `json:"public_key"`
}

type updateRequest struct {
	Name         *string   `json:"name"`
	Platform     *string   `json:"platform"`
	Model        *string   `json:"model"`
	OSVersion    *string   `json:"os_version"`
	AppVersion   *string   `json:"app_version"`
	Capabilities *[]string `json:"capabilities"`
	PublicKey    *string   `json:"public_key"`
}

type deviceResponse struct {
	ID           string   `json:"id"`
	UserID       string   `json:"user_id"`
	Identifier   string   `json:"identifier"`
	Name         string   `json:"name"`
	Platform     string   `json:"platform"`
	Model        string   `json:"model,omitempty"`
	OSVersion    string   `json:"os_version,omitempty"`
	AppVersion   string   `json:"app_version,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	PublicKey    string   `json:"public_key,omitempty"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

type listResponse struct {
	Items      []deviceResponse `json:"items"`
	NextCursor string           `json:"next_cursor,omitempty"`
}
