# The narration engine: from events to a story

Status: planned 1 December 2026. The owner took every proposal and asked for Shakespeare's plays to be part of the foundation (see “Owner decisions”). Steps 1 to 7 are built (see Results). Step 8 waits for the adapters of Phase 10. The owner wants the foundation before more mod work, and named the narrator as unfinished (1 December 2026). Mod work continues only where it builds the foundation.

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

### 1. ~~Story beats~~ (built 1 December 2026)

The simulation turns the events a character knew into **beats**, the moments a story could be about:
- firsts: meeting someone, going somewhere new, being let into a home;
- turning points: a feeling strong enough to keep as a memory, a lie found out, a slip seen, a goal coming true, a death, an accusation;
- bonds crossing a line, told by what the character could feel or see rather than by a number: someone starting to smile at them, someone no longer taking their word;
- hopes: the mornings the player felt their goal's pull.

Each beat keeps the events it stands for, so it can always be traced. The first users are the developer chronicle, which can mark beats, and a test that every beat traces to recorded events the character knew.

### 2. ~~What mattered~~ (built 1 December 2026)

Each beat gets a weight from how strongly it was felt (the kept-memory strength), whether it touches the character's hope, and whether it's a first. The quiet stretches in between become a single line, such as “The morning passed quietly at the workplace.” This turns Phase 7's editing rule (checkpoint 12) into one rule for the journal, live play and recaps.

### 3. ~~The day in a few lines~~ (built 1 December 2026)

At the end of each day, the journal tells the day's most important beats in a short first-person passage. The same passage shows when the player goes to sleep, or on request (`story`). For example: “I met Wren Wickerby at the bookshop. Alder Teacombe told me a story that wasn't true, and I found out. I keep thinking about it.”

### 4. ~~Story shapes from Shakespeare's plays~~ (built 1 December 2026)

The story shapes are Shakespeare's plays, part of the base game (owner decision, 1 December 2026). Each play is a shape: a short list of stages, each recognised from beats, and the themes it needs. Shapes are a list a pack can extend. The narrator notices which play the player's days resemble, and how far into it they are. It opens a new chapter when the stage changes, titles it plainly from the stage, and draws the day's line from that play and stage. Nothing is forced: the plays are recognised, never scripted, and if the player's days go another way the shape simply doesn't advance.

Many plays fit what the simulation already does:
- **Much Ado About Nothing:** a lie told, believed and found out, then trust mended. This is the rumor and lie system.
- **As You Like It:** a stranger arrives in a new place and finds friends and love. This is the player's own arrival.
- **Twelfth Night:** affection that runs one way, and a mistake about who feels what. Affection here is already one-way.
- **A Midsummer Night's Dream:** loves crossed and uncrossed among a few people.
- **The Winter's Tale:** an old wrong, years passing, a reconciliation. This is the history before day 1.

