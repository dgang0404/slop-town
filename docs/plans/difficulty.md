# Difficulty (owner's design)

Status: recorded 29 November 2026 from the owner's description. Nothing is built yet. Difficulty sets the player's starting resources and how saving works. It does not set personality: introverted and outgoing are different ways to play, not easier and harder ones ([group talk decision 7](group-talk-feelings.md#later-the-same-day)).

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
