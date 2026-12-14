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
`fetch('/api/health')`. In production a reverse proxy will play the same
role, so the frontend code doesn't change.

## Folder layout

```text
.
├── compose.yaml              Local stack: db, api, web
├── LICENSE                 PolyForm Noncommercial 1.0.0
├── scripts/
│   └── check-license.sh      License text and source header check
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
    └── Dockerfile            Dev image now; production stage comes later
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

## News headlines

The API reads publishers' RSS feeds and shows link-out cards: headline,
source, date and (only where the publisher allows it) a short teaser.
Article text and publisher images are never stored.

Every source starts **switched off**. Switch one on only after the
publisher has agreed in writing, and record who agreed:

```sh
docker compose run --rm api news-sources
docker compose run --rm api enable-source -slug pwhl -permission "Jane Doe, PWHL media, email 2026-12-14" [-teasers]
docker compose run --rm api fetch-news       # read enabled feeds once, now
docker compose run --rm api disable-source -slug pwhl   # takedown: hides its stories at once
```

The running API also reads enabled feeds every 30 minutes.

| Variable             | Example                                     |
| -------------------- | ------------------------------------------- |
| `NEWS_POLL_INTERVAL` | `30m` (default), `1h`, or `off`; at least 5m |
| `YOUTUBE_API_KEY`    | YouTube Data API v3 key; optional            |

### YouTube highlights and press conferences

YouTube channels are sources too. Add each one by its channel ID (UC
followed by 22 characters, from the channel's About page, then "Share
channel", "Copy channel ID"), never a guessed one. It starts switched off:

```sh
docker compose run --rm api add-youtube-source -slug pwhl-youtube -name "PWHL" \
  -channel UC... -home https://www.youtube.com/@thepwhl
docker compose run --rm api enable-source -slug pwhl-youtube -permission "YouTube API terms, public videos, 2026-12-14"
```

Each poll reads a channel's 25 newest public uploads (2 of the free
10,000 daily quota units). Titles sort them into highlights, press
conferences and other videos. YouTube's policies allow keeping API data
for 30 days without a refresh, so videos not seen again in 30 days are
deleted. Without `YOUTUBE_API_KEY`, YouTube sources are skipped.
