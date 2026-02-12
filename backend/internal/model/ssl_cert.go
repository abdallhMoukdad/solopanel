package model

import "time"

type SSLCert struct {
	ID        int64      `json:"id"`
	SiteID    int64      `json:"site_id"`
	Status    string     `json:"status"`
	IssuedAt  *time.Time `json:"issued_at,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	UpdatedAt time.Time  `json:"updated_at"`
}
