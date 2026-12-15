# Seed 42, a town: taken away

**Written after playing — summary and findings, not game output.**

The law comes ([law and combat, step 3](../plans/law-and-combat.md)). It was recorded again at the old-save clean-up (11 December 2026), at version 269, in the same town of 16 as [the constable](town-42-the-constable.md). It runs the base game with no mod, on easy and in the tidy layout. It was played live, a command at a time.

**What happened.**
- **Morning, outside the bakery.** The player attacks Lina Rossi twice. Both blows land, and Lina hits back once.
- **Getting away.** The player goes home. Within half an hour there's a knock at the door. Julia Achterberg is on the step, "There you are. You're coming with me.", and walks the player to the police station's cell. Two wounds dealt make three hours.
- **In the cell.** The station's brass hourglass is offered, and the player refuses it. The door is locked when they try to go out. They shout for help, and Julia comes over to ask what the trouble is, then says not to shout for nothing.
- **Let out.** At the end of the three hours an officer unlocks the cell, and the player is out on the street in front of the station.
- **The journal** keeps it: "Julia Achterberg took me away to the cell.", "I turned away from a brass hourglass, and chose to serve my time." and "An officer let me out of the cell."

**Still to fix.**
- Julia is "smiling" while locking the player up: an officer's mood shows on their face whatever they're doing.
- The journal says Julia took the player away, but not that it was from the player's own door.

**Recorded again on 12 December 2026** from the same commands, after days off came in: Marcus Haddad goes by in place of Luis Kowalski, who has the day off, so the wait runs on to the afternoon.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-42-taken-away.txt](scripts/town-42-taken-away.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town town -seed 42 < docs/printouts/scripts/town-42-taken-away.txt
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

> go home

You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> wait 30

You wait.
There's a knock at your door. Julia Achterberg is on the step. “There you are. You're coming with me.” Julia Achterberg walks you to the police station and locks you in the cell. You're to be held for three hours. On the shelf by the bars sits a brass hourglass, the station's keepsake. Looking at it, you know it could take you back to just before you struck, and nobody would remember. (Type turn back time, or refuse.) You stop waiting.
  • To the west: a table, a station phone, and Julia Achterberg.
  • Julia Achterberg is smiling.

> go out
The cell door is locked.

> refuse

You turn away from a brass hourglass. It goes quiet. You'll serve your time.

> shout for help

You shout for help!

> wait until afternoon

You wait.
Julia Achterberg hurries up to you. “What's the trouble?” You've nothing to report, and say so. “Then mind you don't shout for help for nothing,” Julia Achterberg says. You stop waiting. Julia Achterberg draws closer.

> wait until afternoon

You wait.
An officer unlocks the cell. You're free to go, and step out onto the street. You stop waiting. You step onto the street. The sun is high, and the shadows on Honeysuckle Row have gone small and close, like cats.
  • To the southeast: the closed door of the greengrocer's.
  • To the west: the closed door of the police station.
  • To the north: the baker, the porter, and Nadia Adeyemi.
  • To the northeast: the closed Rossi door.
  • To the southwest: the closed Bianchi door.
  • To the east: the closed Achterberg door.
  • To the south: Caspian Achterberg.
  • To the northwest: the closed Morales door.
  • Familiar face: Nadia Adeyemi.

> wait until afternoon

You wait.
Nadia Adeyemi goes out of sight.
You notice Luis Kowalski to the south, a familiar face (married to Imani Kowalski, a nonbinary person).
  • Nadia Adeyemi comes back into view, to the north.
You stop waiting. Luis Kowalski passes close by.
  • Beside you: Caspian Achterberg.
  • Nadia Adeyemi draws closer.

> wait until afternoon

You wait.
Nadia Adeyemi goes out of sight.
You notice Marcus Haddad to the north, a familiar face (married to Oskar Haddad, a nonbinary person).
Luis Kowalski goes out of sight.
Marcus Haddad goes out of sight.
Marcus Haddad comes back into view, to the north.
Marcus Haddad goes out of sight.
It is afternoon now. Cloud as flat and white as a sheet of paper. Everything on Honeysuckle Row looks drawn in pencil. Someone's blossom has come down like confetti after a wedding nobody saw.
  • To the north: Caspian Achterberg.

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
I hit Lina Rossi. Lina Rossi hit me.
I hit Lina Rossi. Lina Rossi swung at me and missed. I felt low.
I was in my living room. I headed home to my house. I saw the picture to the south. I saw the armchair to the southeast. I saw the closed pantry to the south. I saw the closed wardrobe in my bedroom.
I waited a while.

Chapter 2 — Someone taken in

I was in the police station. Julia Achterberg took me away to the cell. I saw a table to the west. I saw a station phone to the west.
I turned away from a brass hourglass, and chose to serve my time.
I shouted for help.
I waited.
Julia Achterberg asked me, “What's the trouble?” I replied, “Nothing, as it turns out.”
I waited a while.
I was on the street. An officer let me out of the cell. The sun is high, and the shadows on Honeysuckle Row have gone small and close, like cats. I saw the closed door of the greengrocer's to the southeast. I saw the closed door of the police station to the west. I saw the closed Rossi door to the northeast. I saw the closed Bianchi door to the southwest. I saw the closed Achterberg door to the east. I saw Nadia Adeyemi to the north. I saw the closed Morales door to the northwest.
I waited a while.
I saw Luis Kowalski to the south.
I waited a while.
Honeysuckle Row smells of warm stone and somebody's lunch.
I waited a while.
I saw Marcus Haddad to the north.
I waited a while.
Cloud as flat and white as a sheet of paper. Everything on Honeysuckle Row looks drawn in pencil. Someone's blossom has come down like confetti after a wedding nobody saw.

> quit
```
