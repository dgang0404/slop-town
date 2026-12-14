# Seed 42, a town: a fight

**Written after playing — summary and findings, not game output.**

Rolls and wounds ([law and combat, step 2](../plans/law-and-combat.md)), and the law that now answers them. It was recorded again at the old-save clean-up (11 December 2026), at version 269, in the same town of 16 as [the constable](town-42-the-constable.md). It runs the base game with no mod, on easy and in the tidy layout. It was played live, a command at a time.

**What happened.**
- **Morning, outside the bakery.** Lina Rossi passes close by and the player attacks her. The first blow lands and Lina looks bruised. Lina hits back at once, and the player is bruised too. The second blow lands as well; Lina swings back and misses, and the player feels low.
- **Lina lands one more** while the player waits, then goes into the bakery.
- **The law.** Two constables on the beat, Julia and Caspian Achterberg, saw it and draw closer. Julia takes the player by the arm, "That's enough of that. You're coming with me.", and locks them in the station's cell for three hours.
- **The hourglass.** On the shelf by the bars is the station's keepsake, which could undo the blows. The player refuses it and serves the time. An officer lets them out onto the street.
- **The baker** was inside and saw nothing of the fight. Asked what he's seen, he tells of Imani Kowalski practising his forms that morning, and asked about sounds, "I heard a scuffle."
- **Lina** isn't seen again that day. The player's walk to her is refused, since she's out of sight.
- **The journal** keeps it in the player's words: "I hit Lina Rossi. Lina Rossi hit me.", "Julia Achterberg took me away to the cell." and "I turned away from a brass hourglass, and chose to serve my time."

**Fixed while playing.** The baker first answered "I saw Imani Kowalski practising_forms the .": a sighting of someone's morning forms had no words when told. It is now told "I saw Imani Kowalski practise his forms." (report.go), and asked about as "You saw Imani Kowalski practise his forms?".

**Still to fix.** The player has no way yet to see how hurt they still are after the fight.

**Recorded again on 12 December 2026** from the same commands, after days off came in: Luis Kowalski has the day off and stays longer at the bakery, where the journal hears him check in on Imani Kowalski. The constable still comes.

**Recorded again on 12 December 2026**, after families began to chat at home: the journal no longer hears Luis Kowalski check in on Imani Kowalski.

**Recorded again on 13 December 2026**, after friends began to seek each other out: Oskar Haddad no longer passes in the street.

