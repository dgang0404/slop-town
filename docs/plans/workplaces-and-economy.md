# Workplaces, services and the town's economy

Owner request, 14 December 2026: "we need more than two workplaces, as many as we can get. The bakery always coming up is a bug. There should be a school and a hospital, a spot for the law enforcement, businesses that help the supply chains stay coordinated, an entire economy, a casino, a fire department. All these places will need multiple workers, and they will need to fit the town's time period and overall vibe, the setting of the town. We most likely need more data in the db, more columns, maybe another reference table or two." Not built yet.

## Where things stand (14 December 2026)

- **Kinds of place.** The catalog has 40 kinds of shop and service (`street_business`), including a school, a doctor's surgery, a post office, a bank and a library. The law has its own table (`law_office`). A large town picks about 15 to 20 of them.
- **The player's workplace is always food.** It's one of five kinds (bakery, bake shop, confectionery, cookhouse, restaurant), with its own tables (`workplace_staff`, `workplace_job`, `workplace_hand`, `workplace_goods`). Everything about it was built around the first test town: the kneading bench, the baker, the porter, the clerk and the second table. That's why the bakery keeps coming up.
- **Missing services:** no hospital, fire station, council or casino, and nothing that coordinates the supply chains.
- **One keeper and helpers.** Each business has one keeper and some helpers, with no roles of their own. A hospital needs doctors, nurses and porters.
- **No setting filter.** The town has a setting (the `setting` pack list: its world and how the street began), but nothing filters the businesses by it, so a medieval town could get a photographer.
- **The schema isn't done.**
  - The catalog has 24 tables ([catalog ERD](../architecture/catalog-erd.md)).
  - The save has 9 ([how a save fits together](../architecture/README.md)).
  - Both will grow with this plan and with the shared systems agreed for mods ([mods work together](mods.md)): materials and condition, recipes, chains with several inputs, and skills.

## What it would be

1. **Setting as reference data.** New catalog tables:
   - `setting`: each era and vibe (say medieval, Victorian, 1950s, present day), with its words.
   - `place_in_setting`: which kinds of place a setting has, each under its own name there. A doctor's surgery is the apothecary's in one setting and a clinic in another. The fire station is a bucket brigade's shed, a fire brigade or a fire station.
   
   The seed picks the setting first, and every list is filtered by it. Packs add settings and names.
2. **Roles for each place.** A `place_role` table: the kind of place, the role, its job name, how many (a seeded least to most), the shift and the station. For example, a hospital might have one or two doctors, two to four nurses, a porter and a cook; a fire station, a chief and firefighters. It replaces the plain keeper-and-helpers, so the keeper becomes one role among several.
3. **New places, each one doing something:**
   - **Hospital or infirmary:** care for the hurt and the ill, and death handled as any town would ([council and care](council-and-care.md)).
   - **Fire station:** answers fires and the damage the shared systems bring ([mods work together](mods.md)).
   - **Council or town hall:** the socialist council ([council and care](council-and-care.md)).
   - **Casino or gaming house:** where the setting allows ([casino](casino.md)).
   - **A goods yard or market hall:** a dispatcher who keeps the supply chains coordinated. They send another carrier when one is held up, and redirect goods when a shop runs short ([supply chains](supply-chains.md)).
   - **Farms and a mill:** farming.
   - **A depot:** transport, in the big towns and cities ([big town](big-town.md)).
4. **Any workplace for the player.** The player starts in any job the town has, by the seed or by choice, not only at a bakery. Each job's tasks come from the job tables, which already exist for the bakery (`work_task`, `task_practice`, `business_task`), filled in for every kind of place. Kneading becomes one task among many.
5. **An economy.** Money already moves as wages, sales, supplies and loans ([money](money.md)). With every place staffed and supplied, the town's economy is these places trading through their chains, with the goods yard keeping them in step.

The tests and printouts use fixed seeds (42 and others), made when the town was a bakery. They stay, but each step re-records them, and new seeds join them to cover other workplaces and settings.

## Places a town is still missing (14 December 2026)

The owner asked which jobs and places a town still lacks. Already planned elsewhere:
- the hospital and the council ([council and care](council-and-care.md));
- the casino ([casino](casino.md));
- the gym, cinema and theatre ([gym and entertainment](gym-and-entertainment.md));
- the newspaper ([town news](town-news.md));
- farms and the mill ([supply chains](supply-chains.md));
- faith buildings ([faith pack](faith-pack.md)).

