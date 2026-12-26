import { describe, expect, it } from 'vitest'
import { addNonce, contentSecurityPolicy, securityHeaders } from './securityHeaders'

describe('contentSecurityPolicy', () => {
  const csp = contentSecurityPolicy('abc123')
  it('allows scripts only from us or with the nonce, never inline in general', () => {
    expect(csp).toContain("script-src 'self' 'nonce-abc123'")
    expect(csp).not.toMatch(/script-src[^;]*unsafe/)
  })
  it('locks down framing, plugins, base and forms', () => {
    for (const part of ["frame-ancestors 'none'", "object-src 'none'", "base-uri 'self'", "form-action 'self'", "default-src 'self'"]) expect(csp).toContain(part)
  })
})

describe('securityHeaders', () => {
  it('always includes the basic headers; CSP only when there is a nonce', () => {
    expect(securityHeaders(null)['Content-Security-Policy']).toBeUndefined()
    const h = securityHeaders('n')
    expect(h['Content-Security-Policy']).toContain("'nonce-n'")
    expect(h['X-Content-Type-Options']).toBe('nosniff')
    expect(h['X-Frame-Options']).toBe('DENY')
    expect(h['Strict-Transport-Security']).toContain('max-age=')
  })
})

describe('addNonce', () => {
  it('tags every script once', () => {
    const html = '<script>a()</script><script type="module" src="/x.js"></script><script nonce="old">b()</script>'
    expect(addNonce(html, 'N')).toBe('<script nonce="N">a()</script><script nonce="N" type="module" src="/x.js"></script><script nonce="old">b()</script>')
  })
})
