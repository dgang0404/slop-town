# Difficulty (owner's design)

Status: recorded 29 November 2026 from the owner's description, with a place to live and a history in town added on 30 November 2026. The save rules, the real-time limit and easy's history in town are built; see “Results”. The other starting resources are not. Difficulty sets the player's starting resources and how saving works. It does not set personality: introverted and outgoing are different ways to play, not easier and harder ones ([group talk decision 7](group-talk-feelings.md#later-the-same-day)).

## The levels

| Level | Starting resources | Saving |
| --- | --- | --- |
| Easy | A big, nice house (built; see “The house”) and good belongings. Strong, with high endurance and high intellect. Plenty of money. People in town know who you are: you have a history there. | Several save slots. You can go back to an earlier slot. |
| Medium | Normal resources. You rent an apartment (built; see “The apartment”). The workers know you, and you know them. | Save slots, as on easy. |
| Hard | Normal resources, but you live in a van (built; see “The van”). Nobody knows you yet. | No take-backs. There is one save, and every session continues it. You can't go back to an earlier point. |
| Super hard | Fewer resources than the townspeople. You stay in a resident's basement, down on your luck (built; see “The basement” and “Whose basement, and why”). Only your host knows you. | As hard, plus a real-time limit of one minute per command. |
| Super duper hard, super duper duper hard, super duper duper duper hard | As super hard. | The limit drops ten seconds a level: 50, 40, then 30 seconds. Thirty seconds is about as fast as a person can reasonably respond. |

## A place to live and a history in town

The owner added these on 30 November 2026. They make the difference between the levels about resources and familiarity, not personality.

- **A history in town.** On easy, people in town recognize your face and know who you are, and you know them. You have some history there already. On medium the workers know you (owner decision, 30 November 2026), so familiarity steps down a level at a time. From hard up you arrive as a stranger, and every acquaintance has to be made by introducing yourself.
- **A place of your own.** Every level has somewhere to live. On easy it is a big, nice house. On the harder levels you still need a place of your own, but it isn't a house. The owner set them on 30 November 2026: medium is an apartment, hard a van, and super hard and the levels above it another resident's basement.

## The real-time limit

On super hard and above, each prompt has a countdown. If time runs out, or the command isn't one the game understands, a `wait` is entered automatically and the terminal is cleared. The result is saved over the last save like any other turn. The owner confirmed on 29 November 2026 that the countdown is only a terminal timer for the player's response. It has nothing to do with town time: a `wait 30` or a long action still takes its usual minutes once it is entered. The limit belongs in the terminal (`cmd/sloptown`): the simulation only ever sees the `wait` it submits, so the same rules still apply to everyone and a replay doesn't depend on the clock on the wall.

## What exists today

- **Saves.** Each `-db PATH` file is a save, and one file can hold several timelines with `-timeline NAME`. That is close to save slots already. `checkpoint` and `replay` can check a timeline from an earlier point, but nothing yet lets a player continue from an earlier point.
- **Journals.** A journal is rebuilt from a timeline's own events, so separate slots keep separate journals without extra work.
- **Resources.** Endurance exists as a trained level. Strength, intellect, charm, coordination and perception now start higher on easy and lower on the hardest levels (6, 5, 4, then 3). Belongings and money don't exist yet, so the rest of the resource column waits for those systems.

## Open questions for the owner

1. ~~**Names.**~~ Settled on 30 November 2026: easy, medium, hard and super hard (one minute), then super duper hard (50 seconds), super duper duper hard (40) and super duper duper duper hard (30). See “Level names”.
2. ~~**Going back on easy and medium.**~~ Answered (owner, 16 December 2026): like normal saving, with different save slots. That's what's built: `save as NAME`, and opening a slot goes back to it.
3. ~~**The timer and free commands.**~~ Answered on 14 December 2026 (below): one free action a turn on hard and above, which doesn't restart the countdown; unlimited on easy and medium. Built on 19 December 2026.
4. **Hard.** Can a hard player still start a completely new game in a new file, as long as they can't go back within one?
5. ~~**Who knows you on medium.**~~ Settled on 30 November 2026: the workers know you on medium.
6. ~~**Where you live on each level.**~~ Settled on 30 November 2026: medium an apartment, hard a van, super hard a basement. The basement's host knows you, and whose basement it is and why you're there are procedurally generated (see “Whose basement, and why”).

## Difficulty in parts (owner, 15 December 2026)

For multiplayer, and the slop city most of all, one level for everyone doesn't work: players want some of easy and some of hard. So difficulty comes apart into its parts. The named levels stay, as presets that set every part at once. Not built.

