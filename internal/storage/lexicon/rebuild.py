"""Rebuild words.sqlite3's game tables from the SQL files, keeping its WordNet words.

The database is a binary file, so git can't merge two branches' changes to it.
The SQL files are text and merge like code. After a merge (or a conflict on
words.sqlite3), take either side's database and run this from this directory:

    python3 rebuild.py            # rebuilds words.sqlite3 in place
    python3 rebuild.py --check    # only says whether it matches the SQL files

Every table the SQL files make is dropped and made again from them; the
WordNet tables are kept as they are, so no download is needed.
"""
from pathlib import Path
import itertools
import re
import os
import shutil
import sqlite3
import sys
import tempfile

sys.dont_write_bytecode = True  # No __pycache__ folder in the repo.
from build import WORDNET_TABLES, add_game_tables, root  # noqa: E402


def check_looks(db):
    """Try every combination the appearance arrows can put in each line."""
    patterns = dict(db.execute("SELECT * FROM pattern"))
    count = 0
    for key, body in patterns.items():
        if not key.startswith("look-flips-"):
            continue
        for line in body.split("|"):
            parts = re.split(r"{~([a-z0-9_]+)}", line)
            options = [patterns["words-" + name].split("|") for name in parts[1::2]]
            for words in itertools.product(*options):
                parts[1::2] = words
                text = "".join(parts)
                if any(not w.strip() for w in words) or "{~" in text or "  " in text or re.search(r"\beye (tooth|teeth)\b", text, re.I):
                    raise ValueError(f"Check {key}: {text!r}")
                count += 1
    print(f"Checked {count} appearance combinations.")


def game_rows(db):
    """Every game table's schema and rows, to compare two databases."""
    tables = [name for (name,) in db.execute(
        "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
        if name not in WORDNET_TABLES]
    return {name: (db.execute("SELECT sql FROM sqlite_master WHERE name=?", (name,)).fetchone()[0],
                   sorted(db.execute(f'SELECT * FROM "{name}"').fetchall(), key=repr))
            for name in tables}


def rebuilt_copy(path):
    """A fresh database in a hidden file beside path: its WordNet tables, then the SQL files."""
    fd, out = tempfile.mkstemp(prefix='.rebuild-', suffix='.sqlite3', dir=path.parent)
    os.close(fd)
    try:
        fill(out, path)
    except BaseException:
        os.remove(out)
        raise
    return out


def fill(out, path):
    with sqlite3.connect(out) as db:
        db.execute("ATTACH DATABASE ? AS old", (str(path),))
        for table in sorted(WORDNET_TABLES):
            schema = db.execute("SELECT sql FROM old.sqlite_master WHERE type='table' AND name=?", (table,)).fetchone()
            if schema is None:
                sys.exit(f"{path} has no {table} table: build it from WordNet with build.py")
            db.execute(schema[0])
            db.execute(f'INSERT INTO main."{table}" SELECT * FROM old."{table}"')
        db.commit()
        db.execute("DETACH DATABASE old")
        db.execute("PRAGMA foreign_keys=ON")
        add_game_tables(db)
        check_looks(db)
    with sqlite3.connect(out) as db:
        db.execute("VACUUM")


def main(args):
    check = '--check' in args
    path = root / 'words.sqlite3'
    out = rebuilt_copy(path)
    try:
        with sqlite3.connect(path) as old, sqlite3.connect(out) as new:
            before, after = game_rows(old), game_rows(new)
        changed = sorted(name for name in before.keys() | after.keys() if before.get(name) != after.get(name))
        if not changed:
            print("words.sqlite3 already matches the SQL files.")
            return 0
        print("Differs from the SQL files in: " + ", ".join(changed))
        if check:
            return 1
        new = path.with_suffix('.new')
        shutil.copyfile(out, new)
        os.chmod(new, os.stat(path).st_mode & 0o777)  # Keep the file's permissions.
        os.replace(new, path)
        print("Rebuilt words.sqlite3 from the SQL files.")
        return 0
    finally:
        if out and os.path.exists(out):
            os.remove(out)


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
