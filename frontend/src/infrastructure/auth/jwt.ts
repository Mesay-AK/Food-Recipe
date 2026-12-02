import type { Session } from '@/domain/user'

interface Claims {
  name?: string
  email?: string
  exp?: number
  'https://hasura.io/jwt/claims'?: { 'x-hasura-user-id'?: string; 'x-hasura-account-role'?: string }
}

/**
 * Reads the display claims from an access token. This is NOT verification (only the
 * server can do that); it just turns the token the server issued into a user to show.
 */
export function sessionFromAccessToken(accessToken: string): Session {
  const payload = accessToken.split('.')[1]
  if (!payload) throw new Error('malformed access token')
  const json = decodeURIComponent(
    atob(payload.replace(/-/g, '+').replace(/_/g, '/'))
      .split('')
      .map((c) => '%' + c.charCodeAt(0).toString(16).padStart(2, '0'))
      .join(''),
  )
  const claims = JSON.parse(json) as Claims
  const hasura = claims['https://hasura.io/jwt/claims']
  const id = hasura?.['x-hasura-user-id']
  if (!id || !claims.exp) throw new Error('access token is missing required claims')
  return {
    accessToken,
    expiresAt: claims.exp * 1000,
    user: { id, name: claims.name ?? '', email: claims.email ?? '', role: hasura['x-hasura-account-role'] ?? 'user' },
  }
}
