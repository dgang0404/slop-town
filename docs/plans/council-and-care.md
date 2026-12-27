# The town council and the hospital

Owner requests, 14 December 2026. Worked out in detail below ("The design in detail"). **Status, 24 December 2026:** the council's five parts and the hospital are built (roadmap step 12, below); the shelter and the council matters still to build are listed under "Still to build".

## The council

The base game's town is socialist: nobody goes hungry, there's a good shelter, and the town's work and money are shared out fairly ([money](money.md)). It gets a political structure to match.

- **A council of townsfolk.** The town is run by a council drawn from its own people: a seeded number of members, with a seeded pick of names for the body and its meeting place from a list (a town hall, a meeting house, a co-operative hall), fitting the era.
- **What it decides.** Things the simulation already has: wages and the shelter, which shops open, prices in a shortage, help for a supply chain that keeps breaking, where a new farm or garden goes. Its decisions are events, and townsfolk hear of them and talk about them.
- **Meetings.** Open meetings at a seeded time, where anyone can come, listen and speak. Who's on the council and what it decided is news like any other.
- **Joining.** The player and townsfolk who aren't on it can try to be: stand when a seat comes up, be put forward by people who trust them, and be chosen by the town. Trust, charm and how well known someone is matter, and nature decides who wants to. Anyone can lose a seat the same way. Same rules for everyone; nobody is guaranteed a seat.
- **The law answers to it.** The constable keeps the law the council sets ([law and combat](law-and-combat.md)).
- **Other forms of government** belong to a political pack, later ([mods](mods.md)).

## The hospital

Every town has somewhere to be looked after, its kind by the town's setting and era: a seeded pick from a list such as a cottage hospital, an infirmary, a clinic, a health centre or a hospital, with nurses, doctors and porters among the townsfolk, many to a post in a big town ([big town](big-town.md)). The doctor's surgery stays as a street business.

- **Free care**, as fits the town.
- **Who comes.** Anyone hurt in a fight ([law and combat](law-and-combat.md)), anyone who falls ill (the care chain in [supply chains](supply-chains.md)), and later the hungry and the tired ([food and sleep](food-and-sleep.md)). Wounds and illness are told as states, never numbers.
- **Getting better** takes seeded time in a bed, visited by those who care; townsfolk notice who's missing and why.
- **Supplies** come by a chain from the pharmacy like any other good.

## The owner's answers (14 December 2026)

1. **Order:** left to us. It comes after money (shelter and free meals first, since the council decides them), before the chains as data.
2. **How the council is chosen** follows a socialist society: the town's own people choose, at open meetings, by the base game's rules. Other ways of choosing, and every other form of government, are a seeded mix in the political pack, later.
3. **Corruption** and other forms of government belong to the packs, not the base game.
4. **Death:** in a town where people can die (the mystery mod), the hospital deals with death as a normal town's would.

## The design in detail (14 December 2026)

### What the code has now

- Money: wages paid at the end of each shift, prices, buying, loans between people (`money.go`, `loans.go`). Nobody goes hungry yet only because nobody can run out of food.
- Wounds: a hidden `Hurt` from 0 to 8, bruised, hurt or down, healing with time (`fight.go`). Nobody tends them.
- The law: a station, officers and arrests (`law.go`, `arrest.go`). Nobody sets the law; it's simply there.

### The council

**As data:**

| Table | Columns | What it holds |
| --- | --- | --- |
| `council_form` | setting, names, hall_names, members_least, members_most, term_days | What the council is called (the town council, the co-operative, the colony assembly), where it meets, how many sit on it by town size, and how long a seat lasts in game days. A seeded pick from the lists. |
| `council_matter` | id, kind, words, effect | What it can decide, each tied to a rule the simulation already has (below). |

**In the simulation (`council.go`, new):**
- **Members:** at a new game, the seed seats a seeded number of grown-ups. They lean toward the trusted, the well known and the outgoing, never the player, and keep their own jobs.
- **Meetings:**
  - on a seeded weekday evening, every week or two, at the hall;
  - anyone can come, sit and listen;
  - with Up/Down + Enter, anyone can speak on a matter at a set point in the meeting.
  
  A meeting is a few turns of the story, like a showing: matters raised, a few voices, a show of hands.
- **What it decides,** each a real change in the simulation, never just words:
  - **Wages and the budget:** wages a seeded step up or down within the range, paid from the council's budget, which taxes fund.
  - **The shelter and the free meals:** opening hours, and who runs them. Nobody is ever turned away in the base game.
  - **A broken supply chain:** when a chain has broken often, the council can add a carrier or a second supplier, which is streamlining by decision.
  - **Opening a new place:** when the town lacks something it could have (a second worker in a large town), a new business by the setting's list.
  - **Town days:** which of the town's own days to hold this year, and when ([town calendar](town-calendar.md)).
  - **The law's hours and patrols,** within what the law can do in the base game.
  - **A matter raised by anyone:** someone at the meeting asks for something the town can do (a bench by the pond, a lamp on a dark lane). The council agrees or not.
