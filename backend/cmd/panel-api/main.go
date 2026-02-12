package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/abdallhMoukdad/solopanel/internal/api"
	"github.com/abdallhMoukdad/solopanel/internal/auth"
	backupservice "github.com/abdallhMoukdad/solopanel/internal/backup"
	"github.com/abdallhMoukdad/solopanel/internal/config"
	"github.com/abdallhMoukdad/solopanel/internal/database"
	"github.com/abdallhMoukdad/solopanel/internal/deploy"
	envservice "github.com/abdallhMoukdad/solopanel/internal/env"
	"github.com/abdallhMoukdad/solopanel/internal/logger"
	"github.com/abdallhMoukdad/solopanel/internal/server"
	sslservice "github.com/abdallhMoukdad/solopanel/internal/ssl"
	"github.com/abdallhMoukdad/solopanel/internal/store/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logger.New(cfg.LogLevel)

	db, err := connectDatabaseWithRetry(ctx, cfg, log)
	if err != nil {
		log.Error("database connection failed", "error", err)
		return
	}
	defer db.Close()

	migrator := database.NewMigrator(db)
	if cfg.AutoMigrate {
		if err := migrator.Up(ctx); err != nil {
			log.Error("database migration failed", "error", err)
			return
		}
		log.Info("database migrations applied")
	}

	userStore := postgres.NewUserStore(db)
	authService := auth.NewService(userStore, cfg.AuthTokenTTL)
	if cfg.AdminBootstrap {
		if err := authService.EnsureBootstrapAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
			log.Error("bootstrap admin failed", "error", err)
			return
		}
	}

	auditStore := postgres.NewAuditStore(db)
	siteStore := postgres.NewSiteStore(db)
	envStore := postgres.NewEnvVarStore(db)
	backupStore := postgres.NewBackupStore(db)
	deployStore := postgres.NewDeployStore(db)
	sslStore := postgres.NewSSLCertStore(db)
	envVarService, err := envservice.NewService(siteStore, envStore, cfg.EnvEncryptionKey)
	if err != nil {
		log.Error("environment variable service setup failed", "error", err)
		return
	}
	backupService := backupservice.NewService(log, siteStore, backupStore)
	deployService := deploy.NewService(log, deployStore, siteStore)
	sslService := sslservice.NewService(log, siteStore, sslStore, cfg.LetsEncryptEmail, cfg.SSLRenewBefore, cfg.NginxReloadCommand)
	apiHandler := api.New(
		log,
		authService,
		siteStore,
		envVarService,
		backupService,
		deployService,
		sslService,
		auditStore,
		db,
		cfg.SitesBasePath,
		cfg.LogsBasePath,
	)

	srv := server.New(cfg, log, apiHandler)

	go func() {
		log.Info("api listening", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("api server failed", "error", err)
		}
	}()

	shutdownOnSignal(srv, cfg.ShutdownTimeout, log)
}

func connectDatabaseWithRetry(ctx context.Context, cfg config.Config, log *slog.Logger) (*pgxpool.Pool, error) {
	var lastErr error
	for attempt := 1; attempt <= 30; attempt++ {
		db, err := database.NewPool(ctx, cfg)
		if err == nil {
			return db, nil
		}

		lastErr = err
		log.Warn("database connection attempt failed", "attempt", attempt, "error", err)
		time.Sleep(500 * time.Millisecond)
	}

	return nil, lastErr
}

func shutdownOnSignal(srv *http.Server, timeout time.Duration, log *slog.Logger) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	log.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
	}
}
