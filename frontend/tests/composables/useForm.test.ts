import { describe, expect, it } from 'vitest'
import { ApiError } from '@/infrastructure/http/apiClient'
import { messageFor, useForm } from './useForm'

describe('messageFor', () => {
  it('uses friendly wording for known codes, the server message for others', () => {
    expect(messageFor(new ApiError(401, 'invalid_credentials', 'Invalid email or password'))).toMatch(/do not match/)
    expect(messageFor(new ApiError(400, 'invalid_input', 'password must be 8-72 characters'))).toBe('password must be 8-72 characters')
  })
  it('never shows server internals', () => {
    expect(messageFor(new ApiError(500, 'internal_error', 'pq: password authentication failed'))).not.toMatch(/pq:/)
  })
  it('explains network failures', () => {
    expect(messageFor(new TypeError('Failed to fetch'))).toMatch(/reach the server/)
  })
})

describe('useForm', () => {
  it('collects field errors and reports validity', () => {
    const f = useForm(['email', 'password'])
    expect(f.validate({ email: 'bad', password: null })).toBe(false)
    expect(f.errors).toMatchObject({ email: 'bad', password: '' })
    expect(f.validate({ email: null, password: null })).toBe(true)
    expect(f.errors.email).toBe('')
  })

  it('turns failures into a form error and always clears the busy flag', async () => {
    const f = useForm(['email'])
    await f.submit(async () => { throw new ApiError(409, 'email_taken', 'x') })
    expect(f.formError.value).toMatch(/already exists/)
    expect(f.submitting.value).toBe(false)
  })

  it('lets a handler claim an error', async () => {
    const f = useForm(['email'])
    await f.submit(async () => { throw new ApiError(409, 'email_taken', 'x') }, (e) => {
      if (e instanceof ApiError && e.code === 'email_taken') { f.errors.email = 'taken'; return true }
      return false
    })
    expect(f.errors.email).toBe('taken')
    expect(f.formError.value).toBe('')
  })

  it('ignores a second submit while one is running', async () => {
    const f = useForm(['email'])
    let calls = 0
    const slow = async () => { calls++; await new Promise((r) => setTimeout(r, 10)) }
    await Promise.all([f.submit(slow), f.submit(slow)])
    expect(calls).toBe(1)
  })
})
