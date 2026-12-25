#!/usr/bin/env bash
# Starts a throwaway Postgres + Hasura from this repo's migrations and metadata, runs the
# backend integration tests against them, and removes everything afterwards.
#
# The tests run INSIDE a container on the same Docker network as Hasura. That matters for the
# actions and event triggers: Hasura calls back into Go handlers that the test serves, and on
# a shared network it reaches them by name, so nothing is published on the host and no host
# firewall or Docker-Desktop networking quirk can get in the way. Go modules and the build
# cache come from the host (the container has no network access to the module proxy).
#
#   make test-integration                        # or: ./hasura/test-integration.sh
#   KEEP_STACK=1 ./hasura/test-integration.sh    # leave the containers up for inspection
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

PROJECT=fr-integration
TESTS=it-tests            # the test container's name, which is how Hasura finds it
PORT=18787                # where the tests serve the Go handlers
ENV_FILE="$(mktemp)"
ADMIN=integration-admin-secret-0123456789
JWT=integration-jwt-secret-0123456789-0123456789
HOOK=integration-webhook-secret-0123456789-0123456789
GO_IMAGE=golang:1.25-alpine

cat > "$ENV_FILE" <<ENV
POSTGRES_USER=postgres
POSTGRES_PASSWORD=integration
POSTGRES_DB=recipes
HASURA_GRAPHQL_DATABASE_URL=postgres://postgres:integration@postgres:5432/recipes
HASURA_GRAPHQL_ADMIN_SECRET=$ADMIN
HASURA_GRAPHQL_JWT_SECRET={"type":"HS256","key":"$JWT","issuer":"hasura-auth"}
HASURA_GRAPHQL_UNAUTHORIZED_ROLE=anonymous
HASURA_GRAPHQL_ENABLE_CONSOLE=false
ACTIONS_BASE_URL=http://$TESTS:$PORT
WEBHOOK_SECRET=$HOOK
ENV

compose() { docker compose -f "$ROOT/docker-compose.yml" -p "$PROJECT" --env-file "$ENV_FILE" "$@"; }
cleanup() {
  docker rm -f "$TESTS" >/dev/null 2>&1 || true
  compose down -v >/dev/null 2>&1 || true
  rm -f "$ENV_FILE"
}
if [ -z "${KEEP_STACK:-}" ]; then trap cleanup EXIT; fi

compose up -d --wait postgres hasura

GOMODCACHE="$(go env GOMODCACHE)"
BUILD_CACHE="${XDG_CACHE_HOME:-$HOME/.cache}/fr-integration-gobuild"
mkdir -p "$BUILD_CACHE"

docker run --rm --name "$TESTS" --network "${PROJECT}_default" \
  --user "$(id -u):$(id -g)" \
  -e HOME=/tmp -e GOCACHE=/gocache -e GOPROXY=off -e GOTOOLCHAIN=local -e CGO_ENABLED=0 \
  -e HASURA_TEST_ENDPOINT=http://hasura:8080/v1/graphql \
  -e HASURA_TEST_ADMIN_SECRET="$ADMIN" \
  -e HASURA_TEST_JWT_SECRET="$JWT" \
  -e HASURA_TEST_WEBHOOK_SECRET="$HOOK" \
  -e HASURA_TEST_ACTIONS_PORT="$PORT" \
  -e HASURA_TEST_ACTIONS_BIND=0.0.0.0 \
  -e HASURA_TEST_ACTIONS_BASE="http://$TESTS:$PORT" \
  -v "$ROOT":/src:ro \
  -v "$GOMODCACHE":/go/pkg/mod \
  -v "$BUILD_CACHE":/gocache \
  -w /src/backend \
  "$GO_IMAGE" sh -c '
    set -e
    # 1. schema, permissions, triggers, functions (talks to Hasura only)
    go test -tags integration -count=1 -v -run "Adapter|Permissions|Triggers|Functions|ComputedFields" ./internal/infrastructure/hasura/
    # 2. actions, events and scheduled triggers: Hasura calling the real Go handlers
    go test -tags integration -count=1 -v ./internal/app/
  '
