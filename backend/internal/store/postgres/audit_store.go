package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditStore struct {
	db *pgxpool.Pool
}

func NewAuditStore(db *pgxpool.Pool) *AuditStore {
	return &AuditStore{db: db}
}

func (s *AuditStore) Log(ctx context.Context, userID *int64, action, resource string, meta map[string]any) error {
	if meta == nil {
		meta = map[string]any{}
	}

	payload, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("marshal audit metadata: %w", err)
	}

	const query = `
INSERT INTO audit_logs (user_id, action, resource, meta_json)
VALUES ($1, $2, $3, $4::jsonb)`

	if _, err := s.db.Exec(ctx, query, userID, action, resource, string(payload)); err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}

	return nil
}
