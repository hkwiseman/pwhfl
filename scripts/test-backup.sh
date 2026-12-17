#!/usr/bin/env bash
# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

# Proves deploy/backup.sh and deploy/restore.sh round-trip the data exactly.
#
# Starts the production stack under a throwaway project, adds test data to
# the app database and to a second database with its own role (standing in
# for the sign-in service), and records a fingerprint of every table: its
# row count and an MD5 of all its rows in order. Then it backs up, deletes
# the Docker volume (as if the disk were lost), starts a fresh empty
# database, restores, and checks every fingerprint matches. It also checks
# that a damaged backup is refused before anything is changed.
#
#   scripts/test-backup.sh            # build the images, then test
#   SMOKE_BUILD=0 scripts/test-backup.sh   # reuse pwhfl-backuptest-* images
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

export COMPOSE_PROJECT=pwhfl-backuptest
export COMPOSE_FILE=compose.prod.yaml
env_file="$(mktemp)"
export COMPOSE_ENV_FILES="$env_file"
BACKUP_DIR="$(mktemp -d)"
export BACKUP_DIR
cat >"$env_file" <<ENV
SITE_ADDRESS=localhost
ACME_EMAIL=backup-test@example.com
POSTGRES_PASSWORD=$(openssl rand -hex 16)
ENV

# Compose prefers shell variables over env files, so drop any exported
# production settings; backup.sh and restore.sh run with this environment.
unset SITE_ADDRESS ACME_EMAIL POSTGRES_PASSWORD PWHL_FEED_KEY

compose() { docker compose -p "$COMPOSE_PROJECT" -f "$COMPOSE_FILE" "$@"; }
sql() { compose exec -T db psql -U pwhfl -AtX -v ON_ERROR_STOP=1 "$@"; }

# Don't share the project with another run, or with one that didn't clean up.
if [[ -n "$(compose ps -a -q)" ]]; then
  echo "project $COMPOSE_PROJECT already has containers (another run, or a leftover)." >&2
  echo "If no other run is going, remove them with (the values are placeholders, teardown doesn't use them):" >&2
  echo "  SITE_ADDRESS=x ACME_EMAIL=x POSTGRES_PASSWORD=x docker compose -p $COMPOSE_PROJECT -f $COMPOSE_FILE down -v" >&2
  rm -rf "$env_file" "$BACKUP_DIR"
  exit 1
fi

cleanup() {
  if ! compose down -v --remove-orphans >/dev/null 2>&1; then
    echo "warning: could not remove the $COMPOSE_PROJECT containers and volumes" >&2
  fi
  rm -rf "$env_file" "$BACKUP_DIR"
}
trap cleanup EXIT

wait_for_api() {
  for _ in $(seq 1 60); do
    if compose exec -T db psql -U pwhfl -d pwhfl -AtX -c "SELECT 1 FROM goose_db_version LIMIT 1" >/dev/null 2>&1; then return 0; fi
    sleep 1
  done
  echo "API never applied its migrations" >&2
  compose logs --tail 30
  exit 1
}