The rest, grouped by what each would give the town. Each would fit some settings and not others, and be named for its era.
- **Keeping the town running.**
  - Fire station, with firefighters ([mods work together](mods.md): fires and damage).
  - Builder's yard, with builders, a roofer, a glazier, a plumber and an electrician. They mend the damage the shared systems bring ([materials](materials.md)).
  - Refuse collectors and street sweepers.
  - Park keepers and gardeners.
  - Water works and power station, in larger towns.
  - Lamplighters and a town crier, in the historical settings.
- **Health and care.**
  - Dentist's.
  - Care home, with carers.
  - Nursery, with childminders: the town's children need somewhere while their parents work.
  - Undertaker's, for the funerals the town already has.
- **Getting about.**
  - Garage, with mechanics: carts, cars or hover-skiffs, by era.
  - Taxi or carriage stand, with drivers.
  - Bus or tram depot, with drivers and conductors ([big town](big-town.md): transport).
  - Station, with porters and a stationmaster, which fits the railway junction flavour.
- **Food from the source.**
  - Dairy.
  - General store or grocer's.
  - Market hall, with stallholders, which fits the market town flavour.
  - Allotments.
- **Places to stay and gather.**
  - Inn or hotel, with a landlady or landlord, chambermaids and a porter.
  - Laundry or launderette.
  - Village hall, for dances, meetings and jumble sales.
  - Swimming baths.
- **The harbour and the river,** for those flavours: dock workers, a harbourmaster, a boatbuilder, a ferryman and a lighthouse keeper.
- **Work and the law.**
  - Job centre or labour exchange, or a notice board in older settings, for applying for work (step 4).
  - Town hall clerk and registrar: births, marriages and deaths.
  - Magistrates' court, with a magistrate and a clerk, after the law ([law and combat](law-and-combat.md)).
- **The future settings' own:** the colony's seed store, water plant and comms mast, the flood town's pumping station, and the garden town's seed library and repair café.

Each goes in as data: a `street_business` row, its roles in `place_role`, its settings in `place_in_setting`, and its wares if it sells anything. The places that do something (the fire station, the builder's yard, the job centre, the undertaker's) also need the behaviour, one at a time in step 5.

## The owner's answers (14 December 2026)

"We keep on bumping against this bakery stuff."
1. **Order: first.** It's foundation, so it comes before the rest of the Shakespeare work, mentors, finishing the mystery and the newspaper.
2. **Settings: present day, historical and future.** Not one fixed era of each: "this should come from a seed, no hard-coded stuff in this game". The base game lists several eras under each, and the seed picks the town's from the list. Packs add more.
   - **Historical,** for example: a medieval market town, a Tudor town, a Georgian spa town, a Victorian market town, a 1920s town, a 1950s town.
   - **Future,** for example: a near-future colony town, a town rebuilt after the floods, a green town of gardens and solar roofs, a town on a long-haul ship.
   
   Each era says which places it has and what they're called there, and its words.
3. **The player's job, chosen at the start of a new game:** pick a job the town has; let the seed pick one; or start with no job and **apply for one** in play. Applying is open to townsfolk too, by the same rules: someone out of work, or wanting a change, asks at a place that needs hands.

## Steps

Each step keeps the tests and printouts passing, and is played in a large town with a printout read through.
1. **Setting as data.**
   - Part 1: the `setting` and `place_in_setting` tables and the filter, with present day listing every place there is now, so nothing changes in play.
   - Part 2: the historical and future eras, with the seed picking among all of them.
   
   The seed picks the setting, and the town's places, names and words are filtered by it. The ERD is regenerated.
2. **Roles for each place.** `place_role`, with seeded staff numbers. Every place is staffed by its roles.
   Before step 3: [clearing out the early test town](full-town-cleanup.md), steps 1 and 2 (the old-save clean-up, and one way to start a game).
3. **The player's workplace from any place.** The player's own workplace stops being a special food place: it's any place in town, under its roles and tasks. The bakery becomes one kind of place among the rest. This is the big step: the kneading bench, the baker, the porter, the clerk and the second table are taken apart into ordinary roles and tasks. The old test seeds are re-recorded.
4. **Choosing a job at the start, or applying.** The new-game choice, and applying for work in play, for players and townsfolk alike.
5. **New places:** the hospital, the fire station, the council, the casino, the goods yard's dispatcher, farms and a mill, and a depot. Each comes with roles, tasks and what it does in town, one or two at a time.
6. **The economy:** places trading through their chains, with the goods yard keeping them in step.

