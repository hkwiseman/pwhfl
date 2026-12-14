#!/usr/bin/env bash
# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

# Deploys a commit of main to this server. Run on the server, as the deploy
# user, from the repo folder:
#
#   deploy/deploy.sh                # the latest main
#   deploy/deploy.sh 1a2b3c4        # a specific commit (must be on main)
#
# Steps:
#   1. fetch from GitHub and check the commit is on origin/main
#   2. back up the databases (deploy/backup.sh), unless nothing is running yet
#   3. check out the commit, build the images, restart what changed
#   4. wait until the API answers through Caddy over HTTPS
#   5. if it doesn't, go back to the commit that was running before
#
# Rolling back restores the code, not the data. Migrations only add to the
# schema, so the previous code normally runs fine on it; if it doesn't, the
# backup from step 2 is the way back (see deploy/restore.sh).
#
# Settings (environment variables, all optional):
#   COMPOSE_PROJECT   Compose project name    (default pwhfl-prod)
#   HEALTH_TIMEOUT    seconds to wait         (default 180)
set -euo pipefail

# Checking out another commit can rewrite this very file while bash is still
# reading it, so run from a copy outside the repo.
if [[ "${PWHFL_DEPLOY_COPY:-}" != 1 ]]; then
  copy="$(mktemp)"
  cp "$0" "$copy"
  PWHFL_DEPLOY_COPY=1 PWHFL_REPO="$(cd "$(dirname "$0")/.." && pwd)" exec bash "$copy" "$@"
fi
trap 'rm -f "$0"' EXIT
cd "$PWHFL_REPO"

project="${COMPOSE_PROJECT:-pwhfl-prod}"
timeout="${HEALTH_TIMEOUT:-180}"
# Compose lets exported shell variables override .env. A stale exported
# POSTGRES_PASSWORD would give the API a password the database doesn't
# have, so the server's .env is the only source of these settings.
compose() {
  env -u SITE_ADDRESS -u ACME_EMAIL -u POSTGRES_PASSWORD -u PWHL_FEED_KEY \
    docker compose -p "$project" -f compose.prod.yaml "$@"
}
log() { echo "[deploy $(date -u +%H:%M:%S)] $*"; }

# Refuse to run with local edits: the server should run exactly what's on
# GitHub. (.env is ignored by git, so it doesn't count.)
if [[ -n "$(git status --porcelain --untracked-files=no)" ]]; then
  echo "the repo folder has local changes; commit them on a branch or run 'git restore .'" >&2
  git status --short >&2
  exit 1
fi
if [[ ! -f .env ]]; then
  echo "no .env here; copy .env.prod.example to .env and fill it in" >&2
  exit 1
fi
site="$(sed -n 's/^SITE_ADDRESS=//p' .env | tail -n 1)"
if [[ -z "$site" ]]; then
  echo "SITE_ADDRESS is empty in .env" >&2
  exit 1
fi

git fetch --quiet origin main
target="$(git rev-parse --verify "${1:-origin/main}^{commit}")"
if ! git merge-base --is-ancestor "$target" origin/main; then
  echo "$target is not on origin/main; only merged code is deployed" >&2
  exit 1
fi
previous="$(git rev-parse HEAD)"
log "deploying $(git log -1 --format='%h %s' "$target")"

# Back up first, if the database is running (it isn't on the first deploy).
if [[ -n "$(compose ps --status running --quiet db 2>/dev/null)" ]]; then
  log "backing up"
  deploy/backup.sh
fi

# Checks the API through Caddy, the way a visitor reaches it.
healthy() {
  local ca=()
  if [[ "$site" == localhost ]]; then
    # Testing on a laptop: trust Caddy's own local certificate.
    compose cp web:/data/caddy/pki/authorities/local/root.crt .deploy-test-ca.crt >/dev/null 2>&1 || return 1
    ca=(--cacert .deploy-test-ca.crt)
  fi
  curl -fsS --max-time 5 "${ca[@]}" "https://$site/api/health" 2>/dev/null | grep -q '"database":"ok"'
}

wait_healthy() {
  local deadline=$((SECONDS + timeout))
  until healthy; do
    if ((SECONDS >= deadline)); then return 1; fi
    sleep 3
  done
}

start() {
  git checkout --quiet --detach "$1"
  log "building $(git rev-parse --short HEAD)"
  compose build --pull
  log "starting"
  compose up -d --remove-orphans
}

start "$target"
if wait_healthy; then
  rm -f .deploy-test-ca.crt
  echo "$(date -u +%FT%TZ) $target" >>.deploy-history
  # Remove image layers no container uses any more, so old builds don't fill
  # the disk. Named volumes (the database, certificates) are never touched.
  docker image prune -f >/dev/null
  log "ok: $site is running $(git rev-parse --short HEAD)"
  exit 0
fi

log "not healthy after ${timeout}s. Recent logs:"
compose logs --tail 40 api web
if [[ "$previous" == "$target" ]]; then
  log "nothing to roll back to (this was already the running commit)"
  exit 1
fi
log "rolling back to $(git rev-parse --short "$previous")"
start "$previous"
if wait_healthy; then
  log "rolled back; $site is running $(git rev-parse --short HEAD) again"
else
  log "rollback is not healthy either; check 'docker compose -p $project -f compose.prod.yaml logs'"
fi
rm -f .deploy-test-ca.crt
exit 1
