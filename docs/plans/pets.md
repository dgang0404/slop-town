# Pets

Owner's answers, 15 December 2026. Implemented below. Comes with small gardens as hobbies (roadmap D3), after bug collecting step 2. It builds on the master design's animals section (30): an animal's kind sets its biology and senses, and each one has its own nature on top.

## Which pets

A seeded list per era and setting: cats, dogs, birds, rabbits, fish, a tortoise, and so on. A colony or other future town keeps something of its own. Packs add kinds. Each pet is a seeded individual, never one fixed name or one fixed temperament.

## What a pet is like

- **Its own nature, from the seed:** introverted, bold, greedy, lazy, clingy, aloof. It learns who is kind to it, who isn't, and who feeds it. It has favourite spots, and its routine changes with time.
- **Shown only by behaviour.** A pet talks the way its kind does: posture, tail, purring or growling, coming close or keeping away, following someone, hiding. It never speaks or knows what people know. No number is shown.
- **Memory and learning** stay within what that kind of animal could plausibly notice and learn.

## Care

- Feeding, walks for the kinds that need them, a place to sleep, and the vet where the era has one ([council and care](council-and-care.md)).
- A neglected pet grows wary, thin and unhappy, and may wander off, but no pet dies of neglect in the base game. That matches nobody starving ([food and sleep](food-and-sleep.md)). A pack can change it.
- Care is a task like any other: done by hand or by roll ([how a shift plays](workplaces-and-economy.md)). Pet food and supplies come through the [supply chains](supply-chains.md).

## Pets and people

- **Social glue.** Dog walkers meet in the park, neighbours talk about their pets, and a friendly pet can warm someone to its owner. A pet can also start a quarrel: a dog that digs up a neighbour's garden, or a cat after someone's fish.
- **Going missing.** A pet can wander off. Whoever comes across it may bring it home, keep it, or pass the word on. It's a small seeded story, never forced, and never announced to the player.
- **The same for everyone.** Townsfolk keep pets by their nature and their home, and the player keeps them the same way. Some people love animals, some are wary of them, and some are allergic.
- Pets go through the shared systems ([pastimes](pastimes.md), "Every game, task and job touches the whole person"): mood, social energy, routine, money, memories and talk.

## Getting a pet

Several ways, the same for the player and townsfolk:
- some townsfolk start with pets, by seed;
- a stray may take to someone and follow them home;
- a litter needs homes, offered by whoever's pet had it;
- a pet shop or an animal shelter, where the era has one ([workplaces](workplaces-and-economy.md)).

## Steps

1. Pet kinds as data, by era, with what each kind needs and how it shows things.
2. Seeded individual pets for townsfolk, with care and behaviour, and what the player sees and hears of them.
3. Getting a pet: strays, litters, the shop or shelter.
4. Social glue: walks and meetings, talk about pets, quarrels.
5. Going missing and being found.

## Roadmap step 11, owner decision

Base towns have a short seeded list of wild animals by setting, such as sparrows, squirrels and foxes where they fit. They have routines people can notice. Hunting, fishing and detailed birdwatching stay in packs.

## Step 11 pets

The catalog defines indoor, roaming and walking kinds, including a future kind. A pack can add a line named pet-kind-ID with seven fields separated by vertical bars. They are the eras separated by spaces (or all), the mode (inside, roam or walk), the name, and phrases for idle behaviour, friendliness, withdrawal and mischief. Give the four phrases as verbs following a singular subject.

Homes can start with pets. Individual appetite, boldness, energy, attachment, a preferred sleeping spot and remembered handling affect behaviour. A pet food pouch from a staffed shop lasts several meals. Choose feeding by hand or a roll. Walkers take their pet along as they move. A stray can come home with someone. A young animal can be offered directly or through a staffed shop. There are no new buildings, shelter or veterinary service in this step. A litter is represented by one youngster needing a home. Owners can talk and quarrel. A lost animal can be reported, taken in, called back or led home one step at a time. No death by neglect.

Seed 42 terminal and reopened Chrome games at 375 and 1300 pixels. Amber the rabbit came home with me in the village. I made a bed, bought food and fed Amber. In the large game the same rabbit thumped and moved away. Retrying after reopening still respected that refusal. No real screen reader tried. Direct tests covered manual care for a player and a resident, save state, returning a lost pet, reporting without moving it and remembering refusals. Litter placement and the quarrel were not played by hand.

The first four unattended days showed walks, talk and reunions but no feeding. Households with established pets now have a seeded pantry and can buy more. In three further days town 42 had six feedings, a failed roll, three beds, three walks and a report. Tests caught missing easy-mode hints, now added for pets, bugs and field games. The bad-news test used to look at mood after other events could intervene. It now checks the original threshold when the finder and the household each learn the news. Build, vet, catalog rebuild and check and the short tests for simulation, lexicon and the terminal passed.

## Step 11 wild animals

The seed picks from sparrows, pigeons, squirrels and foxes by setting. The catalog gives each kind active parts of the day and a sequence of visible behaviours with time out of sight. Each street has its own timing. The clock and seed determine what is there, so watching never moves the animals. The player and residents use the same noticing check with curiosity, eyesight and body needs. No hunting, fishing or detailed birdwatching.

On seed 42 in both village and large games I went outside and used `look for wildlife` in the terminal. I saw a pigeon and sometimes missed everything. In both saves reopened in Chrome, at 375 and 1300 pixels, the Act menu showed a squirrel patting down soil on Honeysuckle Row. No real screen reader tried. I changed repeated landings to ongoing behaviour after watching the same pigeon twice.

The first short run missed the Questions stage in TestTheMysteryIsHamlet. Wildlife stops could interrupt trips. I moved the stops into idle moments at outdoor destinations. The unchanged focused test then passed. In four unattended days on seed 42, eleven residents made 57 sightings (44 sparrow, 12 pigeon, one squirrel) and 42 fruitless watches. No fox seen in that run.

Catalog rebuild and check, build, vet and short tests for simulation, lexicon and terminal passed. The final simulation run took 899 seconds. No remaining wildlife blocker.

## Fixed as it was merged, 20 December 2026

- A save from before pets still opens. It has none of its own.
- When a person dies, their pets go to someone who lived with them once the death is known. With nobody left at home the animal strays and can be befriended.
- A refusal is for now, not for good. The animal, or the person who turned it down, may think again on a later day, by a seeded check.
- Pet food is on sale at the vet's, greengrocer's, butcher's, fishmonger's, hardware shop and newsagent's. A street with none of them has one other shop that sells it. Before, every shop did, the jeweller's included.
- `pet feed` works without the name when there's only one animal it could mean. Feeding, petting and gardening leave hands to wash.
- Nobody is offered a pet in the middle of a game or a long task.

Played seed 11, a village with a dog at home: made its bed, was shied away from, walked it to the field and back, and fed it when it looked for food. In seed 42 the stray rabbit at the field refused me. Adopting through a shop, a litter and a quarrel still haven't been played by hand.

**Checked:** vet, and the short tests for the simulation, page, terminal, storage, lexicon, bootstrap and content, all passed on `c141650e`. A copy of a save from before pets opened and played. Five days of a town and six of a village ran unattended without error. Forty ten-hour waits took 35 s against 34 s before. Two failures on the way were real and fixed: two story chapters on one journal page kept only the later, and the walk to the field was offered from behind a locked shop door.
