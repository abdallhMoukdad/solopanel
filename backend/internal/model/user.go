package model

import "time"

type User struct {
	ID                int64      `json:"id"`
	Email             string     `json:"email"`
	PasswordHash      string     `json:"-"`
	APITokenHash      *string    `json:"-"`
	APITokenExpiresAt *time.Time `json:"-"`
	MFAEnabled        bool       `json:"mfa_enabled"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
