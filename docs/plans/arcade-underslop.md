# The arcade's Underslop: the first-person game in the base game

The owner, 27 December 2026: "its the whole underslop game the map (no safe rooms or berics) the slops the magic wether u got the magic mod or not its just an arcade game … its littrally the underslop."

So the arcade's first-person machine is the Underslop itself, for everyone, in the base game, with no pack needed. This replaces two earlier decisions: that the base arcade has no shooting, and that the magic shooter waits for the magical mod. The 18+ Underslop pack stays its own thing and will be built on this same engine and map.

## What it is

- **The same map** as the Underslop: seeded and procedural, wide halls with cover, big rooms, caves on several storeys, pits, balconies, ramps and slop cities. **No safe rooms and no barracks.** A new map every go, from the town's seed and how many times the machine has been played.
- **The same slops**, all 30, by their grades and kinds, moving and fighting their own way.
- **The same magic**: fire, water, ice, electric, gas and slop, the ring, the powers, the shield as mana, melee, blocking, sneaking, jumping and ducking.
- **The same bounce**: falling never hurts. Land from high enough and you bounce about half as high as you fell, less each time. Running into a wall at fire's speed throws you back half as hard.
- **Everyone is equal.** 10 health and 10 shield. The character's level, stats and equipment don't matter, and nothing in the go changes them.
- **Potions:** two shield potions and one health potion, and that's all. There's nothing to find, pick up, loot or carry home.
- **The score is the only prize.** The machine keeps a high-score table by name and day, for the player and townsfolk alike, saved with the town.
- **No talking.** No talk window and no T key.
- **For all ages.** Slops burst into slop. No blood, no bodies, and nobody dies: at no health the go is over.

## The start of all first-person play

This is the first piece of everything first-person in Slop Town (owner, 27 December 2026). Two things come after it, on the same engine:

- **Slop zones, with Slop Waves:** the part of town that becomes a slop zone is shown in first person, its own streets, shops and homes, inside and out. **A zone can be almost the whole town.** Whatever people have built with the [building pack](mods.md#a-building-and-construction-pack) is there too, as they built it (owner, 27 December 2026).
- **The Underslop pack:** the same Underslop, with its safe rooms, barracks and jobs.

So the engine must take **a map given from outside** as readily as one it makes itself: floors at any height, walls, doorways, stairs, streets with buildings on them, and the rooms inside. The Underslop's own map maker is one giver of maps; a town's streets and buildings will be another. It also has to stay quick on a map as big as a whole town, drawing only what's near and in sight. Turning a town into such a map isn't part of this work.

## The rules to build from

They're all in [mods](mods.md). Follow them, and don't invent new ones:

- [Controls](mods.md#combat-controls), without T, J and P.
- [Movement and melee](mods.md#movement-and-melee-in-both-views), [blocking](mods.md#blocking-with-a-sword), [bouncing](mods.md#trampoline-landings).
- [The attack roll](mods.md#one-attack-in-turns-and-in-first-person), [damage after the shield](mods.md#damage-after-the-shield), [attack speed and mana](mods.md#attack-speed-and-mana).
- [Powers](mods.md#powers-and-supplies), [the six flight paths](mods.md#six-flight-paths-to-try), [spells meeting in flight](mods.md#when-spells-meet-in-flight).
- [The 30 slops](mods.md#thirty-slops-thirty-ways-to-fight), [their numbers](mods.md#first-stat-choices-for-all-30-slops), [how many turn up](mods.md#how-many-slops-turn-up-together).
- [The map, the look and sneaking](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026).

Where mods.md speaks of jobs, payloads, nests to clear for the town, equipment, experience, the battle screen, dying or 18+ goods, it means the pack, not this.

## How it's made

- **Full screen in the browser**, from the local page the game already serves. The address bar goes too. The way out is always in sight and says the game is saved. Esc pauses.
- **Coloured hidden-line wireframe**, drawn on the CPU, light enough for a cheap laptop. No textures, lighting or shadows.
- **Written in Go**, in a package of its own (`internal/underslop`) that knows nothing of the town, the page or saves, so the pack, the slop zones and multiplayer can all use it. It's built to WebAssembly to run in the browser, with a thin page round it. No paid or outside dependency.
- **A fixed step for the rules, drawing apart from it.** The same seed and the same key presses always give the same go, whatever the frame rate. The frame rate is a setting.
- **Built for one to four from the start.** The engine takes each player's input every step. Townsfolk can take the empty places as bots by the same rules. People on other computers come with multiplayer (step 27).

## The order

1. The engine's fixed step, one room, walking, looking, jumping, ducking, bouncing, and the wireframe on the page in full screen, with the way out and pause.
2. The seeded map, handed to the engine the same way any other map would be, with a small made-up street of buildings as a second one to prove it.
3. Magic, the shield, potions, melee and blocking, against one slop.
4. All 30 slops, and how many come at once.
5. The go's end, the score, the machine at the arcade and its high-score table, and the typed command.
6. Sneaking and the eye, spells meeting in flight, combined spells.
7. Townsfolk as bots, up to four.
8. Sounds and the six pieces of music, with [sound](sound.md) in step 24.

## Settled for now, to change after playing it

These are proposals, not the owner's words:

- **The score** is points for each slop beaten, doubling with its grade as its health does, and points for each new area reached.
- **The way on** is always deeper: there's no last room, slops get harder the further in, and the go ends at no health or when the player leaves.
- **The slops' shapes** start as our own simple solid shapes, one for each of the 30. The openly licensed models named in mods.md can replace them later.
- **Time in town** passes for a go as it does for the arcade's cabinet now (`job_cabinet.go`).

## Results

Nothing is built yet.
