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

## The owner's answers (14 December 2026)

"We keep on bumping against this bakery stuff."
1. **Order: first.** It's foundation, so it comes before the rest of the Shakespeare work, mentors, finishing the mystery and the newspaper.
2. **Settings: present day, one historical setting and one future setting** to begin with, to prove the filter works. Packs bring more.
3. **The player's job, chosen at the start of a new game:** pick a job the town has; let the seed pick one; or start with no job and **apply for one** in play. Applying is open to townsfolk too, by the same rules: someone out of work, or wanting a change, asks at a place that needs hands.

## Steps

Each step keeps the tests and printouts passing, and is played in a large town with a printout read through.
1. **Setting as data.** The `setting` and `place_in_setting` tables, with present day, one historical and one future setting. The seed picks the setting, and the town's places, names and words are filtered by it. The ERD is regenerated.
2. **Roles for each place.** `place_role`, with seeded staff numbers. Every place is staffed by its roles.
3. **The player's workplace from any place.** The player's own workplace stops being a special food place: it's any place in town, under its roles and tasks. The bakery becomes one kind of place among the rest. This is the big step: the kneading bench, the baker, the porter, the clerk and the second table are taken apart into ordinary roles and tasks. The old test seeds are re-recorded.
4. **Choosing a job at the start, or applying.** The new-game choice, and applying for work in play, for players and townsfolk alike.
5. **New places:** the hospital, the fire station, the council, the casino, the goods yard's dispatcher, farms and a mill, and a depot. Each comes with roles, tasks and what it does in town, one or two at a time.
6. **The economy:** places trading through their chains, with the goods yard keeping them in step.
