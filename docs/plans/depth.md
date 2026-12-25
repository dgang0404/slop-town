# Depth: many roads through a story, and a town that lives

The owner, 2 December 2026: “we need to prove there is more than one path to complete a story, and stories that use the same narrative system from the Shakespeare system aren't the same game. The player isn't looking for the NPC with the key items and script and waiting around until then. There needs to be more depth to the town, whether it is small or not.”

This is a plan, for the owner to approve before any of it is built.

## Top priority bug — hardcoded playable content (3 December 2026)

The shipped catalog still selects a workplace as the starting building. Version 123 can assign the existing work duties to other jobs. Version 120 separates the first workplace’s location ID from its kind and generates its entrance name from the catalog. Through version 118 it also supplied a mandatory crate and spoon. Retire that dependency from normal new games. The owner requires every noun, adjective, verb and adverb used for generated content to come from a database. Generate locations, objects, inhabitants, actions and descriptions from seeded content records and their relationships. Keep stable instance IDs separate from the words used to describe them. Generic simulation rules validate what an actor can do. Content packs must be able to supply suitable vocabulary and objects. A workplace yes/no switch in storage, code or setup would leave this bug unresolved.

For routine transcript checks, use the seed-42 base game. Add a scenario when its own behavior changes or needs investigation.

1. Import a licensed offline vocabulary with parts of speech and use it in normal generation. Version 118 starts with WordNet 3.1 and food-source objects.
2. **Complete through version 192** for coordinator catalog work on new sized towns. Remaining intentional fallbacks: pack-only play or basement JSON when no catalog row. Version 119 replaces the crate and spoon in new towns with catalog-selected supply furniture and a portable utensil. Runtime placement, restocking, discovery and requests use the saved objects. Old saves and explicit fixtures keep their original identities. Version 120 gives the starting workplace an instance ID and sources its kind and door name from SQLite. Version 121 reads the ordered staff posts and starting stations for the chosen workplace from SQLite. The simulation uses the saved roster for population, personal traits, shift scheduling and host candidates. Version 122 gives each workplace worker a person ID independent of their job. Version 123 assigns shifts, skills and work actions from catalog jobs and checks equipment at the workplace. Version 124 draws hosts, coworkers and errand contacts from the residents and validates their saved identities. Version 125 seeds the starting workplace from multiple eligible building kinds in SQLite and keeps food reachable in every town. Version 126 lets legacy “workplace” movement reach the saved starting workplace and verifies workplace-free ordinary play. Version 160 finished the journal and narration phrase catalog on new sized towns; version 161 adds world and origin setting lines; version 162 adds workplace shop-age blurbs and murder-mystery narrator lines; version 163 adds quarrel and marriage lasting-tie lines in the preview; version 164 adds developer chronicle sentences for recorded town events; version 165 adds bread batch adjectives and witnessed-action verbs in generic sighting clauses; version 166 adds expression-memory tails for sighting accounts and a witnessed-perceived clause template for “heard …” and “saw …” fragments (object phrases were already catalogued at version 149); version 167 adds live spatial messages (knock, hide, emerge, listen, step, open/close) and walk-interruption lines; version 168 adds item transfer, walking travel, fast-travel arrivals, home enter/exit and wait lines; version 169 adds reading, mail, phone and mint-harvest player lines; version 170 adds composed dialogue shells (say, tell, table ask, quiet ask, draw-in, hear-out, cut-in); version 171 adds lying down to sleep and examination finding shells; version 172 adds common spatial refusal lines (reach, enter, home, mail, phone, doors and travel); version 173 adds spatial invalid-request and unavailable-action refusals from `planSpatial` and related paths; version 174 adds stale dialogue lines, accusation and give/use refusals, knead bench rules, carry limits, approach, plant care, wait-until and travel route blocks; version 175 adds pack basement-reason and keepsake-use lines, the live accusation utterance, introduction already-knows refusals and approach walk-toward copy; version 176 adds murder-mystery weapon harm, trace and look blurbs and motive lines; version 177 adds Shakespeare play stage titles and stage lines, crime-scene place phrases, phone-number sharing and the help-no decline; version 178 adds check-in recall and aside lines, confront reply wording and mail box addresses; version 179 adds lie-confrontation prompts, table-aside witness retellings and plant dry or damp observation labels; version 180 adds table complaints, rumor-correction replies and default table-opener retellings; version 181 adds visible door and container labels, actor posture blurbs, telephone states and play-line quote shells; version 182 adds relative bearings, inventory carry lines and examination placement states; version 183 aligns journal discovery parsing and target disambiguation with catalog sight labels; version 184 adds planter regrowth journal lines and landmark holder location joins; version 185 adds cross-threshold sight landmark phrases; version 186 adds not-breathing examination lines, cast-identity sentences and confession overhear leads on new sized towns (pack-only play stages already use optional catalog rows with JSON fallbacks at version 175; home basement reasons already load at version 175; scene setting lines already load from `scene-*` phrases at version 146).
3. **Complete through version 192.** Player-facing coordinator paths on new sized towns load from SQLite; `TestReceiptScenePhrasesLoadedOnSizedTown` guards the receipt map. `TestPackOnlyPlayStageUsesJSONFallback` guards pack-only play text when SQLite has no row. Other pack merges may supply basement reasons only in JSON—the loader treats missing catalog rows as optional (versions 159 and 175). Old saves and nil-town paths keep in-code fallbacks.
4. **Done in version 192.** `TestTownFreeTownOrdinaryPlay` ordinary-plays village seeds 1, 2, 3, 4, 5, 11 and 13: latest content version, non-workplace workplace, street food, legacy `go into the workplace`, greeting and food retained after restart. `TestTownTownSaveStillWelcomesLegacyCommands` covers seed-42 workplace reopen. Simulation `TestEveryStartStillHasReachableFood` still checks seeds 0–23 for town and village. Keep the historical fixture available to compatibility tests.

## Next ten priorities after the workplace staff catalog

1. **Done in version 122.** Give each workplace worker a person ID independent of their job. A shift, memory or saved relationship must refer to the right individual even if another person has the same job.
2. **Done in version 123.** Assign shifts, skills and work actions from the jobs and equipment present. Remove rules that expect a worker to be on duty in every town.
3. **Done in version 124.** Resolve hosts, conversations, errands and save checks from actual residents.
4. **Done in version 125.** Seed the starting workplace from multiple eligible building kinds, with matching jobs, rooms, entrances and equipment. Every seed must still provide a reachable source of food.
5. **Done in version 126.** Verify a workplace-free town through ordinary play. Find food, take it, meet a resident, save, reopen and continue. Check other seeds and an older save too.
6. **Done in version 127.** Extend seeded locations, layouts and room contents across town. The catalog supplies workplace prep fixtures and a shop-floor fixture per business, with seeded names and close details. Seed 42 still names the prep bench “prep bench”.
7. **Done through version 160 (catalog slice).** Easy-mode hints, knead and long-action lines, errand task wording, give and help dialogue, preview and introduction copy, the talk menu, common replies, check-in answers, rumor phrasing, empty-topic and confirm answers, notice and contact replies, supply lines, mind and bread answers, kept-memory retellings, introduction sightings, walk reach narration, scene sensation lines, perceived-action sighting fragments, relay and overheard report templates, sighting confirm and report lines, evening and generic observed clauses, expression and hand-movement sighting clauses, witness-check questions, named shop or household scene openers, listened sounds, witnessed object phrases, live scene visibility lines, expression memory accounts, rumor correction lines, recognition blurbs, live face and grief lines, last-night mystery questions and answers, base goal hope, pull and done lines, sympathy offerings, journal witnessed-action lines, core live narration shells, place transitions, discovery and movement narration, lost-from-view lines, journal conversation and chapter prose, container reveals, fixed and dynamic journal outcome mirrors and base day-opening epigraphs on new towns come from SQLite. Saved SQLite play loads the committed town for catalogued journal and narration. Reported sightings and the day's recap use the person's saved pronouns. Player-facing journal and narration on new sized towns come from SQLite; pack list JSON remains the fallback when no catalog row exists; older towns and nil-town code paths use in-code fallbacks copied from the phrase catalog. `cmd/sloptown/journal.en.json` is an authoring reference only and is no longer embedded at runtime.
8. **Done in versions 139–140.** New towns save the player's name, role and pronouns; the preview and developer profile show them; every grown actor in a sized town gets seeded pronouns. Speech and narration about that person say she, he or they from that save. A grown person also has a saved identity and attraction. A sized town draws the player's nature and starting stats from the seed and nudges a few abilities from the saved role. Practice towns still set the player's stats from the difficulty.
9. **Done in version 137.** Every grown person in a new sized town saves an identity and an attraction, including women, men, nonbinary people and trans people. The draws ignore name, personality and pronouns. The player's own opening line says their identity. A sentence that is already about a partner names that saved identity. The developer profile lists identity and attraction. Attraction does not change who pairs with whom.
10. **Done in version 138.** Where low spirits and good spirits begin differs by person. Nerves move the low line and warmth moves the good line, with a small seeded lean. Readiness, check-ins, grief, voice and what is on someone's mind use that person's lines. The developer profile shows them.

The older feature list below retains the later plans for memories, searching, listening, everyday activities and the sci-fi pack.

## Owner decisions and remaining work (3 December 2026)

- **Printout summaries:** label them as written after playing, outside the terminal transcript. They may contain spoilers and developer knowledge. The new-game opening remains in-world: the town's culture, genre and time period, followed by its history.
- **Familiar greetings, built in version 114:** `hi NAME` should give someone the character knows a plain hello using ordinary conversation, without another introduction or “I met…” story entry. Recognition remains directional; the simulation owns that decision for players and residents.
- **Seeded characters, approved and still to build:** the player plays a seeded person, including their identity and pronouns, just as the residents are seeded. Queer people belong in this cast, including women, men, nonbinary and trans people. Use each person's pronouns consistently; this replaces the earlier handoff instruction to use they/them for every townsperson and the Phase 6 proposal to let the player choose gender and pronouns. Names and personality do not determine pronouns, attraction or identity. Save and replay must retain generated identities. Existing generic pronouns are not evidence of a character's identity.
- **Order from the feelings audit:** pleasure (111, done below), faces (112, done below), fear (113, done below). The greeting fix is built in version 114; seeded identities remain approved work for their own checkpoints. Per-person mood thresholds are saved in version 138. The sci-fi pack and noticing over time remain open.

## Current roadmap (3 December 2026)

**First milestone, approved by the owner.** Every new town seed must start with a place where the player can get food. A workplace is optional. Generate, play, save and reopen a town that meets this rule without a workplace. The ten features below follow this milestone in their listed order.

1. The [architecture guide](../architecture/README.md) now diagrams the current SQLite tables and sketches the intended town model. **Done.** The owner approved queryable rows. Schema 5 stores location, person and item rows for inspection alongside the full snapshot. A reopened seed-42 save contained 11 locations, 11 actors including the player, and four items. Every person and item joined to a location. The full suite and Phase 0 passed with both expected smoke hashes.
2. **Done in version 115.** Generated shops have individual IDs independent of their kind. Two shops of one kind get separate doors, workers and addresses. Old saves retain their original shop IDs.

   **Done in version 116.** The action menu uses the actor’s current observation for named objects, people and shop entrances. Familiar destinations can also come from the actor’s remembered visits. Waiting and listening remain available without a visible target.
3. **In progress.** Locations, street-before-buildings, and street food (version 117) are built. Sized village and town starts use `generateStartingRoom` with the SQLite workplace catalog (versions 119–125); seed 42 keeps the workplace for the base-game transcript. **Bare `sloptown town` / `workplace -seed 42` with bundled lexicon now uses the catalog starting room** (`TestBareTownUsesCatalogStartingRoom`), alongside `-practice`, `-workroom`, and `-generated`. The terminal and storage open paths load that lexicon through `internal/bootstrap` (`ApplyBundledLexicon`) without an import cycle into `simulation`. **Version 193 assigns street careers from catalog places** (`street_business`); a pack can still replace the list. Notebook generation no longer falls back to `GenerateTown`. Mail, phone, workroom rounds and discreet-take notice follow the saved workplace roster instead of the worker and porter names. **`GenerateTown` remains only for explicit legacy layout** (`TownSetup.LegacyRoom`, older-save generators, and tests that pin crate/spoon IDs).
4. **Done in version 192 (automated).** `TestTownFreeTownOrdinaryPlay` covers village seeds 1, 2, 3, 4, 5, 11 and 13: non-workplace workplace, street food, legacy `go into the workplace`, greeting, save and reopen. `TestTownTownSaveStillWelcomesLegacyCommands` covers seed-42 workplace saves. Summary: [village ordinary play printout](../printouts/village-ordinary-play.md). A hand-played transcript printout for a non-workplace seed remains optional; seed 42 stays the routine replay check.

**Folder organization.** Keep technical references in the [architecture guide](../architecture/README.md), implementation plans here, and recorded decisions in [decisions](../decisions/). Start with a guide to the simulation files grouped by subject. Moving Go files into subfolders creates separate packages. Extract a package when it owns a distinct job and can be tested independently. Keep each test near the code it exercises.

The documentation checkpoint passed `go test ./...` and Phase 0, including both expected smoke hashes. The workplace-free ordinary-play proof is documented in [village-ordinary-play.md](../printouts/village-ordinary-play.md) and enforced by `TestTownFreeTownOrdinaryPlay`. Normal practice games now use catalog rooms. Unsized practice games and sized towns both save the selected workplace’s posts and jobs.

## Proposed next ten after familiar greetings (3 December 2026)

Requested by the owner after version 113. This is a recommended order through existing plans, not a claim that every detail is already approved or that each line fits one commit. Seeded characters and per-person feelings are approved directions. The exact everyday-work and reputation rules still need the owner's decisions before implementation.

1. **Seeded player generation.** Draw the player's starting nature and abilities rather than fixing them at the middle. Keep difficulty's existing commitments in view. Make the opening and book framing agree with whether the person is a resident or a visitor.
2. **Character identities and pronouns.** Seed identities, pronouns and attraction for the whole cast, including queer and trans people, independently of names and personality. Use them consistently in dialogue, family descriptions, notebooks and narration, and retain them in saves.
3. **Personal mood thresholds.** Let where low and good spirits begin differ per person, updating faces, readiness, check-ins and narration together.
4. **Done in version 196.** Embarrassment and irritation. Vary what triggers them and how strongly they are felt, completing that remaining part of the feelings audit.
5. **Done in version 197.** Recalled feelings. Let retelling a memory bring back a feeling by the person and the memory, rather than always one step.
6. **Done for the player's home in version 198 and the townsfolk's homes in 205.** Seeded room contents. Furnish rooms with things that fit the place and setting. Obvious people, doors and ordinary furniture remain visible immediately; subtle details are separate.
7. **Done: closer looks in version 199, looking around a room in 204.** Searching over time. Add looking around and closer examination that can reveal smaller details through time and perception. Finding a clue is never guaranteed.
8. **Quiet sounds done in version 200.** Listening over time. Give careful listening quieter sounds to notice, with the same opportunities and limits for residents and players. Continue meaningful practice without public statistics.
9. **Done in three steps: requests from needs (201), lending a hand at work (202) and witnessed reputation (203); owner decisions below.** More everyday things to do. Expand requests from real needs and goals, let the player work, and develop local reputation from what people witnessed or were told. Split this into small checkpoints and settle the work/payment and reputation details with the owner.
10. **A sci-fi setting pack.** Give another seeded world its era, culture, places and things through the existing pack system, then check it alone and stacked with compatible packs.

### Later play notes (after the ten items above)

