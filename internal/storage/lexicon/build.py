"""Build the embedded lexicon from Princeton's wn3.1.dict.tar.gz (offline)."""
from pathlib import Path
import sqlite3
import sys
import tarfile

root = Path(__file__).resolve().parent
with tarfile.open(sys.argv[1]) as source, sqlite3.connect(sys.argv[2]) as db:
    db.execute("PRAGMA foreign_keys=ON")
    db.execute("CREATE TABLE word(pos TEXT, lemma TEXT, PRIMARY KEY(pos,lemma)) WITHOUT ROWID")
    for suffix, pos in [('noun','noun'), ('verb','verb'), ('adj','adjective'), ('adv','adverb')]:
        lines = source.extractfile('dict/index.' + suffix)
        db.executemany("INSERT INTO word VALUES (?,?)",
                       ((pos, line.split()[0].decode('ascii')) for line in lines if not line.startswith(b' ')))
    db.executescript((root / 'food.sql').read_text())
    db.executescript((root / 'furnishings.sql').read_text())
    db.executescript((root / 'workplaces.sql').read_text())
    db.executescript((root / 'room_contents.sql').read_text())
    db.executescript((root / 'action_wording.sql').read_text())
    db.executescript((root / 'player_identity.sql').read_text())
    db.executescript((root / 'identity.sql').read_text())
    db.executescript((root / 'bugs.sql').read_text())
    db.executescript((root / 'settings.sql').read_text())
    db.executescript((root / 'roles.sql').read_text())
    db.execute("CREATE TABLE attribution(notice TEXT)")
    db.execute("INSERT INTO attribution VALUES (?)", ((root/'LICENSE-WordNet').read_text(),))
