# Mods: directions from the owner

Status: recorded 30 November 2026 from the owner's description. Nothing here is built except the hook it starts from, the basement reasons. Each mod would get its own plan before any code. It builds on the existing boundary between the base game and community mods ([Phase 6](phase-6.md#base-game-food-and-community-realism-mods)) and on the [content pack manifests](../content-packs.md).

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
- **Hard luck.** Its basement reasons can draw on these themes.
- **Same rules.** Residents and the player are affected the same way.

As the Phase 6 boundary already says for realistic death and intimacy, this content belongs only in an optional mod, never in the base game.

### A magical mod

A town with magic in it. A player on super hard needs a magical reason to be staying in someone's basement, and the mod supplies those reasons in place of the base game's.

### Careers, skills and adventures

Mods are also where the game can grow in new narrative directions: careers, skills, tasks, and quests and adventures. These build on the use-based skills and professions already planned ([learnable skills](phase-5.md#planned-mechanic--professions-and-learnable-skills)).

## How a mod reaches the game

Content packs today are manifests only: `cmd/packcheck` validates the metadata, and nothing loads content yet. Until a loader exists, the base game keeps its lists in the simulation, with a stable ID for each entry. A save records the ID it drew, so a mod's list can later stand in for the base list without changing how a save works.

A loader would need to:
- Read a pack's lists, such as basement reasons, as untrusted data.
- Check every entry, and record in the save which packs and versions were active, so replay stays exact.
- Add a mod's entries to the base list by default. A mod can choose, for each list, to change or replace the base entries instead (owner decision, 30 November 2026).

## Questions for the owner

1. ~~Should a mod's list replace the base list or add to it?~~ Settled on 30 November 2026: a mod adds to the base by default, and can change the base as an option.
2. ~~Should drinking tie into feelings and relationships?~~ Settled on 30 November 2026: drinking changes levels such as charm, intellect, strength and how outgoing someone is, with a small roll to go the opposite way, and opens funny lines whose results differ. The mod carries its own narration.
3. Which example mod should be built first, after the loader?
4. Charm, intellect and strength aren't levels in the game yet; only confidence (how outgoing someone is) and endurance are. Should the base game add them first, so a mod can change them?
