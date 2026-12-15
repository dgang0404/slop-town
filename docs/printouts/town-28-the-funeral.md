# Seed 28, Marmalade Row: the funeral

**Written after playing — summary and findings, not game output.**

The dead are laid out, then buried ([food and sleep, step 13](../plans/food-and-sleep.md)). The same town as [the overhearing way](town-28-overhearing.md) and [talking](town-28-talking.md), with the murder mystery pack, on easy and in the tidy layout. It was played live, a command at a time, on 11 December 2026.

**What happened.**
- **The first day,** the player waits out the evening, goes home and sleeps.
- **The second day,** word comes that Pablo Kim has been found at the far end of the street. During the player's wait, the constable Ana Kim, his wife, carries him home to be laid out, and word goes round when the funeral is to be: “Word goes round: Pablo Kim's funeral is to be at the graveyard tomorrow, at one in the afternoon.” The day was drawn from the seed, one to three days after the laying-out, and so was the hour.
- **The third day,** the player goes to the graveyard at eleven, where Leopold Fischer, the sexton, is at work. He goes out, and comes back with Pablo: “Leopold Fischer brings Pablo Kim into the graveyard.” Pablo lies there, laid out. Ana and the children, Noah, Maya and Samuel, gather one by one, each grieving their own way: Noah's face is set hard, and Samuel has a far-off look.
- **At a quarter to two** the sexton leads it: “Leopold Fischer says a few words, and Pablo Kim is laid to rest.” Pablo is seen no more; the grave stays, “fresh earth, and a new headstone that reads “Pablo Kim””. Samuel leaves at once, and the others stay a while.
- **The story** keeps it: “I saw Pablo Kim laid to rest.”

**Found while playing.**
- The day of the funeral was first told one day too late (“the day after tomorrow”), counted from the start of the player's wait rather than the laying-out. Fixed before this was recorded.
- A grave was found “on the floor”, as if indoors. The graveyard is out of doors now: “on the ground”.
- The player saw the sexton come back with the body as being carried “to the graveyard”, though they were in it. It reads “brings … into the graveyard” now.
- Left as it is: as the burial is told, the scene adds “Pablo Kim goes out of sight.”, the usual line for someone no longer seen.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, in the tidy layout. The player's commands are in [scripts/town-28-the-funeral.txt](scripts/town-28-the-funeral.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 28 < docs/printouts/scripts/town-28-the-funeral.txt
```

```
A look at your town (seed 28)
  The nineteen-twenties. A village where the hemlines are rising and the old folk are tutting about it.
  A village of 12 people on Marmalade Row, with the confectionery, a bookshop, a library, a police station and a graveyard.
  Marmalade Row runs past the college gates, and in term time the pavements are thick with gowns and bicycles.
  The confectionery has stood here for eighty-four years; the bookshop opened eleven years ago, the library forty-seven, the police station thirty-nine and the graveyard twenty-six.
  Oskar Dubois: lives at 6 Marmalade Row.
  Leila Kowalski: the librarian at the library, walking out with Leopold Fischer, a man, lives at 5 Marmalade Row.
  Ana Kim: the police constable at the police station, married to Pablo Kim, a nonbinary person, lives at 2 Marmalade Row.
  You are Caspian Wong, a visitor. You are a trans man.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
The street lamps on Marmalade Row are still on, though the sky behind the roofs has gone the colour of weak tea.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the south: an open wooden food stand, an open laying coop, the salesperson, and a street phone.
  • To the west: a dry mint planter.
  • In the wooden food stand: a carrot.
  • To the southwest: the closed Fischer door.
  • Familiar faces: the clerk, the guest, and the salesperson.

2 .               ? ? ?
. .               # ? ?
y @               + ? ?
. 1T              # ? ?
+ .               ? ? ?
? .               ? ? ?
? c*              ? ? ?
? **************c ? ? ?
? .               ? ? ?
? .               ? ? ?
? .               ? ? ?
Who's who: 1 the salesperson · 2 the clerk and the guest, sitting at the table
Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> look
You are on the street.
The street lamps on Marmalade Row are still on, though the sky behind the roofs has gone the colour of weak tea.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the south: an open wooden food stand, an open laying coop, the salesperson, and a street phone.
  • To the west: a dry mint planter.
  • In the wooden food stand: a carrot.
  • To the southwest: the closed Fischer door.
  • Familiar faces: the clerk, the guest, and the salesperson.

2 .               ? ? ?
. .               # ? ?
y @               + ? ?
. 1T              # ? ?
+ .               ? ? ?
? .               ? ? ?
? c*              ? ? ?
? **************c ? ? ?
? .               ? ? ?
? .               ? ? ?
? .               ? ? ?
Who's who: 1 the salesperson · 2 the clerk and the guest, sitting at the table

> wait until evening

You wait.
  • Inside the confectionery: a confectionery phone and a prep bench.
