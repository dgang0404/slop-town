# Seed 42, a town: shouting for help

**Written after playing — summary and findings, not game output.**

Raising the alarm ([law and combat, step 1](../plans/law-and-combat.md)), at version 263, in the same town of 16 as [the constable](town-42-the-constable.md). It runs the base game with no mod, on easy and in the tidy layout. It was played live, a command at a time.

**What happened.**
- **8:00, on the street.** The bookshop isn't open yet. The player shouts for help. The baker and the porter hear it. So does Caspian Achterberg, a constable walking the beat further down the street, who turns back.
- **A few minutes later.** Caspian hurries up: "What's the trouble?" There's nothing to tell, and Caspian says not to shout for help for nothing. There are no fights yet; they come in step 2.
- **The baker.** Asked what sounds they've heard lately, the baker says, "I heard someone shout for help."
- **At home.** The player shouts again from their living room. A shout doesn't carry through a shut door, so nobody comes.
- **The journal** keeps all of it in the player's words: "I shouted for help." "Caspian Achterberg asked me, “What's the trouble?” I replied, “Nothing, as it turns out.”"

**Still to fix.** After "Caspian Achterberg hurries up to you" the scene also says "Caspian Achterberg draws closer", which is told twice.

**Recorded again at version 268** from the same commands. The only change is the town's martial-arts master, Imani Kowalski, practising forms in the street in the morning, and the journal remembering it ([the master](town-3-the-master.md)).

**Recorded again on 13 December 2026** from the same commands, after the terminal tidy-ups ([terminal plan](../plans/terminal.md), steps 3 and 4): `actions` now groups what can be done, with things that take the same commands on one line, and in a conversation the choices that follow a reply come straight under it, without the question and how-to lines, which show once on entering a conversation and again on `?`.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-42-shout-for-help.txt](scripts/town-42-shout-for-help.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town town -seed 42 < docs/printouts/scripts/town-42-shout-for-help.txt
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

> go into the bookshop
The bookshop is closed.

> shout for help

You shout for help!
  • In the bakery doorway: the baker and the porter.
  • Caspian Achterberg moves farther away.

> wait 30

You wait.
The baker is smiling.
  • Imani Kowalski goes out of sight.
Caspian Achterberg hurries up to you. “What's the trouble?” You've nothing to report, and say so. “Then mind you don't shout for help for nothing,” Caspian Achterberg says. You stop waiting.
  • Inside the bakery: the baker and the porter.
  • Caspian Achterberg draws closer.

> walk to the baker

You reach the baker. The baker looks up and sees it's you.
  • Inside the bakery: a closed cupboard.

> talk to the baker
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. How's the bread today?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. Where can I write to you?
  10. What number can I reach you on?
  11. You can write to me at Box 1, Town Post.
  12. Could I lend a hand with the work?
  13. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 8

You ask, “What sounds have you heard lately?” The baker replies, “I heard someone shout for help.”
  1. Is there anything I can help you with?
  2. You heard someone shout for help?
  3. Could I lend a hand with the work?

> cancel
Cancelled.

> go home

You head home. The baker goes back to work. You step onto the street.
  • To the south: Caspian Achterberg.
  • Caspian Achterberg has a small smile at the corners of their mouth.
You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> shout for help

You shout for help!

> wait 30

You wait.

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
I shouted for help.
I waited a while.
Caspian Achterberg asked me, “What's the trouble?” I replied, “Nothing, as it turns out.”
I was in the bakery doorway. I reached the baker. I saw a closed cupboard inside the bakery.
I asked the baker, “What sounds have you heard lately?” The baker replied, “I heard someone shout for help.”
I was on the street. I headed home. Sun along Honeysuckle Row, low enough to come in under the shop awnings.
I was in my living room. I headed home to my house. I saw the picture to the south. I saw the armchair to the southeast. I saw the closed pantry to the south. I saw the closed wardrobe in my bedroom.
I shouted for help.
I waited a while.

> quit
```
