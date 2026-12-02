# Hasura / Postgres expectations

The Go API talks to Hasura using GraphQL and **assumes the schema below**. It is
inferred from the code, not exported from a running instance, so check it against your
real metadata. Filters and inserts are sent as `*_bool_exp` / `*_insert_input` variables,
so Hasura coerces values to your actual column types (uuid vs text vs int doesn't matter).
Table and column *names* do.

> **TODO:** run `hasura metadata export` and `hasura migrate create --from-server`, and
> commit the result so the schema is reproducible. Until then this file is the contract.

## Tables and columns used

| Table | Columns the API reads / writes |
| --- | --- |
| `users` | `id`, `name`, `email`, `password` (bcrypt hash), `role` |
| `refresh_tokens` | `user_id`, `token` (SHA-256 hex), `expires_at`; object relationship `user` is **not** required |
| `reset_requests` | `user_id`, `token` (SHA-256 hex), `expiration_time` |
| `recipes` | `id`, `user_id` (owner), `title`, `description` (read by `GetRecipe`), `price` (numeric, nullable; null/0 = free) |
| `recipe_images` | `id`, `recipe_id`, `image_url`, `is_featured`; object relationship **`recipe`** → `recipes` |
| `purchases` | `id`, `user_id`, `recipe_id`, `amount`, `status` (`pending` \| `success` \| `failed`), `tx_ref`, `created_at` |

Relationships: `recipes.recipe_images` (array) is used when inserting a recipe with its
images in one mutation; `recipe_images.recipe` (object) is used for ownership checks.

## Constraints to add

The application checks these in code, but the checks race under concurrency:

* `UNIQUE (users.email)` — registration does check-then-insert.
* `UNIQUE (purchases.tx_ref)`.
* `UNIQUE (refresh_tokens.token)` and `UNIQUE (reset_requests.token)`.
* Indexes on `refresh_tokens (user_id)`, `purchases (user_id, recipe_id, status)`.
* Expired `refresh_tokens` / `reset_requests` rows are only pruned for a user at login;
  add a scheduled cleanup (Hasura cron trigger or pg_cron).

## JWT integration

Set `HASURA_GRAPHQL_JWT_SECRET` to

```json
{"type": "HS256", "key": "<same value as JWT_SECRET>", "issuer": "hasura-auth"}
```

Access tokens carry `https://hasura.io/jwt/claims` with `x-hasura-user-id`,
`x-hasura-role` and `x-hasura-allowed-roles`. Access tokens expire after 15 minutes.

## Event triggers

Configure both to `POST` to the API with the header `X-Webhook-Secret: <WEBHOOK_SECRET>`.

| Trigger | Table / event | URL | Payload the handler reads |
| --- | --- | --- | --- |
| user registered | `users` insert | `/api/v1/webhooks/hasura/user-registered` | `event.data.new.{email,name}` |
| purchase confirmed | `purchases` **update of `status`** | `/api/v1/webhooks/hasura/purchase-confirmed` | `event.data.new.{email,status,recipe_name,purchase_date}` |

Notes for the purchase trigger:

* Fire it on *update* of `status`, not on insert — purchases are inserted as `pending`.
  The handler also ignores any row whose `status` is not `success`.
* A raw `purchases` row has no `email` or `recipe_name`. Add a Hasura payload transform or
  change the handler to look them up before relying on this trigger.

## Permissions you must configure (the API does not enforce these)

* **Premium content:** the `user` role must only see a premium recipe's body (steps,
  ingredients, …) if a `purchases` row with `status = 'success'` exists for them, or they
  own the recipe. The API records purchases; it never gates reads.
* `users.password`, `refresh_tokens`, `reset_requests` must not be selectable by any
  non-admin role. Only the API (admin secret) touches them.
* `purchases` must not be insertable or updatable by clients — a client able to write
  `status = 'success'` bypasses payment entirely.
* Recipes / images: owner-only update and delete for the `user` role if clients can
  mutate them directly.
* Disable the Hasura console and introspection outside development.

## Other places that must use the v1 URLs

* **Chapa dashboard:** webhook URL `https://<host>/api/v1/webhooks/chapa` (and, if used,
  `CHAPA_CALLBACK_URL` in `.env`).
* **Clients:** every route is under `/api/v1` (see the README table); the old unversioned
  paths no longer exist.
