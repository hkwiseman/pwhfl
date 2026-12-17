#!/usr/bin/env bash
# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

# Restores databases from a folder made by backup.sh. This REPLACES the
# current contents of each database it restores.
#
#   deploy/restore.sh /var/backups/pwhfl/2026-12-13T1030Z          # every database in it
#   deploy/restore.sh /var/backups/pwhfl/2026-12-13T1030Z pwhfl    # just one
#
# Steps: check SHA256SUMS, ask you to type "restore" (skip with
# RESTORE_YES=1), stop the services that use the database, re-create
# roles that are missing (existing ones are left as they are), drop and
# re-create each database from its dump, then start the services again.
#
# Uses the same COMPOSE_PROJECT and COMPOSE_FILE settings as backup.sh.
set -euo pipefail

cd "$(dirname "$0")/.."

project="${COMPOSE_PROJECT:-pwhfl-prod}"
compose_file="${COMPOSE_FILE:-compose.prod.yaml}"
compose() { docker compose -p "$project" -f "$compose_file" "$@"; }

if [[ $# -lt 1 ]]; then
  echo "usage: deploy/restore.sh BACKUP_FOLDER [DATABASE...]" >&2
  exit 1
fi
src="$1"
shift

if [[ ! -f "$src/SHA256SUMS" ]]; then
  echo "$src has no SHA256SUMS; is it a folder made by backup.sh?" >&2
  exit 1
fi
if ! (cd "$src" && sha256sum --check --quiet SHA256SUMS); then
  echo "checksums don't match; the backup is damaged, nothing was changed" >&2
  exit 1
fi

if [[ $# -gt 0 ]]; then
  dbs=("$@")
else
  dbs=()
  for f in "$src"/*.dump; do
    dbs+=("$(basename "$f" .dump)")
  done
fi
for db in "${dbs[@]}"; do
  if ! [[ "$db" =~ ^[a-z_][a-z0-9_]*$ ]] || [[ ! -f "$src/$db.dump" ]]; then
    echo "no dump for database '$db' in $src" >&2
    exit 1
  fi
done

echo "This replaces these databases with the copies in $src:"
printf '  %s\n' "${dbs[@]}"
if [[ "${RESTORE_YES:-}" != 1 ]]; then
  read -r -p 'Type "restore" to go ahead: ' answer
  if [[ "$answer" != restore ]]; then
    echo "stopped; nothing was changed"
    exit 1
  fi
fi

# Every service except the database and the web server talks to Postgres.
mapfile -t users < <(compose config --services | grep -vx -e db -e web)
echo "stopping: ${users[*]}"
compose stop "${users[@]}"
# Start them again however this script ends, so a failed restore doesn't
# leave the site down without saying so.
trap 'echo "starting: ${users[*]}"; compose start "${users[@]}"' EXIT

# Roles: run globals.sql, but skip lines that would fail or change the role
# we connect as. "CREATE ROLE x" errors if x exists, so each one runs on its
# own and an "already exists" error is ignored.
grep -E '^(CREATE ROLE|ALTER ROLE)' "$src/globals.sql" | grep -v -E '^(CREATE|ALTER) ROLE pwhfl[ ;]' |
  while IFS= read -r stmt; do
    # </dev/null: exec would otherwise read the rest of the loop's input.
    compose exec -T db psql -U pwhfl -d postgres -qX -c "$stmt" </dev/null 2>&1 | grep -v 'already exists' || true
  done

for db in "${dbs[@]}"; do
  echo "restoring $db"
  # --clean --create drops the database and makes it again from the dump,
  # so tables that exist now but not in the backup don't linger.
  compose exec -T db psql -U pwhfl -d postgres -qX -v ON_ERROR_STOP=1 \
    -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '$db' AND pid <> pg_backend_pid()" >/dev/null
  compose exec -T db pg_restore -U pwhfl -d postgres --clean --if-exists --create --exit-on-error <"$src/$db.dump"
done
echo "restore ok"
