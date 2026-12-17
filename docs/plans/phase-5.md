# Phase 5 — hidden progression, emotion and relationships

The player and residents develop through what they do and experience. The simulation owns changes to capability, temporary emotion and directional relationships. Player views can show effort, expression and behavior. The developer history records the causes. This phase builds on the saved routines, notebooks and actor-specific observations from Phase 4. [Master design, sections 9–10, 13, 46 and 50](../design/Slop_Town_Master_Design_Revised_v7.docx) · [Phase 4 acceptance](phase-4-results.md)

| Checkpoint | Behavior to verify |
| --- | --- |
| 1. Endurance through practice | A demanding walk followed by recovery contributes to a small lasting improvement. Player and resident movement use the same rule. |
| 2. Temporary emotion | A personally experienced event changes an actor's temporary emotional state. Its effects subside with time while the actor's baseline personality persists. |
| 3. Directional relationships | A concrete interaction can change how one participant regards the other. Test both directions and a resident who missed it. |
| 4. Demo controls | Browse available actions with Up and Down. Walk up to a visible person or object by name. [Walkthrough and checks](#checkpoint-4-demo-controls) |
| 5. Acceptance | Follow the consequences through ordinary play, an interrupted save, restart and replay. Compare character views, developer history and local and hosted results. |

## Planned mechanic — professions and learnable skills

Players and residents can learn baking, reading, writing, music and woodworking through meaningful practice. A profession describes the skills a person has already had reason to develop. In a starting town, baking is the worker’s strongest skill, and the worker starts as the town’s most accomplished worker. The librarian reads fluently and writes well. The farmer has developed strength through years of lifting and hauling. Strength is a physical attribute that can help with many jobs. Knowing when dough has risen enough is learned baking skill.

Anyone with ingredients and access to an oven can try baking. The librarian can bake bread badly at first, learn from a dense loaf and eventually surpass the worker. The worker can learn a tune and the farmer can take up woodworking without either having to change jobs. The same opportunities apply to the player. Practice develops the skill the action actually exercises. Reading a letter and composing a reply exercise different skills, even when both happen at the same desk.

Show proficiency through the work itself. A practiced worker can judge the rise by touch, and a musician learning a tune may lose the rhythm at a difficult passage. For a future check, give the worker, the librarian and the player the same recipe and equipment. Verify that all three can attempt it, prior experience affects the outcome, and meaningful practice carries into a later attempt after a save and reload.

### Baking at the prep bench — checkpoint results

Fresh practice towns use content version 30. The worker starts with baking experience. The player can knead at the prep bench after walking inside. The first two kneads feel dense; a third feels light and springy. The second knead can award the one lasting improvement the prototype supports. Older practice saves keep their prior rules. A failed SQLite write on the first knead rolled back cleanly; after retry the three kneads and replay from tick zero reached tick 6, sequence 22, SHA-256 `a4e8ddfba280f92e1ff90017cafd07db6cd730d04fae3b2ddda61131ed571561`. On 27 November 2026 the focused knead checks and full offline suite passed with Go 1.27.4. [Knead and restart checks](../../internal/simulation/baking_test.go) · [SQLite walkthrough](../../internal/storage/baking_test.go)

## Checkpoint 1 results

Checkpoint 1 introduced practice workplaces with both Phase 4 workers in content version 6. The seed-42 player walked west, south, east, north, south and north, then sat down. The first two walks each took the player to four distinct destinations and left them tired. On the third walk the player felt tired on step six. On the first walk that happened on step five. The worker and porter also earned practice during their ordinary work routines. [Run the walkthrough](../../README.md#play-a-game) · [Simulation checks](../../internal/simulation/endurance_test.go)

For this prototype a recovery counts after at least five steps and four distinct destinations since the last rest. The simulation marks the qualifying rest in the developer event history. After two qualifying recoveries, the first step from sitting costs no fatigue. This workplace supports one endurance improvement. Pacing back and forth between two cells and repeatedly sitting down both earned zero additional practice. Existing saves retain their original rules.

Failing the SQLite receipt write on the second recovery left the actor state and history intact. Retrying awarded the recovery once. Replay from sequence 0 and from sequence 46, immediately before that rest, reached tick 14, sequence 49, with SHA-256 `c972f354662c8587789538378f74ad13052dbb799c741fd833667c7d362a05f7`. [Restart and retry test](../../internal/storage/endurance_test.go)

Repeat the focused checks with

```sh
go test -count=1 -v -run 'WalkingPractice|EnduranceAcrossRestart' ./internal/simulation ./internal/storage
```

On 26 November 2026 the full offline Linux check passed with Go 1.27.4, including both seed-42 smoke runs. The terminal, simulation and storage packages passed three race-detector runs. Hosted Linux verification passed at `b233190`. [Hosted run](https://github.com/dgang0404/slop-town/actions/runs/45853342478) [Offline verification script](../../scripts/check-phase-0.sh)

## Checkpoint 2 results

Checkpoint 2 introduced content version 7 for practice workplaces. Sitting down after reaching the existing fatigue threshold brings the acting character relief. The developer history marks the rest that caused it. The character feels relieved on that turn and feels a little relief on the following two turns. Someone who can see the character on the first turn can notice relaxed shoulders. Looking, retrying a command and reopening the save spend no time. Sitting again while rested spends a turn and lets the feeling fade. The worker and porter keep their original break preferences throughout. [Simulation checks](../../internal/simulation/emotion_test.go)

On seed 42, the porter rested in the doorway on tick 10 and the worker rested at the back on tick 12. A player waiting at the shopfront could see both expressions. A player who walked two steps south missed the worker’s expression. The workers experienced the same relief in both walks. The player could also feel relief after pacing until tired, even though that route earned no endurance practice. [Terminal walkthrough](../../README.md#play-a-game)

A failed SQLite receipt write on tick 12 rolled back the worker’s reaction and the fading of the porter’s earlier feeling. Retrying recorded one trigger per break. Both feelings had passed by tick 15. Replay from sequences 0, 35 and 42 reproduced sequence 51 with SHA-256 `4987e8bb6acaef449feeeb317673a2d3aab4f887b4b2c978db8978fc382d6112`. A version 6 save from the previous executable reopened at its published tick-14 digest. Both executables continued that save to the same tick-18 digest. [SQLite restart and rollback test](../../internal/storage/emotion_test.go)

The full offline Linux check and three race-detector runs passed. Hosted Linux verification passed at `7b7d5e2`. [Hosted run](https://github.com/dgang0404/slop-town/actions/runs/45867590635) Repeat the focused checks with

```sh
go test -count=1 -v -run Relief ./internal/simulation ./internal/storage
```

## Checkpoint 3 results

Content version 8 adds directional familiarity to fresh practice workplaces. An actor can introduce themselves to someone they can see on the same or an adjacent square. The listener’s notebook records who spoke, when, and the source event. Recognition appears in the listener’s view on seeing that person again. Repeating an introduction keeps its original source. The reverse direction requires a separate introduction. [Terminal walkthrough](../../README.md#play-a-game) · [Simulation checks](../../internal/simulation/relationship_test.go)

A worker with a free turn at the shopfront can introduce themselves to a person sharing the square. Travel, fatigue and scheduled work take priority. Workers skip seated people and pairs who have already had an introduction in either direction. At most one introduction uses that worker’s turn.

| Seed-42 turn | Interaction | Who became familiar with whom |
| ---: | --- | --- |
| 2 | After walking south, the player introduced themselves to the porter. The workplace wall blocked the worker’s view. | The porter recognized the player. The worker missed it. |
| 3 | The porter introduced themselves to the worker at the shopfront. | The worker recognized the porter. The porter still had only the player’s introduction. |

Staying at the shopfront gave a different result. On turn 4 the player received separate introductions from both workers. Walking two steps south at the start still allowed the two workers to meet each other on turn 3. [Simulation checks](../../internal/simulation/relationship_test.go)

The SQLite test interrupted the receipt write on turn 3. The player’s earlier introduction survived and the attempted introduction to the worker rolled back with the rest of the turn. After restarting, retrying and repeating the entire fifteen-turn transcript, both listeners retained exactly one introduction, tied to events 6 and 12 respectively. Replay from sequences 0 and 8 reached tick 15, sequence 52, with SHA-256 `3af00083bdcb72e16a28e3dc3273bd488f203e39188b39e8066c6031875b546a`. A version 7 save from checkpoint 2 reproduced its published tick-15 digest and continued to the same tick-18 state in both executables. [Restart test](../../internal/storage/relationship_test.go)

Repeat the focused checks with

```sh
go test -count=1 -v -run Introduction ./internal/simulation ./internal/storage
```

The full offline Linux check passed with Go 1.27.4, including both seed-42 smoke runs. The terminal, simulation and storage packages passed three race-detector runs. Checkpoint 3 passed hosted verification in the same push as checkpoint 4. [Offline verification script](../../scripts/check-phase-0.sh)

## Checkpoint 4 demo controls

This checkpoint brings the master design’s named destinations and interruptible movement into the terminal workplace. [Master design](../design/Slop_Town_Master_Design_Revised_v7.docx)

**Browse actions.** At the interactive prompt, Up and Down cycle through actions the player can take in the current scene, including approaching a visible target. The prompt shows the selected command. Enter submits it once. Escape returns to the previous input. Browsing, cancelling and asking for actions take no game time. Use the same choices and validation as the typed prompt so a selection still refers to the person or object the player picked. Keep typed commands and plain line input for players using text-only terminals and for saved walkthroughs.

**Walk to a noun.** The player can type `walk to the porter` or `walk to the crate`. Resolve names against the player’s current view and use the existing numbered choices when several visible targets match. Stop where the player can interact with the selected target. If it is already within reach, say so without advancing time. Each step uses ordinary movement rules and advances the town. A closed door, a lost target or an encounter can interrupt the walk. Report what the player can observe and leave them at the last completed step.

**When directions help.** In a room or on the street, offer people, objects and landmarks by name. Prefer descriptions such as “the crate beside the workplace door” when that is enough to act. Keep compass directions where they communicate a meaningful choice, such as a forest trail leading west and a road to the library leading north. Both locations are examples for future town navigation.

| Acceptance walkthrough | Expected result |
| --- | --- |
| Browse from a blank prompt, cancel, then browse and select an action. | Both arrow keys change the selection. Cancelling preserves the replay hash. Enter executes exactly one selected command. |
| Walk to a visible crate, then open it. Repeat the approach while beside it. | The player arrives within reach and can open the crate. The second approach costs no turn. |
| Choose between two visible objects with the same name. During another walk, let the selected resident leave sight. | Only visible matches appear. The walk keeps the chosen identity and stops when the player loses the resident. |
| Compare a named walk with the same individual steps, including a stop partway through. | Time, worker routines and positions agree for the steps completed. Reopening the save retains the stopping position. |


### Verification

A Linux terminal session used Up, Down and Escape to browse and cancel. Its tick-zero replay hash stayed the same. Enter on “walk to the porter” committed one step. On a separate three-square walk to the crate, named travel and three individual northward steps followed by opening the crate both ended at tick 10, sequence 36, SHA-256 `d790f982bcc900b02f0408bf021660595ba8cfbf561a54a499e315987426d20c`. Failing the second step’s SQLite receipt write left the first step saved. Resuming the batch finished the two outstanding steps. [Terminal and restart test](../../cmd/sloptown/walk_test.go)

In a seed-42 test with the crate placed across the street, a worker at the shopfront introduced themselves on the second step. The walk paused there on tick 4. The player chose the crate again and arrived on tick 5. In the ordinary workplace a player who lost sight of the moving worker stopped on tick 6. [Simulation checks](../../internal/simulation/approach_test.go) · [Playable walkthrough](../../README.md#play-a-game)

Longer travel to known town destinations, such as a workplace down the road, follows the same design. Each leg advances the simulation and an en-route event can return control to the player. The current demo covers destinations visible on the workplace map. Elapsed time in this demo is measured in simulation turns.

The offline Linux suite and three race-detector runs passed. The Windows amd64 and macOS arm64 executables cross-built successfully. Interactive arrow input was exercised on Linux. The hosted Linux job passed for the push containing checkpoints 3 and 4 at `aac5b0b`. [Hosted Linux job](https://github.com/dgang0404/slop-town/actions/runs/45872493285/job/140091194974)

## Checkpoint 5 results

A seed-42 player introduced themselves to the porter, walked to the crate, and rested in sight of both workers. A failed save rolled back the second endurance improvement, the feeling of relief and both witnesses’ notebook entries together. After retry, the player walked six steps before feeling tired. The uninterrupted and restarted visits ended with matching views for all three characters and identical event histories. Three replays reached tick 23, sequence 80. [Phase 5 acceptance results](phase-5-results.md)

## A favor remembered on the next greeting

In a fresh workroom (content version 28), the worker can volunteer their phone number to a helper they recognize. The worker must have the requested tool in hand and a firsthand memory of that person putting it into the workbench drawer. The greeting uses the existing one-way contact exchange. A second greeting can be warm without repeating the number. The player can miss this exchange, and the same rule applies when the porter greets the worker. [Try the delivery and greeting](../../README.md#play-a-game)

In the seed-42 visit the worker collected the scraper on turn 27, received the player’s introduction on turn 28 and shared extension 201 on turn 29. After retry and restart, only the player’s phone book contained the new contact. Replay from the open drawer on turn 26 reproduced the final state. Tests also cover an unwitnessed favor, an unfamiliar helper, a previously shared number and the version 27 greeting. [SQLite visit](../../cmd/sloptown/workroom_test.go) · [Greeting rules](../../internal/simulation/workroom_test.go)

## Per-person pleasure — version 111 (3 December 2026)

`internal/simulation` owns pleasure lasting by warmth and the seed, occasional indifference to thanks, and a seeded two- or three-step lift when a goal comes true. The rule applies to player and residents; existing towns retain their previous rules. `internal/storage` supplies the saved developer profile, and `cmd/sloptown` prints it outside player views. [Details and checks](depth.md#pleasure-differs-by-person-version-111-3-december-2026)

The full `go test ./...` suite passed (simulation 516.444 s), all nine current printouts replayed unchanged, a version-110 save continued and replayed identically, and the direct seed-42 smoke hash is unchanged. Initial concurrent full checks hit the ten-minute timeout; the successful rerun used `GOMAXPROCS=2` and sequential checks. Phase 0 also passed (simulation 533.458 s), including vet, builds, pack validation and both smoke runs. No blockers remain for version 111. Queer seeded identities and familiar greetings are approved follow-up work, recorded in the depth plan; they are not part of this implementation.

## Per-person expressions — version 112 (3 December 2026)

`internal/simulation` owns seeded ways of showing or concealing embarrassment, irritation and pleasure, and the sightings witnesses retain. Styles remain stable through personality drift and save/reload. Hidden feelings create neither sightings nor conversation choices that reveal them. `internal/storage` supplies developer inspection, and `cmd/sloptown` prints expression styles only in `profile`. Older towns retain their existing expressions. [Results and replay hashes](depth.md#faces-differ-version-112-3-december-2026)

Focused and short-suite checks passed. All nine current printouts replayed without script changes; the written mystery summary now follows its confession branch. New expression sightings replay identically after restart, and a version-111 save continues identically under both executables. The smoke hash is unchanged. The full `go test ./...` suite passed (simulation 524.315 s); phase 0 also passed (simulation 530.286 s), including vet, builds, pack validation and both unchanged smoke hashes. Both full checks ran sequentially with `GOMAXPROCS=2`. There are no requirement blockers.

## Per-person fear — version 113 (3 December 2026)

`internal/simulation` owns seeded disposal timing, willingness to confide, and shutting out or going quiet with feared people. The first feared encounter has a saved onset time, shared by player and resident questions, so repeats cannot reset the delay. Existing saves retain their prior behavior and omit the new zero-valued field. `internal/storage` supplies developer inspection; `cmd/sloptown` only prints it in `profile`. [Results and replay hashes](depth.md#fear-differs-version-113-3-december-2026)

Focused and short-suite checks passed. A failed SQLite receipt write rolled back the new onset and its consequences; retry/restart replay matched uninterrupted play. Version-112 saves continued and replayed identically under both executables. All nine printouts were replayed, with four player scripts adjusted for changed routines and one discovery route changing from overhearing to seeing a discarded weapon. The smoke hash is unchanged. The full `go test ./...` suite passed (simulation 546.797 s); phase 0 also passed (simulation 532.569 s), including vet, builds, pack validation and both unchanged smoke hashes; there are no requirement blockers.

## Familiar greetings — version 114 (3 December 2026)

`internal/simulation` owns greeting a familiar face through ordinary conversation, introducing a stranger, and keeping recognition directional. `cmd/sloptown` routes seeded greeting words and offers the quick greeting; old saves retain their original proposals and behavior. No new storage fields are needed. [Results and replay hashes](depth.md#familiar-greetings-version-114-3-december-2026)

Focused and short-suite checks passed. A failed receipt write rolled back the greeting and its consequences; retry/restart replay matched uninterrupted play. Version-113 saves continued and replayed identically under both executables. All nine current scripts replayed without changes, and false meeting moments disappeared from the six seed-42 transcripts. The corrected full `go test ./...` suite passed (simulation 551.522 s); phase 0 passed (simulation 538.175 s), including vet, builds, pack validation and both unchanged smoke hashes. The existing Easy-mode stranger framing is queued in the requested [next-ten plan](depth.md#proposed-next-ten-after-familiar-greetings-3-december-2026).

## Queryable town rows (3 December 2026)

SQLite schema 5 adds queryable location, person and item rows. A version-4 save reopened and continued with actor and item positions matching the snapshot. The full suite and Phase 0 passed. Both smoke runs produced `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Shop identities and perceived actions (versions 115–116, 3 December 2026)

New towns give each shop an individual ID. Shops sharing a kind have distinct numbered doors. The action menu checks the observing actor’s view before naming shops or offering work at a visible prep bench. In the seed-42 workplace scene, the menu now omits the unseen greengrocer’s. All nine scripts replayed and all five mysteries reached their solutions. Different shop IDs affect seeded shop ages and the ordering of visible doors. No player scripts needed edits. Replaying seed 28 also exposed an attempted SQLite position lookup for consumed flour. Consumed items now leave the current item table when the simulation removes their placement. The full test suite and Phase 0 passed. Both seed-42 smoke runs produced `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Town location inventory (3 December 2026)

SQLite saves the locations reported by the simulation. The seed-42 play/save/reopen comparison matched the previous build. The full suite and Phase 0 passed with both expected smoke hashes.

## Street before buildings (3 December 2026)

Street generation now creates the outdoor floor and places the player before workplace construction. A street-only generation test passed. A seed-42 play/save/reopen comparison matched the previous executable’s output, town snapshot and queryable rows. The full suite and Phase 0 passed, including both expected smoke hashes. Generating a playable town without a workplace and guaranteeing a reachable food source in every seed remain open.

## Starting food (version 117, 3 December 2026)

New towns start with a community food stand on a seeded public street square. Its initial apple, pear or carrot can be taken and carried using the ordinary item rules. Across 24 town and village starts, walking to the food, taking it and reopening the save retained it in inventory. All nine transcripts replayed with their existing scripts. The stand appears in observations and action lists when visible. The full suite and Phase 0 passed, including both smoke runs at SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Offline generation catalog (version 118, 3 December 2026)

The starting food source now draws its name, item and sign from the bundled WordNet-backed SQLite catalog. Seed 42 has a painted food basket with a carrot. In 24 town and village starts the food could be reached, taken and retained across restart. All nine transcripts were updated before the owner changed the routine check to base mode. On the final build the base transcript matched. The full suite and Phase 0 passed, including both smoke runs at SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Retiring mandatory fixture buildings and objects remains the top-priority bug.

## Seeded supply furniture and utensils (version 119, 3 December 2026)

In the seed-42 base game, the player opens a cupboard and finds a spatula. Across 12 seeds, six combinations appeared. In each town the player could open the generated container, take the utensil and keep it through a save and restart. A version-118 save still let the player take its original wooden spoon and produced the same snapshot under both builds. The routine replay covered the base game. The full Go suite and Phase 0 passed. Both smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Starting workplace identity (version 120, 3 December 2026)

The SQLite catalog supplies the workplace kind and the words for its entrance. The baking routine currently has one eligible kind. Seed 42 has a painted door. The player entered the workplace, went home, reopened the game and traveled back to its entrance. A version-119 save retained its original location and door, with identical travel output and resulting snapshot under both builds. The seed-42 base transcript was replayed. The player completed the mint errand and received the mirror. In 24 town and village starts the player reached food and retained it after reopening. The full Go suite and Phase 0 passed. Both smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Workplace staffing (version 121, 3 December 2026)

New towns read staff posts, starting stations and shift order from the offline catalog. The current workplace still employs a worker and porter. A test workplace with a third staff post generated the selected population of 12, reopened with all three posts and scheduled the extra worker. The seed-42 base-game transcript matched all 933 output lines. In 24 town and village starts the player could walk to food, take it and keep it through restart. A version-120 save produced identical travel output and resulting snapshot under both builds. The full Go suite and Phase 0 passed, including the simulation dependency check and both smoke runs at SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Worker person IDs (version 122, 4 December 2026)

New starting-workplace staff have stable person IDs. Each saved post links its job to one person. In a test catalog with two porter posts, SQLite stored both people. The player walked south, selected the second porter for an introduction, saved and reopened. Only that porter remembered the meeting. The simulation test checked directional affection, separate mailboxes and phone extensions, and a shift after restart. A version-121 save continued with its original IDs and produced the same travel output and resulting snapshot as the earlier build. The seed-42 base-game transcript was replayed and reviewed. The existing script still completed the mint errand. In 24 village and town starts the player obtained food and kept it through restart. The full Go suite and Phase 0 passed. Both smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Job shifts, skills and equipment (version 123, 4 December 2026)

New towns save the starting workplace’s job definitions from SQLite. Each job specifies shift hours, starting experience, station duties, the equipment each duty needs and the stats it exercises. At a missing station workers can switch to an equipped one. Player kneading also requires a bench within reach. Street businesses use their listed hours and the catalog’s entrance duty for on-site practice.

In a test catalog a cook and a steward filled the two posts. The cook started with baking experience, made no batch before 08:00, and baked during the 08:00–09:00 shift after the save reopened under the regular catalog. Removing the bench in the simulation prevented baking and kneading while leaving the supply duty available. A version-122 save produced matching travel output and snapshots under both builds. All 938 lines of the seed-42 base-game transcript replayed identically. In 24 town and village starts the player could reach food and keep it through restart. The full Go suite and Phase 0 passed. Both smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Workplace-free ordinary play (version 126, 6 December 2026)

Legacy `go into the workplace` commands reach the catalog starting workplace for any kind. Seeds 1, 3 and 5 took street food, greeted the guest, entered with the legacy command and continued after restart. Seed 42 still behaves as a workplace town. The seed-42 smoke hash was unchanged.

## Starting workplace kinds (version 125, 6 December 2026)

The offline catalog now lists more than one `baking-workplace` kind. A new town draws its workplace's kind from the seed, along with matching staff, shifts and entrance wording. Seed 42 still starts with a workplace. Across 24 village and town seeds the street food stand remains reachable south of the player. The seed-42 base-game transcript still completed the mint errand. A version-124 save kept its workplace kind and matched under both builds. The full Go suite and Phase 0 passed, including the 300-seed mystery check. Both smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Hosts, coworkers and errand contacts (version 124, 6 December 2026)

In new towns, the seed chooses a basement host from the adults who live in a generated household. The player knows the host and enters and leaves the basement at that household’s address. On super hard, seeds 1, 4 and 42 placed the player with Dev Zielinski, Ottilie Kowalski and Wei Vasquez respectively. Each player walked home, reopened the save inside and came out at the host’s street entrance.

Workers on the same shift can check in when they know each other and meet at a station. A test town with two cooks reopened with both workers and their distinct IDs. The cooks could talk together at work and missed each other on different floors. The first keepsake request now draws from living residents across town. The giver must have room for the keepsake alongside any item they are already committed to carrying. This mattered in mystery seed 129, where assigning both objects to one person exceeded their strength. In the seed-42 base printout the clerk asked for mint, received the sprig at the table and gave the player the mirror. A second replay matched all 931 lines. A version-123 save continued with its original basement, with matching output and saved state under both builds. In 24 village and town starts, the player reached food, took it and kept it through restart. The full Go suite and Phase 0 passed, including the 300-seed mystery check. Both smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Catalog practice room replay (7 December 2026)

The historical Phase 5 walk, introduction and missed-check-in scenarios passed their existing replay hashes with an explicit legacy starting room. A seed-42 practice save created at `e693af0` also continued under both builds. Opening the cupboard, examining the spatula and taking it produced identical terminal output. Both builds replayed from sequence zero to tick 6, sequence 18, SHA-256 `2ebdf1981a2567db5f7e678f2a18a6d4f6a05228f12877e3b1edcf302f2d904a`. The routine printout check is recorded in the [depth plan](depth.md#practice-rooms-and-historical-replay-7-december-2026).

## Practice workplace staffing (7 December 2026)

A new practice game takes its workers and their starting skills from the chosen workplace. On seed 1, both the chef and clerk returned after reopening the SQLite save. The chef started with baking experience. A second-table shift test also verified that two people sharing a job keep distinct IDs. [Staffing and replay checks](depth.md#catalog-staffing-in-unsized-practice-games-7-december-2026)

## Check-in wording agreement (version 194, 7 December 2026)

A shaken check-in now reads “she was having a hard time” in reports, overheard accounts and relays. “They were” and “you were” are unchanged. Older saves keep their original wording. The seed-42 base-game script was updated for the current cast, then replayed and reprinted. [Details and open notes](depth.md#check-in-states-agree-with-the-speaker-version-194-7-december-2026)

## Book framing follows the opening (version 195, 7 December 2026)

A player who starts known in town reads “A neighbour's days” and a first chapter called “A familiar town”. A newcomer keeps the stranger wording. Older saves are unchanged. [Details](depth.md#the-book-frames-a-resident-as-a-neighbour-version-195-7-december-2026)

## Embarrassment and irritation by person (version 196, 7 December 2026)

Whether embarrassment or irritation lands, how many steps it brings and how long each lasts now come from each person's nerves, warmth and the seed, for the player and residents alike. Older saves are unchanged. [Details](depth.md#embarrassment-and-irritation-differ-by-person-version-196-7-december-2026)

## Recalled feelings by person (version 197, 7 December 2026)

A retold memory now brings back none to two steps of its feeling, by the memory's strength, whether it has settled, the teller's nature and the seed. Older saves are unchanged. [Details](depth.md#recalled-feelings-by-person-and-memory-version-197-7-december-2026)

## Furniture at home (version 198, 7 December 2026)

The player's house, apartment or basement is furnished from the catalog with seeded words. Furniture is plain to see, and its small details show only on a closer look. Older saves are unchanged. [Details](depth.md#furniture-at-home-version-198-7-december-2026)

## A closer look takes time (version 199, 7 December 2026)

Examining furniture within reach may find a smaller detail by a seeded roll on perception. It is never certain, and once found it is kept and saved for that observer. Older saves are unchanged. [Details](depth.md#a-closer-look-takes-time-version-199-7-december-2026)

## Listening closely (version 200, 7 December 2026)

Listening may catch a furnishing's quiet sound within two squares, by a seeded roll on perception, never for certain. Quiet sounds pass and aren't kept. Older saves are unchanged. [Details](depth.md#listening-closely-version-200-7-december-2026)

## Requests from real needs (version 201, 7 December 2026)

Morning requests now come first from people tied to their work or keeping to home. Someone at work asks for the street stand's food as lunch, and each says why. The owner chose requests first, thanks and skill as work's reward, and reputation that is witnessed and retold. [Details](depth.md#requests-from-real-needs-version-201-7-december-2026)

## Lending a hand at work (version 202, 7 December 2026)

Anyone can ask a worker on shift to lend a hand, knead at the bench for them and be thanked. The worker is pleased and warms to them, the kneading is practice, and there's no pay. A prickly worker sometimes declines, by the seed. It's once a day. [Details](depth.md#lending-a-hand-at-work-version-202-7-december-2026)

## Good turns seen and retold (version 203, 7 December 2026)

Seeing someone bring what was asked for, or lend a hand at work, is kept as a sighting, and the witness thinks better of the helper. It's told on as news, and hearers warm too unless they distrust the teller. There is no town-wide score. [Details](depth.md#good-turns-seen-and-retold-version-203-7-december-2026)

## Looking around a room (version 204, 7 December 2026)

`search` looks around the room for a moment. Each furnishing in sight may give up its smaller detail, by a seeded roll on perception, never for certain. Found details are kept and saved. [Details](depth.md#looking-around-a-room-version-204-7-december-2026)

## Furniture in the townsfolk's homes (version 205, 7 December 2026)

Each townsperson's flat gets a seat and a picture, and each family's house is furnished like the player's, all seeded per household from the catalog. The player's home is unchanged. [Details](depth.md#furniture-in-the-townsfolks-homes-version-205-7-december-2026)

## Up to the task (version 206, 7 December 2026)

Lending a hand now asks for the stats the task uses, from the catalog. Kneading asks for strength and coordination, at least 4 of 10 each. Someone short is turned down kindly in words, and can practise by kneading alone and ask again. [Details](depth.md#up-to-the-task-version-206-7-december-2026)

## Names in reports (version 207, 7 December 2026)

Reports and journal sightings now name townsfolk without “the” and the player by their own name, instead of “the player”. Workers are still named by their job. [Details](depth.md#names-in-reports-version-207-7-december-2026)

## Kneading trains coordination too (version 208, 7 December 2026)

Each knead now practises coordination as well as strength. Coordination already serves as dexterity, so no new stat was added. [Details](depth.md#kneading-trains-coordination-too-version-208-7-december-2026)

## Remembered favours, told specifically (version 209, 7 December 2026)

A remembered favour now keeps what was brought and why it was asked for, and is told that way: “…brought me the carrot I'd asked for, when I couldn't get away from work.” [Details](depth.md#remembered-favours-told-specifically-version-209-7-december-2026)

## At the table (version 210, 7 December 2026)

People sitting at the second table now show as at the table, as in “the clerk (at the table)”, so a group conversation can be found from the scene. [Details](depth.md#at-the-table-version-210-7-december-2026)

## Following the thread (version 211, 7 December 2026)

After hearing a memory about someone, you can ask that day “What's … like?”, and the teller answers from their own view: fond, trusting, wary or unsure. [Details](depth.md#following-the-thread-version-211-7-december-2026)

## Following the thread to what happened (version 212, 7 December 2026)

After a memory you can also ask what happened: “What did you need the carrot for?” gets the kept reason, and “What was the falling-out about?” gets an answer in the teller's nature. [Details](depth.md#following-the-thread-to-what-happened-version-212-7-december-2026)

## More of the thread (version 213, 7 December 2026)

The dead are asked about in the past (“What was … like?”), and a lie found out or a wedding can be asked about too, with answers that claim nothing unkept. [Details](depth.md#more-of-the-thread-version-213-7-december-2026)

## Residents follow the thread too (version 214, 7 December 2026)

A thoughtful coworker may now ask what's on the other's mind instead of checking in, and follow the thread with the same questions and answers the player has. [Details](depth.md#residents-follow-the-thread-too-version-214-7-december-2026)

## The table follows the thread too (version 215, 7 December 2026)

The two at the second table may ask what's on each other's mind, and follow the thread, when nothing more pressing comes up, in place of the usual question. [Details](depth.md#the-table-follows-the-thread-too-version-215-7-december-2026)

## Everyday exchanges, step 1: your words, their voice (version 216, 8 December 2026)

Greetings and news questions keep the player's own everyday words, questions are told as asked, and small-talk replies come in the listener's voice (curt, warm, chatty, brief or plain) from catalog rows a pack can replace. [Details](depth.md#everyday-exchanges-step-1-your-words-their-voice-version-216-8-december-2026)

## Everyday exchanges, step 2: quieter scene notes (version 217, 8 December 2026)

Who comes and goes, and where people stand, waits while the player talks and is told once the talk pauses. [Details](depth.md#everyday-exchanges-step-2-quieter-scene-notes-version-217-8-december-2026)

## Everyday exchanges, step 3: a short menu after small talk (version 218, 8 December 2026)

Once something has been said, the menu offers the three lines that fit best and says how to see every line. [Details](depth.md#everyday-exchanges-step-3-a-short-menu-after-small-talk-version-218-8-december-2026)

## Everyday exchanges, step 4: connected beats (version 219, 8 December 2026)

People look up as the player comes and go back to work as they leave, and going in or out no longer lists again what stayed put. [Details](depth.md#everyday-exchanges-step-4-connected-beats-version-219-8-december-2026)

## Gestures with everyday replies (version 220, 8 December 2026)

Small-talk replies can come with a gesture kept in the exchange (a nod, a shrug, not looking up), as often as the person's nature has it. [Details](depth.md#gestures-with-everyday-replies-version-220-8-december-2026)

## Questions retold in a running conversation (version 221, 8 December 2026)

An everyday question asked while already talking with someone is told briefly (“You ask how she's holding up.”), with the exchange keeping the words said. [Details](depth.md#questions-retold-in-a-running-conversation-version-221-8-december-2026)

## Packs tell the game in their own voice (version 222, 8 December 2026)

A pack's `lists.json` can now carry a `voice`: catalog lines in its own words, checked so the game can still fill them. The murder mystery reads tense and the hedge magic folksy. [Details](depth.md#packs-tell-the-game-in-their-own-voice-version-222-8-december-2026)

## Saves reopen after passing on an overheard check-in; walks don't retell what's unchanged (version 223, 8 December 2026)

A save check rejected a legitimate passed-on account of an overheard check-in, so such saves couldn't be reopened (since at least version 198); fixed, with all 12 printout saves reopened. Walks no longer retell things that come back into view unchanged. [Details](depth.md#saves-reopen-after-passing-on-an-overheard-check-in-walks-dont-retell-whats-unchanged-version-223-8-december-2026)

## Last night ends at 6:00; things indoors lie on the floor; an alibi is its own beat (versions 224 to 226, 8 December 2026)

“What did you see last night?” no longer answers with a morning sighting, a thing lying indoors is on the floor, and an alibi is told as an alibi, not gossip. The short menu's hint names the person as they're typed. The mystery and both magic printouts are played again with the seed's current casts. [Details](depth.md#last-night-ends-at-600-things-indoors-lie-on-the-floor-an-alibi-is-its-own-beat-versions-224-to-226-8-december-2026)

## The other printouts played again (versions 227 and 228, 8 December 2026)

Five stale printouts are played again with their seeds' current casts, and the three version-98 games are kept as records. Fixed on the way: nine catalog lines without apostrophes, two people both called “the clerk”, a confectionery still called the workplace (227), a widow answering in a chatty voice (228), and “There's round bruises”. [Details](depth.md#the-other-printouts-played-again-apostrophes-the-workplaces-own-name-griefs-voice-versions-227-and-228-8-december-2026)

## An alibi's witness by their own pronoun (version 229, 8 December 2026)

“Ask Ana Kim. She saw me there.”, not always “They”. Open: close family still name each other in full in sightings. [Details](depth.md#an-alibis-witness-by-their-own-pronoun-version-229-8-december-2026)

## Close family by first name (version 230, 8 December 2026)

“At 19:19, I saw Pablo go out.”, from their widow. [Details](depth.md#close-family-by-first-name-version-230-8-december-2026)

## What the workplace bakes (version 231, 8 December 2026)

A confectionery's chef is asked “How's the cake today?” [Details](depth.md#what-the-workplace-bakes-version-231-8-december-2026)

## Overheard sympathy, and quiet stretches named for what they fill (version 232, 8 December 2026)

“I heard Ingrid Castillo offer sympathy.” ends a quiet stretch, and a few hours from morning into afternoon is a morning, not a day. [Details](depth.md#overheard-sympathy-and-quiet-stretches-named-for-what-they-fill-version-232-8-december-2026)

## A conversation ends a quiet stretch (version 233, 8 December 2026)

A morning spent talking isn't “quiet” any more. [Details](depth.md#a-conversation-ends-a-quiet-stretch-version-233-8-december-2026)

## Passing by, told as passing by (version 234, 8 December 2026)

“Lina Rossi passes close by.”, not “comes up to you”, when nobody says a word. Open for the owner: whether passing by should stop a wait at all. [Details](depth.md#passing-by-told-as-passing-by-version-234-8-december-2026)

## Hard news draws concern, not thanks (version 235, 8 December 2026)

Passing on that someone is having a hard time draws “I'm sorry to hear that.” in the listener's own way, and no glow of pleasure for the teller. [Details](depth.md#hard-news-draws-concern-not-thanks-version-235-8-december-2026)

## A long quiet night is a night (version 236, 9 December 2026)

“The night passed quietly at home.”, not “The day passed quietly at home.”, after the evening's events. [Details](depth.md#a-long-quiet-night-is-a-night-version-236-9-december-2026)

## Bedtime ends a quiet stretch (version 237, 9 December 2026)

“The afternoon passed pleasantly on the street. The night passed peacefully at home.”, not one “day … at home”. [Details](depth.md#bedtime-ends-a-quiet-stretch-version-237-9-december-2026)

## An ordinary day on seed 11 (versions 238–240, 9 December 2026)

A new mystery-free printout. A wait no longer repeats its last step's lines, a worker's “Two trays.” no longer stops the player's wait unseen, and “You can't see that from here.” replaces “You can't reach that target.” [Details](depth.md#an-ordinary-day-on-seed-11-versions-238240-9-december-2026)

## A neighbour has no first visit to the shops (version 241, 9 December 2026)

A player who has lived in town a while isn't told “I went to the bakeshop for the first time.”, and The Tempest opens with “Home shores”. [Details](depth.md#a-neighbour-has-no-first-visit-to-the-shops-version-241-9-december-2026)

## Walk over first, and a wait says it began (versions 242–243, 9 December 2026)

“You'd need to walk over to the steward first.”, not “You can't reach that target.”, and every long wait opens with “You wait.” [Details](depth.md#walk-over-first-and-a-wait-says-it-began-versions-242243-9-december-2026)

## Eating (version 244, 9 December 2026)

Food, hunger and sleep join the base game. Step 1: “eat the apple” for anyone carrying food, and “The clerk eats the apple.” for anyone watching. [Food and sleep plan](food-and-sleep.md)

## Food eggs (version 245, 9 December 2026)

A laying coop on the street lays nugget, hamburger and bacon eggs each morning, and the player's pantry starts with three. Identical things in one place are counted. [Food and sleep plan](food-and-sleep.md#step-2--food-eggs-version-245-9-december-2026)

## Townsfolk eat (version 246, 9 December 2026)

Townsfolk eat breakfast at home by the player's actions, every home's larder fills each morning, and eating together pleases both. [Food and sleep plan](food-and-sleep.md#step-3--townsfolk-eat-version-246-9-december-2026)

## “A” at first sight (version 247, 9 December 2026)

What a character sees for the first time is “a”, then “the”; familiar faces, named things and your own places stay “the”. [Details](depth.md#a-at-first-sight-version-247-9-december-2026)

## Breakfast habits, and grief that comes and goes (version 248, 9 December 2026)

Each person keeps their own breakfast habit, and grief at a meal comes and goes with no set end; shared grief draws people together. [Details](depth.md#breakfast-habits-and-grief-that-comes-and-goes-version-248-9-december-2026)

## Many kinds of egg (version 249, 9 December 2026)

Each town's coop keeps three of six animals, and every egg holds a cooked dish it's named for: twenty in all, from the catalog. [Details](depth.md#many-kinds-of-egg-version-249-9-december-2026)

## Talking about the eggs (version 250, 9 December 2026)

Anyone who has seen the eggs can remark on them, and each person answers in a take of their own, from a shrug to a wink at the fourth wall. [Details](depth.md#talking-about-the-eggs-version-250-9-december-2026)

## Night (version 251, 9 December 2026)

Everyone goes home to sleep at their own time; sleepers miss what happens, and a loud sound wakes a light sleeper. [Details](depth.md#night-version-251-9-december-2026)

## Hunger (version 252, 9 December 2026)

Everyone eats once a day, counted from waking; hunger tires and weakens until a meal, and townsfolk who missed breakfast have supper. [Details](depth.md#hunger-version-252-9-december-2026)

## Homes for the street cast (version 253, 10 December 2026)

The staff and the second table have flats on the street, and eat, sleep and wake by the same rules as the townsfolk. [Details](depth.md#homes-for-the-street-cast-version-253-10-december-2026)

## Side streets (version 254, 10 December 2026)

Big-town step 1: a town too big for one street gets named side streets that branch off the main street, each a street of its own that people walk into across a junction. People on different streets don't see each other. Small towns are unchanged. [Details](big-town.md#step-1-several-streets-version-254-10-december-2026)

## Helpers at businesses (version 255, 10 December 2026)

Big-town step 2, first part: in a town bigger than the town size, each business has up to three helpers from the townsfolk, working morning or afternoon shifts the seed picks. [Details](big-town.md#step-2-first-part-helpers-at-businesses-version-255-10-december-2026)

## Hands at the workplace (version 256, 10 December 2026)

Big-town step 2, second part: in a big town the workplace takes on two to four hands from the townsfolk, on shifts in its staff's roles. The map shows at most 16 of one symbol on a square. [Details](big-town.md#step-2-second-part-hands-at-the-workplace-version-256-10-december-2026)

## More careers (version 257, 10 December 2026)

Big-town step 2, third part: the catalog has forty kinds of street business instead of ten, and roles of each workplace's own for hands. A big town draws from all of them and has a business for every eight to twelve people; smaller towns are unchanged. [Details](big-town.md#step-2-third-part-more-careers-version-257-10-december-2026)

## Hands at their stations (version 258, 10 December 2026)

Big-town step 2, last part: each hand works at a station by the bench or the door, as their role says, and trains the stats that work uses. [Details](big-town.md#step-2-last-part-hands-at-their-stations-version-258-10-december-2026)

## Balance (version 259, 10 December 2026)

Big-town step 4: a `balance` developer tool reports a town's work, homes, food and shops each day. A big town's shops now hire until about two in three grown-ups work, and a worker who is late still goes in. [Details](big-town.md#step-4-balance-version-259-10-december-2026)

## Large towns and cities (version 260, 10 December 2026)

Big-town step 5: `-town large` (150 to 200 people) and `-town city` (250 to 420), each with side streets, shops staffed and a shorter opening; custom towns go up to 420. [Details](big-town.md#step-5-the-sizes-version-260-10-december-2026)

## A busy street (version 261, 10 December 2026)

Fixes from playing a large town live: waits on a busy street stop only for someone who matters, walks and the journal leave out what is passed on the way, a look names the street, door names stay unique across streets, and "go home" or "go into" from inside a shop steps out first. Towns of 600–1000 can now be made for measuring. [Details](big-town.md#step-5-played-a-busy-street-version-261-10-december-2026)

## This log ends here (10 December 2026)

From now on each step's results are recorded only in the plan for that step ([AGENTS.md](../../AGENTS.md)). The next steps are [law and combat](law-and-combat.md), then dropping old saves, then [food and sleep](food-and-sleep.md) from step 8.
