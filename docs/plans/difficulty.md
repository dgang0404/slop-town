# Difficulty (owner's design)

Status: recorded 29 November 2026 from the owner's description. The save rules are built; see “Results”. Starting resources and the real-time limit are not. Difficulty sets the player's starting resources and how saving works. It does not set personality: introverted and outgoing are different ways to play, not easier and harder ones ([group talk decision 7](group-talk-feelings.md#later-the-same-day)).

## The levels

| Level | Starting resources | Saving |
| --- | --- | --- |
| Easy | A good house and good belongings. Strong, with high endurance and high intellect. Plenty of money. | Several save slots. You can go back to an earlier slot. |
| Medium | Normal resources. | Save slots, as on easy. |
| Hard | Normal resources. | No take-backs. There is one save, and every session continues it. You can't go back to an earlier point. |
| Super hard | Fewer resources than the townspeople. | As hard, plus a real-time limit of one minute per command. |
| Harder still | As super hard. | The limit drops ten seconds a level: 50, 40, then 30 seconds. Thirty seconds is about as fast as a person can reasonably respond. |

## The real-time limit

On super hard and above, each prompt has a countdown. If time runs out, or the command isn't one the game understands, a `wait` is entered automatically and the terminal is cleared. The result is saved over the last save like any other turn. The owner confirmed on 29 November 2026 that the countdown is only a terminal timer for the player's response. It has nothing to do with town time: a `wait 30` or a long action still takes its usual minutes once it is entered. The limit belongs in the terminal (`cmd/sloptown`): the simulation only ever sees the `wait` it submits, so the same rules still apply to everyone and a replay doesn't depend on the clock on the wall.

## What exists today

- **Saves.** Each `-db PATH` file is a save, and one file can hold several timelines with `-timeline NAME`. That is close to save slots already. `checkpoint` and `replay` can check a timeline from an earlier point, but nothing yet lets a player continue from an earlier point.
- **Journals.** A journal is rebuilt from a timeline's own events, so separate slots keep separate journals without extra work.
- **Resources.** Endurance exists as a trained level. Houses, belongings, money, strength and intellect don't exist yet, so the resource column waits for those systems.

## Open questions for the owner

1. **Names.** Are the levels easy, medium, hard and super hard, and what are the 50, 40 and 30 second levels called?
2. **Going back on easy and medium.** Should a player be able to go back to any earlier moment, or only to slots they saved themselves?
3. **The timer and free commands.** Does the countdown also run while choosing a numbered line in a conversation? Commands that take no game time, such as `journal` or `help`, could restart it.
4. **Hard.** Can a hard player still start a completely new game in a new file, as long as they can't go back within one?

## Results

### Save rules (29 November 2026)

The owner asked for the save rules first. `-difficulty easy|medium|hard|super-hard` chooses the level when a save is created, and the save keeps it (`Bakery.Difficulty` in `internal/simulation/difficulty.go`). Medium is the default and is saved as nothing, exactly as every older save, so older saves read as medium and the pinned replay digests didn't change. An unknown level is refused when creating a save, and validation rejects one in a save. Like the other setup flags, `-difficulty` on reopening an existing save changes nothing. The scene carries the level so the terminal can apply its rules.

The rules live in the terminal (`cmd/sloptown/saves.go`), with the copy in storage (`CopySave` in `internal/storage/copy.go`, using SQLite's `VACUUM INTO`):
- **`difficulty`** says the level and how saving works on it. It takes no game time.
- **Easy and medium: save slots.** `save as NAME` writes a copy next to the save, for example `town-before-walk.sqlite` beside `town.sqlite`, and never replaces an existing file. Opening the copy with `-db` goes back to that moment. It has its own clock and journal, and the main save carries on unchanged. `saves` lists the copies. This answers open question 2 for now: a player goes back only to copies they kept, not to any earlier moment.
- **Hard and super hard: no take-backs.** `save as` and `saves` are refused, and no copy is made. Every visit to the save carries it on. Starting a new game in a new file is still possible (open question 4).
- **A visit without `-db`** isn't saved, so it can't be copied, and the terminal says so.

Results:
- **Medium.** In a seed-42 practice save, `save as before-walk` after one wait made `town-before-walk.sqlite`. A second copy with the same name was refused, and `saves` listed it. The original went on to tick 3 while the copy stayed at tick 1, so saving took no game time. Playing on in the copy reached tick 2 and left the original exactly as it was. Reopening with `-difficulty hard` still showed medium, and a name with spaces was refused. [Terminal tests](../../cmd/sloptown/saves_test.go)
- **Hard and super hard.** `difficulty` described no take-backs, `save as` was refused, no file appeared, and the level survived reopening.
- **Simulation.** Each level was saved and restored, medium as nothing. A raw `medium` or an unknown level in a save was rejected. [Simulation checks](../../internal/simulation/difficulty_test.go)

Not yet: copying a hard save file outside the game isn't prevented, the starting resources for each level, and the real-time limit for super hard and above.

The `go test ./...` suite (internal/simulation 1028 s, run with `-timeout 45m`) and the seed-42 smoke command passed for the save rules. The smoke hash repeated unchanged.