## Step 1, part 1: setting as data (14 December 2026)

- **New catalog tables** in `internal/storage/lexicon/settings.sql`:
  - `setting`: id, era (present, historical or future) and name.
  - `place_in_setting`: which kinds of place a setting has, with what they and their workers are called there. Empty means the usual words.
- **Present day only, for now.** It's the one setting, and it lists all 40 kinds of place, so nothing changes in play.
- **The seed picks** a new town's setting from the list (`setting_era.go`). Its streets offer only the places that setting has, under its names. The pick is saved (`Town.Setting`), with the places, so a later catalog change doesn't touch a town in progress.
- **Also fixed:** `build.py`, the catalog's build script, now includes `bugs.sql` and `settings.sql`. The bug tables were already in the catalog but missing from the script.
- **The ERD** ([catalog ERD](../architecture/catalog-erd.md)) is now drawn by `scripts/catalog-erd.py` from the catalog's own schema. It shows 26 tables, including the two new ones.

`TestSettingEras`:
- On seed 42, the large town is set in the present day, with all 40 kinds of place.
- With a made-up historical and future setting, across 40 seeds the seed picked each (17 and 23). The historical setting kept only its two places, in its order, and named the pharmacy the apothecary's. The future setting named the smithy the fabricator's.
- An unknown era, or a place the catalog doesn't have, is turned away.

Passed. The smoke hash was unchanged.

Next, part 2: the historical and future eras, several of each, for the seed to pick among.
- **Only eras the whole town fits.** The street businesses are setting-aware now, but the town's other things aren't yet: the street phones, the police station and its officers, letters and the post, money and its coins, and the world lines ("Present day. …"). So part 2 starts with eras those already fit: the 1920s, the 1950s, and the futures (a colony town, a town rebuilt after the floods, a green town of gardens and solar roofs).
- **Each era gets its own world lines,** so the opening tells the era.
- **Medieval, Tudor, Georgian and Victorian come next,** once phones, the law, the post and money take their words from the setting too. For example: a constable or the watch, a messenger, shillings or groats, no phones at all.

## Step 1, part 2: the eras (14 December 2026)

**Six settings in the catalog:**

| Setting | Era | Places | Renamed there, for example |
| --- | --- | --- | --- |
| Present day | present | all 40 | (none) |
| The nineteen-twenties | historical | all 40 | chemist's, ironmonger's |
| The nineteen-fifties | historical | 38 (no chandler or bindery) | chemist's |
| A colony town | future | 29 | hydroponics stall, med bay, mail depot, fabricator's, canteen bar, swap shop |
| A town rebuilt after the floods | future | 36 | salvage yard, swap shop, credit union, mending forge |
| A green town of gardens and solar roofs | future | 37 | market garden stall, tool share, bicycle forge, news board |

