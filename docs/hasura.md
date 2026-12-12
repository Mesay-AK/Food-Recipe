# Hasura and the database

The database schema, the GraphQL API and all permissions live in this repository, under
[`hasura/`](../hasura), and are applied automatically when the stack starts:

```
hasura/
  config.yaml              settings for the Hasura CLI (endpoint; admin secret comes from the environment)
  migrations/default/      SQL, one folder per change (up.sql / down.sql): tables, constraints, indexes, seed data
  metadata/                YAML: which tables are exposed, relationships and PERMISSIONS
```

`docker compose up` uses the `cli-migrations` Hasura image, which applies `migrations/` and
`metadata/` on startup. A fresh clone therefore gets exactly this schema and API; nobody
builds it by clicking in a console.

## Running it

```bash
cp .env.example .env     # fill in the secrets, see below
make up                  # Postgres + Hasura (+ backend + frontend)
```

Hasura is at <http://localhost:8080/v1/graphql>. Test the schema and the permissions against
it (this is the suite that checks premium gating, forged purchases, ownership...):

```bash
docker compose up -d postgres hasura
cd backend
HASURA_TEST_ENDPOINT=http://localhost:8080/v1/graphql \
HASURA_TEST_ADMIN_SECRET=<HASURA_GRAPHQL_ADMIN_SECRET> \
HASURA_TEST_JWT_SECRET=<JWT_SECRET> \
  go test -tags integration -count=1 ./internal/infrastructure/hasura/
```

### Environment

| Variable | Meaning |
| --- | --- |
| `HASURA_GRAPHQL_ADMIN_SECRET` | Master key. Only the Go service uses it. |
| `HASURA_GRAPHQL_JWT_SECRET` | `{"type":"HS256","key":"<same value as JWT_SECRET>","issuer":"hasura-auth"}`: how Hasura trusts tokens issued by the Go service. |
| `HASURA_GRAPHQL_UNAUTHORIZED_ROLE` | `anonymous`: the role of visitors who are not signed in. |
| `HASURA_GRAPHQL_DATABASE_URL` | Postgres connection string. |
| `HASURA_GRAPHQL_ENABLE_CONSOLE` | Keep `false`; see "Changing the schema". |

## Changing the schema

Use the Hasura **CLI console**, not the one served at `:8080`. The CLI console writes every
change you make into `hasura/migrations` and `hasura/metadata` for you; the `:8080` console
changes the running database only, and nothing is saved to git.

```bash
npm i -g hasura-cli                     # once
cd hasura
export HASURA_GRAPHQL_ADMIN_SECRET=...
hasura console                          # http://localhost:9695, writes files as you work
hasura migrate create "add_xyz" --database-name default   # or write SQL by hand
hasura migrate apply --database-name default              # run pending migrations
hasura metadata apply                   # push YAML to the running server
hasura metadata export                  # pull what the server has into YAML
```

After any change, run `docker compose up -d --force-recreate hasura`, the backend
integration tests above, and `cd frontend && npm run schema:pull && npm run codegen` so the
frontend's types follow (a query that no longer matches fails at codegen, not in production).

## The schema

| Table | Purpose |
| --- | --- |
| `users`, `refresh_tokens`, `reset_requests` | Accounts and sign-in. Passwords and tokens are stored hashed. Tracked in Hasura **only** so the Go service can use them; no role can read them. |
| `categories` | Seeded reference data listed on the home page. |
| `recipes` | Title, description, `prep_minutes`, `cook_minutes`, **generated** `total_minutes`, servings, calories, difficulty, `price` (ETB; NULL or 0 = free), `rating_average` / `rating_count` (kept up to date by a trigger), author, category. |
| `recipe_images` | Photo URLs (Cloudinary), one featured per recipe. |
| `recipe_steps`, `recipe_ingredients` | The method and ingredients, each its own table, ordered by `position`. |
| `recipe_tags` | Dietary/style tags (`vegan`, `spicy`, ...) used by the filter pills. |
| `likes`, `bookmarks`, `comments`, `ratings` | What signed-in users do with recipes. |
| `purchases` | Recipe purchases (`pending` -> `success` / `failed`), written only by the Go service. |

The database enforces what the application also checks: unique lowercase emails, known roles
and statuses, price/time ranges, 1-5 star ratings, one rating and one like per user and
recipe, unique `tx_ref`, ordered unique step/ingredient positions.

