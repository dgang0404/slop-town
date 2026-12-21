# The town council and the hospital

Owner requests, 14 December 2026. Worked out in detail below ("The design in detail"). Not built.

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
  - **Wages and the shared pot:** wages a seeded step up or down within the range, paid from the town's shared money.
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

### Step 12 hospital work

Built the ward, free care, visiting, supplies and jobs. The ward has its own street plot and takes names from the setting and size. The surgery still trades separately. The care commands include `care be seen`, `care treat NAME` and `care visit NAME`. Wounds, exhaustion and hunger use existing states. The health pack keeps serious illness. Death arrangements follow with the undertaker.

Played a nurse in large town 42, reached the general hospital and dressed a wound. The first preview exposed a missing job list because the names loaded too late. Fixed this and checked the preview again. The ward test passed on large towns 11, 42 and 77, including restoring each town and checking timed free care for the player and a resident. The street, town size and looking checks passed. The SQL rebuild and comparison passed.

Owner's answers for step 12. Fight injuries, hunger and exhaustion are the base ailments. Where there is no free grown-up to hire, a resident can cover a ward round outside their usual shift. The hospital can still advertise through the exchange.

The doctor can now certify the death after the town hears the news. The existing funeral carries on even if the ward is uncovered. The undertaker's results are in the workplace plan.

The large-town visit and rounds test passed. A doctor shortened the stay, a visitor came during visiting hours and the patient left fed and rested. Staff and visitors have to be free, including having attended to their own needs.
