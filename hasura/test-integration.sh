#!/usr/bin/env bash
# Starts a throwaway Postgres + Hasura from this repo's migrations and metadata, runs the
# backend integration tests against them, and removes everything afterwards.
set -euo pipefail
cd "$(dirname "$0")/.."

PROJECT=fr-integration
ENV_FILE="$(mktemp)"
ADMIN=integration-admin-secret-0123456789
JWT=integration-jwt-secret-0123456789-0123456789

cat > "$ENV_FILE" <<ENV
POSTGRES_USER=postgres
POSTGRES_PASSWORD=integration
POSTGRES_DB=recipes
HASURA_GRAPHQL_DATABASE_URL=postgres://postgres:integration@postgres:5432/recipes
HASURA_GRAPHQL_ADMIN_SECRET=$ADMIN
HASURA_GRAPHQL_JWT_SECRET={"type":"HS256","key":"$JWT","issuer":"hasura-auth"}
HASURA_GRAPHQL_UNAUTHORIZED_ROLE=anonymous
HASURA_GRAPHQL_ENABLE_CONSOLE=false
ENV

cleanup() {
  docker compose -p "$PROJECT" --env-file "$ENV_FILE" down -v >/dev/null 2>&1 || true
  rm -f "$ENV_FILE"
}
trap cleanup EXIT

docker compose -p "$PROJECT" --env-file "$ENV_FILE" up -d --wait postgres hasura

cd backend
HASURA_TEST_ENDPOINT=http://localhost:8080/v1/graphql \
HASURA_TEST_ADMIN_SECRET="$ADMIN" \
HASURA_TEST_JWT_SECRET="$JWT" \
  go test -tags integration -count=1 -v -run 'Adapter|Permissions|Triggers|Functions|ComputedFields' ./internal/infrastructure/hasura/
