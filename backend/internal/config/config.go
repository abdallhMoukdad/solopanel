package config

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr               string
	DBDSN              string
	DBConnectTimeout   time.Duration
	DBMaxConns         int32
	DBMinConns         int32
	LogLevel           string
	ShutdownTimeout    time.Duration
	AutoMigrate        bool
	AdminBootstrap     bool
	AdminEmail         string
	AdminPassword      string
	AuthTokenTTL       time.Duration
	EnvEncryptionKey   string
	SitesBasePath      string
	LogsBasePath       string
	LetsEncryptEmail   string
	SSLRenewBefore     time.Duration
	SSLRenewInterval   time.Duration
	BackupScanInterval time.Duration
	NginxReloadCommand string
}

func Load() (Config, error) {
	dbDSN, err := getSecretValue("PANEL_DB_DSN")
	if err != nil {
		return Config{}, err
	}

	adminPassword, err := getSecretValue("PANEL_ADMIN_PASSWORD")
	if err != nil {
		return Config{}, err
	}

	envEncryptionKey, err := getSecretValue("PANEL_ENV_ENCRYPTION_KEY")
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Addr:               getEnv("PANEL_ADDR", ":8080"),
		DBDSN:              dbDSN,
		DBConnectTimeout:   5 * time.Second,
		DBMaxConns:         10,
		DBMinConns:         1,
		LogLevel:           getEnv("PANEL_LOG_LEVEL", "info"),
		ShutdownTimeout:    10 * time.Second,
		AutoMigrate:        getEnvBool("PANEL_AUTO_MIGRATE", true),
		AdminBootstrap:     getEnvBool("PANEL_ADMIN_BOOTSTRAP", true),
		AdminEmail:         os.Getenv("PANEL_ADMIN_EMAIL"),
		AdminPassword:      adminPassword,
		AuthTokenTTL:       24 * time.Hour,
		EnvEncryptionKey:   envEncryptionKey,
		SitesBasePath:      getEnv("PANEL_SITES_BASE_PATH", "/var/www/panel/sites"),
		LogsBasePath:       getEnv("PANEL_LOGS_BASE_PATH", "/var/log/panel"),
		LetsEncryptEmail:   os.Getenv("PANEL_LETSENCRYPT_EMAIL"),
		SSLRenewBefore:     30 * 24 * time.Hour,
		SSLRenewInterval:   12 * time.Hour,
		BackupScanInterval: 5 * time.Minute,
		NginxReloadCommand: getEnv("PANEL_NGINX_RELOAD_COMMAND", "nginx -s reload"),
	}

	if value := os.Getenv("PANEL_SHUTDOWN_TIMEOUT"); value != "" {
		timeout, err := time.ParseDuration(value)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PANEL_SHUTDOWN_TIMEOUT: %w", err)
		}
		cfg.ShutdownTimeout = timeout
	}

	if value := os.Getenv("PANEL_DB_CONNECT_TIMEOUT"); value != "" {
		timeout, err := time.ParseDuration(value)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PANEL_DB_CONNECT_TIMEOUT: %w", err)
		}
		cfg.DBConnectTimeout = timeout
	}

	if value := os.Getenv("PANEL_AUTH_TOKEN_TTL"); value != "" {
		ttl, err := time.ParseDuration(value)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PANEL_AUTH_TOKEN_TTL: %w", err)
		}
		cfg.AuthTokenTTL = ttl
	}

	if value := os.Getenv("PANEL_SSL_RENEW_BEFORE"); value != "" {
		duration, err := time.ParseDuration(value)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PANEL_SSL_RENEW_BEFORE: %w", err)
		}
		cfg.SSLRenewBefore = duration
	}

	if value := os.Getenv("PANEL_SSL_RENEW_INTERVAL"); value != "" {
		duration, err := time.ParseDuration(value)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PANEL_SSL_RENEW_INTERVAL: %w", err)
		}
		cfg.SSLRenewInterval = duration
	}

	if value := os.Getenv("PANEL_BACKUP_SCAN_INTERVAL"); value != "" {
		duration, err := time.ParseDuration(value)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PANEL_BACKUP_SCAN_INTERVAL: %w", err)
		}
		cfg.BackupScanInterval = duration
	}

	if value := os.Getenv("PANEL_DB_MAX_CONNS"); value != "" {
		parsed, err := parseInt32(value)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PANEL_DB_MAX_CONNS: %w", err)
		}
		cfg.DBMaxConns = parsed
	}

	if value := os.Getenv("PANEL_DB_MIN_CONNS"); value != "" {
		parsed, err := parseInt32(value)
		if err != nil {
			return Config{}, fmt.Errorf("invalid PANEL_DB_MIN_CONNS: %w", err)
		}
		cfg.DBMinConns = parsed
	}

	if cfg.DBMinConns > cfg.DBMaxConns {
		return Config{}, fmt.Errorf("PANEL_DB_MIN_CONNS cannot be greater than PANEL_DB_MAX_CONNS")
	}
	if cfg.EnvEncryptionKey == "" {
		return Config{}, fmt.Errorf("PANEL_ENV_ENCRYPTION_KEY is required")
	}
	if cfg.SitesBasePath == "" {
		return Config{}, fmt.Errorf("PANEL_SITES_BASE_PATH is required")
	}
	if cfg.LogsBasePath == "" {
		return Config{}, fmt.Errorf("PANEL_LOGS_BASE_PATH is required")
	}
	if cfg.SSLRenewBefore <= 0 {
		return Config{}, fmt.Errorf("PANEL_SSL_RENEW_BEFORE must be greater than 0")
	}
	if cfg.SSLRenewInterval <= 0 {
		return Config{}, fmt.Errorf("PANEL_SSL_RENEW_INTERVAL must be greater than 0")
	}
	if cfg.BackupScanInterval <= 0 {
		return Config{}, fmt.Errorf("PANEL_BACKUP_SCAN_INTERVAL must be greater than 0")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	switch value {
	case "1", "true", "TRUE", "yes", "YES", "on", "ON":
		return true
	default:
		return false
	}
}

func parseInt32(value string) (int32, error) {
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, err
	}
	return int32(parsed), nil
}

func getSecretValue(key string) (string, error) {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value, nil
	}

	filePathKey := key + "_FILE"
	if filePath := strings.TrimSpace(os.Getenv(filePathKey)); filePath != "" {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("read %s: %w", filePathKey, err)
		}
		return strings.TrimSpace(string(data)), nil
	}

	commandKey := key + "_CMD"
	if command := strings.TrimSpace(os.Getenv(commandKey)); command != "" {
		output, err := exec.Command("sh", "-c", command).Output()
		if err != nil {
			return "", fmt.Errorf("run %s: %w", commandKey, err)
		}
		return strings.TrimSpace(string(output)), nil
	}

	return "", nil
}