- **The pick is the era first, then a setting in it,** so a long list in one era doesn't crowd out the others. Over 30 seeds: 9 present, 10 historical, 11 future.
- **Each era has its own world lines** (two each) **and origin lines.** The older origins (the drovers' road, the market lane, the quarry, the orchard) suit the present day and the historical towns. A pack's line that names no era suits any.
- **A new column pair, `oldest_least` and `oldest_most`:** how long the town's oldest place has stood, a seeded pick. 40 to 120 years for the present day and the historical towns, 5 to 25 for the colony, 8 to 35 for the town rebuilt after the floods, 20 to 70 for the garden town. Reading the openings showed a colony "still counting the days since landing" with a hundred-year-old confectionery, so the age now comes from the setting. The range is saved with the town.

Openings read on seeds 1, 2, 3, 5, 8 and 42 (large). For example, seed 2: "Years from now. A colony town under a pale new sky…" with a boot repair shop and a clothier's, on "the first camp's main track", the confectionery twenty years old. Seed 42's large town is present day.

`TestSettingEras` passes:
- every town's setting is in the catalog;
- its places are exactly the setting's;
- its world line belongs to its era;
- the oldest place's age is in the setting's range;
- all three eras come up.

`TestStreetJobsComeFromCatalogPlaces` accepts a setting's names.

Still modern in every era, until phones, the law, the post and money take their words from the setting: the street phones, the police station, letters, coins, and the world lines' "baker's hours" whatever the workplace bakes.

## Step 1, part 3: flavours within a setting (14 December 2026)

The owner: "let's add a subset of things for this, so it's not just six different ones." Each setting now has several **flavours**, the kind of town it is there, and the seed picks one. Three new catalog tables: `town_flavour`, `flavour_setting` (which settings a flavour suits) and `flavour_place` (its places, in order).

**Thirteen flavours, 36 setting-and-flavour pairs.** Each flavour's places, as the setting has them:
- harbour: fishmonger's, chandler's, pub, brewery
- mill town: haberdasher's, tailor's, carpenter's, pub
- market town: greengrocer's, butcher's, bank, cobbler's
- spa town: tea room, chemist's, florist's, photographer's
- college town: bookshop, library, stationer's, print shop
- mining town: smithy or fabricator's, hardware shop, pub, surgery
- railway junction: post office, newsagent's, watchmaker's, pub
- a town of makers: pottery, jeweller's, upholsterer's, carpenter's
- frontier settlement (colony): parts store, fabricator's, med bay, mail depot
- research station (colony): library, optician's, dispensary, school
- farming town: greengrocer's, vet's, brewery, hardware shop
- salvage town (after the floods): salvage yard, swap shop, mending forge, carpenter's
- riverside: fishmonger's, pub, tea room, florist's

How a flavour works:
- **Its places are sure to be in the town.** They go to the front of the seed's order of kinds (`flavourFirst`), so a harbour has its fishmonger's whatever else it has.
- **A place the setting doesn't have is skipped,** such as the chandler's in a 1950s harbour.
- **It has its own origin lines,** seventeen in all, some only for certain eras. The mill town's chimney and shift bell are for the 1920s and 1950s; in the present day its mill is flats and a café.
- **The town's own flavour line is told first.**
- **Saved with the town:** the flavour and its places.

`TestSettingEras` also checks, over 30 large towns:
- the flavour belongs to the setting;
- every one of its places is in the town;
- the origin is the flavour's own, when there is one.

Ten of the thirteen flavours came up. Openings read on seeds 1, 2, 4, 6, 9 and 11, for example:
- seed 11: "The nineteen-twenties…", with a fishmonger's, a chandler's and a pub, and "Teacup Lane runs down to the quay, and every door smells a little of salt and tar".
- seed 4: a colony with a library, an optician's and a dispensary, and "links the old research domes, and half the town still works on the survey".

The ERD has 29 tables.

**Wider openings.** Each era setting now has four world lines instead of two, for example:
- a colony "under two small moons";
- one "that lives by its seed store and its water ration";
- a 1950s town "where the first television on the street drew a crowd to a front window";
- a town after the floods "where people still keep a boat by the door, just in case".

Flavour world lines come with the richer words.

## Step 2: roles at each place (14 December 2026)

A new catalog table, `place_role` (`roles.sql`): the roles at each of the 40 kinds of place besides its keeper, 69 in all, each with a least and a most. For example:
- doctor's surgery: one or two nurses and a receptionist;
- brewery: cellar hands, and perhaps a dray driver and a brewer;
- school: one to three teachers, and perhaps a teaching assistant, a caretaker and a school cook;
- post office: counter clerks and postal workers;
- pub: barkeeps, and perhaps a cook and a pot washer;
- print shop: compositors and a press hand.

How it works (`roles.go`):
- **The keeper keeps the place's own job.**
- **Helpers take roles.** Once a large town is hired, the seed picks how many of each role, between least and most, and the helpers take them in order. Any more take the first role again.
- **Careers say the role.** Asked what they do, a helper says "nurse at the doctor's surgery", not "doctor at the doctor's surgery" as before.
- **Saved with the town:** the roles list, and each helper's role. A helper hired before there were roles keeps the place's job.

`TestPlaceRoles` (seed 42, large town) passes:
- every helper has a role from their place's list, and their career says it;
- keepers keep the place's job;
- the save restores;
- more roles than helpers is turned away.

The town has 61 helpers in 18 roles, from shop assistants (12) and apprentices (7) to a caretaker, a dray driver and a lens grinder.

Not yet:
- roles with their own hours (a night porter, an early baker);
- roles named for the setting (a colony's med bay has a medic as keeper, but still "nurses");
- roles doing different things at work.

The ERD has 30 tables.
