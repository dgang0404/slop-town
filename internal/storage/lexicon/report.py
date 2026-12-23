"""Report on the game's words: how many lines have word slots, how many are fixed, and the word lists.

Run from this directory:

    python3 report.py                  # the report
    python3 report.py --fixed          # also every fixed sentence shown in play, by group
    python3 report.py --fixed reply    # only the fixed sentences whose id starts with "reply"

It reads words.sqlite3 (run rebuild.py first after editing the SQL files) and
changes nothing.

What the counts mean:
- A line is a row of the pattern table that isn't a word list (words-NAME).
- Slotted: the line has at least one word slot, {~list}, so its words vary.
- Name gaps only: it has {name}-style gaps (a person, a place) but no word slot.
- Fixed: no gap at all; the same sentence every time. Fixed lines are split into
  commands and help, sentences shown in play, sentences kept plain on purpose
  (KEPT_PLAIN, each with why), pieces of sentences, food-egg
  dishes, pages of books, sport rules, and the notes and memories told in "I".
  The dropped journal's words are in archive/journal.sql, which isn't loaded.
- Townsfolk names are counted from names.sql (the lists named words-given_names
  and words-family_names).
- A nested list is a word list whose words hold slots of their own.
"""
from collections import Counter, defaultdict
from pathlib import Path
import re
import sqlite3
import sys

sys.dont_write_bytecode = True

DB = Path(__file__).with_name("words.sqlite3")
SLOT = re.compile(r"\{~([a-z0-9_]+)\}")
GAP = re.compile(r"\{[^}]+\}")
NAME_ENTRY = re.compile(r'\{"[a-z]+", "[^"]+"\}')

COMMAND_PREFIXES = ("fail", "help", "about", "goal", "decision")

# Sentences shown in play that stay fixed on purpose (owner, 21 December 2026:
# commands, help and error messages stay plain; the calls a player chooses
# stay plain, since they are instructions and choices). Each with why.
KEPT_PLAIN = {
    **dict.fromkeys(["bridge-double", "bridge-nothing", "bridge-pass", "bridge-redouble", "euchre-alone",
                     "euchre-lead", "euchre-nothing", "euchre-order", "euchre-pass", "poker-bet", "poker-call",
                     "poker-check", "poker-fold", "game-auto-choice", "bingo-remind"], "a game's calls and prompts"),
    **dict.fromkeys(["talk-ask-about", "talk-between", "talk-small", "talk-tell-about", "tone-bluntly",
                     "tone-gently", "tone-teasing"], "menu labels"),
    "clue-ask-last-night": "the mystery's question, read word for word (fear.go)",
    **dict.fromkeys(["bug-gone", "herb-missing", "terminal-no-notices", "wild-inside", "field-already",
                     "poker-none", "ward-hours"], "rules and error messages"),
    **dict.fromkeys(["scene-in-apartment", "scene-in-bedroom", "scene-in-hosted-basement", "scene-in-house",
                     "scene-in-living-room", "scene-in-square", "scene-in-van", "scene-on-bridge", "scene-on-green",
                     "scene-on-steep-lane", "scene-on-steps", "scene-on-street"],
                    "where you are, read by the map and the memories (\"You are in …\")"),
    **dict.fromkeys(["scene-music", "scene-shout-for-help"], "what's heard, read word for word by hearing"),
    **dict.fromkeys(["preview-arrived-known", "preview-arrived-unknown", "preview-arrived-work",
                     "preview-drawn-to-no-one", "preview-local-unknown"], "the new-game screen's preview"),
}
NOTES_PREFIXES = ("journal", "remember")  # The notes kept in play (people, discoveries…) and memories on meeting.


def kind(line_id, body):
    """Which group a fixed line belongs to."""
    head = line_id.split("-")[0]
    if head == "play":
        return "chapter titles"
    if head in COMMAND_PREFIXES or line_id.endswith("-args") or "command" in line_id or "hint" in line_id:
        return "commands and help"
    if head in NOTES_PREFIXES:
        return "notes and memories (I-lines)"
    if head == "egg":
        return "food-egg dishes"
    if head == "book":
        return "pages of books read in town"
    if head == "sport":
        return "sport rules"
    if line_id in KEPT_PLAIN:
        return "sentences kept plain on purpose"
    text = body.strip()
    if not re.search(r"[.?!…”’\"]$", text) or text[:1].islower() or text[:1] in " '":
        return "pieces of sentences"
    return "sentences shown in play"


def size(n):
    return "1-2 words" if n <= 2 else "3-4 words" if n <= 4 else "5-9 words" if n <= 9 else "10+ words"


