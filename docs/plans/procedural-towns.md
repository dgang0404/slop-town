# Procedural towns

Status: started 1 December 2026. Step 1, choosing the town's size and its townsfolk, is built (content version 73, `townVersion`), step 2, homes on the street (content version 74, `streetVersion`), and step 3, out and about (content version 75, `outingVersion`), step 4, measuring the top number, step 5, careers and businesses (content version 76, `businessVersion`), step 6, relationships and families (content version 77, `familyVersion`), step 7, a town that changes (content version 78, `changeVersion`), and step 8, the narrator (content version 79, `narratorVersion`); see Results. Every step of this plan is built. The rules are in `internal/simulation/town.go`, `street.go`, `outings.go`, `business.go`, `family.go`, `changes.go` and `narrator.go`.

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
  - Generation produces geography, districts, streets, buildings and businesses, residents, professions, relationships, objects, histories and schedules, all made together so they fit: “the worker is on the street where her family has been for generations”.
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
| A number | 7 to 100 | Exactly that many |

The residents include the worker, the porter, the guest and the clerk. The top number, 100, is the owner's cap (1 December 2026), set from step 4's measurements.

## Order

1. ~~**Choose the town, and its townsfolk.**~~ Built 1 December 2026. `-town village`, `-town town` or `-town N` makes a new game whose population comes from the choice and the seed. Each resident beyond the four is a townsperson: a seeded name from name lists that packs can change, every trait and stat by the shared rules, and an apartment of their own. They stay home for now.
2. ~~**Homes on the street.**~~ Built 1 December 2026. The street runs south past the corner, with a numbered front door for each townsperson's home on one side or the other. The seed names the street and decides who lives at which number. Counting the workplace, a village's street has 4 to 9 buildings and a town's 10 to 21; the master design's first slice of 8 to 10 is a large village or a small town.
3. ~~**Out and about.**~~ Built 1 December 2026. Each day the workplace is open, every townsperson comes out of their front door, walks up the street into the workplace, stays a while and goes home, by the player's own commands. They are written by name: “You see Hazel Thistlewood”, not “the Hazel Thistlewood”. Defaulting new games to a village waits until later, with the other limits the owner set aside (1 December 2026).
4. ~~**Measure the top number.**~~ Built 1 December 2026. The developer tool `sloptown measure` times towns of growing size, in memory and in a save. From its numbers, a custom town can have up to 48 residents. The village and town presets stay 7 to 12 and 13 to 24.
5. ~~**Careers and businesses.**~~ Built 1 December 2026. A town has businesses along its street besides the workplace, from a list packs can change. Each has a townsperson working there, which is their career. The player can choose how many with `-businesses N`, or the seed picks. More kinds of work, and more going on in town, can come later, all seeded.
6. ~~**Relationships and families.**~~ Built 1 December 2026. The seed groups the townsfolk into households: people who live alone, couples dating, married couples, and families with children. Married couples and families share a home and a family name.
7. ~~**A town that changes.**~~ Built 1 December 2026. Baking uses up flour and an empty sack is gone; a picked sprig wilts away after a day; each morning a few people may want something, and a request nobody brings is dropped after three days.
8. ~~**The narrator.**~~ Built 1 December 2026. The town's changes are recorded as events; a developer tool, `chronicle`, tells a town's days from them with templates; and each day opens with a line from Shakespeare in the player's journal.

## The narration idea

The owner suggested drawing on Shakespeare's works for the narration in the whimsical base game. His plays and poems are in the public domain, so the original texts are free to use. Modern editions can add copyrighted notes, so we'd work from an original public-domain text and record where it came from, as §14.5 asks of its other sources. Templates could borrow his turns of phrase, and a narrator voice could quote him at the right moments. Step 8 begins with the second: each day opens with one of his lines.

(“Hamlet” had come up as a size of town, meaning a very small village, not the play. The sizes are now a village and a town.)

## Results

### Step 1: choose the town, and its townsfolk (1 December 2026)

- **Choosing.** `-town` with `-second-table` takes `village`, `town` or a number from 7 to 24. The town keeps its size and population, and `difficulty` says “Your town: a village, with 9 residents.” Without `-town`, a new game is today's workplace, unchanged.
- **Townsfolk** (`town.go`):
  - IDs run `townsfolk-1`, `townsfolk-2` and so on, and each name is a given name and a family name, never repeated in a town.
  - Their traits and stats come from seed streams of their own, by the same rules as the guest and the clerk, so a bigger town never changes the four.
  - Each lives in an apartment on its own floor plan. Nobody outside can see or hear in, and they can't see or hear out.
- **Name lists.** Two new lists, `given_names` (30 names) and `family_names` (20), each with stable IDs. Packs can add to, change or replace them. A name is one word of plain text, and a town too big for its name lists isn't made. On 2 December 2026 the owner asked for varied names, ordinary and unusual, from many places, instead of whimsical English ones: the lists became 72 given names and 54 family names, keeping a few of the old.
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
- **Simulation.** Over 40 seeds, villages had 7 to 12 residents and towns 13 to 24, and the village sizes varied. A custom 9 had 9. A size of 6, 25 or “city”, or a town without the second table or the minute clock, was rejected. In a town, the four matched today's workplace exactly. Every townsperson had a unique two-word name, a home, and every trait and stat. The same seed made the same town, another seed made other people, and a town restored from its save. Through thirty minutes of play, the townsfolk stayed home and noticed nothing. A pack's name lists named the townsfolk, too few names for the town stopped it being made, and a name with a space was rejected. Nine kinds of tampering were rejected. [Simulation checks](../../internal/simulation/town_test.go)
- **Loader.** A pack's `given_names` and `family_names` composed. [Loader checks](../../internal/content/content_test.go)
- **Terminal.** `-town 9` made a town of 9. `difficulty` said so, and still did on a later visit. `census` listed the four and five townsfolk in apartments. A plain game had no town, and `-town 99` was refused with the limits. [Terminal test](../../cmd/sloptown/town_test.go)

