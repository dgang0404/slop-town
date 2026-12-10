# Seed 42, Honeysuckle Row: the watching way

**Written after playing — summary and spoilers, not game output.**

The watching way. On the first day the player greets the porter, waters the mint planter and asks at the table, then waits on the street. In the evening they stand by the mint planter, near the bakery. At 20:42 Lina Rossi falls at the far end of the street, with Caspian Osei beside her, and the wait stops: “Lina Rossi is now lying still. Caspian Osei moves farther away.” That's a moment of the player's story: “I saw Lina Rossi fall.” Up close: no breath, and “a bruise on the brow, with a small cut where a corner struck”. (Waiting by the table instead, within three squares of Lina and Caspian, the player saw nothing happen by 23:00: a culprit who is watched waits.) In the morning the player asks nobody anything, so Caspian has nobody to fear. They knock at the Osei door, Caspian lets them in, and beside them is a marble bookend, “a heavy block of marble, with sharp corners”, freshly chipped. **Solved by what the player saw, and the weapon fitting the wound.** The book is told after As You Like It: a neighbour's days, with no questions in them.

This is one of [two ways through the same town](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-watching.txt](scripts/town-42-watching.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 42 < docs/printouts/scripts/town-42-watching.txt
```

```
A look at your town (seed 42)
  Present day. A working village, busy on weekdays and slow on Sundays.
  A village of 10 people on Honeysuckle Row, with the bakery, a bookshop and a greengrocer's.
  Honeysuckle Row grew up around a chapel that became a library, then a chapel again.
  The bakery has stood here for seventy years; the bookshop opened twenty-four years ago and the greengrocer's twelve.
  Kenji Moreau: walking out with Julia Achterberg, a man, lives at 5 Honeysuckle Row.
  Luis Moreau: the greengrocer at the greengrocer's, lives at 2 Honeysuckle Row.
  Julia Achterberg: the bookseller at the bookshop, walking out with Kenji Moreau, a man, lives at 8 Honeysuckle Row.
  You are Oskar Novak, a drifter. You are a trans man.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed door of the greengrocer's.
  • To the east: a closed painted door.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: an open painted food basket, an open laying coop, the porter, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food basket: a carrot.
  • Familiar faces: the clerk, the guest, and the porter.

.  .             # ? ?
y  @             + ? ?
.  T             # ? ?
aa a             ? ? ?
+  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  c*            ? ? ?
?  ************c ? ? ?
?  .             ? ? ?
Map: @ you · a someone · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> what can I do here?
Available actions
  go north // walk one square north
  go south // walk one square south
  go west // walk one square west
  go home // walk back to where you live
  go into the bakery // walk there, opening doors on the way
  go into the greengrocer's // walk there, opening doors on the way
  walk to the clerk // walk over there
  examine the clerk // take a closer look
  examine the painted door // take a closer look
  open the painted door // open it
  knock on the painted door // knock and see who answers
  walk to the hamburger egg // walk over there
  examine the hamburger egg // take a closer look
  walk to the meatball egg // walk over there
  examine the meatball egg // take a closer look
  walk to the ham egg // walk over there
  examine the ham egg // take a closer look
  walk to the lamb chop egg // walk over there
  examine the lamb chop egg // take a closer look
  walk to the painted food basket // walk over there
  examine the painted food basket // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
  walk to the laying coop // walk over there
  examine the laying coop // take a closer look
  walk to the door of the greengrocer's // walk over there
  examine the door of the greengrocer's // take a closer look
  examine the mint planter // take a closer look
  water the mint planter // water the plant
  walk to the porter // walk over there
  examine the porter // take a closer look
  walk to the carrot // walk over there
  examine the carrot // take a closer look
  examine the street phone // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> look
You are on the street.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed door of the greengrocer's.
  • To the east: a closed painted door.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: an open painted food basket, an open laying coop, the porter, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food basket: a carrot.
  • Familiar faces: the clerk, the guest, and the porter.

.  .             # ? ?
y  @             + ? ?
.  T             # ? ?
aa a             ? ? ?
+  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  c*            ? ? ?
?  ************c ? ? ?
?  .             ? ? ?

> walk to the porter

You reach the porter. The porter looks up and sees it's you. The painted door is now open.
  • Inside the bakery: a closed cupboard.
  • Beside you: the porter.
  • You notice Luis Moreau to the south, a familiar face (the greengrocer at the greengrocer's).

> hi porter

You say, “Hi.” The porter replies, “Oh. It's you. Good.”

> what's up, porter?

You ask, “What's up?” The porter replies, “Nothing. I've kept my head down.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask how she's holding up. The porter gives a tight nod. “Holding together. Just about.”
What do you say?
  1. Is there anything I can help you with?
  2. Have you had a chance to talk with anyone lately?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask if there's anything you can help with. The porter waves you off. “No. Not today.”
What do you say?
  1. Have you had a chance to talk with anyone lately?
  2. What have you heard from other people?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go into the bakery

You walk toward the bakery. The porter goes back to work.
  • Inside the bakery: a bakery phone and a prep bench.
  • Beside you: the baker.
You reach the bakery doorway.
You enter the bakery.

> go out to the street

You head outside. You reach the bakery doorway.
  • Outside on the street: the clerk (at the table) and the guest (at the table).

> water the mint planter

You water the mint planter using its spout.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.
  • To the southeast: the closed Moreau door at number 2.

> talk to the table
What do you say?
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?
  5. Draw in the guest: “Have you had a chance to talk with anyone lately?”
  6. Draw in the guest: “What have you seen around here?”
  7. Draw in the guest: “What have you heard from other people?”
  8. Draw in the guest: “What sounds have you heard lately?”
Enter a number, or type cancel or another command to move on.

> 2

You ask the table, “What have you seen around here?” The clerk replies, “I heard the baker check in on the porter. She said she was having a hard time.”

> cancel
Cancelled.

> time
Day 1 of spring, year 1, 7:18 (early morning).

> wait until afternoon

You wait.
You notice Lina Rossi to the south, a familiar face.
You stop waiting. Lina Rossi passes close by.

> wait until evening

You wait.
Lina Rossi goes out of sight.
You notice Kenji Moreau to the south, a familiar face (walking out with Julia Achterberg, a man).
Kenji Moreau goes out of sight.
You notice Julia Achterberg to the south, a familiar face (the bookseller at the bookshop).
Lina Rossi comes back into view, to the north.
  • Julia Achterberg goes out of sight.
You stop waiting. Lina Rossi passes close by.

> time
Day 1 of spring, year 1, 8:45 (morning).

> wait until evening

You wait.
Lina Rossi goes out of sight.
Kenji Moreau comes back into view, to the south.
Kenji Moreau goes out of sight.
  • To the north: the baker and the porter.
  • The baker is smiling.
You notice Caspian Osei to the south, a familiar face.
You stop waiting. Caspian Osei passes close by. The mint planter is now putting out new leaves.

> wait until evening

You wait.
Caspian Osei goes out of sight.
  • To the north: the baker and the porter.
Caspian Osei comes back into view, to the north.
You stop waiting. Caspian Osei passes close by.

> wait until evening

You wait.
Caspian Osei goes out of sight.
You notice Imani Kowalski to the south, a familiar face.
You stop waiting. Imani Kowalski passes close by.

> wait until evening

You wait.
Imani Kowalski goes out of sight.
Imani Kowalski comes back into view, to the north.
You stop waiting. Imani Kowalski passes close by.

> wait until evening

You wait.
Imani Kowalski goes out of sight.
  • To the north: the baker and the porter.
You stop waiting. Luis Moreau passes close by.

> wait until evening

You wait.
Luis Moreau goes out of sight.
It is evening now.
  • Julia Achterberg comes back into view, to the south.

> time
Day 1 of spring, year 1, 17:00 (evening).

> walk to the mint planter

You walk toward the mint planter.
  • In the bakery doorway: the baker and the porter.
  • Julia Achterberg moves farther away.
You reach the mint planter.
  • Beside you: the baker and the porter.

> wait until night

You wait.
Julia Achterberg goes out of sight.
The baker sits down. The porter sits down.
  • Inside the bakery: the baker and the porter.
Lina Rossi comes back into view, to the south.
Caspian Osei comes back into view, to the south.
You stop waiting. Lina Rossi is now lying still. Caspian Osei moves farther away.

> time
Day 1 of spring, year 1, 20:42 (late evening).

> story
The day so far: The day passed quietly on the street. I saw Lina Rossi fall.

> walk to lina rossi

You walk toward Lina Rossi. Caspian Osei draws closer.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Osei door.
  • To the southeast: the closed Rossi door.
  • To the southwest: the closed Moreau door at number 5.
  • To the southeast: the closed Achterberg door.
  • To the southwest: the closed Kowalski door.
  • To the southwest: the closed door of number 9.
  • To the southeast: the closed door of number 10.
You reach Lina Rossi.
  • To the southwest: the closed door of number 11.
  • To the southeast: the closed door of number 12.

> examine lina rossi

You find Lina Rossi lying still. She isn't breathing. There's a bruise on the brow, with a small cut where a corner struck.

> go home

You head home.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • Inside the bakery: the baker (sitting) and the porter (sitting).
You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
  • To the southeast: the lamp.
You lie down and go to sleep.
Looking back on the day: The day passed quietly on the street. I saw Lina Rossi fall. I found Lina Rossi lying still, and she wasn't breathing.
You wake up.

> time
Day 2 of spring, year 1, 5:03 (early morning).

> wait until morning

You wait.
Word spreads along the street like a chill: Lina Rossi has been found in the street at the far end of Honeysuckle Row, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • To the southwest: the guest (at the table).
  • In the bakery doorway: the baker and the porter.
  • To the south: Lina Rossi (lying still).

> walk to lina rossi

You walk toward Lina Rossi.
You reach Lina Rossi.

> north

One step north.

> north

One step north.

> walk to the osei door

You reach the Osei door.

> knock on the osei door

You knock on the Osei door. Caspian Osei opens the door and lets you in. You are in Caspian Osei's home, at 4 Honeysuckle Row.
  • To the east: Caspian Osei.
  • To the southeast: a closed cupboard and a picture.
  • To the south: a sofa.
  • Beside you: a marble bookend.

> walk to caspian osei

You reach Caspian Osei. Caspian Osei looks up and sees it's you.

> examine the marble bookend

You find the marble bookend on the floor to the west, a chip off one corner, freshly broken. It's a heavy block of marble, with sharp corners.

> accuse caspian osei on the street with the marble bookend

You tell Caspian Osei, “It was you, on the street, with the marble bookend.” It all fits at last. Caspian Osei did it, in the street at the far end of Honeysuckle Row, with the marble bookend, because they had a secret that Lina Rossi had found out. The town breathes out, and remembers Lina Rossi kindly.

> story
The day so far: Caspian Osei let me into their home. I found the marble bookend, and it bore the mark of what had been done. I named Caspian Osei as the one who did it, and it all came out.

> book
The Book of a Life
A neighbour's days in a village of 10 on Honeysuckle Row, after As You Like It.

Chapter 1 — A familiar town
“All the world's a stage, and all the men and women merely players.” — As You Like It, Act 2, Scene 7

Day 1 of spring, year 1
The day passed quietly on the street. I saw Lina Rossi fall. I found Lina Rossi lying still, and she wasn't breathing. The night passed quietly at home.

Day 2 of spring, year 1, so far
Caspian Osei let me into their home. I found the marble bookend, and it bore the mark of what had been done. I named Caspian Osei as the one who did it, and it all came out.
```
