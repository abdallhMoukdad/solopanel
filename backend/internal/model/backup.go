package model

import "time"

type Backup struct {
	ID           int64             `json:"id"`
	SiteID       int64             `json:"site_id"`
	Schedule     string            `json:"schedule"`
	TargetType   string            `json:"target_type"`
	TargetConfig map[string]string `json:"target_config"`
	LastRunAt    *time.Time        `json:"last_run_at,omitempty"`
	Status       string            `json:"status"`
	LastArtifact string            `json:"last_artifact,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}
