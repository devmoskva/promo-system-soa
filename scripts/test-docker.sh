#!/usr/bin/env bash
# scripts/test-docker.sh
#
# Runs the full Go test suite inside Docker against dockerized Postgres +
# Kafka, then tears everything down and exits with the tests' exit code.
#
# This script deliberately avoids `docker compose --exit-code-from`, because
# that flag auto-enables `--abort-on-container-exit` in Compose v2, which
# tears the whole stack down the moment ANY container exits — including
# expected, short-lived ones. Instead we follow the pattern used by most
# production CI pipelines:
#
#   1. Start infrastructure detached (postgres, kafka)
#   2. Wait for them to become healthy
#   3. Run the tests container as a one-off (compose run) in the foreground
#   4. Capture its exit code
#   5. Tear everything down
#   6. Exit with the captured code
#
# Requires bash and docker compose v2.

set -o errexit
set -o nounset
set -o pipefail

# Resolve the compose file relative to this script so `make` can invoke it
# from any working directory.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
COMPOSE_FILE="${PROJECT_DIR}/deployments/docker-compose.yml"
COMPOSE=(docker compose -f "${COMPOSE_FILE}" -p promo-system)

cleanup() {
  echo ""
  echo "==> Tearing down (this will also wipe the postgres volume)..."
  "${COMPOSE[@]}" --profile testing down -v --remove-orphans >/dev/null 2>&1 || true
}
# Always clean up, even on Ctrl-C.
trap cleanup EXIT

echo "==> Ensuring no stale project state..."
"${COMPOSE[@]}" --profile testing down -v --remove-orphans >/dev/null 2>&1 || true

echo "==> Building test image..."
"${COMPOSE[@]}" --profile testing build tests

echo "==> Starting Postgres and Kafka (detached)..."
"${COMPOSE[@]}" up -d postgres kafka

# Wait for both to report healthy. We give Postgres 60s (fast) and Kafka
# 120s (KRaft storage format + controller election take a while).
echo "==> Waiting for Postgres to become healthy..."
for i in $(seq 1 60); do
  status=$(docker inspect --format='{{.State.Health.Status}}' promo-postgres 2>/dev/null || echo "starting")
  if [ "${status}" = "healthy" ]; then
    echo "    postgres: healthy (${i}s)"
    break
  fi
  sleep 1
  if [ "${i}" -eq 60 ]; then
    echo "ERROR: postgres did not become healthy within 60s"
    docker logs promo-postgres | tail -30
    exit 1
  fi
done

echo "==> Waiting for Kafka to become healthy (may take up to 120s)..."
for i in $(seq 1 120); do
  status=$(docker inspect --format='{{.State.Health.Status}}' promo-kafka 2>/dev/null || echo "starting")
  if [ "${status}" = "healthy" ]; then
    echo "    kafka: healthy (${i}s)"
    break
  fi
  sleep 1
  if [ "${i}" -eq 120 ]; then
    echo "ERROR: kafka did not become healthy within 120s"
    docker logs promo-kafka | tail -30
    exit 1
  fi
done

echo ""
echo "==> Running Go tests..."
echo ""
# `compose run` starts the tests container as a one-off, pipes its output to
# this terminal, and returns with the command's exit code. Because we didn't
# use `up --exit-code-from`, compose does NOT auto-abort the stack on any
# other container exiting.
set +e
"${COMPOSE[@]}" run --rm --no-deps tests go test -v -timeout 180s ./...
TEST_EXIT=$?
set -e

echo ""
if [ "${TEST_EXIT}" -eq 0 ]; then
  echo "==> ✅ All tests passed"
else
  echo "==> ❌ Tests failed with exit code ${TEST_EXIT}"
fi

exit "${TEST_EXIT}"
