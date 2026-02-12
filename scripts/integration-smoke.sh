#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKEND_DIR="${ROOT_DIR}/backend"
TMP_DIR="${ROOT_DIR}/tmp"

PG_BIN_DIR="${PG_BIN_DIR:-}"
if [[ -z "${PG_BIN_DIR}" ]]; then
  if command -v pg_config >/dev/null 2>&1; then
    PG_BIN_DIR="$(pg_config --bindir)"
  elif [[ -d "/usr/lib/postgresql/16/bin" ]]; then
    PG_BIN_DIR="/usr/lib/postgresql/16/bin"
  else
    echo "[integration] Unable to detect PostgreSQL binaries. Set PG_BIN_DIR." >&2
    exit 1
  fi
fi
PG_DATA_DIR="${TMP_DIR}/integration-pgdata"
PG_LOG="${TMP_DIR}/integration-postgres.log"
API_LOG="${TMP_DIR}/integration-api.log"
API_BIN="${TMP_DIR}/integration-panel-api"
BACKUP_RESPONSE_FILE="${TMP_DIR}/integration-backup-response.json"

pick_free_port() {
  python3 - <<'PY'
import socket
s = socket.socket()
s.bind(("127.0.0.1", 0))
print(s.getsockname()[1])
s.close()
PY
}

DB_PORT="$(pick_free_port)"
API_PORT="$(pick_free_port)"

cleanup() {
  if [[ -n "${API_PID:-}" ]] && ps -p "${API_PID}" >/dev/null 2>&1; then
    kill "${API_PID}" >/dev/null 2>&1 || true
    wait "${API_PID}" >/dev/null 2>&1 || true
  fi

  if [[ -d "${PG_DATA_DIR}" ]]; then
    "${PG_BIN_DIR}/pg_ctl" -D "${PG_DATA_DIR}" -m fast stop >/dev/null 2>&1 || true
  fi
}

trap cleanup EXIT

mkdir -p "${TMP_DIR}"
rm -rf "${PG_DATA_DIR}"
rm -f "${API_BIN}"

echo "[integration] Initializing PostgreSQL"
"${PG_BIN_DIR}/initdb" -D "${PG_DATA_DIR}" -A trust -U panel >/dev/null

echo "[integration] Starting PostgreSQL"
"${PG_BIN_DIR}/pg_ctl" -D "${PG_DATA_DIR}" -l "${PG_LOG}" -o "-p ${DB_PORT} -k ${TMP_DIR} -c listen_addresses=127.0.0.1" -w start >/dev/null

echo "[integration] Creating database"
"${PG_BIN_DIR}/createdb" -h "127.0.0.1" -p "${DB_PORT}" -U panel solopanel >/dev/null

if ! psql -h "127.0.0.1" -p "${DB_PORT}" -U panel -d solopanel -c "select 1" >/dev/null 2>&1; then
  echo "[integration] Database verification query failed" >&2
  cat "${PG_LOG}" >&2 || true
  exit 1
fi

export PANEL_ADDR=":${API_PORT}"
export PANEL_DB_DSN="postgres://panel@127.0.0.1:${DB_PORT}/solopanel?sslmode=disable"
export PANEL_LOG_LEVEL="warn"
export PANEL_AUTO_MIGRATE="true"
export PANEL_ADMIN_BOOTSTRAP="true"
export PANEL_ADMIN_EMAIL="admin@example.com"
export PANEL_ADMIN_PASSWORD="change-me-now"
export PANEL_ENV_ENCRYPTION_KEY="integration-secret-key"
export PANEL_SITES_BASE_PATH="${TMP_DIR}/sites"
export PANEL_LOGS_BASE_PATH="${TMP_DIR}/logs"
export PANEL_LETSENCRYPT_EMAIL="admin@example.com"
export PANEL_SSL_RENEW_INTERVAL="12h"
export PANEL_SSL_RENEW_BEFORE="720h"
export PANEL_BACKUP_SCAN_INTERVAL="10m"

echo "[integration] Starting API"
(
  cd "${BACKEND_DIR}"
  go build -o "${API_BIN}" ./cmd/panel-api
)
(
  "${API_BIN}" >"${API_LOG}" 2>&1
) &
API_PID=$!

