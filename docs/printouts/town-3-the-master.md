# Seed 3, a town: the master

**Written after playing — summary and findings, not game output.**

The martial-arts master ([law and combat, step 6, first part](../plans/law-and-combat.md)), at version 268. It's seed 3's town of 13 on Crumpet Street, which has a warm master, on easy and in the tidy layout. It was played live, a command at a time.

**What happened.**
- **The first morning.** The player waits on the street. At about 7:40 they see Julia Murphy step out and move "slowly through a set of practised forms, striking at the air, turning, and striking again." Nobody has said anything about Julia, and nothing marks them out.
- **Asking too soon.** The player walks over and asks for a lesson: "train with julia murphy". Julia is still at the forms: "“Not now,” says Julia Murphy. “I'm busy.”" The player asks twice more while Julia finishes, with the same answer.
- **Missing Julia.** By about 8:35 Julia has gone indoors. The player knocks at the Murphys' and is let in by Sven, the town's police constable, with Julia right beside them. The player doesn't notice and leaves, so the chance is missed for the day.
- **The second morning.** The player reaches Julia on the street just after the forms and asks again. Julia is warm by nature and knows the player, so teaches them: "Julia Murphy shows you how to stand, and how to put your weight behind a blow." The lesson takes half an hour, then Julia goes home.
- **Once a day.** The player knocks again and asks for another lesson: "“Once a day is plenty,” says Julia Murphy. “Come back tomorrow.”"
- **The journal** remembers seeing the forms, and tells the lesson in the player's own voice: "Julia Murphy showed me how to stand, and how to put my weight behind a blow."

