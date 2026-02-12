# Installer

Use `install.sh` to prepare a server for SoloPanel.

## What it does
- OS detection and compatibility checks
- Package installation for Ubuntu 22/24 and RHEL-family (beta)
- Includes certbot for Let's Encrypt flows
- Firewall baseline setup (UFW or firewalld)
- Creates `panel` system user
- Creates core directories under `/var/www/panel` and `/var/log/panel`
- Installs systemd unit files for API and worker

## Run
```bash
sudo ./installer/install.sh
```

## Dry-run mode (no root required)
Useful for fast local validation without package installation:

```bash
PANEL_INSTALL_DRY_RUN=true \
PANEL_INSTALL_SKIP_SYSTEMD=true \
PANEL_INSTALL_SKIP_FIREWALL=true \
PANEL_INSTALL_SKIP_USER_AND_DIRS=true \
./installer/install.sh
```

Optional OS override inputs for matrix simulation:
- `PANEL_INSTALL_OS_ID`
- `PANEL_INSTALL_OS_VERSION`

## Notes
- The installer does not build binaries.
- Place compiled binaries at `/opt/solopanel/panel-api` and `/opt/solopanel/panel-worker`.
- Optional: place `/opt/solopanel/panel-migrate` for manual migration runs.
- Configure `/etc/solopanel/panel.env` before starting services.