## Who can do what

Two roles are defined: `anonymous` (not signed in) and `user` (signed in; every token the Go
service issues carries `x-hasura-default-role: user`). The admin secret bypasses all of this
and belongs to the Go service alone.

| Data | anonymous | user |
| --- | --- | --- |
| Recipes, photos, tags, categories, public profiles (`id`, `name`), likes, comments, ratings | read | read |
| **Steps and ingredients** | free recipes only | free recipes, **own** recipes, and recipes they have **bought** (`purchases.status = 'success'`) |
| Create / edit / delete a recipe | - | own only (the author is set from the token and cannot be chosen) |
| Steps, ingredients, tags | - | add / edit / delete on own recipes only |
| Photos | - | read only (the Go service creates and deletes them together with the Cloudinary file) |
| Likes, comments | - | add; delete / edit **own** only |
| Ratings | - | rate other people's recipes (not their own), once each; change or remove their own |
| Bookmarks | - | own only (private) |
| Purchases | - | read **own**; **no** writes (a client that could write `status = 'success'` would bypass payment) |
| `users.email`, `users.password`, `users.role`, `refresh_tokens`, `reset_requests` | never | never |

This is checked by `integration_test.go`, which signs in as different people (real JWTs from
the Go token manager) and tries to break each rule.

## Database logic: triggers, functions, computed fields

Rules that must hold whichever client writes the data live in Postgres itself (migrations 6
and 7), and Hasura exposes the results through GraphQL.

**Triggers**

| Trigger | What it guarantees |
| --- | --- |
| `ratings_refresh_recipe` | `recipes.rating_average` and `rating_count` always match the `ratings` table (insert, change or delete a rating). Clients cannot write those columns. |
| `recipe_images_single_featured` | A recipe with photos has exactly one cover: featuring one un-features the others, the first photo becomes the cover, and deleting the cover promotes the next photo. |
| `*_set_updated_at` | `updated_at` moves when a recipe, comment or rating really changes. A new rating does not count as editing the recipe. |

**Computed fields** (extra GraphQL fields on a row, backed by SQL functions)

| On | Field | Meaning |
| --- | --- | --- |
| `recipes` | `like_count`, `comment_count` | Public counts. |
| `recipes` | `featured_image_url` | The cover photo, so a card needs no extra query. |
| `recipes` | `is_liked_by_me`, `is_bookmarked_by_me`, `my_rating` | The caller's own state (false / null when signed out). |
| `recipes` | `is_unlocked` | Can the caller read the method and ingredients (free, own or bought)? Same rule as the permissions, so the UI can show a paywall from one field. |
| `users` | `recipe_count` | How many recipes a creator has published. |

**Query functions**

| Function | Use |
| --- | --- |
| `search_recipes(search)` | Best match first across title, description and ingredients, tolerant of small typos. Ingredients are only searched on recipes the caller may read in full, so searching cannot probe a premium recipe's hidden ingredients. |
| `related_recipes(for_recipe)` | "More like this": same category first, then most shared tags, then best rated. Add `limit`. |

```graphql
{ search_recipes(args: {search: "berbere"}, limit: 10) { id title like_count featured_image_url } }
```

A generated column also exists: `recipes.total_minutes` is always `prep_minutes + cook_minutes`.

## Coming next

Hasura **actions** (login, register and image upload calling the Go service) and Hasura
**event triggers** that call the existing Go email handlers (see below).

### Event triggers (the Go handlers already exist)

Configure both to `POST` to the API with the header `X-Webhook-Secret: <WEBHOOK_SECRET>`.

| Trigger | Table / event | URL | Payload the handler reads |
| --- | --- | --- | --- |
| user registered | `users` insert | `/api/v1/webhooks/hasura/user-registered` | `event.data.new.{email,name}` |
| purchase confirmed | `purchases` update of `status` | `/api/v1/webhooks/hasura/purchase-confirmed` | `event.data.new.{email,status,recipe_name,purchase_date}` |

A raw `purchases` row has no `email` or `recipe_name`, so the purchase trigger needs a
payload transform (or the handler must look them up) before it is turned on.

Also remember: the Chapa dashboard's webhook URL is `https://<host>/api/v1/webhooks/chapa`.
