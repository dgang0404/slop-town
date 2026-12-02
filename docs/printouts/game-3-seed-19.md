# Game 3: seed 19, Bramblewood Road

A quieter life: a player reads the recipe book, waters the mint, and meets Odette Hollyhock. They pick a mint sprig for the clerk, who gives them an old pocket watch. When the murder comes to light, the clerk tells them they saw Alder Thistlewood knock on the victim's door that evening, but the player ignores it. They guess wildly, and after the third wrong guess the culprit gets away. **Unsolved.**

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. The player's commands are in [scripts/game-3.txt](scripts/game-3.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -second-table -town village -mod murder-mystery -seed 19 < docs/printouts/scripts/game-3.txt
```

`-echo` prints each typed command, so the output reads as a transcript. Without it, a player at the keyboard sees the same thing with their own typing in place of the `>` lines.

```
A look at your town (seed 19)
  A village of 10 people on Bramblewood Road, with the bakery, a tea room and a tailor's.
  Two years before the story, in winter: the household of Ivy Hollyhock moves into 2 Bramblewood Road.
  The year before the story, in winter: Tobias Marrowby helps Ivy Hollyhock.
  Ivy Hollyhock: married to Odette Hollyhock, lives at 2 Bramblewood Road.
  Tobias Marrowby: the tea maker at the tea room, lives at 1 Bramblewood Road.
  Alder Thistlewood: the tailor at the tailor's, lives at 3 Bramblewood Road.
  You've just arrived in town, and nobody here knows you yet. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
You see the clerk sitting to the northwest.
You see the closed bakery door to the east.
You see the guest sitting to the northwest.
You see the dry mint planter to the west.
You see the porter to the south.
You know the porter from around town.
You see the street phone to the south.
You see the closed door of number 1 to the southwest.
aa .  ? ? ?
.  .  # ? ?
y  @  + ? ?
.  aT # ? ?
+  .  ? ? ?
?  .  ? ? ?
?  .  ? ? ?
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> help
Type a direction to walk, wait to spend a turn here, wait 30 or wait an hour to wait longer, wait until noon on the minute clock, or rest to sit down when available. Use walk to NAME to approach a visible destination, or enter the bakery once its door is open. Use go into the bakery or go out to the street to walk there in one command, opening the door on the way. Go home to walk back to your house, apartment, van or basement, and go out to come back. Type places to list where you've been, and on easy and medium use travel to PLACE to fast travel to its entrance from anywhere. At home, sleep beside your bed for eight hours. Use examine NAME in a new practice bakery to spend a turn looking closely. Use open NAME, close NAME, take NAME, drop NAME, or put ITEM in CONTAINER. In a new practice bakery, try discreetly take NAME for a careful pickup or listen to spend a turn listening. Use water NAME at a planter and harvest NAME once it grows new leaves. Use knock on NAME at a door. Use hide behind NAME beside cover and come out to stand up again. Use introduce yourself to NAME or talk to NAME when someone is nearby, or talk to the table beside a table of people. Ask someone if you can help them, give ITEM to NAME to hand over something you carry, and type tasks to list what people have asked you for. Use ITEM to use something you carry, such as a compass, or look in a mirror. Use read NAME to read something you carry, such as a book. In a mystery, once the body is found, accuse NAME on the street or at home with WEAPON, face to face. Short names work. Use it for the last object you acted on. On easy and medium, n, s, e and w walk and l looks; from hard up, type every command in full unless you started on a kinda level, such as kinda-hard. Type actions for choices here, look for the current scene, calendar or time for today's date and, on the minute clock, the time of day, journal to read your memories, story for your day so far in a few lines, book for your whole story as a book, export book to save a copy, or quit to leave. Use write to NAME: MESSAGE to post a letter to a shared address, or choose a ready-written note with the arrows. Use read letter to open your oldest unread envelope. At a working phone, use call NAME or call NUMBER after someone shares their number. Use journal people to recall the people you have met. Add a name to read one entry. Use journal accounts to recall who told you about a sight or sound, or journal leads to see which witnesses you could ask. Use journal discoveries for first sightings or journal last seen for the latest. Add a name to search either list. Use export journal for a text copy or export illustrated journal for a book you can open in a browser. Choose narration brief or narration story to change how turns read. Type difficulty to see how saving works. On easy and medium, save as NAME keeps a copy of this save to go back to later, and saves lists your copies.
In this town, chill means wait, hi NAME introduces you, and seen anything, NAME? asks what someone has seen.

