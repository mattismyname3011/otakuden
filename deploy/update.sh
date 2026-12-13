#!/usr/bin/env bash
# Update the live site after code changes. Your data is kept.
#   sudo bash deploy/update.sh
set -euo pipefail
cd "$(dirname "$0")/.."
if [ -d .git ]; then
  echo "Getting the latest code…"
  git pull --ff-only
fi
echo "Rebuilding and restarting…"
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
docker image prune -f >/dev/null   # remove old builds to save disk space
echo "Done. The site is updated."
