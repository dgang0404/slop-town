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
  - Today's small towns and the bakery stay, for developing and testing each step quickly.
  - When the owner wants to see progress, a big town is made and its printouts read.
  - There's no full regression run after every change.

## What stands in the way

- **Turn time.** [Procedural towns, step 4](procedural-towns.md#step-4-measuring-the-top-number-1-december-2026) measured a saved minute at about 9.5 ms with 96 residents and 17 ms with 192, against a budget of about 5 ms. Most of the cost is sight along one long street, where everyone can see everyone. That measurement is why a custom town is capped at 100.
- **One street.** Every home and business stands on one street. With 150 people it would be about 60 rows long.
- **Fixed roles.** The baker, the porter, the guest and the clerk are written into the rules and many tests. A big town needs them to be ordinary seeded people with jobs.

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
   - Every workplace has a number of workers drawn from its kind and the town's size: the bakery has bakers and counter staff, and the library has a librarian and helpers. Each job has shifts, so several people share it.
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
