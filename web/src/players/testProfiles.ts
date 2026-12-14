// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Real GET /api/players/{id} responses, copied from the Go API run against
// the 7 saved 2025-26 games (api/internal/importer/player_profile_test.go
// checks the same rows against the raw box scores). Test data only.

import type { PlayerBody } from '../api/players'

export const foxProfile = {
  "player": {
    "id": 21,
    "firstName": "Taylor",
    "lastName": "Fox",
    "shoots": "R",
    "catches": null,
    "birthdate": "2000-03-17",
    "heightIn": 70,
    "roster": {
      "season": 8,
      "teamCode": "MIN",
      "teamName": "Minnesota Frost",
      "jersey": "27",
      "position": "F",
      "rookie": false
    }
  },
  "seasons": [
    8
  ],
  "season": 8,
  "skater": {
    "totals": {
      "id": 21,
      "firstName": "Taylor",
      "lastName": "Fox",
      "position": "C",
      "teams": [
        "MIN"
      ],
      "gp": 4,
      "g": 1,
      "a": 4,
      "ppp": 1,
      "shp": 0,
      "sog": 7,
      "blk": 0,
      "hit": 5,
      "fow": 21,
      "pim": 2,
      "hatTricks": 0,
      "fp": 44.2,
      "fpPerGame": 11.05
    },
    "games": [
      {
        "gameId": 210,
        "startAt": "2025-11-22T00:00:00Z",
        "team": "MIN",
        "opponent": "TOR",
        "home": true,
        "result": "L",
        "teamGoals": 1,
        "opponentGoals": 2,
        "overtime": false,
        "shootout": false,
        "position": "C",
        "g": 0,
        "a": 0,
        "ppp": 0,
        "shp": 0,
        "sog": 3,
        "blk": 0,
        "hit": 2,
        "fow": 6,
        "pim": 0,
        "fp": 4.6
      },
      {
        "gameId": 241,
        "startAt": "2025-12-31T00:00:00Z",
        "team": "MIN",
        "opponent": "TOR",
        "home": false,
        "result": "W",
        "teamGoals": 5,
        "opponentGoals": 1,
        "overtime": false,
        "shootout": false,
        "position": "C",
        "g": 0,
        "a": 3,
        "ppp": 1,
        "shp": 0,
        "sog": 2,
        "blk": 0,
        "hit": 2,
        "fow": 6,
        "pim": 0,
        "fp": 22.6
      },
      {
        "gameId": 247,
        "startAt": "2026-01-04T19:00:00Z",
        "team": "MIN",
        "opponent": "MTL",
        "home": false,
        "result": "L",
        "teamGoals": 2,
        "opponentGoals": 3,
        "overtime": true,
        "shootout": false,
        "position": "C",
        "g": 0,
        "a": 1,
        "ppp": 0,
        "shp": 0,
        "sog": 1,
        "blk": 0,
        "hit": 1,
        "fow": 8,
        "pim": 2,
        "fp": 7.8
      },
      {
        "gameId": 290,
        "startAt": "2026-03-18T23:00:00Z",
        "team": "MIN",
        "opponent": "OTT",
        "home": true,
        "result": "W",
        "teamGoals": 5,
        "opponentGoals": 0,
        "overtime": false,
        "shootout": false,
        "position": "C",
        "g": 1,
        "a": 0,
        "ppp": 0,
        "shp": 0,
        "sog": 1,
        "blk": 0,
        "hit": 0,
        "fow": 1,
        "pim": 0,
        "fp": 9.2
      }
    ]
  },
  "goalie": null
} satisfies PlayerBody

export const kirkProfile = {
  "player": {
    "id": 211,
    "firstName": "Raygan",
    "lastName": "Kirk",
    "shoots": null,
    "catches": "L",
    "birthdate": "2001-03-11",
    "heightIn": 68,
    "roster": {
      "season": 8,
      "teamCode": "TOR",
      "teamName": "Toronto Sceptres",
      "jersey": "1",
      "position": "G",
      "rookie": false
    }
  },
  "seasons": [
    8
  ],
  "season": 8,
  "skater": null,
  "goalie": {
    "totals": {
      "id": 211,
      "firstName": "Raygan",
      "lastName": "Kirk",
      "teams": [
        "TOR"
      ],
      "gp": 4,
      "gs": 3,
      "w": 1,
      "l": 0,
      "otl": 2,
      "so": 0,
      "sv": 99,
      "ga": 3,
      "g": 0,
      "a": 0,
      "pim": 0,
      "fp": 33.7,
      "fpPerGame": 8.43
    },
    "games": [
      {
        "gameId": 210,
        "startAt": "2025-11-22T00:00:00Z",
        "team": "TOR",
        "opponent": "MIN",
        "home": false,
        "result": "W",
        "teamGoals": 2,
        "opponentGoals": 1,
        "overtime": false,
        "shootout": false,
        "started": true,
        "decision": "W",
        "seconds": 3575,
        "sa": 31,
        "sv": 30,
        "ga": 1,
        "so": false,
        "g": 0,
        "a": 0,
        "pim": 0,
        "fp": 13
      },
      {
        "gameId": 227,
        "startAt": "2025-12-17T23:30:00Z",
        "team": "TOR",
        "opponent": "MTL",
        "home": true,
        "result": "L",
        "teamGoals": 1,
        "opponentGoals": 2,
        "overtime": true,
        "shootout": true,
        "started": true,
        "decision": "SOL",
        "seconds": 3900,
        "sa": 31,
        "sv": 30,
        "ga": 1,
        "so": false,
        "g": 0,
        "a": 0,
        "pim": 0,
        "fp": 9
      },
      {
        "gameId": 241,
        "startAt": "2025-12-31T00:00:00Z",
        "team": "TOR",
        "opponent": "MIN",
        "home": true,
        "result": "L",
        "teamGoals": 1,
        "opponentGoals": 5,
        "overtime": false,
        "shootout": false,
        "started": false,
        "decision": "",
        "seconds": 1052,
        "sa": 7,
        "sv": 7,
        "ga": 0,
        "so": false,
        "g": 0,
        "a": 0,
        "pim": 0,
        "fp": 2.1
      },
      {
        "gameId": 322,
        "startAt": "2026-04-21T23:00:00Z",
        "team": "TOR",
        "opponent": "NY",
        "home": true,
        "result": "L",
        "teamGoals": 0,
        "opponentGoals": 1,
        "overtime": true,
        "shootout": false,
        "started": true,
        "decision": "OTL",
        "seconds": 3762,
        "sa": 33,
        "sv": 32,
        "ga": 1,
        "so": false,
        "g": 0,
        "a": 0,
        "pim": 0,
        "fp": 9.6
      }
    ]
  }
} satisfies PlayerBody
