# Solo Panel

Solo Panel is a lightweight, single-server control panel for solo developers. It focuses on fast, reliable deployments for PHP and Node apps with secure defaults and minimal setup.

## Status
Pre-alpha. APIs and internal structure will change.

## Goals
- One-command install on Ubuntu 22.04/24.04 (RHEL beta)
- Git-based deploys with one-click rollback
- Auto SSL with clear status and renewal
- Low memory footprint and simple UX

## MVP Features
- Site management (domain, runtime, repo)
- Deploy pipeline (manual + webhook)
- Environment variables
- Logs (deploy + runtime)
- Backups (local + S3-compatible)
- PHP-FPM, Node (SSR), static sites

## Current Implementation
- Go API and worker processes
- PostgreSQL connection pool and SQL migration runner
- Bootstrap admin flow and token-based auth (`POST /auth/login`)
- Site CRUD endpoints (`GET/POST/PATCH/DELETE /sites`)
- Backup config/run/restore endpoints with worker scheduling
- SSL issuance/status endpoints with certbot integration
- Deploy trigger/history/log/rollback endpoints
- Encrypted environment variable management endpoints
- Secret-source config support via `_FILE` and `_CMD` inputs
- Audit logging for login and site mutations
- Worker loops for SSL renewal and scheduled backups
- Provisioning templates for Nginx, PHP-FPM, and Node systemd services

## Repository Layout
- backend/      Go API and worker
- frontend/     React SPA
- installer/    OS installer scripts
- docs/         Architecture, install, roadmap
- scripts/      Dev and ops helpers

## Local Development
1) Configure environment:
   - Copy `backend/.env.example`
   - Set `PANEL_DB_DSN`, `PANEL_ADMIN_EMAIL`, `PANEL_ADMIN_PASSWORD`, `PANEL_ENV_ENCRYPTION_KEY`, `PANEL_LETSENCRYPT_EMAIL`
2) Run migrations:
   - `make migrate`
3) Start services:
   - `make api`
   - `make worker`
4) Start frontend (optional):
   - `cd frontend && npm install && npm run dev`

## Testing
- Backend unit tests: `cd backend && go test ./...`
- Frontend lint/build: `cd frontend && npm run lint && npm run build`
- Integration smoke: `make integration-smoke`
- Installer matrix (offline dry-run): `make installer-matrix`

## API Endpoints (Available)
- `GET /health`
- `GET /version`
- `POST /auth/login`
- `GET /sites` (auth)
- `POST /sites` (auth)
- `GET /sites/{siteID}` (auth)
- `PATCH /sites/{siteID}` (auth)
- `DELETE /sites/{siteID}` (auth)
- `GET /sites/{siteID}/env` (auth)
- `PUT /sites/{siteID}/env` (auth)
- `GET /sites/{siteID}/backups` (auth)
- `PUT /sites/{siteID}/backups` (auth)
- `POST /sites/{siteID}/backups/run` (auth)
- `POST /sites/{siteID}/backups/restore` (auth)
- `GET /sites/{siteID}/ssl` (auth)
- `POST /sites/{siteID}/ssl/issue` (auth)
- `POST /sites/{siteID}/deploy` (auth)
- `GET /sites/{siteID}/deploys` (auth)
- `GET /deploys/{deployID}/logs` (auth)
- `POST /deploys/{deployID}/rollback` (auth)

## Contributing
See `CONTRIBUTING.md` for guidelines. Be respectful and follow the code of conduct.

## Security
See `SECURITY.md` for reporting vulnerabilities.

## License
MIT. See `LICENSE`.
