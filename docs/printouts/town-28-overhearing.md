# Seed 28, Marmalade Row: waiting for a confidence

**Written after playing — summary and spoilers, not game output.**

The player tries waiting for a confidence. It was played again at the old-save clean-up (11 December 2026), at version 269. The street now has a police station, and Ana Kim, the wife of the man who dies, is its constable.

After Pablo Kim is found, the bookseller Leila Kowalski gives an alibi naming Ana: “I was at home all evening. Ask Ana Kim. She saw me there.” The player waits outside the home of Leila's sweetheart, Leopold Fischer, which on the longer street is up past the food stand, out of sight of the bookshop's door. During the wait, Ana carries her husband home to be laid out: “Ana Kim carries Pablo Kim home, to be laid out.” ([food and sleep, step 13](../plans/food-and-sleep.md)). Leopold, the street's sexton since it gained its graveyard, is at work at the far end, and Oskar Dubois comes by twice, but no confession comes. The player goes home. The next morning the copper kettle lies in the street where Pablo fell. The player knocks at the Kims' door, and Noah Kim lets them in: “You see Pablo Kim, laid out in the bedroom.” Pablo has “a round bruise at the shoulder, and another at the jaw”, and out in the street the round-bellied kettle has a fresh dent. Maya Kim comes into view and goes again while the player waits. Once the bookshop opens, the player goes in and names Leila, already at work there. **Solved by the weapon matching the wound.** Word goes to the station, and within the hour Ana Kim takes Leila Kowalski away to the police station. The book is told after Hamlet.

Background: a culprit's way of handling fear is drawn from the seed, and trusting a sweetheart doesn't guarantee a confession. Leila doesn't confide; fearing the player after being asked about last night, they leave the kettle at the far end of the street that night, where the player finds it. This playthrough doesn't demonstrate a successful overhearing; it shows the wait coming to nothing.

From food and sleep step 8 (11 December 2026), seeing an arrest is a moment of the story, and the day's story ends “I worked out it was Leila Kowalski, and said so. I saw Leila Kowalski taken away.” The player also feels how they slept: badly the first night, and barely at all the second, after going to bed hungry on the day the body was found. They wake irritable.

**Recorded again on 12 December 2026** from the same commands, after families began to chat at home: Leila Kowalski no longer slips when asked what she saw. A slip is rolled on each event's place in the record, so more talk elsewhere changes it. The "conscience caught" heading now opens chapter 3 instead of closing chapter 2. Samuel and Maya Kim are now in their living room together when the player calls.

**Recorded again on 13 December 2026** from the same commands, after a kickabout can start on its own. A game elsewhere adds an event, and a slip is rolled on each event's place in the record, so Leila Kowalski's face slips again when she gives her alibi. The "conscience caught" heading closes chapter 2 once more.

**Recorded again on 13 December 2026** from the same commands, after reading and study: a sitting elsewhere changes the place of each event in the record, so Leila Kowalski's face no longer slips when she gives her alibi, and the conscience-caught heading opens chapter 3 again.

**Recorded again on 13 December 2026** from the same commands, after townsfolk began noting the faces they know where they meet ([narration plan](../plans/narration-engine.md)). The new events change each event's place in the record, and Leila Kowalski's slip is rolled on that, so it comes back: her eyes flick away when she answers, the day's story says she couldn't look the player in the eye, and “The conscience caught” heads chapter 2 again.

