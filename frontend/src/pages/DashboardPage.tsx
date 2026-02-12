import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'

import { useAuth } from '../context/useAuth'
import { api, toErrorMessage } from '../lib/api'
import { formatDate } from '../lib/date'
import type { Runtime, Site } from '../types'

interface SiteWizardState {
  name: string
  domain: string
  runtime: Runtime
  repoURL: string
}

const emptyWizard: SiteWizardState = {
  name: '',
  domain: '',
  runtime: 'node',
  repoURL: '',
}

export function DashboardPage() {
  const { token } = useAuth()
  const [sites, setSites] = useState<Site[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const [wizardOpen, setWizardOpen] = useState(false)
  const [wizardStep, setWizardStep] = useState(1)
  const [wizard, setWizard] = useState<SiteWizardState>(emptyWizard)
  const [creating, setCreating] = useState(false)
  const [createError, setCreateError] = useState<string | null>(null)

  useEffect(() => {
    if (!token) {
      return
    }
    const authToken: string = token

    let cancelled = false

    async function loadSites() {
      try {
        setLoading(true)
        setError(null)
        const result = await api.listSites(authToken)
        if (!cancelled) {
          setSites(result)
        }
      } catch (requestError) {
        if (!cancelled) {
          setError(toErrorMessage(requestError))
        }
      } finally {
        if (!cancelled) {
          setLoading(false)
        }
      }
    }

    loadSites()
    return () => {
      cancelled = true
    }
  }, [token])

  const stats = useMemo(() => {
    const total = sites.length
    const active = sites.filter((site) => site.status === 'active').length
    const nodeSites = sites.filter((site) => site.runtime === 'node').length
    return { total, active, nodeSites }
  }, [sites])

  function openWizard() {
    setWizardOpen(true)
    setWizardStep(1)
    setWizard(emptyWizard)
    setCreateError(null)
  }

  function closeWizard() {
    setWizardOpen(false)
    setWizardStep(1)
    setWizard(emptyWizard)
    setCreateError(null)
  }

  async function handleCreateSite(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!token) {
      return
    }

    setCreating(true)
    setCreateError(null)

    try {
      const created = await api.createSite(token, {
        name: wizard.name.trim(),
        domain: wizard.domain.trim(),
        runtime: wizard.runtime,
        repo_url: wizard.repoURL.trim() || undefined,
      })

      setSites((previous) => [created, ...previous])
      closeWizard()
    } catch (requestError) {
      setCreateError(toErrorMessage(requestError))
    } finally {
      setCreating(false)
    }
  }

  return (
    <div className="stack stack-gap-lg">
      <section className="hero hero-dashboard">
        <div>
          <p className="badge">Workspace</p>
          <h1>Control your VPS apps with confidence</h1>
          <p className="lead">Deploy, secure, and backup sites from a single dashboard.</p>
        </div>

        <button className="button" type="button" onClick={openWizard}>
          Create site
        </button>
      </section>

      <section className="stats-grid">
        <article className="card stat">
          <span>Total Sites</span>
          <strong>{stats.total}</strong>
        </article>
        <article className="card stat">
          <span>Active</span>
          <strong>{stats.active}</strong>
        </article>
        <article className="card stat">
          <span>Node Runtime</span>
          <strong>{stats.nodeSites}</strong>
        </article>
      </section>

      <section className="card">
        <div className="section-head">
          <h2>Sites</h2>
          <button className="button button-ghost" type="button" onClick={openWizard}>
            New site
          </button>
        </div>

        {loading ? <p>Loading sites...</p> : null}
        {error ? <p className="error">{error}</p> : null}

        {!loading && !error && sites.length === 0 ? (
          <p className="muted">No sites yet. Create your first one to start deploying.</p>
        ) : null}

        <div className="site-grid">
          {sites.map((site) => (
            <article className="site-card" key={site.id}>
              <div className="site-head">
                <h3>{site.name}</h3>
                <span className={`pill pill-${site.status}`}>{site.status}</span>
              </div>
              <p className="muted">{site.domain}</p>
              <p className="muted">Runtime: {site.runtime}</p>
              <p className="muted">Created: {formatDate(site.created_at)}</p>
              <Link className="button button-secondary" to={`/sites/${site.id}`}>
                Open site
              </Link>
            </article>
          ))}
        </div>
      </section>

      {wizardOpen ? (
        <div className="modal-overlay" role="dialog" aria-modal="true">
          <section className="modal card">
            <div className="section-head">
              <h2>Create Site</h2>
              <button className="button button-ghost" type="button" onClick={closeWizard}>
                Close
              </button>
            </div>

            <div className="wizard-steps">
              <span className={wizardStep === 1 ? 'step step-active' : 'step'}>1. Basic</span>
              <span className={wizardStep === 2 ? 'step step-active' : 'step'}>2. Runtime</span>
              <span className={wizardStep === 3 ? 'step step-active' : 'step'}>3. Confirm</span>
            </div>

            <form className="stack" onSubmit={handleCreateSite}>
              {wizardStep === 1 ? (
                <>
                  <label className="field">
                    <span>Site name</span>
                    <input
                      value={wizard.name}
                      onChange={(event) => setWizard((prev) => ({ ...prev, name: event.target.value }))}
                      placeholder="my-app"
                      required
                    />
                  </label>

                  <label className="field">
                    <span>Domain</span>
                    <input
                      value={wizard.domain}
                      onChange={(event) => setWizard((prev) => ({ ...prev, domain: event.target.value }))}
                      placeholder="example.com"
                      required
                    />
                  </label>
                </>
              ) : null}

              {wizardStep === 2 ? (
                <>
                  <label className="field">
                    <span>Runtime</span>
                    <select
                      value={wizard.runtime}
                      onChange={(event) =>
                        setWizard((prev) => ({ ...prev, runtime: event.target.value as Runtime }))
                      }
                    >
                      <option value="node">Node</option>
                      <option value="php">PHP</option>
                      <option value="static">Static</option>
                    </select>
                  </label>

                  <label className="field">
                    <span>Repository URL</span>
                    <input
                      value={wizard.repoURL}
                      onChange={(event) => setWizard((prev) => ({ ...prev, repoURL: event.target.value }))}
                      placeholder="https://github.com/user/repo.git"
                    />
                  </label>
                </>
              ) : null}

              {wizardStep === 3 ? (
                <div className="review-box">
                  <p>
                    <strong>Name:</strong> {wizard.name || '—'}
                  </p>
                  <p>
                    <strong>Domain:</strong> {wizard.domain || '—'}
                  </p>
                  <p>
                    <strong>Runtime:</strong> {wizard.runtime}
                  </p>
                  <p>
                    <strong>Repository:</strong> {wizard.repoURL || '—'}
                  </p>
                </div>
              ) : null}

              {createError ? <p className="error">{createError}</p> : null}

              <div className="actions-row">
                <button
                  className="button button-ghost"
                  type="button"
                  disabled={wizardStep === 1 || creating}
                  onClick={() => setWizardStep((value) => Math.max(1, value - 1))}
                >
                  Back
                </button>

                {wizardStep < 3 ? (
                  <button
                    className="button"
                    type="button"
                    onClick={() => setWizardStep((value) => Math.min(3, value + 1))}
                    disabled={
                      creating ||
                      (wizardStep === 1 && (!wizard.name.trim() || !wizard.domain.trim()))
                    }
                  >
                    Next
                  </button>
                ) : (
                  <button className="button" type="submit" disabled={creating}>
                    {creating ? 'Creating...' : 'Create site'}
                  </button>
                )}
              </div>
            </form>
          </section>
        </div>
      ) : null}
    </div>
  )
}
