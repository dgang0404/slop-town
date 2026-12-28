# Workplaces, services and the town's economy

Owner request, 14 December 2026: "we need more than two workplaces, as many as we can get. The workplace always coming up is a bug. There should be a school and a hospital, a spot for the law enforcement, businesses that help the supply chains stay coordinated, an entire economy, a casino, a fire department. All these places will need multiple workers, and they will need to fit the town's time period and overall vibe, the setting of the town. We most likely need more data in the db, more columns, maybe another reference table or two." **Status, 24 December 2026:** steps 1, 2 and 4 are built, and so are step 12's florist and apothecary, fire station and builder's yard, job centre and undertaker's (below); the rest of the new places are in [the roadmap](roadmap.md), step 12.

## Where things stand (14 December 2026)

- **Kinds of place.** The catalog has 40 kinds of shop and service (`street_business`), including a school, a doctor's surgery, a post office, a bank and a library. The law has its own table (`law_office`). A large town picks about 15 to 20 of them.
- **The player's workplace is always food.** It's one of five kinds (workplace, bake shop, confectionery, cookhouse, restaurant), with its own tables (`workplace_staff`, `workplace_job`, `workplace_hand`, `workplace_goods`). Everything about it was built around the first test town: the kneading bench, the worker, the porter, the clerk and the second table. That's why the workplace keeps coming up.
- **Missing services:** no hospital, fire station, council or casino, and nothing that coordinates the supply chains.
- **One keeper and helpers.** Each business has one keeper and some helpers, with no roles of their own. A hospital needs doctors, nurses and porters.
- **No setting filter.** The town has a setting (the `setting` pack list: its world and how the street began), but nothing filters the businesses by it, so a medieval town could get a photographer.
- **The schema isn't done.**
  - The catalog has 24 tables ([catalog ERD](../architecture/catalog-erd.md)).
  - The save has 9 ([how a save fits together](../architecture/README.md)).
  - Both will grow with this plan and with the shared systems agreed for mods ([mods work together](mods.md)): materials and condition, recipes, chains with several inputs, and skills.

## Jobs touch the whole person (owner, 14 December 2026)

Every job and task goes through the same shared systems as the pastimes ([pastimes](pastimes.md), "Every game, task and job touches the whole person"):
- **social energy:** a busy counter drains the introverted and lifts the outgoing; quiet back-room work does the opposite;
- **mood:** from how the day went;
- **tiredness, hunger and the toilet,** with breaks: [one shared rule](body-needs.md) (owner, 18 December 2026);
- **the stats it trains:** strength for the porter, intellect for the clerk, charm at the counter;
- **relationships with colleagues and customers;**
- **money and standing at work;**
- **memories and talk.**

