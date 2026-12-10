# Seed 11, Teacup Lane: an ordinary day

**Written after playing — summary and spoilers, not game output.**

The base game with no mod, on a town that isn't the seed-42 village. The workplace is a confectionery, and the street also has a bookshop and a sweet shop. Nobody dies and nobody asks for anything. It was played at version 240 to read the everyday wording on its own, replayed at version 253 for the street cast's nights, replayed at version 244, when eating came in, to eat the apple for breakfast, and at version 245, when the laying coop came in, to take a bacon egg for lunch.

The player, Ravi Nakamura, asks the salesperson how they're holding up, takes the apple from the food basket and eats it, walks over to the laying coop and examines it (“two pot pie eggs, a bacon egg, a sausage egg, …, a hen, a pig and a sheep dozing in the straw behind it”) and takes a bacon egg, looks into the confectionery and waters the dry mint planter. At the table they offer the clerk a hand (“Not right now, thanks.”) and ask the guest how they're holding up. The guest doesn't answer straight away. After waiting until noon they crack open the bacon egg for lunch and go into the sweet shop to talk with Oluwaseun Chowdhury and into the bookshop to ask Aisha Delacroix, “What have you seen around here?” They wait out the afternoon on the street and are home by early evening. They sleep and wake in the small hours. Out on the street at ten past two, the table is empty: from version 253 the clerk and the guest, like the chef and the salesperson, have flats on the street and are home in bed. The player goes back to bed, wakes at a quarter past ten and, around noon, finds the clerk and the guest back at the table.

Reading this day turned up three fixes:
- **Version 238:** a long wait or walk no longer repeats, on its next step, a line it has just told. Before, the workers pottering in the doorway were placed “To the south” twice in a row, and Aisha Delacroix “drew closer” twice.
- **Version 239:** the chef and the salesperson overheard the player ask the guest “How are you holding up?” and each said “Two trays.” to the player. That is the shift's answer to a coworker's check-in. The words were printed nowhere and stopped the noon wait after one minute with a bare “You stop waiting.”, so the shops were still shut when the player tried them. Now only a coworker's check-in gets that answer.
- **Version 240:** typing “walk to the mint planter” with the planter out of view says “You can't see that from here.” instead of “You can't reach that target.”

Still open, noted for the owner in the [depth plan](../plans/depth.md) and taken up in the [food and sleep plan](../plans/food-and-sleep.md):
- The day's talk isn't a moment of the story, so the book tells a sociable day as three quiet stretches.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy and in the tidy layout. The player's commands are in [scripts/town-11-ordinary-day.txt](scripts/town-11-ordinary-day.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -seed 11 < docs/printouts/scripts/town-11-ordinary-day.txt
```

```
A look at your town (seed 11)
  Present day. An ordinary village, where everyone knows the baker's hours.
  A village of 7 people on Teacup Lane, with the confectionery, a bookshop and a sweet shop.
  Teacup Lane runs beside a canal nobody uses any more, and the old towpath is everyone's shortcut.
  The confectionery has stood here for a hundred and twenty years; the bookshop opened sixty-nine years ago and the sweet shop forty-seven.
  Aisha Delacroix: the bookseller at the bookshop, lives at 2 Teacup Lane.
  Oluwaseun Chowdhury: the confectioner at the sweet shop, lives at 4 Teacup Lane.
  Ama Lindqvist: lives at 1 Teacup Lane.
  You are Ravi Nakamura, a traveler. You are a trans man.
  You've lived here a while, and know most faces. You find yourself thinking how good it would be to have this street's trust.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed wooden door.
  • In the laying coop: two pot pie eggs, a bacon egg, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, and a lamb stew egg.
  • To the south: an open wooden food basket, an open laying coop, the salesperson, and a street phone.
  • To the west: a dry mint planter.
  • In the wooden food basket: an apple.
  • To the southwest: the closed Lindqvist door.
  • Familiar faces: the clerk, the guest, and the salesperson.

