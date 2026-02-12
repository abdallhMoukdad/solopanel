# Troubleshooting

## API fails to start with database error
- Verify `PANEL_DB_DSN` is set and reachable.
- Confirm PostgreSQL is running and credentials are valid.
- Run migrations manually: `make migrate`.

## API fails to start with env encryption key error
- Set `PANEL_ENV_ENCRYPTION_KEY` in panel env file.
- Use a long random value and keep it stable across restarts.

## Login always returns unauthorized
- Ensure bootstrap admin env vars are set on first run:
  - `PANEL_ADMIN_EMAIL`
  - `PANEL_ADMIN_PASSWORD`
- If users already exist, bootstrap does not recreate admin.

## Protected endpoints return invalid or expired token
- Re-login via `POST /auth/login` and use latest token.
- Check `PANEL_AUTH_TOKEN_TTL` if short expiration is configured.

## Saving env vars fails with invalid key
- Env keys must match: `^[A-Z_][A-Z0-9_]*$`.
- Example valid keys: `APP_ENV`, `DB_URL`, `REDIS_HOST`.

## Installer errors on unsupported OS
- Supported: Ubuntu 22.04, Ubuntu 24.04.
- RHEL-family is beta and may need manual package adjustments.

## SSL issuance fails
- Confirm `PANEL_LETSENCRYPT_EMAIL` is configured.
- Ensure `certbot` is installed and in PATH.
- Verify domain DNS points to the server.
- Ensure site webroot exists at `/var/www/panel/sites/<site>/current/public`.

## SSL renew does not run
- Check worker logs for `ssl renew cycle failed`.
- Verify `PANEL_SSL_RENEW_INTERVAL` and `PANEL_SSL_RENEW_BEFORE` values.

## Scheduled backups do not run
- Verify backup configuration with `GET /sites/{siteID}/backups`.
- Ensure `schedule` is a valid Go duration (example: `24h`, `6h30m`).
- Check worker logs for `backup scan failed`.

## S3 backup fails
- Ensure AWS CLI is installed and credentials are configured for worker runtime.
- Verify `target_config.bucket` is set.

## Worker heartbeat logs database ping failures
- Check network reachability to PostgreSQL.
- Verify DSN host, port, and SSL mode.