**Not shown.** Nothing announces what the lesson did. The player's fighting rose by a practice session, and their strength too, hidden as every stat is. The refusals for a master who doesn't know or like the player well enough, or distrusts them, and for a pupil who has learned all the master knows, are checked by tests.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-3-the-master.txt](scripts/town-3-the-master.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town town -seed 3 < docs/printouts/scripts/town-3-the-master.txt
```

```
A look at your town (seed 3)
  Years from now. A green town of rooftop gardens and solar tiles, where news travels from doorstep to doorstep.
  A town of 13 people on Crumpet Street, with the bakeshop, a cobbler's, a market garden stall and a police station.
  Crumpet Street is a row of workshops with homes above them, and something is always being made.
  The bakeshop has stood here for thirty-five years; the cobbler's opened twenty-three years ago, the market garden stall thirty and the police station three.
  Oluwaseun and Alma Zielinski married three years ago.
  Sara Moreau: lives at 1 Crumpet Street.
  Aisha Sato: married to Ravi Sato, a man, lives at 6 Crumpet Street.
  Arjun Blackwood: the grower at the market garden stall, walking out with Lucia Johansson, a woman, lives at 7 Crumpet Street.
  You are Lina Torres, a visitor. You are a nonbinary person.
  You've lived here a while, and know most faces. You find yourself longing to understand more than you do.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
The street lamps on Crumpet Street are still on, though the sky behind the roofs has gone the colour of weak tea.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a nugget egg, a pot pie egg, three sausage eggs, a ham egg, a pork chop egg, four roast duck eggs, and four duck pancake eggs.
  • To the south: an open wooden food basket, an open laying coop, the steward, and a street phone.
  • To the west: a dry mint planter.
  • In the wooden food basket: a carrot.
  • To the southwest: the closed Moreau door.
  • Familiar faces: the clerk, the guest, and the steward.

2 .                ? ? ?
. .                # ? ?
y @                + ? ?
. 1T               # ? ?
+ .                ? ? ?
? .                ? ? ?
? .                ? ? ?
? c*               ? ? ?
? ***************c ? ? ?
? .                ? ? ?
? .                ? ? ?
Who's who: 1 the steward · 2 the clerk and the guest, sitting at the table
Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> time
Day 1 of spring, year 1, 7:00 (early morning).

> wait 20

You wait.
  • Inside the bakeshop: a bakeshop phone and a prep bench.
  • You notice the cook inside the bakeshop, a familiar face.
  • You notice Arjun Blackwood to the south, a familiar face (the grower at the market garden stall).
Arjun Blackwood goes out of sight.
The street lamps on Crumpet Street are still on, though the sky behind the roofs has gone the colour of weak tea. The painted door is now open.
  • Beside you: the cook and the steward.

> wait 20

You wait.
You notice Julia Murphy to the south, a familiar face (married to Sven Murphy, a trans woman). Julia Murphy's eyes have brightened.
Julia Murphy moves slowly through a set of practised forms, striking at the air, turning, and striking again.

> walk to julia murphy

You walk toward Julia Murphy.
  • Inside the bakeshop: a closed chest.
  • To the southeast: the closed Johansson door.
  • To the southwest: the closed door of number 3.
  • To the southeast: the closed door of the cobbler's.
  • To the southeast: the closed Sato door.
  • To the southwest: the closed Zielinski door.
You reach Julia Murphy. Julia Murphy looks up and sees it's you.
  • To the southeast: the closed Murphy door.
  • To the southwest: the closed Blackwood door.

> train with julia murphy
“Not now,” says Julia Murphy. “I'm busy.”

> time
Day 1 of spring, year 1, 7:44 (early morning).

> wait 30

You wait.
You notice Lucia Johansson to the north, a familiar face (the cobbler at the cobbler's).
You stop waiting. Lucia Johansson passes close by.

> look
You are on the street.
The street lamps on Crumpet Street are still on, though the sky behind the roofs has gone the colour of weak tea.
  • To the northwest: the clerk (at the table), the guest (at the table), and the closed door of number 3.
  • In the laying coop: a nugget egg, a pot pie egg, three sausage eggs, a ham egg, a pork chop egg, four roast duck eggs, and four duck pancake eggs.
  • To the south: the open wooden food basket, the open laying coop, and Julia Murphy.
  • To the northeast: the closed door of the cobbler's.
  • To the north: the cook, the steward, the street phone, and Lucia Johansson.
  • In the wooden food basket: the carrot.
  • To the southeast: the closed Murphy door.
  • To the east: the closed Sato door.
  • To the southwest: the closed Blackwood door.
  • To the west: the closed Zielinski door.
  • Julia Murphy's eyes have brightened.
  • Familiar faces: the clerk, the guest, the cook, the steward, Julia Murphy (married to Sven Murphy, a trans woman), and Lucia Johansson (the cobbler at the cobbler's).

4 .                ? ? ?
. .                ? ? ?
? 3                ? ? ?
? T                ? ? ?
? .                ? ? ?
+ 2                + ? ?
+ @                + ? ?
+ c*1              + ? ?
? ***************c ? ? ?
? .                ? ? ?
? .                ? ? ?
Who's who: 1 Julia Murphy · 2 Lucia Johansson · 3 the cook and the steward · 4 the clerk and the guest, sitting at the table

> train with julia murphy
“Not now,” says Julia Murphy. “I'm busy.”

> time
Day 1 of spring, year 1, 7:46 (early morning).

> wait 10

You wait.
Lucia Johansson goes out of sight.
You notice Alma Zielinski here, a familiar face (the police constable at the police station).
Alma Zielinski goes out of sight.

> walk to julia murphy
You are already within reach of Julia Murphy.

> train with julia murphy
“Not now,” says Julia Murphy. “I'm busy.”

> time
Day 1 of spring, year 1, 7:56 (early morning).

> wait 10

You wait.
Julia Murphy goes out of sight.
A bright, rinsed morning. The gutters on Crumpet Street are still running from the night.

> wait 10

You wait.

> wait 10

You wait.

> wait 10

You wait.

> time
Day 1 of spring, year 1, 8:36 (morning).

> walk to julia murphy
You can't see that from here.

> train with julia murphy
You can't see that from here.

> look
You are on the street.
A bright, rinsed morning. The gutters on Crumpet Street are still running from the night.
  • To the northwest: the clerk (at the table), the guest (at the table), and the closed door of number 3.
  • In the laying coop: a nugget egg, a pot pie egg, three sausage eggs, a ham egg, a pork chop egg, four roast duck eggs, and four duck pancake eggs.
  • To the south: the open wooden food basket and the open laying coop.
  • To the northeast: the closed door of the cobbler's.
  • In the wooden food basket: the carrot.
  • To the north: the street phone.
  • To the southeast: the closed Murphy door.
  • To the east: the closed Sato door.
  • To the southwest: the closed Blackwood door.
  • To the west: the closed Zielinski door.
  • Familiar faces: the clerk and the guest.

1 .                ? ? ?
. .                ? ? ?
? .                ? ? ?
? T                ? ? ?
? .                ? ? ?
+ .                + ? ?
+ @                + ? ?
+ c*               + ? ?
? ***************c ? ? ?
? .                ? ? ?
? .                ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table

> s

  • To the southwest: the closed door of the market garden stall.
  • To the southeast: the closed door of the police station.

> knock on the murphy door

You knock on the Murphy door. Sven Murphy opens the door and lets you in. You are in Sven Murphy's home, at 8 Crumpet Street.
  • To the east: Sven Murphy.
  • To the southeast: a closed cupboard and a photograph.
  • To the south: a settee.
  • Beside you: Julia Murphy.
  • Julia Murphy's eyes have brightened.
  • Familiar face: Sven Murphy (the police constable at the police station).

> go out

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • Beside you: Aisha Sato.
  • Aisha Sato is smiling.
  • Familiar face: Aisha Sato (married to Ravi Sato, a man).

> go home

You head home. You hear a knock. Aisha Sato knocks on the Murphy door.
  • Inside the bakeshop: the cook and the steward.
You head home to your house. You are in your living room.
  • To the south: the photograph and the closed pantry.
  • To the southeast: the sofa.
  • You see the closed wardrobe in your bedroom.

> wait until evening

You wait.
It is evening now.

> wait until morning

You wait.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street. The pavements of Crumpet Street are still wet, and hold the sky in long grey strips.
  • To the northwest: the guest (at the table).
  • In the bakeshop doorway: the cook and the steward.
  • To the south: Julia Murphy.
  • Julia Murphy's eyes have brightened.

> walk to julia murphy

You walk toward Julia Murphy.
You reach Julia Murphy. Julia Murphy looks up and sees it's you.

> time
Day 2 of spring, year 1, 8:05 (morning).

> train with julia murphy

Julia Murphy shows you how to stand, and how to put your weight behind a blow. You go over the same few moves together, again and again.

> wait 30

You wait.
Julia Murphy goes out of sight.
  • To the north: the cook and the steward.

> walk to julia murphy
You can't see that from here.

> train with julia murphy
You can't see that from here.

> knock on the murphy door
You need a door within reach to knock on.

> look
You are on the street.
The pavements of Crumpet Street are still wet, and hold the sky in long grey strips. You're hungry. You're exhausted.
  • In the laying coop: a nugget egg, a pot pie egg, three sausage eggs, a ham egg, a pork chop egg, four roast duck eggs, and four duck pancake eggs.
  • To the south: the open wooden food basket and the open laying coop.
  • To the northwest: the guest (at the table) and the closed door of number 3.
  • To the northeast: the closed door of the cobbler's.
  • To the north: the cook, the steward, and the street phone.
  • In the wooden food basket: the carrot.
  • To the southeast: the closed Murphy door.
  • To the east: the closed Sato door.
  • To the southwest: the closed Blackwood door.
  • To the west: the closed Zielinski door.
  • Familiar faces: the guest, the cook, and the steward.

2 .                ? ? ?
. .                ? ? ?
? 1                ? ? ?
? T                ? ? ?
? .                ? ? ?
+ .                + ? ?
+ @                + ? ?
+ c*               + ? ?
? ***************c ? ? ?
? .                ? ? ?
? .                ? ? ?
Who's who: 1 the cook and the steward · 2 the guest, sitting at the table

> s

One step south.

> knock on the murphy door

You knock on the Murphy door. Sven Murphy opens the door and lets you in. You are in Sven Murphy's home, at 8 Crumpet Street.
  • To the east: Sven Murphy.
  • Beside you: Julia Murphy.

> train with julia murphy
“Once a day is plenty,” says Julia Murphy. “Come back tomorrow.”

> journal
My journal

Chapter 1 — Day 1 of spring, year 1 · The visit begins

You find yourself longing to understand more than you do.
I was on the street. The street lamps on Crumpet Street are still on, though the sky behind the roofs has gone the colour of weak tea. I saw a bakeshop phone inside the bakeshop. I saw the clerk sitting at the table to the northwest. I saw an open painted door to the east. I saw a nugget egg in the laying coop. I saw a pot pie egg in the laying coop. I saw three sausage eggs in the laying coop. I saw a ham egg in the laying coop. I saw a pork chop egg in the laying coop. I saw four roast duck eggs in the laying coop. I saw four duck pancake eggs in the laying coop. I saw an open wooden food basket to the south. I saw the guest sitting at the table to the northwest. I saw an open laying coop to the south. I saw a dry mint planter to the west. I saw the cook inside the bakeshop. I saw the steward here. I saw a prep bench inside the bakeshop. I saw a carrot in the wooden food basket. I saw a street phone to the south. I saw Arjun Blackwood to the south. I saw the closed Moreau door to the southwest.
I waited a while.
I heard the cook check in on the steward. He said he felt fine. I heard the guest speak from the other table.
I waited a while.
I saw Julia Murphy to the south.
I saw Julia Murphy practising forms in the street.
I waited a while.
I walked toward Julia Murphy. I saw a closed chest inside the bakeshop. I saw the closed Johansson door to the southeast.
I saw the closed door of number 3 to the southwest. I saw the closed door of the cobbler's to the southeast.
I saw the closed Sato door to the southeast. I saw the closed Zielinski door to the southwest.
I reached Julia Murphy. I saw the closed Murphy door to the southeast. I saw the closed Blackwood door to the southwest.
I saw Lucia Johansson to the north.
I waited a while.
I saw Alma Zielinski here.
I waited a while.
A bright, rinsed morning. The gutters on Crumpet Street are still running from the night.
I waited a while.
I saw the closed door of the market garden stall to the southwest. I saw the closed door of the police station to the southeast.

Chapter 2 — Kindness from strangers

I was in Sven Murphy's home, at 8 Crumpet Street. I knocked on the Murphy door. I saw Sven Murphy to the east. I saw a closed cupboard to the southeast. I saw a photograph to the southeast. I saw a settee to the south.
I was on the street. I went out onto the street. A bright, rinsed morning. The gutters on Crumpet Street are still running from the night. I saw Aisha Sato here.
I headed home. I saw Aisha Sato knock on the Murphy door.
I headed home.
I headed home.
I headed home.
I headed home.
I was in my living room. I headed home to my house. I saw the photograph to the south. I saw the sofa to the southeast. I saw the closed pantry to the south. I saw the closed wardrobe in my bedroom.
I waited a while.
I felt cooped up.
I waited a while.
I wanted some company.
I waited a while.
Looking back on the day: I went to 8 Crumpet Street for the first time. Sven Murphy welcomed me into her home. The night passed gently at home.

Chapter 3 — Day 2 of spring, year 1

You find yourself longing to understand more than you do.
I waited a while.
I was hungry. I was exhausted.
I waited a while.
I was on the street. I went out onto the street. The pavements of Crumpet Street are still wet, and hold the sky in long grey strips.
I walked toward Julia Murphy.
I reached Julia Murphy.
Julia Murphy showed me how to stand, and how to put my weight behind a blow. We went over the same few moves together, again and again.
I waited a while.
I heard the cook check in on the steward. He said he felt fine.
I waited a while.
I was in Sven Murphy's home, at 8 Crumpet Street. I knocked on the Murphy door.

> quit
```
