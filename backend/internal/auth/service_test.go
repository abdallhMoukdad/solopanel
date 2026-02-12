package auth

import (
	"context"
	"testing"
	"time"

	"github.com/abdallhMoukdad/solopanel/internal/model"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepo struct {
	user  model.User
	count int64
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (model.User, error) {
	if email == m.user.Email {
		return m.user, nil
	}
	return model.User{}, ErrInvalidCredentials
}

func (m *mockUserRepo) GetByTokenHash(ctx context.Context, tokenHash string) (model.User, error) {
	if m.user.APITokenHash != nil && *m.user.APITokenHash == tokenHash {
		return m.user, nil
	}
	return model.User{}, ErrUnauthorized
}

func (m *mockUserRepo) Count(ctx context.Context) (int64, error) {
	return m.count, nil
}

func (m *mockUserRepo) Create(ctx context.Context, email, passwordHash string) (model.User, error) {
	m.user = model.User{ID: 1, Email: email, PasswordHash: passwordHash}
	m.count = 1
	return m.user, nil
}

func (m *mockUserRepo) SaveToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error {
	m.user.APITokenHash = &tokenHash
	m.user.APITokenExpiresAt = &expiresAt
	return nil
}

func TestLoginSuccess(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("strong-password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generate hash: %v", err)
	}

	repo := &mockUserRepo{user: model.User{ID: 1, Email: "admin@example.com", PasswordHash: string(hash)}}
	service := NewService(repo, time.Hour)

	_, token, expiresAt, err := service.Login(context.Background(), "admin@example.com", "strong-password")
	if err != nil {
		t.Fatalf("login should succeed: %v", err)
	}

	if token == "" {
		t.Fatal("expected token")
	}

	if time.Until(expiresAt) <= 0 {
		t.Fatal("expected future expiration")
	}
}

func TestBootstrapAdmin(t *testing.T) {
	repo := &mockUserRepo{count: 0}
	service := NewService(repo, time.Hour)

	err := service.EnsureBootstrapAdmin(context.Background(), "owner@example.com", "very-strong-pass")
	if err != nil {
		t.Fatalf("bootstrap should succeed: %v", err)
	}

	if repo.count != 1 {
		t.Fatalf("expected 1 admin user, got %d", repo.count)
	}
}
