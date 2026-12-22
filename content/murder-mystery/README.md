# murder-mystery

The first example mod: a cosy whodunit ([plan](../../docs/plans/murder-mystery.md)). Someone in town is found dead, and the player works out who did it, where and with what, from what residents saw, heard and passed on. The rules are the game's own, and the same rules apply to everyone. The pack brings only words, and the town's own lists changed to suit them.

## Playing it

Play it in a town the player sizes:

```
go run ./cmd/sloptown town -second-table -town village -mod murder-mystery -play
```

The new game opens with a look at the town. Type `regenerate` for another, except from hard up.

On an evening soon after you arrive, someone in town is killed, and the next morning the town hears where the body lies. Then:
- Examine the body and the things around town.
- Ask people “What did you see last night?”
- Check what they tell you with whoever they say saw it.

When you think you know, find the culprit and `accuse NAME on the street with WEAPON` (or `at home`). How many wrong guesses you get depends on the difficulty. Only when it ends, solved or not, do you learn why they did it.

A liar's face can slip. Charm and intellect hide it, and a sharp eye or knowing them well sees it: “their eyes flick away from yours”. It's a real sign, but only the witness can prove it.

## What's in the pack

A pack is a folder with two files ([content packs](../../docs/content-packs.md)).

`manifest.json` names the pack (`murder-mystery`), its version, and the packs it depends on (none).

`lists.json` changes the game's lists. This one uses three kinds of list:

- **Switching the mystery on.** `"themes": ["death", "mystery"]`. The mystery theme needs death too: it is mod-only, and a base town never has it.
- **The mystery's own lists**, which a mystery pack must bring. The base game has none of them.
  - **`weapons`.** At least three things that belong in this town: a rolling pin, a flat iron, a garden trowel, a marble bookend and a copper kettle. Each has a `name`, the `harm` it leaves, told plainly and briefly as the cosy tone asks, and the `trace` examining it finds. A trace describes only the thing itself, never a fact the game doesn't have.
  - **`motives`.** Why someone might have done it, written to follow the culprit's name, with `{victim}` for the victim: “owed {victim} more money than they could ever pay back”. A motive can name the past it fits with `past`: `quarrelled` if the two quarrelled before the story, or `lied` if the victim was found out in a lie to the culprit. When the town's past gives such a reason, the motive is drawn from those that fit it; otherwise from those that name no past.
  - **`mystery_narration`.** The narrator's line for each moment, using only that moment's placeholders:
    - `found`: `{victim}`, `{place}`;
    - `wrong`: `{accused}`;
    - `solved`: `{culprit}`, `{victim}`, `{place}`, `{weapon}`, `{motive}`;
    - `escaped`: `{culprit}`, `{motive}`.
    - `owned-up` (optional): `{culprit}`, `{victim}`, `{motive}`, `{law}`. Told when a culprit nobody named walks into the town's law and owns up. Without it, the base game's line is used.

    The motive is told only in the last two lines, once the mystery is over.
- **The town's own lists, changed to suit.**
  - **`epigraphs`** with `"mode": "add"`: eight more lines from Shakespeare on murder and its coming to light, such as “Truth will come to light; murder cannot be hid long.”. They stay in the pack for a possible Shakespearean voice later; the game shows no quotes (owner, 21 December 2026).
  - **`values`** with `"mode": "change"`: the town leans toward honesty (`"lean": 1`). More of its people hold honesty, so they mind a lie found out more.
- **`voice`**: everyday small talk reads tense. A friend greets you with “Oh. It's you. Good.”, has nothing to tell (“Nothing. I've kept my head down.”) and gives a tight nod. The lines claim nothing: in a mystery, a cagey “nothing” must not read as a clue.

## Making your own

- **To add to this mystery,** make a pack that depends on `murder-mystery` and adds entries: more weapons, motives or lines.
- **To write a different mystery,** copy this pack, give it a new `id`, and replace the words.
- **To change any other list,** use the same three modes: `add`, `change` and `replace`. The other lists are names, streets, businesses, values, life goals and the day's lines.

Check a pack with `go run ./cmd/packcheck murder-mystery`, and list installed packs with `go run ./cmd/sloptown mods`.

## Every seed can be solved

The harm on the body tells the weapon, and the culprit's alibi names a witness who can be asked. A seed that falls short draws the mystery again, and a check plays 300 seeds through the crime night to confirm it. If your pack's weapons share a harm, the game only ever picks one whose harm tells it apart, so give each weapon its own.
