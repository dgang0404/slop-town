# Seed 42, a town: turning back time

**Written after playing — summary and findings, not game output.**

Turning back time in the cell ([law and combat, step 4](../plans/law-and-combat.md)), at version 266, in the same town of 16 as [the constable](town-42-the-constable.md). It runs the base game with no mod, on easy and in the tidy layout. It was played live, a command at a time.

**What happened.**
- **Morning, outside the bakery.** The player attacks Lina Rossi twice, and Lina hits back. A few minutes later Julia Achterberg takes the player to the police station's cell, to be held for three hours.
- **The keepsake.** On the shelf by the bars sits a brass hourglass, the station's keepsake. It offers to take the player back to just before they struck.
- **Turning back time.** The player takes it. The morning runs backwards, and they're on the street again just before the first blow. Nobody is hurt, and nobody remembers. A folded note in their pocket reads: "Time turned back once. I attacked Lina Rossi."
- **Lina,** greeted afterwards, says "Good to see you again." Compare [a fight](town-42-a-fight.md), where she answered "Mm. Hello."
- **The journal** no longer tells the fight or the cell. It goes from the morning straight to "I took a brass hourglass from the shelf, and time ran back to just before I struck."

**Still to fix.** The hourglass can't be examined: "You can't see that here." It's only words on the shelf, not a thing in the cell.

