import { useMemo, useState, type ReactNode } from 'react'

import { AuthContext, type AuthState, type AuthContextValue } from './auth-context'

const STORAGE_KEY = 'solopanel-auth'

function readStoredAuth(): AuthState {
  const stored = localStorage.getItem(STORAGE_KEY)
  if (!stored) {
    return { token: null, user: null }
  }

  try {
    const parsed = JSON.parse(stored) as AuthState
    if (!parsed.token || !parsed.user) {
      return { token: null, user: null }
    }
    return parsed
  } catch {
    return { token: null, user: null }
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>(() => readStoredAuth())

  const value = useMemo<AuthContextValue>(
    () => ({
      token: state.token,
      user: state.user,
      login: (token, user) => {
        const next = { token, user }
        localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
        setState(next)
      },
      logout: () => {
        localStorage.removeItem(STORAGE_KEY)
        setState({ token: null, user: null })
      },
    }),
    [state.token, state.user],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
