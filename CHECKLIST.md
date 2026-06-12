# SoloPanel Execution Checklist

This checklist is derived from `PLAN.md` and is the source of truth for build progress.

## How to Use
- Mark items complete only after code, docs, and basic verification are done.
- Keep pull requests small and mapped to one checklist item when possible.
- Add links to issues/PRs next to completed items.

## Current Snapshot
- Phase focus now: Release candidate polish
- Completed foundation: backend core + installer + provisioning + deploy + SSL + backup + env vars + routed UI + integration smoke

---

## Phase 0: Project Setup
- [x] Create repo structure (backend, frontend, installer, docs)
- [x] Define versioning, environment variables, and build scripts
- [x] Decide and enforce linting for Go and React

## Phase 1: Installer and OS Baseline
- [x] Build idempotent installer for Ubuntu 22.04 and 24.04
- [x] Add RHEL support as beta with package mapping and firewalld rules
- [x] Install core services: Nginx, PHP-FPM, Node, Git, Redis, PostgreSQL
- [x] Create base directories, permissions, and system users
- [x] Register systemd services for API and worker

## Phase 2: Core Backend Service (Go)
- [x] Implement configuration loader and environment validation
- [x] Add PostgreSQL connection and migrations
- [x] Build auth (local admin, token-based API access)
- [x] Implement CRUD for sites with validation and status tracking
- [x] Add audit logging for all config and deploy actions

## Phase 3: Provisioning Engine
- [x] Create Nginx vhost templates for PHP, Node, and static
- [x] Create PHP-FPM pool template per site
- [x] Add systemd service template for Node apps
- [x] Implement filesystem layout with shared and releases folders
- [x] Ensure ownership and permissions per site user

## Phase 4: Deploy Pipeline
- [x] Implement repo clone and checkout to releases/<timestamp>
- [x] Add runtime-specific build steps (composer, npm)
- [x] Implement symlink switch to current on success
- [x] Implement rollback to last successful release
- [x] Capture and store deploy logs with status updates

## Phase 5: SSL and Domains
- [x] Integrate Let's Encrypt issuance and renewal flow
- [x] Add SSL status tracking with expiry dates
- [x] Automate Nginx reload and certificate mapping per site

## Phase 6: Backups
- [x] Define backup target config (local and S3-compatible)
- [x] Implement scheduled jobs (cron or systemd timers)
- [x] Add restore workflow with checks and clear errors

## Phase 7: Frontend (React)
- [x] Build layout, routing, and auth flow
- [x] Add dashboard with site cards and status
- [x] Create site wizard (domain, runtime, repo)
- [x] Implement deploy view with logs and rollback
- [x] Add env var editor, SSL controls, and backup settings

## Phase 8: QA, Docs, and Launch Prep
- [x] Write install and quickstart docs
- [x] Add troubleshooting guide for common deploy issues
- [x] Validate memory usage and performance under load
- [x] Create demo script and first-run tutorial

---

## Quality Gates (Best Practices)

Apply these before checking any item as complete:

- [ ] Security: no secrets committed, principle of least privilege followed
- [x] Reliability: failure paths tested, logs explain actionable errors
- [x] Tests: unit/integration tests added or task includes test rationale
- [x] Docs: changed behavior reflected in docs
- [x] Portability: Ubuntu 22/24 + RHEL installer paths verified in offline matrix mode
- [x] DX: commands and setup remain simple for first-time contributors

## Deferred For Next Session (Network-Dependent)
- [ ] Run installer matrix in Docker mode with real images (`PANEL_INSTALL_MATRIX_MODE=docker make installer-matrix`) — issue #1
- [ ] Run Ubuntu 22/24 + RHEL verification on fresh VPS images (online) — issue #2
- [ ] Publish release artifacts and validate install from remote repo — issue #4

## Next 3 Tasks (Recommended)
- [x] Run Ubuntu 22/24 + RHEL installer verification matrix (offline dry-run mode)
- [x] Add production-ready secrets manager integration option (`_FILE` / `_CMD`)
- [ ] Add resource limits and per-site quotas (CPU/RAM/disk) — issue #3

## Roadmap Issues Created
- [x] #1 Run installer matrix in Docker mode
- [x] #2 Validate installer on fresh VPS images
- [x] #3 Add per-site resource limits (CPU, RAM, disk)
- [x] #4 Publish release artifacts and remote install verification
- [x] #5 Add first-class secrets provider integrations
