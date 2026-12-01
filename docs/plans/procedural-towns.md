# Procedural towns

Status: started 1 December 2026. Step 1, choosing the town's size and its townsfolk, is built (content version 73, `townVersion`; see Results). The rules are in `internal/simulation/town.go`.

## What the owner wants

Owner directions, 1 December 2026: nothing in the game is fixed by hand. Every new game is a different town, made from its seed, and the player shapes it before it starts. Procedural towns and their residents come before every mod: the base game is done first.

- **Choose the town.** Starting a new game, the player chooses how big the town is: how many buildings and businesses it has, and how many people live there. The choices are a village, a town, or a custom size within the limits.
- **Population.** The base game has at least seven residents. The top number comes from measurement: the most residents the game can run within its system requirements, and the number that lets a town last as long as it should.
- **Relationships from the start.** Some residents are already in relationships when the game begins: dating, married, or raising children. Like everything else, this comes from the seed.
- **More going on.** Over time the town gains more careers and more going on in it, all still seeded procedurally.
- **A town with a life of its own.** The narrative engine follows the town's life over time:
  - items wear out, get used up and disappear;
  - tasks and quests come and go as the town changes;
  - the narration moves on with the town.
- **Mods come after.** The [murder mystery](murder-mystery.md)'s victim is one of the town's own residents, so the mystery waits for towns with plenty of residents.

## What the master design says

The [master design](../design/Slop_Town_Master_Design_Revised_v7.docx) already covers much of this:

- **Generation (§6).**
  - The same configuration, seed and content versions always give the same world.
  - Separate seed streams per concern (geography, residents, objects, events) keep one change from reshuffling everything else.
  - Generation produces geography, districts, streets, buildings and businesses, residents, professions, relationships, objects, histories and schedules, all made together so they fit: “the baker is on the street where her family has been for generations”.
  - Generation keeps records, so any fact can answer “why does this exist?”.
  - Content packs contribute rules, and ordinary lives matter.
- **Space (§7).** Town → district → street → intersection → building → floor → room → square.
- **Hardware (§4).** No GPU for ordinary play. Memory budgets by tier:
  - 4 GB: a reduced, text-only world;
  - 8 GB: the preferred baseline;
  - 8 to 16 GB: larger worlds;
  - 16 GB and up: demanding settings.

  Development and tests run on Lubuntu.
- **Level of detail (§4.1).** Simulating every resident every minute won't fit, so detail comes in tiers:
  - full detail near the player or in an active story;
  - reduced detail elsewhere;
  - statistical detail far away.

  Nobody freezes when the player leaves; they just cost less.
- **First slice (§27).** One street of 8 to 10 buildings, interiors for 2 or 3 of them, and about 12 residents with schedules, needs, personality levels and notebooks. Open question 5 asked the default town size; the owner's village and town answer it.
- **Narration (§38, §39).** The narrative engine only tells what the simulation recorded, and it must work with templates alone. The test for it is a hundred seeded runs, each producing a chronicle a developer can read.
- **Living objects and the economy (§20, §31).** Objects wear, move, change hands and run out, by the same rules for everyone. A flour shortage can ripple through prices, purchases and plans.

## Sizes

| Choice | Residents | How many |
| --- | --- | --- |
| `village` | 7 to 12 | The seed picks |
| `town` | 13 to 24 | The seed picks |
| A number | 7 to 24 | Exactly that many |

The residents include the baker, the porter, the guest and the clerk. The top number, 24, is provisional: step 4 measures it against the 4 GB and 8 GB tiers.

## Order

