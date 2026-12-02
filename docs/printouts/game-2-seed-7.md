# Game 2: seed 7, Willowbank Street

A false lead: a player waters the mint, asks around, and sleeps through the murder. In the morning they wrongly accuse Otto Mossgrove. They then knock on Percy Buttonsworth's door, and Percy steps out to see who it is. His alibi names Otto, who denies it. The player is let into Percy's home, finds the rolling pin with a smear of flour and a dent, and names him. **Solved, after one wrong guess.**

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. The player's commands are in [scripts/game-2.txt](scripts/game-2.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -second-table -town village -mod murder-mystery -seed 7 < docs/printouts/scripts/game-2.txt
```

`-echo` prints each typed command, so the output reads as a transcript. Without it, a player at the keyboard sees the same thing with their own typing in place of the `>` lines.

```
A look at your town (seed 7)
  A village of 10 people on Willowbank Street, with the bakery and a sweet shop.
  Two years before the story, in summer: the household of Alder Briarwell moves into 2 Willowbank Street.
  The year before the story, in summer: Otto Mossgrove and Alder Briarwell quarrel.
  The year before the story, in autumn: Percy Buttonsworth helps Alder Briarwell.
  Alder Briarwell: married to Odette Briarwell, lives at 2 Willowbank Street.
  Odette Briarwell: married to Alder Briarwell, lives at 2 Willowbank Street.
  Percy Buttonsworth: lives at 4 Willowbank Street.
  You've just arrived in town, and nobody here knows you yet. You find yourself wondering who, in this town, you might come to love.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
You see the clerk sitting to the southwest.
You see the closed bakery door to the east.
You see the guest sitting to the southwest.
You see the dry mint planter to the west.
You see the porter to the south.
You know the porter from around town.
You see the street phone to the south.
You see the closed door of number 1 to the southwest.
.  . # ? ?
y  @ + ? ?
.  T # ? ?
aa a ? ? ?
+  . ? ? ?
?  . ? ? ?
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> help
Type a direction to walk, wait to spend a turn here, wait 30 or wait an hour to wait longer, wait until noon on the minute clock, or rest to sit down when available. Use walk to NAME to approach a visible destination, or enter the bakery once its door is open. Use go into the bakery or go out to the street to walk there in one command, opening the door on the way. Go home to walk back to your house, apartment, van or basement, and go out to come back. Type places to list where you've been, and on easy and medium use travel to PLACE to fast travel to its entrance from anywhere. At home, sleep beside your bed for eight hours. Use examine NAME in a new practice bakery to spend a turn looking closely. Use open NAME, close NAME, take NAME, drop NAME, or put ITEM in CONTAINER. In a new practice bakery, try discreetly take NAME for a careful pickup or listen to spend a turn listening. Use water NAME at a planter and harvest NAME once it grows new leaves. Use knock on NAME at a door. Use hide behind NAME beside cover and come out to stand up again. Use introduce yourself to NAME or talk to NAME when someone is nearby, or talk to the table beside a table of people. Ask someone if you can help them, give ITEM to NAME to hand over something you carry, and type tasks to list what people have asked you for. Use ITEM to use something you carry, such as a compass, or look in a mirror. Use read NAME to read something you carry, such as a book. In a mystery, once the body is found, accuse NAME on the street or at home with WEAPON, face to face. Short names work. Use it for the last object you acted on. On easy and medium, n, s, e and w walk and l looks; from hard up, type every command in full unless you started on a kinda level, such as kinda-hard. Type actions for choices here, look for the current scene, calendar or time for today's date and, on the minute clock, the time of day, journal to read your memories, story for your day so far in a few lines, book for your whole story as a book, export book to save a copy, or quit to leave. Use write to NAME: MESSAGE to post a letter to a shared address, or choose a ready-written note with the arrows. Use read letter to open your oldest unread envelope. At a working phone, use call NAME or call NUMBER after someone shares their number. Use journal people to recall the people you have met. Add a name to read one entry. Use journal accounts to recall who told you about a sight or sound, or journal leads to see which witnesses you could ask. Use journal discoveries for first sightings or journal last seen for the latest. Add a name to search either list. Use export journal for a text copy or export illustrated journal for a book you can open in a browser. Choose narration brief or narration story to change how turns read. Type difficulty to see how saving works. On easy and medium, save as NAME keeps a copy of this save to go back to later, and saves lists your copies.
In this town, kick back means wait, hi NAME introduces you, and seen anything, NAME? asks what someone has seen.

