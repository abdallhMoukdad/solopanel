export type Runtime = 'php' | 'node' | 'static'

export type SiteStatus = 'active' | 'disabled' | 'provisioning' | 'failed'

export interface Site {
  id: number
  name: string
  domain: string
  runtime: Runtime
  repo_url?: string
  root_path: string
  status: SiteStatus
  created_at: string
  updated_at: string
}

export interface Deploy {
  id: number
  site_id: number
  commit_sha?: string
  status: string
  started_at?: string
  finished_at?: string
  log_path?: string
  release_path?: string
  created_at: string
}

export interface SSLCert {
  id: number
  site_id: number
  status: 'pending' | 'issued' | 'failed' | 'expired'
  issued_at?: string
  expires_at?: string
  updated_at: string
}

export interface BackupConfig {
  id: number
  site_id: number
  schedule: string
  target_type: 'local' | 's3'
  target_config: Record<string, string>
  last_run_at?: string
  status: string
  last_artifact?: string
  created_at: string
  updated_at: string
}

export interface AuthUser {
  id: number
  email: string
  mfa_enabled: boolean
}

export interface EnvVar {
  site_id: number
  key: string
  value: string
  updated_at?: string
}