aa .          ? ? ?
.  .          # ? ?
y  @          + ? ?
.  aT         # ? ?
+  .          ? ? ?
?  c*         ? ? ?
?  *********c ? ? ?
?  .          ? ? ?
?  .          ? ? ?
Map: @ you · a someone · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> what can I do here?
Available actions
  go north // walk one square north
  go south // walk one square south
  go west // walk one square west
  go home // walk back to where you live
  go into the confectionery // walk there, opening doors on the way
  walk to the clerk // walk over there
  examine the clerk // take a closer look
  examine the wooden door // take a closer look
  open the wooden door // open it
  knock on the wooden door // knock and see who answers
  walk to the pot pie egg // walk over there
  examine the pot pie egg // take a closer look
  walk to the bacon egg // walk over there
  examine the bacon egg // take a closer look
  walk to the sausage egg // walk over there
  examine the sausage egg // take a closer look
  walk to the ham egg // walk over there
  examine the ham egg // take a closer look
  walk to the pork chop egg // walk over there
  examine the pork chop egg // take a closer look
  walk to the lamb chop egg // walk over there
  examine the lamb chop egg // take a closer look
  walk to the lamb stew egg // walk over there
  examine the lamb stew egg // take a closer look
  walk to the wooden food basket // walk over there
  examine the wooden food basket // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
  walk to the laying coop // walk over there
  examine the laying coop // take a closer look
  examine the mint planter // take a closer look
  water the mint planter // water the plant
  examine the salesperson // take a closer look
  greet the salesperson // say hello
  talk to the salesperson // choose something to say
  ask the salesperson for their number // ask for their phone number
  give my number to the salesperson // let them phone you
  walk to the apple // walk over there
  examine the apple // take a closer look
  examine the street phone // take a closer look
  walk to the Lindqvist door // walk over there
  examine the Lindqvist door // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> hi salesperson

You say, “Hi.” The salesperson replies, “Good to see you again.”

> talk to the salesperson
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. Where can I write to you?
  12. Could I lend a hand with the work?
  13. Isn't it odd, a pig laying a ham egg?
Enter a number, or type cancel or another command to move on.

> 2

You ask how they're holding up. The salesperson nods. “Doing all right, thank you.”
What do you say?
  1. I won't keep you. Take care.
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?
Type “talk to the salesperson” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> walk to the food basket

You walk toward the wooden food basket. The salesperson goes back to work. The wooden door is now open.
  • Inside the confectionery: a closed chest.
  • To the north: the chef and the salesperson.
  • To the southeast: the closed Delacroix door.
You reach the wooden food basket.
  • To the southwest: the closed door of number 3.
  • To the southeast: the closed Chowdhury door.

> take the apple

You take the apple.

> eat the apple

You eat the apple.

> walk to the laying coop

You reach the laying coop.
  • To the southeast: the closed door of the bookshop.
  • To the southwest: the closed door of the sweet shop.

> examine the laying coop

You find the laying coop open with two pot pie eggs, a bacon egg, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs and a lamb stew egg inside, a hen, a pig and a sheep dozing in the straw behind it.

> take the bacon egg

You take the bacon egg.

> go into the confectionery

You walk toward the confectionery.
You reach the confectionery doorway.
You enter the confectionery.

> look
You are in the confectionery.
  • To the east: the confectionery phone.
  • To the west: the open wooden door.
  • You carry the bacon egg.
  • Outside on the street: the dry mint planter, the chef, and the salesperson.
  • To the north: the closed chest.
  • Beside you: the prep bench.
  • Familiar faces: the chef and the salesperson.

? ?  ? .  .
. ?  # C  .
y aa / @* T
. ?  # .  .
? ?  ? #  #
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?

> go out to the street

You head outside. You reach the confectionery doorway.
  • Outside on the street: the clerk (at the table) and the guest (at the table).

> water the mint planter

You water the mint planter using its spout.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.

> hi clerk

You say, “Hi.” The clerk nods. “Good to see you again.”

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. Isn't it odd, a pig laying a ham egg?
Enter a number, or type cancel or another command to move on.

> 6

You ask if there's anything you can help with. The clerk smiles. “Not right now, thanks.”
What do you say?
  1. How are you holding up?
  2. I won't keep you. Take care.
  3. What's been on your mind lately?
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> tasks
Nobody has asked you for anything.

> hi guest

You say, “Hi.” The guest replies, “Good to see you again.”

> talk to the guest
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. Isn't it odd, a pig laying a ham egg?
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” The guest doesn't answer straight away.
What do you say?
  1. I won't keep you. Take care.
  2. Is there anything I can help you with?
  3. What's been on your mind lately?
Type “talk to the guest” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> places
Places you've been
  the confectionery
Type travel to NAME to fast travel to a place's entrance from anywhere.

