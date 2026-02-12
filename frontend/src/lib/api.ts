import type { AuthUser, BackupConfig, Deploy, EnvVar, SSLCert, Site } from '../types'

export class ApiError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

const API_BASE = import.meta.env.VITE_API_BASE ?? 'http://localhost:8080'

interface LoginResponse {
  token: string
  user: AuthUser
  expires_at: string
}

interface ListSitesResponse {
  items: Site[]
}

interface ListDeploysResponse {
  items: Deploy[]
}

interface ListEnvVarsResponse {
  items: EnvVar[]
}

async function request<T>(
  path: string,
  options: RequestInit = {},
  token?: string,
): Promise<T> {
  const headers = new Headers(options.headers)
  headers.set('Content-Type', 'application/json')
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }

  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  })

  if (response.status === 204) {
    return undefined as T
  }

  const body = await response.text()
  let parsed: unknown = null
  if (body) {
    parsed = JSON.parse(body)
  }

  if (!response.ok) {
    const message =
      typeof parsed === 'object' && parsed !== null && 'error' in parsed
        ? String((parsed as { error: string }).error)
        : `Request failed with status ${response.status}`
    throw new ApiError(message, response.status)
  }

  return parsed as T
}

export function toErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message
  }
  if (error instanceof Error) {
    return error.message
  }
  return 'An unexpected error occurred'
}

export const api = {
  async login(email: string, password: string): Promise<LoginResponse> {
    return request<LoginResponse>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    })
  },

  async listSites(token: string): Promise<Site[]> {
    const response = await request<ListSitesResponse>('/sites', {}, token)
    return response.items
  },

  async getSite(siteID: number, token: string): Promise<Site> {
    return request<Site>(`/sites/${siteID}`, {}, token)
  },

  async createSite(
    token: string,
    payload: {
      name: string
      domain: string
      runtime: Site['runtime']
      repo_url?: string
    },
  ): Promise<Site> {
    return request<Site>(
      '/sites',
      {
        method: 'POST',
        body: JSON.stringify(payload),
      },
      token,
    )
  },

  async triggerDeploy(siteID: number, token: string): Promise<Deploy> {
    return request<Deploy>(`/sites/${siteID}/deploy`, { method: 'POST' }, token)
  },

  async listDeploys(siteID: number, token: string): Promise<Deploy[]> {
    const response = await request<ListDeploysResponse>(`/sites/${siteID}/deploys`, {}, token)
    return response.items
  },

  async getDeployLogs(deployID: number, token: string): Promise<string> {
    const response = await request<{ deploy_id: number; log: string }>(`/deploys/${deployID}/logs`, {}, token)
    return response.log
  },

  async rollbackDeploy(deployID: number, token: string): Promise<Deploy> {
    return request<Deploy>(`/deploys/${deployID}/rollback`, { method: 'POST' }, token)
  },

  async getEnvVars(siteID: number, token: string): Promise<EnvVar[]> {
    const response = await request<ListEnvVarsResponse>(`/sites/${siteID}/env`, {}, token)
    return response.items
  },

  async putEnvVars(siteID: number, token: string, vars: Record<string, string>): Promise<EnvVar[]> {
    const response = await request<ListEnvVarsResponse>(
      `/sites/${siteID}/env`,
      {
        method: 'PUT',
        body: JSON.stringify({ vars }),
      },
      token,
    )
    return response.items
  },

  async getSSL(siteID: number, token: string): Promise<SSLCert> {
    return request<SSLCert>(`/sites/${siteID}/ssl`, {}, token)
  },

  async issueSSL(siteID: number, token: string): Promise<SSLCert> {
    return request<SSLCert>(`/sites/${siteID}/ssl/issue`, { method: 'POST' }, token)
  },

  async getBackups(siteID: number, token: string): Promise<BackupConfig> {
    return request<BackupConfig>(`/sites/${siteID}/backups`, {}, token)
  },

  async putBackups(
    siteID: number,
    token: string,
    payload: {
      schedule: string
      target_type: 'local' | 's3'
      target_config: Record<string, string>
    },
  ): Promise<BackupConfig> {
    return request<BackupConfig>(
      `/sites/${siteID}/backups`,
      {
        method: 'PUT',
        body: JSON.stringify(payload),
      },
      token,
    )
  },

  async runBackup(siteID: number, token: string): Promise<BackupConfig> {
    return request<BackupConfig>(`/sites/${siteID}/backups/run`, { method: 'POST' }, token)
  },

  async restoreBackup(siteID: number, token: string, source: string): Promise<BackupConfig> {
    return request<BackupConfig>(
      `/sites/${siteID}/backups/restore`,
      {
        method: 'POST',
        body: JSON.stringify({ source }),
      },
      token,
    )
  },
}
