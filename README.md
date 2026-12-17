# PWHL Fantasy

A fantasy hockey site for the Professional Women's Hockey League (PWHL).
Not affiliated with the PWHL.

This is the project skeleton: a Go API, a React web app and Postgres, wired
together and checked by CI. PWHL data, scoring and leagues come in later
tickets.

## Run it locally

You need [Docker](https://docs.docker.com/get-docker/) Engine 28.3.3 or newer
with Compose. Older versions don't fully enforce the localhost-only ports
below (CVE-2025-54388 affects 28.2.0 to 28.3.2), so other machines on your
network could reach the dev database. Check with `docker version`.

```sh
docker compose up --build
```

Then open <http://localhost:5173>. The page shows a **System status** box
that reads _API: Up_ and _Database: Up_ once everything is running. It
checks again every 15 seconds, so it catches up if the API was still starting.

| Service | URL                              | What it is                      |
| ------- | -------------------------------- | ------------------------------- |
| web     | http://localhost:5173            | React app (Vite dev server)     |
| api     | http://localhost:8080/api/health | Go API                          |
| db      | localhost:5432                   | Postgres 18 (user/pass `pwhfl`) |

All ports are bound to `127.0.0.1`, so nothing is exposed to your network.
Edits under `web/src` reload in the browser. After changing Go code, rebuild
the API with `docker compose up --build api`.

After `web/package.json` or `web/package-lock.json` changes (for example
when you pull someone's dependency update), refresh the web container's
installed packages with:

```sh
docker compose up --build --renew-anon-volumes web
```

That replaces only the web container's `node_modules`; your database is
kept. To wipe the local database and start over: `docker compose down -v`.

## How a request flows

```text
browser ──> web (Vite, :5173) ──/api/*──> api (Go, :8080) ──> db (Postgres)
```

The browser only ever talks to the web server. Vite forwards anything under
`/api` to the Go API, so the frontend uses relative URLs like
`fetch('/api/health')`. In production Caddy plays the same role (see
[Production stack](#production-stack)), so the frontend code doesn't change.

## Folder layout

```text
.
├── compose.yaml              Local stack: db, api, web
├── compose.prod.yaml         Production stack: Caddy (HTTPS), api, db
├── .env.prod.example         Production settings to fill in on the server
├── LICENSE                 PolyForm Noncommercial 1.0.0
├── scripts/
│   ├── check-license.sh      License text and source header check
│   ├── smoke-prod.sh         Starts the production stack locally and checks it
│   └── test-backup.sh        Backs up, wipes and restores; checks nothing changed
├── deploy/
│   ├── backup.sh             Nightly database backup (run on the server)
│   ├── restore.sh            Restores a backup folder
│   └── systemd/              Timer that runs backup.sh each night
├── .github/
│   ├── workflows/ci.yml      CI run on every pull request
│   └── dependabot.yml        Weekly dependency update PRs
├── api/                      Go API (standard library HTTP, no framework)
│   ├── cmd/api/main.go       Entry point: config → database → migrations → HTTP server
│   ├── internal/             Code only this module can import
│   │   ├── config/           Reads settings from environment variables
│   │   ├── db/               Postgres connection pool and migration runner
│   │   ├── dbtest/           Gives each database test its own schema
│   │   ├── feed/             Client for the PWHL stats feed
│   │   ├── health/           GET /api/health handler
│   │   ├── importer/         Copies feed data into the database
│   │   ├── server/           Maps URL paths to handlers (the router)
│   │   └── store/            SQL queries (pgx, no ORM)
│   ├── migrations/           Numbered .sql schema files, built into the binary
│   ├── Dockerfile            Builds a small, non-root production image
│   └── .golangci.yml         Go lint settings
└── web/                      React app (Vite + TypeScript)
    ├── src/
    │   ├── main.tsx          Mounts the app into index.html
    │   ├── App.tsx           Page layout
    │   ├── api/              Typed functions that call the Go API
    │   ├── components/       UI pieces, each with a .test.tsx beside it
    │   └── styles.css        Plain CSS; colors meet WCAG AA contrast
    ├── vite.config.ts        Dev server, /api proxy and test settings
    ├── eslint.config.js      Lint rules, including accessibility checks
    ├── .npmrc                Install safety settings (see below)
    ├── Caddyfile             Production web server: HTTPS, headers, /api proxy
    └── Dockerfile            Dev image, and the production Caddy image
```

## Running checks without Docker

You need Go 1.27.5+ and Node 22.22.2+, 24.15+ or 26+ (CI uses Node 26).

```sh
# API
cd api
go test ./...                         # unit tests
go vet ./...

# Database tests need a Postgres to talk to. With `docker compose up db` running:
TEST_DATABASE_URL='postgres://pwhfl:pwhfl@localhost:5432/pwhfl?sslmode=disable' go test ./...

# Web
cd ../web
npm ci
npm test           # Vitest
npm run lint       # ESLint
npm run typecheck  # TypeScript
npm run dev        # Vite on localhost:5173, expects the API on :8080

# Browser accessibility tests (Playwright + axe). The first time, download
# the Chromium build Playwright expects:
npx playwright install chromium
npm run build && npm run test:e2e
```

The browser tests live in `web/e2e/`. Every page they visit is listed in
`web/e2e/pages.ts`; add new pages there. They answer `/api` calls with the
sample data in `web/e2e/api.ts`, so no API server or database is needed.

The screenshot tests compare each page with the images saved in
`web/e2e/screenshots/`. Fonts render a little differently on macOS, so
those tests only pass in the Linux Playwright container CI uses. After an
intended visual change, re-take them with Docker and commit the images:

```sh
scripts/update-screenshots.sh   # from the repo root; takes a few minutes
git status web/e2e/screenshots  # look at each changed image before committing
```

## Database migrations

Schema changes are plain SQL files in `api/migrations/`, run by
[goose](https://github.com/pressly/goose). The API applies any new ones when
it starts, holding a Postgres lock so two copies never run them at once.
The import commands apply them too; `verify-games` only reads and never
changes the schema.

To change the schema, add the next numbered file (for example
`00002_create_teams.sql`) with `-- +goose Up` and `-- +goose Down` sections.
Never edit a migration that has already been merged; add a new one instead.

## PWHL stats feed

All league data (seasons, teams, rosters, schedules, box scores) comes from
the HockeyTech/LeagueStat feed that thepwhl.com is built on. It is
unofficial and undocumented, so `api/internal/feed` is the only code that
talks to it. Everything else uses that package's plain Go types.

| Variable        | Example                                             |
| --------------- | --------------------------------------------------- |
| `PWHL_FEED_URL` | `https://lscluster.hockeytech.com/feed/index.php`   |
| `PWHL_FEED_KEY` | The public client key thepwhl.com uses              |

The client spaces requests at least a second apart, retries timeouts and
server errors with backoff, and logs a warning when a response has a field
it doesn't know or lacks one it expects. That warning is the signal that
the feed's format changed.

Tests never call the feed. They parse real responses saved in
`api/internal/feed/testdata/`, and check exact values (goals, saves,
power-play flags) that were cross-checked against published game recaps.
To refresh the saved responses, run `testdata/capture.sh` from a machine
that can reach the feed. It explains its arguments at the top.

## Importing teams and rosters

The API program has a second command that loads a season's teams, players
and coaches from the feed into Postgres:

```sh
cp .env.example .env    # then put the feed key in .env
docker compose up -d db
docker compose run --build --rm api import-rosters -season 11
```

`--build` makes sure the command runs your current code; an older image
would just start the web server. A successful run ends with a log line
like `"msg":"imported rosters","season":11,"teams":12,"players":296`.

Season 11 is 2026-27. The import is safe to re-run. Players and coaches are
matched by the feed's IDs, so a re-run updates rows instead of adding
copies. A traded player's existing row moves to the new team. Players who
left a roster are removed from that season's roster, but their player row
stays for history. Other seasons' rosters are never touched, but a
person's or team's details (name, height, city) are shared across seasons,
so they show whatever the last import filled in; importing an old season
after a new one can bring back an old spelling. The whole season is saved in one transaction: if any
team's roster fails to download or looks wrong, nothing changes. "Looks
wrong" includes a response that echoes a different season or team than we
asked for, and a team with no players or no staff. Two imports of the same
season never interleave, but if they overlap, the one that saves last wins
even if it fetched first, so run one at a time.

Each run logs who was added, dropped or moved (on a season's first import
it just counts the new players). A feed response that is missing part of a
roster looks the same as real cuts, so the import refuses big changes:

- a team the season already has is missing,
- a team would lose a staff role it had (a coach replaced in the same role
  is fine), or
- a team would lose more than 3 players, counting drops and trades away.

It saves nothing, prints the changes and the reason, and exits with an
error. If the changes are real (an expansion team folding, a big trade, a
correction to a bad earlier import), run it again with the override:

```sh
docker compose run --build --rm api import-rosters -season 11 -allow-big-changes
```

| Table          | One row per                                      |
| -------------- | ------------------------------------------------ |
| `teams`        | team (code, name, city)                          |
| `season_teams` | team in a season, with its conference            |
| `players`      | person (name, shoots/catches, birthdate, height) |
| `roster_spots` | player in a season: team, jersey, position       |
| `staff`        | coach or manager                                 |
| `team_staff`   | staff job on a team in a season                  |

### Importing a season's games

Once a season's rosters are in, import every final game with each player's
line:

```sh
docker compose run --build --rm api import-rosters -season 8
docker compose run --build --rm api import-games -season 8
```

Season 8 is 2025-26: 120 games at two requests each, one request a second,
so about four minutes. Each game is saved in its own transaction and re-saving a game
replaces it, so the import is safe to re-run, including after it stops
part way. It stops at the first game whose numbers don't add up (for
example, skater goals that don't match the score, or a winning team with no
goalie win) and logs smaller doubts as warnings. Ice time comes from the
game center view and is approximate.

| Table          | One row per                                               |
| -------------- | --------------------------------------------------------- |
| `games`        | final game: teams, score, overtime and shootout flags     |
| `skater_games` | skater in a game: G, A, PP/SH points, shots, hits, blocks, PIM, +/-, faceoffs, ice time |
| `goalie_games` | goalie who played in a game, all stints combined: time, shots, saves, GA, decision, shutout |

The tables hold raw counts only, so fantasy points can be worked out from
them under any scoring settings.

### Importing a season's schedule

The schedule lists every game of a season, played or not, with the score
of finished games. It needs that season's rosters first, and takes one
request, so it is cheap to re-run whenever results come in:

```sh
docker compose run --build --rm api import-schedule -season 11
```

Start times come from the feed's `GameDateISO8601`, which has the right UTC
offset (its `date_time_played` is local time wrongly marked as UTC). If the
feed stops listing games that are already saved, the import saves nothing
and lists them, since a partial response is likelier than real
cancellations. If they really were cancelled, run it again with exactly
those game IDs, for example `-allow-drops 400,401`. If the feed then leaves
out any other game, it stops again.

| Table            | One row per                                                      |
| ---------------- | ---------------------------------------------------------------- |
| `schedule_games` | game on the schedule: start, teams, score, status, OT/SO, venue  |

Database code lives in `api/internal/store` as plain SQL run through pgx.
`api/internal/importer` sits between the feed and the store: it converts
and checks the feed's data (for example, it parses heights written as
`5'7"` or `5'7''` into inches).

The API serves what was imported:

| Endpoint                        | Returns                                      |
| ------------------------------- | -------------------------------------------- |
| `GET /api/teams`                | the season's teams, by name                  |
| `GET /api/teams/{code}/roster`  | one team's players (by jersey) and staff     |

Both take an optional `?season=11` and default to the newest imported
season. The web app shows them at `/rosters` and `/rosters/MTL`.

Tests that need a database get their own throwaway schema from
`api/internal/dbtest`, so they can run side by side.

## Production stack

`compose.prod.yaml` runs the site the way the server will:

```text
internet ──:443──> web (Caddy) ──/api/*──> api (Go) ──> db (Postgres)
                     └── everything else: the built React app
```

- **web** is Caddy with the built app inside (the `prod` stage of
  `web/Dockerfile`, configured by `web/Caddyfile`). It's the only service
  that publishes ports (80 and 443). It gets a Let's Encrypt certificate
  for `SITE_ADDRESS`, redirects HTTP to HTTPS, and adds security headers,
  including a Content Security Policy that only allows files from this site.
- **api** and **db** are reachable only on the stack's private network.
- Settings live in a `.env` file on the server; `.env.prod.example` lists
  them. Container logs are capped at 50 MB per service.

Try it on your machine (needs ports 80 and 443 free):

```sh
scripts/smoke-prod.sh
```

That builds the images, starts the stack under a separate project name
with `SITE_ADDRESS=localhost` (Caddy uses its own local certificate), runs
the checks CI runs, and removes everything afterwards.

### Backups

`deploy/backup.sh` saves every database in the production Postgres (the
app's and, later, the sign-in service's) to a dated folder under
`/var/backups/pwhfl`: a compressed `pg_dump` per database, the roles, and a
`SHA256SUMS` file. Each dump is read back before the folder is kept, and
folders older than 14 days are deleted. Backup files are readable only by
their owner.

A systemd timer runs it each night at 3:30 AM Pacific. On the server:

```sh
sudo cp deploy/systemd/pwhfl-backup.* /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now pwhfl-backup.timer
systemctl list-timers pwhfl-backup.timer   # shows the next run
```

To restore (this **replaces** the current data, and asks you to type
`restore` first):

```sh
deploy/restore.sh /var/backups/pwhfl/2026-12-13T1030Z          # all databases
deploy/restore.sh /var/backups/pwhfl/2026-12-13T1030Z pwhfl    # just the app's
```

It refuses a backup whose checksums don't match, stops the API while it
works, and starts it again afterwards.

`scripts/test-backup.sh` proves the two scripts round-trip exactly: it
fingerprints every table (row count plus an MD5 of every row), backs up,
deletes the database volume, restores into a fresh Postgres, and compares.
CI runs it on every pull request.

These backups live on the same server as the database, so they protect
against mistakes and bad imports, not against losing the server. An
offsite copy is still to come.

## CI

Every pull request runs these jobs (see `.github/workflows/ci.yml`):

- **API (Go):** `go mod verify`, `go vet`, tests (with a real Postgres and
  the race detector), golangci-lint, and `govulncheck`.
- **Web (React):** `npm ci`, `npm audit signatures`, `npm audit`, type check,
  ESLint, Vitest and a production build.
- **Dependency audit (OSV):** checks both lockfiles against the OSV database,
  including its reports of malicious packages.
- **Browser tests:** builds the site and loads every page in
  `web/e2e/pages.ts` in Chromium at desktop and phone widths, in light and
  dark mode, failing on any axe WCAG 2.2 A or AA violation or on a page that
  no longer matches its saved screenshot. Runs inside the
  pinned Playwright container image; bump its tag together with
  `@playwright/test`.
- **Docker images build:** makes sure both Dockerfiles still build.
- **Production stack:** checks `web/Caddyfile` is formatted (`caddy fmt`), runs
  `scripts/smoke-prod.sh` (see [Production stack](#production-stack)) and
  `scripts/test-backup.sh` (see [Backups](#backups)).
- **License headers:** runs `scripts/check-license.sh` (see [License](#license)).

## Dependency rules

Every dependency is a risk, so we keep the list short and check each one.

- Add a package only when the standard library can't reasonably do the job,
  and say why in the PR.
- Check it against [OSV](https://osv.dev) (which includes malware reports)
  and use a release that is at least a day old. `web/.npmrc` enforces the
  age rule with `min-release-age=1` (npm 11.10+), and Dependabot waits
  3 days before proposing an update.
- `web/.npmrc` also sets `ignore-scripts=true`, so packages can't run code
  during install, which is how most npm malware spreads.
- GitHub Actions and Docker base images are pinned to exact SHAs/digests.

## License

Copyright 2026 Harrison Kyle Wiseman.

This project is source-available under the
[PolyForm Noncommercial License 1.0.0](LICENSE). You may read, run, change
and share the code for any noncommercial purpose, such as personal use,
study, hobby projects, or use by a charity, school or public institution.
**Commercial use is not allowed**, including running the site or a fork of
it as a business or using the code in a paid product.

If you share the code, you must include the license (or its URL) and the
`Required Notice:` line at the top of [LICENSE](LICENSE).

### Source headers

Every source file starts with this header, in its language's comment style:

```text
Copyright 2026 Harrison Kyle Wiseman
SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
```

CI fails if a `.go`, `.ts`, `.tsx`, `.js`, `.css`, `.py` or `.sh` file
doesn't start with it (after a `#!` line, if any). Run
`scripts/check-license.sh` to check locally. Generated Go files ("Code
generated ... DO NOT EDIT."), JSON test fixtures and the SQL migrations
don't carry it. The production build also puts the Required Notice and the
license URL in a one-line comment at the top of every bundled JS and CSS
file. `web/public/theme-init.js`, which is copied as is, has the same
notice in its own header.

### Third-party code

Dependencies keep their own licenses. Everything shipped to the browser
(React, React DOM and its scheduler) and every Go module the API uses is
MIT or BSD licensed, which allows this use. Some build and test tools are
under MPL-2.0, CC-BY-4.0 or the Python license; they are never distributed
with the site. The Rink Sans web fonts in `web/src/fonts/` are a modified
version of Lato and stay under the SIL Open Font License
(`web/src/fonts/OFL.txt`).