> wait until noon

You wait.
You notice Aisha Delacroix to the south, a familiar face (the bookseller at the bookshop).
Aisha Delacroix goes out of sight.
  • To the south: the chef and the salesperson.
  • The chef's eyes have brightened.
You notice Oluwaseun Chowdhury to the south, a familiar face (the confectioner at the sweet shop).
Oluwaseun Chowdhury goes out of sight.
It is around noon now.

> eat the bacon egg

You crack open the bacon egg and eat the rashers of bacon inside.

> look
You are on the street.
  • To the west: the clerk (at the table) and the guest (at the table).
  • In the laying coop: two pot pie eggs, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, and a lamb stew egg.
  • To the south: the open wooden food basket, the open laying coop, and the street phone.
  • To the southwest: the damp mint planter and the closed Lindqvist door.
  • Familiar faces: the clerk and the guest.

aa @         # ? ?
.  .         # ? ?
y  .         ? ? ?
.  T         # ? ?
+  .         ? ? ?
?  c         ? ? ?
?  ********c ? ? ?
?  .         ? ? ?
?  .         ? ? ?

> go into the sweet shop

You walk toward the sweet shop.
  • To the south: the chef and the salesperson.
  • To the southwest: the closed door of number 7.
  • To the southeast: the closed door of number 8.
You go into the sweet shop.
  • To the east: a table.
  • Beside you: Oluwaseun Chowdhury.

> look
You are in the sweet shop.
  • To the east: the table.
  • Beside you: Oluwaseun Chowdhury.
  • Familiar face: Oluwaseun Chowdhury (the confectioner at the sweet shop).

? #  # ? ?
# @a * . #
# .  . . #
? #  # # ?

> hi oluwaseun chowdhury

You say, “Hi.” Oluwaseun Chowdhury nods. “Good to see you again.”

> talk to oluwaseun chowdhury
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. Isn't it odd, a pig laying a ham egg?
Enter a number, or type cancel or another command to move on.

> 2

You ask how he's holding up. Oluwaseun Chowdhury nods. “Doing all right, thank you.”
What do you say?
  1. I won't keep you. Take care.
  2. Is there anything I can help you with?
  3. What's been on your mind lately?
Type “talk to Oluwaseun Chowdhury” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You say, “I won't keep you. Take care.” Oluwaseun Chowdhury replies, “You too.”
What do you say?
  1. What have you seen around here?
  2. Is there anything I can help you with?
  3. What's been on your mind lately?
Type “talk to Oluwaseun Chowdhury” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the north: the chef and the salesperson.

> go into the bookshop

You go into the bookshop.
  • To the east: a table.
  • Beside you: Aisha Delacroix.

> look
You are in the bookshop.
  • To the east: the table.
  • Beside you: Aisha Delacroix.
  • Familiar face: Aisha Delacroix (the bookseller at the bookshop).

? #  # ? ?
# @a * . #
# .  . . #
? #  # # ?

> hi aisha delacroix

You say, “Hi.” Aisha Delacroix grins. “Well, look who it is! Good to see you again.”

> talk to aisha delacroix
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. Isn't it odd, a pig laying a ham egg?
Enter a number, or type cancel or another command to move on.

> 3

You ask, “What have you seen around here?” Aisha Delacroix shrugs. “Nothing comes to mind.”
What do you say?
  1. How are you holding up?
  2. I won't keep you. Take care.
  3. Is there anything I can help you with?
Type “talk to Aisha Delacroix” for everything you could say.
Enter a number, or type cancel or another command to move on.

> talk to aisha delacroix
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. Isn't it odd, a pig laying a ham egg?
Enter a number, or type cancel or another command to move on.

> 12

You ask, “Isn't it odd, a pig laying a ham egg?” Aisha Delacroix replies, “I don't mind a bit. Saves on the cooking.”
What do you say?
  1. How are you holding up?
  2. I won't keep you. Take care.
  3. Is there anything I can help you with?
Type “talk to Aisha Delacroix” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the north: the chef and the salesperson.

> wait until afternoon

You wait.
It is afternoon now.

> walk to the mint planter
You can't see that from here.

> examine the mint planter
You can't see that here.

> story
The day so far: Nothing happened all morning on the street.

> wait until evening

You wait.
  • To the north: the chef and the salesperson.
