# The big town

Status: planned 10 December 2026, from the owner's direction that day. It comes before [law and combat](law-and-combat.md), which needs a town big enough for several officers of the law. It builds on [procedural towns](procedural-towns.md).

## What the owner wants

- **Real towns.** At least 150 townsfolk when the game begins. There are two sizes, 150 to 200 and 250 to 420. The player chooses their seeds, and which mods are on, before starting.
- **Everything procedural.** Every part of the town is drawn from seeds:
  - the town's layout, the homes and how each is laid out;
  - the furniture and what it weighs, and the objects;
  - the townsfolk, and the direction of the narration.

  Mods add to or change what the seeds draw from.
- **Jobs like real life.**
  - Several people can work at the food prep place, and the librarian can have helpers.
  - There are many careers, and several people do each job.

  So nothing depends on one porter being on the street, or on there being a porter at all.
- **A balanced town.** Everything has to work together: food against mouths, jobs against workers, homes against households. The town keeps running for a long game.
- **Develop on small towns.**
  - Today's small towns and the workplace stay, for developing and testing each step quickly.
  - When the owner wants to see progress, a big town is made and its printouts read.
  - There's no full regression run after every change.

## What stands in the way

- **Turn time.** [Procedural towns, step 4](procedural-towns.md#step-4-measuring-the-top-number-1-december-2026) measured a saved minute at about 9.5 ms with 96 residents and 17 ms with 192, against a budget of about 5 ms. Most of the cost is sight along one long street, where everyone can see everyone. That measurement is why a custom town is capped at 100.
- **One street.** Every home and business stands on one street. With 150 people it would be about 60 rows long.
- **Fixed roles.** The worker, the porter, the guest and the clerk are written into the rules and many tests. A big town needs them to be ordinary seeded people with jobs.

## Steps

Each step is its own content version. Each is developed and tested on small towns, and measured on a big one at the end.

1. **Several streets.**
   - What the seed lays out:
     - a town of named streets;
     - a high street or square where most businesses and the workplace stand;
     - side streets and lanes of homes;
     - corners joining them.
   - Who sees whom: people on different streets don't see each other, except across a corner.
   - Packs: the street and district names, and the shape of the town, come from lists packs can change.
   - Small towns keep their single street.
2. **Workplaces with staff.**
   - Every workplace has a number of workers drawn from its kind and the town's size: the workplace has workers and counter staff, and the library has a librarian and helpers. Each job has shifts, so several people share it.
   - New towns draw the workplace's staff from the townsfolk, as ordinary people with homes and families.
   - Packs can add careers.
3. **Level of detail.**
   - Who costs what:
     - people near the player, or in an active story, take full turns;
     - people elsewhere take cheaper turns: walking whole legs at once and eating without the step-by-step detail;
     - people far away are kept up by their routine alone.
   - Moving between levels: when the player comes near, people take full turns again from where their routine has them. Nobody freezes.
   - The rules stay the same for everyone at every level, only cheaper.
4. **Balance.**
   - What is counted:
     - food laid and bought against mouths to feed;
     - jobs against people of working age;
     - homes against households;
     - shop stock against shoppers.
   - The seed draws a town that balances. A developer tool reports each balance over a long run, so a town that starves or empties shows up early.
5. **The sizes.**
   - What changes: the two sizes, 150 to 200 and 250 to 420. The player chooses seeds and mods before starting. Measurement sets what a custom size allows.
   - What stays: the small sizes, for development and tests.
   - The test: a big town is made and played, and its printouts are written for the owner to read.

## Questions for later

- Whether the guest and the clerk stay as a pair at a corner table in big towns, or become ordinary townsfolk who happen to meet there.
- How many kinds of business and career the base game needs for a town of 400.
- What memory and save growth a 420-person town costs over a long game. A save grew 540 KB per town hour at 96 residents.

## Results

### Step 1: several streets (version 254, 10 December 2026)

A town too big for one street has side streets (`side_streets.go`).
- **The main street** still runs south from the corner, but for no more than 12 rows (24 plots).
- **Side streets.** Beyond that, side streets branch off the main street.
  - Each opens from one of the main street's lowest plots, left open as a junction. It runs west or east from there, the way the plot faces.
  - Each is a floor of its own: a walk between a row of plots on each side.
  - Each has a name from the street names list, and the seed picks it. Its houses are numbered from the junction, odd on the north side and even on the south.
  - The seed decides who lives on which street.
- **Walking between streets.** Stepping west off the main street at a junction comes out at the east end of a west-running side street, and stepping east from there goes back. Routes and moves cross junctions like any other step.
  - Routes don't pass through anyone's front doorway on the way somewhere else. With a single street that never came up.
- **Seeing.** People on different streets don't see each other.
- **Addresses** name the person's own street, and each number is unique on its street.
- **Small towns.** A town that fits on one street is laid out exactly as before. All ten printouts replayed unchanged.

`TestSideStreets` checks that a village has none. A custom town of 100 gets side streets, which it checks for these:
- the town validates;
- every side street has someone living on it, and every address is unique;
- from a side street the player sees its doors but not the workplace;
- the player can walk from there to the workplace, across the junction;
- the town restores.

`TestBusinessesOnTheStreet` now allows for a 30-person town that has a side street.

A fix after step 1: going into a business from a side street said "Go out first". It works now, and `TestSideStreets` checks it.

### Step 2, first part: helpers at businesses (version 255, 10 December 2026)

In a town bigger than the town size (24), businesses have helpers (`staff.go`).
- **Who they are.** Helpers are grown-up townsfolk who don't work anywhere yet, each with their own home and family.
- **How many.** The seed gives each business 0 to 3 helpers, no more than the town's spare grown-ups allow (a third of them, shared out).
- **Shifts.** The keeper opens up and stays until closing. Each helper works a shift the seed picks:
  - the morning's, from opening to an hour past midday;
  - or the afternoon's, from an hour before midday to closing.
- **The rest of their day.** Helpers set off for work, eat breakfast, wake and go to bed by their own shift, by the same rules as the keeper.
- **Work and doors.** Helpers do the same job and train at it the same way. Anyone who works at a business can let themselves in out of hours.
- **Closing.** A business stays open while anyone who works there is alive.

`TestHelpersWorkShifts` checks a town of the town size has no helpers. In a town of 100 it checks:
- there are helpers, and each has a home and the keeper's job;
- the town validates;
- over twelve hours, each helper is in for their shift and never outside it;
- the town restores.

Seed 42 gives 13 helpers. The ten printouts replay unchanged.

### Step 2, second part: hands at the workplace (version 256, 10 December 2026)

In a town bigger than the town size, the workplace takes on 2 to 4 hands from the townsfolk, as the seed picks (`staff.go`).
- **Roles.** Each hand works in one of its staff's roles, such as another worker or porter, and works a morning or afternoon shift within that role's hours.
- **Their day.** Hands set off, eat, wake and go to bed by their shift, like the helpers.
- **How others see them.** The census shows each one's work ("worker at the workplace"), and so does what others know of them.
- **The map.** A big town's laying coop holds about a hundred eggs, and the map drew a symbol for each, making one row over 100 columns wide. From 256 a square shows at most 16 of one symbol. The printouts never show more than 14, so they are unchanged.

A town of 100 on seed 42 has four streets (33, 35, 27 and 5 homes). It has two or three people in most jobs: three librarians, three tea makers, two workers, two porters and so on.

`TestHelpersAndHandsWorkShifts` also checks that the hands come in for their shift and never outside it. The ten printouts replay unchanged.

### Step 2, third part: more careers (version 257, 10 December 2026)

The owner noticed the same workplace and porter in every printout and asked how many jobs the database has.
- **What was there.** The catalog had five food workplace kinds from the catalog, each with two staff roles, and ten kinds of street business. That makes twelve careers in any one town. The seed does vary the workplace: over twelve village seeds the five food kinds all came up, none more than four times. The printouts mostly use seed 42, which draws the workplace.
- **More kinds of business.** The catalog's `street_business` table now has forty kinds. The thirty new ones include the butcher's, pharmacy, post office, pub, school, doctor's surgery, café, bank, museum, smithy and more, each a WordNet place and job with opening hours.
  - A town of the town size or smaller keeps to the first ten, so small towns and printouts are unchanged.
  - A big town draws from all forty, one of each kind. It has a business for every eight to twelve people (100 people: 8 to 12).
- **Roles for hands.** A new `workplace_hand` table gives each workplace kind roles of its own for a big town's hands, such as an apprentice, shop assistant, cashier or courier at a workplace, or a waiter or dishwasher at a restaurant. Hands draw from these and the staff's roles.

A town of 100 on seed 42 has 24 people in 11 different jobs, such as opticians, a vet, curators, a newsagent, and apprentices and shop assistants at the workplace. Seed 7 has 20 people in 11 jobs, including a jeweller, watchmakers, a publican, a pawnbroker and a carpenter.

`TestBigTownCareers` (in the catalog) checks the forty kinds and each workplace's hand roles. The ten printouts replay unchanged.

### Step 2, last part: hands at their stations (version 258, 10 December 2026)

A hand works at a station inside the workplace, as their role says (the `workplace_hand` table's new `station` column).
- **The stations.** A hand works at `prep`, by the bench (an apprentice, a pastry cook, a dishwasher), or at `front`, by the door (a shop assistant, cashier, waiter or courier). Hands in a staff role work where that role does: a worker at the bench, a porter by the door.
- **Their post.** Arriving for their shift, each walks to a square there, which the seed picks for them, and stays until it ends.
- **Practice.** Their work trains the stats it uses, once a town day, as the staff's does. At the bench that is the prep work's, strength and coordination at a workplace; at the door, serving's, charm.
- **Shop helpers** already stand at the shop's entry and train like the keeper.

`TestHelpersAndHandsWorkShifts` now also checks that each hand spends their shift at their post and gets practice at their work's stats.

**Two fixes to 257** that the step's targeted tests had missed:
- A pack with a single kind of business, such as a forge, couldn't have two in a big town. Now the seed gives each kind once, but a player or pack can ask for more; a town can have two forges.
- `TestStreetJobsComeFromCatalogPlaces` expected the catalog to have exactly the ten Go kinds. It now expects forty, and a small town saves the first ten.

Left for later:
- workplace kinds with a set number of staff, such as a library's librarian and helpers;
- packs adding careers;
- serving and baking that change things (bread, sales), which waits for the economy.

### Step 3, first part: cheaper looks (10 December 2026, no version change)

A profile of six game hours in a town of 100 showed most of the time going on looks that nobody reads: each townsperson's turn builds their full observation. Four changes make that cheaper without changing anything anyone sees:
- **Only what's nearby.** A look skips things on other floors that nobody holds before working out where they are, and sorts only what's left. Before, it sorted every thing in town, every home's furniture included, for every look.
- **Doors and containers listed once.** Their IDs are kept by kind and worked out again each minute, or whenever the number of things in town changes. Sight and larders no longer search everything in town.
- **Filling in phrases.** `{name}` and the like are filled in one pass, without building a replacer for each line.
- **Remembering which phrases apply.** Whether a catalog phrase applies at the town's version depends only on its ID and the version, so each answer is kept.

None of this is saved, and each cached door or container is checked as it is now when used.

400 waits in a town of 100 on seed 42 took 144 s before and 63 s after, about 8 ms a game minute (both timed while another check ran). Both runs end at the same moment, day 6 at 15:47. The ten printouts replay unchanged, and the sight, wording, meal, mystery, clue and town tests pass.

Next in step 3: level of detail proper, people far from anyone watching simulated in coarser steps.

Phase 0 for 258: `scripts/check-phase-0.sh` passes (simulation 2572 s), with smoke hash 60261db1…96b5 on both runs.

### Step 4: balance (version 259, 10 December 2026)

**The tool.** `go run ./cmd/sloptown balance [-town N] [-seed S] [-days D]` is a developer tool. It makes a town in memory and lets it run while the player waits. Each day just after midnight, it reports:
- people, grown-ups, children and how many grown-ups work;
- homes, empty homes and the most living in one;
- how many are hungry, and the food in every larder;
- businesses, and any with nobody alive to run them.

Shop stock waits for the economy.

**What it found.** In a town of 100 on seed 42, 26 of 84 grown-ups worked, under a third. Food held steady at about 140 in the larders, with nobody hungry, and every home was lived in.

**Work for most (259).** A big town's businesses now take on helpers until about two in three grown-ups work, as in a real town where some are retired, at home or between jobs.
- Helpers are shared out a round at a time, in an order the seed picks. A shop is sometimes passed over in a round, so some take on more than others, up to eight.
- Seed 42 now has 55 of 84 working, and seed 7 has 48 of 74. Food still holds, with nobody hungry over three days.

**A fix the balance turned up.** The newsagent's opens at 6:00, before the story starts at 7:00. Its morning helpers had missed their time to set off and stayed home all day. From 259, a worker who is late still goes in, as long as their shift isn't over.

**Checks.**
- `TestHelpersAndHandsWorkShifts` checks the balance of a town of 100: two in three working, nobody hungry, no empty homes, every shop staffed, food in the larders.
- `TestBalanceTool` runs the tool.
- Three days of a town of 100 take about 22 s.
- The ten printouts replay unchanged.

### Step 5: the sizes (version 260, 10 December 2026)

Two new sizes:
- `-town large`: 150 to 200 people.
- `-town city`: 250 to 420 people.

The seed picks the number within each range. A custom town can now have up to 420 (`-town N`); before, the cap was 100. The village and town sizes stay for development and tests.

**Making one is quick.** A large town is made in 0.04 s and a city of 343 in 0.27 s.

**The balance tool, over two days:**
- A large town of 159: 84 of 128 grown-ups work, 14 businesses, nobody hungry. The two days take 24 s.
- A city of 343: 172 of 260 grown-ups work, 34 businesses, nobody hungry. The two days take 92 s, about 32 ms a game minute and far faster than real time. It uses about 300 MB of memory.

**The opening** of a big town names its side streets: "on Honeysuckle Row and the nine streets off it". It names only a few of its businesses, "with the workplace and thirty-four other places of business, among them a museum, a café and a tailor's", and tells only their ages. Before, it listed all 35 in one sentence. "An optician's" now takes "an".

**Street names.** A city needs up to ten, and the list had eight, so some side streets had no name ("lives at 15 ."). Side streets now also draw from 24 more names, such as Hollyhock Lane, Kettle Street and Treacle Row. The main street still draws from the first eight, so small towns are unchanged. If a pack's list runs out, a side street is named after another: "Back Puddle Lane", "Little Crumpet Street". Six city seeds have no blank addresses and nine or ten named streets each.

`TestTheBigSizes` makes a large town and a city and checks each:
- its size and side streets, and that it validates;
- its side street names;
- its opening;
- its balance;
- that it restores.

`TestParseTown` takes the new sizes. The ten printouts replay unchanged.

Still to do in step 5: a big town played through, its printouts written for the owner to read. Choosing mods before starting already works with `-mod`, and choosing the seed with `-seed` and `regenerate`.

### Step 5, played: a busy street (version 261, 10 December 2026)

A large town was played live for a day ([printout](../printouts/town-42-large-first-day.md)). The first play, on 260, found:
- **Waits stopped every few minutes.** Fifteen `wait 60`s were needed to get from 8:00 to 10:43.
- **Walks were told square by square.** Sixty lines for the walk to the café.
- **The street wasn't named.** "You are on the street" in a town of five streets.
- **Door names could repeat.** House numbers repeat on each street.
- **The journal was wordy.** It also said "You'd like some company." among its "I" lines.

Version 261 (`busyStreetVersion`) fixes them in a town with side streets:
- **Waits.** In a big town, someone passing by stops a wait only if they are family or someone the player likes. Anyone who speaks to the player, comes up to them, or falls still stops it, as everywhere (`long_wait.go`). A long wait no longer tells each passer-by going out of sight.
- **Walks.** The terminal's walk leaves out the doors and people passed and tells only who is noticed for the first time, then where the walk ends (`WalksBriefly`). The café walk is now 18 lines.
- **Looks.** A look names the street: "You are on Hollyhock Lane."
- **Door names.** Where two front doors would share a name, each adds its street: "the Rossi door at 4 Hollyhock Lane". Doors are named again after the cast's flats are added.
- **The journal.** A walk is one line plus the people seen. The feelings are in the player's own words, "I wanted some company." (all town sizes from 261).

The second play found one more problem. "Go home" from inside a shop said "You can't find your way home from here." A route keeps to one floor, and every shop but the workplace is a floor of its own. Now "go home", or "go into" another place from inside a shop, steps out first and carries on, in every town from 261.

`TestBusyStreetWalks` checks that the street is named, that door names are unique, and that "go home" from a side-street shop steps out. Every printout but the large town's replays unchanged. Three tests (two terminal, one simulation) still assumed the old cap of 100 and now use 420. The whole suite passes. The 300-seed mystery check takes 14.5 minutes alongside the other tests, the same before and after 261.

**Bigger than 420?** `measure` can go past the cap. Making towns of 600 and more needed one fix: a town needing more side streets than the main street has room for (16 junctions) now gets fewer, longer side streets. The measure tool's cost per game minute, averaged over its first hour:

| People | In memory | Saving each minute | Memory |
|---|---|---|---|
| 420 | 0.25 s | 1.0 s | 11 MB |
| 600 | 0.55 s | 2.8 s | 17 MB |
| 800 | 1.0 s | 5.3 s | 21 MB |
| 1000 | 2.0 s | 9.9 s | 26 MB |

That is still faster than real time at 1000, but the cost grows with the square of the town, because everyone looks at everyone on their street. Towns of 800–1000 need level of detail first: people out of the player's sight thinking less often. The cap stays at 420 until then.

Still to fix, from the second play: in the tidy layout some lines of a long walk have bullets and others don't.

### What bigger towns cost now (13 December 2026)

The owner's request: 18 people is hardly a town. Real games should have 150 at the least, and as many as a decent server can run, possibly thousands. The village and town sizes stay for development and tests.

Measured with `sloptown measure -sizes 150,420,1000 -minutes 120 -saved-minutes 30`, seed 42, one core, over two busy morning hours from 7:00:

| People | Per game minute | Slowest minute | Memory | Save per game hour |
|---|---|---|---|---|
| 150 | 35 ms | 0.16 s | 9 MB | 3 MB |
| 420 | 0.64 s | 2.3 s | 21 MB | 8 MB |
| 1,000 | 5.8 s | 44 s | 48 MB | 19 MB |

Memory is no limit. Time grows far faster than the number of people: 2.8 times the people cost 18 times the time. A CPU profile of 30 minutes in a city of 339 on seed 42 shows:
- 37% in `recordWitnesses`, mostly `sightOf` and `opaqueCells`: every event checks every person in town for line of sight;
- 24% in `smallTalk`: each person scans every townsperson each minute, via `talkSpot`, `smallTalkFree` and `homeAt`;
- 13% in `breakfast`.

Next, the speed work: check only those who could possibly see or hear, index who is where, then level of detail. No behaviour may change. The top size is set from the table that work produces.

### Slop city: thousands, and a city of 150,000 (owner idea, 14 December 2026)

The owner asked whether towns could have thousands of people, or a city of 150,000, which would need transport. Not designed in detail or built. From the table above:
- **Thousands** look possible after the speed work already planned: only those who could see or hear an event check it, an index of who is where, and people talk only to those near them. Today 1,000 people take 5.8 s a game minute; the work must bring that well under a second.
- **150,000** needs a different way of running the town, as cities in other simulations do: **level of detail.** Everyone keeps their own life, but only the streets near the player, and wherever something is happening, run minute by minute. Further away, a district runs its people's days in coarse steps (at work, at home, out) and catches up exactly when the player arrives or something there matters. The rules don't change, only how often they're asked. Saves keep each person's state, not every minute, and the save per game hour must shrink to match.
- **Districts.** A city is made of districts, each like a town of today: its own streets, shops, council ward and stories ([several stories](narration-engine.md)), drawn by the seed.
- **Transport, fitting the era.** Trams, buses, trains, a ferry or carts by the seed, with stops as places and timetables on seeded ranges ([travel](travel.md)). It fits everything else:
  - the player and townsfolk ride the same way, can miss one, and meet people on board;
  - drivers and conductors are jobs; fares are money ([money](money.md)); the law rides too;
  - deliveries between districts go by it, so a late tram is a broken link in a supply chain ([supply chains](supply-chains.md));
  - the harsh weather pack can stop it ([mods](mods.md)).
  - **A lot more ways to get about** (owner, 27 December 2026), each where the era and the setting fit: a subway, trams, buses, trains, taxis, carts and carriages, ferries and boat taxis, and lorries for deliveries.
  - **Riding with people is like walking with them** (owner, the same day): you can ask someone along, sit with them, and talk all the way, by the same rules as walking together ([travel](travel.md)). Strangers sit near you too, and any two people on board can get talking or be overheard.
  - **In future towns people fly** (owner, the same day): small flying craft in place of cars, for taxis, deliveries and getting about.
  - **Use as many of the pack's pictures as possible** (owner). The sprite pack we already use (1-Bit Pack, CC0) has, by column and row in its sheet, looked at 27 December 2026 and mostly unused:
    - *flying:* two saucers (14,19 and 14,20), two winged craft (12,21 and 13,21), a stubby one (14,21), two rockets (33,21 and 34,21), a tall rocket in pieces (15,20 and 15,21) and a satellite (15,19);
    - *on the water:* three small boats (9,19, 10,19 and 11,19);
    - *on rails and roads:* two train fronts (9,20 and 10,20), a van or carriage (8,19), a flatbed and a box lorry (two pictures each, from 12,19 and 12,20), and carts (9,21 to 11,21).
- **The server.** A city is what the multiplayer server is for ([end goal](end-goal.md)): several players in different districts at once. Level of detail and several players fit together like this (the owner asked, 14 December 2026):
  - **The detail follows every player.** Each player brings a bubble where the streets around them run minute by minute; players on the same street share one. Districts with nobody in them run coarse. The server's cost grows with the number of bubbles, not the city's size, which sets how many players a server can take.
  - **Arriving.** A district a player walks into first catches up to the shared clock, then runs in full. Catching up depends only on the seed and what has happened, never on who arrives or when, so two players arriving an hour apart find the same district.
  - **Consistent, not identical.** A coarse step can't give exactly what minute-by-minute play would have; that's the trade. It must be the same for everyone, saved, and never contradict something a player saw.
  - **Far-off happenings.** A fight, a fire or a delivery due in a coarse district runs that spot in full for a while, player or not. Anything crossing districts (a call, a letter, a tram, news going round) goes as an event, which a coarse district takes in at its next step.
  - **One clock.** On a server nobody skips ahead alone: the clock runs at a set pace, faster than real time, and a waiting player waits at that pace or sleeps. Single player keeps its free waits. Question for the owner: how waits should work with several players. **The owner's answers (15 December 2026):**
    - A waiting player waits at the server's pace while everyone else plays on.
    - Multiplayer has a time limit on each prompt, as hard mode does, so one player who is away can't hold up the town. Easy mode's helps, such as the notes after each command, can stay.
    - Servers differ in pace, set by whoever runs them: some players want a tick every 30 seconds to a minute, others every 5 minutes.
    - When every player has entered a command, the tick can come sooner than the set pace, because there's nobody left to wait for.
    - With thousands of players, nobody can hold the whole town up: "if a player goes AFK, the whole town is waiting for its tick just for one person."

Order: the speed work and thousands first; districts, level of detail and transport after; a city last. Small towns stay for tests.

### Every town its own map (owner, 26 December 2026)

The owner asked whether the town map is "pretty much the same thing just the businis get moved": "if so that needs to change it needs to be more random." It was. Drawn side by side, every big town was the head of the street at the top, a street running south, and four or five straight side streets, all twelve doors long, running east or west and bunched at the far end.

**Built** (`side_streets.go`, `street_plan.go`, `town_plan.go`):
- **Side streets run all four ways,** three to fourteen doors long, off the main street or off each other, wherever the seed finds open ground. They're laid on one sheet with the main street, so no two cross, and the town map draws every street where it really is.
- **The main street has more shapes:** a winding one, bent two or three times either way; bends and squares that go west as well as east; and it leaves the head of the street at a different place.
- A town already being played keeps the streets it was made with.
- `TestBigTownsAreLaidOutDifferently`: over four large towns, streets run all four ways, no two lie on the same ground, and every front door can be walked to.

**What it showed up, and fixed:**
- **People set off by how far it really is by street** (`streetSteps`), not by the straight line between two squares that may be on different streets. Workers and council members in the furthest streets came late.
- **Nobody's way leads through a doorway.** On a bend two front doors can stand side by side, and in a town of one street the way could be reckoned through both. Four council members paced up and down in front of a locked shop all evening and never reached the meeting. `TestACouncilMeeting` covers it.
- People had lunch out half an hour's walk away and came back to work an hour late. They choose somewhere near enough to eat and be back.
- A shopkeeper noticed that a delivery hadn't come only in one minute of the day, and never asked for help if they were on their way back from a break just then. They notice when they're back.
- On a bend, a shop's front was hidden behind the side of the house next to it on the map.
- Someone up already as the town starts isn't hungry from the day before.

**Still the same in every town:** the open head of the street, five squares by four, stands at the north end, and the main street runs on south from it. Villages have only the one street. Rivers and hills cross only the main street.

**For the cities** (step 21, after transport, which the owner will test them on): water with bridges on more than one street, and tall buildings. The owner, the same day: "for big maps some building might have 5 floors or more right?" Yes: apartment blocks with a shop on the ground floor and homes stacked above are planned below, and five floors or more goes with them. Today a building has two floors at most.

### Town shapes: hills, bridges and layered streets (owner, 15 December 2026)

The owner asked whether the map will have changes in height: underpasses, apartment buildings and overpasses, as in a dense city like Osaka, and whether a seed could make one. Not built.

**The seed picks the town's shape** from a list, as it picks why nobody leaves, and packs add shapes:
- flat;
- hillside, with steep lanes and steps;
- a river with bridges;
- a harbour below a cliff, reached by stairs;
- a dense layered city.

**Which sizes** (owner's answer): large towns and cities can be layered when the era fits (from the railway age on, present day and future). Villages and small towns get hills, rivers, bridges and stairs down to a harbour.

**How it fits the simulation.** Each place already has its own floor plan, joined by doors and stairs. The simulation reasons about places, not 3D squares, so layers are more places joined in new ways:
- **Places on levels:** a raised walkway over a busy road, shops under the railway arches, a sunken market, an underpass, an elevated railway with its stations. Apartment blocks have a shop on the ground floor and homes stacked above.
- **Ways between levels:** stairs, ramps, lifts that can be out of order, escalators, footbridges and tunnels. Each one takes time and can be crowded, and someone can be met on it.
- **Seeing and hearing by height:** someone on a footbridge sees the street below, but those below don't look up unless something draws them. A train overhead drowns out talk for a moment, and rain drips from the walkway above. These are the ordinary sight and earshot rules, with height added.
- **Missing people:** someone can be one level above you. A wait can stop for "someone crosses the footbridge overhead" (if they're someone it should stop for, [passing by](depth.md)).
- **The map** shows one level at a time, names the level, and marks the stairs and lifts. Two-button play and screen readers work as on every other screen ([terminal](terminal.md)).
- **Districts can differ:** a dense layered district beside a flat, quiet one.
- **The packs use it too:** harsh weather floods an underpass, and a lift out of order is a broken link for anyone carrying goods ([supply chains](supply-chains.md)).

**When** (owner's answer): with the big cities, alongside districts, transport and level of detail, since layers matter most in dense places. Hills, rivers and bridges for smaller towns can come earlier.

### New games are large towns (13 December 2026)

The owner's decision: real games have 150 people or more. `town -play` with no `-town` and none of the practice options (`-practice`, `-resident`, `-generated`, `-workroom`, `-second-table`, `-minute-clock=false`) now makes a new game in a large town, 150 to 200 people. `-town workplace` gives the practice workplace that used to be the default. The village and town sizes stay for development and tests, and the tests in `cmd/sloptown` keep the workplace as their default (`new_game_test.go`). The smoke command doesn't use `town`, so its hash is unchanged.

[The base game printout](../printouts/town-42-base-game.md) was played again live in seed 42's large town of 159. Two crowd fixes in the terminal came out of it, and neither changes any other printout:
- **Long waits.** When more than eight people pass during one wait, they're told in one line, "While you wait, you notice 54 people.", as walks already were, with each person listed once (`walk_notices.go`). Up to eight are told as before. Before, waiting from morning to noon on Honeysuckle Row gave about fifty lines of "You notice …".
- **Movement.** When more than three people draw closer or move away in one turn, only those coming within about three squares are told (`narration.go`).

Still to fix, found while playing:
- "story" misses a whole morning out: it says "The morning passed quietly on the street" after the workplace, the café, talk and the mint.
- One laying coop of 171 eggs serves the whole town from the main street.
- "You head home." is told twice.
- The journal gets a line for every person seen, and has slips: "I made your way there.", "You give the mint sprig to the clerk.", "I saw the Oluwaseun Farah".

Checks:
- `go test -p 1 ./cmd/sloptown ./internal/storage/lexicon ./internal/view` passes, including `TestNewGamesAreLargeTowns`.
- Every printout replays.
- The smoke hash is unchanged.

`TestSaveReopensAfterPassingOnAnOverheardCheckIn` keeps the village base game's commands in the test itself, since the printout's script changed.


### A busy morning in the story and journal (14 December 2026)

In large towns the look-back now counts conversations the character took part in, their own gardening, gifts and meals, and firsthand observations from their notebook. A gap in a busy morning no longer makes the whole morning quiet. The six main moments still favour weightier events. On seed 42 the four conversations, harvest and gift make the cut. The watering stays in the journal. The recap still calls the mint a sprig and the breakfast something to eat.

The terminal offers `story` under Journal and more. A walk home announces going home once, on arrival, while keeping the step out of a shop. The journal says “I made my way there” and “I gave the mint sprig to the clerk”, drops the article before residents’ names and leaves out empty replies when a visitor’s question is cancelled.

The journal groups incidental faces until the walk home ends or the date changes. People spoken to or seen acting keep their own lines. The first and last sighting indexes retain individual names and locations. The tally counts distinct incidental discoveries, so it needn't match every person who passed during a wait. The single laying coop remains a separate issue.

- Passed `go vet ./...` and `GOTMPDIR=$HOME/.cache/slop-gotmp go test -p 1 -timeout=60m ./...`. The README smoke run returned `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5` twice. Checked the eight new SQLite phrases against the SQL and ran the integrity check.
- Replayed all 18 scripted printouts. Recorded [the base game](../printouts/town-42-base-game.md) again for the two days’ recaps and single home announcement, and [the large first day](../printouts/town-42-large-first-day.md) for Esther’s conversation in the recap and book and 31 passers-by in one journal line. The other 16 matched. The village ordinary play note describes a test covered by the suite.
- Played a large seed-42 town with Down and Enter in a pseudo-terminal. Greeted the porter, chose a numbered reply, watered the planter and waited to 12:10. The calendar, story and journal were reachable. The story recalled the porter and the watering. The journal counted 67 people in passing. Also read the two-day base-game journal.
- Tested against the initial merge of main at 077e030. Main advanced during the checks. Its new supply-chain phrases and these eight additions need to be kept together when merging the word list.

### Merged with the weather and money work (14 December 2026)

Merged into main as a0f6db6, after streamlining, the weather and the money steps. The word database kept main's and took this branch's eight phrases. Every printout was replayed: all the same except town-42-base-game and town-42-large-first-day, which both sides had changed; read and recorded again from the merged code. The full suite passed on the merge (simulation 2570s), and the smoke hash was unchanged.
