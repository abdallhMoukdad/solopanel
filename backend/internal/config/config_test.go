package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetSecretValueFromFile(t *testing.T) {
	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(secretPath, []byte("from-file\n"), 0o600); err != nil {
		t.Fatalf("write secret file: %v", err)
	}

	t.Setenv("PANEL_DB_DSN", "")
	t.Setenv("PANEL_DB_DSN_FILE", secretPath)
	t.Setenv("PANEL_DB_DSN_CMD", "")

	value, err := getSecretValue("PANEL_DB_DSN")
	if err != nil {
		t.Fatalf("get secret value: %v", err)
	}

	if value != "from-file" {
		t.Fatalf("expected from-file, got %q", value)
	}
}

func TestGetSecretValueFromCommand(t *testing.T) {
	t.Setenv("PANEL_DB_DSN", "")
	t.Setenv("PANEL_DB_DSN_FILE", "")
	t.Setenv("PANEL_DB_DSN_CMD", "printf command-value")

	value, err := getSecretValue("PANEL_DB_DSN")
	if err != nil {
		t.Fatalf("get secret value: %v", err)
	}

	if value != "command-value" {
		t.Fatalf("expected command-value, got %q", value)
	}
}

func TestGetSecretValuePriority(t *testing.T) {
	t.Setenv("PANEL_DB_DSN", "from-env")
	t.Setenv("PANEL_DB_DSN_FILE", "/tmp/does-not-matter")
	t.Setenv("PANEL_DB_DSN_CMD", "printf ignored")

	value, err := getSecretValue("PANEL_DB_DSN")
	if err != nil {
		t.Fatalf("get secret value: %v", err)
	}

	if value != "from-env" {
		t.Fatalf("expected from-env, got %q", value)
	}
}
