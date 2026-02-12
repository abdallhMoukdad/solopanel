package model

import "time"

type Deploy struct {
	ID          int64      `json:"id"`
	SiteID      int64      `json:"site_id"`
	CommitSHA   string     `json:"commit_sha,omitempty"`
	Status      string     `json:"status"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
	LogPath     string     `json:"log_path,omitempty"`
	ReleasePath string     `json:"release_path,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}