echo "[integration] Waiting for API health"
API_READY="false"
for _ in {1..50}; do
  if ! ps -p "${API_PID}" >/dev/null 2>&1; then
    echo "[integration] API process exited unexpectedly" >&2
    cat "${API_LOG}" >&2 || true
    exit 1
  fi

  if curl -fsS "http://localhost:${API_PORT}/health" >/dev/null 2>&1; then
    API_READY="true"
    break
  fi
  sleep 1
done

if [[ "${API_READY}" != "true" ]]; then
  echo "[integration] API health check timed out" >&2
  cat "${API_LOG}" >&2 || true
  exit 1
fi

echo "[integration] Logging in"
LOGIN_JSON="$(curl -fsS -X POST "http://localhost:${API_PORT}/auth/login" \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"change-me-now"}')"
TOKEN="$(python3 -c 'import json,sys; print(json.load(sys.stdin).get("token", ""))' <<<"${LOGIN_JSON}")"

if [[ -z "${TOKEN}" ]]; then
  echo "[integration] Failed to obtain token" >&2
  echo "${LOGIN_JSON}" >&2
  exit 1
fi

echo "[integration] Creating site"
SITE_JSON="$(curl -fsS -X POST "http://localhost:${API_PORT}/sites" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{"name":"integration-site","domain":"integration.local","runtime":"static"}')"
SITE_ID="$(python3 -c 'import json,sys; print(json.load(sys.stdin).get("id", ""))' <<<"${SITE_JSON}")"

if [[ -z "${SITE_ID}" ]]; then
  echo "[integration] Failed to create site" >&2
  echo "${SITE_JSON}" >&2
  exit 1
fi

echo "[integration] Writing env vars"
curl -fsS -X PUT "http://localhost:${API_PORT}/sites/${SITE_ID}/env" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{"vars":{"APP_ENV":"production","FEATURE_FLAG":"true"}}' >/dev/null

echo "[integration] Reading env vars"
ENV_JSON="$(curl -fsS -X GET "http://localhost:${API_PORT}/sites/${SITE_ID}/env" \
  -H "Authorization: Bearer ${TOKEN}")"
ENV_COUNT="$(python3 -c 'import json,sys; print(len(json.load(sys.stdin).get("items", [])))' <<<"${ENV_JSON}")"

if [[ "${ENV_COUNT}" -lt 2 ]]; then
  echo "[integration] Expected at least 2 env vars" >&2
  echo "${ENV_JSON}" >&2
  exit 1
fi

echo "[integration] Configuring backups"
BACKUP_STATUS="$(curl -sS -o "${BACKUP_RESPONSE_FILE}" -w '%{http_code}' -X PUT "http://localhost:${API_PORT}/sites/${SITE_ID}/backups" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{"schedule":"24h","target_type":"local","target_config":{"path":"/tmp/solopanel-backups"}}')"

if [[ "${BACKUP_STATUS}" != "200" ]]; then
  echo "[integration] Backup configuration failed with status ${BACKUP_STATUS}" >&2
  cat "${BACKUP_RESPONSE_FILE}" >&2 || true
  exit 1
fi

echo "[integration] Running backup"
BACKUP_RUN_RESPONSE_FILE="${TMP_DIR}/integration-backup-run-response.json"
BACKUP_RUN_STATUS="$(curl -sS -o "${BACKUP_RUN_RESPONSE_FILE}" -w '%{http_code}' -X POST "http://localhost:${API_PORT}/sites/${SITE_ID}/backups/run" \
  -H "Authorization: Bearer ${TOKEN}")"

if [[ "${BACKUP_RUN_STATUS}" != "202" ]]; then
  echo "[integration] Backup run failed with status ${BACKUP_RUN_STATUS}" >&2
  cat "${BACKUP_RUN_RESPONSE_FILE}" >&2 || true
  exit 1
fi

echo "[integration] Triggering deploy"
curl -fsS -X POST "http://localhost:${API_PORT}/sites/${SITE_ID}/deploy" \
  -H "Authorization: Bearer ${TOKEN}" >/dev/null

echo "[integration] Sampling API memory"
"${ROOT_DIR}/scripts/perf-smoke.sh" "${API_PID}" >/dev/null

echo "[integration] Smoke test passed"
