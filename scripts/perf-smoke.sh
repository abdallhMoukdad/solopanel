#!/usr/bin/env bash
set -euo pipefail

API_PID="${1:-}"

if [[ -z "${API_PID}" ]]; then
  echo "Usage: $0 <api-pid>" >&2
  exit 1
fi

echo "Sampling memory for PID ${API_PID}"
for _ in {1..5}; do
  ps -o pid,rss,etime,cmd -p "${API_PID}"
  sleep 2
done