**Recorded again at version 268** from the same commands. The only change is the town's martial-arts master, Imani Kowalski, practising forms in the street in the morning, and the journal remembering it ([the master](town-3-the-master.md)).

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-42-turning-back-time.txt](scripts/town-42-turning-back-time.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town town -seed 42 < docs/printouts/scripts/town-42-turning-back-time.txt
```

```
A look at your town (seed 42)
  Present day. A working town, busy on weekdays and slow on Sundays.
  A town of 16 people on Honeysuckle Row, with the bakery, a bookshop, a greengrocer's and a police station.
  Honeysuckle Row was where the nets were mended, and the iron rings for drying them are still in the walls.
  The bakery has stood here for seventy-nine years; the bookshop opened forty-three years ago, the greengrocer's twenty-five and the police station sixty-nine.
  Oskar and Marcus Haddad married three years ago.
  Kenji Moreau: the greengrocer at the greengrocer's, walking out with Priya Popescu, a trans man, lives at 2 Honeysuckle Row.
  Marcus Haddad: married to Oskar Haddad, a nonbinary person, lives at 1 Honeysuckle Row.
  Clara Morales: lives at 5 Honeysuckle Row.
  You are Oskar Novak, a drifter. You are a trans man.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed Haddad door.
  • To the east: a closed painted door.
  • In the laying coop: two hamburger eggs, three meatball eggs, two steak eggs, a bacon egg, five ham eggs, a pork chop egg, and four lamb chop eggs.
  • To the south: an open painted food basket, an open laying coop, the porter, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food basket: a carrot.
  • Familiar faces: the clerk, the guest, and the porter.

. .                 # ? ?
y @                 + ? ?
. T                 # ? ?
1 2                 ? ? ?
+ .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? c*                ? ? ?
? ****************c ? ? ?
? .                 ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table · 2 the porter
Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> wait until morning

You wait.
  • Inside the bakery: a bakery phone and a prep bench.
  • You notice the baker inside the bakery, a familiar face.
  • You notice Kenji Moreau to the south, a familiar face (the greengrocer at the greengrocer's).
Kenji Moreau goes out of sight.
You notice Imani Kowalski to the south, a familiar face (married to Luis Kowalski, a woman). Imani Kowalski is smiling.
Imani Kowalski moves slowly through a set of practised forms, striking at the air, turning, and striking again.
You notice Julia Achterberg to the south, a familiar face (the police constable at the police station). Julia Achterberg is smiling.
Julia Achterberg goes out of sight.
You notice Caspian Achterberg to the south, a familiar face (the police constable at the police station). Caspian Achterberg has a small smile at the corners of their mouth.
Caspian Achterberg goes out of sight.
Caspian Achterberg comes back into view, to the south. Caspian Achterberg has a small smile at the corners of their mouth.
It is morning now. Sun along Honeysuckle Row, low enough to come in under the shop awnings. The painted door is now open.
  • Beside you: the baker and the porter.

> wait 40

You wait.
The baker is smiling.
  • Imani Kowalski goes out of sight.
You notice Lina Rossi to the south, a familiar face.
You stop waiting. Lina Rossi passes close by.
  • Inside the bakery: the baker and the porter.
  • Caspian Achterberg moves farther away.

> attack lina rossi

You hit Lina Rossi. Lina Rossi looks bruised. Lina Rossi hits you! You're bruised. Lina Rossi's lips are pressed thin.
  • Julia Achterberg comes back into view, to the south.
  • Julia Achterberg is smiling.
  • Caspian Achterberg draws closer.

> attack lina rossi

You hit Lina Rossi. Lina Rossi looks bruised. Lina Rossi swings at you and misses. You feel low. Julia Achterberg draws closer. Caspian Achterberg draws closer.

> wait 30

Lina Rossi hits you! You're bruised. You stop waiting. Julia Achterberg draws closer. Caspian Achterberg draws closer.

> wait 30

You wait.
Julia Achterberg takes hold of your arm. “That's enough of that. You're coming with me.” Julia Achterberg walks you to the police station and locks you in the cell. You're to be held for three hours. On the shelf by the bars sits a brass hourglass, the station's keepsake. Looking at it, you know it could take you back to just before you struck, and nobody would remember. (Type turn back time, or refuse.) You stop waiting.
  • To the west: a table, a station phone, and Julia Achterberg.

> wait 30

You wait.

> examine the brass hourglass
You can't see that here.

> turn back time

You take a brass hourglass from the shelf. It grows warm in your hand, the cell, the street and the morning run backwards around you, and you're standing where you were just before you struck. Nobody remembers. In your pocket is a folded note. You step onto the street. You don't feel so low any more.
  • To the southwest: the clerk (at the table) and the guest (at the table).
  • Inside the bakery: the baker and the porter.
  • The baker is smiling.
  • You carry the folded note.
  • To the south: Lina Rossi and Caspian Achterberg.

> read the folded note

The note reads: “Time turned back once. I attacked Lina Rossi.”
  • Beside you: Lina Rossi.

> greet lina rossi

You say, “Hello.” Lina Rossi replies, “Good to see you again.”

> journal
My journal

Chapter 1 — Day 1 of spring, year 1 · The visit begins

I was on the street. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips. I saw a bakery phone inside the bakery. I saw the clerk sitting at the table to the southwest. I saw an open painted door to the east. I saw two hamburger eggs in the laying coop. I saw three meatball eggs in the laying coop. I saw two steak eggs in the laying coop. I saw a bacon egg in the laying coop. I saw five ham eggs in the laying coop. I saw a pork chop egg in the laying coop. I saw four lamb chop eggs in the laying coop. I saw an open painted food basket to the south. I saw the guest sitting at the table to the southwest. I saw an open laying coop to the south. I saw a dry mint planter to the west. I saw the baker inside the bakery. I saw the porter to the south. I saw a prep bench inside the bakery. I saw a carrot in the painted food basket. I saw a street phone to the south. I saw the closed Haddad door to the southwest. I saw Kenji Moreau to the south.
I waited a while.
I heard the baker check in on the porter. She said she felt fine.
I waited a while.
I saw Imani Kowalski to the south.
I saw Imani Kowalski practising forms in the street.
I waited a while.
I saw Julia Achterberg to the south.
I waited a while.
I saw Caspian Achterberg to the south.
I waited a while.
Sun along Honeysuckle Row, low enough to come in under the shop awnings.
I waited a while.
I saw Lina Rossi to the south.
I waited a while.
I took a brass hourglass from the shelf, and time ran back to just before I struck. I carried the folded note.
The note reads: “Time turned back once. I attacked Lina Rossi.”
I said to Lina Rossi, “Hello.” Lina Rossi replied, “Good to see you again.”

> quit
```
