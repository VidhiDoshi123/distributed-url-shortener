package domain

import (
	"errors"
	"net/url"
	"time"
)

var (
	ErrURLExpired   = errors.New("url has expired")
	ErrInvalidURL   = errors.New("invalid url format")
	ErrAliasConflict = errors.New("custom alias already exists")
	ErrURLNotFound  = errors.New("url not found")
)

// URL represents the core domain model for a shortened URL.
type URL struct {
	ID        uint64     `json:"id"`
	LongURL   string     `json:"long_url"`
	ShortKey  string     `json:"short_key"`
	Alias     string     `json:"alias,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// IsExpired checks whether the shortened URL has expired.
func (u *URL) IsExpired() bool {
	if u.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*u.ExpiresAt)
}

// Validate checks if the LongURL is well-formed.
func (u *URL) Validate() error {
	if u.LongURL == "" {
		return ErrInvalidURL
	}
	parsed, err := url.ParseRequestURI(u.LongURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ErrInvalidURL
	}
	return nil
}
