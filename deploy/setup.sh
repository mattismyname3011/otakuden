#!/usr/bin/env bash
# My Otaku Den: one-time setup for a fresh Ubuntu/Debian VPS.
#
#   sudo bash deploy/setup.sh
#
# It installs Docker, adds swap on small servers, opens the firewall ports,
# writes your .env (random passwords and secrets), builds everything and
# starts the site with HTTPS. Safe to run again: it keeps an existing .env.
set -euo pipefail

cd "$(dirname "$0")/.."   # the project folder

bold() { printf '\n\033[1m%s\033[0m\n' "$*"; }
ok()   { printf '  \033[32m✓\033[0m %s\n' "$*"; }
warn() { printf '  \033[33m!\033[0m %s\n' "$*"; }
die()  { printf '\n\033[31mError:\033[0m %s\n' "$*" >&2; exit 1; }
rand() { head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'; }   # $1 bytes as hex

ask() { # ask "Question" "default" → answer
  local a
  read -r -p "  $1${2:+ [$2]}: " a
  printf '%s' "${a:-$2}"
}

compose() { docker compose -f docker-compose.yml -f docker-compose.prod.yml "$@"; }

# ---------------------------------------------------------------------------
install_docker() {
  bold "1/6  Docker"
  if ! command -v docker >/dev/null 2>&1; then
    echo "  Installing Docker (official install script)…"
    command -v curl >/dev/null 2>&1 || { apt-get update -qq && apt-get install -y -qq curl; }
    curl -fsSL https://get.docker.com | sh
  fi
  systemctl enable --now docker >/dev/null 2>&1 || true
  docker compose version >/dev/null 2>&1 || die "Docker Compose is missing. Install the docker-compose-plugin package."
  # docker-compose.prod.yml needs Compose 2.24.4 or newer (for !override).
  local v; v=$(docker compose version --short | sed 's/^v//')
  if [ "$(printf '%s\n2.24.4\n' "$v" | sort -V | head -1)" != "2.24.4" ]; then
    die "Docker Compose $v is too old (2.24.4+ needed). Update Docker: curl -fsSL https://get.docker.com | sh"
  fi
  ok "Docker $(docker version --format '{{.Server.Version}}'), Compose $v"
}

add_swap() {
  bold "2/6  Memory"
  local mem_mb swap_mb
  mem_mb=$(awk '/MemTotal/ {print int($2/1024)}' /proc/meminfo)
  swap_mb=$(awk '/SwapTotal/ {print int($2/1024)}' /proc/meminfo)
  if [ "$mem_mb" -lt 3000 ] && [ "$swap_mb" -lt 1000 ]; then
    echo "  ${mem_mb} MB RAM and no swap: adding 2 GB swap so the build doesn't run out of memory…"
    fallocate -l 2G /swapfile 2>/dev/null || dd if=/dev/zero of=/swapfile bs=1M count=2048 status=none
    chmod 600 /swapfile && mkswap /swapfile >/dev/null && swapon /swapfile
    grep -q '^/swapfile ' /etc/fstab || echo '/swapfile none swap sw 0 0' >> /etc/fstab
    ok "2 GB swap added"
  else
    ok "${mem_mb} MB RAM, ${swap_mb} MB swap"
  fi
}

open_firewall() {
  bold "3/6  Firewall"
  if command -v ufw >/dev/null 2>&1 && ufw status | grep -q "Status: active"; then
    ufw allow OpenSSH >/dev/null; ufw allow 80/tcp >/dev/null; ufw allow 443/tcp >/dev/null
    ok "ufw: SSH, 80 and 443 allowed"
  else
    ok "No active ufw firewall. If your provider has a firewall in its control panel, allow ports 22, 80 and 443 there."
  fi
}

write_env() {
  bold "4/6  Settings (.env)"
  if [ -f .env ]; then
    ok ".env already exists, keeping it (delete it to start over)"
    return
  fi
  echo "  A few questions. Press Enter to accept the [default]."
  local domain www email pass tz gen_pass=""
  domain=$(ask "Your domain, without https:// (e.g. myotakuden.com)" "")
  domain=${domain,,}; domain=${domain#http://}; domain=${domain#https://}; domain=${domain%%/*}; domain=${domain#www.}
  [ -n "$domain" ] || die "A domain is needed."
  www=$(ask "Also use www.$domain? (y/n)" "y")
  email=$(ask "Admin login email" "")
  [[ "$email" == *@*.* ]] || die "That email doesn't look right."
  pass=$(ask "Admin password (Enter = generate one)" "")
  if [ -z "$pass" ]; then pass=$(rand 12); gen_pass=1; fi
  [[ "$pass" != *"'"* ]] || die "The password can't contain a ' character."
  [ "${#pass}" -ge 10 ] || die "Use at least 10 characters for the password."
  tz=$(ask "Timezone" "Asia/Jakarta")

  local address="$domain"
  [[ "$www" =~ ^[Yy] ]] && address="$domain, www.$domain"

  umask 077
  cat > .env <<EOF
# Created by deploy/setup.sh on $(date +%F). Keep this file secret.
POSTGRES_PASSWORD=$(rand 16)
SECRET_KEY=$(rand 32)

ADMIN_EMAIL=$email
ADMIN_PASSWORD='$pass'

TIMEZONE=$tz

SITE_ADDRESS="$address"
SITE_URL=https://$domain
EOF
  ok ".env written (only root can read it)"
  if [ -n "$gen_pass" ]; then
    printf '\n  \033[1mYour admin password: %s\033[0m\n  Save it now in your password manager.\n' "$pass"
  fi
}

check_dns() {
  bold "5/6  Domain"
  local domain ip dns
  domain=$(grep '^SITE_URL=' .env | sed 's#.*https\?://##; s#/.*##')
  ip=$(curl -fsS --max-time 5 https://api.ipify.org 2>/dev/null || true)
  dns=$(getent ahostsv4 "$domain" | awk 'NR==1 {print $1}' || true)
  if [ -z "$dns" ]; then
    warn "$domain doesn't point anywhere yet. Add an A record for it with the IP ${ip:-of this server}."
    warn "The site starts anyway; HTTPS works a few minutes after the DNS is correct."
  elif [ -n "$ip" ] && [ "$dns" != "$ip" ]; then
    warn "$domain points to $dns, but this server is $ip. Fix the A record, or HTTPS won't work."
  else
    ok "$domain points to this server ($dns)"
  fi
}

start_site() {
  bold "6/6  Build and start (the first build takes 3–10 minutes)"
  compose up -d --build
  local url; url=$(grep '^SITE_URL=' .env | cut -d= -f2)
  echo "  Waiting for $url …"
  for _ in $(seq 1 60); do
    if curl -fsS --max-time 5 "$url/healthz" >/dev/null 2>&1; then
      bold "Done! Your site is live:"
      echo "  Site:  $url"
      echo "  Admin: $url/admin"
      echo
      echo "  Later: update with 'sudo bash deploy/update.sh', back up with 'sudo bash deploy/backup.sh'."
      return
    fi
    sleep 5
  done
  warn "The site is running, but $url doesn't answer over HTTPS yet."
  warn "Usually the DNS isn't pointing here yet. Check with: docker compose logs caddy"
}

# ---------------------------------------------------------------------------
[ "$(id -u)" -eq 0 ] || die "Run it as root: sudo bash deploy/setup.sh"
[ -f docker-compose.prod.yml ] || die "Run this from inside the project folder."
install_docker
add_swap
open_firewall
write_env
check_dns
start_site
