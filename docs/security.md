# Security

What protects the app, where each protection lives, and what you must do when you deploy it.

## Layers

| Threat | Protection | Where |
| --- | --- | --- |
| Reading or changing data you may not | Hasura permissions per role (rows and columns): premium steps and ingredients only for the owner and buyers, purchases never client-writable, likes/ratings/bookmarks only your own rows | `hasura/metadata/.../tables/*.yaml`, tested in `hasura/test-integration.sh` |
| Scraping and huge responses | Row caps (`limit`) on every table a visitor can list | same files |
| Expensive GraphQL (deep nesting, alias floods, batching, introspection) | One operation per request, depth ≤ 8, ≤ 300 fields, no introspection | `frontend/src/server/utils/graphqlGuard.ts` (Hasura open source has no such limits) |
| Floods and spam (comments, likes, logins) | Per-client request budgets: reads and a smaller one for writes at the frontend server; per-client limits on login, register, refresh and password reset in the Go service | `frontend/src/server/routes/v1/graphql.post.ts`, `backend/.../middleware/ratelimit.go` |
| Spoofed client address, injected `X-Hasura-*` headers | The frontend server forwards a fixed list of headers and sets `X-Forwarded-For` itself | `graphql.post.ts` |
| Calling the Go service directly | Every action and webhook needs the shared `X-Webhook-Secret` (compared in constant time); Chapa webhooks need Chapa's signature and are re-verified with Chapa; the port is bound to localhost | `middleware/webhook_secret.go`, `docker-compose.yml` |
| Stolen or guessed passwords | bcrypt, uniform "invalid email or password", rate limits, single-use reset tokens that sign out every session | `backend/internal/service/auth` |
| Stolen sessions | 15-minute access token kept in memory only; refresh token in an `HttpOnly; Secure; SameSite=Lax` cookie, single use, rotated, and a replayed one revokes all sessions | `service/auth`, `transport/rest/actions.go` |
| XSS | Vue escapes output (no `v-html`); a Content-Security-Policy where scripts must be our own files or carry a per-request nonce; comments are rendered as text | `frontend/src/server/middleware`, `plugins/csp-nonce.ts` |
| Clickjacking, sniffing, referrer leaks | `frame-ancestors 'none'`, `X-Frame-Options`, `nosniff`, `Referrer-Policy`, HSTS, `Permissions-Policy` | `frontend/src/server/utils/securityHeaders.ts` |
| Malicious uploads | Type sniffed from the bytes (JPEG/PNG/WebP only), 5 MB cap, server-generated names, at most 10 per recipe, only Cloudinary HTTPS URLs stored | `backend/internal/service/recipe` |
| Leaked or weak secrets | Startup refuses secrets under 32 characters, reused secrets, and plain `http` URLs (except localhost); Hasura receives only the webhook secret, never the JWT, SMTP, Chapa or Cloudinary secrets | `backend/internal/config` |
| Vulnerable dependencies | `govulncheck` and `npm audit` in CI, Dependabot weekly | `.github/` |
| Container breakout | Non-root, read-only filesystems, all capabilities dropped, `no-new-privileges` | `docker-compose.yml`, Dockerfiles |
| Verbose errors | One error format, internal failures are an opaque 500 with a request id; Hasura dev mode off | `transport/rest/errors.go`, `docker-compose.yml` |

Security headers are set by a Nitro server middleware, not by Nuxt `routeRules`: Nuxt 3 has had advisories where
upper-case (`/LIBRARY`) or encoded (`%2F`) paths skip route rules.

## When you deploy

1. **Put a TLS-terminating reverse proxy in front of the frontend** (Caddy, nginx, a cloud load balancer). The refresh cookie is `Secure`, and `FRONTEND_URL` / `CHAPA_RETURN_URL` must be `https`.
2. **Make that proxy overwrite `X-Forwarded-For`** with the real client address (not append to what the client sent), then set `NUXT_TRUST_PROXY=true`. Without this every visitor shares one rate-limit budget (the proxy's address); with it but without the overwrite, clients can pick their own address and dodge the limits.
3. **Do not publish Hasura (8080), Postgres (5432) or the Go service (8081)** to the internet. Compose binds them to `127.0.0.1`. The one exception is the Chapa webhook, `POST /api/v1/webhooks/chapa`: route only that path from your proxy to the backend.
4. Generate every secret with `openssl rand -hex 32` and keep them different from each other. Keep `HASURA_GRAPHQL_ENABLE_CONSOLE=false`.
5. Back up Postgres and test restoring it.

## Known limits and follow-ups

- **Nuxt 3 advisories.** `npm audit` still lists issues in Nuxt 3's build tooling (`tar`, `css-select`, `lodash`, ...) and in Nuxt's route rules / island handling. They are fixed only in Nuxt 4. The route-rule issue is neutralised by the middleware above; the rest are build-time packages that are not in the runtime image. Plan the move to Nuxt 4.
- **Rate limits are in memory**, per process. With several frontend or backend instances each keeps its own budget; use a shared store (Redis) or the proxy's limiter if you scale out.
- **Registration reveals whether an email is taken** (`email_taken`), which is the usual trade for a clear sign-up form. Login and password reset do not reveal it.
- **Hasura connects to Postgres as the superuser** so it can run migrations. For production, give it a role with only the rights the schema needs after the first deploy.
- **Styles still allow `'unsafe-inline'`** (components inject `<style>`); scripts do not.
- Live checks against real Cloudinary, Chapa and SMTP have not been done; only fakes are tested.
