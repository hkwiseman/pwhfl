#!/bin/sh
# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
#
# Creates the Postgres role and database Kratos uses, if they don't exist
# yet. Kratos gets its own role that owns only its own database, so a bug in
# Kratos can't read or change the app's tables. Safe to run on every start.
#
# Needs PGHOST, PGUSER, PGPASSWORD, PGDATABASE (an admin connection) and
# KRATOS_DB_PASSWORD.
set -eu

: "${KRATOS_DB_PASSWORD:?KRATOS_DB_PASSWORD must be set}"

# psql's :'var' quoting escapes the password safely as a SQL literal.
psql -v ON_ERROR_STOP=1 -v pw="$KRATOS_DB_PASSWORD" <<'SQL'
SELECT format('CREATE ROLE kratos LOGIN PASSWORD %L', :'pw')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'kratos')
\gexec
SELECT format('ALTER ROLE kratos LOGIN PASSWORD %L', :'pw')
\gexec
SELECT 'CREATE DATABASE kratos OWNER kratos'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'kratos')
\gexec
REVOKE ALL ON DATABASE kratos FROM PUBLIC;
-- Keep the kratos role out of the app's database too.
SELECT format('REVOKE CONNECT ON DATABASE %I FROM PUBLIC', current_database())
\gexec
SQL
echo "kratos role and database are ready"