You notice Ama Lindqvist to the north, a familiar face.
Ama Lindqvist goes out of sight.
Ama Lindqvist comes back into view, to the north.
Ama Lindqvist goes out of sight.
It is evening now. Aisha Delacroix passes close by.

> look
You are on the street.
You'd like some time to yourself.
  • To the northwest: the clerk (at the table), the guest (at the table), and the closed door of number 3.
  • To the southwest: the closed door of number 7.
  • In the laying coop: two pot pie eggs, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, and a lamb stew egg.
  • To the north: the open wooden food basket and the street phone.
  • Beside you: the open laying coop and Aisha Delacroix.
  • To the east: the closed door of the bookshop.
  • To the west: the closed door of the sweet shop.
  • To the southeast: the closed door of number 8.
  • To the northeast: the closed Chowdhury door.
  • Familiar faces: the clerk, the guest, and Aisha Delacroix (the bookseller at the bookshop).

aa .           ? ? ?
.  .           ? ? ?
?  .           ? ? ?
?  T           ? ? ?
?  .           ? ? ?
+  c           + ? ?
+  @********ca + ? ?
+  .           + ? ?
?  .           ? ? ?

> wait until late evening

You wait.
  • To the north: the chef and the salesperson.
Aisha Delacroix goes out of sight.
You stop waiting. Oluwaseun Chowdhury passes close by.

> go home

You head home.
  • To the northwest: the mint planter with new leaves.
  • Inside the confectionery: the chef (sitting) and the salesperson (sitting).
You head home to your house. You are in your living room.
  • To the south: the photograph and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
  • To the southeast: the lamp.
You lie down and go to sleep.
Looking back on the day: Nothing happened all morning on the street. Nothing happened all afternoon on the street.
You wake up.

> time
Day 2 of spring, year 1, 2:10 (night).

> go out

You go out onto the street.

> look
You are on the street.
You'd like some company.
  • Inside the confectionery: the confectionery phone and the prep bench.
  • To the east: the open wooden door.
  • In the laying coop: two pot pie eggs, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, and a lamb stew egg.
  • To the south: the open wooden food basket, the open laying coop, and the street phone.
  • To the west: the mint planter with new leaves.
  • To the southwest: the closed Lindqvist door.

. .         ? ? ?
. .         # ? .
Y @         / * T
. T         # ? .
+ .         ? ? ?
? c         ? ? ?
? ********c ? ? ?
? .         ? ? ?
? .         ? ? ?

> go home

You head home to your house. You are in your living room.

> sleep

You head to bed.
You are in your bedroom.
You lie down and go to sleep.
You wake up.

> time
Day 2 of spring, year 1, 10:17 (morning).

> go out

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • In the laying coop: a drumstick egg.
  • Inside the confectionery: the chef and the salesperson.

> wait until noon

You wait.
It is around noon now.

> look
You are on the street.
You're hungry.
  • Inside the confectionery: the confectionery phone, the chef, the salesperson, and the prep bench.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: the open wooden door.
  • In the laying coop: two pot pie eggs, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, a lamb stew egg, and a drumstick egg.
  • To the south: the open wooden food basket, the open laying coop, and the street phone.
  • To the west: the mint planter with new leaves.
  • To the southwest: the closed Lindqvist door.
  • Familiar faces: the clerk, the guest, the chef, and the salesperson.

aa .          ? ?   ?
.  .          # ?   .
Y  @          / aa* T
.  T          # ?   .
+  .          ? ?   ?
?  c          ? ?   ?
?  *********c ? ?   ?
?  .          ? ?   ?
?  .          ? ?   ?

> walk to the clerk

You walk toward the clerk.
  • In the confectionery doorway: the chef and the salesperson.
You reach the clerk. The clerk looks up and sees it's you.
  • To the south: the chef and the salesperson.

> talk to the table
What do you say?
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?
Enter a number, or type cancel or another command to move on.

> 1

You ask the table, “Have you had a chance to talk with anyone lately?” The clerk replies, “The guest asked me whether we should come back after closing.”

> story
The day so far: Nothing happened all morning at home.

> book
The Book of a Life
A neighbour's days in a village of 7 on Teacup Lane, after Twelfth Night.

Chapter 1 — A familiar town
“If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1

Day 1 of spring, year 1
Nothing happened all morning on the street. Nothing happened all afternoon on the street. Nothing happened all night at home.

Day 2 of spring, year 1, so far
Nothing happened all morning at home.
```
