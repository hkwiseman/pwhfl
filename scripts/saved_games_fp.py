# Copyright 2026 Harrison Kyle Wiseman
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

# Independent fantasy-point check for the 7 saved 2025-26 games (PWH-23).
# Reads the raw box-score JSON directly, not through the Go parser, and
# applies the standard scoring. Its output is what
# api/internal/importer/fantasy_points_test.go expects.
# Usage: python3 -I scripts/saved_games_fp.py api/internal/feed/testdata/s8
import json
import os
import sys
from decimal import Decimal as D
from collections import defaultdict
GAMES = [210, 214, 227, 241, 247, 290, 322]
dirp = sys.argv[1]
sk = defaultdict(lambda: defaultdict(D)); gk = defaultdict(lambda: defaultdict(D)); names = {}
for gid in GAMES:
    g = json.load(open(os.path.join(dirp, f'gamesummary_{gid}.json')))['GC']['Gamesummary']
    ppa = defaultdict(int); sha = defaultdict(int)
    for goal in g['goals']:
        for k in ('assist1_player', 'assist2_player'):
            a = goal.get(k) or {}
            pid = a.get('player_id')
            if not pid: continue
            if goal['power_play'] == '1': ppa[int(pid)] += 1
            if goal['short_handed'] == '1': sha[int(pid)] += 1
    for side in ('home_team_lineup', 'visitor_team_lineup'):
        for p in g[side]['players']:
            pid = int(p['player_id']); names[pid] = p['first_name'] + ' ' + p['last_name']
            n = lambda k: int(p[k] or 0)
            G, A, S = n('goals'), n('assists'), n('shots')
            fp = (8*G + 6*A + S + n('shots_blocked_by_player') + D('0.2')*n('hits') + D('0.2')*n('faceoff_wins')
                  - D('0.5')*n('pim') + (n('power_play_goals') + ppa[pid]) + (n('short_handed_goals') + sha[pid])
                  + (4 if G >= 3 else 0) + (D('0.5')*S if p['position_str'] in ('D', 'LD', 'RD') else 0))
            r = sk[pid]; r['gp'] += 1; r['fp'] += fp; r['g'] += G; r['a'] += A; r['sog'] += S
        gl = {int(p['player_id']): p for p in g[side]['goalies']}
        for pid, p in gl.items():
            names[pid] = p['first_name'] + ' ' + p['last_name']
    for side in ('home', 'visitor'):
        stints = defaultdict(list)
        for s in g['goalies'][side]:
            stints[int(s['player_id'])].append(s)
        lineup = {}
        for lk in ('home_team_lineup', 'visitor_team_lineup'):
            for p in g[lk]['goalies']: lineup[int(p['player_id'])] = p
        for pid, ss in stints.items():
            s0 = ss[0]
            sv = sum(int(s['saves']) for s in ss); ga = sum(int(s['goals_against']) for s in ss)
            dec = 6 if s0['win'] == '1' else 2 if (s0['ot_loss'] == '1' or s0['shootout_loss'] == '1') else 0
            so = 4 if any(s['shutout'] == '1' for s in ss) else 0
            lp = lineup.get(pid, {})
            fp = dec + D('0.3')*sv - 2*ga + so + 8*int(lp.get('goals') or 0) + 6*int(lp.get('assists') or 0) - D('0.5')*int(lp.get('pim') or 0)
            r = gk[pid]; r['gp'] += 1; r['fp'] += fp; r['sv'] += sv; r['ga'] += ga
for title, t in (('SKATERS', sk), ('GOALIES', gk)):
    print(title)
    for pid, r in sorted(t.items(), key=lambda kv: -kv[1]['fp'])[:8 if title == 'SKATERS' else None]:
        print(pid, names[pid], {k: str(v) for k, v in r.items()})
print('skaters', len(sk), 'total fp', sum(r['fp'] for r in sk.values()), 'goalies', len(gk), 'total', sum(r['fp'] for r in gk.values()))
