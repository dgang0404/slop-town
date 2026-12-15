# Seed 42, a town: the constable

**Written after playing — summary and findings, not game output.**

The first printout of the town's law ([law and combat, step 1](../plans/law-and-combat.md)), at version 262. `-town town` on seed 42 makes a town of 16 people on Honeysuckle Row. It has the bakery, a bookshop, a greengrocer's and a police station. The station is kept by two police constables: Julia Achterberg minds the desk, and Caspian Achterberg walks the beat on the morning shift. It runs the base game with no mod, on easy and in the tidy layout. It was played live, a command at a time.

**What happened.**
- **7:00.** The player rings the police station from the street phone. The station opens at 8:00, so it rings and rings. Both constables are seen heading to work.
- **8:00.** The player rings again, and Julia answers: "Police station, Julia Achterberg speaking. What's the trouble?" There's nothing to report yet; fights and calling the law in for them come in the next steps.
- **At the station.** The player walks in and asks Julia what she's seen. She saw Caspian close the cupboard.
- **The street.** Caspian walks the street from door to door. As an officer on the beat, they don't stop the player's waits by passing, unless they matter to the player. The same goes for the other neighbours. After a short wait the player catches Lina Rossi for a chat.
- **Home.** The player goes home and waits until evening.

**Still to fix.** The day's story says only "The afternoon passed quietly at home", leaving out the morning out. It's the same look-back problem found in the large town's printout.

**Recorded again at version 268** from the same commands. The only change is the town's martial-arts master, Imani Kowalski, practising forms in the street in the morning, and the journal remembering it ([the master](town-3-the-master.md)).

**Recorded again on 13 December 2026** from the same commands, after the terminal tidy-ups ([terminal plan](../plans/terminal.md), steps 3 and 4): `actions` now groups what can be done, with things that take the same commands on one line, and in a conversation the choices that follow a reply come straight under it, without the question and how-to lines, which show once on entering a conversation and again on `?`.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-42-the-constable.txt](scripts/town-42-the-constable.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town town -seed 42 < docs/printouts/scripts/town-42-the-constable.txt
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

> look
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

> call the police station

The police station's phone rings and rings. Nobody answers. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
  • Inside the bakery: a bakery phone and a prep bench.
  • The painted door is now open.
  • You notice the baker inside the bakery, a familiar face.
  • The porter draws closer.
  • You notice Kenji Moreau to the south, a familiar face (the greengrocer at the greengrocer's).

> wait until morning

You wait.
Kenji Moreau goes out of sight.
You notice Imani Kowalski to the south, a familiar face (married to Luis Kowalski, a woman). Imani Kowalski is smiling.
Imani Kowalski moves slowly through a set of practised forms, striking at the air, turning, and striking again.
You notice Julia Achterberg to the south, a familiar face (the police constable at the police station). Julia Achterberg is smiling.
Julia Achterberg goes out of sight.
You notice Caspian Achterberg to the south, a familiar face (the police constable at the police station). Caspian Achterberg has a small smile at the corners of their mouth.
Caspian Achterberg goes out of sight.
Caspian Achterberg comes back into view, to the south. Caspian Achterberg has a small smile at the corners of their mouth.
It is morning now. Sun along Honeysuckle Row, low enough to come in under the shop awnings.
  • Beside you: the baker and the porter.

> call the police station

“Police station, Julia Achterberg speaking. What's the trouble?” You tell them it's nothing. “Right you are,” Julia Achterberg says, and rings off.
  • In the bakery doorway: the baker and the porter.
  • Caspian Achterberg moves farther away.

> go into the police station

You walk toward the police station.
  • Inside the bakery: a closed cupboard.
  • To the southeast: the closed Moreau door.
  • To the southeast: the closed Adeyemi door.
  • To the southwest: the closed Popescu door.
  • To the southeast: the closed Rossi door.
  • To the southwest: the closed Morales door.
  • To the southwest: the closed door of the police station.
  • To the southeast: the closed Achterberg door.
  • To the southeast: the closed door of the greengrocer's.
  • To the southwest: the closed Bianchi door.
You go into the police station.
  • To the east: a table.
  • Beside you: a station phone and Julia Achterberg.
  • Julia Achterberg is smiling.

> talk to Julia Achterberg
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Have you had a chance to talk with anyone lately?
  6. What have you heard from other people?
  7. What sounds have you heard lately?
  8. You can write to me at Box 1, Town Post.
  9. You can reach me on 101 at the street phone.
  10. Make up: “The clerk told me he saw you sit down.”
  11. Make up: “The guest told me he saw you sit down.”
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 3

You ask, “What have you seen around here?” Julia Achterberg replies, “I saw Caspian close the cupboard.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. You saw Caspian Achterberg close the cupboard?

> go out

You go out onto the street.
  • To the south: Caspian Achterberg.
  • Caspian Achterberg has a small smile at the corners of their mouth.

> wait 9

You wait.
You notice Lina Rossi to the north, a familiar face.

> time
Day 1 of spring, year 1, 8:19 (morning).

> talk to Lina Rossi
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Julia Achterberg told me they saw Caspian Achterberg close the cupboard.
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The clerk told me he saw you sit down.”
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 3

You ask, “What have you seen around here?” Lina Rossi shrugs. “Nothing comes to mind.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Julia Achterberg told me they saw Caspian Achterberg close the cupboard.

> wait until noon

You wait.
Lina Rossi goes out of sight.
You notice Priya Popescu to the north, a familiar face (the bookseller at the bookshop).
Lina Rossi comes back into view, to the north.
Priya Popescu goes out of sight.
Lina Rossi goes out of sight.
  • To the north: the baker and the porter.
  • The baker is smiling.
You stop waiting. You catch a few words nearby, but not who said them.
  • To the north: Caspian Achterberg.

> wait until noon

You wait.
You notice Xiomara Bianchi to the south, a familiar face.
Xiomara Bianchi goes out of sight.
You notice Clara Morales to the north, a familiar face.
Clara Morales goes out of sight.
Xiomara Bianchi comes back into view, to the north.
Xiomara Bianchi goes out of sight.
Clara Morales comes back into view, to the north.
Clara Morales goes out of sight.
It is around noon now. The sun is high, and the shadows on Honeysuckle Row have gone small and close, like cats.
  • To the south: Caspian Achterberg.

> time
Day 1 of spring, year 1, 11:00 (around noon).

> go home

You head home.
  • To the north: the baker and the porter.
  • To the northwest: the clerk (at the table) and the guest (at the table).
You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> wait until evening

You wait.
It is evening now.

> story
The day so far: The afternoon passed quietly at home.

> quit
```
