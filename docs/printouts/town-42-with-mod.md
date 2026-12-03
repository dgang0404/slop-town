# Seed 42, Honeysuckle Row: the same day, with the mystery mod

**Written after playing — summary and spoilers, not game output.**

The same town and the same first day as [the base game alone](town-42-base-game.md), with the murder mystery mod on top. Every command of the first day is the same, and so is everything the town does that day. The mod adds only its own things: a garden trowel in the crate, and a flat iron at the greengrocer's. The player goes home early and sleeps through the night of the crime.

In the morning, word comes that Alma Delacroix has been found lying still at the far end of the street, and the table's menu now offers “What did you see last night?”. The player examines the body (“a bruise on the brow, with a small cut where a corner struck”) and follows Wei Vasquez into the bakery. Wei gives an alibi naming Ruth Ali, and the player sees Wei's eyes flick away. Ruth Ali doesn't remember the alibi. The flat iron and the garden trowel don't fit the wound. The player approaches Wei on the street, rather than returning to the bakery. Confronted with the checked alibi after that visible slip, Wei confesses: “… All right. It was me. I never meant it to go so far.” As the player heads back to the bakery, Wei drops the bookend at the far end of the street. Later, the player knocks at the Vasquez door; Wei still shuts out someone they fear: “Wei Vasquez opens the door a crack, sees it's you, and shuts it again.” The player goes home and sleeps. In the morning the player finds it beside the body, a marble bookend with a freshly chipped corner that fits the wound (“I found the marble bookend, and it bore the mark of what had been done.”). They keep it and wait at the far end until Wei comes by in the afternoon, then name them. **Solved by asking and finding the weapon. The same town's book is now told after Hamlet.**