- **Steps done in versions 211 (what someone is like), 212 (what happened), 213 (the dead, lies and weddings), 214 (coworkers ask too) and 215 (the table too).** Give a reply its own follow-up choices. If the clerk mentions learning charms from a grandmother, let the listener ask about the charms, the relative or finding a teacher. The hedge-magic pack currently supplies the entire hope sentence. Plan to compose such replies from saved people, goals and knowledge, with follow-up choices drawn from the saved town and pack-defined dialogue options in SQLite for both players and residents. Check whether the conversation makes sense even when it ends without a solution.
- **Done in versions 209 (telling it) and 212 (asking what it was for).** Let people describe a remembered favour specifically. Marisol and Ruth both use the same “brought me what I’d asked for” wording. Use the remembered item, giver and reason where known, and allow the listener to follow that thread.
- **Done in version 210.** Show when people are sitting **at a table**, and make the group conversation discoverable from the scene. Sitting alone need not imply a table.
- **Owner note, 7 December 2026; built on 8 December in four steps (versions 216 to 219):** everyday exchanges should read naturally, and packs should be able to change how the game reads. See the [narration engine plan](narration-engine.md#proposed-everyday-exchanges-that-read-naturally-owner-note-7-december-2026-low-priority).
- Keep walking narration focused on the destination, arrival and meaningful interruptions. Recheck the walk to the clerk that repeats the crate contents and an unrelated household door.

The sources are the [feelings audit](#audit-feelings-that-are-the-same-for-everyone-2-december-2026), [noticing plan](#noticing-takes-time-owner-idea-2-december-2026), [ordinary-life goals](#failing-is-fine-if-theres-always-something-to-do-owner-idea-2-december-2026), [Phase 6](phase-6.md) and the setting-pack decision below. Each implemented checkpoint still needs its tests, replay/smoke checks, coherent printouts and a local commit.

## What the printouts show today

The three printouts at version 98 ([docs/printouts](../printouts/README.md)) show both sides.

- **More than one road exists, but barely.** Game 1 is cracked by the player's own eyes: waiting on the street, they see Alder Teacombe fall with Tansy Mossgrove beside them. Game 2 is cracked by testimony alone. But both then take the same last steps: an alibi naming a witness, the witness denying it, the weapon at the culprit's home.
- **The town does move without the player.** People keep their own routines, visit, quarrel, court, run errands and grieve. A player can sleep through the night of the crime (game 3) or watch it happen (game 1). Nothing waits for the player.
- **But the player can't push back.** There is no way to tell a liar you know they lied, to press a witness, or to make the culprit act. People answer the same eleven questions, so talking to anyone feels the same.

## What would make the roads many

Each road should be enough on its own to solve the case, and each should be something the town does anyway. None is a script waiting for the player.

1. **Your own eyes** (exists). Seeing the crime, or the culprit near the body, or the culprit washing or hiding something.
2. **Testimony** (exists). Alibis, and checking them with the witness they name.
3. **Things** (partly). The wound and the weapon should match: a bruise fits a blunt weapon, so a chipped bookend or a dented rolling pin. Today the wound is described but never matched. The culprit should also try to be rid of the weapon (hide it, wash it, put it back), so things can be missed, or caught in the act.
4. **Confronting** (new). Telling someone “Bramble Oakhollow doesn't remember seeing you” makes them do something. The innocent explain, by their nature: they were mistaken, or covering for something smaller, such as a courtship. The culprit lies again, goes quiet, avoids you, or, if cornered and frightened, confesses. It's the same rule for NPCs: a townsperson who catches a lie can confront too.
5. **Overhearing** (new). A culprit with someone they trust may confide, or let something slip. Listening from cover, or being trusted yourself, opens this road. It uses the relationships already in the game, so it exists only when the culprit really has someone close.
6. **The past** (partly). The motive is drawn from the town's history (an old quarrel, a lie found out). Asking people about the victim's quarrels and secrets should point at who had a reason, without proving it.
7. **The culprit acts** (new). Someone who knows too much (a witness, or the player) changes the culprit's days: they avoid them, try to discredit them with a rumour, or, on hard levels, worse. The case has a pulse, and waiting has a cost.

## Same play, different game

The Shakespeare plays shape the telling. They decide how the story is told and which moments matter, never what happens. Two games told as Hamlet differ in who did it, why, how they were found out, who the player came to love or distrust, and what the town did meanwhile. Proof would be:

- **Two roads, one town.** For one seed, two printouts solve the same case by different roads (say, own eyes and overhearing, against things and confronting), with different books at the end.
- **One play, two towns.** Two seeds both told as Hamlet, whose transcripts share no steps beyond talking and walking.
- **A test that keeps it true.** A simulation test plays a set of seeds by each road with a simple scripted investigator for that road. It checks that each road solves a fair share of cases on its own, so a change can't quietly narrow the game back to one road.

## Depth beyond the mystery

A small town should still feel full.

- **People differ in how they talk.** Menus draw on what each person is like and what they know: an outgoing person offers news unasked, an introvert tells more in a quiet word alone, someone grieving can't talk about the workplace's bread.
- **The town's own stories run alongside.** Courtships, falling-outs, errands and goals carry on through a mystery, and the player can step into them or not.
- **Things to do that aren't questions.** Helping with work, sharing a meal, being let in more often as trust grows. These are ways to come to know people, which opens roads 4 and 5.

## Noticing takes time (owner idea, 2 December 2026)

The owner: rooms will be seeded with furniture, pictures, shelves, drawers and other things, and `look` would grow huge if it listed them all. A person entering a room doesn't see everything at once. Some things you notice straight away, some only after a while, and some not at all. Looking and listening should be skills that grow with use, working with the perception stat the game already has.

- **A first glance.** On entering, `look` shows the room's people, doors and the big, plain things. Smaller things each have a seeded noticeability, and a glance finds them by chance, weighed by perception.
- **Looking around.** Staying and looking again, or `look around`, takes a minute and finds more each time, until the room has given up what this person can see. Waiting in a room lets things come to you the same way.
- **A closer look.** `examine` a thing (a shelf, a desk, a picture) gives a look at that thing alone: what's on the shelf, what's in the picture, a drawer left ajar. This is where small clues hide: a chipped corner, a note, mud on a boot.
- **Listening the same way.** `listen` picks up the loud things at once, and with time and skill the quiet ones: a murmur through a wall, footsteps outside.
- **Skills that grow.** Looking, examining and listening already build perception. Perception decides how much a glance finds, how fast looking around finds the rest, and what a closer look reveals. Two players in the same room can come away with different things.
- **Same rules for everyone.** Townsfolk notice by the same rules, so a sharp-eyed neighbour may spot what the player missed, and tell someone.
- **Many seeds together.** Each game is composed from several seeds working together: the town, its people, the crime, each room's things, and what each person notices. A clue might be in plain sight in one game and tucked in a drawer in the next, and noticed by the player, a neighbour, or nobody. So every game unfolds differently, without anything being scripted.

This adds a road to the mystery: **searching**, a careful look through a place finding what a glance missed. It also fills small towns, since every home becomes a place with its own things to find.

## Failing is fine if there's always something to do (owner idea, 2 December 2026)

The owner: failing is good for a game, as long as the player always has something active to do: jobs, tasks, building a reputation. A mystery that ends unsolved shouldn't leave the player with nothing. Life in town goes on, and so does the player's.

Where the game stands:

- **Tasks.** `tasks` lists what the player was asked to help with, but each town has only one request, the keepsake quest. Residents could ask for small things more often, by the same rules, from their own needs and goals.
- **Jobs.** Residents work. The player has no job and no need to work. The player could ask for work (help at the workplace, carry for the porter), be paid or thanked, and practise the skills the work uses.
- **Reputation.** Each person likes or dislikes others one to one, but the town has no sense of who someone is. A reputation should come from what people saw, were told and passed on, not from a single number, so it can differ from house to house and be wrong. It would apply to residents too: someone known as reliable, someone known for a false accusation.
- **After a failure.** When the culprit gets away, the town carries on. A wrong accusation could cost trust with the person accused and those who heard it, and steady work and kept promises could earn it back.

Open questions for the owner: which comes first, and whether the owner's lost message had more to it. **Answered (owner, 16 December 2026): jobs first** ([how a shift plays](workplaces-and-economy.md)).

### Windows of time (owner idea, 2 December 2026)

The owner: give the player windows of time to explore the town at different stages of the game. Some things are open only for a while, and the player chooses what to spend those days on.

- **Windows come from the town, not a script.** A guest staying only a few days, a trail that goes cold after the funeral, mint that grows back by evening, a courtship that ends by summer, a shop open only in the morning. Each window comes from what someone is doing or how something works, so nothing is forced, and residents face the same windows.
- **Missing one is fine.** When a window closes, it's gone, and the town has already opened others. This is how failing stays fine: there is always a next thing.
- **Between the big stretches, free time.** After a mystery ends, solved or not, the town has days of ordinary life (work, errands, people to know) before the next thing stirs. That's the time to explore.
- **The player isn't told.** Nothing announces a window. People say when they're leaving, or that the trail is going cold, in their own words, and the player notices or doesn't.

## Order

The owner approved the plan on 2 December 2026.

1. Match wound to weapon, and the culprit getting rid of it (road 3). This is small, and it makes things count. *The matching is built, and so is the culprit getting rid of the weapon (step 4, see below).*
2. Confronting (road 4), for players and NPCs alike. *Built (see below).*
3. The road-coverage test, with printouts of one town solved two ways. *Built (see below).*
   - The owner's exercise after step 3: the same town on the base game alone, then with the mod on top. *Done (see below).*
4. Overhearing a confidence (road 5), and the culprit acting on what they fear (road 7). *Both built (see below).*
5. Menus that differ by person. *Built (see below).*
6. Noticing takes time: seeded furnishings, a first glance, looking around, closer looks, and listening, all by perception. It may come sooner, as it is also how a seeded room hides a clue.

Each step comes with a content version, tests, and a playthrough read for coherence before it's printed.

## Results

### Step 1: the wound points to the weapon (2 December 2026)

From content version 99, a pack's weapon can have a `look`, its build, which examining it always shows: “You find the flat iron in the crate. It's heavy, with a flat base that narrows to a point.” The murder mystery mod's wounds now describe the shape that made them, such as “a bruise on the brow, with a small cut where a corner struck”, beside a marble bookend that is “a heavy block of marble, with sharp corners”. So the body points at a kind of weapon before any trace is found, and a player can match them by reasoning. Towns made earlier keep their pack's old text, which is saved with them.

- Simulation: a weapon's build shows from version 99, only for a weapon that has one, and not in older towns. [Simulation checks](../../internal/simulation/depth_test.go)
- Content: every weapon in the mod has a look, and each wound shares a word of shape with its weapon's look. [Content checks](../../internal/content/content_test.go)

The `go test ./...` suite (internal/simulation 329 s, 5 min 29 s in all), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

### Step 2: confronting a lie (2 December 2026)

From content version 100, someone who has found out that what a person told them wasn't true can tell them so, once for each lie. It's offered for anything told firsthand: a made-up rumor, or a culprit's alibi. In the menu it comes right after checking with witnesses: “Ruth Ali doesn't remember seeing you at home last evening.” Townsfolk do the same the next time they talk with the teller, after any rumor checks and corrections.

What happens depends on who's confronted:
- **A culprit, about their alibi,** confesses if they're nervous by nature and the confronter has more on them: they saw the culprit's face slip, or saw them out on the evening of the crime. “… All right. It was me. I never meant it to go so far.” Otherwise a careful culprit goes quiet, “I've nothing more to say to you.”, and anyone else insists, “Then they've forgotten. I know where I was.” A confession names no place or weapon, so the case still has to be put together.
- **Someone who made up a rumor** owns up if they're warm or nervous by nature, “You're right. I made it up. I'm sorry.”, winning back a step of trust. Otherwise they insist, and are trusted a step less again.

Both people remember it. The confronter's story gains a moment, “I told Wei Vasquez their story didn't hold up.” or, weighing 8, “Wei Vasquez confessed to me.”, and the person confronted gains “Wei Vasquez told me my story didn't hold up.” These reach Hamlet's “The conscience caught” and Othello's “Lies laid bare”.

Played through seed 42 (a new town, with the new names): Wei Vasquez gave an alibi naming Ruth Ali, Ruth Ali didn't remember it, and confronted, Wei Vasquez insisted. Over 16 seeds, the culprits went quiet or insisted. None confessed, because a nervous culprit also needs the player to have seen something more. The confession is tested directly, and step 4 (the culprit acting on fear) and the noticing work will make it come up in play.

- Simulation: the player confronts a culprit once, the reply follows their nature, both notebooks and the player's story keep it, and the town restores. A nervous culprit confesses only with more against them. The shared rule serves townsfolk too, a rumor's teller owns up by warmth, older towns offer nothing, and tampered confrontations are rejected. [Simulation checks](../../internal/simulation/confront_test.go)

The `go test ./...` suite (internal/simulation 432 s, 7 min 16 s in all), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

### Step 3: proving the roads (2 December 2026)

`TestEveryRoadSolvesItsShare` plays 30 village towns with the mod's weapons, each three times. Each time an investigator uses one road alone, and the road solves a town when it names the culprit and nobody else:
- **Watching.** Waiting on the street by the workplace, they name whoever they see beside the victim in the minute they fall. This solved 14 of 30. The rest were crimes inside a home, or out of sight. Standing in the middle of the street solved none, because the culprit won't strike with anyone within three squares.
- **Asking.** They introduce themselves to every grown-up, ask what they saw last night, check each alibi with its witness, and name whoever's fell through. This solved 29 of 30. Introductions matter: a private culprit won't talk to a stranger.
- **Things.** They find the weapon whose wound it fits and which carries a fresh trace, and name whoever holds it or the only grown-up of the home it's in. This solved 24 of 30. Couples sharing a home are the rest.

Every town was solvable by some road. The test fails if watching drops below 10, asking below 25 or things below 20, so no change can quietly narrow the game back to one road. [Road checks](../../internal/simulation/roads_test.go)

Seed 42 is printed solved two ways ([printouts](../printouts/README.md)): by watching, with no question asked, told after Twelfth Night; and by asking and confronting, ending in a confession, told after Hamlet. Playing them found one thing to fix. From content version 101, a host stays with the visitor they let in for a few minutes, instead of setting off on an outing the same minute. Still open, for step 4: a culprit who has confessed still lets the player in, and seeing the victim fall isn't yet a moment of the player's story.

The `go test ./...` suite (internal/simulation 388 s, 6 min 35 s in all), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

### The base game, then the mod on top (2 December 2026)

The owner asked to see seed 42 on the base game alone, with only the Shakespeare narration, and then with the murder mystery mod on top. Both are printed ([printouts](../printouts/README.md)). The mod stacks without changing the base: through the whole first day the same commands get the same town, and the mod adds only its two things, a garden trowel and a flat iron. On the second morning the body is found and the mod's question appears. The player solves it by asking and by the weapon. The base game's book is told after Twelfth Night, and the mod's after Hamlet.

Playing the base game alone showed gaps the mystery had covered. From content version 102 (`foundationVersion`, in [foundation.go](../../internal/simulation/foundation.go)):
- **Errands are told.** Bringing someone what they asked for is a moment of both characters' stories (simulation). Meetings in a row are told as one sentence, “I met the porter, the clerk, the guest, and Kenji Kowalski.” (terminal).
- **Waits.** Someone the waiter knows stops a wait only by coming right up to them, and the wait says who. When the hour waited for comes, that's what's said. Voices name the talk that stopped the wait, not the workplace's own chatter (simulation; this closes a step 3 open item).
- **A held answer** to “How are you holding up?” is now said: “The guest doesn't answer straight away.” (simulation).
- **The terminal.** “knead the dough” is offered only at the prep bench (simulation) and is worded properly (terminal). Things in a box are one bullet. “You reach X. X draws closer.” and a smile told twice are said once.

The two step 3 printouts were played again at version 102 and end the same way. Three plain waits came out of the asking way's script, since the wait now stops when Wei Vasquez comes up.

- Simulation: an errand is a moment of both stories from version 102 and not before, a known passer-by doesn't stop a wait while a stranger does, someone coming up says who, and the hour waited for is said. Kneading is offered only at the bench. [Version 102 checks](../../internal/simulation/foundation_test.go) · [Knead checks](../../internal/simulation/baking_test.go)
- Terminal: meetings in a row read as one sentence. [Recap checks](../../cmd/sloptown/recap_test.go)

The `go test ./...` suite (internal/simulation 372 s), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

Still open: following someone who walks as fast as you stops at every step, the prep bench can't be seen, `tasks` after a finished errand says nobody asked you for anything, greeting someone again reintroduces you, and a long wait can list “Out of sight now” twice.

### The open items fixed (2 December 2026)

After the stacking check (the owner's top priority, see [mods](mods.md#stacking-2-december-2026)), the four items left open by the base-game run are fixed, from content version 104 (`everydayVersion`, in [everyday.go](../../internal/simulation/everyday.go)):
- **Following.** A walk to someone on the move goes on while the walker keeps pace (simulation). The terminal caps one walk at 30 steps and then says “You stop following.” (terminal).
- **The prep bench** is a bench where the worker works, seen, walked to and examined, and kneading is offered and works within reach of it (simulation).
- **Greeting again.** Introducing yourself to someone you've already introduced yourself to is refused: “Ruth Ali already knows you.” (simulation).
- **Done errands.** The scene carries what the player brought people (simulation), and `tasks` lists it (terminal).

The six seed-42 printouts were played again and end as before; the two mystery scripts each lost three walks.

- Simulation: the bench is where the worker works and kneading works beside it, a bench elsewhere is rejected, a second introduction is refused, done errands are remembered from version 104 and not before. [Version 104 checks](../../internal/simulation/foundation_test.go)
- Following at pace is shown in the mystery printouts; no test drives a townsperson's walk yet.

The `go test ./...` suite (internal/simulation 389 s), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

### Step 4, first half: the culprit acts on fear (2 December 2026)

From content version 105 (`fearVersion`, in [fear.go](../../internal/simulation/fear.go)), all in the simulation, by the same rules for everyone:
- **Who the culprit fears.** Once the body is found, anyone who asks the culprit what they saw last night, answered or not, or confronts them with a lie. The mystery keeps the list (`Feared`).
- **The door.** The culprit won't let in someone they fear: “Wei Vasquez opens the door a crack, sees it's you, and shuts it again.” This fixes the step 3 bug: a culprit who has confessed was confronted, so they no longer let the confronter in.
- **Getting rid of the weapon.** On the first night they fear someone, from 22:00, the culprit takes the weapon from home and leaves it at the far end of the street. By the rule of the blow, they put it down only when nobody within three squares can see. Watched until dawn, they take it home and try again the next night. The trace stays on it, so it still fits the wound. Nobody asked, nothing changes.
- **Seeing the fall.** Anyone who can see the victim as they're struck remembers seeing them fall, with the culprit if they could see them too. They tell it when asked about last night, as “At (time), I saw (victim) fall, with (culprit) beside them.” It's a moment of their story, “I saw Alma Delacroix fall.”, which fixes the other step 3 bug. Finding the body afterwards is still a moment of its own.
- **Finding the weapon** after the deed is a moment of the finder's story: “I found the marble bookend, and it bore the mark of what had been done.”

Playing seed 42 again changed three printouts. Asking Wei about last night now makes Wei shut the door and move the bookend that night. So each road that ended at Wei's home now finds the bookend beside the body the next morning, and waits for Wei to come by before naming them. Wei walks up in the afternoon of day 3, after a few waits cut short by other passers-by. The watching road is unchanged: that player asks nothing, so Wei fears nobody.

Overhearing came next (below). Not built yet: a culprit avoiding someone they fear on the street, or spreading a rumour about them.

The `go test ./...` suite (internal/simulation 600 s), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

- Simulation: the asker is feared, and a refused question counts. The weapon is left at the far end and keeps its trace, the culprit stops once it's done, and the feared asker is shut out. Nobody asking means no fear, and an older town's culprit fears nobody. Falls are seen, become story moments and are told, in 14 sightings across 30 towns. A broken fear list is rejected. [Step 4 checks](../../internal/simulation/fear_test.go)

### Step 4, second half: overhearing a confidence (2 December 2026)

From content version 106 (`confideVersion`, in [confide.go](../../internal/simulation/confide.go)), all in the simulation, by the same rules for everyone:
- **The confidant** is the one person the culprit trusts most, at trust 3 or more, alive and not the victim. Without one there's nobody to tell, and no road. In 30 village seeds with the mod, 12 culprits had someone: ten a partner or family in the same home, two someone living elsewhere.
- **Going to them.** From the morning after they first fear someone, from 7:00 until 22:00, and not while at work in an open shop, the culprit goes to the confidant. They go to the confidant's door and knock to be let in, into the shop where the confidant is, or along the street to them.
- **Telling it,** once, when the culprit sees nobody else within earshot: “I have to tell someone. It was me. (victim). I never meant it to go so far.” The confidant can only stare (“…”). It names no place or weapon.
- **Hearing it.** The confidant remembers it. Anyone who sees both of them within earshot hears it with who said it. Anyone round a corner within a voice's carry hears the words alone. New: anyone just outside the front door, when it's said within two squares of where a visitor steps in, hears the words through the door. Each memory carries `Confessed`, stops a wait, and is a story moment (confided, overheard or caught). Ordinary townsfolk talk still doesn't stop a wait.
- **The plays.** Hamlet's stages take the new moments, as listed in the [printouts](../printouts/README.md).
- **Fixed.** A culprit going for the weapon at night now steps out of a shop or someone else's home first. Before, they stayed put until the night was over.

The seed-42 printouts don't change: Wei Vasquez trusts nobody that far. [Seed 28 is printed solved by overhearing](../printouts/town-28-overhearing.md). The player asks Priya Nakamura about last night, waits at her sweetheart Hassan Abebe's door, and catches her confession through it after her shop closes. The next morning they find the kettle by the body and name her.

**Answered (owner, 24 December 2026, by the question tool): by nature and trust.** A confidant keeps a secret or lets it slip by their nature, their loyalty and how juicy it is; anyone can be asked what they heard and answers by the same; a secret that gets out costs the teller trust with whoever confided it. Still open: a confidant or overhearer doesn't yet tell anyone what they heard, and nobody can be asked about it. The player can't yet hide to listen on purpose, though hiding already keeps them out of the culprit's sight. A crowded home rarely gives the culprit a quiet moment.

The `go test ./...` suite (internal/simulation 418 s), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

- Simulation: the culprit tells the one they trust most, once, and the confidant remembers it as a story moment. The confession's words, a fragment of them, an overheard telling, and a murmur or the culprit's own words not kept as hearing. Listening at the door, and Hamlet's stages. [Step 4 checks](../../internal/simulation/confide_test.go)

### Step 5 design: talking differs by who you talk to (2 December 2026)

The owner's word: introverted and outgoing, with a strength at either end. So each end of the scale gets its own strength in how they answer, by the same rules for the player and for townsfolk. From content version 107 (`mannersVersion`, in manners.go), the person spoken to shapes the conversation:
- **An outgoing person (outgoing 7 or more) offers news unasked.** Greeted, they answer with their latest news the greeter hasn't had from them, in the same breath: “Hello. Have you heard? At 9:12, I saw Ruth Ali take the trowel.” Grieving, they say it gently: “Hello. I keep thinking about last night. At 19:19, I saw Arjun Osei go out.” It counts as told, so it isn't offered twice. Someone who keeps things private still keeps them from people they don't know.
- **An introvert (outgoing 3 or less) opens up in a quiet word.** Talking with someone they know, with nobody else they can see within earshot, they trust that person a step more, once a day. Nothing announces it. Quiet talks over days add up, so an introvert may come to trust the player enough to confide in them (road 5).
- **Someone grieving gets a word of sympathy, not small talk.** When the dead person was their partner, parent or child and they know of the death, the menu offers “I'm so sorry about Arjun.” first, by first name, and drops the workplace's bread and the workroom. Said once, it's met with an answer that fits who the dead was to them, never a thank-you (thanks would please the one who said it): a partner, “That's kind of you. I keep expecting them to walk in.”; a child, “It doesn't feel real yet. They were here at supper.”; a parent, “No one should outlive their child. But it's kind of you.” They warm a step to whoever said it.

Owned by the simulation: who is which, the answers, trust and warmth. The terminal shows the menu and replies as it does now.

### Step 5 results (2 December 2026)

Built as designed above, in [manners.go](../../internal/simulation/manners.go), with two changes found by playing seed 28. The sympathy answer differs by who the dead was to the person, so a family doesn't answer in one voice. And it's never a thank-you, because being thanked pleases the one thanked (group_feelings.go), and sympathy shouldn't. A grieving outgoing person still offers their news, gently. Also fixed: from version 107, the story's “let me in” no longer names a dead member of the household.

[Talking after a death](../printouts/town-28-talking.md) prints it. The other seven printouts don't change.

Still open: offering sympathy isn't yet a moment of the story. Townsfolk don't yet offer each other sympathy unprompted. An introvert's quiet word works for townsfolk talking to each other, but no townsperson seeks one out. In the base game, townsfolk see too little day to day for outgoing news to come up often; noticing (step 6) will give them more to tell.

The `go test ./...` suite (internal/simulation 429 s), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

- Simulation: an outgoing person offers news unasked, and not the same news twice; an introvert wouldn't. A quiet word gives trust once a day, not with someone else in earshot, and not to an outgoing person. Sympathy comes first, is answered without thanks, warms the grieving person, and isn't offered twice. Broken saves are rejected. [Step 5 checks](../../internal/simulation/manners_test.go)

### Grief and sympathy that differ by person: design (2 December 2026)

The owner, after reading step 5: “everyone shouldn't grieve the same and everyone should not have sympathy showing in the same way, it should be a seed dynamically.” So from content version 108 (`griefVersion`, in grief.go), each grieving person and each person offering sympathy does it their own way, drawn from their nature and the seed. The same rules hold for the player and the townsfolk.

**How someone grieves.** Each bereaved person (the dead was their partner, parent or child) has a way of grieving, drawn once from their nature with a seeded lean:
- **Open** (warm or outgoing, mostly): they talk about the dead, and a word of sympathy helps. “They'd have liked that you came by.”
- **Quiet** (introverts, mostly): “Yes. I'd rather not talk about it just now.” They don't offer news unasked while grieving, even if outgoing. Sympathy still warms them a step.
- **Brisk** (careful people, mostly): they keep busy. “There's a lot to see to. But it's kind of you.”
- **Raw** (prickly people, mostly): “Everyone keeps saying that.” Sympathy doesn't warm them yet.

Each way has a few answers, and the seed picks one for each person, so one family doesn't answer in one voice. How hard the news hits also varies. Today everyone in the household drops to the bottom of their mood and stays home the next day. From version 108, the drop is drawn by nature (calm people less, nervous people more), so some go out the next day and some don't.

**How someone shows sympathy.** The words come from the speaker's nature:
- warm: “I'm so sorry about Arjun.”
- plain-spoken: “Hard news about Arjun.”
- introverted: “I heard about Arjun. I'm sorry.”
- outgoing: “I was so sorry to hear about Arjun.”
- careful: “I'm sorry for your loss.”

The player starts in the middle, so they're offered the warm words, and others open as their nature moves. A townsperson offers sympathy on their own only if they liked the dead or are warm, with a seeded chance. Some never say anything.

**A visit opens with a word.** A townsperson let into a home speaks to their host by those rules. They offer sympathy if the host grieves and it's theirs to offer. Otherwise, if one of them is an introvert and they're alone, it's a quiet word (step 5).

**In the story.** Offering sympathy is a moment for both people: “I told Lucia Osei I was sorry about Arjun.” and “Ravi Silva told me they were sorry about Arjun.”

**All emotions, not just grief.** The owner: “this goes for all emotions.” Every feeling in the game should differ by person, drawn from their nature and the seed: pleasure, embarrassment, irritation, low spirits, fear, grief, sympathy, and any added later. That covers how strongly it's felt, how long it lasts, how it shows, and whether it shows at all. Version 108 does this for grief and sympathy. Next comes an audit of the feelings already in the game, to find the rules that are the same for everyone, such as everyone in a household dropping to the bottom of their mood at a death, or every “Thank you” pleasing the speaker. Each one found gets a seeded, nature-drawn version in its own content version.

### Grief and sympathy results (2 December 2026, content version 108)

Built in [grief.go](../../internal/simulation/grief.go), as designed above, with these changes found by playing:
- **Answers step through, not repeat.** Each grieving person goes through their own answers in a seeded order, one per person who offers sympathy, so Oskar Santos gives three callers three different answers. Each way has three or four answers; open grief adds the one fitting who the dead was to them (step 5).
- **Calling on the bereaved.** Townsfolk rarely visit each other's homes (a probe of six towns over three days found three knocks, none let in), so a visit opening with a word wouldn't come up. Instead, the day after a death, some townsfolk call on the bereaved: 70 in 100 of those who liked the dead, 40 in 100 of the warm, 10 in 100 of the rest. They set off between 10:00 and 16:00, knock, introduce themselves if needed, say their word to one of the grieving (the dead's partner first), and go. If the grieving person is an introvert and they're alone, it's also a quiet word (step 5).
- **Heard by others.** Whoever else sees both and is within earshot hears the sympathy offered, and a wait stops for it: “You hear Ruth Fischer tell Oskar Santos, “I was so sorry to hear about Marcus.” Oskar Santos answers, “It helps to hear it. …””.
- **“Comes in.”** A wait in a home stopped by someone walking in now says “Saffron Fischer comes in.”, not “comes up to you.”: they may have come for someone else.
- **Visitors leave.** A townsperson with a job who found themselves in someone else's home stayed there until their next outing. From version 108 they go out and on with their day. This also moves the culprit on after confessing in the [overhearing printout](../printouts/town-28-overhearing.md) (two lines).
- **Not yet done:** how hard the news of a death hits is still the same for the whole household (the bottom of their mood). That moves to the audit of all feelings, next.

[Calling on the bereaved, seed 15](../printouts/town-15-calling.md) prints it; [talking after a death](../printouts/town-28-talking.md) is reprinted, with the Oseis' own answers. In the small seed-28 town nobody happens to call. Across 24 village seeds, townsfolk called in 6, and across 8 larger test towns, in 4; in the rest nobody grieving was at home, or nobody chose to go.

The `go test ./...` suite (internal/simulation 453 s), the phase 0 check script and the seed-42 smoke command passed. The smoke hash repeated unchanged, `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

- Simulation: the four ways of grieving are all drawn, a person's way is fixed, introverts lean to quiet grief, there are at least four ways of offering sympathy, and no answer is a thank-you. The bereaved are called on in at least three of eight towns, each caller once, answered in at least four ways, both remember it as a moment of their story, nobody is left in someone else's home, and the town restores. Step 5's sympathy check now expects each person's own words and answer, and no warmth from raw grief. [Grief checks](../../internal/simulation/grief_test.go)

### Audit: feelings that are the same for everyone (2 December 2026)

The owner: every emotion should differ by person, by nature and the seed: how strongly it's felt, how long it lasts, how it shows, and whether it shows at all. Read through every feeling in the simulation, what already differs and what doesn't:

| Feeling | Already differs | Same for everyone |
|---|---|---|
| **A death** (react.go) | Calm people living elsewhere aren't moved. Earlier deaths harden people (hardened.go). | The whole household drops to the bottom of their mood (-3) and stays home the next day. Anyone who liked the dead drops 2, everyone else 1. |
| **Low spirits and good spirits** (mood.go) | Nothing. | Every feeling moves mood exactly one step. It drifts back a step every 12 hours for everyone, so the bottom takes 36 hours for anyone to climb out of. Good spirits (+2) and low (-2) begin at the same point for all. |
| **Pleasure** (group_feelings.go) | Nothing. | Each step lasts an hour for everyone. Any “Thank you” pleases whoever is thanked by one step. A goal come true is three steps for everyone. |
| **Embarrassment and irritation** (traits.go) | Lasts half again as long for the nervous, half as long for the calm, half again in a low mood. | What triggers it: anyone ignored at the table is embarrassed, anyone lied to (unless easygoing) is irritated. One step each time for all. |
| **How feelings show** (expressions.go) | Nothing. | Everyone's face shows the same way: “is smiling”, “'s jaw is set”, “'s face is flushed”. Nobody hides a feeling, and grief has no face at all. |
| **The culprit's fear** (fear.go) | Nothing. | Every culprit shuts out whoever asked, gets rid of the weapon the same night, and confides as soon as they can. |
| **A memory's feeling recalled** (memories.go) | Which memories someone keeps. | Telling it again brings back one step for everyone. |
| **Grief and sympathy** (grief.go) | Done in version 108. | |

**The order, one content version each, smallest first:**
1. **A death hits each person differently** (version 109). How far the news drops someone's mood is drawn from their nature and closeness, with a seeded lean. In the household: nervous people and raw grief fall to the bottom; calm people and brisk grief drop less, and may go out the next day to keep busy. Those who liked the dead: one to three steps. Others: none to one, with the calm least moved. Grief shows on the face: red eyes, or a far-off look.
2. **Moods move at each person's pace** (version 110). How long a mood takes to drift back, and how far one feeling moves it, drawn from nerves and the seed: the calm settle in hours, the nervous carry it for a day or more. Where good spirits and low begin differs a little too.
3. **Pleasure differs** (version 111). How long it lasts (warm people longer), whether thanks pleases at all (prickly people shrug it off sometimes), and how much a goal come true lifts someone.
4. **Faces differ** (version 112). Each person shows each feeling their own way, drawn once: some flush, some go quiet, some laugh it off. Some people's faces don't show it at all; careful people hide irritation more often.
5. **Fear differs** (version 113). A culprit's fear drawn by nature: some get rid of the weapon at once, some hold on to it a night longer, some never confide, some shut no one out but go quiet instead.

### Names and the town's opening (2 December 2026)

The owner, reading the town preview: two people shared a first name (“Wren Wickerby and Wren Briarwell”, from an old build), and “this history is kinda goofy … it gives irrelevant random info. People will want culture, what genre, like sci-fi, fantasy”. Agreed with the owner:

1. **First names rarely repeat.** When a new town draws a first name already taken, it draws again, up to 64 times. Only a very short mod name list could still allow a repeat. Families renaming their children follow the same rule. Saved towns keep their names.
2. **The opening tells the world first, then the town's story.** It begins with a setting line: era, genre and culture, such as “Present day. An ordinary village where everyone knows the worker's hours.” Then come two or three lines of the town's own history: how the street came to be, when a shop opened, a quarrel between two families. Only then come the people. Small personal events (who told whom a fib, who helped whom) leave the opening. They stay in the town's past, and people still remember them.
3. **A setting for the base game and each content pack.** The base game is a present-day, everyday village. Hedge magic is folk fantasy, with charms and brews. The murder mystery changes no setting, and gives no spoilers. The opening and, later, the narration use the setting. A sci-fi pack comes later, as its own step (foundation first).

**First names, done.** New towns and families redraw a first name already taken, up to 48 times. In 40 seeds, every village and town has no repeated first name; in the largest town (96 townsfolk, 72 given names) a name repeats only once the list runs out. Before the change, seed 1's town had Daniel Mensah and Daniel Blackwood. None of the nine printouts changes. The `go test ./...` suite, the phase 0 check script and the seed-42 smoke command passed, with the smoke hash unchanged ([names check](../../internal/simulation/names_test.go)).

Order: commit version 108, then names, then the opening and settings, then the feelings audit's first item (a death hits each person differently).

### Reading the terminal (2 December 2026)

The owner, reading the printouts:
- **“You notice …”.** When a person comes into view while you stay in the same place, the turn says so on its own line: “You notice Bramble Oakhollow to the south.” It isn't folded into “To the south: …”. Things are still listed as before. Going into a new place still lists everyone, because everything there is new.
- **The menu's instructions go under the choices.** “What do you say?”, then the numbered choices, then “Enter a number, or type cancel or another command to move on.” on the last line, where the eye is when choosing. The “Which … do you mean?” menus follow the same layout.
- **Only what you can see.** “Out of sight now: the clerk, the guest, and the street phone.” takes space and doesn't help. When you move, nothing is said about what's now behind you. When you stay put and a person you were watching walks out of view, one short line says so: “Saffron Fischer goes out of sight.” Things get no such line.
- **The map key.** It already prints under the first map of a game, and `key` shows it again. `help` will say so.

**Reading the terminal, done.** In the terminal and its tidy layout (cmd/sloptown), with the wording of who you know in the simulation (observation.go):
- **Who comes and goes.** Someone seen for the first time this session is noticed, on their own line: “You notice Ruth Ali to the south, a familiar face (the greengrocer at the greengrocer's).” Someone known who comes back while you stay “comes back into view”. Someone who walks out of view while you stay “goes out of sight”. Your own steps leave nothing to tell: people back in view because you moved are only placed, and what you walked away from isn't listed. The workplace's own people, once seen, potter in and out without a word.
- **Who you know.** “Known from around town” becomes what they are to you, as anyone in town would know it: “Familiar faces: the worker and Lucia Osei (married to the late Arjun Osei).” That's their work, their partner, or whose child they are; never a feeling or a level. Each familiar face is named once a session, including faces from `look` or the opening scene. On easy, where you know everyone, the opening says “You've lived here a while, and know most faces.”
- **Menus.** The question, then the choices, then how to answer.
- **No table.** “Nobody's sitting at a table near you.”
- **Printout scripts** no longer try what the game refuses (walking to what's already in reach, waiting for an hour that has come, the table indoors), or introduce the player to people they already know on easy. Every story ends as before.
- **Checks.** The `go test ./...` suite (internal/simulation 450 s), the phase 0 check script and the seed-42 smoke command passed, with the smoke hash unchanged.
- **Decided (owner, 15 December 2026):** “hi NAME” to someone who already knows you becomes a simple greeting, warm or cool by how they feel about you, not a second introduction. Built since (`greetings.go`; noted in the roadmap check of 22 December 2026).

**The town's opening, done.** The preview (preview.go) now opens with the world, from a new `setting` list (setting.go, [content packs](../content-packs.md)): a world line for the era, genre and feel, and an origin line for how the street began. The base game has five worlds and eight origins, all present day and everyday; hedge magic replaces them with folk fantasy (“Present day, with a little folk magic. A village where a brew for a cough is as ordinary as bread.”, a street that “began as a moonlit market for herbs”). Then the town's own story: how long the workplace and each shop have stood, and one thing from its past that still holds, either a quarrel still felt on either side (“X and Y haven't got on since they quarrelled, five years ago.”) or else a marriage (“Oskar and Marcus Santos married three years ago.”). Who told a fib or helped whom stays in the town's past and its chronicle, not the opening. The murder mystery adds no setting, and tells nothing of what's coming. Every printout's opening is reprinted; nothing after it changes. A sci-fi pack is still to come, as its own step. The `go test ./...` suite (internal/simulation 456 s), the phase 0 check script and the seed-42 smoke command passed, with the smoke hash unchanged.

**A death hits each person differently, done (version 109).** In the simulation (death_hits.go, react.go). How far the news lowers someone's mood is drawn from their way of grieving (grief.go), their nerves and the seed, on the −3 to 3 scale, where only the bottom keeps someone home:
- **At home with the dead:** raw grief falls to the bottom. Open and quiet grief fall two to five steps, a step more for the nervous and a step less for the calm, so most reach the bottom but not all. Brisk grief falls one to three and usually goes out the next day to keep busy.
- **Those who liked the dead** fall one to three steps. Everyone else: the calm aren't moved, the nervous fall a step, and in between the seed decides. Hardening by earlier deaths still takes a step off each time.
- **Grief shows**, while someone is in low spirits or worse, in their own way: open grief as red eyes, quiet grief as a far-off look, brisk grief as a tired face kept busy, raw grief as a face set hard. For one in five it never shows, and for one in two of the careful. It's only how they look; nobody remembers it.
- **Developer tools:** `profile` shows each person's way of grieving and whether it shows.
- **Seed 28's Osei family** now differ. Lina and Tariq, nervous and open, are at the bottom with red eyes. Lucia, as low, doesn't show it. Bartholomew, calm and brisk, is at −1 and out on the street, coming up to the player twice while they wait at the Abebe door. The overhearing script waits twice more, so Priya's confession is overheard at 17:00 as before. Every story ends as it did; the other printouts are unchanged.
- **Tests and checks.** TestBadNews and TestHardenedByTragedy now check each person's own fall rather than a fixed one. The `go test ./...` suite (internal/simulation 471 s), the phase 0 check script and the seed-42 smoke command passed, with the smoke hash unchanged.

**Moods move at each person's pace, done (version 110).** In the simulation (mood_pace.go, mood.go, react.go). Each time a mood moves, the time it takes to drift a step back toward even is drawn for that person:
- **Low spirits** linger by nerves: the calm settle a step in about six hours, the nervous take about eighteen, everyone else about twelve.
- **Good spirits** linger by warmth: warm people keep them about half as long again, prickly people lose them sooner.
- **A seeded lean** of up to a fifth either way on top, so two people of the same nature still differ.
- **Some moods swing:** each feeling moves them two steps, not one. Two in five of the nervous, one in ten of those in between, none of the calm.
- **Developer tools:** `profile` shows each person's pace and swing.
- **Not done, on purpose:** where low and good spirits begin (−2 and +2) is still the same for everyone. Faces, readiness to speak, check-ins and the narrator all read that line, so moving it per person is its own later step.
- **Seed 28:** Lina Osei, nervous, is still low and red-eyed on the third morning and comes up to the player at the body before Priya does, so the overhearing script waits an hour more. The accusation and every story end as before; the other printouts are unchanged.
- **Checks.** The phase 0 check script, which runs the `go test ./...` suite (internal/simulation 460 s), and the seed-42 smoke command passed, with the smoke hash unchanged. The profile shows mood pace only in towns from version 110.


### Pleasure differs by person (version 111, 3 December 2026)

The simulation owns the rule in [pleasure.go](../../internal/simulation/pleasure.go). Each person's pleasure lasts by warmth with a seeded lean of up to a fifth either way: warm people carry each step about half as long again, prickly people about three tenths less. The seed decides whether a particular thank-you moves a prickly person; being unmoved produces no pleasure announcement. A goal come true lifts someone two or three steps, drawn per person, with warmth leaning toward the stronger lift. Either is strong enough to leave a kept memory. Players and residents use the same rule, including pleasure from help, good work and recalled memories. Older towns retain the previous duration, thanks and goal rules.

`profile` reads the pace and goal lift through `internal/storage`; these numbers stay outside player views. No schema or saved identity fields were added. Tests exercise different people and seeds, actual reactions, an unfelt thank-you, fading, snapshot validation and the old rules.

The printout summaries are labelled as written afterwards. The overhearing summary now follows the played order and separates background from what the player learned. It names Priya rather than guessing pronouns; character-specific pronouns remain the separate approved feature above. The three version-98 games remain historical transcripts; all nine current towns were replayed with the final version-111 build. Their complete terminal output matches the previous printouts byte for byte, and their endings were read for coherence; no player script changed.

An actual version-110 SQLite save was continued by both executables from a saved checkpoint. Both produced identical player output and replayed to tick 3, sequence 14, SHA-256 `8280015d6d64fa89b85917330b938a67d2d46be56f1c6aff38fa37993ca1b0e5`. The new pleasure profile correctly stayed absent.

**Verification:** final printout replay passed. The initial concurrent full-suite and phase-0 runs both hit Go's ten-minute timeout in `TestEverySeedIsSolvable`, without a failed assertion. The checks were rerun sequentially with `GOMAXPROCS=2` to reduce contention: `go test ./...` passed (simulation 516.444 s); the phase-0 script passed (simulation 533.458 s), including vet, builds, pack validation and both smoke runs. The direct seed-42 README smoke run passed with SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. No requirement blockers; familiar greetings and seeded character identities remain approved follow-up work.

### Faces differ (version 112, 3 December 2026)

`internal/simulation` owns the rule in [faces.go](../../internal/simulation/faces.go). Each person's embarrassment, irritation and pleasure have their own stable seeded way of showing, weighted by their starting nature. Embarrassment may flush the face, lower the eyes with lips pressed together, or bring a brief uneven smile. Irritation may set the jaw, press the lips thin, or draw the brows together. Pleasure may bring a smile, brightened eyes, or a small smile at the corners of the mouth. Some people show none of a particular feeling; careful people conceal irritation more often. The seed and the shared starting-trait draw keep the styles stable through personality drift and save/reload, without new saved fields or random-stream draws. Player and residents use the same expression rule.

Witnesses remember the gesture they could see, never a feeling label. A hidden expression creates no sighting or journal entry. Missing the change stays missed even if the witness comes into view later. Consoling and apologising read visible expressions; visible embarrassment cannot reveal concealed irritation through an apology choice. Players see their own existing felt lines, not a view of their own face. Grief, relief, preoccupation and a liar's slip keep their existing rules. `internal/storage` supplies expression styles to the terminal's developer-only `profile`; older saves keep their previous faces and omit that profile line.

**Printouts.** All nine current scripts were replayed unchanged and their changed passages and story endings read for coherence. Seven printouts changed; the asking and watching ways are unchanged. The seed-15 worker has a small smile; the seed-28 worker's eyes brighten. Ruth Ali and, in the magic town, Ruth Ashgrove and Marisol Silverleaf show small smiles. The seed-42 porter no longer shows pleasure, and nobody remembers seeing that smile. In the mystery mod's ordinary playthrough, fewer expression sighting events shift the existing sequence-seeded lie check: the player now sees Wei's eyes flick away, and Wei confesses when confronted. The written opening summary now matches that branch. The culprit, evidence, final accusation and Hamlet ending are unchanged. The three historical version-98 transcripts stay as historical records.

**Save and replay.** A new small-smile sighting was saved after a checkpoint, reopened and replayed; it matched uninterrupted play at tick 249, sequence 552, SHA-256 `f91ad19f49bb658d20a77f786ff6850433e80256f5c31390bbbef25257230790`. A version-111 save continued with identical output and replay results under both executables, at the same tick and sequence, SHA-256 `de3ad8d71b03585174e559595e24138861d7687b3cf0ba0effe28b927e7505ce`. Its expression-style profile correctly stayed absent.

**Checks:** focused expression and visibility checks passed, as did `go test -short ./...` (simulation 101.739 s). The direct seed-42 smoke run passed with unchanged SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. The full `go test ./...` suite passed (simulation 524.315 s). The phase-0 script passed (simulation 530.286 s), including vet, builds, pack validation and both unchanged seed-42 smoke hashes. Both full checks ran sequentially with `GOMAXPROCS=2`. No requirement blockers. Fear (113), familiar greetings and seeded queer-inclusive identities remain follow-up work.

### Fear differs (version 113, 3 December 2026)

`internal/simulation` owns the response in [fear_ways.go](../../internal/simulation/fear_ways.go). The seed and starting nature independently draw when someone tries to get rid of the weapon (at once, the first night, or a night later), whether they will ever confide, and whether feared visitors are shut out or met with less talk. The nervous lean toward prompt disposal and shutting people out; the calm lean toward waiting. Warmth leans toward confiding and care toward keeping it private. The choices are stable through personality drift and save/reload, with the same rule for players and residents.

The first feared encounter is saved as `Mystery.FearTick`, an omitted zero in older saves. Another question or another asker does not restart the delay. Night timing handles questions before dawn and after 22:00. Someone acting at once puts disposal ahead of confiding; the other responses keep the existing schedule. The culprit still needs access to the weapon, a route and a moment with nobody close by watching. A weapon held by someone else is left alone. A willing confidant still needs a trusted, living person who is awake, and the existing privacy and shop rules still apply. No relationship or confession is supplied to make a route work.

Someone who goes quiet can still admit a known visitor by the ordinary rules; strangers retain the usual boundary. Subsequent greetings and voluntary news questions get “I don't feel like talking just now.” from someone who fears the asker. The first question can still produce the alibi, and confronting a checked lie retains its existing response. Refusing entry and reticence remain directional. `profile` reads each person's possible culprit response through `internal/storage`; player views contain only observed actions and replies. The terminal adds no simulation rule.

**Printouts.** All nine current printouts were replayed. The three seed-42 investigating scripts now approach Wei or Mira on the street after they leave the workplace to fetch the weapon, instead of trying to talk to someone who has left. Confrontations and confessions still happen, and the bookend is dropped that day as the player moves away, rather than that night. In seed 28, Priya never confides. The player waits at Hassan's door in vain, then sees Priya drop the kettle while heading home. The next morning they examine the round bruises and the round-bellied, dented kettle before accusing Priya. That printout is now titled “waiting for a confidence”, and honestly shows a different discovery route; it no longer claims a successful overhearing. Only player scripts and written summaries were adjusted; the town and its seed were not tuned to preserve a story. All five printed mysteries still solve. The five other current printouts and the three version-98 historical transcripts are unchanged.

**Save, retry and replay.** A trigger failed the SQLite receipt write on the first feared encounter. The stored clock, sequence, town, events and receipts stayed unchanged. After removing the trigger, retry/restart replay matched uninterrupted play at tick 1520, sequence 3217, SHA-256 `dedd9e397cd48854aeec94d8d00890f43bc7f92e89364029cd2aedc480fdcd9c`. A version-112 save continued with identical player output and replay under both executables, at tick 1520, sequence 3216, SHA-256 `05cf6054abc8441aa2f658f17d6c60af7ac5ed2fce2065cf6c09f69f4525e357`. The old save neither acquired a fear-onset field nor displayed the new developer profile. Invalid missing or future onset times are rejected. The universal fear and confiding tests explicitly retain version-112 coverage; new tests cover the varied responses, both kinds of visitor response, never confiding, stolen weapons, midnight timing, shared player/resident triggers and repeated questions.

**Checks:** focused checks passed, as did `go test -short ./...` (simulation 110.338 s). The direct seed-42 smoke run passed with unchanged SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. The full `go test ./...` suite passed (simulation 546.797 s). The phase-0 script passed (simulation 532.569 s), including vet, builds, pack validation and both unchanged smoke hashes. Both full checks ran sequentially with `GOMAXPROCS=2`. No requirement blockers. Familiar greetings, seeded queer-inclusive identities, per-person mood thresholds and the remaining audit gaps still need their own checkpoints.

### Familiar greetings (version 114, 3 December 2026)

`internal/simulation` owns [greetings.go](../../internal/simulation/greetings.go). `greet NAME` introduces two strangers, but uses the ordinary “Hello.” dialogue when they are already familiar, including the clerk and guest who arrived together. A second greeting is conversation, never a second introduction or “I met…” story moment. Recognition stays directional: someone can greet a face they know without teaching that person their own name; a separate deliberate introduction can still do that. Residents and players use the same action and validation. A familiar target gets a greeting option instead of a redundant introduction; explicitly trying to introduce yourself to someone who already knows you is refused.

The terminal routes the town's seeded greeting word (such as `hi NAME`) through that action only when the scene says it is available. In older saves the word still submits the original introduction proposal, preserving saved receipts and replays. The plain `greet NAME` command works in new towns. The action spends one ordinary turn, validates a visible actor within reach, and reuses normal replies, news and social consequences. It does not choose the first menu option or automatically offer sympathy. `talk to NAME` remains the way to open the full conversation menu. No storage schema or saved character field was added.

**Printouts.** All nine current scripts replayed without changes. The six seed-42 transcripts now say hello to familiar people and omit invented meeting moments from their recaps and books. The three seed-15/28 transcripts are unchanged. All five printed mysteries still solve by their existing routes. The magic-only day now selects Twelfth Night instead of A Midsummer Night's Dream because it no longer contains new-meeting moments; its written summary matches that change. Changed greetings, story passages and endings were reviewed. The existing “stranger” book framing on Easy is still a presentation gap, queued with seeded player identity rather than concealed by rewriting a transcript. The historical version-98 printouts remain historical records.

**Save, retry and replay.** A trigger failed the first greeting's SQLite receipt write; the clock, sequence, town, events and receipts stayed unchanged. Retry/restart replay matched uninterrupted play at tick 3, sequence 14, SHA-256 `f68fdc017dc2ad4ee6ddea696c58ffad5f5c26d3b176c3def5cfc2ee097cdc43`. A version-113 save continued with identical player output and replay results in both executables at the same tick and sequence, SHA-256 `e5925d08efdb888a04211699a7aee1a167dd4c9e985a23900fd6c4d58d3e0167`; its greeting alias still used introductions as before.

**Checks:** focused checks and `go test -short ./...` passed (simulation 105.378 s). An initial full pass succeeded; final review added a regression check for the clerk/guest starting companionship, and both full checks were restarted after that correction. The direct seed-42 smoke run passed with unchanged SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. The corrected full `go test ./...` suite passed (simulation 551.522 s). Phase 0 passed (simulation 538.175 s), including vet, builds, pack validation and both unchanged smoke hashes. Both full checks ran sequentially with `GOMAXPROCS=2`. No requirement blockers for the greeting fix.

## Shop identities and perceived actions (versions 115–116, 3 December 2026)

New towns give each shop an individual ID. Shops sharing a kind have distinct numbered doors. The action menu checks the observing actor’s view before naming shops or offering work at a visible prep bench. In the seed-42 workplace scene, the menu now omits the unseen greengrocer’s. All nine scripts replayed and all five mysteries reached their solutions. Different shop IDs affect seeded shop ages and the ordering of visible doors. No player scripts needed edits. Replaying seed 28 also exposed an attempted SQLite position lookup for consumed flour. Consumed items now leave the current item table when the simulation removes their placement. The full test suite and Phase 0 passed. Both seed-42 smoke runs produced `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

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

Legacy commands such as `go into the workplace` and `travel to the workplace` now resolve to the saved starting workplace instance, whatever catalog kind the seed drew. Seeds 1, 3 and 5 each completed an ordinary play script: take street food, greet the guest, enter with the legacy command, save and continue after restart with the food still carried. Seed 42 still uses the workplace and reopened normally. The seed-42 base-game smoke hash remained `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Version 192 extended the sloptown ordinary-play check to seeds 1, 2, 3, 4, 5, 11 and 13 and asserts the latest content version on each new save.

## Starting workplace kinds (version 125, 6 December 2026)

The offline catalog now lists five staffed food workplace kinds. A new town draws one kind from the seed, along with its staff posts, shift jobs, entrance wording and work equipment. Each kind uses the same bench, supply and entrance tasks with job titles that fit the place. Five kinds keep seed 42 on the workplace so the base-game transcript is unchanged. Across 24 village and town seeds the player can still reach the street food stand south of the starting position. A version-124 save continued with its original workplace kind and matching output under both builds. The seed-42 base-game transcript was replayed and still completed the mint errand. The full Go suite and Phase 0 passed, including the 300-seed mystery check. Both smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Scene narration and sighting fragments (version 146, 6 December 2026)

Where you are, how you feel, what you hear nearby, hiding behind something, and the saw or heard prefixes plus sit and fall fragments in a firsthand sighting come from SQLite on a new sized town. Shops still name themselves in code; relays, overheard check-ins and full perceived-action clauses still compose from facts. Practice towns and towns from before version 146 keep the fallback strings. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Relay and overheard templates (version 147, 6 December 2026)

Firsthand relay questions and answers, overheard check-in relays, passed overheard accounts, journal overheard check-ins and confirm-or-report overheard lines use SQLite templates with `{act}`, `{witness}`, `{asked}`, `{answered}` and `{said}` placeholders on a new sized town. Dynamic sighting clauses and other hardcoded player-facing text still compose from facts. Practice towns and towns from before version 147 keep the fallback strings. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Sighting clauses and scene openers (version 148, 6 December 2026)

Confirm-or-share sighting lines, evening movement clauses, generic observed actions, face-change clauses, discreet hand movements, asking whether a witness account is right, and entering a named shop or someone else's home use SQLite templates on a new sized town. Sound phrases, object phrases and check-in or introduction sighting paths still assemble from facts as before. Practice towns and towns from before version 148 keep the fallback strings. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Witness details and scene visibility (version 149, 6 December 2026)

Heard sounds, witnessed object prepositions, the live scene line for each visible thing, keeping a face change as a memory account, and setting the record straight after a false rumor use SQLite templates on a new sized town. Terminal journal and narration shells, goal hopes, recognition blurbs and walking landmarks still compose elsewhere. Practice towns and towns from before version 149 keep the fallback strings. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Scene presence and life goals (version 150, 6 December 2026)

Who someone is to you in the scene, how their face or grief looks, the last-night question and honest answers, and the four base life goals' hope, pull and done wording use SQLite on a new sized town. Content packs may still supply their own goals; terminal journal and narration remain in the client. Practice towns and towns from before version 150 keep the fallback strings. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Sympathy, journal witnesses and narration shells (version 151, 6 December 2026)

How someone offers sympathy, how the journal recounts witnessed actions, and a first slice of live turn narration (social recovery, sitting, witnessed acts and similar) use SQLite on a new sized town when the in-memory coordinator is available. Saved-game play and older towns keep fallback strings; much of movement, discovery and conversation journal prose still lives in the terminal. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Sympathy and confession shells (version 187, 6 December 2026)

Overheard sympathy accounts, culprit confession wording and confession memories use SQLite on a new sized town. `TestSizedTownLoadsLatestContentPhrases` guards the newest phrase slice. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Journal wait reread shells (version 188, 6 December 2026)

Wait-interruption reread lines (fragment overhear, talking-with pairs, nearby voices and confession-through-door) and journal memory replay for personal sensations use SQLite-aligned wording on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Grief sympathy replies (version 189, 6 December 2026)

Answers to sympathy by grief way and by family tie to the dead use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Home enter and exit wording (version 190, 6 December 2026)

House and apartment exits use `spatial-home-exit-street`; enter/exit fallbacks live in `home_style_wording.go` instead of `homeStyles` string fields. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Receipt scene phrases (version 191, 6 December 2026)

Every `receiptDescriptions` kind must have a matching `scene-*` row on a new sized town; `perception_receipt_wording.go` owns the fallback map and `scenePhraseID`. Depth item 3 coordinator audit is substantially complete. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Multi-seed ordinary play (version 192, 6 December 2026)

Depth item 4: seven workplace-free village seeds complete the ordinary-play script with save and reopen; seed 42 workplace legacy commands stay covered separately. Seeds 0–23 still have reachable street food in simulation tests. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Catalog closure checks (December 2026)

Depth items 2–4 for coordinator wording are complete through version 192. `TestPackOnlyPlayStageUsesJSONFallback` documents intentional pack JSON fallbacks. `TestFixtureV1` still reports seed-42 fixture SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

**Push checkpoint:** New terminal timelines with lexicon use the catalog starting room, including bare `workplace -seed 42`; fixture smoke stays on the separate smoke world. `GenerateTown` is legacy-only. Phase 2 replay hash at tick 10: `5f9fcfc140e598b7d573a17eab3c3986f784680a53d75613e41435533dd19c19`. Seed-42 fixture smoke hash unchanged: `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Identity, breathing and overhear leads (version 186, 6 December 2026)

Examination not-breathing wording, the cast-identity opening sentence and confession overhear prefixes use SQLite on a new sized town. Depth item 2 coordinator catalog work is substantially complete for sized towns; remaining fallbacks are documented above. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Cross-threshold landmark phrases (version 185, 6 December 2026)

Sight landmark strings for workplaces, homes and the street use SQLite on a new sized town, aligned with journal discovery decoding and examination suffixes. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Plant journal and landmark joins (version 184, 6 December 2026)

Planter new-leaf and clipped-stem journal lines, holder-plus-landmark sight locations and examination landmark suffixes use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Journal discovery parsing (version 183, 6 December 2026)

First- and last-seen journal decoding, prompt target locations and check-in condition validation use the same catalog sight labels as live observation on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Scene bearings and examination placement (version 182, 6 December 2026)

Relative location bearings, carried-item lines and examination states for containers and loose items use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Visible entity labels and play quotes (version 181, 6 December 2026)

Open and closed doors and containers, actor sitting or crouching labels, telephone examination states and quoted play lines use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Table complaints and correction replies (version 180, 6 December 2026)

Irritated table complaints, hearing-out replies, rumor-correction thanks lines and the default after-closing table question use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Coordinator prompts and plant labels (version 179, 6 December 2026)

Lie-confrontation prompts, witness aside retellings at the table and planter dry, damp, leaf and stem observation labels use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Check-in accounts and confront replies (version 178, 6 December 2026)

Remembered check-in accounts, aside and repeat lines, lie-confrontation replies and mailing addresses use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Play stages and crime places (version 177, 6 December 2026)

Journal and book chapter titles from Shakespeare play stages, quoted stage lines, where a body was found phrasing, sharing a phone number and declining help without a quest use SQLite on a new sized town. Pack-only plays keep optional rows with JSON fallbacks. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Mystery weapon and motive blurbs (version 176, 6 December 2026)

Weapon wound and trace examination text, weapon build lines and solved or escaped motive wording for the shipped murder-mystery pack use SQLite on a new sized town. Custom pack weapons and motives remain optional catalog rows with JSON fallbacks. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Pack lists and accusation line (version 175, 6 December 2026)

Basement hard-luck stories, keepsake use lines, the spoken accusation template, introduction already-knows refusals and approach walk-toward messages use SQLite on a new sized town. Optional pack-only basement reasons and keepsakes still fall back to JSON when no row exists. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Dialogue and activity refusals (version 174, 6 December 2026)

Stale dialogue choices, mystery accusation validation, giving and using items, kneading without a bench, carrying too much, approach and plant-care refusals, waiting until the current time of day and blocked fast-travel routes use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Spatial invalid requests (version 173, 6 December 2026)

Invalid-request and unavailable-action refusal lines from spatial planning (actor checks, argument counts, listen, rest, read, wait, fast travel, greetings, table ask, mail and phone args) use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Spatial action refusals (version 172, 6 December 2026)

Common player-facing refusal lines for unreachable targets, entering the workplace, home and sleep rules, shops, travel, mail and phone use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Sleep and examination findings (version 171, 6 December 2026)

Lying down to sleep and the shells that assemble an examination finding (prefix, not-breathing, close detail, weapon look and workbench tool lines) use SQLite on a new sized town. Wake-up and long-action keep/finish lines were already in the catalog. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Composed dialogue shells (version 170, 6 December 2026)

Live transcripts for ordinary say-and-reply talk, rumors, table questions, quiet asks, drawing someone in, hearing someone out, and failed cut-ins use SQLite templates on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Read, mail, phone and harvest (version 169, 6 December 2026)

Reading carried items, posting and opening letters, missed and answered phone calls, and harvesting a mint sprig use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Travel, home and item transfer (version 168, 6 December 2026)

Taking, putting and dropping items, walking into shops and the street, fast-travel arrival lines, home enter and exit by kind, heading home or to bed, waiting, and shop entry use SQLite on a new sized town. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Live spatial action messages (version 167, 6 December 2026)

Knocking, hiding, emerging, listening, stepping and opening or closing something within reach, plus walk pauses when a destination moves or an approach is interrupted, use SQLite on a new sized town. Journal outcome phrases for the same moments stay first-person. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Expression memories and perceived clauses (version 166, 6 December 2026)

Every personal expression memory tail (`expression-memory-*`) and the `{prefix}{clause}` template for perceived “heard …” and “saw …” sighting fragments use SQLite on a new sized town. Witnessed object phrases were already in the catalog at version 149. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Witness verbs and bread batches (version 165, 6 December 2026)

Chronicle bread-quality words and the action verbs used in generic witnessed-action clauses (`observed-generic`) use SQLite on a new sized town. Specialized fall, rest, evening and expression sighting paths were already templated. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Developer chronicle lines (version 164, 6 December 2026)

Sentences the developer chronicle tells for movement, errands, bread, crime and accusations use SQLite templates on a new sized town. Batch adjectives in bread lines and composed live sighting clauses still draw from code. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Lasting ties in the preview (version 163, 6 December 2026)

Quarrel and marriage sentences in the sized-town preview use SQLite templates with `{one}`, `{other}`, `{couple}` and `{when}` placeholders. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Opening shop ages and mystery narration (version 162, 6 December 2026)

Workplace and shop age sentences in the sized-town preview and shipped murder-mystery narrator moments use SQLite templates on a new town; pack `mystery_narration` JSON remains fallback when no row exists. Lasting ties in the opening still compose from town history. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Town setting opening lines (version 161, 6 December 2026)

World and origin lines that open a sized town use SQLite templates with `{place}` and `{street}` on a new town; pack settings load optional `setting-{id}` rows when present, including hedge-magic replacements. Shop-age blurbs in the opening still compose in code. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Journal JSON authoring only (version 160, 6 December 2026)

The terminal no longer embeds `journal.en.json` at runtime. Recap, remember, journal indexes and the rest use the simulation phrase catalog on new sized towns and the generated fallback maps for older or nil-town paths; voice override tests live in the simulation package. Pack authors can still add optional `goal-*` and `epigraph-*` rows in SQLite as documented in content packs. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Pack goals and epigraphs (version 159, 6 December 2026)

New sized towns load optional goal and epigraph phrase IDs from merged content; shipped murder-mystery and hedge-magic lines are in SQLite, while other pack entries keep JSON text as fallback when no catalog row exists. Recap and remember on new towns already use the phrase catalog; `journal.en.json` remains for nil-town tests and towns before version 156. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Journal outcome verbs and base epigraphs (version 158, 6 December 2026)

Dynamic journal mirrors of common “You {verb} …” outcomes and the fourteen base Shakespeare day-opening lines use SQLite templates on a new sized town. Pack-defined goals and epigraphs still ship in content JSON; `journal.en.json` remains the offline fallback for recap and remember on older towns. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Voiced recap overrides (version 157, 6 December 2026)

Low, bright, blunt and warm recap beat, felt-after and quiet overrides use SQLite on a new sized town, with plain recap lines still from version 156. `journal.en.json` keeps the voice tables as the offline fallback for older towns and nil-town tests. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Plain recap, remember and people pages (version 156, 6 December 2026)

Plain recap beats, feelings, quiet stretches, day frames and empty-story lines, remembered-meeting lines, journal people export copy and live walk-arrival narration use SQLite on a new sized town. Voiced recap overrides still ship in `journal.en.json`. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Journal indexes, leads and sensations (version 155, 6 December 2026)

Journal book headings, first- and last-sighting indexes, open leads, heard accounts, walk-arrival lines, sighting templates and remembered sensations use SQLite on a new sized town. English recap and remember wording still ships in `journal.en.json`. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Journal outcomes and saved-game phrases (version 154, 6 December 2026)

Fixed mirrors of common action outcomes in the journal book use SQLite on a new sized town. Playing from a save file reads the committed town so journal export and live narration can use the phrases saved with that town. Dynamic “You {verb} …” outcomes still compose in code. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Journal prose and container reveals (version 153, 6 December 2026)

Journal conversation templates, chapter titles, quiet waits, the empty-journal line and opening a container in the live narrator use SQLite on a new sized town when phrases are loaded. Saved-game play without an in-memory town keeps fallback strings. English recap and discovery JSON, pack-defined goals and epigraphs still live outside the catalog. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Discovery and movement narration (version 152, 6 December 2026)

Entering a place, noticing people and things, relative movement, picking something up you saw earlier, stepping one square and losing sight of someone use SQLite templates in the live narrator on a new sized town when the in-memory coordinator is available. Journal conversation lines, chapter titles, opening a container and saved-game narration still use fallback strings. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Mind, memory and sighting wording (version 145, 6 December 2026)

Answers to what's on your mind and how the bread is today, the stock lines when someone retells a kept memory, confirming an introduction sighting, and the walk line when you come within reach of someone all come from SQLite on a new sized town. Goal hopes and composed sighting accounts built from notebook facts stay assembled in code as before. Practice towns and towns from before version 145 keep the fallback strings. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Confirm, notice and contact answers (version 144, 6 December 2026)

Confirming what someone heard, noticing an object from where they stand, exchanging phone numbers or addresses, asking about workroom supplies, and the breather lines on a held check-in come from SQLite on a new sized town. Composed confirmations still append the same overheard account text as before. Practice towns and towns from before version 144 keep the fallback strings. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Empty-topic replies and rumor retellings (version 143, 6 December 2026)

When someone has nothing to tell about hearsay, news, sounds, table talk or introductions, those blank answers come from SQLite on a new sized town. So do passing a rumor on, retelling one at the table, asking a named witness about it, and the claim inside a passed-on story. Practice towns and towns from before version 143 keep the same fallback strings. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Common dialogue replies (version 142, 6 December 2026)

Privacy refusals, report thanks, apology acceptance, quiet talk, greetings, all-right answers, witness denials, every check-in condition reply, and the made-up-rumor line plus its “Oh? Did they?” answer come from SQLite on a new sized town. Older towns and practice worlds keep the same fallback strings. Phrase lookup respects each town's content version so replay tests can step back through earlier wording. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Talk menu from the catalog (version 141, 6 December 2026)

The usual lines on the talk menu come from SQLite on a new sized town: hello, a check-in, what's on your mind, an apology, the bread question, asking for news, and the console, draw-out and keep-it-short lines opened by nature. Matching replies to console and keep-it-short are catalogued too. Practice towns and towns from before version 141 keep the old fixed wording. Seed 42's printed transcripts stay historical and were not replayed. Short tests for simulation, storage and sloptown passed; fixture smoke and seed-42 replay were not rerun.

## Seeded player starting stats (version 140, 6 December 2026)

On a sized town the player's strength, intellect, charm, coordination, perception and emotional endurance are drawn from the seed, by the same rules as other residents, instead of coming only from the difficulty. Role nudges from version 139 still apply afterward. Practice towns and every town from before version 140 keep difficulty-based player stats. Seed 42's printed transcripts stay historical and were not replayed.

## Role-linked starting abilities (version 139, 6 December 2026)

A new sized town draws the player's personality from the seed, the same way residents get theirs, instead of fixing every trait at the middle. The catalog role also nudges two starting abilities: a newcomer leans curious and perceptive, a traveler outgoing and emotionally hardy, a visitor charming and warm, a drifter coordinated and focused. Difficulty still sets the stat baseline; the role moves one or two steps from there. Practice towns and every town from before version 139 keep the old fixed middle. Seed 42's printed transcripts stay historical and were not replayed.

## Personal spirit lines (version 138, 6 December 2026)

Where low spirits and good spirits begin is saved for each person. A nervous person reaches low spirits at a milder mood, and a calm person not until it is stronger. A warm person reaches good spirits sooner, and a prickly person later. A seeded lean can move either line by one step, and the line stays from 1 to 3. Before version 138 both begin at 2 for everyone. Readiness to speak, a low mood making a feeling last longer, a check-in, grief on the face, the voice of a recap, and “I've been feeling low” all use that person's lines. The developer profile says “Spirits: low from -2, good from +1.” Seed 42's printed transcripts stay historical and were not replayed.

`go test -count=1 -short ./internal/simulation/ ./internal/storage/ ./cmd/sloptown/` passed for versions 137 and 138. The fixture smoke hash was not rechecked; these slices do not change the fixture world.

`go test -count=1 -short ./internal/simulation/ ./internal/storage/ ./cmd/sloptown/` passed for versions 137–140. The fixture smoke hash was not rechecked; these slices do not change the fixture world.

## Identity in a sentence about someone (version 137, 6 December 2026)

**Changed by the owner on 20 December 2026:** play no longer says how a partner identifies, at a glance, in the preview or in speech. Only the Creep Sheet and the developer tools do. See “What a glance tells” in [release and tools](release-and-tools.md).

A sentence that is already about a partner uses the identity saved for them. “Married to Hazel, a trans woman”, “walking out with Luis, a man”, and “I keep thinking of the day I married Hazel, a woman” follow that save. The same words are what a familiar face is known as, what the preview says of a marriage, and what the developer ties list. Anyone without a saved identity, and every town from before version 137, keeps the name alone. The sentence does not announce anyone who is not already being named.

## Identities and attraction (version 136, 6 December 2026)

A grown person in a new sized town saves an identity and an attraction of their own. The catalog is women, men, nonbinary people, trans women and trans men, and a separate draw for who they are drawn to: women, men, nonbinary people, people of any gender, or no one. Neither draw uses the person's name, personality or pronouns, so they/them is not treated as an identity and a trans woman is not forced to she/her. The player's opening line says their own identity (“You are a trans woman.”). The developer profile lists identity and attraction. The public preview does not announce anyone else's. Children are not given an adult identity or an attraction. A town from before version 136 keeps neither. Conversation and family descriptions still do not mention someone else's identity. Seed 42's printed transcripts stay historical and were not replayed.

`go test -count=1 -short ./internal/simulation/ ./internal/storage/ ./cmd/sloptown/` passed. The fixture smoke hash was not rechecked; this slice does not change the fixture world.

## Pronouns in check-ins, introductions and narration (version 135, 6 December 2026)

A check-in, an introduction and a day's recap use the pronouns saved for that person. “She said she felt fine”, “I told her”, “how he was holding up”, “introduced herself” and “let me into her home” follow the save. she and he take the matching verb: “wasn't breathing”, “was holding up”. they stays with “weren't” and “were”. Anyone without saved pronouns, and every town from before version 135, keeps they, them and their in these sentences. Rumors stay on the version 134 rule. A generic they is still not an identity. The easy-mode line about already knowing someone (“I've known them”) still says they. Seed 42's printed transcripts stay historical and were not replayed. Identities beyond pronouns, and personal mood thresholds, remain the following items.

`go test -count=1 -short ./internal/simulation/ ./internal/storage/ ./cmd/sloptown/` passed. The fixture smoke hash was not rechecked; this slice does not change the fixture world.

## Pronouns in rumors and reported sightings (version 134, 6 December 2026)

A sentence about a particular person uses the pronouns saved for them. “The worker told me she saw you sit down” and “Oh? Did she?” follow the worker’s saved set. The same applies to a reported sighting (“told me he saw…”) and to “She said she felt fine.” Anyone without saved pronouns, and every town from before version 134, still says they, them and their. Names and personality still do not choose the pronouns. A practice town still has no saved pronouns, so its speech stays they. A sized town already saved them, and new sized towns are version 134, so those lines follow the save. Seed 42’s printed transcripts stay historical and were not replayed. Narration and the rest of dialogue still use generic they until the next slice. Cast identities beyond pronouns, and personal mood thresholds, remain the following items.

`go test -count=1 -short ./internal/simulation/ ./internal/storage/ ./cmd/sloptown/` passed. The fixture smoke hash was not rechecked; this slice does not change the fixture world.

## Hosts, coworkers and errand contacts (version 124, 6 December 2026)

In new towns, the seed chooses a basement host from the adults who live in a generated household. The player knows the host and enters and leaves the basement at that household’s address. On super hard, seeds 1, 4 and 42 placed the player with Dev Zielinski, Ottilie Kowalski and Wei Vasquez respectively. Each player walked home, reopened the save inside and came out at the host’s street entrance.

Workers on the same shift can check in when they know each other and meet at a station. A test town with two cooks reopened with both workers and their distinct IDs. The cooks could talk together at work and missed each other on different floors. The first keepsake request now draws from living residents across town. The giver must have room for the keepsake alongside any item they are already committed to carrying. This mattered in mystery seed 129, where assigning both objects to one person exceeded their strength. In the seed-42 base printout the clerk asked for mint, received the sprig at the table and gave the player the mirror. A second replay matched all 931 lines. A version-123 save continued with its original basement, with matching output and saved state under both builds. In 24 village and town starts, the player reached food, took it and kept it through restart. The full Go suite and Phase 0 passed, including the 300-seed mystery check. Both smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Bundled lexicon bootstrap (7 December 2026)

Default town generation applies the offline workplace catalog when `cmd/sloptown` or storage opens a save, through a blank import of `internal/bootstrap` that wires `simulation.ApplyBundledLexicon`. Simulation tests use the same callback from `lexicon_setup_test.go` so `go test ./internal/simulation` stays cycle-free. Tests that still pin the v1 crate and spoon IDs opt into `TownSetup.LegacyRoom`. The mirror quest and done-errand checks follow catalog utensil names (`starting-utensil`). `go test -short ./...` passed. The routine smoke script matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Street jobs from catalog places shipped in version 193.

## Street jobs from catalog places (version 193, 7 December 2026)

A new sized town copies its street businesses from `street_business` in the offline catalog. Each row names a WordNet place, the job of whoever works there, and its hours. Careers such as “bookseller at the bookshop” are assigned only for shops the seed actually generated. Content packs can still replace the list. Seed 42's printed transcripts stay historical and were not replayed. `GenerateTown` remains for explicit legacy layout tests.

`go test -short ./...` passed. The routine smoke script matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: village ordinary play (version note only). Seed 42 base-game printout was not replayed.

## Catalog staff instead of worker names (7 December 2026)

Notebook towns require the workplace catalog; they no longer fall back to the v1 workplace layout. Mailboxes and phone extensions follow saved staff order, so a cook in the first post still has Box 2 and 201. Workroom rounds follow the catalog baking skill, and discreet-take notice treats any workplace staff the way it treated the worker. Seed 42's printed transcripts stay historical and were not replayed. `GenerateTown` remains for `LegacyRoom`, older-save generators, and tests that pin crate/spoon IDs.

`go test -short ./...` passed. The routine smoke script matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: village ordinary play (remaining-work note). Seed 42 base-game printout was not replayed.

## Practice rooms and historical replay (7 December 2026)

Fresh practice and generated rooms retain the supply furniture and utensil descriptions from the offline catalog. The starting utensil clatters when dropped. Storage walkthroughs read the door, holder and utensil names from the committed town before issuing player commands. The historical Phase 4, Phase 5, introduction and missed-check-in walks start with their original room and retain their pinned replay hashes.

The seed-42 [base-game printout](../printouts/town-42-base-game.md) was replayed and read. The script still reaches the cupboard and trades the mint sprig for the clerk’s pocket mirror. Three names in the historical script no longer reach the intended speakers. The current book ends with *As You Like It*. All 820 output lines matched a build of commit `e693af0`. The printed 931-line account records the earlier cast and ending.

The full offline Go suite passed with the repository’s 45-minute timeout, including the seven workplace-free village starts and the 300-seed mystery check. The short suite, Go vet and smoke pack validation also passed. Both seed-42 SQLite smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.


## Catalog staffing in unsized practice games (7 December 2026)

New practice, generated, workroom and second-table saves record the selected workplace’s posts and jobs. The simulation assigns each worker a person ID. On the minute clock a worker follows the saved shift hours. The 24-turn practice day keeps its continuous work routine. On seed 1 each mode opened a confectionery with a chef and a clerk, reopened in SQLite and replayed a wait from tick zero. A separate shift test restored two chefs with distinct IDs and the same 08:00–09:00 job. Each started with baking experience and observed both shift boundaries. The workplace clerk and the clerk at the second table retained separate identities.

Existing practice saves still use their original workers. A seed-1 save from the preceding build continued on both executables with identical terminal output and replayed to tick 2, sequence 8, SHA-256 `0601f31e62cb8f129fecb94f64b061c5ed7424901861cba0a9cf51d58c156c5b`. Historical tests with fixed worker IDs or break times can reconstruct that roster. The seed-42 base-game printout was replayed and reviewed. All 820 lines matched the preceding build.

The full offline Phase 0 check passed, including Go vet, all packages, the 300-seed solvability check, binary builds and smoke pack validation. Both seed-42 SQLite smoke runs reproduced SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

## Check-in states agree with the speaker (version 194, 7 December 2026)

The routine seed-42 replay printed “She said she were having a hard time.” From version 194, a check-in remembered as shaken is worded for whoever says it: “she was”, “he was” and “I was”, but “they were” and “you were”. The catalog adds `check-in-state-shaken-singular`. Older towns keep their original wording, so their replays are unchanged. `TestShakenCheckInAgreesWithSpeaker` covers each subject and an older town.

The seed-42 cast changed in earlier versions. Kenji Kowalski, Ruth Ali and Alma Delacroix no longer exist, so three greetings in the [base-game script](../printouts/scripts/town-42-base-game.txt) reached nobody. The script now speaks to Lina Rossi at noon, Luis Moreau in the greengrocer's and Imani Kowalski in the evening. The [base-game printout](../printouts/town-42-base-game.md) was replayed, read and reprinted (960 lines). The mint errand still completes, and the book is told after *As You Like It*. The mystery, magic and stacked seed-42 printouts still show the earlier cast and were not replayed.

Still open from that reading: the book's framing (fixed in version 195, below). Walking narration repeated “Caspian Osei takes a step” on each leg of a walk; fixed below.

The full offline Go suite passed with the 45-minute timeout (simulation 1031 s). The Phase 0 check passed, including Go vet, all packages, binary builds and smoke pack validation. Both seed-42 SQLite smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game (replayed, read and reprinted).

## The book frames a resident as a neighbour (version 195, 7 December 2026)

This completes the framing part of item 1 of the proposed ten. The opening says “You've lived here a while, and know most faces” when the player starts known in town (on easy), and “You've just arrived in town” otherwise. The book now follows the same rule (`startsAsResident`, in the simulation). A resident's book is “A neighbour's days in …” and the first chapter of *Twelfth Night* and *As You Like It* is “A familiar town”. A newcomer keeps “A stranger's days” and “A stranger in town”. The wording comes from catalog rows `book-lead-*` and `play-stage-*-0-title-resident`, so a pack can replace it. The terminal only prints the book's `Lead`. Older towns keep the stranger wording. `TestBookFramesAResidentAsANeighbour` covers easy, hard and an older town.

The seed-42 base-game printout was replayed. Only its book's subtitle and first chapter title changed, and the printout was updated. A hard seed-42 start still opens “You've just arrived in town” and its book reads “A stranger's days”.

## Walks without “takes a step” (7 December 2026)

The terminal narrator (`cmd/sloptown/narration.go`) said “takes a step” whenever someone moved but stayed the same distance from the player. When the player walks and someone keeps pace beside them, that happened on every leg. In the seed-42 base game, Caspian Osei came up to the player and walked along, and the line appeared five times on two walks. Keeping pace with a walking observer is now not told. Someone who shifts beside a player who is standing still still “takes a step”, and drawing closer or moving away is told as before. This changes only terminal wording, not the simulation or saves, so there is no new content version.

The seed-42 base-game printout was replayed. Only those five lines changed, and the printout was updated. This also covers the walking note in the later play notes above. The repeated crate contents and unrelated household door on a walk to the clerk remain open.

Checks for versions 195 and the walk change, run together: the full offline Go suite passed (simulation 1044 s). The Phase 0 check passed (simulation 1013 s), including Go vet, binary builds and smoke pack validation. Both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game (replayed and updated).

## Embarrassment and irritation differ by person (version 196, 7 December 2026)

This is item 4 of the proposed ten and the last row of the feelings audit. Before, anyone ignored at the table was embarrassed one step, and anyone lied to (unless easygoing) was irritated one step. It was the same for everyone. Now nerves, warmth and a seeded lean drawn once per person decide three things (`unsettling_ways.go`). The same rules apply to the player and residents:

- **Whether it lands.** A calm person shrugs off about half of what would embarrass them. A warm person lets about half of their irritation go. A lie found out still never irritates an easygoing person.
- **How strongly.** Half of the nervous flush two steps at once, as do a quarter of people in the middle, but never the calm. Half of the prickly bristle two steps at once, as do a quarter of people in the middle, but never the warm. Two steps show on the face as “red in the face and looking down”.
- **How long.** Each person's steps last 80 to 120 per cent of what their nerves and mood give. Validation allows the longest lean.

The triggers covered are being ignored at the table or on a cut-in, a lie found out, being talked over, and being worn down by complaints. A warm listener who lets complaints go is not marked as worn down. A recalled memory still brings back one step, as before; that is item 5. Older towns keep one step for everyone with unchanged lengths.

`TestUnsettlingFeelingsDifferByPerson` checks the calm shrug, the nervous and prickly double steps, the warm letting go, the spread of leans and an older town. `TestALieFoundOutIrritates` now pins the asker's warmth to the middle, since seed 1's player is warm. The seed-42 base-game printout replayed with all 956 lines identical.

The full offline Go suite passed (simulation 1138 s). The Phase 0 check passed (simulation 1013 s), including Go vet, binary builds and smoke pack validation. Both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game (replayed, unchanged).

## Recalled feelings by person and memory (version 197, 7 December 2026)

This is item 5 of the proposed ten and the “memory's feeling recalled” row of the feelings audit. Before, asking someone what was on their mind brought back one step of their strongest kept memory's feeling, for everyone. Now how much comes back depends on the person and the memory (`recalled_feelings.go`), for the player and residents alike:

- **The memory.** A strong one (strength 4 or more) brings back a step more. One that has settled, after being kept a week, brings back a step less.
- **The person.** Grief and embarrassment come back harder for the nervous and softer for the calm. Pleasure comes back more for the warm and less for the prickly. Irritation from a lie or a quarrel comes back more for the prickly and less for the warm.
- **A seeded lean** for that person and that memory, so two people of the same nature still differ.

It brings back none to two steps. At none, the person tells the memory without being stirred by it. The words of the telling are unchanged. Older towns bring back one step for everyone.

`TestRecalledFeelingsDifferByPersonAndMemory` checks nervous against calm grief, prickly against warm irritation, strong against faint and settled memories, the spread of outcomes and an older town. `TestTalkingBringsItBack` and `TestThePastShapesPeople` now expect the steps `recallSteps` gives rather than one. The seed-42 base-game printout replayed with all 956 lines identical; nobody in it is asked what is on their mind.

The full offline Go suite passed (simulation 1061 s). The Phase 0 check passed (simulation 1052 s), including Go vet, binary builds and smoke pack validation. Both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game (replayed, unchanged).

## Furniture at home (version 198, 7 December 2026)

This is item 6 of the proposed ten, for the player's home. The home was bare apart from the bed and its storage. Now the offline catalog furnishes it with ordinary things that fit the kind of home (`home_furnishings.go`, rows `*home-*` in [room_contents.sql](../../internal/storage/lexicon/room_contents.sql)):

- **A house** has a seat (armchair, sofa or settee) and a picture (picture, painting or photograph) in the living room, and a dresser or lamp in the bedroom.
- **An apartment** has a seat. **A basement** has a worn seat (stool, chair or footstool). **A van** has no room to spare.

The seed picks the words, and the town saves them. Furniture is plain to see on entering, like people, doors and the bed. Its small detail, such as a picture “hung a little crooked” or “a ring on the top where a cup once stood”, shows only on `examine` within reach. Furniture doesn't block walking, and kneading still needs the workplace bench. Older towns have no furniture at home. Townsfolk homes and noticing over time (item 7) come later.

Two fixes came from playing it:
- Examining something with nothing to say of its state left a space before the full stop (“You find the armchair .”). That also affected shop counters examined from afar.
- Close details are fragments that follow a comma, like the prep bench's. The shop counter's detail was a full sentence (“You find the counter, The top is …”). New towns now get “its top scuffed from daily use”.

The picture sits where the bedroom can't see it. Otherwise walking to bed added “The picture is in your living room.”

`TestHomesAreFurnishedFromTheCatalog` checks every kind of home over six seeds: the pieces, their words varying by seed, fragment details, validation, save and restore, the far and near examine, and an older town.

The seed-42 base-game printout was replayed and updated. Only the house scene changed: the armchair and picture are listed in the living room, and the lamp by the bed.

The full offline Go suite passed (simulation 1088 s). The Phase 0 check passed (simulation 1108 s), including Go vet, binary builds and smoke pack validation. Both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game (replayed and updated).

## A closer look takes time (version 199, 7 December 2026)

This covers the closer-look part of item 7 (searching over time). A catalog furnishing can now hide a smaller detail behind its close one, such as “a hairpin lost down the side of the cushion”, “a date pencilled faintly in one corner”, “a folded note tucked underneath” or “initials scratched into the underside” (`closer_look.go`, column `subtle_pattern` in [room_contents.sql](../../internal/storage/lexicon/room_contents.sql)).

- **By perception, never certain.** Each time someone examines the piece within reach and in good light, a seeded roll gives a chance of their noticing (twice their perception) out of 24. A perception of 10 still misses one look in six, and a dull eye still finds it sometimes. Looking again tries again, and examining is perception practice, so the chance grows with looking.
- **Kept once found.** The observer keeps what they found (`Noticed`), the save keeps it, and every later look shows “Looking closer, you notice …”. Someone else still has to find it for themselves.
- **The same rule for everyone.** Anyone who examines things follows it. Residents don't yet search on their own.

On seed 42 the easy player missed the armchair's hairpin on four looks and found the picture's pencilled date on the third. After reopening the save, the first look showed the date again. Shop counters and the prep bench have no smaller detail yet. Older towns have none.

Still open for item 7: `look around` finding things over time, smaller objects on their own, and clues hidden by the same rule.

`TestLookingCloserFindsSmallerDetails` checks that finding follows perception and is never certain over 400 looks, that a found detail is kept and restored, that nothing shows from across the room, that a bad `Noticed` is invalid, and an older town. `TestHomesAreFurnishedFromTheCatalog` now builds a real easy village through a shared `villageAt` helper.

## Listening closely (version 200, 7 December 2026)

This is item 8 of the proposed ten. Listening already caught footsteps, creaks, knocks and talk within earshot. Now a catalog furnishing can also make a quiet sound that only a careful listener catches (`quiet_sounds.go`, column `quiet_pattern` in [room_contents.sql](../../internal/storage/lexicon/room_contents.sql)): “flour sifting down between the boards” at the workplace bench, “the counter creaking under its load” in a shop, “a spring settling in the armchair” or “a faint tick from the lamp” at home.

- **Close, and where sound can travel.** It reaches two squares at most, and a closed door stops it, as for louder sounds.
- **By perception, never certain.** Each `listen` gives a seeded roll of the listener's noticing (twice their perception) out of 24 for each quiet sound in reach. Listening is perception practice, so a careful listener catches more with time.
- **Passing.** Quiet sounds aren't kept or retold; the next listen tries again.
- **The same rule for everyone,** with nothing shown as a number. Residents don't yet stop to listen on their own.

On seed 42 the easy player, whose ears are poor, caught the flour at the bench on the second of four listens and missed the armchair five times. Older towns have no quiet sounds.

`TestListeningCatchesQuietSounds` checks that catching follows perception and is never certain over 400 listens, that nothing carries across the house, the workplace bench's sound, save and restore, and an older town.

## Owner decisions on everyday things to do (7 December 2026)

The owner settled the open questions for item 9:
- **Order:** more requests from real needs first, then the player working, then local reputation.
- **Work's reward:** thanks and skill only, with no money yet. The worker is pleased and warms to the player, and the work practises the stats it uses. Money can come later.
- **Reputation:** witnessed and retold. Each person forms a view from what they saw or were told, passed on by the existing report and rumor rules. It can differ by household and be wrong, and there is no town-wide score.

## Requests from real needs (version 201, 7 December 2026)

The first step of item 9. Each morning a few people already asked for something, drawn at random from the town's wants. Now the requests come from people's situations (`needful_requests.go`):

- **Who asks first.** Someone tied to their work (a job they need, at weight 5 or more) or keeping to home (time to themselves or with family at weight 10) asks before anyone else, since they can't easily fetch things themselves. The seeded shuffle still orders each group, and the day's count is drawn as before.
- **Lunch from the stand.** Someone at work asks for the street stand's food when the town has one, a lunch they can't go out for. Other requests draw from the usual wants, still never two people asking for the same thing. The first keepsake request is unchanged.
- **They say why.** “If you could bring me a carrot, I'd be ever so grateful. I can't get away from work.” or “… I'd rather not go out today.” The wording is in the catalog. A request remembers its reason (`Reason`), and the save keeps it.

Bringing it works as before: the giver is pleased and warms to whoever brought it. Older towns ask as before. The seed-42 base-game printout is unchanged, because its only request is the clerk's keepsake.

`TestRequestsComeFromNeeds` runs six mornings in eight villages. It checks that each reason matches the giver's needs, that those with a reason ask first, that work and home reasons and lunches all occur, that the reason and the food are said, save and restore, and an older town.

Versions 199 to 201 were checked together. The full offline Go suite passed (simulation 1112 s). The Phase 0 check passed (simulation 1091 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed and unchanged by 199 to 201.

## Lending a hand at work (version 202, 7 December 2026)

The second step of item 9: the player can work, paid in thanks and skill as the owner decided (`lend_a_hand.go`).

- **Asking.** Talking with a workplace worker whose shift is on offers “Could I lend a hand with the work?” as the last line. It goes past the usual menu limit, so it never renumbers or crowds out the other lines.
- **The answer.** Most workers say “You could knead the dough at the prep bench for me.” A prickly worker sometimes keeps it in hand (“Thanks, but I've got it in hand.”), by a seeded roll each day. Asking again after helping that day gets “You've done plenty today. Thank you.”
- **Doing it.** The work shows in `tasks`. Kneading at the bench that day, with the worker in sight, finishes it: “The worker nods. “That's a real help, thank you.”” The worker is pleased and warms to the helper. The kneading is the practice, as before: strength, and the knead learned. There's no money.
- **Same rules for everyone.** Residents can ask too, under the same rules, though they don't yet choose to on their own. The state is on the helper (`HelpingFor`, `HelpingDay`, `HelpedDay`) and is checked on restore.

In the seed-42 base game, talking with the porter on the first morning now ends with the offer as line 12. Nothing else in the printout changed. A play test of “walk to the worker”, then asking, then “knead the dough” got the thanks, a smile and the task under what you've done. Older towns don't offer it.

`TestLendingAHandAtWork` covers:
- who may ask whom;
- the offer, the task, the thanks, the pleasure, the warmth and the task done;
- once a day;
- save and restore;
- a prickly worker's seeded refusals;
- an older town.

## Good turns seen and retold (version 203, 7 December 2026)

The third step of item 9: reputation that is witnessed and retold, as the owner decided (`reputation.go`). There is no town-wide score. Each person thinks of someone from what they saw or were told.

- **Seen.** Someone who sees a good turn thinks a little better of the helper. A good turn is bringing someone what they asked for, or lending a hand at their work. The witness must see both people, and it's kept as a sighting (`SightKindness`): “I saw Oskar Novak help the worker.” The person helped warms to their helper already (quests and `lend_a_hand.go`), so they don't count it twice.
- **Retold.** The sighting is news like any other, so it travels by the existing report rules. Asked what they've seen, the porter can say “I saw Oskar Novak help the worker.” Whoever hears it thinks a little better of the helper, unless they distrust the teller. News still isn't telling someone what they did themselves.
- **Differing views.** Who thinks well of someone depends on who was there and who talked to whom. Wrong views can only come from tellings that are already wrong. Mistaken good turns (helping that looks like something else) remain future work.
- **Names.** A good turn names the player by their own name (“Oskar Novak”). Version 207 names the player this way in every report.
- **The same for everyone.** Residents' good turns would be seen the same way, though residents don't yet choose to help on their own. Nothing is shown as a number.

Older towns record no good turns. The seed-42 base-game printout is unchanged, since nobody does a good turn where a third person sees it.

`TestGoodTurnsAreSeenAndRetold` covers:
- the porter seeing the player knead for the worker and warming to them;
- the worker recording no sighting of their own;
- the guest, who was out on the street, hearing it from the porter and warming;
- save and restore;
- a distrusted teller changing nothing;
- an older town.

Versions 202 and 203 were checked together. The full offline Go suite passed (simulation 1095 s). The Phase 0 check passed (simulation 1182 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed and updated for 202. 203 left it unchanged.

## Looking around a room (version 204, 7 December 2026)

This finishes item 7. Version 199 let a closer look at one furnishing find its smaller detail. Now `search` looks around the room you're in for a moment (`look_around.go`):

- **What it can find.** Every catalog furnishing in sight, in the same room and in good light, may give up a smaller detail not yet found, such as “By the picture, you notice a date pencilled faintly in one corner.”
- **The odds.** Each is a seeded roll of the searcher's noticing (twice their perception) out of 32. That's a little less than looking closer at one thing (out of 24), but it covers the whole room. It's never certain, and finding nothing says “Nothing new catches your eye.”
- **What's kept.** Found details are kept with those from closer looks and saved, and they aren't found twice. Searching is perception practice, like looking closer and listening.
- **One turn,** like listening. It's offered in the actions list, with an easy-mode note. The same rule holds for everyone, though residents don't yet search on their own.

On seed 42 at home, six searches found the picture's pencilled date on the first and the armchair's hairpin on the fifth. The base-game printout changed only to list “search” among the actions, three times. Older towns can't search.

`TestSearchingARoomFindsSmallerDetails` checks that finding follows perception over 300 searches and is never certain. It also checks that found details are said and never found twice, that search is offered and accepted through the coordinator, save and restore, and an older town.

## Furniture in the townsfolk's homes (version 205, 7 December 2026)

Version 198 furnished the player's home. Now every townsperson's home is furnished too (`addTownsfolkFurnishings` in `home_furnishings.go`), each seeded for its own household:

- **A flat** gets somewhere to sit and a picture on the wall, from the catalog's `*home-resident` rows: an armchair, sofa or settee, and a picture, painting or photograph.
- **A family's house** is furnished like the player's house would be: a seat and picture in the living room, and a lamp or dresser by the bed.
- **The same rules as the player's home.** Furniture is plain to see. The close detail shows on examining, the smaller detail on a closer look or a search, and the seat's quiet sound to a careful listener. The pieces don't block walking, sit on free squares away from the entry, and are checked on restore.

The player's own home draws exactly as before, so seed 42's house is unchanged. The base-game printout is unchanged too, since the player never goes inside a neighbour's home. Every flat shares the catalog's detail sentences for now; only the names vary by household. Varied details are catalog work for later. Older towns stay bare.

`TestTownsfolkHomesAreFurnished` covers:
- every home in four villages, flats and houses, furnished with a detail, a smaller detail and a quiet sound;
- nothing on a wall or the entry;
- seat names that differ between homes;
- save and restore;
- an older town refusing the furniture.

## Up to the task (version 206, 7 December 2026)

The owner asked that lending a hand depend on the stats the task uses: enough and you can help, too little and you can't. From this version the worker checks the helper against the task's stats in the catalog (`handTaskStats` and `shortFor` in `lend_a_hand.go`):

- **The task decides.** Kneading is the catalog's bake task, which uses strength and coordination (this game's dexterity). A helper needs at least 4 of 10 in each. A later task, such as carrying for a porter, would ask for its own stats from `task_practice`.
- **Turned down kindly, in words.** “It's heavy work, the kneading. Maybe another time.” for too little strength, or “It takes a knack, shaping the dough. Maybe another time.” for too little coordination. Nothing is shown as a number, and nothing is taken on.
- **A way in.** Anyone can still knead at the bench alone, which practises strength, so someone turned away can build up and ask again.
- **The same bar for everyone.** Residents asking for work would be checked the same way.

About 18 in 40 seeded players start able to help, on any difficulty. Seed 42's player (strength 2, coordination 6) is turned away with the heavy-work line. The base-game printout is unchanged, since it never asks.

`TestLendingAHandNeedsTheStatsForTheTask` covers:
- the bake task's two stats;
- refusal for low strength and for low coordination;
- acceptance at the bar;
- a resident held to the same bar;
- a version-202 town that asks for no stats.

The earlier lend-a-hand and reputation tests give their helpers enough of both.

Versions 204 to 206 were checked together. The full offline Go suite passed (simulation 1142 s). The Phase 0 check passed (simulation 1175 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed and updated for 204 (“search” in the actions list). 205 and 206 left it unchanged.

## Names in reports (version 207, 7 December 2026)

When people told of someone they'd seen, they named them in two wrong ways. They called the player “the player”, and they put “the” before townsfolk in some places: “The Lina Rossi introduced herself to me.”, and in the journal “I saw the Lina Rossi sit down.” Now they name people as they would anyone (`report_names.go`). Townsfolk go by name and the player by their own name: “I saw Oskar Novak take the spatula.”, “Lina Rossi introduced herself to me.” Workers still go by what they do, as in “the porter”.

This covers reported sightings and their confirmations, the introductions people mention, and sightings in the journal. The rumor wording follows too, since it shares `theName`. New phrases are in the catalog. Older towns keep their wording. Neither problem had shown in the printouts, and the seed-42 base game is unchanged.

`TestReportsNamePeopleProperly` covers:
- the player sitting and taking something;
- a townsperson's introduction, told and confirmed;
- a townsperson in the journal, sitting and introducing themselves;
- a worker still named by their job;
- an older town's wording.

The full offline Go suite passed (simulation 1229 s). The Phase 0 check passed (simulation 1243 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed and unchanged.

## Kneading trains coordination too (version 208, 7 December 2026)

Lending a hand asks for both strength and coordination (version 206), but kneading trained only strength. A clumsy helper could build coordination only by harvesting or taking something discreetly. The owner asked that kneading train coordination too, since shaping the dough takes a deft hand. From this version each knead practises both, by the usual once-an-hour rule, for anyone who kneads. The owner also asked whether the game needs a dexterity stat. Coordination already is one, so no new stat was added.

The base-game printout is unchanged.

`TestKneadingTrainsCoordination` checks that one knead practises both stats and that an older town's kneading practises only strength.

## Remembered favours, told specifically (version 209, 7 December 2026)

This is from the later play notes. Everyone who kept a favour said the same thing: “I keep thinking of the day … brought me what I'd asked for.” Now a kept memory of being brought something keeps what it was and, for a request that came with a reason (version 201), why they couldn't fetch it themselves (`favour_memories.go`; `Item` and `Why` on `KeptMemory`). Told back, it's that favour: “I keep thinking of the day Oskar Novak brought me the carrot I'd asked for, when I couldn't get away from work.” A keepsake trade names its item without a reason. The wording is in the catalog.

Memories kept before this version, and the made-up past (history), are told as before. Following the thread, so a listener can ask about the item, the giver or the reason, is still to come. That belongs with the planned follow-up choices for replies. The base-game printout is unchanged.

`TestFavoursAreRememberedSpecifically` covers:
- the kept item and reason, and the told sentence with and without a reason;
- save and restore;
- stray details refused;
- an older town keeping and telling it as before.

## At the table (version 210, 7 December 2026)

This is from the later play notes. People sitting at the second table looked like anyone sitting: “the clerk (sitting), the guest (sitting)”. Nothing said there was a group to talk to, and “talk to the table” appeared only in the actions list once you were in reach. Now someone sitting at that table shows as sitting at the table (`table_seats.go`). In the tidy layout that's “the clerk (at the table), the guest (at the table)”. In the plain layout it's “You see the clerk sitting at the table to the southwest.” Someone sitting alone elsewhere is still just sitting. Within reach, “talk to the table” is offered as before.

The seed-42 base-game printout changed in seven scene lines, from “(sitting)” to “(at the table)”. Older towns keep “sitting”.

Two tests cover it:
- `TestPeopleAtTheTableShowIt`: the clerk and guest at the table; someone sitting elsewhere, or standing, isn't; an older town.
- `TestTidyShowsTheTable`: the tidy layout.

Versions 208 to 210 were checked together. The full offline Go suite passed (simulation 1213 s). The Phase 0 check passed (simulation 1142 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed and updated for 210. 208 and 209 left it unchanged.

## Following the thread (version 211, 7 December 2026)

This is the first step of the later play note on follow-up choices. When someone tells you a memory about another person, such as “I keep thinking of the day Oskar Novak brought me the carrot I'd asked for”, you can now ask them that day “What's Oskar Novak like?” (`follow_up.go`). The question comes at the end of the talk menu, past the usual limit, so it renumbers nothing.

They answer from their own view of that person, in words:
- fond of them (“I'm fond of her. Kind, when it counts.”);
- trusting them (“Someone I'd trust, I think.”);
- wary of them (“I'm wary of him, to be honest.”);
- not knowing them well.

Wariness comes first, then fondness, then trust. It's their view, so two people can answer differently, and nothing is shown as a number. Asking once closes the thread. The mention is kept on the asker (`HeardOf`, `HeardFrom`, `HeardDay`) and checked on restore. The same rules hold for anyone who asks. Asking what's on someone's mind still needs a thoughtful asker, as before.

Still to come: follow-ups about the thing itself (the item, the reason, the place) and pack-defined follow-up options in the catalog. The base-game printout is unchanged.

**Owner decision, 7 December 2026:** more follow-ups come next. They come before the sci-fi pack and the everyday-exchange reading fix, keeping to foundation first.

`TestFollowingTheThreadOfAMemory` covers:
- telling a memory through the coordinator, then the offered question and the fond answer;
- the thread closing after the question;
- save and restore;
- the wary, trusting and unsure answers;
- the wrong listener, the next day and an older town.

The full offline Go suite passed (simulation 1261 s). The Phase 0 check passed (simulation 1131 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed and unchanged.

## Following the thread to what happened (version 212, 7 December 2026)

This is the second follow-up step, chosen by the owner ahead of the sci-fi pack. After someone tells a memory, you can ask about what happened as well as about the person (`follow_up_thing.go`):

- **A favour, once it keeps its item (209).** Ask “What did you need the carrot for?”, and the answer is the reason they kept: “I was stuck at work all day and couldn't get away.” or “I wasn't up to going out, that's all.” A keepsake trade had no such reason, so it's “I'd been after one for a while.”
- **A falling-out.** Ask “What was the falling-out about?” The cause isn't kept, so the answer comes from their nature. Someone prickly says “I'd rather not go over it.”, and anyone else “Something and nothing, really. It still stings.”

Each question is offered that day to the person who told the memory, after the question about the person, and closes once asked. Asking one leaves the other open. The words are catalog rows a pack can replace. The asker keeps which memory was told (`HeardSeq`, `HeardAt`, `HeardAsked`), and it's checked on restore. Other kinds of memory (a death, a lie, a wedding) don't offer this question yet. The base-game printout is unchanged.

`TestFollowingTheThreadToWhatHappened` covers:
- the favour question and its answer through the coordinator;
- each question closing on its own;
- save and restore;
- the falling-out answered by a prickly teller and by anyone else;
- a keepsake trade's answer;
- an older town.

## More of the thread (version 213, 7 December 2026)

This is the third follow-up step (`follow_up_more.go`):

- **The dead in the past.** Someone who has died is asked about as “What was Lina Rossi like?”, not “What's … like?”. The answer is in the past too: “I was fond of her. I miss her.”, “Someone I could trust.”, “I was wary of him, if I'm honest. I'd never have wished it, though.” or “I didn't know them as well as I'd have liked.”
- **A lie found out.** Ask “What did they tell you?”, and the answer is “Something they said they'd seen. None of it was true.”
- **A wedding.** Ask “How did you two meet?” How they met isn't kept, so the answer comes from their nature and claims nothing. Someone outgoing says “We got talking one day and never really stopped.”, and anyone else “Quietly. It took us a while to notice.”

All the words are catalog rows. Older towns keep their wording. A death has no question about what happened yet, since in a mystery that question belongs to the investigation. The base-game printout is unchanged.

`TestFollowingTheThreadFurther` covers:
- the present tense while someone lives and the past once they've died;
- the past-tense answers, unsure and fond;
- the lie question and answer;
- the wedding answered by an outgoing teller and by a quieter one;
- an older town.

Versions 212 and 213 were checked together. The full offline Go suite passed (simulation 1144 s). The Phase 0 check passed (simulation 1196 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed and unchanged.

## Residents follow the thread too (version 214, 7 December 2026)

Versions 211 to 213 gave follow-up questions to anyone who asked, but residents never asked what was on someone's mind, so only the player did. Now coworkers can (`resident_follow_up.go`):

- **When.** When two coworkers talk and nothing more pressing comes first (a rumor to check or pass on, a correction, a confrontation, a report), a thoughtful one may ask what's on the other's mind instead of checking in. It's a seeded one-in-three chance, once a round, and only when the other has a memory to tell.
- **Following it.** Told a memory about someone, they may ask the next rounds that day what happened and what that person is like. They use the same questions and answers as the player, through the same speech rules (`speak`). A thread followed to its end isn't reopened the same day.

Coworkers in a new village start as strangers, so this begins once they've been introduced. The seed-42 base game is unchanged. Residents at the second table followed in version 215.

`TestResidentsFollowTheThread` introduces two coworkers and stands them side by side. Over 30 rounds they asked what was on each other's mind three times and followed both threads three times, with check-ins between. It also checks that an older town's residents don't ask.

The full offline Go suite passed (simulation 1139 s), including the 300-seed mystery check. The Phase 0 check passed (simulation 1244 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed and unchanged.

## The table follows the thread too (version 215, 7 December 2026)

The two at the second table now follow the same rule as coworkers. When nothing more pressing comes up between them (being talked over, a complaint, consoling, a rumor to check, correct, confront, pass on or start), a thoughtful one may ask what's on the other's mind instead of the usual question, and follow the thread later that day. Their questions and answers go through the same speech rules as anyone's (`tableFollowUp` in `resident_follow_up.go`, called from `tableTalk`).

The seed-42 base game is unchanged, since the table talks during the workers' check-in and the village's workers start as strangers.

`TestTheTableFollowsTheThread` gives the clerk and guest a falling-out to remember. Over 40 rounds the table asked what was on each other's mind, followed both threads several times, and still asked its usual question 22 times. It also checks that an older town's table doesn't follow.

The full offline Go suite passed (simulation 1259 s), including the 300-seed mystery check. The Phase 0 check passed (simulation 1298 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed and unchanged.

## Everyday exchanges, step 1: your words, their voice (version 216, 8 December 2026)

The owner approved four steps toward the target reading of the seed-42 porter exchange (see the [narration engine plan](narration-engine.md#proposed-everyday-exchanges-that-read-naturally-owner-note-7-december-2026-low-priority)). This is the first (`everyday_voice.go`):

- **Your words.** A greeting or a news question typed in the game's everyday words keeps them. “hi porter” says “Hi.”, and “what's up, porter?” asks “What's up?” instead of “What have you seen around here?”. The terminal passes the words as the proposal's `Said`. The simulation takes only a few short everyday words on a greeting or news question, and an older town leaves them unsaid. Words that only describe the act, such as “wave to”, say nothing of their own.
- **Questions told as asked.** Any question is told as “You ask, “…”” (catalog rows `dialogue-ask` and `dialogue-ask-reply`).
- **Their voice.** Four small-talk replies come in the listener's voice: a familiar greeting, having no news, not needing help, and doing fine. An irritated listener is curt (“Nothing. I've been working.”). Otherwise a seeded draw, per person and turn, picks between the plain words and each voice that fits them: warm with someone they like (“Not much, I'm afraid.”), chattier when outgoing (“Not much to tell, honestly.”), briefer when introverted (“Not much.”). The facts stay the same. Each voice is a catalog row named `id~voice`, so a pack can replace one or leave it out, and a missing row falls back to the plain words. This is how a mystery pack could read tense or a magic pack folksy.

Only one-on-one talk is voiced. The table's answers keep the plain words, which the table logic compares against.

The base-game printout changed on purpose in 18 lines: “Hi.”, “What's up?”, “You ask” for questions, and the outgoing clerk's “Well, look who it is! Good to see you again.”. Its notes say so.

`TestEverydayWordsAndVoices` covers:
- own words, including rejected ones;
- the curt, chatty, brief, plain and warm voices;
- a pack leaving a voice out;
- own words only on a greeting or news question;
- an older town.

`TestSaidInOwnWords` covers the terminal's side. Older tests of the everyday words now expect “Hi.”.

The full offline Go suite passed (simulation 1331 s). The Phase 0 check passed (simulation 1140 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed (18 lines changed on purpose, as described).

## Everyday exchanges, step 2: quieter scene notes (version 217, 8 December 2026)

While the player talks (a greeting, or a line said to someone), the terminal now holds back minor scene changes: who comes into view, who goes out of sight, and where people now stand. The narrator keeps the scene as last told, so once the talk pauses the next turn tells what changed since. This is the same way a long wait tells where people ended up. Faces, expressions and what people do are still told as they happen. Lines that only restate where the person you're talking to stands, such as “To the north: the porter.” right after greeting them, are no longer told.

The simulation owns the version (`HoldsSceneDuringTalk` in `quiet_talk.go`), and the terminal asks it, so an older town reads as before.

In the seed-42 base game, four notes no longer interrupt the porter exchange:
- “You notice the worker in the workplace doorway, a familiar face.”
- “To the north: the porter.”
- “Luis Moreau goes out of sight.”
- “To the north: the worker.”

When the player walks to the workplace, the worker is told as “Beside you: the worker.”.

`TestSceneNotesWaitDuringTalk` plays the porter exchange and checks that none of those notes appear during it, and that the worker is told once the talk pauses. `TestQuietTalkIsVersioned` checks an older town.

## Everyday exchanges, step 3: a short menu after small talk (version 218, 8 December 2026)

Once something has been said, the menu of what to say next offers only the three lines that fit best, and says how to see the rest: “Type “talk to porter” for everything you could say.”. Talking to someone afresh still gives every line.

The simulation decides what fits (`ShortChoices` in `short_menu.go`). It ranks lines in this order:
1. a follow-up to what was just told (what someone is like, what happened);
2. a line about something particular, such as an account, a loss or an apology;
3. the offers: help, or a hand at work;
4. how they are, or what's on their mind;
5. what they've seen or heard.

A greeting, the address and number lines, and telling someone what passed between the two of you are left for the full list. Nothing already said in the conversation comes back. The three are shown in the full list's order. Saves are unaffected, since a receipt records the line chosen and not just its number.

In the seed-42 base game, the script's numbered choices were renumbered so they pick the same lines as before. The story is unchanged, and the transcript is 108 lines shorter. Saying “What's up?” to the porter now offers “How are you holding up?”, “Is there anything I can help you with?” and “Could I lend a hand with the work?”.

`TestShortMenuAfterSmallTalk` covers:
- the full list before anything is said;
- the ranking;
- said lines, the greeting and the number line left out;
- an older town.

`TestShortMenuInPlay` checks the short menu and its hint in the terminal, and that talking again gives every line.

## Everyday exchanges, step 4: connected beats (version 219, 8 December 2026)

The last of the four steps (`connected_beats.go`):

- **Seen coming.** Walking up to someone who can see you arrive, they look up: “The porter looks up as you come.”, or, if they know you, “The porter looks up and sees it's you.”.
- **Back to work.** The simulation now keeps who each person last said something to, and when (`TalkedTo` and `TalkedAt`, saved and checked on load). When the player moves on, right after talking with someone who is on shift and still in sight, the turn says “The porter goes back to work.”.
- **No relisting.** Going into or out of a building no longer lists again what stayed where it was in the place left behind, such as the whole street on the way into the workplace.

All three are version-gated. The words are catalog rows (`narr-looks-up`, `narr-looks-up-known` and `narr-back-to-work`).

In the seed-42 base game:
- the porter and the clerk look up as the player arrives;
- “The porter goes back to work.” as the player heads for the workplace;
- the street list on the way in and the workplace list on the way out are gone.

`TestConnectedBeats` plays the porter exchange in the terminal. `TestConnectedBeatsAreVersionedAndValid` covers the saved last talk, no beat without moving on, and an older town.

Versions 217 to 219 were checked together. The full offline Go suite passed (simulation 1319 s). The Phase 0 check passed (simulation 1274 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed with the renumbered script (changed on purpose, as described).

With this, the seed-42 opening reads as the owner's agreed target, apart from two parts. The replies' small actions (“The porter nods.”) followed in version 220. Retelling talk-menu questions (“You ask how she's holding up.”) followed in version 221.

## Gestures with everyday replies (version 220, 8 December 2026)

This closes one of the two gaps left against the target reading of the seed-42 porter exchange (`reply_gestures.go`). A small-talk reply in someone's voice can now come with what they do as they say it: “The porter shrugs. “Nothing comes to mind.””. The gesture is kept in the exchange (`Gesture`), so it is something that happened, not decoration added by the terminal.

- **It belongs to the voice.** Plain replies nod or shrug, warm ones smile, chatty ones grin, laugh or wave it off. Someone curt (irritated) glances up or doesn't look up.
- **How often is the person's own.** It's a seeded draw for the turn, three in ten plus half their outgoing level, so an outgoing person gestures more. An irritated person always shows it.
- **Packs.** Each gesture is a catalog row (`gesture-id~voice`). A pack can replace one or leave it out, and a reply without one is told as before (“The porter replies, …”).

In the seed-42 base game, 9 of the 14 small-talk replies now come with a gesture, such as “The porter nods.” and “The clerk grins.”.

`TestReplyGestures` covers:
- gestures following nature, more often when outgoing;
- an irritated reply always showing;
- the message form;
- a pack leaving a row out;
- an older town.

## Questions retold in a running conversation (version 221, 8 December 2026)

This closes the other gap against the target reading (`retold_questions.go`). An everyday question asked of someone the speaker was talking with on the turn before is now told briefly, as a sentence, and not quoted again: “You ask if there's anything you can help with. The porter replies, “Not right now, thanks.””. The exchange still keeps the exact words said.

- **When.** Only while already talking: the last-talk state from version 219 says who the speaker spoke to and when. The first question is quoted.
- **Which questions.** How they are, whether they need help, a hand at work, whether they've talked with anyone, what they've heard, what sounds they've heard, and what's on their mind. A question in the speaker's own words (“What's up?”) and anything about a particular person or account stay quoted.
- **Pronouns.** The retelling uses the listener's saved pronouns (“how she's holding up”). Anyone without saved pronouns is “they're”.
- **Packs.** Each retelling is a catalog row (`retold-topic`), and the reply keeps its gesture.

In the seed-42 base game, nine questions are now retold, such as “You ask how she's holding up. The porter nods. “Doing all right, thank you.””.

`TestQuestionsRetoldInARunningConversation` covers:
- the first question quoted;
- retelling with saved and unsaved pronouns, with and without a gesture;
- the player's own words left quoted;
- a paused talk;
- an older town.

## Packs tell the game in their own voice (version 222, 8 December 2026)

This is the fifth part of the owner's direction for everyday exchanges: “the simulation decides what happened, and the pack decides how it is told”. Versions 216 to 221 put small talk's words in catalog rows and called them rows a pack can replace. Until now a pack had no way to change a catalog line, and from this version it can (`pack_voice.go`).

- **A pack's voice.** `lists.json` can carry `"voice"`: catalog lines by ID, with the pack's own words. Later packs' lines replace earlier ones'. Packs apply in ID order, so stacking is the same whichever order they're named in.
- **Safe to fill.** A line keeps the placeholders it fills and may drop some, but may not add new ones, so the game can always fill it. An empty line leaves out a voice or a gesture (an ID with `~`), which then falls back to the plain words. Other lines can't be emptied. IDs and text are checked when the pack is composed. An ID the game doesn't tell is an error when a town is made.
- **Saves.** The voice is kept in the town's content, and the voiced lines in the town's phrases, so a save reads the same later with or without the pack. Older towns ignore voices. A town made without the catalog has no lines to voice.
- **The two packs.** The murder mystery reads tense: “Oh. It's you. Good.”, “Nothing. I've kept my head down.”, “Holding together. Just about.”, someone glancing over a shoulder or giving a tight nod. Its lines claim nothing, because in a mystery a cagey “nothing” would read as a false clue. The hedge magic reads folksy: “Well met again!”, “Not a whisper, I'm afraid.”, “Bless you, no. Not today.”, someone beaming or patting your arm. Together, the mystery's voice wins where both voice a line.

The base-game printout is unchanged. Playing the seed-42 opening with each pack shows its voice. The mystery and magic printouts were already out of date (made before version 194's cast) and have not been replayed.

`TestPacksTellLinesInTheirVoice` covers:
- a later pack winning;
- untouched lines staying;
- a voice left out;
- a voiced message pattern;
- five kinds of bad voice: an empty plain line, a bad ID, a new placeholder, an unknown line and untidy text.

`TestPackVoicesStack` checks the real packs in both orders. [The content pack guide](../content-packs.md) describes the field.

Versions 220 to 222 were checked together. The full offline Go suite passed (simulation 1170 s). The Phase 0 check passed (simulation 1258 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. One data-only change came after that run started: the mystery's gesture for not needing help became “waves you off” (“shakes it off” read as recovering from something), and the content tests were run again on it. Printouts checked: seed-42 base game, replayed (changed on purpose, as described).

## Saves reopen after passing on an overheard check-in; walks don't retell what's unchanged (version 223, 8 December 2026)

Replaying the mystery printout, as the owner's printout routine asks, turned up two things.

- **A save that wouldn't reopen.** The player hears the clerk's account of a check-in the clerk overheard, and passes it on to Lina Rossi (“The clerk told me he heard the worker check in on the porter.”). The save then failed its own check on opening (“invalid reported sighting”). The check accepted a passed-on account only when it rested on a first-hand sighting, not on an overheard check-in, though the game makes such accounts on purpose. Play went on, because a running game doesn't re-read its save, but the save couldn't be continued or inspected later. This dates back at least to version 198 and every seed-42 base-game save had it, including the printout's. The check now accepts both (`notebook.go`). This corrects the check only, so it needs no version. A sweep played all 12 printout scripts into saves and reopened each, and all open.
- **Walks retold what was unchanged.** Walking down the street, things seen before that came back into view were told again as new each time, such as the open cupboard's contents two or three times in one walk into the workplace. From version 223 the terminal remembers each thing as last seen, and doesn't retell something that comes back in the same spot, holder, label and state (`QuietWalks`). People are always told, so the body on the morning after the crime still is. “look” still lists everything.

In the seed-42 base game, the transcript is 36 lines shorter, mostly repeated cupboard, door and basket lines.

`TestSaveReopensAfterPassingOnAnOverheardCheckIn` plays the base script up to telling Lina Rossi and reopens the save. It fails without the fix. `TestWalksDontRetellWhatIsUnchanged` opens the cupboard, goes out and walks to the clerk.

The full offline Go suite passed (simulation 1316 s). The Phase 0 check passed (simulation 1168 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game, replayed (changed on purpose, as described); all 12 printout scripts were also played into saves and reopened.

## Last night ends at 6:00; things indoors lie on the floor; an alibi is its own beat (versions 224 to 226, 8 December 2026)

Replaying the mystery printout with the new seed-42 cast turned up three more things, and one in the terminal.

- **“Last night” ran into the morning (224).** Asked “What did you see last night?”, the worker said “At 7:00, I saw the porter walk along the street.”, which they'd seen that morning. The answer drew on anything seen since the evening of the crime, up to now. From version 224 the night ends at 6:00 the next morning (`nightEnd`, `mystery_replay.go`), so the worker and the porter, who were asleep, say they saw nothing out of the way. The clue that the culprit went out, or someone fell, still comes from the night. `TestLastNightEndsAtSix` asks everyone in 12 towns who saw something only in the morning, and fails without the change.
- **On the ground, indoors (225).** Examining the bookend in Caspian Osei's living room said “You find the marble bookend on the ground here”. From version 225 something lying off the street is “on the floor” (catalog row `examine-item-on-floor`). The street keeps “on the ground”. `TestIndoorFloor` checks both, and that an older town keeps its wording.
- **An alibi told as gossip (226).** In the stacked magic-and-mystery town the story said “Yuki Thistlewood told me something about someone else.” for Yuki's alibi, which is about Yuki. The notebook counted an alibi as a rumor (someone saying another saw something). From version 226 an alibi is a beat of its own, `BeatAlibi`, worded “{Who} told me where they'd been that night.” (catalog row `recap-beat-alibi`). Simply leaving it out was tried first. That lost the book's Hamlet chapters, because the alibi was the beat that filled Hamlet's “Questions”, so `BeatAlibi` counts there too. In these printouts it weighs too little to be told, so the line is simply gone. `TestAlibiBeat` checks the kind, the wording, Hamlet's stage and that an older town still has a rumor. `TestBeatsInAPlayedMystery` now expects the alibi beat.
- **The hint under a short menu (terminal).** Version 218's hint read “Type “talk to clerk” …”. It now names the person as they'd be typed: “talk to the clerk”, or a townsperson's own name. The base printout changed only there.

The mystery printout, [hedge magic alone](../printouts/town-42-magic.md) and both stacked were out of date: their first days no longer matched the base game, and the cast had changed. The mystery printout is played again from the base game's first day, with the cast the seed now gives (Lina Rossi is found dead; Caspian Osei did it). Its first day differs from the base game only by the mod's trowel, flat iron and tense voice. The player asks the four at the workplace about last night, visits Caspian, finds the chipped bookend, checks their alibi with Luis Moreau, is shut out, and names them on the street in the afternoon. The two magic printouts play the same scripts with the magic town's names (Rowan Popescu, Yuki Thistlewood, Anwen Popescu …), examining the silver locket where the base game looks in the mirror; the hedge-magic first day differs from the base game only in names and the pack's words. All three new routes' saves reopen.

The full offline Go suite passed (simulation 1231 s). The Phase 0 check passed (simulation 1320 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: seed-42 base game (changed only in the short menu's hint), the mystery, hedge magic, and both stacked, all replayed and rewritten.

## The other printouts played again: apostrophes, the workplace's own name, grief's voice (versions 227 and 228, 8 December 2026)

The eight printouts not replayed since the cast changes no longer played through: their scripts named people the seeds don't make any more, and dozens of commands failed with “You can't reach that target.” Five are played again here. The three games of version 98 are kept as records, with a note. Playing them turned up the following.

- **Catalog lines lost their apostrophes (no version).** Confronted, Caspian Osei heard “Luis Moreau doesnt remember seeing you at home last evening.” and answered “Then theyve forgotten.” Nine rows had lost their apostrophes, in both `action_wording.sql` and `words.sqlite3`, while the Go fallbacks were right: `confront-prompt`, `confront-reply-insisted`, `confront-reply-insisted-alibi`, `confront-reply-admitted`, `confront-reply-silent`, `check-in-fragment`, `check-in-unanswered`, `correction-reply-already`, and version 216's own `reply-greet-known~warm` (“Oh, its you.”). A town saves the lines it was made with, so only new towns read the fixed rows. `TestPatternsKeepApostrophes` scans every catalog line. The pack voices and the terminal's journal wording were checked the same way and are clean.
- **Two clerks (no version).** Seed 28 starts with a confectionery, whose staff were a chef and a clerk, beside the second table's clerk: “Familiar faces: the clerk, the guest, and the clerk.” The confectionery's street post is now a salesperson (catalog rows in `workplaces.sql`). `TestStaffRolesDontClashWithTheTable` keeps every kind's staff clear of “clerk” and “guest”. Saved towns keep their staff. The practice seed-1 basement story changes with it: “the salesperson took you in” (`TestTheBasementStory`). `TestPracticeStaffWorksSavedShift`, which checked that the table's clerk and the confectionery's clerk stay apart, now finds a salesperson.
- **The workplace goes by its own name (227).** Since version 125 a town can start with a bakeshop, confectionery, cookhouse or restaurant, and its staff, history and entrance said so, but being inside it, its doorway, its phone and its journal chapter still said “workplace”: “You walk toward the confectionery. … You reach the workplace doorway. You enter the workplace.” Every catalog line that says “workplace” means the starting workplace (no street shop is one), so from version 227 such a town tells them with its kind (`Workplace`, `workplace_name.go`). The town's opening line, the phone (“the confectionery phone”), the terminal's arrivals, the tidy layout's places, the actions list and the save summary follow. The terminal takes “enter the confectionery” and “travel to the confectionery” as well as the old “workplace” commands. `TestWorkplaceGoesByItsName` plays seed 28 and fails if “workplace” appears at all. `TestWorkplaceNameIsVersioned` checks an older town keeps “workplace”. Seed 42 is a workplace, so its printouts don't change.
- **Grief in a bright voice (228).** Ana Kim, whose spouse had died that night, said “Sorry doesn't bring them back.” and then, offered help, waved it off: “Not right now, thanks. Ask me again another time!” From version 228 someone in grief (`mourns`) answers small talk in the plain or brief words, with no smile or wave (`grief_voice.go`). Being short with someone still shows. `TestGriefMutesBrightVoices` finds an outgoing mourner and checks both versions.
- **“There's round bruises” (pack wording).** The copper kettle's harm was plural, after “There's”. It's now “a round bruise at the shoulder, and another at the jaw”, in the mystery pack and the catalog. Saved towns keep theirs.

The printouts:

- **The asking way.** Nobody saw anything last night. Caspian Osei's alibi names Luis Moreau, who doesn't remember it. Told so, Caspian insists (no slip was seen), moves the bookend that night, and the player finds it by the body on the third morning. The book is told after Hamlet, its “Questions” filled by the alibi beat (version 226).
- **The watching way.** From the mint planter the player sees Lina Rossi fall at 20:40, with Caspian beside her, and next morning finds the chipped bookend in their home. A first try, waiting by the table within three squares of them, saw nothing happen by 23:00. The culprit waits while watched, as designed.
- **[Calling on the bereaved, seed 15](../printouts/town-15-calling.md).** Arjun Walsh is killed; the player sits with Ivan Walsh, and only Ingrid Castillo calls. Ivan answers each differently.
- **[Talking after a death, seed 28](../printouts/town-28-talking.md)** and **[the overhearing way](../printouts/town-28-overhearing.md).** Pablo Kim's family each grieve in their own way. Leila Kowalski's alibi slips, no confidence comes, and the kettle by the body names them.
- **Games 1 to 3** (version 98) carry a note that their commands no longer play them.

Summaries were checked against each person's saved pronouns. Several earlier drafts had guessed “he” for people the game calls “they”. All the replayed routes' saves reopen.

The full offline Go suite passed (simulation 1808 s). The Phase 0 check passed (simulation 1610 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all nine current ones replayed against their docs and reopened (seed-42 base game, mystery, hedge magic, both stacked, asking, watching, seed-15 calling, seed-28 talking and overhearing). Only seed 15's changed, “workplace” to “bakeshop”.

## An alibi's witness by their own pronoun (version 229, 8 December 2026)

Reading the replayed seed-28 printout, Leila Kowalski's alibi said “Ask Ana Kim. They saw me there.”, though Ana is “she”. The line always said “they”. From version 229 it uses the witness's saved pronoun (catalog row `clue-alibi-witness-named`, `alibi_pronoun.go`), so it reads “Ask Ana Kim. She saw me there.” The follow-up question (“… said you saw them at home last evening”) already used the culprit's pronouns. `TestAlibiWitnessPronoun` checks both versions, and `TestTheCulpritLies` expects the pronoun. Of the printouts only [the overhearing way](../printouts/town-28-overhearing.md) changes, by that line. Caspian Osei's and Yuki Thistlewood's witnesses are “they” in any case.

Still open from the same reading: a widow tells of her own spouse by full name (“At 19:19, I saw Pablo Kim go out.”). Close family could use first names, but the wording paths for sightings don't know who is telling them. That needs the teller passed through first, so it's left for its own step.

## Close family by first name (version 230, 8 December 2026)

The step left open under version 229. Telling what they saw, someone now speaks of their own spouse, sweetheart, parent or child by first name: Ana Kim's greeting is “At 19:19, I saw Pablo go out.”, not “Pablo Kim”. The sighting wording didn't know who was telling it, so the teller is now passed along where it's known (`sightingWordsBy`, `perceivedActTold`): small-talk news, answers about last night, a witness's account and a grieving greeting. Everyone else keeps their full name, and paths without a teller are unchanged (`family_names.go`). `TestCloseFamilyByFirstName` finds someone who saw their own family in the mystery towns and checks both versions. `TestAskingAboutLastNight` words its expected answer as the witness tells it. Of the printouts only [talking after a death](../printouts/town-28-talking.md) changes, by that line.

For versions 229 and 230: the full offline Go suite passed (simulation 1293 s). The Phase 0 check passed (simulation 1316 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all nine replayed against 229 and 230 (seed-42 base game, mystery, hedge magic, both stacked, asking, watching, seed-15 calling, seed-28 talking and overhearing); only the two named above changed.

## What the workplace bakes (version 231, 8 December 2026)

Every starting workplace bakes at its bench, and the talk of the day's batch always said bread. In the seed-28 printout a confectionery's chef was asked “How's the bread today?” The catalog now says what each kind turns out (table `workplace_goods`: a confectionery bakes cake, the others bread). From version 231 a new town saves it when it isn't bread (`Town.WorkplaceGoods`), and the question, the plain batch's answer and the chronicle's line use it (`talk-goods`, `reply-goods-plain`, `chronicle-goods-baked`, `workplace_goods.go`). Towns that bake bread save and read exactly as before, so the pinned replay hashes hold. `TestWorkplaceGoodsIsVersioned` checks the versions and the bread default. `TestTalkOfWhatTheWorkplaceBakes` asks the seed-28 chef. Of the printouts only [talking after a death](../printouts/town-28-talking.md) changes, by that menu line.

The full offline Go suite passed (simulation 1383 s). The Phase 0 check passed (simulation 1506 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all nine replayed against 231; only seed-28 talking changed.

## Overheard sympathy, and quiet stretches named for what they fill (version 232, 8 December 2026)

Reading the seed-15 printout: the player sat with Ivan Walsh, heard Ingrid Castillo come in and tell him she was sorry, and the story said “Nothing happened all day at 5 Willowbank Street.” Two things made it false. Overheard sympathy wasn't a story beat, so it didn't end the quiet stretch. And any quiet stretch that crossed from one part of the day into the next was called “all day”, even one of a few hours.

From version 232 sympathy the character overheard (the aside `grief.go` records) is a beat, `sympathy-heard` (“I heard Ingrid Castillo offer sympathy.”, weight 3, so the first of a day is told). A quiet stretch under nine hours that crosses parts of the day is named for the part it mostly fills (`heard_sympathy.go`). Seed 15's story now reads “Nothing happened all morning at 5 Willowbank Street. I heard Ingrid Castillo offer sympathy. Nothing happened all afternoon at 5 Willowbank Street.” `TestQuietStretchMostlyFills` and `TestHeardSympathyIsABeat` check both, with the older versions. `TestQuietStretches` now expects 12:00 to 18:40 to be an afternoon.

Seven printouts change, all in recap lines: the seed-42 base game, the mystery, hedge magic, both stacked and asking (“The afternoon passed pleasantly”, “The morning passed quietly”, where each had said “day”), seed-15 calling, and seed-28 overhearing (“Nothing happened all afternoon on the street”). Watching and seed-28 talking are unchanged.

Still open: someone coming up to the player, or a check-in, doesn't end a quiet stretch either. Only sympathy does so far.

The full offline Go suite passed (simulation 1491 s). The Phase 0 check passed (simulation 1610 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all nine replayed against 232; the seven named above changed.

## A conversation ends a quiet stretch (version 233, 8 December 2026)

The step left open under version 232. Talking with someone wasn't a story beat, so a morning spent at the table with the clerk and the guest was still told as “The morning passed pleasantly on the street.” From version 233 a conversation the character took part in, on either side, ends a quiet stretch. It isn't told as a moment of its own; the hours around it are simply no longer called quiet (`talk_breaks.go`). Someone else's conversation doesn't count. `TestTalkEndsAQuietStretch` checks both and the older version.

The four seed-42 first-day printouts change (the base game, the mystery, hedge magic and both stacked): their recaps now begin “I brought the clerk what he'd asked for.”, without the quiet morning. Seed 15's morning stays quiet: Clara Murphy walked up to the player, but nobody spoke. The other printouts are unchanged.

The full offline Go suite passed (simulation 1451 s). The Phase 0 check passed (simulation 1378 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all nine replayed against 233; the four named above changed.

## Passing by, told as passing by (version 234, 8 December 2026)

Reading the seed-42 watching printout: while the player waited on the street, “Lina Rossi comes up to you.” stopped the wait seven times, and each time nobody said a word. Townsfolk walk only to a shop, to work and home (`outings.go`), never to someone, so every one of those was someone walking past on the next square. From version 234 the wait still stops, but the line says what happened: “Lina Rossi passes close by.” (catalog row `wait-passes-by`, `passing_by.go`). A visitor still “comes in” to a mourner's home. `TestWaitsPassPeopleYouKnow` checks the new words and the older ones. All nine printouts change only by those words (57 lines in all).

**Answered (owner, 24 December 2026, by the question tool): only if they stop or speak.** Someone passing by is noted in a line and the wait goes on; it stops when someone comes up, speaks to the player, or someone they were waiting for arrives. **For the owner to decide (asked before):** should a known townsperson passing beside the player stop a wait at all? Version 102 meant passing by not to stop one. On a narrow street, though, passing by is the next square, so it nearly always does. I tried not stopping. That made waits run to the hour asked for, but the printouts lost the moments when the player catches someone in passing: the base game's greetings to Lina Rossi and Imani Kowalski, and the seed-42 mystery's naming of Caspian Osei, when he walks past in the afternoon. A player waiting on the street has no other way to catch someone; there's no “wait for Lina Rossi”. Options: keep stopping (as now); stop only for someone the player keeps a memory of, a liar caught out say, which kept the mysteries solved; or add a way to wait for a named person. Each changes how play feels, so I've left it as it is.

**The owner's answer (15 December 2026):** the same rule as big towns, in every size of town. Someone passing by stops a wait only if they're family or someone the player likes. Anyone who speaks to the player or comes up to them still stops it.

### Waits on the street, 15 December 2026

The same rule now holds from a village to a large town. You can notice someone passing and keep waiting. A relative or someone you like can still catch your eye and stop the wait. Officers on patrol follow the same rule. A visit, a word meant for you or someone coming into your home still stops it.

The tests cover strangers, people known by sight, family and friends, as well as a visit and a call from an officer. I replayed all 18 scripts. The 15 printouts below were recorded again.

- Seed 3, the master. A shorter wait catches Julia before she goes inside.
- Seed 15, calling and joining the law. The visitor’s words and the opening of the station still matter.
- Seed 28, overhearing, talking and the funeral. The player still hears the news, names Leila in the bookshop and sees Pablo laid to rest in the funeral story.
- Seed 42, a fight, taken away, turning back time and the constable. Short waits put Lina within reach. In the culprit taken, Caspian is still named at the greengrocer’s.
- Seed 42, football and magic. The game ends level. Short waits catch Rowan and Yuki.
- Seed 42, the base game and large first day. These two scripts still sent the player to shops missing from this town. The player now visits the fishmonger’s and, on the first day route, the station. I read the whole base game. Oskar walks up to Lina, greets Imani beside the workplace, gives the clerk the mint and eats breakfast the next day.

The ordinary day, euchre and shout for help matched as they were. A second replay matched all 18. Both smoke runs kept `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. The first full run found the same long wait in the saved rewind test. I changed it to 23 minutes, as in the printout. The test passed on its own, then `go test -p 1 -timeout=90m ./...` passed.

**Earlier checks at version 234**

The full offline Go suite passed (simulation 2007 s). The Phase 0 check passed (simulation 1726 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all nine replayed against 234; each changed only by those words.

Also found reading seed-28 overhearing, for the owner: a body stays where it fell for days (Pablo Kim is still in the street on day 3). Nothing takes it away yet. A laying-out or funeral would be new behaviour, and it touches the windows-of-time idea (“a trail that goes cold after the funeral”), so it's left for the owner.

## Hard news draws concern, not thanks (version 235, 8 December 2026)

Reading the seed-42 base game: the player passed on that the porter “said she was having a hard time”. Lina Rossi and Luis Moreau each answered “Thanks for telling me.”, and the player felt a small glow of pleasure each time. From version 235, when the account shared or passed on is someone's own answer that they were having a hard time (however it reached the teller: seen, told or overheard), the listener answers with concern. Warmth leads: a warm listener “Oh no. I'm sorry to hear that.” or “Oh, that's hard. I'm glad you told me.”, most people “I'm sorry to hear that.” or “That's a pity. I hope it eases.”, a prickly one “That's a shame.” or “Hm. These things pass.” The seed picks between the two at each warmth (`hard_news.go`). Not thanked, the teller feels no glow for it. Other news is thanked as before. `TestHardNewsDrawsConcern` checks the warm and prickly ways, other news and the older version.

The four seed-42 first-day printouts change: Lina Rossi (warmth 3) and Luis Moreau (2), both prickly, say “That's a shame.” in the base game and the mystery, as do Rowan and Anwen Popescu with hedge magic. Without those two glows, the player's good spirits come later in the day, and the mystery's second-day recap reads “Caspian Osei let me into their home” and “The morning passed quietly”, not “kindly” and “pleasantly”.

The full offline Go suite passed (simulation 1440 s). The Phase 0 check passed (simulation 1426 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all nine replayed against 235; the four named above changed.

## A long quiet night is a night (version 236, 9 December 2026)

Reading the seed-42 watching printout: the first chapter of the book ended “I found Lina Rossi lying still, and she wasn't breathing. The day passed quietly at home.” The stretch ran from about 20:50 to 7:00 the next morning, nearly all of it night at home. Version 232 named stretches under nine hours for the part of the day they mostly fill; longer ones were all “day”. From version 236 a stretch of nine hours up to a day that one part of the day fills more than half of is named for that part (`long_quiet.go`), so it reads “The night passed quietly at home.” A stretch spread across the day, such as 7:20 to 20:40 or 7:00 to 17:00, is still a day. `TestLongQuietStretchMostlyNight` checks these and the older version. Only the watching printout changes, by that line.

The full offline Go suite passed (simulation 1453 s). The Phase 0 check passed (simulation 1443 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all nine replayed against 236; only watching changed.

## Bedtime ends a quiet stretch (version 237, 9 December 2026)

Reading the seed-42 base game's book: day 1 ended “I brought the clerk what he'd asked for. The day passed pleasantly at home.”, though the player spent the afternoon and evening on the street, as the bedtime recap had said. The book's last stretch ran from the afternoon through bedtime to morning: spread across the day, and mostly at home. From version 237 lying down to sleep ends a quiet stretch, untold, as a conversation does (`talk_breaks.go`). A long stretch whose largest part is the night is the night, even when that's under half of it (`long_quiet.go`), so the hours from bedtime to morning aren't “all day” after the afternoon was already told.

The base game, the mystery, hedge magic and both stacked now end day 1 “The afternoon passed pleasantly on the street. The night passed peacefully at home.” Asking reads “The morning passed quietly at home. The night passed quietly at home.” for day 1, and day 2 ends “I told Caspian Osei their story didn't hold up. The night passed quietly at home.” Seed-28 overhearing reads “Nothing happened all afternoon on the street. Nothing happened all night at home.” `TestSleepEndsAQuietStretch` and `TestBedtimeToMorningIsTheNight` check both, with the older version. `TestTheDayInAFewLines` now expects a morning and an afternoon at home for a player asleep from 11:00.

The full offline Go suite passed (simulation 1473 s). The Phase 0 check passed (simulation 1418 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all nine replayed against 237; the six named above changed.

## An ordinary day on seed 11 (versions 238–240, 9 December 2026)

A fresh printout of an ordinary day with no mod, [seed 11's confectionery village](../printouts/town-11-ordinary-day.md), to read everyday wording away from the seed-42 workplace. Three fixes came out of it:

- **A step doesn't repeat the last one (238).** A long wait or walk is told one step at a time, so workers pottering in a doorway were placed “To the south: the chef and the salesperson.” twice in a row, and a neighbour coming along the street “drew closer” twice. From version 238 a step leaves out a line the step before it told; a step that told nothing doesn't reset that (`told_once.go`, terminal `narration.go`). In the seed-42 watching printout this drops a repeated “To the north: the worker and the porter.” and a repeated “Julia Achterberg moves farther away.”
- **A worker's check-in answer goes to coworkers (239).** The worker who hears both circles answers a check-in it overheard with the shift's news, “Two trays.”, to the one who asked (the old workplace puzzle, `resident.go`). The chef and the salesperson overheard the player ask the guest “How are you holding up?” and each said “Two trays.” to the player. Nothing printed those words, and the second stopped the player's wait until noon after one minute with a bare “You stop waiting.”, so the sweet shop and the bookshop were still shut when the player tried them. From version 239 that answer is said only to a staff member (`shift_talk.go`); the aside answer, “At noon.”, still goes to whoever asked.
- **Out of view is said so (240).** Naming something that isn't in view answered “You can't reach that target.” From version 240 it is “You can't see that from here.” (catalog row `fail-not-in-sight`, `not_in_sight.go`), from the simulation's target choice and the terminal's alike. Older towns keep the old words.

`TestTellsOnceIsVersioned`, `TestCheckInAnswerOnlyToCoworkers` and `TestNamingWhatIsOutOfSight` check each against the older version.

Also found, for the owner, not changed:
- Nothing eats. The apple taken from the food basket is carried all day; “eat the apple” isn't a command.
- Small talk isn't a moment of the story (a choice made at version 233), so a day spent talking with five people is told “Nothing happened all morning on the street. Nothing happened all afternoon on the street. Nothing happened all night at home.” A line such as “I passed the time of day with the clerk and Aisha Delacroix.” would need small talk to count as a beat.
- The clerk and the guest are at the table at two in the morning, and the chef and the salesperson sit in the confectionery all night. (Resolved at version 253: they have homes.)

The full offline Go suite passed (simulation 2101 s). The Phase 0 check passed (simulation 2000 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all nine replayed against 237; only watching changed, by the two repeated lines named above. The new seed-11 printout was played at 240.

## A neighbour has no first visit to the shops (version 241, 9 December 2026)

Playing a second ordinary day, on seed 3 (a bakeshop and a cobbler's): the opening says “You've lived here a while, and know most faces.”, but the book read “I went to the bakeshop for the first time. The morning passed pleasantly on the street. I went to the cobbler's for the first time.”, under a first chapter called “A strange shore”. Version 195 framed a resident's book as a neighbour's, but only the two comedies got a resident's first chapter, and first visits were still told.

From version 241 a first visit to the workplace or a shop isn't told for anyone who lived in town before the story began: every townsperson, and a player who starts known in town (`known_places.go`). The visit is still a moment of the story, so it still opens a play's first chapter; it just isn't told in the recap or the book. A first time inside someone's home is still told, and so are a newcomer's first visits. The Tempest's first chapter is “Home shores” for a resident (catalog row `play-stage-the-tempest-0-title-resident`). Seed 3's book now reads “Chapter 1 — Home shores” and “The morning passed pleasantly on the street. The afternoon passed pleasantly on the street. The night passed peacefully at home.” `TestAResidentHasNoFirstVisitToTheShops` and `TestTheTempestFramesAResident` check both, with the older version.

The full offline Go suite passed (simulation 1978 s). The Phase 0 check passed (simulation 1443 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all ten replayed against 240, none changed (none tells a first visit to a shop).

## Walk over first, and a wait says it began (versions 242–243, 9 December 2026)

Reading a third ordinary day, on seed 5 (the cookhouse):

- **Walk over first (242).** The day's first command, “hello steward”, with the steward three squares away, answered “You can't reach that target.” From version 242 greeting, a quick question, an introduction, a check-in, passing on news, opening, watering or harvesting something in view but out of reach says “You'd need to walk over to the steward first.” (catalog row `fail-walk-over-first`, `walk_over.go`). The name is as the player sees them, so a stranger stays “the bookseller”. What can't be seen keeps 240's “You can't see that from here.”, and someone who can't answer keeps the old words. “talk to …” already said “They're too far away to talk to. Walk over to them first.” in the terminal, and opening or watering walks over on its own, so the new line is mostly met when greeting someone. `TestOutOfReachSaysWalkOver` checks it with the older version.
- **A wait says it began (243).** A long wait says “You wait.” only when its first minute is quiet. When that minute had news, the tidy layout began with the scene's bullets, “• To the north: the cook and the steward.”, or with “You notice Imani Kowalski to the south.” and nothing saying the player had started waiting. From version 243 a long wait always opens with “You wait.” on its own line, and the first minute's news follows as a later minute's would (`OpensWaits`, terminal `narration.go`). Nine printouts gain that line, 18 times in all; seed 11's waits all began quietly, so it's unchanged.

The full offline Go suite passed (simulation 1350 s). The Phase 0 check passed (simulation 1264 s), and both seed-42 smoke runs matched SHA-256 `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. Printouts checked: all ten replayed against 241; nine gained only the opening “You wait.”

## Eating (version 244, 9 December 2026)

The owner moved food, hunger and sleep into the base game and settled how they work ([food and sleep plan](food-and-sleep.md)). Step 1 is eating: anyone can `eat` food they carry, by the same rule for the player and townsfolk. Eaten food is gone but stays on record, the eater notes when they last ate, and whoever sees the eater remembers what they ate. The food stand's food is the first food. [Details](food-and-sleep.md#step-1--eating-version-244-9-december-2026)

The seed-11 ordinary day now eats its apple for breakfast; nothing else in it changes. The other nine printouts don't change.

Checked: `go test -timeout 45m ./...` passes (simulation 1404 s) and `scripts/check-phase-0.sh` passes (simulation 1303 s), with smoke hash 60261db1…96b5 on both runs.

## Food eggs (version 245, 9 December 2026)

Step 2 of the [food and sleep plan](food-and-sleep.md): the base game's food is laid. A laying coop beside the food stand fills each morning with nugget, hamburger and bacon eggs, enough for everyone in town. The player's home starts with three. Eating one cracks it open: “You crack open the bacon egg and eat the rashers of bacon inside.” Identical things in one place are now told once, counted: “In the laying coop: five bacon eggs, two nugget eggs, and two hamburger eggs.” Asking for one of them doesn't make you choose. [Details](food-and-sleep.md#step-2--food-eggs-version-245-9-december-2026)

All ten printouts gain the coop on the street. The seed-11 ordinary day also takes a bacon egg after breakfast and eats it at noon. Its seeded gestures shift with the extra steps (“nods” for “replies”), and nothing else changes.

Checked: `go test -timeout 45m ./...` passes (simulation 1790 s) and `scripts/check-phase-0.sh` passes (simulation 2211 s), with smoke hash 60261db1…96b5 on both runs. All ten printouts replayed and read.

## Townsfolk eat (version 246, 9 December 2026)

Step 3 of the [food and sleep plan](food-and-sleep.md). Townsfolk eat breakfast at home between six and seven by the player's own actions: they walk to the larder, open it, eat an egg and close it again. Every home's larder fills each morning, and townsfolk homes gain a cupboard (a house uses its pantry). Food within reach can be eaten where it is. A meal shared with someone who ate within the hour pleases both, each for as long as their nature holds it, unless they're grieving. [Details](food-and-sleep.md#step-3--townsfolk-eat-version-246-9-december-2026)

Replaying the printouts turned up four things, all fixed:
- **A pantry loop.** In a family of five, someone already fed closed the pantry each time another opened it, so nobody ate. The larder now stays open while anyone at home is still due to eat.
- **Chores as news.** A grieving widow offered “At 6:44, I saw Samuel close the pantry.” as what she keeps thinking about. Eating and opening or closing a larder are no longer news offered unasked.
- **A smile in mourning.** A child of the dead was “smiling” after a shared breakfast. Someone grieving isn't lifted by a meal.
- **“Your bedroom” in someone else's house.** Rooms in another's home now read “in the bedroom” and “in the living room”.

The full suite then caught two more. Workers ate before a seven o'clock opening and arrived late. They now eat before setting off, or skip breakfast once it's time to go. And a brisk griever cheered by breakfast took a death at even mood. For those who lived with the dead, news of the death now ends good spirits first. A gap in sympathy calls is also closed: a caller could call again on a second mourner once the first had gone out.

Printouts:
- **Walking over first.** Townsfolk visited at home now stand by their cupboard after breakfast, so five scripts walk over before talking or accusing: asking, with-mod, magic-and-mystery, watching and calling (Caspian Osei, Yuki Thistlewood, Ivan Walsh), and talking (Ana Kim).
- **Overhearing.** Leila Kowalski no longer looks away when giving her alibi; after breakfast with company she's steadier. Its summary drops the look away, and the chapter it named moves a day later.
- **The rest.** The base game, magic and seed-11 printouts don't change.

Checked: `scripts/check-phase-0.sh` passes, running the whole test set (simulation 2052 s), with smoke hash 60261db1…96b5 on both runs. A separate `go test -timeout 45m ./...` hit its 45-minute limit in the simulation package while two other runs shared the machine; the Phase 0 run covers the same tests. All ten printouts replayed and read.

## The town command, without “workplace” (9 December 2026)

The owner noticed that every printout's command still read `sloptown workplace`. That was the old name of the `town` command, from when the town was one workplace. The alias is gone. The printouts, README, plans and tests now use `sloptown town`, and the printout docs say “the seed-42 village” instead of “the seed-42 workplace”. Dated results in older plans still describe the workplace as it was then. Nothing in play changes.

Checked: `go test -count=1 ./cmd/... ./internal/storage/...` passes, and the README smoke command gives hash 60261db1…96b5 twice. The simulation package isn't touched; the full suite and Phase 0 run with version 247.

## “A” at first sight (version 247, 9 December 2026)

The owner found the game always said “the”: the table, the clerk. They decided that a thing first seen is “a” (`first_sight.go`).
- **First sight.** The first time a character sees something, it's “a” or “an”: “To the south: an open laying coop, the salesperson, and a street phone.” After that it's “the”.
- **The record.** Each character who takes turns keeps their own record of when they first saw each thing. The view before their first turn counts, so the opening look is all first sights. The turn that first shows something says “a”; a look afterwards says “the”.
- **Always “the”:**
  - someone you know (a familiar face);
  - anything with a name of its own (the Lindqvist door, Ana Kim);
  - a name saying whose it is (the door of the bookshop);
  - what you carry;
  - your own things at home;
  - what's at your own workplace.
- **The journal.** Its first sightings say “a” too: “I saw an open wooden door to the northeast.”, except for people, named things and your own places.
- **Counting.** Identical things are still counted whatever their article (“five bacon eggs”). A newly laid egg among ones already seen counts with them.

All ten printouts change only in their articles: the opening look, and a first look inside each shop and home. They show the story and the book, not the journal's sighting lines. On easy, most faces are familiar, so people stay “the”. On hard, a newcomer sees “a clerk”.

`TestAThingFirstSeen` checks the opening look has first sights, a stranger is “a clerk” on hard, and a named door is “the”. It also checks that after a turn nothing seen at the start is first, and that the record restores. `TestOlderTownsSayThe` keeps older towns on “the”.

Checks: `go test -timeout 45m ./...` passed (simulation 2108 s). `bash scripts/check-phase-0.sh` passed, smoke hash `60261db1…96b5` both runs. All ten printouts were replayed and read: town-11-ordinary-day, town-15-calling, town-28-overhearing, town-28-talking, town-42-asking, town-42-base-game, town-42-magic-and-mystery, town-42-magic, town-42-watching, town-42-with-mod.

## Breakfast habits, and grief that comes and goes (version 248, 9 December 2026)

The owner asked that townsfolk not all eat and sleep at the same time and in the same way. They also said grief comes and goes: an affect with no set time and nothing to resolve. They added that it may bring people together. Version 246's absolute “grief isn't lifted by a meal” is replaced. Details are in [food-and-sleep.md](food-and-sleep.md#habits-and-grief-that-comes-and-goes-version-248-9-december-2026) (`meal_habits.go`).
- **Breakfast habits.** Each person is an early riser, a regular eater, a late eater, or skips breakfast, drawn once by seed and nature. The minute varies day to day.
- **Grief at a meal.** Whether grief weighs on someone at a meal is drawn each day. It's likelier early on and for raw or quiet grievers, and eases without ever ending. A raw griever bristles at company on a day it weighs.
- **Shared grief.** Two people mourning the same person who eat together warm to each other.
- **Grief softening someone or closing them off.** **The owner's answer (15 December 2026): yes, all three.** Grief can harden, soften (kinder and warmer after a loss) or close someone off (withdrawn), drawn by seed and each person's nature.

### How a loss can change someone (15 December 2026)

When word of a death comes, the seed and each person’s warmth, nerves and ease with people shape how they change. The first shock and the way a family mourns still have their own rules.

- Someone who hardens feels less of the next shock.
- Someone who softens is quicker to warm to a visitor or a friendly word. They may offer comfort, ask how someone is or call on the family.
- Someone who closes off starts fewer chats, turns down more invitations and stays home more often.

The change can show in a greeting. It fades a step at a time at the person’s own pace. Another loss can deepen it. The same rules apply to the player, who still chooses what to say and where to go. Only `profile` shows the strength and time left.

Tests checked the odds across 400 seeds, all three ways of changing, how they fade, saves and bad saves. A replay caught a greeting changing after the player picked it. The menu and the spoken line now agree. I checked the profile against a seed-28 save. All 18 scripts matched after I recorded the new greetings in seed 15 calling, seed 28 talking and seed 42 the culprit taken. I read the funeral through. The family still gathers and the story keeps Pablo’s burial.

`go vet ./...`, `go test -p 1 -timeout=90m ./...` and the word catalog check passed. Both smoke runs kept `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

**Earlier checks at version 248**

Two things the first full run found:
- `TestADeathHitsEachPersonDifferently` failed. Only raw grievers still looked low at nine on the morning the body was found, because a shared breakfast had cheered the rest. Grief now weighs at every meal on the day a death comes to light, and comes and goes from the next day.
- `TestEverySeedIsSolvable` failed on seeds 64 and 252, where the crime waited until the third evening. The culprit never walked over to anything. They took the weapon only if it was within reach, and inside the victim's home they waited, assuming they were beside them. Now breakfast leaves people by the larder, so on seed 64 the weapon was out of reach, and on seed 252 the victim was across the room. From 248 the culprit goes over to the weapon, and to the victim inside their home (`crime.go`). Both crimes are back on the first evening.

Printouts: in town-28-talking, Samuel Kim now eats at his own time, so the player finds him at the open pantry while the rest of his family stand by. In four town-42 printouts, Lina Rossi and Luis Moreau answer the worker's news “Hm. These things pass.” instead of “That's a shame.”, because the morning's meals went differently. The other five are unchanged.

Checks: `go test -timeout 60m ./...` passed (simulation 1862 s). `TestEverySeedIsSolvable` passes all 300 seeds, with none drawn again. `bash scripts/check-phase-0.sh` passed, smoke hash `60261db1…96b5` both runs. All ten printouts were replayed and read after the fixes: town-11-ordinary-day, town-15-calling, town-28-overhearing, town-28-talking, town-42-asking, town-42-base-game, town-42-magic-and-mystery, town-42-magic, town-42-watching, town-42-with-mod.

## Many kinds of egg (version 249, 9 December 2026)

Each town's coop keeps three of six animals, and each egg holds one of twenty cooked dishes, named for it (“meatball egg”, “lamb stew egg”). The eggs are laid like with like. Eating no longer says “the a hamburger”. Details are in [food-and-sleep.md](food-and-sleep.md#many-kinds-of-egg-version-249-9-december-2026) (`egg_kinds.go`).

Printouts: every printout's coop, and the talking printout's pantry, now hold a different mix. So do the menus that walk to and examine each kind. town-11-ordinary-day's closer look at the coop names its animals: “a hen, a pig and a sheep”. Nothing else changes.

Checks: `go test -timeout 60m ./...` passed (simulation 2123 s). `bash scripts/check-phase-0.sh` passed, smoke hash `60261db1…96b5` both runs. All ten printouts were replayed and read: town-11-ordinary-day, town-15-calling, town-28-overhearing, town-28-talking, town-42-asking, town-42-base-game, town-42-magic-and-mystery, town-42-magic, town-42-watching, town-42-with-mod.

## Talking about the eggs (version 250, 9 December 2026)

Step 4 of food and sleep: anyone who has seen the eggs can remark on them (“Isn't it odd, a pig laying a ham egg?”). Each person answers in their own take, drawn from the seed and their nature: a shrug, relish, wonder, unease, or a rare wink at the fourth wall. Details are in [food-and-sleep.md](food-and-sleep.md#step-4--talking-about-the-eggs-version-250-9-december-2026) (`egg_talk.go`).

Printouts:
- Full menus gain the remark as their last line, and nothing is renumbered.
- town-11-ordinary-day now asks Aisha Delacroix about the eggs in the bookshop: “I don't mind a bit. Saves on the cooking.”
- town-15-calling and town-42-watching are unchanged.

Checks: `go test -timeout 60m ./...` passed (simulation 2635 s, under load). `bash scripts/check-phase-0.sh` passed, smoke hash `60261db1…96b5` both runs. All ten printouts were replayed and read: town-11-ordinary-day, town-15-calling, town-28-overhearing, town-28-talking, town-42-asking, town-42-base-game, town-42-magic-and-mystery, town-42-magic, town-42-watching, town-42-with-mod.

## Night (version 251, 9 December 2026)

Step 5 of food and sleep, built before hunger. Everyone goes home and sleeps at their own time, following their breakfast habit. Asleep, they see and hear nothing and can't be talked to; a knock or a thud wakes a light sleeper. The owner chose this when asked. The player is asleep while sleeping too. Details are in [food-and-sleep.md](food-and-sleep.md#step-5--night-version-251-9-december-2026) (`night.go`).

Printouts:
- town-28-overhearing ends in the bookshop: Leila Kowalski, an early riser, is at work there by the time the player looks for her, and is accused there.
- The other nine are unchanged. Sleeping townsfolk are indoors, out of the player's sight.

Open:
- In town-11-ordinary-day the clerk and guest still sit at the table at two in the morning. The older street cast don't sleep yet. (Resolved at version 253: they have homes.)

Checks: `go test -timeout 60m ./...` passed (simulation 2137 s). `TestEverySeedIsSolvable` passes all 300 seeds. `bash scripts/check-phase-0.sh` passed, smoke hash `60261db1…96b5` both runs. All ten printouts were replayed and read: town-11-ordinary-day, town-15-calling, town-28-overhearing, town-28-talking, town-42-asking, town-42-base-game, town-42-magic-and-mystery, town-42-magic, town-42-watching, town-42-with-mod.

## Hunger (version 252, 9 December 2026)

Step 6 of food and sleep. Waking without having eaten since last waking, or a whole day awake without a meal, makes someone hungry: they tire sooner and are weaker until they eat. The player feels “You're hungry.” Townsfolk who haven't eaten since waking have supper at home in the evening. Details are in [food-and-sleep.md](food-and-sleep.md#step-6--hunger-version-252-9-december-2026) (`hunger.go`).

Printouts:
- Seven gain “You're hungry.”
- town-42-asking now has the player eat a meatball egg the evening before; hungry, they couldn't lift the marble bookend.

Checks: `go test -timeout 60m ./...` passed (simulation 2165 s). `TestEverySeedIsSolvable` passes all 300 seeds. `bash scripts/check-phase-0.sh` passed, smoke hash `60261db1…96b5` both runs. All ten printouts were replayed and read: town-11-ordinary-day, town-15-calling, town-28-overhearing, town-28-talking, town-42-asking, town-42-base-game, town-42-magic-and-mystery, town-42-magic, town-42-watching, town-42-with-mod.

## Homes for the street cast (version 253, 10 December 2026)

Step 7 of food and sleep, the owner's decision of 10 December: the workplace's staff and the guest and the clerk have flats on the street, and eat, sleep and wake like anyone. The staff keep their shifts, and the guest and the clerk walk back to their table after breakfast. Details are in [food-and-sleep.md](food-and-sleep.md#step-7--homes-for-the-street-cast-version-253-10-december-2026) (`cast_homes.go`). This resolves the open item above: the clerk and the guest are no longer at the table at two in the morning.

Printouts: seven scripts were changed. Each now waits for the clerk on the second morning, walks north from a body at the street's new far end, or walks over to staff at the shopfront. town-42-asking's ending and town-11's night were rewritten. The prose of every changed printout was updated.

Open: with the longer street, nobody but the player is now near enough to see a victim fall at the far end. Before, the guest and the clerk at the table saw it in 7 of 30 seeds. Details and the test change are in the food-and-sleep plan.

Checks: `go test -timeout 60m ./...` passed (simulation 2650 s). The first run caught tests that assumed every home belonged to the townsfolk, and saves gaining an empty seat field; both were fixed. `TestEverySeedIsSolvable` passes all 300 seeds. All ten printouts were replayed and read: town-11-ordinary-day, town-15-calling, town-28-overhearing, town-28-talking, town-42-asking, town-42-base-game, town-42-magic-and-mystery, town-42-magic, town-42-watching, town-42-with-mod. `bash scripts/check-phase-0.sh` was still running at commit; its result follows with the next step.

Phase 0 for 253: `scripts/check-phase-0.sh` passes (simulation 2390 s), with smoke hash 60261db1…96b5 on both runs.

## The owner's answers (14 December 2026)

- **"hi NAME" to someone who knows you:** refused. You don't say "nice to meet you" to someone you already know, unless you've forgotten them.
- **Greetings:** handshakes and other personal greetings, the same for townsperson to townsperson, player to townsperson, and player to player.
- **A known townsperson walking past during a wait:** the wait carries on, but the player sees what happens while waiting, as it happens, so nothing is missed.
- **Grief both ways:** it can harden someone, soften them, or close them off.

### B5 built, 18 December 2026

The introduction check and the three responses to loss already existed. People now offer a hand or a personal hello through the same conversation choices. Knowing a partner, friend or regular does not depend on having logged a formal introduction. An offered hand can get a wave instead.

A passing friend no longer stops a wait. The passing line goes into that minute’s news. A direct approach with something to say can still interrupt. On the regulars sweep the player and residents alike remember familiar people actually in sight. Hearing through a wall does not count as seeing someone.

The focused short tests cover approaches from near and far, introductions, responses to loss and their duration. Two older wait checks expected a pause for a passing friend. Both now check the owner’s December answer.