> go into the bakery

You open the door. You see the baker in the bakery doorway. You know the baker from around town. You see the bakery phone inside the bakery. The bakery door is now open. The porter is now here.
You reach the bakery doorway. The baker is outside on the street. The clerk is outside on the street. You see the closed crate inside the bakery. The guest is outside on the street. The mint planter is outside on the street. The porter is outside on the street. The street phone is outside on the street.
You enter the bakery. You lose sight of the clerk. You lose sight of the guest. You lose sight of the street phone. You lose sight of the door of number 1.

> walk to the crate
You are already within reach of the crate.

> open the crate

You open the crate. Inside lie a recipe book, a sack of flour, a wooden spoon, and a flat iron.

> look
You are in the bakery.
You see the baker outside on the street.
You know the baker from around town.
You see the bakery phone to the east.
You see the recipe book in the crate.
You see the open crate to the north.
You see the open bakery door to the west.
You see the sack of flour in the crate.
You see the dry mint planter outside on the street.
You see the porter outside on the street.
You know the porter from around town.
You see the wooden spoon in the crate.
You see the flat iron in the crate.
? ?  ? .     .
. ?  # *c*** .
y aa / @     T
. ?  # .     .
? ?  ? #     #
? ?  ? ?     ?
? ?  ? ?     ?

> take the recipe book

You take the recipe book.

> read the book

You read a few pages of the recipe book.

> walk to the baker

You reach the baker. The bakery phone is inside the bakery. You see the clerk sitting outside on the street. The crate is inside the bakery. The sack of flour is in the crate inside the bakery. You see the guest sitting outside on the street. The wooden spoon is in the crate inside the bakery. You see the street phone outside on the street. You see the closed door of number 1 to the southwest. The flat iron is in the crate inside the bakery.

> talk to the baker
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. How's the bread today?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. Where can I write to you?
  10. What number can I reach you on?
  11. You can write to me at Box 1, Town Post.

> 4

You say, “Is there anything I can help you with?” The baker replies, “Not right now, thanks.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. How's the bread today?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. Where can I write to you?
  10. What number can I reach you on?
  11. You can write to me at Box 1, Town Post.

> cancel
Cancelled.

> go out to the street

You step out onto the street. You lose sight of the crate. You lose sight of the sack of flour. You lose sight of the wooden spoon. You lose sight of the flat iron.

> walk to the guest

You walk toward the guest. You lose sight of the bakery phone.
You reach the guest. You lose sight of the bakery door.

> talk to the guest
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Have you had a chance to talk with anyone lately?
  6. What have you heard from other people?
  7. What sounds have you heard lately?
  8. Make up: “The baker told me they saw you sit down.”
  9. Make up: “The clerk told me they saw you sit down.”
  10. Make up: “The porter told me they saw you sit down.”
  11. Make up: “Jasper Hollyhock told me they saw you sit down.”

> 4

You say, “Is there anything I can help you with?” The guest replies, “Not right now, thanks.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Have you had a chance to talk with anyone lately?
  6. What have you heard from other people?
  7. What sounds have you heard lately?
  8. Make up: “The baker told me they saw you sit down.”
  9. Make up: “The clerk told me they saw you sit down.”
  10. Make up: “The porter told me they saw you sit down.”
  11. Make up: “Jasper Hollyhock told me they saw you sit down.”

> wait 90

You wait.
You stop waiting. You see Ivy Hollyhock to the south.

> talk to the clerk
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Have you had a chance to talk with anyone lately?
  6. What have you heard from other people?
  7. What sounds have you heard lately?
  8. Make up: “The baker told me they saw you sit down.”
  9. Make up: “The guest told me they saw you sit down.”
  10. Make up: “The porter told me they saw you sit down.”
  11. Make up: “Jasper Hollyhock told me they saw you sit down.”

> 4

You say, “Is there anything I can help you with?” The clerk replies, “If you could bring me a mint sprig, I'd give you my old pocket watch. I hardly use it.” Ivy Hollyhock draws closer.
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Have you had a chance to talk with anyone lately?
  6. What have you heard from other people?
  7. What sounds have you heard lately?
  8. Make up: “The baker told me they saw you sit down.”
  9. Make up: “The guest told me they saw you sit down.”
  10. Make up: “The porter told me they saw you sit down.”
  11. Make up: “Jasper Hollyhock told me they saw you sit down.”

> walk to the porter

