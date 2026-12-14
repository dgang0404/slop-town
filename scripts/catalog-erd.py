#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Draw the word catalog's tables as a Mermaid ERD, from its own schema.

Run from the repository: python3 scripts/catalog-erd.py
It rewrites docs/architecture/catalog-erd.md.
"""
import sqlite3
from pathlib import Path

root = Path(__file__).resolve().parent.parent
db = sqlite3.connect(root / 'internal/storage/lexicon/words.sqlite3')
tables = [r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")]
out = ["# The word catalog's tables", '',
       "The word catalog (`internal/storage/lexicon/words.sqlite3`) is the read-only database every new town is made from: "
       "its words, phrases, businesses, settings, jobs, wares and creatures. The save is a separate database "
       "([how a save fits together](README.md)). This diagram is generated from the catalog's own schema by "
       "`scripts/catalog-erd.py`: every table, its columns (`PK` marks the primary key) and its declared foreign keys. "
       "Tables with no line to another stand alone. The simulation joins some of them by matching kinds in code, "
       "for example `shop_ware.kind` and the supply links in `supply_chains.go`.",
       '', '```mermaid', 'erDiagram']
rels = []
for t in tables:
    out.append(f'    {t} {{')
    for c in db.execute(f'PRAGMA table_info({t})'):
        typ = (c[2] or 'TEXT').split('(')[0] or 'TEXT'
        out.append(f'        {typ} {c[1]}' + (' PK' if c[5] else ''))
    out.append('    }')
    seen = set()
    for f in db.execute(f'PRAGMA foreign_key_list({t})'):
        if f[2] not in seen:
            seen.add(f[2])
            rels.append(f'    {f[2]} ||--o{{ {t} : "{f[4]}"')
out += rels + ['```', '', f'{len(tables)} tables, {len(rels)} declared relationships.', '']
(root / 'docs/architecture/catalog-erd.md').write_text('\n'.join(out))
print(len(tables), 'tables,', len(rels), 'relationships')
