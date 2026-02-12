CREATE TABLE IF NOT EXISTS ssl_certs (
  id BIGSERIAL PRIMARY KEY,
  site_id BIGINT NOT NULL UNIQUE REFERENCES sites(id) ON DELETE CASCADE,
  status TEXT NOT NULL DEFAULT 'pending',
  issued_at TIMESTAMPTZ,
  expires_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT ssl_certs_status_check CHECK (status IN ('pending', 'issued', 'failed', 'expired'))
);
