# Roadmap and work prompts

Written 14 December 2026, from every plan and the owner's decisions to date. It sets the order and splits the work into streams that can run side by side, with a prompt for each item. The owner pastes a prompt into an agent to start that item. When an item is done, mark it here and move to the next in its stream.

[Where this is going](end-goal.md) is the purpose. Each item's own plan has the detail. This page is only the order and the prompts. [The master design, checked against the plans](master-design-coverage.md) lists every section of the design, where it stands, and the gaps still to decide.

## Current priority — playability repairs

**New features are paused by the owner.** Follow [Make the existing town play well](playability.md) before the numbered steps below. This takes priority over older sequencing notes.

1. Fix crashes, save failures and commands that do nothing.
2. Check the inline Play panel, its six groups, safe gifts and choices that fit the situation.
3. Repair conversation flow and wording, sound repetition and existing town combat.
4. Play complete days using the map, buttons and keyboard. Review with the owner before resuming features.

[Work blocks](work-blocks.md) and the daily game are already in the game. Repair what is there and defer additions.

## Working rules (every prompt starts from these)

- Read [AGENTS.md](../../AGENTS.md), [where this is going](end-goal.md), and the plan named in the prompt before coding.
- Keep simulation rules in `internal/simulation`, storage in `internal/storage`, and display in `cmd/sloptown`.
- Use the same rules for players and townsfolk. Players see only what their character observes.
- No fixed tuning numbers: use seeded ranges, or data a pack can change. No new experiment flags. Never name the first worker, `town/porter`, `town/clerk` or `town/guest` in new code ([clearing out the early test town](full-town-cleanup.md)).
- Everything added must be free and open ([decision 0004](../decisions/0004-free-and-open-content.md)). No other games' names in the docs.
- **Words go in the `.sql` files under `internal/storage/lexicon/`,** and are rebuilt into `words.sqlite3`. `words.sqlite3` is binary and can't be merged, so on a merge conflict in it, take either side and apply the other branch's `.sql` changes again.
- After each change, build, vet and run the short tests (`go test -short`) for the packages touched. The full check runs overnight or when the owner asks, and the printouts are recorded once, at step 26.
- Record results and anything found in the item's plan, and nowhere else. Commit on your branch, never push. The owner merges and pushes.
- Ask the owner before changing a requirement, or adding a paid or new dependency.

## The order from here (owner, 16 December 2026)

The owner settled every open priority on 16 December 2026. This is the order for the main line of work. The streams below keep their items, and this list says when each comes.

**The printouts and the full check (owner, 16 December 2026, later in the day):** the printouts are recorded once, at the very end of this list (step 26, before multiplayer and the release), with their marked copies, for the owner's one big read. Until then their replays are expected to differ, and nobody records them on the way. While working, only the short tests for the packages touched run; the full check (every test, the replays and the smoke run) runs overnight or when the owner asks for it. This replaces the two recordings below (after the clean-up and after the words push) and the full check after every batch. **After that read,** the owner decides whether [respect, resentment and empathy](relationships.md#maybe-later-respect-resentment-and-empathy-owner-18-december-2026) are worth adding; they are optional and may not be needed (owner, 18 December 2026).

**The order after varied layouts (owner, 17 December 2026, by the question tool):** step 2 (varied layouts, with everyone waking at home), then **step 8 (food and sleep), moved up**, then step 3 (speed at full size), then **the clean-up's step 7 (tests on full towns)**, which writes new tests on full towns; then step 4 onwards as listed. The steps keep their numbers. **Old fixed-start tests are deleted (owner, 17 December 2026, later):** they "need to be something in git history, not just marked as old." An old test that a change breaks only because it expects the old fixed start (the staff at work from the first minute, seed 42's scenes at fixed ticks) is deleted, not skipped or fixed; git history keeps it. The small tests written with each change are the new ones, and the clean-up's step 7 writes the rest of the coverage for full towns. Every remaining short test keeps passing after each change.

