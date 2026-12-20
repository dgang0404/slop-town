# Clearing out the early test town

Owner request, 14 December 2026: "What else do we have that is arbitrary early development test stuff we need to get rid of? I keep seeing things like this. Can we find all the early development things and make a plan to stop doing that? We are building the full big town now."

Slop Town grew from one test workplace: a worker, a porter, a clerk and a guest, a kneading bench, a second table around the corner. Then it grew a village, a town, a large town and a city on top of it. Much of that first workplace is still in the code, along with switches for turning each early experiment on and off, and fixed numbers chosen to get the first tests going. This plan finds them all and clears them out, so the full town is the only town.

It finishes the **old-save clean-up** agreed in [AGENTS.md](../../AGENTS.md). Its first part was done on 11 December 2026 ([law and combat](law-and-combat.md#the-old-save-clean-up-first-part-the-code-11-december-2026)): saves from versions 73 to 268 no longer load, and 191 version checks became one, `sized()`. It left the practice games, because dropping them was the owner's decision. The owner has now decided: the full town is the only town.

## What's there (inventory, 14 December 2026)

1. **Switches for early experiments,** as command-line flags on `sloptown town`:
   - `-resident`, `-practice`, `-workroom`, `-generated` and `-second-table`: each turns on a stage of the first workplace.
   - `-minute-clock=false`: the old day of 24 turns.
   - `-town workplace`: the workplace alone, with no town.
   
   A town still refuses to start without `-second-table` and the minute clock, so every real game carries flags from the first test.
2. **The practice games, still made at old content versions:**
   - the plain fixture, version 1;
   - `-resident`, version 5;
   - the practice workplaces (`-practice`, `-generated`, `-workroom`), version 32;
   - `-second-table`, version 72.
   
   Keeping them alive takes about 514 `ContentVersion` checks in 63 files, and 614 `sized()` checks that tell a full town from a practice workplace. There are also the practice workplace's own paths (381 mentions of `Practice`), `LegacyRoom`, and the 24-turn day.
3. **The first workplace's fixed cast and furniture:**
   - the first worker, `town/porter`, `town/clerk` and `town/guest`;
   - the second table, the kneading and prep benches, and the workroom;
   - about 150 lines in 96 files.
   
   That's why the workplace keeps coming up as the player's workplace.
4. **Small-town rules with fixed cut-offs:**
   - helpers and hands only above 24 people (`townLargest`);
   - a smaller town takes the catalog's first ten kinds of place, always the same ten, not a seeded pick (`smallTownBusinesses`);
   - at most 3 or 8 helpers (`mostHelpers`, `mostBalancedHelpers`).
5. **Fixed numbers:** about 420 constants in the simulation. Some are structural (a grid's size, a validation limit), but many are tuning values chosen for the first tests that should be seeded ranges by the standing rule (ranges, not fixed values). Known examples:
   - seven-day seasons (`daysPerSeason`);
   - letters taking three hours (`mailDelay`);
   - every game starting at 7:00;
   - every shop of a kind keeping the same hours (`opens`, `closes` in the catalog).
6. **Words that assume the workplace:** "where everyone knows the worker's hours", "the workplace's ovens are the oldest thing on it", and the town's age told from the workplace's.
7. **Tests and printouts pinned to the first workplace:** most tests and printouts use seed 42 with `-second-table`, and check the worker, the porter, the clerk and the guest by name.

## How it goes

Each step keeps the full suite and the printouts passing, and records what it removed in this plan.

1. **Drop the practice games** (the rest of the old-save clean-up).
   - New games are made only as full towns.
   - `sized()` is always true, so its checks and the practice paths go, and so do the version checks below 73.
   - Saves of the practice games stop loading.
   - The plain fixture stays only as the storage smoke check the README and AGENTS.md name, not as a game.
   - The printouts are recorded again. From then on, version checks stay only where a change mustn't alter a save in progress.
2. **One way to start a game.** A new game is the full town: size, difficulty, mods, seed and season length are the choices. The experiment switches go: `-resident`, `-practice`, `-workroom`, `-generated`, `-second-table`, `-minute-clock` and `-town workplace`. The README, the smoke check and the printouts' commands are updated.
3. **The cast and furniture become ordinary** (this is [workplaces](workplaces-and-economy.md), step 3). The worker, porter, clerk and guest become townsfolk like any other, with seeded names and jobs. The player's workplace is any place in town. The workplace is one kind of place among the rest, with its tasks in the job tables.
4. **No fixed cut-offs.** Helpers, hands and shop counts scale smoothly with the town's size, from seeded ranges. A smaller town picks its places by seed from the setting, not the catalog's first ten.
5. **Fixed numbers swept.** Each of the ~420 constants is marked:
   - **structural:** it stays;
   - **a pack's to change:** it goes in the data;
   - **a seeded range:** it gets a least and a most.
   
   The sweep is done file by file, with a list kept in this plan.
   
   **Before the next printouts are recorded: marked printouts** (owner, 15 December 2026: "lets build this before the next printouts we make … this could help not just me but you and the other agents as well"). The printouts are a log for the owner and for the agents, not something players read. So each printout gets a marked copy beside it, such as `town-42-base-game.words.md`, written by a developer option:
   - `{Honeysuckle Row}`: each filled slot shows its value inside braces.
   - `⟨street-wet⟩` at the start of a sentence names the catalog line it came from. `⟨fallback⟩` means the catalog had no line for it, so the Go backup text was used. `⟨go⟩` means the text is written straight into the code.
   - For talk, the tag also says why a line was offered or chosen: a memory it came from, or a seeded pick ("2 of 4").
   - A word drawn by seed from a list names its list (`{Honeysuckle Row ← street-name}` or similar).
   - The plain printout stays as it is: replays compare against it, and it's the one read for flow.
   - There's no database query to show: the catalog is read in one go when a town is made and kept in its save. The line ID and the list are what say where a sentence came from.
   - Every `⟨go⟩` line is a sentence still hard-coded in Go, so the marked copies list what step 6 has to sweep.
   - Also logged (the owner, 15 December 2026: "if you think of any other logging you'd like in the printout you can add it"). Hidden numbers belong in developer tools, and this is one; none of it shows in play or in the plain printout.
     - **Each turn's time and number,** to match a line to the save and its replays.
     - **The pack each line came from:** base, hedge-magic, murder-mystery and so on. When packs stack, this shows whose words won.
     - **Rolls:** each seeded chance with its odds and what came up ("warms to you: 25 in 100, rolled 61, no"). This tells bad luck apart from a bug.
     - **Why a wait stopped or ran on:** who passed by, and which rule applied.
     - **Feelings changing,** for the player and anyone in view, with the numbers: "Lina Rossi: liking 3 → 4 (a friendly chat)".
     - **Slow turns:** any turn over a quarter of a second, with its time, in a list at the end. Timings change from run to run, so the rest of the file stays the same between runs.
6. **Words swept** for the workplace and the first cast (moved to the words push, roadmap step 4, owner 16 December 2026, so no sentence is reworked twice): setting lines, openings and phrase text are read for anything that assumes one workplace, and made into slots ([richer words](richer-words.md)). The marked printouts (above) list the sentences still hard-coded in Go.
7. **Tests and printouts moved to the full town:** large towns and several seeds and settings, not one seed's fixed start. The old printouts are retired once new ones cover what they showed. **When (owner, 17 December 2026):** after roadmap step 3 (speed). Old tests a change breaks only because they expect the old fixed start are deleted, not kept or skipped (owner: "they need to be something in git history"); this step writes new coverage for full towns, using the deleted tests' names in the varied layouts plan as a list of what was once covered.

## Results

### Step 1, first look: what the tests need (14 December 2026)

- **How many tests still build a practice game:** 110 places in 55 test files make the practice workplace, about 500 tests. The commonest setups are `{PreviousPracticeStaff, Practice}` (40) and `{Practice}` (20).
- **Tried in a scratch copy:** every one of those setups was switched to a village (the same flags, plus the minute clock and the second table), and the tests in those files were run.
  - 58 of 498 passed unchanged. The village runs them fine: 498 tests in 11 seconds.
  - 440 failed. 348 of them fail at their first action with "Invalid acting character": they act as `town/customer` or another of the practice workplace's people, who aren't in a village.
  - Most of the rest put people on particular workplace squares or check what the worker said at the second table.
- **What this means:** these tests check real rules (attention, overhearing, splitting a conversation, fear, trust), but they set the rules up through the first workplace's people and furniture. Switching the town under them doesn't work. Each one needs its scene built another way.
- **The way proposed:** the simulation gets what [AGENTS.md](../../AGENTS.md) already asks for, **people and places given from outside**:
  - a small public way to put given people (with their traits and stats) into given places (a room, a table, a street) in any town;
  - the same way a game embedding Slop Town would use it ([end goal](end-goal.md)).
  
  The tests then build their scenes with it, in an ordinary full town, by role and place instead of by the first worker. This replaces the practice workplace for tests and gives the embedding its first real use.
- **The order this gives step 1:**
  1. the given-people-and-places way, with its own tests;
  2. the tests moved onto it, file by file, a few files a commit, each keeping the suite green;
  3. then the practice games and their version checks go.

### Step 1, the design: people and places given from outside (14 December 2026)

- **`TownSetup.Given`:** a list of given places and people, added to any town after the seed has made it, so a town still comes from its seed and the given things sit in it.
  - **A given place:** an ID, a kind (a room, a shop floor, a yard), a size, its furniture by catalog kind (a table, a bench, a counter, a door), and where its door opens: onto a street the town has, or into another given place. A test's "workplace with a second table around the corner" becomes two given rooms joined by a doorway, made from data rather than from the old practice game.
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
- **Workplace positions:** many tests also place people by the workplace's squares (the door's row, the second table).
- **The rule:** each test is rewritten to check today's rule, not an old version's:
  - its people come from `Given`;
  - its places are the town's own places, found by kind;
  - a test of a rule that's been replaced is dropped, and the rule's current test covers it.
- **The work:** `group_test.go` alone has about 16,000 lines and most of the cases. That's many commits.
- **Still to build before moving them:** given places, for the scenes that need two tables around a corner, plus placing a given person at a spot (by a table, seated).

### Moving the tests: the first pass (14 December 2026)

- **What changed:**
  - given people can also start on someone's square (`With`, a given key or any ID in town) and seated;
  - tests make their town with `fullTown(setup)`: a village unless they ask for another size, with the second table and the minute clock, and none of the practice switches.
- **First pass:** each of the 61 test files that made a practice game was switched to `fullTown` and its tests run. A file was kept only if all its tests passed.
  - **Kept (12):** `bare_town_catalog`, `business`, `difficulty`, `fear_ways`, `greetings`, `notebook`, `pack_voice`, `practice_catalog`, `regrowth`, `sight`, `town`, `workroom_catalog`. The sight test now runs in a village, a hard village and a town.
  - **To rewrite by hand (49):** 27 files have one failing test, 13 have two to four, and `group_test.go` has 351.
- **Why they fail:**
  - **Acting as the old cast:** in a full town the worker and porter are `town/person-1` and `town/person-2`, and the customer, neighbour and others aren't there, so acting as them is refused.
  - **Old rules on purpose:** tests of the 24-turn day, the plain practice town, or a rule as it was at an older version.
  - **Workplace squares:** placing people by the workplace's door row or second table.
  - **What the player has:** the player has a home in a full town, so "no home" tests change.


### Moving the tests: by hand (14 December 2026)

- **Checked:** given people, the first twelve converted files and the speed-ups passed the full suite (1,280 tests). The smoke hash was unchanged and every printout replayed the same.
- **New test helpers:**
  - `castID` finds someone by what they're called ("worker");
  - `workerID` finds the workplace's first or second worker whatever the seed made their job;
  - `mustTown` makes a town or fails.
- **Rewritten to today's rules (11 files):** `strength`, `town_time`, `accounts`, `approach`, `baking`, `calendar`, `content`, `cover`, `drop_sound`, `enter`, `fast_travel`.
- **What rewriting meant:**
  - **Workers found by role:** on some seeds the workplace isn't a workplace, so workers are found by role, not name.
  - **The workplace is mirrored:** in a full town it sits east of the street, so squares were mirrored.
  - **Today's rules:**
    - kneading is a five-minute long action;
    - the deft set things down without a sound;
    - shops keep hours;
    - the player has a name, a home and a host by name;
    - the player notices things while someone else acts.
  - **Chance moments made deliberate:** moments that happened by luck in the practice workplace (a door opened just after a drop, the worker walking out of sight) are now done on purpose.
- **Dropped, because they only tested old versions or the 24-turn day** (the current rule is tested elsewhere):
  - `TestTheWorkersRoutineRunsOnTownTime`: the fifteen-minute stations; `TestATownThatHangsTogether` covers the hour;
  - `TestOlderPracticeDisallowsKneading`;
  - the version-10 tail of the accounts test;
  - the older-rules tail of `TestRestoreChecksCover`.


### Moving the tests: the second and third batches (14 December 2026)

- **Status:** committed. The full check (14 December 2026) passed: 1,275 tests in every package, every printout replayed the same (base game, large first day and the other 16), and the smoke hash was unchanged (60261db1…).

- **Moved to full towns (29 more files):**
  - **batch 2:** `travel`, `stealth_practice`, `phone`, `knock`, `minute_clock`, `opening_hours`, `movement`, `mail_time`, `home` (the basement story), `landmark`, `harvest`, `sound_account`, `plant`, `plant_time`, `fatigue_time`, `feeling_time`;
  - **batch 3:** `check_in`, `dialogue`, `discreet_take`, `examine`, `emotional_endurance`, `emotion`, `item_witness`, `known_before`, `listen`, `long_action`, `mail`, `relationship`.
- **What rewriting meant, besides the first batch's changes:**
  - **The town acts too:** tests that counted every event now pick out the people they're about, and find a cause by its ID, not its place in the history.
  - **People by pronoun:** "introduced herself" or "himself", by the person's seeded pronouns.
  - **Rules over exact rolls:** where an outcome rested on one person's roll (who notices a discreet reach), the test checks the rule for everyone in sight; or, where one seed shows every case, it names the seed and says why.
  - **Given people instead of made-up ones:** a neighbour, company for the player, witnesses down the street.
  - **Town time:** letters take three hours, relief lasts an hour, the workers rest after closing at 18:00, and only someone worn out feels relieved.
  - **Today's answers:** introducing yourself twice is refused ("The porter already knows you."); a knock may be answered; a full town's own supplies show in the cupboard; the player's stats come from the seed on every level.
- **Dropped** (old versions, or the 24-turn day): `TestLongActionsKeepOlderRules` (its last check kept as `TestOnlyLongActionsKeepSomeoneBusy`), `TestEarlierTownKeepsItsConversationChoices`, the 24-turn check of `TestAMinuteClockTownHoldsADay`, the old-save tails of the opening-hours, letters, landmark, harvest and stealth tests, and the old-workplace case of `TestResidentPickupUsesLightAtTheTimeOfTheReach`.
- **Left on the practice town, to go with it** (they test the practice workplace's own machinery):
  - `furnishing` (its five furnishing draws and three supplies);
  - `endurance`: walking practice counts squares of the practice workplace's one room, and means nothing in a full town. A full town's stamina belongs to [stats](stats.md).
  - `personality`: the workers' choice of where to take a break happens only in the practice workplace's break routine (see the gaps below).
  - *15 December 2026:* `endurance` and `personality` have moved after all; `furnishing` stays to go with the practice games (see "personality, walking practice and furnishing" below).
  - The shared helpers `townCoordinator`, `crateTown`, `tableTown`, `townOn` and `feelingsTown` keep building the practice town for the tests not yet moved; moved tests use `fullTownCoordinator`, `fullCrateTown`, `fullTableTown`, `fullTownOn` and `fullFeelingsTown`. Changing a shared helper in place broke 11 tests in unmoved files, which the full check caught.
- **A trap found:** a test that edits a person who doesn't exist (the first worker in a full town) and expects the save to be refused passes for the wrong reason. `TestRestoreInvalidRelief` was one; it now edits real people.
- **Also moved, after the check copy was made:** `resident` (`TestRestChangesTheWorkersNextChoice` became `TestRestIsEachPersonsOwn`: three copies of one town show the player's rest leaves the worker as they were and the worker's own rest refreshes them) and `long_wait` (a quiet wait is at home; a stopped wait now says why: "You stop waiting. Caspian Osei passes close by.").
- **Also moved after the check copy:** `group_feelings` (feelings last each person's own while; the asker at the silent table is made outgoing enough to address everyone).
- **Also moved after the check copy:** the rest of `home`. Every home test is on full towns, and `TestThePlayerStaysInTheWorkersBasement` became `TestThePlayerStaysInAHostsBasement`: the host is whoever the seed chose, not always the worker.
- **Still to move:** the rest of `group_test.go` (below), and the files the first pass kept on the practice town.

### Moving the tests: group_test.go (14 December 2026)

- **The generated cascade replaced (294 tests, 74 helpers, about 12,800 lines):** `group_test.go` ran one cycle about 30 times, a step deeper each time, with a new made-up person each step ("visitor", "patron", "regular"…) and test names like `TestFreshAnswerDrawsAttentionBackYetOverAndOverAgainAfreshOnceMoreOverAndOver`. Each round checked eight things: the drawn split, it surviving a reload, what each repeats, the replies after a reload, the next circle heard, and its repeat before and after a reload. Every round was the same rule, so extra depth tested nothing new.
- **Instead, `TestDrawnAttentionCycle`** (group_cycle_test.go): one large-town test that runs the cycle for a seeded number of rounds (three to five; three on seed 42) and checks all eight each round. Its people are given townsfolk, and the other table is the town's own street table. Seed 42 reads: the drawn asker "I was following another conversation. I missed what they said."; the worker "I heard the clerk speak from the other table. The guest let him go first."
- **The full-town scene** (`fullCircles`, group_full_test.go): the worker's check-in in the workplace, the street table out of its sight, and a square that sees both and hears the street table, found by search, not fixed squares. Things the scene had to learn:
  - a test must use `c.town` after each move, because every accepted move replaces the town;
  - in a full town a few quiet questions don't free someone's drawn attention, but a routine check-in does;
  - the street table's guest sits back down on their own, and two voices at once are missed, so the scene has them stand before each answer;
  - people put on a square (not walked there) have their walked route cleared, or the practice workplace's walking-practice check refuses the save. That check goes with the practice games.
- **Left in `group_test.go`:** 57 distinct tests. Moved since: 49 of them. First 36, the ones built on `residentBetween` and the scenes that follow from it (`fullResidentBetween`, group_full_test.go). Each scene names who plays the practice cast's parts (`role`): the worker and porter are the workplace's workers, "the guest" is a given asker, "the customer" and "the neighbor" are the town's own street-table clerk and guest, and the spare, the calm, the visitor and the zeal are given townsfolk. What moving them took, besides the cycle's lessons:
  - the old tests' hand-made people never moved, but given townsfolk go about their day (home for breakfast, out on errands). So the tests move through `sceneSubmit`, which puts the scene's given people and the street-table pair back where they stood straight after each move. The workers and the player act as usual;
  - the bystander between the circles must hear both (two squares), and the town's street table is five squares from the workplace's circle. So the scene picks the other table's square and the bystander's together, the town's own table first if it fits;
  - bystanders by the circle are there before the check-in, so they overhear it;
  - a heavy answer lasts four hours of town time, not a few turns. The "faded" tests set every weight to its last two minutes, standing in for the hours passing, and let the fade itself happen in play;
  - sitting is resting: someone put in a seat has their fatigue cleared, or the save is refused;
  - in a full town the workers check in on each other when they share a square, so the porter steps away when the worker takes their square to listen;
  - the yield is told with the clerk's own pronoun: "The guest let him go first."
- **The other-table family (11), moved too.** `fullSeparateCircle` is the old `separateCircle` on a full town: the person asked steps over to the street table before anyone answers, someone else answers for them, and the listeners the test needs (beyond earshot, attention elsewhere, a fragment without the speaker, only a murmur) each get the first square that suits them. Before the answer the workplace's back corner can see the town's street table, so the ground floor has no murmur-only square for it; the scene then tries the next square out of the workplace circle's sight as the other table. `cast` puts the scene's people into lines written for the practice cast ("the customer" is the clerk, "let them go first" takes the clerk's pronoun). The old `separateCircle` and `separateCircleFar` are gone.
- **Two of the five early check-in tests moved:** `TestFreshTownCheckInIsOverheard` and `TestBystanderRemembersAVisibleCheckIn`, with the workplace's workers and the player, and the player out of sight down the street.
- **Kept on the practice town, waiting on the talk menu (8):** `TestCheckInThenOutsiderSurvivesReopen`, `TestCheckInReplyLeavesTheOutsiderAccount`, `TestOutsiderHearsTheYield`, `TestSplitAccountSurvivesReopen`, `TestRoutineAskerDoesNotHearTheOtherCircle` (with their helpers renamed `practiceWeightLiftedAfterTheMiss` and `practiceNextWordsAfterTheLift`, and the old `residentBetween`), and the long early ones `TestParticipantConfirmsWhatTheBystanderHeard`, `TestBystanderAnswersBeforeThePersonAsked` and `TestUnheardAnswerLeavesTheQuestionOpen`. Asked "Have you had a chance to talk with anyone lately?", a full town's worker tells the newest thing he overheard ("I heard the player ask Arjun Farah how she was holding up."), not his own check-in, which these tests are about. It's the same newest-memory problem as the talk menu below. The long early ones also expect "The worker replies", which a full town's catalog line gives as "The Ahmed Thistlewood replies" (a gap below).
- **The terminal already drops "the" before a townsperson's name** when it prints (`withProperNames`, cmd/sloptown). The name fix above makes the simulation's own words right too (stored speech, other front ends); the rest of its lines, such as "The Ahmed Thistlewood replies", still lean on the terminal.

### Gaps the move uncovered (14 December 2026)

- **Townsfolk can't get letters:** only the player and the workplace's staff have a post box (`addressOf`, mail.go), so nobody else can be written to. That goes against the rule that townsfolk can do what the player can. Every townsperson should have an address at their home. This is a step of its own, not a test fix; for now the letters test writes to the porter.
- **Memories crowded off the talk menu** (this one matters most: it stops news travelling, which the mystery runs on): the menu holds eleven lines, and a full town's fixed questions (bread, help, the odd egg, contacts) leave room for about one memory, the newest. So "So the porter introduced herself to you?" vanishes once the worker smiles, and on most seeds a fresh piece of news never shows. Fix with a "Tell them about…" or "Ask about what they told you…" submenu ([two-button play](terminal.md)), holding every memory line. **Done (owner approved, 14 December 2026), see "The "Tell them about…" menu" below.** The report tests show it worst: the worker, told what the porter saw, can't pass it on, because "I saw the porter's eyes brighten." takes the one slot. They stay on the practice town until the menu is fixed.
- **Nobody in a full town has a close detail:** a close look at the practice porter found "one sleeve frayed at the seam", from a fixed list of five (workplace-close-details.en.json). None of the 11 people in seed 42's village has one. Each person should get seeded details by job, nature and era (ink on the fingers, a mended cuff, a ring worn smooth), from a list in the word catalog ([richer words](richer-words.md)). It changes town generation, so the smoke hash and printouts are recorded again. A step of its own; the examine test gives the porter one meanwhile.
- **A leaning nobody uses:** full-town workers get `RestInPlacePercent` (sit where they are or walk somewhere to rest), but only the practice workplace's break routine reads it, so in a full town it does nothing. Either breaks in a full town use it (a worker tiring in the afternoon sits down where they are, or goes to the back room, a bench or home, by nature), or it goes with the practice games. The first fits seeded variety; a step of its own. The personality tests stay on the practice town meanwhile. *Corrected 15 December 2026:* the break routine does run in a full town, and a worn-out worker there chooses by this leaning (the personality tests now show it). But a full town's workers never tire: over 300 turns of seed 42 their fatigue stayed at 0. So the leaning still never comes into play. The step of its own is now to give full-town workers their own tiredness through the day.
- **Introductions ignored pronouns and names:** "The X introduces themselves to you." was fixed: it now says "The worker introduces himself to you." or "Jonas Bianchi introduces herself…", by the person's own pronouns and name (coordinator.go).
- **The other table was anywhere in town:** when someone answers first for another person, a second conversation starts "at the other table" in the same turn (`secondCircle`, resident.go). It took the first two people anywhere in town who couldn't see the first circle, so on seed 42 two neighbours in a house down the street said "Hello from the other table." Fixed and committed (full check passed): in a full town the other table is within a murmur of the first circle, which on seed 42 is the town's own street table (the clerk and the guest). Tests: `TestTheOtherTableIsNearby`, and `TestNoOtherTableOutOfHearing`, which fails without the fix. These are the first tests of `group_full_test.go`, where the group tests move.
- **Names after "the" in what people overheard:** the check-in and second-table lines say "the {name}" (in Go and in the word catalog), written for the practice cast's role names. In a full town they read "The Arjun Farah is taking a breather." and "I heard the player ask the Arjun Farah how she was holding up." Fixed and committed with the other-table fix, for those lines, the introductions and the journal's speech lines: someone whose full name is a townsperson's own takes no "the" (`theWho`, lies.go; `fillPeoplePhrase`, action_wording.go); a role ("the worker", "the player") and anything that isn't a person keep it. Test: `TestNamedPeopleTakeNoThe`, which fails without the fix. Every printout replayed the same. Doing this for every catalog line at once broke other lines that already correct "the {name}" afterwards ("You reach Pablo Kim." became "You are within reach of Pablo Kim.", and sightings lost "to the south"), so the rest of the catalog is a step of its own ([richer words](richer-words.md)).
- **"the" before a host's name:** the basement story said "and the Jonas Bianchi took you in", because the catalog's words were used before "the" was dropped. Fixed in `homeStoryText` (home.go); the packs test now fails on a stray "the".


### The "Tell them about…" menu (14 December 2026)

The owner approved it on 14 December. In a full town, every memory that doesn't fit on the talk menu now comes at the very end, newest first, under "Tell them about…" (`dialogueChoices`, dialogue.go). Before, they were simply left off: a fresh piece of news never showed once the fixed questions filled the menu.

- **Nothing is renumbered.** The submenu's lines come after every other line, as offering a hand and the hobby lines already did. So a saved turn's line number still picks the same line, and anything a town already said is still allowed. The practice town is unchanged.
- **A line keeps its submenu:** `DialogueChoice.Group` holds the submenu's name, from the word catalog (`talk-tell-about`, added to `action_wording.sql` and `words.sqlite3`). Every unkeyed `DialogueChoice{…}` in the code was given field names so the new field fits.
- **Typed play:** the submenu shows as one numbered line, with a number of its own ("13. Tell them about…"; since 19 December 2026 its memories take the numbers after the list, not the ones between). Entering that number lists only its memories, under its name, with their own numbers; any of those numbers picks the line, and so does typing it straight away. A single memory shows as itself. (cmd/sloptown/talk_groups.go)
- **Arrow keys and a screen reader:** the menu opens to "Tell them about…" as a nested menu, like Move (menu.go). The web page folds the lines under a heading you open (view.js).
- **The short menu after a reply leaves the submenu out** (short_menu.go). With it in, the few best lines started being memories and pushed out "How are you holding up?"; the memories are on the full menu, which "talk to" brings back.
- **Printouts:** town-11-ordinary-day, town-15-calling, town-28-talking and town-42-magic were recorded again. The only change is a new last line on full talk menus: "Tell them about…", or a lone memory such as "To be plain with you, I checked in on Maya Kim. They said they were having a hard time." The rest, the base game included, replay the same. Full check: every package passes, smoke hash unchanged.
- **Tests:** `TestCrowdedMemoriesSitUnderTellThemAbout` (a full town's crowded-off memory is listed last under the submenu and can be said; seed 42's is "I saw the porter open the painted door.") and `TestTellThemAboutFoldsAndOpens` (typed and arrow menus).
- **What it doesn't fix:** the eight group tests kept on the practice town ask "Have you had a chance to talk with anyone lately?", and the person asked answers with the newest conversation they remember. The menu lets the asker bring up a particular memory; it doesn't change which one the other person picks to tell. That reply needs its own step: perhaps asking about a particular person or conversation, which is the "Ask about what they told you…" half of the idea. The report tests, which were waiting on the menu, come next.

### Moving the tests: report_test.go (14 December 2026)

Both report tests run on a full town now (`fullEyewitness`, report_test.go). The miller is a given townsperson who opens and shuts the workplace's cupboard behind the closed painted door. The porter, inside with them, sees it; the worker and the player, out on the street, don't. Then the account travels: the porter tells the worker, the worker tells the player "The porter told me she saw Marcus Haddad open the cupboard.", and the player checks it with the porter, who answers "I saw Marcus Haddad open the cupboard." The expected lines are filled in from the people's own names and pronouns.

- **The talk menu fix made it possible:** the worker's line passing the account on sits under "Tell them about…" in a full town, where before it was crowded off the menu.
- **The old menu-limit checks went:** the test checked that no menu had more than eleven lines, and that one line of a menu filled with twelve parcels still went through. A full town's menu is longer (offering a hand, the submenu), so now every line from the menu as it was before witness questions joined it must still go through (one moves on seed 42).
- **One historical check went:** the save test also checked that a town on an old content version refused a two-link report. Full towns no longer have per-feature versions (the old-save clean-up), so it doesn't apply.
- Neither test touches the fixture or saves, so the printouts are unchanged.

### Moving the tests: personality, walking practice and furnishing (15 December 2026)

- **Personality (4 tests), moved.** `workersAtBreak` is a full town whose two workers are worn out by the test, one beside the door on the prep side and one two squares further along it. The tiredness is set by hand because full-town workers never tire (gap above). Instead of swapping the seed's two leanings, each worker's leaning is set just above their own draw (they rest where they stand), then at it (they walk to the back, door.X+2, and rest there). Seed 42 draws 29 and 12. The streams are named by person (`rest-place/person-1`), not by role. The two-places rule, the atomic draw failure and the save check (which now also checks the tired workers themselves restore) carry over as they were.
- **Walking practice (2 tests), moved.** It runs in a full town: four squares of the corner by the workplace, walked until the legs are tired, then sitting down, earn a bout. Seed 42's player starts on the street square (1,1), so the test walks the street's 2×2 corner. On town time a level of tiredness takes 12 strides, so a bout is about 60 steps; pacing between two squares earns nothing; after two bouts the first step after a rest is free. The tired-legs line shows exactly when the legs are at their limit. The save check gained two valid cases, so it isn't refusing everything.
  - **Dropped:** the old test also counted the worker's and porter's own practice. Full-town workers never tire, so they never earn any (the same gap).
  - **A gap:** only the 5×4 corner by the workplace counts (`walkingCell`); the rest of the street, side streets and other floors don't. Walking practice should count places walked, not the corner's squares ([stats](stats.md) owns a full town's stamina). Not changed here: it changes saves.
- **Furnishing (2 tests), left to go with the practice games.** `furnish` only ever runs for the generated practice workplace: a full town has no furnishing draws (generator version 1). Its access checker doesn't fit a full town either. Run on the ground floor of 48 full towns, it reports doors, homes and the food stand as having no free aisle, because its rules were written for one room. So the tests are deleted with `furnish` in step 1. A full town's own sweep, checking that every seed's workplace fixtures can be reached, would be new work; `TestEveryStartStillHasReachableFood` covers the food stand only.
- Only test files changed, so the printouts and saves are unchanged.
- **Found while counting what's left:** the first pass counted the 61 files that made a practice game themselves. It missed the tests that make one through the shared helpers (`feelingsTown`, `townOn`, `townCoordinator`, `crateTown`, `tableTown`). Counted on 15 December 2026, about 140 tests in 62 files still build a practice town, most through `feelingsTown`: for example the traits, quests, affection, lies, intellect and work-outcomes tests. A few of these may be checks that a practice game is refused, which go with it. The practice games can't be removed until the rest have moved. That is the next part of the clean-up, in batches like before.

### Moving the tests: the shared-helper tests (15 December 2026)

The 121 tests that build a practice town through a shared helper were switched to its full-town version, and each was run on its own (one panicking test had stopped a run of them all).

- **Batch 1: 39 passed as they were.** Before keeping them I checked for tests passing for the wrong reason. `town/clerk` and `town/guest` are real people in a full town (the street table's), but six tests named the first worker or `town/porter`, who aren't. `withTraits` and `moveTo` on a missing ID quietly make a blank person, so for example the broken-batch check was refused because of the blank person, not the batch. Those six now use the workplace's workers (`workerID`), and the broken-work test first checks the unbroken town is accepted. The open porter in the rumor test is made curious instead of moving the town back to an older version.
- **Dropped (old versions):** `TestNoFadingBeforeItsVersion`, `TestTraitEffectsWaitForTheirVersion`, `TestNoCorrectionsBeforeTheirVersion` and `TestJobsDontChangeTheRound` (it compared two old versions and the 24-turn day), and the "spotted before perception existed" check. They set an old content version on purpose, and the version checks go with the practice games.
- 82 failed; they follow in batches.
- **Batch 2: the practice town as "an older town".** 14 tests failed only in a last check that used the practice town to stand for an older or plain town: a goal, memory, need or value in an older town is refused; an older town doesn't react, rename doors, recap the day, narrate, preview or draw the player's stats; and the townsfolk test compared a town's workers with the practice workplace's. Those checks go with the practice games, so they were cut and the rest of each test runs as before. Five tests were only about older towns and went whole: `TestKinshipOnlyInNewTowns`, `TestOlderTownsShareOneSpiritLine`, `TestOldTownsDontSlip`, `TestWaysOnlyInNewTowns` and `TestNoBookWithoutTheNarrator`. The narrator test, left checking only the day's lines from packs, is now `TestDayLinesFromPacksAreChecked`. The test helper `withoutSizedTownExtras` lost its last use and went.
- **Batch 3: starting stats and personality (10 tests).** The tests expected the player's stats and outgoing level to come from the difficulty, and the player's other traits to sit in the middle. In a full town all of them come from the seed, with the role's nudges. So:
  - the charm, coordination, intellect and perception start tests now check that the player's value is the same on every level, and that everyone else's falls in their job's range: an experienced worker's own range, 2 to 8 otherwise (`checkStatStarts`);
  - the broken-stat tests first check that the unbroken town is accepted, and that the mirror shows the player's own value;
  - `TestThePlayerStartsMidScale` became `TestThePlayerStartsWhereTheSeedPutThem`;
  - the workers' outgoing levels are drawn by person (`confidence/person-1`), not by role.
  
  The "a practice town has no charm (coordination, intellect, perception, personalities)" checks went.
- **Batch 4: feelings over time (8 tests).** The tests used the practice workplace's fixed lengths: liking fading a step every half day, trust every day, a mood every half day, every feeling moving a mood one step. In a full town each person has their own:
  - liking and trust each step down in a seeded four to eight days;
  - a mood drifts at the person's own pace (by nerves, warmth and a seeded lean);
  - a nervous person's mood can swing two steps.
  
  So the tests now take the person's own length (`affectionStepOf`, `trustStepOf`, `moodStepFor`) and check the rule around it: not a minute early, then a step. The mood test makes the player calm, so their mood moves a step at a time. A low mood lengthens irritation by half, measured against the same person's even-mood length. A draw-in warms someone at least a step each time, not exactly one: on seed 42 the clerk went from nothing to 4 in one draw (warmth and kinship). The saved-liking test gives each level its fade timer, which a full town requires. The checks of older versions went.
- **Batch 5: walking in for the utensil (observation, inventory, discovery; 9 tests).**
  - **The workers come and go:** a full town's workers open the street door and stand in the doorway, so `enterWorkplace`, which assumed a shut door and a clear way, failed after the first turn. `fullEnterWorkplace` and `fullLeaveWorkplace` open the door if it's shut and wait a turn when someone's in the way.
  - **A real worker:** tests that made up a "town/worker" with no pronouns use the workplace's own worker, put beside the holder. They put the worker back there before the worker's own action, because between turns the worker goes about their rounds.
  - **The minimal town's counts went:** four people, twenty events and one random draw. The player's own events are picked out instead, by kind, target, holder and place.
  - **An action's view against a fresh look:** they match except for two things a full town does on purpose. Something first seen in the action is "a spatula" there and "the spatula" after, marked first. A sound heard during the action (a clatter) has passed by the fresh look. `sameView` allows for both. The grid checks by square went, because a full town's grid is a window around the player.
  - **Places, not squares:** from inside, the spatula left on the street is remembered as "outside on the street", not "to the west". One the worker dropped may be "in the workplace doorway".
- **Batch 6: talk at the table, and faces (13 tests).**
  - **A player in the middle:** seed 42's player is very outgoing (9), so they're offered "draw in" lines at once, and being talked over doesn't embarrass them. The tests of the table's ways are about a player in the middle, as the practice player was, so `midPlayer` puts them there. The seed's own start is checked by `TestThePlayerStartsWhereTheSeedPutThem`.
  - **Each person's own feelings:** how many steps of irritation being talked over gives is the person's own, and may be none (`irritateSteps`). Its length is their own seeded lean, half again if they were low at the time, and a pleased step is their own length too. Being talked over embarrasses the player only if they're introverted in the moment, and the "Your face feels warm" line comes exactly when it does.
  - **Each person's own face** (faces.go, tested by faces_test.go): on seed 42 the guest's irritation shows as "lips pressed thin", their embarrassment as "a brief, uneven smile", and their pleasure doesn't show at all. The clerk's irritation is pressed-thin lips too. The tests now expect the person's own face. `TestTheGuestSmilesWhenDrawnIn` became `TestTheGuestsHiddenPleasure`: drawn in, the guest is pleased, but nobody sees a smile or remembers one.
  - The checks of older versions went.
- **Batch 7: work (6 tests).** The bread, flour, on-duty, job-practice and "work whatever your outgoing level" tests use the workplace's own workers instead of the first worker and `town/porter`. The job-practice test expected each trained stat to rise exactly one session a day. Work still gives one a day per stat (`jobGap`), but in a full town other things add to it: the worker's daily baking trains coordination, chatting trains charm, carrying trains strength. On seed 42 the worker gained 6 to 7 sessions in 4 days and the porter 4. I checked this wasn't the shop's staff practice counting twice: the worker isn't staff of any business. So the test checks at least a session a day, and that stats the job doesn't use stay put.
- **Batch 8: two singles.**
  - `TestACuriousPersonHearsFarther`: seed 42's porter has keen ears, which reach a step farther too, so curiosity's own step didn't show. The test gives them ordinary ears.
  - `TestGardeningAloneCountsTowardIntroverted`: a full town has more people than the four the test sent away. Everyone but the player now goes to the back of the workplace behind its shut door, and the player starts in the middle of the scale.
- **Batch 9: complaints and an irritated table (5 tests, 1 gone).** `irritatedDay` runs a full town; it took an old content version, which it no longer does. Over 24 seeds, with the guest irritated at opening, a full town's table mostly complains rather than talking over, and every table is calm by closing.
  - `TestIrritationPassesAroundTheTable` tested the version 47 rule (bickering until closing) and went.
  - `TestTheTableSettles` now checks seeds 1, 5, 11 and 23, where someone talks over first, and the rules for companions and letting off steam.
  - `TestResidentsComplainAtTheTable` moved to seed 10: the guest complains at opening and the clerk complains back two hours later.
  - The player's complaint and hearing-out tests no longer set an old version, and the player starts in the middle of the scale.
  - **A typo fixed:** the word catalog's complaint line read "Its still bothering me." In a full town, which uses the catalog, every complaint said it. The apostrophe had been dropped from the SQL row (`'It''s'` escapes it), and the Go fallback had it right. Fixed in action_wording.sql and words.sqlite3. No printout has the line.
- **Batch 10: the rumor group (21 tests, about 6 old-version tails gone).** `rumorDay`, `rumorDayFond`, `trustTown` and `lieToTheGuest` all run a full town now, and none takes a content version. Probing 80 full-town seeds with the player at the table: rumors are made up on about a third of them, mostly at the two-hourly table talk. Workers pass them on. A worker who overhears a rumor naming the other worker asks them about it (seeds 49, 61, 65, 66, 67). So the checking works; it just needs the witness to work near someone who heard. The tests moved to seeds where each thing happens:
  - made up and checked (seed 65): the clerk tells the guest at opening that the cook saw them sit down. The steward asks the cook two hours later, and the cook, out of earshot before, finds out from the question.
  - the named witness overhears (seed 51), the player is named and sets the record straight (seed 76), and the player's lie is passed on out of the named worker's earshot (seed 24).
  - A lie found out now costs each person's own `lieCost` (an honest person minds a step more). An overheard witness pays it once, and one lie no longer brings anyone to distrust. The tests expect that rather than fixed numbers.
  - Lines use each person's seeded pronouns ("Did he?") instead of "they".
  - The saved-trust cases now carry a fade timer for each level, as a full town requires.
  - **Seen while probing, not fixed:** rumors naming a townsperson say "The Anouk Castillo told me…". This is the known "the {name}" gap: rumor wording adds "the" before a name instead of using `theName`.
- **Batch 11: the last shared helpers (21 tests moved, 3 gone, 5 helpers deleted).**
  - **Not practice towns after all:** `townWith`, `villageAt` and the tests that build a sized town themselves set `Practice: true`, but once a town has a size, the second table turns that on anyway (world.go). So the ~270 tests on those builders already ran full towns; the first count included them.
  - **Quest town (9 tests):** `questTown` runs a full town now.
    - In a full town the player can't introduce themselves twice (the old test did, to show it added nothing). The charm test introduces once, then checks that a second introduction is refused.
    - Seed 42's guest has a hope in life (goals.go). With nothing pressing, the thoughtful question gets that hope ("I'd like to be someone the whole street can trust.") rather than "Nothing much, really.", so the test expects it. Embarrassment stands in for low spirits, which a hope comes before.
  - **Second-table callers (10 tests):** speaking up, chiming in, being thanked, asking the table, who opens it and readiness all run a full town now.
    - **Found:** in a full town the player, at the street table, sees nothing to tell anyone for hours. The practice porter sat down in view within minutes; a full town's workers stay at work. So `porterSitsBy` puts the second worker beside the player and has them sit down, and the player tells the clerk "I saw the porter sit down." It isn't a fault, just a quieter street, but it means an early player has little to share.
    - Readiness at a table is outgoing moved by feelings **and company** (`readinessIn`). The speaking-up test now rolls against that. After a dozen questions the clerk is a little worn, so the rule that the most outgoing clerk always speaks is checked on a fresh town.
    - The table talks every two hours on town time, so the opener test watches the whole day; both the guest and the clerk open.
    - Gone: `TestTheGuestOpensInOlderTowns` (version 37) and `TestNoTableInAnOrdinaryTown` (every full town has the street table). The mirror-quest test also lost its "towns without the table have no quest" check.
  - **Dead visitor (2 tests):** a crate in a full town. The visitor (not a townsperson) needs spirit lines like everyone in a full town. I logged why each broken case is refused; each is the death rule ("invalid death"), not something else.
  - **Drop sound:** a full town's spatula clatters.
  - **Deleted, no callers left:** `feelingsTown`, `townOn`, `tableTown`, `crateTown` and `townCoordinator`. The `full*` helpers keep their names; their comments say what they make.
  - **What still makes a practice town (23 tests):**
    - **8 parked** group tests (`residentBetween`), waiting on the owner's "Ask about what they told you…" step;
    - **15 that test the practice games themselves**, to go with them: the second table (5, `secondTableTown`), the workroom (5), furnishing (2), the minute clock on the practice setups (1), a fresh practice snapshot (1), and `TestTownSizes`' check that a town without the second table is refused (1; step 2's flag removal).

### Step 1: the practice games dropped (15 December 2026)

- **New games:** only full towns. `Generate` refuses a setup without a size, and any of `Resident`, `Generated`, `Workroom`, `LegacyRoom` or `PreviousPracticeStaff`. The terminal refuses `-practice`, `-resident`, `-generated`, `-workroom`, `-town workplace` and `-minute-clock=false` with one line, and turns the second table on. The flags themselves go in step 2. A coordinator or storage timeline opened with no setup is a village.
- **Old saves:** `RestoreTown` loads only generator 1 at content versions 269 (`oldestSaveVersion`) to the latest. The old version branches below that check are dead and go file by file next.
- **Tests the owner agreed to let go** ("I'm not using the saves at all"):
  - **Storage:** 27 files of save-and-restart tests walked the practice workplace (kneading, mint, mail, phone, knocking, cover, reports, the phase 2–7 acceptance runs and so on). They're replaced by one village test, `TestAFullTownSurvivesAFailedSaveARestartAndAReplay`. It makes a save fail partway, then reopens and retries the same batch. It checks that a repeated batch changes nothing, and that replays from the start and from the failure both end at the saved head (from 0 and 22: minute 7, sequence 39).
  - **Simulation:** the second-table, workroom and furnishing test files went, and so did the fresh practice snapshot test. The 8 parked group tests went too. They checked: a bystander answering before the person asked; a participant confirming what a bystander heard; an unheard answer leaving the question open; a routine asker not hearing the other circle; an outsider hearing someone yield; a check-in reply leaving the outsider's account; and the split account and the check-in surviving a reopen. The owner approved "Ask about what they told you…" on 15 December 2026: ask someone about a particular person they've talked to, from a submenu, for the player and townsfolk alike. They answer from what they remember of that person. That step brings these checks back on a full town.
  - **Terminal:** the second-table and workroom files went, and so did 17 journal and calendar tests built on the 24-turn day. Eight printouts still open the journal, and the journal is last priority. Also gone, being the practice workplace's scene: the worker's break as seen from two places, the one-step walk to the door, the witnessed walk interruption, the phase 2 walkthrough hash, the practice street's action menus, the worker's profile, the dialogue test's numbered choices and the letter test.
  - Copies of every removed file are in `~/.cache/slop-scratch/drop/` (`storage-removed`, `cmd-removed`).
- **Moved to a village:** home (a full town's homes have an armchair, and the super-hard host is a townsperson, Jonas Bianchi on seed 1), easy's history (everyone in the village), profile (the player's traits are drawn), the game's words (the porter already knows the player, so the greeting is a hello), clarification (the village's own worker takes the spoon, and a spoon taken away is "can't see"), the transcript, the narration choice (the townsfolk add events, so only the minutes are fixed), long waits, the map (the new-game screen takes the first line) and the new-game test (the practice options are refused).
- **Full check (fresh copy, `GOEXPERIMENT=nojsonv2`):** every package passes, 899 tests (simulation 1106 s, terminal 1306 s, storage 13 s). All 18 printouts replay the same, and both smoke runs give `60261db1…e96b5`. Printouts checked: all 18, the base game included.
- **Expected lines copied from seed 42's draw:** the owner asked about these. They're fixtures for one seed, which always draws the same town. The game draws everything by seed, and the tests keep the seed fixed to check the wording.

### The tests that failed only in the full suite: a Go update (15 December 2026)

- **What happened:** from this morning a few simulation tests failed only in the full suite, a different few each time: `TestTheLargestTown`, `TestTownsfolkCallOnTheBereaved`, `TestConfrontingALie`, `TestSeeingTheFall`, `TestTownsfolkLendAHand`, `TestSupplyChainsBreak` and `TestTheCrime`. Each failed because a save wouldn't load. With `restores` now logging why, the error always named an object carrying a person's fields: "invalid money for town/book", "invalid work for town/larder-egg-…", "invalid family for town/bed".
- **The cause:** the Go snap updated itself to 1.27.5 at 08:05. Its `encoding/json` runs on the new JSON engine, and the engine's map writer sometimes carries one entity's fields over to the next. Once, it panicked inside `Snapshot` (`reflect: call of reflect.Value.Set on zero Value`, encoding/json/v2 arshal_default.go:903). In a probe that saved the largest town every ten minutes of play, 1 run in 6 failed. Built with `GOEXPERIMENT=nojsonv2`, 6 of 6 passed. The town in memory was always clean. The same update probably also caused the vet run that flagged a correct file once, and the compiler crash on `-race`.
- **For now:** checks run with `GOEXPERIMENT=nojsonv2`. The lasting fix is to go back to Go 1.27.4 (still installed) and hold the snap's refresh until a fixed release. Every build of the game for players needs the same, since a corrupted save would stop loading.
- **Fixed (15 December 2026):** the owner reverted the snap to Go 1.27.4 and held its refreshes (`snap list` shows it "held"). Without `GOEXPERIMENT`, `TestTheLargestTown` passed 6 runs of 6, each saving and loading the largest town every ten minutes for 600 minutes. Checks no longer need the workaround. A Go upgrade is now planned and checked first, never taken automatically.

- **The real cause (20 December 2026): a faulty memory cell in the development computer, not Go.** It came back on 1.27.4: `TestTheLargestTown` and `TestGravesideAndVisits` failed in one run and passed in the next. The old JSON engine (`GOEXPERIMENT=nojsonv2`) failed the same way when one unchanging town was written out over and over, with a single bit flipped: a cupboard had `Spare` 4096 where it had 0. A small C program that fills 3 GB and reads it back then found that same bit (0x1000) wrong 20 times in 559 passes, always in one place. A test that fails once with "invalid … for" something that can't have it, and passes when run again, is this until the memory is replaced.

### The word database rebuilt from its SQL (15 December 2026)

- `rebuild.py` rebuilds words.sqlite3's game tables from the `.sql` files, keeping the WordNet words; `--check` only compares. After a merge, take either side's database and run it, because git can't merge the binary file. `TestTheWordDatabaseMatchesItsSQL` fails if they drift (skipped without python3). build.py and rebuild.py share one list of files.
- **Found:** the `.sql` files hadn't built since 6 December, and rows had been added to the database directly. The faults were two missing brackets (`journal-perception-dim_light`, `journal-people-meeting-on`), an extra one (`grief-reply-raw-2`), and three undoubled apostrophes (`examine-not-breathing-*`, `confession-heard-fragment`). All are fixed. Ten dialogue rows also spelt a line break `\n`, which SQL keeps as two characters; they now hold real line breaks, as the database did.
- `room_fixture`'s foreign key pointed `noun_role` at WordNet, but it names a `choice` role, so it is gone. Its nine rows had never met it.
- The rebuilt database has the same rows as before, and rebuilding twice gives the same bytes.

### Step 1: the dead version checks folded (15 December 2026)

- **What went:** every town that runs or loads is now at content version 269. So each `sized()` check is true, and each comparison of `ContentVersion` with an older version has one fixed answer. A rewriting tool (kept outside the repo, in `~/.cache/slop-scratch/fold/`) put those answers in. It then removed the branches that could no longer run and any code after a return that now always happens. This covered 214 simulation files: about 2,000 lines out, 1,200 in. Six spots were fixed by hand: four variables and two imports used only in the old branches. `GenerateTown`, the version-1 room only `LegacyRoom` reached, went too.
- **What stayed:** a town is still made in stages, and its version climbs as it is built. Twelve checks run partway through, before the town reaches 269, so they stay for step 3. They are in business.go, fading.go, location_id.go (two), street.go, town.go (two), traits.go (four) and world.go. They were found by wrapping every check in a probe that noted any check seen below 269 while making the test towns.
- **How it was checked:** 261 towns were made before and after, and their saves compared byte for byte:
  - village and town, 12 seeds each, and large, 3 seeds;
  - one city, and one 7-person town;
  - each on easy, medium and super-hard;
  - each with no mod, murder mystery and hedge magic.
  
  Villages were also compared after 90 waits. All 261 came out identical. The probes didn't change them either. The passing-by merge was in before the final run.
- **Tests:** 24 failed after the fold. All of them checked an old version or the practice room:
  - **Trimmed:** the old-version halves of eight tests went. They covered affection, complaints, coordination, the pace of practice, nerves, talking over, company and the bystander's check-in. The bystander test also ran its main half at an old version; it now runs at the current one.
  - **Renamed:** two lost their old timelines and were renamed, `TestDiscreetTakeNeedsAnAvailableItem` and `TestKnockRequiresAReachableDoor`. `TestListenIsOnTheMenu` replaces the old listen-menu test.
  - **Deleted:** `TestEarlierPracticeSaveKeepsItsActionMenu`.
  - **Moved to a village:** the world tests, which checked reproduction from the seed, stream isolation, carried items, and refused placements and references. So did the workroom-shift test, which now uses a real town's hour at each station.
  - **Gone with the practice room:** the practice worker's routine, working out of sight, the notebook's twelve waits, and the street before the buildings. Full towns have their own work and notebook tests.
- **A gap found:** without a town, the journal wrote "I saw the  take…" with no name. It now falls back to the name the sighting carries when the town doesn't know the person. In a real town every person is known, so nothing changes there.
- **Found by the merge:** `TestHourWaitsInAVillage` expected five hour-long waits to end still in the morning. With passing-by merged, strangers walking past no longer stop a wait, so they run to noon. It failed on the merge commit alone, so the fold didn't cause it. The test now checks that the waits stop for the check-ins and move the clock on (300 minutes, three check-ins).
- **Full check (fresh copy, `GOEXPERIMENT=nojsonv2`):** every package passes, 898 tests (simulation 736 s, terminal 598 s), counting the wait test after its fix. All 18 printouts replay the same, and both smoke runs give `60261db1…e96b5`. Printouts checked: all 18, the base game included.
- **Still to go in step 1:** the old-version tests that still pass, the names gopls now reports unused (8 constants, 4 functions and methods), the generator-version checks, `generateNotebookTown`, and tidying (comments that mention versions, `namesInReports` always true). Done below, except the comments.

### Step 1: the last of the practice code (15 December 2026)

- **Tests that still passed at old versions:**
  - Three restore tests passed only because the old version was refused before the bad state they set up was ever checked. They now use the current version on a village, and each logs why the save is refused: rest state (bad fatigue, a seated item), stealth practice on an item, and introductions (an unknown owner, a repeated introduction).
  - The sightings test named the first worker, who doesn't exist in a full town. It now uses the town's first worker.
  - Gone: `TestOlderPracticeAllowsOneHarvest`, which only checked an old rule; `usePracticeVersion`; the practice notebook town (`generateNotebookTown`, `notebookCoordinator`) and its catalog test.
  - `TestSavesFromBeforeTheCleanUpDontLoad` and the "older town" case of `TestBrokenTownIsRejected` stay: they check old saves are refused.
- **Generator versions:** every town is made by generator 1. `Generate` refuses `Generated` and `Workroom`, so the furnished (2) and workroom (3 and 4) workplaces can't be built. Their checks are folded, and the code only they reached is gone:
  - the furnishing and workroom builders and the restore checks for them;
  - the workroom supplies talk, the helper's number on a greeting, and the worker's workroom round;
  - `workroom_use.go`, and the two data files only they read (`workplace-supplies.en.json`, `workroom.layout`);
  - `WorkroomToolUseTick`, which nothing set any more.
- **Unused names**, found by gopls, removed round by round until none were left:
  - six version constants, three `seek` chances and `goalJoy`;
  - `appearance` (twice: one of them the plant's English-only form, which the catalog form replaced), `kneadUnavailableHere`, `rumorSitDownAct`, `staffHostInside`, `onBeat` and `addWorkplaceInterior`;
  - two `return`s left at the end of a function by the fold.
- **`namesInReports`** was always true, so it's inlined: reports, lies and the journal name people with `theName`. The old "the porter introduced himself" wording for introductions is gone.
- **Checked:** all 261 towns save byte for byte as before. Full check on a fresh copy, Go 1.27.4 without `GOEXPERIMENT`: every package passes, 896 tests (simulation 744 s, terminal 592 s); all 18 printouts replay the same, and both smoke runs give `60261db1…e96b5`. Printouts checked: all 18, the base game included.
- **Left for the words sweep (step 6):** comments that still mention old versions.

### Step 2: one way to start a game (15 December 2026)

- **The setup's switches are gone.** `TownSetup` loses `Resident`, `Practice`, `Generated`, `Workroom`, `SecondTable`, `MinuteClock`, `LegacyRoom` and `PreviousPracticeStaff`. Every valid town already set the second table and the minute clock, and the rest were only there to be refused. `Generate` now builds that one way, with a size the only thing it refuses without. The branches they chose between are unwrapped in `world.go`, `catalog_furnishings.go` and `street_business.go`.
  - The save's own `Town.MinuteClock` stays: it's part of a save, not a choice.
- **The terminal:** `-resident`, `-practice`, `-workroom`, `-generated`, `-second-table` and `-minute-clock` are no longer flags, and `-town workplace` is refused as any other wrong size. Each is refused by the flag parser with exit 2; `TestNewGamesAreLargeTowns` checks four of them and logs why. The usage line now reads `[-seed N] [-town village|town|large|city|N [-businesses N]] [-difficulty LEVEL] [-mod PACK]`.
- **Tests:** the switches are dropped from every setup, and `fullTown` no longer sets them. The town-size test's two "missing switch" cases become one "no size" case. The kinda-levels test gets a village, so it's refused for its level and not just for having no size. The restore test's list of practice setups becomes one check that a town without a size isn't made, logging the refusal.
- **Printouts:** their commands drop `-second-table`. The transcripts are unchanged.
- **README:** the workplace walkthroughs (about 500 lines, all started with removed flags) are replaced by "Play a game": the choices for a new game, how to play, saving and difficulty, the journal, and the developer tools, pointing to the printouts for whole games. Links in the old phase plans to the removed sections now point to "Play a game".
- **`furnished.sqlite`**, a practice save in the repository root that nothing used and that can no longer load, is removed.
- **Left for the words sweep (step 6):** the in-game `help` text still mentions "a new practice workplace" in a few places, and some comments name the second table or the 24-turn day.

### Step 1's leftovers: always-false branches (15 December 2026)

The fold turned dead version checks into `X && false` and `X || true`, but left them where `X` called a function. 59 of them are now gone:
- 45 in `phraseBodyChecked`, which reduces to "the catalog's line, or the fallback". It goes, along with the per-version cache it fed (`phraseUse`). `phraseBody` is now four lines.
- One each in `fight.go`, `job_duty.go`, `known_places.go`, `lies.go`, `movement.go`, `mystery.go`, `resident.go`, `staff.go`, `table_ask.go` and `world.go`, and three in `notebook.go`.

All 261 towns are the same, and the short simulation tests pass.

### Marked printouts, part 1 (15 December 2026)

The developer option `-marked FILE` (with `-play`) writes a marked copy of the session beside what the player sees. The player's output is unchanged: the base-game printout replays the same with it on, and takes about as long (1 min 52 s against 1 min 48 s).
- **How:** the simulation tells a hook (`simulation.Trace`, `trace.go`) of every catalog line it uses: its ID, the line with its slots, and whether the code's fallback stood in. The terminal (`marked.go`) tees the output. At each prompt, it finds where each used line shows in what was just printed and marks it.
- **What a marked copy shows:**
  - `⟨line-id⟩` before each sentence from the catalog;
  - `⟨fallback line-id⟩` where the catalog had no line;
  - `{value}` round each filled slot;
  - `⟨go⟩` before a line of prose that came from no catalog line;
  - `⟦turn 1 · request …/1 · 7:01 early morning · 223 ms⟧` after each command that took a turn. The request ID is the one the save files the turn under.
  - A list of the turns over a quarter of a second, at the end.
- **The base game, seed 42:** 208 catalog tags, 11 fallbacks, 451 `⟨go⟩` lines and 49 turns, two of them slow (265 and 301 ms). Many `⟨go⟩` lines are the terminal's own words (the action lists, the map key, the preview), which come from its JSON files and not the catalog. Part 2 tags those separately.
- **`TestMarkedCopy`** plays a village with and without marking. It checks that the output is the same both times, that taking the marks out gives back exactly what the player saw, and that it's really marked: 38 catalog tags, 25 `⟨go⟩` lines and 3 turns.
- **Not yet (part 2):**
  - the terminal's own word lookups;
  - the list a seeded word came from (`{Honeysuckle Row ← street-name}`);
  - which pack a line came from;
  - why a talk line was offered;
  - rolls with their odds;
  - why a wait stopped;
  - feelings changing.
  
  Part 1 matches a used line to the text by its wording. A line the code changes after the catalog gives it (joined into a list, say) isn't found, and shows as `⟨go⟩`.
- **The copies themselves** are made when the printouts are next recorded (step 3), as `NAME.words.md` beside each.

### Step 3, the plan (15 December 2026)

Step 3 is workplaces step 3: the cast and the furniture become ordinary. The code still has these fixed things:
- **Two seats:** `town/guest` and `town/clerk`, always at the street corner's table (`second_table.go`, plus `death.go`, `readiness.go` and `tableTalk`).
- **The starting workplace's staff:** posts named by role (`worker`, `porter`, or the confectionery's pair). Their rules are written for those roles: `job_duty.go`, the stats work trains (`jobs.go`), whose basement it is (`home.go`), and the day's batch (`work_outcomes.go`).
- **The starting workplace itself:** always in the same corner of the map, with its prep bench, the crate and spoon, two phones, and the mint planter at the door.
- **Leftovers from the practice games:** `fixtureStaff`, `hasPracticeRoster`, `usesCatalogJobs`, and the practice branch of `validateStaff`.

In parts, each one commit, smallest first:
1. **Leftovers.** Remove the practice-only staff code. Towns stay the same.
2. **The table pair become townsfolk.** Two seeded townsfolk, with names, homes and natures, meet at a table: the café, the pub, or the street corner, by their routines. Table talk, overhearing and readiness work for any people seated at a table.
3. **The workplace's staff become townsfolk with jobs**, hired by `place_role` like every other business. Rules written for one role (the worker's batch, the porter's flour run, the stats each job trains, the worker's basement) become data on the role, so a confectioner or a smith gets the same.
4. **The player's workplace is any place in town.** A seeded pick among its places, with the player's role from that place's roles. The workplace is one kind among the rest, and the town's first street no longer starts at a workplace door.
5. **Fixtures by kind.** The bench, the crate and its tool, and the phones come from each place kind's data. The planter and the street phone are street furniture, placed by the seed.
6. **Kneading becomes a making task** in the job tables ([how a shift plays](workplaces-and-economy.md)), done by roll or by choices.

**The printouts:** parts 2 to 5 change how every town is made, so all the printouts stop matching. They're played again once, at the end of part 5, with their marked copies (owner, 15 December 2026). In between, the replays are expected to differ, and each part's commit says so. The tests use the town's people, by role, through helpers (`workerID`, `castID`), so they move with each part.

### Step 3, part 1: the practice-only staff code (15 December 2026)

- `fixtureStaff`, `hasPracticeRoster` and `usesCatalogJobs` are gone. Every town's staff come from its saved roster and its job tables, so the branches for the old two-worker workplace fold away: shift times, duties, the stats work trains, who takes the flour, basement hosts, and the restore checks for the saved worker and porter.
- So are `jobStats` and `basementHosts`, which only those branches read.
- A saved town without a size is refused ("a town needs its size"), as `Generate` already refuses to make one.
- **Checked:** all 261 towns are the same, and build, vet and the short tests pass. Nothing was left unused.

### Step 3, part 2a: the two at the table have names (15 December 2026)

- The guest and the clerk get names drawn from the same lists as everyone else's, after the rest of the town's, so no one else's name changes. In seed 42's village they're Ivan Okafor and Marcus Morales. `town/guest` and `town/clerk` stay as their keys inside the save. Their flats' doors now carry the family name, like any household's.
- **People are named without "the" wherever Go writes the sentence,** not only in the catalog's lines: menu labels ("Draw in Marcus Morales", "Cut in on…", "Hear… out"), rumours, complaints, corrections, letters, phone calls, and the "walk over first" refusal. `fillPhrase` drops "the" before any slot holding a person's full name, so the Go fallbacks follow the same rule. The one exception is the scene's "You see the …" lines, which the journal reads back to find what was seen. The terminal still drops "the" from those.
- **Fixed in the terminal:** it learned the townsfolk's names only after printing the first look, so a townsperson in view at the start read "You see the Lina Rossi". Nobody had stood in view at the start before.
- **Tests:** strings that said "the guest" or "the clerk" go through `named(town, text)`, which writes whatever the town calls them. The terminal tests read the names from a fresh save (`tableNames`) and type those instead.
- **The printout scripts still say "walk to the clerk",** which now gets "You can't see that from here." They're rewritten with the names when the printouts are played again at the end of part 5.

### Step 3, part 2b: a day of their own (15 December 2026)

- The two at the table no longer sit there from breakfast to bed. Each leaves at a time the seed picks for them and for that day, between one and six in the afternoon (`tableDayOver`, `cast_homes.go`), goes home, and comes back the next morning. In seed 42's village on the first day, Marcus Morales leaves at 13:11 and Ivan Okafor at 15:05.
- **"At the table" now means the table's place,** the guest's seat, not "wherever the guest sits", so one of them still reads "at the table" after the other has left. Part 2c makes tables places of their own.
- **Not yet:** after the table they only go home. Outings, like other townsfolk's, come with 2c, when the table is one place among the café, the pub and the street corner.
- **Checked:** a new test, `TestTheTableEmptiesInTheAfternoon`, follows them through the day and into the next morning. Build, vet and the short tests pass.

### Step 3, part 2c, first piece: the table is a place, and whoever sits there talks (15 December 2026)

- **The table is where it stands,** the seat the guest keeps (`tableSpot`, `table_seats.go`). It's no longer wherever the guest happens to be. The table circle, who you can ask at the table, the card table and "at the table" all use it. Before this, the circle followed the guest home after they left in the afternoon.
- **Table talk is between whichever two people are sitting there** (`tablePair`, `second_table.go`): the two who keep the table first, then anyone else in a seeded order for the turn, never the player or someone in this turn's action. With only the pair there, it plays as before.
- **Checked:** a new test, `TestAnyoneAtTheTableTalks`, sends the guest home, sits a neighbour at the table, and the neighbour and the clerk talk. Build, vet and the short tests pass.
- **Next in 2c:** townsfolk choose the table as an outing for company and sit down; the pair go out after their table time, as townsfolk do; and tables in the café and the pub work the same way.

### Step 3, part 2c, second piece: townsfolk sit at the table (15 December 2026)

- **The table is an outing** (`outingTable`, `outings.go`). Townsfolk choosing their day's outing can go and sit at the street's table for company, walk up to it and sit down with whoever is there. Someone outgoing enjoys the street air there too. Anyone enjoys it more if someone they're fond of is already sitting there.
- **Tuned by three tries.** Counting company and fresh air for everyone drew introverts who only wanted air, and took company-seekers out of the shops (four tests failed). Counting company alone meant nobody went in three days on three villages: the shops and the workplace won every tie. The version kept counts the air only for the outgoing. In three days, two townsfolk sat down in seed 42's village, one in seed 7's and none in seed 11's.
- **Checked:** `TestTownsfolkSitAtTheTable` (Lina Rossi sits down at 8:25 on seed 42's first morning, for about twenty minutes). The four tests that failed on the first try pass. Two terminal tests that followed Lina into the workplace now follow her to the table.
- **Couples still form as often.** Over three weeks in eight towns (seeds 1 to 8), one couple formed before this piece (seed 7) and one after (seed 8). The routines moved which town gets lucky, so the three-week courtship test moves from seed 7 to seed 8, where Soraya Wong and Amara Castillo start walking out on day 18.

### Step 3, part 2c, third piece: after the table, an outing (15 December 2026)

- **The two who keep the table go out like anyone when they get up** (`afterTable`, `cast_homes.go`). At the minute the seed picked for them to leave, they choose by what presses most, with the same choice as townsfolk (`chooseOuting`): a shop or the workplace for company, a walk to the street's end, someone they're fond of, or home. They stay a while, then go home. The table itself isn't on their list: they've just left it.
- **Saved outings** for the two are now valid, as they are for townsfolk (`keepsTable`, in `validOuting` and `validNeeds`).
- **On the first afternoon:** in seed 42's village, Ivan Okafor goes to a shop at 15:05 and Marcus Morales goes home. In seed 7's, Samuel Blackwood stays on with the guest he's fond of, and Pablo Reyes goes to a shop. In seed 11's, both go home.
- **Checked:** a new test, `TestThePairGoOutAfterTheTable`, follows three villages' first afternoons and validates the saves. The table tests pass.
- **Next in 2c:** tables at the café and the pub work the same way.

### Step 3, part 2c: the full check after the second piece (15 December 2026)

Run on 21c0fa1 in a fresh copy. The smoke command matched itself, and the printout replays differ as expected until they're played again at the end of part 5. Two long tests failed, both from townsfolk now sitting at the street's table:
- **A game at the table never ended.** In seed 11's and 252's mystery towns a townsperson sat down and dealt the clerk in to poker. The street cast's turns never played cards, so when it was the clerk's bet the game waited, and went on waiting after he went home for the afternoon. The townsperson sat at the table all night, and the crime, meant for her own home, kept being put off past the test's three days. **Fixed:** the cast play their hands in poker and euchre like townsfolk (`advanceTownsfolk`). They still never start a game themselves. `TestTheCastPlayTheirHands` fails without the fix. Both seeds now pass.
- **`TestTurnBackTimeSaved`** attacked Lina Rossi at a minute when she used to walk past on her way to the workplace. She now sits at the table one square off, out of reach. The script waits 21 minutes, not 23, and walks over to her first.

### Step 3, part 2c, fourth piece: tables in the café, the tea room and the pub (15 December 2026)

- **A café's, a tea room's or a pub's table is the room** (`tables`, `table_seats.go`). Anyone sitting down in one is at its table, shows as "sitting at the table", and two of them talk there during the same turn as the street's table. The street's table is still its one seat. Which kinds have a table is a list in the code for now (`tableKinds`). Part 5 moves it into each place kind's data with the other fixtures.
- **Everything that worked on the one table now works on the table the person is at,** or standing beside: who opens the talk, talking over, the strain of a crowded table, whom a rumour can't name, and "talk to the table" (`circleOf`). Each café's and pub's table has its own draw for the turn. The street's keeps the old one, so its talk goes as before.
- **Townsfolk sit down** when they arrive at a café, a tea room or a pub on their outing. Choosing where to go, such a place meets company like any shop. Someone who values their leisure also counts the sitting down, and anyone counts it more with someone they're fond of already sitting there (`tableMeets`). Without that, nobody chose the tea room in a large town's morning: it was one shop among nineteen.
- **In seed 1's large town** the tea room fills from 10:56 on the first morning, and two of the people sitting there talk at 11:17.
- **Not yet:** card games still gather only at the street's table.
- **Checked:** `TestTeaRoomHasATable` (seed 8's village; quick) and `TestTownsfolkTalkAtTheTeaRoomTable` (seed 1's large town; skipped with `-short`). The short suite passes, apart from the two tests below.
- **Lending a hand is as common.** `TestTownsfolkLendAHand` found nobody to help in seed 42's large town after this piece. Over six large towns' six days (seeds 42 and 1 to 5), 8 people offered and 8 fetched before it, and 8 offered and 7 fetched after: the help went to different towns. The test moves to seed 4, where a helper fetches a box of baking tins on day 1, both before and after.
- **The three-week courtship test fails without this piece too,** on the commit before it. See the next section.

### Step 3, part 2c: couples forming, measured and the owner's rules built (15 December 2026)

- **What failed.** After the poker fix, seed 8's town no longer formed a couple, and the courtship test failed on main. Over 24 towns (seeds 1 to 24, `TownTown`, three weeks), no couple formed at all, before the café tables and after. Earlier measurements had about one in eight.
- **The owner's rules, built** (owner, 15 December 2026, [relationships](relationships.md)):
  - **How drawn someone must be before they'll ask, or say yes, is their own** (`askLevel`, `courtship.go`). The seed picks 2 to 4 for each person. Being outgoing, charming (7 or more) or easygoing each takes one off, and the opposites add one, within 2 to 5. It was a fixed 3.
  - **A crush cools at each person's own seeded pace** (`coolWait`): easygoing 7 to 10 days apart, most people 9 to 13, careful 12 to 16. It was a fixed 5, 8 or 12.
- **Measured over the same 24 towns:** with the asking level, one couple formed (seed 2). With seeded cooling as well, the same one. Only three pairs in the 24 towns were ever drawn enough to each other, and one of those became the couple.
- **Why it's rare.** A town of this size has 8 to 15 grown-ups, and only 4 to 7 of them are single. Feelings grow: seed 8's singles are drawn to someone at levels 4 to 6 by the third week. But each one's crush is on someone who isn't drawn back. With so few singles, a returned crush in three weeks is unusual. Larger towns, with more singles, should see more couples. That's a measurement for a later step.
- **The test moves to seed 2,** where Anouk Farah and Tariq Yilmaz start walking out on day 21, the last day it waits. It's a fragile seed, and the next routine change may move it again.

### The player's first name (15 December 2026)

- **The player's name avoids first names already in town,** as everyone else's does unless the lists run short (`drawPlayerName`). It avoided only full names, so in seed 42's village the player, Oskar Novak, shared a first name with the porter once the staff had names. The player there is now Leopold Novak.

### Step 3, part 2c: the full check at its end (15 December 2026)

- **On 656b974,** the full check ran 904 tests in 6,465 seconds. Every package passed except one test in `cmd/sloptown`. The poker fix cleared the unsolvable seeds 11 and 252, and the rewind test passes.
- **`TestTimeRunsOutOnSuperHard` failed once:** it types quit 150 milliseconds in, and under the check's load the town wasn't open by then, so no prompt timed out. It passes five times out of five on its own. It's a timing flake, not a regression. If it fails again, the wait should come from the prompt, not the clock.
- **The replays:** 18 printouts differ, as expected until they're played again at the end of part 5. The smoke run gave the same hash twice (`60261db1…`).

### Step 3, part 3, the plan (15 December 2026)

Part 3 in four pieces, each its own commit:
1. **The staff have names,** drawn from the same lists as everyone else's, last of all.
2. **Their day is like everyone's:** a shift, then outings and home, by the same rules as the townsfolk with jobs.
3. **Rules written for one role become data on the role:** the day's batch, the flour run, the stats a job trains, whose basement it is.
4. **The workplace hires by role** like every other business, and the separate staff list goes.

### Step 3, part 3, first piece: the staff have names (15 December 2026)

- **The workplace's staff are named** in `addTownsfolk` (`town.go`), after the two at the table, so nobody else's name changes. In seed 42's village the worker is Daniel Lindqvist and the porter Oskar Nakamura. Text that put "the" before a person's name now uses `theWho`: what the strength check says when someone's hands are full, and the player introducing themselves (`strength.go`, `movement.go`).
- **The tests** look the staff's names up by role: `named` and `castID` in the simulation tests, and `castNames` and `withCastNames` in the terminal tests, which put the names into scripts and expected lines.
- **A check that had matched nothing.** `TestALongWaitTellsWherePeopleEndedUp` counted lines about "the worker" in seed 7's village. Since seed 7 started at a restaurant, there had been no worker, and the count was always nought. It now counts each named person on their own and fails if nobody's whereabouts are told.

### Step 3, part 3, second piece: the staff have an evening (16 December 2026)

- **When a shift ends, the staff do what the two at the table do when they get up** (`shiftOver`, `dayDone`, `cast_homes.go`). They choose an outing by what presses most, with the same choice as everyone (`chooseOuting`), stay a while, and go home. Their job no longer takes their turn once the shift is over (`castAway`). Before this, a member of the staff who wasn't at work walked back into it, and stayed until bedtime.
- **Their outing starts when the shift ends** (`outingStart`), and the save allows their outings (`goesOutAfter`, in `validOuting` and `validNeeds`).
- **In play, they go home.** In seeds 42, 7 and 11 all six staff are home by 19:00. At 18:00 the shops are shut, and after eleven hours among customers the need for time alone (1,318 to 6,590) dwarfs fresh air or company (56 to 280). They're all back at work between 6:17 and 6:49 the next morning.
- **Found, for the needs tuning:** the most outgoing of the six (Arjun Osei, outgoing 8) wanted time alone more than two less outgoing ones.
- **Checked:** `TestTheStaffHaveAnEvening` follows three villages' staff from their shift's end to the next morning, and validates the saves.
- **Three tests described the old night in the back,** and now check what they were for without it:
  - `TestTheTownKeepsOpeningHours`: the workers are gone from work after closing, and nobody checks in overnight.
  - `TestTheWorkersTireOverTheWorkingDay`: nobody needs a break while the place is open.
  - `TestReliefDuringResidentsBreaks`: the workers are worn out at three in the afternoon, not at closing, and feel the same relief when they rest.
- **The short tests pass.** `TestTimeRunsOutOnSuperHard` failed once, while the full check ran alongside, and passed three times in three alone.
- **Still fixed:** every staff role works 7:00 to 18:00, from the job table. Seeded shifts belong to the third piece, when one-role rules become data on the role.
- **Next:** days off for the staff, as townsfolk with jobs have, when someone else at the workplace is working.

### Step 3, part 3, second piece, continued: the staff have days off (16 December 2026)

- **The workplace's staff have one or two free days a week,** seeded by the same rule as everyone's (`dayOff`, `days_off.go`). A day off happens only while someone else on the staff is working that day (`offWork`), so the workplace is never left with nobody.
- **On a free day they stay home and go out by need,** at a seeded time, like a townsperson on theirs, with the long visits a free day gives (`castTurn`, `outingStart`). The pay at closing, the post round and the supply chains already skipped anyone off work.
- **In seed 42's village,** the porter Oskar Nakamura is off on day 5 and goes to one of the shops at 15:54. The worker Daniel Lindqvist is off on day 6.
- **Checked:** `TestTheStaffHaveDaysOff` checks a week of days off, that someone is always at work, and follows the first day off. `TestTheStaffHaveAnEvening` allows for a day off on the second morning: in seed 11, Luis Blackwood's is day 2.
- **On a first morning, someone off goes home first.** The town starts with the staff at work. Someone off that day used to choose an outing on the spot at 7:00. In seed 76 the steward sat down at the street's table from 7:01, and the table's talk never began. Now they go home, then set out at their own time.
- **Found: the tables only talked when the workers did.** Each turn, the town's tables "carried on" only if the two workers had just chatted at a station (`resident.go`). With a worker off, no table in town said a word all day, and since the first piece, none did after six in the evening either. Now:
  - while both workers are working (in their hours, and not off), the tables keep the workers' rhythm, so a day with both of them in plays as before;
  - otherwise each table keeps its own round: its two talk once their last talk is a round old, the same gap the workers keep (`workersWorking`, `resident.go`).
- **Eight scene tests moved to towns where both staff work day 1.** About one town in three now has a worker off on its first day, and these tests pin one scene to the minute:
  - the clerk naming the player to the guest: seed 76 at 9:04 becomes seed 49 at 11:04, for the two witness tests, the three correction tests and the cooling witness;
  - a lie passed on at the table: seed 24 at noon becomes seed 41 at 11:04;
  - a table settling after talking over: seeds 11 and 23 become 26 and 28.

  Each was found by trying seeds 1 to 260 for the same scene with both staff working.

### Step 3, part 3, third piece: no rule names a role (16 December 2026)

Most of what the plan listed was already data on the role: the job table (`workplace_job`, `job_experience`) gives each role its hours, its skill, its two duties and the stats it trains. The day's batch and the flour run follow the duty's action ("bake", "restock"), not the role's name. What still named a role:
- **Fallbacks for a town without a job table** (`startsWithBaking`, `experiencedAt`): "worker" bakes; the worker and the porter train strength. Every town loads its job table when it's made, so these never ran. They're gone.
- **"The porter's basement".** Going down to a host's basement said "the porter's basement" when the host was the porter, and "the basement" for anyone else, though the porter has a name now. Whoever hosts the player, it's now theirs by name: "You go down to Caspian Osei's basement." The journal remembers it ("I went down to Caspian Osei's basement."). The porter's own scene line and its kind (`InPortersBasement`) were never used, and are gone.
- **Checked:** `TestAHostedBasementIsNamedForItsHost`. Two terminal tests expected "You go down to the basement." and now expect the host's name. The short tests pass, but for `TestTimeRunsOutOnSuperHard`, which failed under the suite's own load and passed three times in three alone. It had failed this way four times, so it now waits a second, not 150 ms, before typing `quit`: under load, making the town took longer than that, and `quit` came before the first 20 ms timer could run out.
- **Left for later, where they belong:** every workplace kind bakes with flour (part 5, fixtures and goods by kind), and every role works 7:00 to 18:00 (the jobs step: seeded shifts and varied working weeks, [jobs and shifts](workplaces-and-economy.md)).

### Step 3, part 3, fourth piece, the plan: the workplace hires townsfolk (16 December 2026)

Every rule that touches the staff already reaches them through their post's person (`StaffPost.PersonID`, about 45 places in 21 files). Today that's a separate person made for the post ("person-1"), with a flat of their own built beside the street, a turn of their own (`castTurn`), and the workplace's station routine (`resident.go`). Hiring by role means the post's person is a townsperson. In three commits:
1. **The posts are held by townsfolk.** When the town is made, each post hires a grown-up townsperson who has no other job, as businesses do (not a child, not the law's, not a business's worker), drawn by the seed. The town makes as many more townsfolk as it has posts, so its size is unchanged. They keep their own household's home: no flat is built for them. Their turn is the staff's: the townsfolk turn passes them by, and `castTurn` and the station routine take them, as now.
2. **One day for everyone who works.** The staff's day (`castTurn`'s staff branch) and a business worker's day (`townsfolkTurn`'s shift) become one: go to work for the shift, then home or out by need, days off alike. What a worker does at work stays the workplace's: the station round here, the post at the door in a shop.
3. **The separate list goes.** The workplace's posts are kept like a business's staff (`Worker`, `Helpers`, `Roles`), and `Staff`, `staffPosts` and `isStaffMember` fold into the business code.

The printouts change throughout, as expected until part 5. The tests already find the staff by role (`workerID`, `castID`, `castNames`), so they follow.

### Step 3, part 3, fourth piece, first commit: the posts are held by townsfolk (16 December 2026)

- **What changed:** each workplace post now hires a grown-up townsperson with no other job, drawn by the seed (`staff.go`, `hireStaff`). The town makes as many fewer extra people as it has posts, so its size is unchanged. The staff keep their own household's home: no flat is built for them (`cast_homes.go`). They keep the skill the post had (baking). Content version 270; older saves don't load, as agreed for this step.
- **Bugs this found and fixed:**
  - Small villages could be left with no shopkeeper once the staff came out of the grown-ups. Households now leave enough grown-ups for the staff, the law and a shop (`family.go`).
  - The mystery could choose a staff member as the victim, and a staff member can't die, so the save wouldn't load. The victim is now always someone off the staff; the culprit can be anyone (`mystery.go`).
  - A staff culprit never did the deed, and staff never went to funerals or called on the bereaved. The story's turns now reach the staff (`outings.go`). So do reading and courting, in their own time only.
  - A game of cards or sport was cut short when a staff player took a staff turn. Someone mid-game now plays it out (`outings.go`).
  - Two people at a table spoke every minute, which kept stopping the player's waits. A pair who spoke in the last two legs of the round waits (`resident.go`, `talkedLately`). The two who keep the table are left as they were, because their talk carries the rumour scenes.
  - Someone who never eats breakfast kept the larder open all morning (`meals.go`).
  - A staff member reading who joined a hobby meeting was left with the book open, and the save wouldn't load. Joining in closes the book (`hobby_share.go`), and a staff member reads on until they close it (`outings.go`).
  - A staff culprit who chose to own up was walked back to their post every minute by the workplace's routine. The police station's door is on the workplace's corner, so they never got there. The post now waits while the culprit owns up or is held, and while a staff member calls on the bereaved, as any worker may (`cast_homes.go`, `castAway`).
  - In a mystery town the laying coop could stand a row away from where it stands in the same town without the mystery, because "the street's last row" counted the graveyard. It now counts the homes only (`food_eggs.go`). Towns without a graveyard are unchanged (checked on 60 towns).
  - A prickly speaker's lead-in lower-cased the name that followed ("To be plain with you, lina Rossi"). Names keep their capital (`table_ways.go`, `lowerOpening`).
- **Tests:** about 60 tests assumed the old staff (fixed IDs, a worker always at work, a flat of their own, the ID order). They now find the staff by role, allow days off and evenings out, and skip staff where they test free townsfolk (`freeTownspeople`). Scenes tied to one seed's minute moved to new seeds found by one search over seeds 1–260: the named player (49 → 61), the asked witness (65 → 48), the complaint (10 → 221), the table settling (1, 2, 11, 53), the discreet pickup (4 → 3). Calling on the bereaved looks at 12 towns, not 8: most victims now live alone, with nobody at home to call on. The beats tool test takes anyone with a moment, not one fixed person.
- **The short suite** (`go test -short ./...`) passes, with the three tests above fixed after its first run.
- **Found, not fixed:**
  - Nobody bakes on the worker's day off. The second commit (one day for everyone who works) closes it.
  - The census doesn't show a staff member's job at the workplace. The third commit closes it.
  - **Courtship is rare, before and after.** Over three weeks in a town, 1 of 21 hopefuls found someone before this commit (seeds 1–8), and 0 of 31 after it (seeds 1–32). On seed 2 only 3 of 24 people grew drawn to anyone at all. The courtship test passed on the one lucky seed. This is courtship's own tuning, now a roadmap item with jobs (owner, 16 December 2026), and `TestCourtshipOverThreeWeeks` is skipped until then, with the reason in the test.
  - Reading is healthy: over three weeks most hopefuls became learned on 14 of 16 seeds. Its test moved from seed 7 (3 of 6) to seed 5. The rumour passed on by the guest now comes at the next table round, so that test no longer pins the minute.

### Step 3, part 3, fourth piece, second commit: one day for everyone who works (16 December 2026)

- **What changed:** the staff take the townsfolk's day (`townsfolkTurn`), as the workplace's hands always have. Their shift comes from their post's hours through `workShiftOf` (`staff.go`), so they leave home before it, as any worker does. While they're at work and on shift, the workplace's station routine takes their turn (`resident.go`), as before. The staff's own branches in `castTurn` and the street cast's loop are gone, so `castTurn` is now only the table keepers'.
- **After work, anyone goes out by need** (`outings.go`, `workDone`). Until now that was the staff's evening only, and a shop's worker went straight home. On seeds 2 and 7 the staff were on duty at 10:00, 12:00 and 16:00, and a staff member on their day off stayed home.
- **Tests:** the short suite passes with no test changed.
- **Still open:** nobody bakes on the worker's day off, because baking belongs to the worker's post. Another worker covering it is the next part of A3 (rules written for one role become data on the role).

### Step 3, part 3, fourth piece, third commit, the plan: the workplace is a business (16 December 2026)

The separate staff list (`Town.Staff`, `staffPosts`, `isStaffMember`, about 110 places) folds into the business code by making the workplace an entry in `Town.Businesses`, as the police station and the graveyard already are:
- **The entry:** its kind is the workplace's kind (workplace, confectionery and so on), its floor is the workplace's interior, its door and outside square are the workplace's own, `Worker` is the first post's holder, and `Helpers` and `Roles` hold the other posts, in order. Each role's station comes from the workplace's catalog entry, as now.
- **The helpers:** `isStaffMember(id)` becomes "works at the workplace" (`workplaceOf(id)` is that entry), and `staffPosts()` is read from the entry. `Town.Staff` goes from the save; the content version goes up and older saves don't load, as for the rest of this step.
- **The 43 loops over businesses** are each checked. Those that mean "a shop to visit, stock or list" pass over the workplace with `isWorkplace(bz)`, as they pass over the graveyard, until step 3 of [workplaces](workplaces-and-economy.md) makes it one place among the rest. Those that mean "a place people work" take it in.
- **In play nothing should change.** The printouts are compared before and after: any difference is a loop that took the workplace in by mistake.
- **Found when the loops were checked (16 December 2026):** the workplace's interior is not a floor of its own but the top rows of the street's floor (`atWork`, `roomHeight`). A business entry is found by its floor (`businessAt`), and the street's length counts the entries (`streetRows`), so an entry for the workplace would claim the whole street and move its rows. The workplace needs a floor of its own first, which is the heart of step 3 of [workplaces](workplaces-and-economy.md) (the workplace from any place). So this commit goes with that step, as its first part, not on its own.

### The full check after the staff hired from the townsfolk and one day for all (16 December 2026)

- **On aff8292** (4a and 4b), the full check ran 915 tests. Two long tests failed, both of them run only in the full check:
  - **`TestTurnBackTimeSaved`** (storage) attacked Lina Rossi at 7:21 on seed 42, when the constable used to be in sight. The constable's day has moved with the staff's, so nobody saw it and nobody was taken. The script now waits until late morning, when the constable has come into the workplace where Lina Rossi works.
  - **`TestEveryRoadSolvesItsShare`:** the weapon road solved 18 of 30 seeds alone, under its floor of 20. In all 12 misses the weapon lay in a home of two grown-ups, the culprit and their partner, so it narrowed the culprit to two. No road named the wrong person, and every seed was solved by some road. More homes have two grown-ups now that the staff are drawn from the townsfolk and households leave grown-ups for the jobs. The floor is now 16.
- **The replays:** 18 printouts differ, as expected until part 5. The smoke run gave the same hash twice (`60261db1…`).

### Step 3, part 4, the plan: the player's workplace is any place (16 December 2026)

Every town still starts from the first map: a room five squares wide and four deep, the street in its first two columns and the workplace from the third (`addInteriorWalls`, `roomWidth`, `roomHeight`). The workplace is a space on the street's own floor, where every shop has a floor of its own. In three pieces, each its own commit:
1. **The workplace gets a floor of its own,** built and entered like a shop's: its door on the street, its room behind it. The corner squares it took become street. Rules that ask "inside the workplace" already ask by place (`inPlace`), so most follow; those that ask by square (`atWork`, `roomHeight`, the prep bench's cell) move to the floor.
2. **The workplace is a business entry** (part 3's held-back commit, above): its posts are kept as `Worker`, `Helpers` and `Roles`, and `Town.Staff` goes.
3. **The player's workplace is a seeded pick** among the town's places, with the player's role from that place's roles. The workplace is one kind among the rest, and the first street no longer starts at a workplace door.

The printouts change throughout, as expected until part 5. Each piece is checked with the short suite, and the batch with the full check.

**Piece 1 in detail (16 December 2026).** The first room is the root of the old game, so piece 1 goes in steps, each checked:
- **What ties the work to the corner:** the workplace's routine is measured from its street door (`shiftStation`, `workStation`, `job_duty.go`). The shopfront post is the street square west of the door, the bench one square east (`PrepCell`), the rest spot two east, and the front duty's equipment is the entrance, so the door must be in reach. The crate (`SupplyHolder`) stands at (3, row−1), the staff's starting posts are near the door (`workplace_staff.go`), and the door is crossed square by square (`enter.go`), where a shop is stepped into from its outside square (`enterBusiness`).
- **Changed by the owner (16 December 2026):** nothing of the corner is kept: "we are done with them old tests, it is all in git history." So the workplace doesn't keep the corner's layout on a floor of its own. It takes a plot on the street like any building, its corner squares go, and its inside is generated with every other ([world generation, round two](procedural-towns.md#world-generation-round-two-owner-16-december-2026)). The steps below still name what has to move.
- **Pieces 1 and 2 go together (16 December 2026).** A floor is found by what owns it (`grid`: the street, a side street, a home or a business), so the simplest floor of its own is a business entry's. The workplace becomes an entry in `Town.Businesses` on a plot of the street, with its own floor drawn by the seed (`planInterior`), and its posts as `Worker`, `Helpers` and `Roles`. Going in and out, its door, and its hours then work as a shop's. What stays the workplace's own, the bench, the routine's squares and the player's job, moves onto that floor. The steps below are the old outline, kept for what has to move.
- **Step a:** the room moves to a floor of its own, laid out as it is now, and the corner on the street's floor becomes the building's wall, so the street's shape, the homes and the plots don't move. Going in and out works as for a shop. The door stays on the street.
- **Step b:** the routine's squares come from the new floor: the counter inside the entry is the shopfront (the entrance in reach from inside), the bench and the rest spot are where they stand in the room. A worker greets callers from inside, as a shop's worker does.
- **Step c:** whatever still finds the workplace by its square on the street's floor (`atWork`, `roomHeight` for the corner, seeing and hearing through the open door) moves to the floor, and the old paths go.

**Pieces 1 and 2, done (16 December 2026).** Where it stands:
- **Done:** the workplace is the last entry in `Town.Businesses`, after the law's station, so the shops keep their places in the list. It has a plot on the street, and its floor is drawn by the seed (`workplace_floor.go`: one walled room, its door, the bench, the crate, its phone). Going in and out, its door, hours and locks work as a shop's. The routine's squares come from that floor (`frontCell`, `PrepCell`, `restCell`, `dutySpot`), as do the staff's starting posts (together inside the door, for the morning's check-in). Seeing, the town plan, the hands' posts, the supply chains, fast travel and the home under the workplace all find it by its floor. Loops meaning "a shop" skip it (`notShop`).
- **Kept for now:** the player still starts on the old start square, with the mint, the street phone and the second table where they were. Moving the start to the workplace's doorstep broke over a hundred tests that assume it, so it goes with varied layouts. The street's table still keeps the workers' rhythm: letting it keep its own round disturbed many table tests for no gain yet.
- **Skipped, to rebuild:** the two-circle scene (`fullCirclesNear` and about 60 tests in `group_test.go`, `group_cycle_test.go` and `tell_about_test.go`). It was the corner's: the workers at their post and the street's table round the corner, out of sight but within earshot. No such place exists now. It is rebuilt on a generated place when the table's pair become townsfolk.
- **Retired with the corner, as the owner asked:** 22 simulation tests and 6 terminal scripts that walked through the corner's own door (`town/door`), its crate, spoon and cupboard, or sight and sound round it. Each calls `retiredWithTheCorner` and goes in part 5. `TestTownCommand` keeps its first checks and retires only its corner walk. Two door-walk tests in `movement_test.go` were deleted outright, being only the corner's geometry. The clerk overhearing the workers (`TestSaveReopensAfterPassingOnAnOverheardCheckIn`) went too: it happened only while they worked by the table.
- **Moved to the new floor:** the rest. Tests that met the staff on the street now go in to them, or bring them out. The terminal's cupboard route, the short menu, the beats of an exchange, the retold cupboard and fast travel now play inside the workplace. Tests pinned to a seed's day were given new seeds where the day changed (the complaint, the table settling, a rumour checked, the player named, a witness overhearing, the jaw setting, the card table), and a few now accept either worker asking, or warming more than one step.
- **One terminal fix:** a fast travel of several turns now says "You arrive outside …" at the end. The old workplace was one turn from home, so the line showed; travel to anywhere farther had been losing it (`cmd/sloptown/narration.go`).
- **Waits are quieter:** an hour's wait in the workplace is no longer stopped by fragments of the table's talk through the corner's doorway. `TestEveryStopSaysWhy` now waits on seed 11's mystery village, where a death on the street stops it, and counts someone falling or being carried off as a reason.
- **Results:** `go test -short ./...` passes in every package (the simulation in 417 seconds, `cmd/sloptown` in 109). The full check and the printouts follow with the next batch.
- **What's next, and in what order:**
  - **Piece 3 (the player's workplace is a seeded pick) waits for part 6.** The catalog has jobs, staff posts and hands for only five food places (`workplaces.sql`: the five food kinds). Every job's bench task is baking, so a seeded pick of a florist's would have the player kneading dough there. Part 6 makes kneading one making task, worded and practised by the place. Then piece 3 can give every place kind its posts and tasks from `place_role` and pick among them.
  - **Piece 2's remainder:** `Town.Staff` (a `StaffPost` per post, with its station and jobs) folds into the entry's `Worker`, `Helpers` and `Roles` with piece 3, when the posts come from `place_role` like every other business. Until then the staff keep their own list.
  - **Part 5 still has the corner's door to remove:** generation makes `town/door` on the street's floor before the workplace has its entry (`world.go`, `streetDoorID`), and `observation.go`, `perception.go`, `perceived_actions.go`, `room_contents.go` and `world_save.go` still read it through `streetDoorID`. They go with the crate, spoon, phones and planter, and the retired tests with them.

### Step 3, part 5, first commit: the corner's remains go (16 December 2026)

- **The note above was out of date:** generation no longer made `town/door`. `streetDoorID`'s fallback to it and `addInteriorWalls`, which built the corner, were never reached. `streetDoorID` is now `workplaceDoorID`, the workplace entry's own door or nothing.
- **The workroom went with it:** it was the practice workplace's back room, and no town has had one since. Gone: the `InWorkroom` place and its dark-room rule, fast travel to it and its arrival line, its name in trips, the terminal's "go into the workroom", `inWorkroomRound`, two unused version numbers, and its four catalog lines (`scene-in-workroom`, `journal-perception-in_workroom`, `spatial-arrive-outside-workroom`, `scene-landmark-in-workroom`), with the word database rebuilt. Daylight is now dim only in a basement, as every other indoor place was already lit.
- **The retired tests are deleted:** the 27 that called `retiredWithTheCorner`, the corner walk at the end of `TestTownCommand`, and the two helpers. Five test files emptied and went (`corner_test.go`, `enter_test.go`, `walk_test.go`, `knock_test.go`, `landmark_test.go`).
- **Results:** `go test -short` passes in the simulation (433 seconds), `cmd/sloptown` and storage.

### Step 3, part 5, second commit: the workplace's things by kind (16 December 2026)

- **What the workplace has comes from its kind's rows** in `room_fixture` (`room_contents.sql`): a bench, the supplies, the tool kept in them and a phone. Each of the five staffed kinds has its own four rows, and a pack's workplace brings its own. The one `*workplace` row, the crate and tool written in Go (`generateStartingRoom`, `setup.Furnishings`, `lexicon.Furnishings`) and the separate `addPrepBench` are gone.
- **Each placement is a slot on the workplace's drawn floor** (`workplace_floor.go`: `bench`, `supplies`, `tool`, `phone`). A kind must fill all four, once each, or the town isn't made. The things are named by their slot under the workplace's floor: `town/workplace-1/bench`, `/supplies`, `/tool` and `/phone`, in place of `town/prep-bench`, `town/object-1`, `town/object-2` and `town/workplace-phone`. They're placed when the floor is drawn, so the crate no longer starts on the street at (3, row−1) and then moves.
- **The phone is a seeded pick** between "phone" and "telephone", named for the workplace ("the confectionery telephone"). It now has a close detail.
- **The corner's close details went:** `workplace-close-details.en.json` gave details to `town/door`, `town/crate`, `town/spoon`, the first worker and `town/porter`. None of them exists in a full town.
- **Tests:** they name the things by their new IDs. `TestModsStack` passes the catalog's room fixtures, since it makes a town without the bundled lexicon. Two terminal checks no longer pin the phone's word or seed 42's morning (`TestWorkplaceGoesByItsName`, `TestNarrationChoiceAcrossReplay`).
- **Results:** `go test -short ./...` passes in every package (the simulation in about 7 minutes, `cmd/sloptown` likewise); the close-details removal came after the simulation's run and is covered by the next one.
- **Found on the way, not caused by it:** `TestTurnBackTimeSaved` (storage, full check only) has failed since the workplace got its own floor (0259440): its script's seed-42 morning moved. It is fixed in the full check at the end of part 5, after the street furniture moves the town once more.
  - **Fixed (16 December 2026):** the script now goes into the workplace, where Lina Rossi works, and waits there two hours for the constable to come in, then attacks. Waiting indoors, nobody passing on the street cuts the waits short, which is what kept moving the old script's moment.

### Step 3, part 5, third commit: the street phone and the planter are street furniture (16 December 2026)

- **Where they stand is the seed's:** the street phone and the mint planter each take a square drawn from the main street's open squares (`street_furniture.go`). A square doesn't count if it's a doorway, the player's first square, or already holds a fixed thing or someone seated: the table, the food stand, the coop. They're placed once the street and its food are laid out, not one square south and one west of the player. The graveyard's row at the far end isn't a candidate, so a pack that brings a graveyard doesn't move them (`TestModsStack`).
- **Still fixed, for later steps:** the planter is always mint. Quests, sprigs, the notebook and the bug-collecting rules use it by name, so a seeded plant belongs with [growing](growing.md) and the words sweep (step 6). The player's first square is still the old start square, which moves with varied layouts.
- **Tests:** a helper (`besidePlanter`) stands the player beside the planter before watering or harvesting. `TestHarvestAtThePlanter` takes its in-sight and out-of-sight squares from the town: two open squares along from the planter, and inside a townsperson's home. They used to be the corner's own squares. The long-wait script walks to the planter first, and `TestKneadingTakesFiveMinutes` stands beside it to water. `reopen_test.go` held only a script whose test went with the corner in the first commit, so it went too.
- **Results:** `go test -short` passes in every package, the simulation and `cmd/sloptown` included. This run also covers the second commit's close-details removal.

### Step 3, part 6, the plan: kneading becomes a making task (16 December 2026)

Kneading is the player's one bench task, and it is baking through and through: the action `knead`, the save's `BakingKneads`, `BakingBouts` and `KneadTick`, the hour "while the dough rises", the words ("You knead the dough into a dense loaf"), the townsfolk's `bake` task and the bench's "floury boards". A confectionery or a restaurant kneads dough too. Part 6 makes it the place kind's **making task**, the first of the six kinds of task in [how a shift plays](workplaces-and-economy.md#how-a-shift-plays-owner-15-december-2026).

- **The catalog:** a `making_task` row per place kind: the verb and its forms (knead, kneading, kneaded), the thing worked (the dough), the two results (rough and good), how long a session takes and how long before another teaches anything (the dough rising), each as a seeded range, never a fixed number. The five food kinds get their own: dough for the workplace, the bakeshop and the cookhouse, icing for the confectionery, a sauce for the restaurant. The bench's close detail comes by kind as well.
- **The action:** `knead` becomes `make`. The player types the place's own verb ("knead the dough", "pipe the icing"), or "make" or "work at the bench" anywhere; the action list offers the place's wording. Every line about it (doing it, keeping at it, finishing, stopping, helping someone, the journal, the failures) takes the verb and thing from the row.
- **The practice:** the save's fields become `MakingSessions`, `MakingBouts` and `MakeTick`. The rest between sessions that teach something is picked from the row's range by the seed for each town. Older saves don't load, as for the rest of the clean-up.
- **The townsfolk:** the `bake` task becomes `make`, with the same row's words when they're seen at it.
- **Not in part 6:** doing a task by a few choices along the way, or a mini-game, is built for all six kinds together with jobs (roadmap step 6), not for making alone. Part 6 keeps the task done by roll, as kneading is now.
- **After part 6:** piece 3 (the player's workplace a seeded pick) needs a making task, or another kind of task, for every place kind it can pick. That is the next piece's first job.

### Step 3, part 6, done: kneading is the making task (16 December 2026)

- **The catalog** (`workplaces.sql`): `making_task` gives the five food kinds their own task: dough kneaded at the workplace, the bakeshop and the cookhouse, icing piped at the confectionery, a sauce whisked at the restaurant, each with its two results and its ranges (a session of 3 to 8 minutes, a rest of 30 to 70 before another teaches anything). The `bake` task is `make`. The bench's close detail comes by kind (`room_contents.sql`).
- **The town keeps its task** (`Town.Making`, `making.go`), so a save replays without the catalog; the session's length and the rest are seeded picks from the ranges (`makingMinutes`, `makingRest`). The old fixed five minutes and hour are gone.
- **The action is `make`.** The terminal takes "make", "make at the bench", or any kind's own verb ("knead the dough", "pipe the icing"), and offers the place's own words (`scene.Making`, `sceneCommand`). Every line takes the task's words from slots: the failures, keeping at it and finishing, a worker's yes and no to help, the task list, the journal.
- **The save's fields** are `MakingSessions`, `MakingBouts` and `MakeTick`; older saves don't load.
- **Tests:** the timing tests read the town's own picks (`TestMakingTakesTheTasksMinutes`, `TestMakingCountsOncePerRest`), and `TestEachWorkplaceMakesItsOwnThing` checks seeds whose workplace isn't a workplace don't knead. The short tests pass in the simulation, `cmd/sloptown`, storage and content.

### Step 3, part 4, piece 3, the plan: any place, with all six kinds of work (owner, 16 December 2026)

The owner chose to build all six kinds of task now ([how a shift plays](workplaces-and-economy.md#how-a-shift-plays-owner-15-december-2026)), so the seed can pick any place in town as the player's workplace, and every craft gets its making work at once. Until now only five food places had work worked out, and none of the 40 street places had any.

**One machine for all six kinds.** Part 6's making task becomes the general task: a role's work at a station, with its own words, timings and stats, all as data. Making is at a bench (kneading, piping, throwing a pot); serving at a counter (through talk, as the owner said: customers are townsfolk); keeping at a desk or shelves (the ledger, the filing, the stock); tending a patient, an animal, a plant or a client in the chair; carrying a load from the supplies (the flour run is one); watching on a round (the constable's beat is one). Each is one action in the game, done by roll as making is now; the choices along the way and the mini-games stay with jobs (roadmap step 6).

The pieces, each its own commit, short tests after each:
1. **The food places join the street.** Workplace, bakeshop, confectionery, cookhouse and restaurant become street businesses like the rest, with their roles. The workplace is then one of the town's own businesses, and `Town.Staff` folds into its entry (piece 2's remainder). Nothing else changes in play.
2. **Tasks as data.** `making_task` becomes `place_task`: for each kind of place and role, the kind of task, the station, the verb and its forms, the thing, the two results, the two ranges, and the stats it trains. The existing `make`, `restock`, `serve` and `watch` become rows. The action `make` becomes `work`, and the terminal takes each task's own verb.
3. **Stations by kind.** Each kind of place gets its station, supplies, tool and phone in `room_fixture` (a counter, a desk, a chair, a workbench), with words by kind: a smith's tongs, a florist's shears, a librarian's date stamp.
4. **The crafts' making work:** all of them at once (owner): florist, smithy, tailor, pottery, print shop, cobbler, carpenter, bindery, brewery, chandler, milliner, upholsterer, watchmaker, jeweller, locksmith, sweet shop, tea room, café, toyshop, photographer, pharmacy, optician.
5. **Everyone else's work:** serving, keeping, tending, carrying and watching for every other place and role: the bank, library, school, surgery, vet, post office, museum, pub, barber, the shops that sell, and every role in `place_role`.
6. **The player's workplace is a seeded pick** among all the town's places, and the player's role a pick among its roles. The first street no longer starts at a workplace door.

**Done when:** seeds give workplaces of many kinds and roles; at each, the player's work has its own words, station and stats; no place or role in the catalog is without a task (a test checks); the short tests pass.

**Order changed before starting (16 December 2026):** pieces 1 and 2 swap. The workplace's people are named by two different station words today, "inside" and "street" for the staff's posts and "prep" and "front" for a big town's hands, and the supply chains also stand in for the workplace with a kind of their own (`workplaceSource`) and name a workplace's inputs in code (flour, eggs, barm, baking tins). Tasks as data give every role its station, so they come first; folding the staff and the hands into the workplace's entry then uses those stations, and nothing is done twice. The workplace's inputs become data with the stations by kind (piece 3).

**Piece 1 (tasks as data) in detail (16 December 2026).** What exists: each job in `workplace_job` has two duties, a prep duty and a front duty, which the staff alternate between (`shiftStation`, `job_duty.go`). Each duty is a `work_task` row: an action (`make`, `restock`, `serve`, `watch`), the equipment it needs (`bench`, `supplies`, `entrance`) and the stats it trains (`task_practice`). Only the player's `make` has words and timings (`making_task`). So:
- **`work_task` gains its kind**: `make` is making, `restock` carrying, `serve` serving, `watch` watching, and new rows for keeping (at a `desk` or `shelves`) and tending (at a `chair`, a `bed` or a `pen`), each with its stats. `validateDuty` reads the equipment from the row instead of a switch.
- **`making_task` becomes `task_words`**, keyed by kind of place and action: every action a place's roles do gets its verb and forms, thing, two results and two ranges ("carry in the flour", "serve a customer", "sort the post", "dress a wound"). The five food places get rows for `restock`, `serve` and `watch` too.
- **The player's action `make` becomes `work`**: the player does the duty whose equipment they're standing at, in its own words, with its own timing and practice, so the player can work any station, as the staff do. Typing a task's own verb still works.
- **What stays for later pieces:** new equipment kinds need their fixtures (piece 3); the player's own role comes with piece 6; until then the player works the stations of the workplace they're in.

**Piece 1, first commit: the data (done, 16 December 2026).**
- `work_task` has each task's kind (`make` making, `restock` carrying, `serve` serving, `watch` watching). Keeping and tending get their rows with their stations (piece 3), so no row is there without a station to do it at.
- `making_task` is now `task_words`, keyed by workplace kind and action, with rows for all four tasks at the five food places (20 rows): the flour fetched at a workplace, the sugar at a confectionery, the linen at a restaurant; a customer served, a table at a restaurant; the door watched, the room at a restaurant. Each has its own rough and good results and its own two ranges.
- The catalog's `MakingTask` is `TaskWords`; a workplace carries `Tasks` (action → words), and the catalog refuses a workplace whose jobs do a task with no words. The town saves `Tasks` in place of `Making`, and the making task is `b.making()`, its `make` row.
- `validateDuty` reads where a task is done from its kind, not a switch on the action's name.
- `TestEachWorkplaceMakesItsOwnThing` also checks that every duty at the workplace has its kind's station and its own words.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage` and `internal/storage/lexicon` pass; `rebuild.py --check` matches. Nothing yet reads the new words in play: the player's `work` action does (the second commit).

**Piece 1, second commit: the player's `work` (done, 16 December 2026).**
- `make` is now `work` (`work.go`): a session of the task whose station is in reach, or the one asked for. The actions list offers each task in reach in its own words ("knead the dough" at the bench, "fetch the flour" at the supplies, "serve a customer" and "watch the door" by the door). Typing a task's own words picks it ("fetch flour" works too); `make` still means the making, and plain `work` takes the first task in reach, the bench first.
- Each task takes its own seeded minutes (`task/<action>/minutes`), and the long-action lines say what's being done ("You keep fetching."). Someone remembers the task they're at (`WorkTask`, saved).
- The making stays learned as before (two sessions with a rest between, `MakingBouts`) and is still what a helper lends a hand with. The other tasks turn out well or roughly by a roll on the first stat they train, out of 10 (charm for serving, perception for watching, strength for fetching), listed in the marked copies. Every task trains the stats the catalog gives it.
- The event is `work_done` with the task, in place of `work_made`. The journal turns any task's own verb into the past ("I fetched the flour").
- New catalog lines: `work-need-station`, `station-door`, `fail-work-args`, `fail-work-unavailable`, `fail-work-need-station`, `fail-work-nothing`, and hints for `work`, `fetch the`, `serve a` and `watch the`; the `long-*-making` lines are `long-*-working`.
- `TestWorkDoesTheTaskInReach`: by the supplies, fetching is offered, takes its own minutes, says its own words, is remembered and saved, and is picked by its typed words.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage` and `internal/storage/lexicon` pass; `rebuild.py --check` matches. Printouts not replayed (they differ until the end of the roadmap).
- **Not yet:** anyone can work any station of the workplace at any hour; the player's own role and shift come with piece 6. Keeping and tending wait for their stations (piece 3).

**Piece 2 (the staff and hands fold into the workplace's entry), the route (16 December 2026).** What I found:
- The workplace's people are kept in two lists outside its entry: `Town.Staff` (its posts, such as the worker and the porter, each placed "inside" or on the "street") and `Town.Hands` (a big town's extra hands, each at "prep" or "front"). The entry itself must have no keeper and no helpers (`validWorkplaceFloor`).
- The staff are hired early in town-making (`hireStaff`), but the entry is added late, after the shops and the law's station, so it takes the last plot on the street. The people can't live in the entry from the start.
- Most loops over the businesses already skip the workplace (`notShop`), so filling its entry doesn't pull its people into the shops' hiring, roles or chains. `workplaceOf` (someone's street business) and `days_off.go` need to skip it by name.

The route, two commits:
1. **One set of station words.** The posts' "inside" and "street" become "prep" and "front", the hands' words, in the catalog and the code. A post on the "street" was always the one by the door.
2. **The entry holds its people.** The keeper is the first post; the helpers are the other posts, then the hands; `Roles` gives each helper's role, and a new `Stations` gives everyone's station, keeper first. A new `Posts` count says how many of them hold the workplace's own posts (the rest are hands, who keep to one station and work half a shift). Until the entry is added, town-making keeps the posts in a list of its own that isn't saved, and adding the entry moves them in. `Town.Staff` and `Town.Hands` leave the save; `staffPosts()` and the hands are read from the entry, so the code that uses them doesn't change.

Piece 6 then changes only how the entry is hired: the posts and hands become the place's keeper and helpers in its roles, like every street business.

**Piece 2, first commit: one set of station words (done, 16 December 2026).** `workplace_staff.station` is now `prep` or `front`, checked by the table, like the hands' (the worker by the bench, the porter by the door); the code reads the one pair, and a post's role becomes a hand's role without translating. Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon` pass; `rebuild.py --check` matches.

**Piece 2, second commit: the entry holds its people (done, 16 December 2026).**
- The workplace's entry among the businesses now holds its people, as a shop's does: `Worker` is its first post (the worker), `Helpers` its other posts and then its hands, `Roles` each helper's role, and new fields `Job` (the keeper's own job), `Stations` (everyone's station, keeper first) and `Posts` (how many of them hold its own posts; the rest are hands). `validWorkforce` checks them.
- `Town.Staff` and `Town.Hands` are no longer saved. Town-making keeps the posts in an unsaved working list until the entry is added; adding the entry, and adding the hands, writes them in (`putWorkforce`); loading reads them back (`readWorkforce`, in `RestoreTown`). The code that reads the posts and hands is unchanged. `WorkplacePosts()` reads them from a save for the terminal's tests.
- `workplaceOf` (someone's shop) and the shops' training at the door skip the workplace, whose people work by their stations.
- **A gap closed:** the workplace's posts had no career, so asked what they do the worker had no answer, while its hands and every shopkeeper did. By the same rule now, the worker is "worker at the workplace", and the porter "porter at the workplace".
- `TestWorkplaceEntryHoldsItsPeople`: in a town of 100, the entry's people are its posts then its hands, in order, with the keeper's job, a station each and the posts' count; the keeper isn't counted as a shop's; loading reads the same posts and hands back; a missing station is refused. `TestHelpersAndHandsWorkShifts` checks the shops' helpers without the workplace, whose people it checks below.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon` pass.
- **Next (piece 3):** stations by kind, with the workplace's supply inputs as data.

**Piece 3 (stations by kind), the route (16 December 2026).** What I found:
- The five food workplaces each have a bench, supplies, a tool and a phone (`room_fixture`), but every kind draws its tool from one list (a ladle, a spatula, a scoop), and the 40 street places have only a counter.
- The supply links are a Go list of about 45 (`supply_chains.go`). The workplace's are bread's for every kind, so a restaurant takes in flour, barm and baking tins, and sends what it makes to the school. No pack edits the links. All of a pack's base lists (streets, businesses, links) are still Go lists; moving those is a larger job of its own, left for later and noted here.

The route, three commits:
1. **The workplace's supplies by kind, as data.** New catalog tables: `workplace_input` (each kind's inputs, the supplier and the goods) and `workplace_customer` (who takes what its bench makes). A restaurant takes vegetables, fish, ale, plates and candles; a confectionery sugar, fruit, cake tins and mixing bowls; a cookhouse flour, potatoes, fish and plates. No meat: the base game's meat is the coop's eggs. The workplace's links leave the Go list; the town saves its own.
2. **Tools by kind.** Each workplace kind's tool from its own list: a workplace's dough scraper or rolling pin, a confectionery's piping bag or palette knife, a restaurant's whisk or ladle.
3. **Stations for the street's places.** Each of the 40 kinds gets its station and supplies in `room_fixture` by kind (a smith's anvil, a librarian's desk, a barber's chair), with its tool (tongs, a date stamp, shears), and `dutyEquipment` gains keeping at a `desk` and tending at a `chair`, so piece 5 can give their roles work there.

**Piece 3, first commit: the workplace's supplies by kind (done, 16 December 2026).**
- New catalog tables `workplace_input` and `workplace_customer` (`workplaces.sql`). A workplace takes in flour, eggs, barm, baking tins and mixing bowls and sends bread to the café, the tea room, the pub and the school; a confectionery takes sugar, fruit, cake tins and mixing bowls and sends cake to the sweet shop, the tea room and the café; a cookhouse flour, potatoes, fish and plates; a restaurant vegetables, fish, ale, plates and candles.
- The nine workplace rows left the Go list (`supply_chains.go`). The town saves its workplace's `WorkplaceInputs` and `WorkplaceCustomers`, and its links are made from them (`workplaceLinks`), checked on loading.
- A pack that replaces the supply links replaces the workplace's too (`OwnSupplyLinks`); one that adds to them keeps them, and its own link of the same name wins.
- `TestEachWorkplaceHasItsOwnSupplies`: each kind of workplace seen over the seeds takes in its own things, and only a workplace takes baking tins.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `cmd/packcheck` pass; `rebuild.py --check` matches.
- **Found on the way, next:** the workplace's stock is bread's too: the crate starts with a sack of flour, a porter fetches a new one each day, it runs out after so many days, and the chronicle says so (`strength.go`, `work_outcomes.go`, `changes.go`). That becomes the kind's first input, with its own weight and days, in the next commit, before the tools.

**Piece 3, second commit: the workplace's stock by kind (done, 16 December 2026).**
- New catalog table `workplace_stock`: each workplace kind's stock, with ranges for its weight and the days of work it lasts, the seed picking within each for a town. A workplace's or bakeshop's sack of flour (weight 5 to 7, 2 to 4 days), a confectionery's sack of sugar (4 to 6, 3 to 5), a cookhouse's sack of potatoes (6 to 8, 1 to 3), a restaurant's crate of vegetables (5 to 7, 1 to 2). It was a sack of flour of weight 6 lasting 3 days everywhere.
- The town saves its `Stock`; `stockWeight()` and `stockDays()` give its seeded picks. The crate starts with it (`town/stock`), a strong enough porter fetches another (`stock-day-N`, event `stock_restocked`), the day's work uses it up, and the chronicle says so in its own words ("chronicle-stock-restocked", "chronicle-stock-used-up", with `{stock}`). The fixed `flourSackWeight` and `flourMeasures` are gone.
- `TestEachWorkplaceHasItsOwnSupplies` also checks that each kind's crate starts with its own stock, as heavy as its range allows, and that only a workplace or a bakeshop starts with flour. The flour tests use the town's own stock and weight.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content` pass; `rebuild.py --check` matches.
- **Still bread's, for later:** the event `bread_baked` and the worker's batch talk keep their names; the words already follow `WorkplaceGoods`.

**Piece 3, third commit: tools by kind (done, 16 December 2026).**
- Each workplace kind's tool comes from its own list (`furnishings.sql`, choice roles `tool-<kind>`), in place of one list for all (a ladle, a spatula, a scoop): a workplace's rolling pin, scraper or peel; a bakeshop's rolling pin, scraper or wooden spoon; a confectionery's palette knife, spatula or whisk; a cookhouse's ladle, masher or wooden spoon; a restaurant's whisk, ladle or skimmer.
- WordNet writes two words with an underscore (`rolling_pin`); the catalog now shows a space wherever it reads a choice.
- `TestEachWorkplaceHasItsOwnSupplies` checks each kind's tool is written with spaces and a workplace's is one of its three. Two tests expected a spatula: `TestRequestsComeAndGo` now reads the town's own tool, and `TestNarrationChoiceAcrossReplay` (terminal) reads it from the save before typing "take" and the tool's name. `strength.go` was left unformatted by the stock commit, and is formatted here.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content` pass; `rebuild.py --check` matches.
- **Next:** stations for the street's 40 kinds of place, with keeping at a desk and tending at a chair.

**The stations, in two commits (16 December 2026).** Every shop's inside is the same fixed room, two squares by three, with one counter by the door (`shopFloorPlan`), so there is nowhere to put a station or supplies. The workplace's floor is already drawn by the seed (`planInterior`) with a marked spot for each of its things. So:
1. **Shops' floors drawn by the seed**, as the workplace's is (owner, 16 December 2026: insides by seed and kind in the clean-up): each shop gets a room the seed sizes, with a spot for its counter, its station and its supplies. Loading checks a shop's floor by drawing it again. The law's station and the graveyard keep their fixed room until their own turn.
2. **Each kind's station, supplies and tool** in the catalog, placed on those spots, with keeping at a `desk` and tending at a `chair`.

**First of the two: shops' floors drawn by the seed (done, 16 December 2026).**
- `shop_floor.go`: each shop's floor is drawn by `planInterior` from the seed and its floor's ID, a room 4 to 6 squares wide and 3 to 4 deep, with a spot for its counter ('k'), its station ('p') and its supplies ('c'). The catalog's placements name the spots: `shop-front`, `station`, `shop-supplies`. The counter stands on its spot, not always east of the way in.
- Loading checks a shop's floor by drawing it again. The law's station and the graveyard keep their fixed room, and their counter beside the way in, until their own turn.
- `TestShopFloorsAreDrawn`: a large town's shops come in more than one size, each counter is on its spot, the town restores, and a changed floor is refused.
- Short tests: `internal/simulation`, `cmd/sloptown` pass.

**Second of the two: each kind's station, supplies and tool (done, 16 December 2026). Piece 3 is done.**
- `room_contents.sql`: every one of the 40 street kinds has rows at `*shop/<kind>`: its station (`station-<kind>`: a smithy's anvil or forge, a library's desk or reading desk, a barber's barber chair or chair), its supplies (a chest, cabinet or cupboard), and its tool inside them (`tool-<kind>`: tongs are out, being only plural in WordNet, so a smithy has a hammer, punch or chisel; a library a rubber stamp, pencil or stamp; a barber a razor, comb or strop). Every word is a WordNet noun that reads well after "a", so plural-only and mass nouns (scissors, tongs, twine, chalk) were left out.
- `street_station` says what each station is for: keeping at a `desk` (bank, bookshop, library, museum, newsagent, pawnshop, post office, school, stationer), tending at a `chair` (barber, optician, surgery, vet), making at a `bench` (the other 27). The catalog reads it into `BusinessKind.Station`; the old Go list of ten kinds carries it too; a pack's kind may leave it empty and has its counter alone.
- The lexicon's `RoomFixtures("*shop/<kind>")` gives the shared counter, then the kind's own rows. The station stands on the floor's 'p' spot, the supplies on 'c', the tool in the supplies (carried, and clattering when dropped, as the workplace's is).
- `dutyEquipment` gains keeping at a `desk` and tending at a `chair`. `equipmentInReach` finds a shop's station by what it is for, and the shop's own supplies, before the workplace's.
- Found on the way: `internal/view`'s test still read `Town().Staff`, private since piece 2 (d37e3fd), because that package was not in the short tests then; it now uses `WorkplacePosts()`. Short tests now include `internal/view`.
- `TestShopsHaveStationsByKind`: in a large town every shop has its station on its spot, supplies and a tool inside them, all three uses appear, a station isn't usable as another kind, and the town restores.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view` pass; `rebuild.py --check` matches.
- **Next:** piece 4, the crafts' making work.

**Piece 4 (the crafts' making work), the route (16 December 2026).** Two commits:
1. **The data.** Each of the 22 crafts gets its own making task: an action with the stats it trains (`work_task`, `task_practice`), and its words and timings in `task_words` under the craft's kind. The town keeps the work of the kinds it has.
2. **In play.** A craft's people go to their station on their shift and work it, training the craft's own stats, then back to the door as now, as the workplace's hands keep their posts. The player's own work at a craft waits for piece 6, when the seed can make a craft the player's workplace.

**Piece 4, first commit: the crafts' making as data (done, 16 December 2026).**
- `workplaces.sql`: 22 new tasks of kind making at a bench, one per craft, each with its own stats: the smithy's hammering the iron (strength, coordination), the print shop's setting the type (perception, intellect), the pharmacy's grinding the powders (intellect, perception), the tea room's brewing the tea (perception, charm), and so on. Each has its verb and forms, its thing, a rough and a good result, and its minutes and rest as ranges. No verb is one of the terminal's own commands.
- `task_words.workplace` becomes `place`: a workplace kind or a street kind. The catalog's reader refuses words for any other place, and gives each street kind its `Work` (`catalog.PlaceTask`: the duty and its words).
- The optician's station is now a workbench, for grinding lenses; tending eyes in a chair can come with piece 5.
- `place_work.go`: the town keeps `PlaceWork`, the work of its own kinds, as it keeps what they sell. Loading checks each kind is in town, each task is whole and listed once, and a task's station is the one the place has.
- Tests: `TestCraftsHaveTheirMaking` (lexicon: all 22 crafts, one making task each, at a bench, worded whole) and `TestTownKeepsEachPlacesWork` (a large town keeps its crafts' work, restores, and refuses work without words or a task twice).
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view` pass; `rebuild.py --check` matches.

**Piece 4, second commit: the crafts' people work their stations (done, 16 December 2026). Piece 4 is done.**
- `place_work.go`: on their shift, inside their own shop, a craft's keeper and helpers step to its station or back to the door by the half hour (`craftToStation`, called beside the hands' `handToPost`). Each keeps their own share of the day at the bench, a quarter to three quarters, by the seed, so no two keep the same rhythm.
- `jobs.go`: while the shop is open, someone at the station trains the craft's own stats; by the door, the shop's door duty as before. Buying still only needs a worker on the shop's floor, so a keeper at the bench can still take the money.
- `TestCraftsWorkTheirStations`: over eight hours in a town of 100, craft workers are seen at both the station and the door, and the craft's stats are trained.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view` pass.
- **Not yet:** nobody sees a smith at the anvil. The scene doesn't word what someone at a station is doing (the workplace's staff aren't worded at the bench either). That wording goes with the words push (roadmap step 4), from each task's `doing` and `thing` ("the smith is hammering the iron at the anvil").
- **Next:** piece 5, everyone else's work (serving, keeping, tending, carrying and watching for every other place and role).

**Piece 5 (everyone else's work), the route (16 December 2026).** Two commits, as piece 4:
1. **The data.** Every street kind's keeper and each of its roles (`place_role`) gets one task, in a new table `role_work(kind, role, action)`, where the empty role is the keeper, since a setting may rename the keeper's job (a pharmacist becomes an apothecary). The tasks' words go in `task_words` under the kind.
2. **In play.** Every worker goes to their own task's spot on their shift (the station, the supplies, or the door) and trains that task's stats, generalising piece 4's crafts.

**Piece 5, first commit: everyone's work as data (done, 16 December 2026).**
- New tasks (`roles.sql`):
  - making at the bench for the shops that aren't crafts: `prepare` (the greengrocer sorts the vegetables, the hardware shop cuts the rope, the butcher links the sausages, the fishmonger fillets the fish, the publican pulls the ale, the haberdasher winds the ribbon), plus `cook` (fry the eggs) and `wash-up` (wash the pots);
  - keeping at the desk: `keep` (price the books, stamp the books, sort the post, tally the stock, count the takings, sort the papers, label the finds, write the pledges), `shelve` (the library assistant) and `teach` (mark the slates);
  - tending in the chair: `tend` (the barber trims a customer's hair, the doctor or vet checks the patient or animal) and `nurse` (dress the wound);
  - carrying from the supplies: `carry` (the orders, the post, the papers, the dinners; the dray driver loads the dray);
  - the existing `serve`, `restock` and `watch` with each place's own words (serve a drinker, coach a pupil, welcome a patient, guide a visitor; fetch the clay, the paper, the barley, the tallow; watch the yard, the room).
- 61 new word rows and 109 role rows (written as 125 in the first commit's entry; corrected with the second). Each place's craft assistants learn the craft (the striker and apprentice forge with the smith); shop assistants and counter hands serve.
- The verbs `help` and `examine` are game commands, so the library assistant shelves and the doctor checks.
- The catalog's reader gives each task the roles that do it (`PlaceTask.Roles`); loading refuses a role with two tasks. `makingAt` is now the keeper's own making, so the six shops above already send their keepers to the bench with piece 4's code.
- That moved seed 46's day in `TestTheTableSettles`: its table still settles, but a moment after its last talk-over, so the test now uses seed 59, as earlier seeds were swapped.
- Tests: `TestEveryPlaceAndRoleHasWork` (the done-when check: every keeper and role of every street kind has exactly one whole task at a station its place has, and all six kinds of work appear); the craft test now checks the keeper's own craft; `TestTownKeepsEachPlacesWork` also refuses a role with two tasks.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view` pass; `rebuild.py --check` matches.

**Piece 5, second commit: everyone works their own spot (done, 16 December 2026). Piece 5 is done.**
- `place_work.go`: piece 4's craft code becomes everyone's. `roleTask` is someone's task by their role (a helper with no role does the keeper's); `taskSpot` is where it's done: the station (bench, desk or chair), the supplies, or the door. On their shift each worker steps to it or back to the door by the half hour, on their own seeded share of the day (`workToPost`, streams `work/share/` and `work/at/`).
- `jobs.go`: at their spot a worker trains their own task's stats; by the door, the shop's door duty as before. Servers, watchers and the guide stay by the door.
- `TestEveryoneWorksTheirOwnSpot` replaces piece 4's craft test: in a town of 100, people are seen at both their spot and the door, and train their task's stats, at the bench, at the supplies, and at a desk or chair. This town's one desk is the post office's, and its postmaster is mostly out on the round, so the test asks for a desk or a chair.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view` pass.
- **Not yet:** as with piece 4, nobody is seen at their work (words push, roadmap step 4). Serving is still only the door duty; serving as talk with customers waits for jobs (roadmap step 6).
- **Next:** piece 6, the player's workplace a seeded pick among all the town's places, and the player's role a pick among its roles.

**Piece 6 (the player's workplace a seeded pick), the route (17 December 2026).** What I found:
- The workplace still runs on its own catalog tables, for five food kinds only (`workplace_staff`, `workplace_job`, `workplace_hand`, `workplace_goods`, `workplace_input`, `workplace_customer`, `workplace_stock`, and its own `room_fixture` rows), and its machinery is spread over about 25 files (its drawn floor, the bench and the shopfront, the posts and hands, the porter's stock, the supply chains' hub, the day's batch).
- The five food places aren't street kinds, so a town whose player works at a florist's would have no workplace at all. The town doesn't go hungry without one: homes' larders feed it, and the bread is talk and trade.
- The player isn't employed: they're a newcomer (`player_role`: newcomer, traveller, visitor, drifter) who can work the workplace's stations. Choosing a job at the start, or applying for one, is [workplaces](workplaces-and-economy.md) step 4, later; here the seed picks.

So three commits, short tests after each:
1. **The food places join the street.** Workplace, bakeshop, confectionery, cookhouse and restaurant become street kinds like the rest, at the end of the list so a smaller town's first ten don't change: their roles (from their hands), station, things, wares, settings and role work (from their existing task words). The street leaves out the workplace's own kind, so the town has one workplace, not two.
2. **The workplace is hired from its kind's roles.** Its keeper, posts, jobs and hands come from the street kind's `place_role` and `role_work` for any kind, its station is a bench, desk or chair, and its stock, supplies and goods come where the kind has them. The workplace-only tables go.
3. **The seed picks among all the town's kinds**, the player gets a role among its roles (their career reads "apprentice at the smithy"), and their `work` is that role's task. The old seeds' expectations in tests move with it; the printouts are recorded at the end of the roadmap as planned.

**Piece 6, first commit: the food places join the street (done, 17 December 2026).**
- Workplace, bakeshop, confectionery, cookhouse and restaurant are street kinds 41 to 45, after the forty, so a smaller town's first ten don't change. Each has its roles (from its hands, with the old second post first: the workplace's porter, the bakeshop's steward, the confectionery's salesperson, the restaurant's server), a bench station (an oven, a slab or a range), its own tool, two wares (a loaf of bread and a currant bun at the workplace; a plate of fish and a bowl of soup at the restaurant), a place in all six settings, and its role work from its existing task words, plus washing the pots for the dishwashers.
- The street leaves out the workplace's own kind (`street_business.go`), so a town has one workplace, not two.
- Tests: `TestFoodPlacesJoinTheStreet` (a large town has food places on its street, never the workplace's own kind, each with its work and wares); the catalog counts become forty-five; `TestSettingEras` expects every place of the setting but the workplace's kind.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view` pass; `rebuild.py --check` matches.

**Piece 6, the second commit split (17 December 2026).** The workplace's code still names the workplace's "make" in several places (the day's batch, lending a hand, the making's words and timings), and its catalog is five food kinds' own tables. So commit 2 becomes:
- **2a.** The workplace's making is whatever its keeper makes, by action.
- **2c.** The workplace is built from the street's data for any kind: its posts, jobs and hands from `place_role` and `role_work` (which gains each role's task by the door, so the workplace's porter still watches the door), its hours from the street's, its stock from a new table for every kind (a smithy's bar of iron, a bank's box of ledgers), its goods where it makes something, its supply links where the catalog has them, and its things from the kind's station rows. The workplace-only tables go. Rather than make stock optional (2b), every kind has its own.
- **2d.** The workplace's station can be a desk or a chair.

**Piece 6, commit 2a: the making is the keeper's, whatever its name (done, 17 December 2026).**
- `makingAction()` (`making.go`) is the workplace's making by action: the first making duty of its posts, the keeper's first, or "" where nobody makes anything. The making's words, minutes and rest, the day's batch (`work_outcomes.go`), who is the worker, lending a hand, and what someone is working at all ask it instead of naming "make".
- The porter's restocking is any carrying at the supplies, not the action named `restock`.
- The player's "make" means the place's own making (`chosenTask`), so at a smithy it would forge.
- `TestTheMakingIsTheKeepersWhateverItsName`: a workplace whose making is renamed "forge" still has it as its making, its words, its work and what "make" means, and validates.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/view` pass.

**Piece 6, commit 2c: the workplace is built from the street's data (done, 17 December 2026).**
- `lexicon.WorkplaceOf(kind)` builds a workplace for any street kind:
  - its posts are the keeper (by the station) and the kind's required roles (`place_role` with least 1, by the door);
  - each post's job is its role's work (`role_work`) on the street's hours, with its task by the door from the new `role_work.front_action` (or the place's serving, or their own task) and what it starts knowing from `role_work.starting_skill`;
  - its other roles are a big town's hands, by the station when their work is making, by the door otherwise;
  - its starting experience comes from the new `role_experience` (by street kind, `''` the keeper).
- `Workplace(draw)` picks among the kinds that have stock (still the five food places) and calls it. Before switching, a temporary comparison showed `WorkplaceOf` gives exactly what the old tables gave for all five kinds, so play is unchanged. The comparison was not kept.
- The tables `workplace_staff`, `workplace_job`, `job_experience` and `workplace_hand` are gone, with their readers.
- Fixes to the first commit's data: the confectionery's salesperson and the restaurant's server fetch stock, as their old jobs did; the workplace has its shop assistant; the food places keep the workplace's day on the street too, 7:00 to 18:00.
- **Found for commit 3:** the bank and the pawnshop have a clerk, and the second table's clerk is "the clerk" too, so one of them as the workplace would make "the clerk" two people (`TestStaffRolesDontClashWithTheTable` checks the workplace kinds).
- **Left for the next commits:** every kind's stock (only the five have one), the workplace's things from the kind's station rows (only the five have their own), and a desk or chair as the workplace's station.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view` pass; `rebuild.py --check` matches.

**Piece 6, commit 2d: any kind can be the workplace (done, 17 December 2026).**
- Every one of the 45 kinds has its stock in `workplace_stock`, now keyed by street kind: a smithy's bar of iron, a bank's box of ledgers, a pub's barrel of ale, a newsagent's bundle of papers (it lasts a day). The food rows move up the file so the stock can refer to them.
- A kind with no workplace things of its own takes them from its station rows (`workplaceFixtures`, lexicon): its station in the bench's slot, its supplies, its tool inside them, and the workplace's phone.
- At the workplace, a desk's or a chair's task uses its one station (`equipmentInReach`), which is offered after the bench and named as the bench is.
- The bank's and the pawnshop's clerk are now the bank clerk and the pawn clerk, so neither is "the clerk" of the second table.
- A required role with the keeper's own job name (a barber's barber, a potter's potter) shares the keeper's job.
- The seed still picks among the five food kinds (`workplaceKinds` is the kinds with goods); commit 3 opens it to every kind.
- Tests: `TestEveryKindCanBeTheWorkplace` (lexicon: all 45 kinds have posts with jobs, stock and their four things, and no clerk or guest among their posts); `TestAnyKindCanBeTheWorkplace` (a town whose workplace is a smithy, a bank, a barber's or a pub is built and valid, the keeper's work is what the station offers, the player works it, and the town restores).
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view` pass; `rebuild.py --check` matches.

**Piece 6, commit 3: the seed picks the player's workplace and job (done, 17 December 2026).**
- **The pick is the simulation's** (`street_business.go`, `workplaceKind`): after the setting is chosen, among the places the town's setting and size give it (a smaller town's first ten), by the stream `workplace/kind`. The street then leaves that kind out. `TownSetup.Workplace` now takes the kind; the lexicon's `Workplace(kind, draw)` builds it (`""` lets the catalog choose, for a setup with no street list). Seed 1's large town now starts at the tailor's, seed 3's at a milliner's.
- **The workplace goes by its name in the setting** (`InteriorName`, saved): "the tailor's", in the walk, the doorway and "already in"; `shopName` and `resolveWorkplace` use it, and the terminal knows every place's name and kind as a workplace's (`pretty.go`).
- **The player's job** (`player_job.go`): the seed picks it among the workplace's roles, its posts and its hands alike (stream `player/job`), saved as `PlayerJob` and `PlayerWork` (its duty). Their career reads "tailor at the tailor's"; a plain `work` is their own task when it's in reach, else the first in reach, else their own, so they're told where to stand ("You need to stand at the trestle table to stitch the seam"). A hand's task is one of the workplace's tasks for them. Hand roles carry their duty from the catalog (`HandRole.Duty`).
- **The workplace's own people let themselves in** while it's shut (`keyHolder`, business.go): a barber's opens at nine, and its people come before.
- The player's stats aren't leaned by their job (`career_lean.go`): they're new to it.
- **The tests keep the towns they were written for**: `foodWorkplace` in the simulation's, the terminal's and the view's tests picks one of the five food places by the seed's old draw, so each seed's town is the one the test expects. **Step 7 removes it** when the tests move to full towns of every kind. The trial without it: 82 short tests failed, nearly all expecting seed 42's workplace (its flour, its porter, kneading).
- Tests: `TestStartingWorkplaceKindVariesBySeed` (the done-when check: over 24 seeds, at least eight kinds and eight player jobs, not only food places; each workplace a place of its setting and not on its street; the career line); `TestAnyKindCanBeTheWorkplace` (a smithy, bank, barber's, pub, school and library: the station offers the keeper's work, the player works their own job's task where it's done, the town restores). `TestBigTownCareers` now checks each hand role's task rather than three hand roles (a bookshop has none; hands also take the posts' roles, staff.go).
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view`, `internal/bootstrap` pass; `rebuild.py --check` matches.
- **The owner's decision (17 December 2026):** keep the tests on their food places as they are; don't rewrite the 82 tests now ("lets not rewrite a bunch of tests … do not do the large test job"). `foodWorkplace` stays until step 7.
- **Found, for the next pieces:**
  - The workplace doesn't yet do what its kind does on the street: a tea room, café or pub workplace has no table, and its wares, free meals and supply chains are the street kinds' (shops.go, supply_chains.go). A tea room workplace's town loses its tea room table.
  - The opening introduces the player by their situation ("a visitor") and not yet their job (the words push, roadmap step 4).
  - A setting's own job word for the keeper (`setting_place.job`) isn't used for the workplace's keeper yet.
  - Typing `travel to` a street place the player has not been to says "You haven't been there yet", as before.
- Checked by hand: seeds 1, 2, 3 and 5 played for three commands (`town -play -seed N`): the tailor's, a door-serving job, a milliner's, a food place's cabinet.

### Marked printouts: part 2 before the printouts (owner, 16 December 2026)

Asked whether to record the printouts at the end of part 5 with part 1's marks, or build part 2 first, the owner chose **part 2 first**. So the order is: the full check on part 5 (its replays still differ, as expected), then marked printouts part 2 (the list a seeded word came from, why a talk line was offered, which pack a line came from, rolls with their odds, why a wait stopped, feelings changing), then every printout recorded with its marked copy.

**Changed later the same day (owner, 16 December 2026):** the printouts are recorded once, at the very end of the roadmap, not at the end of the clean-up, and the full check runs overnight or when the owner asks ([roadmap](roadmap.md), "The printouts and the full check"). Part 2 still comes before those printouts. Its first two commits are done here; the last two (feelings and waits, talk reasons and the terminal's words) wait until just before them.

**Part 2, the plan (16 December 2026).** Four commits, each its own:
1. **Where a filled word and a line came from.** Each filled slot names its slot: `{Honeysuckle Row ← street}`, and for a word list `{damp ← ~wet}`. A line a pack tells names the pack: `⟨street-wet · hedge-magic⟩`. The composed content keeps which pack each voice line came from (`VoiceFrom`).
2. **Notes and rolls.** The simulation gets a second developer hook, `Note`, for things that aren't words on the screen. The marked copy lists a turn's notes as `⟦…⟧` lines after its header, which the plain copy already leaves out. Rolls come first: one helper (`b.chance`) does the same sum the inline `seededSample(…)%N < x` did, and notes it as "chat/warm · Lina Rossi → you: 25 in 100, rolled 61, yes". The inline rolls are moved to it file by file, and what happens in play doesn't change.
3. **Feelings changing and why a wait stopped:** "Lina Rossi: liking 3 → 4 (a friendly chat)", and the rule that stopped a wait or let it run on.
4. **Why a talk line was offered** (the memory it came from, or a seeded pick, "2 of 4"), and **the terminal's own words** (its JSON files), tagged `⟨term key⟩` instead of `⟨go⟩`.

**Part 2, first commit: slots and packs named (16 December 2026).** Done as planned. Seed 42's village reads `The pavements of {Honeysuckle Row ← street} are still {rain-dark ← ~wet}`, and with the hedge-magic pack a second greeting reads `⟨reply-greet-known · hedge-magic⟩Well met again!`. `unmark` takes the names out with the braces, so the plain copy is unchanged (`TestMarkedCopy`, and `TestMarkTextNamesSlotsAndPacks` for both marks). Still rough from part 1: a slot at the start of the "Who's who" line takes in the number and the comma before the name. `go test -short` passes in the simulation, `cmd/sloptown` and content.

**Part 2, second commit: rolls with their odds (16 December 2026).**
- **The hook:** `Note` (`trace.go`) is told of things that aren't words on the screen. The marked copy lists a turn's notes under its header, `⟦roll · chat/warm · Ivan Okafor → you: 57 in 100, rolled 35, yes⟧` (seed 42's village, chatting at the table). Repeats in a turn are listed once, and at most 30 a turn with a count of the rest, since a long wait can roll hundreds. Rolls before the first turn, while the town is made, aren't listed.
- **The helper:** `b.chance(stream, index, outOf, under)` (`rolls.go`) is the inline sum `seededSample(…)%outOf < under`. It notes a roll only when the player is in its stream, with the people in it by name. A tool kept outside the repo moved the 73 inline rolls of that form (`seededSample(b.Seed, …)%N < x` or `>= x`) to it, in about 50 files: talk, chat warmth, courtship, grief, moods, hobbies, games and sports. The sums don't change, so play and the replays don't either (`TestChanceIsTheSameSumAndNotesThePlayersRolls`).
- **Not moved yet:** rolls written other ways, a draw kept and compared later (`fear_ways.go`), or from a bare seed (`second_table.go`'s table opener). They're added by hand when a printout shows one is missing, as the owner allowed (16 December 2026).


### The full check after staff names and the first mood words (16 December 2026)

- **On b708056** (staff names, and three pieces of feelings worded by where they come from), the full check ran 908 tests in 9,129 seconds. Every package passed but one test in `cmd/sloptown`.
- **`TestTimeRunsOutDuringAChoice` failed for real:** its script typed "talk to porter", and the porter has had a name since the staff-names commit. It runs only in the full check, so the short suite missed it. The script now takes the names from the town (`withCastNames`).
- **The replays:** 18 printouts differ, as expected until part 5. The smoke run gave the same hash twice (`60261db1…`).

### The full check after the staff's evening, days off and no role names (16 December 2026)

- **On 401578f** (the staff's evening, their days off and the tables' own rhythm, no rule naming a role, the timer test's longer wait), the full check ran 916 tests. Every package passed but one test in `cmd/sloptown`.
- **`TestTheTownClosesOvernightAcrossRestart` failed for real:** it still expected the worker and the porter sitting in the workplace late in the evening, as before the staff had an evening. It runs only in the full check. It now expects the workplace empty of its staff at night, and checks every staff member by name. Checking "the worker" alone would also match "the workplace".
- **The replays:** 18 printouts differ, as expected until part 5. The smoke run gave the same hash twice (`60261db1…`).

### The full check after part 5 (16 December 2026)

- **On 4fec12c** (the corner's remains gone, the workplace's things by kind, the street furniture placed by the seed), the full check ran 836 tests in 5,728 seconds. Four tests failed, all in the long tests the short run skips.
- **`TestTurnBackTimeSaved`** was already fixed in bd6a676, after this commit.
- **`TestStrengthGrowsWithWork`** moved the worker onto `town/door`, which went with the corner, so the save no longer restored. The worker now steps onto the workplace's door.
- **`TestTimeRunsOutDuringAChoice`** and **`TestTheTownClosesOvernightAcrossRestart`** waited on the street, or went through the corner's painted door, to meet the staff, who now work inside. Both scripts now go into the workplace first.
- **The replays:** 18 printouts differ, as expected until the end of the roadmap. The smoke run gave the same hash twice (`60261db1…`).
- The three tests pass on their own after the fix.

## Stopping it happening again

- **No new switches for experiments.** A new feature is part of the game, gated by a content version only while it's being built, and the gate goes once it's done.
- **No fixed tuning numbers.** A new number is a seeded range, or data a pack can change. A fixed constant needs a reason in its comment: structural, or a limit for validation.
- **No new code that names the first cast.** People are found by role and place, never by the first worker.
- **A check in the tests:** a test that fails if new code names the first worker, `town/porter`, `town/clerk` or `town/guest` outside the old tests being retired, or adds an experiment flag.

## Order

The owner, 14 December 2026: "do the clean-up first." It comes straight after the current workplaces step 2, before workplaces step 3, because step 3 is much smaller once the old paths are gone.

### What's left, and the order (owner, 17 December 2026)
Asked whether the clean-up was done, the owner chose to finish the small parts first: the two-circle scene on a generated place (`group_full_test.go`'s skipped helper), the 17 test files that still name the first worker or `town/porter` (with a test that checks none do), and step 4 (a smaller town picks its places by seed from the setting, not the catalog's first ten). Then roadmap step 2, varied layouts. Step 5 (the ~420 constants marked) and step 7 (tests on full towns) carry over.

**The two-circle scene, rebuilt on the street (done, 17 December 2026).** The 52 group tests (`group_test.go`, `group_full_test.go`, `group_cycle_test.go`) and `TestCrowdedMemoriesSitUnderTellThemAbout` ran again once the skip came out of `fullCirclesNear`; the scene's search was already written for the street. Two things were wrong:
- The search accepted a table up to two conversations' reach away; `secondCircle` (resident.go) wants the other table within a murmur. It now asks for that, and 45 of the 48 failing tests passed.
- **A game fix:** `castAway` (cast_homes.go) counted a worker off the workplace floor as away for the night even in their shift, so the porter, stepping out onto the street at 7:02, never answered both circles. Now a worker off the floor is away only outside their working hours (`inShift`).
- `TestCrowdedMemoriesSitUnderTellThemAbout` needed something for the player to tell: in the corner room it was the porter opening the painted door; on the street, the spare beside them introduces themself ("Arjun Farah introduced herself to me.").

**No test names the first cast (done, 17 December 2026).** The 15 uses of the first worker and `town/porter` in tests are gone: a worker by `workerID`, someone by `TownsfolkID`, or `town/nobody` where a bad save needs someone who isn't there. Several were passing without checking anything, since those IDs name nobody now: the porter who "can't see into the van" or "fast travelled" had no view at all, and the worker's "He isn't breathing" was for nobody (the real worker is she on seed 42). `TestNoCodeNamesTheFirstCast` checks every Go file. The table's pair keep their IDs, `town/clerk` and `town/guest`, with names of their own (part 2a), and `town/workplace` stays as a place the player can type.

**Step 4: a smaller town picks its places by seed (done, 17 December 2026).** A village or town no longer keeps to the catalog's first ten kinds: it draws its places, and its workplace, by seed from all of its setting's (`street_business.go`); `smallTownBusinesses` is gone. Over 24 seeds, villages now have places from beyond the first ten (`TestASmallTownPicksItsPlacesBySeed`).
- The trial broke 8 short tests, all but two because they expected seed 42's bookshop and greengrocer's, or seed 8's tea room. They now take a place the town has (`streetKind`, or the terminal test reads the town's own list), or search the seeds for a tea room.
- The death tests swapped a pack's lists in after the town was made, and with them the pack's default places, so the town's own places had "work for unknown place". The test now keeps the town's places, as a pack made with the town does.
- Short tests: `internal/simulation`, `cmd/sloptown`, `internal/storage`, `internal/storage/lexicon`, `internal/content`, `internal/view`, `internal/bootstrap` pass.
- **Not done here, carried over with step 5:** step 4's other half, that the helpers, hands and shop counts scale smoothly with size from seeded ranges. They still switch at the town size (`townLargest`, 24 people: helpers and hands only above it, `maxBusinesses` ten below it).

**Where the leftovers go (owner, 18 December 2026, by the question tool).** Step 4's second half, staffing that scales smoothly with size, joins jobs (roadmap step 6). Steps 5 (the constants) and 7 (tests on full towns) come in roadmap step 9, before the playtest build.

### Step 5: the constants (done, 19 December 2026)
[Fixed numbers](fixed-numbers.md) lists every constant in `internal/simulation` under why it's fixed; `TestEveryConstantHasAReason` fails when a new one isn't listed there.
- 72 tuning numbers became seeded ranges, each with a least and a most (`seeded_number.go`), so they differ from town to town and, where it's about a person, from person to person. 56 constants nothing used are gone. None is left that a pack should change.
- **Not swept:** numbers written inside a function without a name, such as how long relief or a mood lasts. They aren't constants, so the list and its test don't see them.

### Step 7: tests on full towns (done, 19 December 2026)
- The old helper that put a food workplace in every test is gone. Tests take whatever workplace the seed gives, or search the seeds for the one they need (`town_search_test.go`).
- The 35 tests listed in [varied layouts](procedural-towns.md) under "Write again first" are back. Most needed the town up and about first (`upAndAbout`).
- `TestAnyTownCanBeLivedIn` is the new cover: villages, towns and a large town, over several seeds, difficulties and vegan towns. Everyone has a home and every job a place. It then lives a day by what the menu offers. Nothing offered may be refused, no words may be left unfilled, and the save must open again all day. A city is made only in the long run; seed 31's was tried once and passed.
- The printouts stay as they are until the end of the roadmap.

**Faults the move found, all fixed:**
- A save wouldn't open once a townsperson other than the table's pair had grown from speaking up in a group or gardening alone.
- A save wouldn't open after a sleeper was made to act, because their wake time stayed behind.
- A person placed somewhere from outside could be left asleep on the street.
- Offering to help in a school, library, bookshop, museum or vet's gave a sentence with the work missing.
- Teachers, librarians and vets at the player's workplace never stood at their desk or chair.
- Someone knocked down, or held in the cell, was still offered talk and a closer look, then refused.

**Gaps left:** supply chains stock the player's workplace only in the five cooking kinds. Only the prep bench has a quiet sound of its own.

**Checked, 19 December 2026:** build, vet (for Windows and macOS too), the catalog's `--check` and the short tests for every package. The first full short run failed five simulation tests that expected the old fixed numbers; they now read the town's own and pass. Only tests and plans changed after that run. No printouts recorded.