> look
You are on the street.
You see the clerk sitting to the southwest.
You see the closed bakery door to the east.
You see the guest sitting to the southwest.
You see the dry mint planter to the west.
You see the porter to the south.
You know the porter from around town.
You see the street phone to the south.
You see the closed door of number 1 to the southwest.
.  . # ? ?
y  @ + ? ?
.  T # ? ?
aa a ? ? ?
+  . ? ? ?
?  . ? ? ?

> walk to the porter

You reach the porter. You see the closed crate inside the bakery. The bakery door is now open. The porter is now here.

> talk to the porter
What do you say? Enter a number, or type cancel or another command to move on.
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

> 4

You say, “Is there anything I can help you with?” The porter replies, “Not right now, thanks.” You see the baker in the bakery doorway. You know the baker from around town. The porter is now to the north.
What do you say? Enter a number, or type cancel or another command to move on.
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

> 2

You say, “How are you holding up?” The porter replies, “Doing all right, thank you.” The baker is now to the north.
What do you say? Enter a number, or type cancel or another command to move on.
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

> walk to the mint planter

You reach the mint planter. You see the bakery phone inside the bakery. You lose sight of the crate.

> water the mint planter

You water the mint planter using its spout.

> go into the bakery

You walk toward the bakery. You reach the bakery doorway. The baker is outside on the street. The clerk is outside on the street. You see the closed crate inside the bakery. The guest is outside on the street. The mint planter is outside on the street. The porter is outside on the street. The street phone is outside on the street. You lose sight of the door of number 1.
You enter the bakery. You lose sight of the clerk. You lose sight of the guest. You lose sight of the street phone.

> walk to the baker

You reach the baker. The bakery phone is inside the bakery. You see the clerk sitting outside on the street. The crate is inside the bakery. You see the guest sitting outside on the street. You see the street phone outside on the street.

> talk to the baker
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. How's the bread today?
  6. I checked in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> 6

You say, “I checked in on the porter. They said they felt fine.” The baker replies, “Thanks for telling me.” You feel a small glow of pleasure.
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. How's the bread today?
  6. I checked in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> 5

You say, “How's the bread today?” The baker replies, “I haven't baked today's batch yet.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. How's the bread today?
  6. I checked in on the porter. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> kick back an hour

You wait.
The baker is smiling.
The baker is now inside the bakery. The porter is now inside the bakery.

> go out to the street

You step out onto the street. You see the closed door of number 1 to the southwest. You lose sight of the crate.

> walk to the clerk

You walk toward the clerk. You see the closed crate inside the bakery. You lose sight of the baker. You lose sight of the bakery phone. You lose sight of the porter.
You reach the clerk. You see the closed door of number 2 to the southeast. You lose sight of the crate. You lose sight of the bakery door.

> talk to the table
What do you say? Enter a number, or type cancel or another command to move on.
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?

> 1

You ask the table, “Have you had a chance to talk with anyone lately?” The guest replies, “I asked the clerk whether we should come back after closing.”

> wait until afternoon

You wait.
You see the baker to the north. You see the porter to the north. You know the porter from around town.
You stop waiting. You see Otto Mossgrove to the south.

> wait until evening

You wait.
You lose sight of Otto Mossgrove.
You lose sight of the baker. You lose sight of the porter.
You see the baker to the north. You see the porter to the north.
You stop waiting. You see Rupert Briarwell to the south.

> time
Day 1 of spring, year 1, around noon.

> look
You are on the street.
You see the baker to the north.
You know the baker from around town.
You see the clerk sitting to the west.
You see the guest sitting to the west.
You see the damp mint planter to the northwest.
You see the porter to the north.
You know the porter from around town.
You see the street phone to the north.
You see the closed door of number 2 to the southeast.
You see Rupert Briarwell to the south.
You see the closed door of number 1 to the southwest.
.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  a  + ? ?
?  .  ? ? ?

> wait until late evening

You wait.
You lose sight of Rupert Briarwell.
You lose sight of the baker. You lose sight of the porter.
You stop waiting. The mint planter is now putting out new leaves. You see Rupert Briarwell to the north.

> time
Day 1 of spring, year 1, around noon.

> look
You are on the street.
You see the clerk sitting to the west.
You see the guest sitting to the west.
You see the mint planter with new leaves to the northwest.
You see the street phone to the north.
You see the closed door of number 2 to the southeast.
You see Rupert Briarwell to the north.
You see the closed door of number 1 to the southwest.
.  . # ? ?
Y  a ? ? ?
.  T # ? ?
aa @ # ? ?
+  . + ? ?
?  . ? ? ?

> go home