def main(args):
    db = sqlite3.connect(f"file:{DB}?mode=ro", uri=True)
    rows = db.execute("SELECT id, body FROM pattern ORDER BY id").fetchall()
    lists = {i[len("words-"):]: b for i, b in rows if i.startswith("words-")}
    lines = [(i, b) for i, b in rows if not i.startswith("words-")]

    slotted = [(i, b) for i, b in lines if SLOT.search(b)]
    named = [(i, b) for i, b in lines if not SLOT.search(b) and GAP.search(b)]
    fixed = [(i, b) for i, b in lines if not GAP.search(b)]
    groups = defaultdict(list)
    for i, b in fixed:
        groups[kind(i, b)].append((i, b))

    print("LINES")
    print(f"  {len(lines)} lines")
    print(f"  {len(slotted)} slotted (at least one word slot)")
    print(f"  {len(named)} with name gaps only")
    print(f"  {len(fixed)} fixed:")
    for group, members in sorted(groups.items(), key=lambda g: -len(g[1])):
        print(f"    {len(members):5}  {group}")

    used = Counter()
    for _, b in lines:
        for name in set(SLOT.findall(b)):
            used[name] += 1
    nested = {n: w for n, w in lists.items() if SLOT.search(w)}
    sizes = Counter(size(len(w.split("|"))) for w in lists.values())
    by_lines = [n for n in lists if n in used or any(("{~" + n + "}") in w for w in lists.values())]

    print("\nWORD LISTS")
    print(f"  {len(lists)} lists")
    for bucket in ("1-2 words", "3-4 words", "5-9 words", "10+ words"):
        print(f"    {sizes[bucket]:5}  {bucket}")
    print(f"  {len(nested)} nested (their words hold slots of their own)")
    print(f"  {len(by_lines)} filled in lines or other lists; {len(lists) - len(by_lines)} chosen by Go code"
          " (often by a name built from parts, as banter_tease_laugh)")
    print("\n  Busiest lists (the lines that use them):")
    for name, n in used.most_common(10):
        print(f"    {n:4} lines  {name} ({len(lists.get(name, '').split('|'))} words)")
    short = [(n, used[n]) for n in used if n in lists and len(lists[n].split("|")) <= 4 and used[n] >= 3]
    print("\n  Lists to lengthen (4 words or fewer, used by 3 or more lines):")
    for name, n in sorted(short, key=lambda x: -x[1])[:15]:
        print(f"    {n:4} lines  {name}: {lists[name]}")
    print("\n  Nested lists:")
    for name in sorted(nested)[:20]:
        inner = sorted(set(SLOT.findall(nested[name])))
        print(f"    {name} -> {', '.join(inner)}")
    if len(nested) > 20:
        print(f"    … and {len(nested) - 20} more")

    in_play = groups["sentences shown in play"]
    print("\nFIXED SENTENCES SHOWN IN PLAY, BY GROUP")
    for head, n in Counter(i.split("-")[0] for i, _ in in_play).most_common(30):
        print(f"    {n:4}  {head}")

    hints = db.execute("SELECT COUNT(*) FROM command_hint").fetchone()[0]
    print(f"\nCOMMANDS\n  {hints} easy-mode command notes")

    print("\nTOWNSFOLK NAMES (names.sql)")
    for list_id, label in (("words-given_names", "first names"), ("words-family_names", "family names")):
        row = db.execute("SELECT body FROM pattern WHERE id=?", (list_id,)).fetchone()
        print(f"  {len(row[0].split('|')) if row else 0} {label}")
    archived = Path(__file__).with_name("archive") / "journal.sql"
    if archived.exists():
        print(f"\nARCHIVED\n  {archived.read_text().count(chr(10) + ' (')} lines of the dropped journal, not loaded (archive/journal.sql)")

    kept = groups["sentences kept plain on purpose"]
    print("\nSENTENCES KEPT PLAIN ON PURPOSE, BY WHY")
    for why, n in Counter(KEPT_PLAIN[i] for i, _ in kept).most_common():
        print(f"    {n:4}  {why}")
    stale = sorted(set(KEPT_PLAIN) - {i for i, _ in kept})
    if stale:
        print("  Named as kept plain but slotted or gone now: " + ", ".join(stale))

    if args and args[0] == "--fixed":
        want = args[1] if len(args) > 1 else ""
        print("\nEVERY FIXED SENTENCE SHOWN IN PLAY" + (f" (starting {want})" if want else ""))
        for i, b in in_play:
            if i.startswith(want):
                print(f"  {i}: {b}")


if __name__ == "__main__":
    main(sys.argv[1:])
