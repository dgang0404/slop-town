# Seed 42, Honeysuckle Row: the base game alone

**Written after playing — summary and spoilers, not game output.**

The base game, with no mod. This is the same town as the two mystery printouts (same seed, people, names and past), with only the foundation: the town's routines, errands, talk, and the narrator telling the player's story after a Shakespeare play. Nobody dies.

On the first morning the player greets the porter, who would trade an old pocket mirror for a mint sprig. The mint planter is dry, so the player waters it and spends the day talking with familiar people: the clerk and the guest at their table, Kenji Kowalski (“I'd like people round here to think well of me.”), Ruth Ali in the greengrocer's, and Alma Delacroix. By early afternoon the mint has new leaves. The player picks a sprig, takes it to the porter in the bakery, gets the mirror and looks into it. They go home early, sleep, and in the morning talk at the table again. **Nothing happens on the second morning, and the book is told after Twelfth Night.**

This is one of [two runs that show the mod stacking on the base game](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-base-game.txt](scripts/town-42-base-game.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -seed 42 < docs/printouts/scripts/town-42-base-game.txt
```

```
A look at your town (seed 42)
  Present day. A working village, busy on weekdays and slow on Sundays.
  A village of 10 people on Honeysuckle Row, with the bakery, a bookshop and a greengrocer's.
  Honeysuckle Row grew up around a chapel that became a library, then a chapel again.
  The bakery has stood here for seventy years; the bookshop opened five years ago and the greengrocer's thirty-six.
  Esther Lindqvist: walking out with Nora Wong, lives at 5 Honeysuckle Row.
  Ruth Ali: the greengrocer at the greengrocer's, lives at 2 Honeysuckle Row.
  Nora Wong: the bookseller at the bookshop, walking out with Esther Lindqvist, lives at 8 Honeysuckle Row.
  You've lived here a while, and know most faces. You find yourself wondering who, in this town, you might come to love.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed door of the greengrocer's.
  • To the east: the closed painted door.
  • To the south: the open painted food basket, the porter, and the street phone.
  • To the west: the dry mint planter.
  • In the painted food basket: the carrot.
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
  examine the painted door // take a closer look
  open the painted door // open it
  knock on the painted door // knock and see who answers
  walk to the painted food basket // walk over there
  examine the painted food basket // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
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

> walk to the porter

You reach the porter. The painted door is now open.
  • Inside the bakery: the closed cupboard.
  • Beside you: the porter.
  • You notice Ruth Ali to the south, a familiar face (the greengrocer at the greengrocer's).

> hi porter

You say, “Hello.” The porter replies, “Good to see you again.”
  • You notice the baker in the bakery doorway, a familiar face.
  • To the north: the porter.
  • Ruth Ali goes out of sight.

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

You say, “Is there anything I can help you with?” The porter replies, “If you could bring me a mint sprig, I'd give you my old pocket mirror. I hardly use it.”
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
  • Outside on the street: the clerk, the guest, the mint planter, the baker, the porter, and the street phone.
  • Inside the bakery: the closed cupboard.
You enter the bakery.

> look
You are in the bakery.
  • To the east: the bakery phone.
  • To the west: the open painted door.
  • Outside on the street: the dry mint planter, the baker, and the porter.
  • To the north: the closed cupboard.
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
  examine the bakery phone // take a closer look
  examine the painted door // take a closer look
  close the painted door // close it
  knock on the painted door // knock and see who answers
  walk to the mint planter // walk over there
  examine the mint planter // take a closer look
  examine the cupboard // take a closer look
  open the cupboard // open it
  hide behind the cupboard // crouch out of sight
  walk to the baker // walk over there
  examine the baker // take a closer look
  walk to the porter // walk over there
  examine the porter // take a closer look
  examine the prep bench // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  knead the dough // work dough at the prep bench

> open the cupboard

You open the cupboard. Inside lie a recipe book, a sack of flour, and a spatula.

> go out to the street

You head outside. You reach the bakery doorway.
  • Inside the bakery: the bakery phone, the cupboard, and the prep bench.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • To the south: the open painted food basket.
  • To the southwest: the closed door of the greengrocer's.
  • In the painted food basket: the carrot.

> water the mint planter

You water the mint planter using its spout.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> tasks
What people have asked you for
  Bring the porter a mint sprig for their pocket mirror.

> walk to the clerk

You walk toward the clerk.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • Inside the bakery: the open cupboard.
You reach the clerk.
  • To the southeast: the closed Ali door.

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

You say, “What's been on your mind lately?” The clerk replies, “I'd like to know a great deal more than I do.”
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

You say, “How are you holding up?” The guest doesn't answer straight away. The baker looks preoccupied.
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
You notice Kenji Kowalski to the south, a familiar face.
You stop waiting. Kenji Kowalski comes up to you.

> look
You are on the street.
  • To the west: the clerk (sitting) and the guest (sitting).
  • To the south: the open painted food basket and Kenji Kowalski.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the damp mint planter.
  • To the north: the baker, the porter, and the street phone.
  • The baker looks preoccupied.
  • In the painted food basket: the carrot.
  • To the southeast: the closed Ali door.
  • Familiar faces: the clerk, the guest, the baker, the porter, and Kenji Kowalski.

.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  a  + ? ?
?  .  ? ? ?
?  .  ? ? ?
?  c* ? ? ?

> hi kenji kowalski

You say, “Hello.” Kenji Kowalski replies, “Good to see you again.”

> talk to kenji kowalski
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

You say, “What's been on your mind lately?” Kenji Kowalski replies, “I'd like people round here to think well of me.”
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

You say, “Is there anything I can help you with?” Kenji Kowalski replies, “Not right now, thanks.”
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
Kenji Kowalski goes out of sight.
You notice Nora Wong to the south, a familiar face (the bookseller at the bookshop).
  • Kenji Kowalski comes back into view, to the north.
You stop waiting. Kenji Kowalski comes up to you. Nora Wong draws closer.

> wait until noon

You wait.
Nora Wong goes out of sight.
Kenji Kowalski goes out of sight.
  • To the north: the baker and the porter.
  • The baker looks preoccupied.
The baker looks preoccupied.
It is around noon now.

> walk to the mint planter

You walk toward the mint planter.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • To the northeast: the open painted door.
  • Inside the bakery: the open cupboard.
  • In the bakery doorway: the baker and the porter.
  • The baker looks preoccupied.
You reach the mint planter.
  • Inside the bakery: the bakery phone and the prep bench.
  • Beside you: the baker and the porter.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> go into the greengrocer's

You walk toward the greengrocer's.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • Inside the bakery: the open cupboard.
  • To the southeast: the closed Ali door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Vasquez door.
You go into the greengrocer's.
  • Beside you: Ruth Ali.

> look
You are in the greengrocer's.
  • Beside you: Ruth Ali.
  • Familiar face: Ruth Ali (the greengrocer at the greengrocer's).

? #  # ? ?
# @a . . #
# .  . . #
? #  # # ?

> hi ruth ali

You say, “Hello.” Ruth Ali replies, “Good to see you again.”

> talk to ruth ali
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

You say, “What's been on your mind lately?” Ruth Ali replies, “I keep thinking of the day Alma Delacroix brought me what I'd asked for.” Ruth Ali has a small smile at the corners of their mouth.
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

You say, “Is there anything I can help you with?” Ruth Ali replies, “Not right now, thanks.”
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

You say, “How are you holding up?” Ruth Ali replies, “Doing all right, thank you.”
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
  • To the northwest: the clerk (sitting), the guest (sitting), and the damp mint planter.
  • To the south: the open painted food basket.
  • To the southwest: the closed door of the bookshop.
  • To the west: the closed door of the greengrocer's.
  • To the north: the baker, the porter, and the street phone.
  • In the painted food basket: the carrot.
  • To the east: the closed Ali door.
  • To the southeast: the closed Vasquez door.

> wait until afternoon

You wait.
It is afternoon now.

> time
Day 1 of spring, year 1, 13:00 (afternoon).

> walk to the mint planter

You walk toward the mint planter.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • To the northeast: the open painted door.
  • Inside the bakery: the open cupboard.
  • To the north: the baker and the porter.
You reach the mint planter.
  • Inside the bakery: the bakery phone and the prep bench.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> wait an hour

You wait.
The mint planter is now putting out new leaves.
  • Inside the bakery: the baker and the porter.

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
  walk to the bakery phone // walk over there
  examine the bakery phone // take a closer look
  walk to the clerk // walk over there
  examine the clerk // take a closer look
  examine the painted door // take a closer look
  close the painted door // close it
  knock on the painted door // knock and see who answers
  walk to the painted food basket // walk over there
  examine the painted food basket // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
  walk to the door of the greengrocer's // walk over there
  examine the door of the greengrocer's // take a closer look
  examine the mint planter // take a closer look
  harvest the mint planter // pick what has grown
  walk to the baker // walk over there
  examine the baker // take a closer look
  walk to the porter // walk over there
  examine the porter // take a closer look
  walk to the prep bench // walk over there
  examine the prep bench // take a closer look
  walk to the carrot // walk over there
  examine the carrot // take a closer look
  examine the street phone // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening

> harvest the mint planter

You harvest a mint sprig from the mint planter. The mint planter is now cut back to short stems.

> go into the bakery

You walk toward the bakery. You reach the bakery doorway.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the open cupboard.
You enter the bakery.

> give the mint sprig to the porter

You give the mint sprig to the porter. The porter smiles and hands you the pocket mirror. You carry the pocket mirror. The porter's eyes have brightened.

> tasks
Nobody is waiting on you for anything now.
What you've done for people
  Brought the porter a mint sprig for their pocket mirror.

> look in the mirror

You spend a minute looking yourself over in the pocket mirror. Strength: 6 of 10. Intellect: 6 of 10. Charm: 6 of 10. Coordination: 6 of 10. Perception: 6 of 10. Personality: outgoing 5, curious 5, careful 5, warm 5, nerves 5 (out of 10). Emotional endurance: 8 of 10, with 0 spent. Feelings: embarrassed 0, irritated 0, pleased 0 (out of 3). Mood: +0 (from -3 to +3).

> look
You are in the bakery.
  • To the east: the bakery phone.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • To the west: the open painted door.
  • You carry the pocket mirror.
  • Outside on the street: the mint planter with clipped stems.
  • To the north: the open cupboard.
  • Beside you: the baker, the porter, and the prep bench.
  • The porter's eyes have brightened.
  • Familiar faces: the baker and the porter.

. ? # **c* .
y . / @aa* T
. ? # .    .
? ? ? .    .
? ? ? #    #
? ? ? ?    ?
? ? ? ?    ?
? ? ? ?    ?

> talk to the porter
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I saw your eyes brighten.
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
  • Inside the bakery: the bakery phone, the cupboard, the baker, the porter, and the prep bench.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • To the south: the open painted food basket.
  • To the southwest: the closed door of the greengrocer's.
  • In the painted food basket: the carrot.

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

You say, “What's been on your mind lately?” Alma Delacroix replies, “I'd like to know a great deal more than I do.”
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
  • You notice Esther Lindqvist to the south, a familiar face (walking out with Nora Wong).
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
Esther Lindqvist goes out of sight.
Ruth Ali comes back into view, to the south.
Ruth Ali goes out of sight.
You stop waiting. Alma Delacroix comes up to you.
  • Inside the bakery: the baker and the porter.
  • In the bakery doorway: Alma Delacroix.

> wait until evening

You wait.
Alma Delacroix goes out of sight.
You notice Wei Vasquez to the south, a familiar face.
You stop waiting. Wei Vasquez comes up to you.

> wait until evening

You wait.
It is evening now.
  • Nora Wong comes back into view, to the south.
  • Inside the bakery: Wei Vasquez.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: The morning passed quietly on the street. The day passed quietly on the street. I brought the porter what they'd asked for.

> wait until late evening

You stop waiting. Wei Vasquez comes up to you.
  • In the bakery doorway: the baker, the porter, and Wei Vasquez.
  • Nora Wong moves farther away.

> time
Day 1 of spring, year 1, 17:01 (evening).

> go home

You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> look
You are in your living room.
You carry the pocket mirror.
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
Looking back on the day: The morning passed quietly on the street. The day passed quietly on the street. I brought the porter what they'd asked for.
You wake up.

> time
Day 2 of spring, year 1, 1:07 (night).

> wait until morning

You wait.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed door of the greengrocer's.
  • To the east: the open painted door.
  • To the south: the open painted food basket and the street phone.
  • To the west: the mint planter with new leaves.
  • In the bakery doorway: the baker and the porter.
  • In the painted food basket: the carrot.

> look
You are on the street.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed door of the greengrocer's.
  • To the east: the open painted door.
  • To the south: the open painted food basket and the street phone.
  • You carry the pocket mirror.
  • To the west: the mint planter with new leaves.
  • In the bakery doorway: the baker and the porter.
  • In the painted food basket: the carrot.
  • Familiar faces: the clerk, the guest, the baker, and the porter.

.  .  #   ? .
Y  @  /aa * T
.  T  #   ? .
aa .  ?   ? ?
+  .  ?   ? ?
?  .  ?   ? ?
?  .  ?   ? ?
?  c* ?   ? ?

> walk to the clerk

You walk toward the clerk.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • Inside the bakery: the open cupboard.
You reach the clerk.
  • To the southeast: the closed Ali door.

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

You say, “Is there anything I can help you with?” The clerk replies, “Not right now, thanks.”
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

> story
Nothing much has happened today.

> book
The Book of a Life
A stranger's days in a village of 10 on Honeysuckle Row, after Twelfth Night.

Chapter 1 — A stranger in town
“If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1

Day 1 of spring, year 1
The morning passed quietly on the street. The day passed quietly on the street. I brought the porter what they'd asked for. The day passed quietly at home.
```
