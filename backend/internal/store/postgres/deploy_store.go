package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/abdallhMoukdad/solopanel/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrDeployNotFound = errors.New("deploy not found")

type DeployStore struct {
	db *pgxpool.Pool
}

type DeployCreateParams struct {
	SiteID      int64
	CommitSHA   string
	Status      string
	LogPath     string
	ReleasePath string
}

type DeployUpdateParams struct {
	Status      string
	StartedAt   *time.Time
	FinishedAt  *time.Time
	LogPath     *string
	ReleasePath *string
}

func NewDeployStore(db *pgxpool.Pool) *DeployStore {
	return &DeployStore{db: db}
}

func (s *DeployStore) Create(ctx context.Context, params DeployCreateParams) (model.Deploy, error) {
	const query = `
INSERT INTO deploys (site_id, commit_sha, status, log_path, release_path)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, site_id, commit_sha, status, started_at, finished_at, log_path, release_path, created_at`

	var deploy model.Deploy
	err := s.db.QueryRow(ctx, query,
		params.SiteID,
		params.CommitSHA,
		params.Status,
		params.LogPath,
		params.ReleasePath,
	).Scan(
		&deploy.ID,
		&deploy.SiteID,
		&deploy.CommitSHA,
		&deploy.Status,
		&deploy.StartedAt,
		&deploy.FinishedAt,
		&deploy.LogPath,
		&deploy.ReleasePath,
		&deploy.CreatedAt,
	)
	if err != nil {
		return model.Deploy{}, fmt.Errorf("create deploy: %w", err)
	}

	return deploy, nil
}

func (s *DeployStore) Update(ctx context.Context, deployID int64, params DeployUpdateParams) (model.Deploy, error) {
	const query = `
UPDATE deploys
SET status = $2,
    started_at = COALESCE($3, started_at),
    finished_at = COALESCE($4, finished_at),
    log_path = COALESCE($5, log_path),
    release_path = COALESCE($6, release_path)
WHERE id = $1
RETURNING id, site_id, commit_sha, status, started_at, finished_at, log_path, release_path, created_at`

	var deploy model.Deploy
	err := s.db.QueryRow(ctx, query,
		deployID,
		params.Status,
		params.StartedAt,
		params.FinishedAt,
		params.LogPath,
		params.ReleasePath,
	).Scan(
		&deploy.ID,
		&deploy.SiteID,
		&deploy.CommitSHA,
		&deploy.Status,
		&deploy.StartedAt,
		&deploy.FinishedAt,
		&deploy.LogPath,
		&deploy.ReleasePath,
		&deploy.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Deploy{}, ErrDeployNotFound
	}
	if err != nil {
		return model.Deploy{}, fmt.Errorf("update deploy: %w", err)
	}

	return deploy, nil
}

func (s *DeployStore) GetByID(ctx context.Context, id int64) (model.Deploy, error) {
	const query = `
SELECT id, site_id, commit_sha, status, started_at, finished_at, log_path, release_path, created_at
FROM deploys
WHERE id = $1`

	var deploy model.Deploy
	err := s.db.QueryRow(ctx, query, id).Scan(
		&deploy.ID,
		&deploy.SiteID,
		&deploy.CommitSHA,
		&deploy.Status,
		&deploy.StartedAt,
		&deploy.FinishedAt,
		&deploy.LogPath,
		&deploy.ReleasePath,
		&deploy.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Deploy{}, ErrDeployNotFound
	}
	if err != nil {
		return model.Deploy{}, fmt.Errorf("get deploy by id: %w", err)
	}

	return deploy, nil
}

func (s *DeployStore) ListBySite(ctx context.Context, siteID int64) ([]model.Deploy, error) {
	const query = `
SELECT id, site_id, commit_sha, status, started_at, finished_at, log_path, release_path, created_at
FROM deploys
WHERE site_id = $1
ORDER BY created_at DESC`

	rows, err := s.db.Query(ctx, query, siteID)
	if err != nil {
		return nil, fmt.Errorf("list deploys by site: %w", err)
	}
	defer rows.Close()

	var deploys []model.Deploy
	for rows.Next() {
		var deploy model.Deploy
		if err := rows.Scan(
			&deploy.ID,
			&deploy.SiteID,
			&deploy.CommitSHA,
			&deploy.Status,
			&deploy.StartedAt,
			&deploy.FinishedAt,
			&deploy.LogPath,
			&deploy.ReleasePath,
			&deploy.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan deploy: %w", err)
		}
		deploys = append(deploys, deploy)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate deploys: %w", err)
	}

	return deploys, nil
}