# Every table in a database, with "rows md5" for each, sorted by name.
fingerprint() {
  sql -d "$1" <<'SQL'
DO $$
DECLARE t record; n bigint; h text;
BEGIN
  CREATE TEMP TABLE fp (name text, rows bigint, hash text);
  FOR t IN SELECT schemaname, tablename FROM pg_tables
           WHERE schemaname NOT IN ('pg_catalog', 'information_schema') AND schemaname NOT LIKE 'pg_temp%' LOOP
    EXECUTE format('SELECT count(*), md5(coalesce(string_agg(x::text, E''\n'' ORDER BY x::text), '''')) FROM %I.%I x',
                   t.schemaname, t.tablename) INTO n, h;
    INSERT INTO fp VALUES (t.schemaname || '.' || t.tablename, n, h);
  END LOOP;
END $$;
SELECT name || ' ' || rows || ' ' || hash FROM fp ORDER BY name;
SQL
}

if [[ "${SMOKE_BUILD:-1}" == 1 ]]; then
  compose build
fi
compose up -d --no-build --quiet-pull 2>/dev/null
wait_for_api

# Test data: real migrated tables plus some awkward values (quotes,
# newlines, unicode, NULLs) in a table of its own, and a second database
# owned by another role.
sql -d pwhfl -q <<'SQL'
CREATE TABLE backup_probe (id int PRIMARY KEY, note text, at timestamptz, score numeric(6,2));
INSERT INTO backup_probe
SELECT i, CASE i % 4 WHEN 0 THEN NULL WHEN 1 THEN 'O''Neill' WHEN 2 THEN E'line\nbreak' ELSE 'Désirée ✓' END,
       '2026-01-01T00:00:00Z'::timestamptz + i * interval '37 minutes', i * 1.25
FROM generate_series(1, 5000) i;
SQL
sql -d postgres -q -c "CREATE ROLE kratos LOGIN PASSWORD 'test-only'" -c "CREATE DATABASE kratos OWNER kratos"
sql -d kratos -q -c "SET ROLE kratos" -c "CREATE TABLE identities (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), email text)" \
  -c "INSERT INTO identities (email) SELECT 'user' || i || '@example.com' FROM generate_series(1, 300) i"

before_app="$(fingerprint pwhfl)"
before_auth="$(fingerprint kratos)"
echo "fingerprinted $(wc -l <<<"$before_app") app tables and $(wc -l <<<"$before_auth") auth tables"

deploy/backup.sh
backup="$(find "$BACKUP_DIR" -mindepth 1 -maxdepth 1 -type d -name '20*' | head -n 1)"
ls -l "$backup"

failed=0
pass() { echo "ok   $1"; }
fail() { echo "FAIL $1"; failed=1; }

# A damaged backup is refused before anything changes.
damaged="$(mktemp -d)"
cp -a "$backup/." "$damaged/"
printf 'x' >>"$damaged/pwhfl.dump"
if RESTORE_YES=1 deploy/restore.sh "$damaged" >/dev/null 2>&1; then fail "damaged backup was restored"; else pass "damaged backup refused"; fi
rm -rf "$damaged"

# Lose the disk: remove the database volume and start an empty Postgres.
compose down -v >/dev/null 2>&1
compose up -d --no-build db 2>/dev/null
for _ in $(seq 1 60); do
  if sql -d postgres -c "SELECT 1" >/dev/null 2>&1; then break; fi
  sleep 1
done
compose up -d --no-build 2>/dev/null
wait_for_api

RESTORE_YES=1 deploy/restore.sh "$backup"
wait_for_api

after_app="$(fingerprint pwhfl)"
after_auth="$(fingerprint kratos)"
if [[ "$before_app" == "$after_app" ]]; then pass "app database identical after restore"; else fail "app database differs"; diff <(echo "$before_app") <(echo "$after_app") || true; fi
if [[ "$before_auth" == "$after_auth" ]]; then pass "second database identical after restore"; else fail "second database differs"; fi
owner="$(sql -d postgres -c "SELECT pg_get_userbyid(datdba) FROM pg_database WHERE datname = 'kratos'")"
if [[ "$owner" == kratos ]]; then pass "second database still owned by its own role"; else fail "kratos database owner is '$owner'"; fi
if compose exec -T db sh -c "PGPASSWORD=test-only psql -h localhost -U kratos -d kratos -AtX -c 'SELECT count(*) FROM identities'" | grep -qx 300; then
  pass "restored role can still log in with its password"
else
  fail "restored role can't log in"
fi
health="$(compose exec -T web wget -qO- http://api:8080/api/health || true)"
if [[ "$health" == *'"database":"ok"'* ]]; then pass "API healthy after restore"; else fail "API health after restore: $health"; fi

# Retention removes old dated folders and nothing else.
mkdir "$BACKUP_DIR/2020-01-01T0000Z" "$BACKUP_DIR/keep-me"
touch -d '30 days ago' "$BACKUP_DIR/2020-01-01T0000Z" "$BACKUP_DIR/keep-me"
sleep 61 # backup.sh refuses two backups in the same minute
deploy/backup.sh >/dev/null
if [[ ! -e "$BACKUP_DIR/2020-01-01T0000Z" && -d "$BACKUP_DIR/keep-me" && -d "$backup" ]]; then
  pass "retention deletes only old backup folders"
else
  fail "retention"
fi

if [[ "$failed" != 0 ]]; then exit 1; fi
echo "All backup and restore checks passed."
