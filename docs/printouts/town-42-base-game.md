# Seed 42, Honeysuckle Row: the base game alone

**Written after playing — summary and spoilers, not game output.**

The base game, with no mod. It uses the same seed as the two mystery printouts, with only the foundation: the town's routines, errands, talk, and the narrator telling the player's story after a Shakespeare play. Nobody dies.

On the first morning the player, Oskar Novak, greets the porter and waters the dry mint planter. At the table the clerk says he heard the baker check in on the porter, who said she was having a hard time. The clerk then offers an old pocket mirror in exchange for a mint sprig. While the leaves grow, the player passes the clerk's news to Lina Rossi and to Luis Moreau in the greengrocer's, and tells Imani Kowalski about the clerk's smile. By early afternoon the mint has new leaves. The player picks a sprig, brings it back to the clerk, gets the mirror and looks into it. They go home in the late evening, sleep, and in the morning talk at the table again. **Nothing happens on the second morning, and the book is told after As You Like It.**

From version 216 small talk keeps the player's own words, so “hi porter” says “Hi.” and “what's up, porter?” asks “What's up?”, and a question is told as “You ask”; replies come in the speaker's voice, so the outgoing clerk greets with “Well, look who it is!”. Content version 194 replaced this run's earlier cast. Kenji Kowalski, Ruth Ali and Alma Delacroix no longer exist in seed 42, so the script now speaks to Lina Rossi, Luis Moreau and Imani Kowalski. The mystery and magic printouts were played with the earlier cast and have not been replayed. From version 210 the clerk and the guest show as “(at the table)”, so the group can be found from the scene. From version 204 the actions list includes “search”, looking around a room for smaller details (not used here). From version 202 anyone can offer a worker on shift a hand, so talking with the porter on the first morning ends with “Could I lend a hand with the work?” (not taken here). From version 198 the house is furnished: an armchair and a picture in the living room, a lamp by the bed. From version 195 the book agrees with the opening. The player has lived here a while, so it is “A neighbour's days” and its first chapter is “A familiar town”.

