# Game 3: seed 19, Bramblewood Road

**Written after playing — summary and spoilers, not game output.**

A quieter life. The player reads, runs an errand for the clerk, and sleeps through the night of the crime. When word comes, they make one wild guess, and it's wrong. On easy there's no limit on guesses, so the case stays open. **Unsolved.**

**A record of version 98.** This game was played at content version 98, on 2 December 2026. The game has changed a great deal since: the same seed now makes other people, with other names, so the command below no longer plays this game, and its script stops making sense partway through. It's kept as it was played.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It is played on easy, so the list of what you can do (“What can I do here?”) shows a note beside each action, and in the tidy layout (`-pretty`), with bullets grouping what you see by place. The player's commands are in [scripts/game-3.txt](scripts/game-3.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 19 < docs/printouts/scripts/game-3.txt
```

`-echo` prints each typed command, so the output reads as a transcript. Without it, a player at the keyboard sees the same thing with their own typing in place of the `>` lines. In a real terminal the tidy layout is on by default, and the place names are dimmed so the names stand out.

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
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the closed bakery door.
  • To the west: the dry mint planter.
  • To the south: the porter and the street phone.
  • To the southwest: the closed Marrowby door.
  • Known from around town: the clerk, the guest, and the porter.

aa .  ? ? ?
.  .  # ? ?
y  @  + ? ?
.  aT # ? ?
+  .  ? ? ?
?  .  ? ? ?
?  .  ? ? ?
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
  examine the porter // take a closer look
  introduce yourself to the porter // tell them who you are
  talk to the porter // choose something to say
  give my number to the porter // let them phone you
  examine the street phone // take a closer look
  walk to the Marrowby door // walk over there
  examine the Marrowby door // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening

> help
Type a direction to walk, wait to spend a turn here, wait 30 or wait an hour to wait longer, wait until noon on the minute clock, or rest to sit down when available. Use walk to NAME to approach a visible destination, or enter the bakery once its door is open. Use go into the bakery or go out to the street to walk there in one command, opening the door on the way. Go home to walk back to your house, apartment, van or basement, and go out to come back. Type places to list where you've been, and on easy and medium use travel to PLACE to fast travel to its entrance from anywhere. At home, sleep beside your bed for eight hours. Use examine NAME in a new practice bakery to spend a turn looking closely. Use open NAME, close NAME, take NAME, drop NAME, or put ITEM in CONTAINER. In a new practice bakery, try discreetly take NAME for a careful pickup or listen to spend a turn listening. Use water NAME at a planter and harvest NAME once it grows new leaves. Use knock on NAME at a door. Use hide behind NAME beside cover and come out to stand up again. Use introduce yourself to NAME or talk to NAME when someone is nearby, or talk to the table beside a table of people. Ask someone if you can help them, give ITEM to NAME to hand over something you carry, and type tasks to list what people have asked you for. Use ITEM to use something you carry, such as a compass, or look in a mirror. Use read NAME to read something you carry, such as a book. In a mystery, once the body is found, accuse NAME on the street or at home with WEAPON, face to face. Short names work. Use it for the last object you acted on. On easy and medium, n, s, e and w walk and l looks; from hard up, type every command in full unless you started on a kinda level, such as kinda-hard. Type actions for choices here, look for the current scene, calendar or time for today's date and, on the minute clock, the time of day, journal to read your memories, story for your day so far in a few lines, book for your whole story as a book, export book to save a copy, key to explain the map's symbols, or quit to leave. Use write to NAME: MESSAGE to post a letter to a shared address, or choose a ready-written note with the arrows. Use read letter to open your oldest unread envelope. At a working phone, use call NAME or call NUMBER after someone shares their number. Use journal people to recall the people you have met. Add a name to read one entry. Use journal accounts to recall who told you about a sight or sound, or journal leads to see which witnesses you could ask. Use journal discoveries for first sightings or journal last seen for the latest. Add a name to search either list. Use export journal for a text copy or export illustrated journal for a book you can open in a browser. Choose narration brief or narration story to change how turns read. Type difficulty to see how saving works. On easy and medium, save as NAME keeps a copy of this save to go back to later, and saves lists your copies.
In this town, chill means wait, hi NAME introduces you, and seen anything, NAME? asks what someone has seen.

> go into the bakery

You open the door.
  • In the bakery doorway: the baker.
  • Inside the bakery: the bakery phone.
  • The bakery door is now open.
  • Beside you: the porter.
  • Known from around town: the baker.
You reach the bakery doorway.
  • Outside on the street: the baker, the clerk, the guest, the mint planter, the porter, and the street phone.
  • Inside the bakery: the closed crate.
You enter the bakery.
  • Out of sight now: the clerk, the guest, the street phone, and the Marrowby door.

> walk to the crate
You are already within reach of the crate.

> open the crate

You open the crate. Inside lie a recipe book, a sack of flour, a wooden spoon, and a flat iron.

> look
You are in the bakery.
  • Outside on the street: the baker, the dry mint planter, and the porter.
  • To the east: the bakery phone.
  • You see the recipe book in the crate.
  • To the north: the open crate.
  • To the west: the open bakery door.
  • You see the sack of flour in the crate.
  • You see the wooden spoon in the crate.
  • You see the flat iron in the crate.
  • Known from around town: the baker and the porter.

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

You reach the baker.
  • Inside the bakery: the bakery phone and the crate.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • The sack of flour is in the crate inside the bakery.
  • The wooden spoon is in the crate inside the bakery.
  • To the southwest: the closed Marrowby door.
  • The flat iron is in the crate inside the bakery.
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

> 4

You say, “Is there anything I can help you with?” The baker replies, “Not right now, thanks.”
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

> cancel
Cancelled.

> go out to the street

You step out onto the street.
  • Out of sight now: the crate, the sack of flour, the wooden spoon, and the flat iron.

> walk to the guest

You walk toward the guest.
  • Out of sight now: the bakery phone.
You reach the guest.
  • Out of sight now: the bakery door.

> talk to the guest
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The baker told me they saw you sit down.”

> 4

You say, “Is there anything I can help you with?” The guest replies, “Not right now, thanks.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The baker told me they saw you sit down.”

> wait 90

You wait.
  • To the south: Ivy Hollyhock.
  • Known from around town: Ivy Hollyhock.
You stop waiting. Ivy Hollyhock draws closer.

> talk to the clerk
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The baker told me they saw you sit down.”

> 4

You say, “Is there anything I can help you with?” The clerk replies, “If you could bring me a mint sprig, I'd give you my old pocket watch. I hardly use it.” Ivy Hollyhock draws closer.
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The baker told me they saw you sit down.”

> walk to the porter

You reach the porter.
  • To the southeast: the open bakery door.
  • In the bakery doorway: Ivy Hollyhock.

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
  • Out of sight now: Ivy Hollyhock.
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

> tasks
What people have asked you for
  Bring the clerk a mint sprig for their old pocket watch.

> walk to the mint planter

You reach the mint planter.
  • Inside the bakery: the bakery phone and Ivy Hollyhock.

> water the mint planter

You water the mint planter using its spout.

> chill until afternoon

You wait.
You stop waiting.
  • To the south: Tobias Marrowby.
  • Known from around town: Tobias Marrowby.

> chill until afternoon

You wait.
  • Out of sight now: Tobias Marrowby.
The baker is smiling.
  • Out of sight now: Ivy Hollyhock.
You stop waiting.
  • Inside the bakery: the baker and the porter.
  • To the south: Alder Thistlewood.
  • Known from around town: Alder Thistlewood.

> chill until afternoon

You wait.
  • Out of sight now: Alder Thistlewood.
You stop waiting.
  • Beside you: the baker and the porter.
  • To the south: Odette Hollyhock.
  • Known from around town: Odette Hollyhock.

> look
You are on the street.
  • Beside you: the baker and the porter.
  • Inside the bakery: the bakery phone.
  • You carry the recipe book.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the damp mint planter.
  • To the south: the street phone and Odette Hollyhock.
  • To the southwest: the closed Marrowby door.
  • Known from around town: the baker, the clerk, the guest, the porter, and Odette Hollyhock.

aa .   ? ? ?
.  .   # ? .
y  @aa / . T
.  T   # ? .
+  a   ? ? ?
?  .   ? ? ?
?  .   ? ? ?

> walk to odette hollyhock

You reach Odette Hollyhock.
  • Inside the bakery: the open crate, the sack of flour in the crate, the wooden spoon in the crate, and the flat iron in the crate.
  • To the southeast: the closed Hollyhock door.
  • Beside you: Odette Hollyhock.
  • Out of sight now: the bakery phone.

> hi odette hollyhock

You introduce yourself to Odette Hollyhock.

> talk to odette hollyhock
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The baker told me they saw you sit down.”

> 2

You say, “How are you holding up?” Odette Hollyhock replies, “Doing all right, thank you.”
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

> seen anything, odette?

You say, “What have you seen around here?” Odette Hollyhock replies, “Nothing comes to mind.”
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

> story
The day so far: I met Odette Hollyhock.

> go home

You head home.
  • Inside the bakery: the bakery phone.
  • Out of sight now: the crate, the sack of flour, the wooden spoon, the Hollyhock door, and the flat iron.
You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
  • Out of sight now: the pantry.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: I met Odette Hollyhock.
You wake up.

> go out

You go out onto the street.
  • Beside you: the baker and the porter.
  • Inside the bakery: the bakery phone.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the mint planter with new leaves.
  • To the south: the street phone.
  • To the southwest: the closed Marrowby door.
  • Known from around town: the porter.

> chill until night

You wait.
The baker sits down. The porter sits down.
  • Inside the bakery: the baker and the porter.
You stop waiting.
  • To the south: Alder Thistlewood.

> time
Day 1 of spring, year 1, 20:32 (late evening).

> go home

You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
  • Out of sight now: the pantry.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: I met Odette Hollyhock. The day passed quietly at home.
You wake up.

> time
Day 2 of spring, year 1, 4:38 (night).

> go out

You go out onto the street.
  • Inside the bakery: the baker (sitting), the bakery phone, and the porter (sitting).
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the mint planter with new leaves.
  • To the south: the street phone.
  • To the southwest: the closed Marrowby door.

> chill until morning

You wait.
Word spreads along the street like a chill: Tobias Marrowby has been found in their home at 1 Bramblewood Road, lying still.
It is morning now. The baker is now standing. The porter is now standing.

> look
You are on the street.
  • Beside you: the baker and the porter.
  • Inside the bakery: the bakery phone.
  • You carry the recipe book.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the mint planter with new leaves.
  • To the south: the street phone.
  • To the southwest: the closed Marrowby door.
  • Known from around town: the baker, the clerk, the guest, and the porter.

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

You harvest a mint sprig from the mint planter.
  • In the bakery doorway: the baker and the porter.
  • The mint planter is now cut back to short stems.

> walk to the clerk

You walk toward the clerk.
  • Out of sight now: the baker, the bakery phone, and the porter.
You reach the clerk.
  • Out of sight now: the bakery door.

> actions
Available actions
  go south // walk one square south
  go west // walk one square west
  go home // walk back to where you live
  go into the bakery // walk there, opening doors on the way
  examine the recipe book // take a closer look
  drop the recipe book // put it down here
  examine the clerk // take a closer look
  introduce yourself to the clerk // tell them who you are
  talk to the clerk // choose something to say
  examine the guest // take a closer look
  introduce yourself to the guest // tell them who you are
  talk to the guest // choose something to say
  walk to the mint planter // walk over there
  examine the mint planter // take a closer look
  examine the mint sprig // take a closer look
  drop the mint sprig // put it down here
  give the mint sprig to the clerk // hand it over
  walk to the street phone // walk over there
  examine the street phone // take a closer look
  walk to the Marrowby door // walk over there
  examine the Marrowby door // take a closer look
  talk to the table // say something to everyone sitting there
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening

> give the mint sprig to the clerk

You give the mint sprig to the clerk. The clerk smiles and hands you the old pocket watch. The clerk is smiling. You carry the old pocket watch.
  • Out of sight now: the mint sprig.

> use the pocket watch

You spend a minute with the old pocket watch. Its hands show you yourself instead of the time. Strength: 6 of 10. Intellect: 6 of 10. Charm: 6 of 10. Coordination: 6 of 10. Perception: 6 of 10. Personality: outgoing 5, curious 5, careful 5, warm 5, nerves 5 (out of 10). Emotional endurance: 8 of 10, with 0 spent. Feelings: embarrassed 0, irritated 0, pleased 0 (out of 3). Mood: -1 (from -3 to +3).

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

You say, “What did you see last night?” The clerk replies, “At 20:34, I saw Alder Thistlewood knock on the Marrowby door.”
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

> accuse the guest at home with the flat iron

You tell the guest, “It was you, at home, with the flat iron.” The guest stares at you, hurt and astonished. Whoever did this is still out there.

> story
The day so far: Word came that Tobias Marrowby had died. I accused the guest.

> book
The Book of a Life
A stranger's days in a village of 10 on Bramblewood Road, after As You Like It.

Chapter 1 — A stranger in town · New faces
“Sweet are the uses of adversity.” — As You Like It, Act 2, Scene 1

Day 1 of spring, year 1
I met Odette Hollyhock. The day passed quietly at home.

Day 2 of spring, year 1, so far
Word came that Tobias Marrowby had died. I accused the guest.
```
