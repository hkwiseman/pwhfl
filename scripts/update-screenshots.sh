#!/usr/bin/env bash
# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

# Re-takes the saved page screenshots in web/e2e/screenshots/ after an
# intended visual change. Review the changed images (git diff shows which)
# before committing them.
#
# Runs in the same pinned Playwright image as CI, because fonts render
# slightly differently on macOS and screenshots taken there would never
# match CI's. Needs Docker. Keep the image in step with ci.yml.
set -euo pipefail

image='mcr.microsoft.com/playwright:v1.66.0-noble@sha256:34fd38488e4367bb217f88795119f8f07eb2822ee8684d7f24d3430945319bbe'
web="$(cd "$(dirname "$0")/../web" && pwd)"

# Works on a copy of web/ inside the container, so the Linux node_modules
# never mix with yours, then copies only the screenshots back.
# The image runs as root, so hand the copied screenshots back to you
# afterwards (matters on Linux; Docker Desktop on macOS maps ownership).
docker run --rm --platform linux/amd64 \
  -e HOST_UID="$(id -u)" -e HOST_GID="$(id -g)" \
  -v "$web:/src:ro" \
  -v "$web/e2e/screenshots:/out" \
  "$image" \
  bash -c '
    set -euo pipefail
    mkdir /work && cd /src
    tar --exclude=node_modules --exclude=dist --exclude=test-results --exclude=playwright-report -cf - . | tar -xf - -C /work
    cd /work
    npm ci --no-audit --no-fund
    npm run build
    CI=true npx playwright test screenshots --update-snapshots=all "$@"
    rm -rf /out/* && cp -r e2e/screenshots/. /out/
    chown -R "$HOST_UID:$HOST_GID" /out
  ' _ "$@"

echo "Screenshots updated. Check them with: git status web/e2e/screenshots"
