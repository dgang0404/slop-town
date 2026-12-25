# The master design, checked against the plans

**Read with the date in mind (24 December 2026):** the table below is as of 16 December. Much it calls planned or a gap has been built since (money, effort, tone, shadow sides, wild animals in the base town, the notebook), the Godot client and the journal were dropped, and the AI adapters come before the store release (answer 1 below). For what's built now, read [the roadmap](roadmap.md).

Written 16 December 2026, at the owner's request, after an earlier check (15 December) was given only in conversation and lost. This page is the record: every section of the [master design](../design/Slop_Town_Master_Design_Revised_v7.docx), where it stands, and the gaps with the owner's answers. Update it when a gap is settled or an item is built.

What the words in the "Where it stands" column mean:

- **Built**: in the game now.
- **Planned**: a plan and a place in the [roadmap](roadmap.md).
- **Pack**: belongs in a pack, not the base game ([mods](mods.md)).
- **Dropped**: the owner decided not to build it.
- **Thin**: there's a plan or roadmap line, but not enough detail to start from.
- **Gap**: no plan at all. Each gap is numbered in "Gaps to decide" below.

## Section by section

| § | Design topic | Where it stands |
| --- | --- | --- |
| 1–2 | The simulation is the game; the AI is optional; nobody waits for you | Built, and the rule for everything ([AGENTS.md](../../AGENTS.md)) |
| 2.3 | Content limits: no animal cruelty, adults only for sexual content | Built as a rule; the 18+ packs are a separate download with an age warning (adult packs, memory 14–15 Dec) |
| 3.1–3.2 | Three systems: simulation, optional AI, the fallback that needs no AI | Simulation and fallback built; the AI part is G8 |
| 3.3 | AI write-back: proposals checked, accepted ones recorded and replayed | Thin: G8 is one line. Gap 1 |
| 3.4 | Technology | Built in Go, not C# ([decision 0001](../decisions/0001-go-simulation.md)); Go held at 1.27.4 |
| 3.5 | Clients only consume the simulation's contract | Built: the terminal and `slopview` both read the simulation |
| 4 | Memory tiers (4 GB with no AI, 8 GB as the main target) | Gap 2: G2 measures turn time but not memory |
| 4.1 | Level of detail: near people full, far people cheaper | Planned: A18 ([big town](big-town.md)) |
| 5 | Developing on Lubuntu | Built ([phase 0](phase-0.md)) |
| 6.1–6.2 | Seeds, separate random streams, the town generated together | Built |
| 6.3 | Generation records: "why does this exist?" | Thin: partly in [procedural towns](procedural-towns.md); no "why" query for developers. Part of gap 8 |
| 6.4 | Ordinary people matter | Built |
| 7.1–7.2 | One grid; town, district, street, building, floor, room | Built for streets, buildings and rooms. Districts are A18. Buildings with several floors: gap 13 |
| 7.3–7.4 | Where objects can be; moving through the town | Built |
| 7.5 | Three views: text, scene picture, grid | Text built; the grid is the text map, `slopview` and C4; scene pictures dropped |
| 7.6 | Senses: sight, sound, smell, touch, gated by dark and noise | Built |
| 7.7 | Moving by text commands, pathfinding, "where am I" | Built |
| 7.8 (first) | Aiming at an exact square | Built in the grid and `slopview` ([tile view](tile-view.md)) |
| 7.8 (second) | Generated scene pictures | Dropped (owner, 15 Dec) |
| 7.9 | Long actions take time and can be interrupted | Built |
| 7.10 | Scrollback as the record, pictures inline | Scrollback built; the terminal is the real journal (owner, 12 Dec). Pictures dropped; the game window is planned (C5b) |
| 8 | The clock, day and night, weather, seasons, festivals and market days | Clock, weather and seasons built. Festivals and market days planned (A7, [town calendar](town-calendar.md)). Weather with consequences is the harsh weather pack |
| 8 | Optional world-ending or world-changing conditions | Gap 12 |
| 9.1–9.3 | What each person has; personality, feeling, expression; feelings with inertia | Built ([stats](stats.md), [inner life](inner-life.md), [group talk and feelings](group-talk-feelings.md)); mood words alongside |
| 9.4 | Needs: food, sleep, safety, company, money, shelter | Food and sleep planned (A13); money planned ([money](money.md)) |
| 9.5 | People change jobs, move house, give up goals | Changing jobs is A5. Moving house: gap 11 |
| 9.6 | Money, law, reputation, theft, being barred from shops | Law built ([law and combat](law-and-combat.md)); reputation built per person; money planned. Being barred from a shop: gap 11 |
| 9.7 | People rearranging their surroundings | Planned: D7 ([clothes and furniture](clothes-and-furniture.md)) |
| 10 | Relationships: one-way, milestones, going on without you | Built in part; the rest is B8 ([relationships](relationships.md)) |
| 11.1–11.3 | Notebooks; fact against what was seen, heard, believed; memories fading | Built |
| 11.4 | Developers can see a notebook as it was on a past day | Gap 8 |
| 11.5 | What the AI may look up (RAG), in order: who the person is, how they feel, their tie to the player, recent talk, past experiences, long-term memories, world events | Gap 1: not in any plan |
| 12.1–12.2 | One way to resolve every action; the command words | Built |
| 12.3 | Effort from 1 to 10 ("push hard", "search thoroughly") | Gap 3: not built, not planned |
| 12.4 | Things offer what can be done with them | Built |
| 12.5 | Degrees of success: badly wrong, failure, partly, success, strong success | Gap 3: outcomes are yes or no today |
| 12.6 | Combat in turns on the grid, witnesses, injuries | Built ([law and combat](law-and-combat.md)); fighting as a choice is A14 |
| 13 | Making the player: background, reason for being in town | Gap 10: difficulty sets where you live; no chosen background or reason |
| 13 | Death and failure | Decided: no deaths in base fights; the law always wins |
| 13.1 | Personality levels | Built as five traits with both ends strong ([stats](stats.md)) |
| 13.2 | A hidden purpose for each seed, fair to find | The mystery is built, and so are four more kinds (A19, [hidden purposes](hidden-purposes.md)) |
| 13.3 | Difficulty | Built ([difficulty](difficulty.md)) |
| 13.4 | Getting better by doing | Built for the stats and work; more with jobs (A5) |
| 14.1–14.4 | The lexicon in layers; size targets (3,000–10,000 entries early) | Built as the word catalog; the words push grows it |
| 14.5 | Research sources (WordNet and others) | Planned: E2 |
| 14.6 | Dialogue from what a person knows, lies included | Built |
| 14.7 | The parser: pronouns, short forms, "I don't understand" with suggestions | Built |
| 14.8 | Choosing an intention and a tone in conversation | Thin: talk choices are built, but there's no tone to pick. Gap 4 |
| 14.9 | Off-screen conversations as exchanges, not words | Built |
| 15 | Blends of feel (cozy with spooky, 30% this and 70% that) | Gap 5: today a town has one setting and one flavour |
| 15 | Content settings: maturity, violence, horror strength | Thin: the adult packs have an age warning. Gap 5 |
| 16.1, 16.2, 16.4 | The opportunity generator, pivotal scenes, the Storyteller | Dropped (owner, 15 Dec) |
| 16.3 | Hidden magic, never announced | Pack: the magical mod (once hedge magic) |
| 16.5 | Leads and open threads | Built in part (the mystery's leads, the journal); story pulls are roadmap step 10 |
| 16.6 | Telekinesis that obeys weight and physics | Pack: for a magic pack, using A8's shared systems |
| 17 | The Book: narrator, chapters, journal, exporting the story | Last priority (owner, 12 Dec: the terminal is the journal). Export: gap 9 |
| 18–19 | Events and reactions; rules engine; rumours that spread and change | Built |
| 20 | Objects with histories and owners | Planned: richer words step 3 (histories for objects), [materials](materials.md) |
| 20.1 | Every object weighs something; carrying by strength and load | Planned: [materials](materials.md), A8 |
| 20.2 | Ordinary objects remember nothing; rare magic objects may | Pack: the rule holds now; memory-bearing objects belong to a magic pack |
| 21 | Notes on where the two sources differed | Background only |
| 22 | Saves, migrations, packs with versions | Built; old saves are dropped after law and combat (agreed 10 Dec) |
| 22 | Developer tools: timeline scrubber, notebook by date, cause chains, "simulate N days" | Thin: `-trace`, `profile`, `balance` and the marked printouts exist. Gap 8 |
| 22, 44 | Branching saves ("what if"): new saves from an earlier point | Gap 7 |
| 23, 34, 50 | The roadmaps | Replaced by our [roadmap](roadmap.md); the phase list is compared below |
| 24 | Open questions | Answered in the plans, except the ones in gaps 6 and 13 |
| 25 | Security: player text is data, a notice before cloud AI, keys kept out of saves, wiping the AI log | AI parts: gap 1. Packs as data with no code: planned (G10) |
| 26.1 | Onboarding | Planned: a strong default mentor on easy (B3) |
| 26.2 | Accessibility: screen reader, keyboard only, text size and contrast, narration length, warning about or skipping intense scenes | Screen reader and Up/Down + Enter built. Font choice is C6. Narration length and skipping intense scenes: gap 5 |
| 27 | The proof-of-concept slice | Built, and far past it |
| Appendix A–D | The loop, the data model, decisions, glossary | Built; the owner wants an ERD when the database is done |
| 28 | Combat and magic rare and optional; good endings without them | Built as a rule |
| 29 | Plants: growing unseen, watering, harvest | Built (the planter) and planned (A15, [growing](growing.md)) |
| 29 | Trampling, seeds as objects that spread, animals eating plants | Gap 14: not in [growing](growing.md) |
| 30 | Animals with their own natures; persona files for a few | Pets planned ([pets](pets.md)); wild animals only in packs (birdwatching, hunting). Gap 14 |
| 31 | The town's economy: households, wages, prices, shortages that change decisions | Planned ([money](money.md), [supply chains](supply-chains.md)) |
| 32 | Systems joined only through events | Built as a rule |
| 33 | Commands: water, weed, plant, harvest, buy, sell, trade | Built in part; the rest come with growing and money |
| 35–36 | Decisions; "save spamming" means a simple rewind | Built: "turn back time" |
| 37 | Rewind: back and forward, a short history | Built (back); forward/redo: gap 7 |
| 38 | The narrative engine: threads, scene packets, every claim backed by a fact | Built in part ([narration engine](narration-engine.md)); fact checking for AI words is gap 1 |
| 39 | The 100-playthrough campaign | Thin: G9 is one line. Gap 6 |
| 40 | Enneagram and MBTI as inspiration; the seven shadow tendencies (the Narcissist, the Victim, the Controller, the Criticizer, the Splitter, the Drama Queen, the Gaslighter); a third framework not yet named | Gap 6: none of it is planned; personality is the five traits |
| 41 | Personality changing slowly with experience | Built (drift) |
| 42 | No fixed main cast; anyone can become important | Built as a rule; several stories at once in big towns (memory, 14 Dec) |
| 43 | The world's history apart from what the player knows; finding out later | Built: testimony, rumours, confiding by trust |
| 45 | Deferred narrative work | Done in the narration engine |
| 46–48 | Hidden numbers, automatic seeing, people who owe the player nothing | Built |
| 49 | Safeguards: state hashing, integrity checks, fault injection, a dependency registry | Built in part (state hashes, replay checks). Gap 8 |
| 50 | Phase 9: a Godot client | Gap 15 |

## The design's phases, against our roadmap

| Phase | What | Where it went |
| --- | --- | --- |
| 0–7 | Foundations through stories and talk | Built: [phase 0](phase-0.md) to [phase 7](phase-7.md) |
| 8 | The expanded observatory, and the 100-town campaign | G9; the observatory is gap 8 |
| 9 | A Godot game client | Gap 15 |
| 10 | Optional AI adapters | G8, after the store release; gap 1 |
| 11 | The modding kit and release | G3, G4, G5, G10, and [release and tools](release-and-tools.md) |

## Gaps to decide

Each has a suggested home. The owner's answers go under "The owner's answers".

1. **The AI plan** (3.3, 11.5, 25, 38.5). G8 is one line. It needs its own plan: proposals checked by the simulation, accepted ones saved and replayed, what the AI may look up and in what order, the warning before cloud use, keys kept outside saves, wiping the AI log, and testing with a fake model. Suggested: write the plan now, build it after the store release as G8 says.
2. **A memory budget** (4). A test that the largest town fits in 4 GB with no AI, next to the turn-time test. Suggested: add to G2.
3. **Effort and degrees of success** (12.3, 12.5). Saying how hard you try ("push hard", "search carefully"), and results between yes and no. Suggested: with jobs (A5), since work tasks are where they'd show first.
4. **Tone in conversation** (14.8). Picking how you say something (gently, bluntly, teasing) as well as what. Suggested: with group talk's last parts (B6).
5. **Blends and content settings** (15, 26.2). Mixing a town's feel by amounts, setting how strong scary or violent things get, and warning about or skipping intense scenes. Suggested: in the new-game menu (G1).
6. **Shadow tendencies and the personality frameworks** (40). The seven harmful patterns as graded tendencies, with Enneagram and MBTI as inspiration. The third framework was never named. Suggested: owner to decide whether to build it, and when.
7. **Branching saves and redo** (37, 44). A new save from an earlier moment, and "forward" after turning back time. Suggested: after the store release.
8. **The developer observatory** (6.3, 11.4, 22, 49). Seeing a notebook as it was on a past day, the chain of causes behind an event, "why does this exist?", and a headless "run N days". Suggested: before the campaign (G9), which needs it.
9. **Exporting the story** (17). The whole playthrough saved as a story to read. Suggested: last priority, with the journal work.
10. **Who the player is** (13). A background and a reason for being in town (new arrival, returning home, passing through), chosen or seeded. Suggested: in the new-game menu (G1).
11. **Moving house and being barred** (9.5, 9.6). Townsfolk who move home, and shops that refuse someone. Suggested: moving with lives that move on (A11); being barred with jobs or the law.
12. **World-changing conditions** (8). A flood or a hard winter that changes the town for good. Suggested: the harsh weather pack.
13. **Buildings with floors** (7.1). Upstairs rooms, flats above shops, stairs. Suggested: with varied layouts (roadmap step 2).
14. **Plants and animals in the base game** (29, 30). Trampling, seeds that spread, animals that eat gardens, wild animals in the base town. Suggested: with growing (A15) and pets (D3).
15. **A graphical client** (50, phase 9). The design said Godot. Today's plan is the terminal, the game window and `slopview`. Suggested: owner to decide whether Godot is still wanted.

## The owner's answers (16 December 2026)

Step numbers are those of the roadmap's numbered order as of 16 December 2026, evening.

1. **The AI plan:** plan it now and build it **before** the store release, not after. The plan is [AI adapters](ai-adapters.md); G8 moves before the release.
2. **Memory:** no fixed limit. Big towns need more than small ones, and the player chooses the size. Keep the game efficient. G2 notes memory use beside turn time, for information, with no limit to fail.
3. **Effort and degrees of success:** with jobs (roadmap step 6).
4. **Tone in conversation:** with the words push (roadmap step 4).
5. **Blends and content settings:** dropped. Packs and bundles already let players mix a town's feel, and anyone can make their own.
6. **Shadow tendencies:** planned, with the words push (roadmap step 4), so the new words can show these sides of people. Graded tendencies, never a diagnosis; Enneagram and MBTI only as inspiration. The third framework stays unnamed until the owner finds it. Planned in [shadow sides](shadow-sides.md).
7. **Branching saves and redo:** dropped. Turning back time is enough.
8. **Developer tools:** yes, and with them **technical documentation** and **an in-depth game guide** (new roadmap items G11 and G12). The tools come before the campaign (G9), which needs them.
9. **Exporting the story:** dropped.
10. **Who the player is:** a background and a reason for being in town, chosen in the new-game menu or left to the seed (G1).
11. **Moving house and being barred:** planned. Moving house with lives that move on (A11); being barred with jobs (A5) and the law.
12. **Lasting changes to the town:** planned, in the harsh weather pack.
13. **Buildings with floors:** with varied layouts (roadmap step 2).
14. **Plants and wild animals in the base game:** planned. Trampling, seeds that spread and animals eating gardens with growing (A15); wild animals in the base town with pets (D3).
15. **A Godot client:** dropped. The clients are the terminal, the game window and `slopview`.