**Recorded again on 13 December 2026** from the same commands, after the terminal tidy-ups ([terminal plan](../plans/terminal.md), steps 3 and 4): `actions` now groups what can be done, with things that take the same commands on one line, and in a conversation the choices that follow a reply come straight under it, without the question and how-to lines, which show once on entering a conversation and again on `?`.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026** from the same commands, after shops were added ([money](../plans/money.md), step 2): an open shop's wares are on its counter, counted ("three bags of apples"), and `look` there says what's for sale and the prices. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-28-overhearing.txt](scripts/town-28-overhearing.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 28 < docs/printouts/scripts/town-28-overhearing.txt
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

> time
Day 2 of spring, year 1, 1:06 (night).

> wait until morning

You wait.
Word spreads along the street like a chill: Pablo Kim has been found in the street at the far end of Marmalade Row, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street. Rain, light and patient. Umbrellas come out along Marmalade Row one by one, as if someone gave a signal.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • In the confectionery doorway: the chef and the salesperson.
  • To the south: Pablo Kim (lying still) and Leila Kowalski.

> look
You are on the street.
Rain, light and patient. Umbrellas come out along Marmalade Row one by one, as if someone gave a signal. You're hungry.
  • Inside the confectionery: the confectionery phone and the prep bench.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: the open painted door.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the south: the open wooden food stand, the open laying coop, the street phone, Pablo Kim (lying still), and Leila Kowalski.
  • To the west: the dry mint planter.
  • In the confectionery doorway: the chef and the salesperson.
  • In the wooden food stand: the carrot.
  • To the southwest: the closed Fischer door.
  • Familiar faces: the clerk, the guest, the chef, the salesperson, Pablo Kim (the florist at the florist's), and Leila Kowalski (the bookseller at the bookshop).

2 .                ?  ? ?
. .                #  ? .
y @                /1 * T
. T                #  ? .
+ .                ?  ? ?
? .                ?  ? ?
? c*               ?  ? ?
? **************c3 ?  ? ?
? .                ?  ? ?
? .                ?  ? ?
? 4                ?  ? ?
Who's who: 1 the chef and the salesperson · 2 the clerk and the guest, sitting at the table · 3 Leila Kowalski · 4 Pablo Kim, lying still

> wait 60

You wait.
The chef has a small smile at the corners of their mouth.
  • Leila Kowalski goes out of sight.
  • In the confectionery doorway: the chef and the salesperson.

> time
Day 2 of spring, year 1, 9:01 (morning).

> go into the bookshop

You walk toward the bookshop.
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
You go into the bookshop.
  • To the east: a counter, six novels, five books of poems, and six guidebooks.
  • Beside you: Leila Kowalski and a flat iron.

> talk to leila kowalski
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. What's been on your mind lately?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a sheep laying a lamb stew egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask, “What did you see last night?” Leila Kowalski replies, “I was at home all evening. Ask Ana Kim. She saw me there.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. What's been on your mind lately?

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the north: the chef and the salesperson.
  • To the south: Pablo Kim (lying still).

> look
You are on the street.
Rain, light and patient. Umbrellas come out along Marmalade Row one by one, as if someone gave a signal. You're hungry.
  • To the northwest: the clerk (at the table), the guest (at the table), and the closed Kowalski door.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the north: the open wooden food stand, the chef, the salesperson, and the street phone.
  • To the southwest: the closed door of number 9.
  • Beside you: the open laying coop.
  • To the west: the closed door of the bookshop.
  • To the east: the closed door of the police station.
  • In the wooden food stand: the carrot.
  • To the south: Pablo Kim (lying still).
  • To the northeast: the closed Dubois door.
  • Familiar faces: the clerk, the guest, the chef, the salesperson, and Pablo Kim (the florist at the florist's).

3 .                ? ? ?
? .                ? ? ?
? 2                ? ? ?
? T                ? ? ?
? .                ? ? ?
? .                ? ? ?
+ c*               + ? ?
+ @**************c + ? ?
+ .                # ? ?
? .                ? ? ?
? 1                ? ? ?
Who's who: 1 Pablo Kim, lying still · 2 the chef and the salesperson · 3 the clerk and the guest, sitting at the table

> walk to the street phone

You walk toward the street phone.
You reach the street phone.

> walk to the fischer door
You are already within reach of the Fischer door.

> look
You are on the street.
Rain, light and patient. Umbrellas come out along Marmalade Row one by one, as if someone gave a signal. You're hungry.
  • To the northwest: the clerk (at the table), the guest (at the table), and the dry mint planter.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the south: the open wooden food stand, the open laying coop, and Pablo Kim (lying still).
  • To the southeast: the closed door of the florist's.
  • To the north: the chef, the salesperson, and the street phone.
  • To the southwest: the closed door of number 3.
  • In the wooden food stand: the carrot.
  • To the east: the closed Kim door.
  • To the west: the closed Fischer door.
  • Familiar faces: the clerk, the guest, the chef, the salesperson, and Pablo Kim (the florist at the florist's).

2 .               ? ? ?
. .               # ? ?
y 1               ? ? ?
. T               # ? ?
+ @               + ? ?
+ .               + ? ?
? c*              ? ? ?
? **************c ? ? ?
? .               ? ? ?
? .               ? ? ?
? 3               ? ? ?
Who's who: 1 the chef and the salesperson · 2 the clerk and the guest, sitting at the table · 3 Pablo Kim, lying still

> wait until evening

You wait.
Ana Kim comes back into view, to the south.
Ana Kim carries Pablo Kim home, to be laid out. Word goes round: Pablo Kim's funeral is to be at the graveyard tomorrow, at one in the afternoon. You stop waiting.
  • Beside you: Ana Kim.
  • Pablo Kim goes out of sight.

> wait until evening

You wait.
Ana Kim goes out of sight.
  • To the north: the chef and the salesperson.
Oskar Dubois comes back into view, to the south.
  • To the north: the chef and the salesperson.
Oskar Dubois goes out of sight.
Oskar Dubois comes back into view, to the north.
Oskar Dubois goes out of sight.
It is evening now. The last of the light catches a weathervane above Marmalade Row and lets it go. Someone's blossom has come down like confetti after a wedding nobody saw.
  • Leila Kowalski comes back into view, to the south.
  • Leopold Fischer comes back into view, to the south.

> wait 10

You wait.
  • To the north: the chef and the salesperson.
Leila Kowalski goes out of sight.
Leopold Fischer goes out of sight.

> look
You are on the street.
The last of the light catches a weathervane above Marmalade Row and lets it go. Someone's blossom has come down like confetti after a wedding nobody saw. You're hungry.
  • To the northwest: the clerk (at the table), the guest (at the table), and the dry mint planter.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the south: the open wooden food stand and the open laying coop.
  • To the southeast: the closed door of the florist's.
  • To the north: the chef, the salesperson, and the street phone.
  • To the southwest: the closed door of number 3.
  • In the wooden food stand: the carrot.
  • To the east: the closed Kim door.
  • To the west: the closed Fischer door.
  • Familiar faces: the clerk, the guest, the chef, and the salesperson.

2 .               ? ? ?
. .               # ? ?
y 1               ? ? ?
. T               # ? ?
+ @               + ? ?
+ .               + ? ?
? c*              ? ? ?
? **************c ? ? ?
? .               ? ? ?
? .               ? ? ?
? .               ? ? ?
Who's who: 1 the chef and the salesperson · 2 the clerk and the guest, sitting at the table

> story
The day so far: Word came that Pablo Kim had died. I saw Pablo Kim carried home. Nothing happened all afternoon on the street.

> go home

You head home.
You head home to your house. You are in your living room.

> sleep

You head to bed.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: Word came that Pablo Kim had died. I saw Pablo Kim carried home. Nothing happened all afternoon on the street.
You wake up. You slept badly.

> time
Day 3 of spring, year 1, 1:18 (night).

> wait until morning

You wait.
It is morning now.

> time
Day 3 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street. Sun along Marmalade Row, low enough to come in under the shop awnings.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • In the confectionery doorway: the chef and the salesperson.
  • To the south: a copper kettle.

> walk to the fischer door

You walk toward the Fischer door.
You reach the Fischer door.

> walk to the kim door
You are already within reach of the Kim door.

> knock on the kim door

You knock on the Kim door. Noah Kim opens the door and lets you in. You are in Pablo Kim's home, at 2 Marmalade Row. You see Pablo Kim, laid out in the bedroom.
  • To the south: a painting, a closed pantry, Noah Kim, Maya Kim, and Samuel Kim.
  • To the southeast: an armchair.
  • Noah Kim's eyes have brightened.
  • Samuel Kim has a far-off look.

> walk to pablo kim

You walk toward Pablo Kim.
You reach Pablo Kim. You are in Pablo Kim's home, at 2 Marmalade Row.
  • To the southeast: a lamp.

> look
You are in Pablo Kim's home, at 2 Marmalade Row.
You're hungry.
  • To the east: Pablo Kim (laid out).
  • To the southeast: the lamp.
  • You see Maya Kim in the living room.
  • You see Samuel Kim in the living room.
  • Samuel Kim has a far-off look.
  • Familiar faces: Pablo Kim (the florist at the florist's), Maya Kim (Pablo Kim's child), and Samuel Kim (Pablo Kim's child).

. . . @ 1
2 ? # . .
? ? ? . .
? ? ? . *
Who's who: 1 Pablo Kim, laid out · 2 Maya Kim and Samuel Kim

> examine pablo kim

You find Pablo Kim laid out. They aren't breathing. There's a round bruise at the shoulder, and another at the jaw.

> go out

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).

> walk to the copper kettle

You walk toward the copper kettle.
  • To the southwest: the closed door of number 11.
  • To the southeast: the closed door of number 12.
You reach the copper kettle.
  • To the southwest: a closed graveyard gate.

> examine the copper kettle

You find the copper kettle on the ground to the south, a new dent in its side, still bright. It's round-bellied copper, heavy when full.

> take the copper kettle

You take the copper kettle.

> wait 60

You wait.
Maya Kim comes back into view, to the north.
Maya Kim goes out of sight.
  • To the north: the chef and the salesperson.

> wait 60

You wait.

> wait 60

You wait.
  • To the north: the chef and the salesperson.
Marmalade Row smells of warm stone and somebody's lunch. Someone's blossom has come down like confetti after a wedding nobody saw.

> go into the bookshop

You walk toward the bookshop.
  • To the northwest: the clerk (at the table) and the guest (at the table).
You go into the bookshop.
  • Beside you: Leila Kowalski.
  • To the east: two novels, three books of poems, and two guidebooks.

> look
You are in the bookshop.
For sale here: a novel, 13 acorns; a book of poems, 11 acorns; a guidebook, 8 acorns. You're hungry.
  • To the east: a counter, eight novels, eight books of poems, and eight guidebooks.
  • Beside you: Leila Kowalski and the flat iron.
  • You carry the copper kettle.
  • Familiar face: Leila Kowalski (the bookseller at the bookshop).

? #   #   ? ?
# @1* *** . #
# .   .   . #
? #   #   # ?
Who's who: 1 Leila Kowalski

> accuse leila kowalski on the street with the copper kettle

You tell Leila Kowalski, “It was you, on the street, with the copper kettle.” It all fits at last. Leila Kowalski did it, in the street at the far end of Marmalade Row, with the copper kettle, because they had never forgiven Pablo Kim for an old quarrel. The town breathes out, and remembers Pablo Kim kindly.

> story
The day so far: Noah Kim let me into their home. I found the copper kettle, and it bore the mark of what had been done. Nothing happened all morning on the street. I worked out it was Leila Kowalski, and said so.

> book
The Book of a Life
A neighbour's days in a village of 12 on Marmalade Row, after Hamlet.

Chapter 1 — The story begins

Day 1 of spring, year 1
Nothing happened all day at home. Nothing happened all night at home.

Chapter 2 — A death · Questions

Day 2 of spring, year 1
Word came that Pablo Kim had died. I saw Pablo Kim carried home. Nothing happened all afternoon on the street. Nothing happened all night at home.

Chapter 3 — The conscience caught · The truth named

Day 3 of spring, year 1, so far
Noah Kim let me into their home. I found the copper kettle, and it bore the mark of what had been done. Nothing happened all morning on the street. I worked out it was Leila Kowalski, and said so.

> wait 30

You wait.
Ana Kim comes back into view, here.
Ana Kim takes Leila Kowalski away to the police station. You stop waiting.
  • Leila Kowalski goes out of sight.
  • Ana Kim goes out of sight.

> wait 30

You wait.

> wait 30

You wait.

> story
The day so far: Noah Kim let me into their home. I found the copper kettle, and it bore the mark of what had been done. Nothing happened all morning on the street. I worked out it was Leila Kowalski, and said so. I saw Leila Kowalski taken away.

> quit
```
