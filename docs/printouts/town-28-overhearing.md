# Seed 28, Marmalade Row: waiting for a confidence

**Written after playing — summary and spoilers, not game output.**

The player tries waiting for a confidence. It was played again at the old-save clean-up (11 December 2026), at version 269. The street now has a police station, and Ana Kim, the wife of the man who dies, is its constable.

After Pablo Kim is found, the bookseller Leila Kowalski gives an alibi naming Ana: “I was at home all evening. Ask Ana Kim. She saw me there.” The player waits outside the home of Leila's sweetheart, Leopold Fischer, which on the longer street is up past the food stand, out of sight of the bookshop's door. Leopold comes by twice and Oskar Dubois once, but no confession comes. The player goes home. The next morning the copper kettle lies by the body; Pablo has “a round bruise at the shoulder, and another at the jaw”, and the round-bellied kettle has a fresh dent. Maya Kim comes into view and goes again while the player waits. Once the bookshop opens, the player goes in and names Leila, already at work there. **Solved by the weapon matching the wound.** Word goes to the station, and within the hour Ana Kim takes Leila Kowalski away to the police station. The book is told after Hamlet.

Background: a culprit's way of handling fear is drawn from the seed, and trusting a sweetheart doesn't guarantee a confession. Leila doesn't confide; fearing the player after being asked about last night, they leave the kettle at the far end of the street that night, where the player finds it. This playthrough doesn't demonstrate a successful overhearing; it shows the wait coming to nothing.

From food and sleep step 8 (11 December 2026), seeing an arrest is a moment of the story, and the day's story ends “I worked out it was Leila Kowalski, and said so. I saw Leila Kowalski taken away.” The player also feels how they slept: badly the first night, and barely at all the second, after going to bed hungry on the day the body was found. They wake irritable.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-28-overhearing.txt](scripts/town-28-overhearing.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 28 < docs/printouts/scripts/town-28-overhearing.txt
```

```
A look at your town (seed 28)
  Present day. An ordinary village, where everyone knows the baker's hours.
  A village of 12 people on Marmalade Row, with the confectionery, a florist's, a bookshop and a police station.
  Marmalade Row follows an old drovers' road, and still bends where the cattle once did.
  The confectionery has stood here for a hundred and twenty years; the florist's opened seven years ago, the bookshop sixty-five and the police station a hundred and seven.
  Oskar Dubois: lives at 6 Marmalade Row.
  Leila Kowalski: the bookseller at the bookshop, walking out with Leopold Fischer, a man, lives at 5 Marmalade Row.
  Ana Kim: the police constable at the police station, married to Pablo Kim, a nonbinary person, lives at 2 Marmalade Row.
  You are Caspian Wong, a visitor. You are a trans man.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the south: an open wooden food stand, an open laying coop, the salesperson, and a street phone.
  • To the west: a dry mint planter.
  • In the wooden food stand: a carrot.
  • To the southwest: the closed Fischer door.
  • Familiar faces: the clerk, the guest, and the salesperson.

aa .               ? ? ?
.  .               # ? ?
y  @               + ? ?
.  aT              # ? ?
+  .               ? ? ?
?  .               ? ? ?
?  c*              ? ? ?
?  **************c ? ? ?
?  .               ? ? ?
?  .               ? ? ?
Map: @ you · a someone · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> look
You are on the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the south: an open wooden food stand, an open laying coop, the salesperson, and a street phone.
  • To the west: a dry mint planter.
  • In the wooden food stand: a carrot.
  • To the southwest: the closed Fischer door.
  • Familiar faces: the clerk, the guest, and the salesperson.

aa .               ? ? ?
.  .               # ? ?
y  @               + ? ?
.  aT              # ? ?
+  .               ? ? ?
?  .               ? ? ?
?  c*              ? ? ?
?  **************c ? ? ?
?  .               ? ? ?
?  .               ? ? ?

> wait until evening

You wait.
  • Inside the confectionery: a confectionery phone and a prep bench.
  • You notice the chef inside the confectionery, a familiar face.
