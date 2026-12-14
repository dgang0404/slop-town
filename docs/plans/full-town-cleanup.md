# Clearing out the early test town

Owner request, 14 December 2026: "What else do we have that is arbitrary early development test stuff we need to get rid of? I keep seeing things like this. Can we find all the early development things and make a plan to stop doing that? We are building the full big town now."

Slop Town grew from one test bakery: a baker, a porter, a clerk and a guest, a kneading bench, a second table around the corner. Then it grew a village, a town, a large town and a city on top of it. Much of that first bakery is still in the code, along with switches for turning each early experiment on and off, and fixed numbers chosen to get the first tests going. This plan finds them all and clears them out, so the full town is the only town.

It finishes the **old-save clean-up** agreed in [AGENTS.md](../../AGENTS.md). Its first part was done on 11 December 2026 ([law and combat](law-and-combat.md#the-old-save-clean-up-first-part-the-code-11-december-2026)): saves from versions 73 to 268 no longer load, and 191 version checks became one, `sized()`. It left the practice games, because dropping them was the owner's decision. The owner has now decided: the full town is the only town.

## What's there (inventory, 14 December 2026)

1. **Switches for early experiments,** as command-line flags on `sloptown town`:
   - `-resident`, `-practice`, `-workroom`, `-generated` and `-second-table`: each turns on a stage of the first bakery.
   - `-minute-clock=false`: the old day of 24 turns.
   - `-town bakery`: the bakery alone, with no town.
   
   A town still refuses to start without `-second-table` and the minute clock, so every real game carries flags from the first test.
2. **The practice games, still made at old content versions:**
   - the plain fixture, version 1;
   - `-resident`, version 5;
   - the practice bakeries (`-practice`, `-generated`, `-workroom`), version 32;
   - `-second-table`, version 72.
   
   Keeping them alive takes about 514 `ContentVersion` checks in 63 files, and 614 `sized()` checks that tell a full town from a practice bakery. There are also the practice bakery's own paths (381 mentions of `Practice`), `LegacyRoom`, and the 24-turn day.
3. **The first bakery's fixed cast and furniture:**
   - `town/baker`, `town/porter`, `town/clerk` and `town/guest`;
   - the second table, the kneading and prep benches, and the workroom;
   - about 150 lines in 96 files.
   
   That's why the bakery keeps coming up as the player's workplace.
4. **Small-town rules with fixed cut-offs:**
   - helpers and hands only above 24 people (`townLargest`);
   - a smaller town takes the catalog's first ten kinds of place, always the same ten, not a seeded pick (`smallTownBusinesses`);
   - at most 3 or 8 helpers (`mostHelpers`, `mostBalancedHelpers`).
5. **Fixed numbers:** about 420 constants in the simulation. Some are structural (a grid's size, a validation limit), but many are tuning values chosen for the first tests that should be seeded ranges by the standing rule (ranges, not fixed values). Known examples:
   - seven-day seasons (`daysPerSeason`);
   - letters taking three hours (`mailDelay`);
   - every game starting at 7:00;
   - every shop of a kind keeping the same hours (`opens`, `closes` in the catalog).
6. **Words that assume the bakery:** "where everyone knows the baker's hours", "the bakery's ovens are the oldest thing on it", and the town's age told from the bakery's.
7. **Tests and printouts pinned to the first bakery:** most tests and printouts use seed 42 with `-second-table`, and check the baker, the porter, the clerk and the guest by name.

## How it goes

Each step keeps the full suite and the printouts passing, and records what it removed in this plan.

1. **Drop the practice games** (the rest of the old-save clean-up).
   - New games are made only as full towns.
   - `sized()` is always true, so its checks and the practice paths go, and so do the version checks below 73.
   - Saves of the practice games stop loading.
   - The plain fixture stays only as the storage smoke check the README and AGENTS.md name, not as a game.
   - The printouts are recorded again. From then on, version checks stay only where a change mustn't alter a save in progress.
2. **One way to start a game.** A new game is the full town: size, difficulty, mods, seed and season length are the choices. The experiment switches go: `-resident`, `-practice`, `-workroom`, `-generated`, `-second-table`, `-minute-clock` and `-town bakery`. The README, the smoke check and the printouts' commands are updated.
3. **The cast and furniture become ordinary** (this is [workplaces](workplaces-and-economy.md), step 3). The baker, porter, clerk and guest become townsfolk like any other, with seeded names and jobs. The player's workplace is any place in town. The bakery is one kind of place among the rest, with its tasks in the job tables.
4. **No fixed cut-offs.** Helpers, hands and shop counts scale smoothly with the town's size, from seeded ranges. A smaller town picks its places by seed from the setting, not the catalog's first ten.
5. **Fixed numbers swept.** Each of the ~420 constants is marked:
   - **structural:** it stays;
   - **a pack's to change:** it goes in the data;
   - **a seeded range:** it gets a least and a most.
   
   The sweep is done file by file, with a list kept in this plan.
6. **Words swept** for the bakery and the first cast: setting lines, openings and phrase text are read for anything that assumes one workplace, and made into slots ([richer words](richer-words.md)).
7. **Tests and printouts moved to the full town:** large towns and several seeds and settings, not one seed's bakery. The old printouts are retired once new ones cover what they showed.

## Results

### Step 1, first look: what the tests need (14 December 2026)

- **How many tests still build a practice game:** 110 places in 55 test files make the practice bakery, about 500 tests. The commonest setups are `{PreviousPracticeStaff, Practice}` (40) and `{Practice}` (20).
- **Tried in a scratch copy:** every one of those setups was switched to a village (the same flags, plus the minute clock and the second table), and the tests in those files were run.
  - 58 of 498 passed unchanged. The village runs them fine: 498 tests in 11 seconds.
  - 440 failed. 348 of them fail at their first action with "Invalid acting character": they act as `town/customer` or another of the practice bakery's people, who aren't in a village.
  - Most of the rest put people on particular bakery squares or check what the baker said at the second table.
- **What this means:** these tests check real rules (attention, overhearing, splitting a conversation, fear, trust), but they set the rules up through the first bakery's people and furniture. Switching the town under them doesn't work. Each one needs its scene built another way.
- **The way proposed:** the simulation gets what [AGENTS.md](../../AGENTS.md) already asks for, **people and places given from outside**:
  - a small public way to put given people (with their traits and stats) into given places (a room, a table, a street) in any town;
  - the same way a game embedding Slop Town would use it ([end goal](end-goal.md)).
  
  The tests then build their scenes with it, in an ordinary full town, by role and place instead of by `town/baker`. This replaces the practice bakery for tests and gives the embedding its first real use.
- **The order this gives step 1:**
  1. the given-people-and-places way, with its own tests;
  2. the tests moved onto it, file by file, a few files a commit, each keeping the suite green;
  3. then the practice games and their version checks go.

### Step 1, the design: people and places given from outside (14 December 2026)

- **`TownSetup.Given`:** a list of given places and people, added to any town after the seed has made it, so a town still comes from its seed and the given things sit in it.
  - **A given place:** an ID, a kind (a room, a shop floor, a yard), a size, its furniture by catalog kind (a table, a bench, a counter, a door), and where its door opens: onto a street the town has, or into another given place. A test's "bakery with a second table around the corner" becomes two given rooms joined by a doorway, made from data rather than from the old practice game.
  - **A given person:** an ID, a name, pronouns, a role, and optionally fixed traits, stats and mood. The rest are seeded as for anyone, so a given person is a whole person. They start at a given place and spot (by a table, behind the counter, at the door), and work there if a role says so.
- **Same rules:** given people are townsfolk to every rule; the town treats a given place as any other place, and saves and reloads both. Validation refuses a given person on a square that isn't free, or a door to a street that isn't there.
- **The embedding uses the same thing:** a game carrying Slop Town in it gives its own people and places this way ([end goal](end-goal.md)).
- **Tests move to it** by building the scene they need: the people they act as and the furniture they use. They find everyone else by role and place.

### Step 1, first part built: given people (14 December 2026)

- **What it does** (`given.go`):
  - `TownSetup.Given` asks for people by a key, with a name, pronouns, any of the traits (curious, careful, warm, nerves, outgoing) and where they start: the street, a kind of place in town, or home.
  - Each takes the place of one of the seed's grown-ups who doesn't work, the seed's pick, and keeps everything else the seed gave them: their home, family, stats, hobbies.
  - `GivenID(key)` finds them again. The keys are saved with the town.
  - Door names follow a given surname, and the resident check accepts given traits.
- **What it refuses:** a missing or repeated key, a name already in town, unknown pronouns or traits, a place the town hasn't got, and any given people in a practice game.
- **Test:** `TestGivenPeople` (seed 42, village) passed. It checks that given people are townsfolk; keep their seeded rest, home and no job; start where asked; the same seed gives the same people; they act; they save and reload; and every bad request is refused.

### What moving the tests will take (14 December 2026)

Looking at the old tests more closely:
- **Pinned to old versions:** 74 places in 40 test files set the town's content version back to an old number to test a rule as it was then.
- **Hand-made people:** 154 places put hand-made people (the customer, a neighbour, the zeal) straight into the town without the seed. In a full town these are refused as acting characters, which is most of the 348 "Invalid acting character" failures.
- **Bakery positions:** many tests also place people by the bakery's squares (the door's row, the second table).
- **The rule:** each test is rewritten to check today's rule, not an old version's:
  - its people come from `Given`;
  - its places are the town's own places, found by kind;
  - a test of a rule that's been replaced is dropped, and the rule's current test covers it.
- **The work:** `group_test.go` alone has about 16,000 lines and most of the cases. That's many commits.
- **Still to build before moving them:** given places, for the scenes that need two tables around a corner, plus placing a given person at a spot (by a table, seated).

## Stopping it happening again

- **No new switches for experiments.** A new feature is part of the game, gated by a content version only while it's being built, and the gate goes once it's done.
- **No fixed tuning numbers.** A new number is a seeded range, or data a pack can change. A fixed constant needs a reason in its comment: structural, or a limit for validation.
- **No new code that names the first cast.** People are found by role and place, never by `town/baker`.
- **A check in the tests:** a test that fails if new code names `town/baker`, `town/porter`, `town/clerk` or `town/guest` outside the old tests being retired, or adds an experiment flag.

## Order

The owner, 14 December 2026: "do the clean-up first." It comes straight after the current workplaces step 2, before workplaces step 3, because step 3 is much smaller once the old paths are gone.