This is one of [two runs that show the mod stacking on the base game](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-with-mod.txt](scripts/town-42-with-mod.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 42 < docs/printouts/scripts/town-42-with-mod.txt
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
  Bring the porter a mint sprig for their pocket mirror.

> walk to the clerk

You walk toward the clerk.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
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
You notice Kenji Kowalski to the south, a familiar face.
You stop waiting. Kenji Kowalski comes up to you.

> look
You are on the street.
  • To the north: the baker, the porter, and the street phone.
  • To the west: the clerk (sitting) and the guest (sitting).
  • To the south: the open community food stand and Kenji Kowalski.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the damp mint planter.
  • In the community food stand: the apple.
  • To the southeast: the closed Ali door.
  • Familiar faces: the baker, the clerk, the guest, the porter, and Kenji Kowalski.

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
  • To the southeast: the closed Ali door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Vasquez door.
You go into the greengrocer's.
  • Beside you: Ruth Ali and the flat iron.

> look
You are in the greengrocer's.
  • Beside you: Ruth Ali and the flat iron.
  • Familiar face: Ruth Ali (the greengrocer at the greengrocer's).

? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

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
  • To the north: the baker, the porter, and the street phone.
  • To the northwest: the clerk (sitting), the guest (sitting), and the damp mint planter.
  • To the south: the open community food stand.
  • To the southwest: the closed door of the bookshop.
  • To the west: the closed door of the greengrocer's.
  • In the community food stand: the apple.
  • To the east: the closed Ali door.
  • To the southeast: the closed Vasquez door.

> wait until afternoon

You wait.
It is afternoon now.

> time
Day 1 of spring, year 1, 13:00 (afternoon).

> walk to the mint planter

You walk toward the mint planter.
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

You give the mint sprig to the porter. The porter smiles and hands you the pocket mirror. You carry the pocket mirror.

> tasks
Nobody is waiting on you for anything now.
What you've done for people
  Brought the porter a mint sprig for their pocket mirror.

> look in the mirror

You spend a minute looking yourself over in the pocket mirror. Strength: 6 of 10. Intellect: 6 of 10. Charm: 6 of 10. Coordination: 6 of 10. Perception: 6 of 10. Personality: outgoing 5, curious 5, careful 5, warm 5, nerves 5 (out of 10). Emotional endurance: 8 of 10, with 0 spent. Feelings: embarrassed 0, irritated 0, pleased 0 (out of 3). Mood: +0 (from -3 to +3).

> look
You are in the bakery.
  • Beside you: the baker, the porter, and the prep bench.
  • To the east: the bakery phone.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • To the north: the open crate.
  • To the west: the open bakery door.
  • You carry the pocket mirror.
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
  6. I checked in on Ruth Ali. They said they felt fine.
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
Word spreads along the street like a chill: Alma Delacroix has been found in the street at the far end of Honeysuckle Row, lying still.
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
  • You carry the pocket mirror.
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
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Lindqvist door.
You reach Alma Delacroix.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.
  • To the north: Wei Vasquez.

> examine alma delacroix

You find Alma Delacroix lying still. They aren't breathing. There's a bruise on the brow, with a small cut where a corner struck. Wei Vasquez moves farther away.

> look
You are on the street.
  • To the south: the open community food stand and Alma Delacroix (lying still).
  • You carry the pocket mirror.
  • To the northwest: the closed door of the bookshop and the mint planter with new leaves.
  • In the community food stand: the apple.
  • To the north: the street phone and Wei Vasquez.
  • To the east: the closed Delacroix door.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.
  • To the northeast: the closed Vasquez door.
  • To the west: the closed Lindqvist door.
  • Familiar faces: Alma Delacroix and Wei Vasquez.

. .   ? ? ?
Y .   ? ? ?
? T   ? ? ?
? .   ? ? ?
? a   ? ? ?
+ .   + ? ?
+ @   + ? ?
+ c*a + ? ?

> walk to wei vasquez

You walk toward Wei Vasquez.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Ali door.
  • Wei Vasquez takes a step.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • Wei Vasquez takes a step.
Wei Vasquez takes a step.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
  • In the bakery doorway: Wei Vasquez.
  • Inside the bakery: the baker, the bakery phone, the porter, the prep bench, and Wei Vasquez.
You reach Wei Vasquez.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the open crate.

> go into the bakery

You go into the bakery. You enter the bakery.

> hi wei vasquez

You say, “Hello.” Wei Vasquez replies, “Good to see you again.”

> talk to wei vasquez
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

You say, “What did you see last night?” Wei Vasquez replies, “I was at home all evening. Ask Ruth Ali. They saw me there.” As Wei Vasquez says it, their eyes flick away from yours.
  • In the bakery doorway: Wei Vasquez.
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
Did Ruth Ali see Wei Vasquez at home last evening, as Wei Vasquez said?

> go into the greengrocer's

You walk toward the greengrocer's. You reach the bakery doorway.
  • Inside the bakery: the baker, the bakery phone, the crate, the porter, and the prep bench.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Outside on the street: the clerk (sitting), the guest (sitting), the street phone, and Wei Vasquez.
You step onto the street.
  • To the south: the open community food stand, Alma Delacroix (lying still), and Wei Vasquez.
  • To the southwest: the closed door of the greengrocer's.
  • In the community food stand: the apple.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • Wei Vasquez takes a step.
  • To the southeast: the closed Ali door.
  • Wei Vasquez takes a step.
  • To the southwest: the closed door of the bookshop.
  • Wei Vasquez takes a step.
  • To the southeast: the closed Vasquez door.
You go into the greengrocer's.
  • Beside you: Ruth Ali and the flat iron.

> talk to ruth ali
What do you say?
  1. Hello.
  2. How are you holding up?
  3. Wei Vasquez said you saw them at home last evening. Is that right?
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

You say, “Wei Vasquez said you saw them at home last evening. Is that right?” Ruth Ali replies, “I don't remember seeing that.” You feel low.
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
  • To the south: the open community food stand, Alma Delacroix (lying still), and Wei Vasquez.
  • To the southwest: the closed door of the bookshop.
  • To the west: the closed door of the greengrocer's.
  • In the community food stand: the apple.
  • To the north: the street phone.
  • To the east: the closed Ali door.
  • To the southeast: the closed Vasquez door.

> look
You are on the street.
You feel low.
  • To the northwest: the clerk (sitting), the guest (sitting), and the mint planter with new leaves.
  • To the south: the open community food stand, Alma Delacroix (lying still), and Wei Vasquez.
  • You carry the pocket mirror.
  • To the southwest: the closed door of the bookshop.
  • To the west: the closed door of the greengrocer's.
  • In the community food stand: the apple.
  • To the north: the street phone.
  • To the east: the closed Ali door.
  • To the southeast: the closed Vasquez door.
  • Familiar faces: the clerk, the guest, Alma Delacroix, and Wei Vasquez.

.  .   ? ? ?
Y  .   ? ? ?
.  T   ? ? ?
aa .   # ? ?
+  @   + ? ?
+  .   + ? ?
?  a   ? ? ?
?  c*a ? ? ?

> walk to wei vasquez

You walk toward Wei Vasquez.
  • To the southeast: the closed Delacroix door.
  • Wei Vasquez takes a step.
  • To the southwest: the closed Lindqvist door.
You reach Wei Vasquez.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.

> talk to wei vasquez
What do you say?
  1. Hello.
  2. How are you holding up?
  3. Ruth Ali doesn't remember seeing you at home last evening.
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

You say, “Ruth Ali doesn't remember seeing you at home last evening.” Wei Vasquez replies, “… All right. It was me. I never meant it to go so far.”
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
  • To the northeast: the closed Ali door.
  • To the northwest: the clerk (sitting) and the guest (sitting).
Wei Vasquez drops the marble bookend.
  • To the south: the marble bookend.
  • In the crate: the recipe book, the sack of flour, the wooden spoon, and the garden trowel.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
  • Inside the bakery: the baker, the bakery phone, the porter, and the prep bench.
  • Wei Vasquez takes a step.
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
  • To the south: Nora Wong.
  • To the southeast: the closed Ali door.
  • To the southwest: the closed door of the bookshop.
  • Nora Wong draws closer.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • Beside you: Nora Wong.
  • To the southwest: the closed Lindqvist door.
You reach Alma Delacroix.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.

> walk to the vasquez door

You reach the Vasquez door.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Ali door.

> knock on the vasquez door

You knock on the Vasquez door. Wei Vasquez opens the door a crack, sees it's you, and shuts it again.

> wait 10

You wait.

> wait 10

You wait.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> knock on the vasquez door

You knock on the Vasquez door. Wei Vasquez opens the door a crack, sees it's you, and shuts it again.

> look
You are on the street.
You feel low.
  • To the north: the baker, the porter, and the street phone.
  • To the south: the open community food stand, Alma Delacroix (lying still), and the marble bookend.
  • You carry the pocket mirror.
  • To the west: the closed door of the bookshop.
  • To the northwest: the closed door of the greengrocer's and the mint planter with new leaves.
  • In the community food stand: the apple.
  • To the southeast: the closed Delacroix door.
  • To the northeast: the closed Ali door.
  • To the east: the closed Vasquez door.
  • To the southwest: the closed Lindqvist door.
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
Looking back on the day: Alma Delacroix is dead. Wei Vasquez's eyes slipped away from mine as they told me. I found out that what Wei Vasquez told me wasn't true. Wei Vasquez confessed to me.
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
  • To the southeast: the closed Ali door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Lindqvist door.
You reach Alma Delacroix.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.

> look
You are on the street.
  • To the south: the open community food stand, Alma Delacroix (lying still), and the marble bookend.
  • You carry the pocket mirror.
  • To the northwest: the closed door of the bookshop and the mint planter with new leaves.
  • In the community food stand: the apple.
  • To the north: the street phone.
  • To the east: the closed Delacroix door.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.
  • To the northeast: the closed Vasquez door.
  • To the west: the closed Lindqvist door.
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
You stop waiting. Nora Wong comes up to you.

> wait until evening

You wait.
Nora Wong goes out of sight.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
You stop waiting. Esther Lindqvist comes up to you.

> wait until evening

You wait.
You hear a knock. Esther Lindqvist knocks on the Wong door.
Esther Lindqvist goes out of sight.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
You stop waiting. Kenji Kowalski comes up to you.

> wait until evening

You wait.
Kenji Kowalski goes out of sight.
You stop waiting. Wei Vasquez comes up to you.

> time
Day 3 of spring, year 1, 14:03 (afternoon).

> accuse wei vasquez on the street with the marble bookend

You tell Wei Vasquez, “It was you, on the street, with the marble bookend.” It all fits at last. Wei Vasquez did it, in the street at the far end of Honeysuckle Row, with the marble bookend, because they had a secret that Alma Delacroix had found out. The town breathes out, and remembers Alma Delacroix kindly. Wei Vasquez moves farther away.

> story
The day so far: I found the marble bookend, and it bore the mark of what had been done. The day passed quietly on the street. I named Wei Vasquez as the one who did it, and it all came out.

> book
The Book of a Life
A stranger's days in a village of 10 on Honeysuckle Row, after Hamlet.

Chapter 1 — The story begins

Day 1 of spring, year 1
The morning passed quietly on the street. The day passed quietly on the street. I brought the porter what they'd asked for. The day passed quietly at home.

Chapter 2 — A death · Questions · The conscience caught
“The play's the thing wherein I'll catch the conscience of the king.” — Hamlet, Act 2, Scene 2

Day 2 of spring, year 1
Word came that Alma Delacroix had died. Wei Vasquez's eyes slipped away from mine as they told me. I found out that what Wei Vasquez told me wasn't true. Wei Vasquez confessed to me. The day passed quietly at home.

Chapter 3 — The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 3 of spring, year 1, so far
I found the marble bookend, and it bore the mark of what had been done. The day passed quietly on the street. I named Wei Vasquez as the one who did it, and it all came out.
```
