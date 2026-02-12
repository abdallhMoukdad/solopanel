# Solo Panel MVP Plan

Progress is tracked in `CHECKLIST.md`.

## Goal
Build a fast, low-RAM, single-server control panel for solo developers to deploy PHP and Node apps on a VPS with minimal setup friction.

## Target User
- Solo developers running a single VPS
- Want simple deploys, SSL, backups, and logs without learning complex hosting stacks

## Non-Goals (MVP)
- Multi-server management
- Billing, customer portals, or reseller features
- Mail server hosting or DNS hosting
- Kubernetes or container orchestration

## Tech Stack
- Backend: Go (REST API + worker)
- Frontend: React (SPA)
- Database: PostgreSQL
- Web server: Nginx
- Process manager: systemd
- Runtime support: PHP-FPM, Node (SSR), static

## OS Support
- Ubuntu 22.04 (first-class)
- Ubuntu 24.04 (first-class)
- RHEL (beta in MVP)

## Core Workflows (MVP)
- Create site (domain/subdomain, runtime, repo URL)
- Connect Git repo and deploy (manual + webhook)
- Configure env vars
- Auto SSL (Let's Encrypt)
- View logs (deploy + runtime)
- Backups (scheduled + restore, local + S3-compatible)

## Domain Model (Tables)
- sites: id, name, domain, runtime, repo_url, root_path, status, created_at
- deploys: id, site_id, commit_sha, status, started_at, finished_at, log_path
- env_vars: id, site_id, key, value_encrypted, updated_at
- ssl_certs: id, site_id, status, issued_at, expires_at
- backups: id, site_id, schedule, target_type, last_run_at, status
- users: id, email, password_hash, api_token_hash, mfa_enabled
- audit_logs: id, user_id, action, resource, created_at, meta_json

## API Surface (v1)
- Auth: POST /auth/login, POST /auth/token
- Sites: GET/POST /sites, GET/PATCH/DELETE /sites/:id
- Deploys: POST /sites/:id/deploy, GET /sites/:id/deploys, GET /deploys/:id/logs, POST /deploys/:id/rollback
- Env: GET/PUT /sites/:id/env
- SSL: POST /sites/:id/ssl/issue, GET /sites/:id/ssl
- Backups: GET/PUT /sites/:id/backups, POST /sites/:id/backups/run, POST /sites/:id/backups/restore
- System: GET /health, GET /version

## Deploy Workflow
Trigger: webhook + manual button

Steps:
1) Clone or update repo into releases/<timestamp>
2) Install dependencies and build (Node) or composer (PHP)
3) Switch symlink current -> releases/<timestamp>
4) Restart site service (Node) or reload PHP-FPM pool

Rollback:
- Re-point current to the last successful release

## Runtime Provisioning
- PHP:
  - One PHP-FPM pool per site
  - Nginx vhost with PHP upstream
- Node (SSR):
  - One systemd service per site
  - Nginx reverse proxy to local port
- Static:
  - Nginx root = current/public

## Filesystem Layout
- /var/www/panel/sites/<site>/releases/<timestamp>
- /var/www/panel/sites/<site>/current
- /var/www/panel/sites/<site>/shared
- /var/log/panel/<site>/

## Security Defaults
- SFTP-only user per site (no shell)
- Env vars encrypted at rest
- Firewall preset (UFW on Ubuntu, firewalld on RHEL)
- Audit log for config and deploy actions

## Installer Plan
- Idempotent install script
- Installs: Nginx, PHP-FPM, Node, Git, Redis, PostgreSQL
- Creates base directories and permissions
- Sets up systemd services for API and worker

## Milestones
1) Installer + base services + hello-site
2) Site CRUD + Nginx + PHP-FPM provisioning
3) Git deploy + logs + rollback
4) SSL automation (Let's Encrypt)
5) Backups (local + S3)
6) React UI polish

## Detailed Multi-Step Plan

### Phase 0: Project Setup
1) Create repo structure (backend, frontend, installer, docs).
2) Define versioning, environment variables, and build scripts.
3) Decide coding standards and linting for Go and React.

### Phase 1: Installer and OS Baseline
1) Build idempotent installer for Ubuntu 22.04 and 24.04.
2) Add RHEL support as beta with package mapping and firewalld rules.
3) Install core services: Nginx, PHP-FPM, Node, Git, Redis, PostgreSQL.
4) Create base directories, permissions, and system users.
5) Register systemd services for API and worker.

### Phase 2: Core Backend Service (Go)
1) Implement configuration loader and environment validation.
2) Add PostgreSQL connection and migrations.
3) Build auth (local admin, token-based API access).
4) Implement CRUD for sites with validation and status tracking.
5) Add audit logging for all config and deploy actions.

### Phase 3: Provisioning Engine
1) Create Nginx vhost templates for PHP, Node, and static.
2) Create PHP-FPM pool template per site.
3) Add systemd service template for Node apps.
4) Implement filesystem layout with shared and releases folders.
5) Ensure ownership and permissions per site user.

### Phase 4: Deploy Pipeline
1) Implement repo clone and checkout to releases/<timestamp>.
2) Add runtime-specific build steps (composer, npm).
3) Implement symlink switch to current on success.
4) Implement rollback to last successful release.
5) Capture and store deploy logs with status updates.

### Phase 5: SSL and Domains
1) Integrate Let's Encrypt issuance and renewal flow.
2) Add SSL status tracking with expiry dates.
3) Automate Nginx reload and certificate mapping per site.

### Phase 6: Backups
1) Define backup target config (local and S3-compatible).
2) Implement scheduled jobs (cron or systemd timers).
3) Add restore workflow with checks and clear errors.

### Phase 7: Frontend (React)
1) Build layout, routing, and auth flow.
2) Add dashboard with site cards and status.
3) Create site wizard (domain, runtime, repo).
4) Implement deploy view with logs and rollback.
5) Add env var editor, SSL controls, and backup settings.

### Phase 8: QA, Docs, and Launch Prep
1) Write install and quickstart docs.
2) Add troubleshooting guide for common deploy issues.
3) Validate memory usage and performance under load.
4) Create demo script and first-run tutorial.

## Success Criteria
- Install and deploy a sample PHP or Node app in under 10 minutes
- Reliable deploy/rollback without downtime
- Idle memory footprint under 200MB
- Clear logs for failed deploys

## Risks and Mitigations
- RHEL differences: keep RHEL support labeled beta, document limitations
- Deploy failures: always keep last successful release live
- Permissions bugs: use per-site users and strict directory ownership
