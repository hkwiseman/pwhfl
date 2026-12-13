#!/usr/bin/env bash
# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

# Backs up every database in the production Postgres (the app's, and any
# others such as the sign-in service's) into one dated folder:
#
#   $BACKUP_DIR/2026-12-13T1030Z/
#     globals.sql      roles and their settings (pg_dumpall --globals-only)
#     <db>.dump        one compressed pg_dump per database (custom format)
#     SHA256SUMS       checksums restore.sh verifies before touching anything
#
# Each dump is read back with pg_restore --list before the folder is kept,
# so a truncated or corrupt dump fails the backup instead of failing later
# at restore time. The folder appears only once it's complete. Folders
# older than BACKUP_KEEP_DAYS are deleted afterwards.
#
# Run from the repo folder on the server (the systemd timer does this):
#   deploy/backup.sh
#
# Settings (environment variables, all optional):
#   BACKUP_DIR        where backups go           (default /var/backups/pwhfl)
#   BACKUP_KEEP_DAYS  days of backups to keep    (default 14)
#   COMPOSE_PROJECT   Compose project name       (default pwhfl-prod)
#   COMPOSE_FILE      Compose file               (default compose.prod.yaml)
set -euo pipefail

cd "$(dirname "$0")/.."

backup_dir="${BACKUP_DIR:-/var/backups/pwhfl}"
keep_days="${BACKUP_KEEP_DAYS:-14}"
project="${COMPOSE_PROJECT:-pwhfl-prod}"
compose_file="${COMPOSE_FILE:-compose.prod.yaml}"

if ! [[ "$keep_days" =~ ^[1-9][0-9]*$ ]]; then
  echo "BACKUP_KEEP_DAYS must be a whole number of days, 1 or more" >&2
  exit 1
fi

# Backups hold every user's data: only the owner may read them.
umask 077
mkdir -p "$backup_dir"

psql_db() { docker compose -p "$project" -f "$compose_file" exec -T db "$@"; }

stamp="$(date -u +%Y-%m-%dT%H%MZ)"
final="$backup_dir/$stamp"
work="$backup_dir/.partial-$stamp"
if [[ -e "$final" ]]; then
  echo "$final already exists; wait a minute and run again" >&2
  exit 1
fi
rm -rf "$work"
mkdir "$work"
# Leave no half-written folder behind if anything below fails.
trap 'rm -rf "$work"' EXIT

psql_db pg_dumpall -U pwhfl --globals-only >"$work/globals.sql"

# Every database except Postgres's templates.
mapfile -t dbs < <(psql_db psql -U pwhfl -d postgres -AtX -c \
  "SELECT datname FROM pg_database WHERE NOT datistemplate AND datname <> 'postgres' ORDER BY datname")
if [[ ${#dbs[@]} -eq 0 ]]; then
  echo "found no databases to back up" >&2
  exit 1
fi

for db in "${dbs[@]}"; do
  if ! [[ "$db" =~ ^[a-z_][a-z0-9_]*$ ]]; then
    echo "unexpected database name '$db'; refusing to guess a file name" >&2
    exit 1
  fi
  psql_db pg_dump -U pwhfl -Fc -d "$db" >"$work/$db.dump"
  # pg_restore reads the whole table of contents; a cut-off file fails here.
  if ! psql_db pg_restore --list <"$work/$db.dump" >/dev/null; then
    echo "dump of $db did not read back; backup not kept" >&2
    exit 1
  fi
done

(cd "$work" && sha256sum -- * >SHA256SUMS)
mv "$work" "$final"
trap - EXIT

# Retention: delete dated folders older than keep_days. Only names that look
# like ours are considered, so nothing else in BACKUP_DIR is ever removed.
find "$backup_dir" -mindepth 1 -maxdepth 1 -type d \
  -name '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9][0-9][0-9]Z' \
  -mtime "+$((keep_days - 1))" -print -exec rm -rf {} +

size="$(du -sh "$final" | cut -f1)"
echo "backup ok: $final ($size; databases: ${dbs[*]})"
