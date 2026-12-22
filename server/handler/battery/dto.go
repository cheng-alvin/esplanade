package battery

import "time"

type putRequest struct {
	TS      int64  `json:"ts"`
	Payload string `json:"payload"`
}

type putResponse struct {
	Applied   bool `json:"applied"`
	CurrentTS int64 `json:"current_ts"`
}

type deviceResponse struct {
	DeviceID   string    `json:"device_id"`
	TS         int64     `json:"ts"`
	Payload    string    `json:"payload"`
	ReceivedAt time.Time `json:"received_at"`
	Stale      bool      `json:"stale"`
	Relayed    bool      `json:"relayed"`
}

type listResponse struct {
	Devices   []deviceResponse `json:"devices"`
	ServerTime time.Time       `json:"server_time"`
}