Each job declares what it touches in data, as seeded ranges.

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
   - **A goods yard or market hall:** a dispatcher who keeps the supply chains coordinated. They send another carrier when one is held up, and redirect goods when a shop runs short ([supply chains](supply-chains.md)). Two pieces exist already: townsfolk lending a hand ([streamlining](supply-chains.md#streamlining-14-december-2026)) and the council voting another carrier ([council](council-and-care.md#part-2-meetings-and-decisions-built-20-december-2026)). The dispatcher adds the day-to-day: seeing a held-up round at once and sending someone, and moving goods between shops. **Built, 26 December 2026** ([supply chains](supply-chains.md#the-goods-yard-26-december-2026)).
   - **Farms and a mill:** farming.
   - **A depot:** transport, in the big towns and cities ([big town](big-town.md)).
4. **Any workplace for the player.** The player starts in any job the town has, by the seed or by choice, not only at a workplace. Each job's tasks come from the job tables, which already exist for the workplace (`work_task`, `task_practice`, `business_task`), filled in for every kind of place. Kneading becomes one task among many.
5. **An economy.** Money already moves as wages, sales, supplies and loans ([money](money.md)). With every place staffed and supplied, the town's economy is these places trading through their chains, with the goods yard keeping them in step.

The tests and printouts use fixed seeds (42 and others), made when the town was a workplace. They stay, but each step re-records them, and new seeds join them to cover other workplaces and settings.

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
    - **What it does** (owner, 27 December 2026, by the question tool): check-ups and toothache. A check-up makes toothache less likely. Toothache is a light ailment: eating is no fun, and it makes you a bit grumpy until it's seen to. Nobody loses teeth in fights. Some townsfolk are scared and put it off; somebody going along makes it easier, and brings the two closer.
    - **Built, 27 December 2026** (`teeth.go`, `dentist.sql`): the place, in every big town, with cotton wool from the pharmacy. A tooth starts to ache about once in 45 to 80 days, a third as often after a check-up. Seeing to it is free; a check-up is 1 coin, and one's enough for 30 to 50 days. About one grown-up in four is scared, never the player, who's left to decide that for themselves. They put it off for 6 to 14 days, or go sooner with company: `go to the dentist with NAME` offers, and they say yes or no by a check with charm and friendship in it. Townsfolk ask their own friends by the same rules. `see the dentist` is the visit. A town with no dentist has no toothache.
    - **Tests:** `teeth_test.go`. In a running town, 13 of 88 with a toothache went on their own the first day (most were at work), and 2 of the 32 scared ones went, with a friend. It found that a visit left a save that wouldn't load; the optician's eye test had the same fault. Both are fixed, and `long_action_list_test.go` now catches any action like them.
    - **Full run, 27 December 2026,** with the market hall, stalls, laundry and dentist's together: all 1,230 short simulation tests, the largest town, the commands and the other packages. Two things looked like this computer's memory: a crash at address 0x1000 in the fading of friendships, and one failure of TestSupplyLinksAsData that passed four times alone. TestWhoeverComesAcrossTheBody failed for a real reason, its three-day watch: a death on the third afternoon is told on the fourth morning. It watches four days now, and passes.
    **The owner's answers (27 December 2026, by the question tool):**
    - Check-ups and toothache: a check-up now and then lowers the chance of toothache, a light ailment that makes eating hard and people a bit grumpy until it's seen to. Nobody loses teeth in fights.
    - Some people are scared of going, seeded by person. They put it off, and a friend who goes along makes it easier and brings the two closer.
  - Care home, with carers.
  - Nursery, with childminders: the town's children need somewhere while their parents work.
  - Undertaker's, for the funerals the town already has.
- **Getting about.**
  - Garage, with mechanics: carts, cars or hover-skiffs, by era.
  - Taxi or carriage stand, with drivers. In the future settings, a stand for small flying craft (owner, 27 December 2026; [big town](big-town.md)).
  - Bus or tram depot, with drivers and conductors ([big town](big-town.md): transport).
  - Station, with porters and a stationmaster, which fits the railway junction flavour.
- **Food from the source.**
  - Dairy.
  - General store or grocer's.
  - Market hall, with stallholders, which fits the market town flavour.
    **The owner's answers (27 December 2026, by the question tool):**
    - A few stalls every day, and one market day a week when it fills up and a lot of the town comes.
    - Rent a stall: the player and townsfolk alike sell what they've grown, made or own, for a stall rent.
    - Haggle: offer less, and they counter, until there's a deal or somebody walks away; a roll with charm, and a bad one costs only the chance.
    - Fresh local food in season, cheaper than the shops, and gone when it runs out.
    - Hear the news: it's the busiest place for gossip.
    - Go there on a date, or out with friends.
    - **Built, 27 December 2026, first part** (`market.go`): the hall in every big town, with some odds and ends each day and all of them on the weekly market day, more of everything and far more people then; the town's own crops by the bag, only while they're picked and for less than a shop asks; haggling as in the shops; people telling news there who wouldn't in the street; and dates and friends meeting there. Checked: build, vet, the words, and the market's and nearby short tests. **A stall of your own** (`market_stall.go`): `rent a stall` for the day, a few going on an ordinary day and more on market day; `sell ITEM`, `sell ITEM cheap` or `sell ITEM dear` puts out something of yours; each person passing looks once a day, and a check decides it, by the price, the seller's charm and how much they like them. The keeper minds it, and sells less, while you're away; what's left is kept for you, and `take ITEM` has it back. Townsfolk who grow things bring some on market day by the same rules, and anyone can buy from anyone's stall. **Still to come:** things people have made, once making things is built (step 13).
  - Allotments.
- **Places to stay and gather.**
  - Inn or hotel, with a landlady or landlord, chambermaids and a porter.
    **The owner's answers (27 December 2026, by the question tool):**
    - Who stays: townsfolk with a reason (a row at home, no home but some money, a night away from everyone); couples, for a treat, fading to black; and one or two long-term lodgers who live there and everyone knows. No travellers from outside.
    - A night there: good sleep, better than in a poor home, with breakfast included. A good house is just as good, so it's never a must.
    - Evenings: supper and mild drinks by the fire, card and pub games at the tables, and stories and songs, the player's too, liked more or less.
    - With the clubs pack on, its grown-up inn is a second, separate one.
    - **Built, 27 December 2026** (`inn.go`): five rooms, let until the next morning; lodgers, people at odds at home, people wanting quiet, and couples; a lodger keeps their own home, empty. **Stories and songs** (`fireside.go`): from six, `tell a story` or `sing a song`, once an evening each, by charm and practice; each listener likes it more or less for themselves, a good one is news, and a flat one is held against nobody. The lodgers and some of the town go along, and some take a turn. Checked: build, vet, the words, and the inn's and nearby short tests, 100 passed.
  - Laundry or launderette.
    **The owner's answers (27 December 2026, by the question tool):**
    - Clean and dirty clothes matter: clean ones add 1 to charm checks for the day, and very dirty ones take 1 off until they're washed. The same for townsfolk.
    - Drop clothes off, pay a little, and collect them clean later in the day.
    - Or wash them there yourself, cheaper, and wait on the bench, where whoever else is waiting chats.
    - Or wash them at home at the sink, free: it takes longer, and they need drying.
    - The inns, the hospital and the gym send their washing, so the laundry is part of a supply chain and gives delivery jobs.
    - **Built, 27 December 2026** (`laundry.go`): the place, in every big town. Clothes get dirtier by a day's wear, rain, soil and pets, and most by messy work, each once a day; a look tells when they're very dirty or just washed. `wash my clothes` at home or there, `leave my clothes` there, and `collect my clothes`. Washing that's ready says so. Townsfolk wash theirs by how much they mind, some at home and some at the laundry. Sheets go to the inn, and to the hospital on some days in place of its bandages, and towels to the baths and the boxing gym. Checked: build, vet, the words, and its own tests.
   - Village hall, for dances, meetings and jumble sales. (Built 27 December 2026: the hall and its keeper, the weekly bingo, the weekly dance, the weekly jumble sale and the weekly evening class, with a notice by the door saying when each is next; village_hall.go, hall_dance.go, hall_jumble.go. Meetings of its own are still to come.)
  - Swimming baths. (Built 27 December 2026: swimming.go; see [pastimes](pastimes.md).)
- **The harbour and the river,** for those flavours: dock workers, a harbourmaster, a boatbuilder, a ferryman and a lighthouse keeper.
- **Work and the law.**
  - Job centre or labour exchange, or a notice board in older settings, for applying for work (step 4).
  - Town hall clerk and registrar: births, marriages and deaths.
  - Magistrates' court, with a magistrate and a clerk, after the law ([law and combat](law-and-combat.md)).
- **The future settings' own:** the colony's seed store, water plant and comms mast, the flood town's pumping station, and the garden town's seed library and repair café.

Each goes in as data: a `street_business` row, its roles in `place_role`, its settings in `place_in_setting`, and its wares if it sells anything. The places that do something (the fire station, the builder's yard, the job centre, the undertaker's) also need the behaviour, one at a time in step 5.

## The owner's answers (14 December 2026)

"We keep on bumping against this workplace stuff."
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
3. **The player's workplace from any place.** The player's own workplace stops being a special food place: it's any place in town, under its roles and tasks. The workplace becomes one kind of place among the rest. This is the big step: the kneading bench, the worker, the porter, the clerk and the second table are taken apart into ordinary roles and tasks. The old test seeds are re-recorded.
4. **Choosing a job at the start, or applying.** [Built on jobs](#roadmap-step-6-on-jobs). The new-game choice, and applying for work in play, for players and townsfolk alike.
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

**Bug, 18 December 2026.** Making a town wrote the street list back onto the pack lists it was given. The new-game look makes a town, then the save makes it again from the same lists. The second town saw a changed business list, skipped the setting, and saved with no era. A town made once kept its setting. Making a town now copies the lists first. `TestASecondTownFromTheSamePackKeepsItsSetting` covers it.

**Fixed, 19 December 2026: a pack's shops no longer skip the setting.** A pack that changed the business list, as hedge magic does, made a town with no setting or era. Now the seed picks the setting as usual and the pack's changes go over it: what a pack adds or rewords is in town, what it takes away isn't, and a list it replaces is the whole street. A pack's own places and the flavour's take turns at the front of the street, so a pack the player chose shows up. Hedge magic's opening lines no longer say "Present day", since its towns now have eras. `TestAPackWithShopsKeepsTheSetting` covers three stacked packs and a replaced list.

Still modern in every era, until phones, the law, the post and money take their words from the setting: the street phones, the police station, letters, coins, and the world lines' "worker's hours" whatever the workplace bakes.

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
- roles with their own hours (a night porter, an early worker);
- roles named for the setting (a colony's med bay has a medic as keeper, but still "nurses") — built 23 December 2026, below;
- roles doing different things at work — built since, by `role_work`.

The ERD has 30 tables.

### Checks for steps 1 and 2 (14 December 2026)

- **The full suite passed:** 1,276 tests, the simulation package in 3,864 seconds. The smoke hash is unchanged (`60261db1…96b5`).
- **Three tests were fixed first,** each for a reason in the new towns, not a fault:
  - `TestHelpersAndHandsWorkShifts` now expects a helper's own role ("counter hand at the fishmonger's");
  - `TestBreadChain` picks a seed whose carrier is at work on day one (a carrier's day off means nothing comes, which `TestSupplyChainsBreak` checks);
  - `TestHelpWithAHeldUpDelivery` accepts a keeper who warms by half a step (they clash with the player) or is worn out by company.
- **Seventeen printouts were read and recorded again:** the era and flavour openings, the places on the street, the shops' ages, and places remembered for fast travel. Seed 42's large town is now a present-day harbour, whose first shops are a fishmonger's, a chandler's and a pub.
- **The town map** (`town_map.go`, [travel](travel.md)) went in with this check.

## Standing at work (owner, 14 December 2026)

"In the base game players can't lose their job." Instead, work has standing:
- **Unsatisfactory:** bad things happen to you at work: the worst shifts, the dull tasks, a talking-to from the boss, being passed over.
- **Satisfactory:** an ordinary working life.
- **Beyond satisfactory:** better shifts, trust with the till and the keys, a raise ([money](money.md)), and the chance to teach others ([mentors](mentors.md)).

Standing moves with the choices made at work and the stats that suit the job, for townsfolk and the player alike. Nobody is fired in the base game; a pack can change that.

## How a shift plays (owner, 15 December 2026)

**A shift is short and varied, and the night is yours (owner, 27 December 2026; the details by the question tool).**
- **You pick from a few.** A shift offers more things to do than you need, and you choose which. Leaving some undone is fine.
- **Two mini-games at most** in a shift, never needed: each can be left to the roll.
- **A few talks,** and **one to three supply chain jobs,** in each of which you do one of the three parts: where it comes from, carrying it, or handing it out.
- **The parts change hands every shift.** Everyone who fetches, carries or hands out goods on a chain moves to another part the next day, the player and townsfolk by the same rule, so nobody stands at the same thing day after day.
- **Trained people keep their trade** (a nurse, a smith, a watchmaker), and take a turn carrying now and then.
- **The rest of the shift runs by itself** until something happens, every tick played out, so the day goes by and the evening, when you pick what you do, comes round.

**Built, 27 December 2026** (`chain_parts.go`, `shift_list.go`; words in `chain_parts.sql`).
- **`shift` lists what there is to do,** numbered, and `shift 1` does the first: today's parts of the chains (three at most), a mini-game (two a shift at most), people there you haven't talked to today (three at once), and letting the rest go by. Each is an ordinary command.
- **The three parts** are packing up what's to go, carrying it, and putting out what's come. Each moves one along the crew every day. Most places have one helper, so the two ends also take the carrying in turn: one day the supplier's helper brings it, and the next the shop's own goes to fetch it. The keeper fills in where a helper would have two parts of the same delivery.
- **Packing and putting out are checks,** by care and by being outgoing. Done well there's more to sell, and packed badly there's less.
- **The player is on the rota** at a place with a chain. Left undone, a colleague packs it, and a delivery that was theirs to carry waits a while before it's offered round. Before this, a player's own job never gave them a part.
- Not yet: trained people taking a turn at carrying (the keepers do only where there's nobody else), and townsfolk's own words about whose turn it is.
- Checked by `TestChainPartsChangeHands`, `TestThePlayersPartOfAChain`, `TestAShopFetchesItsDelivery` and `TestAShiftToPickFrom`.

The plan said which jobs a town has and who fills them, not what working one is like. The owner agreed the following.

**Every job is built from a few shared kinds of task.** Each kind has its own words, tools, stats and timing for each job, given as data:

| Kind | For example |
|---|---|
| Making | kneading, brewing, sewing, setting type, mending |
| Serving | the counter, the bar, the reception desk |
| Carrying | deliveries and the post: the [supply chain](supply-chains.md) links |
| Tending | animals, plants, patients, a fire |
| Keeping | the books, a library, the stock, the filing |
| Watching | a guard's or constable's beat, a lifeguard |

With six kinds, the base game can cover hundreds of jobs, and a pack adds a job by adding data. Kneading becomes one making task among the rest (step 3).

**A task can be done three ways,** as the card games already are ([pastimes](pastimes.md)):
1. **Just do it.** Stats and skill settle it by roll, over real town minutes, tick by tick, with no jump in time ([no time jumps](law-and-combat.md)). Townsfolk work this way, and it's the accessible default.
2. **A few choices along the way.** Seeded moments, such as "the dough's sticky: dust it with flour, let it rest, or push on", picked with Up/Down and Enter. They shape how it turns out.
3. **An optional mini-game,** only where one fits the task (sorting the post, stacking a cellar), with "let my character do it" always on offer.

**The jobs' mini-games (owner, 24 December 2026, by the question tool):**
- **A mix by task.** Mostly small turn-based puzzles played at your own pace in the game window, a move a town minute; a timing game only where the task is about timing (a fire, a pour).
- **One per task kind first:** five games, for making, carrying, tending, keeping and watching (serving stays talk), each worded by the job: sorting the post and filing are both keeping. Then step 12 tunes the eight new places with them.
- **Doing well counts like a good roll:** a well-played game makes the work turn out as a high roll would (better goods, a pleased customer, skill and mood up, a word from the boss), and never better than the best roll, so "let my character do it" stays fair.
- **Difficulty changes size and mistakes:** easy has smaller boards, a hint and undo; hard has bigger boards, no undo, and mistakes that cost (a spilt pot, a wrong pill caught by the boss), as the jobs' mistakes by difficulty.
- **Same rules for townsfolk:** they never open a window; their work is the roll, as now.

**Built, 24 December 2026** (`job_games.go`, words in `job_games.sql`): "work game" at the station starts the kind's game in the game window, and each move is a town minute.
- **Keeping, the pigeonholes:** each numbered thing goes in the hole whose range holds it; from hard the holes are shown out of order, and a wrong one costs.
- **Carrying, the round:** the stops on a small map; pick the order, and the shortest way round does best; from hard a round half as long again comes in late, a natural 1.
- **Making, the line:** each go adds 2 to 4; stop between the band and the line; going past is a low score on easy and medium, and spoils the work from hard.
- **Tending, keeping it steady:** it drifts each round, told as falling or rising, a little or fast; work up, down or hold to keep it in the band; from hard, losing it far out ends the work.
- **Watching, the watch:** places to look, each near or far, high or low, lit or in shadow; a clue says all of it on easy, otherwise only enough to single the place out; from hard a wrong look costs.
- **How it counts:** the game's result stands in for the die in the work's check (a perfect game is a natural 20), so stats and skill still count and a game is never better than the best roll. Easy has a hint each move and "work undo"; "let my character do it" hands the rest to the roll at any point. Serving says there's no game to it.
- **The window** draws each board (the holes and the number in hand, the map with @ for you, the bar to the line, the steady band, the places and their looks), named in the job's words, and the menu offers the moves. The new-game screen and "job" explain the game in a sentence.
- Checked: `TestJobGamesPlayWellAndBadly` (each kind on easy, medium and hard: played well comes to 20, 17 or more for making; played badly lower), `TestJobGamesByDifficulty` (easy's hint and undo, hard's spoilt pot, serving has none) and `TestAJobGameStandsInForTheDie`.
- **Next (step 12, item 1):** tune them in the eight new places, each worded by its work.

**Step 12, item 1: the owner's answers (24 December 2026, by the question tool).**
- **Two or three tasks a place,** each of a different kind with its own mini-game. For example the fire station keeps its kit in order (keeping), keeps the fire watch (watching) and drills; each builder's trade has its own work (the roofer lays slates, the glazier cuts glass, the plumber mends a leak); the florist arranges (making) and keeps the stock fresh (tending).
- **The hospital, council, job centre and undertaker's** keep their own menus (`care treat NAME`, `jobs`, `funeral`), and their acts get a mini-game where one fits: treating is tending, the notices and the funeral papers are keeping, a ward round is a round.
- **A shift is lively with all four:** townsfolk coming in with their own seeded reasons, turning into talk and follow-ups; small things going wrong, dealt with by game, choice or roll; getting better showing (the words, regulars noticing, harder tasks from the boss); and colleagues on the same shift doing their own work, chatting, helping or getting in the way, by their natures.
- **The hitches about deliveries and money** join the real supply chains and money, which the owner moved into step 12 too.

**Built, 24 December 2026: more than one kind of task at the new places** (`services.sql`, `roles.sql`, `moments.sql`). A task must be done where the place has room for it: its station (here a bench), its supplies or its door. So the tasks were picked to fit:
- **The fire station:** the chief fits the buckets (making); the firefighters keep the fire watch at the door (watching).
- **The builder's yard:** the builder planes the frame and the electrician works the same bench (making); the roofer carries the slates (carrying); the glazier cuts the pane and the plumber solders the joint (making, each a new task with its own words and moments).
- **The florist:** the florist arranges; the assistant delivers the orders (carrying).

**Built, 27 December 2026: a second kind of task at the six newest places.** The hall's steward carries the tables, the accompanist takes the concert bills round, the dance partner carries the chairs back and the sports club's coach the kit bags (all carrying); the swimming teacher watches the deep end and the observatory's assistant watches the sky for cloud (watching). Before, everyone there did the keeper's own task. The apprentices at the tailor's, cobbler's, smithy, carpenter's, milliner's, photographer's, locksmith's, upholsterer's and bindery carry (deliveries, coal, boards), and the watchmaker's checks the clocks (watching). A library's and a vet's two tasks are still of one kind each.

Each new task has three seeded moments. Keeping (the kit book) and tending (a mend) need a desk or a chair, which these places don't have yet; they come with the places' own rooms. Drills, too, wait for that.

**Built, 24 December 2026: treating a patient as a game** (`care.go`, `job_games.sql`). On shift at the hospital, `care treat NAME game` starts tending's game, keeping the patient's comfort between two numbers; `care up`, `care down` and `care hold` are the moves, and `care treat NAME` again leaves it to the roll. When it ends, the game's die stands in for the treatment's roll: played well, it's a 20 and skilled care; badly, a 1. A patient the nurse doesn't know is "the patient in bed 2", as in the command. Townsfolk still roll.

**Built, 24 December 2026: the funeral papers as a game** (`undertaker.go`; owner, 24 December 2026: "yes sloppy papers put the funeral back"). Preparing for a funeral is now a check for everyone, by care and wits: sloppy papers put the funeral back a seeded 60 to 120 minutes (held over if its time isn't set yet). The undertaker who plays it types `funeral prepare game` and sorts the papers into pigeonholes with `funeral 1` and so on; the game's die stands in for the roll. The job centre's filing, the undertaker's coffin lid and the hospital's own nursing were already work tasks, so `work game` plays them. A ward round comes next.

Tests: [TestFuneralPapers](../../internal/simulation/papers_game_test.go).

**Built, 24 December 2026: a ward round** (`ward_round.go`). Hospital staff on shift go round the beds every seeded 90 to 150 minutes once two or more are in: a check by eye and care, for townsfolk and player alike. A neat round takes a seeded 3 to 6 minutes off every stay; a muddled one changes nothing. `care round game` plans the way as carrying's game, "the round", with `care 1` and so on for each bed.

**Built, 24 December 2026: getting better shows** (owner, 24 December 2026: "pair harder tasks with extra practice", "continue with the regulars noticing too"):
- **Regulars notice** (`regulars_notice.go`, `shift_extras.sql`). A regular in the place where someone they know is on shift may remark on their work once their skill has grown since the last time, by how outgoing and warm they are, once a day at most: "Yohannes Hamid stops to watch you carrying the dinners. “You've got the hang of that now.”" The worker warms to them. The player says their own words in talk.
- **Harder jobs, twice the practice** (`work_check.go`). Once someone is skilled at a kind of work (a seeded two or three), the boss gives them the harder jobs: the check's target rises by 2, and a harder job done soundly or better counts twice toward practice.

Tests: [TestWardRound](../../internal/simulation/ward_round_test.go), [TestRegularsNoticeGettingBetter](../../internal/simulation/regulars_notice_test.go), [TestHarderWorkTeachesTwice](../../internal/simulation/harder_work_test.go).

**Built, 24 December 2026: money, step 12 item 6a, part one** (owner, 24 December 2026: "continue with supply chains and money"):
- **Real money by region** (`money.go`). English towns count in pounds and Midwest towns in dollars; the far-off settings keep the made-up money, and a pack's money still adds to the list.
- **Plain money words.** Poker says "Bet 5 pounds." and "{name} bets 5 pounds.", and the poker help and the job's teaching say each bet is a set amount and some money is always kept back.
- **Taxes** (`taxes.go`). A seeded 5 to 15 in a hundred of every wage and every sale goes into the council's budget (the town hall's money) as it's paid, the same for the player as for anyone. The council pays its own staff untaxed. Some meetings take up taxes in place of wages: up when the budget runs low, down when it's flush, else as the seed has it, between 1 and 25 in a hundred. The warm lean towards paying for public things, the careful towards keeping their own money. The town's money total doesn't change.
- **Savings at the bank** (`bank.go`; owner: "then continue with bank savings and shopping by need"). At the bank while it's open and a teller is on, anyone grown puts money in (`bank save 10`) or takes it out (`bank take out 10`); no interest. Careful townsfolk go every few seeded days to put away what they don't need to carry, keeping back two or three times what a shopper keeps; anyone with savings who runs short goes to take some out. Counting money says what's saved, the save keeps it, and the town's money total counts it. Tests: [TestSavingAtTheBank and TestTownsfolkSaveAndTakeOut](../../internal/simulation/bank_test.go). Not yet: saving for something showing in talk.
- **Townsfolk shop by need** (`shop_needs.go`, `ware_use.sql`; owner: "then continue with shopping by need"). Each ware now says what it's for: food for home, a treat, a gift, something useful, or a hobby's things (paint, a fiddle, string, timber). What a townsperson buys is what presses most, within what they can spare: food for home when their larder's empty (before any whim, carried home and put in the larder), then what a hobby of theirs needs, then now and then a gift for the one they're fondest of (their partner first; by how warm they are; not again for a seeded one to three weeks), carried until they meet and handed over ("{who} gives you a {item}. “I saw it and thought of you.”"), which warms and pleases the one given it; a treat, more often when they're low; and something useful, by a careful nature, once in a while. A pack's ware with no use counts as a treat if it's food, useful if not. Prices already rose a little when something's short. Tests: [TestShoppingByNeed and TestGiftsBoughtAndGiven](../../internal/simulation/shop_needs_test.go).
- **A business in trouble** (`trouble.go`; owner: "then continue with a business in trouble"). Each morning as a shop opens its keeper looks at the till against a day's wages. Below a seeded two to four days' worth, it goes on short time: closes an hour or two early and pays three quarters of a wage, the same for the player. Still short a seeded few days on, it asks the council: a matter at the next meeting, the warm leaning for and the careful against. Carried, the council's budget makes up the shortfall; lost, or in a town with no council, it closes for a while (a seeded three to seven days), with a card in the window: nobody works or is paid there, and its helpers look for work. It opens again on its day with what its keeper can spare of their own. Back to twice the low mark, it's out of trouble. Test: [TestABusinessInTrouble](../../internal/simulation/trouble_test.go).
- **Public workers and funerals paid by the council** (`public_pay.go`; owner: "then continue with funerals paid by the council"). The staff of every place the town keeps (the hospital, the fire station, the job centre, the undertaker's, the hall) are paid from the council's budget, untaxed; before, each paid from its own money, which nothing filled. At each burial the council pays the undertaker's a seeded 30 to 60, so no family pays, and the funeral's notice says "The council pays for it, as it does for every funeral." A town with no council pays from each place's own money, as before. Test: [TestTheCouncilPaysPublicWorkersAndFunerals](../../internal/simulation/public_pay_test.go).
- **The new places' deliveries** (`supply_chains.go`; owner: "then continue with the new places' deliveries", following the answers in [supply chains](supply-chains.md)). The fire station gets rope from the chandler's and buckets from the smithy; the builder's yard, timber from the carpenter's and nails from the smithy; the undertaker's, coffins from the carpenter's and wreaths from the florist's; the hall's free kitchen, vegetables from the greengrocer's and meat from the butcher's. Each breaks and is helped like the rest. A place the town keeps pays for a delivery from the council's budget. Not yet: the yard's timber and stone from the wood and the quarry (once the edge of town is built), and the kitchen's eggs (once the town has a coop). Test: [TestTheNewPlacesDeliveries](../../internal/simulation/new_deliveries_test.go).
- Still to build in item 6a: cents and pence; and on the chains, chains beyond goods, the round walked for real, and townsfolk taking chain requests.
- **Built, 25 December 2026: cents and pence.** A town counting in pounds or dollars keeps every sum in pence or cents (`Pence`, saved with the town; `coin`, `coins`, `coinsBetween` in `money.go`). Purses, pocket money, businesses' and the council's money, wages, ware prices, deliveries, rooms, loans, poker and bingo stakes and the funeral fee are drawn to the penny, so a loaf can cost £1.40 and a purse hold $160.81. Sums read "£3.40" and "40p" in an English town, "$3.40" and "75 cents" in a Midwest one; made-up money stays whole. Typed sums take "10", "£3.40", "3.4" or "40p" (`typedSum`), and the townsfolk's bank trips type them the same way. A town made before keeps whole money, so its save means what it did. The Creep Sheet and the game window's pot say sums the same way. Tests: the money, bank, loans, bingo, shops and public-pay tests, with their sums in the town's units.

**Built, 24 December 2026: words** (owner, 24 December 2026):
- **Mild Midwest oaths in the base game** (`midwest_words.sql`, 93 words; "frack is fine dang is fine shoot as well or frik dangit we need lots of these ones!"). Said only by those who grew up in the Midwest.
- **The Midwest list in the expletives pack** (owner: "approved, put the midwest expletives in the pack"). 376 words by era and mood, tagged `region: midwest`; the 23 English-only words (bloody, bugger, arse and the like) are now tagged `region: english`, so neither side borrows the other's.
- **Swearing habits** (`rough_habits.go`; owner: "some words need to be ues by some townfolk more than some other ones and u can pick up saying swer words from others"). Each person has two favourite words of each kind among those that fit them, and reaches for them from half the time to nearly always, by how set in their ways they are. Hearing a rough line well taken from someone they like, live with or see often, a grown-up may pick up one of that person's favourites and use it from then on; up to four picked-up words of each kind, the oldest fading first.
- **The ward round's game in beds and paces**, not in the work game's holes.

Tests: [TestTaxesFillTheBudget](../../internal/simulation/taxes_test.go), [TestMoneyBySettingAndRegion](../../internal/simulation/region_test.go), [TestSwearingHabits](../../internal/simulation/rough_habits_test.go).

Tests: [TestTreatingIsAGame](../../internal/simulation/care_game_test.go) plays it well and badly.

**Serving is talk, not a mini-game.** Customers are townsfolk who come in on their own day, so serving goes through the ordinary talk: regulars, gossip, complaints, someone who takes a liking to you.

**Shifts are seeded,** and a shift can be worked through like a long wait: "work until something happens" runs the ticks and stops for a customer, a choice or trouble.

Not everyone keeps the same hours. The owner's examples:
- someone at school who works a little around it;
- someone with two part-time jobs;
- a few people sharing a small flat so that one part-time job each leaves time for hobbies.

So each person's working week is their own, from seeded ranges: full time, part time, two jobs, study and work, or none. The same goes for the player and townsfolk. The money from it is set against rent and food ([money](money.md)).

**Work can go wrong, by difficulty:** a burnt batch, a dropped crate, a lost letter, from the roll and the choices made. How often, and how much it matters, follows difficulty, as the chain breaks do ([supply chains](supply-chains.md)). Coworkers and customers who see it may remember it and talk about it. It moves standing at work (above), never to the sack in the base game.

**What a shift makes goes into the town:** goods into the chains, and the result into standing, skill, pay, tiredness and mood. It also changes how coworkers feel about you.

When: with step 3 (the player's workplace from any place) and step 4 (choosing or applying for a job), after the [full-town clean-up](full-town-cleanup.md).

## The florist and the apothecary: places that do something (owner, 14 December 2026)

"We should have a flower shop and an apothecary shop in the base game. We already have plants and stuff like this, so it adds another layer of flavour. I feel like it's just words in a db at this point."

The florist is in every setting. It began with a name and three wares. Each should be a place with something to do. This holds for every place on the list: **a place earns its row by doing something** in town.

**The florist:**
- **Flowers from the town's own growing.** Garden plots and the planters supply it ([supply chains](supply-chains.md)), so its stock follows the season ([town calendar](town-calendar.md)) and a broken chain empties its buckets.
- **Flowers as gifts that mean something.** Each person has seeded favourite flowers, and some have ones they dislike. Given flowers warm someone by how well they fit: their favourite, the season, the occasion. A courtship can start or end on a bunch.
- **Flowers for occasions:** wreaths for a funeral, from the mourners ([murder mystery](murder-mystery.md)); a posy for a birthday or a town day; flowers to say sorry after a quarrel.
- **Flowers fade.** A bunch lasts a seeded number of days in water, less without ([materials](materials.md)). Dried flowers keep.
- **The florist's own knowledge.** The florist and their assistant can say what each flower means and who in town buys what, by the rules of what people know.

**The apothecary**, added as a kind of place, called "apothecary's" in the older and garden settings and sitting beside the pharmacy or chemist's where a setting has both:
- **Remedies from herbs grown in town:** mint from the planters, chamomile, lavender, nettle. Herbs come by supply chain from gardens and the apothecary's own beds.
- **What they do in the base game** (no illness, which belongs to the [health pack](mods.md)):
  - a calming tea eases being upset or irritated a little;
  - a sleeping draught helps a restless night ([food and sleep](food-and-sleep.md));
  - a tonic lifts low spirits after grief, slowly;
  - each works by seeded strength per person, and doesn't work for everyone.
- **Making remedies is a skill:** the apothecary teaches it ([mentors](mentors.md)), and the player or anyone can brew at a bench with the right herbs, like kneading.
- **Old lore and its limits.** The apothecary's lines tell the folklore of each herb as folklore. Real-world claims about herbs come from open sources or aren't made ([decision 0004](../decisions/0004-free-and-open-content.md)). The health pack can make remedies matter for illnesses later.
- **Ties to other systems:**
  - [bug collecting](bug-collecting.md): its herb beds draw bees and butterflies;
  - hedge magic (pack): a natural place for charms;
  - [the newspaper](town-news.md): a column of the season's herbs.

### Built and checked on florist-apothecary, step 12

The florist takes seasonal cuttings from planter borders and spare home harvests.
The herb shop has beds too. Where a greengrocer can send a carrier, the shelves
wait for the delivery. Elsewhere the shops gather locally. A shortage can leave
them empty. A pack that supplies its own routes keeps control of them.

Both trades have shifts. People can shop for flowers, ask about them, arrange
them, keep them in water, press them or offer them. Taste and timing affect
acceptance. Warmth goes through the existing ties. A row can end a courtship.
Birthdays and the town day use seeded dates in the current short year. Staff
remember buyers they recognised and saw. The meanings and herb stories are
original town lore, released under CC0 in the two shop files.

The base herb shop has its own identity alongside the pharmacy and the
hedge-magic shop. People can ask for a lesson, use their own herbs at a bench,
prepare shop stock on shift and try tea, a draught or a tonic. A teacher can
decline and can only teach what they know. Responses vary by person. Illness,
the hospital, larger growing systems and newspaper work remain outside this step.

**Play checks.** In new village and large-town saves I worked shifts at both
shops, bought and offered flowers, brewed and drank a draught and a tonic,
then reopened saves. The draught made the character sleepy. The tonic taken
without a recent loss made no difference. That checks the circumstances,
not a person with no response at all. Aisha declined a rose and Nora took it
in the village. In the large town Linden welcomed a favourite. In another
large town I saw Ingrid bring the bucket after an empty morning, then bought
a rose. With hedge magic enabled, large seed 4 had both kinds of apothecary.
In a separate browser session I tried the buttons at phone and desktop widths
for asking, pressing, watering, preparing tea and drinking a draught.

**Five days without a player** in each of four 24-person towns, seeds 11, 32,
41 and 43, on 4a242d34. Residents bought four flowers or plants and seven
herbs or remedies. There were 38 accepted flower gifts, including 11 favourites,
11 quiet refusals and two rows. People arranged four apologies. They made
eight teas, three draughts and four tonics, spilled 13 batches, took four
remedies and received eight lessons. Garden flowers also pass between people,
so gifts need no matching shop sale.

**Checks and limits.** Build, vet and the final short tests passed for the
simulation, word catalogue and terminal. The rebuilt catalogue matched the SQL.
A save made on main opened with its original four garden crops and no new
commands. The oldest save version stays at 279. In six alternating pairs of
fresh village saves on seed 42, waiting from 5 am to 3 pm took a median
1.43 seconds on main and 1.42 here, including reopening and closing the game.
No other tests or town runs were running during that comparison.

During development I corrected stock left marked for sale after brewing,
shift timing at the bench, room wording and a change to existing job draws.
The delivery and wilt checks passed twice separately after investigation.
One intermediate run crashed inside Go during TestReadingThreeWeeks. Both
isolated reruns passed. One private save reported a concurrent change during
a walk. It reopened and the walk succeeded on retry. The cause is unknown.
I did not witness a funeral wreath, a courtship starting or ending, staff
naming a past buyer, a successful lesson as the player, a permanent shortage,
or the later effects on sleep and grief in person. No full check or printout
replay was run.

### Fixed as it was merged, 20 December 2026

- **The herb shop had no keepsake words for its rooms.** Every shop has two of its own in `descriptions.sql`, for "In the corner, …" and "The light catches …". On the branch no test village had a herb shop, so nothing noticed; once merged with main, the village on seed 42 drew one and `TestRoomWordsBelongToTrade` failed every time. It now has bunches of drying herbs hung from a beam and a row of stoppered jars with handwritten labels. A new kind of place needs these two lines.
- **Lists both branches added to:** `laterPhraseIDs` (action_wording.go) and the SQL file list (build.py) were combined, and `words.sqlite3` rebuilt from both.

## The fire station and the builder's yard: places that do something

### Owner's answers and scope for step 12

**The fire station.** Drills only in the base game. From a bucket shed to a
modern station, the crew checks equipment and practises a response outdoors.
People within earshot hear a practice bell. The crew goes out and practises
passing buckets, one turn at a time. Neighbours can watch or join in.
People can talk to the crew, practise and learn. A sudden bell can shake a
witness. A drill cannot cost anyone a home, belongings or their life.

**The builder's yard.** Only the paid crew undertakes repair work. People can
buy timber, stone and nails or ask to learn a trade. Builders, roofers,
glaziers and, where the era fits, plumbers and electricians have shifts.
Ordinary faults such as a leak or a broken pane give them work at an address.
A repair takes several turns. If someone leaves, the job can wait for another
worker. Wages come through the working week.

**Later.** The owner chose the house fire pack for actual fires. In a village
without a station that means neighbours can raise the alarm and help and
a small fire can die down on its own. The only immediate consequence requested
here was shaken witnesses. Fire repairs, repairs by neighbours and the shared
rules for materials and condition wait for step 13 (who may mend and break what, base game and pack: [materials](materials.md#base-game-or-pack-who-wears-mends-and-breaks-24-december-2026)). Gathering stone at a quarry
waits for gathering. Arson, injuries, lost belongings and rehousing belong
with the pack and its later systems.

### Built and checked on fire-builders

The station and yard can be the starting workplace or a street business.
Each has two room details, its own work at the bench, paid shifts and a Work
menu shared by the terminal and page. All new words are original CC0 material
in the catalogue. The station crew fits bucket handles and practises passing
buckets. The yard sells timber, stone and nails. Crew members can teach joinery
or decline. The garden and flood settings leave out the plumber and electrician.

- At the station, use `drill start` while on duty, then `drill respond` to go
  outside. Use `drill pass` or `drill watch` by the line. The practice bell
  reaches people nearby. The drill ends with the last bucket or runs out of
  time. Watching and passing use the existing practice rules.
- At the yard, `yard learn` asks a worker nearby for a lesson. On shift use
  `yard take` to read the current order, `yard go` for each step to the address
  and `yard mend` for each attempt. Later shifts can get another order once
  the first is done. A crew can share a repair. The yard handles one order at
  a time across the town. The regular wage pays for the work. No extra fee
  is taken from a household.

**Played by hand.** In village 47 and large town 1 I fitted handles and rang
the practice bell. I went outside and tried a pass alongside the crew. I
reopened a drill in progress. In village 147 I bought nails, planed a frame
and worked on a broken window at 8 Puddle Lane, including resuming from a
save. In large town 3 I worked as a roofer and finished a loose door frame at
23 Willowbank Street. I used the Work menu through the page's Act button in
a separate browser session at 375 and 1300 pixels, trying both yard travel
and drill buttons. A village save made on main opened without the new choices.
I did not personally receive a successful lesson or play every type of fault.
A townsperson received a lesson in the large town. Real fires were excluded
by the owner.

**Five days unattended per village on the final code.** Seed 47 started and
finished five drills. There were six turns spent watching, 13 hearings of the
bell and three startled reactions. Seed 147 completed all 13 posted repairs.
Six lesson requests were refused and five met someone who knew no more than
the pupil. Seed 42 had neither place and no events from either.

**Checks.** Build, vet, catalogue rebuild and comparison, and the short tests
for simulation, lexicon and terminal passed. The largest-town test crashed in
two earlier package runs and passed both isolated reruns and the final run.
The police lesson and dropped-delivery failures each repeated twice alone.
The bucket drill now uses separate words from police training. The new shops
changed which carrier the delivery test found. On seed 6 that person had the
day off. The test now picks a scheduled carrier for the drop and still checks
the parcel actually lands in the street. It found one on seed 23. No tests
were removed. The first village also caught an equipment mismatch, fixed by
making fitting handles a bench task. No full check or printouts.

With no other tests or simulation runs active, six alternating pairs of fresh
village saves on seed 42 waited 600 minutes from 5 am to 3 pm. Including
reopening and quitting, the median was 1.004 seconds at main dd919e35 and
0.935 seconds here. This measures a village without either new place.

## More places and jobs (owner, 14 December 2026: "as many as we can think of")

These add to "Places a town is still missing" and the florist and apothecary above. Each line says what the place gives the town, since a place earns its row by doing something. Each is named for its era and fits only some settings.

- **Shops that make and mend:**
  - candlemaker or chandlery workshop: candles for the dark evenings and power cuts;
  - basket weaver: baskets that carry more ([materials](materials.md));
  - rope and net maker, for harbour towns;
  - glassblower: bottles for the apothecary, windows for the glazier;
  - leatherworker and saddler: bags, belts, harness;
  - weaver and dyer: cloth for the tailor and milliner, a chain ([supply chains](supply-chains.md));
  - knife grinder, going door to door;
  - bicycle shop, by era;
  - repair shop for clocks, radios or gadgets, by era;
  - instrument maker and music shop: instruments for the arts pack and the band.
- **Food and drink:**
  - cheesemonger: cheese from the dairy;
  - deli and grocer's, chip shop or fried-food stall, by era;
  - ice-cream parlour: busy in summer, shut in winter ([town calendar](town-calendar.md)) (built 27 December 2026; ice_cream.go);
  - tea and coffee merchant;
  - cider press and orchard;
  - honey from a beekeeper: bees from the bug-collecting hobby;
  - street food carts and a night market in big towns;
  - soup kitchen run by the council: built as the council's free kitchen ([council and care](council-and-care.md#part-4-the-free-kitchen-and-rations-built-21-december-2026)).
- **Looking after people and animals:**
  - hairdresser's and beauty parlour, besides the barber: haircuts noticed (not step 12's: these are the [hair and nails pack](mods.md#a-hair-and-nails-pack-owner-20-december-2026)'s, owner 20 December 2026);
  - bathhouse and sauna;
  - massage and physiotherapy: lifts mood and tiredness;
  - optician's eye tests (built 27 December 2026; spectacles.go, glasses.go). Some grown-ups have weak eyes. **The owner's answers (27 December 2026, by the question tool):**
    - with no glasses on, weak eyes are one perception down; with a pair on, perception is normal and intellect is one up;
    - the trade that keeps it fair: weak eyes start without a pair and have to pay for one (`eye test`, then `have glasses made`), and a hard blow or a rough game can knock a pair off or break it;
    - the player can choose good or weak eyes on a new game. With good eyes, glasses are a plain pair, for show, with no bonus and no penalty, for the player and townsfolk alike. Any pair can break.

    `take off my glasses` and `put on my glasses` do what they say. Townsfolk go by the same rules, but those seeded with glasses in their look have weak eyes and bought theirs before the game starts;
  - animal shelter: pets for anyone (pets planned);
  - stables and a farrier, in older settings;
  - kennels and a dog walker;
  - midwife, for births when lives move on.
- **Learning and culture:**
  - secondary school and college, beside the school;
  - evening classes at the village hall: anyone learns a skill (built 27 December 2026, for the hobbies; hall_class.go);
  - art gallery: the player's own pictures (arts pack);
  - bandstand and brass band;
  - record or music shop;
  - bookbinder: already a kind;
  - observatory, for the star-gazers (built 27 December 2026; night_sky.go);
  - archive or records office: the town's history and families, for the mystery.
- **Play and pastimes:**
  - arcade or amusement hall, by era;
  - bowling alley or skittle alley;
  - snooker or billiard hall;
  - chess club, card club and bingo hall (card games);
  - dance hall;
  - fairground that comes for a week: a town day ([town calendar](town-calendar.md));
  - boating lake and pier;
  - fishing tackle shop (hunting and fishing pack).
- **Town life:**
  - post office sorting room;
  - telephone exchange, with operators, in the twenties and fifties: they hear things (overhearing);
  - lost property office;
  - town clock keeper;
  - pigeon fanciers' loft, carrying messages;
  - jobbing gardener and window cleaner, going door to door and seeing inside;
  - chimney sweep, in older settings;
  - milk round and delivery rounds, like the post rounds;
  - rag-and-bone collector: buys what people throw out;
  - estate agent and letting office: moving house;
  - insurance office and solicitor's: wills after a death, an inheritance (the mystery's motive);
  - recruiting office and a guild hall, in the right settings;
  - charity shop: second-hand clothes and furniture.
- **The future settings' own:**
  - colony: hydroponics bay, airlock crew, drone repair, a recycling plant where nothing is wasted;
  - after the floods: salvage divers, a boat taxi, a rain-catcher works;
  - garden town: a compost works, a tool library and a seed exchange.

**How to add them:** a few at a time, by the order in step 5, each with its roles, settings and wares as data, and the behaviour that makes it worth visiting. A pack can add any of them, and add its own.

## Step 6 inventory before coding, 18 December 2026

- The catalog already supplies six task kinds, equipment, role duties, words and practice. A seeded player job, timed station work, staff routines, days off, careers, wages, batches and supply routes are in play. The player’s task uses practice for making and a flat stat roll otherwise.
- Helpers and hands still start above 24. Shop counts and validation share that cutoff. Small towns need room to hire.
- Hunger, days unfed, toilet timing, sleep quality and exhaustion exist. Toilet rounds clear the need at a post. Missing are same-day appetite, shared condition checks, activity rules, time away, cover and resumption.
- Missing work choices include starting without a job, picking one, applications, individual working weeks, continuing a shift until interrupted, effort, graded outcomes, task choices, standing and shop refusals.
- Fighting lessons and individual practice rules exist. Shared skills, explanations and ongoing mentors are missing.

## Roadmap step 6 on jobs

Step 4 of this plan now has a working start screen and in-town applications. The inventory above records the starting point.

- At the first prompt choose `job 1` (or another listed role), `job seed` or `job none`. An ordinary first command keeps the seed’s pick. Everyone begins at home. On a timed level, an unanswered job prompt keeps that pick and play starts with the usual timer.
- Use `apply for work` at the workplace. A keeper needs to be there. An opening, the work involved, the people and the day affect the answer. A yes starts the job. Residents can choose to go looking on a free day. A new post releases an old helper or hand slot. Existing keepers retain their posts.
- `shift` gives the character their own hours or day off. Full and short appointments draw hours within opening time. Study leaves time before a late shift. A second compatible short appointment can keep the first on alternate days. Hours already worked stay on today’s roster when standing changes. The fund pays at shift end.
- `work`, `work easy` and `work hard` use the task, skill, practice, effort, mood, nature and current condition. There are five outcomes from a serious mistake through partial success to fine work. The daily batch uses the same roll. In reach, someone can remember a mistake and talk about it. Coworkers use the existing social rules.
- `work choices` offers decisions. `work sort` sorts orders for suitable work. `let my character do it` hands the task back. Serving uses conversation with a customer. `work until something happens` takes each minute in turn and stops for interruptions, a need, a customer or the end of the shift.
- Ask the boss how things are going. Standing affects shifts, duties, trust, cover and pay. There is no dismissal. A keeper who experiences or witnesses trouble can refuse entry and sales for a time. A ban leaves the worker’s job intact.
- Staffing and shop counts scale with population and available adults. A pack can extend the roles at an existing kind of place with `rules.Jobs`, keyed by place kind. Each entry gives the roles, duty, equipment, practice and task words used there. See [body needs](body-needs.md) and [mentors](mentors.md) for the other layers.

### Checks on the jobs branch

No old tests were deleted. The tests now account for hands in smaller places, actual days off, time away at closing, graded results, more varied households and breakfast skippers eating during the day. The short checks caught a break using the wrong minute for station moves, a second way of charging fatigue on that walk and a stalled prompt on timed levels. These were corrected. No printouts were recorded or replayed.

In an easy village on seed 42, relying on visits alone gave no applications in a week. With job searches, a resident applied and was hired on day one. The same town loaded after every day. The two-employer check verified that the right employer pays each day and total money stays constant. In the large-town delivery test on seed 23, a helper changing jobs moved another person’s planned departure into the past. Keeping the assigned carrier by identity through the roster change restored the planned 12:48 departure.

Build, vet and package-wide short tests passed on 819ff023 for simulation, content, the lexicon and the terminal. There were 742 top-level passes and 17 skips. Both catalog rebuild and the comparison against the SQL passed. No open test blocker. The current short-week arrangement alternates working days for two jobs. The full new-game menu belongs to step 9.

### Review before merging, 18 December 2026

The branch was merged with main and played: choosing a job, applying for one, and a whole shift. Put right:
- **Having chosen to carry on, the player was asked about a meal again and again.** Each task in a shift counted as a fresh start. In one measured shift of 274 minutes the question came up 55 times, and now comes once (`TestAShiftFromBed`).
- **`go to work`** walks to wherever the player has a job today, from bed if need be. It wasn't understood before.
- **Working too early** now says when the shift starts, and working in the wrong place says so. Both used to get the line for a shift that's over.

### Step 12 job centre

Built the work notice board, labour exchange or job centre by size and setting. The board uses the same vacancies and hiring checks as applying at the door. Read it with `jobs list`. Choose a listed application or leave a particular post. The owner chose a board or centre in every town. When someone gives notice during the shift they are leaving, that shift finishes and pays before the post opens. Leaving one job keeps the other. Permanent owners, officers and the original workplace's permanent staff keep their posts. Townsfolk can also go to the board on an outing. Clerks file notices on shift.

In large town 42 the centre was closed early. Returned after opening, read the board, left a teaching job and checked that the character was out of work. An unlisted nursing job was refused. Reopened the save, got the listed doctor's job and was turned down for a clerk's post. Added the command prefix and punctuation after seeing the notices run together. The exchange test passed for both a resident and the player. The SQL comparison, ward, roles, street jobs, work, graveyard, business and small staff checks passed. Public doors now leave the graveyard gate at the end of the street.

The last-shift pay test passed in a large town. The resident and player applications, job changes, second employers and free care checks passed again after the owner's answers.

### Step 12 undertaker's

Built where the town allows death, as the owner wanted for towns with funerals. The office has a paid post, a joinery bench, funeral details and condolence cards. Once discovery becomes public, a doctor on duty can certify the death. The undertaker can then prepare the coffin and help bring it to the graveyard and lead the burial. The existing officer, sexton and family arrangements remain available when nobody can take the post. The funeral still has a single date and burial.

Played the undertaker in large town 42 with the mystery pack, walked to work and fitted a lid. No funeral details were disclosed before discovery. The SQL comparison passed. The large-town office test checked restoration, no premature announcement, discovery, certification, preparation, the original scheduled hour, signing once and absence without death. The graveyard, exchange, last pay and hospital tests passed alongside it. The full funeral from discovery to burial was not played by hand.

### Step 12 checks across the three places

The three are the hospital ([council and care](council-and-care.md#step-12-hospital-work)), the job centre and the undertaker's.

The first four overlapping short runs built and passed vet. The word and terminal packages passed where run, but the simulation runs reached the hour limit and exposed problems. Public places now leave space for residents given by the caller and someone to apply for work. Their doors get signs. A colony's ward has a distinct name from its surgery so the original door still validates on restore. A village has a hiring office with a board inside. Its earlier wording put people inside the board. In a mystery a longer walk could leave someone outside for an event due at home. They now return home first.

The focused checks for streets, walking, running, the preview, supplied residents, grief, vegan towns, village hiring and the delivery chain passed. Four failures passed twice individually after the staffing fix (big decisions, finding a secret, town purposes and naming a partner). Joining the law failed twice alone on this branch and passed on the starting commit. The test now waits for the officer to be free to answer on the same shift, then checks both refusals as before. It passed on its own. The police rules did not change.

Played village 7, saved and reopened it and read the vacancies at the board. Its list included a nursing vacancy at the healing house. Went there and checked the ward and visiting information.

### Final short checks for these three places

At ef725d16 the build and vet passed. The short runs for the terminal and lexicon passed. The simulation short run finished in about 36 minutes. The new tests, police training, village hiring, graveyard, door and supply checks passed. Three other tests reported invalid hobby shares, including one on a door and one on a cupboard. TestTheDeadAreLaidOut, TestSeeingTheFall and TestTheLargestTown each passed twice when run alone without caching. Under the owner's memory-fault rule these are recorded as intermittent failures. No hobby code was changed. The combined run itself returned failure. No full check or printout replay was run.

The hospital, job centre and undertaker's are built on new-places. The other new places and hiking remain separate work. The council work on main was outside this branch.

## Roadmap step 6's leftovers (23 December 2026)

The owner's order: step 6's leftovers straight after step 5 closed, then step 9's map piece.

- **The six tasks "nobody yet" (built).** They were all done already: watching the door at the four food workplaces and the restaurant's room, and serving at the cookhouse, are the second duty of a post by the door (`role_work.front_action`: the porter, steward, salesperson or server watches; the cook serves). `sloptown jobs` listed only each role's own task, so it showed nobody. It now lists those done by the door too ("porter (by the door): watch the door"), read from the word store by `lexicon.FrontWork`. Test: `TestEveryTaskHasSomeoneToDoIt`.
- **"Quickly, with a smile" (built).** 21 places shared one pair of serving lines ("You serve a customer, but keep them waiting." / "… quickly, with a smile."). Each now has its own pair in `roles.sql`, still opening "You serve a customer" as `TestEveryPlaceAndRoleHasWork` asks: the bank counts out money, the fishmonger bones the fish, the pub pulls a pint with a clean head, the optician and surgery welcome a patient by name, and so on.
- **A shop closed for good opens again, and its keeper looks for work (built).** A keeper who closes their shop for good (a big decision, [hidden purposes](hidden-purposes.md)) no longer counts it as their workplace, so they look for work the way anyone out of work does: the job centre's board, or asking at a door. That already followed from the code; `TestAClosedShopOpensAgain` now checks it. The shop itself gets a seeded morning 4 to 14 days after it closed (`shop_reopen.go`). That morning a grown-up townsperson with no work takes it on, seeded among them. If nobody is out of work, someone working for another keeper who fancies a change may take it on instead, by the same curiosity rule townsfolk change jobs by, and leaves their old post. Keepers and the workplace's own staff stay put. With nobody at all, it waits 3 to 7 days more. The door gets a new sign naming the new keeper ("a card in the window, newly lettered: “Open again, under …”"), and the town notes a `shop_taken_on` event. The purpose keeps when it reopens and who took it on, checked when a town loads. Limit: the player isn't offered a closed shop; their work is the workplace they started with or a job they apply for.
- **One village couldn't be made (fixed, 23 December 2026).** Seed 217's village (7 people) has a builder's yard as the workplace, with 5 posts. The families leave enough grown-ups for the workplace's posts and two more, but the law was picked first and wanted more officers than two, so the yard came up short ("a town of 7 hasn't enough grown-ups for the builders-yard's 5 posts"; it failed on `main` too). The law now takes officers only from the grown-ups the workplace's posts leave over (`law.go`). That changes only towns that couldn't be made before. 400 village seeds now all make a town. Test: `TestASmallVillageStaffsItsWorkplaceBeforeTheLaw`. Short tests for `internal/simulation` and `cmd/sloptown` pass.
- **Working together's last two (built).** A slow hour turns into a chat, and a carrier from another trade drops in for a word ([follow-ups](follow-ups.md#part-1-work-together-built-21-december-2026)).
- **Checked: roles doing different things at work.** Built since step 2's "Not yet": each role has its own task by `role_work`, and a workplace's posts a second one by the door.
- **Roles named for the setting (built; owner, 23 December 2026, by the question tool: build it now).** A colony's surgery is a med bay kept by a medic, but its helpers were still "nurses". A new table, `role_in_setting` (`role_names.sql`, made last since some places join a setting in later files), names 86 roles in the five settings other than the present day, where the name differs. Some examples:
  - a colony's med techs and intake clerks;
  - a garden town's solar fitters and bike couriers;
  - the twenties' and fifties' firemen and chemist's assistants;
  - an after-the-floods town's glass menders and swap clerks.
  The town keeps its setting's names with the save (`RoleNames`), and says them in careers, contracts and what anyone knows of someone's work (`roles.go`, `roleName`). The role underneath, and so its work and the yard's trades, stays the same. The terminal's `jobs` listing, a tool for checking the catalog, keeps the catalog's role names. Test: `TestRolesAreNamedForTheSetting`.
  - Not done: names by region (a Midwest town's shop assistants are still shop assistants, though its places have Midwest names). That would be a second table of the same shape, if wanted.

### The job arcade (owner, 25 December 2026)

"We need a job mini game arcade game where u can play all the jobs mini games that are in the mini game window … so they can play them all and i can test them all." Asked where it lives, the owner chose both: a practice command, and a cabinet in a real arcade built as a place in town.

- **Built: the practice command** (`job_arcade.go` in the simulation and the terminal). `job arcade` lists every job game with a game window: the pigeonholes, the round, the line, keeping it steady, the watch, the post round on letters, the ward round, the funeral papers and looking after a patient. A number, or a number and easy, medium or hard, starts one with its window and moves; `back` returns to the list, `leave` or `quit` closes it (`quit`: owner, 27 December 2026). On the page the game window lists the games and draws each to be pressed ([the game window](pastimes.md#the-game-window-owner-14-december-2026)). It plays on a copy of the town in which only the player's game moves, so no time passes and nothing is paid, learnt or saved. Tests: [TestTheJobArcadePlaysEveryGame](../../internal/simulation/job_arcade_test.go) plays all nine through on easy and hard and checks the town is untouched; [TestTheJobArcadeCommand](../../cmd/sloptown/job_arcade_test.go) types into it.
- **Built, 25 December 2026: the arcade, and its job cabinet** (`job_cabinet.go`). The arcade is a kind of place on the street (`street_business` 49), named by era: an amusement hall in the twenties, an amusement arcade in the fifties, a games room in a colony, a games hall after the floods, an arcade today and in a garden town. Its keeper empties the coin boxes, a change giver serves and a mechanic watches the machines. It joined the kinds after the rest with a workplace draw of its own, so no other town's workplace changed.
  - **The job cabinet** is its first machine. At the open arcade, `cabinet steady` (or any game's key, all listed under games) puts a coin in: a seeded 10 to 50 pence or cents, one coin in whole money, nothing in a town without money. The coin goes in the arcade's till, less the tax. The go takes five to ten minutes, and the game window opens for one game of the job games above; leave steps back.
  - **Townsfolk play it by the same rules.** A seeded 15 to 30 in a hundred take to it; one with time on their hands at the arcade has a go now and then, paying the same coin and taking the same minutes, the game picked by the seed.
  - Test: [TestTheJobCabinet](../../internal/simulation/job_cabinet_test.go) at an amusement hall in dollars and a colony's games room in thimbles.
  - Not yet: the arcade's other machines and music ([pastimes](pastimes.md)); what someone at the arcade sees of another's go is the general line for being busy.
- **Built, 25 December 2026: the cabinet's high scores** (`job_cabinet.go`). Each arcade's cabinet keeps a board for each game, a seeded three to five lines long, with initials ("85, A. H."), read at the start of each go.
  - **Scored by the same sum for everyone:** the die with the player's hand and their skill at that kind of work, five points a pip (`cabinetPip`, fixed-numbers.md). The player's die is their own game. When it ends the terminal hands in its moves, and the town plays them again from the board for the minute the coin went in, so no score is taken on the terminal's word and an unfinished game isn't scored. A townsperson's die is the roll, scored on their go's last minute. The cabinet is set easy, medium or hard by the seed, the same for all who play it, rather than by the player's difficulty.
  - **Regulars go to the arcade:** a run of the town found nobody ever played, since only the arcade's own staff were there with time on their hands, and staff don't play. Now a regular now and then makes a day's outing of it, by a check with their hand, when it's open and they have the coins, as a bug lover goes out for a jar (`cabinetErrand`). Over a day and a night on seed 1, townsfolk then played four goes and put their initials on four boards.
  - **Topping the board is news:** those at the arcade see it ("Stellan Andersen top the board on the arcade's cabinet"), and it's worth telling unasked, like a bug caught (worth_telling.go). A score below the top isn't remarked on.
  - Test: [TestTheCabinetsHighScores](../../internal/simulation/job_cabinet_test.go).
  - Not yet: talk that brings up a score of one's own ("I got the best on the cabinet"), or a rivalry over the board.
