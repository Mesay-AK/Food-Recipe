import { describe, expect, it } from 'vitest'
import { sessionFromAccessToken } from './jwt'

const b64 = (o: unknown) => btoa(String.fromCharCode(...new TextEncoder().encode(JSON.stringify(o)))).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
const token = (claims: unknown) => `${b64({ alg: 'HS256' })}.${b64(claims)}.sig`

describe('sessionFromAccessToken', () => {
  it('reads the user and expiry', () => {
    const s = sessionFromAccessToken(token({
      name: 'Abebe Kebede', email: 'a@b.co', exp: 2000,
      'https://hasura.io/jwt/claims': { 'x-hasura-user-id': 'u-1', 'x-hasura-account-role': 'admin' },
    }))
    expect(s).toMatchObject({ expiresAt: 2_000_000, user: { id: 'u-1', name: 'Abebe Kebede', email: 'a@b.co', role: 'admin' } })
  })

  it('handles non-ASCII names', () => {
    const s = sessionFromAccessToken(token({ name: 'አበበ', exp: 1, 'https://hasura.io/jwt/claims': { 'x-hasura-user-id': 'u' } }))
    expect(s.user).toMatchObject({ id: 'u', name: 'አበበ' })
  })

  it('rejects tokens without a user or expiry', () => {
    expect(() => sessionFromAccessToken('nope')).toThrow()
    expect(() => sessionFromAccessToken(token({ exp: 1 }))).toThrow(/claims/)
    expect(() => sessionFromAccessToken(token({ 'https://hasura.io/jwt/claims': { 'x-hasura-user-id': 'u' } }))).toThrow(/claims/)
  })
})