**Set by the server, the same for everyone** (one shared world can't differ):
- no take-backs: one save, no `save as`;
- the time limit on each prompt (already in [big town](big-town.md), "The server");
- how often work and the supply chains go wrong;
- whether people can die;
- which packs are on.

**Each player's own:**
- where they start, and their history: known or a stranger; a house, a flat, a van or a basement;
- their starting stats;
- a default mentor ([mentors](mentors.md));
- the notes after each command, and the quick commands;
- fast travel;
- how often their own work goes wrong ([how a shift plays](workplaces-and-economy.md)).

**Single player gets the parts too,** under "Choose everything" in the new-game menu ([release and tools](release-and-tools.md), G1). A player can start as a stranger but keep take-backs and no time limit, for example. The same seed and choices still make the same town.

## Results

### Save rules (29 November 2026)

The owner asked for the save rules first. `-difficulty easy|medium|hard|super-hard` chooses the level when a save is created, and the save keeps it (`Workplace.Difficulty` in `internal/simulation/difficulty.go`). Medium is the default and is saved as nothing, exactly as every older save, so older saves read as medium and the pinned replay digests didn't change. An unknown level is refused when creating a save, and validation rejects one in a save. Like the other setup flags, `-difficulty` on reopening an existing save changes nothing. The scene carries the level so the terminal can apply its rules.

The rules live in the terminal (`cmd/sloptown/saves.go`), with the copy in storage (`CopySave` in `internal/storage/copy.go`, using SQLite's `VACUUM INTO`):
- **`difficulty`** says the level and how saving works on it. It takes no game time.
- **Easy and medium: save slots.** `save as NAME` writes a copy next to the save, for example `town-before-walk.sqlite` beside `town.sqlite`, and never replaces an existing file. Opening the copy with `-db` goes back to that moment. It has its own clock and journal, and the main save carries on unchanged. `saves` lists the copies. This answers open question 2 for now: a player goes back only to copies they kept, not to any earlier moment.
- **Switching slots during play (C8, built on terminal, 19 December 2026).** In an easy or medium game with `-db`, choose Saved games to keep a numbered copy, play on from one or return to the original. The equivalent typed commands are `save as slot-1`, `load slot slot-1` and `load original`. Continuing a copy saves further play in that copy. Copying from a slot still puts the new copy beside the original. The map refreshes on loading. Short tests covered independent clocks, a missing slot, punctuation in the file name and the hard level’s refusal.
- **Morning copies (owner, 27 December 2026; `cmd/sloptown/mornings.go`).** On easy and medium the game keeps a copy of itself each town morning, once the player's up, and holds on to the last three. `go back to this morning`, `go back to yesterday morning` or `go back to 2 mornings ago` puts the game itself back, so that's what opens next time too. What was being played is kept first as an ordinary copy (`before-going-back-1`, the last three), and the morning's copy isn't used up. They're under Saved games, and `how to play going back` explains saving and loading. None from hard up. Not for multiplayer, where the town is other people's too.
- **Hard and super hard: no take-backs.** `save as` and `saves` are refused, and no copy is made. Every visit to the save carries it on. Starting a new game in a new file is still possible (open question 4).
- **A visit without `-db`** isn't saved, so it can't be copied, and the terminal says so.

Results:
- **Medium.** In a seed-42 practice save, `save as before-walk` after one wait made `town-before-walk.sqlite`. A second copy with the same name was refused, and `saves` listed it. The original went on to tick 3 while the copy stayed at tick 1, so saving took no game time. Playing on in the copy reached tick 2 and left the original exactly as it was. Reopening with `-difficulty hard` still showed medium, and a name with spaces was refused. [Terminal tests](../../cmd/sloptown/saves_test.go)
- **Hard and super hard.** `difficulty` described no take-backs, `save as` was refused, no file appeared, and the level survived reopening.
- **Simulation.** Each level was saved and restored, medium as nothing. A raw `medium` or an unknown level in a save was rejected. [Simulation checks](../../internal/simulation/difficulty_test.go)

Not yet: copying a hard save file outside the game isn't prevented, and the starting resources for each level.

The `go test ./...` suite (internal/simulation 1028 s, run with `-timeout 45m`) and the seed-42 smoke command passed for the save rules. The smoke hash repeated unchanged.

### The real-time limit (29 November 2026)

Super hard and three harder levels now have a limit for answering each prompt: `super-hard` 60 seconds, then `super-hard-50`, `super-hard-40` and `super-hard-30`. The level names are placeholders until the owner names them (open question 1). All four have no take-backs. `ResponseSeconds` in `internal/simulation/difficulty.go` gives the limit; the timer itself is in the terminal (`cmd/sloptown/timer.go`), as the owner said, and never touches town time.

- **Running out.** Each prompt starts the countdown. If nothing is entered in time, an interactive terminal is cleared, “Time's up.” is shown, and a one-minute `wait` is entered and saved like any other turn. Anything half-typed, or a numbered choice in progress, is dropped.
- **A command that isn't real** also becomes a wait: “That isn't something you can do, so you wait.” On the other levels it still costs nothing.
- **Long waits and long actions** take their usual minutes once entered. The countdown is only for the player's answer, so a `wait 30` runs on without one, stopping early only for the usual reasons.
- **Commands that take no game time,** such as `journal` or `help`, are answered at once and leave the countdown running (19 December 2026). It starts again when something happens, or once a turn when a question such as what to say is opened.
- **Both kinds of input** are covered: typed or piped lines arrive on a channel the prompt can stop waiting for, and the arrow-key reader gives up the same way.

Results:
- **Running out.** With the limit shortened to 20 ms for the test, a super-hard save that received no input for 150 ms showed “Time's up.” several times, and the saved clock advanced exactly one minute per timeout. [Terminal tests](../../cmd/sloptown/timer_test.go)
- **During a choice.** After `talk to porter` listed its lines, running out of time dropped the choice, so a late “1” was no longer an answer and became a wait.
- **Unknown commands and long waits.** On `super-hard-30`, “dance a jig” became a wait. `wait 30` then ran as an ordinary long wait, with no timeout while it ran; it stopped early for the workers' introductions, as long waits do. `difficulty` named the 30 seconds. On hard an unknown command still cost nothing.
- **Arrow keys.** The key reader returned on timeout with nothing entered, and without a limit it finished a line as before. Clearing touches only an interactive terminal, never piped output. These tests also passed under the race detector. Super hard wasn't tried in a live interactive terminal here, because the test machine has none.

The `go test ./...` suite (internal/simulation 1014 s, run with `-timeout 45m`) and the seed-42 smoke command passed for the real-time limit. The smoke hash repeated unchanged.

### A history in town (30 November 2026)

On easy the player now starts with a history in town (`KnownBefore` on each person, in `internal/simulation/known_before.go`). When an easy town is created, everyone in it knows the player and the player knows everyone. It works exactly like an introduction in both directions made before the story began, so every rule that depends on recognizing someone treats it the same way for residents and the player:
- They greet the player with “Good to see you again.”
- Contacts can be exchanged straight away.
- The player counts as familiar company at the table, which makes people there readier to speak.
- Workers don't introduce themselves to someone they already know, and an introduction to someone who knows you already adds nothing.

The player sees “You know the porter from around town.” where an introduction would say “You recognize the porter from their introduction.”. `journal people` lists everyone with “I’ve known them from around town for a while.”. Medium, hard and super hard start as before, with nobody knowing the player. A history in a save that isn't easy, or with something that isn't a person, is rejected. Older easy saves have no history and carry on as they were. Houses, vans, apartments and basements don't exist yet, so the place to live waits for those.

Results:
- **Easy.** In a seed-42 second-table town, the player knew all four people and all four knew the player, with no introductions. The worker greeted them with “Good to see you again.”, the guest's company shift with the clerk and the player was +1, and the save restored. [Simulation checks](../../internal/simulation/known_before_test.go)
- **The other levels.** On medium, hard and super hard 30 nobody knew the player. A history on a medium save, or naming the spoon, was rejected.
- **Terminal.** An easy practice save showed “You know the porter from around town.” on the first look, and `journal people` listed the worker and the porter as known from around town, still there after reopening. A medium save listed nobody. [Terminal test](../../cmd/sloptown/known_before_test.go)

The `go test ./...` suite (internal/simulation 1002 s, run with `-timeout 45m`) and the seed-42 smoke command passed for the history in town. The smoke hash repeated unchanged.

### The workers know you on medium (30 November 2026)

The owner settled open question 5: on medium the workers, the worker and the porter, know the player and the player knows them, the same way everyone does on easy. The guest and the clerk are strangers on medium. From hard up nobody knows the player. `knownOnStart` in `internal/simulation/known_before.go` says who each level starts with, and a saved history naming anyone else is rejected.

Medium is the default, so this changes the opening of every new medium town: the workers greet the player as an acquaintance and don't introduce themselves. Saves made before the change carry on as they were.

Results:
- **Medium.** In a seed-42 second-table town the player knew the worker and the porter, both knew the player, and the guest and the clerk didn't. In the terminal, a medium practice save listed the worker and the porter in `journal people` from the start, and four waits at the shopfront brought no introductions. On hard the same waits brought both introductions, as before. A medium history naming the guest, and any history on hard, were rejected. [Simulation checks](../../internal/simulation/known_before_test.go) · [Terminal test](../../cmd/sloptown/known_before_test.go)
- **Existing tests.** 27 tests in the three packages followed a medium town where the player starts as a stranger: meeting people, letters, phone numbers, the table's seeded days and the restart walkthroughs. They now start on hard, which the simulation plays exactly as medium was played before. Three storage tests pin a replay hash; their tick and sequence were unchanged, and the hashes changed only because the save now records the hard level. The old hashes stay in the phase results where they were recorded.
- **README.** The walkthroughs that rely on the workers introducing themselves now start with `-difficulty hard`, and say why.

The `go test ./...` suite (internal/simulation 1002 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### The apartment (30 November 2026)

The owner asked for medium's apartment first, since medium is the default. A new medium town now gives the player an apartment of their own. The rules are in `internal/simulation/home.go`.

- **Its own floor plan.** The town map is a single 5 by 4 grid: the street, the workplace and, in generated towns, the workroom. There is no room on it for a home, so a home is a floor plan of its own (`Workplace.Home`) beside the main one. Cells carry the floor they are on, so movement, sight, sound, light and walking routes look up the right grid. The apartment is a small room, three squares by two, with a cupboard in one corner. The same structure is meant to hold the van, the basement and the house later.
- **Going home and out.** `go home` from anywhere on the street takes one turn and puts the player just inside. `go out` takes them back to the spot on the street where they started the game, as if the apartment were right there. Going home from inside the workplace is refused: “Go out to the street first.”
- **Private.** Nobody outside can see or hear into the apartment, and nothing on the street or in the workplace can be seen or heard from inside. Talking needs both people on the same floor, so nobody can talk across.
- **Only its owner.** The apartment belongs to the player. A resident who tries to go home is told they have no home here, by the same rule; residents don't have homes yet.
- **Belongings.** The cupboard works like any container: open it, put things in, take them out. Whatever is left there stays home.
- **Walking.** A few steps around your own room don't train endurance or tire you; the walking routes track the street and the workplace only.
- **Other levels.** Easy, hard and super hard have no home yet. Saves made before this change have none either. A home on any level but medium, or with its way in on a wall, is rejected.

The terminal shows “You head home to your apartment. You are in your apartment.” and the room's map, with no list of everything left behind. The journal remembers it as “I headed home to my apartment.” `help` mentions both commands.

Results:
- **Simulation.** In a seed-42 second-table town on medium, the player went home in one turn. The scene showed the apartment and the cupboard and nobody else, and the porter on the street no longer saw the player. A sound from the street didn’t reach the apartment, even with a reach of 99 squares. Going home again was refused, the save validated and restored, and going out put the player back where they started. Going out from the street was refused. [Simulation checks](../../internal/simulation/home_test.go)
- **Who can go.** The porter couldn't go to the player's home, and the player couldn't go home from inside the workplace. Easy, hard and super hard towns had no home, and an apartment on hard, or with its entry in the wall, was rejected.
- **Terminal.** In a medium practice save, `go home` showed the apartment. The cupboard opened once the player walked to it. After reopening the save the player was still home with the cupboard open, `go out` returned them to the street, and the journal told both trips in the first person. On hard, `go home` said there was no home. [Terminal test](../../cmd/sloptown/home_test.go)

Not yet: a bed to sleep in, residents' own homes, visitors, the easy house, the van and the basement. Going home is a single turn from anywhere on the street; once the town is bigger, it should take the walk there.

The `go test ./...` suite (internal/simulation 1007 s, run with `-timeout 45m`) and the seed-42 smoke command passed for the apartment. The smoke hash repeated unchanged.

### The van (30 November 2026)

On hard the player now lives in a van. It uses the same home structure as the apartment, so each level picks its kind of home (`homeFor` and `homeStyles` in `internal/simulation/home.go`):

| | Apartment (medium) | Van (hard) |
| --- | --- | --- |
| Floor plan | Three squares by two | Two squares in a row |
| Container | A cupboard | A storage box at the back |
| Going home | “You head home to your apartment.” | “You climb into your van.” |
| Going out | “You go out onto the street.” | “You climb out onto the street.” |
| Inside | “You are in your apartment.” | “You are in your van.” |

Everything else is the same: `go home` from anywhere on the street, `go out` back to where the player started, private from the street both ways, and only the owner can use it. Easy and super hard still have no home. A van on any level but hard is rejected, as is an apartment anywhere but medium.

The tests that start as a stranger run on hard, so their towns now have a van too. Nothing on the street changes, so they behave as before. The three storage tests that pin a replay hash reached the same tick and sequence, and their hashes changed again because the save now holds the van.

Results:
- **Simulation.** In a seed-42 second-table town on hard, `go home` gave “You climb into your van.” and the scene showed only the storage box. The porter couldn't see the player, the save restored, and `go out` returned the player to their starting spot. Medium had the apartment and hard the van, and easy, super hard and super hard 30 had no home. [Simulation checks](../../internal/simulation/home_test.go)
- **Terminal.** A hard practice save showed the van and the storage box, went out again, and the journal said “I climbed into my van.” and “I climbed out onto the street.” Super hard still said there was no home. [Terminal test](../../cmd/sloptown/home_test.go)

The `go test ./...` suite (internal/simulation 1017 s, run with `-timeout 45m`) and the seed-42 smoke command passed for the van. The smoke hash repeated unchanged.

### The basement (30 November 2026)

From super hard up (`super-hard` and the 50, 40 and 30 second levels), the player stays in the worker's basement, under the workplace. It uses the same home structure as the apartment and the van, with three differences:

- **Reached from inside the workplace.** `go home` works only from inside the shop, not from the doorway or the street: “The basement is under the workplace. Go inside first.” The workplace door has to be open to get in, which fits the hardest levels. `go out` climbs the stairs to the square just inside the door.
- **Dim.** Daylight doesn't reach it: “The light is dim here.”
- **A host.** The basement is the worker's (`Home.Host`). The player is the one who lives there, and only they go up and down for now.

| | Basement (super hard and up) |
| --- | --- |
| Floor plan | Three squares by two |
| Container | An old trunk |
| Going home | “You go down to the basement.” |
| Going out | “You climb the stairs into the workplace.” |
| Inside | “You are in the basement under the workplace.” |

It is as private as the other homes: the worker in the shop above can't see or hear the player below. A basement with no host, or whose way out isn't inside the workplace, is rejected. Easy was then the only level without a home; its house came next.

Question 6 was settled later the same day; see “Whose basement, and why”.

Results:
- **Simulation.** In a seed-42 second-table town on super hard, `go home` from the street was refused. After opening the door and entering, `go home` gave “You go down to the basement.”, and the scene was “You are in the basement under the workplace.”, with dim light and the old trunk. The worker couldn't see the player, the save restored, and `go out` came up into the workplace. Super hard 30 had the basement too. [Simulation checks](../../internal/simulation/home_test.go)
- **Terminal.** A super-hard practice save refused `go home` on the street, then went in, down and back up, and the journal said “I went down to the basement.” and “I climbed the stairs into the workplace.” [Terminal test](../../cmd/sloptown/home_test.go)

The `go test ./...` suite (internal/simulation 1013 s, run with `-timeout 45m`) and the seed-42 smoke command passed for the basement. The smoke hash repeated unchanged.

### The house (30 November 2026)

On easy the player now has a house, so every level has a home. It uses the same home structure as the others, reached from the street like the apartment and the van.

- **Bigger.** The house fills its whole floor plan, five squares by four: a living room and a bedroom with a wall between them and a gap at the top to walk through. The wall hides one room from the other, so from the bedroom the pantry is out of sight.
- **Two containers.** A pantry in the living room and a wardrobe in the bedroom. A home can now have a second container (the “d” tile in a plan).
- **Lines.** “You head home to your house.”, “You are in your house.”, and “You go out onto the street.” as from the apartment. The journal says “I headed home to my house.”

| Level | Home | Reached from | Size | Keeps things in |
| --- | --- | --- | --- | --- |
| Easy | House | The street | 5 × 4, two rooms | Pantry and wardrobe |
| Medium | Apartment | The street | 3 × 2 | Cupboard |
| Hard | Van | The street | 2 × 1 | Storage box |
| Super hard and up | The worker's basement (dim) | Inside the workplace | 3 × 2 | Old trunk |

Results:
- **Simulation.** In a seed-42 second-table town on easy, `go home` gave “You head home to your house.” and showed the pantry and the wardrobe. Walking east through the gap and south into the bedroom hid the pantry and left the wardrobe to the northeast. The save restored, and `go out` returned the player to their starting spot. Each level had its own kind of home. [Simulation checks](../../internal/simulation/home_test.go)
- **Terminal.** An easy practice save showed the house with both containers, and the journal told the trip in the first person. [Terminal test](../../cmd/sloptown/home_test.go)

Not yet: rooms with their own names, a bed, visitors, residents' homes, and walking home rather than arriving in one turn.

The `go test ./...` suite (internal/simulation 1020 s, run with `-timeout 45m`) and the seed-42 smoke command passed for the house. The smoke hash repeated unchanged.

### A bed (30 November 2026)

Every home now has somewhere to sleep, and its owner can sleep there (`sleep` in `internal/simulation/home.go`).

| Home | Bed | Where |
| --- | --- | --- |
| House | A bed | In the bedroom, behind the wall |
| Apartment | A bed | Across the room from the door |
| Van | A mattress | On the square you climb in to |
| Basement | A cot | Across the room from the stairs |

- **Sleeping.** `sleep` beside your own bed, at home, starts a long action of eight hours on town time, or a single turn on the 24-turn day. It is one command, like resting: “You lie down and go to sleep.” and, eight hours later, “You wake up.” The journal keeps one line: “I lay down and went to sleep.”
- **Rest and more.** Lying down does everything resting does: tired legs recover, relief can start, and a tiring walk counts toward endurance.
- **Waking early.** As with any long action, being spoken to stops it. Nobody can reach the player at home yet, so for now a night's sleep runs its full eight hours.
- **Only your own bed.** Sleeping anywhere but beside your own bed at home is refused: “You can only sleep in your own bed, at home.” or “Walk to the bed first.” Residents have no beds yet, so the same rule refuses them too.

Results:
- **Simulation.** Each level's home had its bed: a bed on easy and medium, a mattress in the van, a cot in the basement. On medium, sleeping on the street and across the room from the bed were refused. Beside the bed, a tired player lay down, recovered at once, and woke exactly eight hours later with “You wake up.” The save restored, and the porter couldn't sleep. [Simulation checks](../../internal/simulation/home_test.go)
- **Terminal.** `go home`, a step east and `sleep` gave “You lie down and go to sleep.” and then “You wake up.”, and the journal kept one line for it. [Terminal test](../../cmd/sloptown/home_test.go)

The `go test ./...` suite (internal/simulation 1020 s, run with `-timeout 45m`) and the seed-42 smoke command passed for the bed, once the three storage tests that pin a replay hash were updated: they reached the same tick and sequence, and the save now holds the van's mattress. The smoke hash repeated unchanged.

### Whose basement, and why (30 November 2026)

The owner settled question 6: whoever's basement the player stays in is procedurally generated, they know the player, and the player is there for a procedurally generated hard-luck reason. Mods need to be able to change those reasons; the base game, Wholesome Whimsy, keeps them gentle ([mods plan](mods.md)).

- **The host.** When a super-hard town is created, its seed chooses the worker or the porter (`hostRoles` in `internal/simulation/home.go`). The worker's basement is under the workplace, reached from inside the shop, as before. The porter's is reached from the street: “You go down to the porter's basement.” and “You climb up to the street.” Both are dim.
- **Known.** The host knows the player and the player knows the host, like an introduction made before the story began. Everyone else is a stranger, as on hard. In `journal people` the host reads “They’re putting me up in their basement.”
- **The reason.** The seed also draws one of eight reasons from `basementReasons`. They are gentle, such as “The spring floods took your old cottage, and the worker offered you their basement until you find your feet.” or “The {host} is a distant cousin who answered your letter, and their basement is the best they could offer.”
- **Seeing it.** The story is printed when a super-hard session starts, and again with `difficulty`. It comes from the save, so it is the same on every visit.
- **For mods.** The save records the reason's ID (`Home.Reason`), not its words, so a mod's list can stand in for the base list once content packs can be loaded. A host or reason the game doesn't know is rejected.

Results:
- **Simulation.** On seeds 1 to 12 the porter was the host on seeds 1, 5, 6 and 11 and the worker on the rest, with five of the eight reasons drawn. In every town the host and the player knew each other, and the story named the host. On a porter seed, `go home` from the street led to the porter's dim basement, `go out` returned to the start, and the save restored. An unknown reason, or the guest as host, was rejected. Seed 42 still gives the worker's basement, so the earlier basement checks stand. [Simulation checks](../../internal/simulation/home_test.go)
- **Terminal.** On seed 1 the game opened with “A storm blew the roof off your little house, and the porter took you in while it's mended.”, `difficulty` repeated it, `go home` led to the porter's basement, and `journal people` listed the porter as the host. [Terminal test](../../cmd/sloptown/home_test.go)

The `go test ./...` suite (internal/simulation 1027 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Rooms (30 November 2026)

The house's two rooms now say which is which. A home with several rooms has a room plan alongside its floor plan (`rooms` and `roomPlaces` in `internal/simulation/home.go`), so the room is worked out from where you stand and nothing new goes in the save.

- **Where you are.** Arriving home: “You head home to your house. You are in your living room.” Walking through the gap: “You are in your bedroom.” The journal says “I was in my living room.”
- **Where things are.** Something seen in the other room is named by its room, as things across the workplace doorway already are: from the living room, “You see the closed wardrobe in your bedroom.” The journal turns these into the first person: “I saw the closed wardrobe in my bedroom.”
- **One-room homes.** The apartment, the van and the basement are a single room each, so they read as before.

Results:
- **Simulation.** On easy, going home put the player in the living room, with the pantry to the south and the wardrobe named as in the bedroom. Two steps east stayed in the living room, the third crossed into the bedroom, and the bedroom showed the bed and the wardrobe but not the pantry. The apartment, the van and the basement were unchanged. [Simulation checks](../../internal/simulation/home_test.go)
- **Terminal.** An easy save showed the living room on arrival and “You are in your bedroom.” on crossing, and the journal put both rooms in the first person. [Terminal test](../../cmd/sloptown/home_test.go)

The `go test ./...` suite (internal/simulation 1020 s, run with `-timeout 45m`) and the seed-42 smoke command passed for rooms. The smoke hash repeated unchanged.

### Level names (30 November 2026)

The owner named the timed levels: each step harder adds a “duper”. Super hard keeps its minute.

| Level | Flag | Time to answer | Former placeholder |
| --- | --- | --- | --- |
| Super hard | `super-hard` | 60 seconds | — |
| Super duper hard | `super-duper-hard` | 50 seconds | `super-hard-50` |
| Super duper duper hard | `super-duper-duper-hard` | 40 seconds | `super-hard-40` |
| Super duper duper duper hard | `super-duper-duper-duper-hard` | 30 seconds | `super-hard-30` |

`difficulty` shows the new names, for example “Difficulty: super duper duper duper hard.” A save made under a former name still opens as the renamed level (`LevelName` in `internal/simulation/difficulty.go`), and `-difficulty super-hard-30` still works, saving the new name. The earlier results above keep the names they were recorded with.

Results:
- **Simulation.** Creating a town with each former name saved the new one. A save recording a former name validated, read as the renamed level, kept its basement and restored. [Simulation checks](../../internal/simulation/difficulty_test.go)
- **Terminal.** On `super-duper-duper-duper-hard`, `difficulty` said “Difficulty: super duper duper duper hard.” with 30 seconds to answer. Every level and former name gave the right time limit. [Terminal tests](../../cmd/sloptown/timer_test.go)

The `go test ./...` suite (internal/simulation 1008 s, run with `-timeout 45m`) and the seed-42 smoke command passed for the renaming. The smoke hash repeated unchanged.

### Command notes on easy (30 November 2026)

The owner asked for a little comment beside each command on easy. On easy, the arrow-key menu and the `actions` list now show a short note after each command, for example `look // get a description of what you see` or `talk to the table // say something to everyone sitting there`. Choosing from the menu still sends the bare command. Medium and up show commands as before. The notes are in `cmd/sloptown/command_notes.go`; the terminal owns them, and the simulation is unchanged.

Results:
- **Terminal.** On easy every command the menus can offer had a note, the most specific note won (talking to the table rather than to a person), and on hard the commands were bare. A travel option now reads “travel to the workplace”, not “travel the workplace”. [Terminal tests](../../cmd/sloptown/command_notes_test.go)

The `go test ./...` suite and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Typing in full, and kinda levels (30 November 2026)

The owner decided that from hard up the player types every command by hand, and that putting “kinda” in front of a level keeps the quick commands. A kinda level loses the easy-only notes beside commands, like every level but easy.

- **Typing in full.** On hard and every harder level, the one-letter directions (`n`, `s`, `e`, `w`, alone or after a verb such as `go n`) and `l` for look are refused with “On this level, type commands in full, such as north or look.” On a timed level a refused shortcut is spent as a wait, like any command the game doesn't understand. `difficulty` says “Type every command in full: there are no one-letter directions. The arrow-key menu of choices is still there.” The arrow-key menu was taken away on these levels until 13 December 2026, when the owner kept it at every level so the game can be played with a screen reader and two keys.
- **Kinda levels.** `kinda-hard`, `kinda-super-hard`, `kinda-super-duper-hard` and the rest keep the quick commands. In every other way they are their plain level: the same home, starting strength and emotional endurance, no take-backs, and the same real-time limit. The save records the kinda name, and `difficulty` shows it, for example “Difficulty: kinda hard.” Kinda only goes on hard and up, since easy and medium have the quick commands anyway.
- **Who owns it.** The simulation names the levels and treats a kinda level by its plain level's rules (`LevelName`, `Kinda` and `QuickCommands` in `internal/simulation/difficulty.go`). The terminal decides what to accept as typed.

Results:
- **Terminal.** On easy, medium, kinda hard and kinda super duper hard, `s` walked and `l` looked. On hard and super duper hard both were refused, the latter spending each as a wait, and `south` and `look` worked on hard. Kinda easy, kinda medium and a doubled kinda were rejected. A kinda level kept its plain level's take-back rule and timer, and a former name with kinda still resolved. [Terminal tests](../../cmd/sloptown/kinda_test.go)
- **Existing tests.** The super hard basement test now expects the type-in-full line between the timer and the story in `difficulty`.

The `go test ./...` suite and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

**Changed on 26 December 2026: the quick commands on every level.** The owner, by the question tool: "Drop it: short forms on all", with the rule that doing things should be super easy on every difficulty, hard included, and that players should never be annoyed. So `n`, `s`, `e`, `w` and `l` now work on every level, and nothing is refused as a shortcut. `difficulty` no longer says to type in full. Kinda levels are still named and saved as before. Test: [TestQuickCommandsOnEveryLevel](../../cmd/sloptown/kinda_test.go), where `s` and `l` work on easy, medium, hard, kinda hard, super duper hard and kinda super duper hard.

**Changed the same day: the notes on every level.** The owner: "I am thinking we should have the comments on for every difficulty no matter what." The // note beside each command in the menus and `actions` now shows on every level, not only easy (`noted`, `command_notes.go`); `tips off` still hides them. Test: [TestCommandNotes](../../cmd/sloptown/command_notes_test.go). The terminal's short tests passed.

**And the action menu from hard up.** The owner: "you just lose the menu, but hard modes they can still click on the map and WASD and do actions that way, however they only get the terminal." From hard up the page shows no action menu beside the map and no "What's near me" button; the terminal is the menu. The map works as on easy: a click picks a square and Enter walks there, and a click on someone or something puts what you can do into the command box (`fillCommand`, see the [tile view](tile-view.md)). WASD and the arrow keys walk as before. The arrow-key menu in the command box stays at every level, for screen readers. A kinda level keeps the action menu, and that is now what kinda means. `difficulty` says which. Test: [TestNoMenuFromHardUp](../../internal/view/view_test.go). Short tests passed for `internal/view` and the terminal's level tests.

**Changed on 27 December 2026: the action menu is on every level.** The owner: "on hard mode we decided that users can do whatever they want, terminal, command menu, small map, whatever; I don't think we should restrict people like that." So hard changes the game, never the controls: the menu beside the map, "What's near me" and the switch between the menu, the terminal and the small map are the same on every level. This replaces the answer above. A kinda level is now only a name, kept so saves and the flag still work. Test: [TestEveryLevelKeepsItsMenu](../../internal/view/view_test.go).

## The owner's answers (14 December 2026)

Question 3, the timer and free commands: there's no journal hack, and looks can't be stacked.
- **On hard and above:** one free action per turn that costs no time, such as `look`, `journal` or `help`. It doesn't restart the countdown.
- **On easy and medium:** unlimited free actions.
- **Kept, 27 December 2026.** Asked again when hard got its action menu back, the owner said it's a good rule.
- **Built on 19 December 2026** in `cmd/sloptown/free_action.go`, on kinda levels as on their plain ones. A second free action in a turn is refused with a line saying so, and costs nothing. The menu, `actions` and `act`, help on an open question, settings, saving and quitting don't count, so the game can still be played with two keys.

## A nudge on easy (owner idea, 21 December 2026)

On super hard and above, a minute without an answer enters a wait. On easy, a minute without an answer could instead **wiggle one button in the page's menu, and one of the choices under it**, as a helpful suggestion; nothing is entered for the player.

- **How the suggestion is picked:** by the same reasoning townsfolk use to choose what to do, from what presses most on the player's character (hungry, tired, a coworker waiting on them for a hand, a task someone asked for, someone they know close by) and what's on offer right now; the button for that, and the choice under it.
- Hidden mechanics stay hidden: the wiggle never says why.
- Planned after the wildlife follow-ups ([follow-ups](follow-ups.md)); the owner: "if the wiggle is too hard, let's not do it". It looks moderate, not hard.
