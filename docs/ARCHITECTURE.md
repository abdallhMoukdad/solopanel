# Architecture

## Overview
Solo Panel is a single-server control plane with a Go API, a background worker,
and a React SPA. It provisions Nginx, PHP-FPM, and systemd services for Node
apps, and stores state in PostgreSQL.

## Components
- API: REST service for UI and automation
- Worker: background jobs for deploys, SSL, backups
- Provisioner: templates for Nginx, PHP-FPM, and systemd
- UI: React SPA
- Database: PostgreSQL

## Backend Packages
- `internal/config`: env-driven configuration loader
- `internal/database`: PostgreSQL pool and migration runner
- `internal/auth`: bootstrap admin and token authentication
- `internal/store/postgres`: SQL repositories (users, sites, audit logs)
- `internal/api`: HTTP handlers, auth middleware, validation
- `internal/deploy`: async deploy runner (clone/build/symlink/rollback)
- `internal/env`: encrypted environment variable service
- `internal/ssl`: certbot-backed SSL issue/renew service
- `internal/backup`: backup config/run/restore and scheduler logic
- `internal/provision`: server template renderer and filesystem layout helpers

## Request Flow
1) User requests an action from the UI.
2) API validates and writes to PostgreSQL.
3) Worker executes provisioning or deploy tasks.
4) Status and logs are persisted and streamed to the UI.

## Background Jobs
- SSL renewal scan runs on `PANEL_SSL_RENEW_INTERVAL`.
- Backup schedule scan runs on `PANEL_BACKUP_SCAN_INTERVAL`.
- Backup schedule values use Go duration format (for example: `24h`, `6h30m`).

## Auth Flow
1) Admin user is bootstrapped on first start from env vars.
2) Client calls `POST /auth/login` with email/password.
3) API returns bearer token with expiry.
4) Protected endpoints validate token hash + expiry on each request.

## Data Migrations
- SQL files in `backend/internal/database/migrations`
- Applied in lexical order
- Recorded in `schema_migrations`

## Filesystem Layout
- /var/www/panel/sites/<site>/releases/<timestamp>
- /var/www/panel/sites/<site>/current
- /var/www/panel/sites/<site>/shared
- /var/log/panel/<site>/

## Security Model
- Per-site Unix user with SFTP-only access
- Least privilege for filesystem and processes
- Audit log for config and deploy actions