1. ~~**Choose the town, and its townsfolk.**~~ Built 1 December 2026. `-town village`, `-town town` or `-town N` makes a new game whose population comes from the choice and the seed. Each resident beyond the four is a townsperson: a seeded name from name lists that packs can change, every trait and stat by the shared rules, and an apartment of their own. They stay home for now.
2. **Homes on the street.** The town grows past one short street: each home is a building with a door, and the street has room for them. The town's map is generated from the seed, starting with the first slice's street of 8 to 10 buildings.
3. **Out and about.** Townsfolk leave home, walk the street, come into the bakery as customers and go home again, by the same rules as the four. Level of detail keeps distant residents cheap. Their names need their own way of being written: “You see Hazel Thistlewood”, not “the Hazel Thistlewood”. New games then default to a village.
4. **Measure the top number.** Time a turn and measure memory for towns of growing size on modest hardware (Lubuntu, the 4 GB and 8 GB tiers), and set the limits from it.
5. **Careers and businesses.** More kinds of work and more shops, each seeded, and the player chooses how many buildings and businesses.
6. **Relationships and families.** Residents who start out dating, married or raising children, living together, from the seed.
7. **A town that changes.** Things wear out, get used up and disappear; tasks and quests come and go.
8. **The narrator.** Procedural narration of the town's life, from templates first (§38).

## The narration idea

The owner suggested drawing on Shakespeare's works for the narration in the whimsical base game. His plays and poems are in the public domain, so the original texts are free to use. Modern editions can add copyrighted notes, so we'd work from an original public-domain text and record where it came from, as §14.5 asks of its other sources. Templates could borrow his turns of phrase, and a narrator voice could quote him at the right moments. This belongs to step 8.

(“Hamlet” had come up as a size of town, meaning a very small village, not the play. The sizes are now a village and a town.)

## Results

### Step 1: choose the town, and its townsfolk (1 December 2026)

- **Choosing.** `-town` with `-second-table` takes `village`, `town` or a number from 7 to 24. The town keeps its size and population, and `difficulty` says “Your town: a village, with 9 residents.” Without `-town`, a new game is today's bakery, unchanged.
- **Townsfolk** (`town.go`):
  - IDs run `townsfolk-1`, `townsfolk-2` and so on, and each name is a given name and a family name, never repeated in a town.
  - Their traits and stats come from seed streams of their own, by the same rules as the guest and the clerk, so a bigger town never changes the four.
  - Each lives in an apartment on its own floor plan. Nobody outside can see or hear in, and they can't see or hear out.
- **Name lists.** Two new lists, `given_names` (30 names) and `family_names` (20), each with stable IDs. Packs can add to, change or replace them. A name is one word of plain text, and a town too big for its name lists isn't made.
- **Developer tool.** `sloptown census -db PATH` lists everyone who lives in town, with the IDs that `profile` and `notebook` take.
- **Checks.** A save is rejected if:
  - the population doesn't match its size and seed;
  - there are homes without a town;
  - a name is repeated;
  - an outgoing level doesn't match the seed;
  - a home has the wrong owner or floor plan;
  - there is an unexpected townsperson;
  - or a townsperson is dead (they live in town, so the death rule covers them too).

Tests:
- **Simulation.** Over 40 seeds, villages had 7 to 12 residents and towns 13 to 24, and the village sizes varied. A custom 9 had 9. A size of 6, 25 or “city”, or a town without the second table or the minute clock, was rejected. In a town, the four matched today's bakery exactly. Every townsperson had a unique two-word name, a home, and every trait and stat. The same seed made the same town, another seed made other people, and a town restored from its save. Through thirty minutes of play, the townsfolk stayed home and noticed nothing. A pack's name lists named the townsfolk, too few names for the town stopped it being made, and a name with a space was rejected. Nine kinds of tampering were rejected. [Simulation checks](../../internal/simulation/town_test.go)
- **Loader.** A pack's `given_names` and `family_names` composed. [Loader checks](../../internal/content/content_test.go)
- **Terminal.** `-town 9` made a town of 9. `difficulty` said so, and still did on a later visit. `census` listed the four and five townsfolk in apartments. A plain game had no town, and `-town 99` was refused with the limits. [Terminal test](../../cmd/sloptown/town_test.go)

The `go test ./...` suite (internal/simulation 135 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.
