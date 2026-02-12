package postgres

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/abdallhMoukdad/solopanel/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EnvVarStore struct {
	db *pgxpool.Pool
}

func NewEnvVarStore(db *pgxpool.Pool) *EnvVarStore {
	return &EnvVarStore{db: db}
}

func (s *EnvVarStore) ListBySiteID(ctx context.Context, siteID int64) ([]model.EnvVar, error) {
	const query = `
SELECT site_id, key, value_encrypted, updated_at
FROM env_vars
WHERE site_id = $1
ORDER BY key ASC`

	rows, err := s.db.Query(ctx, query, siteID)
	if err != nil {
		return nil, fmt.Errorf("list env vars: %w", err)
	}
	defer rows.Close()

	var vars []model.EnvVar
	for rows.Next() {
		var row model.EnvVar
		if err := rows.Scan(&row.SiteID, &row.Key, &row.Value, &row.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan env var: %w", err)
		}
		vars = append(vars, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate env vars: %w", err)
	}

	return vars, nil
}

func (s *EnvVarStore) ReplaceBySiteID(ctx context.Context, siteID int64, encryptedValues map[string]string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin env transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if _, err := tx.Exec(ctx, "DELETE FROM env_vars WHERE site_id = $1", siteID); err != nil {
		return fmt.Errorf("delete previous env vars: %w", err)
	}

	keys := make([]string, 0, len(encryptedValues))
	for key := range encryptedValues {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	now := time.Now().UTC()
	for _, key := range keys {
		if _, err := tx.Exec(
			ctx,
			"INSERT INTO env_vars (site_id, key, value_encrypted, updated_at) VALUES ($1, $2, $3, $4)",
			siteID,
			key,
			encryptedValues[key],
			now,
		); err != nil {
			return fmt.Errorf("insert env var %s: %w", key, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit env transaction: %w", err)
	}

	return nil
}
