# Seed 42, a village with the mystery: the culprit taken away

**Written after playing — summary and findings, not game output.**

The mystery's outcomes with the law ([law and combat, step 5](../plans/law-and-combat.md)), at version 267. It's the village of 10 on Honeysuckle Row with the murder mystery pack, on easy and in the tidy layout. It was played live, a command at a time.

**What happened.**
- **The first evening.** The player waits on the street. At 20:45 they see Lina Rossi, the village's sexton, fall at the far end of the street, with Caspian Osei beside her: "Lina Rossi is now lying still. Caspian Osei moves farther away."
- **The next morning,** word spreads that Lina has been found. The player goes into the greengrocer's, where Caspian works, and names them: on the street, with the marble bookend. It all fits, and the pack's line tells why.
- **The law comes.** A few minutes later Julia Achterberg, the village's police constable, walks in and takes Caspian away to the police station. The player sees it happen, so they're not told the news as well: anyone who didn't see it hears "Word goes round: Caspian Osei has been taken away to the police station for Lina Rossi's death."
- **At the station,** Caspian is in the cell, to be held for good. Julia greets the player with "Oh. It's you. Good."
- **The journal** tells it in the player's own voice: "I told Caspian Osei, “It was you, …”" and "I saw Julia Achterberg take Caspian Osei away." Before this version it kept the accusation in the second person, as the terminal had said it.

**Not shown.** The other two endings, which come three days after the body is found if nobody names the culprit: owning up, or getting away. Tests check both.

**Recorded again at version 268** from the same commands. The only change is the town's martial-arts master, Kenji Moreau, practising forms in the street in the morning, and the journal remembering it ([the master](town-3-the-master.md)).

