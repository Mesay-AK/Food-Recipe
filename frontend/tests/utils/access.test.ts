import { describe, expect, it } from 'vitest'
import { accessRedirect } from '~/utils/access'

describe('accessRedirect', () => {
  it('sends signed-out visitors to sign-in and remembers where they were going', () => {
    expect(accessRedirect('auth', false, '/library?tab=mine')).toEqual({ path: '/login', query: { redirect: '/library?tab=mine' } })
  })
  it('lets signed-in users into their pages', () => {
    expect(accessRedirect('auth', true, '/library')).toBeNull()
  })
  it('keeps signed-in users away from sign-in and sign-up', () => {
    expect(accessRedirect('guest', true, '/login')).toEqual({ path: '/' })
    expect(accessRedirect('guest', false, '/login')).toBeNull()
  })
})
