# Seed 42, Moonwell Row: hedge magic and the mystery, stacked

**Written after playing — summary and spoilers, not game output.**

Both mods together. The first day's commands are the same as with [hedge magic alone](town-42-magic.md), and so is everything the town does that day. The mystery adds only its things: a garden trowel in the crate and a flat iron at the greengrocer's.

The player sleeps through the night. In the morning, word spreads that Alma Delacroix has been found lying still at the far end of Moonwell Row. The player examines the body and follows Mira Vasquez into the bakery, where Mira gives an alibi naming Ruth Ashgrove, and their eyes flick away as they say it. Ruth Ashgrove doesn't remember it. The player approaches Mira on the street and says so. Mira confesses: “… All right. It was me. I never meant it to go so far.” As the player goes back toward the bakery, Mira drops the bookend at the far end of the street. Later, Mira opens the Vasquez door a crack and shuts it on the player. The player finds it there in the morning, chipped to fit the wound, and waits until Mira comes by. **Solved by asking and confronting. With a death in it, the book is told after Hamlet rather than the magic's play.**

This is one of [the printouts of mods stacking](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-magic-and-mystery.txt](scripts/town-42-magic-and-mystery.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod hedge-magic -mod murder-mystery -seed 42 < docs/printouts/scripts/town-42-magic-and-mystery.txt
```

```
A look at your town (seed 42)
  Present day, with a little folk magic. A village where a brew for a cough is as ordinary as bread.
  A village of 10 people on Moonwell Row, with the bakery, a charm shop and a greengrocer's.
  Moonwell Row began as a moonlit market for herbs, and the herb sellers never quite left.
  The bakery has stood here for seventy years; the charm shop opened five years ago and the greengrocer's thirty-six.
  Tariq Fischer: walking out with Marisol Silverleaf, lives at 5 Moonwell Row.
  Ruth Ashgrove: the greengrocer at the greengrocer's, lives at 2 Moonwell Row.
  Marisol Silverleaf: the charm-maker at the charm shop, walking out with Tariq Fischer, lives at 8 Moonwell Row.
  You've lived here a while, and know most faces. You find yourself wondering who, in this town, you might come to love.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed door of the greengrocer's.
  • To the east: the closed bakery door.
  • To the south: the open community food stand, the porter, and the street phone.
  • To the west: the dry mint planter.
  • In the community food stand: the apple.
  • Familiar faces: the clerk, the guest, and the porter.

.  .  # ? ?
y  @  + ? ?
.  T  # ? ?
aa a  ? ? ?
+  .  ? ? ?
?  .  ? ? ?
?  .  ? ? ?
?  c* ? ? ?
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
  examine the bakery door // take a closer look
  open the bakery door // open it
  knock on the bakery door // knock and see who answers
  walk to the community food stand // walk over there
  examine the community food stand // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
  walk to the door of the greengrocer's // walk over there
  examine the door of the greengrocer's // take a closer look
  examine the mint planter // take a closer look
  water the mint planter // water the plant
  walk to the porter // walk over there
  examine the porter // take a closer look
  walk to the apple // walk over there
  examine the apple // take a closer look
  examine the street phone // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening

> walk to the porter

You reach the porter.
  • Inside the bakery: the closed crate.
  • The bakery door is now open.
  • Beside you: the porter.
  • You notice Ruth Ashgrove to the south, a familiar face (the greengrocer at the greengrocer's).

> hi porter

You say, “Hello.” The porter replies, “Good to see you again.”
  • You notice the baker in the bakery doorway, a familiar face.
  • To the north: the porter.
  • Ruth Ashgrove goes out of sight.

> what's up, porter?

You say, “What have you seen around here?” The porter replies, “Nothing comes to mind.”
  • To the north: the baker.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. Where can I write to you?
  10. What number can I reach you on?
  11. You can write to me at Box 1, Town Post.
Enter a number, or type cancel or another command to move on.

> 4

You say, “Is there anything I can help you with?” The porter replies, “If you could bring me a mint sprig, I'd give you my old silver locket. I hardly use it.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. Where can I write to you?
  10. What number can I reach you on?
  11. You can write to me at Box 1, Town Post.
Enter a number, or type cancel or another command to move on.

> 2

You say, “How are you holding up?” The porter replies, “Doing all right, thank you.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I checked in on you. You said you felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?
Enter a number, or type cancel or another command to move on.

> go into the bakery

You walk toward the bakery.
  • Inside the bakery: the bakery phone and the prep bench.
You reach the bakery doorway.
  • Outside on the street: the baker, the clerk, the guest, the mint planter, the porter, and the street phone.
  • Inside the bakery: the closed crate.
You enter the bakery.

> look
You are in the bakery.
  • Outside on the street: the baker, the dry mint planter, and the porter.
  • To the east: the bakery phone.
  • To the north: the closed crate.
  • To the west: the open bakery door.
  • Beside you: the prep bench.
  • Familiar faces: the baker and the porter.

. ?  # C  .
y aa / @* T
. ?  # .  .
? ?  ? .  .
? ?  ? #  #
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?

> what can I do here?
Available actions
  go north // walk one square north
  go east // walk one square east
  go south // walk one square south
  go west // walk one square west
  go home // walk back to where you live
  go out to the street // walk out, opening doors on the way
  walk to the baker // walk over there
  examine the baker // take a closer look
  examine the bakery phone // take a closer look
  examine the crate // take a closer look
  open the crate // open it
  hide behind the crate // crouch out of sight
  examine the bakery door // take a closer look
  close the bakery door // close it
  knock on the bakery door // knock and see who answers
  walk to the mint planter // walk over there
  examine the mint planter // take a closer look
  walk to the porter // walk over there
  examine the porter // take a closer look
  examine the prep bench // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  knead the dough // work dough at the prep bench

> open the crate

You open the crate. Inside lie a recipe book, a sack of flour, a wooden spoon, and a garden trowel.

> go out to the street

You head outside. You reach the bakery doorway.
  • Inside the bakery: the bakery phone, the crate, and the prep bench.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • To the south: the open community food stand.
  • To the southwest: the closed door of the greengrocer's.
  • In the community food stand: the apple.

> water the mint planter

You water the mint planter using its spout.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> tasks
What people have asked you for
  Bring the porter a mint sprig for their silver locket.

> walk to the clerk

You walk toward the clerk.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
You reach the clerk.
  • To the southeast: the closed Ashgrove door.

> talk to the table
What do you say?
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?
Enter a number, or type cancel or another command to move on.

> 2

You ask the table, “What have you seen around here?” The clerk replies, “I heard the baker check in on the porter. They said they felt fine.”

> hi clerk

You say, “Hello.” The clerk replies, “Good to see you again.”

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. So you heard the baker check in on the porter?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 5

You say, “What's been on your mind lately?” The clerk replies, “I'd like to learn the old charms my grandmother knew.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. So you heard the baker check in on the porter?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> hi guest

You say, “Hello.” The guest replies, “Good to see you again.”

> talk to the guest
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. The clerk told me they heard the baker check in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 2

You say, “How are you holding up?” The guest doesn't answer straight away.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. The clerk told me they heard the baker check in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You say, “Is there anything I can help you with?” The guest replies, “Not right now, thanks.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. The clerk told me they heard the baker check in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> wait until noon

You wait.
You notice Kenji Castillo to the south, a familiar face.
You stop waiting. Kenji Castillo comes up to you.

> look
You are on the street.
  • To the north: the baker, the porter, and the street phone.
  • To the west: the clerk (sitting) and the guest (sitting).
  • To the south: the open community food stand and Kenji Castillo.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the damp mint planter.
  • In the community food stand: the apple.
  • To the southeast: the closed Ashgrove door.
  • Familiar faces: the baker, the clerk, the guest, the porter, and Kenji Castillo.

.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  a  + ? ?
?  .  ? ? ?
?  .  ? ? ?
?  c* ? ? ?

> hi kenji castillo

You say, “Hello.” Kenji Castillo replies, “Good to see you again.”

> talk to kenji castillo
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. The clerk told me they heard the baker check in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 5

You say, “What's been on your mind lately?” Kenji Castillo replies, “I'd like to know a great deal more than I do.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. The clerk told me they heard the baker check in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You say, “Is there anything I can help you with?” Kenji Castillo replies, “Not right now, thanks.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. The clerk told me they heard the baker check in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until noon

You wait.
Kenji Castillo goes out of sight.
Kenji Castillo comes back into view, to the north.
You stop waiting. Kenji Castillo comes up to you.

> wait until noon

You wait.
Kenji Castillo goes out of sight.
  • To the north: the baker and the porter.
You notice Marisol Silverleaf to the south, a familiar face (the charm-maker at the charm shop).
Marisol Silverleaf goes out of sight.
It is around noon now.

> walk to the mint planter

You walk toward the mint planter.
  • In the bakery doorway: the baker and the porter.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
You reach the mint planter.
  • Beside you: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> go into the greengrocer's

You walk toward the greengrocer's.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the southeast: the closed Ashgrove door.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Vasquez door.
You go into the greengrocer's.
  • Beside you: Ruth Ashgrove and the flat iron.

> look
You are in the greengrocer's.
  • Beside you: Ruth Ashgrove and the flat iron.
  • Familiar face: Ruth Ashgrove (the greengrocer at the greengrocer's).

? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> hi ruth ashgrove

You say, “Hello.” Ruth Ashgrove replies, “Good to see you again.”

> talk to ruth ashgrove
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. The clerk told me they heard the baker check in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 5

You say, “What's been on your mind lately?” Ruth Ashgrove replies, “I keep thinking of the day Alma Delacroix brought me what I'd asked for.” Ruth Ashgrove has a small smile at the corners of their mouth.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw you give a small smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You say, “Is there anything I can help you with?” Ruth Ashgrove replies, “Not right now, thanks.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw you give a small smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 2

You say, “How are you holding up?” Ruth Ashgrove replies, “Doing all right, thank you.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I checked in on you. You said you felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the north: the baker, the porter, and the street phone.
  • To the northwest: the clerk (sitting), the guest (sitting), and the damp mint planter.
  • To the south: the open community food stand.
  • To the southwest: the closed door of the charm shop.
  • To the west: the closed door of the greengrocer's.
  • In the community food stand: the apple.
  • To the east: the closed Ashgrove door.
  • To the southeast: the closed Vasquez door.

> go into the charm shop

You walk toward the charm shop.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Fischer door.
You go into the charm shop.
  • Beside you: Marisol Silverleaf and the rolling pin.

> look
You are in the charm shop.
  • Beside you: Marisol Silverleaf and the rolling pin.
  • Familiar face: Marisol Silverleaf (the charm-maker at the charm shop).

? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> hi marisol silverleaf

You say, “Hello.” Marisol Silverleaf replies, “Good to see you again.”

> talk to marisol silverleaf
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I checked in on Ruth Ashgrove. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 5

You say, “What's been on your mind lately?” Marisol Silverleaf replies, “I keep thinking of the day Tariq Fischer brought me what I'd asked for.” Marisol Silverleaf has a small smile at the corners of their mouth.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw you give a small smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You say, “Is there anything I can help you with?” Marisol Silverleaf replies, “Not right now, thanks.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw you give a small smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the north: the baker, the porter, and the street phone.
  • To the south: the open community food stand.
  • To the west: the closed door of the charm shop.
  • To the northwest: the closed door of the greengrocer's and the damp mint planter.
  • In the community food stand: the apple.
  • To the southeast: the closed Delacroix door.
  • To the northeast: the closed Ashgrove door.
  • To the east: the closed Vasquez door.
  • To the southwest: the closed Fischer door.

> wait until afternoon

You wait.
It is afternoon now.

> time
Day 1 of spring, year 1, 13:00 (afternoon).

> walk to the mint planter

You walk toward the mint planter.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the north: the baker and the porter.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
You reach the mint planter.
  • Inside the bakery: the bakery phone and the prep bench.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> wait an hour

You wait.
  • Inside the bakery: the baker and the porter.
  • The mint planter is now putting out new leaves.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.

> what can I do here?
Available actions
  go north // walk one square north
  go east // walk one square east
  go south // walk one square south
  go west // walk one square west
  enter the bakery // step inside through the open door
  go home // walk back to where you live
  go into the bakery // walk there, opening doors on the way
  go into the greengrocer's // walk there, opening doors on the way
  walk to the baker // walk over there
  examine the baker // take a closer look
  walk to the bakery phone // walk over there
  examine the bakery phone // take a closer look
  walk to the clerk // walk over there
  examine the clerk // take a closer look
  examine the bakery door // take a closer look
  close the bakery door // close it
  knock on the bakery door // knock and see who answers
  walk to the community food stand // walk over there
  examine the community food stand // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
  walk to the door of the greengrocer's // walk over there
  examine the door of the greengrocer's // take a closer look
  examine the mint planter // take a closer look
  harvest the mint planter // pick what has grown
  walk to the porter // walk over there
  examine the porter // take a closer look
  walk to the prep bench // walk over there
  examine the prep bench // take a closer look
  walk to the apple // walk over there
  examine the apple // take a closer look
  examine the street phone // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening

> harvest the mint planter

You harvest a mint sprig from the mint planter. The mint planter is now cut back to short stems.

> go into the bakery

You walk toward the bakery. You reach the bakery doorway.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the open crate.
You enter the bakery.

> give the mint sprig to the porter

You give the mint sprig to the porter. The porter smiles and hands you the silver locket. You carry the silver locket.

> tasks
Nobody is waiting on you for anything now.
What you've done for people
  Brought the porter a mint sprig for their silver locket.

> use the silver locket

You spend a minute with the silver locket open. The portrait inside is you, true to the last detail. Strength: 6 of 10. Intellect: 6 of 10. Charm: 6 of 10. Coordination: 6 of 10. Perception: 6 of 10. Personality: outgoing 5, curious 5, careful 5, warm 5, nerves 5 (out of 10). Emotional endurance: 8 of 10, with 0 spent. Feelings: embarrassed 0, irritated 0, pleased 0 (out of 3). Mood: +0 (from -3 to +3).

> look
You are in the bakery.
  • Beside you: the baker, the porter, and the prep bench.
  • To the east: the bakery phone.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • To the north: the open crate.
  • To the west: the open bakery door.
  • You carry the silver locket.
  • Outside on the street: the mint planter with clipped stems.
  • Familiar faces: the baker and the porter.

. ? # *c*** .
y . / @aa*  T
. ? # .     .
? ? ? .     .
? ? ? #     #
? ? ? ?     ?
? ? ? ?     ?
? ? ? ?     ?

> talk to the porter
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw Marisol Silverleaf give a small smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?
Enter a number, or type cancel or another command to move on.

> 2

You say, “How are you holding up?” The porter replies, “Doing all right, thank you.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I checked in on you. You said you felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You head outside. You reach the bakery doorway.
  • Inside the bakery: the baker, the bakery phone, the crate, the porter, and the prep bench.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • To the south: the open community food stand.
  • To the southwest: the closed door of the greengrocer's.
  • In the community food stand: the apple.

> wait until evening

You wait.
You notice Alma Delacroix to the south, a familiar face.
You stop waiting. Alma Delacroix comes up to you.
  • Beside you: the baker and the porter.

> hi alma delacroix

You say, “Hello.” Alma Delacroix replies, “Good to see you again.”

> talk to alma delacroix
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I checked in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 5

You say, “What's been on your mind lately?” Alma Delacroix replies, “I'd like people round here to think well of me.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I checked in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You say, “Is there anything I can help you with?” Alma Delacroix replies, “Not right now, thanks.”
  • You notice Tariq Fischer to the south, a familiar face (walking out with Marisol Silverleaf).
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I checked in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until evening

You wait.
Tariq Fischer goes out of sight.
Ruth Ashgrove comes back into view, to the south.
Ruth Ashgrove goes out of sight.
You stop waiting. Alma Delacroix comes up to you.
  • Inside the bakery: the baker and the porter.
  • In the bakery doorway: Alma Delacroix.

> wait until evening

You wait.
Alma Delacroix goes out of sight.
You notice Mira Vasquez to the south, a familiar face.
You stop waiting. Mira Vasquez comes up to you.

> wait until evening

You wait.
It is evening now.
  • Marisol Silverleaf comes back into view, to the south.
  • Inside the bakery: Mira Vasquez.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: The morning passed quietly on the street. I brought the porter what they'd asked for.

> wait until late evening

You stop waiting. Mira Vasquez comes up to you.
  • In the bakery doorway: the baker, the porter, and Mira Vasquez.
  • Marisol Silverleaf moves farther away.

> time
Day 1 of spring, year 1, 17:01 (evening).

> go home

You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> look
You are in your living room.
You carry the silver locket.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

@ . . . C
. . # ? ?
. . # ? ?
C . ? ? ?

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: The morning passed quietly on the street. I brought the porter what they'd asked for.
You wake up.

> time
Day 2 of spring, year 1, 1:07 (night).

> wait until morning

You wait.
Word spreads along the street like a chill: Alma Delacroix has been found in the street at the far end of Moonwell Row, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed door of the greengrocer's.
  • To the east: the open bakery door.
  • To the south: the open community food stand, the street phone, and Alma Delacroix (lying still).
  • To the west: the mint planter with new leaves.
  • In the community food stand: the apple.

> look
You are on the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed door of the greengrocer's.
  • To the east: the open bakery door.
  • To the south: the open community food stand, the street phone, and Alma Delacroix (lying still).
  • You carry the silver locket.
  • To the west: the mint planter with new leaves.
  • In the community food stand: the apple.
  • Familiar faces: the baker, the clerk, the guest, the porter, and Alma Delacroix.

.  .   #   ? .
Y  @   a/a * T
.  T   #   ? .
aa .   ?   ? ?
+  .   ?   ? ?
?  .   ?   ? ?
?  .   ?   ? ?
?  c*a ?   ? ?

> walk to the clerk

You walk toward the clerk.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
You reach the clerk.
  • To the southeast: the closed Ashgrove door.

> talk to the table
What do you say?
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?
Enter a number, or type cancel or another command to move on.

> 3

You ask the table, “What have you heard from other people?” The clerk replies, “I haven't heard a firsthand account I can pass on.”

> talk to the clerk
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
Enter a number, or type cancel or another command to move on.

> 4

You say, “What did you see last night?” The clerk replies, “At 20:40, I heard a heavy thud.”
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
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> walk to alma delacroix

You walk toward Alma Delacroix.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Fischer door.
You reach Alma Delacroix.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.
  • To the north: Mira Vasquez.

> examine alma delacroix

You find Alma Delacroix lying still. They aren't breathing. There's a bruise on the brow, with a small cut where a corner struck. Mira Vasquez moves farther away.

> look
You are on the street.
  • To the south: the open community food stand and Alma Delacroix (lying still).
  • You carry the silver locket.
  • To the northwest: the closed door of the charm shop and the mint planter with new leaves.
  • In the community food stand: the apple.
  • To the north: the street phone and Mira Vasquez.
  • To the east: the closed Delacroix door.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.
  • To the northeast: the closed Vasquez door.
  • To the west: the closed Fischer door.
  • Familiar faces: Alma Delacroix and Mira Vasquez.

. .   ? ? ?
Y .   ? ? ?
? T   ? ? ?
? .   ? ? ?
? a   ? ? ?
+ .   + ? ?
+ @   + ? ?
+ c*a + ? ?

> walk to mira vasquez

You walk toward Mira Vasquez.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Ashgrove door.
  • Mira Vasquez takes a step.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • Mira Vasquez takes a step.
Mira Vasquez takes a step.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
  • In the bakery doorway: Mira Vasquez.
  • Inside the bakery: the baker, the bakery phone, the porter, the prep bench, and Mira Vasquez.
You reach Mira Vasquez.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the open crate.

> go into the bakery

You go into the bakery. You enter the bakery.

> hi mira vasquez

You say, “Hello.” Mira Vasquez replies, “Good to see you again.”

> talk to mira vasquez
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
Enter a number, or type cancel or another command to move on.

> 4

You say, “What did you see last night?” Mira Vasquez replies, “I was at home all evening. Ask Ruth Ashgrove. They saw me there.” As Mira Vasquez says it, their eyes flick away from yours.
  • In the bakery doorway: Mira Vasquez.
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
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> journal leads
Open leads

Day 2 of spring, year 1
Did Ruth Ashgrove see Mira Vasquez at home last evening, as Mira Vasquez said?

> go into the greengrocer's

You walk toward the greengrocer's. You reach the bakery doorway.
  • Inside the bakery: the baker, the bakery phone, the crate, the porter, and the prep bench.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk (sitting), the guest (sitting), the street phone, and Mira Vasquez.
You step onto the street.
  • To the south: the open community food stand, Alma Delacroix (lying still), and Mira Vasquez.
  • To the southwest: the closed door of the greengrocer's.
  • In the community food stand: the apple.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • Mira Vasquez takes a step.
  • To the southeast: the closed Ashgrove door.
  • Mira Vasquez takes a step.
  • To the southwest: the closed door of the charm shop.
  • Mira Vasquez takes a step.
  • To the southeast: the closed Vasquez door.
You go into the greengrocer's.
  • Beside you: Ruth Ashgrove and the flat iron.

> talk to ruth ashgrove
What do you say?
  1. Hello.
  2. How are you holding up?
  3. Mira Vasquez said you saw them at home last evening. Is that right?
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
Enter a number, or type cancel or another command to move on.

> 3

You say, “Mira Vasquez said you saw them at home last evening. Is that right?” Ruth Ashgrove replies, “I don't remember seeing that.” You feel low.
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
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> examine the flat iron

You find the flat iron on the ground here. It's heavy, with a flat base that narrows to a point.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (sitting), the guest (sitting), and the mint planter with new leaves.
  • To the south: the open community food stand, Alma Delacroix (lying still), and Mira Vasquez.
  • To the southwest: the closed door of the charm shop.
  • To the west: the closed door of the greengrocer's.
  • In the community food stand: the apple.
  • To the north: the street phone.
  • To the east: the closed Ashgrove door.
  • To the southeast: the closed Vasquez door.

> look
You are on the street.
You feel low.
  • To the northwest: the clerk (sitting), the guest (sitting), and the mint planter with new leaves.
  • To the south: the open community food stand, Alma Delacroix (lying still), and Mira Vasquez.
  • You carry the silver locket.
  • To the southwest: the closed door of the charm shop.
  • To the west: the closed door of the greengrocer's.
  • In the community food stand: the apple.
  • To the north: the street phone.
  • To the east: the closed Ashgrove door.
  • To the southeast: the closed Vasquez door.
  • Familiar faces: the clerk, the guest, Alma Delacroix, and Mira Vasquez.

.  .   ? ? ?
Y  .   ? ? ?
.  T   ? ? ?
aa .   # ? ?
+  @   + ? ?
+  .   + ? ?
?  a   ? ? ?
?  c*a ? ? ?

> walk to mira vasquez

You walk toward Mira Vasquez.
  • To the southeast: the closed Delacroix door.
  • Mira Vasquez takes a step.
  • To the southwest: the closed Fischer door.
You reach Mira Vasquez.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.

> talk to mira vasquez
What do you say?
  1. Hello.
  2. How are you holding up?
  3. Ruth Ashgrove doesn't remember seeing you at home last evening.
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
Enter a number, or type cancel or another command to move on.

> 3

You say, “Ruth Ashgrove doesn't remember seeing you at home last evening.” Mira Vasquez replies, “… All right. It was me. I never meant it to go so far.”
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
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go into the bakery

You walk toward the bakery.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Ashgrove door.
  • To the northwest: the clerk (sitting) and the guest (sitting).
Mira Vasquez drops the marble bookend.
  • To the south: the marble bookend.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
  • Inside the bakery: the baker, the bakery phone, the porter, and the prep bench.
  • Mira Vasquez takes a step.
You reach the bakery doorway.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the open crate.
You enter the bakery.

> examine the garden trowel

You find the garden trowel in the crate. It's a thin metal blade with a hard edge, on a wooden handle.

> go out to the street

You head outside. You reach the bakery doorway.
  • Inside the bakery: the baker, the bakery phone, the crate, the porter, and the prep bench.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • To the south: the open community food stand, Alma Delacroix (lying still), and the marble bookend.
  • To the southwest: the closed door of the greengrocer's.
  • In the community food stand: the apple.

> walk to alma delacroix

You walk toward Alma Delacroix.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the southeast: the closed Ashgrove door.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Fischer door.
You reach Alma Delacroix.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.

> walk to the vasquez door

You reach the Vasquez door.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Ashgrove door.

> knock on the vasquez door

You knock on the Vasquez door. Mira Vasquez opens the door a crack, sees it's you, and shuts it again.

> wait 10

You wait.

> wait 10

You wait.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> knock on the vasquez door

You knock on the Vasquez door. Mira Vasquez opens the door a crack, sees it's you, and shuts it again.

> look
You are on the street.
You feel low.
  • To the north: the baker, the porter, and the street phone.
  • To the south: the open community food stand, Alma Delacroix (lying still), and the marble bookend.
  • You carry the silver locket.
  • To the west: the closed door of the charm shop.
  • To the northwest: the closed door of the greengrocer's and the mint planter with new leaves.
  • In the community food stand: the apple.
  • To the southeast: the closed Delacroix door.
  • To the northeast: the closed Ashgrove door.
  • To the east: the closed Vasquez door.
  • To the southwest: the closed Fischer door.
  • Familiar faces: the baker, the porter, and Alma Delacroix.

. .    ? ? ?
Y aa   ? ? ?
. T    ? ? ?
? .    ? ? ?
+ .    + ? ?
+ @    + ? ?
+ .    + ? ?
? c*a* ? ? ?

> go home

You head home.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
  • Inside the bakery: the bakery phone and the prep bench.
You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: Alma Delacroix is dead. Mira Vasquez's eyes slipped away from mine as they told me. I found out that what Mira Vasquez told me wasn't true. Mira Vasquez confessed to me.
You wake up.

> time
Day 2 of spring, year 1, 17:14 (evening).

> wait until morning

You wait.
You don't feel so low any more.
It is morning now.

> time
Day 3 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed door of the greengrocer's.
  • To the east: the open bakery door.
  • To the south: the open community food stand, the street phone, Alma Delacroix (lying still), and the marble bookend.
  • To the west: the mint planter with new leaves.
  • In the community food stand: the apple.

> walk to alma delacroix

You walk toward Alma Delacroix.
  • In the crate: the recipe book, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the southeast: the closed Ashgrove door.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Fischer door.
You reach Alma Delacroix.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.

> look
You are on the street.
  • To the south: the open community food stand, Alma Delacroix (lying still), and the marble bookend.
  • You carry the silver locket.
  • To the northwest: the closed door of the charm shop and the mint planter with new leaves.
  • In the community food stand: the apple.
  • To the north: the street phone.
  • To the east: the closed Delacroix door.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.
  • To the northeast: the closed Vasquez door.
  • To the west: the closed Fischer door.
  • Familiar face: Alma Delacroix.

. .    ? ? ?
Y .    ? ? ?
? T    ? ? ?
? .    ? ? ?
? .    ? ? ?
+ .    + ? ?
+ @    + ? ?
+ c*a* + ? ?

> examine the marble bookend

You find the marble bookend on the ground to the south, a chip off one corner, freshly broken. It's a heavy block of marble, with sharp corners.

> take the marble bookend

You take the marble bookend.

> wait until evening

You wait.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
You stop waiting. Marisol Silverleaf comes up to you.

> wait until evening

You wait.
Marisol Silverleaf goes out of sight.
You stop waiting. Tariq Fischer comes up to you.

> wait until evening

You wait.
You hear a knock. Tariq Fischer knocks on the Silverleaf door.
Tariq Fischer goes out of sight.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
You stop waiting. Kenji Castillo comes up to you.

> wait until evening

You wait.
Kenji Castillo goes out of sight.
You stop waiting. Mira Vasquez comes up to you.

> time
Day 3 of spring, year 1, 14:03 (afternoon).

> accuse mira vasquez on the street with the marble bookend

You tell Mira Vasquez, “It was you, on the street, with the marble bookend.” It all fits at last. Mira Vasquez did it, in the street at the far end of Moonwell Row, with the marble bookend, because they had a secret that Alma Delacroix had found out. The town breathes out, and remembers Alma Delacroix kindly. Mira Vasquez moves farther away.

> story
The day so far: I found the marble bookend, and it bore the mark of what had been done. The day passed quietly on the street. I named Mira Vasquez as the one who did it, and it all came out.

> book
The Book of a Life
A stranger's days in a village of 10 on Moonwell Row, after Hamlet.

Chapter 1 — The story begins

Day 1 of spring, year 1
The morning passed quietly on the street. I brought the porter what they'd asked for. The day passed quietly at home.

Chapter 2 — A death · Questions · The conscience caught
“The play's the thing wherein I'll catch the conscience of the king.” — Hamlet, Act 2, Scene 2

Day 2 of spring, year 1
Word came that Alma Delacroix had died. Mira Vasquez's eyes slipped away from mine as they told me. I found out that what Mira Vasquez told me wasn't true. Mira Vasquez confessed to me. The day passed quietly at home.

Chapter 3 — The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 3 of spring, year 1, so far
I found the marble bookend, and it bore the mark of what had been done. The day passed quietly on the street. I named Mira Vasquez as the one who did it, and it all came out.
```
