#!/usr/bin/env bash
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

DRY_RUN="${PANEL_INSTALL_DRY_RUN:-false}"
SKIP_PACKAGES="${PANEL_INSTALL_SKIP_PACKAGES:-false}"
SKIP_FIREWALL="${PANEL_INSTALL_SKIP_FIREWALL:-false}"
SKIP_SYSTEMD="${PANEL_INSTALL_SKIP_SYSTEMD:-false}"
SKIP_USER_AND_DIRS="${PANEL_INSTALL_SKIP_USER_AND_DIRS:-false}"

log() {
  printf '[install] %s\n' "$1"
}

run_cmd() {
  if [[ "${DRY_RUN}" == "true" ]]; then
    log "[dry-run] $*"
    return 0
  fi
  "$@"
}

require_root() {
  if [[ "${DRY_RUN}" == "true" ]]; then
    log "Dry-run mode enabled, skipping root requirement"
    return
  fi

  if [[ "${EUID}" -ne 0 ]]; then
    echo "This installer must run as root" >&2
    exit 1
  fi
}

detect_os() {
  if [[ -n "${PANEL_INSTALL_OS_ID:-}" && -n "${PANEL_INSTALL_OS_VERSION:-}" ]]; then
    OS_ID="${PANEL_INSTALL_OS_ID}"
    OS_VERSION_ID="${PANEL_INSTALL_OS_VERSION}"
    log "Using OS override: ${OS_ID} ${OS_VERSION_ID}"
    return
  fi

  if [[ ! -f /etc/os-release ]]; then
    echo "Unsupported OS: missing /etc/os-release" >&2
    exit 1
  fi

  # shellcheck disable=SC1091
  source /etc/os-release
  OS_ID="${ID}"
  OS_VERSION_ID="${VERSION_ID}"
}

assert_supported_os() {
  case "${OS_ID}" in
    ubuntu)
      if [[ "${OS_VERSION_ID}" != "22.04" && "${OS_VERSION_ID}" != "24.04" ]]; then
        echo "Unsupported Ubuntu version: ${OS_VERSION_ID}" >&2
        exit 1
      fi
      ;;
    rhel|rocky|almalinux)
      log "Detected RHEL-family OS (${OS_ID} ${OS_VERSION_ID}) - beta support"
      ;;
    *)
      echo "Unsupported OS: ${OS_ID} ${OS_VERSION_ID}" >&2
      exit 1
      ;;
  esac
}

install_packages() {
  if [[ "${SKIP_PACKAGES}" == "true" ]]; then
    log "Skipping package installation"
    return
  fi

  case "${OS_ID}" in
    ubuntu)
      export DEBIAN_FRONTEND=noninteractive
      run_cmd apt-get update
      run_cmd apt-get install -y --no-install-recommends \
        ca-certificates curl git nginx postgresql redis-server php-fpm nodejs ufw certbot
      ;;
    rhel|rocky|almalinux)
      run_cmd dnf install -y epel-release
      run_cmd dnf install -y \
        ca-certificates curl git nginx postgresql-server redis php-fpm nodejs firewalld certbot
      ;;
  esac
}

configure_firewall() {
  if [[ "${SKIP_FIREWALL}" == "true" ]]; then
    log "Skipping firewall configuration"
    return
  fi

  case "${OS_ID}" in
    ubuntu)
      run_cmd ufw allow 22/tcp
      run_cmd ufw allow 80/tcp
      run_cmd ufw allow 443/tcp
      run_cmd ufw --force enable
      ;;
    rhel|rocky|almalinux)
      run_cmd systemctl enable --now firewalld
      run_cmd firewall-cmd --permanent --add-service=ssh
      run_cmd firewall-cmd --permanent --add-service=http
      run_cmd firewall-cmd --permanent --add-service=https
      run_cmd firewall-cmd --reload
      ;;
  esac
}

create_panel_user() {
  if [[ "${SKIP_USER_AND_DIRS}" == "true" ]]; then
    log "Skipping user creation"
    return
  fi

  if ! id -u panel >/dev/null 2>&1; then
    run_cmd useradd --system --home /var/lib/panel --shell /usr/sbin/nologin panel
  fi
}

create_directories() {
  if [[ "${SKIP_USER_AND_DIRS}" == "true" ]]; then
    log "Skipping directory creation"
    return
  fi

  run_cmd install -d -m 0750 -o panel -g panel /var/www/panel
  run_cmd install -d -m 0750 -o panel -g panel /var/www/panel/sites
  run_cmd install -d -m 0750 -o panel -g panel /var/log/panel
  run_cmd install -d -m 0750 -o panel -g panel /etc/solopanel
}

install_systemd_units() {
  if [[ "${SKIP_SYSTEMD}" == "true" ]]; then
    log "Skipping systemd units installation"
    return
  fi

  if ! command -v systemctl >/dev/null 2>&1; then
    echo "systemctl is required unless PANEL_INSTALL_SKIP_SYSTEMD=true" >&2
    exit 1
  fi

  run_cmd install -m 0644 "${PROJECT_ROOT}/installer/systemd/solopanel-api.service" /etc/systemd/system/solopanel-api.service
  run_cmd install -m 0644 "${PROJECT_ROOT}/installer/systemd/solopanel-worker.service" /etc/systemd/system/solopanel-worker.service
  run_cmd systemctl daemon-reload
  run_cmd systemctl enable solopanel-api.service
  run_cmd systemctl enable solopanel-worker.service
}

print_next_steps() {
  cat <<'EOF'
Installation completed.

Next steps:
1) Copy backend/.env.example to /etc/solopanel/panel.env
2) Set PANEL_DB_DSN, PANEL_ADMIN_EMAIL, PANEL_ADMIN_PASSWORD, PANEL_ENV_ENCRYPTION_KEY, and PANEL_LETSENCRYPT_EMAIL
3) Start services:
   systemctl start solopanel-api
   systemctl start solopanel-worker
EOF
}

main() {
  require_root
  detect_os
  assert_supported_os

  log "Installing system packages"
  install_packages

  log "Configuring firewall"
  configure_firewall

  log "Preparing service user and directories"
  create_panel_user
  create_directories

  log "Installing systemd units"
  install_systemd_units

  print_next_steps
}

main "$@"
