#!/usr/bin/env bash
# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
# Saves real responses from the PWHL HockeyTech/LeagueStat feed as test
# fixtures. Responses are saved as the feed sent them, except that the client
# key, wherever the feed echoes it back, is replaced with REDACTED. Only the
# key's own value is replaced, so other fields named "key" (the stats views
# use one for column names) are left alone.
# Re-run this only when the feed changes shape; tests never touch the network.
#
# Usage (from this directory):
#   PWHL_FEED_KEY=... ./capture.sh SEASON_ID TEAM_ID GAME_ID...
#   PWHL_FEED_KEY=... ./capture.sh players PLAYER_ID...
#   PWHL_FEED_KEY=... ./capture.sh rosters SEASON_ID
#   PWHL_FEED_KEY=... ./capture.sh totals SEASON_ID
#   PWHL_FEED_KEY=... ./capture.sh gamecenter SEASON_ID GAME_ID...
# Examples:
#   PWHL_FEED_KEY=... ./capture.sh 11 3 379 380 381   # writes s11/...
#   PWHL_FEED_KEY=... ./capture.sh players 259 28      # writes player_<id>.json
#   PWHL_FEED_KEY=... ./capture.sh rosters 11          # teams + every team's roster
#   PWHL_FEED_KEY=... ./capture.sh totals 8            # season stat totals, all players
#   PWHL_FEED_KEY=... ./capture.sh gamecenter 8 214    # game center summary view
#
# PWHL_FEED_URL defaults to https://lscluster.hockeytech.com/feed/index.php.
set -euo pipefail

if [[ -z "${PWHL_FEED_KEY:-}" ]]; then
  echo "PWHL_FEED_KEY must be set" >&2
  exit 1
fi
# The key is put into a sed pattern below, so it must be plain letters and
# digits (real keys are hex).
if [[ ! "$PWHL_FEED_KEY" =~ ^[A-Za-z0-9]+$ ]]; then
  echo "PWHL_FEED_KEY must be letters and digits only" >&2
  exit 1
