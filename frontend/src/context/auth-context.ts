import { createContext } from 'react'

import type { AuthUser } from '../types'

export interface AuthState {
  token: string | null
  user: AuthUser | null
}

export interface AuthContextValue extends AuthState {
  login: (token: string, user: AuthUser) => void
  logout: () => void
}

export const AuthContext = createContext<AuthContextValue | undefined>(undefined)
