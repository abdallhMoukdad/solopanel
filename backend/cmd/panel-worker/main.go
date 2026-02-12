package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	backupservice "github.com/abdallhMoukdad/solopanel/internal/backup"
	"github.com/abdallhMoukdad/solopanel/internal/config"
	"github.com/abdallhMoukdad/solopanel/internal/database"
	"github.com/abdallhMoukdad/solopanel/internal/logger"
	sslservice "github.com/abdallhMoukdad/solopanel/internal/ssl"
	"github.com/abdallhMoukdad/solopanel/internal/store/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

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
	}

	siteStore := postgres.NewSiteStore(db)
	backupStore := postgres.NewBackupStore(db)
	sslStore := postgres.NewSSLCertStore(db)
	backup := backupservice.NewService(log, siteStore, backupStore)
	ssl := sslservice.NewService(log, siteStore, sslStore, cfg.LetsEncryptEmail, cfg.SSLRenewBefore, cfg.NginxReloadCommand)

	log.Info("worker started")

	heartbeatTicker := time.NewTicker(30 * time.Second)
	defer heartbeatTicker.Stop()

	renewTicker := time.NewTicker(cfg.SSLRenewInterval)
	defer renewTicker.Stop()

	backupTicker := time.NewTicker(cfg.BackupScanInterval)
	defer backupTicker.Stop()

	if err := ssl.RenewExpiring(ctx); err != nil {
		log.Warn("initial ssl renew cycle failed", "error", err)
	}
	if err := backup.RunScheduled(ctx); err != nil {
		log.Warn("initial backup scan failed", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			log.Info("worker shutting down")
			return
		case <-heartbeatTicker.C:
			heartbeatCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			err := db.Ping(heartbeatCtx)
			cancel()
			if err != nil {
				log.Warn("worker heartbeat database ping failed", "error", err)
				continue
			}

			log.Debug("worker heartbeat")
		case <-renewTicker.C:
			if err := ssl.RenewExpiring(ctx); err != nil {
				log.Warn("ssl renew cycle failed", "error", err)
			}
		case <-backupTicker.C:
			if err := backup.RunScheduled(ctx); err != nil {
				log.Warn("backup scan failed", "error", err)
			}
		}
	}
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
