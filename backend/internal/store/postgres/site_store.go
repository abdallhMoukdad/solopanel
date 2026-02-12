package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/abdallhMoukdad/solopanel/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrSiteNotFound = errors.New("site not found")
var ErrSiteConflict = errors.New("site conflict")

type SiteStore struct {
	db *pgxpool.Pool
}

type SiteCreateParams struct {
	Name     string
	Domain   string
	Runtime  string
	RepoURL  string
	RootPath string
	Status   string
}

type SiteUpdateParams struct {
	Name    *string
	Domain  *string
	RepoURL *string
	Status  *string
}

func NewSiteStore(db *pgxpool.Pool) *SiteStore {
	return &SiteStore{db: db}
}

func (s *SiteStore) Create(ctx context.Context, params SiteCreateParams) (model.Site, error) {
	const query = `
INSERT INTO sites (name, domain, runtime, repo_url, root_path, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, name, domain, runtime, repo_url, root_path, status, created_at, updated_at`

	var site model.Site
	err := s.db.QueryRow(ctx, query,
		params.Name,
		params.Domain,
		params.Runtime,
		params.RepoURL,
		params.RootPath,
		params.Status,
	).Scan(
		&site.ID,
		&site.Name,
		&site.Domain,
		&site.Runtime,
		&site.RepoURL,
		&site.RootPath,
		&site.Status,
		&site.CreatedAt,
		&site.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.Site{}, ErrSiteConflict
		}
		return model.Site{}, fmt.Errorf("create site: %w", err)
	}

	return site, nil
}

func (s *SiteStore) List(ctx context.Context) ([]model.Site, error) {
	const query = `
SELECT id, name, domain, runtime, repo_url, root_path, status, created_at, updated_at
FROM sites
ORDER BY created_at DESC`

	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list sites: %w", err)
	}
	defer rows.Close()

	var sites []model.Site
	for rows.Next() {
		var site model.Site
		if err := rows.Scan(
			&site.ID,
			&site.Name,
			&site.Domain,
			&site.Runtime,
			&site.RepoURL,
			&site.RootPath,
			&site.Status,
			&site.CreatedAt,
			&site.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan site: %w", err)
		}
		sites = append(sites, site)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sites: %w", err)
	}

	return sites, nil
}

func (s *SiteStore) GetByID(ctx context.Context, id int64) (model.Site, error) {
	const query = `
SELECT id, name, domain, runtime, repo_url, root_path, status, created_at, updated_at
FROM sites
WHERE id = $1`

	var site model.Site
	err := s.db.QueryRow(ctx, query, id).Scan(
		&site.ID,
		&site.Name,
		&site.Domain,
		&site.Runtime,
		&site.RepoURL,
		&site.RootPath,
		&site.Status,
		&site.CreatedAt,
		&site.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Site{}, ErrSiteNotFound
	}
	if err != nil {
		return model.Site{}, fmt.Errorf("get site by id: %w", err)
	}

	return site, nil
}

func (s *SiteStore) Update(ctx context.Context, id int64, params SiteUpdateParams) (model.Site, error) {
	current, err := s.GetByID(ctx, id)
	if err != nil {
		return model.Site{}, err
	}

	if params.Name != nil {
		current.Name = *params.Name
	}
	if params.Domain != nil {
		current.Domain = *params.Domain
	}
	if params.RepoURL != nil {
		current.RepoURL = *params.RepoURL
	}
	if params.Status != nil {
		current.Status = *params.Status
	}

	const query = `
UPDATE sites
SET name = $2,
    domain = $3,
    repo_url = $4,
    status = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING id, name, domain, runtime, repo_url, root_path, status, created_at, updated_at`

	var updated model.Site
	err = s.db.QueryRow(ctx, query, id, current.Name, current.Domain, current.RepoURL, current.Status).Scan(
		&updated.ID,
		&updated.Name,
		&updated.Domain,
		&updated.Runtime,
		&updated.RepoURL,
		&updated.RootPath,
		&updated.Status,
		&updated.CreatedAt,
		&updated.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.Site{}, ErrSiteConflict
		}
		return model.Site{}, fmt.Errorf("update site: %w", err)
	}

	return updated, nil
}

func (s *SiteStore) Delete(ctx context.Context, id int64) error {
	result, err := s.db.Exec(ctx, "DELETE FROM sites WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete site: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrSiteNotFound
	}
	return nil
}
