# The narration engine: from events to a story

Status: planned 1 December 2026, waiting for the owner's answers (see “Questions for the owner”). Nothing is built yet. The owner wants the foundation before more mod work, and named the narrator as unfinished (1 December 2026). Mod work continues only where it builds the foundation.

## Where the narrator stands

The offline narrator of [Phase 7](phase-7.md) tells what happens faithfully:
- **Turns.** Each turn is narrated in brief or story style. Discoveries, arrivals, words heard and feelings come from the structured facts behind each observation (checkpoints 12 to 14).
- **The journal.** The player's first-person book has chapters by place and plain and illustrated exports, built from their own receipts and notebook.
- **The chronicle.** A developer tool tells every town event day by day, and now the town's past.
- **A line for each day.** Each day opens with a line from Shakespeare. Since [inner life](inner-life.md) step 7, the player's life goal steers which line on about half the days.

Every sentence stands for something that really happened, and the player's views use only what their character knew. That is the rule this plan keeps.

What's missing is the story. The narrator reports events one at a time and never steps back:
- it doesn't know which moments mattered, so a long day of waiting and one life-changing conversation weigh the same;
- it never sums up a day, a week or a stretch of the player's life;
- it barely uses what the inner life work gave everyone: kept memories, hopes, values, the town's past and turning points such as a lie found out or a goal coming true;
- the Shakespeare story shapes only pick the day's quote. The owner asked for them to guide the telling of the player's days (inner life, owner decision 1).

## The rules it keeps

- **Only what happened.** The narrator selects, orders and words facts. It never adds a cause, a feeling or an outcome that isn't recorded, so the story can be checked against the events.
- **Only what the character knew.** The player's story is built from their notebook, receipts, kept memories and feelings, never from hidden numbers or events they didn't witness. The chronicle and other developer tools may see the whole town.
- **Deterministic.** The same save tells the same story, and replay reaches the same words. Choices between wordings come from the seed and the events.
- **Offline first.** Templates in bundled phrase files, as today ([journal phrases](../../cmd/sloptown/journal.en.json)). The optional AI adapters of Phase 10 can later rephrase a passage from the same facts, checked against them, falling back to the offline text.
- **Where things live.** Deciding what happened, and how much each thing mattered, belongs to the simulation (`internal/simulation`), because it reads hidden state such as memory strength. Wording belongs to the terminal and the phrase files. Packs can add wording and story shapes as lists.
- **Nothing scripted.** A story shape recognises what the player's own days have become. It never makes anything happen, and the player can ignore it.

## The steps

### 1. Story beats

The simulation turns the events a character knew into **beats**, the moments a story could be about:
- firsts: meeting someone, going somewhere new, being let into a home;
- turning points: a feeling strong enough to keep as a memory, a lie found out, a slip seen, a goal coming true, a death, an accusation;
- bonds crossing a line, told by what the character could feel or see rather than by a number: someone starting to smile at them, someone no longer taking their word;
- hopes: the mornings the player felt their goal's pull.

Each beat keeps the events it stands for, so it can always be traced. The first users are the developer chronicle, which can mark beats, and a test that every beat traces to recorded events the character knew.

### 2. What mattered

Each beat gets a weight from how strongly it was felt (the kept-memory strength), whether it touches the character's hope, and whether it's a first. The quiet stretches in between become a single line, such as “The morning passed quietly at the bakery.” This turns Phase 7's editing rule (checkpoint 12) into one rule for the journal, live play and recaps.

### 3. The day in a few lines

At the end of each day, the journal tells the day's most important beats in a short first-person passage. The same passage shows when the player goes to sleep, or on request (`story`). For example: “I met Wren Wickerby at the bookshop. Alder Teacombe told me a story that wasn't true, and I found out. I keep thinking about it.”

### 4. Story shapes

Each life goal names a story shape, a list a pack can extend: the course of love, a good name earned, learning, an outsider finding a place, a wrong put right. A shape has stages, each recognised from beats:
- **The course of love:** meeting someone; growing fond; something in the way; an understanding.
- **A good name:** a stranger in town; a first kindness returned; trusted by one; trusted by the street.

The narrator notices which stage the player's own story has reached. It opens a new chapter when the stage changes, gives the chapter a title, and draws the day's line from those that suit the stage. The shapes are patterns taken from Shakespeare's plays, already the narrator's source. Nothing is forced: if the player's days go another way, the shape simply doesn't advance, and another shape can be recognised instead.

### 5. Memory in the telling

When the player meets someone a kept memory is about, the narrator can recall it in a line, such as “You remember the day she brought you what you'd asked for.” Only the player's own memories are used, and the line is shown once a day at most. The town's past enters the story only as the player hears of it.

### 6. Voice

The player's mood and nature colour the wording, never the facts. Low, the narration is sparer. In good spirits it's warmer. A prickly player's journal is blunter than a warm one's. The phrase files gain variants keyed by mood and nature, and packs can add their own.

### 7. The book of a life

The journal exports the player's whole story as a book. It has chapters by story stage, the day's lines, recaps and the moments that mattered, plain and illustrated as today. The printouts of played games the owner asked for come from this.

### 8. Ready for the adapters

Each passage carries its packet of facts: the beats, their events and the references the words rely on. A Phase 10 adapter can rephrase the packet. The terminal checks every claim against the packet and falls back to the offline text, as Phase 7 already decided.

## How mods build on it

A mod brings words and shapes, not a second narrator:
- the murder mystery can add an investigation shape (a body found; questions; a lie caught; a name spoken) and its own phrase variants;
- its found, solved and escaped lines become beats like any other.

Mod work that adds to the engine this way builds the foundation, which the owner approved (1 December 2026).

## Order

Steps 1 and 2 come first: everything else reads beats and their weights. Step 3 is the first thing a player will notice. Steps 4 to 7 can follow in order. Step 8 waits for Phase 10, but each step keeps its facts in packets from the start, so nothing needs redoing.

Each step gets its tests, its results here and a commit, as inner life did. The existing transcripts and journal exports must stay as they are until a step changes them on purpose, and each change is recorded.

## Questions for the owner

1. **When should the day be summed up?** Proposed: in the journal at the end of each day and when the player goes to sleep, plus a `story` command any time. It could also be the journal only.
2. **Chapter titles.** Proposed: plain titles from the stage, such as “A stranger in town” or “Something in the way”. An alternative is play-like “Act One: …” headings, or both.
3. **How often memories surface in play.** Proposed: at most once a day per person, only on meeting them. More often makes the past feel closer and the narration busier.
4. **Other people's stories.** Residents have beats too. Should the player be able to hear someone's story, by asking how their week has been? Proposed for later, after step 7. It is the same rules for everyone, but more words to write.