With a mod's themes switched on, the tragedies wake up:
- **Hamlet** (death, so the murder mystery): someone close is killed, a suspicion, a test that catches the conscience (the slip of mystery step 8, “the play's the thing”), the truth named.
- **Othello** (death): a teller of lies poisons trust between people who cared for each other.
- **Macbeth** (death): ambition, and a crime that won't stay hidden, told from the culprit's side.
- **Romeo and Juliet** (death and the grown-up mod): lovers from households at odds (quarrels in the town's past), a secret bond, a tragic end.

So a mod layers a play on the foundation in three ways:
- it switches on the themes the play needs;
- it can arrange for the ingredients to exist, as the mystery already picks a victim and a culprit;
- it can add its own plays, stages and wording.

The narrator, beats and recognition stay the same for every mod.

### 5. ~~Memory in the telling~~ (built 1 December 2026)

When the player meets someone a kept memory is about, the narrator can recall it in a line, such as “You remember the day she brought you what you'd asked for.” Only the player's own memories are used, and the line is shown once a day at most. The town's past enters the story only as the player hears of it.

### 6. ~~Voice~~ (built 1 December 2026)

The player's mood and nature colour the wording, never the facts. Low, the narration is sparer. In good spirits it's warmer. A prickly player's journal is blunter than a warm one's. The phrase files gain variants keyed by mood and nature, and packs can add their own.

### 7. ~~The book of a life~~ (built 1 December 2026)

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

## Owner decisions (1 December 2026)

The owner took every proposal:
1. **The day is summed up** in the journal at the end of each day, when the player goes to sleep, and with a `story` command any time.
2. **Chapter titles** are plain, from the stage, such as “A stranger in town”.
3. **Memories surface in play** at most once a day per person, on meeting them.
4. **Other people's stories,** heard by asking how someone's week has been, come later, after step 7.
5. **Shakespeare is the foundation.** The plays are the base game's story shapes, and mods layer on them: Hamlet with the murder mystery, Romeo and Juliet with the grown-up mod (step 4).

## Results

### Step 1: story beats (1 December 2026)

- **The beats** (`internal/simulation/beats.go`). For any character, the simulation finds the moments their story could be about, from their own events, their notebook and their kept memories, and nothing else:
  - **Firsts.** Meeting someone (an introduction either way), going somewhere new (the workplace, a business or a home, not the street) and being let into someone's home, with who let them in.
  - **Turning points.** A feeling strong enough to keep (strength 2 or more), a rumor heard, a lie found out by checking with its witness (with who told it), a liar's face slipping, a death in town, their life goal coming true, and an accusation made or suffered.
  - **Hopes.** The mornings the player felt their goal's pull. These stand for a morning rather than an event.

  Each beat keeps the events it stands for. A first counts once. Memories from before the story belong to the town's past, not the story.
- **Shakespeare's ingredients.** These are the beats the plays will be recognised from (step 4). A rumor heard, then found out, is Much Ado. A first arrival and new places are As You Like It. A death, a slip and an accusation are Hamlet.
- **No new rules.** Beats read what's already recorded, so they need no content version, older towns have them as far as their rules recorded things, and the smoke hash is untouched.
- **Developer tool.** `go run ./cmd/sloptown beats -db PATH [-actor ID]` lists a character's beats with their day, time and events. A felt beat shows its hidden strength, so the tool is for developers. In a seed-42 mystery village where the player only waited, the player's story so far was the death and a morning's pull. A townsperson's story was their first visit to the workplace, the death, and meeting the worker and the porter.

Tests:
- **Simulation.**
  - Hand-made events and notes gave every kind of beat in order, each with its events. A second introduction and a second visit weren't new, someone else's introduction wasn't the player's, and a faint feeling and a memory from before the story weren't beats. Every hope had its morning's pull, and the accused had a beat of it too.
  - In a played mystery, the player introduced themselves to the culprit, asked about last night and accused them. Every beat traced to events in the history the player knew of, the death, the rumor and the accusation were there, and asking again gave the same beats.

  [Simulation checks](../../internal/simulation/beats_test.go)
- **Terminal.** The tool listed a townsperson's beats from a save and refused someone who isn't there. [Terminal checks](../../cmd/sloptown/preview_test.go)

The `go test ./...` suite (internal/simulation 307 s, with the mystery's 300-seed check), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 2: what mattered (1 December 2026)

- **Weights** (`internal/simulation/story.go`). Each kind of beat has a weight:

  | Beat | Weight |
  | --- | --- |
  | A hope come true | 8 |
  | A death; being accused | 6 |
  | Accusing someone; a lie found out | 5 |
  | A slip seen | 4 |
  | Meeting someone; being let in | 3 |
  | A new place; a rumor | 2 |
  | A morning's pull | 1 |

  On top of that:
  - A feeling kept about the same event adds its strength. It is told with that beat, not again.
  - A feeling kept on its own weighs its strength.
  - A beat that touches the character's life goal weighs three more, and the first of each kind two more.
  - What a goal touches is a new field of the goals list, `touches`, so packs can set it. The base goals: love and being liked touch meetings, being let in and kept feelings; trust touches rumors, lies found out, slips and accusations; learning touches new places and rumors.
- **Mattered.** A beat weighing 5 or more mattered: the day's recap (step 3) will tell it. Lighter beats stay in the story.
- **Quiet stretches.** Three hours or more without a beat, while the character was in the story, fold into one quiet moment. It records which part of the day it filled (a morning, an afternoon, an evening, a night, a day, or days) and where the character spent most of it, from where their own moves took them. A character who never moved spent it where they are. The terminal will word it in step 3, such as “The morning passed quietly at the workplace.”
- **Still out of sight.** Players see nothing new yet. The transcripts and journal are unchanged until step 3 puts the recap in them on purpose.
- **Developer tool.** `beats` now shows each beat's weight, whether it mattered, and the quiet stretches. In the seed-42 mystery village a waiting player's story was a quiet day, the death (weight 8, mattered), another quiet day and a morning's pull. A townsperson's story was their first workplace visit, a quiet day at home, the death, and meeting the worker (mattered) and the porter.
- **A save kept loading.** Adding `touches` to goals at first made saves from before it fail their canonical check, since an empty field was written out. It's now left out when empty, and a test holds it so.
- **No new content version.** Weighing reads what's recorded, so older towns, the base game and the smoke hash are untouched.

Tests:
- **Simulation.**
  - A first meeting for someone hoping for love weighed its kind, its novelty and the hope, and a second meeting the kind and the hope. A rumor weighed its kind and novelty. A death carried the feeling kept about it and wasn't told twice, and a kept feeling of its own weighed its strength.
  - A morning at the workplace and an afternoon into evening on the street folded into two quiet moments with the right parts and places, and each part of the day was named right.
  - A played day was in order with quiet stretches of three hours or more, and told the same twice.
  - An unknown beat in a goal's touches was rejected, and a goal without touches encoded as before.

  [Simulation checks](../../internal/simulation/story_test.go)

The `go test ./...` suite (internal/simulation 308 s, with the mystery's 300-seed check), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 3: the day in a few lines (1 December 2026)

- **What a recap tells** (`internal/simulation/recap.go`). For one town day, the simulation picks the quiet stretches and the beats that mattered (step 2), in order. If more than four beats mattered, it keeps the four weightiest. It names who each was with as the character would (“the worker”, “Alder Teacombe”), and where a quiet stretch was spent (“at home”, “on the street”, “at the workplace”). Weights and feelings' strengths stay hidden.
- **Its words** (`cmd/sloptown/recap.go`, phrases in `journal.en.json`). First person, past tense, one sentence a line: “I met Cedric Puddlefoot.”, “Word came that Alder Teacombe had died. It weighed on me.”, “The morning passed quietly at home.” A feeling kept about a beat follows it in a short sentence. A feeling kept on its own names who it was about.
- **Where it shows** (owner decision 1):
  - **The journal** looks back on each day that has ended, at the end of that day's chapter, before the next day opens.
  - **Going to sleep** looks back on the day being left: “You lie down and go to sleep. Looking back on the day: The morning passed quietly at home.”
  - **`story`**, any time, tells the day so far, or “Nothing much has happened today.”
- **Only in a town with a narrator** and a minute clock, so older journals and transcripts read as they did. No content version: recaps read what's recorded.
- **A fix from step 1.** Town days count from 1, and the mornings of a hope were counted one day too far, so the story could hold a pull on a morning that hadn't come. It now stops at the last event, and a test holds it.
- **Seed-42 village.** A player who went into the workplace and waited out the day read “Looking back on the day: The day passed quietly at the workplace.” Going into the workplace for the first time weighs too little alone to be told. With the murder mystery, the next day's story so far began “Word came that Alder Teacombe had died.”

Tests:
- **Simulation.**
  - A day with six beats that mattered told the four weightiest in order, with the quiet morning at home and the afternoon on the street. It left out a lighter beat and another day's.
  - A village's journal looked back once, opening the second day, and an hour into that day there was nothing yet to tell. An older town didn't recap.

  [Simulation checks](../../internal/simulation/recap_test.go)
- **Terminal.**
  - `story` first told that nothing much had happened. Sleeping at home after a quiet morning looked back on it, and after waking the day so far was told.
  - The journal looked back on day 1 before day 2 began.
  - Every kind of beat and every part of the day had words, a feeling followed its beat, and a sentence's first word was capitalised.

  [Terminal checks](../../cmd/sloptown/recap_test.go)

The `go test ./...` suite (internal/simulation 314 s, with the mystery's 300-seed check), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 4: story shapes from Shakespeare's plays (1 December 2026)

- **The plays** (`internal/simulation/plays.go`). Each play is a few stages. Each stage is reached by one of its beats coming after the stage before. A stage can ask for the same person as the stage before, as falling for someone you've met does. The base game has seven. Romeo and Juliet was added at the owner's request (1 December 2026):

  | Play | Stages | Needs |
  | --- | --- | --- |
  | Twelfth Night | A stranger in town; A new face; Fond of someone (the same person); An understanding | |
  | As You Like It | A stranger in town; New faces; A welcome; A place among them | |
  | Much Ado About Nothing | Idle talk; Found out; Trust mended | |
  | The Tempest | A strange shore; Tales told; Wiser | |
  | Hamlet | A death; Questions; The conscience caught; The truth named | death |
  | Othello | Trust given; Poisoned words; Lies laid bare; A death | death |
  | Romeo and Juliet | Two households; A secret bond (the same person); Parted (that person's death) | death |

  Each stage has its own line from its play, so the base list of daily lines is unchanged and no town's lines shift.
- **Which play.** The one the story has gone furthest into, by stages. On a tie it's the one the character's life goal names: love follows Twelfth Night, being liked As You Like It, trust Much Ado, learning The Tempest. Then the list's order. A play needing a theme its town doesn't have is never chosen. Goals gain a `play` field for this, and a pack can name its own.
- **In the journal.** A chapter opens at each stage reached, titled plainly from it (owner decision 2), after the day's date if the day is new: “Chapter 2 — A stranger in town”. From the morning after a stage is reached, about half the days open with that stage's line instead of the base list's. A day's line depends only on what was reached before it began, so days already told keep their lines.
- **A mod layers a play.** The murder mystery's death theme wakes Hamlet, Othello and Romeo and Juliet. Solving a mystery follows Hamlet to its end: a death, questions, the conscience caught by a slip or a lie found out, and the truth named. Romeo and Juliet follows only when the one who dies is the one the player grew fond of. A pack adds or changes plays with the new `plays` list, so the grown-up mod can deepen Romeo and Juliet.
- **Not yet.** Midsummer, The Winter's Tale and Macbeth need beats the story doesn't have yet: crossed affections, the town's past and the culprit's own deed. Shapes don't yet change the recap or the narration in play; that's for the voice (step 6).
- **Seed-42 village.** A player hoping for love who went into the workplace and waited two days reached Twelfth Night's first stage. The journal titled that chapter “A stranger in town”.
- **Developer tool.** `beats` opens with the play and the stages reached: “Play: Twelfth Night, 1 of 4 stages: A stranger in town”.
- **No new content version.** Plays read what's recorded, and they're in the journal only for towns with the narrator. Older saves have no plays list in their content and use the base one, and the smoke hash is untouched.

Tests:
- **Simulation.**
  - A first visit, a meeting and fondness for the same person reached three stages of both Twelfth Night and As You Like It. Hoping for love chose Twelfth Night, and hoping to be liked As You Like It.
  - Fondness for someone else held Twelfth Night back, so As You Like It went further and won. Beats out of order didn't advance Much Ado.
  - Hamlet's beats didn't make Hamlet in a town without death, and did in a mystery town. A stage counted only once its day was over.
  - Solving a played mystery reached all four of Hamlet's stages, and the journal opened a chapter for each.
  - After a first visit and four days, the journal had the stage's chapter, and the days opened by the play came only after the stage, with its lines.
  - A pack's A Midsummer Night's Dream was accepted. Seven kinds of broken play were rejected.
  - In a town with death, meeting someone, growing fond of them and their death followed Romeo and Juliet to its end. Another person's death didn't part them. Without death it was never chosen.

  [Simulation checks](../../internal/simulation/plays_test.go)

The `go test ./...` suite (internal/simulation 319 s, with the mystery's 300-seed check), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 5: memory in the telling (1 December 2026)

- **The rule** (`internal/simulation/remember.go`). When someone the player keeps a memory about comes into view, the turn recalls it in a line. It is the player's strongest memory of that person, at most once a day for each person (owner decision 3). Only the player's own kept memories of things since the story began count. The day each person was last recalled is kept in the save (`RecalledDay`).
- **Its words** (`journal.en.json`, `remember`), second person, as in play:
  - “You remember the day Wren Wickerby brought you what you'd asked for.”
  - “You remember the day the worker drew you into the talk.”
  - “You remember the story Alder Teacombe told you that wasn't true.”
  - “You think of Alder Teacombe, and that they're gone.”
  - There are also lines for a falling-out and a wedding, for memories from before the story, if the player ever has one.
- **Narration only.** Recalling changes no feeling and nobody else hears it. Telling a memory aloud (inner life step 6) still brings its feeling back.
- **Romeo and Juliet**, the seventh play, came with this step at the owner's request; see step 4.
- **Not in the journal yet.** The recall shows in play; the book of a life (step 7) can gather such moments.
- **No new content version.** Recalls read the kept memories, so only towns with them and with the narrator recall, and older towns and the smoke hash are untouched.

Tests:
- **Simulation.**
  - Seeing someone recalled the strongest memory of them, once that day, and again the next day.
  - Seeing another person recalled theirs, not one from before the story. Nobody but the player recalled.
  - The town restored, broken recall days were rejected, and an older town recalled nothing.
  - In a played turn, a memory of someone in view was told once, then not on the next turn.

  [Simulation checks](../../internal/simulation/remember_test.go)
- **Terminal.** Every kind of memory had words with the person's name. [Terminal checks](../../cmd/sloptown/recap_test.go)

The `go test ./...` suite (internal/simulation 319 s, with the mystery's 300-seed check), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 6: voice (1 December 2026)

- **The voices** (`internal/simulation/voice.go`). The player's story is told in one of five voices. Mood comes first, then nature:
  - **low**, in low spirits;
  - **bright**, in good spirits;
  - **blunt**, for someone prickly;
  - **warm**, for someone warm;
  - **plain** otherwise. The player starts in the middle of every trait, so plain until their mood or nature moves.
- **A day keeps its voice.** Each turn notes the voice the player's day is in, and the day's recap is told in the voice it ended in. That voice is kept in the save (`DayVoices`, only when not plain), so a day already told keeps its tone when the mood moves on. The story so far and the look back on going to sleep use the voice of the moment.
- **The words** (`journal.en.json`, `recap.voices`). Each voice words only what it changes and falls back to the plain words for the rest. The facts are the same in every voice:

  | Voice | A quiet morning at home | Meeting the worker |
  | --- | --- | --- |
  | plain | The morning passed quietly at home. | I met the worker. |
  | low | The morning dragged by at home. | I met the worker. |
  | bright | The morning passed pleasantly at home. | I got to know the worker. |
  | blunt | Nothing happened all morning at home. | Met the worker. |
  | warm | The morning passed gently at home. | I was glad to meet the worker. |

  The low voice also says “Alder Teacombe is dead.” and “It sat heavy on me.” The blunt voice says “Wren Wickerby lied to me.” and “The worker couldn't look me in the eye.”
- **Not yet voiced.** The live narration of each turn and the memories recalled on meeting someone are still told in one voice. The recap is where the voice is heard first.
- **No new content version.** The voice reads mood and nature, which towns with a narrator already have, and older towns and the smoke hash are untouched.

Tests:
- **Simulation.**
  - Low and good spirits set the voice before nature, a prickly or warm nature set it otherwise, and a middling one was plain.
  - A blunt day was kept, a plain end to the day dropped it, nobody else's voice was kept, and the town restored.
  - After a day had passed, the journal told day 1 in the voice it ended in.
  - A voice on day 0, an unknown voice and a voice for someone else were rejected.

  [Simulation checks](../../internal/simulation/voice_test.go)
- **Terminal.**
  - Every voice's words had plain words to fall back on. Each voice worded a quiet morning or a meeting its own way, a death in the blunt voice fell back to the plain words, and an unknown voice was plain.
  - The story so far was told in the low voice.

  [Terminal checks](../../cmd/sloptown/recap_test.go)

The `go test ./...` suite (internal/simulation 319 s, with the mystery's 300-seed check), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 7: the book of a life (1 December 2026)

- **The book** (`internal/simulation/book.go`, `cmd/sloptown/book.go`). The player's whole story, built from what they knew. It isn't every turn, as the journal keeps. Each day is told in a few lines (step 3), in the voice it ended in (step 6). The days are gathered into chapters by the stages of the play the story resembles (step 4), each chapter opening with that stage's line from the play.
  - **The title page** names the town and the play: “A stranger's days in a village of 10 on Honeysuckle Row, after Twelfth Night.”
  - **The first chapter**, “The story begins”, holds the days before the play's first stage.
  - **A day that passes through several stages**, as solving a mystery can, names them all: “A death · Questions”.
  - **The current day** is told “so far”. Days with nothing to tell are left out.
- **Reading and keeping it.** `book` reads it in play, and `export book` saves a text copy beside the game without overwriting one (`slop-town-book.txt`). The developer tool `go run ./cmd/sloptown book -db PATH [-actor ID]` prints a saved game's book: the printouts of played games the owner asked for.
- **Seed-42 mystery village.** After going into the workplace and waiting through the murder, the book read:

  ```
  The Book of a Life
  A stranger's days in a village of 10 on Honeysuckle Row, after Twelfth Night.

  Chapter 1 — A stranger in town
  “If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1

  Day 1 of spring, year 1
  The day passed quietly at the workplace.

  Day 2 of spring, year 1
  Word came that Alder Teacombe had died. The day passed quietly at the workplace.
  ```
- **Not yet.** The book is plain text; an illustrated edition with the journal's maps, and the memories recalled on meeting people (step 5), can join it later.
- **No new content version.** The book reads what the other steps already record, only in towns with the narrator. Older towns and the smoke hash are untouched.

Tests:
- **Simulation.**
  - Solving a played mystery made a book after Hamlet, in a town. It had a first stretch and then a chapter opening with Hamlet's death, with Hamlet's line.
  - Every day had lines, only the last day was so far, and the same game made the same book.
  - A town without the narrator had none.

  [Simulation checks](../../internal/simulation/book_test.go)
- **Terminal.**
  - A two-chapter book printed exactly as laid out, with a low day in its own voice, and an empty book said nothing had happened yet.
  - In play, `book` read the book and `export book` saved it. The developer tool printed a saved game's book.

  [Terminal checks](../../cmd/sloptown/book_test.go)

The `go test ./...` suite (internal/simulation 316 s, with the mystery's 300-seed check), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### After playing whole games (2 December 2026)

Playing three games through ([printouts](../printouts/README.md)) changed three things here:
- **Two beats.** `solved`, for naming the culprit, place and weapon rightly, weighs 8. It is the only way to reach Hamlet's last stage, “The truth named”, which a wrong accusation used to reach. `escaped`, for the culprit getting away after the last wrong guess, weighs 7 and names them.
- **Six moments.** A day's recap now tells up to six moments, enough for a day of investigation.
- **The weightiest, chosen properly.** With ties at the cut-off, the earlier beats used to win over heavier ones; now the six weightiest are chosen and then told in order.

### A readable terminal (2 December 2026)

The owner found the terminal hard to read. A tidy layout now arranges each turn's sentences (`cmd/sloptown/pretty.go`). What you did comes first. What you see and where people are is grouped by place, one bullet each, with the place dimmed in a terminal. Who you know is one line, and what went out of sight another. It's on in a real terminal, and `-pretty` turns it on anywhere. A new beat, `found-dead`, weighing 7, tells finding a body yourself. It reaches Hamlet's and Othello's “A death”, and Romeo and Juliet's “Parted”, as hearing of a death does. Content version 98 has the rest ([printouts](../printouts/README.md)).

The `go test ./...` suite (internal/simulation 329 s, 5 min 30 s in all), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

### Story pulls: the story leans on the town (owner decisions, 11 December 2026; after food and sleep and the terminal, with the plays: owner, 16 December 2026)

The owner found the stories too strict: a play only moves when its moments happen by chance, and nothing helps them happen. The narrator should influence people, never manipulate them, so the story comes out through what people choose to do. This changes the rule “Nothing scripted” above: a story shape may now pull, as a want, but never makes anything happen.

How it would work:
- **One story for the town.** The narrator picks the play the town's days most resemble, and the next stage it's waiting for. More than one story at a time could be an option later.
- **A want, not an order.** Townsfolk whose situation fits that stage get a want toward an action they could already take: someone who likes gossip to pass on a rumour, someone lied to to confront the liar. Each still chooses by their own nature and the seed, so some refuse more than others.
- **It grows slowly.** A pull starts weak after a few quiet days and grows each day the stage isn't reached, so the odds of following it rise. Anyone can still refuse.
- **Room to breathe.** Each stage lasts a minimum number of days before the next pull starts.
- **Ordinary actions only.** A pull leads to things like gossip, confronting someone, visiting or making up, never to violence or death, unless a mod's story needs it.
- **Balanced.** How strong a pull can get is to be tuned so it feels balanced. The starting proposal was never more than 3 in 4.
- **The player too.** The player can read their own pull as a line of narration, such as “You find yourself thinking about what Wei told you”, and chooses whether to follow it.
- **The player can shift the town.** The town's play is chosen from what happened, including what the player did. A rumour the player starts tilts the town toward Much Ado, and people start to feel pulled toward finding out the truth.
- **Hidden numbers.** How strong each pull is shows only in developer tools.

#### More than one story in a big town (owner request, 14 December 2026)

"One story for the town" above becomes one story per so many townsfolk. A small town keeps one; a big town runs several at once, by a ratio: one story for each seeded 40 to 80 townsfolk, so a town of 300 might have four to seven. Each story belongs to a part of the town: a street or neighbourhood, or a circle of people who know each other. Each picks its own play and its own stage. Two stories can touch when their people meet, and someone can be in more than one. The player's own story is whichever their days most resemble, and they can wander into others. Not built; it changes step 1 of the steps below.

**Order (owner, 14 December 2026):** outstanding narration work comes first. So this is next, after the bread and letters chains and bug collecting step 1 are committed. Then finishing the mystery mod ([murder mystery](murder-mystery.md), step 10), then the newspaper ([town news](town-news.md)).

**Built (14 December 2026)** (`town_story.go`):
- **How many.** A sized town keeps one story for each seeded 40 to 80 townsfolk, never more than it has streets. A village or a small town keeps one, saved as before, so nothing about it changes.
- **The parts.** The streets are put in a seeded order and shared out among the stories in turn. A story's people are those who live on its streets, and a story keeps its own plays and stages.
- **Moments.** A moment counts in the story of everyone in it, so when people from two parts meet, both stories go on.
- **Pulls.** Each person is pulled by their own part's story. The player is pulled by the story of the street they live on.
- **For developers.** `sloptown beats` shows each story with its streets.
- **Saved** as each part's plays, checked when a town loads.

`TestSeveralStories` (seed 42):
- a village keeps one story;
- the large town keeps 3, with 61, 71 and 23 townsfolk;
- going in somewhere started each person's own part's story and no other;
- a meeting between two parts moved both stories on;
- after six hours the developer lines show each story;
- the save restored.

Passed. The story and pull tests pass too.

Found: after six hours all three parts were in As You Like It. The base game has only four comedies to choose from, so the parts' stories look alike. That leads to the next item.

#### All of Shakespeare's plays (owner request, 14 December 2026)

"We should use all of Shakespeare's works; we might need that for cities that need multiple stories."

**Steps 2 to 4 built in the words push, 18 December 2026.** The rise to office came with the council in roadmap step 12 (built 21 December 2026). The plays supply themes and stages. No lines from them are spoken.

- The two people in a declined invitation can remember crossed affections. Neither learns a third person’s private feelings. The town’s past enters through someone actually telling a memory from before play. The culprit knows their own deed, and a witness still has to have seen the fall. Personal beats keep their event numbers.
- The 18 earlier shapes are joined by three comedies and romances, ten histories and seven tragedies, making 38. The histories use loyalties, rumour, help and reversals. The new tragedies require the death theme. The magic pack changes the existing midsummer play and supplies its own titles.
- In a large town a tie after weight, stage and arrival time is settled by the seed, part and play ID. Story pulls and the developer report use the same winner. A single story keeps its former order.
- The checks cover what participants knew, event sources, all the stages, the death gate, order-independent ties and an earlier arrival still winning. The first integration check caught missing stage titles. They now come from the catalog, with the pack’s titles in its voice.

**Original request.** The plays are public domain. Each becomes a story shape, as the seven are now: its stages, the beats that reach each one, its quoted lines and its themes (the tragedies need death). The work:
1. **The comedies and romances that fit today's beats**, so the parts of a big town can differ.
2. **New beats** for the plays that need them. Crossed affections for A Midsummer Night's Dream; the town's past for The Winter's Tale; the culprit's own deed for Macbeth; a rise to office for the histories, with the council ([council and care](council-and-care.md)).
3. **The histories and the remaining tragedies**, each under its theme.
4. **Parts pick differently.** When two plays tie in a part of town, the seed breaks the tie for that part, so neighbouring stories lean different ways.

**Order (owner, 14 December 2026):** steps 2 to 4 wait until [workplaces and the economy](workplaces-and-economy.md) is done, since it's foundation.

Checks (14 December 2026), with bug collecting, several stories, the quotes taken out, the eleven new plays and the map's name tags together: the full suite passed (simulation 3741s). Three tests that expected a Shakespeare quote were changed to expect none, and pass. The smoke hash was unchanged. Eighteen printouts changed, read through and recorded again: the map numbers and "Who's who" lines, no quotes, "look for bugs" in the menu, new chapter names, and people and seeded moments moved by the new story events.

**Step 1 built (14 December 2026).** Eleven more plays, from only the moments the game already tracks. Each has plain stage titles and no lines, and they go at the end of the list, so a tie still goes to the old ones:
- The Comedy of Errors: strangers, mistaken for someone else, words at cross purposes, all made plain.
- The Taming of the Shrew: a sharp first meeting, crossed words, a kindness, a match after all, all with the same person.
- The Two Gentlemen of Verona: old friends, a third between them, friendship strained, friends again.
- Love's Labour's Lost: a resolution, company after all, welcomed in, a year to wait.
- The Merry Wives of Windsor: gossip, a face that slips, neighbours compare notes, a laugh shared.
- All's Well That Ends Well: a hope, help given, owed thanks, ends well.
- Measure for Measure: someone taken in, talk of it, words with the one in charge, the truth owned.
- Pericles: far from home, kindness from strangers, hard times, found again.
- Cymbeline: a slander, doubt, the lie unpicked, forgiven.
- Troilus and Cressida: a promise, rumours from the other side, broken faith, bitter wisdom.
- The Two Noble Kinsmen: two friends, fond of the same one, rivals, a hard settling.

The play and story tests pass with 18 plays. In the large town on seed 42, after six hours, the three parts have begun most of the new plays. All three still lead with As You Like It, because the first hours bring the same kinds of moment everywhere: going places, meeting, being let in. Parts will lean apart as their days differ (rumours, help, lies). Step 4 (the seed breaking a part's ties) helps where they're level.

 The plays give the shape: people go through the movements of the story, as modern films, plays and books still carry Shakespeare's themes. The narration doesn't quote him. Real lines would read out of place and corny in an everyday town. Direct quotes belong only to an optional Shakespearean voice for the terminal, if that's tried later. There, lines from the sonnets and plays would make sense. The owner then asked for the quotes already in the base game to be taken out (14 December 2026). The journal itself may go later; that isn't decided. Making the terminal look, work and read beautifully comes first ([the terminal](terminal.md)).

#### Story pulls: the steps (planned 11 December 2026)

Food and sleep is done, and the owner chose story pulls next (11 December 2026). The rules above are the owner's. The steps:
1. **The town's story.** The simulation keeps one story for the whole town as things happen: the play the town's days most resemble, the stages reached and when, and the stage it's waiting for. It's built from town-wide moments (people meeting, a rumour told, a lie found out, a death, a welcome, a goal reached), counted once however many saw them, and saved with the town. A developer tool shows it. Nothing pulls yet.
2. **Townsfolk talk among themselves.** A pull may only lead to what people could already do, and townsfolk rarely start a conversation of their own today: they talk when the player does, at the second table, when a culprit confides, and when calling on the bereaved. When a townsperson who sought someone out finds them (step 12 of [food and sleep](food-and-sleep.md)), or two who like each other meet, they talk: news passed on, a rumour told on, a lie confronted, a remark about the eggs. Each by their own nature and the seed, by the same rules as the player's talk.
3. **Pulls as wants.** Each stage names the ordinary actions that would reach it. Townsfolk whose situation fits get a want toward one: someone who likes gossip to tell a rumour on, someone lied to to confront the liar, someone fond of another to visit them. A stage lasts a few days before any pull starts; then the pull starts weak and grows each day the stage isn't reached, never above three in four. Each person still chooses by their own nature and the seed.
4. **The player's pull.** The player reads their own pull as a line of narration, such as “You find yourself thinking about what Wei told you”, and chooses whether to follow it. What the player does counts toward the town's story like anyone's.
5. **The numbers, for developers.** How strong each pull is shows only in developer tools, so the balance can be tuned.

#### Story pulls step 1: the town's story (11 December 2026)

What was built (`internal/simulation/town_story.go`):
- **Town-wide moments.** Each turn, the simulation takes the moments others could see or hear of from that turn's events and new notebook entries: someone going into a place, two people meeting, someone let in, a rumour or alibi told, a lie found out, a face slipping, a confrontation or confession, a confidence, condolences, a death found, a goal coming true, the truth named. Private feelings aren't counted. A rumour heard by five people counts once.
- **Every play at once.** Each play the town allows goes on as its stages' moments come, in order, as a character's does, with “the same person” meaning one of the two people in the stage before. The tragedies only wake in a town with death.
- **The town's play** is the one whose stages were reached by the weightiest moments, by the story's weights (story.go); on a tie, the one gone furthest, then the one that got there first. The next stage is the one it waits for.
- **Saved** with the town as `TownStory`, checked when a town loads, and only in sized towns. Nothing pulls yet.
- **For developers.** `sloptown beats -db …` now opens with the town's play and the others it has begun: “Town's play: Twelfth Night, stage 2 of 4, "A new face", since day 2 of spring, 15:05; waiting for "Fond of someone"”, then “Also: Hamlet, stage 1 of 4, "A death"” and the rest.

Found trying it on the funeral game: the comedies open with going into a place, which happens in the first minutes, and reach “A new face” as soon as the player introduces themselves. Ranked by stages, the murder town's play came out as Twelfth Night, with Hamlet a stage behind, though the death is what the town's days are about. The owner chose ranking by weight (11 December 2026): each play keeps the kind of moment that reached each stage, and the moments' weights are added (a death 6, meeting 3, going somewhere 2). The funeral game now reads “Town's play: Hamlet, stage 1 of 4, "A death", since day 2 of spring, 7:00, weight 6; waiting for "Questions"”, with Twelfth Night, As You Like It and The Tempest at weight 5.

For the viewer (asked for in the [tile-view plan](tile-view.md)): the square view now says what kind of place the character is in (`place`: street, home, a business's kind such as graveyard, or inside), and marks the graveyard's gate and a grave with the details `gate` and `grave`, so the viewer needn't read the wording. `TestSquaresNameThePlace` checks them.

Tests: `TestTheTownsStory` plays a plain village (no tragedy begins) and two mystery towns (the death starts Hamlet when the body is found; the town's play is the weightiest; the story is saved and restores; an unknown play is refused).

Checks: the full `go test ./...` passed (simulation 1545 s). The smoke check printed the expected hash on both runs, unchanged. Every printout replays exactly as recorded, so none were re-recorded: the town's story shows only in `sloptown beats`.

#### Story pulls step 2: townsfolk talk among themselves (11 December 2026)

What was built (`seek.go`, `resident.go`):
- **A friend found, a talk.** A townsperson who goes to find someone they like (food and sleep, step 12) used to reach them and say nothing. Now, once within reach, they talk, by the rules two people at work together already keep (`pairConversation`, split out of the coworkers' talk): a rumour checked or corrected, a lie confronted, a rumour passed on, news told, what's on their mind, or how they are. While they keep each other company they may talk again, but not within the half hour.
- **Knowing each other.** Townsfolk don't introduce themselves to each other, so the coworkers' check that they recognise each other always failed between townsfolk. The seeker only goes to someone they like, so the talk doesn't ask for an introduction.
- **Only the seeker's own lines.** It's the seeker's turn, so the talk is only what the seeker says. The first full run caught the other way round: when the friend had the first thing to say, such as correcting a rumour, it was recorded as the seeker talking to themselves, and the town wouldn't load. The same goes for callers on the bereaved, who find them the same way.
- **Rare, as seeking is.** Seeking a friend is seeded, from 5 to 25 days in 100 by how outgoing someone is, so in eight town-days the test saw four talks, all asking how the other was. Step 3's pulls will give people more reasons to go.
- **Not yet.** Two friends meeting by chance on the street don't stop to talk, and a remark about the eggs isn't one of the things said.

Tests: `TestSeekersTalkWithWhomTheySought` plays eight towns for a day: seekers talk with whom they sought, nobody talks to themselves, the same two never again within the half hour, and each town restores.

Printouts: every printout was replayed, and all replay exactly. No seeker finds a townsperson in any of them, so nothing there changed.

Checks: the first full `go test ./...` failed in 18 mystery-town tests with “invalid last talk”, the seeker recorded talking to themselves; after the fix above, the full run passed (simulation 1570 s), and every printout still replays exactly. The smoke fixture isn't touched by this step.

#### Story pulls step 3: pulls as wants (12 December 2026)

What was built (`pull.go`, `outings.go`):
- **What a stage pulls toward.** The stage the town's play waits for names the moments that reach it, and four of them have an ordinary action behind them:
  - a rumour told: someone with a rumour to pass on goes to see a friend they'd tell it to;
  - a lie found out: someone with an unchecked rumour goes to see its witness;
  - a confrontation: someone who found out a lie goes to see the liar;
  - being let in: someone goes to visit a person they like.
  Other stages pull nobody: a death, a goal, the truth named, and a private feeling, which the town doesn't count.
- **A want, not an order.** The want is an outing to that person (seek.go), offered beside the day's other outings. The person still picks the outing by what presses most, may miss whom they went to see, and once there talks by the usual rules (step 2).
- **How strong.** Nothing pulls until a stage has stood a seeded 2 to 4 days. Then the pull starts at a seeded 5 to 15 in a hundred and grows a seeded 5 to 12 each day, never above three in four. The ranges are drawn per town and stage.
- **By nature.** A want that suits someone is followed a quarter more often: the outgoing telling a rumour, the curious checking one, the prickly confronting, the warm visiting. One that goes against them is followed half as often: the introverted telling or visiting, someone set in their ways checking, the easygoing confronting. It's still never above three in four, and the seed decides each day.
- **The same people.** A stage that asks for the same person as the one before (Twelfth Night's “Fond of someone”) pulls only toward, or from, the two people in it.
- **Not yet.** The player feels no pull (step 4), and the strengths show nowhere (step 5). No new content version: a sized town feels the pull from its next turn.

Found playing a town (seed 7) for ten days: the story stopped at Twelfth Night's “A new face”, met by the player and one townsperson. From day 5 the pull grew from 13 to 28, but only toward those two, and in that town no one fitted it, so nobody was pulled. On day 9, As You Like It reached “A welcome” without help and became the town's play. It then waits for a goal, which never pulls. Whether a stuck stage like that should give way to the next play with a pull the town can follow is for the owner to decide. Step 5's numbers would help judge it.

Played on to three weeks, at the owner's suggestion (12 December 2026): nothing more happened. As You Like It waited from day 9 to day 22 for “A place among them”, and no townsperson reached their goal in all three weeks, so a stage that only a goal can reach may never come. More time doesn't help.

Tests: `TestTheTownsPullGrowsSlowly` checks the rest, the weak start, the daily growth, the cap, that a goal or a finished play pulls nobody, and the chance by nature. `TestPulledTownsfolkSeekWhomTheyLike` checks that some townsfolk but not all are pulled toward someone they like, that the same-person rule holds, and that some choose the outing.

Printouts: every printout was replayed, and all replay exactly. None runs long enough for a pull to start.

Checks: the first full `go test ./...` hit go test's default ten-minute limit partway through the simulation tests; run again with `-timeout=45m`, as the phase 0 script does, it passed (simulation 1362 s). The smoke fixture isn't touched by this step.

#### Story pulls step 4: the player's pull (12 December 2026)

What was built (`pull.go`, `coordinator.go`, `cmd/sloptown/town.go`):
- **The same rule as anyone.** The player is pulled by the same wants, strengths and nature as the townsfolk (step 3), toward people they know: a rumour to tell a friend, a rumour to check, a liar to confront, or someone liked to visit.
- **A line of narration, once a day.** On the first turn from six in the morning when the pull is felt, the terminal prints a thought under the turn:
  - “You find yourself wanting to tell Wei what you heard.”
  - “You find yourself thinking about what Wei told you.”
  - “You find yourself thinking about the lie Wei told you.”
  - “You find yourself wondering how Wei is getting on.”
  It's a thought, never a task, and the player chooses whether to follow it. The wording is in the phrase table (`story-pull-*`), so a pack can change it. The day it was felt is saved with the player (`PullFeltDay`), so it isn't said twice.
- **What the player does counts.** The player's own moments already count toward the town's story like anyone's (step 1), so nothing changed there.
- **Not yet.** The journal doesn't keep the line: the journal is told later from saved events, and the pull depends on the town as it was that morning. How strong a pull is still shows nowhere (step 5).

Found playing the seed-42 village in the terminal for two weeks of waiting: no line came. A player who only waits meets nobody, comes to like nobody and hears no rumours, so no want fits them. That's the rule working: a pull needs something in the player's own life to lean on.

Tests: `TestThePlayerFeelsTheTownsPull` checks that the player feels the pull on some days and not all, not before six, once a day, as a thought about a visit; that a townsperson never reads a line; and that the mark is saved and restores.

Printouts: every printout was replayed, and all replay exactly. None runs long enough for a pull to start. The smoke check printed the expected hash on both runs, unchanged.

Checks: the full `go test -timeout=45m ./...` passed (simulation 2308 s, slower while a long town ran beside it).

#### Story pulls: goal stages pull toward people's own goals (12 December 2026)

The owner chose this after the three-week run (12 December 2026): a stage only a goal can reach, such as As You Like It's “A place among them”, should pull too.

What was built (`goal_pull.go`, `pull.go`):
- **Toward their own goal.** A goal stage gives each person still hoping a want toward an ordinary action that serves their own goal:
  - someone hoping to be well liked goes to see someone who doesn't like them yet, someone they like themselves first;
  - someone hoping to be trusted by the whole street goes to see a townsperson who doesn't trust them yet.
  The want works like the others: a seeded rest, a weak start, growth, never above three in four, followed more by the warm and less by the introverted. The player reads it as “You find yourself wondering how Wei is getting on.”
- **Love and learning pull nobody.** Partners are only set when a town is made, and nothing makes two people a couple later. Intellect grows only by reading and some work, and townsfolk don't go and read. So neither goal could follow from a visit, and for most townsfolk neither can come true at all.

Measured on the same town (seed 7) for three weeks: from day 11 the goal stage pulled 1 to 3 hopefuls a day, growing as it should, but no goal came true. The best any hopeful to be liked managed was one person liking them, of the three needed. Trust faded from four townsfolk to none by day 10, and that goal needs all 18. A visit is a talk, and a talk warms the one who is thanked, not the one who came, while liking fades a step every 12 hours. So the pull sends people, but a visit doesn't yet make anyone like or trust them. That is for the owner to decide (see below).

Tests: `TestGoalStagesPullTowardOwnGoals` checks that “A place among them” pulls toward goals, that the hopeful to be liked or trusted is pulled toward someone who doesn't like or trust them yet, and that love and learning pull nobody. `TestTheTownsPullGrowsSlowly` now expects Much Ado's “Trust mended” to pull toward goals.

Printouts: every printout was replayed, and all replay exactly. Checks: the pull tests passed. The full suite wasn't run, since nothing saved changed.

#### Story pulls: friendships that hold, and watchfulness (12 December 2026)

The owner approved three changes after the measurement above, and added a fourth (12 December 2026):
- **A visit warms the one visited** (`visit_warmth.go`). A talk while visiting someone, either having come out to find them or as a guest in their home, may make them like the visitor a step more, at most once a day for each visitor. It's up to the one visited: their readiness is a seeded 50 to 80 in a hundred, 20 more if they're warm, halved if they're prickly. The same goes for the player. The day each visitor last tried is saved (`VisitWarmed`).
- **Liking fades more slowly.** In a sized town a step of liking lasts a seeded one to two days for each person, instead of half a day (`affectionStepOf` in `fading.go`). Trust still fades a step a day.
- **Trusted by most of the street.** The goal now comes true when a seeded half to two thirds of the living townsfolk trust someone, not every one of them (`trustedShare` in `goals.go`). The words for the goal are unchanged.
- **Watchfulness** (the owner's addition). Prickly people warm to others slowly, so they get a strength: they're on their guard, and notice, hear and spot someone hiding as if a level sharper, so they're harder to sneak past. Warm people are trusting, and notice as if a level duller (`guard` in `trait_effects.go`). Each end of warmth now has a strength and a cost.

Measured again on the same town (seed 7) for three weeks: no goal came true, and the numbers matched the run before. Tracing it showed why. Of 13 outings that goal pulls sent people on, only one found whom they went to see. In the afternoon the seeker looks for someone off work at the workplace, “where the town gathers” (food and sleep, step 12), but in this town people spend their afternoons at home or a neighbour's. So the seeker finds nobody, gives up, and goes home, and the new rules hardly get a chance. The one pair that met daily had a prickly listener, whose readiness of 27 the seed's rolls never met, which is the rule working. Where a seeker looks is the owner's decision from step 12, so changing it waits for them.

Tests: `TestAVisitWarmsTheVisited` (a talk that isn't a visit warms nobody this way; a visit is marked, warms some and not all, never twice a day; the town restores) and `TestFriendshipsHoldAndWatchfulness` (liking fades a day or two a step, varying by person; watchfulness follows warmth; most of the street is enough, fewer isn't). `TestPerceptionStarts` now expects warmth to shift noticing.

Printouts: every printout was replayed. Three changed, each in who passes by during a wait and when: the funeral, the master and joining the law. Each still ends as before: the funeral as it did, the lesson on the second morning, and the player taken on by the police with nobody to arrest. They were recorded again from their unchanged scripts, and the master's summary now says Julia has gone indoors by about 8:35. Every printout now replays exactly. The smoke check printed the expected hash on both runs, unchanged.

Checks: the first full `go test -timeout=45m ./...` failed in three tests:
- `TestSympathyForTheGrieving`: a condolence call is a visit, and it warmed someone in raw grief, whom sympathy never warms. Now a visit doesn't warm raw grief either.
- `TestTheJournalLooksBack`: the merged journal fix (the look-back by parts of the day) split a quiet stretch running past midnight, leaving a piece of it in the next day's look-back. Now only a stretch within one day is split.
- `TestFamilyBonds` expected a family's liking to cool to its floor within three days, and a couple living apart to cool too. With liking lasting a day or two a step, and visits warming it, the test now checks that the floor holds.

After these, every printout still replays exactly, and the full run passed (simulation 1520 s).

#### Story pulls: seekers try the home (12 December 2026)

The owner's decision (12 December 2026): a seeker who doesn't find someone where they looked first may go on to their home, by a roll that depends on how close the two are.

What was built (`seek.go`):
- **The roll.** Not finding them where they looked, the seeker goes on to the person's home on a seeded 20 in a hundred, plus 15 for each step of liking or trust they hold for them, whichever is higher, never above 90. Once a day: missed at home too, they give up. The day they went on is saved (`SeekHomeDay`). It holds for townsfolk going to see a friend, the story's pulls, and callers on the bereaved alike.
- **A gap from step 2.** A seeker keeping someone company asked “What's been on your mind lately?” every minute when the other had nothing to tell. The half-hour check counts only talks that leave something in a notebook, and that question doesn't. Now a seeker speaks on finding someone, then once each half hour of the visit, counted from when it began.

Measured on the same town (seed 7) for three weeks: seekers found whom they went to see 26 times and missed 22, where before only 1 in 13 goal outings found anyone. Knocking at homes brought As You Like It's “A welcome” on day 2. Still no goal came true: the best anyone hoping to be well liked had was one person liking them, of the three needed. Each day the goal pull picked someone new from everyone who doesn't like them yet, so no one was visited often enough for the liking to hold.

Tried next: the goal pull going back first to people already warming to the seeker. Three weeks gave the same result, so it was dropped. The limit is in the numbers. Only one to three of the seven hopefuls are pulled on a given day, the town finds whom it seeks about once a day, a visit warms the one visited about half the time, and each step fades in a day or two. Being liked by three people at once means holding about nine steps of liking together, which visits can't. Tuning this waits for step 5's numbers.

Checks: the first full `go test -timeout=45m ./...` ran out of time in the 300-seed mystery check, while two three-week towns ran beside it. Timed alone, that check took 1257 s with this change and 1182 s without. Run again with nothing beside it, the full suite passed (simulation 2386 s).

#### Story pulls step 5: the numbers, for developers (12 December 2026)

What was built (`pull_lines.go`, `pull.go`, `internal/storage/journal.go`):
- **The pull today.** `sloptown beats -db …` now prints, under the town's play, one of:
  - “Pull: toward visit for "A welcome", 75 in 100 today (rested 3 days; started at 5, growing 11 a day, at most 75); 9 of 14 fitting follow today”, with “only with …” when the stage asks for the same two people;
  - “Pull: none yet; "Fond of someone" rests until day 5”;
  - “Pull: none; nothing pulls toward …”, naming the moments the stage needs;
  - “Pull: none; the play is told out”.
- **Everyone it fits.** Under a pull, a line for each townsperson it fits, and the player: the want, whom it would send them to see and from how many, their chance in 100 by nature, and whether they follow it today: “Kwame Blackwood: visit, to Ingrid Mensah (one of 1), 37 in 100, follows today”.
- **Hidden in play.** None of this is in the player's view. The player only reads their pull as a thought (step 4).
- **Shared with play.** The lines use the same rule the townsfolk and the player follow (`pullFits`), so what they show is what happens.

Tried on a saved game (seed 7): the beats tool printed the town's play and “Pull: none yet; "Fond of someone" rests until day 5”.

Tests: `TestThePullsNumbersForDevelopers` checks a resting stage, a pull with everyone it fits (the count of those following matches the lines), a play told out, and that the player's view holds no numbers.

Printouts: every printout was replayed, and all replay exactly; nothing in play changed.

Checks: the full suite above passed with this step in it.

Tests: `TestSeekersTryTheHomeByCloseness` (over 200 days, a stranger went on 68 times and a friend 179; never from the home itself; never twice a day). `TestSeekingLooksWhereSomeoneIsLikely` now allows going on to the home. `TestSeekersTalkWithWhomTheySought` caught the repeated question.

Printouts: every printout was replayed, and all replay exactly. The smoke check printed the expected hash on both runs, unchanged.

### The journal and the book read badly (owner notes, 11 December 2026)

Reading the large town's first day, the owner asked what the journal is, and found parts of it incoherent:
- **What the journal is.** It's the player character's own diary in the first person, built from what they saw, heard and did. It isn't the save: the save is the SQLite database, and the journal is told from it. The book (`book`) is the same life told short, by chapters and days.
- **“Chapter 2 — A familiar town”** opens in the middle of the day, after the walk to the café. It's the first stage of As You Like It, reached on the first visit to a place, and titled “A familiar town” for someone who lives here. Placed mid-day, with no reason shown, it reads as junk.
- **“Chapter 3 — Day 2 of spring, year 1”, then “I waited a while.”** The new day opens with a line from Hamlet and nothing of note.
- **The look-back is wrong.** “The day passed quietly at home”, after a morning at the café and the tailor's. **Fixed (12 December 2026).** The quiet stretch ran from the talk at the tailor's, 9:13, to 20:06. It filled no one part of the day, so it was named “the day”, as if the whole day had been quiet. Now a long stretch like that, after something earlier that day, is told by the parts of the day it filled (`rest_of_day.go`): the look-back reads “The afternoon passed quietly at home. The evening passed quietly at home.” A stretch from the start of the story is still a day. `TestQuietAfterAMorningOutIsntTheDay` checks both. Replayed the large town's first day and the base game.
- **Walks list everyone.** “I saw Kofi Kaur to the south.” and the like, a line for each person passed.

These should be fixed so the journal reads as a story. The owner will judge the printouts once the pieces are built, and doesn't want development slowed for this.

**Owner decision, 12 December 2026: the journal is last priority.** The terminal is the real record: the player scrolls back through it to see everything that happened, so making the terminal look good and read well comes first ([the terminal](terminal.md)). The journal and the book stay for now, since chapters by play “might be corny”, and will be looked at again later. Until then, no work goes into the notes above.

### Proposed: a Shakespearean voice (not built)

The owner asked whether the narration could sound like Shakespeare, as an option. It can, offline, as a voice setting beside the voices from step 6, chosen with something like `narration shakespeare`. It would rework the same lines in Early Modern English:
- **Rules for the everyday lines.** “You see the worker to the south.” becomes “Thou seest the worker, southward.” and “You wait.” becomes “Thou tarriest.” These are word swaps (you to thou, has to hath), and a phrase table for the sentence shapes the narrator uses.
- **Written lines for the moments that matter.** The recap's beats and the mod's lines, such as “Word came that {who} had died.” becoming “Ill news is come: {who} is dead.”, are written by hand in a phrase file, `journal.shakespeare.json`, as the English ones are.
- **Unchanged underneath.** Only the wording changes. Commands, the facts told and the plays' shapes stay as they are.

It's an option, never the default, since plain English is easier to read. It would be built after the depth work ([depth](depth.md)), unless the owner wants it sooner.

### Proposed: everyday exchanges that read naturally (owner note, 7 December 2026, low priority)

The owner read the opening of the seed-42 base-game printout (version 194) and found an ordinary exchange close to real but clumsy to read. What happened was simple: the player sees the porter, walks over and says hello. The player asks what's new, and the porter says not much. The player asks how things are going, and the porter says all right. Then the player goes into the workplace and the porter goes about their work. The terminal tells it like this:

```
> walk to the porter

You reach the porter. The painted door is now open.
  • Inside the workplace: the closed cupboard.
  • Beside you: the porter.
  • You notice Luis Moreau to the south, a familiar face (the greengrocer at the greengrocer's).

> hi porter

You say, “Hello.” The porter replies, “Good to see you again.”
  • You notice the worker in the workplace doorway, a familiar face.
  • To the north: the porter.
  • Luis Moreau goes out of sight.

> what's up, porter?

You say, “What have you seen around here?” The porter replies, “Nothing comes to mind.”
  • To the north: the worker.
What do you say?
  1. Hello.
  …
  11. You can reach me on 101 at the street phone.

> 4

You say, “Is there anything I can help you with?” The porter replies, “Not right now, thanks.”
What do you say?
  … (the same eleven choices again)

> 2

You say, “How are you holding up?” The porter replies, “Doing all right, thank you.”
What do you say?
  … (eleven choices, reordered)

> go into the workplace

You walk toward the workplace.
  • Inside the workplace: the workplace phone and the prep bench.
You reach the workplace doorway.
  • Outside on the street: the clerk, the guest, the mint planter, the worker, the porter, and the street phone.
  • Inside the workplace: the closed cupboard.
You enter the workplace.
```

What makes it read awkwardly:
- **The words don't follow what the player typed.** “what's up, porter?” becomes the formal “What have you seen around here?”. The replies are stock lines (“Nothing comes to mind.”, “Doing all right, thank you.”) that would fit any speaker in any mood.
- **Scene changes interrupt the talk.** Bullets about who came into view or left sit between the lines of one short conversation. Some state the obvious, such as “To the north: the porter.” right after greeting the porter.
- **The full menu comes back after every line**, eleven choices each time and reordered. A quick hello becomes a form to fill in.
- **The beats don't connect.** The narration never says that the porter saw the player coming, or that they go back to work when the player leaves. Walking in lists the whole street again, and the porter is part of that list.

**Owner decision, 8 December 2026:** build it in four steps, in this order, aiming at the target reading agreed for the seed-42 porter exchange:
1. Your words, their voice. **Done in version 216.**
2. Quieter scene notes during talk. **Done in version 217.**
3. A short menu after small talk. **Done in version 218.**
4. Connected beats: noticed coming, back to work, no street relisted on the way in. **Done in version 219.**

Direction:
- Word the player's line in the register they typed, and let the reply depend on the speaker's nature, mood and how well they know the player. The facts exchanged stay the same.
- Hold minor scene changes until the exchange pauses, and drop lines that repeat what the player already knows.
- After a short exchange, offer a short menu or a hint rather than every choice.
- Tell a short everyday exchange in one or two connected sentences, with the people's own small actions, such as a nod or going back to work.
- **Packs and mods can change how the game reads.** The voice of conversation and narration, including greeting style, reply wording and how much scene detail interrupts, should come from catalog rows a pack can replace or extend. A mystery pack can then read tense, a magic pack folksy, and a future Shakespearean voice could use the same mechanism. The simulation decides what happened, and the pack decides how it is told.

**Done in version 222:** packs can carry a voice for catalog lines, and the murder mystery and hedge magic packs use one.

Check this with the opening of the seed-42 base-game printout: the same commands should read like one ordinary moment.

### Walks without “takes a step” (7 December 2026)

Someone who keeps pace with the walking player is no longer told as “takes a step” on each leg. [Details](depth.md#walks-without-takes-a-step-7-december-2026)

### Found replaying the printouts (8 December 2026)

- **Walks don't retell what's unchanged** (version 223, `QuietWalks`). The terminal remembers each thing as last seen, and a walk doesn't list again something that comes back into view in the same spot and state. People are always told. [Details](depth.md#saves-reopen-after-passing-on-an-overheard-check-in-walks-dont-retell-whats-unchanged-version-223-8-december-2026)
- **An alibi is its own story line** (version 226, `BeatAlibi`): “{Who} told me where they'd been that night.”, not “told me something about someone else”. The hint under a short menu names the person as they'd be typed (“talk to the clerk”, “talk to Lina Rossi”). [Details](depth.md#last-night-ends-at-600-things-indoors-lie-on-the-floor-an-alibi-is-its-own-beat-versions-224-to-226-8-december-2026)
- **The workplace by its own name** (version 227, `Workplace`): a confectionery is never “the workplace”. **Grief's voice** (version 228): a mourner's small-talk replies are plain or brief, without a smile or wave. [Details](depth.md#the-other-printouts-played-again-apostrophes-the-workplaces-own-name-griefs-voice-versions-227-and-228-8-december-2026)

#### Story pulls: a long visit counts for more (12 December 2026)

The owner's decision: each half hour of a visit has its own chance to warm the one visited, instead of once a day (`visit_warmth.go`). `VisitWarmed` now keeps the tick each visitor last tried.

Three weeks on seed 7 gave the same result as before: no goal met, and the best hopeful to be well liked was liked by one person. A six-day trace showed why:
- **Hopefuls barely visit.** Only two townsfolk hope to be well liked. The pull fits both, but by nature their chance was 14 to 45 in 100, and in six days neither went looking for anyone or talked with anyone. Liking toward them fell 19 steps and rose none.
- **The whole town drifts apart.** Pairs where one likes the other fell from 35 to 27 in six days, and trusting pairs from 28 to 21. The town had 68 conversations in six days, and ordinary talk warms nobody: only a thank-you, being drawn in, or a visit does. Fading takes away more than this town life builds.

So goals can't come true until everyday life builds liking as well as fading takes it away. The choice of how is waiting on the owner.

Checks: `TestAVisitWarmsTheVisited`, `TestFriendshipsHoldAndWatchfulness` and `TestSympathyForTheGrieving` pass, and every printout replays exactly.

#### Story pulls: friendly talk warms too (12 December 2026)

The owner's decision: ordinary friendly talk can warm the listener (`chat_warmth.go`). Once a day for each speaker and listener, a friendly talk:
- renews the listener's liking for the speaker, so it doesn't fade that day (fading.go says liking fades "when nothing renews" it);
- and has a seeded 10 to 25 in 100 chance (20 to 35 if warm, half if prickly) to warm them a step.

A visit stays stronger and is handled by `visit_warmth.go` instead. Confronting, complaining, correcting, cutting in, a curt answer, a rumor, and questions about a crime are not friendly. Someone in raw grief or worn out by people isn't warmed. `ChatWarmed` keeps the day of each speaker's last friendly talk.

Three weeks on seed 7 still met no goal. Liking pairs settled at 26 from day 8, trusting pairs fell from 28 to 0 by day 10, and the best hopeful to be well liked had one person liking them. A four-day trace found why: the 18 townsfolk had only 4 conversations with each other, all between the same two people. The other 42 were the clerk with a guest and two people from the cast. Townsfolk work, shop, eat and walk past each other, but almost never talk, so there's little for friendly talk to warm, and nothing in daily life builds trust. The next step, townsfolk talking with each other, waits on the owner.

Checks: `TestFriendlyTalkWarmsToo` (6 of 54 friendly talks warmed someone, every one renewed, an unfriendly talk did neither), the visit and family tests pass, and every printout replays exactly.

#### Story pulls: townsfolk make small talk (12 December 2026)

The owner's decision: townsfolk free in the same place may stop for a short chat (`small_talk.go`).
- **When.** In each free minute out of the house with someone they could talk to within talking reach, a townsperson may start a chat. The chance is seeded at 50 to 100 in 1000 a minute, half again for an outgoing person and half for an introvert. If the other person isn't beside them, they walk over first and give up after three minutes. The same two don't chat again for a seeded four to eight hours. What they say is what two acquaintances say (`pairConversation`), and only what the starter says on their own turn counts.
- **Who they know.** Townsfolk start out knowing nobody but the player, so near neighbours (a house or two apart on the same street), coworkers, family, and anyone they already have liking or trust for count as known. A stranger may get an introduction instead, at half the chance. Townsfolk don't start small talk with the player yet.
- **Trust.** A friendly talk now renews trust as well as liking, so trust holds between people who keep in touch. Only deeds build it.
- **What the player sees.** Townsfolk small talk is heard and kept, but like the workplace's people chatting, it doesn't stop a wait (`long_wait.go`). The day's look-back notes it: "I heard Luis Moreau check in on Wei Bianchi. They said they felt fine."

Found on the way:
- Before small talk, townsfolk were free and near someone about 100 minutes a day across the whole town, and about two-thirds of their waking time was spent at home.
- No two townsfolk had ever met, and only adjacent people can talk, hence the walking over and the acquaintance rule.
- A chat could come back as the other person speaking, which put a talk to oneself into the save. The same guard as seekers' talk fixes it.

Printouts: town-42-large-first-day changed (two overheard chats in the look-back, one more brightened face) and was recorded again from its unchanged script. Every other printout replays exactly.

Checks: `TestTownsfolkMakeSmallTalk` (a day on seed 7: four chats and two meetings among townsfolk, no pair again within four hours, the save restores) and the talk, visit, wait and grief tests pass. The full `go test -timeout=45m ./...` passed (simulation 1669 s). The three-week measurement is running and goes in the next entry.

Three weeks on seed 7 with small talk: townsfolk had 2 to 7 chats a day among themselves and about one introduction a day. Liking pairs still settled at 26 from day 8 (the family floor), trusting pairs fell from 26 to 2 between days 7 and 10 and reached 0, and no goal was met. The best hopeful to be well liked had one person liking them. Townsfolk still go on only one outing a day and spend about two-thirds of their waking time at home, so they rarely share a place long enough to talk. The owner's idea is the next step: small trips in town for hobbies, and days off. The steep fall in trust around days 8 to 10 needs a look of its own.

#### Story pulls: hobby trips in town (12 December 2026)

The owner's idea: small trips in town to do hobbies, never out of town (`hobby_trip.go`).
- **When.** On each evening, at a seeded time from 17:00 to 19:30, a townsperson at home with nothing else on may go out. The chance is seeded per person at about 14 to 70 in 100, and is higher for the curious and the outgoing. Nobody goes while on shift, still on the day's outing, or grieving. Until a mystery's crime has happened, its victim and culprit keep to its plan instead.
- **Where.** Each hobby has its own spot in town, in front of one business and picked by the seed, so people who share a hobby gather in the same place.
- **What.** They stay a seeded 45 to 120 minutes, now and then practising, with free moments between for small talk. They are home by 21:00.
- **Seen once.** Someone who saw a person start practising a hobby doesn't note it again while they keep at it, within two hours. Before this, each new session printed "You see Caspian Osei practising yo-yo." again.
- **Grief remembers.** A mourner who greets someone with what they saw last night now comes back to the one they lost first. Busier evenings had pushed "At 19:19, I saw Pablo go out." out of the seed-28 witness's greeting.

Four days on seed 7: 7 of 18 townsfolk went out on an evening, all reached their spot, and the dancers shared theirs three or four at a time. Townsfolk talks rose to 5 to 12 a day. Townsfolk were still at home for 88% of their waking minutes, so the day's routine is the larger gap. Days off are the next step.

Three weeks on seed 7 with trips: townsfolk talks of 6 to 14 a day, but liking still settled at 26 pairs and trust reached 0 by day 13. No goal was met.

#### Story pulls: days off (12 December 2026)

The owner's request (`days_off.go`): everyone in a sized town has one or two free days in each seven, picked by the seed, so not everyone has the same days.
- **Off work.** On a free day, a worker doesn't go to work and plans the day by their needs like anyone else, as long as someone else at their place is working that day. So the police station always has a constable on, and a place's only worker keeps working until the town has a week with a quiet Sunday. A first try let both constables take day 1 off, and nobody stopped the fight in town-42-a-fight. The law always wins, so this rule fixes that.
- **A day out.** On a free day anyone, worker or not, goes out a second time in the afternoon (setting off between 13:00 and 16:30, seeded), once back from the first outing. Their visits last a seeded 60 to 150 minutes, not the errand's 10 to 30.

Four days on seed 7 with trips and days off: three or four townsfolk went out a second time each day, and talks among townsfolk rose to 9 to 18 a day. The share of waking minutes spent at home only fell from 88% to 86%, because ordinary days are still one errand of 10 to 30 minutes and only 2 of the 18 townsfolk have jobs (5 are children). The friendship numbers are the next question for the owner. Liking counts from level 3. A friendly talk warms someone 10 to 25 times in 100, and a step fades in one to two days, so a pair has to talk most days to climb. Family trust starts high and fades a step a day, while small talk doesn't happen at home, so nothing renews it. That is the steep fall around days 8 to 10.

Printouts recorded again (with hobby trips and days off together):
- town-42-base-game, town-42-magic and town-42-the-culprit-taken: two townsfolk practising nearby in the evening, seen once each, and Luis Moreau on his day off staying longer at the workplace;
- town-42-a-fight and town-42-taken-away: Luis Kowalski on his day off;
- town-42-large-first-day: with a changed script. Its café waiter and one tailor now have day 1 off, so the old script asked after people who weren't there. The player now looks around the empty café and talks with Esther Chowdhury at the tailor's.

Every other printout replays exactly. The seed-28 overhearing printout matches its committed form again.

Checks: `go test -timeout=45m ./...` passed after two tests were taught days off (a helper on their day off doesn't come in; a free day's afternoon outing brings a second homecoming and a longer visit). The smoke hash is unchanged. All printouts replayed.

#### Story pulls: family talk at home and warmer friendly talk (12 December 2026)

The owner's decision, after the three-week measurement above:
- **Family talk at home** (`small_talk.go`): small talk now also happens at home between people who live there, both at home. A guest in someone's home is still a visit, not small talk (`talkSpot`).
- **Warmer friendly talk** (`chat_warmth.go`): a friendly talk warms the listener a seeded 30 to 50 times in 100, up from 10 to 25. It is still more if they're warm and half if they're prickly.

In one day on seed 7, talks among townsfolk rose from 4 to 66, and 34 of those were family at home. Over three weeks on seed 7, there were 38 to 70 talks a day. Liking held at 26 to 31 pairs, against 26 before. Trust held at 25 to 33 pairs, where before it fell to 0 by day 13. Still no goal was met. The best hopefuls stay at 4 trusting them and 1 or 2 liking them: the people they live with. Being trusted needs half to two thirds of the street. Townsfolk still meet few people outside their home, so the next question is how acquaintance spreads beyond family and neighbours.

Printouts recorded again:
- town-28-overhearing: Leila Kowalski no longer slips when asked what she saw, because a slip is rolled on each event's place in the record. The "conscience caught" heading moves to chapter 3.
- town-28-talking: people on the last map moved.
- town-42-a-fight: one journal line about Luis Kowalski is gone.
- town-42-large-first-day: one passing look is gone.

Checks: `go test -p 1 -timeout=60m ./...` passed (simulation 2054 s), run one package at a time because the machine was short of memory. The smoke hash is unchanged, and all printouts replayed.

#### Story pulls: regulars (12 December 2026)

The owner's decision (`regulars.go`). Every 15 minutes, each townsperson out of doors or in a shop notes who shares their place within a short chat's reach, once a day each. After a seeded 2 to 4 such days for the pair, both ways, they're regulars:
- they know each other well enough to chat without an introduction (`knowsForTalk`);
- a friendly talk with a regular warms 10 in 100 more readily.

Homes don't count. In a city of 339 townsfolk, the looks around took a quarter of a second over six game hours.

Four days on seed 7: 11 regular pairs, 8 of whom had no other way of knowing each other. Over three weeks on seed 7, regulars grew to 106 of the 153 pairs. Talks, liking (29 to 31 pairs) and trust (25 to 33) stayed almost exactly as they were without regulars, and still no goal was met. Strangers could already be introduced, so knowing more faces didn't bring more talk. Most talk is now family at home, because townsfolk are out only about one waking minute in seven. Outside the home, a pair meets every few days, but a step of liking fades in one to two days, so liking for someone outside the home rarely gets past one or two steps. The fade rate, not the number of acquaintances, is what holds goals back. That question is for the owner.

All printouts replay exactly, unchanged.

#### Story pulls: slower fading of liking (12 December 2026)

The owner's decision: in a sized town a step of liking lasts a seeded 4 to 8 days, up from 1 to 2 (`fading.go`).

Three weeks on seed 7 with regulars and the slower fade: liking held at 33 to 39 pairs, against 26 to 31. Trust held at 24 to 33. Still no goal was met. Liking between people of different families fell from 7 pairs to 2 over the three weeks. A trace of six days showed why:
- 308 talks within families and only 56 outside them, among 42 pairs, most of which talked only once;
- 26 steps of warming outside families, leaving 19 pairs at one step, 21 at two and 5 at three or more.

People from different homes meet about once a week, so liking for someone outside the family climbs one or two steps and stops. The next lever is how often friends meet, not how fast liking fades.

Checks for regulars and the slower fade: `go test -p 1 -timeout=60m ./...` passed (simulation 1669 s). The smoke hash is unchanged, and all printouts replay exactly.

#### Story pulls: friends seek each other out (13 December 2026)

The owner's decision (`fondToSeek` in `seek.go`). In a sized town, anyone a townsperson is fond of outside the family, a step of liking or more, may be the one they set out to find that day. The fonder they are, the likelier. How many days that happens is a seeded chance by nature: 40 in 100 for the outgoing, 25 for those in between and 12 for introverts. On a free day the chance doubles, to at most 80. They go where the friend is likely to be, and may miss them, as before. Until now only someone already liked, at level 3, was sought, and outside families almost nobody got there.

Three weeks on seed 7 with everything so far:
- 5 to 9 townsfolk a day went out to find a friend;
- talks outside families rose from about 8 a day to 6 to 11, while family talk fell;
- liking held at 34 to 41 pairs, and liking outside families rose from 6 to 7 pairs to 9;
- **the first goal came true**: one hopeful became well liked on day 19.

Trust fell, from 30 pairs to 13, because people out seeing friends spend less time chatting at home with family. That's the next thing to look at.

Printouts recorded again:
- town-15-calling: on his last afternoon Arjun Walsh knocks on Clara Murphy's door instead of passing the player, so the player's wait until evening runs to evening and they sleep at night. The write-up was changed to match.
- town-15-joining-the-law: Ravi Chowdhury knocks on a door instead of passing by.
- town-42-a-fight and town-42-large-first-day: a few people the player used to pass are out seeing friends.

Checks: `go test -p 1 -timeout=60m ./...` passed except for two tests, which were taught that someone looking for a friend can go into the workplace or a shop: `TestTownsfolkVisitTheTown` and `TestADayAtWork`. Both pass on their own. The smoke hash is unchanged, and all printouts replay.

#### Story pulls: trust fades more slowly (13 December 2026)

Why trust fell from 30 pairs to 13 once friends went looking for each other: trust grows only when someone tells you about something you saw or heard yourself, and each step faded after a day. Over three weeks on seed 7 every account that checked out was within a family, at home, before friends went looking and after. Taking people out of the house cut talk at home from about 40 a day to 25, so family trust ebbed faster. It was already ebbing before, from 292 steps of trust to 199.

The owner's decision: trust fades as liking does, a seeded four to eight days a step for each person, apart from their liking (`trustStepOf` in `fading.go`). Distrust fades the same way, so a lie is forgiven more slowly too. The starting family bonds keep their first timer of a day, as liking's do.

Three weeks on seed 7 again:
- trusting pairs went from 29 to 38, against 29 to 13 before the change;
- steps of trust went from 286 to 324, against 286 to 105;
- liking was unchanged, and the well-liked goal still came true, on day 18.

Still open: no account outside a family checks out, because friends pass on what they saw apart. So the trusted goal can't come true outside a household; the best hopeful has four trusting them all three weeks. Letting a word check out between people who were at the same place is the next thing to consider.

Checks: `go test -p 1 -timeout=60m ./...` passed, every printout replays unchanged, and the smoke hash is unchanged. `TestFriendshipsHoldAndWatchfulness` now also checks the trust range, that it varies, and that it's set apart from liking.

#### Story pulls: shared events, and “Did you see that?” (13 December 2026)

Why no word checked out outside a family: in six days on seed 7, friends passed on 27 accounts. All were small doings by others, a door or someone sitting down, a median of 7½ hours old, and seen apart. Townsfolk out and about noted only 34 sights of people outside their family in two days, so friends at the café had nothing in common to tell.

The owner's decisions:
- **Shared events** (`shared_events.go`). A game of cards or a kickabout played to the end is noted by everyone who played and everyone who could see a player. A show was already noted by those who watched it (`hobby_show.go`). Shows and games can now be passed on like any other sight. A watcher says "I saw Hana and Ravi playing cards"; someone who played says "I played cards with Hana and Ravi", from the lexicon. When it's told to someone else who was there, it checks out and trust grows. Seen again through its last few turns, the same game is noted once.
- **“Did you see that?”** (`sawTogether` in `small_talk.go`). Two people who chatted and are still within talking reach may chat again sooner than the usual gap: after each person's seeded quarter to three quarters of an hour, if they've seen something since that they haven't mentioned, and within three hours of the chat. What they pass on is chosen as always: the latest sight.

Three weeks on seed 7:
- Liking outside families rose to 9–10 pairs; trusting pairs ended at 37, and steps of trust at 333.
- **Still no account outside a family checked out.** Shows and games are rare in this town: on most days nobody noted one, and never more than four notes in a day among the town's 18 townsfolk. So the rule works (`TestAGameBothPlayedChecksOut`), but there's too little for it to work on.

**Answered (owner, 24 December 2026, by the question tool): yes, light notes.** Each person keeps a short note of who they saw at each place that day, forgotten after a few days; when friends compare, matching accounts build trust and a mismatch raises doubt. The same for the player, in what they've seen. Next: what people see of each other where they meet, such as who was at the café this morning. That's needed before trust can grow between friends. It's for the owner to decide, because it adds a note for each person seen, each day.

**Built, 27 December 2026** (`seen_where.go`).
- **The notes.** Every 15 minutes, anyone in a shop, café or other place of business notes the people they know whom they see there, and from when until when. At most twelve notes each, forgotten after a seeded two to four days. Someone at their own work isn't noted, nor anyone on the street. The player keeps them too, and a close look at somebody says where they were last seen.
- **Comparing.** Under Tell, or between townsfolk on their own: "I saw Kai at the library this morning." If the other saw them there at that time, each trusts the other a step more. Once a day for each pair.
- **A false place.** The player can name another place, under Lie; a townsperson does on a day their denying side shows. Whoever saw that person elsewhere at the time says so and trusts the teller less. Anyone else believes it, and can find it out later like any lie. A true note never contradicts another.
- **Asked about someone**, people now say where they last saw them.
- **Not built:** a townsperson telling the player a note unasked, and doubt between two things only heard.

`TestWhoWasSeenWhere` (seed 42).

Printouts: town-28-talking was recorded again: one of the family chats again sooner, so Noah Kim is already beside the player when the script asks to talk to him. All the others replay unchanged, and the smoke hash is unchanged.

Checks: the full suite found 17 tests failing. In 16 of them, a save with a game in it wouldn't restore, because the save checker didn't know the new notes; it now checks that a game note names other people and not the owner. The other, `TestTownsfolkMakeSmallTalk`, now allows a second chat within the gap when it's “Did you see that?”. All 17 pass when rerun on their own, and every other package passed. The next full run comes with the next step.

#### Story pulls: faces seen where people meet (13 December 2026)

The owner's decision: out and about, people note who they see where they meet (`faces_met.go`).
- **What's noted.** The 15-minute sweep that finds regulars (`regulars.go`) also gives each person seen, once a day, a "face seen" event. Everyone at that place who saw them and knows them by name notes it. Strangers aren't noted, since they couldn't be named.
- **What's said.** A face is worth mentioning only to someone the speaker saw there in the same sweep: "I saw Wei Bianchi out and about", from the lexicon. When it's told to someone who was there, it checks out, as any sight does.
- **The player.** The player doesn't note faces yet, because their own view already lists the familiar faces around them. If the player's talk should offer these too, that's a later step.

What it costs and does, on seed 7:
- In four days there were 92 face events and 106 notes, 80 of them about people outside the family; 13 were seen by two or more at once. A save was 352 KB, with 14,798 events in all.
- Over three weeks, **one** account outside a family checked out, against none before. Trust overall was unchanged: 37 trusting pairs, 336 steps.

Why so little: people out and about rarely see someone they know by name at the same moment as a friend does. Outside families, the town's 18 townsfolk talk 5 to 10 times a day, and friends are seldom at the same place at the same moment as a third person they both know. Trust between friends needs either more of the town to come to know each other, or trust built another way, such as time spent together or help given. That's for the owner to choose.

Checks: `go test -p 1 -timeout=60m ./...` passed. Printouts: town-28-overhearing was recorded again. The new events change each event's place in the record, and Leila Kowalski's slip is rolled on that, so it comes back. All the others replay unchanged, and the smoke hash is unchanged. `TestFacesSeenWherePeopleMeet` checks:
- every face is noted by those who saw it and know the person;
- no face is noted twice in a day;
- some faces are seen by two at once;
- the save restores.

#### Story pulls: trust earned by time together and help given (13 December 2026)

The owner's decision: trust also grows from time spent together and from help given, not only from a word that checks out (`trust_earned.go`).
- **Time together.** Every 15 minutes, two people out and about who know each other and are within talking reach add the time to their count for the day. Once a person's own seeded threshold is reached, they trust the other a step more, once a day for each pair. The threshold is one to three hours; an hour longer for the watchful and an hour shorter for the warm, but never under 15 minutes. Time alone lifts trust only up to trusted; past that, it takes words that check out, or deeds.
- **Help given.** Whoever is helped, by someone bringing what they asked for or lending a hand at their work, trusts the helper a step more. Watchers already thought better of the helper (`reputation.go`).
- **The player.** The player counts like anyone. Their time near people they know earns trust both ways, and so does help they give or get.

Correction to the entries above: the town on seed 7 that these three-week runs use has 18 townsfolk, not about 200. The medium "town" size is small; "large" is 150 to 200.

Three weeks on seed 7 (18 townsfolk):
- Trusting pairs ended at 41 and steps of trust at 367, against 37 and 336 before. Two accounts outside a family checked out, on day 19.
- Only about three steps a day come from time together. At most five of the 18 are out of their homes at any one time, so there's little time together to count.
- **The trusted goal is still out of reach.** It needs a seeded half to two thirds of the town to trust the hopeful (`trustedShare` in `goals.go`), which is 9 to 12 people here, and the best hopeful had four all three weeks. Whether that share is right is the owner's call; it's a placeholder.

Checks: `TestTrustEarnedByTimeAndHelp` (in a large town, so there are real strangers) checks that:
- two who know each other earn a step each after their own time;
- strangers earn none;
- time stops at trusted, while the other person keeps rising the next day;
- help earns a step;
- the save restores.

Every printout replays unchanged, the smoke hash is unchanged, and `go test -p 1 -timeout=60m ./...` passed.

#### Story pulls: trusted by a quarter to a third (13 December 2026)

The owner's decision: the trusted goal comes true when a seeded quarter to a third of the living townsfolk trust someone, not half to two thirds (`trustedShare` in `goals.go`). The goal's words are unchanged. `TestFriendshipsHoldAndWatchfulness` and the goal tests pass, and every printout replays unchanged. It hasn't yet been measured over three weeks. The owner now wants towns of 150 or more for the real game, so the next measure should be a large town, not the 18 of seed 7.



#### Townsfolk start a conversation with the player (13 December 2026)

In a sized town, a free townsperson can walk over to the player for a word. In `small_talk.go` the player is an optional listener in the same seeded draw, including the same test for who knows whom and the half chance of an introduction to a stranger. The save checks allow a player as a listener and remember the time on both sides. The one hook in `goOverToChat` calls `openPlayerChat` in `player_chat.go` so the player chooses their own reply.

- Both must be in sight and within talking distance. Each step checks again. A walker can finish approaching before heading home. The same pair leave a seeded four to eight hours between openings. Other speakers give the player five minutes. Someone drawn to the player lingers twice as long and still leaves asking to walk out to the player.
- A single step, a plain wait or a short action can leave time for a chat. Travel, counted waits (including their last minute), waits until a time, longer tasks and conversations stay clear of new openings, as do sleep and custody. Passers-by can still interrupt a wait as before.
- A stranger introduces themselves. A familiar face can mention seeing the player practise a hobby, offer news they can actually tell, ask how the player is doing or say hello. The usual numbered menu puts the relevant reply first. A check-in stays open until answered. The player can also say something else, cancel or walk away.
- The draw uses the existing regulars test. Only townsfolk currently accumulate mutual days at a place. Repeated visits alone cannot yet make the player a regular. The regulars, faces and trust rules belong to the separate work on main.

Checks after merging main through `2256501` (faces seen where people meet)

- In the seed 42 village on easy, after going into the workplace and waiting one minute at a time, Lina Rossi came over on wait 91. In a resumed terminal session, Down, Down, Up and Enter chose “Hello.” Leaving for the street worked from the next prompt. In a large town on the same seed, ten walks eleven steps south and back on Honeysuckle Row drew no unsolicited chats in 220 steps.
- Replayed all 18 printouts from their scripts and read `town-42-base-game` through. All matched exactly, including the updated `town-28-overhearing` from main. None needed recording again.
- The README smoke command `./sloptown -seed 42` gave `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5` twice.
- The first three-week courtship run (seed 7) found no couple among the six hopefuls. Each plain wait made the player available for company. The test now uses counted waits to measure courtship among townsfolk over the same three weeks. Nora Lopez and Mei Cohen found each other on day 17. The success condition and courtship rules are unchanged.
- Ran the packages serially with `go test -p 1 -timeout=90m`. The run stopped during the 300-seed check. Resumed the 128 simulation tests without a recorded pass, including the corrected courtship test, then ran the remaining packages. All 1,035 top-level simulation tests had a passing result across the two runs, checked against `go test -list`. All other packages passed or had no tests. `go vet -p 1 ./...` passed.

### Feelings worded by where they come from (owner request, 15 December 2026; first piece built)

The owner: "is sad or down mood always reading the same? … we should have all the emotional states. We don't have to change any game mechanic, just buckets to put words in. The mood depends on what emotion table it comes from."

**Now:** each shown feeling has exactly one line. Low mood is always "You feel low.", good spirits always "You're in good spirits.", irritation always "You're irritable.", whatever caused it and whoever feels it.

**The change: words only, no mechanics.** Mood and every feeling work exactly as now. What changes is which words show:
- **A bucket for each emotional state.** A full range of states, each a list of lines in the catalog: on the low side sad, lonely, ashamed, frustrated, anxious, weary, flat, grieving; on the good side content, cheerful, warm, proud, at ease, buoyant, relieved. Packs can add states and lines, tagged as [richer words](richer-words.md) tags its words.
- **The state comes from what's in the character's head.** Low mood reads as the feeling that pushed it there, read from what's already kept, with nothing new saved:
  - embarrassment: ashamed;
  - being talked over: frustrated;
  - worn out by people: weary;
  - company long unmet: lonely;
  - a loss: grieving;
  - nothing in particular: plain sad or flat.

  Good spirits read the same way: pleased after a kindness is warm, after good company cheerful, after relief at ease.
- **How strongly it shows.** A mood at its deepest (−3 or +3) draws from stronger lines than one at −2 or +2.
- **Seeded variety.** Which line in the bucket is a seeded pick for each person and moment, leaning on their nature, as every emotion varies by seed and nature (owner rule): a prickly person's low reads blunter, a warm one's softer. The same feeling twice in a row doesn't repeat the same line.
- **Everyone, not only the player.** How others show it (a face, a sigh, a short answer) uses the same states, as things seen rather than felt, so a townsperson's low can read as weary or ashamed too.
- **Where the words appear:** the scene's feeling lines, the journal's "I felt …" lines, and the day's recap. The voice ([step 6](#6-voice-built-1-december-2026)) still colours the telling around them.

**When:** narration-engine work comes before other features (owner, 14 December 2026), so this comes right after the current clean-up piece and its full check.

**First piece, built (15 December 2026): the player's own mood** (`mood_words.go`).
- **Thirteen states with 50 lines,** each line in the catalog in two forms: the scene's ("You feel like a fool.") and the journal's ("I felt like a fool."). The low states are grieving, ashamed, frustrated, weary, lonely, anxious, sad and flat. The good states are warm, at ease, cheerful, content and buoyant. The old two lines are still among them: "You feel low." is one of sad's, and "You're in good spirits." one of cheerful's.
- **Where the state comes from,** checked in this order, all from what's already kept:
  - low: mourning someone (grieving), embarrassed (ashamed), talked over (frustrated), worn out by people (weary), wanting company or family (lonely), focused nerves (anxious); otherwise sad or flat, a seeded lean by warmth;
  - good: pleased (warm), relief (at ease), seated in company (cheerful); otherwise buoyant at +3 and content at +2.
- **Which line:** at −3 or +3 the deeper lines, otherwise the milder ones. Prickly people (warmth 1 to 3) get no soft lines and warm people (8 to 10) no blunt ones. The pick is seeded for the person, the state and the day. Days alternate between a bucket's even and odd lines, so the same line never shows two days running.
- **The terminal** tells the mood when its words change as well as when it starts or ends. So low after embarrassment that turns to plain sadness is told twice. The journal finds each line and puts it in the first person.
- **Played live:** the hedge-magic printout's script on seed 42. Telling Yuki Thistlewood what you'd seen gives "You feel a small glow of pleasure. You're glad of the people around you.", then "You're in a chatty mood." as the glow fades among company. The journal reads "I was glad of the people around me."
- **Not yet:**
  - a "proud" state, which needs something kept that says a person did well, and nothing does yet;
  - word slots inside the lines ([richer words](richer-words.md)).

**Second piece, built (16 December 2026): how others show their mood** (`mood_words.go`).
- **The same thirteen states, shown by what can be seen,** never named (the faces rule): "Hana Osei rubs at tired eyes." for weary, "Marcus Kaur glances about, quick and wary." for anxious, "Arjun Farah looks bright-eyed and full of plans." for buoyant. There are 47 lines in the catalog, at least three for each state and more for the good states seen most.
- **Some keep it in:** seeded for each person and state, 30 in a hundred, or 55 for the careful. A fresh face (flushed, set jaw, smiling) or grief shows first, and the mood only where neither does. Which look shows is seeded for the person, the state and the day.
- **Told quietly.** The look is in the scene, so `look` lists it. The terminal tells someone's mood once, and again only if it swings from good to low or back. It tells at most two moods a turn, and the rest come out over later turns. On the base game's script (large town, seed 42) that's 29 lines in 905. A first try that told each change gave 71, since people flicker between content and cheerful as they sit and stand.
- **Seen in play:** most of the large town is in good spirits by midday. That's how mood runs now, not the words. Worth watching when food and sleep come in.

**Third piece, built (16 December 2026): the day's recap.**
- **Each feeling in the recap has four wordings,** where it had one, both after a beat ("It rankled.", "It got under my skin.", "It needled me.") and about someone ("{Who} tried my patience."). That's 24 new lines in the catalog.
- **Variants, a general rule** (`variant.go`): a phrase's other wordings sit under its id with -2, -3 and on, so a pack can add or replace them in its own catalog. The caller gives a seeded pick. This is how the conversation lines will vary next ([richer words](richer-words.md)).
- **The pick** is seeded for the person, the day and the line, so a replay reads the same and two people's recaps of the same day differ. The voices' own lines (bright, low, blunt, warm) still come first where there is one.

## The owner's answers (14 December 2026)

- **Noticing who else was there:** yes. People notice who else was where they were, such as who was at the café this morning, as the base for trust between friends.