This is one of [two runs that show the mod stacking on the base game](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-base-game.txt](scripts/town-42-base-game.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -seed 42 < docs/printouts/scripts/town-42-base-game.txt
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
  search // look around the room for small things

> walk to the porter

You reach the porter. The painted door is now open.
  • Inside the bakery: the closed cupboard.
  • Beside you: the porter.
  • You notice Luis Moreau to the south, a familiar face (the greengrocer at the greengrocer's).

> hi porter

You say, “Hi.” The porter replies, “Good to see you again.”
  • You notice the baker in the bakery doorway, a familiar face.
  • To the north: the porter.
  • Luis Moreau goes out of sight.

> what's up, porter?

You ask, “What's up?” The porter replies, “Nothing comes to mind.”
  • To the north: the baker.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Have you had a chance to talk with anyone lately?
  6. What have you heard from other people?
  7. What sounds have you heard lately?
  8. Where can I write to you?
  9. You can write to me at Box 1, Town Post.
  10. What number can I reach you on?
  11. You can reach me on 101 at the street phone.
  12. Could I lend a hand with the work?
Enter a number, or type cancel or another command to move on.

> 4

You ask, “Is there anything I can help you with?” The porter replies, “Not right now, thanks.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Have you had a chance to talk with anyone lately?
  6. What have you heard from other people?
  7. What sounds have you heard lately?
  8. Where can I write to you?
  9. You can write to me at Box 1, Town Post.
  10. What number can I reach you on?
  11. You can reach me on 101 at the street phone.
  12. Could I lend a hand with the work?
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” The porter replies, “Doing all right, thank you.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I checked in on you. You said you felt fine.
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. Where can I write to you?
  10. What number can I reach you on?
  11. You can write to me at Box 1, Town Post.
  12. Could I lend a hand with the work?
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
  search // look around the room for small things
  knead the dough // work dough at the prep bench

> open the cupboard

You open the cupboard. Inside lie a recipe book, a sack of flour, and a spatula.

> go out to the street

You head outside. You reach the bakery doorway.
  • Inside the bakery: the bakery phone, the cupboard, and the prep bench.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • Outside on the street: the clerk (at the table), the guest (at the table), and the street phone.
  • To the south: the open painted food basket.
  • To the southwest: the closed door of the greengrocer's.
  • In the painted food basket: the carrot.

> water the mint planter

You water the mint planter using its spout.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> tasks
Nobody has asked you for anything.

> walk to the clerk

You walk toward the clerk.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • Inside the bakery: the open cupboard.
You reach the clerk.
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

> hi clerk

You say, “Hi.” The clerk replies, “Well, look who it is! Good to see you again.”

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. So you heard the baker check in on the porter?
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You ask, “Is there anything I can help you with?” The clerk replies, “If you could bring me a mint sprig, I'd give you my old pocket mirror. I hardly use it.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. So you heard the baker check in on the porter?
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> hi guest

You say, “Hi.” The guest replies, “Good to see you again.”

> talk to the guest
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” The guest doesn't answer straight away.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You ask, “Is there anything I can help you with?” The guest replies, “Not right now, thanks.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> wait until noon

You wait.
You notice Lina Rossi to the south, a familiar face.
You stop waiting. Lina Rossi comes up to you.

> look
You are on the street.
  • To the west: the clerk (at the table) and the guest (at the table).
  • To the south: the open painted food basket and Lina Rossi.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the damp mint planter.
  • In the painted food basket: the carrot.
  • To the north: the street phone.
  • To the southeast: the closed Moreau door at number 2.
  • Familiar faces: the clerk, the guest, and Lina Rossi.

.  .  # ? ?
y  .  ? ? ?
.  T  # ? ?
aa @  # ? ?
+  a  + ? ?
?  .  ? ? ?
?  .  ? ? ?
?  c* ? ? ?

> hi lina rossi

You say, “Hi.” Lina Rossi replies, “Good to see you again.”

> talk to lina rossi
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 5

You say, “The clerk told me he heard the baker check in on the porter. She said she was having a hard time.” Lina Rossi replies, “Thanks for telling me.” You feel a small glow of pleasure. You're in good spirits.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You ask, “Is there anything I can help you with?” Lina Rossi replies, “Not right now, thanks.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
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
You notice Kenji Moreau to the south, a familiar face (walking out with Julia Achterberg, a man).
Kenji Moreau goes out of sight.
Lina Rossi goes out of sight.
You notice Julia Achterberg to the south, a familiar face (the bookseller at the bookshop).
Julia Achterberg goes out of sight.
Lina Rossi comes back into view, to the north.
You stop waiting. Lina Rossi comes up to you.
  • Kenji Moreau comes back into view, to the south.

> wait until noon

You wait.
Kenji Moreau goes out of sight.
Lina Rossi goes out of sight.
  • To the north: the baker and the porter.
  • The baker is smiling.
It is around noon now.

> walk to the mint planter

You walk toward the mint planter.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • To the northeast: the open painted door.
  • Inside the bakery: the open cupboard.
  • In the bakery doorway: the baker and the porter.
You reach the mint planter.
  • Inside the bakery: the bakery phone and the prep bench.
  • Beside you: the baker and the porter.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> go into the greengrocer's

You walk toward the greengrocer's.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • Inside the bakery: the open cupboard.
  • To the southeast: the closed Moreau door at number 2.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Osei door.
You go into the greengrocer's.
  • To the east: the shelf.
  • Beside you: Luis Moreau.

> look
You are in the greengrocer's.
You're in good spirits.
  • To the east: the shelf.
  • Beside you: Luis Moreau.
  • Familiar face: Luis Moreau (the greengrocer at the greengrocer's).

? #  # ? ?
# @a * . #
# .  . . #
? #  # # ?

> hi luis moreau

You say, “Hi.” Luis Moreau replies, “Good to see you again.”

> talk to luis moreau
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 5

You say, “The clerk told me he heard the baker check in on the porter. She said she was having a hard time.” Luis Moreau replies, “Thanks for telling me.” You feel a small glow of pleasure.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You ask, “Is there anything I can help you with?” Luis Moreau replies, “Not right now, thanks.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” Luis Moreau replies, “Doing all right, thank you.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I checked in on you. You said you felt fine.
  6. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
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
  • To the northwest: the clerk (at the table), the guest (at the table), and the mint planter with new leaves.
  • To the south: the open painted food basket.
  • To the southwest: the closed door of the bookshop.
  • To the west: the closed door of the greengrocer's.
  • To the north: the baker, the porter, and the street phone.
  • In the painted food basket: the carrot.
  • To the east: the closed Moreau door at number 2.
  • To the southeast: the closed Osei door.

> wait until afternoon

You wait.
You stop waiting. Caspian Osei comes up to you.
  • Familiar face: Caspian Osei.

> time
Day 1 of spring, year 1, 12:35 (around noon).

> walk to the mint planter

You walk toward the mint planter.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • To the northeast: the open painted door.
  • Inside the bakery: the open cupboard.
You reach the mint planter.
  • Inside the bakery: the bakery phone, the baker, the porter, and the prep bench.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.
  • Beside you: Caspian Osei.

> wait an hour

You wait.
You stop waiting. Caspian Osei comes up to you.
  • Beside you: the baker and the porter.
  • In the bakery doorway: Caspian Osei.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.
  • Beside you: Caspian Osei.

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
  examine the baker // take a closer look
  greet the baker // say hello
  talk to the baker // choose something to say
  give my number to the baker // let them phone you
  examine the porter // take a closer look
  greet the porter // say hello
  talk to the porter // choose something to say
  give my number to the porter // let them phone you
  walk to the prep bench // walk over there
  examine the prep bench // take a closer look
  walk to the carrot // walk over there
  examine the carrot // take a closer look
  examine the street phone // take a closer look
  examine Caspian Osei // take a closer look
  greet Caspian Osei // say hello
  talk to Caspian Osei // choose something to say
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> harvest the mint planter

You harvest a mint sprig from the mint planter. The mint planter is now cut back to short stems.
  • To the south: Caspian Osei.

> walk to the clerk

You walk toward the clerk.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • Inside the bakery: the open cupboard.
You reach the clerk.
  • To the southeast: the closed Moreau door at number 2.

> give the mint sprig to the clerk

You give the mint sprig to the clerk. The clerk smiles and hands you the pocket mirror. You carry the pocket mirror. Caspian Osei moves farther away.

> tasks
Nobody is waiting on you for anything now.
What you've done for people
  Brought the clerk a mint sprig for their pocket mirror.

> look in the mirror

You spend a minute looking yourself over in the pocket mirror. Strength: 2 of 10. Intellect: 4 of 10. Charm: 8 of 10. Coordination: 6 of 10. Perception: 4 of 10. Personality: outgoing 9, curious 6, careful 5, warm 6, nerves 2 (out of 10). Emotional endurance: 3 of 10, with 0 spent. Feelings: embarrassed 0, irritated 0, pleased 0 (out of 3). Mood: +2 (from -3 to +3).
  • Caspian Osei goes out of sight.

> look
You are on the street.
You're in good spirits.
  • To the west: the clerk (at the table) and the guest (at the table).
  • The clerk is smiling.
  • To the south: the open painted food basket.
  • You carry the pocket mirror.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the mint planter with clipped stems.
  • To the north: the baker, the porter, and the street phone.
  • In the painted food basket: the carrot.
  • To the southeast: the closed Moreau door at number 2.
  • Familiar faces: the clerk, the guest, the baker, and the porter.

.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  .  + ? ?
?  .  ? ? ?
?  .  ? ? ?
?  c* ? ? ?

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw you smile.
  6. I checked in on Luis Moreau. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” The clerk doesn't answer straight away.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw you smile.
  6. I checked in on Luis Moreau. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until evening

You notice Imani Kowalski to the south, a familiar face.
You stop waiting. Imani Kowalski comes up to you.

> hi imani kowalski

You say, “Hi.” Imani Kowalski replies, “Good to see you again.”

> talk to imani kowalski
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw the clerk smile.
  6. I checked in on Luis Moreau. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 5

You say, “I saw the clerk smile.” Imani Kowalski replies, “Thanks for telling me.” You feel a small glow of pleasure.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw the clerk smile.
  6. I checked in on Luis Moreau. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You ask, “Is there anything I can help you with?” Imani Kowalski replies, “Not right now, thanks.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw the clerk smile.
  6. I checked in on Luis Moreau. They said they felt fine.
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
Imani Kowalski goes out of sight.
Imani Kowalski comes back into view, to the north.
You stop waiting. Imani Kowalski comes up to you.

> wait until evening

You wait.
Imani Kowalski goes out of sight.
  • To the north: the baker and the porter.
You stop waiting. Luis Moreau comes up to you.

> wait until evening

Luis Moreau goes out of sight.
It is evening now.
  • Julia Achterberg comes back into view, to the south.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: The morning passed pleasantly on the street. I brought the clerk what he'd asked for. The afternoon passed pleasantly on the street.

> wait until late evening

You wait.
  • To the north: the baker and the porter.
Julia Achterberg goes out of sight.
It is late evening now. The mint planter is now putting out new leaves.

> time
Day 1 of spring, year 1, 20:00 (late evening).

> go home

You head home.
  • In the cupboard: the recipe book, the sack of flour, and the spatula.
  • To the northeast: the open painted door.
  • Inside the bakery: the open cupboard.
  • Inside the bakery: the bakery phone, the baker (sitting), the porter (sitting), and the prep bench.
You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> look
You are in your living room.
You're in good spirits.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You carry the pocket mirror.
  • You see the closed wardrobe in your bedroom.

@ . . . C
. . # ? ?
* * # ? ?
C . ? ? ?

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
  • To the southeast: the lamp.
You lie down and go to sleep.
Looking back on the day: The morning passed pleasantly on the street. I brought the clerk what he'd asked for. The day passed pleasantly on the street.
You wake up.

> time
Day 2 of spring, year 1, 4:08 (night).

> wait until morning

You wait.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed door of the greengrocer's.
  • To the east: the open painted door.
  • To the south: the open painted food basket and the street phone.
  • To the west: the mint planter with new leaves.
  • In the bakery doorway: the baker and the porter.
  • The baker is smiling.
  • In the painted food basket: the carrot.

> look
You are on the street.
You're in good spirits.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed door of the greengrocer's.
  • To the east: the open painted door.
  • To the south: the open painted food basket and the street phone.
  • You carry the pocket mirror.
  • To the west: the mint planter with new leaves.
  • In the bakery doorway: the baker and the porter.
  • The baker is smiling.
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

> 3

You ask the table, “What have you heard from other people?” The clerk talks over you, and nobody hears your question. You want to cut in.

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw you smile.
  6. I checked in on Luis Moreau. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 4

You ask, “Is there anything I can help you with?” The clerk replies, “Not any more. Thank you again for the mint sprig.” You feel a small glow of pleasure.
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw you smile.
  6. I checked in on Luis Moreau. They said they felt fine.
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
A neighbour's days in a village of 10 on Honeysuckle Row, after As You Like It.

Chapter 1 — A familiar town
“All the world's a stage, and all the men and women merely players.” — As You Like It, Act 2, Scene 7

Day 1 of spring, year 1
The morning passed pleasantly on the street. I brought the clerk what he'd asked for. The day passed pleasantly at home.
```