**Alongside everything, from now on (stream B, words):** moods worded by where they come from (built 15 and 16 December), conversation worded several ways in every voice, then the `{}` word slots (B2, with E2's word lists), and as many new fragments as the game can take. The owner reads them in the marked printouts and comments then.

Every item in the streams below has exactly one place here (owner, 16 December 2026, evening: "everything planned out"). Each step says what it includes, where its detail is, and **done when**: what has to work, and how it's checked, so a step ends clearly and the next begins. The short tests run as we go; the full check runs overnight or when the owner asks.

**Where things stand, 18 December 2026** (in the step numbers of that day, when step 10 was the plays, since folded into step 4). Done: steps 1 (with a few parts carried over), 2, 3, 4 and 10. Built and merged: step 5, step 6 (jobs, mentors and [body needs](body-needs.md)), step 7, with the hidden purposes (A19), and step 8. **The adult packs waited for step 6** (owner, 18 December 2026) and can start now. Step 9 was finished on 19 December 2026, with a playtest build to hand out. **Corrected 22 December 2026 (owner: "we need to do the steps in order"):** step 5 isn't finished, since rich talk part 2 (acts about topics, follow-up loops, lying, and free lines read by markers and a word scan; [rich talk](rich-talk.md)) was added to it on 21 and 22 December and isn't built; and step 9 still has its last map piece, more of the town drawn round you out of doors ([tile view](tile-view.md)). Next on the main line: rich talk part 2 and the words jobs (step 5), then step 6's leftovers and working together, that map piece (step 9), step 11's wildlife follow-ups, then step 12, and on as listed (see the check below).

**The roadmap checked for anything left behind (owner, 22 December 2026: "make sure u check the whole roadmap so we dont leave anything behind").** Steps 1 to 10 were gone through against their plans and the code. Two "not built" lines were stale and are corrected (going days without food, in `famished.go`; greeting someone who knows you, in `greetings.go`). Old "still open" notes that a later note or the code already settles are left as the history they are. What's really left, in step order:
- **Step 5:** rich talk part 2, not built: acts about topics, follow-up loops, lying that can be caught, and free lines read by markers and a word scan ([rich talk](rich-talk.md)). One playtest note belongs with it: some answers don't fit what was said ("Can you give me a hand?" answered "All right. Here's what we'll do." and the talk ended; [release and tools](release-and-tools.md)).
- **Step 6:** six tasks no job is given yet (watching the door or the room, serving at the cookhouse; `sloptown jobs` lists them as "nobody yet"), the line most shops share, "quickly, with a smile", and a shop closed for good never reopening under somebody new, nor its keeper looking for other work ([hidden purposes](hidden-purposes.md) put both in jobs). To check while there: roles named for the setting and roles doing different things at work ([workplaces](workplaces-and-economy.md), "Not yet").
- **Step 9:** more of the town drawn round you out of doors ([tile view](tile-view.md)); the playtest build was made (19 December 2026) but the step's done-when says it's in players' hands, which only the owner can say; Windows and Mac copies haven't been started (that check is already in step 28).
- **Placed later on purpose, not left behind:** card games being hard to start (step 11), hiking (step 12), rations and the free kitchen (step 12, the council; built 21 December 2026), a seeded plant in place of mint (growing, step 18), a river's own name and fish (the hunting and fishing pack), era, climate and region in the new-game menu (the slang step after follow-ups).

So the order from here (with the owner's moves of 22 December 2026): step 5 (rich talk part 2 with conversation follow-ups, then the words jobs: templates, Shakespeare quotes out, slang and emojis, era, climate and region), step 6 (its leftovers and working together), step 9's map piece, step 11's wildlife follow-ups (built 21 December 2026), then step 12.

### Where everything stands (27 December 2026)

Every item on this page has one of three marks: **✅ Completed**, **🟡 Pending** (started, with some left) or **⬜ Not started**. Whoever starts or finishes an item changes its mark here and in the list below, in the same commit as the work.

**Only these, in this order, for now** (owner, 28 December 2026): the last of the music (13e), the last of the building pack (13c), the calendar and time off (16), packs that fit together (13a), then step 14. The arcade Underslop goes on beside it with the other agent: the old times pieces first, then the rest of its list (the owner approved it all, 28 December 2026).

| Step | What | Status | What's left |
| --- | --- | --- | --- |
| 1 | Finish the clean-up | ✅ Completed |  |
| 2 | Varied layouts | ✅ Completed |  |
| 3 | Speed at full size and the first developer tools | ✅ Completed |  |
| 4 | The words push | ✅ Completed |  |
| 5 | Talk and relationships | ✅ Completed |  |
| 6 | Jobs | ✅ Completed |  |
| 7 | Finish the mystery | ✅ Completed |  |
| 8 | Food and sleep | ✅ Completed |  |
| 9 | The terminal and the new-game menu | 🟡 Pending | the playtest build into players' hands (the owner's) |
| 10 | Talk printouts for the owner's read | 🟡 Pending | the owner's reading, round by round |
| 11 | Hobbies, first part: no new places needed | ✅ Completed |  |
| 12 | New places | 🟡 Pending | see its parts |
| 12.1 | The built places' mini-games | 🟡 Pending | the tidying, mending and drill tasks at the new places |
| 12.2 | The edge of town, and hiking | ✅ Completed |  |
| 12.3 | Farms, the mill and the goods yard | ✅ Completed |  |
| 12.4 | The restaurant | ✅ Completed |  |
| 12.5 | The council's shelter | ✅ Completed |  |
| 12.6 | The rest of the missing places | 🟡 Pending | the arcade, allotments, village hall, swimming baths, observatory, ice-cream parlour, inns, market hall, laundry, dentist's and a few more are built; the bandstand comes with bands (13e); every other place is step 20's (owner, 28 December 2026) |
| 12.6a | Supply chains and money | ✅ Completed | selling what you make waits for materials (step 13) |
| 12.7 | Townsfolk going out in their free time | ✅ Completed | the inn and village hall join when they are built (12.6) |
| 12.8 | Base-game gaps: more sports, waiting, who was seen where, secrets | ✅ Completed | built, 27 December 2026; courts as places of their own go with the missing places (12.6) |
| 12.9 | The walking level: fitness that grows by walking | ✅ Completed |  |
| 12.10 | Five levels of friendship, with deeper talk | ✅ Completed |  |
| 13 | Shared systems for mods | 🟡 Pending | materials, wear and mending, gathering and making things are built |
| 13a | Packs that fit together, on the new-game screen | ✅ Completed | what a pack needs, goes with, opens up and clashes with, bundles, and making your own; each pack still to come says its own |
| 13b | The ghosts and ghouls pack, and the lore of slop | ➡️ Step 20 | moved to step 20 with the other packs (owner, 28 December 2026) |
| 13c | The building and construction pack | ✅ Completed | breaking and mending, plots, building a house by hand or as a game, building days, plumbing, taking homes and shops down, empty buildings, sheds, porches, garden walls, extra rooms, roofs and chimneys, your own rooms, cellars, noise, talk of buildings, townsfolk building houses on their own, the town's own places coming down, taller houses by era, building all day, and hearing less of it if you like. Later, with what they belong to: slop material (the packs that bring it), approvals in the paper (22), and inviting players to build (27) |
| 13d | Getting through a day in blocks | 🟡 Pending | planning a day, its playing by itself and its pace are built; tidying up in a block, townsfolk's plans being asked about and a line a day, to go |
| 13e | Music: your own songs | 🟡 Pending | brought forward from step 24 (owner, 28 December 2026); your songs, neighbours' music, playing an instrument, the shop, the street, playing together and bands are built; so are lending and giving, players you can carry, new pieces and orders at the shop, and singing; the owner's listening is left |
| 14 | Hobbies, second part: in the new places | ⬜ Not started |  |
| 15 | Clothes and furniture | ⬜ Not started |  |
| 16 | The calendar | 🟡 Pending | birthdays and ages are built; the rest isn't |
| 17 | Fighting as a choice | ⬜ Not started |  |
| 18 | Growing's last parts | ⬜ Not started |  |
| 19 | The harsh weather and house fire packs | ⬜ Not started |  |
| 20 | The rest of the packs, in the owner's order, with the ghosts and ghouls and the lore of slop | ⬜ Not started |  |
| 21 | The big town's later steps | ⬜ Not started |  |
| 22 | The newspaper | ⬜ Not started |  |
| 23 | Lives that move on and towns that last | ⬜ Not started |  |
| 24 | Sound and the arcade | 🟡 Pending | the first-person [arcade Underslop](arcade-underslop.md) goes on with the other agent (owner, 28 December 2026) |
| 25 | Beyond the walls: the underground and two monster packs | ⬜ Not started |  |
| 26 | The printouts, at the end | ⬜ Not started |  |
| 27 | Servers with their own mods, and multiplayer | ⬜ Not started |  |
| 28 | Getting ready for release | 🟡 Pending | the playtest build and the first developer tools are built; the rest isn't |
| 29 | The store release | ⬜ Not started |  |
| Alongside | The adult packs | 🟡 Pending | the brawler's: what waits for materials, and magic wands; the hard life pack isn't started |

### The main line

1. **[✅ Completed]** **Finish the clean-up** ([full-town clean-up](full-town-cleanup.md), A3 and A4). What's left: kneading becomes a making task (step 3, part 6, done 16 December 2026); then all six kinds of task as data for every place and role, and the player's workplace a seeded pick among any of the town's places (part 4, piece 3; the owner moved the six kinds here from jobs, 16 December 2026); the separate staff list folds into the business code; the two-circle scene is rebuilt on a generated place (its ~60 skipped tests come back or are retired); then step 4 (no fixed cut-offs), step 5 (the ~420 constants marked) and step 7 (tests on full towns, several seeds and settings). Step 6, the words swept for the workplace, moves to the words push (step 4 below), so no sentence is reworked twice (owner, 16 December 2026).
   **Owner, 17 December 2026:** finish the small parts (the two-circle scene, the first-cast names in tests, step 4), then go to step 2. Step 5 (the constants) and step 7 (tests on full towns) carry over; the tests keep their food places until then.
   **Status, 17 December 2026:** the small parts are done: the workplace and the player's job are any of the town's (part 4, piece 6), the two-circle scene runs on the street with its tests back, no test names the first cast, and a smaller town picks its places by seed (step 4's first half). Carried over: step 4's second half (helpers, hands and shop counts scaling smoothly with size), step 5 and step 7. Next: step 2, varied layouts.
   **Done when:** no code or test names the first cast (a test checks it); `Town.Staff` is gone; seeds give workplaces of many kinds and roles, each with its own work; no place or role is without a task; no test is skipped "until rebuilt"; the constants list is in the plan with each marked; the short tests pass.
2. **[✅ Completed]** **Varied layouts** ([procedural towns](procedural-towns.md#world-generation-round-two-owner-16-december-2026), 1b): the town's layout varies by seed; buildings can have upstairs (flats above shops, stairs, two-floor homes); the player starts on their workplace's doorstep, not the old corner square.
   **Done when:** three seeds give visibly different streets, at least one with an upstairs you can walk to, and no test depends on the old start square.
   **Status, 17 December 2026: done.** Everyone wakes at home; stairs, houses with bedrooms upstairs and flats over shops; the street drawn from a seeded plan, straight, bent, a crossroads or round a square or green, as a lane or with pavements; rivers with bridges; hills with steep lanes and steps. `TestVariedLayoutsAreDone` checks the done-when line ([plan](procedural-towns.md#varied-layouts-the-plan-roadmap-step-2-17-december-2026)). Next, by the owner's order: food and sleep (step 8), then speed (step 3).
   **The start (owner, 17 December 2026):** everyone wakes at home on the first morning, player and townsfolk alike, and walks to work; the player's home gets a plot of its own first ([plan](procedural-towns.md#varied-layouts-the-plan-roadmap-step-2-17-december-2026)).
3. **[✅ Completed]** **Speed at full size and the first developer tools** (owner, 16 December 2026, so every later step is easier to debug). Speed (G2): measure a played day on the largest town (420 townsfolk), fix the slowest parts, and add a test that fails when a turn passes the budget. Memory use is noted beside it, with no fixed limit (owner, 16 December 2026). **The first developer tools** (the first part of G11): the chain of causes behind an event, a person's notebook as it was on a past day, and a headless "run N days"; the full set and the documentation stay at step 28. The small nightly campaign (about 10 seeds a game week) moved to step 28, with the full 100-run campaign (owner, 17 December 2026).
   **Before it starts (owner, 17 December 2026):** "make sure we don't have anything in there unnecessary, only things that will be helpful for the rest of the game's development." The step's list (speed, the budget test, the three developer tools, the nightly campaign) is gone through with the owner first, by the question tool, and anything that won't help later work is cut or moved. **Gone through the same day:** all kept (timing and fixing a full day, the turn-budget test, the short tests' time, memory use noted, run N days headless, the chain of causes, a past day's notebook) but the nightly campaign, which moved to step 28.
   **Done when:** before and after times are in [test speed](test-speed.md), the budget test exists, and the short tests' time is recorded before and after; the three tools work from the command line.
   **Status, 17 December 2026: done.** Speed: a played day on 420 townsfolk went from 160 s to about 65 s (45 ms a turn on average, 124 ms the slowest, 72 MB in use at the day's end); `TestTurnsStayWithinTheBudget` runs in the full check; the simulation's short tests went from 351 s to 307 s ([test speed](test-speed.md) has the details). The first developer tools, from the command line:
   - `sloptown run -days N [-town SIZE] [-seed N] [-db PATH]` plays a town with nobody at the keys and prints each day's turn times, memory and events by kind; into a save, it keeps a checkpoint at the start and at each day's end.
   - `sloptown notebook -db PATH -actor ID -day N` shows a notebook as it stood at the end of a past day, rebuilt from the last checkpoint from then or before; a save with none says so.
   - `sloptown why -db PATH -event N` gives the chain of causes behind an event: what led to it in its turn, and what the one who acted knew beforehand of whoever they acted on, with who passed each piece on, back to whoever saw it. It reads only what the town already records.
   - **Found on the way:** a replay stopped at the first card game, sport, performance or mirror anyone used, in every save, before this step too: events carrying one were compared by pointer. Replays now compare events as saved (`TestAReplayGoesThroughAGame`).
4. **[✅ Completed]** **The words push** (B2 and E2; [richer words](richer-words.md) steps 2 to 5), starting with the clean-up's word sweep (its step 6: lines that assume the first cast become slots). **The sweep clears the old single workplace from the code for good (owner, 17 December 2026: "we are done with it once and for all"):** fallback words, phrase IDs, identifiers and the timeline store use the workplace's own seeded name or a slot. Only the catalog's rows may name that kind, as one seeded pick among many. The docs were reworded the same day (the recorded printouts stay as recorded until the roadmap's end): places with a feel, histories for objects, things to read, people in the moment, WordNet's synonym lists. Slots know a word's **role and form** (`{verb-ing}`, `{adjective}`, `{exclamation}`: walk, walking, walked), so packs only add tagged lists; the expletives pack depends on this (owner, 16 December 2026). Also **tone in conversation** (master design 14.8) and **shadow sides** ([shadow sides](shadow-sides.md), master design 40), built so step 5's relationships and the grown-up pack's intimate scenes can read them ([relationships](relationships.md#shadow-sides-in-love-and-intimacy-owner-16-december-2026)). **The plays join this step** (owner, 17 December 2026; they were step 10, B1): [all of Shakespeare's plays](narration-engine.md#all-of-shakespeares-plays-owner-request-14-december-2026) steps 2 to 4, the new kinds of story moment (crossed affections, the town's past, the culprit's own deed), the histories and remaining tragedies, and each part of a big town breaking ties its own way. Only "a rise to office" waits, for the council at step 12.
   **Done when:** conversation, weather and places use slots with role and form; the WordNet lists are in the catalog; the player can choose a tone in talk and it changes how the other person takes it; shadow sides are seeded and show in talk; the marked copies name every slot; the plays' steps 2 to 4 are built, all but a rise to office.
   **Status, 18 December 2026: done.** [Words and tone](richer-words.md#roadmap-step-4-18-december-2026), [shadow sides through drift and repair](shadow-sides.md#words-push-18-december-2026) and [38 story shapes](narration-engine.md#all-of-shakespeares-plays-owner-request-14-december-2026) are built, with [a second pass of words](richer-words.md#a-second-pass-over-step-4-18-december-2026) the same day. [Pack authors can add tagged spellings](../content-packs.md#adding-words-to-slots). Relationships take up the seven leanings in step 5. A rise to office came with the council in step 12 (built 21 December 2026).
5. **[✅ Completed]** **Talk and relationships** (B5 to B8): greetings and the depth answers (B5, [depth](depth.md)); group talk's last parts (B6, [group talk and feelings](group-talk-feelings.md)); humour (B7, [humour](humour.md)); relationships, the same way for love, friendship and family (B8, [relationships](relationships.md)). Courtship tuning moved here from jobs. **Rich talk** ([rich talk](rich-talk.md); owner, 21 December 2026): a turn of talk is an act (ask, tell, promise, refuse, confide, lie, warn, invite…) about a topic the speaker knows (a person, place, event, object, rumour), with follow-up loops that run for days, and answers that depend on who's asked; talked through with the owner before it's built. The test: AI agents talking only through Slop Town's conversation could say what they mean. Moved ahead of jobs so the adult packs can start (owner, 16 December 2026).
   **Done when:** each plan's steps are marked built; shadow sides change who people fall for and how their relationships go; flirting, dates, moving in, quarrels and breaking up happen among townsfolk and can happen to the player; courtship is measured again over three weeks and the owner agrees the rate looks right. The adult packs' track starts after step 6 (below).
   **Status, 18 December 2026.** B5 to B8 are built, given [a second pass](relationships.md#a-second-pass-18-december-2026) and merged into main. Measured again over three weeks in 32 towns, 8 of 49 people hoping for love found someone. The owner asked for it to be more common (18 December 2026). With answers now [checks with modifiers](stats.md#checks-with-modifiers-owner-18-december-2026), it is [10 of 49](relationships.md#answers-become-checks-18-december-2026). Then first dates were made easier, as the owner agreed: [15 of 40 townsfolk hoping for love dated, and 9 became couples](relationships.md#first-dates-made-easier-18-december-2026). With people also [going to see the one they're drawn to](relationships.md#going-to-see-the-one-theyre-drawn-to-18-december-2026) in the evening, 20 of 40 dated, as aimed for, and 8 became couples, a little under the 10 aimed for.
   **The words jobs join step 5** (owner, 22 December 2026, by the question tool; they were in step 12): all the talk and words work happens together, after rich talk part 2, in this order:
   - **The fixed lines become templates** (owner, 21 December 2026, by the question tool): the 569 sentences shown in play that have no slot at all (replies, greetings, check-ins, moods, grief, scene sounds, the doing-things lines, card and sport narration, the day's recap, hunger, the council) get slots and longer word lists, 8 to 12 words where a line is seen often, the most-seen first, each read with `TestEverySlottedLineReads`. Commands, help and error messages, names and the paused journal stay plain ([follow-ups](follow-ups.md#the-fixed-lines-become-templates-owner-21-december-2026)). **The Shakespeare quotes leave the base game** in the same step: check whether they still show in play, take them out, and keep any the murder mystery pack uses inside that pack.
   - **Slang and emojis** (owner, 21 December 2026; [richer words](richer-words.md#slang-and-emojis-owner-21-december-2026)): slang by era and by person, and emojis for how a line lands, always through word slots, with an on/off switch in Settings.
   - **Era and climate in the new-game menu, and era words** (owner, 21 December 2026, by the question tool): the new-game menu gains Era and Climate, each with Surprise me so the seed can still pick; climate is built with it (cold, temperate, hot, dry, wet) and feeds the weather, gardens, birds and gathering. In the same words work as slang, word lists get era tags, so a historical town says old-time words and a future one futuristic words: the lines stay single, only the slot words change ([richer words](richer-words.md#slang-and-emojis-owner-21-december-2026), [terminal](terminal.md)). Climate's effect on gardens and gathering is added when those are built (gathering in step 13, growing in step 18; owner, 22 December 2026).
   - **A Midwest region beside the English one** (owner, 21 December 2026, by the question tool), built in the same step: the new-game menu gains Region (English, as now, or Midwest, with Surprise me). It goes all the way: talk and spelling (mom, soda, "ope", color, neighbor), place names (a diner, a grocery store, a bait shop where English has a tea room, a greengrocer's, a fishmonger's), dollars and Fahrenheit, and the towns themselves (grain elevators, a main street with a diner, church suppers, corn and soybean farms, tornado weather for harsh wether mod). Words and places carry region tags as they carry era tags, so lines stay single; place kinds, money, units and town features read the region the same way ([richer words](richer-words.md#a-midwest-region-owner-21-december-2026)).
   **Status, 23 December 2026: done.** Rich talk part 2 (its steps 2 to 7), slang and emojis, era and climate, the Midwest region and the Shakespeare quotes leaving are built and merged; the last of the fixed lines became templates in word batches 24 to 26, with 49 kept plain on purpose ([follow-ups](follow-ups.md#the-fixed-lines-become-templates-owner-21-december-2026)). Next: step 6's leftovers (owner, 23 December 2026).
   **Conversation follow-ups join step 5 too** (owner, 22 December 2026, splitting step 12's follow-ups by fit): conversation that comes back with an ending is rich talk part 2's follow-up loops ([follow-ups](follow-ups.md), part 4).

6. **[✅ Completed]** **Jobs** (A5; [workplaces](workplaces-and-economy.md) step 4 and "Standing at work"). **Food, the toilet and tiredness at work, and in every other activity** (owner, 18 December 2026), as [one shared rule](body-needs.md) that hobbies, the arcade and packs use too. The six kinds of task are already data from step 1; this step adds doing them by a few choices along the way or a mini-game, and: choosing a job or applying, seeded shifts and working weeks, standing at work, **effort and degrees of success** (master design 12.3, 12.5), shops that bar someone (9.6). **Staffing that scales smoothly with the town's size** comes here from step 1 (owner, 18 December 2026): helpers, hands and shop counts from seeded ranges, with no jump at 24 people, so small towns have jobs to apply for too. **Mentors** (B3, [mentors](mentors.md)) come here, since jobs are the first thing they teach; on easy the default mentor also teaches the game.
   **Status, 18 December 2026.** Built, and merged into main after [a review](workplaces-and-economy.md#review-before-merging-18-december-2026). [Jobs and staffing](workplaces-and-economy.md#roadmap-step-6-on-jobs), [body needs and breaks](body-needs.md#step-6-implementation-and-checks) and [mentors](mentors.md#roadmap-step-6-implementation-and-checks) have results and limits. Build, vet, short tests for all four affected packages and the catalog check passed.
   **Working together joins step 6** (owner, 22 December 2026, from step 12's follow-ups): shared moments on shifts, so work isn't the same small game over and over ([follow-ups](follow-ups.md), part 1).
   **Leftovers, done 23 December 2026** ([workplaces](workplaces-and-economy.md#roadmap-step-6s-leftovers-23-december-2026)). The six tasks listed as "nobody yet" are done by the door, as a second duty. The serving lines are each place's own. A shop closed for good opens again under somebody new, and its keeper looks for work. Working together's last two pieces are built: a slow hour's chat, and a carrier's drop-in. Roles are named for the setting. A village that couldn't be made now can be. Not done: role names by region.
   **Done when:** a new game offers a job, the seed's pick or applying; townsfolk apply by the same rules; effort changes outcomes, with results between yes and no; a mentor can explain a job; a small town has places that hire; [body needs](body-needs.md) are done for work and the activities already built; the short tests pass.
7. **[✅ Completed]** **Finish the mystery** (A9, [murder mystery](murder-mystery.md) step 10), then the other hidden purposes (A19, [hidden purposes](hidden-purposes.md)): an old secret, a missing person, a debt and a big decision, built in this step (owner, 18 December 2026). **Seeing an arrest as a moment of the story,** for the one taken and whoever sees it (town-28-overhearing), moved here from step 8 (owner, 17 December 2026).
   **Status, 18 December 2026:** [the mystery's step 10](murder-mystery.md#step-10-finishing-the-mod-18-december-2026) is built and merged: the body found by whoever comes across it, words at the graveside, visits to the grave. Callers and the arrest moment were already built. A19 is built too: its four kinds are in [hidden purposes](hidden-purposes.md#results). The owner chose the kinds, how many, and to build them now in this step ([hidden purposes](hidden-purposes.md)).
   **Done when:** the body is found by whoever comes across it, mourners speak at the graveside, the grave can be visited, callers find the bereaved where they are; an arrest is a moment of the story for the one taken and whoever sees it; A19's four kinds are built and can each be found fairly.
8. **[✅ Completed]** **Food and sleep** (A13, [food and sleep](food-and-sleep.md) from step 8): the toilet, then vegan-only towns (with the coop's plant-food eggs), then the done-when check. **Going days without food was built first** (17 December 2026), when the step was moved up to come after step 2; **the rest waits for the step's own turn, after step 7** (owner, 17 December 2026), and seeing an arrest moved to step 7. **Rations when a food chain breaks, and the free kitchen the hungry can go to, came with the council at step 12** (owner, 17 December 2026, by the question tool; [built 21 December 2026](council-and-care.md#part-4-the-free-kitchen-and-rations-built-21-december-2026)).
   **Status, 18 December 2026:** built: [the toilet and vegan-only towns](food-and-sleep.md#roadmap-step-8-the-plan-17-december-2026).
   **Done when:** the plan's remaining steps are marked built and the short tests pass.
9. **[🟡 Pending]** **The terminal and the new-game menu** (stream C, [terminal](terminal.md), [travel](travel.md), [difficulty](difficulty.md)): the free action a turn on hard and up (C3), "Town map" and "Look closer" in the menu (C1), `examine 2` (C2), the drawn map (C4), the mouse (C5), the game window (C5b), **with the pieces every mini-game shares** (owner, 24 December 2026): the window's boards for cards, chess and the jobs' mini-games, built here as part of the UI so the arcade at step 24 finds them already made; the games' rules and townsfolk playing them stay in their own steps; the jobs' five mini-games, one per task kind, a mix of puzzles and timing, counting like a good roll, sized by difficulty ([workplaces](workplaces-and-economy.md#how-a-shift-plays-owner-15-december-2026); owner, 24 December 2026), choosing a font (C6), and `slopview`'s next items (C7). **The action button** (C8; owner, 18 December 2026): beside the walking buttons, a button that gives everything you can do with a person or thing near you, so the whole game can be played in the terminal alone or with the page's buttons alone ([plan](terminal.md#the-action-button-owner-request-18-december-2026)). **Everything seen gets a tile** (owner, 22 December 2026; [tile view](tile-view.md#everything-seen-gets-a-tile-owner-22-december-2026)): animals and bugs the character has seen show where they were seen, a good look-closer roll can bring up a tile, things dropped or let go stay visible, pictures for stairs, animals, bugs and kinds of item, and a bigger map with zoom, for players who play mainly on the map. Started early, 22 December 2026, at the owner's word. **The new-game menu** (G1): every choice in one menu, including who the player is (background and reason for being in town).
   **The collection viewer** (owner, 22 December 2026, by the question tool): a small window of its own, apart from the game window, the first-person arcade and the Underslop, for looking at things you have: a bug in your jar, a card, a chess set, a painting; packs add theirs when built (birds, the arts pack). Pictures only under free, open licences; old public-domain natural history drawings first, photos only where no drawing exists, with their credit shown in the viewer ([pastimes](pastimes.md#the-collection-viewer-owner-22-december-2026)). **One window with the game window** (owner, 24 December 2026: "the window will be used for the mini games like chess and cards"): your things and the game you sit at are two views of the same small window. **Built 24 December 2026**, with old drawings of the base game's bugs ([pastimes](pastimes.md#the-collection-viewer-owner-22-december-2026)).
   **Then the rest of step 1's clean-up** (owner, 18 December 2026): the ~420 constants marked, and the tests moved to full towns ([full-town clean-up](full-town-cleanup.md), its steps 5 and 7).
   **Then a playtest build** (owner, 16 December 2026): a build a few real people play, so problems show before the long run to release. What they find goes into the plans as bugs.
   **Status, 24 December 2026:** the map's last piece is built (the street's houses and shops behind their doors, and the map remembering street already seen; [tile view](tile-view.md#out-of-doors-the-streets-buildings-and-the-maps-memory-owner-23-december-2026)), and so is the collection viewer with its old drawings. Step 1's clean-up was done on 19 December ([full-town clean-up](full-town-cleanup.md), steps 5 and 7). What's left is the playtest build, which is the owner's to put in players' hands.
   **Done when:** each item is marked built in its plan, everything is playable with Up/Down + Enter and a screen reader, a whole day can be played in the terminal alone and with the page's buttons alone, the flags still work for scripts, and the playtest build is in players' hands.
10. **[🟡 Pending]** **Talk printouts for the owner's read** (owner, 23 December 2026; [talk printouts](talk-printouts.md)): once the conversation and richer-words work is done, and before anything on step 11 (already built on 20 December, so in practice before step 12), printouts of conversations alone, not whole games: short scenes like the ones the tests set up, each a situation (at work, intimacy, sport, bugs, a date, small talk, a grudge, grief, a lie caught, a warning, a promise kept or broken, drink, and many more, with the grown-up packs' scenes too: expletives, the burlesque show, the night-time intimate scenes), so the owner can read them fast for coherence, how natural the loops and the flow are, tone, and whether each person stays themselves while their mood shifts. It runs as a loop: read, send what's off back to the words and talk work, print again, read again, until the owner says the talk feels right; the first read is expected to find things. Talk that's off must be caught here, never by players, who would notice at once and find the game broken. These are not the recorded printouts at the end (step 26). (Story pulls and the plays, once step 10, were folded into step 4 on 17 December 2026.)
    **Status, 24 December 2026:** the printouts are built (`sloptown talk`, sixteen scenes; [talk printouts](talk-printouts.md#built-the-printouts-first-piece-24-december-2026)), and round 1 (the sixteen scenes in three towns) is written beside the project for the owner's first read. Rounds 1 and 2 have been read and fixed from ([talk printouts](talk-printouts.md)); the loop goes on until each file's conversation matches its name and has plenty of depth (owner, 24 December 2026).
11. **[✅ Completed]** **Hobbies, first part: no new places needed** (stream D): the sports (D1; the other agent's branch is already merged, so this is only what its plan still lists), bug collecting step 2 (D2) with the **bug collector's pack** and its species data (E1), pets and small gardens (D3) with wild animals in the base town (master design 30), and the pastimes that need no new place: bingo, draughts, dominoes (D4b).
    **Done when:** each is marked built in its plan. **Built and merged 20 December 2026.** Left for later, by choice: courts, greens, pools and combat sports, and species for more countries in the bug collector's pack.
    **Wildlife follow-ups join step 11** (owner, 22 December 2026, from step 12's follow-ups): a sighting goes somewhere (a fox that comes back, a bird heard then found), with listening beside looking ([follow-ups](follow-ups.md)). Built 21 December 2026 ([follow-ups](follow-ups.md#part-3-wildlife-follow-ups-first-piece-built-21-december-2026), part 3), so step 11 is done.
    **Before step 12 (owner, 20 December 2026, by the question tool): flipping slotted words.** First [a look's words](body-needs.md) in the new game (built 20 December 2026), then [choosing your words carefully](richer-words.md#choosing-your-words-carefully-owner-20-december-2026) in talk, where the words picked change how a line lands.
**Before step 12 (owner, 22 December 2026):** time goes on the richer words and talk (the word batches, [rich talk](rich-talk.md)) and on getting the feel of the UI right (the map, its sprites, the new-game screen), as now, before step 12 starts. The owner sees this as a huge part of the game.

12. **[🟡 Pending]** **New places** (A6, [workplaces](workplaces-and-economy.md) step 5, [council and care](council-and-care.md)), a few at a time, including the places raw materials come from (a wood, a quarry, a mine, a clay pit, by the seed; [gathering](gathering.md)): florist and apothecary first, then the fire station, the builder's yard, the hospital, the council (joinable, and with it the free kitchen and rations when a food chain breaks, moved here from step 8 by the owner, 17 December 2026), the job centre, the undertaker's, the goods yard, farms and the mill, **hiking** out to the woods and the like, alone or together ([travel](travel.md#running-built-20-december-2026); owner, 20 December 2026), the rest of the missing list, and a restaurant wherever the town allows. **A rise to office** (the plays' last new kind of moment, for the histories) comes with the council (owner, 17 December 2026). **The fire station and the builder's yard stay light here** (owner, 20 December 2026: "leaving most of the fire and building until the fire mod and the separate build and materials mod … it will also go with the cloth mod and furniture; in step 13 we will get this shared mod system all figured out"): the places, their staff and shifts and everyday work come now; fires, damage and building wait for the [house fire](mods.md#a-house-fire-pack) and [building](mods.md#a-building-and-construction-pack) packs, which are worked out in step 13 with materials, clothes and furniture.
    **Done when:** each place on the list does something in town (people can get, make, learn or feel something there) and is marked built.
    **Status, 24 December 2026.** Built: the florist and apothecary ([workplaces](workplaces-and-economy.md#built-and-checked-on-florist-apothecary-step-12)), the fire station and builder's yard ([workplaces](workplaces-and-economy.md#built-and-checked-on-fire-builders)), the council with the free kitchen, rations and a rise to office ([council and care](council-and-care.md), parts 1 to 5), the hospital ([council and care](council-and-care.md)), the job centre and the undertaker's ([workplaces](workplaces-and-economy.md#step-12-job-centre)), and townsfolk going out, first piece (lunch out and errands; [follow-ups](follow-ups.md#part-2-townsfolk-going-out-first-piece-built-21-december-2026)).
    **The rest, in the owner's order** (owner, 24 December 2026, by the question tool):
    1. **[🟡 Pending]** **The built places' mini-games made coherent and fun:** the florist's, apothecary's, fire station's, builder's yard's, hospital's, council's, job centre's and undertaker's work and choices played through and put right, so each is worth a shift ("make sure the … mini game is coherent and fun"). **The owner's answers (24 December 2026, by the question tool):** two or three tasks a place, each of a different kind with its own mini-game (the fire station keeps its kit, keeps the fire watch and drills; each builder's trade its own work; the florist arranges and tends the stock); the hospital's, council's, job centre's and undertaker's own acts get a mini-game where one fits, their menus as they are; and a shift is lively with all four: moments with townsfolk who come in with their own reasons, small things going wrong, getting better showing, and colleagues beside you. The hitches about deliveries and money join the real chains and money in this step ([workplaces](workplaces-and-economy.md#the-jobs-mini-games-owner-24-december-2026-by-the-question-tool)).
    2. **[✅ Completed]** **The edge of town:** the wood, quarry, mine and clay pit by the seed ([gathering](gathering.md); the gathering itself is step 13's), with **hiking** out to them, alone or together ([travel](travel.md#hiking-owner-24-december-2026)).
    3. **[✅ Completed]** **Farms and the mill, with real growing** (owner, 24 December 2026: all in step 12, moved from step 18): farms, orchards, allotments and greenhouses growing real produce by season and climate ([growing](growing.md)), the mill, and the **goods yard**'s dispatcher keeping the chains in step ([workplaces](workplaces-and-economy.md); what it adds over the council's extra carrier is in [supply chains](supply-chains.md#streamlining-14-december-2026)). **Built, 26 December 2026.**
    4. **[✅ Completed]** **The restaurant, both ways** (owner, 24 December 2026): its own building (the street kind) or a dining room in a manor, a park pavilion or a workplace big enough, the seed picking by what the town has ([town places](town-places.md#where-a-restaurant-can-be)). **Built, 26 December 2026,** with a menu that follows the season and the deliveries.
    5. **[✅ Completed]** **The council's shelter** (owner, 24 December 2026, moved here from no step): beds and the free kitchen's meals for anyone, player or townsperson, who has lost a home or their money ([council and care](council-and-care.md)). **Built, 26 December 2026.**
    5a. **Every game at the arcade** is step 20's now (owner, 27 December 2026).
    6. **[🟡 Pending]** **The rest of the missing places, all of them, a few at a time** (owner, 24 December 2026): every place in [Places a town is still missing](workplaces-and-economy.md#places-a-town-is-still-missing-14-december-2026) and [More places and jobs](workplaces-and-economy.md#more-places-and-jobs-owner-14-december-2026-as-many-as-we-can-think-of) that fits the town's era and setting, each doing something. The magistrates' court waits for the law (step 17); the casino is step 14's and transport's depot step 21's. **The order from here (owner, 27 December 2026, by the question tool):** the inn, the market hall, the laundry and the dentist's, then step 13. The other places, and the first part's tidying, mending and drill tasks, come after it. **The inn is built (27 December 2026):** rooms for the night with breakfast, supper and ale by the fire, darts and skittles, and lodgers; stories and songs of an evening are next.
    6a. **[✅ Completed]** **Supply chains and money, moved here** (owner, 24 December 2026, by the question tool: "lets do supply chains in step 12 and money as well"): the chains beyond goods (jobs, the law, care and games as three-part chains; [supply chains](supply-chains.md) step 6, A17, from step 21), and money's later steps (taxes into the council's budget, earning from hobbies, selling or swapping what's grown; [money](money.md) steps 6 and 7, A16, from step 18). Paying for clothes, furniture, the gym and the cinema still comes as each is built. The chain gaps the owner chose, all in this step: the new places' deliveries, the chains beyond goods in the order jobs, care, funerals, games, learning (the law's waits for step 17), the round walked for real, and townsfolk taking on chain requests as the player does ([supply chains](supply-chains.md#steps)). The money gaps the owner chose: taxes from sales and wages into the council's budget, no rent (council homes), savings at the bank, townsfolk shopping by need, businesses in trouble, funerals paid by the council, plain money words, and real money by region: dollars in the Midwest, pounds in English towns ([money](money.md#steps)).
    7. **[✅ Completed]** **Townsfolk going out in their free time, by nature and day** (owner, 24 December 2026): evenings and days off, each picks by nature and liking (the outgoing to the pub, inn or village hall; the active on a hike; the introverted to the library, park or allotment), sometimes asking a friend along, with seeded favourite spots ([follow-ups](follow-ups.md)).
    8. **[✅ Completed]** **Base-game gaps the owner answered (24 December 2026, by the question tool):** sports as turn-based games in the game window, one engine with sports as data ([hobbies and play](hobbies-and-play.md)); a wait goes on when someone only passes by ([depth](depth.md)); light notes of who was seen where, so friends' accounts check out ([narration engine](narration-engine.md)); and secrets kept or let slip by nature and trust ([depth](depth.md)).
    9. **[✅ Completed]** **The walking level** (owner, 27 December 2026): how far someone walks before tiring is a hidden level of their own, starting from the seed and their strength and growing by walking until tired and resting ([stats](stats.md#the-walking-level-owner-27-december-2026-built-the-same-day)).
    10. **[✅ Completed]** **Five levels of friendship** (owner, 27 December 2026): friend, good friend, close, super close and closest, each opening deeper talk that helps reach the next, and each adding one more in a fight side by side ([relationships](relationships.md#five-levels-of-friendship-owner-27-december-2026-built-the-same-day)).
    **Townsfolk going out stays here** (owner, 22 December 2026, splitting the follow-ups by fit): townsfolk going out to the town's other spots comes with the new places to go to, right after the council ([follow-ups](follow-ups.md)). The other follow-ups moved: conversation to step 5, working together to step 6, wildlife to step 11.
    
13. **[🟡 Pending]** **Shared systems for mods** (A8, [mods](mods.md), [materials](materials.md)): damage and condition, crafting recipes as data, chains with several inputs, skills as data, and **gathering raw materials** (wood, stone, clay, ore, coal and the rest, as a seventh kind of task that starts the supply chains; [gathering](gathering.md), owner 16 December 2026). **To settle here: several speech mods together** (owner, 21 December 2026): when mods from different makers each bring their own lines and words, how they merge and which wins (load order or best fit by era, region and nature; adding to a list or replacing it; two mods rewriting one line, mixed, chosen or flagged by packcheck; reading every combination a bundle loads). Talked through with the owner at this step. **Speech mods per person** (owner, 21 December 2026): with several speech mods ticked (the base English, the Midwest, an old-timey one), each townsperson and player talks in one of them, drawn by the seed at random, not by their nature; in the new game you can choose your own character's way of talking while everyone else keeps theirs. Every speech mod is vetted (its lines read filled, as the base game's are) before it can be ticked. **Also (owner, 22 December 2026):** packs that need other packs say so, starting with Slop Waves needing the brawler's pack and the magic mod, and the shared fight numbers the brawler's pack and the maze both use; Slop Waves itself stays in step 25.
    13a. **[✅ Completed]** **Packs that fit together, on the new-game screen** (owner, 27 December 2026). A pack already lists the packs it needs, and a new game loads them first and in order, or isn't made if one is missing. All of it is built, so the player can see it and the right town comes out:
      - ticking a pack ticks the ones it needs, and says so ("needs the grown-up pack"); unticking one says what else goes with it;
      - what another pack would open up, such as the drug trade, which needs two together;
      - packs say what they go well with and what they don't work with, and the screen warns before the town is made ([bundles](mods.md#bundles-owner-request-14-december-2026));
      - bundles: one name for a set that packcheck has checked together, offered on the same screen, and `newbundle` for making your own;
      - **Built, 27 December 2026** (`pack_fit.go`): the first three. A pack's file can say `goes_with`, `clashes_with` and `opens` ([content packs](../content-packs.md)). A clash is warned of, not refused. Nothing about an adult pack is told to somebody who hasn't said they're an adult. **Each pack says its own since 29 December 2026:** the magical mod and the mystery go together; the brawler's pack goes with the building pack and the expletives, and opens fighting with magic beside the magical mod, and the quiet trade beside the grown-up pack; the clubs and the burlesque go together. Only the adult packs name an adult pack. The example for pack makers isn't offered to players any more (it still loads with `-mod`). **Bundles are built too** (`internal/content/bundle.go`, `cmd/sloptown/bundles.go`), with *A whodunit* and *Hedge and hearth*; the other agreed ones wait for their packs;
      - packs whose needs come from here: Slop Waves (the brawler's pack and the magic mod), and later the building pack for those that want it.
    13b. **[➡️ Step 20]** **The ghosts and ghouls pack, and the lore of slop**, moved to step 20 with the other packs (owner, 28 December 2026).
    13c. **[✅ Completed]** **The building and construction pack** ([mods](mods.md#a-building-and-construction-pack)), moved here from step 19 (owner, 27 December 2026, by the question tool), so clothes and furniture (step 15) can use it. The [house fire](mods.md#a-house-fire-pack) pack stays in step 19 and uses the same shared system.
    13d. **[🟡 Pending]** **Getting through a day in blocks** ([town clock](town-clock.md#getting-through-a-day-owner-28-december-2026)), started before the ghosts and ghouls (owner, 28 December 2026: "start the day blocks").
    13e. **[🟡 Pending]** **Music: your own songs** ([sound](sound.md#music-comes-first-now-owner-28-december-2026)), brought forward from step 24 (owner, 28 December 2026).

    **The order inside step 13** (27 December 2026):
      1. materials and kinds of thing as data ([materials](materials.md#steps), step 1): built, 27 December 2026;
      2. damage, wear and mending, and skills as data (steps 2 to 4): built, 27 December 2026;
      3. gathering, by hand or with a tool ([gathering](gathering.md)): the first part built, 27 December 2026;
      4. making things, with recipes that need several ingredients, and selling them (step 5): built, 27 December 2026;
      5. **everything in town can be made:** the check below: built, 27 December 2026, all but whole buildings, which are the building pack's;
      6. packs that fit together (13a), and speech mods for each person;
      7. the building pack (13c).

    **The owner's answers for step 13 (27 December 2026, by the question tool):**
      - **A missing ingredient means it isn't made.** Nothing is swapped in; the thing waits until every part has come.
      - **Everything in town can be made,** from whole buildings down to small things, so no chain may end in something nobody can make or gather. A test walks every thing's recipe back to raw materials and fails on any dead end; a dead end means a new thing or recipe is needed. Only special things, such as the Creep Sheet that shows you your numbers, can't be made.
      - **Slop material is the best there is for fortifying.**
      - **What you gather** you can make things with, sell (to a trade, or on a market stall), or bring to a shop whose delivery didn't come. A tool gets more than bare hands, and it wears and can be mended.
      - **Speech mods** (built, 27 December 2026: `speech_mods.go`; a pack says `speech` beside its `voice`. A few replies that don't say who speaks still come out in the town's own words): each townsperson talks in one, drawn by the seed, spread so that a town with several has a mix. About 2 in 100 use more than one. So two mods never fight over a line: each person says their own mod's, and the base game's where it has none.
    **Done when:** each is a pack list that a test pack adds to, without code that knows the pack.
    
14. **[⬜ Not started]** **Hobbies, second part: in the new places**: the casino (D4, [casino](casino.md)), films, plays and the gym (D5), the library (D6, [town places](town-places.md); the barber's moved to the hair and nails pack, owner 20 December 2026), and the rest of the pastimes in [pastimes](pastimes.md)'s order (D4b). The Card Room's research (E5) is done by now.
    **Done when:** each is marked built in its plan.


15. **[⬜ Not started]** **Clothes and furniture** (D7, [clothes and furniture](clothes-and-furniture.md)), with townsfolk rearranging their homes (master design 9.7), and money's step for paying for them (A16). Dyes come from flowers, and making things uses the [building and materials pack](mods.md#a-building-and-construction-pack) (owner, 20 December 2026), which is built in step 13 (13c).
    **Done when:** the plan's steps are marked built.
16. **[🟡 Pending]** **The calendar** (A7, [town calendar](town-calendar.md)): season length, weekdays and shop hours, market days, festivals, birthdays. With six weeks of [paid time off](town-calendar.md#paid-time-off-owner-28-december-2026) for everyone, trading shifts, and up to three jobs at once (owner, 28 December 2026): the season length, those three and [how much people work](town-calendar.md#how-much-people-work-is-up-to-them-owner-28-december-2026) are brought forward to right after step 13's music and building pack, before 13b. **✅ That part is built, 29 December 2026:** the 365-day year or a shorter one, paid time off, trading shifts, up to three jobs, tips, and tiredness by the hours awake. Shop hours by the day, market days and the town's own days are left for this step.
    **Done when:** the plan's steps are marked built.
        
17. **[⬜ Not started]** **Fighting as a choice** (A14, [law and combat](law-and-combat.md)). The brawler's pack follows on the adult track.
    **Done when:** the plan's section is marked built.
    
18. **[⬜ Not started]** **Growing's last parts** (A15; money's later steps moved to step 12, owner, 24 December 2026; [growing](growing.md), [money](money.md)): farms, orchards, allotments, greenhouses and the produce data (E4) moved to step 12 (owner, 24 December 2026); here come trampling, seeds that spread and animals in gardens (master design 29). Then the **foodie pack** (pack 1 in the owner's order).
    **Done when:** both plans are marked built, and the foodie pack passes packcheck and stacks with the base.
19. **[⬜ Not started]** **The harsh weather and house fire packs**, together (pack 2), with lasting changes to the town, on top of the building pack from step 13. **Then the seasonal activity pass** (owner, 22 December 2026: after the building and materials work), so fires, shelters and gathered wood are there to use: bonfires and fireplaces for winter, and the same for the other seasons ([town calendar](town-calendar.md), "A pass on what each season brings to do").
    **Done when:** all three pass packcheck and stack with each other and the base.
    
20. **[⬜ Not started]** **The rest of the packs, in the owner's order:** arts (with E3's books and music; on by default), health, schooling, birdwatching, reptiles and amphibians (owner, 17 December 2026: like bug collecting, birdwatching and fishing they start by a seeded townsperson's easy task; [mods](mods.md#a-reptiles-and-amphibians-pack)), political, hunting and fishing (with the foodie pack on too, its catch gives the foodie recipes new dishes and starts new supply chains: owner, 17 December 2026; [mods](mods.md#mods-work-together-owner-rule-14-december-2026)), the Card Room ([card room](card-room.md)), the first-person fight maze, hair and nails (owner, 27 December 2026: here, with the other packs; [mods](mods.md#a-hair-and-nails-pack-owner-20-december-2026)), faith and spirit last. **The ghosts and ghouls pack, and the lore of slop** (owner, 27 December 2026; here since 28 December 2026: "lets do then the ghosts and ghouls lore in 20"; [mods](mods.md#the-ghosts-and-ghouls-pack-and-the-lore-of-slop-owner-27-december-2026)): townsfolk's names for the 30 slop creatures, from public-domain folklore; where several packs name the same one, each person has their own word for it by the seed; and the many meanings of "slop". **The places not built yet** (owner, 28 December 2026, by the question tool: "All but the needed ones"; [the list](workplaces-and-economy.md#more-places-and-jobs-owner-14-december-2026-as-many-as-we-can-think-of)): every shop and place on the list that isn't built, but for the bandstand (with bands, 13e) and the casino, cinema, gym and library (step 14).
    **Every game at the arcade** (moved here from step 12: owner, 27 December 2026) (owner, 26 December 2026), with the shelter: every game the game has (card and table games, sports in the game window, the job games) gets its machine or table at the arcade place, and every arcade game its typed command, with a test that the two lists match ([pastimes](pastimes.md#every-game-in-the-arcade-and-every-arcade-game-a-command-owner-rule-26-december-2026)). Living at the shelter on free meals and spending the days at the arcade is a whole way to play.
    **Done when:** each passes packcheck, stacks with the base, and is marked built in [mods](mods.md).
    
21. **[⬜ Not started]** **The big town's later steps** (A18; [big town](big-town.md); the chains beyond goods moved to step 12, owner, 24 December 2026): level of detail, districts, transport, town shapes, the city.
    **Done when:** both plans' steps are marked built and the speed test still passes on the biggest town.    
    
22. **[⬜ Not started]** **The newspaper** (A10, [town news](town-news.md)).
    **Done when:** a daily and a Sunday paper are printed from what people heard, and townsfolk read them.
23. **[⬜ Not started]** **Lives that move on and towns that last** (A11, A12, [town calendar](town-calendar.md)), with moving house (master design 9.5), then **dreams** (B4, [dreams](dreams.md)).
    **Done when:** the long-run test runs a town for a game year and records save size, turn speed, population and the economy each season.


24. **[🟡 Pending]** **Sound and the arcade** ([sound](sound.md)): generated ambience and MIDI, then the arcade in the game window (C5c, [pastimes](pastimes.md)).
    **Done when:** both plans' steps are marked built, and the game still runs with no sound device.

25. **[⬜ Not started]** **Beyond the walls: the underground and two monster packs** (owner, 21 December 2026; [mods](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026)). Whatever closes a town in (a wall, the sea, a seaside with the rest walled), outside it there can be monsters and horrors, and the towns are linked by something underground that fits the era: a subway, catacombs, old tunnels. Two packs side by side: **waves**, in town with the brawler's pack only, where monsters come into town in waves and the town fends them off and patches the barriers; and **the deep road**, in the first-person maze from step 24 as a shooter with spells, not guns (it needs the magical mod too, with the arcade's [magic shooter](mods.md#the-magic-shooter-owner-21-december-2026): five kinds of magic, ten health and ten shield, potions), escorting goods from town to town and repairing breaches underground. In the maze, monsters take a few shots to wear down, some shoot back, and some are heavily armoured and come to get you; meeting one starts a brawler's fight, entered one of four ways, from caught out (a big disadvantage) to a perfect entry (a huge advantage). Not built yet. The base game's reason for staying stays gentle. Both packs also get **a harder version, like a small raid**, for a party of five who are really close, with a bigger haul of slop material (owner, 27 December 2026; [mods](mods.md), "Stronger beside people you're close to"). Slops leave only slop material, the barracks pays for missions and sells basic things dear, and there's no trading board, so the money and the material all pass through the towns and the barracks (owner, 27 December 2026; [mods](mods.md#the-barracks-the-town-and-the-money)).
    **Done when:** both packs are marked built in their plan, a fight from the maze starts the way the maze left it (the four ways in, and the monster's health), and the new-game menu's tooltip says the deep road needs the first-person maze.

26. **[⬜ Not started]** **The printouts, at the end** (owner, 16 December 2026): marked printouts part 2's last two commits (feelings changing and why waits stop; why talk lines were picked and the terminal's own words), then every printout recorded once, with its marked copy, for the owner's one big read.
    **Done when:** every printout and marked copy is recorded and the owner has read them.
27. **[⬜ Not started]** **Servers with their own mods, and multiplayer** ([multiplayer](multiplayer.md), with autopilot for players who are away; the arcade's four-player maze). Other languages (G6) come after, if wanted; until then, no new hard-coded English.
28. **[🟡 Pending]** **Getting ready for release** (G3 to G12): the modder's guide (G3), licence checks in packcheck (G4), builds for every system (G5), error reports (G7), the **AI adapters** (G8, [AI adapters](ai-adapters.md)), mod safety (G10), developer tools and technical documentation (G11, the full set; the first tools came at step 3), the in-depth game guide (G12), then the campaign (G9): first a small nightly one, about 10 seeds each run for a game week, checking the town stays consistent (nobody in two places, money adds up, nothing points at a missing person or thing), moved here from step 3 (owner, 17 December 2026); then the full 100-playthrough campaign, and the **bundles** named and checked.
    **Done when:** a fresh download starts with no network on each system, and the campaign passes ([release and tools](release-and-tools.md)).
29. **[⬜ Not started]** **The store release.** After it (owner, 21 December 2026): with enough players and several servers, the deep road's tunnels could carry payloads between servers' towns ([multiplayer](multiplayer.md#later-payloads-between-servers-owner-21-december-2026)).

### Tracks alongside the main line (other agents)

- **The adult packs** (owner, 16 December 2026: another agent does these; owner, 18 December 2026: starting once steps 5 and 6 are done, not before): the **grown-up** pack (fade to black or the full setting), then its sub-packs **kink**, **burlesque and cabaret**, and **clubs and inns**; the **expletives** pack, once step 4's slots with role and form exist (swear words change form and role: "fuck", "fucking", "fucked", "shitty" as verb, adjective, noun or exclamation); the **brawler's** pack after step 17 (the doors and walls its fights break wait for the [building pack](mods.md#a-building-and-construction-pack) at step 19; until then fights only hurt people); the **hard life** pack once what it changes exists (food, step 8; jobs, step 6; the casino, step 14; pets, step 11). The intimate scenes read the shadow sides from step 4, and consent always wins over them. All in a separate download behind the age warning. They test relationships and many other systems hard, so what they find comes back to the main line as bugs.
- **Small jobs the owner added on 20 December 2026,** in this order: settings that keep their place, with more tips and a switch for them ([terminal](terminal.md#settings-back-and-tips-owner-20-december-2026)); the tests and the owner's solo game on the EliteDesk ([multiplayer](multiplayer.md)); walking with someone ([travel](travel.md#walking-with-someone-owner-20-december-2026)), with groups after one person; the Creep Sheet saying what changed since it was last read, such as "mood +2 (was 0)" (owner, 20 December 2026: "yes add the what changed part after groups"); `about me`, then looks, mirrors and washing ([body needs](body-needs.md#knowing-your-own-character-mirrors-and-washing-owner-20-december-2026)); people telling you they're trans ([relationships](relationships.md)); a switch between the 12- and 24-hour clock ([terminal](terminal.md#clock-and-temperature-owner-20-december-2026)). The switch between Fahrenheit and Celsius waits for temperatures themselves.
- **The sports** (D1): the other agent's branch is merged into main. Step 11 finishes what its plan still lists.
- **Research and data** (stream E), no code, any time, each done before the step that uses it: E2 before step 4, E1 before step 11, E5 before step 14, E4 before step 18, E3 before step 20.

**Already built:** faster tests (A1), dropping the practice games and one way to start (A2), the murder mystery pack, and the hedge magic pack (the check that packs stack). **Dropped:** careers, skills and adventures (the base game covers it).

## Streams

Work in one stream touches the same files, so it goes one item at a time. Different streams can run at once. **When** each item comes is set by the numbered order above; a Status column's "after …" is older and gives way to it.

| Stream | What it owns | Runs |
| --- | --- | --- |
| **A. Foundation** | the simulation's core: towns, places, people, the clock | one agent, in order |
| **B. Words and story** | phrases, word lists, the narration engine, plays | alongside A, with care on shared files |
| **C. Terminal** | `cmd/sloptown`: menus, maps, layout, mouse | alongside A and B |
| **D. Games and hobbies** | sports, card games, hobbies | the other agent's current branch |
| **E. Research and data** | open data for packs, licences, word lists | anytime, no code |

## Stream A: foundation, in order

| # | Item | Plan | Status |
| --- | --- | --- | --- |
| A1 | Faster tests | [test speed](test-speed.md) | **[✅ Completed]** done, 14 December 2026 (every test in parallel) |
| A2 | Clear out the early test town, steps 1 and 2: drop the practice games, one way to start | [full-town clean-up](full-town-cleanup.md) | **[✅ Completed]** done (step 1) |
| A2b | Marked printouts: each printout gets a marked copy showing where every line came from (catalog, fallback or code), the slot values, the rolls and why waits stopped. Built before any printout is recorded again | [full-town clean-up](full-town-cleanup.md), "marked printouts" | **[🟡 Pending]** right after clean-up step 1 (owner, 15 December 2026) |
| A3 | The player's workplace from any place; the first cast become townsfolk (clean-up step 3) | [workplaces](workplaces-and-economy.md), step 3 | **[✅ Completed]** done, 17 December 2026 (step 1) |
| A4 | Clean-up steps 4 to 7: no fixed cut-offs, fixed numbers swept, words swept, tests and printouts on the full town | [full-town clean-up](full-town-cleanup.md) | **[✅ Completed]** done, but for the printouts, which wait for the end of the roadmap |
| A5 | Choosing a job at the start or applying; standing at work; effort and degrees of success; shops that bar someone (master design 9.6) | [workplaces](workplaces-and-economy.md), step 4 | **[✅ Completed]** built (step 6, 18 December 2026) |
| A6 | New places, one or two at a time, each with something to do: florist and apothecary first (owner, 14 December), then fire station, builder's yard, hospital, council, job centre, undertaker's, goods yard, farms and the mill, the rest of the missing list | [workplaces](workplaces-and-economy.md), step 5; the hospital and the council (joining it) in [council and care](council-and-care.md) | **[🟡 Pending]** in progress (step 12): see its status there |
| A7 | The town calendar: season length chosen at a new game, weekdays and shop hours, the town's own days, birthdays | [town calendar](town-calendar.md) | **[🟡 Pending]** after A6, or between new places |
| A8 | The shared systems for mods: damage and condition, crafting recipes as data, chains with several inputs, skills as data | [mods work together](mods.md), [materials](materials.md) | **[⬜ Not started]** after A7 |
| A9 | Finish the mystery (step 10): the body found by whoever comes across it, mourners at the graveside, visiting the grave, callers finding the bereaved where they are | [murder mystery](murder-mystery.md) | **[✅ Completed]** done, 18 December 2026 (step 7) |
| A10 | The newspaper: a small daily and a bigger Sunday paper | [town news](town-news.md) | **[⬜ Not started]** after A9 |
| A11 | Lives that move on: ages, births, newcomers, growing old; couples spending time together and children going to school ([procedural towns](procedural-towns.md), "Not yet"); townsfolk moving house (master design 9.5) | [town calendar](town-calendar.md) | **[⬜ Not started]** after A10 |
| A12 | A town that goes on for years: a small save, fading memories, the long-run test | [town calendar](town-calendar.md) | **[⬜ Not started]** after A11 |
| A13 | Food and sleep in the base game: rations when chains break, the make-believe coop, vegan-only towns, going days without food, needing the toilet | [food and sleep](food-and-sleep.md), [mods](mods.md) | **[✅ Completed]** built, rations with the council too (21 December 2026); needs at work and play are in [body needs](body-needs.md) (step 6) |
| A14 | Fighting as a choice in the moment, and townsfolk who start fights | [law and combat](law-and-combat.md) | **[⬜ Not started]** after A5 |
| A15 | Growing in the base game: farms, orchards and vineyards, home gardens, allotments, greenhouses; real produce seeded by climate; trampling, seeds that spread, animals eating gardens (master design 29). Then recipes as data and the foodie pack | [growing](growing.md) | **[🟡 Pending]** after A5 (owner, 15 December 2026) |
| A16 | Money, steps 5 to 7: paying for clothes, furniture, the gym and the cinema as each is built; earning from hobbies (performing, selling what you make, teaching); selling or swapping what you grow | [money](money.md) | **[🟡 Pending]** steps 6 and 7 in step 12 (owner, 24 December 2026); step 5 with the features it pays for (D5, D7) |
| A17 | Chains beyond goods: jobs, the law, care and games as three-part chains | [supply chains](supply-chains.md), step 6 | **[🟡 Pending]** step 12 (owner, 24 December 2026) |
| A18 | The big town's later steps: level of detail, districts, transport, town shapes (hills, bridges, layered streets), then the city | [big town](big-town.md) | **[🟡 Pending]** after G2 (speed) |
| A19 | More than one kind of hidden purpose for a seed: the murder mystery is one; others to design, each fair to discover (master design 13.2; owner, 15 December 2026) | [hidden purposes](hidden-purposes.md) | **[✅ Completed]** built in step 7, 18 December 2026 |

## Stream B: words and story

| # | Item | Plan | Status |
| --- | --- | --- | --- |
| B1 | (In step 4 now, owner 17 December 2026.) All of Shakespeare's plays, steps 2 to 4: new kinds of moment, the histories and tragedies, each part breaking ties its own way | [narration engine](narration-engine.md) | **[✅ Completed]** done; a rise to office came with the council (21 December 2026) |
| B2 | Richer words with slots for every kind of word, synonym and antonym lists from WordNet, tagged so mods add to them; rewrite the first batch that way | [richer words](richer-words.md) | **[✅ Completed]** done, 18 December 2026 (step 4) |
| B3 | Mentors: explaining how things work; a default mentor on easy, earned on hard. On easy the seed makes the default mentor strong, so they also teach a new player the game (onboarding, master design 26.1; owner, 15 December 2026) | [mentors](mentors.md) | **[✅ Completed]** built (step 6) |
| B4 | Dreams: seeded, easily forgotten, nightmares that hint at the truth | [dreams](dreams.md) | **[⬜ Not started]** after A11 |
| B5 | Greetings and the depth answers: no second introductions, handshakes, waits that show what happens, grief both ways, noticing who was there | [depth](depth.md), [narration engine](narration-engine.md) | **[✅ Completed]** built and merged, 18 December 2026 |
| B6 | Group talk's last parts: interrupting, waiting for a gap, listening closely to a nearby circle, a quiet word to someone you know | [group talk and feelings](group-talk-feelings.md), §5 | **[✅ Completed]** built and merged, 18 December 2026 |
| B7 | Humour: a seeded sense of humour per person, jokes that land or flop, funny moments, trying not to laugh, in-jokes, old jokes by era | [humour](humour.md) | **[✅ Completed]** built and merged, 18 December 2026 |
| B8 | Relationships, the same way for love, friendship and family: flirting, dates, proposals and weddings, moving in, quarrels, making up and breaking up; asking by nature and charm, liking needed unless attraction is strong, crushes cooling at a seeded pace | [relationships](relationships.md) | **[✅ Completed]** built and merged, 18 December 2026; the courtship rate awaits the owner |

## Stream C: terminal

| # | Item | Plan | Status |
| --- | --- | --- | --- |
| C1 | "Town map" and "Look closer" in the Up/Down + Enter menu | [terminal](terminal.md), [travel](travel.md) | **[✅ Completed]** built on terminal |
| C2 | `examine 2` with a richer description, costing a turn | [terminal](terminal.md), step 2 | **[✅ Completed]** built on terminal |
| C3 | One free action per turn on hard and above | [difficulty](difficulty.md) | **[✅ Completed]** built 19 December 2026 |
| C4 | A drawn town map, the field on it | [travel](travel.md) | **[✅ Completed]** after C1 |
| C5 | Mouse: hover looks, click examines, `mouse off` | [terminal](terminal.md), step 3 | **[✅ Completed]** after C2 |
| C5c | The arcade in the base game: open-source games in the game window, by hand or by roll, high scores; seeded classical MIDI while the window is open | [pastimes](pastimes.md), [sound](sound.md) | **[⬜ Not started]** after C5b and the first sound work |
| C5b | The game window: hidden until a game starts, slides in and the screen reflows, free art in the client, animation can be turned off | [pastimes](pastimes.md), "The game window" | **[✅ Completed]** before D4b's first full game; the card games can use it at once |
| C6 | Choosing a font | [terminal](terminal.md) | **[✅ Completed]** anytime |
| C7 | The web view (`slopview`): what's next on its list, such as a grouped Walk to list | [tile view](tile-view.md) | **[🟡 Pending]** anytime |
| C8 | The action button: pick a person or thing near you, get everything you can do with it; the whole game playable from the page's buttons alone, or the terminal alone | [terminal](terminal.md), "The action button" | **[✅ Completed]** Act built on terminal, whole-game controls and play checks in progress |

## Stream D: games and hobbies

| # | Item | Plan | Status |
| --- | --- | --- | --- |
| D1 | The sports on the other agent's branch (darts and the rest) | [hobbies and play](hobbies-and-play.md) | **[✅ Completed]** merged into main; what's left is checked at step 11 |
| D2 | Bug collecting step 2 | [bug collecting](bug-collecting.md) | **[✅ Completed]** built (step 11) |
| D3 | Pets and small gardens as hobbies; wild animals in the base town (master design 30) | [pets](pets.md), [growing](growing.md), [supply chains](supply-chains.md) (owner's answers) | **[✅ Completed]** built (step 11) |
| D4 | The casino: roulette, slots, the lucky item's quest | [casino](casino.md) | **[⬜ Not started]** after A6 (the casino as a place) |
| D4b | Pastimes, in the plan's order: bingo, draughts and dominoes; skittles and bowls; the arcade's high-score tables; the fairground week; dance hall, boating lake, pier, baths; billiards, chess, the observatory, the gallery, classes | [pastimes](pastimes.md) | **[🟡 Pending]** bingo, draughts and dominoes built (step 11); the rest with their places |
| D5 | Films, plays and opera to watch, the gym | [gym and entertainment](gym-and-entertainment.md) | **[⬜ Not started]** after A6 |
| D6 | Town places: the barber's haircut noticed (moved to the [hair and nails pack](mods.md#a-hair-and-nails-pack-owner-20-december-2026), owner 20 December 2026), anyone shushing in the library | [town places](town-places.md) | **[⬜ Not started]** after A6 |
| D7 | Clothes and furniture, noticed and raising charm and mood; placing and moving furniture, and townsfolk rearranging their homes over time (master design 9.7) | [clothes and furniture](clothes-and-furniture.md) | **[⬜ Not started]** after A8 |

## Stream E: research and data

| # | Item | Plan | Status |
| --- | --- | --- | --- |
| E1 | The bug collector's pack: 10,000+ species from open data, with facts as our own sentences | [bug collecting](bug-collecting.md), [decision 0004](../decisions/0004-free-and-open-content.md) | **[✅ Completed]** built (step 11) |
| E2 | Synonym and antonym lists from WordNet for the richer words | [richer words](richer-words.md) | **[✅ Completed]** done, 18 December 2026 (step 4) |
| E3 | Public-domain books and sheet music for the arts pack | [mods](mods.md) | **[⬜ Not started]** anytime |
| E4 | Produce and recipes: crops and varieties from Wikidata by climate and era; public-domain cookbooks and the Wikibooks Cookbook | [growing](growing.md) | **[🟡 Pending]** ready now; feeds A15 |
| E5 | The Card Room: research and plan for a pack of ten card games and the shared card core; the prompt is in the plan | [card room](card-room.md) | **[⬜ Not started]** anytime; the pack is built after the casino |

## Gaps found 14 December 2026

Found when checking the roadmap. Each is worked out in detail in [getting ready for players](release-and-tools.md), and placed here where it fits.

| # | Item | Why | Where it goes |
| --- | --- | --- | --- |
| G1 | **[🟡 Pending]** **One new-game menu** | New-game choices keep growing: size, setting, difficulty, season length, job or applying, vegan-only, packs and bundles, and who the player is: a background and a reason for being in town (master design 13; owner, 16 December 2026). Today most are command-line flags. One menu, playable with Up/Down + Enter, with "let the seed choose" for each choice. | Stream C, after A5 |
| G2 | **[✅ Completed]** **Speed at full size** | 250–420 townsfolk, and timed hard mode, where lag costs the player. A turn-time budget, measured each check on the largest town, with a test that fails when turns get slow. Memory use is noted beside it, for information only: there's no fixed limit, since bigger towns need more and the player picks the size, but the game stays efficient (owner, 16 December 2026). | Stream A, with A1 |
| G3 | **[⬜ Not started]** **A modder's guide** | The end goal is a game others mod. A step-by-step guide that builds a small example pack: a place, words, a chain, a licence and credits, checked with packcheck. | Stream E, after A8 |
| G4 | **[⬜ Not started]** **Licence checks in packcheck** | Decision 0004 says packs list sources and licences, and packcheck refuses NC, ND and unlicensed material. That isn't built. | Stream E, now |
| G5 | **[🟡 Pending]** **Building for release** | Builds for Linux, Windows and Mac, a single download with the word catalog inside it, the credits file, and a check that a fresh copy starts with no network. | Before the store release |
| G6 | **[⬜ Not started]** **Other languages** | All words are already in the catalog, which is the hard part. A language pack is a set of the same phrases. Not soon, but it rules out new hard-coded English in Go, which the clean-up is removing anyway. | Later; the rule applies now |
| G7 | **[⬜ Not started]** **Error reports the player can send** | If the game hits an error, it writes a short report (seed, version, last commands, no personal details) that the player can choose to attach to an issue. | Before the store release |
| G8 | **[⬜ Not started]** **AI adapters** | Master design 3.2, 3.3, 11.5 and 25, and AGENTS.md: a local or cloud model may propose actions and words; the simulation checks each proposal and records the accepted ones as events. What it may look up comes from the person's notebook, in the design's order. Never needed to play, and nothing leaves the machine unless the player turns it on. Plan: [AI adapters](ai-adapters.md). | Before the store release (owner, 16 December 2026), optional to use |
| G9 | **[⬜ Not started]** **The validation campaign** | Master design 39: a hundred playthroughs across seeds and difficulties, with the invariants checked on every run, a coherence report, and chronicles for the owner to read. | Before the store release |
| G11 | **[🟡 Pending]** **Developer tools and technical documentation** | Master design 6.3, 11.4, 22 and 49: a notebook as it was on a past day, the chain of causes behind an event, "why does this exist?", a headless "run N days"; and documentation of how the game is built, for developers and modders. | Before the campaign (G9), which needs the tools (owner, 16 December 2026) |
| G12 | **[⬜ Not started]** **An in-depth game guide** | A full guide for players: how the town works, what you can do, how the menus and commands work, without giving away hidden things. | Before the store release (owner, 16 December 2026) |
| G10 | **[⬜ Not started]** **Mod safety** | Master design 25: packs are data and run no code; packcheck refuses paths outside the pack, oversized files and missing licences (with G4); a pack can't read or send the player's files. | With G4, before the store release |

## Dropped (owner, 15 December 2026)

From the master design, not to be built: the Storyteller, a director that steers spotlight events (16.1, 16.2, 16.4), and generated scene images (7.8). Added 16 December 2026 ([master design check](master-design-coverage.md)): a Godot client (phase 9), blends of a town's feel and content-strength settings (15; packs and bundles do this), branching "what if" saves and redo after turning back time (37, 44), and exporting the story (17). Don't raise them again unless the owner does.

**The journal is dropped (owner, 21 December 2026):** the journal, its exports, the book, the chronicle tool and the in-play recap (`story` and the bedtime look-back) are taken out; the terminal's scrollback is the record. The notes you look up in play stay, renamed: `people`, `accounts`, `leads`, `discoveries` and `last seen`. Their words stay in the word store, so a journal or a bedtime look-back can come back as a mod later. (Before: 17 December 2026, no journal or book work at all.)

## Later

Everything that was here is now in the numbered order above (owner, 16 December 2026).

## Prompts

Each prompt is for pasting into a fresh agent working in this repository on its own branch.

**A1: faster tests.**
> Follow the working rules in docs/plans/roadmap.md. Item A1: make the test suite faster (docs/plans/test-speed.md). The simulation package takes about an hour, with 1,060 tests run one at a time. Use the per-test timings in the newest timing report, or make one with `go test -json`. Find the slowest tests and make them smaller without losing what they check (fewer simulated days, smaller towns), and mark tests that share nothing as parallel. Check that every test still fails when the behaviour it checks is broken. Record before and after times in test-speed.md.

**A2: drop the practice games.**
> Follow the working rules in docs/plans/roadmap.md. Item A2: clearing out the early test town, steps 1 and 2 (docs/plans/full-town-cleanup.md).
> - New games are made only as full towns, so `sized()` is always true. Remove its checks and the practice paths, and the version checks below 73.
> - Remove the flags `-resident`, `-practice`, `-workroom`, `-generated`, `-second-table`, `-minute-clock` and `-town workplace`.
> - Keep the phase-0 smoke fixture as the storage check the README names.
> - Move or remove tests that only checked practice games.
> - Check the change alters nothing in play for full towns, as the first half of the clean-up did (docs/plans/law-and-combat.md), then record the printouts again.

**A3: any workplace.**
> Follow the working rules in docs/plans/roadmap.md. Item A3: the player's workplace from any place (docs/plans/workplaces-and-economy.md, step 3; clean-up step 3).
> - The worker, porter, clerk and guest become ordinary townsfolk, with seeded names and jobs.
> - The player's workplace is any place in town, under its roles (place_role) and the job tables (work_task, task_practice, business_task), filled in for every kind of place. The workplace is one kind among the rest.
> - Add the test that fails if new code names the first cast.

**A4: the rest of the clean-up.**
> Follow the working rules in docs/plans/roadmap.md. Item A4: clean-up steps 4 to 7 (docs/plans/full-town-cleanup.md).
> - Helpers, hands and shop counts scale smoothly with town size, from seeded ranges.
> - Sweep every constant in internal/simulation, marking each structural, pack data, or a seeded range. Keep the list in the plan.
> - Sweep the words for anything that assumes a workplace.
> - Move tests and printouts to large towns on several seeds and settings.

**A5: jobs and standing.**
> Follow the working rules in docs/plans/roadmap.md. Item A5 (docs/plans/workplaces-and-economy.md, step 4, and "Standing at work").
> - At a new game, the player picks a job the town has, lets the seed pick, or starts without one and applies in play. Townsfolk apply by the same rules.
> - Standing at work is unsatisfactory, satisfactory or beyond satisfactory, moved by choices at work and the job's stats. Nobody is fired in the base game.

**A6: new places.**
> Follow the working rules in docs/plans/roadmap.md. Item A6: new places (docs/plans/workplaces-and-economy.md, step 5, and "Places a town is still missing"). Add the next place on the list as data (street_business, place_role, place_in_setting, wares), with the behaviour it needs to do something in town. One or two places per branch. Start with the florist and the apothecary ("The florist and the apothecary" in that plan), then the fire station and the builder's yard. A place earns its row by doing something in town: what can people get, make, learn or feel there?

**A7: the town calendar.**
> Follow the working rules in docs/plans/roadmap.md. Item A7: the calendar (docs/plans/town-calendar.md).
> - Season length becomes a new-game choice from a range, seeded when not chosen, with a year of four seasons. Move everything that assumes seven-day seasons onto it.
> - Add named weekdays with shop hours by day, market days, the town's own days by setting and flavour, and birthdays for everyone.

**A8: shared systems for mods.**
> Follow the working rules in docs/plans/roadmap.md. Item A8 (docs/plans/mods.md, "Mods work together", and docs/plans/materials.md): damage and condition for buildings and things, crafting recipes as data, supply chains with several inputs, and skills as data. Each is a pack list, so mods add to it, and none knows about any particular mod.

**A9: finish the mystery.**
> Follow the working rules in docs/plans/roadmap.md. Item A9: murder mystery step 10 (docs/plans/murder-mystery.md).
> - The body is found by whoever comes across it, not at a fixed minute.
> - Mourners speak at the graveside.
> - The grave can be visited.

**A10: the newspaper.**
> Follow the working rules in docs/plans/roadmap.md. Item A10: the town paper (docs/plans/town-news.md): a small daily and a bigger Sunday edition, printed from what people heard. It can tell the player things they haven't seen, since reading it is observing. Townsfolk read it too.

**A11 and A12: lives that move on, and towns that last.**
> Follow the working rules in docs/plans/roadmap.md. Items A11 and A12 (docs/plans/town-calendar.md).
> - Ages that grow on birthdays, children growing up, babies, newcomers by the town's one way in, growing old and dying of old age.
> - Then a long-run test: a town run headless for a game year or more, checking save size, turn speed, population and the economy each season. Fold old events into summaries, and let memories fade so the save stays small.

**A13: food and sleep.**
> Follow the working rules in docs/plans/roadmap.md. Item A13 (docs/plans/food-and-sleep.md, and the coop and vegan notes in docs/plans/mods.md).
> - The council's rations when a food chain breaks: not tasty, and mood goes down.
> - The make-believe coop, with seeded lines about its silliness.
> - A vegan-only town as a new-game choice: plant-food eggs and vegan menus everywhere.

**A14: fighting as a choice.**
> Follow the working rules in docs/plans/roadmap.md. Item A14 (docs/plans/law-and-combat.md, "Fighting as a choice in the moment").
> - A seeded attack line among the choices at moments that call for it.
> - Townsfolk who sometimes start fights by nature, mood and drink.
> - Comic wording. The law still always wins in the base game.

**B1: the plays.** Done in step 4.
> Follow the working rules in docs/plans/roadmap.md. Item B1: All of Shakespeare's plays, steps 2 to 4 (docs/plans/narration-engine.md). Add the kinds of moment the remaining plays need, then the histories and tragedies, then each part of a big town breaking ties its own way. Themes and shapes only: no quoted lines.

**B2: richer words.** Done in step 4.
> Follow the working rules in docs/plans/roadmap.md. Item B2: richer words (docs/plans/richer-words.md, "Slots for every kind of word" and "The words follow the mods").
> - Add word-list tables: slot, word, kind of word, and tags for season, weather, era, mood and place. Build synonym and antonym lists from WordNet's synsets, trimmed by hand.
> - Make phrases templates with slots for adjectives, adverbs, verbs and nouns. Packs add words to the same lists.
> - Start with the weather and light lines, then the first batch rewritten.

**B3: mentors.**
> Follow the working rules in docs/plans/roadmap.md. Item B3: mentors (docs/plans/mentors.md): explaining how a job, task, card game or sport works. On easy there's always a default mentor; on hard, a mentor needs a good relationship. Mentoring raises charm and can raise intellect.

**B4: dreams.**
> Follow the working rules in docs/plans/roadmap.md. Item B4: dreams (docs/plans/dreams.md). Seeded dreams of one to four sentences, easily forgotten. Some people love hearing them and some don't care. Nightmares lower mood a little, and only nightmares hint at something true, as riddles, from what the dreamer knew.

**B5: greetings and the depth answers.**
> Follow the working rules in docs/plans/roadmap.md. Item B5 (docs/plans/depth.md and docs/plans/narration-engine.md, "The owner's answers").
> - No second introductions, unless forgotten. Handshakes and personal greetings, the same between anyone.
> - Waits that carry on but show what happens.
> - Grief that can harden, soften or close someone off.
> - People noticing who else was where they were.

**G1: the new-game menu.**
> Follow the working rules in docs/plans/roadmap.md. Item G1. Put every new-game choice into one menu shown before a new town is made: size, setting, difficulty, season length, job or applying, vegan-only, packs and bundles. Each choice offers "let the seed choose". Playable with Up/Down + Enter and a screen reader. The flags stay for scripts and tests. Build on the new-game preview (cmd/sloptown/preview.go, docs/plans/inner-life.md).

**G2: speed at full size.**
> Follow the working rules in docs/plans/roadmap.md. Item G2. Measure turn time on the largest town (420 townsfolk) over a played day. Profile the slowest parts and fix them. Add a test that fails when a turn passes a budget set from the measurement. Record the measurements in docs/plans/test-speed.md.

**G4: licence checks in packcheck.**
> Follow the working rules in docs/plans/roadmap.md. Item G4 (docs/decisions/0004-free-and-open-content.md). Add sources and licences to the pack manifest. packcheck refuses a pack with material that has no licence, or an NC or ND one. The game gathers every pack's credits into one attribution list the player can read.

**C1 to C6: terminal.**
> Follow the working rules in docs/plans/roadmap.md. Stream C, item C(n) (docs/plans/terminal.md, docs/plans/travel.md, docs/plans/difficulty.md). Work only in cmd/sloptown, plus any small read-only view the simulation needs. Keep everything playable with Up/Down + Enter and a screen reader. A look costs no time; an examine costs a turn.

**D4b: pastimes.**
> Follow the working rules in docs/plans/roadmap.md. Item D4b: the next pastime in the order in docs/plans/pastimes.md. A full game only where its rules are traditional and free; we write the code from the rules, never copying another game's code, name or look. Played a sentence a turn through the numbered menu, read sensibly by a screen reader. Townsfolk play it too, by the same rules, with regulars, rivals and high scores.

**D2 to D7: games and hobbies.**
> Follow the working rules in docs/plans/roadmap.md. Stream D, item D(n), in its plan. Hobbies are open to players and townsfolk alike. Card games stay pure: luck items work only on games of chance.

**E1: the bug collector's pack data.**
> Follow the working rules in docs/plans/roadmap.md. Item E1 (docs/plans/bug-collecting.md and docs/decisions/0004-free-and-open-content.md). Build a script that gathers 10,000+ small creatures from open sources:
> - names from Catalogue of Life (CC BY 4.0) and Wikidata (CC0);
> - habitat and season from GBIF CC0 and CC BY datasets only;
> - facts as our own template sentences from Wikidata statements.
>
> Output the pack's data files with full credits. No NC, ND or unlicensed material.

**E2: word lists.** Done in step 4.
> Follow the working rules in docs/plans/roadmap.md. Item E2: build synonym and antonym lists from WordNet's synsets for the richer words (docs/plans/richer-words.md). Output them as .sql in internal/storage/lexicon, with a list of words to trim by hand.
