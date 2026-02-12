CREATE TABLE IF NOT EXISTS backups (
  id BIGSERIAL PRIMARY KEY,
  site_id BIGINT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
  schedule TEXT NOT NULL,
  target_type TEXT NOT NULL,
  last_run_at TIMESTAMPTZ,
  status TEXT NOT NULL DEFAULT 'idle',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT backups_target_type_check CHECK (target_type IN ('local', 's3')),
  CONSTRAINT backups_status_check CHECK (status IN ('idle', 'running', 'success', 'failed'))
);