The `go test ./...` suite (internal/simulation 135 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 2: homes on the street (1 December 2026)

- **The street** (`street.go`). In a town the player sized, the street runs south past the corner where the guest and the clerk sit, one square wide, with one row for every two townsfolk.
  - Each townsperson's home has a front door on the street, numbered the usual way: odd numbers on the west side and even on the east, counting from the corner.
  - The seed decides who lives at which number. A plot nobody lives on is a hedge.
  - The seed also names the street from a new list, `street_names` (eight names, such as Honeysuckle Row), which packs can change.
- **Doors.** Walking down the street, the player sees “the closed door of number 3 to the west”.
  - Anyone can knock.
  - A front door is locked to everyone but whoever lives there (“The door of number 3 is locked.”), by the same rule for everyone.
  - The townsfolk still stay home; going out through their own doors is step 3.
- **Where to see it.** `difficulty` names the street: “Your town: a village, with 9 residents, on Honeysuckle Row.” `census` gives each townsperson's address, such as “an apartment at 3 Honeysuckle Row”.
- **Floor plans of any size.** Floor plans used to be a fixed 5 by 4 squares; now a floor can be any length. Saves read and write them exactly as before, so older saves and the smoke hash are unchanged. A town from step 1 keeps its one short street.
- **Endurance.** The street's squares beyond the corner don't count toward the walking that trains endurance, which still comes from the workplace's own squares. Endurance tracks squares in a fixed-size record.
- **Checks.** A save is rejected if any of these is wrong:
  - the street's length;
  - a row's width;
  - a hole in a wall;
  - a street name it doesn't know;
  - a repeated house number;
  - a front door that has moved or been renamed.

Tests:
- **Simulation.** In a town of 13 to 24:
  - the street had a row for every two homes, each with a numbered door on the right side, an address and a square in front;
  - the same seed laid the same street, and other seeds named it or numbered it differently;
  - it restored from a save.

  Walking down it:
  - the player saw a closed door by its number;
  - opening it was refused as locked, and knocking was accepted;
  - walking north led back to the corner, and the town restored after the walk.

  Checks:
  - a pack's street name named the street;
  - eight kinds of tampering were rejected;
  - a town from step 1 still loaded.

  The test of the sight-line tracer was updated for floors of any size. [Simulation checks](../../internal/simulation/street_test.go)
- **Loader.** A pack's `street_names` composed. [Loader checks](../../internal/content/content_test.go)
- **Terminal.** `difficulty` named the street, and `census` gave five addresses. [Terminal test](../../cmd/sloptown/town_test.go)

The `go test ./...` suite (internal/simulation 116 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 3: out and about (1 December 2026)

- **A daily visit** (`outings.go`). Each day the workplace is open, every townsperson goes out once:
  - they come out of their front door, walk up the street and into the workplace;
  - they stay a while, then walk home and go in.
- **From the seed.** When each person sets off (between 7:30 and 16:30) and how long they stay (10 to 30 minutes; one to two and a half hours since 19 December 2026) are fresh draws from the seed, for each person each day. Someone who misses the hour they meant to set off, or finds the workplace shut, stays home that day.
- **The same commands as the player.** The townsfolk use “go out”, “go into the workplace” and “go home”, one step a minute, so the same rules hold:
  - they open the workplace door on their way;
  - they see and hear what anyone there would, and keep notebooks;
  - they can be spoken to and introduced to.
- **Any home.** Going home and going out work for every home now, not only the player's. A townsperson leaves their front door shut behind them.
- **Names.** In play, a townsperson is written by name: “You see Cedric Puddlefoot to the south.”, “Cedric Puddlefoot is inside the workplace.” The simulation still writes everyone as “the …”, which suits a role, and the terminal writes the townsfolk's names without it. The `journal` export command and the developer tools still write “the”.
- **Cost.** Someone at home who isn't due out takes no turn, so a town costs little more than the workplace. A day of a village's turns ran in well under a second in the tests. This is the master design's level of detail (§4.1) in its simplest form; step 4 measures it properly.
- **Checks.** Only townsfolk keep visits, from this version on, and never negative ones.
- **Not yet.** New games still start as today's workplace without `-town`. Defaulting to a village waits with the limits the owner set aside. Townsfolk don't buy anything yet: that waits for the economy.

Tests:
- **Simulation.**
  - Over a village's day, every townsperson went out once, went into the workplace, went home once and was home by evening.
  - Some of them noticed things on the way.
  - The day restored from its save.
  - Each person's start and stay fell within the limits and changed from day to day, and they didn't all set off at once.
  - A visit kept by the worker, a negative one, and one in an older town were rejected.
  - Beside the player, a townsperson offered talk lines and accepted an introduction.

  [Simulation checks](../../internal/simulation/outings_test.go)
- **Terminal.** On seed 42, the village's first visitor was written “You see Cedric Puddlefoot to the south.” and “Cedric Puddlefoot is inside the workplace.”, and nowhere with “the”. [Terminal test](../../cmd/sloptown/town_test.go)

The `go test ./...` suite (internal/simulation 117 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 4: measuring the top number (1 December 2026)

**The tool.** `go run ./cmd/sloptown measure` makes custom towns of the sizes given (`-sizes 7,12,24,48,96`, beyond the players' limit for measuring only) and plays each from 7:00. Each town is played in memory (`-minutes`) and in a real save (`-saved-minutes`), on one core by default (`-cores`). For each size it reports:
- milliseconds per minute of town time in memory, and the slowest single minute;
- memory used;
- milliseconds per minute in a save, as the terminal plays with `-db`;
- how many KB the save grows per hour of town time.

It runs in seconds. The owner can run it on the Lubuntu machine the game should run on.

**Measured here.** An 11th-generation Intel Core i5-1135G7 laptop, on one core, Ubuntu 22.04. Each town played a whole day (1,440 minutes) in memory and 10 hours in a save, on seed 42:

| Residents | ms per minute, memory | Slowest minute | Memory | ms per minute, saved | Save growth per hour |
| --- | --- | --- | --- | --- | --- |
| 7 | 0.08 | 2.3 ms | 6 MB | 1.4 | 178 KB |
| 24 | 0.19 | 4.2 ms | 7 MB | 2.5 | 204 KB |
| 48 | 0.40 | 3.6 ms | 9 MB | 4.4 | 315 KB |
| 96 | 1.17 | 7.8 ms | 13 MB | 9.5 | 540 KB |
| 192 (10 hours) | 10.5 | 32 ms | 27 MB | 17 (1 hour) | 752 KB |

**What the numbers say**
- **Turn time decides the limit, and it grows faster than the town.** Doubling from 96 to 192 residents made a minute five times slower. A long street lets many people see each other at once, so most of the cost is in sight lines. The master design's level of detail (§4.1) is the way past that, when bigger towns are wanted.
- **Saved play stays steady over a long game.** A saved minute cost the same after ten hours as after one.
- **Memory is small at every size.** It's well inside even the 4 GB tier.
- **Saves grow steadily.** About 4 to 5 MB a town day at 24 residents, and over 7 MB at 48. Most of that is there with only the four. That growth, not the population, limits how long a town can last; making saves smaller is a step of its own.

**The rule.** A minute of town time in a save must cost at most about 5 ms on this machine. A night's sleep (480 minutes) then takes about 2 seconds here, and stays within a few seconds on a machine three times slower. A 48-resident town takes 4.4 ms; 96 takes 9.5. So a custom town can have up to 48 residents (`MaxPopulation`).
- The village (7 to 12) and town (13 to 24) presets keep their ranges, so existing saves still match their seeds.
- Raising the limit needs no new content version.

**Found by measuring.** A townsperson who had walked only the street beyond the corner, where steps aren't tracked, made the save fail to load (“missing walking route”). The in-memory tests never reloaded at that moment; the saved measurement did. The walking check now allows it in a town with a street, and a regression test reloads a town at every minute of a day.

Tests:
- **Simulation.** A town of 7 loaded from its save at every minute of a day (the regression), and failed to without the fix. The largest town, 48, had 48 residents, played a day and loaded every ten minutes. 48 was accepted and 49 refused. [Simulation checks](../../internal/simulation/outings_test.go)
- **Terminal.** `measure -sizes 7,60` reported both towns. Making a 60-resident town afterwards was still refused, so measuring doesn't raise the players' limit. A size of 3 was refused. `-town 99` named the new limit. [Terminal test](../../cmd/sloptown/town_test.go)

The `go test ./...` suite (internal/simulation 115 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### The cap of 100 (owner decision, 1 December 2026)

The owner capped a custom town at 100 residents. At 96 residents a saved minute costs about 9.5 ms on the measured laptop, so a night's sleep takes about 5 seconds there. A save grows about 540 KB per town hour. The village and town presets keep their ranges.

### Step 5: careers and businesses (1 December 2026)

- **Businesses** (`business.go`). Besides the workplace, a town has a few businesses from a new list, `businesses`, which packs can change. Each entry has an ID, a name, the job of whoever works there, and opening hours on the 24-hour clock. The base game has ten:
  - a tea room, a bookshop, a greengrocer's, a florist's and a tailor's;
  - a hardware shop, a sweet shop, a cobbler's, a barber's and a library.
- **How many.** The seed gives a village 1 or 2, and a town 2 to an eighth of its population. `-businesses N` chooses instead. A town can't have more businesses than townsfolk to work in them, or more than ten.
- **What the seed picks.** Which kinds, where on the street each stands (businesses share the numbered plots with homes), and which townsperson works in each. That job is their career: “bookseller at the bookshop”.
- **Going in.** Each business has a front door and a shop floor of its own.
  - During opening hours anyone can “go into the bookshop” (or the greengrocer's: the terminal takes the name as typed) and “go out” again.
  - Outside opening hours it's closed (“The bookshop is closed.”), and its door is locked to everyone but whoever works there.
- **A working day.** A worker sets off early enough to walk to work, plus a few minutes the seed picks each day, and arrives before opening. They stay until closing, then go home. A shop that opens at 7:00, when the story starts, waits on its worker's walk on the first morning only.
- **Everyone else.** Anyone who doesn't work spends their daily outing in the workplace or in a business open at the time, as the seed picks for each person each day.
- **Where to see it.**
  - `difficulty`: “Besides the workplace, the town has a bookshop and a greengrocer's.”
  - `census`: each worker's career, as in “works as a bookseller at the bookshop”.
  - Inside a shop: “You see Elsie Puddlefoot here.”
- **Not yet.** Nothing is bought or sold: that waits for the economy. Workers don't yet visit the workplace on working days.
- **Going into an unknown place.** The terminal now passes any place it doesn't know to the game, since it may be a business, and the game refuses one that isn't: “You can go into the workplace or a shop on the street, out to the street, or home.”
- **Found along the way.** All three were fixed before this step was committed.
  - The townsfolk's turns had planned their moves against a stale clock, so a shop looked closed to visitors. Their moves are now planned at the current minute, as the player's are; the four's routines are untouched.
  - Walking inside a shop was counted toward endurance as if on the street, which made a save fail to load. Walking now counts only on the town's own floor, which is what older towns already did.
  - A trip into a shop kept going after arriving.

Tests:
- **Simulation.**
  - Businesses on the street: over 20 seeds, villages had 1 or 2 businesses and towns 2 or more. A 30-resident town with 4 had different kinds, different workers, numbered doors and careers, and restored. Asking for none gave none, and six businesses for five townsfolk was refused.
  - A working day: each worker was at work for all of opening hours and home by evening. Everyone else went out, and across seeds some spent their outing in a business. The town restored every hour.
  - Going in: the player was refused before opening, walked in once open, met the worker, went out to the square in front, and the town restored.
  - Packs and tampering: a pack's forge replaced the businesses. A business with no job, with hours past 22:00, or open for only an hour was rejected. Nine kinds of tampering were rejected.
  - The earlier town tests now ask for no businesses, so they keep testing what they did.

  [Simulation checks](../../internal/simulation/business_test.go)
- **Loader.** A pack's `businesses` composed. [Loader checks](../../internal/content/content_test.go)
- **Terminal.** With `-town town -businesses 2` on seed 42:
  - `difficulty` listed a bookshop and a greengrocer's;
  - “go into the bookshop” walked there and in, and inside the player saw “Elsie Puddlefoot here”;
  - `census` gave both careers;
  - nine businesses in a town of nine were refused.

  [Terminal test](../../cmd/sloptown/town_test.go)

The `go test ./...` suite (internal/simulation 129 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 6: relationships and families (1 December 2026)

- **Households from the seed** (`family.go`). When a town is made, the seed shuffles the townsfolk and groups them in turn:
  - about a quarter of draws make a family: a married couple with one to three children;
  - about a fifth make a married couple;
  - about one in seven make a couple who are dating;
  - the rest live alone.

  Every new game is different.
- **Homes.** A married couple, with any children, share one home: a house (the floor plan of the player's house on easy) for a family, an apartment for a couple. A couple dating lives apart. A town has fewer homes than people, so its street is shorter.
- **Names.** A married couple share the first partner's family name, and their children take it. The seed draws a new first name for anyone who would otherwise share a whole name with someone else in town.
- **Bonds.** These use the existing one-way affection and trust:
  - partners start liking and trusting each other at 8 if married and 7 if dating;
  - parents and children start at 9.

  Affection fades by the shared rule, but between people married to each other, or between parent and child, it never fades below fond (6). A dating couple's fades like anyone's.
- **Who does what.** Children never hold jobs: workers are chosen from the grown-ups. Children go out once a day like anyone else. A home's front door opens for everyone who lives there.
- **Where to see it.** `census` gives each person's ties: “married to Tansy Wickerby”, “dating Rowan Fernsby”, “child of … and …”, “parent of …”. Nothing about it is shown to players beyond what they see and hear, as AGENTS.md asks.
- **The four.** The worker, the porter, the guest and the clerk keep their own stories, and none of them has a partner.
- **Checks.** A save is rejected if:
  - a partner isn't paired back;
  - a married couple live apart, or a couple dating live together;
  - a child has no parents, or the wrong ones;
  - one of the four has a partner;
  - a child works;
  - someone lives with a family not their own, or in two homes;
  - there are families in an older town.

  Towns made before this version keep one person to an apartment.
- **Not yet.** Couples don't yet spend time together beyond sharing a home, children don't go to school, and nobody is born, marries or moves in during play. Those are for the narrator and a changing town (steps 7 and 8).

Tests:
- **Simulation.**
  - Households: over 30 seeds, towns had people living alone, couples, families and couples dating. Families lived in houses, households shared a family name, every name was different, couples dating lived apart, and no child worked.
  - Bonds: on a town with every kind of household, partners started at 8 or 7 and parents and children at 9. A front door stayed unlocked for the spouse, and `census` named the ties. Over three days a married couple's and a parent and child's affection settled at 6, while a dating couple's faded below 7. The town restored every six hours.
  - Tampering: nine kinds were rejected.
  - Earlier tests now find each person's home by who lives in it. The step 1 check of an older save uses a town made as before families.

  [Simulation checks](../../internal/simulation/family_test.go)
- **Terminal.** `census` showed a marriage. [Terminal test](../../cmd/sloptown/town_test.go)

The `go test ./...` suite (internal/simulation 155 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 7: a town that changes (1 December 2026)

- **Used up** (`changes.go`). Each day's batch of bread uses a measure of flour from the oldest sack in the crate. A sack holds three; when it is empty it is gone, and the porter's existing rule brings a new one, if the porter is strong enough.
- **Worn away.** A mint sprig wilts a day after it is picked, wherever it is, in someone's hands or not, and is gone.
- **Gone, but on record.** Something used up or worn away stays in the save under its name, so notebooks and journals can still say “the mint sprig”. It is nowhere in the world: nobody can see, hold or use it.
- **Requests come and go.** At 8:00 each morning the seed has up to two people in town want something, residents or townsfolk, chosen among those without a request out already. The want comes from the same list as the keepsake quest.
  - Asked “Is there anything I can help you with?”, they say “If you could bring me a wooden spoon, I'd be ever so grateful.”, and `tasks` lists “Bring the worker a wooden spoon.”
  - Bringing it pleases them (“The worker smiles. “Thank you, that's just what I needed.””), and they like whoever brought it a little more. There is no reward to hand over.
  - A request nobody brings within three days is dropped, and they say “Not right now, thanks.” again.
  - The keepsake quest stays as it was, and is never dropped.
- **Only in a town the player sized.** Today's workplace, without `-town`, doesn't change this way, so its walkthroughs in the README hold.
- **Checks.** A save is rejected if:
  - something is gone but still somewhere;
  - something other than flour has measures, or a sack has more than three;
  - something other than a sprig was picked;
  - a person is gone;
  - a request carries a reward;
  - someone has two requests out;
  - a request is both done and dropped;
  - there are changes in an older town.
- **Not yet.** Nothing else wears out, and things are only used up by baking. Everything else waits for the economy and more kinds of work.

Tests:
- **Simulation.**
  - Flour: in a village, three and a half days of baking used up the first sack. A strong porter restocked, a weak one didn't, and the town restored. Today's workplace kept its flour.
  - Sprigs: a sprig in the player's hand was still there a minute before the day was out and gone a minute after, with its name on record and nothing left in view. The town restored.
  - Requests: six mornings made requests, and the early ones nobody brought were dropped. The worker asked for the spoon; the request showed in `tasks`, and bringing it pleased the worker, raised their liking for the player, emptied `tasks` and earned thanks when asked again. The town restored.
  - Tampering: nine kinds were rejected.

  [Simulation checks](../../internal/simulation/changes_test.go)

The `go test ./...` suite (internal/simulation 149 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Step 8: the narrator (1 December 2026)

Following the master design's narrative engine (§38): the simulation produces facts, and the narrator only tells them. It works from templates, with no model, and every line it writes stands for one recorded event.

- **The town's changes are events** (`narrator.go`). In a town the player sized, these are now recorded in the timeline like anything else that happens:
  - the day's bread being baked, with how it turned out;
  - a sack of flour brought in, or used up;
  - a sprig wilting;
  - a request made or dropped.

  Going out now also records the place left, so a home and a shop that face each other across the street can't be confused.
- **The chronicle.** `sloptown chronicle -db PATH` tells a saved town's days from its events, one line each with the time:
  - who set off from which address, went into the workplace or a shop, left, and went home;
  - what was asked for, brought and dropped;
  - what was baked, brought in, used up and wilted.

  `-sources` ends each line with the event it stands for. The chronicle sees the whole town, so it is a developer tool, as AGENTS.md asks: “7:01 Bramble Oakhollow sets off from 2 Honeysuckle Row.”, “7:17 The worker bakes the day's bread. It turns out good.”, “8:00 Wren Briarwell would like a mint sprig.”
- **A line to open each day.** Each town day opens with a line from Shakespeare, picked by the seed. The player's journal shows it at the start of each day's chapter, and the chronicle under each day's date. It states no fact, so it tells the player nothing they couldn't know.
  - The base game's list, `epigraphs`, has fourteen well-known lines from the public-domain plays: As You Like It, Romeo and Juliet, A Midsummer Night's Dream, The Merchant of Venice, The Tempest, Troilus and Cressida, Hamlet, All's Well That Ends Well, Twelfth Night and The Merry Wives of Windsor. (Taken out on 21 December 2026 by the owner's decision: the base game quotes nothing.)
  - Each is in its modern-spelling form, with its play, act and scene.
  - Packs can change the list.
- **Only in a town with a narrator.** Today's workplace has no line to open its days and records no town changes, so its journal and history are as they were.
- **Not yet.** The narrator doesn't yet write the player's moment-to-moment prose in its own voice, choose a line to suit the day's events, or find the threads in a town's story (§38.3). The hundred-seed campaign of §39 can build on the chronicle.

Tests:
- **Simulation.**
  - The chronicle: two days of a village gave two chronicle days. Each opened with that day's line, and every line matched the event it stands for. The story held together: nobody left a place the chronicle hadn't seen them go into, and nobody went home without having set off. It told townsfolk going out, going in, going home, and the bread being baked. The day's line came from the seed and changed from day to day, and the town restored.
  - Changes recorded: three and a half days in a village with a picked sprig recorded four bakes, one sack used up, one wilted sprig and the morning requests, each with its chronicle line.
  - Only in a town with a narrator: today's workplace had no day's line and recorded no town changes. A pack's line replaced the list, and an empty line, a placeholder or a missing source was rejected. Every base line was valid and named its act.

  [Simulation checks](../../internal/simulation/narrator_test.go)
- **Terminal.** In a village on seed 42:
  - the journal opened day 1 with “The fool doth think he is wise, but the wise man knows himself to be a fool.” — As You Like It, Act 5, Scene 1;
  - `chronicle -sources` began with the date and that line, and told “7:01 Bramble Oakhollow sets off from 2 Honeysuckle Row.” with its event;
  - today's workplace's journal had no such line.

  [Terminal test](../../cmd/sloptown/town_test.go)

The `go test ./...` suite (internal/simulation 141 s), the phase 0 check script and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

## World generation, round two (owner, 16 December 2026)

The owner, 16 December 2026: "looks like we still have a lot of work to do with world generation, no hard-coded item like the crate, spoon, the workplace. We are done with them old tests, we don't need it any more, it is all in git history." And: "the interior and the whole town needs a lot of work on the world generation. It needs to be this way to help other elements of the game seed, plus the game will feel stale if it's always the same."

What is still fixed today:
- **The first corner:** a room five squares by four at the top of the street, with the workplace behind a wall, its door, the bench one square east of the door and the crate at the same square in every town. It's the first test room of the game.
- **Rooms:** every home is one of four fixed plans (`home.go`), and every shop, the police station and the graveyard share one fixed plan (`shopFloorPlan`).
- **Things:** the crate and the spoon, the two phones, the mint planter at the door, and the bench are placed by the code, not by the place's kind.
- **The town's shape:** one street of plots, with side streets in a big town.

What round two does:
1. **The corner goes.** Nothing of it is kept for old saves or old tests. The workplace is a building on a plot like any other ([full-town clean-up](full-town-cleanup.md), step 3, part 4).
2. **Every inside is generated** from the seed and the place's kind: its size, its rooms and walls, and where its fixtures stand. A workplace has an oven and a counter, a library its shelves, a home its beds by household. No two of the same kind need look alike.
3. **Nothing is placed by name in the code.** The things in a place, its fixtures, tools and stock, come from its kind's data, so a pack adds a kind of place with its own things (clean-up step 3, part 5).
4. **The town's layout varies by seed:** street shapes, a square or a green, side streets, and in a city its layers ([big town](big-town.md)).

**When (owner, 16 December 2026, by the question tool):** 1 to 3 within the clean-up, since it's the same code as parts 4 and 5. 4, the layouts, comes right after the clean-up and before the words push, so the owner's one big read is of the new towns.

### Round two, first piece: insides drawn by the seed (16 December 2026)

- **The generator** (`interior_plan.go`, `planInterior`): from a kind's spec, a range of sizes and its rooms, each with the fixtures that stand in it, the seed draws a plan in the same marks as the fixed plans ('#' wall, 'e' arrival, a mark for each fixture) with a grid of which room each square is in. It splits the largest room along its longer side with a wall and a doorway until there are enough rooms, puts the arrival square on the first room's outer wall, and stands each fixture against a wall in its own room, off doorways and the arrival square. A draw where any square can't be walked to is drawn again; a spec that can't be laid out at all is turned away.
- **Checked:** `TestInteriorsAreDrawnBySeed`: for a three-room house and a one-room shop over 60 seeds, each plan is the seed's alone, sizes are in range, every square is reached, and each fixture stands once against a wall in its room; there were at least 40 different insides of each. `TestImpossibleInteriorsAreTurnedAway`: no rooms, too small, a wall mark used as a fixture, a repeated room, too many fixtures, and a backwards size are all refused.
- **Not wired in yet:** homes, shops and the workplace still use their fixed plans. They move to drawn plans with the corner's removal and fixtures by kind (clean-up step 3, parts 4 and 5).

### Varied layouts: the plan (roadmap step 2, 17 December 2026)

**The owner's answers (17 December 2026, by the question tool):**
- **Shapes:** street plans, a river and hills, all in this step: the seed picks a straight street, a bent one, a crossroads, or a street round a square or green; some towns have a river crossed by a bridge; some have hills, with steep lanes and steps between levels. Layered cities stay with roadmap step 21 ([town shapes](big-town.md#town-shapes-hills-bridges-and-layered-streets-owner-15-december-2026)).
- **Upstairs:** flats above shops, where a townsperson lives, reached by a stair from the street; and houses with their bedrooms upstairs.

**Where it stands.** The corner room is gone (the workplace is a building on a plot), but the four open rows at the head of the street are still there: the player starts at their second square, and the table's pair sit on their west edge. The main street is three columns (west doors, the walk, east doors) and a side street is a floor of its own; about sixty lines in twenty files lean on those columns and rows (`streetWalk`, `westPlots`, `eastPlots`, `roomHeight`, `mainStreetRows`). Nothing yet joins one floor to another but a door, and the basement home's stair down.

**The pieces, in order:**
1. **The player starts on their workplace's doorstep**, outside its door, and the head-of-street rows become an ordinary stretch of street; the table's pair sit where the seed finds a quiet corner. No test depends on the old start square.
2. **Stairs:** a way between two floors, a stair square on each; stepping onto it takes you up or down, with its own words. Anyone can be met on it. The same rules for the player and townsfolk, whose routes go through it.
3. **Upstairs:** two-floor homes (the bedrooms upstairs, drawn by the seed like every inside), and flats above some shops, a home of its own over the shop with a stair door on the street.
4. **Street plans:** the ground is drawn from a seeded plan, not fixed columns: plots are a door and the square in front of it, along a walk that runs straight, bends, crosses another, or goes round a square or green. Side streets join it as now. Streets can be wider than one walk, with pavements, so a flat's door can stand beside its shop's on the same plot (owner's idea, 17 December 2026).
5. **A river** with a bridge: water squares nobody walks on, a bridge of its own, words for both.
6. **Hills:** the street in levels joined by steps (piece 2's stairs, outdoors); steep lanes take longer to walk.
7. **The done-when check:** three seeds give visibly different streets (a test compares their plans), at least one with an upstairs walked to in play.

Each piece is its own commit or few, with its short tests, recorded here.

**The owner's answers on the start (17 December 2026, by the question tool):**
- **Everyone wakes at home.** A new game starts where everyone last slept: the player in their home (house, apartment, van or basement, by difficulty), the townsfolk in theirs, a little before work, by the seed. Each sets off at their own time and walks to work, so the first morning's streets fill with people. The same rule for the player and the townsfolk. This replaces the start on the workplace's doorstep (piece 1, below), which stays only as where the walk to work arrives.
- **Starting with no job** (roadmap step 6) **doesn't change the home:** the same homes by difficulty. No shelter for now; the council's shelter comes in roadmap step 12 ([council and care](council-and-care.md#still-to-build-24-december-2026)).

**What this adds, as pieces 1b and 1c, before stairs:**
- **1b. The player's home on a plot of its own,** like the townsfolk's homes, with its own door on the street (the gap below). Until then the home opens onto the old corner's square.
- **1c. Waking at home.** The first morning starts earlier, at a seeded minute before the first places open; everyone is at home, asleep or getting up; the townsfolk's working day (breakfast, setting off, arriving before opening) runs from there, as it already does on every later morning. The player wakes in their own home and decides what to do.

**Piece 1b, done (17 December 2026).** The player's home stands on a plot of its own. While the street is laid out it keeps a plot for the home to come (`homeKind`, `playerPlots`, street.go), so the street is long enough; the home takes the next plot after the businesses in the seed's order (`homePlot`). A house or an apartment opens a door on the street, named like any other ("door of number 7"); a van parks by the kerb in front of an empty plot, which keeps its wall; a basement stays under its host's home. A save checks the plot and the door like a townsperson's (`validStreet`). Played by hand on seed 42's village: going home on easy, medium and hard walks to the plot and goes in.
- **Gaps noted:** the player sees their own door as "door of number 7", not as theirs; the van isn't seen from the street.

**Piece 1c, done (17 December 2026).** Everyone wakes at home. The clock's day now starts at 5:00, the night's end (`dayStartMinute`, calendar.go): nobody wakes before it, and the earliest place opens at six. At the start everyone with a home is in it (`startAtHome`, town_ground.go): the townsfolk asleep until their own seeded waking time (`wakeTick`), with a night of unknown length so nobody starts groggy or exhausted; the player awake. From there the morning runs as every later one already did: waking, breakfast, the walk to work. In seed 42's village by 7:30 both workplace staff have walked in, the fishmonger is at the fishmonger's, and those whose places open later are still at home. Sleep schedules, dreams and waking in the night wait for step 8 (owner, 17 December 2026).
- **Old tests deleted (owner, 17 December 2026):** 271 tests that expected the old fixed start (people up and at work at 7:00, scenes at fixed ticks, the table's pair seated from the first minute) are deleted, in the simulation, the terminal and the view; git history keeps them. Test helpers step out of the home first (`goOutOfDoors`, and `outOfDoors` in the terminal's tests); the town-plan view test steps out too.
- **Write again first, in the clean-up's step 7:** 35 of the deleted tests covered features added in the last week, not the old start, and broke only because the day now starts at home at five: `TestWalkOutIsAChoiceSeenAndSaved`, `TestTheGuestsHiddenPleasure`, `TestFacesSeenWherePeopleMeet`, `TestGivenPeople`, `TestDrawnAttentionCycle`, `TestTheOtherTableIsNearby`, `TestNoOtherTableOutOfHearing`, `TestNamedPeopleTakeNoThe`, `TestLossGreetingMatchesMenu`, `TestHideAndSeek`, `TestPokerKeepsAReserveAndHidesCards`, `TestHopscotch`, `TestLoans`, `TestMapTags`, `TestMarbles`, `TestOthersShowTheirMoods`, `TestAnswerPlayerCheckIn`, `TestReadingIsSeenSavedAndSlow`, `TestAGameBothPlayedChecksOut`, `TestSkipping`, `TestTheTableEmptiesInTheAfternoon`, `TestAnyoneAtTheTableTalks`, `TestThePairGoOutAfterTheTable`, `TestTheCastPlayTheirHands`, `TestThePlayerStartsWhereTheSeedPutThem`, `TestTag`, `TestCrowdedMemoriesSitUnderTellThemAbout`, `TestTownMap`, `TestTrustEarnedByTimeAndHelp`, `TestWeatherAndLight`, `TestLetMyCharacterPlay`, `TestTownsfolkLendAHand`, `TestLongActionListsFold`, `TestLargeTownWalkHomeOnce`, `TestHourWaitsInAVillage`. **All 35 are back (19 December 2026),** in the clean-up's step 7: see [full-town clean-up](full-town-cleanup.md), "Step 7". `TestTheCastPlayTheirHands` is now `TestTheRegularsPlayTheirHands`.

**Piece 2, done (17 December 2026).** Stairs join two floors (`Stair`, stairs.go): a foot on the lower floor, a head on the upper, saved with the town and checked on loading (two open squares on different floors, no square the end of two stairs). Up and down are directions: going up from a foot or down from a head is a step like any other, through the same `stepFrom` that already crosses a side street's junction, so it takes a turn, whoever stands there can be met, and a walk somewhere (`routeStep`) finds its way up and down stairs, for the player and the townsfolk alike. "Go up" or "go down" is offered on a stair, with its own words ("You climb the stairs.", "You go down the stairs."), and elsewhere "There are no stairs here." The terminal takes up/u and down/d. `TestStairsJoinTwoFloors` checks climbing both ways, the refusal, a walk through the stair, and a save keeping and checking it. No town has stairs yet: piece 3 builds the upstairs on them.

**Piece 3, first half: houses with their bedroom upstairs (done, 17 December 2026).** A house, the player's on easy and every family's, has two floors joined by a stair (upstairs.go): downstairs the living room, the hall at the foot of the stairs and the pantry; upstairs the bedroom with the bed, the wardrobe and the bedside piece. The upstairs is saved with the home (`UpFloorID`, `UpCells`) and checked on loading against the house's plan, with its stair. Being upstairs is being at home. Everyone in a house wakes in the bedroom on the first morning; townsfolk come down once they're up, and climb back up at their bedtime; the player goes down the stairs to go out ("go out" from the bedroom takes the stairs first), and "sleep" walks them up to bed. `TestThePlayerWakesUpstairs` and `TestAFamilySleepsUpstairs` check it (a family of five in seed 2's village wakes upstairs, is down by noon, and is asleep upstairs at three in the morning). Flats are still one floor.
- **Layouts must let people move (owner, 17 December 2026: "we will need to have conditions so players can move; the layouts have to work").** Found while building it: with the stairs coming down on the far side of the living room's wall, a family of five stood all morning at the foot of the stairs and never ate, because approaching something goes by sight and the wall hid the pantry. Three things now guard against it:
  - **Every home is checked** when it's made and when a save loads (`validHomeLayout`, upstairs.go): from the door, every open square on every floor, the bed and larder included, can be walked to. A layout with a square nobody can reach is refused; `TestThePlayerWakesUpstairs` walls off the pantry and checks the refusal.
  - **People know their own home.** At home, a townsperson walks to their larder by the way they know, not by sight (`homeWalk`), so a wall or a floor between never strands them.
  - **The stairs come down by the front door**, in sight of the pantry.
  The same rule is to hold for every layout to come: flats above shops, street plans, the river and hills.

**Piece 3, second half: flats over shops (done, 17 December 2026).** The seed lets the rooms over some shops (flats.go): from none up to as many as there are shops and townsfolk living alone or as a couple, so seeds differ (seeds 1 to 12 gave none to four). A flat's street door stands right beside its shop's, the next plot on the same side; the door opens on a hall at the foot of the stairs, and the flat, where its people eat and sleep, is up them. A flat with no free plot beside its shop stays an ordinary flat. The town's opening look says it: "lives over the bookshop at 8 Teacup Lane".
- **One rule for both ways up.** A two-floor home's other floor is upstairs in a house and the hall below in a flat (`otherBelow`). Awake, people go to the floor they live on (down from the bedroom, up from the hall); at bedtime, to the floor they sleep on; going out, down to the street door, marked as on their way out so they aren't sent back up (`GoingOut`).
- **Checked on loading:** the shop is there, has no other flat over it, and the doors stand side by side; the layout check above covers the hall and the flat.
- **Across a home's floors, people know their way.** Found with the crime: in four of twelve towns it never happened, because a culprit let into a flat's hall couldn't approach the victim upstairs, and one in a flat couldn't reach the weapon left in its hall: approaching goes by sight. Now anyone in a home can approach someone or something on its other floor, heard or known, and walks there by the stairs (`onOtherFloorHere`); the weapon starts on the floor the culprit lives on (`livingSquare`). All twelve towns' crimes happen again.
- `TestFlatsOverShops`: a flat dweller wakes in the flat, goes down and out, comes home through the hall and up, is asleep in the flat at three in the morning, and a flat moved over a shop it isn't beside is refused.
- **Why the door takes a plot of its own (owner, 17 December 2026: "maybe we need a side walk or the streets bigger … do what you think is right").** The street is one walk wide with a door either side on every row, so a flat's door takes the next plot, and a street with flats is a row longer. Wider streets and pavements, where a flat's door could sit beside its shop's on the same plot, are for piece 4's street plans.

**Piece 4, street plans: in four parts (17 December 2026).** 4a, the street drawn from a plan instead of fixed columns, with towns unchanged; 4b, bent streets and crossroads; 4c, a square or green at the head of the street; 4d, wider streets with pavements.

**Piece 4a, done (17 December 2026): the street drawn from a plan** (street_plan.go). The main street is the head of the street, the open square where the table stands, and a walk leaving it in straight runs. A plot is a front door beside the walk and the walk square in front of it (`plot.front`); one rule decides where doors may go whatever the shape: off the walk, next to just one walk square and no other door's square. A walk square whose two sides both take a door is a station; corners and crossings get none. Stations are numbered along the walk, the walker's right odd and left even (a street running south keeps odd numbers on the west). The street grows at its far end, which always runs on south, so nothing laid moves. Everything that read the old columns now asks the plan: the doors, the food stand and the coop, the street's end, the graveyard's plot, side streets' junctions, the street phone and planter, the view's street label. **Towns are unchanged:** the saved villages and towns of seeds 1 to 6 are byte for byte the same as before; large towns differ only in that the street phone and planter no longer stand in the opening of a side street's junction (with the old rule put back for a check, all eighteen matched).

**Piece 4b, done (17 December 2026): bent streets and crossroads** (`StreetShape`, street_plan.go). The seed draws the main street's shape, saved with the town: straight; bent, running south from the head, then east for a stretch, then south again; or a crossroads, a cross street running out both ways a little south of the head before the street goes on south. How far before the bend or crossing (one to four squares) and how far each arm runs (three to six) are seeded picks within ranges, and a saved shape outside them is refused. A crossroads' west arm needs room, so the head of the street, and whoever and whatever stands on it, moves east by the arm's length when the town is laid (`shiftGround`). Side streets open only from plots on a stretch running south, whose doors face east or west (`junctionPlots`); a town needing more junctions than its shape offers lays a straight street instead. The street always shows its first square past a bend or crossing, so it's seen to go on even where nobody lives on it yet. Over eight seeds of villages and towns all three shapes came up, and every front door can be walked to from the head of the street (`TestStreetShapes`).
- **Found while testing it:** two townsfolk out looking for each other who met could each start a talk in the same minute, since notebooks are written once the minute is over. Now two people have one talk in a minute, and whoever spoke first has spoken for both (`spokeThisMinute`, outings.go).
- **The more outgoing speak first (owner, 17 December 2026: "let do the more outgoing one speaks first!"):** in each minute the townsfolk, and the street's cast, take their turns most outgoing first, so of two who go up to each other at once the more outgoing one opens; those as outgoing as each other go in an order the seed shuffles each minute (`turnOrder`, outings.go). Before, they went by their number, so the lower-numbered always spoke.
- **Tests changed for it:** those that measured the town's height as the head plus one row a station now ask the plan; the walk back up the street follows the route rather than going north; "far down the street" is the walk's far end; the content packs' stacking test sets aside the graveyard's own squares rather than a last row, since a street ending east gains no row for it.

**Piece 4c, done (17 December 2026): a square or a green** (street_plan.go). Two more shapes the seed can draw: the street meets a square (paved) or a green (grass) a little south of the head, and the walk goes round it, along its north side, down its east side and back along its south side, while the street runs on south down its west side. How far south it starts (one to four squares), how far the walk round it runs east (three to six) and south (three to five) are seeded picks within ranges. Homes and shops face it from outside, and none opens onto it. The walk round it is always drawn whole, even in a village with too few homes to line it. Someone standing on it is told "You are on the green." or "You are in the square." (catalog lines `scene-on-green`, `scene-in-square`).
- **Doors on one side of the walk:** a walk square with a door on only one side, such as round a square or on the outside of a bend, now takes it; doors still pair into stations, two by two in order along the walk, so a straight street is numbered as before, odd on the right and even on the left, and round a square the numbers run on in turn.
- `TestStreetShapes` now covers sixteen seeds of villages and towns, in which all five shapes came up; it also checks that no door opens onto the square, that the square is open ground, and the place line.

**Piece 4d, done (17 December 2026): wider streets with pavements** (`StreetShape.Width`, street_plan.go). The seed picks the main street's width from a list: a lane one walk wide, as before, or a roadway with a pavement either side, three squares across. Doors open off the pavements, and people walk anywhere on the street. Every shape takes either width; round a square, the walk is widened so the square's ground keeps its seeded size inside the pavements. A plot now remembers the walk square it stands along (`plot.along`) as well as the square in front of its door, which on a wide street is the pavement's; the graveyard is the plot along the street's end.
- **A door never makes a shortcut off the head of the street:** a door that touches the head is refused unless its front square touches it too. On a wide bent street a house door had stood between the head and a pavement, and the way back up the street went through it. The lane's first two doors, on the corner where the walk meets the head, are as before, and no door stands beside the head itself.
- **Flats:** a flat's street door still stands at the next door along from its shop's, on the same side. Sharing one plot would need wider house fronts than one square; that can come with the denser town layouts if wanted.
- `TestStreetShapes` checks that both widths come up over its sixteen seeds, alongside every shape.

**Piece 5, done (17 December 2026): a river crossed by a bridge** (`StreetShape.River`, `StreetShape.Wide`, street_plan.go). About half of towns, by the seed, have a river right across the town, crossing the street's last stretch two to five squares down it (below the square or green, where there is one), one or two squares wide. The street crosses it on a bridge as wide as the street, lane or pavements; the river and bridge are always drawn whole, with the street going on onto the far bank, even in a village too small to need it. Water is its own kind of square (`TownCell.Water`): nobody walks on it and no door opens onto it, but it is seen and heard across, and the map shows it as `~`. Someone on the bridge is told "You are on the bridge over the river."; someone on the street in sight of it, "You see the river to the south." (catalog lines `scene-on-bridge`, `scene-river-seen`, the bearing to the nearest water in sight). In the code it is `streetPlan.onBridge`, apart from the card game's `Bridge` names.
- `TestARiverCrossedByABridge`: over twelve village seeds some have a river and some don't; every river square is water but the bridge, which can be walked; the street goes on both sides of it; no door is in the river; the bridge and river-in-sight lines; and a river outside the ranges is refused.
- **Left for later:** a river's own seeded name, fish and the like (the hunting and fishing pack), and rivers on side streets in big towns.

**Piece 6, done (17 December 2026): hills, with steep lanes and steps** (`StreetShape.Hill`, `StreetShape.Rise`, street_plan.go). About half of towns, by the seed, have a hill on the street's last stretch, past the square and the river's far bank where there are those: one to four squares on, the street climbs one to three levels, one a row, and the top stays at the top's level. Every square in those rows stands at its level (`TownCell.Level`), homes and shops included. On a lane the climb is a steep lane; on a street with pavements the roadway is a steep lane and the pavements are steps (`TownCell.Steps`, shown `=` on the map). The hill is always drawn whole, onto its top.
- **Climbing tires anyone more:** a step up a level costs an extra stride of tiredness, for the player and townsfolk alike, like being hungry or exhausted does. Going down costs no more than flat ground.
- **Words, from the catalog:** "You climb the steps." / "You walk up the steep lane." and their downhill lines, in place of "One step south.", and "You are on the steps up the hill." / "You are on a steep lane up the hill." as where you are.
- `TestHillsWithSteepLanesAndSteps`: over sixteen village seeds some have a hill and some don't; the street never drops before the top; the climb's pavements are steps; going up is worded and tires more than going down; the place line; and a hill outside the ranges is refused.
- **Left for later:** seeing further from the top of a hill, hills on side streets in big towns, and homes stepped up from their street.

**Piece 7, done (17 December 2026): the done-when check.** `TestVariedLayoutsAreDone`: village seeds 1, 2 and 3 draw three different streets (a bent street, a crossroads and a green), compared square by square; and on seed 42 the player goes down the stairs and out of their house, steps away down the street, walks home with "go home" a step a turn, and climbs the stairs to their bedroom, all as moves in play. No test depends on the old start square (piece 1). **Roadmap step 2 is done.**
- **Built differently from the plan's first words:** the hill's steps are squares of the street (`TownCell.Steps`), not piece 2's stairs between floors, since the whole hill stays one floor that can be seen along; and a climb costs more tiredness rather than more minutes, since every step is one minute of town time.
- **Short tests:** every package's passed with piece 6, and the new test passes; the code is unchanged since (17 December 2026).

**Piece 1, done (17 December 2026).** The player starts on the square in front of their workplace's door, wherever the seed put it, on the main street or one off it (`startOnTheDoorstep`, town_ground.go). With it:
- **Walking practice counts every square in town**, not only the old corner's (`walkingCell`, endurance.go): each floor's squares wrap onto an eight by four grid of the 32 bits, so a walk round a block counts every square and pacing between two counts two. This closes the gap the clean-up recorded; it waited because it changed saves.
- **Tests no longer lean on the old start square.** They walk to the table (`walkToTable`, and `toTable` in the terminal's tests), pace an open line (`walkLine`, `paceLine`), stand beside the table (`tableSide`), walk home, or search seeds for a quiet table, as the case needs. Four seed picks changed with the start: the quiet-table tests search seeds, and the held scene notes use seed 2.
- **A gap, for piece 4:** the player's own home has no plot; it opens onto the square the player stood on when the town was made, which is still the old corner's (`homeOutside`, home.go). It should be a building on a plot like the townsfolk's homes. The table's pair also still sit at the head of the street; the plan's "quiet corner" comes with the street plans.

## Why nobody leaves (owner request, 14 December 2026)

A town or city is a whole world: nobody comes or goes. The owner's ideas were an island or a great wall with a gate; the seed picks one reason from a list, fitting the era and size, and the town's words, maps and talk follow it. Not designed in detail or built. The list so far:
- **An island**, with the sea all round and a boat that comes only on rare days, or never.
- **A walled city** with one great gate, shut, and a gatehouse (fits a city of districts).
- **A valley ringed by mountains**, the pass snowed in or long since fallen.
- **An oasis** in a wide desert.
- **A clearing in a deep forest** that nobody crosses.
- **A town on a lake or marsh**, on causeways and stilts.
- **A crater or canyon town**, with sheer sides and one stair.
- **The end of the line**: a railway that stopped running, the next town too far to walk.

In the base game the reason is gentle: a fact of life people are used to, talked about, sung about and sometimes wondered at, never a threat. Two packs at roadmap step 25 darken it (owner, 21 December 2026): monsters and horrors outside, whatever the reason, and the towns linked underground ([beyond the walls](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026)). The edge is a place: the shore, the wall, the pass, with its own seeded sky and words ([richer words](richer-words.md)). A pack can make it darker, or open the gate (travel between towns would be its own plan). Packs add to the list.
