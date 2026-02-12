#!/usr/bin/env bash
set -euo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
EMAIL="${PANEL_ADMIN_EMAIL:-admin@example.com}"
PASSWORD="${PANEL_ADMIN_PASSWORD:-change-me-now}"

echo "Logging in at ${API_BASE}"
TOKEN="$(curl -s -X POST "${API_BASE}/auth/login" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"${EMAIL}\",\"password\":\"${PASSWORD}\"}" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("token",""))')"

if [[ -z "${TOKEN}" ]]; then
  echo "Failed to obtain token" >&2
  exit 1
fi

echo "Creating demo site"
SITE_JSON="$(curl -s -X POST "${API_BASE}/sites" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{"name":"demo-site","domain":"demo.local","runtime":"static","repo_url":"https://github.com/example/demo.git"}')"

SITE_ID="$(python3 -c 'import json,sys; print(json.load(sys.stdin).get("id",""))' <<<"${SITE_JSON}")"

if [[ -z "${SITE_ID}" ]]; then
  echo "Failed to create demo site" >&2
  echo "Response: ${SITE_JSON}" >&2
  exit 1
fi

echo "Created site id: ${SITE_ID}"

echo "Saving demo env vars"
curl -s -X PUT "${API_BASE}/sites/${SITE_ID}/env" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{"vars":{"APP_ENV":"production","APP_NAME":"SoloPanel Demo"}}' >/dev/null

echo "Saving demo backup configuration"
curl -s -X PUT "${API_BASE}/sites/${SITE_ID}/backups" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H 'Content-Type: application/json' \
  -d '{"schedule":"24h","target_type":"local","target_config":{"path":"/var/backups/solopanel"}}' >/dev/null

echo
echo "Done"
