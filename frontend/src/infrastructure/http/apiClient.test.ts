import { describe, expect, it, vi } from 'vitest'
import { ApiClient, ApiError } from './apiClient'

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

function client(fetchImpl: typeof fetch, extra: Partial<ConstructorParameters<typeof ApiClient>[0]> = {}) {
  return new ApiClient({ getToken: () => 'tok', fetchImpl, ...extra })
}

describe('ApiClient', () => {
  it('sends JSON with the bearer token and cookies', async () => {
    const f = vi.fn(async () => json(200, { ok: true }))
    expect(await client(f as never).request('POST', '/x', { json: { a: 1 } })).toEqual({ ok: true })
    const [url, init] = f.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe('/api/v1/x')
    expect(init.credentials).toBe('include')
    expect(init.body).toBe('{"a":1}')
    expect(init.headers).toMatchObject({ Authorization: 'Bearer tok', 'Content-Type': 'application/json' })
  })

  it('omits the token for public calls and lets the browser set multipart headers', async () => {
    const f = vi.fn(async () => json(200, {}))
    await client(f as never).request('POST', '/x', { auth: false, form: new FormData() })
    const init = (f.mock.calls[0] as unknown as [string, RequestInit])[1]
    expect(init.headers).not.toHaveProperty('Authorization')
    expect(init.headers).not.toHaveProperty('Content-Type')
  })

  it('turns the standard error envelope into an ApiError', async () => {
    const f = vi.fn(async () => json(409, { error: { code: 'email_taken', message: 'email already registered', request_id: 'r1' } }))
    const err = await client(f as never).request('POST', '/x').catch((e) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ status: 409, code: 'email_taken', message: 'email already registered', requestId: 'r1' })
  })

  it('copes with non-JSON error pages from a proxy', async () => {
    const f = vi.fn(async () => new Response('<html>Bad Gateway</html>', { status: 502, statusText: 'Bad Gateway' }))
    const err = await client(f as never).request('GET', '/x').catch((e) => e)
    expect(err).toMatchObject({ status: 502, code: 'internal_error' })
  })

  it('refreshes once on 401 and retries with the new token', async () => {
    let token = 'old'
    const f = vi.fn(async (_u: string, init: RequestInit) =>
      (init.headers as Record<string, string>).Authorization === 'Bearer new' ? json(200, { ok: 1 }) : json(401, { error: { code: 'unauthorized', message: 'x' } }))
    const refresh = vi.fn(async () => { token = 'new'; return true })
    const res = await client(f as never, { getToken: () => token, refresh }).request('GET', '/x')
    expect(res).toEqual({ ok: 1 })
    expect(refresh).toHaveBeenCalledTimes(1)
    expect(f).toHaveBeenCalledTimes(2)
  })

  it('gives up when the refresh fails, and never retries more than once', async () => {
    const f = vi.fn(async () => json(401, { error: { code: 'unauthorized', message: 'x' } }))
    const refresh = vi.fn(async () => false)
    await expect(client(f as never, { refresh }).request('GET', '/x')).rejects.toMatchObject({ status: 401 })
    expect(f).toHaveBeenCalledTimes(1)

    const alwaysRefreshes = vi.fn(async () => true)
    await expect(client(f as never, { refresh: alwaysRefreshes }).request('GET', '/x')).rejects.toMatchObject({ status: 401 })
    expect(f).toHaveBeenCalledTimes(3) // 1 + (original + one retry)
  })

  it('does not try to refresh for public calls', async () => {
    const f = vi.fn(async () => json(401, { error: { code: 'invalid_credentials', message: 'x' } }))
    const refresh = vi.fn(async () => true)
    await expect(client(f as never, { refresh }).request('POST', '/x', { auth: false })).rejects.toMatchObject({ code: 'invalid_credentials' })
    expect(refresh).not.toHaveBeenCalled()
  })
})
