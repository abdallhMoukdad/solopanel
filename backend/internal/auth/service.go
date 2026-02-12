package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/abdallhMoukdad/solopanel/internal/model"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
)

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (model.User, error)
	Count(ctx context.Context) (int64, error)
	Create(ctx context.Context, email, passwordHash string) (model.User, error)
	SaveToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error
}

type Service struct {
	users    UserRepository
	tokenTTL time.Duration
}

func NewService(users UserRepository, tokenTTL time.Duration) *Service {
	return &Service{users: users, tokenTTL: tokenTTL}
}

func (s *Service) Login(ctx context.Context, email, password string) (model.User, string, time.Time, error) {
	user, err := s.users.GetByEmail(ctx, normalizeEmail(email))
	if err != nil {
		return model.User{}, "", time.Time{}, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return model.User{}, "", time.Time{}, ErrInvalidCredentials
	}

	token, tokenHash, err := generateTokenPair()
	if err != nil {
		return model.User{}, "", time.Time{}, fmt.Errorf("generate token: %w", err)
	}

	expiresAt := time.Now().Add(s.tokenTTL)
	if err := s.users.SaveToken(ctx, user.ID, tokenHash, expiresAt); err != nil {
		return model.User{}, "", time.Time{}, fmt.Errorf("save token: %w", err)
	}

	return user, token, expiresAt, nil
}

func (s *Service) AuthenticateToken(ctx context.Context, token string) (model.User, error) {
	if token == "" {
		return model.User{}, ErrUnauthorized
	}

	tokenHash := hashToken(token)
	user, err := s.users.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return model.User{}, ErrUnauthorized
	}

	if user.APITokenExpiresAt == nil || time.Now().After(*user.APITokenExpiresAt) {
		return model.User{}, ErrUnauthorized
	}

	return user, nil
}

func (s *Service) EnsureBootstrapAdmin(ctx context.Context, email, password string) error {
	if email == "" || password == "" {
		return nil
	}

	count, err := s.users.Count(ctx)
	if err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		return nil
	}

	if len(password) < 10 {
		return fmt.Errorf("admin password must be at least 10 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	_, err = s.users.Create(ctx, normalizeEmail(email), string(hash))
	if err != nil {
		return fmt.Errorf("create bootstrap admin: %w", err)
	}

	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func generateTokenPair() (string, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	token := hex.EncodeToString(raw)
	return token, hashToken(token), nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
