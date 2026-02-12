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

var ErrSSLCertNotFound = errors.New("ssl cert not found")

type SSLCertStore struct {
	db *pgxpool.Pool
}

type SSLCertUpsertParams struct {
	SiteID    int64
	Status    string
	IssuedAt  *time.Time
	ExpiresAt *time.Time
}

func NewSSLCertStore(db *pgxpool.Pool) *SSLCertStore {
	return &SSLCertStore{db: db}
}

func (s *SSLCertStore) Upsert(ctx context.Context, params SSLCertUpsertParams) (model.SSLCert, error) {
	const query = `
INSERT INTO ssl_certs (site_id, status, issued_at, expires_at, updated_at)
VALUES ($1, $2, $3, $4, NOW())
ON CONFLICT (site_id)
DO UPDATE SET
  status = EXCLUDED.status,
  issued_at = EXCLUDED.issued_at,
  expires_at = EXCLUDED.expires_at,
  updated_at = NOW()
RETURNING id, site_id, status, issued_at, expires_at, updated_at`

	var cert model.SSLCert
	err := s.db.QueryRow(ctx, query,
		params.SiteID,
		params.Status,
		params.IssuedAt,
		params.ExpiresAt,
	).Scan(
		&cert.ID,
		&cert.SiteID,
		&cert.Status,
		&cert.IssuedAt,
		&cert.ExpiresAt,
		&cert.UpdatedAt,
	)
	if err != nil {
		return model.SSLCert{}, fmt.Errorf("upsert ssl cert: %w", err)
	}

	return cert, nil
}

func (s *SSLCertStore) GetBySiteID(ctx context.Context, siteID int64) (model.SSLCert, error) {
	const query = `
SELECT id, site_id, status, issued_at, expires_at, updated_at
FROM ssl_certs
WHERE site_id = $1`

	var cert model.SSLCert
	err := s.db.QueryRow(ctx, query, siteID).Scan(
		&cert.ID,
		&cert.SiteID,
		&cert.Status,
		&cert.IssuedAt,
		&cert.ExpiresAt,
		&cert.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.SSLCert{}, ErrSSLCertNotFound
	}
	if err != nil {
		return model.SSLCert{}, fmt.Errorf("get ssl cert by site id: %w", err)
	}

	return cert, nil
}

func (s *SSLCertStore) ListExpiring(ctx context.Context, before time.Time) ([]model.SSLCert, error) {
	const query = `
SELECT id, site_id, status, issued_at, expires_at, updated_at
FROM ssl_certs
WHERE status = 'issued'
  AND expires_at IS NOT NULL
  AND expires_at <= $1
ORDER BY expires_at ASC`

	rows, err := s.db.Query(ctx, query, before)
	if err != nil {
		return nil, fmt.Errorf("list expiring ssl certs: %w", err)
	}
	defer rows.Close()

	var certs []model.SSLCert
	for rows.Next() {
		var cert model.SSLCert
		if err := rows.Scan(
			&cert.ID,
			&cert.SiteID,
			&cert.Status,
			&cert.IssuedAt,
			&cert.ExpiresAt,
			&cert.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan ssl cert: %w", err)
		}
		certs = append(certs, cert)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate ssl certs: %w", err)
	}

	return certs, nil
}
