# Bug collecting

Owner request, 14 December 2026: **in the base game.** The first two steps are built. A gentle hobby like the others ([hobbies and play](hobbies-and-play.md)), for the player and the townsfolk alike.

## What it would be

- **Seeded bugs.** Each town has its own creatures, drawn by the seed from a long list in the word database: beetles, butterflies, moths, bees, crickets, ladybirds, dragonflies, snails, spiders and the like, each with a few seeded details (colour, markings, size, how it moves) so no two towns' collections match. Real, ordinary creatures, with names a pack can add to.
- **Where and when.** What's about depends on the place (planters, gardens, the sports field, the edge of town, under stones), the season, the time of day and the weather ([richer words](richer-words.md), step 1, and the sun, step 6): moths at dusk, butterflies on warm still afternoons, nothing much in rain or frost. Some are common, some rare, and a rare one is a story.
- **Finding and catching.** Search or look closely somewhere likely; perception and patience help, and a hidden skill grows with practice. Catching takes a net or a jar, bought in a shop ([money](money.md)), and can fail; coordination helps. Everything is a numbered choice, reachable with Up, Down and Enter.
- **Keeping or letting go.** A catch can be kept in a jar for a while, drawn and noted, then let go; or, by the player's choice, kept in a collection at home. The words describe each one in a seeded line or two (the things to read, [richer words](richer-words.md)).
- **Showing it.** A good collection or a rare find can be shown to a friend, the school or the museum, and talked about. A town with a museum may hold a yearly show (hobbies and play's occasions).
- **Townsfolk too.** Children and curious townsfolk collect by their nature and the seed, swap finds, boast about a rare one and tell you where they saw it. Same rules as the player.
- **Sound.** Crickets and bees are part of the ambient sound ([sound](sound.md)).

## The owner's answers (14 December 2026)

1. **Keeping is the player's choice**: let go, keep for a while, or keep for good.
2. **After money.**

## Steps (proposed 14 December 2026)

Each step is played in a large town and a village, with a printout read through.

1. **Seeded bugs and looking for them.**
   - The word database gets a list of ordinary creatures. Each has a kind (beetle, moth, butterfly, bee, snail, spider, cricket, ladybird, dragonfly, woodlouse and so on), where it lives (planters and gardens, the sports field, walls and stones, the street), when it's about (day, dusk, night), its seasons and how rare it is.
   - Each town gets a seeded share of the list, each with a seeded detail (colour or marking) from a list.
   - `look for bugs`, wherever you are, takes a few minutes. What's about depends on the place, the season, the time of day and the weather: nothing much in rain, snow or frost.
   - Being curious and patient helps. A hidden skill grows with each search, like the other hobbies.
   - A find is described in a seeded line and noted in the journal. A first find of a kind is a discovery.
   - Townsfolk who are curious, children most of all, look for bugs on their outings by the same rules, and are seen doing it.
2. **Catching and keeping.**
   - A net and a jar come from a shop for money.
   - Catching can fail; deft hands help.
   - The catch can be let go, kept in the jar for a while, or kept for good in a collection at home, as the player chooses.
3. **Showing and telling.**
   - Showing a find to a friend, the school or the museum.
   - Townsfolk boast of a rare find, swap and tell you where they saw one.
   - A yearly show where there's a museum.
4. **Sound**: crickets and bees in the ambience, with the sound work.

## Step 1: seeded bugs and looking for them (14 December 2026)

`bugs.go`, with the word list in `bugs.sql` (43 ordinary creatures and 12 details).
- **The town's own.** A town the player sized, on town time, gets a seeded 26 to 34 of the creatures, each with a seeded detail ("a glossy field grasshopper"). It's saved with the town.
- **Looking.** Out of doors, `look for bugs` spends a minute looking where you stand: in the planter if one is in reach, in the grass on the sports field, or along the foot of the wall anywhere else on a street. It's in the menu out of doors.
  - **What's about.** It depends on the place, the season and the time of day: day, dusk (the evening) or night. In rain or snow, only the woodlice, snails, earwigs and centipedes are out.
  - **Nothing about.** When nothing is about there at all, you're told so: "Nothing seems to be about there at this time of year, or in this weather."
- **Finding.** Sharp eyes, a curious nature and a hidden skill help. The skill grows a step every seeded 4 to 8 looks, up to 10. Common creatures turn up three times as often as rare ones.
  - A find reads "You find a glossy field grasshopper in the grass."
  - The first of each kind adds "You've never found one before."
- **How people feel about bugs** (the owner, 14 December 2026: "some npc should love bugs some should care and other bugs creep them out"). Everyone, the player too, loves bugs, doesn't mind them, or is creeped out by them. It comes from the seed, leaned by their nature: curious people lean toward loving them, focused ones toward being creeped out, and children more often love them. It's worked out, never stored. Each end has its strength:
  - **Loving them**, they have the patience: their skill grows a step two looks sooner. A find adds "You could watch it for hours." A first find of a kind, or a rare one, pleases them.
  - **Creeped out**, they're quick to spot one, a head start of 10 in 100, if they look at all. A find adds "Your skin crawls, and you take a step back."
  - Not minding them, they look like anyone else.
- **Townsfolk.** Those who love bugs, on an outing to the sports field, look for them one minute in twelve, by the same rules. The creeped-out never go looking.
- `TestLookingForBugs` (seed 42, large town):
  - the share is the same for the same seed;
  - looking indoors is turned away;
  - over the summer's dry daytimes on the field, 4204 looks found the field grasshopper 596 times, the common blue 372 and the rare azure damselfly 201, each first find said once;
  - skill reached 10;
  - in the rain only the wet-weather creatures were about;
  - the player's feeling was in the words of every find;
  - of 155 townsfolk, 51 love bugs, 64 don't mind them and 40 are creeped out;
  - someone who loves bugs looked for them on the field, and someone creeped out never did;
  - the save restored.

  Passed.
- Played live on seed 42 (a large town, the first day of spring, in the rain): by the planter and on the field, nothing was about, and the game said so.

Catching, keeping and onlookers are covered below. The journal line is out of scope.

Checks (14 December 2026), with bug collecting, several stories, the quotes taken out, the eleven new plays and the map's name tags together: the full suite passed (simulation 3741s). Three tests that expected a Shakespeare quote were changed to expect none, and pass. The smoke hash was unchanged. Eighteen printouts changed, read through and recorded again: the map numbers and "Who's who" lines, no quotes, "look for bugs" in the menu, new chapter names, and people and seeded moments moved by the new story events.

## The bug collector's pack (owner request, 14 December 2026)

"We should have over 10,000 bugs with the scientific names and facts in the bug mod/pack."
- **A pack, not the base game.** The base game keeps its 43 common creatures. The pack adds more than 10,000 real species: insects, spiders, woodlice and other small creatures. Each has:
  - its common name and scientific name, such as the seven-spot ladybird, *Coccinella septempunctata*;
  - a fact or two;
  - where it lives, when it's about, its seasons and how rare it is, as the base list has.
- **Facts come from an open source, not made up.** Ten thousand facts can't be written by hand and checked one by one, and wrong facts about real animals would be worse than none. They have to come from an open data source whose licence lets the pack be shared alongside GPL-3.0. Candidates:
  - species lists with scientific names, such as the Catalogue of Life or GBIF;
  - encyclopedia summaries for the facts, where the licence allows.
  
  The pack credits its sources, as the WordNet words are credited.
- **Fitting the place.** Species are tagged by region and habitat, so a harbour town's sea shore has sea slaters and a colony's gardens have whatever its world brings. A pack can add an imagined world's creatures in the same form.
- **What the player sees:**
  - the common name first, with the scientific name in the collection;
  - a fact told on a first find, or when someone who loves bugs talks about one;
  - a book of the collection, with how many species there are to find.

**Sources (14 December 2026),** by [everything free and open](../decisions/0004-free-and-open-content.md):
- names from the Catalogue of Life (CC BY 4.0) and Wikidata (CC0);
- where and when from GBIF's CC0 and CC BY datasets only, with the CC BY-NC ones, such as iNaturalist's, left out;
- facts as our own sentences built from Wikidata's statements (CC0);
- Wikipedia summaries (CC BY-SA 4.0) only with credit, checked by hand.

## Step 2, catching and keeping

Shops sell a bug net and a bug jar at their usual counter. Either lets you try to catch a recent find where you saw it. Coordination, practice and current needs enter the check. Use Spend some time or type `bugs catch`, `bugs let go`, `bugs keep for a while` with a jar, or `bugs keep for good` at home. At home `bugs collection` lists the kinds kept. The player decides when to release a catch. People in sight can notice the search, attempt, jar or release. Collectors can shop for equipment, search on walks or at the field, and choose what to keep.

Played seed 42 in the terminal with saves. The village shop charged 3 chits for the jar and 9 for the net. The large town charged 2 and 7. Both fields were quiet. Along the walls I caught a bright pill woodlouse and a pale black garden ant. Reopened both games in Chrome at 375 and 1300 pixels, used the page buttons to keep each temporarily, then returned to the terminal to release the ant and keep the woodlouse at home. Reopening the village showed the woodlouse in the collection. No real screen reader tried.

Two four-day towns initially had finds but no catch attempts. The finders often lacked equipment. After adding shopping trips, five unattended days in town 42 produced eight attempts, three misses and five catches. All five went into jars, then two were released and three kept for good.

Catalog rebuild and check, build, vet and short tests for simulation, lexicon and the terminal passed on the final run. Tests cover both kinds of actor, misses, equipment, planning without mutation, releasing, keeping and restoring. One earlier package run failed TestTownsfolkCallOnTheBereaved on seed 4 with an invalid cricket skill on the laying coop. The restore failure did not recur in twelve isolated runs of that seed, the original test or the unchanged package rerun. Cause unresolved.

## Step 11 species pack, owner decisions

When no English common name is verified, use the scientific name and a verified group where known. Never invent a common name.

A documented country and month are enough to include a species. Leave missing details unknown. Make no claim about habitat or activity hours.

### Offline pack built

Use `-mod bug-collector`. The shipped species table holds 14,501 distinct accepted scientific names matched to Wikidata taxa, with 1,815 English common names. Of these records 7,439 come from Canada and 7,062 from Costa Rica. See [credits and import instructions](../../content/bug-collector/CREDITS.md). Both GBIF datasets and each retained record are CC0. A preliminary GBIF search returned CC0 records from an NC dataset. That dataset is excluded.

The town draws one source country and a seeded sample without replacement. Its four-season calendar uses the record month. Sampling weight is neutral. An observation cannot establish rarity, habitat requirements or hours. The local sample is saved along with the base creatures. No live downloads. A first encounter gives a genus fact and the month and country of a specimen. The home collection lists scientific names. There is no collection book.

Seed 42 in the terminal, then reopened in Chrome at 375 and 1300 pixels. Village and large saves both gave Pristomerus haptinus and Cyclocephala confusa. The first sighting showed a Costa Rican record in May. Five unattended days in a town brought five pack finds and one base creature, a miss, a catch, a stay in a jar and a release. No real screen reader tried.

Four alternating village trials after the tests finished, seed 42, medians without and with the pack. Creating the save took 76 and 125 ms, reopening 36 and 39 ms, and a wait turn including storage 23.52 and 23.79 ms across forty waits per trial. The town snapshot grew from 575,150 to 617,295 bytes with 30 local species. The pack adds about 49 ms on startup here. These are wall times including terminal overhead, not isolated storage benchmarks.

Python importer tests, packcheck, catalog rebuild and check, build, vet and short tests for content, simulation and lexicon passed. The real table was loaded offline. Tests include a synthetic 10,000-entry sample and restore, bad rows, and observation dates and times.

## Fixed as it was merged, 20 December 2026

- A save from before catching still opens.
- Bug nets and jars are on sale at the toyshop, hardware shop, haberdasher's, stationer's, bookshop, post office and pawnshop, or at one other shop where the street has none of these.
- Towns made one after another from the same packs each get their local species. The first town used to empty the list.

## What people keep bugs in (22 December 2026)

Each bug jar a shop puts out has a name of its own, drawn from two slots: how worn it is (old, battered, dented, trusty) and what it is (a jam jar, a biscuit tin, a matchbox, a wooden box, a cigar box…), so one person carries an old biscuit tin and another a battered matchbox (`ware-bug-jar` in `bug_catches.sql`, `ware_names.go`). Underneath it stays a bug jar: shops stock and price it as one, catching knows it, and a command finds it by either name ("buy bug jar", "take tin"). On the map a jar shows empty or with its bug in it, and a bug held in the hand or net shows beside whoever caught it.
