# Game 2: seed 7, Willowbank Street

**Written after playing — summary and spoilers, not game output.**

A false lead, then the truth. The body is found in the morning. The player accuses Otto Mossgrove on no evidence and is wrong. Percy Buttonsworth then says they were at home all evening, as Otto Mossgrove saw. Otto Mossgrove, found in the sweet shop, doesn't remember seeing that. Back at Percy's, the rolling pin has a dent in the wood. **Solved after one wrong guess.**

**A record of version 98.** This game was played at content version 98, on 2 December 2026. The game has changed a great deal since: the same seed now makes other people, with other names, so the command below no longer plays this game, and its script stops making sense partway through. It's kept as it was played.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It is played on easy, so the list of what you can do (“What can I do here?”) shows a note beside each action, and in the tidy layout (`-pretty`), with bullets grouping what you see by place. The player's commands are in [scripts/game-2.txt](scripts/game-2.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 7 < docs/printouts/scripts/game-2.txt
```

`-echo` prints each typed command, so the output reads as a transcript. Without it, a player at the keyboard sees the same thing with their own typing in place of the `>` lines. In a real terminal the tidy layout is on by default, and the place names are dimmed so the names stand out.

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
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed Mossgrove door.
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
Map: @ you · a someone · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> what can I do here?
Available actions
  go north // walk one square north
  go south // walk one square south
  go west // walk one square west
  go home // walk back to where you live
  go into the bakery // walk there, opening doors on the way
  walk to the clerk // walk over there
  examine the clerk // take a closer look
  examine the bakery door // take a closer look
  open the bakery door // open it
  knock on the bakery door // knock and see who answers
  walk to the guest // walk over there
  examine the guest // take a closer look
  examine the mint planter // take a closer look
  water the mint planter // water the plant
  walk to the porter // walk over there
  examine the porter // take a closer look
  examine the street phone // take a closer look
  walk to the Mossgrove door // walk over there
  examine the Mossgrove door // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening

> help
Type a direction to walk, wait to spend a turn here, wait 30 or wait an hour to wait longer, wait until noon on the minute clock, or rest to sit down when available. Use walk to NAME to approach a visible destination, or enter the bakery once its door is open. Use go into the bakery or go out to the street to walk there in one command, opening the door on the way. Go home to walk back to your house, apartment, van or basement, and go out to come back. Type places to list where you've been, and on easy and medium use travel to PLACE to fast travel to its entrance from anywhere. At home, sleep beside your bed for eight hours. Use examine NAME in a new practice bakery to spend a turn looking closely. Use open NAME, close NAME, take NAME, drop NAME, or put ITEM in CONTAINER. In a new practice bakery, try discreetly take NAME for a careful pickup or listen to spend a turn listening. Use water NAME at a planter and harvest NAME once it grows new leaves. Use knock on NAME at a door. Use hide behind NAME beside cover and come out to stand up again. Use introduce yourself to NAME or talk to NAME when someone is nearby, or talk to the table beside a table of people. Ask someone if you can help them, give ITEM to NAME to hand over something you carry, and type tasks to list what people have asked you for. Use ITEM to use something you carry, such as a compass, or look in a mirror. Use read NAME to read something you carry, such as a book. In a mystery, once the body is found, accuse NAME on the street or at home with WEAPON, face to face. Short names work. Use it for the last object you acted on. On easy and medium, n, s, e and w walk and l looks; from hard up, type every command in full unless you started on a kinda level, such as kinda-hard. Type actions for choices here, look for the current scene, calendar or time for today's date and, on the minute clock, the time of day, journal to read your memories, story for your day so far in a few lines, book for your whole story as a book, export book to save a copy, key to explain the map's symbols, or quit to leave. Use write to NAME: MESSAGE to post a letter to a shared address, or choose a ready-written note with the arrows. Use read letter to open your oldest unread envelope. At a working phone, use call NAME or call NUMBER after someone shares their number. Use journal people to recall the people you have met. Add a name to read one entry. Use journal accounts to recall who told you about a sight or sound, or journal leads to see which witnesses you could ask. Use journal discoveries for first sightings or journal last seen for the latest. Add a name to search either list. Use export journal for a text copy or export illustrated journal for a book you can open in a browser. Choose narration brief or narration story to change how turns read. Type difficulty to see how saving works. On easy and medium, save as NAME keeps a copy of this save to go back to later, and saves lists your copies.
In this town, kick back means wait, hi NAME introduces you, and seen anything, NAME? asks what someone has seen.

> look
You are on the street.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed Mossgrove door.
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

> walk to the porter

You reach the porter.
  • Inside the bakery: the closed crate.
  • The bakery door is now open.
  • Beside you: the porter.

> talk to the porter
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

You say, “Is there anything I can help you with?” The porter replies, “Not right now, thanks.”
  • In the bakery doorway: the baker.
  • To the north: the porter.
  • Known from around town: the baker.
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
  • To the north: the baker.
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

> walk to the mint planter

You reach the mint planter.
  • Inside the bakery: the bakery phone.
  • Out of sight now: the crate.

> water the mint planter

You water the mint planter using its spout.

> go into the bakery

You walk toward the bakery. You reach the bakery doorway.
  • Outside on the street: the baker, the clerk, the guest, the mint planter, the porter, and the street phone.
  • Inside the bakery: the closed crate.
  • Out of sight now: the Mossgrove door.
You enter the bakery.
  • Out of sight now: the clerk, the guest, and the street phone.

> walk to the baker

You reach the baker.
  • Inside the bakery: the bakery phone and the crate.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • Known from around town: the clerk and the guest.

> talk to the baker
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. How's the bread today?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> 6

You say, “How's the bread today?” The baker replies, “I haven't baked today's batch yet.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. How's the bread today?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> 5

You say, “What's been on your mind lately?” The baker replies, “I'd like to be someone the whole street can trust.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. How's the bread today?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> kick back an hour

You wait.
The baker is smiling.
  • Inside the bakery: the baker and the porter.

> go out to the street

You step out onto the street.
  • To the southwest: the closed Mossgrove door.
  • Out of sight now: the crate.

> walk to the clerk

You walk toward the clerk.
  • Inside the bakery: the closed crate.
  • Out of sight now: the baker, the bakery phone, and the porter.
You reach the clerk.
  • To the southeast: the closed Briarwell door.
  • Out of sight now: the crate and the bakery door.

> talk to the table
What do you say? Enter a number, or type cancel or another command to move on.
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?

> 1

You ask the table, “Have you had a chance to talk with anyone lately?” The guest talks over you, and nobody hears your question.

> wait until afternoon

You wait.
  • To the north: the baker and the porter.
  • Known from around town: the porter.
You stop waiting.
  • To the south: Otto Mossgrove.
  • Known from around town: Otto Mossgrove.

> wait until evening

You wait.
  • Out of sight now: Otto Mossgrove.
  • Out of sight now: the baker and the porter.
  • To the north: the baker and the porter.
You stop waiting.
  • To the south: Rupert Briarwell.
  • Known from around town: Rupert Briarwell.

> time
Day 1 of spring, year 1, 11:50 (around noon).

> look
You are on the street.
  • To the north: the baker, the porter, and the street phone.
  • To the west: the clerk (sitting) and the guest (sitting).
  • To the northwest: the damp mint planter.
  • To the southeast: the closed Briarwell door.
  • To the south: Rupert Briarwell.
  • To the southwest: the closed Mossgrove door.
  • Known from around town: the baker, the clerk, the guest, the porter, and Rupert Briarwell.

.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  a  + ? ?
?  .  ? ? ?

> wait until late evening

You wait.
  • Out of sight now: Rupert Briarwell.
  • Out of sight now: the baker and the porter.
You stop waiting. The mint planter is now putting out new leaves.
  • To the north: Rupert Briarwell.

> time
Day 1 of spring, year 1, 12:18 (around noon).

> look
You are on the street.
  • To the west: the clerk (sitting) and the guest (sitting).
  • To the northwest: the mint planter with new leaves.
  • To the north: the street phone and Rupert Briarwell.
  • To the southeast: the closed Briarwell door.
  • To the southwest: the closed Mossgrove door.
  • Known from around town: the clerk, the guest, and Rupert Briarwell.

.  . # ? ?
Y  a ? ? ?
.  T # ? ?
aa @ # ? ?
+  . + ? ?
?  . ? ? ?

> go home

You head home.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • Beside you: Rupert Briarwell.
  • Out of sight now: the Briarwell door.
  • Inside the bakery: the baker, the bakery phone, and the porter.
  • To the south: Rupert Briarwell.
  • Out of sight now: the crate.
You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
  • Out of sight now: the pantry.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: The day passed quietly on the street.
You wake up.

> time
Day 1 of spring, year 1, 20:26 (late evening).

> go out

You go out onto the street.
  • Inside the bakery: the baker (sitting), the bakery phone, and the porter (sitting).
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed Mossgrove door.
  • To the east: the open bakery door.
  • To the west: the mint planter with new leaves.
  • To the south: the street phone and Alder Briarwell (lying still).
  • Known from around town: Alder Briarwell.

> wait until morning

You wait.
Word spreads along the street like a chill: Alder Briarwell has been found in the street at the far end of Willowbank Street, lying still.
It is morning now. The baker is now standing. The porter is now standing.

> wait until morning
It is already morning.

> time
Day 2 of spring, year 1, 8:00 (morning).

> walk to the clerk

You walk toward the clerk.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the closed crate.
  • Out of sight now: the bakery phone.
You reach the clerk.
  • To the southeast: the closed Briarwell door.
  • Out of sight now: the baker, the crate, the bakery door, and the porter.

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
  6. What's been on your mind lately?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 4

You say, “What did you see last night?” The clerk replies, “At 19:07, I saw Alder Briarwell walk along the street.”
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

> talk to the guest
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

You say, “What did you see last night?” The guest replies, “At 19:07, I saw Alder Briarwell walk along the street.”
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

> kick back an hour

You wait.
You stop waiting.
  • To the south: Percy Buttonsworth.
  • Known from around town: Percy Buttonsworth.

> kick back an hour

You wait.
  • Out of sight now: Percy Buttonsworth.
  • To the north: the baker and the porter.
You stop waiting.
  • To the north: Percy Buttonsworth.

> kick back an hour

You wait.
  • Out of sight now: Percy Buttonsworth.
You stop waiting.
  • To the south: Otto Mossgrove.

> hi otto mossgrove

You introduce yourself to Otto Mossgrove.

> talk to otto mossgrove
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

You say, “What did you see last night?” Otto Mossgrove replies, “I didn't see or hear anything out of the way last night.”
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

> 2

You say, “How are you holding up?” Otto Mossgrove replies, “Doing all right, thank you.”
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

> accuse otto mossgrove on the street with the flat iron

You tell Otto Mossgrove, “It was you, on the street, with the flat iron.” Otto Mossgrove stares at you, hurt and astonished. Whoever did this is still out there.

> look
You are on the street.
  • To the north: the baker, the porter, and the street phone.
  • To the west: the clerk (sitting) and the guest (sitting).
  • To the northwest: the mint planter with new leaves.
  • To the south: Alder Briarwell (lying still) and Otto Mossgrove.
  • To the southeast: the closed Briarwell door.
  • To the southwest: the closed Mossgrove door.
  • Known from around town: the baker, the clerk, the guest, the porter, Alder Briarwell, and Otto Mossgrove.

.  .  # ? ?
Y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  a  + ? ?
?  a  ? ? ?

> kick back an hour

You wait.
  • Out of sight now: Otto Mossgrove.
  • Out of sight now: the baker and the porter.

> kick back an hour

You wait.
  • To the north: the baker and the porter.

> kick back an hour

You wait.
  • Out of sight now: the baker and the porter.

> walk to the briarwell door

You reach the Briarwell door.
  • To the southwest: the closed door of the sweet shop.
  • To the southeast: the closed Buttonsworth door.

> look
You are on the street.
  • To the northwest: the clerk (sitting), the guest (sitting), and the mint planter with new leaves.
  • To the north: the street phone.
  • To the southwest: the closed door of the sweet shop.
  • To the south: Alder Briarwell (lying still).
  • To the east: the closed Briarwell door.
  • To the southeast: the closed Buttonsworth door.
  • To the west: the closed Mossgrove door.
  • Known from around town: the clerk, the guest, and Alder Briarwell.

.  . ? ? ?
Y  . ? ? ?
.  T ? ? ?
aa . # ? ?
+  @ + ? ?
+  a + ? ?

> walk to the buttonsworth door

You reach the Buttonsworth door.
  • Out of sight now: the clerk and the guest.

> knock on the buttonsworth door

You knock on the Buttonsworth door. Percy Buttonsworth opens the door and lets you in. You are in Percy Buttonsworth's home, at 4 Willowbank Street.
  • Beside you: Percy Buttonsworth and the rolling pin.

> hi percy buttonsworth

You introduce yourself to Percy Buttonsworth.

> talk to percy buttonsworth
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

You say, “What did you see last night?” Percy Buttonsworth replies, “I was at home all evening. Ask Otto Mossgrove. They saw me there.”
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

> examine the rolling pin

You find the rolling pin on the ground here, a smear of flour on its handle, and a dent in the wood.

> go out to the street

You go out onto the street.
  • To the northwest: the mint planter with new leaves and the closed Mossgrove door.
  • To the north: the street phone.
  • To the west: the closed door of the sweet shop.
  • Beside you: Alder Briarwell (lying still).
  • To the northeast: the closed Briarwell door.
  • To the east: the closed Buttonsworth door.

> look
You are on the street.
  • To the northwest: the mint planter with new leaves and the closed Mossgrove door.
  • To the north: the street phone.
  • To the west: the closed door of the sweet shop.
  • Beside you: Alder Briarwell (lying still).
  • To the northeast: the closed Briarwell door.
  • To the east: the closed Buttonsworth door.
  • Known from around town: Alder Briarwell.

. .  ? ? ?
Y .  ? ? ?
. T  ? ? ?
? .  ? ? ?
+ .  + ? ?
+ @a + ? ?

> walk to the mossgrove door

You reach the Mossgrove door.
  • To the northwest: the clerk (sitting) and the guest (sitting).

> knock on the mossgrove door

You knock on the Mossgrove door. Nobody answers.

> go into the sweet shop

You walk toward the sweet shop.
  • Out of sight now: the clerk and the guest.
You go into the sweet shop.
  • Beside you: Otto Mossgrove and the garden trowel.

> look
You are in the sweet shop.
  • Beside you: Otto Mossgrove and the garden trowel.
  • Known from around town: Otto Mossgrove.

? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> talk to otto mossgrove
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. Percy Buttonsworth said you saw them at home last evening. Is that right?
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.

> 3

You say, “Percy Buttonsworth said you saw them at home last evening. Is that right?” Otto Mossgrove replies, “I don't remember seeing that.” You feel low.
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

> examine the garden trowel

You find the garden trowel on the ground here.

> journal leads
Open leads
I have no accounts to follow up.

> go out to the street

You go out onto the street.
  • To the northwest: the mint planter with new leaves and the closed Mossgrove door.
  • To the north: the street phone.
  • To the west: the closed door of the sweet shop.
  • Beside you: Alder Briarwell (lying still).
  • To the northeast: the closed Briarwell door.
  • To the east: the closed Buttonsworth door.

> walk to the buttonsworth door
You are already within reach of the Buttonsworth door.

> knock on the buttonsworth door

You knock on the Buttonsworth door. Percy Buttonsworth opens the door and lets you in. You are in Percy Buttonsworth's home, at 4 Willowbank Street.
  • Beside you: Percy Buttonsworth and the rolling pin.

> look
You are in Percy Buttonsworth's home, at 4 Willowbank Street.
You feel low.
  • Beside you: Percy Buttonsworth and the rolling pin.
  • Known from around town: Percy Buttonsworth.

? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> accuse percy buttonsworth on the street with the rolling pin

You tell Percy Buttonsworth, “It was you, on the street, with the rolling pin.” It all fits at last. Percy Buttonsworth did it, in the street at the far end of Willowbank Street, with the rolling pin, because they had a secret that Alder Briarwell had found out. The town breathes out, and remembers Alder Briarwell kindly.

> story
The day so far: Alder Briarwell is dead. I met Otto Mossgrove. I accused Otto Mossgrove. The day dragged by on the street. Percy Buttonsworth let me in. I found out that what Percy Buttonsworth told me wasn't true. I named Percy Buttonsworth as the one who did it, and it all came out.

> book
The Book of a Life
A stranger's days in a village of 10 on Willowbank Street, after Hamlet.

Chapter 1 — The story begins

Day 1 of spring, year 1
The day passed quietly on the street.

Chapter 2 — A death · Questions · The conscience caught · The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 2 of spring, year 1, so far
Alder Briarwell is dead. I met Otto Mossgrove. I accused Otto Mossgrove. The day dragged by on the street. Percy Buttonsworth let me in. I found out that what Percy Buttonsworth told me wasn't true. I named Percy Buttonsworth as the one who did it, and it all came out.
```