You reach the porter. You see the open bakery door to the southeast. Ivy Hollyhock draws closer.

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

You say, “Is there anything I can help you with?” The porter replies, “Not right now, thanks.” Ivy Hollyhock is in the bakery doorway.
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

> tasks
What people have asked you for
  Bring the clerk a mint sprig for their old pocket watch.

> walk to the mint planter

You reach the mint planter. You see the bakery phone inside the bakery. Ivy Hollyhock is inside the bakery.

> water the mint planter

You water the mint planter using its spout.

> chill until afternoon

You wait.
You stop waiting. You see Tobias Marrowby to the south.

> chill until afternoon

You wait.
You lose sight of Tobias Marrowby.
The baker is smiling.
You lose sight of Ivy Hollyhock.
You stop waiting. The baker is now inside the bakery. The porter is now inside the bakery. You see Alder Thistlewood to the south.

> chill until afternoon

You wait.
You lose sight of Alder Thistlewood.
You stop waiting. The baker is now here. The porter is now here. You see Odette Hollyhock to the south.

> look
You are on the street.
You see the baker here.
You know the baker from around town.
You see the bakery phone inside the bakery.
You carry the recipe book.
You see the clerk sitting to the northwest.
You see the open bakery door to the east.
You see the guest sitting to the northwest.
You see the damp mint planter to the west.
You see the porter here.
You know the porter from around town.
You see the street phone to the south.
You see the closed door of number 1 to the southwest.
You see Odette Hollyhock to the south.
aa .   ? ? ?
.  .   # ? .
y  @aa / . T
.  T   # ? .
+  a   ? ? ?
?  .   ? ? ?
?  .   ? ? ?

> walk to odette hollyhock

You reach Odette Hollyhock. You see the open crate inside the bakery. You see the sack of flour in the crate inside the bakery. You see the wooden spoon in the crate inside the bakery. You see the closed door of number 2 to the southeast. Odette Hollyhock is now here. You see the flat iron in the crate inside the bakery. You lose sight of the bakery phone.

> hi odette hollyhock

You introduce yourself to Odette Hollyhock.

> talk to odette hollyhock
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Have you had a chance to talk with anyone lately?
  6. What have you heard from other people?
  7. What sounds have you heard lately?
  8. You can write to me at Box 1, Town Post.
  9. You can reach me on 101 at the street phone.
  10. Make up: “The baker told me they saw you sit down.”
  11. Make up: “The clerk told me they saw you sit down.”

> 2

You say, “How are you holding up?” Odette Hollyhock replies, “Doing all right, thank you.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I checked in on you. You said you felt fine.
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The baker told me they saw you sit down.”

> seen anything, odette?

You say, “What have you seen around here?” Odette Hollyhock replies, “Nothing comes to mind.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I checked in on you. You said you felt fine.
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The baker told me they saw you sit down.”

> story
The day so far: I met Odette Hollyhock.

> go home

You head home. You see the bakery phone inside the bakery. You lose sight of the crate. You lose sight of the sack of flour. You lose sight of the wooden spoon. You lose sight of the door of number 2. You lose sight of the flat iron.
You head home to your apartment. You are in your apartment. You see the bed to the east. You see the closed cupboard to the southeast.

> walk to the bed

You reach the bed.

> sleep

You lie down and go to sleep.
Looking back on the day: I met Odette Hollyhock.
You wake up.

> go out

You go out onto the street. You see the baker here. You see the bakery phone inside the bakery. You see the clerk sitting to the northwest. You see the open bakery door to the east. You see the guest sitting to the northwest. You see the mint planter with new leaves to the west. You see the porter here. You know the porter from around town. You see the street phone to the south. You see the closed door of number 1 to the southwest.

> chill until night

You wait.
The baker sits down. The porter sits down. The baker is now inside the bakery. The porter is now inside the bakery.
You stop waiting. You see Alder Thistlewood to the south.

> time
Day 1 of spring, year 1, late evening.

> go home

You head home to your apartment. You are in your apartment. You see the bed to the east. You see the closed cupboard to the southeast.

> walk to the bed

You reach the bed.

> sleep

You lie down and go to sleep.
Looking back on the day: I met Odette Hollyhock. The day passed quietly at home.
You wake up.

> time
Day 2 of spring, year 1, night.

> go out

