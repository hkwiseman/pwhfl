# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

# Independent game-log check for the player profile API (PWH-50).
# Reads the raw box-score JSON for the 7 saved 2025-26 games directly, not
# through our Go parser, and prints each listed player's games: scheduled start,
# team, opponent, home or away, final score, OT/SO, and fantasy points
# under the standard scoring. Its output is what
# api/internal/importer/player_profile_test.go expects.
# Usage: python3 -I scripts/player_game_log.py api/internal/feed/testdata/s8 [player IDs...]
import json
import os
import sys
from collections import defaultdict
from decimal import Decimal as D

GAMES = [210, 214, 227, 241, 247, 290, 322]
dirp = sys.argv[1]
want = {int(x) for x in sys.argv[2:]}
logs = defaultdict(list)
names = {}


def n(p, k):
    return int(p.get(k) or 0)


for gid in GAMES:
    g = json.load(open(os.path.join(dirp, f'gamesummary_{gid}.json')))['GC']['Gamesummary']
    m = g['meta']
    goals = {'home': int(m['home_goal_count']), 'visitor': int(m['visiting_goal_count'])}
    codes = {'home': g['home']['code'], 'visitor': g['visitor']['code']}
    status = g['status_value']  # "Final", "Final OT", "Final SO"
    extra = status.replace('Final', '').strip()
    date = g['game_date_iso_8601']  # scheduled start with its UTC offset

    def ctx(side):
        other = 'visitor' if side == 'home' else 'home'
        res = 'W' if goals[side] > goals[other] else 'L'
        return (date, codes[side], ('vs ' if side == 'home' else '@ ') + codes[other],
                f'{res} {goals[side]}-{goals[other]}' + (f' {extra}' if extra else ''))

    ppa, sha = defaultdict(int), defaultdict(int)
    for goal in g['goals']:
        for k in ('assist1_player', 'assist2_player'):
            pid = (goal.get(k) or {}).get('player_id')
            if not pid:
                continue
            if goal['power_play'] == '1':
                ppa[int(pid)] += 1
            if goal['short_handed'] == '1':
                sha[int(pid)] += 1
    for side in ('home', 'visitor'):
        lineup = g[side + '_team_lineup']
        for p in lineup['players']:
            pid = int(p['player_id'])
            names[pid] = p['first_name'] + ' ' + p['last_name']
            G, A, S = n(p, 'goals'), n(p, 'assists'), n(p, 'shots')
            fp = (8 * G + 6 * A + S + n(p, 'shots_blocked_by_player') + D('0.2') * n(p, 'hits')
                  + D('0.2') * n(p, 'faceoff_wins') - D('0.5') * n(p, 'pim')
                  + (n(p, 'power_play_goals') + ppa[pid]) + (n(p, 'short_handed_goals') + sha[pid])
                  + (4 if G >= 3 else 0)
                  + (D('0.5') * S if p['position_str'] in ('D', 'LD', 'RD') else 0))
            logs[pid].append(ctx(side) + (f'G{G} A{A} SOG{S}', fp))
        glu = {int(p['player_id']): p for p in lineup['goalies']}
        stints = defaultdict(list)
        for s in g['goalies'][side]:
            stints[int(s['player_id'])].append(s)
        for pid, ss in stints.items():
            s0, lp = ss[0], glu.get(pid, {})
            names[pid] = s0['first_name'] + ' ' + s0['last_name']
            sv = sum(int(s['saves']) for s in ss)
            ga = sum(int(s['goals_against']) for s in ss)
            dec = 6 if s0['win'] == '1' else 2 if (s0['ot_loss'] == '1' or s0['shootout_loss'] == '1') else 0
            so = 4 if any(s['shutout'] == '1' for s in ss) else 0
            fp = dec + D('0.3') * sv - 2 * ga + so + 8 * n(lp, 'goals') + 6 * n(lp, 'assists') - D('0.5') * n(lp, 'pim')
            logs[pid].append(ctx(side) + (f'SV{sv} GA{ga}', fp))

for pid in sorted(want or logs):
    rows = sorted(logs[pid])
    print(pid, names.get(pid), 'GP', len(rows), 'FP', sum(r[-1] for r in rows))
    for r in rows:
        print('  ', *r[:-1], r[-1])