fi
if [[ $# -lt 2 ]]; then
  echo "usage: $0 SEASON_ID TEAM_ID GAME_ID... | $0 players PLAYER_ID... | $0 rosters SEASON_ID | $0 totals SEASON_ID | $0 gamecenter SEASON_ID GAME_ID..." >&2
  exit 1
fi

base="${PWHL_FEED_URL:-https://lscluster.hockeytech.com/feed/index.php}"
if [[ "$base" != https://* ]]; then
  echo "PWHL_FEED_URL must start with https://" >&2
  exit 1
fi
common="key=${PWHL_FEED_KEY}&client_code=pwhl&site_id=0&lang=en&fmt=json"

# looks_like_json reports whether a file's first non-whitespace character
# opens JSON or the feed's ( wrapper. sed reads the file itself, so there is
# no pipe to break under pipefail.
looks_like_json() {
  local first
  first="$(LC_ALL=C sed -n '/[^[:space:]]/{s/^[[:space:]]*//;s/^\(.\).*/\1/p;q;}' "$1")"
  [[ "$first" == "{" || "$first" == "[" || "$first" == "(" ]]
}

tmp="" # current temp file; global so the trap can always see it

fetch() {
  local out="$1" query="$2"
  echo "-> $out"
  # Write to a temp file and only replace the fixture once the whole
  # download succeeded, so a failed fetch never leaves a broken fixture.
  tmp="$(mktemp "${out}.XXXXXX")"
  # Remove the temp file even if the script is interrupted, since it may
  # hold an unredacted response.
  trap 'rm -f "$tmp"' EXIT
  trap 'rm -f "$tmp"; exit 130' INT
  trap 'rm -f "$tmp"; exit 143' TERM
  if curl --fail --silent --show-error --max-time 30 \
    --user-agent "feed-client/1.0" \
    "${base}?${query}&${common}" |
    sed "s/${PWHL_FEED_KEY}/REDACTED/g" >"$tmp" &&
    # Must be JSON (optionally wrapped in parentheses), and the key must
    # not appear anywhere, before it replaces the saved fixture.
    looks_like_json "$tmp" &&
    ! grep -qF -- "$PWHL_FEED_KEY" "$tmp"; then
    mv "$tmp" "$out"
  else
    rm -f "$tmp"
    echo "failed: $out (download, JSON or redaction check failed; left unchanged)" >&2
    exit 1
  fi
  sleep 1 # be polite: about one request a second
}

if [[ "$1" == "players" ]]; then
  shift
  for player in "$@"; do
    fetch "player_${player}.json" "feed=modulekit&view=player&category=profile&player_id=${player}"
  done
  exit 0
fi

if [[ "$1" == "totals" ]]; then
  # Season stat totals for every skater and goalie, from the two views the
  # league's own stats pages use. limit is well above any season's player
  # count so one request returns everyone.
  season="$2"
  if [[ ! "$season" =~ ^[0-9]+$ ]]; then
    echo "season must be a number" >&2
    exit 1
  fi
  dir="s${season}"
  mkdir -p "$dir"
  sv="feed=statviewfeed&view=players&season=${season}&team=all&rookies=0&statsType=expanded&league_id=1&division=-1&conference=-1&qualified=all&first=0&limit=1000"
  fetch "$dir/totals_skaters.json" "${sv}&position=skaters&sort=points"
  fetch "$dir/totals_goalies.json" "${sv}&position=goalies&sort=gaa"
  fetch "$dir/topscorers.json" "feed=modulekit&view=statviewtype&type=topscorers&season_id=${season}&first=0&limit=1000"
  fetch "$dir/topgoalies.json" "feed=modulekit&view=statviewtype&type=topgoalies&season_id=${season}&first=0&limit=1000"
  exit 0
fi

if [[ "$1" == "gamecenter" ]]; then
  # The game center's own summary view, saved to see which per-player stats
  # it has that the gc box score lacks (skater ice time, for example).
  season="$2"
  shift 2
  dir="s${season}"
  mkdir -p "$dir"
  for game in "$@"; do
    if [[ ! "$game" =~ ^[0-9]+$ ]]; then
      echo "game ID must be a number" >&2
      exit 1
    fi
    fetch "$dir/gamecenter_${game}.json" "feed=statviewfeed&view=gameSummary&game_id=${game}"
  done
  exit 0
fi

if [[ "$1" == "rosters" ]]; then
  season="$2"
  dir="s${season}"
  mkdir -p "$dir"
  fetch "$dir/teams.json" "feed=modulekit&view=teamsbyseason&season_id=${season}"
  # Team IDs come from the teams file just saved. They are checked to be
  # plain numbers before being put in a URL or a file name.
  ids="$(LC_ALL=C grep -o '"id":"[0-9]*"' "$dir/teams.json" | LC_ALL=C sed 's/[^0-9]//g')"
  if [[ -z "$ids" ]]; then
    echo "no team IDs found in $dir/teams.json" >&2
    exit 1
  fi
  for team in $ids; do
    fetch "$dir/roster_t${team}.json" "feed=modulekit&view=roster&team_id=${team}&season_id=${season}"
  done
  exit 0
fi

season="$1" team="$2"
shift 2
dir="s${season}"
mkdir -p "$dir"

fetch seasons.json "feed=modulekit&view=seasons"
fetch "$dir/teams.json" "feed=modulekit&view=teamsbyseason&season_id=${season}"
fetch "$dir/roster_t${team}.json" "feed=modulekit&view=roster&team_id=${team}&season_id=${season}"
fetch "$dir/schedule.json" "feed=modulekit&view=schedule&season_id=${season}"
for game in "$@"; do
  fetch "$dir/gamesummary_${game}.json" "feed=gc&tab=gamesummary&game_id=${game}"
done
