// Package realtime is the shared toolkit for module-owned event endpoints:
// the SSE stream and publish handlers, topic derivation, and error mapping
// over the realtime broker.
package realtime

import "encoding/json"

type publishRequest struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}