You head home. You see the closed crate inside the bakery. You see the open bakery door to the northeast. Rupert Briarwell is now here. You lose sight of the door of number 2.
You see the baker inside the bakery. You see the bakery phone inside the bakery. You see the porter inside the bakery. Rupert Briarwell is now to the south. You lose sight of the crate.
You head home to your apartment. You are in your apartment. You see the bed to the east. You see the closed cupboard to the southeast.

> walk to the bed

You reach the bed.

> sleep

You lie down and go to sleep.
Looking back on the day: The day passed quietly on the street.
You wake up.

> time
Day 1 of spring, year 1, late evening.

> go out

You go out onto the street. You see the baker sitting inside the bakery. You see the bakery phone inside the bakery. You see the clerk sitting to the southwest. You see the open bakery door to the east. You see the guest sitting to the southwest. You see the mint planter with new leaves to the west. You see the porter sitting inside the bakery. You see the street phone to the south. You see Alder Briarwell lying still to the south. You see the closed door of number 1 to the southwest.

> wait until morning

You wait.
Word spreads along the street like a chill: Alder Briarwell has been found in the street at the far end of Willowbank Street, lying still.
It is morning now. The baker is now standing. The porter is now standing.

> wait until morning
It is already morning.

> time
Day 2 of spring, year 1, morning.

> walk to the clerk

You walk toward the clerk. The baker is in the bakery doorway. You see the closed crate inside the bakery. The porter is in the bakery doorway. You lose sight of the bakery phone.
You reach the clerk. You see the closed door of number 2 to the southeast. You lose sight of the baker. You lose sight of the crate. You lose sight of the bakery door. You lose sight of the porter.

> talk to the table
What do you say? Enter a number, or type cancel or another command to move on.
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?

> cancel
Cancelled.

> talk to the clerk
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I saw the porter walk along the street.
  7. I saw the baker walk along the street.
  8. I checked in on the porter. They said they felt fine.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> 4

You say, “What did you see last night?” The clerk replies, “At 19:07, I saw Alder Briarwell walk along the street.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. You saw Alder Briarwell walk along the street?
  7. I saw the porter walk along the street.
  8. I saw the baker walk along the street.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> talk to the guest
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. The clerk told me they saw Alder Briarwell walk along the street.
  7. I saw the porter walk along the street.
  8. I saw the baker walk along the street.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> 4

You say, “What did you see last night?” The guest replies, “At 19:07, I saw Alder Briarwell walk along the street.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. You saw Alder Briarwell walk along the street?
  7. The clerk told me they saw Alder Briarwell walk along the street.
  8. I saw the porter walk along the street.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> kick back an hour

You wait.
You stop waiting. You see Percy Buttonsworth to the south.

> kick back an hour

You wait.
You lose sight of Percy Buttonsworth.
You see the baker to the north. You see the porter to the north.
You stop waiting. You see Percy Buttonsworth to the north.

> kick back an hour

You wait.
You lose sight of Percy Buttonsworth.
You stop waiting. You see Otto Mossgrove to the south.

> hi otto mossgrove

You introduce yourself to Otto Mossgrove.

> talk to otto mossgrove
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. The guest told me they saw Alder Briarwell walk along the street.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 4

You say, “What did you see last night?” Otto Mossgrove replies, “I didn't see or hear anything out of the way last night.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. The guest told me they saw Alder Briarwell walk along the street.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 2

You say, “How are you holding up?” Otto Mossgrove replies, “Doing all right, thank you.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I checked in on you. You said you felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> accuse otto mossgrove on the street with the flat iron

You tell Otto Mossgrove, “It was you, on the street, with the flat iron.” Otto Mossgrove stares at you, hurt and astonished. Whoever did this is still out there.

> look
You are on the street.
You see the baker to the north.
You know the baker from around town.
You see the clerk sitting to the west.
You see the guest sitting to the west.
You see the mint planter with new leaves to the northwest.
You see the porter to the north.
You know the porter from around town.
You see the street phone to the north.
You see Alder Briarwell lying still to the south.
You see the closed door of number 2 to the southeast.
You see Otto Mossgrove to the south.
You see the closed door of number 1 to the southwest.
.  .  # ? ?
Y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  a  + ? ?
?  a  ? ? ?

> kick back an hour

You wait.
You lose sight of Otto Mossgrove.
You lose sight of the baker. You lose sight of the porter.

> kick back an hour

You wait.
You see the baker to the north. You see the porter to the north.

> kick back an hour

You wait.
You lose sight of the baker. You lose sight of the porter.

> walk to the door of number 2

You reach the door of number 2. You see the closed door of the sweet shop to the southwest. You see the closed door of number 4 to the southeast.