You notice Leila Kowalski to the south, a familiar face (the bookseller at the bookshop).
Leila Kowalski moves slowly through a set of practised forms, striking at the air, turning, and striking again.
You notice Ana Kim to the south, a familiar face (the police constable at the police station).
Ana Kim goes out of sight.
The chef has a small smile at the corners of their mouth.
You notice Noah Kim to the south, a familiar face (Pablo Kim's child). Noah Kim's eyes have brightened.
You stop waiting. Noah Kim passes close by. The painted door is now open.
  • Inside the confectionery: the salesperson.
  • Leila Kowalski moves farther away.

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
You wake up. You slept badly.

> time
Day 1 of spring, year 1, 16:10 (afternoon).

> wait until morning

You wait.
Word spreads along the street like a chill: Pablo Kim has been found in the street at the far end of Marmalade Row, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • In the confectionery doorway: the chef and the salesperson.
  • To the south: Pablo Kim (lying still) and Leila Kowalski.
  • Familiar face: Pablo Kim (the florist at the florist's).

> look
You are on the street.
You're hungry.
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

aa .                ?   ? ?
.  .                #   ? .
y  @                /aa * T
.  T                #   ? .
+  .                ?   ? ?
?  .                ?   ? ?
?  c*               ?   ? ?
?  **************ca ?   ? ?
?  .                ?   ? ?
?  a                ?   ? ?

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
  • To the east: a counter.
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

You ask, “What did you see last night?” Leila Kowalski replies, “I was at home all evening. Ask Ana Kim. She saw me there.” As Leila Kowalski says it, their eyes flick away from yours.
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. What's been on your mind lately?
Type “talk to Leila Kowalski” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the north: the chef and the salesperson.
  • To the south: Pablo Kim (lying still).

> look
You are on the street.
You're hungry.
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

aa .                ? ? ?
?  .                ? ? ?
?  aa               ? ? ?
?  T                ? ? ?
?  .                ? ? ?
?  .                ? ? ?
+  c*               + ? ?
+  @**************c + ? ?
+  .                # ? ?
?  a                ? ? ?

> walk to the street phone

You walk toward the street phone.
You reach the street phone.

> walk to the fischer door
You are already within reach of the Fischer door.

> look
You are on the street.
You're hungry.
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

aa .               ? ? ?
.  .               # ? ?
y  aa              ? ? ?
.  T               # ? ?
+  @               + ? ?
+  .               + ? ?
?  c*              ? ? ?
?  **************c ? ? ?
?  .               ? ? ?
?  a               ? ? ?

> wait until evening

You wait.
  • To the north: the chef and the salesperson.
You stop waiting. Leopold Fischer passes close by.
  • Familiar face: Leopold Fischer (walking out with Leila Kowalski, a nonbinary person).

> wait until evening

You wait.
Leopold Fischer goes out of sight.
  • To the north: the chef and the salesperson.
Leopold Fischer comes back into view, to the south.
You stop waiting. Leopold Fischer passes close by.

> wait until evening

You wait.
Leopold Fischer goes out of sight.
You notice Oskar Dubois to the south, a familiar face.
You stop waiting. Oskar Dubois passes close by.

> wait 10

You wait.
  • To the north: the chef and the salesperson.
Oskar Dubois goes out of sight.

> look
You are on the street.
You're hungry.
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

aa .               ? ? ?
.  .               # ? ?
y  aa              ? ? ?
.  T               # ? ?
+  @               + ? ?
+  .               + ? ?
?  c*              ? ? ?
?  **************c ? ? ?
?  .               ? ? ?
?  a               ? ? ?

> story
The day so far: Word came that Pablo Kim had died. Leila Kowalski couldn't look me in the eye. Nothing happened all afternoon on the street.

> go home

You head home.
  • Inside the confectionery: Oskar Dubois.
You head home to your house. You are in your living room.

> sleep

You head to bed.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: Word came that Pablo Kim had died. Leila Kowalski couldn't look me in the eye. Nothing happened all afternoon on the street.
You wake up, having barely slept.

> time
Day 2 of spring, year 1, 23:19 (night).

> wait until morning

You wait.
It is morning now.

> time
Day 3 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • In the confectionery doorway: the chef and the salesperson.
  • To the south: Pablo Kim (lying still) and a copper kettle.

> walk to pablo kim

You walk toward Pablo Kim.
You reach Pablo Kim.
  • To the southwest: the closed door of number 11.
  • To the southeast: the closed door of number 12.

> look
You are on the street.
You're hungry. You're irritable.
  • To the southwest: the closed door of number 11.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the north: the open wooden food stand, the open laying coop, and the street phone.
  • To the west: the closed door of number 9.
  • To the northwest: the closed door of the bookshop.
  • To the northeast: the closed door of the police station.
  • To the southeast: the closed door of number 12.
  • In the wooden food stand: the carrot.
  • To the south: Pablo Kim (lying still) and the copper kettle.
  • Familiar face: Pablo Kim (the florist at the florist's).

? .               ? ? ?
? .               ? ? ?
? .               ? ? ?
? T               ? ? ?
? .               ? ? ?
? .               ? ? ?
? c*              ? ? ?
+ **************c + ? ?
+ @               # ? ?
+ a*              + ? ?

> examine pablo kim

You find Pablo Kim lying still. They aren't breathing. There's a round bruise at the shoulder, and another at the jaw.

> examine the copper kettle

You find the copper kettle on the ground to the south, a new dent in its side, still bright. It's round-bellied copper, heavy when full.

> take the copper kettle

You take the copper kettle.

> wait 60

You wait.
You notice Maya Kim to the north, a familiar face (Pablo Kim's child).
Maya Kim goes out of sight.
Maya Kim comes back into view, to the north.
Maya Kim goes out of sight.
  • To the north: the chef and the salesperson.

> wait 60

You wait.

> wait 60

You wait.
  • To the north: the chef and the salesperson.

> go into the bookshop

You walk toward the bookshop.
  • To the northwest: the clerk (at the table) and the guest (at the table).
You go into the bookshop.
  • Beside you: Leila Kowalski.

> look
You are in the bookshop.
You're hungry. You're irritable.
  • To the east: the counter.
  • Beside you: Leila Kowalski and the flat iron.
  • You carry the copper kettle.
  • Familiar face: Leila Kowalski (the bookseller at the bookshop).

? #   # ? ?
# @a* * . #
# .   . . #
? #   # # ?

> accuse leila kowalski on the street with the copper kettle

You tell Leila Kowalski, “It was you, on the street, with the copper kettle.” It all fits at last. Leila Kowalski did it, in the street at the far end of Marmalade Row, with the copper kettle, because they had never forgiven Pablo Kim for an old quarrel. The town breathes out, and remembers Pablo Kim kindly.

> story
The day so far: I found the copper kettle, and it bore the mark of what had been done. Nothing happened all morning on the street. I worked out it was Leila Kowalski, and said so.

> book
The Book of a Life
A neighbour's days in a village of 12 on Marmalade Row, after Hamlet.

Chapter 1 — The story begins

Day 1 of spring, year 1
Nothing happened all night at home.

Chapter 2 — A death · Questions · The conscience caught
“The play's the thing wherein I'll catch the conscience of the king.” — Hamlet, Act 2, Scene 2

Day 2 of spring, year 1
Word came that Pablo Kim had died. Leila Kowalski couldn't look me in the eye. Nothing happened all afternoon on the street. Nothing happened all night at home.

Chapter 3 — The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 3 of spring, year 1, so far
I found the copper kettle, and it bore the mark of what had been done. Nothing happened all morning on the street. I worked out it was Leila Kowalski, and said so.

> wait 30

You stop waiting. Ana Kim passes close by.

> wait 30

Ana Kim takes Leila Kowalski away to the police station. You stop waiting.
  • Leila Kowalski goes out of sight.
  • Ana Kim goes out of sight.

> wait 30

You wait.

> story
The day so far: I found the copper kettle, and it bore the mark of what had been done. Nothing happened all morning on the street. I worked out it was Leila Kowalski, and said so. I saw Leila Kowalski taken away.

> quit
```
