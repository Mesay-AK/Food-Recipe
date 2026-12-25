# Beautiful Plate Recipe Website

Backend for a recipe-sharing platform where users publish recipes with photos and can
sell premium recipes (payments through [Chapa](https://chapa.co), Ethiopian birr).

> **Status: backend in active development.** Authentication, recipe image management,
> payments and transactional email are implemented and tested in this repository.
> The database schema, Hasura API and permissions are in [`hasura/`](hasura) and verified
> against a live Hasura by an integration suite, together with the Postgres triggers,
> functions, computed fields, actions and event triggers. See
> [Project status](#project-status).

## Architecture

```mermaid
flowchart LR
    Client[Web / mobile client] -->|REST + JWT| API[Go API<br/>this repo]
    Client -->|GraphQL + JWT| Hasura
    API -->|GraphQL, admin secret| Hasura
    Hasura --> PG[(PostgreSQL)]
    Hasura -->|event triggers<br/>X-Webhook-Secret| API
    API -->|images| Storage[(Cloudinary)]
    API -->|initialize / verify| Chapa
    Chapa -->|signed webhook| API
    API -->|SMTP| Mail[Mail server]
```

* **Go API** (`backend/`): everything that needs secrets or trust — accounts and
  sessions, image upload, payments, emails.
* **Hasura + Postgres**: data storage. The API signs JWTs carrying
  `x-hasura-*` claims so clients can query Hasura directly under row-level permissions.
* The API talks to Hasura with the admin secret, so **it, not Hasura's permissions,
  enforces access rules for the operations it performs** (ownership checks, pricing).

## Project status

| Area | State |
| --- | --- |
| Register, login, refresh (rotating), logout, password reset | Implemented, tested |
| Rate limiting, CORS, request IDs, structured logs, health probes | Implemented, tested |
| Recipe creation with images; delete image; choose featured image | Implemented, tested |
| Premium recipe purchase via Chapa (initiate, webhook, verify) | Implemented, tested against a fake Chapa HTTP server |
| Welcome / purchase emails via Hasura event triggers | Implemented, tested |
| Browse, search, filter by category / time / ingredients, creators | Planned (Hasura) |
| Tables and permissions for recipes, steps, ingredients, categories, tags, likes, bookmarks, comments, ratings, purchases | **Done**, tested against live Hasura |
| Postgres triggers (rating average, single cover photo, updated_at), search and related-recipes functions, computed fields (likes, comments, `is_unlocked`, ...) | **Done**, tested against live Hasura |
| Hasura actions (login, register, refresh, logout, password reset, photo upload/delete, payments), event triggers (welcome and purchase emails) and an hourly token-cleanup trigger | **Done**, tested with Hasura calling the real Go handlers |
| Frontend using the actions instead of the REST routes | Next |
| Gating premium recipe content to buyers | **Done** in Hasura permissions (owner and buyers only), tested |
| Hasura migrations and metadata in the repo | **Done** — see [docs/hasura.md](docs/hasura.md) |

Verified against a live Hasura (schema, permissions, the Go adapter, and a Go-issued token
accepted by Hasura). Not yet verified against live services: Chapa (including its webhook
signature format), SMTP and Cloudinary; those are exercised through fakes in the test suite.

## Quick start

Requirements: Go 1.25+, Docker (for the full stack).

```bash
cp .env.example .env        # then fill in the values; secrets must be >= 32 chars
make test                   # unit + end-to-end tests, race detector on
make up                     # Postgres, Hasura and the API via docker compose
curl localhost:8081/readyz
```

The server refuses to start with a clear error if configuration is missing or weak.
Every variable is documented in [`.env.example`](.env.example). To run the API outside
Docker: `make run` (reads `backend/.env` or the environment).

Images are stored in [Cloudinary](https://cloudinary.com): create a free account, then put
the cloud name, API key and API secret from its console into `CLOUDINARY_*` in `.env`. The Go
service signs every upload and delete with the secret, so the secret never reaches a browser;
delivered images are plain `res.cloudinary.com` HTTPS URLs.

## API

Base URL `http://localhost:8081`. All routes are versioned under `/api/v1`; the machine
readable contract is [backend/api/openapi.yaml](backend/api/openapi.yaml). Authenticated
routes need `Authorization: Bearer <access token>`.

| Method & path | Auth | Purpose |
| --- | --- | --- |
| `POST /api/v1/auth/register` | – | `{name, email, password}` → 201 / 400 / 409 |
| `POST /api/v1/auth/login` | – | `{email, password}` → `{access_token}` + `refresh_token` cookie |
| `POST /api/v1/auth/refresh` | cookie | New access token; **rotates** the refresh cookie |
| `POST /api/v1/auth/logout` | cookie | Ends the session |
| `POST /api/v1/auth/forgot-password` | – | `{email}` → always 200 (no account enumeration) |
| `POST /api/v1/auth/reset-password` | – | `{token, password}`; single use, revokes all sessions |
| `POST /api/v1/recipes` | user | Multipart: `title`, `description`, `images` (1–10 JPEG/PNG/WebP, ≤ 5 MB each) → 201 `{recipe}` |
| `DELETE /api/v1/recipes/:recipe_id/images/:image_id` | owner | Deletes the image and its stored file |
| `PUT /api/v1/recipes/:recipe_id/images/:image_id/featured` | owner | Sets the featured image |
| `POST /api/v1/payments` | user | `{recipe_id}` → `{checkout_url}`; price is looked up server-side |
| `POST /api/v1/payments/:tx_ref/verify` | buyer | Confirms the buyer's own purchase with Chapa |
| `POST /api/v1/webhooks/chapa` | Chapa signature | Chapa notifications (outcome always re-verified with Chapa) |
| `POST /api/v1/webhooks/hasura/user-registered`, `…/purchase-confirmed` | `X-Webhook-Secret` | Hasura event triggers → emails |
| `GET /healthz`, `GET /readyz` | – | Liveness / readiness (unversioned; Hasura reachable) |

Request bodies other than uploads are limited to 1 MiB (413 `payload_too_large`).

### Errors

Every failure, from any layer (handlers, auth middleware, rate limiter, unknown routes,
panics), has the same body:

```json
{"error": {"code": "email_taken", "message": "email already registered", "request_id": "3f9c0a1b2d4e5f60"}}
```

Branch on `code` (stable, listed in the OpenAPI `Error` schema); `message` is for humans.
`request_id` equals the `X-Request-ID` response header and the server log line. Internal
failures are always `500 internal_error` with a generic message; the cause is only logged.

How it works in code: services return `domain` sentinel errors (`domain.Invalid(...)` adds a
client-safe explanation), and `transport/rest/errors.go` holds the one table that maps them
to status and code.

Sessions: access tokens last 15 minutes. The refresh token (7 days) lives only in an
`HttpOnly; Secure; SameSite=Lax` cookie, is stored hashed, and is single-use: presenting
an already-used token is treated as theft and revokes all of that user's sessions.

## Frontend

`frontend/` is a [Nuxt 3](https://nuxt.com) app (Vue 3, TypeScript, Tailwind, shadcn-style
components on Reka UI, Vue Apollo, VeeValidate). Public pages (landing, browse, recipe,
legal) are rendered on the server so search engines and link previews see real content;
pages that belong to a signed-in user render in the browser. It follows the same layering as
the backend: `domain` (pure rules) <- `application` (use cases and the interfaces they need)
<- `infrastructure` (Hasura GraphQL, storage) <- `components` / `pages` / `composables` (UI).
Only `src/container/container.ts` knows the concrete adapters, and `src/plugins/container.ts`
builds it once per request.

Everything the browser sends goes to **one endpoint**, Hasura's GraphQL (`/v1/graphql`, proxied
by Nuxt): reads use Hasura permissions, and sign-in, photo upload and payments are Hasura
**actions** that the Go service handles ([docs/hasura.md](docs/hasura.md)).

| Page | Path | Rendered |
| --- | --- | --- |
| Landing | `/` | server |
| Browse (bento, filters, search) | `/recipes` | server |
| Recipe, serving scaler, cook mode, paywall | `/recipes/:id` | server |
| How it works, About, FAQ, Terms, Privacy | `/how-it-works`, `/about`, `/faq`, `/terms`, `/privacy` | server |
| Sign in / create account | `/login`, `/register` | browser |
| Forgot / reset password (the emailed link opens `/reset-password?token=`) | `/forgot-password`, `/reset-password` | browser |
| Share a recipe | `/submit` | browser |
| Library: saved, my recipes, purchased | `/library` | browser |
| Manage photos (cover, delete) | `/recipes/:id/manage` | browser |
| Payment return (Chapa redirects here; set `CHAPA_RETURN_URL` to it) | `/payment/return` | browser |

```bash
cd frontend && npm install && npm run dev   # http://localhost:3000
make fe-test fe-check                       # unit + Nuxt tests; codegen is current, typecheck, lint
make up                                     # the whole stack incl. the web app on http://localhost:3000
```

Settings are runtime environment variables (`NUXT_HASURA_URL`, `NUXT_PUBLIC_USE_MOCKS`,
`NUXT_PUBLIC_CONTACT_EMAIL`), so one image serves every environment. The access token lives in
memory only (never `localStorage`); the refresh token is an HttpOnly cookie that Hasura sets and
the browser sends back through the same origin. `Secure` cookies are accepted on
`http://localhost` by Chrome and Firefox, not Safari (use HTTPS there).
Not built because the backend has nothing for them yet: comments, ratings you can submit,
likes, categories, following creators, and entering ingredients/steps when publishing.

## Architecture of the code

Layered ("clean" / hexagonal) layout. Dependencies point inwards; `domain` imports
nothing, services import only `domain`, and **only `internal/app` knows the concrete
adapters**.

```
backend/
  cmd/server/              main: config, logging, signals -> app.Run
  api/openapi.yaml         API contract
  internal/
    app/                   composition root: builds adapters + services, runs the server
    config/                environment loading + validation (fail fast)
    domain/                entities and sentinel errors shared by all layers (stdlib only)
    service/               use cases; each declares the small interfaces it needs
      auth/                register, login, refresh (rotating), password reset
      payment/             purchase state machine; talks to a Gateway interface
      recipe/              recipe + image rules: validation, ownership, cleanup
      notification/        wording and rules of the transactional emails
    infrastructure/        adapters implementing those interfaces
      hasura/              GraphQL persistence (rows <-> domain types and errors)
      chapa/               payment gateway: wire format, webhook signature
      cloudinary/          object storage (signed upload/delete)
      jwt/                 token issuing/validation (Hasura claims live here only)
      mailer/              SMTP (STARTTLS, context-aware)
    transport/rest/        HTTP: routes, request/response DTOs, error mapping
      middleware/          auth, rate limit, request ID/logging, webhook secret
    pkg/secret/            random ids and token hashing
    testutil/              in-memory database and fakes shared by tests
    architecture/          test that enforces the dependency rules above
```

Why it is shaped this way:

* Swapping a technology touches one package. For instance, moving persistence from
  Hasura's GraphQL to direct Postgres (`pgx`/`sqlc`) means writing a new package that
  satisfies the services' `Store` interfaces; no service or handler changes.
* `internal/architecture` fails the build if a service imports an adapter, an adapter
  imports a service, the transport reaches into infrastructure, and so on.
* Errors are domain sentinels (`domain.ErrNotFound`, ...). Adapters translate their own
  failures into them; handlers map them to HTTP statuses. No layer inspects another
  layer's error types.

```bash
make help        # all targets
make test        # go test -race ./...
make cover       # coverage summary
make fmt-check vet
```

Tests: each service is tested against `testutil.MemDB` and fakes (no network, no
mocks of its own). `internal/transport/rest/e2e_test.go` drives the real router, services,
Chapa adapter (against a fake Chapa HTTP server), JWTs, bcrypt and HMAC through full user
journeys, with only the database, mail and object store faked. CI
(`.github/workflows/ci.yml`) runs gofmt, `go mod tidy`, vet, race tests, a Docker build,
golangci-lint and govulncheck.

## Security notes

* Secrets come only from the environment; startup fails if they are missing or short.
* Passwords: bcrypt. Refresh and reset tokens: stored as SHA-256 hashes, single use.
* Payments are only marked paid after the server verifies amount and currency with Chapa.
* Hasura event-trigger webhooks require a shared secret; Chapa webhooks require a valid
  HMAC signature.
* Uploads: content type is sniffed from the bytes (not trusted from the client),
  filenames are generated server-side, sizes are limited.
* Rate limits are per client IP and per instance (in memory). Set `TRUSTED_PROXIES` when
  running behind a reverse proxy, otherwise all clients share the proxy's address.
* Add a unique constraint on `users.email` and `purchases.tx_ref` (see
  [docs/hasura.md](docs/hasura.md)); the application-level checks are racy on their own.