While you wait, you notice 9 people.
  • the chef inside the confectionery, a familiar face.
  • Leila Kowalski to the south, a familiar face (the bookseller at the bookshop).
  • Ana Kim to the south, a familiar face (the police constable at the police station).
  • Leopold Fischer to the south, a familiar face (the sexton at the graveyard).
  • Noah Kim to the south, a familiar face (Pablo Kim's child). Noah Kim's eyes have brightened.
  • Pablo Kim to the south, a familiar face (the florist at the florist's).
  • Oskar Dubois to the south, a familiar face.
  • Maya Kim to the south, a familiar face (Pablo Kim's child).
  • Samuel Kim to the south, a familiar face (Pablo Kim's child).
Leila Kowalski moves slowly through a set of practised forms, striking at the air, turning, and striking again.
Ana Kim goes out of sight.
Leopold Fischer goes out of sight.
The chef has a small smile at the corners of their mouth.
Leila Kowalski goes out of sight.
Noah Kim goes out of sight.
Pablo Kim goes out of sight.
Oskar Dubois goes out of sight.
Samuel Kim goes out of sight.
Maya Kim goes out of sight.
Oskar Dubois goes out of sight.
Pablo Kim goes out of sight.
It is evening now. Fog has come in and taken the end of Marmalade Row away. Your footsteps sound close. The painted door is now open.
  • Inside the confectionery: the salesperson and Maya Kim.

> go home

You head home to your house. You are in your living room.
  • To the south: the photograph and the closed pantry.
  • To the southeast: the settee.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
  • To the southeast: the dresser.
You lie down and go to sleep.
Looking back on the day: Nothing happened all day.
You wake up. You slept badly.

> wait until morning

You wait.
Word spreads along the street like a chill: Pablo Kim has been found in the street at the far end of Marmalade Row, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> wait until evening

You wait.
Word goes round: Pablo Kim's funeral is to be at the graveyard tomorrow, at one in the afternoon.
It is evening now.

> sleep

You lie down and go to sleep.
Looking back on the day: Word came that Pablo Kim had died. Nothing happened all morning at home. Nothing happened all afternoon at home.
You wake up. You slept badly.

> wait until morning

You wait.
It is morning now.

> time
Day 3 of spring, year 1, 8:00 (morning).

> wait until noon

You wait.
It is around noon now.

> time
Day 3 of spring, year 1, 11:00 (around noon).

> go out

You go out onto the street. Marmalade Row smells of warm stone and somebody's lunch. Someone's blossom has come down like confetti after a wedding nobody saw.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • In the confectionery doorway: the chef and the salesperson.

> go into the graveyard

You walk toward the graveyard.
  • Inside the confectionery: a closed chest.
  • To the north: the chef and the salesperson.
  • To the southeast: the closed Kim door.
  • To the southeast: the closed door of the florist's.
  • To the southwest: the closed door of number 3.
  • To the southeast: the closed Dubois door.
  • To the southwest: the closed Kowalski door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed door of the police station.
  • To the southwest: the closed door of number 9.
  • To the southwest: the closed door of number 11.
  • To the southeast: the closed door of number 12.
  • To the southwest: a closed graveyard gate.
You go into the graveyard.
  • Beside you: Leopold Fischer.

> look
You are in the graveyard.
You're hungry.
  • Beside you: Leopold Fischer.
  • Familiar face: Leopold Fischer (the sexton at the graveyard).

? #  # ? ?
# @1 . . #
# .  . . #
? #  # # ?
Who's who: 1 Leopold Fischer

> wait 30

You wait.
Leopold Fischer goes out of sight.
Leopold Fischer brings Pablo Kim into the graveyard.
  • To the east: Pablo Kim (laid out).
  • Beside you: Leopold Fischer.

> wait 30

You wait.

> wait 30

You wait.
Ana Kim comes back into view, here.
Noah Kim comes back into view, here. Noah Kim's face is set hard.
  • Maya Kim comes back into view, here.
  • Samuel Kim comes back into view, here.
  • Samuel Kim has a far-off look.

> wait 30

You wait.

> look
You are in the graveyard.
You're hungry.
  • To the east: Pablo Kim (laid out).
  • Beside you: Noah Kim, Maya Kim, Ana Kim, Leopold Fischer, and Samuel Kim.
  • Noah Kim's face is set hard.
  • Samuel Kim has a far-off look.
  • Familiar faces: Pablo Kim (the florist at the florist's), Noah Kim (Pablo Kim's child), Maya Kim (Pablo Kim's child), Ana Kim (the police constable at the police station), Leopold Fischer (the sexton at the graveyard), and Samuel Kim (Pablo Kim's child).

? #  # ? ?
# @1 . 2 #
# .  . . #
? #  # # ?
Who's who: 1 Noah Kim, Maya Kim, Ana Kim, Leopold Fischer, and Samuel Kim · 2 Pablo Kim, laid out

> wait 30

You wait.

> wait 30

You wait.
Leopold Fischer says a few words, and Pablo Kim is laid to rest. You stop waiting.
  • To the east: the grave of Pablo Kim.
  • Pablo Kim goes out of sight.
  • Samuel Kim goes out of sight.

> look
You are in the graveyard.
You're hungry.
  • To the east: the grave of Pablo Kim.
  • Beside you: Noah Kim, Maya Kim, Ana Kim, and Leopold Fischer.
  • Noah Kim's face is set hard.
  • Familiar faces: Noah Kim (Pablo Kim's child), Maya Kim (Pablo Kim's child), Ana Kim (the police constable at the police station), and Leopold Fischer (the sexton at the graveyard).

? #  # ? ?
# @1 . * #
# .  . . #
? #  # # ?
Who's who: 1 Noah Kim, Maya Kim, Ana Kim, and Leopold Fischer

> walk to the grave of pablo kim

You reach the grave of Pablo Kim.

> examine the grave of pablo kim

You find the grave of Pablo Kim on the ground to the east, fresh earth, and a new headstone that reads “Pablo Kim”.

> story
The day so far: I saw Pablo Kim laid to rest.

> quit
```