**Recorded again on 12 December 2026** from the same commands, after hobby trips and days off came in. Luis Moreau, on his day off, stays longer at the bakery. Also, in the evening Kenji Moreau comes into view to practise dancing, and the journal notes it.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026** from the same commands, after shops were added ([money](../plans/money.md), step 2): an open shop's wares are on its counter, counted ("three bags of apples"), and `look` there says what's for sale and the prices. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-42-the-culprit-taken.txt](scripts/town-42-the-culprit-taken.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 42 < docs/printouts/scripts/town-42-the-culprit-taken.txt
```

```
A look at your town (seed 42)
  Present day. A working village, busy on weekdays and slow on Sundays.
  A village of 10 people on Honeysuckle Row, with the bakery, a bookshop, a greengrocer's, a police station and a graveyard.
  Honeysuckle Row was where the nets were mended, and the iron rings for drying them are still in the walls.
  The bakery has stood here for seventy-nine years; the bookshop opened forty-three years ago, the greengrocer's twenty-five, the police station sixty-nine and the graveyard fourteen.
  Kenji Moreau: walking out with Julia Achterberg, a man, lives at 5 Honeysuckle Row.
  Luis Moreau: lives at 2 Honeysuckle Row.
  Julia Achterberg: the police constable at the police station, walking out with Kenji Moreau, a man, lives at 8 Honeysuckle Row.
  You are Oskar Novak, a drifter. You are a trans man.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed door of the greengrocer's.
  • To the east: a closed painted door.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: an open painted food basket, an open laying coop, the porter, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food basket: a carrot.
  • Familiar faces: the clerk, the guest, and the porter.

. .             # ? ?
y @             + ? ?
. T             # ? ?
1 2             ? ? ?
+ c*            ? ? ?
? ************c ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table · 2 the porter
Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> time
Day 1 of spring, year 1, 7:00 (early morning).

> wait until morning

You wait.
  • Inside the bakery: a bakery phone and a prep bench.
  • You notice the baker inside the bakery, a familiar face.
  • You notice Caspian Osei to the south, a familiar face (the greengrocer at the greengrocer's).
Caspian Osei goes out of sight.
You notice Lina Rossi to the south, a familiar face (the sexton at the graveyard).
You notice Kenji Moreau to the south, a familiar face (walking out with Julia Achterberg, a man).
Kenji Moreau moves slowly through a set of practised forms, striking at the air, turning, and striking again.
  • You notice Julia Achterberg to the south, a familiar face (the police constable at the police station).
Julia Achterberg goes out of sight.
Lina Rossi goes out of sight.
It is morning now. Sun along Honeysuckle Row, low enough to come in under the shop awnings. The painted door is now open.
  • Beside you: the baker and the porter.

> wait until evening

You wait.
The baker is smiling.
Kenji Moreau goes out of sight.
Kenji Moreau comes back into view, to the south.
Kenji Moreau goes out of sight.
You notice Imani Kowalski to the south, a familiar face (the bookseller at the bookshop).
Imani Kowalski goes out of sight.
Kenji Moreau comes back into view, to the south.
Kenji Moreau goes out of sight.
You notice Luis Moreau to the south, a familiar face.
You stop waiting. Luis Moreau passes close by. The sun is high, and the shadows on Honeysuckle Row have gone small and close, like cats.

> wait until evening

You wait.
Luis Moreau goes out of sight.
Caspian Osei comes back into view, to the south.
Caspian Osei goes out of sight.
Luis Moreau comes back into view, to the south.
It is evening now. Dusk on Honeysuckle Row. One by one the windows turn yellow.
  • Inside the bakery: the baker, the porter, and Luis Moreau.
  • Lina Rossi comes back into view, to the south.
  • Imani Kowalski comes back into view, to the south.

> time
Day 1 of spring, year 1, 17:00 (evening).

> wait until morning

You wait.
Imani Kowalski goes out of sight.
Lina Rossi goes out of sight.
Julia Achterberg comes back into view, to the south.
Julia Achterberg goes out of sight.
The baker sits down. The porter sits down. The baker moves farther away. The porter moves farther away.
Luis Moreau goes out of sight.
Kenji Moreau comes back into view, to the south.
You see Kenji Moreau practising dancing.
Kenji Moreau goes out of sight.
Lina Rossi comes back into view, to the south.
Caspian Osei comes back into view, to the south.
You stop waiting. Stars over Honeysuckle Row, more than you'd think, now the shops are dark. Lina Rossi is now lying still. Caspian Osei moves farther away.

> time
Day 1 of spring, year 1, 20:45 (late evening).

> wait until morning

You wait.
Caspian Osei goes out of sight.
  • To the south: the porter.
  • To the south: the baker.
Caspian Osei comes back into view, to the south.
Caspian Osei goes out of sight.
The porter sits down.
  • Inside the bakery: the porter.
The baker sits down.
  • Inside the bakery: the baker.
Word spreads along the street like a chill: Lina Rossi has been found in the street at the far end of Honeysuckle Row, lying still.
Kenji Moreau comes back into view, to the south.
Kenji Moreau moves slowly through a set of practised forms, striking at the air, turning, and striking again.
Julia Achterberg comes back into view, to the south.
Julia Achterberg goes out of sight.
  • To the south: the guest.
The guest sits down.
  • To the southwest: the guest.
It is morning now. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips. The baker is now standing. The porter is now standing.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go into the greengrocer's

You walk toward the greengrocer's.
  • Inside the bakery: a closed cupboard.
  • In the bakery doorway: the baker and the porter.
  • To the southeast: the closed Moreau door at number 2.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Osei door.
You go into the greengrocer's.
  • To the east: a shelf, three bags of apples, three bunches of carrots, and three punnets of strawberries.
  • Beside you: Caspian Osei and a flat iron.

> look
You are in the greengrocer's.
For sale here: a bag of apples, 2 chits; a bunch of carrots, 2 chits; a punnet of strawberries, 3 chits. You're hungry. You're exhausted.
  • To the east: a shelf, three bags of apples, three bunches of carrots, and three punnets of strawberries.
  • Beside you: Caspian Osei and the flat iron.
  • Familiar face: Caspian Osei (the greengrocer at the greengrocer's).

? #   #   ? ?
# @1* *** . #
# .   .   . #
? #   #   # ?
Who's who: 1 Caspian Osei

> time
Day 2 of spring, year 1, 8:04 (morning).

> accuse caspian osei on the street with the marble bookend

You tell Caspian Osei, “It was you, on the street, with the marble bookend.” It all fits at last. Caspian Osei did it, in the street at the far end of Honeysuckle Row, with the marble bookend, because they had a secret that Lina Rossi had found out. The town breathes out, and remembers Lina Rossi kindly.

> wait 10

You wait.
Julia Achterberg comes back into view, here.
Julia Achterberg takes Caspian Osei away to the police station. You stop waiting.
  • Julia Achterberg goes out of sight.
  • Caspian Osei goes out of sight.

> wait 10

You wait.

> wait 10

You wait.

> go out

You go out onto the street.
  • To the northwest: the guest (at the table).
  • To the south: Lina Rossi (lying still) and Imani Kowalski.

> go into the police station

You walk toward the police station.
  • To the southeast: the closed Rossi door.
  • Imani Kowalski draws closer.
  • To the southwest: the closed Moreau door at number 5.
  • To the southwest: the closed door of number 7.
  • To the southeast: the closed Achterberg door.
  • Beside you: Imani Kowalski.
  • To the southwest: the closed door of the police station.
  • To the north: Imani Kowalski.
  • To the southeast: the closed Kowalski door.
  • To the southeast: the closed door of number 12.
You go into the police station.
  • To the east: a table and Caspian Osei.
  • Beside you: a station phone and Julia Achterberg.

> look
You are in the police station.
You're hungry. You're exhausted.
  • To the east: the table and Caspian Osei.
  • Beside you: the station phone and Julia Achterberg.
  • Familiar faces: Julia Achterberg (the police constable at the police station) and Caspian Osei (the greengrocer at the greengrocer's).

? #   # ? ?
# @T1 * 2 #
# .   . . #
? #   # # ?
Who's who: 1 Julia Achterberg · 2 Caspian Osei

> greet julia achterberg

You say, “Hello.” Julia Achterberg nods. “Hello again.”

> journal
My journal

Chapter 1 — Day 1 of spring, year 1 · The visit begins

I was on the street. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips. I saw a bakery phone inside the bakery. I saw the clerk sitting at the table to the southwest. I saw an open painted door to the east. I saw a hamburger egg in the laying coop. I saw two meatball eggs in the laying coop. I saw five ham eggs in the laying coop. I saw four lamb chop eggs in the laying coop. I saw an open painted food basket to the south. I saw the guest sitting at the table to the southwest. I saw an open laying coop to the south. I saw the closed door of the greengrocer's to the southwest. I saw a dry mint planter to the west. I saw the baker inside the bakery. I saw the porter to the south. I saw a prep bench inside the bakery. I saw a carrot in the painted food basket. I saw a street phone to the south. I saw Caspian Osei to the south.
I waited a while.
I heard the baker check in on the porter. She said she felt fine.
I waited a while.
I saw Lina Rossi to the south.
I waited.
I saw Kenji Moreau to the south.
I saw Kenji Moreau practising forms in the street. I saw Julia Achterberg to the south.
I waited a while.
Sun along Honeysuckle Row, low enough to come in under the shop awnings.
I waited a while.
I saw Imani Kowalski to the south.
I waited a while.
I heard the baker check in on the porter. She said she felt fine.
I waited a while.
The sun is high, and the shadows on Honeysuckle Row have gone small and close, like cats.
I waited a while.
I heard the baker check in on the porter. She said she felt fine.
I waited a while.
I saw Luis Moreau to the south.
I waited a while.
Honeysuckle Row smells of warm stone and somebody's lunch.
I waited a while.
Cloud as flat and white as a sheet of paper. Everything on Honeysuckle Row looks drawn in pencil. Someone's blossom has come down like confetti after a wedding nobody saw.
I waited a while.
I heard the baker check in on the porter. She said she felt fine.
I waited a while.
Afternoon light, gold along the upper windows of Honeysuckle Row, already gone from the doorways. Someone's blossom has come down like confetti after a wedding nobody saw.
I waited a while.
I heard the baker check in on the porter. She said she felt fine.
I waited a while.
Dusk on Honeysuckle Row. One by one the windows turn yellow.
I waited a while.
I heard the baker check in on the porter. She said she felt fine.
I waited a while.
I saw the baker sit down. I saw the porter sit down.
I waited a while.
I saw Kenji Moreau practising dancing.
I waited a while.
Stars over Honeysuckle Row, more than you'd think, now the shops are dark.
I waited a while.
I saw Lina Rossi fall, with Caspian Osei beside her.
I waited a while.
Honeysuckle Row at night: the lamps, the quiet, and a television laughing somewhere behind a curtain.
I waited a while.
I waited a while.
I waited a while.
Looking back on the day: The day passed quietly. I saw Lina Rossi fall. The night passed quietly.

Chapter 2 — Day 2 of spring, year 1

I waited.
I waited a while.
I waited a while.
A clear, cold night. Every sound on Honeysuckle Row carries: a door, a dog, a bicycle bell.
I waited a while.
First light on Honeysuckle Row. Every window still dark but one.
I waited a while.
I saw the porter sit down.
I waited.
I saw the baker sit down.
I waited a while.
I was hungry. I was exhausted.
I waited a while.
I saw Kenji Moreau practising forms in the street.
I waited a while.
I saw the guest sit down.
I waited a while.
The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
I walked toward the greengrocer's. I saw a closed cupboard inside the bakery.
I walked toward the greengrocer's. I saw the closed Moreau door at number 2 to the southeast.
I walked toward the greengrocer's. I saw the closed door of the bookshop to the southwest. I saw the closed Osei door to the southeast.

Chapter 3 — A familiar town

I was in the greengrocer's. I went into the greengrocer's. I saw a shelf to the east. I saw three bags of apples to the east. I saw three bunches of carrots to the east. I saw three punnets of strawberries to the east. I saw a flat iron here.
I told Caspian Osei, “It was you, on the street, with the marble bookend.”
I waited a while.
I saw Julia Achterberg take Caspian Osei away.
I waited a while.
I was on the street. I went out onto the street. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
I walked toward the police station. I saw the closed Rossi door to the southeast. I saw the closed Moreau door at number 5 to the southwest.
I walked toward the police station. I saw the closed door of number 7 to the southwest. I saw the closed Achterberg door to the southeast.
I walked toward the police station. I saw the closed door of the police station to the southwest. I saw the closed Kowalski door to the southeast.
I walked toward the police station. I saw the closed door of number 12 to the southeast.
I was in the police station. I went into the police station. I saw a table to the east. I saw a station phone here.
I said to Julia Achterberg, “Hello.” Julia Achterberg replied, “Hello again.”

> quit
```
