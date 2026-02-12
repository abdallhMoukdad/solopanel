# API (Current)

Base URL: `http://localhost:8080`

## Public

### `GET /health`
Returns API + DB health.

### `GET /version`
Returns build version.

### `POST /auth/login`
Request:
```json
{
  "email": "admin@example.com",
  "password": "change-me-now"
}
```

Response:
```json
{
  "token": "<bearer-token>",
  "user": {
    "id": 1,
    "email": "admin@example.com",
    "mfa_enabled": false
  },
  "expires_at": "2026-01-01T12:00:00Z"
}
```

## Protected
Include `Authorization: Bearer <token>`.

### `GET /sites`
List sites.

### `POST /sites`
Request:
```json
{
  "name": "my-app",
  "domain": "example.com",
  "runtime": "node",
  "repo_url": "https://github.com/user/repo.git"
}
```

### `GET /sites/{siteID}`
Get one site.

### `PATCH /sites/{siteID}`
Request fields (all optional):
- `name`
- `domain`
- `repo_url`
- `status` (`active|disabled|provisioning|failed`)

### `DELETE /sites/{siteID}`
Delete one site.

### `GET /sites/{siteID}/env`
Returns decrypted environment variables for the site.

Response:
```json
{
  "items": [
    {
      "site_id": 1,
      "key": "APP_ENV",
      "value": "production"
    }
  ]
}
```

### `PUT /sites/{siteID}/env`
Replaces all environment variables for the site.

Request:
```json
{
  "vars": {
    "APP_ENV": "production",
    "DB_HOST": "127.0.0.1"
  }
}
```

### `GET /sites/{siteID}/backups`
Returns backup configuration and latest run status for a site.

### `PUT /sites/{siteID}/backups`
Creates or updates backup configuration.

Request:
```json
{
  "schedule": "24h",
  "target_type": "local",
  "target_config": {
    "path": "/var/backups/solopanel"
  }
}
```

### `POST /sites/{siteID}/backups/run`
Runs backup immediately.

### `POST /sites/{siteID}/backups/restore`
Restores backup artifact. If `source` is empty, the latest artifact is used.

Request:
```json
{
  "source": "/var/backups/solopanel/my-app/20260212010101.tar.gz"
}
```

### `GET /sites/{siteID}/ssl`
Returns SSL certificate status for the site.

### `POST /sites/{siteID}/ssl/issue`
Runs Let's Encrypt issuance for the site domain using certbot webroot mode.

### `POST /sites/{siteID}/deploy`
Queues and starts a deployment job.

### `GET /sites/{siteID}/deploys`
Lists deploy history for a site.

### `GET /deploys/{deployID}/logs`
Returns log content for a deploy if available.

### `POST /deploys/{deployID}/rollback`
Rolls back `current` symlink to the target successful deploy release.
