# The murder mystery mod

Status: proposed 1 December 2026. The owner settled the rooms, the tone and wrong accusations the same day; who dies is still open. No code yet. This is the first example mod ([mods](mods.md#a-murder-mystery-mod)): a classic whodunit, in which someone in town is found dead and the player works out who did it, where and with what.

## What it builds on

The mystery uses systems the town already has, instead of a separate puzzle:
- **Witnesses.** Residents see and hear things by the same sight, sound and perception rules as the player, and keep them in their notebooks.
- **Accounts and rumors.** What someone saw can be passed on, and the `accounts` view keeps who said what.
- **Lies.** A made-up account names a witness. Asking that witness, or the witness setting the record straight, finds the lie out and costs the liar trust.
- **Examining and listening.** Looking closely and listening already depend on perception.
- **Content packs.** The loader reads a pack's lists as untrusted data, and the save keeps them ([content packs](../content-packs.md#lists)).

## Where things live

- **Rules in the simulation.** Death, the crime night, clues and accusing are rules, so they live in `internal/simulation`, like every other rule. They are switched on only for a town made with a pack that carries a mystery. A town without one never has a death, which keeps death out of the base game, as the [Phase 6 boundary](phase-6.md#base-game-food-and-community-realism-mods) says.
- **Words in the pack.** The pack (`content/murder-mystery`) supplies the names and text: the victim, the weapons and how they look, the motives and the narrator's lines. The simulation checks every entry like the existing lists.
- **The terminal.** It adds the `accuse` command and the mod's narration. It shows only what the player's character knows.

## How a mystery plays

### The crime happens by the rules

The seed picks the culprit, the room and the weapon. The crime then plays out as real events in the timeline, in a short prologue the night before the player's first day: who walked where, who carried what, which doors opened, what could be heard. Nobody's memories are written by hand. Each resident who was awake and in sight or earshot remembers what their own perception let them notice, and nothing else.

This is what keeps the mystery fair. Clues are things people actually saw, so they can be passed on, misremembered only by the existing rules, and checked with whoever saw them. The same seed always gives the same crime, and replay stays exact.

### Finding out

- **The body.** The victim is found at opening time. Examining them narrows the weapon down by what kind of harm it was, told without gore.
- **The weapons.** Each weapon in the pack has a trace that examining can find, such as flour on a rolling pin that should be clean. A sharp eye (higher perception) finds a trace sooner.
- **The witnesses.** Asking residents what they saw last night gets their own accounts. Some saw the culprit pass a door. Some heard a thud from a room.
- **The culprit lies.** Asked, the culprit gives a made-up account, for example that they were in the shop and the porter saw them there. Checking with the porter finds it out, by the existing lie rule.
- **Same rules for everyone.** Residents can piece it together too. They pass on what they saw, and a resident who has heard enough can come to suspect someone.

### Accusing

`accuse NAME in ROOM with WEAPON` says it aloud to whoever is in reach. Right on all three, the mystery is solved, and the mod's narrator tells how it ends. Wrong, the person accused takes it badly and trusts the player less, and so may anyone who heard. How many wrong guesses a player gets would follow the difficulty, from as many as they like on easy to one on the hardest levels.

Nothing forces the player to solve it. They can bake, chat and never accuse anyone.

### Every seed must be solvable

The prologue must always leave enough evidence to name the culprit, the room and the weapon. A tuning pass checks this over 300 seeds, like the stats pass. On the harder levels, solving it may also need the player to raise a stat such as perception or charm, but it must never be impossible.

## Order

1. **Death, for mod towns only.** A character can be dead: they no longer act, and can be found and examined. Base towns reject it.
2. **Mystery lists.** The pack's victim, weapons, traces, motives and narrator lines, checked like the other lists.
3. **The crime night.** The seeded prologue, played out as events.
4. **Clues.** Examining the body and the weapons, the witnesses' accounts, and the culprit's lie.
5. **Accusing**, and how the mystery ends.
6. **The example pack**, `content/murder-mystery`.
7. **Tuning**, checking every seed is solvable.

Each step gets its tests, its results here and a commit, as the stats did.

## Questions for the owner

1. **Who dies?** The town has four residents: the baker, the porter, the guest and the clerk. If one of them is the victim, only three are suspects, and a dead baker means no bread. Proposed: the pack brings in a visitor who arrived the evening before, and is the victim; the four residents are the suspects.
2. ~~**Whose rooms?**~~ Settled on 1 December 2026: the existing places first, in the pack's own words, and a new building later. “Its rooms are its own” could mean the pack names the town's existing places (the street, the shop with its tables, the workroom and the home the player stays in) in its own words, or that it brings a new building such as a manor house. A new building needs map files in packs, which is a much bigger step. Proposed: the existing places first, a new building later.
3. ~~**How dark?**~~ Settled on 1 December 2026, as proposed: a cosy mystery. A death, not gore: the body and the harm are described plainly and briefly.
4. ~~**Wrong accusations.**~~ Settled on 1 December 2026, as proposed: unlimited on easy, three on medium, two on hard, and one from super hard up. After the last one, the culprit gets away and the mystery ends unsolved.
