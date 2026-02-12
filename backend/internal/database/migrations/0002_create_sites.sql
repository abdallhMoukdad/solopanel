CREATE TABLE IF NOT EXISTS sites (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  domain TEXT NOT NULL UNIQUE,
  runtime TEXT NOT NULL,
  repo_url TEXT,
  root_path TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'active',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT sites_runtime_check CHECK (runtime IN ('php', 'node', 'static')),
  CONSTRAINT sites_status_check CHECK (status IN ('active', 'disabled', 'provisioning', 'failed'))
);
