package window

import "time"

// Window is one published weather restriction version for a zone.
type Window struct {
	ID              string    `json:"id"`
	ZoneID          string    `json:"zone_id"`
	Version         int       `json:"version"`
	WindLimit       int       `json:"wind_limit"`
	VisibilityLimit int       `json:"visibility_limit"`
	DraftLimitM     float64   `json:"draft_limit_m"`
	PublishedAt     time.Time `json:"published_at"`
	Active          bool      `json:"active"`
}