**Recorded again on 13 December 2026** from the same commands, after the terminal tidy-ups ([terminal plan](../plans/terminal.md), steps 3 and 4): `actions` now groups what can be done, with things that take the same commands on one line, and in a conversation the choices that follow a reply come straight under it, without the question and how-to lines, which show once on entering a conversation and again on `?`.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-42-a-fight.txt](scripts/town-42-a-fight.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town town -seed 42 < docs/printouts/scripts/town-42-a-fight.txt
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

> wait 10

Lina Rossi hits you! You're bruised. You stop waiting. Julia Achterberg draws closer. Caspian Achterberg draws closer.

> wait 10

You wait.
Julia Achterberg takes hold of your arm. “That's enough of that. You're coming with me.” Julia Achterberg walks you to the police station and locks you in the cell. You're to be held for three hours. On the shelf by the bars sits a brass hourglass, the station's keepsake. Looking at it, you know it could take you back to just before you struck, and nobody would remember. (Type turn back time, or refuse.) You stop waiting.
  • To the west: a table, a station phone, and Julia Achterberg.

> wait 10

You wait.

> refuse

You turn away from a brass hourglass. It goes quiet. You'll serve your time.

> wait 3 hours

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

> walk to the baker

You walk toward the baker.
  • To the northeast: the closed Adeyemi door.
  • To the northwest: the closed Popescu door.
  • To the northeast: the closed Moreau door.
  • To the northwest: the clerk (at the table) and the guest (at the table).
You reach the baker. The baker looks up and sees it's you.
  • Inside the bakery: a closed cupboard.
  • In the bakery doorway: Nadia Adeyemi.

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

> 3

You ask, “What have you seen around here?” The baker replies, “I saw Imani Kowalski practise his forms.”
  1. Is there anything I can help you with?
  2. You saw Imani Kowalski practise his forms?
  3. Could I lend a hand with the work?

> talk to the baker
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. How's the bread today?
  6. You saw Imani Kowalski practise his forms?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?
  12. Could I lend a hand with the work?
  13. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 9

You ask what sounds he's heard lately. The baker replies, “I heard a scuffle.”
  1. Is there anything I can help you with?
  2. You heard a scuffle?
  3. Could I lend a hand with the work?

> walk to lina rossi
You can't see that from here.

> wait until evening

You wait.
Nadia Adeyemi goes out of sight.
Nadia Adeyemi comes back into view, in the bakery doorway.
You stop waiting. Nadia Adeyemi passes close by.
  • You notice Luis Kowalski to the south, a familiar face (married to Imani Kowalski, a nonbinary person).
  • Caspian Achterberg draws closer.
  • To the north: Nadia Adeyemi.

> wait until evening

You wait.
Nadia Adeyemi goes out of sight.
You stop waiting. Luis Kowalski passes close by. Honeysuckle Row smells of warm stone and somebody's lunch.
  • You notice Marcus Haddad to the south, a familiar face (married to Oskar Haddad, a nonbinary person).
  • Caspian Achterberg moves farther away.

> wait until evening

You stop waiting. Marcus Haddad passes close by.
  • Beside you: Luis Kowalski.

> wait until evening

You wait.
Luis Kowalski goes out of sight.
Marcus Haddad goes out of sight.
Marcus Haddad comes back into view, in the bakery doorway.
Marcus Haddad goes out of sight.
  • In the bakery doorway: the baker and the porter.
Imani Kowalski comes back into view, to the south.
You stop waiting. Imani Kowalski passes close by. Cloud as flat and white as a sheet of paper. Everything on Honeysuckle Row looks drawn in pencil. Someone's blossom has come down like confetti after a wedding nobody saw.
  • To the north: the baker and the porter.
  • Caspian Achterberg draws closer.

> go into the bakery

You walk toward the bakery.
  • Inside the bakery: Luis Kowalski.
You reach the bakery doorway.
  • Outside on the street: Imani Kowalski.
You enter the bakery.
  • In the bakery doorway: Imani Kowalski.

> wait 2 hours

You wait.
Imani Kowalski goes out of sight.
Luis Kowalski goes out of sight.
You don't feel so low any more.
You stop waiting. You catch a few words nearby, but not who said them.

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
Lina Rossi hit me.
I waited a while.
I was in the police station. Julia Achterberg took me away to the cell. I saw a table to the west. I saw a station phone to the west.
I waited a while.
I turned away from a brass hourglass, and chose to serve my time.
I waited a while.
I was on the street. An officer let me out of the cell. The sun is high, and the shadows on Honeysuckle Row have gone small and close, like cats. I saw the closed door of the greengrocer's to the southeast. I saw the closed door of the police station to the west. I saw the closed Rossi door to the northeast. I saw the closed Bianchi door to the southwest. I saw the closed Achterberg door to the east. I saw Nadia Adeyemi to the north. I saw the closed Morales door to the northwest.
I walked toward the baker. I saw the closed Adeyemi door to the northeast. I saw the closed Popescu door to the northwest.
I saw the closed Moreau door to the northeast.
I reached the baker. I saw a closed cupboard inside the bakery.
I asked the baker, “What have you seen around here?” The baker replied, “I saw Imani Kowalski practise his forms.”
I asked the baker, “What sounds have you heard lately?” The baker replied, “I heard a scuffle.”
I waited a while.
I saw Luis Kowalski to the south.
I waited a while.
Honeysuckle Row smells of warm stone and somebody's lunch.
I waited a while.
I saw Marcus Haddad to the south.
I waited a while.
Cloud as flat and white as a sheet of paper. Everything on Honeysuckle Row looks drawn in pencil. Someone's blossom has come down like confetti after a wedding nobody saw.
I waited a while.
I heard the guest speak from the other table.
I waited a while.
I walked toward the bakery.
I was in the bakery doorway. I walked toward the bakery.

Chapter 2 — A familiar town

I was in the bakery. I went into the bakery.
I waited a while.
I heard “after closing.” I don't know who spoke.

> quit
```
