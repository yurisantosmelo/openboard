#!/usr/bin/env bash
set -euo pipefail

CONTAINER_NAME="openboard-migrations-check-pg"
IMAGE_NAME="openboard-migrations:test"
CHANGELOG_FILE="migrations/changelog/db.changelog-master.yaml"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DATABASE_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

cleanup() {
  docker rm -f "${CONTAINER_NAME}" >/dev/null 2>&1 || true
}

run_liquibase() {
  local action="$1"
  docker run --rm \
    --network "container:${CONTAINER_NAME}" \
    "${IMAGE_NAME}" \
    "--changelog-file=${CHANGELOG_FILE}" \
    --url=jdbc:postgresql://localhost:5432/openboard \
    --username=openboard \
    --password=openboard \
    "${action}"
}

wait_for_postgres() {
  for _ in $(seq 1 30); do
    if docker exec "${CONTAINER_NAME}" pg_isready -U openboard -d openboard >/dev/null 2>&1; then
      return 0
    fi
    sleep 1
  done
  echo "PostgreSQL container did not become ready within 30 seconds." >&2
  return 1
}

docker build -t "${IMAGE_NAME}" "${DATABASE_DIR}"
cleanup
trap cleanup EXIT

docker run -d --rm \
  --name "${CONTAINER_NAME}" \
  -e POSTGRES_DB=openboard \
  -e POSTGRES_USER=openboard \
  -e POSTGRES_PASSWORD=openboard \
  postgres:18-alpine

wait_for_postgres
run_liquibase validate
run_liquibase update-testing-rollback
