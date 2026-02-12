#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MODE="${PANEL_INSTALL_MATRIX_MODE:-offline}"

MATRIX=()
MATRIX+=("ubuntu:22.04")
MATRIX+=("ubuntu:24.04")
MATRIX+=("rhel:9")

run_offline_matrix() {
  for target in "${MATRIX[@]}"; do
    os_id="${target%%:*}"
    os_version="${target##*:}"

    echo "[matrix:offline] testing ${os_id} ${os_version}"
    (
      cd "${ROOT_DIR}"
      PANEL_INSTALL_DRY_RUN=true \
      PANEL_INSTALL_SKIP_SYSTEMD=true \
      PANEL_INSTALL_SKIP_FIREWALL=true \
      PANEL_INSTALL_SKIP_USER_AND_DIRS=true \
      PANEL_INSTALL_OS_ID="${os_id}" \
      PANEL_INSTALL_OS_VERSION="${os_version}" \
      ./installer/install.sh
    )
    echo "[matrix:offline] passed ${os_id} ${os_version}"
  done
}

run_docker_matrix() {
  for target in "${MATRIX[@]}"; do
    image="${target}"
    if [[ "${target}" == "rhel:9" ]]; then
      image="rockylinux:9"
    fi

    os_id="${target%%:*}"
    os_version="${target##*:}"

    echo "[matrix:docker] testing ${image}"
    docker run --rm \
      -v "${ROOT_DIR}:/workspace" \
      -w /workspace \
      "${image}" \
      bash -lc "PANEL_INSTALL_DRY_RUN=true PANEL_INSTALL_SKIP_SYSTEMD=true PANEL_INSTALL_SKIP_FIREWALL=true PANEL_INSTALL_SKIP_USER_AND_DIRS=true PANEL_INSTALL_OS_ID=${os_id} PANEL_INSTALL_OS_VERSION=${os_version} ./installer/install.sh"

    echo "[matrix:docker] passed ${image}"
  done
}

case "${MODE}" in
  offline)
    run_offline_matrix
    ;;
  docker)
    run_docker_matrix
    ;;
  *)
    echo "Unknown PANEL_INSTALL_MATRIX_MODE: ${MODE}" >&2
    echo "Supported values: offline, docker" >&2
    exit 1
    ;;
esac

echo "[matrix] installer matrix passed (${MODE})"
