# Town places — ideas from the owner

Status: ideas, 29 November 2026. Nothing here is built. The owner suggested these places for later, so they are recorded here for when the town grows past the workplace. Each would get its own design draft and checkpoints first, like [group talk](group-talk-feelings.md).

## A barber shop or hair salon

The owner's idea is a hair salon or barber shop where people can raise their charm and make social connections.

**Moved to a pack (owner, 20 December 2026):** "the hair will be hair and nail mod." The salon is planned as the [hair and nails pack](mods.md#a-hair-and-nails-pack-owner-20-december-2026), with nail care beside it; what follows is its design.

- **A place to talk.** Sitting in the chair is a long action on town time, like resting, so a haircut takes a while (perhaps half an hour). The barber and the customer talk while it happens. People waiting their turn sit nearby and can join in or just listen. This makes it a natural place to meet people, hear news and pass it on.
- **Charm through use.** Charm rises by being used, as with every level ([owner decision 6](group-talk-feelings.md#owner-decisions-29-november-2026)). Chatting in the chair, making the barber laugh or putting a nervous customer at ease all count. A barber or stylist works on their own charm all day, so they would usually have plenty of it.
- **Looking good.** A fresh haircut could also give a short feeling such as “You feel sharp.” It would show on the turn it starts and fade on town time, like the other feelings in the group-talk draft. It would not raise charm by itself.
- **Social connections.** Regulars recognize each other. People introduced in the shop remember where they met. The barber knows a lot of people and can say who someone is, the same way the workers retell what they saw.
- **Same rules for everyone.** Residents get haircuts too, on their own schedule. A player who works as the barber uses the same rules as a resident barber.

## The library: keeping quiet

In the library you are not allowed to talk too loudly or too often.

- **Speaking quietly.** Lines spoken in the library need a quiet voice. A whisper carries less far, which fits the existing hearing rules: fewer people overhear, and those further away catch only a murmur.
- **Being asked to be quiet.** The librarian (or anyone nearby who cares) asks someone to be quiet when they speak too loudly or too often within a short time. Each request is remembered.
- **Being asked to leave.** After too many requests, the librarian asks the person to leave. The number of requests, and how long they are remembered, would be tuned in playtests. Being asked to leave could carry a feeling such as embarrassment, and it would affect how the librarian sees that person.
- **Introverted and outgoing players.** This is a place where being introverted helps. An introverted character naturally keeps their voice down, while an outgoing one is more likely to be shushed. That fits the decision that introverted and outgoing players get different options, not better or worse ones.
- **Same rules for everyone.** A chatty resident gets shushed and asked to leave the same way the player does.

## Where a restaurant can be

A restaurant doesn't need its own building. Depending on the town, it could be in:

- **A manor or mansion,** for a grand dining room.
- **A park pavilion,** for open-air lunches in good weather.
- **The workplace itself,** if the workplace is big enough to have room for tables.

Town generation would choose the place from the buildings the town has and how big they are. This builds on the [planned restaurant scenario](phase-6.md#planned-scenario--a-restaurant-supplied-by-the-town). The second table outside the workplace is a small first step toward seated groups of diners.

**Both ways** (owner, 24 December 2026, by the question tool): a restaurant can be its own building, the street kind the clean-up made ([full-town clean-up](full-town-cleanup.md), piece 6), or a dining room in a manor, a park pavilion or a workplace big enough. The seed picks by what the town has, so towns differ. Built in roadmap step 12.

**Built, 26 December 2026** (`dining.go`, `dining_room.sql`). A big town whose street has a restaurant keeps it as it was. Every other big town has a dining room, the seed picking from what the town has:

- **A manor's dining room,** with its own door on the street, open 11 to 9. Each setting names it: the captain's dining room in a colony, the great hall kitchen in a garden town, a mansion's in the Midwest.
- **A park pavilion,** only where the street goes round a green or a square. It's open to the air, so nobody is served in rain or snow, and it says so.
- **The town's biggest workplace** that sells no food of its own: a library or a school with a long table at the back, laid for lunch and open to anyone.

Each has a table and its own meals to buy, so people lunch there, meet there and take someone there by the rules they already had. The manor and the pavilion have staff, shifts, work, moments and deliveries; a dining room in a workplace is kept by the people who work there. Over forty towns: 16 restaurants, 13 in workplaces, 8 manors, 3 pavilions. A village has none unless its street does. Tests: `TestEveryBigTownHasSomewhereToDine`, `TestAMealInTheDiningRoom`.

**The menu, built 26 December 2026.** Besides its standing dishes, each place cooks what the town's farms have for it. Every crop has a dish of its own, written by hand (`crop_dish`), and each morning the seed puts two to four of those in season or in store on the board: spinach pie in a wet town's summer, leek and potato soup in its winter, date cake and olive bread in a dry one. Yesterday's dishes are cleared away at opening. When the day's delivery never comes, the fresh dishes are rubbed out, the place says what's missing, and only what keeps is served. A vegan town's dishes have no dairy or honey. Tests: `TestTheMenuFollowsTheTown`, `TestAVeganTown`.

Not built yet, from the [planned scenario](phase-6.md#planned-scenario--a-restaurant-supplied-by-the-town): a server mishearing an order.

## Open questions for the owner

All three were answered on 14 December 2026, below; on 16 December the owner added that clothes as well as haircuts change how someone looks.

- **The barber:** should a haircut change how the character looks to others, for example a line in their description that other people notice?
- **The library:** should only the librarian shush people, or can other readers too? Once asked to leave, how long before someone can come back?
- ~~**The restaurant:** which of the three places should come first?~~ Answered (owner, 16 December 2026): none first; the seed picks whichever the town's buildings allow, so towns differ.

## The owner's answers (14 December 2026)

- **The barber:** yes, a haircut changes how others see your character, and they notice (and again, 16 December 2026: "clothes and haircuts change appearance"). So do new clothes, new furniture, everything ([clothes and furniture](clothes-and-furniture.md)).
- **The library:** anyone can shush, not only the librarian.
- **Coming back after being asked to leave:** a seeded while, usually the next day, shaped by the person's standing and their relationship with the librarian. Someone the librarian is fond of may be let back that evening; someone they don't care for may wait a few days.
