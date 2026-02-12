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

var ErrUserNotFound = errors.New("user not found")

type UserStore struct {
	db *pgxpool.Pool
}

func NewUserStore(db *pgxpool.Pool) *UserStore {
	return &UserStore{db: db}
}

func (s *UserStore) GetByEmail(ctx context.Context, email string) (model.User, error) {
	const query = `
SELECT id, email, password_hash, api_token_hash, api_token_expires_at, mfa_enabled, created_at, updated_at
FROM users
WHERE email = $1`

	var user model.User
	err := s.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.APITokenHash,
		&user.APITokenExpiresAt,
		&user.MFAEnabled,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrUserNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("query user by email: %w", err)
	}

	return user, nil
}

func (s *UserStore) GetByTokenHash(ctx context.Context, tokenHash string) (model.User, error) {
	const query = `
SELECT id, email, password_hash, api_token_hash, api_token_expires_at, mfa_enabled, created_at, updated_at
FROM users
WHERE api_token_hash = $1`

	var user model.User
	err := s.db.QueryRow(ctx, query, tokenHash).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.APITokenHash,
		&user.APITokenExpiresAt,
		&user.MFAEnabled,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrUserNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("query user by token hash: %w", err)
	}

	return user, nil
}

func (s *UserStore) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return count, nil
}

func (s *UserStore) Create(ctx context.Context, email, passwordHash string) (model.User, error) {
	const query = `
INSERT INTO users (email, password_hash)
VALUES ($1, $2)
RETURNING id, email, password_hash, api_token_hash, api_token_expires_at, mfa_enabled, created_at, updated_at`

	var user model.User
	err := s.db.QueryRow(ctx, query, email, passwordHash).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.APITokenHash,
		&user.APITokenExpiresAt,
		&user.MFAEnabled,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return model.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *UserStore) SaveToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error {
	const query = `
UPDATE users
SET api_token_hash = $2,
    api_token_expires_at = $3,
    updated_at = NOW()
WHERE id = $1`

	if _, err := s.db.Exec(ctx, query, userID, tokenHash, expiresAt); err != nil {
		return fmt.Errorf("save token: %w", err)
	}

	return nil
}
