// Package realtime implements authenticated event streaming and publishing.
package realtime

import "encoding/json"

type publishRequest struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}
