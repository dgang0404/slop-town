# Seed 42, a kickabout

**Written after playing — summary and spoilers, not game output.**

Oskar Novak walks south along the street, past the bakery and the shop doors, and waits. Kenji Moreau comes by. Oskar kicks a ball about with him. Oskar keeps the ball. Kenji tackles him and keeps it, and Oskar tackles him back. Oskar shoots wide. Kenji shoots wide. **The game ends level.** While they play, other people pass on the street, and at the end Kenji is practising forms.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, in the tidy layout. The player's commands are in [scripts/town-42-football.txt](scripts/town-42-football.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -seed 42 < docs/printouts/scripts/town-42-football.txt
```

```
A look at your town (seed 42)
  Present day. A working village, busy on weekdays and slow on Sundays.
  A village of 10 people on Honeysuckle Row, with the bakery, a bookshop, a greengrocer's and a police station.
  Honeysuckle Row was where the nets were mended, and the iron rings for drying them are still in the walls.
  The bakery has stood here for seventy-nine years; the bookshop opened forty-three years ago, the greengrocer's twenty-five and the police station sixty-nine.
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
Who's who: 1 the clerk and the guest, sitting at the table · 2 the porter
Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> south

The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips. The painted door is now open.
  • Inside the bakery: a closed cupboard.
  • Beside you: the porter.
  • You notice Caspian Osei to the south, a familiar face (the greengrocer at the greengrocer's).

> south

  • To the north: the porter.
  • To the southeast: the closed Moreau door at number 2.
  • Caspian Osei draws closer.

> south

  • To the southwest: the closed door of the bookshop.
  • You notice the baker to the north, a familiar face.
  • To the southeast: the closed Osei door.

> south

  • To the southeast: the closed Rossi door.
  • To the southwest: the closed Moreau door at number 5.

> wait 37

You wait.
You notice Kenji Moreau to the south, a familiar face (walking out with Julia Achterberg, a man).

> football

Oskar Novak kicks a ball about with Kenji Moreau.

You notice Julia Achterberg to the south, a familiar face (the police constable at the police station).

> wait 10

You wait.
Julia Achterberg goes out of sight.
Oskar Novak keeps the ball.

> wait 10

You wait.
Kenji Moreau tackles Oskar Novak.
Sun along Honeysuckle Row, low enough to come in under the shop awnings.

> wait 10

You wait.
Kenji Moreau keeps the ball.

> wait 10

You wait.
You stop waiting. Lina Rossi passes close by.
  • Familiar face: Lina Rossi.

> wait 10

You wait.
Oskar Novak tackles Kenji Moreau.
Lina Rossi goes out of sight.

> wait 10

You wait.
Oskar Novak shoots. The shot goes wide.
You notice Imani Kowalski to the south, a familiar face (the bookseller at the bookshop).
You stop waiting. Imani Kowalski passes close by.

> wait 10

You wait.
Imani Kowalski goes out of sight.
Kenji Moreau shoots. The shot goes wide. The game ends level. Kenji Moreau moves slowly through a set of practised forms, striking at the air, turning, and striking again.
Lina Rossi comes back into view, to the north.
Lina Rossi draws closer.

> quit
```
