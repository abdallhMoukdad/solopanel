# Install

## Supported OS
- Ubuntu 22.04
- Ubuntu 24.04
- RHEL-family (beta: rhel, rocky, almalinux)

## Requirements
- Root access on a server
- PostgreSQL running locally or reachable remotely
- Go 1.22+ for local source builds

## Installer (system packages + service units)
```bash
sudo ./installer/install.sh
```

The installer:
- Detects supported OS
- Installs Nginx, PHP-FPM, Node, Git, Redis, PostgreSQL, and certbot packages
- Configures firewall rules for SSH/HTTP/HTTPS
- Creates panel directories and `panel` service user
- Installs `solopanel-api` and `solopanel-worker` systemd units

## Configure environment
Copy `backend/.env.example` to `/etc/solopanel/panel.env` and set at least:
- `PANEL_DB_DSN`
- `PANEL_ADMIN_EMAIL`
- `PANEL_ADMIN_PASSWORD`
- `PANEL_ENV_ENCRYPTION_KEY`
- `PANEL_LETSENCRYPT_EMAIL`

Production secret integration options:
- `<VAR>_FILE` to read from mounted secret files
- `<VAR>_CMD` to fetch value via command (for example AWS/GCP/Vault CLIs)

Supported secret variables:
- `PANEL_DB_DSN`
- `PANEL_ADMIN_PASSWORD`
- `PANEL_ENV_ENCRYPTION_KEY`

Optional worker tuning:
- `PANEL_SSL_RENEW_INTERVAL`
- `PANEL_BACKUP_SCAN_INTERVAL`

Optional path overrides (useful for local dev):
- `PANEL_SITES_BASE_PATH`
- `PANEL_LOGS_BASE_PATH`

## Run from source (development)
```bash
make api
```

```bash
make worker
```

## Run migrations only
```bash
make migrate
```

## First login
1) Start API and worker.
2) Use `POST /auth/login` with your bootstrap admin credentials.
3) Use returned bearer token for protected routes.
