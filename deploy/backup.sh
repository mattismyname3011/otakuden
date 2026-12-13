#!/usr/bin/env bash
# Back up the database and the uploaded images into backups/YYYY-MM-DD/.
#   sudo bash deploy/backup.sh
# Copy the backups folder to your own computer now and then:
#   scp -r root@YOUR_SERVER_IP:~/otakuden/backups ./otakuden-backups
set -euo pipefail
cd "$(dirname "$0")/.."
dir="backups/$(date +%F)"
mkdir -p "$dir"
docker compose exec -T db pg_dump -U otakuden otakuden | gzip > "$dir/database.sql.gz"
docker compose cp app:/app/uploads "$dir/uploads" >/dev/null
# Keep the last 14 backups.
ls -1d backups/*/ | head -n -14 | xargs -r rm -rf
echo "Saved to $dir ($(du -sh "$dir" | cut -f1))"
