package domain

import (
	"time"
)

// Click represents details about a redirection event, used for analytics.
type Click struct {
	ID        uint64    `json:"id"`
	ShortKey  string    `json:"short_key"`
	ClickedAt time.Time `json:"clicked_at"`
	IP        string    `json:"ip,omitempty"`
	UserAgent string    `json:"user_agent,omitempty"`
	Referer   string    `json:"referer,omitempty"`
}
