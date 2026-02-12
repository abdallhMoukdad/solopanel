# Quickstart

## 1) Prepare environment
```bash
cp backend/.env.example /tmp/panel.env
```

Set values:
- `PANEL_DB_DSN`
- `PANEL_ADMIN_EMAIL`
- `PANEL_ADMIN_PASSWORD`
- `PANEL_ENV_ENCRYPTION_KEY`
- `PANEL_LETSENCRYPT_EMAIL` (required for SSL issuance)

## 2) Apply migrations
```bash
cd backend
PANEL_DB_DSN="postgres://panel:panel@localhost:5432/solopanel?sslmode=disable" \
go run ./cmd/panel-migrate
```

## 3) Start API
```bash
cd backend
PANEL_DB_DSN="postgres://panel:panel@localhost:5432/solopanel?sslmode=disable" \
PANEL_ADMIN_EMAIL="admin@example.com" \
PANEL_ADMIN_PASSWORD="change-me-now" \
go run ./cmd/panel-api
```

## 4) Login
```bash
curl -s -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"change-me-now"}'
```

## 5) Create first site
```bash
curl -s -X POST http://localhost:8080/sites \
  -H "Authorization: Bearer <TOKEN>" \
  -H 'Content-Type: application/json' \
  -d '{"name":"my-app","domain":"example.com","runtime":"node","repo_url":"https://github.com/user/repo.git"}'
```

## 6) Configure daily backup
```bash
curl -s -X PUT http://localhost:8080/sites/<SITE_ID>/backups \
  -H "Authorization: Bearer <TOKEN>" \
  -H 'Content-Type: application/json' \
  -d '{"schedule":"24h","target_type":"local","target_config":{"path":"/var/backups/solopanel"}}'
```

## 7) Issue SSL certificate
```bash
curl -s -X POST http://localhost:8080/sites/<SITE_ID>/ssl/issue \
  -H "Authorization: Bearer <TOKEN>"
```
