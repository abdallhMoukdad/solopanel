import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router-dom'

import { useAuth } from '../context/useAuth'
import { ApiError, api, toErrorMessage } from '../lib/api'
import { formatDate } from '../lib/date'
import type { BackupConfig, Deploy, EnvVar, SSLCert, Site } from '../types'

interface EnvRow {
  key: string
  value: string
}

export function SitePage() {
  const { token } = useAuth()
  const params = useParams<{ siteID: string }>()

  const siteID = Number(params.siteID)

  const [site, setSite] = useState<Site | null>(null)
  const [deploys, setDeploys] = useState<Deploy[]>([])
  const [ssl, setSSL] = useState<SSLCert | null>(null)
  const [backup, setBackup] = useState<BackupConfig | null>(null)
  const [envRows, setEnvRows] = useState<EnvRow[]>([{ key: '', value: '' }])

  const [backupSchedule, setBackupSchedule] = useState('24h')
  const [backupTargetType, setBackupTargetType] = useState<'local' | 's3'>('local')
  const [backupPath, setBackupPath] = useState('/var/backups/solopanel')
  const [backupBucket, setBackupBucket] = useState('')
  const [backupPrefix, setBackupPrefix] = useState('')
  const [restoreSource, setRestoreSource] = useState('')

  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [actionMessage, setActionMessage] = useState<string | null>(null)
  const [logs, setLogs] = useState<string | null>(null)
  const [logsLoading, setLogsLoading] = useState(false)

  const hydrateEnvRows = useCallback((variables: EnvVar[]) => {
    if (variables.length === 0) {
      setEnvRows([{ key: '', value: '' }])
      return
    }

    setEnvRows(
      variables.map((item) => ({
        key: item.key,
        value: item.value,
      })),
    )
  }, [])

  const hydrateBackupForm = useCallback((nextBackup: BackupConfig | null) => {
    if (!nextBackup) {
      return
    }

    setBackupSchedule(nextBackup.schedule || '24h')
    setBackupTargetType(nextBackup.target_type)
    setBackupPath(nextBackup.target_config.path ?? '/var/backups/solopanel')
    setBackupBucket(nextBackup.target_config.bucket ?? '')
    setBackupPrefix(nextBackup.target_config.prefix ?? '')
  }, [])

  const loadPage = useCallback(async () => {
    if (!token || !Number.isFinite(siteID)) {
      return
    }

    setLoading(true)
    setError(null)

    try {
      const [siteData, deployData] = await Promise.all([
        api.getSite(siteID, token),
        api.listDeploys(siteID, token),
      ])

      setSite(siteData)
      setDeploys(deployData)

      const envData = await api.getEnvVars(siteID, token)
      hydrateEnvRows(envData)

      try {
        const sslData = await api.getSSL(siteID, token)
        setSSL(sslData)
      } catch (requestError) {
        if (requestError instanceof ApiError && requestError.status === 404) {
          setSSL(null)
        } else {
          throw requestError
        }
      }

      try {
        const backupData = await api.getBackups(siteID, token)
        setBackup(backupData)
        hydrateBackupForm(backupData)
      } catch (requestError) {
        if (requestError instanceof ApiError && requestError.status === 404) {
          setBackup(null)
        } else {
          throw requestError
        }
      }
    } catch (requestError) {
      setError(toErrorMessage(requestError))
    } finally {
      setLoading(false)
    }
  }, [hydrateBackupForm, hydrateEnvRows, siteID, token])

  useEffect(() => {
    loadPage()
  }, [loadPage])

  async function runDeploy() {
    if (!token) {
      return
    }

    try {
      setActionMessage(null)
      await api.triggerDeploy(siteID, token)
      const nextDeploys = await api.listDeploys(siteID, token)
      setDeploys(nextDeploys)
      setActionMessage('Deploy triggered successfully.')
    } catch (requestError) {
      setActionMessage(toErrorMessage(requestError))
    }
  }

  async function rollbackDeploy(deployID: number) {
    if (!token) {
      return
    }

    try {
      setActionMessage(null)
      await api.rollbackDeploy(deployID, token)
      const nextDeploys = await api.listDeploys(siteID, token)
      setDeploys(nextDeploys)
      setActionMessage('Rollback completed.')
    } catch (requestError) {
      setActionMessage(toErrorMessage(requestError))
    }
  }

  async function loadDeployLogs(deployID: number) {
    if (!token) {
      return
    }

    try {
      setLogsLoading(true)
      setLogs(null)
      const value = await api.getDeployLogs(deployID, token)
      setLogs(value)
    } catch (requestError) {
      setActionMessage(toErrorMessage(requestError))
    } finally {
      setLogsLoading(false)
    }
  }

  async function issueSSL() {
    if (!token) {
      return
    }

    try {
      setActionMessage(null)
      const next = await api.issueSSL(siteID, token)
      setSSL(next)
      setActionMessage('SSL issuance started.')
    } catch (requestError) {
      setActionMessage(toErrorMessage(requestError))
    }
  }

  async function saveEnvVars() {
	if (!token) {
		return
	}

	const vars: Record<string, string> = {}
	for (const row of envRows) {
		const key = row.key.trim()
		if (!key) {
			continue
		}
		vars[key] = row.value
	}

	try {
		setActionMessage(null)
		const updated = await api.putEnvVars(siteID, token, vars)
		hydrateEnvRows(updated)
		setActionMessage('Environment variables saved.')
	} catch (requestError) {
		setActionMessage(toErrorMessage(requestError))
	}
  }

  async function saveBackupConfig(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!token) {
      return
    }

    const targetConfig: Record<string, string> =
      backupTargetType === 'local'
        ? { path: backupPath.trim() || '/var/backups/solopanel' }
        : { bucket: backupBucket.trim(), prefix: backupPrefix.trim() }

    try {
      setActionMessage(null)
      const next = await api.putBackups(siteID, token, {
        schedule: backupSchedule.trim(),
        target_type: backupTargetType,
        target_config: targetConfig,
      })
      setBackup(next)
      hydrateBackupForm(next)
      setActionMessage('Backup configuration saved.')
    } catch (requestError) {
      setActionMessage(toErrorMessage(requestError))
    }
  }

  async function runBackupNow() {
    if (!token) {
      return
    }

    try {
      setActionMessage(null)
      const next = await api.runBackup(siteID, token)
      setBackup(next)
      setActionMessage('Backup completed.')
    } catch (requestError) {
      setActionMessage(toErrorMessage(requestError))
    }
  }

  async function restoreBackup() {
    if (!token) {
      return
    }

    try {
      setActionMessage(null)
      const next = await api.restoreBackup(siteID, token, restoreSource.trim())
      setBackup(next)
      setActionMessage('Restore completed successfully.')
    } catch (requestError) {
      setActionMessage(toErrorMessage(requestError))
    }
  }

  if (!Number.isFinite(siteID)) {
    return <p className="error">Invalid site id.</p>
  }

  if (loading) {
    return <p>Loading site...</p>
  }

  if (error) {
    return <p className="error">{error}</p>
  }

  if (!site) {
    return <p className="error">Site not found.</p>
  }

  return (
    <div className="stack stack-gap-lg">
      <section className="card">
        <div className="section-head">
          <div>
            <h1>{site.name}</h1>
            <p className="lead">
              {site.domain} · {site.runtime}
            </p>
          </div>
          <Link className="button button-ghost" to="/dashboard">
            Back
          </Link>
        </div>

        <div className="keyvals">
          <div>
            <span>Status</span>
            <strong className={`pill pill-${site.status}`}>{site.status}</strong>
          </div>
          <div>
            <span>Root</span>
            <strong>{site.root_path}</strong>
          </div>
          <div>
            <span>Repo</span>
            <strong>{site.repo_url || '—'}</strong>
          </div>
        </div>

        {actionMessage ? <p className="notice">{actionMessage}</p> : null}
      </section>

      <section className="card">
        <div className="section-head">
          <h2>Deploys</h2>
          <button className="button" type="button" onClick={runDeploy}>
            Trigger deploy
          </button>
        </div>

        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Status</th>
                <th>Created</th>
                <th>Started</th>
                <th>Finished</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {deploys.length === 0 ? (
                <tr>
                  <td colSpan={6} className="muted">
                    No deploy history yet.
                  </td>
                </tr>
              ) : (
                deploys.map((deploy) => (
                  <tr key={deploy.id}>
                    <td>{deploy.id}</td>
                    <td>{deploy.status}</td>
                    <td>{formatDate(deploy.created_at)}</td>
                    <td>{formatDate(deploy.started_at)}</td>
                    <td>{formatDate(deploy.finished_at)}</td>
                    <td>
                      <div className="actions-inline">
                        <button className="button button-ghost" type="button" onClick={() => loadDeployLogs(deploy.id)}>
                          Logs
                        </button>
                        <button
                          className="button button-ghost"
                          type="button"
                          onClick={() => rollbackDeploy(deploy.id)}
                          disabled={deploy.status !== 'success'}
                        >
                          Rollback
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {logsLoading ? <p>Loading logs...</p> : null}
        {logs ? <pre className="log-box">{logs}</pre> : null}
      </section>

      <section className="card">
        <div className="section-head">
          <h2>SSL</h2>
          <button className="button" type="button" onClick={issueSSL}>
            Issue certificate
          </button>
        </div>

        {ssl ? (
          <div className="keyvals">
            <div>
              <span>Status</span>
              <strong>{ssl.status}</strong>
            </div>
            <div>
              <span>Issued</span>
              <strong>{formatDate(ssl.issued_at)}</strong>
            </div>
            <div>
              <span>Expires</span>
              <strong>{formatDate(ssl.expires_at)}</strong>
            </div>
          </div>
        ) : (
          <p className="muted">SSL is not configured yet.</p>
        )}
      </section>

      <section className="card">
        <h2>Environment Variables</h2>

        <div className="stack">
          {envRows.map((row, index) => (
            <div className="grid-two" key={`${index}-${row.key}`}>
              <label className="field">
                <span>Key</span>
                <input
                  value={row.key}
                  onChange={(event) => {
                    const value = event.target.value
                    setEnvRows((previous) =>
                      previous.map((item, itemIndex) =>
                        itemIndex === index
                          ? {
                              ...item,
                              key: value,
                            }
                          : item,
                      ),
                    )
                  }}
                  placeholder="APP_ENV"
                />
              </label>

              <label className="field">
                <span>Value</span>
                <input
                  value={row.value}
                  onChange={(event) => {
                    const value = event.target.value
                    setEnvRows((previous) =>
                      previous.map((item, itemIndex) =>
                        itemIndex === index
                          ? {
                              ...item,
                              value,
                            }
                          : item,
                      ),
                    )
                  }}
                  placeholder="production"
                />
              </label>
            </div>
          ))}

          <div className="actions-row">
            <button
              className="button button-ghost"
              type="button"
              onClick={() => setEnvRows((previous) => [...previous, { key: '', value: '' }])}
            >
              Add variable
            </button>
            <button
              className="button button-ghost"
              type="button"
              onClick={() => setEnvRows((previous) => (previous.length > 1 ? previous.slice(0, -1) : previous))}
            >
              Remove last
            </button>
            <button className="button" type="button" onClick={saveEnvVars}>
              Save env vars
            </button>
          </div>
        </div>
      </section>

      <section className="card">
        <h2>Backups</h2>

        <form className="stack" onSubmit={saveBackupConfig}>
          <div className="grid-two">
            <label className="field">
              <span>Schedule</span>
              <input
                value={backupSchedule}
                onChange={(event) => setBackupSchedule(event.target.value)}
                placeholder="24h"
                required
              />
            </label>

            <label className="field">
              <span>Target</span>
              <select
                value={backupTargetType}
                onChange={(event) => setBackupTargetType(event.target.value as 'local' | 's3')}
              >
                <option value="local">Local</option>
                <option value="s3">S3</option>
              </select>
            </label>
          </div>

          {backupTargetType === 'local' ? (
            <label className="field">
              <span>Local path</span>
              <input value={backupPath} onChange={(event) => setBackupPath(event.target.value)} required />
            </label>
          ) : (
            <div className="grid-two">
              <label className="field">
                <span>Bucket</span>
                <input
                  value={backupBucket}
                  onChange={(event) => setBackupBucket(event.target.value)}
                  required
                />
              </label>

              <label className="field">
                <span>Prefix</span>
                <input value={backupPrefix} onChange={(event) => setBackupPrefix(event.target.value)} />
              </label>
            </div>
          )}

          <div className="actions-row">
            <button className="button" type="submit">
              Save backup config
            </button>
            <button className="button button-secondary" type="button" onClick={runBackupNow}>
              Run backup now
            </button>
          </div>
        </form>

        <div className="stack">
          <label className="field">
            <span>Restore source (optional)</span>
            <input
              value={restoreSource}
              onChange={(event) => setRestoreSource(event.target.value)}
              placeholder="Leave empty to use latest artifact"
            />
          </label>
          <button className="button button-ghost" type="button" onClick={restoreBackup}>
            Restore backup
          </button>
        </div>

        {backup ? (
          <div className="keyvals">
            <div>
              <span>Status</span>
              <strong>{backup.status}</strong>
            </div>
            <div>
              <span>Last run</span>
              <strong>{formatDate(backup.last_run_at)}</strong>
            </div>
            <div>
              <span>Last artifact</span>
              <strong>{backup.last_artifact || '—'}</strong>
            </div>
          </div>
        ) : null}
      </section>
    </div>
  )
}
