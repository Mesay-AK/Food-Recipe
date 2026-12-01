# Beautiful Plate Recipe Website

Backend for a recipe-sharing platform where users publish recipes with photos and can
sell premium recipes (payments through [Chapa](https://chapa.co), Ethiopian birr).

> **Status: backend in active development.** Authentication, recipe image management,
> payments and transactional email are implemented and tested in this repository.
> Everything else in the feature list below is **planned** and is expected to be served
> by Hasura straight from Postgres; the schema and permissions for it are not in this
> repository yet. See [Project status](#project-status).

## Architecture

```mermaid
flowchart LR
    Client[Web / mobile client] -->|REST + JWT| API[Go API<br/>this repo]
    Client -->|GraphQL + JWT| Hasura
    API -->|GraphQL, admin secret| Hasura
    Hasura --> PG[(PostgreSQL)]
    Hasura -->|event triggers<br/>X-Webhook-Secret| API
    API -->|images| Storage[(Firebase Storage)]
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
| Premium recipe purchase via Chapa (initiate, webhook, verify) | Implemented, tested against a fake Chapa |
| Welcome / purchase emails via Hasura event triggers | Implemented, tested |
| Browse, search, filter by category / time / ingredients, creators | Planned (Hasura) |
| Recipe steps, ingredients, categories, likes, bookmarks, comments, ratings | Planned (Hasura) |
| Gating premium recipe content to buyers | Planned — **must be enforced in Hasura permissions**; the API only records purchases |
| Hasura metadata / migrations in the repo | Missing — see [docs/hasura.md](docs/hasura.md) |

Not yet verified against live services: Hasura, Chapa (including its webhook signature
format), SMTP and Firebase. All of them are exercised through fakes in the test suite.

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

Firebase credentials: set `FIREBASE_CREDENTIALS_FILE` to a service-account key (mounted
read-only into the container, see the comment in `docker-compose.yml`), or run on GCP
with application default credentials. The bucket's objects must be publicly readable
because image URLs are plain `storage.googleapis.com` links.

## API

Base URL `http://localhost:8081`. Authenticated routes need
`Authorization: Bearer <access token>`.

| Method & path | Auth | Purpose |
| --- | --- | --- |
| `POST /register` | – | `{name, email, password}` → 201 / 400 / 409 |
| `POST /login` | – | `{email, password}` → `{access_token}` + `refresh_token` cookie |
| `POST /refresh-token` | cookie | New access token; **rotates** the refresh cookie |
| `POST /auth/logout` | cookie | Ends the session |
| `POST /auth/forgot-password` | – | `{email}` → always 200 (no account enumeration) |
| `POST /auth/reset-password` | – | `{token, password}`; single use, revokes all sessions |
| `POST /recipes` | user | Multipart: `title`, `description`, `images` (1–10 JPEG/PNG/WebP, ≤ 5 MB each) |
| `DELETE /recipe-images/:image_id` | owner | Deletes the image and its stored file |
| `PUT /recipe-images/:recipe_id/featured/:new_featured_id` | owner | Sets the featured image |
| `POST /payments/initiate` | user | `{recipe_id}` → `{checkout_url}`; price is looked up server-side |
| `POST /payments/verify/:tx_ref` | buyer | Confirms the buyer's own purchase with Chapa |
| `POST /webhooks` | Chapa signature | Chapa notifications (outcome always re-verified with Chapa) |
| `POST /webhook/user-registered`, `/webhook/purchase-confirmed` | `X-Webhook-Secret` | Hasura event triggers → emails |
| `GET /healthz`, `GET /readyz` | – | Liveness / readiness (Hasura reachable) |

Sessions: access tokens last 15 minutes. The refresh token (7 days) lives only in an
`HttpOnly; Secure; SameSite=Lax` cookie, is stored hashed, and is single-use: presenting
an already-used token is treated as theft and revokes all of that user's sessions.

## Development

```
backend/
  cmd/server/          main.go — wiring only
  internal/
    config/            environment loading + validation (fail fast)
    models/            request/response and shared types
    database/          Hasura GraphQL client (one method per operation)
    token/             JWT issuing/validation, token hashing
    auth/              register, login, refresh, password reset
    payments/          Chapa integration, purchase state machine
    recipes/           recipe + image rules (ownership, validation, cleanup)
    storage/           Firebase Storage
    mailer/            SMTP (STARTTLS, context-aware)
    middleware/        auth, rate limit, request ID/logging, webhook secret
    api/               HTTP handlers and routes; end-to-end tests live here
    testutil/          in-memory database used by the end-to-end tests
```

Services depend on small interfaces (`Store`, `Objects`, `Mailer`) rather than on
concrete clients or globals, so every flow can be tested without network access.

```bash
make help        # all targets
make test        # go test -race ./...
make cover       # coverage summary
make fmt-check vet
```

`internal/api/e2e_test.go` drives the real router and services (real JWTs, bcrypt, HMAC)
through full user journeys with only the database, Chapa, mail and object store faked.
CI (`.github/workflows/ci.yml`) runs gofmt, `go mod tidy`, vet, race tests, a Docker
build, golangci-lint and govulncheck.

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

## License

MIT — see the repository's license declaration.
