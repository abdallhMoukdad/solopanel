package backup

import "testing"

func TestValidateConfig(t *testing.T) {
	t.Parallel()

	err := validateConfig("24h", "local", map[string]string{"path": "/var/backups"})
	if err != nil {
		t.Fatalf("expected local config to pass: %v", err)
	}

	err = validateConfig("24h", "s3", map[string]string{"bucket": "my-bucket", "prefix": "solopanel"})
	if err != nil {
		t.Fatalf("expected s3 config to pass: %v", err)
	}

	err = validateConfig("invalid", "local", nil)
	if err == nil {
		t.Fatal("expected invalid schedule error")
	}

	err = validateConfig("24h", "s3", map[string]string{})
	if err == nil {
		t.Fatal("expected missing bucket error")
	}
}

func TestSafeName(t *testing.T) {
	t.Parallel()

	value := safeName("My App_01")
	if value != "my-app-01" {
		t.Fatalf("expected sanitized name, got %q", value)
	}
}
