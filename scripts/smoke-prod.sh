#!/usr/bin/env bash
# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

# Starts the production stack (compose.prod.yaml) on this machine with
# SITE_ADDRESS=localhost and checks it the way a browser would see it:
# HTTPS with a valid certificate, the HTTP redirect, security headers,
# caching, the API through Caddy, and that only Caddy's ports are open.
#
# It uses its own Compose project (pwhfl-smoke) with throwaway volumes and
# removes everything when done, so it never touches a real stack. It needs
# ports 80 and 443 free.
#
#   scripts/smoke-prod.sh            # build the images, then test
#   SMOKE_BUILD=0 scripts/smoke-prod.sh   # reuse pwhfl-smoke-* images
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

project=pwhfl-smoke
env_file="$(mktemp)"
ca="$(mktemp)"
cat >"$env_file" <<ENV
SITE_ADDRESS=localhost
ACME_EMAIL=smoke-test@example.com
POSTGRES_PASSWORD=$(openssl rand -hex 16)
ENV

# env -u: Compose prefers shell variables over --env-file, so make sure
# settings exported in this shell (say, a real SITE_ADDRESS) can't leak in.
compose() {
  env -u SITE_ADDRESS -u ACME_EMAIL -u POSTGRES_PASSWORD -u PWHL_FEED_KEY \
    docker compose -p "$project" -f compose.prod.yaml --env-file "$env_file" "$@"
}

# Don't share the project with another run, or with one that didn't clean up.
if [[ -n "$(compose ps -a -q)" ]]; then
  echo "project $project already has containers (another run, or a leftover)." >&2
  echo "If no other run is going, remove them with (the values are placeholders, teardown doesn't use them):" >&2
  echo "  SITE_ADDRESS=x ACME_EMAIL=x POSTGRES_PASSWORD=x docker compose -p $project -f compose.prod.yaml down -v" >&2
  rm -f "$env_file" "$ca"
  exit 1
fi

cleanup() {
  if ! compose down -v --remove-orphans >/dev/null 2>&1; then
    echo "warning: could not remove the $project containers and volumes" >&2
  fi
  rm -f "$env_file" "$ca"
}
trap cleanup EXIT

failed=0
pass() { echo "ok   $1"; }
fail() { echo "FAIL $1"; failed=1; }

if [[ "${SMOKE_BUILD:-1}" == 1 ]]; then
  compose build
fi
compose up -d --no-build --quiet-pull 2>/dev/null

# Wait for the API to answer through Caddy. Caddy makes its local
# certificate on first start, so the first few tries can fail.
for _ in $(seq 1 60); do
  if curl -ksf -o /dev/null https://localhost/api/health; then break; fi
  sleep 1
done

# Trust Caddy's local root certificate, so the checks below verify the
# certificate chain like a browser would instead of skipping it with -k.
compose cp web:/data/caddy/pki/authorities/local/root.crt "$ca" >/dev/null
get() { curl -sS --cacert "$ca" "$@"; }

# 1. The API and database are up, reached through Caddy over HTTPS.
health="$(get https://localhost/api/health || true)"
if [[ "$health" == *'"database":"ok"'* ]]; then pass "API health through HTTPS"; else fail "API health through HTTPS: $health"; fi

# 2. Plain HTTP redirects to HTTPS.
loc="$(curl -sS -o /dev/null -w '%{http_code} %{redirect_url}' http://localhost/rosters)"
if [[ "$loc" == "308 https://localhost/rosters" ]]; then pass "HTTP redirects to HTTPS"; else fail "HTTP redirect: $loc"; fi

# 3. The app's index page, with security headers and no caching.
headers="$(get -D - -o /dev/null https://localhost/)"
check_header() {
  if grep -qi "^$1" <<<"$headers"; then pass "header $1"; else fail "missing header $1"; fi
}
check_header 'HTTP/2 200'
check_header 'content-type: text/html'
check_header 'strict-transport-security: max-age=31536000'
check_header "content-security-policy: default-src 'self'"
check_header 'x-content-type-options: nosniff'
check_header 'x-frame-options: DENY'
check_header 'referrer-policy: strict-origin-when-cross-origin'
check_header 'cache-control: no-cache'
if grep -qi '^server:' <<<"$headers"; then fail "Server header should be hidden"; else pass "no Server header"; fi

# 4. A React route that isn't a file still gets the app.
if get https://localhost/rosters | grep -q '<div id="root">'; then pass "app routes fall back to index.html"; else fail "app route fallback"; fi

# 5. Hashed assets are cached for a year and compressed.
asset="$(get https://localhost/ | grep -o '/assets/[^"]*\.js' | head -n 1)"
asset_headers="$(get -D - -o /dev/null -H 'Accept-Encoding: gzip' "https://localhost$asset")"
if grep -qi '^cache-control: public, max-age=31536000, immutable' <<<"$asset_headers"; then pass "assets cached as immutable"; else fail "asset caching ($asset)"; fi
if grep -qi '^content-encoding: gzip' <<<"$asset_headers"; then pass "assets compressed"; else fail "asset compression ($asset)"; fi

# A missing asset is a 404 that isn't cached, not the app's HTML cached for
# a year (which a browser holding an old page could otherwise ask for).
missing_headers="$(get -D - -o /dev/null https://localhost/assets/no-such-file.js)"
if grep -qi '^HTTP/2 404' <<<"$missing_headers" && ! grep -qi '^cache-control:.*immutable' <<<"$missing_headers"; then
  pass "missing asset is an uncached 404"
else
  fail "missing asset: $(head -n 1 <<<"$missing_headers")"
fi

# 6. Unknown API paths reach the API (its 404), not the app's index page.
code="$(get -o /dev/null -w '%{http_code}' https://localhost/api/does-not-exist)"
if [[ "$code" == 404 ]]; then pass "unknown /api path is a 404"; else fail "unknown /api path returned $code"; fi

# 7. Only Caddy publishes ports: nothing for the API or the database.
# compose ps prints one JSON object per container; every service must be
# listed, so an empty or failed listing can't pass.
inventory="$(compose ps --format json)"
for svc in api db; do
  ports="$(jq -r --arg s "$svc" 'select(.Service == $s) | [.Publishers[]? | select(.PublishedPort > 0) | .PublishedPort] | length' <<<"$inventory")"
  if [[ "$ports" == 0 ]]; then pass "$svc publishes no ports"; else fail "$svc: published ports '${ports:-not listed}'"; fi
done

if [[ "$failed" != 0 ]]; then
  echo "Smoke test failed. Recent logs:"
  compose logs --tail 30
  exit 1
fi
echo "All production smoke checks passed."
