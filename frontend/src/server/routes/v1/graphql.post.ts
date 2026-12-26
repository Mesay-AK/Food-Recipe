import { inspectGraphql, MAX_BODY_BYTES } from '../../utils/graphqlGuard'
import { RateLimiter } from '../../utils/rateLimiter'

// The browser talks to its own origin only (no CORS, and the refresh-token cookie that Hasura
// sets is first-party). This forwards GraphQL requests, including cookies in both directions,
// to Hasura, after the checks that Hasura's open-source edition does not do itself:
//   - one operation per request, bounded depth and size, no schema introspection
//   - a request budget per client address (reads, and a smaller one for writes)
//   - only a fixed set of headers reaches Hasura, and X-Forwarded-For is set by us, never copied
//     from the client, so the backend's own per-client limits (login, register) cannot be dodged.
const FORWARDED_HEADERS = ['content-type', 'accept', 'accept-language', 'authorization', 'cookie', 'user-agent', 'x-request-id']

// 10 requests per second sustained is far above what the UI does; a burst covers page loads.
// Environment variables may arrive as the string "true" or as a boolean, depending on how they were set.
const isTrue = (v: unknown) => String(v) === 'true'

const reads = new RateLimiter(100, 120)
const writes = new RateLimiter(1000, 30)

export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig(event)

  const declared = Number(getRequestHeader(event, 'content-length') ?? 0)
  if (declared > MAX_BODY_BYTES) throw createError({ statusCode: 413, statusMessage: 'Request body is too large' })
  const raw = await readRawBody(event, false)
  if (!raw || raw.length > MAX_BODY_BYTES) throw createError({ statusCode: raw ? 413 : 400, statusMessage: raw ? 'Request body is too large' : 'Missing body' })

  let body: unknown
  try {
    body = JSON.parse(raw.toString('utf8'))
  } catch {
    throw createError({ statusCode: 400, statusMessage: 'Body must be JSON' })
  }
  const inspected = inspectGraphql(body, { allowIntrospection: isTrue(config.allowIntrospection) })
  if (!inspected.ok) throw createError({ statusCode: 400, statusMessage: inspected.reason })

  // Only trust X-Forwarded-For when a reverse proxy we run (and that overwrites it) sits in front.
  const trust = isTrue(config.trustProxy)
  const ip = getRequestIP(event, { xForwardedFor: trust }) ?? 'unknown'
  const wait = (inspected.kind === 'mutation' ? writes : reads).take(ip)
  if (wait > 0) {
    setResponseHeader(event, 'Retry-After', wait)
    throw createError({ statusCode: 429, statusMessage: 'Too many requests, try again shortly' })
  }

  // Responses are per-user (and carry Set-Cookie): never store them in a shared cache.
  setResponseHeader(event, 'Cache-Control', 'no-store')

  const incoming = getRequestHeaders(event)
  const headers: Record<string, string> = {}
  for (const name of FORWARDED_HEADERS) if (incoming[name]) headers[name] = incoming[name]
  headers['x-forwarded-for'] = ip

  return sendProxy(event, `${config.hasuraUrl}/v1/graphql`, {
    headers,
    fetchOptions: { method: 'POST', body: raw },
  })
})
