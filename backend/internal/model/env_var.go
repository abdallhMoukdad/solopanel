package model

import "time"

type EnvVar struct {
	SiteID    int64     `json:"site_id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}
