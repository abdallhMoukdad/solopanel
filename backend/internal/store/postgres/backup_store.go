package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/abdallhMoukdad/solopanel/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrBackupNotFound = errors.New("backup not found")

type BackupStore struct {
	db *pgxpool.Pool
}

type BackupUpsertParams struct {
	SiteID       int64
	Schedule     string
	TargetType   string
	TargetConfig map[string]string
	Status       string
}

type BackupRunUpdateParams struct {
	Status       string
	LastRunAt    *time.Time
	LastArtifact *string
}

func NewBackupStore(db *pgxpool.Pool) *BackupStore {
	return &BackupStore{db: db}
}

func (s *BackupStore) Upsert(ctx context.Context, params BackupUpsertParams) (model.Backup, error) {
	payload, err := json.Marshal(params.TargetConfig)
	if err != nil {
		return model.Backup{}, fmt.Errorf("marshal backup target config: %w", err)
	}

	const query = `
INSERT INTO backups (site_id, schedule, target_type, target_config_json, status, updated_at)
VALUES ($1, $2, $3, $4::jsonb, $5, NOW())
ON CONFLICT (site_id)
DO UPDATE SET
  schedule = EXCLUDED.schedule,
  target_type = EXCLUDED.target_type,
  target_config_json = EXCLUDED.target_config_json,
  status = EXCLUDED.status,
  updated_at = NOW()
RETURNING id, site_id, schedule, target_type, target_config_json, last_run_at, status, COALESCE(last_artifact, ''), created_at, updated_at`

	var backup model.Backup
	var rawConfig []byte
	err = s.db.QueryRow(ctx, query,
		params.SiteID,
		params.Schedule,
		params.TargetType,
		string(payload),
		params.Status,
	).Scan(
		&backup.ID,
		&backup.SiteID,
		&backup.Schedule,
		&backup.TargetType,
		&rawConfig,
		&backup.LastRunAt,
		&backup.Status,
		&backup.LastArtifact,
		&backup.CreatedAt,
		&backup.UpdatedAt,
	)
	if err != nil {
		return model.Backup{}, fmt.Errorf("upsert backup config: %w", err)
	}

	if err := json.Unmarshal(rawConfig, &backup.TargetConfig); err != nil {
		return model.Backup{}, fmt.Errorf("unmarshal backup target config: %w", err)
	}

	return backup, nil
}

func (s *BackupStore) GetBySiteID(ctx context.Context, siteID int64) (model.Backup, error) {
	const query = `
SELECT id, site_id, schedule, target_type, target_config_json, last_run_at, status, COALESCE(last_artifact, ''), created_at, updated_at
FROM backups
WHERE site_id = $1`

	var backup model.Backup
	var rawConfig []byte
	err := s.db.QueryRow(ctx, query, siteID).Scan(
		&backup.ID,
		&backup.SiteID,
		&backup.Schedule,
		&backup.TargetType,
		&rawConfig,
		&backup.LastRunAt,
		&backup.Status,
		&backup.LastArtifact,
		&backup.CreatedAt,
		&backup.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Backup{}, ErrBackupNotFound
	}
	if err != nil {
		return model.Backup{}, fmt.Errorf("get backup by site id: %w", err)
	}

	if err := json.Unmarshal(rawConfig, &backup.TargetConfig); err != nil {
		return model.Backup{}, fmt.Errorf("unmarshal backup target config: %w", err)
	}

	return backup, nil
}

func (s *BackupStore) ListAll(ctx context.Context) ([]model.Backup, error) {
	const query = `
SELECT id, site_id, schedule, target_type, target_config_json, last_run_at, status, COALESCE(last_artifact, ''), created_at, updated_at
FROM backups
ORDER BY site_id ASC`

	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list backups: %w", err)
	}
	defer rows.Close()

	var backups []model.Backup
	for rows.Next() {
		var backup model.Backup
		var rawConfig []byte
		if err := rows.Scan(
			&backup.ID,
			&backup.SiteID,
			&backup.Schedule,
			&backup.TargetType,
			&rawConfig,
			&backup.LastRunAt,
			&backup.Status,
			&backup.LastArtifact,
			&backup.CreatedAt,
			&backup.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan backup: %w", err)
		}
		if err := json.Unmarshal(rawConfig, &backup.TargetConfig); err != nil {
			return nil, fmt.Errorf("unmarshal backup target config: %w", err)
		}
		backups = append(backups, backup)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate backups: %w", err)
	}

	return backups, nil
}

func (s *BackupStore) UpdateRunStatus(ctx context.Context, siteID int64, params BackupRunUpdateParams) (model.Backup, error) {
	const query = `
UPDATE backups
SET status = $2,
    last_run_at = COALESCE($3, last_run_at),
    last_artifact = COALESCE($4, last_artifact),
    updated_at = NOW()
WHERE site_id = $1
RETURNING id, site_id, schedule, target_type, target_config_json, last_run_at, status, COALESCE(last_artifact, ''), created_at, updated_at`

	var backup model.Backup
	var rawConfig []byte
	err := s.db.QueryRow(ctx, query, siteID, params.Status, params.LastRunAt, params.LastArtifact).Scan(
		&backup.ID,
		&backup.SiteID,
		&backup.Schedule,
		&backup.TargetType,
		&rawConfig,
		&backup.LastRunAt,
		&backup.Status,
		&backup.LastArtifact,
		&backup.CreatedAt,
		&backup.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Backup{}, ErrBackupNotFound
	}
	if err != nil {
		return model.Backup{}, fmt.Errorf("update backup run status: %w", err)
	}

	if err := json.Unmarshal(rawConfig, &backup.TargetConfig); err != nil {
		return model.Backup{}, fmt.Errorf("unmarshal backup target config: %w", err)
	}

	return backup, nil
}
