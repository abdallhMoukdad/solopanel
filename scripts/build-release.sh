#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="${ROOT_DIR}/dist"

mkdir -p "${OUT_DIR}"

echo "Building API"
(cd "${ROOT_DIR}/backend" && go build -o "${OUT_DIR}/panel-api" ./cmd/panel-api)

echo "Building worker"
(cd "${ROOT_DIR}/backend" && go build -o "${OUT_DIR}/panel-worker" ./cmd/panel-worker)

echo "Building migrate tool"
(cd "${ROOT_DIR}/backend" && go build -o "${OUT_DIR}/panel-migrate" ./cmd/panel-migrate)

echo "Build artifacts in ${OUT_DIR}"
