# Mods: directions from the owner

Status: recorded 30 November 2026 from the owner's description. The content loader is built (see “How a mod reaches the game”); the example mods aren't yet. Each mod would get its own plan before any code. It builds on the existing boundary between the base game and community mods ([Phase 6](phase-6.md#base-game-food-and-community-realism-mods)) and on the [content pack manifests](../content-packs.md).

## The base game and mods

The base game is the whimsical, wholesome version, Wholesome Whimsy. Mods change what the town is made of and which stories it can tell, using the same rules for the player and residents. The owner wants the project to ship a few mods as examples, and wants them to be good mods in their own right, not just demonstrations.

Mods should be able to manipulate the base game's procedural lists. The first such list is the reasons a player on super hard is down on their luck and staying in someone's basement. A mod adds its own reasons to those by default, and can change or replace the base ones as an option, so its town has a story that fits it.

## Example mods

### A grown-up mod

A town where drugs are part of how it's built. It is not the base game's whimsical, wholesome version.

- **Drinking.** Drinking brings social benefits and good, funny lines, but a character can develop alcoholism. The owner added detail on 30 November 2026:
  - **Changes to levels.** A drink changes a character's levels, such as charm, intellect, strength and how outgoing they are.
  - **A roll against.** Each change has a small, seeded chance to go the other way: a drink usually loosens someone up, but now and then it makes them withdrawn instead.
  - **Lines with results.** A drink also opens different funny lines, and different lines lead to different results.
  - **The narrator too.** The mod brings its own narration as well as its rules, so the terminal tells its moments in its own voice.
- **Other drugs.** A character could become addicted to cocaine or to party drugs such as MDMA.
- **Sex.** Intimacy between consenting adult characters, built on the relationship system that already exists: one-way affection and trust, and how they grow and fade (owner decision, 30 November 2026).
- **Hard luck.** Its basement reasons can draw on these themes.
- **Same rules.** Residents and the player are affected the same way.

As the Phase 6 boundary already says for realistic death and intimacy, this content belongs only in an optional mod, never in the base game.

### A murder mystery mod

The first example mod (owner decision, 30 November 2026): a classic whodunit. Someone in town is found dead, and the player works out who did it, where and with what, from what residents saw, heard and passed on. It plays to what Slop Town already does: notebooks, witnesses, rumors, lies found out by checking with witnesses, and trust. Its suspects, rooms and weapons are its own. Character death is mod-only content, as the Phase 6 boundary says, which is another reason this is a mod.

### A magical mod

A town with magic in it. A player on super hard needs a magical reason to be staying in someone's basement, and the mod supplies those reasons in place of the base game's.

*Started 2 December 2026 as [hedge magic](../../content/hedge-magic/README.md), a pack of words and lists only: magical basement reasons in place of the base ones, its own street names, names added to the base lists, an apothecary and a charm shop, two keepsakes, a hope to learn the old charms, lines from The Tempest and A Midsummer Night's Dream, and A Midsummer Night's Dream as a story shape. Magic that does something needs rules, and a plan of its own first.*

### A fishing and trapping pack

The owner asked for a hunting and fishing pack on 14 December 2026, then settled on fishing and trapping. It's a pack, not the base game. Not designed in detail or built.
- **Places.** Woods, a river, a lake or the shore at the edge of town, drawn by the seed like the rest of the town, and fitting its era.
- **Skills.** Fishing and trapping are skills that grow with practice, like the hobbies' games ([hobbies and play](hobbies-and-play.md)). Patience, perception and coordination help; how keen someone is comes from their nature.
- **A supply chain.** The catch goes through three links like any other good ([supply chains](supply-chains.md)): the angler or trapper, a carrier, then the fishmonger, the butcher's or the inn's kitchen. Food from it joins [food and sleep](food-and-sleep.md), and is bought and sold with [money](money.md).
- **Seasons and luck.** What's about comes from the season, the weather and the seed. A day can come home with nothing.
- **Tackle and kit.** Rods, nets, bait and the like, bought from a shop the pack brings, and worn out with use.
- **The law.** Licences, seasons and places that are off limits, kept by the town's law ([law and combat](law-and-combat.md)); poaching is a crime with or without a witness.
- **Same rules for everyone.** Townsfolk fish and trap by their nature and the seed, and tell of the one that got away.

Owner's answers (14 December 2026): **fishing and trapping only**, no hunting with weapons; and it comes **after the other packs** in the order below.

### Careers, skills and adventures

Mods are also where the game can grow in new narrative directions: careers, skills, tasks, and quests and adventures. These build on the use-based skills and professions already planned ([learnable skills](phase-5.md#planned-mechanic--professions-and-learnable-skills)), and on the first [quest](quests.md), whose list of wants has stable IDs a mod can add to.

## Order

Procedural towns and their residents come first, before every mod (owner decision, 1 December 2026): the base game is done first. See [procedural towns](procedural-towns.md).

1. ~~The content loader, which every mod needs.~~ Built 30 November 2026.
2. The murder mystery mod. Planned in [its own plan](murder-mystery.md). Step 1, death for mod towns, is built. The victim is one of the town's residents, so it builds on [procedural towns](procedural-towns.md).
3. The grown-up mod: sex and drugs.
4. Hedge magic, the second example, and a check that mods stack (owner request, 2 December 2026: “top priority”). *Built (see “Stacking” below).*

## How a mod reaches the game

Built on 30 November 2026: a pack can carry a `lists.json` that changes the base game's basement reasons, keepsakes and quest wants, and `-mod PACK_DIRECTORY` starts a new save with it. The format and rules are in the [content pack guide](../content-packs.md#lists). The loader does what this plan asked:
- It reads a pack's lists as untrusted data (`internal/content`).
- It checks every entry, and the save records the lists themselves and which packs and versions made them, so replay stays exact without the pack files (`internal/simulation/content.go`).
- A mod's entries add to the base list by default. A mod can choose, for each list, to change or replace the base entries instead (owner decision, 30 November 2026).

More lists, such as names, items and the narrator's lines a mod needs, join as the example mods need them.

Making and stacking mods (owner request, 1 December 2026: mods must stack, load easily as a game starts, and be neat enough that anyone can make one):
- `newmod ID` starts a pack in `mods/` from a template.
- `mods` lists the packs the game can find.
- `-mod` takes a pack's ID as well as its directory, and loads the packs it depends on without being asked.
- `packcheck` takes an ID too.

The guide is in [Making a mod](../content-packs.md#making-a-mod).
- **Loader.** A pack named by ID was found in `mods/` before `content/`. A pack and the pack it depends on stacked: the dependency loaded first, and the pack changed an entry the dependency had added. Naming a pack twice, a pack that doesn't exist and a missing dependency were reported. A directory still worked. The list showed every pack, sorted, with what each changes. A new pack from the template loaded as it was, and the template never overwrote a pack or took a bad ID. [Loader checks](../../internal/content/content_test.go)
- **Terminal.** `newmod my-town` started a pack. Given a dependency on the example pack, `mods` listed it with what it needs and changes, and `-mod my-town` made a game with both packs, in order. A second `newmod my-town` was refused. [Terminal test](../../cmd/sloptown/mods_test.go)

Results:
- **Simulation.** A pack added a basement reason and a keepsake and changed a quest want, without touching the base lists; a second pack replaced the keepsakes. No packs gave the base lists, and a town made through them matched one made without. Adding an existing ID, changing a missing one, an unknown mode, an empty edit, a bad ID, a control character, a line break, a placeholder other than `{host}`, text too long or empty, an ID repeated within a pack, and the same pack twice were all rejected. A super hard town made with a pack that replaced every list told the pack's story, asked for the pack's want and gave the pack's keepsake, with its own words when used; it recorded the pack and restored. A tampered keepsake, or a home reason missing from the saved list, was rejected. A want the town couldn't supply left the town without a quest. [Simulation checks](../../internal/simulation/content_test.go)
- **Loader.** The example pack and the metadata-only smoke pack composed. Packs came after their dependencies and otherwise in ID order; a missing dependency, a cycle and a pack chosen twice were rejected. Unknown lists or fields, trailing data, a non-object, a bad entry, an oversize file and a linked file were rejected. [Loader checks](../../internal/content/content_test.go)
- **Terminal.** A save made with `-mod` named its pack in `difficulty`, and still did on a visit without `-mod`; a plain save named none, and a pack that wouldn't load stopped the start with the reason. [Terminal test](../../cmd/sloptown/mods_test.go)
- **Existing tests.** The quest and home tests now use the exported entry types and the town's own lists. `packcheck`'s tests are unchanged, and its output line is the same.

The `go test ./...` suite (internal/simulation 122 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## Stacking (2 December 2026)

The owner asked for a stacking check first: the base game, the mystery alone, the magic alone, and both together on seed 42, with a test that each mod adds only its own things, then printouts of the stacked town.

- **The test.** `TestModsStack` makes twelve seeds four ways from the real pack files in `content/`. With the mystery and its weapons taken away, the town is made of the same things (layout, people and names, homes, families, businesses, street, past, hopes, keepsake and things) whether the mystery joined the base game or the magic town. Naming the packs in either order gives the identical town. The magic town has no mystery and no death, and its street and businesses come from its own lists. The mystery's values list leans its people toward honesty, which shifts their trust a little; the test leaves such inner numbers out, as they are the pack's own doing. [Stacking checks](../../internal/content/stacking_test.go)
- **Printouts.** Seed 42 with hedge magic alone, and with both mods: the first day is the same apart from the mystery's two things. The magic town's book is told after A Midsummer Night's Dream, and the stacked town's after Hamlet. [Printouts](../printouts/README.md)
- **Found while playing.** Meeting six people filled the six places in a day's story and pushed out the errand. From content version 103 (`stackVersion`, [stacking.go](../../internal/simulation/stacking.go)), a day's meetings share one place. [Recap checks](../../internal/simulation/foundation_test.go)

The `go test ./...` suite (internal/simulation 380 s), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Questions for the owner

1. ~~Should a mod's list replace the base list or add to it?~~ Settled on 30 November 2026: a mod adds to the base by default, and can change the base as an option.
2. ~~Should drinking tie into feelings and relationships?~~ Settled on 30 November 2026: drinking changes levels such as charm, intellect, strength and how outgoing someone is, with a small roll to go the opposite way, and opens funny lines whose results differ. The mod carries its own narration.
3. ~~Which example mod first?~~ Settled on 30 November 2026: a murder mystery mod first, then the grown-up mod. See “Order”.
4. ~~Charm, intellect and strength aren't levels yet. Add them first?~~ Settled: all the levels belong in the game in time; see [stats](stats.md).

The `go test ./...` suite (internal/simulation 133 s), the phase 0 check script and the seed-42 smoke command passed for this change. The smoke hash repeated unchanged.
