ALTER TABLE backups
  ADD COLUMN IF NOT EXISTS target_config_json JSONB NOT NULL DEFAULT '{}'::jsonb;