> look
You are on the street.
You see the clerk sitting to the northwest.
You see the guest sitting to the northwest.
You see the mint planter with new leaves to the northwest.
You see the street phone to the north.
You see the closed door of the sweet shop to the southwest.
You see Alder Briarwell lying still to the south.
You see the closed door of number 2 to the east.
You see the closed door of number 4 to the southeast.
You see the closed door of number 1 to the west.
.  . ? ? ?
Y  . ? ? ?
.  T ? ? ?
aa . # ? ?
+  @ + ? ?
+  a + ? ?

> walk to the door of number 4

You reach the door of number 4. You lose sight of the clerk. You lose sight of the guest.

> knock on the door of number 4

You knock on the door of number 4. Percy Buttonsworth opens the door and steps out to see who it is. You see Percy Buttonsworth here.

> hi percy buttonsworth

You introduce yourself to Percy Buttonsworth.

> talk to percy buttonsworth
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I checked in on Otto Mossgrove. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 4

You say, “What did you see last night?” Percy Buttonsworth replies, “I was at home all evening. Ask Otto Mossgrove. They saw me there.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I checked in on Otto Mossgrove. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> go into the sweet shop

You go into the sweet shop. You see Otto Mossgrove here. You see the garden trowel here.

> look
You are in the sweet shop.
You see Otto Mossgrove here.
You see the garden trowel here.
? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> talk to otto mossgrove
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. Percy Buttonsworth said you saw them at home last evening. Is that right?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 6

You say, “Percy Buttonsworth said you saw them at home last evening. Is that right?” Otto Mossgrove replies, “I don't remember seeing that.” You feel low.
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I checked in on you. You said you felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> examine the garden trowel

You find the garden trowel on the ground here.

> go out to the street

You go out onto the street. You see the mint planter with new leaves to the northwest. You see the street phone to the north. You see the closed door of the sweet shop to the west. You see Alder Briarwell lying still here. You see the closed door of number 2 to the northeast. You see Percy Buttonsworth here. You see the closed door of number 4 to the east. You see the closed door of number 1 to the northwest.

> walk to the door of number 4
You are already within reach of the door of number 4.

> knock on the door of number 4

You knock on the door of number 4. You lose sight of Percy Buttonsworth.

> look
You are on the street.
You feel low.
You see the mint planter with new leaves to the northwest.
You see the street phone to the north.
You see the closed door of the sweet shop to the west.
You see Alder Briarwell lying still here.
You see the closed door of number 2 to the northeast.
You see the closed door of number 4 to the east.
You see the closed door of number 1 to the northwest.
. .  ? ? ?
Y .  ? ? ?
. T  ? ? ?
? .  ? ? ?
+ .  + ? ?
+ @a + ? ?

> knock on the door of number 4

You knock on the door of number 4. Percy Buttonsworth opens the door and lets you in. You are in Percy Buttonsworth's home, at 4 Willowbank Street. You see Percy Buttonsworth here. You see the rolling pin here.

> look
You are in Percy Buttonsworth's home, at 4 Willowbank Street.
You feel low.
You see Percy Buttonsworth here.
You see the rolling pin here.
? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> examine the rolling pin

You find the rolling pin on the ground here, a smear of flour on its handle, and a dent in the wood.

> accuse percy buttonsworth on the street with the rolling pin

You tell Percy Buttonsworth, “It was you, on the street, with the rolling pin.” It all fits at last. Percy Buttonsworth did it, in the street at the far end of Willowbank Street, with the rolling pin, because they had a secret that Alder Briarwell had found out. The town breathes out, and remembers Alder Briarwell kindly.

> story
The day so far: Alder Briarwell is dead. I met Otto Mossgrove. I accused Otto Mossgrove. The day dragged by on the street. I found out that what Percy Buttonsworth told me wasn't true. Percy Buttonsworth let me in. I named Percy Buttonsworth as the one who did it, and it all came out.

> journal leads
Open leads
I have no accounts to follow up.

> book
The Book of a Life
A stranger's days in a village of 10 on Willowbank Street, after Hamlet.

Chapter 1 — The story begins

Day 1 of spring, year 1
The day passed quietly on the street.

Chapter 2 — A death · Questions · The conscience caught · The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 2 of spring, year 1, so far
Alder Briarwell is dead. I met Otto Mossgrove. I accused Otto Mossgrove. The day dragged by on the street. I found out that what Percy Buttonsworth told me wasn't true. Percy Buttonsworth let me in. I named Percy Buttonsworth as the one who did it, and it all came out.
```
