package env

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"github.com/abdallhMoukdad/solopanel/internal/model"
	"github.com/abdallhMoukdad/solopanel/internal/store/postgres"
)

var envVarNamePattern = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

type Service struct {
	sites *postgres.SiteStore
	store *postgres.EnvVarStore
	aead  cipher.AEAD
}

func NewService(sites *postgres.SiteStore, store *postgres.EnvVarStore, encryptionSecret string) (*Service, error) {
	key := sha256.Sum256([]byte(encryptionSecret))

	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}

	return &Service{
		sites: sites,
		store: store,
		aead:  aead,
	}, nil
}

func (s *Service) GetBySiteID(ctx context.Context, siteID int64) ([]model.EnvVar, error) {
	if _, err := s.sites.GetByID(ctx, siteID); err != nil {
		return nil, err
	}

	rows, err := s.store.ListBySiteID(ctx, siteID)
	if err != nil {
		return nil, err
	}

	result := make([]model.EnvVar, 0, len(rows))
	for _, row := range rows {
		value, err := s.decrypt(row.Value)
		if err != nil {
			return nil, fmt.Errorf("decrypt env var %s: %w", row.Key, err)
		}
		row.Value = value
		result = append(result, row)
	}

	return result, nil
}

func (s *Service) ReplaceBySiteID(ctx context.Context, siteID int64, values map[string]string) ([]model.EnvVar, error) {
	if _, err := s.sites.GetByID(ctx, siteID); err != nil {
		return nil, err
	}

	encrypted := make(map[string]string, len(values))
	sanitized := make(map[string]string, len(values))
	for rawKey, rawValue := range values {
		key := strings.TrimSpace(rawKey)
		if !envVarNamePattern.MatchString(key) {
			return nil, fmt.Errorf("invalid env var key %q", rawKey)
		}

		encryptedValue, err := s.encrypt(rawValue)
		if err != nil {
			return nil, fmt.Errorf("encrypt env var %s: %w", key, err)
		}
		encrypted[key] = encryptedValue
		sanitized[key] = rawValue
	}

	if err := s.store.ReplaceBySiteID(ctx, siteID, encrypted); err != nil {
		return nil, err
	}

	keys := make([]string, 0, len(sanitized))
	for key := range sanitized {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	result := make([]model.EnvVar, 0, len(keys))
	for _, key := range keys {
		result = append(result, model.EnvVar{SiteID: siteID, Key: key, Value: sanitized[key]})
	}

	return result, nil
}

func (s *Service) encrypt(plaintext string) (string, error) {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := s.aead.Seal(nil, nonce, []byte(plaintext), nil)
	payload := append(nonce, ciphertext...)
	return base64.StdEncoding.EncodeToString(payload), nil
}

func (s *Service) decrypt(encoded string) (string, error) {
	payload, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}

	nonceSize := s.aead.NonceSize()
	if len(payload) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce := payload[:nonceSize]
	ciphertext := payload[nonceSize:]

	plaintext, err := s.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