- **How a matter is settled:**
  - each member votes by nature, by what they've heard in town, by whom they trust, and by who spoke;
  - a good word from someone a member trusts can sway them;
  - nothing is decided for the player's convenience.
- **Afterwards:** the decision is an event; townsfolk hear of it, talk about it, and the paper prints it ([town news](town-news.md)).

**Joining:**
- When a seat comes up (term's end, a member moving, retiring or dying), anyone can stand: the player with `stand for the council`, townsfolk by nature (outgoing, caring about the town).
- At the next meeting, the town chooses by a show of hands. Each person present votes by trust, liking, how well they know the candidates, and what they've heard.
- A member can lose their seat the same way at their term's end.
- Being on the council is a little standing in town and a little more to do: meetings to attend, matters brought to you by people you meet.
- Same rules for everyone; nobody is guaranteed a seat.

### The hospital

**As data:**

| Table | Columns | What it holds |
| --- | --- | --- |
| `care_place` | setting, size, names, roles | What the town has by setting and size: a cottage hospital, an infirmary, a health centre, the colony's med bay. Who works there: nurses, a doctor, porters, a matron or ward sister. |
| `condition_state` | id, kind, words, days_least, days_most | The states someone can be in, told in words: bruised, hurt, down, feverish, tired out, and in the mystery mod, dead. How long recovery takes, seeded per person within a range. Packs add states (the health pack's illnesses). |

**In the simulation (`care.go`, new):**
- **Who goes:**
  - someone hurt (from `Hurt`), by how bad it is and their nature: the stubborn limp home, the careful go in;
  - someone found down is carried there by an officer or a strong passer-by;
  - later, anyone ill from the health pack.
- **What happens:**
  - a bed on the ward, with care from whoever is on shift;
  - recovery takes a seeded while, quicker with good care (the nurse's skill) and rest;
  - the care is free.
- **Visiting:**
  - visiting hours; those who care come, by closeness and nature, bringing flowers ([florist](workplaces-and-economy.md)) or grapes;
  - a visit warms the patient and counts as time together;
  - townsfolk notice who's missing from their usual places and ask why.
- **The player** can be the patient, a visitor, or work there (a porter, a nurse with the right stats).
- **Supplies:** bandages and medicines come by a chain from the pharmacy and apothecary. A broken chain slows care a little, never stops it.
- **Death:** in the mystery mod, the hospital deals with a death as a normal town's would: the doctor certifies it, the undertaker is called, and the funeral the town already has follows.

### Steps

(After money, and before the chains as data, as agreed.)
1. **The council's form and members.**
   - Test: every setting has its form; members fit the seeded range and lean toward the trusted.
2. **Meetings and decisions:** wages, the shelter, a broken chain, a new place, each changing the simulation.
   - Test: each kind of matter changes its rule; votes follow nature and trust; the same seed gives the same outcome.
3. **Joining:** standing, the show of hands, losing a seat.
   - Test: a trusted, well-known person wins more often; a stranger rarely does; the player is treated the same.
4. **The hospital:** going in, care, recovery time, visiting.
   - Test: someone down is taken in and recovers in their range; visitors come by closeness; care is free.
5. **Supplies by chain, and death in the mystery mod.**

## Roadmap step 12: the council (20 December 2026)

The owner, 20 December 2026: "start this part: the council: you can try to join it. It brings the free kitchen, rations when a food chain breaks, and the plays' last moment, a rise to office." The base game's council only; every other form of government is the political pack's ([mods](mods.md)). Built in this order, each its own commit: the hall and the members, meetings and decisions, standing for a seat, the free kitchen and rations, a rise to office.

### Part 1: the hall and the members (built 20 December 2026)

- **The hall** (`council.go`): every sized town has one, on the street's far row beside the graveyard (the row's other plot) or on a row of its own, so no home or shop moves for it. Its name is a seeded pick by setting from `council.sql` (town hall, community hall, meeting house, assembly rooms, co-operative hall, assembly dome, common house), open 9 to 21 for the evening meetings. Its fund is the council's budget, which taxes fund ("Still to build", below).
- **Its clerk** is a grown-up with no other work, the seed's pick, but only if that leaves someone free (as the law does) and leaves enough for the people a game asks to place (`given.go`). Otherwise the council keeps the hall itself, with no clerk.
- **The council's name** is a seeded pick by setting (the town council, the parish council, the colony assembly, the rebuilding council, the co-operative and others).
- **The members:** at least three, a seeded three to five plus one for every 80 townsfolk (`councilPeoplePerSeat`), never more than a third of the grown-ups, always an odd number so a vote has a winner. They lean toward the well known (how many like or trust them), the charming and the outgoing, with a seeded share of luck, and are never the player at the start. They keep their own jobs. Seats come up one after another across a seeded term of three to six weeks, so one is up every so often.
- **Checks:** `TestEveryTownHasACouncil` (seeds 3, 42 and 77, villages and towns) and `TestTheHallStandsBesideTheGraveyard`. Older tests that list a town's places now leave the hall out as they do the station.
- **Two older tests changed by the hall, and why.** The hall moved people's days enough to show two gaps in tests, not in the game:
  - `TestBadNews`, seed 1: the victim's housemate became the clerk, walked home when the hall closed and found the body. The finder feels it when they come across it, before it's known in town; the test only watched moods once it was known. It now watches from the moment the body is found.
  - `TestSeekersTalkWithWhomTheySought`, seed 1: the one visited asked their visitor along on a walk, and they talked as they walked. Walk talk keeps its own pace (`walk_together.go`); the test now leaves it out, as it already left out walking off.

### Part 2: meetings and decisions (built 20 December 2026)

- The council meets at its hall on a seeded weekday evening, every week or every other week as the seed has it, for an hour from a seeded time between half past six and half past seven (`council_meeting.go`).
- Members always go. Anyone else goes along by a habit of their own and how outgoing and warm they are, and walks there like any other evening out; children don't.
- The longest-sitting member chairs. A meeting takes up at most two matters: another carrier for the business whose deliveries went wrong most in the past week (two bad days or more), and wages a step up or down.
- On each matter up to three people speak, the outgoing first. The player can speak for or against it once, with `council for` or `council against`, or just sit in with `council`. Anyone at the hall hears it all.
- Members present vote by a show of hands: a seeded lean of their own, their nature (the warm lean toward higher wages and helping a shop), and the voices they heard, as far as they trust and like each speaker. Too few members there and the matter waits.
- What passes changes the town. A wage step is a tenth of every wage, at most two steps either way. Each added carrier makes that business's chain steadier, at most two carriers a business. Decisions are kept with the council and saved.
- Checks: `TestACouncilMeeting` (opens, takes up matters, the player speaks, hands go up, decisions kept and saved, members walk there), `TestAVoiceSwaysTheTrusting`, `TestTheCouncilChangesTheTown`.

### Part 3: standing for a seat (built 20 December 2026)

- A seat comes up when its term ends, and the next meeting takes it first (`council_seat.go`). Whoever holds it stands again unless the seed has them step down (one in ten to three in ten, by person); anyone who put their name down stands; and now and then someone well known stands on the night.
- The player puts their name down at the hall while it's open, or during a meeting, with `council stand`. When their seat comes up they can say their piece with `council for`.
- Each who stands says their piece, then everyone grown at the meeting puts a hand up for the one they like and trust most, by a lean of their own; those who stand vote for themselves, and the player's hand goes only as they spoke. The tally is told ("Hands go up: 3 for Xiomara Bianchi and 2 for you. Xiomara Bianchi keeps the seat."). Ties go to the holder.
- The winner sits a new seeded term. A member who loses goes back to being one of the town, the player too. If nobody stands the seat stands empty, but the council never falls below three: then the holder carries on.
- The player on the council votes on other matters only as they spoke; a member's hand otherwise goes by their nature, as in part 2.
- Words read through on seed 42: "puts raising the town's wages a step to the meeting" became "puts it to the meeting: raising the town's wages a step", and a chair whose own seat is up says so.
- Checks: `TestStandingForASeat`, `TestHandsForTheTrusted`.

### Part 4: the free kitchen and rations (built 21 December 2026)

- The council keeps a kitchen at its hall, serving at midday and early in the evening at seeded times, an hour to an hour and a half each (`council_kitchen.go`). Anyone grown sits down to a plain hot meal there for nothing with `kitchen`, once a sitting, eaten in company like any meal: hunger put right and the days without food counted back to nothing.
- On a day a food chain breaks (the greengrocer's, the butcher's or the fishmonger's deliveries go wrong), the kitchen hands out rations instead: they fill, and lower the mood a step. The meals and rations are word lists with no meat in them, so a vegan-only town reads the same.
- Townsfolk who are hungry with nothing in their larder, or have gone a day without food, walk there when they're free, ahead of a visit or a stroll; now and then someone hungry goes for the company. Anyone at the hall sees who sits down.
- Larders still fill every morning ("food at home, for now", food-and-sleep.md), so a broken chain doesn't empty them; the rations are what the town gets instead of fresh food that day.
- Walking to the hall from anywhere in a big town now uses the trip into a place (travel.go), for the meetings too: in a large town the first way only knew the main street, and people turned back on a side street.
- Checks: `TestTheFreeKitchen` (the sittings, once each, fed, a ration day's ration and its lower mood, saved), `TestTheHungryGoToTheKitchen` (in a large town, with food chains).

### Part 5: a rise to office (built 21 December 2026)

- The plays' last moment ([narration engine](narration-engine.md), step 2). A seat settled at a meeting is carried on its event, and gives three new beats (`beats.go`, `council_seat.go`): **office** for whoever took a seat from someone, **unseated** for the one who lost it, and **stood** for whoever stood and lost. Keeping a seat is no beat. A rise to office is also a town-wide moment for the town's story.
- The histories follow it: Henry IV Part 1's "Honour earned", Henry V's "An accord" and Henry VIII's "A new beginning" can be reached by a rise to office; Richard II's "What was lost" and Richard III's "Called to account" by losing a seat; Henry VI Part 1's "Factions form" by standing and losing. Weights: office 7, unseated 6, stood 3.
- The day's recap said it in the first person ("I took the council seat Ada Moss held."). The recap was taken out with the journal on 21 December 2026 ([follow-ups](follow-ups.md)); the seat still changes hands as before.
- Check: `TestARiseToOffice`.
- With part 5 the council's five parts are built.

### Step 12 hospital work

Built on the same branch as the job centre and the undertaker's; their shared checks are in [workplaces](workplaces-and-economy.md#step-12-checks-across-the-three-places). Death and funerals: [the undertaker's](workplaces-and-economy.md#step-12-undertakers) and the [murder mystery](murder-mystery.md).

Built the ward, free care, visiting, supplies and jobs. The ward has its own street plot and takes names from the setting and size. The surgery still trades separately. The care commands include `care be seen`, `care treat NAME` and `care visit NAME`. Wounds, exhaustion and hunger use existing states. The health pack keeps serious illness. Death arrangements follow with the undertaker.

Played a nurse in large town 42, reached the general hospital and dressed a wound. The first preview exposed a missing job list because the names loaded too late. Fixed this and checked the preview again. The ward test passed on large towns 11, 42 and 77, including restoring each town and checking timed free care for the player and a resident. The street, town size and looking checks passed. The SQL rebuild and comparison passed.

Owner's answers for step 12. Fight injuries, hunger and exhaustion are the base ailments. Where there is no free grown-up to hire, a resident can cover a ward round outside their usual shift. The hospital can still advertise through the exchange.

The doctor can now certify the death after the town hears the news. The existing funeral carries on even if the ward is uncovered. The undertaker's results are in the workplace plan.

The large-town visit and rounds test passed. A doctor shortened the stay, a visitor came during visiting hours and the patient left fed and rested. Staff and visitors have to be free, including having attended to their own needs.

## Still to build (24 December 2026)

What the design above promises and parts 1 to 5 didn't build, in one place:
- **The shelter: built, 26 December 2026** (`shelter.go`). Every sized town has one, a public place named for its setting (a night shelter, a bunkroom, a guest house), open day and night, with beds in a row and a warden the council's budget pays; a village with nobody free has no warden, and the door is still open. Anyone grown can `sleep` there, player or townsperson. With every bed taken a mat is unrolled, and nobody is turned away or asked to pay. The free kitchen's meals are served there as well as at the hall. A townsperson who lives alone goes there for the night when they're out of work and short of money, and a few by nature live there and take to the arcade. Nobody loses a home in the base game yet; when something can take one, the shelter is where they go. Test: `TestTheShelter`. Still to come: the council settling who runs it.
- **Taxes fund the council's budget** (owner, 24 December 2026: "it is always taxes"). Today the budget is a seeded fund. Places and wage earners are to pay taxes into it, and it pays the officers, the free kitchen, approved builds and the shelter. The rate and how it's collected come with money's later steps (roadmap step 18), and the political pack's other governments tax their own ways.
- **The other council matters.** Part 2 built two (another carrier, and wages); the design's other matters (the shelter, shops opening, the town's own days, the law's hours, new places, a matter anyone raises) are still to come, each with the step that brings what it decides on.
- **Building decisions** belong to the council too, from the [building pack](mods.md#a-building-and-construction-pack): asking for a plot, paying for approved builds, giving out unused buildings and taking buildings handed back.
- **Rations by difficulty: built, 27 December 2026** (`council_kitchen.go`). On a day a food chain breaks, on easy and medium food is still found and people only grumble. From hard up, a seeded 25 to 45 in a hundred homes don't get their larder filled that morning, and the kitchen has only so many rations (a seeded 5 to 10 for every hundred people): once they've gone, whoever comes is told so and goes without. The same for the player as for anyone. `TestSomeGoShortOnHard` (seed 42, large town, 97 homes): nobody short on easy or medium; on hard and super hard 29 larders missed and 15 rations. The kitchen's own tests still pass.
- The command is `council stand` as built (the design's `stand for the council` above reads as that).
