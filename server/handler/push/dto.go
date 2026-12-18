// Package push implements authenticated native push registration endpoints.
package push

type registrationRequest struct {
	Platform string `json:"platform"`
	Token    string `json:"token"`
}
