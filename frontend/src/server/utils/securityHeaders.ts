/**
 * Headers sent with every response. They are set here, in a server middleware, rather than in
 * Nuxt's `routeRules`: route rules are matched against the request path, and Nuxt 3 has had
 * advisories where case-variant (/LIBRARY) or encoded (%2F) paths skipped them. A middleware
 * runs for every request whatever the path.
 */
export function contentSecurityPolicy(nonce: string): string {
  return [
    "default-src 'self'",
    "img-src 'self' data: https://res.cloudinary.com",
    // Component styles are injected as inline <style>; scripts are the part worth locking down.
    "style-src 'self' 'unsafe-inline'",
    // Only our own files, and inline scripts that carry this request's random nonce.
    `script-src 'self' 'nonce-${nonce}'`,
    "font-src 'self' data:",
    "connect-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join('; ')
}

export function securityHeaders(nonce: string | null): Record<string, string> {
  const headers: Record<string, string> = {
    'X-Content-Type-Options': 'nosniff',
    'Referrer-Policy': 'strict-origin-when-cross-origin',
    'X-Frame-Options': 'DENY',
    'Permissions-Policy': 'camera=(), microphone=(), geolocation=(), payment=(), screen-wake-lock=(self)',
    'Cross-Origin-Opener-Policy': 'same-origin',
    'Cross-Origin-Resource-Policy': 'same-origin',
    // Ignored over plain http (local development); enforced by browsers on https.
    'Strict-Transport-Security': 'max-age=31536000; includeSubDomains',
  }
  if (nonce) headers['Content-Security-Policy'] = contentSecurityPolicy(nonce)
  return headers
}

/** Adds the nonce to every <script> that does not have one. */
export function addNonce(html: string, nonce: string): string {
  return html.replace(/<script(?![^>]*\snonce=)/g, `<script nonce="${nonce}"`)
}
