# Testing

## Backend unit tests
```bash
cd backend
go test ./...
```

## Frontend checks
```bash
cd frontend
npm run lint
npm run build
```

## Integration smoke test
This test boots a temporary local PostgreSQL instance (under `tmp/`), starts
the API, then runs site/env/backup/deploy flows and samples API memory.

Requirements:
- PostgreSQL client/server binaries (`initdb`, `pg_ctl`, `createdb`)
- Python 3 (for JSON parsing in script)

```bash
make integration-smoke
```

Covered flow:
- bootstrap admin login
- site creation
- env var write/read
- backup configure/run
- deploy trigger
- memory sample snapshot

## Installer compatibility matrix
Runs installer logic in offline dry-run mode for:
- Ubuntu 22.04
- Ubuntu 24.04
- RHEL 9 path

```bash
make installer-matrix
```

Notes:
- Default mode is offline and does not pull container images.
- To use container-based verification later, run with:
  - `PANEL_INSTALL_MATRIX_MODE=docker make installer-matrix`

## Memory baseline sampling
When API is running, sample memory usage:

```bash
./scripts/perf-smoke.sh <api-pid>
```
