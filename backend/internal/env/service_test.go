package env

import (
	"testing"

	"github.com/abdallhMoukdad/solopanel/internal/store/postgres"
)

func TestEncryptDecrypt(t *testing.T) {
	t.Parallel()

	service, err := NewService(&postgres.SiteStore{}, &postgres.EnvVarStore{}, "my-test-secret")
	if err != nil {
		t.Fatalf("create env service: %v", err)
	}

	plaintext := "postgres://user:pass@localhost:5432/app"
	encrypted, err := service.encrypt(plaintext)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	if encrypted == plaintext {
		t.Fatal("encrypted value should differ from plaintext")
	}

	decrypted, err := service.decrypt(encrypted)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}

	if decrypted != plaintext {
		t.Fatalf("expected %q, got %q", plaintext, decrypted)
	}
}

func TestEnvVarNamePattern(t *testing.T) {
	t.Parallel()

	valid := []string{"APP_ENV", "DB_URL", "MY_VALUE_1"}
	for _, item := range valid {
		if !envVarNamePattern.MatchString(item) {
			t.Fatalf("expected %q to be valid", item)
		}
	}

	invalid := []string{"app_env", "1VALUE", "BAD-NAME", "SPACE KEY"}
	for _, item := range invalid {
		if envVarNamePattern.MatchString(item) {
			t.Fatalf("expected %q to be invalid", item)
		}
	}
}