You go out onto the street. You see the baker sitting inside the bakery. You see the bakery phone inside the bakery. You see the clerk sitting to the northwest. You see the open bakery door to the east. You see the guest sitting to the northwest. You see the mint planter with new leaves to the west. You see the porter sitting inside the bakery. You see the street phone to the south. You see the closed door of number 1 to the southwest.

> chill until morning

You wait.
Word spreads along the street like a chill: Tobias Marrowby has been found in their home at 1 Bramblewood Road, lying still.
It is morning now. The baker is now standing. The porter is now standing.

> look
You are on the street.
You see the baker here.
You know the baker from around town.
You see the bakery phone inside the bakery.
You carry the recipe book.
You see the clerk sitting to the northwest.
You see the open bakery door to the east.
You see the guest sitting to the northwest.
You see the mint planter with new leaves to the west.
You see the porter here.
You know the porter from around town.
You see the street phone to the south.
You see the closed door of number 1 to the southwest.
aa .   ? ? ?
.  .   # ? .
Y  @aa / . T
.  T   # ? .
+  .   ? ? ?
?  .   ? ? ?
?  .   ? ? ?

> walk to the mint planter
You are already within reach of the mint planter.

> harvest the mint planter

You harvest a mint sprig from the mint planter. The baker is in the bakery doorway. The mint planter is now cut back to short stems. The porter is in the bakery doorway.

> walk to the clerk

You walk toward the clerk. You lose sight of the baker. You lose sight of the bakery phone. You lose sight of the porter.
You reach the clerk. You lose sight of the bakery door.

> actions
Available actions
  go south
  go west
  go home
  go into the bakery
  examine the recipe book
  drop the recipe book
  examine the clerk
  introduce yourself to the clerk
  talk to the clerk
  examine the guest
  introduce yourself to the guest
  talk to the guest
  walk to the mint planter
  examine the mint planter
  examine the mint sprig
  drop the mint sprig
  give the mint sprig to the clerk
  walk to the street phone
  examine the street phone
  walk to the door of number 1
  examine the door of number 1
  talk to the table
  wait
  rest
  listen

> give the mint sprig to the clerk

You give the mint sprig to the clerk. The clerk smiles and hands you the old pocket watch. The clerk is smiling. You carry the old pocket watch. You lose sight of the mint sprig.

> use the pocket watch

You spend a minute with the old pocket watch. Its hands show you yourself instead of the time. Strength: 5 of 10. Intellect: 5 of 10. Charm: 5 of 10. Coordination: 5 of 10. Perception: 5 of 10. Personality: outgoing 5, curious 5, careful 5, warm 5, nerves 5 (out of 10). Emotional endurance: 6 of 10, with 0 spent. Feelings: embarrassed 0, irritated 0, pleased 0 (out of 3). Mood: -1 (from -3 to +3).

> talk to the clerk
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I saw you smile.
  7. I saw the porter walk along the street.
  8. I saw the baker walk along the street.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> 4

You say, “What did you see last night?” The clerk replies, “At 20:34, I saw Alder Thistlewood knock on the door of number 1.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. You saw Alder Thistlewood knock on the door of number 1?
  7. I saw you smile.
  8. I saw the porter walk along the street.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> accuse the guest at home with the flat iron

You tell the guest, “It was you, at home, with the flat iron.” The guest stares at you, hurt and astonished. Whoever did this is still out there.

> accuse the clerk at home with the flat iron

You tell the clerk, “It was you, at home, with the flat iron.” The clerk stares at you, hurt and astonished. Whoever did this is still out there.

> accuse the guest on the street with the flat iron

You tell the guest, “It was you, on the street, with the flat iron.” The guest stares at you, hurt and astonished. Whoever did this is still out there. Days pass, and the trail goes cold. Alder Thistlewood owed Tobias Marrowby more money than they could ever pay back, and will never answer for it.

> accuse the guest on the street with the rolling pin
It's over now.

> story
The day so far: Word came that Tobias Marrowby had died. I accused the guest. I accused the clerk. I accused the guest. The trail went cold. Alder Thistlewood got away with it.

> book
The Book of a Life
A stranger's days in a village of 10 on Bramblewood Road, after As You Like It.

Chapter 1 — A stranger in town · New faces
“Sweet are the uses of adversity.” — As You Like It, Act 2, Scene 1

Day 1 of spring, year 1
I met Odette Hollyhock. The day passed quietly at home.

Day 2 of spring, year 1, so far
Word came that Tobias Marrowby had died. I accused the guest. I accused the clerk. I accused the guest. The trail went cold. Alder Thistlewood got away with it.
```
