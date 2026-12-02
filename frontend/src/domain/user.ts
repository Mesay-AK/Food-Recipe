export interface SessionUser {
  id: string
  name: string
  email: string
  role: string
}

/** A signed-in session. The access token lives in memory only; see SessionManager. */
export interface Session {
  accessToken: string
  user: SessionUser
  /** Epoch milliseconds. */
  expiresAt: number
}
