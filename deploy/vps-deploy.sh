#!/usr/bin/env bash
set -euo pipefail

APP_DIR="${OTAKUDEN_APP_DIR:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}"
ENV_FILE="${OTAKUDEN_ENV_FILE:-/etc/otakuden/production.env}"
COMPOSE_FILE="$APP_DIR/docker-compose.vps.yml"

cd "$APP_DIR"

if [ ! -r "$ENV_FILE" ]; then
  echo "ERROR: Cannot read environment file: $ENV_FILE" >&2
  exit 1
fi

for cmd in docker curl; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "ERROR: Required command not found in PATH: $cmd" >&2
    exit 1
  fi
done

echo "==> [1/3] Building Docker images (app & web)"
docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" build

echo "==> [2/3] Starting / updating containers"
docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" up -d --remove-orphans

echo "==> [3/3] Verifying service health"
API_URL="http://127.0.0.1:8080/healthz"
WEB_URL="http://127.0.0.1:3002/"

api_ok=0
for _ in $(seq 1 30); do
  if curl -fsS "$API_URL" >/dev/null 2>&1; then
    api_ok=1
    break
  fi
  sleep 1
done
if [ "$api_ok" -ne 1 ]; then
  echo "ERROR: Go API health check failed ($API_URL)" >&2
  docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" logs --tail=40 app || true
  exit 1
fi

web_ok=0
for _ in $(seq 1 30); do
  code=$(curl -s -o /dev/null -w "%{http_code}" "$WEB_URL" || true)
  if [ "${code:-0}" -ge 200 ] && [ "${code:-0}" -lt 400 ]; then
    web_ok=1
    break
  fi
  sleep 1
done
if [ "$web_ok" -ne 1 ]; then
  echo "ERROR: Next.js web health check failed ($WEB_URL)" >&2
  docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" logs --tail=40 web || true
  exit 1
fi

echo "==> Pruning dangling Docker images"
docker image prune -f >/dev/null || true

echo "==> Deploy succeeded! Containers are healthy:"
docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" ps
