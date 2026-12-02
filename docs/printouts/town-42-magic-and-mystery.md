# Seed 42, Moonwell Row: hedge magic and the mystery, stacked

Both mods together. The first day's commands are the same as with [hedge magic alone](town-42-magic.md), and so is everything the town does that day. The mystery adds only its things: a garden trowel in the crate and a flat iron at the greengrocer's.

The player sleeps through the night. In the morning, word spreads that Alma Delacroix has been found lying still at the far end of Moonwell Row. The player examines the body and follows Mira Vasquez into the bakery, where Mira gives an alibi naming Ruth Ashgrove, and their eyes flick away as they say it. Ruth Ashgrove doesn't remember it. Told so, Mira confesses: “… All right. It was me. I never meant it to go so far.” At the Vasquez door, Mira, who now fears the player, opens it a crack and shuts it again. That night Mira leaves the bookend at the far end of the street. The player finds it there in the morning, chipped to fit the wound, and waits until Mira comes by. **Solved by asking and confronting. With a death in it, the book is told after Hamlet rather than the magic's play.**

This is one of [the printouts of mods stacking](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-magic-and-mystery.txt](scripts/town-42-magic-and-mystery.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod hedge-magic -mod murder-mystery -seed 42 < docs/printouts/scripts/town-42-magic-and-mystery.txt
```

```
A look at your town (seed 42)
  A village of 10 people on Moonwell Row, with the bakery, a charm shop and a greengrocer's.
  The year before the story, in spring: Marisol Silverleaf and Tariq Fischer start walking out together.
  The year before the story, in summer: Alma Delacroix tells Ruth Ashgrove a story that isn't true, and is found out.
  The year before the story, in winter: Ruth Ashgrove helps Mira Vasquez.
  Tariq Fischer: walking out with Marisol Silverleaf, lives at 5 Moonwell Row.
  Ruth Ashgrove: the greengrocer at the greengrocer's, lives at 2 Moonwell Row.
  Marisol Silverleaf: the charm-maker at the charm shop, walking out with Tariq Fischer, lives at 8 Moonwell Row.
  You've just arrived in town, and nobody here knows you yet. You find yourself wondering who, in this town, you might come to love.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the southwest: the clerk (sitting), the closed door of the greengrocer's, and the guest (sitting).
  • To the east: the closed bakery door.
  • To the west: the dry mint planter.
  • To the south: the porter and the street phone.
  • Known from around town: the clerk, the guest, and the porter.

.  . # ? ?
y  @ + ? ?
.  T # ? ?
aa a ? ? ?
+  . ? ? ?
?  . ? ? ?
?  . ? ? ?
?  . ? ? ?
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
  walk to the door of the greengrocer's // walk over there
  examine the door of the greengrocer's // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
  examine the mint planter // take a closer look
  water the mint planter // water the plant
  walk to the porter // walk over there
  examine the porter // take a closer look
  examine the street phone // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening

> walk to the porter

You reach the porter.
  • Inside the bakery: the closed crate.
  • The bakery door is now open.
  • Beside you: the porter.
  • To the south: Ruth Ashgrove.
  • Known from around town: Ruth Ashgrove.

> hi porter

You introduce yourself to the porter.
  • In the bakery doorway: the baker.
  • To the north: the porter.
  • Known from around town: the baker.
  • Out of sight now: Ruth Ashgrove.

> what's up, porter?

You say, “What have you seen around here?” The porter replies, “Nothing comes to mind.”
  • To the north: the baker.
What do you say? Enter a number, or type cancel or another command to move on.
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

> 4

You say, “Is there anything I can help you with?” The porter replies, “If you could bring me a mint sprig, I'd give you my old silver locket. I hardly use it.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> 2

You say, “How are you holding up?” The porter replies, “Doing all right, thank you.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> go into the bakery

You walk toward the bakery.
  • Inside the bakery: the bakery phone and the prep bench.
  • Out of sight now: the crate.
You reach the bakery doorway.
  • Outside on the street: the baker, the clerk, the guest, the mint planter, the porter, and the street phone.
  • Inside the bakery: the closed crate.
  • Out of sight now: the door of the greengrocer's.
You enter the bakery.
  • Out of sight now: the clerk, the guest, and the street phone.

> look
You are in the bakery.
  • Outside on the street: the baker, the dry mint planter, and the porter.
  • To the east: the bakery phone.
  • To the north: the closed crate.
  • To the west: the open bakery door.
  • Beside you: the prep bench.
  • Known from around town: the baker and the porter.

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
  go into the greengrocer's // walk there, opening doors on the way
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
  • Known from around town: the clerk and the guest.
  • To the southwest: the closed door of the greengrocer's.
  • Out of sight now: the recipe book, the crate, the sack of flour, the wooden spoon, and the garden trowel.

> walk to the mint planter
You are already within reach of the mint planter.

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
  • Out of sight now: the bakery phone and the prep bench.
You reach the clerk.
  • To the southeast: the closed Ashgrove door.
  • Out of sight now: the recipe book, the crate, the bakery door, the sack of flour, the wooden spoon, and the garden trowel.

> talk to the table
What do you say? Enter a number, or type cancel or another command to move on.
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?

> 2

You ask the table, “What have you seen around here?” The clerk replies, “I heard the baker check in on the porter. They said they felt fine.”

> hi clerk

You introduce yourself to the clerk.

> talk to the clerk
What do you say? Enter a number, or type cancel or another command to move on.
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

> 5

You say, “What's been on your mind lately?” The clerk replies, “I'd like to learn the old charms my grandmother knew.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> hi guest

You introduce yourself to the guest.

> talk to the guest
What do you say? Enter a number, or type cancel or another command to move on.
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

> 2

You say, “How are you holding up?” The guest doesn't answer straight away.
What do you say? Enter a number, or type cancel or another command to move on.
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

> 4

You say, “Is there anything I can help you with?” The guest replies, “Not right now, thanks.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> wait until noon

You wait.
  • To the south: Kenji Castillo.
  • Known from around town: Kenji Castillo.
You stop waiting. Kenji Castillo comes up to you.

> look
You are on the street.
  • To the north: the baker, the porter, and the street phone.
  • To the west: the clerk (sitting) and the guest (sitting).
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the damp mint planter.
  • To the south: Kenji Castillo.
  • To the southeast: the closed Ashgrove door.
  • Known from around town: the baker, the clerk, the guest, the porter, and Kenji Castillo.

.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  a  + ? ?
?  .  ? ? ?
?  .  ? ? ?
?  .  ? ? ?

> walk to kenji castillo
You are already within reach of Kenji Castillo.

> hi kenji castillo

You introduce yourself to Kenji Castillo.

> talk to kenji castillo
What do you say? Enter a number, or type cancel or another command to move on.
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

> 5

You say, “What's been on your mind lately?” Kenji Castillo replies, “I'd like to know a great deal more than I do.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> 4

You say, “Is there anything I can help you with?” Kenji Castillo replies, “Not right now, thanks.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> cancel
Cancelled.

> wait until noon

You wait.
  • Out of sight now: the baker and the porter.
  • Out of sight now: Kenji Castillo.
  • To the north: Kenji Castillo.
You stop waiting. Kenji Castillo comes up to you.

> wait until noon

You wait.
  • Out of sight now: Kenji Castillo.
  • To the north: the baker and the porter.
  • Known from around town: the porter.
  • To the south: Marisol Silverleaf.
  • Known from around town: Marisol Silverleaf.
  • Out of sight now: Marisol Silverleaf.
  • Out of sight now: the baker and the porter.
It is around noon now.

> walk to the mint planter

You walk toward the mint planter.
  • In the bakery doorway: the baker and the porter.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
  • Out of sight now: the Ashgrove door.
You reach the mint planter.
  • Beside you: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • Out of sight now: the recipe book, the crate, the sack of flour, the wooden spoon, and the garden trowel.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> go into the greengrocer's

You walk toward the greengrocer's.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • Out of sight now: the bakery phone and the prep bench.
  • To the southeast: the closed Ashgrove door.
  • Out of sight now: the recipe book, the crate, the bakery door, the sack of flour, the wooden spoon, and the garden trowel.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Vasquez door.
You go into the greengrocer's.
  • Beside you: Ruth Ashgrove and the flat iron.

> look
You are in the greengrocer's.
  • Beside you: Ruth Ashgrove and the flat iron.
  • Known from around town: Ruth Ashgrove.

? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> hi ruth ashgrove

You introduce yourself to Ruth Ashgrove.

> talk to ruth ashgrove
What do you say? Enter a number, or type cancel or another command to move on.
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

> 5

You say, “What's been on your mind lately?” Ruth Ashgrove replies, “I keep thinking of the day Alma Delacroix brought me what I'd asked for.” Ruth Ashgrove is smiling.
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw you smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 4

You say, “Is there anything I can help you with?” Ruth Ashgrove replies, “Not right now, thanks.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw you smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 2

You say, “How are you holding up?” Ruth Ashgrove replies, “Doing all right, thank you.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the north: the baker, the porter, and the street phone.
  • To the southwest: the closed door of the charm shop.
  • To the northwest: the clerk (sitting), the guest (sitting), and the damp mint planter.
  • To the west: the closed door of the greengrocer's.
  • To the east: the closed Ashgrove door.
  • To the southeast: the closed Vasquez door.

> go into the charm shop

You walk toward the charm shop.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Fischer door.
  • Out of sight now: the clerk and the guest.
You go into the charm shop.
  • Beside you: Marisol Silverleaf and the rolling pin.

> look
You are in the charm shop.
  • Beside you: Marisol Silverleaf and the rolling pin.
  • Known from around town: Marisol Silverleaf.

? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> hi marisol silverleaf

You introduce yourself to Marisol Silverleaf.

> talk to marisol silverleaf
What do you say? Enter a number, or type cancel or another command to move on.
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

> 5

You say, “What's been on your mind lately?” Marisol Silverleaf replies, “I keep thinking of the day Tariq Fischer brought me what I'd asked for.” Marisol Silverleaf is smiling.
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw you smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 4

You say, “Is there anything I can help you with?” Marisol Silverleaf replies, “Not right now, thanks.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw you smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the north: the baker, the porter, and the street phone.
  • To the west: the closed door of the charm shop.
  • To the northwest: the closed door of the greengrocer's and the damp mint planter.
  • To the southeast: the closed Delacroix door.
  • To the northeast: the closed Ashgrove door.
  • To the east: the closed Vasquez door.
  • To the southwest: the closed Fischer door.

> wait until afternoon

You wait.
  • Out of sight now: the baker and the porter.
It is afternoon now.

> time
Day 1 of spring, year 1, 13:00 (afternoon).

> walk to the mint planter

You walk toward the mint planter.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • Out of sight now: the Delacroix door and the Fischer door.
  • To the north: the baker and the porter.
  • Out of sight now: the door of the charm shop and the Vasquez door.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
  • Out of sight now: the Ashgrove door.
You reach the mint planter.
  • Inside the bakery: the bakery phone and the prep bench.
  • Out of sight now: the recipe book, the crate, the sack of flour, the wooden spoon, and the garden trowel.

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
  walk to the door of the greengrocer's // walk over there
  examine the door of the greengrocer's // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
  examine the mint planter // take a closer look
  harvest the mint planter // pick what has grown
  walk to the porter // walk over there
  examine the porter // take a closer look
  walk to the prep bench // walk over there
  examine the prep bench // take a closer look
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
  • Out of sight now: the door of the greengrocer's.
You enter the bakery.
  • Out of sight now: the clerk, the guest, and the street phone.

> give the mint sprig to the porter

You give the mint sprig to the porter. The porter smiles and hands you the silver locket. You carry the silver locket.
  • Out of sight now: the mint sprig.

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
  • The porter is smiling.
  • Known from around town: the baker and the porter.

. ? # *c*** .
y . / @aa*  T
. ? # .     .
? ? ? .     .
? ? ? #     #
? ? ? ?     ?
? ? ? ?     ?
? ? ? ?     ?

> talk to the porter
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw you smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> 2

You say, “How are you holding up?” The porter replies, “Doing all right, thank you.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> cancel
Cancelled.

> go out to the street

You head outside. You reach the bakery doorway.
  • Inside the bakery: the baker, the bakery phone, the crate, the porter, and the prep bench.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • To the southwest: the closed door of the greengrocer's.
  • Out of sight now: the recipe book, the crate, the sack of flour, the wooden spoon, and the garden trowel.

> wait until evening

You wait.
  • To the south: Alma Delacroix.
  • Known from around town: Alma Delacroix.
You stop waiting. Alma Delacroix comes up to you.
  • Beside you: the baker and the porter.

> walk to alma delacroix
You are already within reach of Alma Delacroix.

> hi alma delacroix

You introduce yourself to Alma Delacroix.

> talk to alma delacroix
What do you say? Enter a number, or type cancel or another command to move on.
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

> 5

You say, “What's been on your mind lately?” Alma Delacroix replies, “I'd like people round here to think well of me.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> 4

You say, “Is there anything I can help you with?” Alma Delacroix replies, “Not right now, thanks.”
  • To the south: Tariq Fischer.
  • Known from around town: Tariq Fischer.
What do you say? Enter a number, or type cancel or another command to move on.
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

> cancel
Cancelled.

> wait until evening

You wait.
  • Out of sight now: Tariq Fischer.
  • To the south: Ruth Ashgrove.
  • Out of sight now: Ruth Ashgrove.
You stop waiting. Alma Delacroix comes up to you.
  • Inside the bakery: the baker and the porter.
  • In the bakery doorway: Alma Delacroix.

> wait until evening

You wait.
  • Out of sight now: Alma Delacroix.
  • To the south: Mira Vasquez.
  • Known from around town: Mira Vasquez.
You stop waiting. Mira Vasquez comes up to you.

> wait until evening

You wait.
It is evening now.
  • To the south: Marisol Silverleaf.
  • Inside the bakery: Mira Vasquez.

> wait until evening
It is already evening.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: I met the porter, the clerk, the guest, and Kenji Castillo. The morning passed quietly on the street. I met Ruth Ashgrove and Marisol Silverleaf. I brought the porter what they'd asked for. I met Alma Delacroix.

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
  • Out of sight now: the pantry.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: I met the porter, the clerk, the guest, and Kenji Castillo. The morning passed quietly on the street. I met Ruth Ashgrove and Marisol Silverleaf. I brought the porter what they'd asked for. I met Alma Delacroix.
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
  • To the southwest: the clerk (sitting), the closed door of the greengrocer's, and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the mint planter with new leaves.
  • To the south: the street phone and Alma Delacroix (lying still).

> look
You are on the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (sitting), the closed door of the greengrocer's, and the guest (sitting).
  • To the east: the open bakery door.
  • You carry the silver locket.
  • To the west: the mint planter with new leaves.
  • To the south: the street phone and Alma Delacroix (lying still).
  • Known from around town: the baker, the clerk, the guest, the porter, and Alma Delacroix.

.  . #   ? .
Y  @ a/a * T
.  T #   ? .
aa . ?   ? ?
+  . ?   ? ?
?  . ?   ? ?
?  . ?   ? ?
?  a ?   ? ?

> walk to the clerk

You walk toward the clerk.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • Out of sight now: the baker, the bakery phone, the porter, and the prep bench.
You reach the clerk.
  • To the southeast: the closed Ashgrove door.
  • Out of sight now: the recipe book, the crate, the bakery door, the sack of flour, the wooden spoon, and the garden trowel.

> talk to the table
What do you say? Enter a number, or type cancel or another command to move on.
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?

> 3

You ask the table, “What have you heard from other people?” The clerk replies, “I haven't heard a firsthand account I can pass on.”

> talk to the clerk
What do you say? Enter a number, or type cancel or another command to move on.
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

> 4

You say, “What did you see last night?” The clerk replies, “At 20:40, I heard a heavy thud.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> cancel
Cancelled.

> walk to alma delacroix

You walk toward Alma Delacroix.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Fischer door.
  • Out of sight now: the clerk and the guest.
You reach Alma Delacroix.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.
  • To the north: Mira Vasquez.
  • Out of sight now: the door of the greengrocer's and the Ashgrove door.

> examine alma delacroix

You find Alma Delacroix lying still. They aren't breathing. There's a bruise on the brow, with a small cut where a corner struck. Mira Vasquez moves farther away.

> look
You are on the street.
  • To the northwest: the closed door of the charm shop and the mint planter with new leaves.
  • You carry the silver locket.
  • To the north: the street phone and Mira Vasquez.
  • To the south: Alma Delacroix (lying still).
  • To the east: the closed Delacroix door.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.
  • To the northeast: the closed Vasquez door.
  • To the west: the closed Fischer door.
  • Known from around town: Alma Delacroix and Mira Vasquez.

. . ? ? ?
Y . ? ? ?
? T ? ? ?
? . ? ? ?
? a ? ? ?
+ . + ? ?
+ @ + ? ?
+ a + ? ?

> walk to mira vasquez

You walk toward Mira Vasquez.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Ashgrove door.
  • Mira Vasquez takes a step.
  • Out of sight now: the Silverleaf door and the Castillo door.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • Mira Vasquez takes a step.
  • Out of sight now: the Delacroix door and the Fischer door.
Mira Vasquez takes a step.
  • Out of sight now: the door of the charm shop and the Vasquez door.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
  • In the bakery doorway: Mira Vasquez.
  • Out of sight now: the Ashgrove door.
  • Inside the bakery: the baker, the bakery phone, the porter, the prep bench, and Mira Vasquez.
  • Out of sight now: the recipe book, the crate, the sack of flour, the wooden spoon, and the garden trowel.
You reach Mira Vasquez.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the open crate.
  • Out of sight now: the door of the greengrocer's and Alma Delacroix.

> go into the bakery

You go into the bakery. You enter the bakery.
  • Out of sight now: the clerk, the guest, and the street phone.

> hi mira vasquez

You introduce yourself to Mira Vasquez.

> talk to mira vasquez
What do you say? Enter a number, or type cancel or another command to move on.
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

> 4

You say, “What did you see last night?” Mira Vasquez replies, “I was at home all evening. Ask Ruth Ashgrove. They saw me there.” As Mira Vasquez says it, their eyes flick away from yours.
What do you say? Enter a number, or type cancel or another command to move on.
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

> cancel
Cancelled.

> journal leads
Open leads

Day 2 of spring, year 1
Did Ruth Ashgrove see Mira Vasquez at home last evening, as Mira Vasquez said?

> go into the greengrocer's

You walk toward the greengrocer's. You reach the bakery doorway.
  • Inside the bakery: the baker, the bakery phone, the crate, the porter, the prep bench, and Mira Vasquez.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
You step onto the street.
  • To the southwest: the closed door of the greengrocer's.
  • To the south: Alma Delacroix (lying still).
  • Out of sight now: the recipe book, the crate, the sack of flour, the wooden spoon, and the garden trowel.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • Out of sight now: the baker, the bakery phone, the porter, the prep bench, and Mira Vasquez.
  • To the southeast: the closed Ashgrove door.
  • Out of sight now: the recipe book, the crate, the bakery door, the sack of flour, the wooden spoon, and the garden trowel.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Vasquez door.
You go into the greengrocer's.
  • Beside you: Ruth Ashgrove and the flat iron.

> talk to ruth ashgrove
What do you say? Enter a number, or type cancel or another command to move on.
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

> 3

You say, “Mira Vasquez said you saw them at home last evening. Is that right?” Ruth Ashgrove replies, “I don't remember seeing that.” You feel low.
What do you say? Enter a number, or type cancel or another command to move on.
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

> cancel
Cancelled.

> examine the flat iron

You find the flat iron on the ground here. It's heavy, with a flat base that narrows to a point.

> go out to the street

You go out onto the street.
  • To the southwest: the closed door of the charm shop.
  • To the northwest: the clerk (sitting), the guest (sitting), and the mint planter with new leaves.
  • To the west: the closed door of the greengrocer's.
  • To the north: the street phone.
  • To the south: Alma Delacroix (lying still).
  • To the east: the closed Ashgrove door.
  • To the southeast: the closed Vasquez door.

> look
You are on the street.
You feel low.
  • To the southwest: the closed door of the charm shop.
  • To the northwest: the clerk (sitting), the guest (sitting), and the mint planter with new leaves.
  • To the west: the closed door of the greengrocer's.
  • You carry the silver locket.
  • To the north: the street phone.
  • To the south: Alma Delacroix (lying still).
  • To the east: the closed Ashgrove door.
  • To the southeast: the closed Vasquez door.
  • Known from around town: the clerk, the guest, and Alma Delacroix.

.  . ? ? ?
Y  . ? ? ?
.  T ? ? ?
aa . # ? ?
+  @ + ? ?
+  . + ? ?
?  . ? ? ?
?  a ? ? ?

> go into the bakery

You walk toward the bakery.
  • Out of sight now: the door of the charm shop and the Vasquez door.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
  • Out of sight now: the Ashgrove door.
  • Inside the bakery: the baker, the bakery phone, the porter, the prep bench, and Mira Vasquez.
  • Out of sight now: the recipe book, the crate, the sack of flour, the wooden spoon, and the garden trowel.
You reach the bakery doorway.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the open crate.
  • Out of sight now: the door of the greengrocer's and Alma Delacroix.
You enter the bakery.
  • Out of sight now: the clerk, the guest, and the street phone.

> talk to mira vasquez
What do you say? Enter a number, or type cancel or another command to move on.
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

> 3

You say, “Ruth Ashgrove doesn't remember seeing you at home last evening.” Mira Vasquez replies, “… All right. It was me. I never meant it to go so far.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> cancel
Cancelled.

> examine the garden trowel

You find the garden trowel in the crate. It's a thin metal blade with a hard edge, on a wooden handle.

> go out to the street

You head outside. You reach the bakery doorway.
  • Inside the bakery: the baker, the bakery phone, the crate, the porter, the prep bench, and Mira Vasquez.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • To the southwest: the closed door of the greengrocer's.
  • To the south: Alma Delacroix (lying still).
  • Out of sight now: the recipe book, the crate, the sack of flour, the wooden spoon, and the garden trowel.

> walk to alma delacroix

You walk toward Alma Delacroix.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • Out of sight now: the baker, the bakery phone, the porter, the prep bench, and Mira Vasquez.
  • To the southeast: the closed Ashgrove door.
  • Out of sight now: the recipe book, the crate, the bakery door, the sack of flour, the wooden spoon, and the garden trowel.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Fischer door.
  • Out of sight now: the clerk and the guest.
You reach Alma Delacroix.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.
  • Out of sight now: the door of the greengrocer's and the Ashgrove door.

> walk to the vasquez door

You reach the Vasquez door.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Ashgrove door.
  • Out of sight now: the Silverleaf door and the Castillo door.

> knock on the vasquez door

You knock on the Vasquez door. Nobody answers.
  • To the north: Mira Vasquez.

> wait 10

You wait.
You stop waiting. Mira Vasquez comes up to you.

> wait 10

You wait.
  • Out of sight now: Mira Vasquez.

> knock on the vasquez door

You knock on the Vasquez door. Mira Vasquez opens the door a crack, sees it's you, and shuts it again.

> look
You are on the street.
You feel low.
  • To the west: the closed door of the charm shop.
  • To the northwest: the closed door of the greengrocer's and the mint planter with new leaves.
  • You carry the silver locket.
  • To the north: the street phone.
  • To the south: Alma Delacroix (lying still).
  • To the southeast: the closed Delacroix door.
  • To the northeast: the closed Ashgrove door.
  • To the east: the closed Vasquez door.
  • To the southwest: the closed Fischer door.
  • Known from around town: Alma Delacroix.

. . ? ? ?
Y . ? ? ?
. T ? ? ?
? . ? ? ?
+ . + ? ?
+ @ + ? ?
+ . + ? ?
? a ? ? ?

> go home

You head home.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • Out of sight now: the Delacroix door and the Fischer door.
  • Out of sight now: the door of the charm shop and the Vasquez door.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
  • Out of sight now: the Ashgrove door.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • Out of sight now: the recipe book, the crate, the sack of flour, the wooden spoon, and the garden trowel.
You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
  • Out of sight now: the pantry.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: Alma Delacroix is dead. I met Mira Vasquez. Mira Vasquez's eyes slipped away from mine as they told me. I found out that what Mira Vasquez told me wasn't true. Mira Vasquez confessed to me.
You wake up.

> time
Day 2 of spring, year 1, 17:07 (evening).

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
  • To the southwest: the clerk (sitting), the closed door of the greengrocer's, and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the mint planter with new leaves.
  • To the south: the street phone, Alma Delacroix (lying still), and the marble bookend.

> walk to alma delacroix

You walk toward Alma Delacroix.
  • In the crate: the recipe book, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • Out of sight now: the baker, the bakery phone, the porter, and the prep bench.
  • To the southeast: the closed Ashgrove door.
  • Out of sight now: the recipe book, the crate, the bakery door, the wooden spoon, and the garden trowel.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Fischer door.
  • Out of sight now: the clerk and the guest.
You reach Alma Delacroix.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.
  • Out of sight now: the door of the greengrocer's and the Ashgrove door.

> look
You are on the street.
  • To the northwest: the closed door of the charm shop and the mint planter with new leaves.
  • You carry the silver locket.
  • To the north: the street phone.
  • To the south: Alma Delacroix (lying still) and the marble bookend.
  • To the east: the closed Delacroix door.
  • To the southeast: the closed Silverleaf door.
  • To the southwest: the closed Castillo door.
  • To the northeast: the closed Vasquez door.
  • To the west: the closed Fischer door.
  • Known from around town: Alma Delacroix.

. .  ? ? ?
Y .  ? ? ?
? T  ? ? ?
? .  ? ? ?
? .  ? ? ?
+ .  + ? ?
+ @  + ? ?
+ a* + ? ?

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
  • To the south: Marisol Silverleaf.

> wait until evening

You wait.
  • Out of sight now: Marisol Silverleaf.
  • Out of sight now: the baker and the porter.
You stop waiting. Tariq Fischer comes up to you.
  • Beside you: Tariq Fischer.

> wait until evening

You wait.
You hear a knock. Tariq Fischer knocks on the Silverleaf door.
  • Out of sight now: Tariq Fischer.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
  • Out of sight now: the baker and the porter.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
You stop waiting. Kenji Castillo comes up to you.
  • To the south: Kenji Castillo.

> wait until evening

You wait.
  • Out of sight now: Kenji Castillo.
  • Out of sight now: the baker and the porter.
You stop waiting. Mira Vasquez comes up to you.
  • To the north: Mira Vasquez.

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
I met the porter, the clerk, the guest, and Kenji Castillo. The morning passed quietly on the street. I met Ruth Ashgrove and Marisol Silverleaf. I brought the porter what they'd asked for. I met Alma Delacroix. The day passed quietly at home.

Chapter 2 — A death · Questions · The conscience caught
“The play's the thing wherein I'll catch the conscience of the king.” — Hamlet, Act 2, Scene 2

Day 2 of spring, year 1
Word came that Alma Delacroix had died. I met Mira Vasquez. Mira Vasquez's eyes slipped away from mine as they told me. I found out that what Mira Vasquez told me wasn't true. Mira Vasquez confessed to me. The day passed quietly at home.

Chapter 3 — The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 3 of spring, year 1, so far
I found the marble bookend, and it bore the mark of what had been done. The day passed quietly on the street. I named Mira Vasquez as the one who did it, and it all came out.
```
