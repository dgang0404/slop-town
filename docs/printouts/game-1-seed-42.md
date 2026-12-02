# Game 1: seed 42, Honeysuckle Row

The investigation: a player meets the porter, hears of an errand, sleeps, and goes out in the night to find the body before the town does. In the morning they question the bakery folk and the townsfolk. The culprit, Tansy Mossgrove, gives an alibi naming Bramble Oakhollow, who denies it. The player is let into Tansy's home, finds the marble bookend with a fresh chip off one corner, and names her. **Solved.**

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. The player's commands are in [scripts/game-1.txt](scripts/game-1.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -second-table -town village -mod murder-mystery -seed 42 < docs/printouts/scripts/game-1.txt
```

`-echo` prints each typed command, so the output reads as a transcript. Without it, a player at the keyboard sees the same thing with their own typing in place of the `>` lines.

```
A look at your town (seed 42)
  A village of 10 people on Honeysuckle Row, with the bakery, a bookshop and a greengrocer's.
  The year before the story, in spring: Wren Wickerby and Wren Briarwell start walking out together.
  The year before the story, in summer: Alder Teacombe tells Bramble Oakhollow a story that isn't true, and is found out.
  The year before the story, in winter: Bramble Oakhollow helps Tansy Mossgrove.
  Wren Briarwell: walking out with Wren Wickerby, lives at 5 Honeysuckle Row.
  Bramble Oakhollow: the greengrocer at the greengrocer's, lives at 2 Honeysuckle Row.
  Wren Wickerby: the bookseller at the bookshop, walking out with Wren Briarwell, lives at 8 Honeysuckle Row.
  You've just arrived in town, and nobody here knows you yet. You find yourself wondering who, in this town, you might come to love.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
You see the clerk sitting to the southwest.
You see the closed bakery door to the east.
You see the closed door of the greengrocer's to the southwest.
You see the guest sitting to the southwest.
You see the dry mint planter to the west.
You see the porter to the south.
You know the porter from around town.
You see the street phone to the south.
.  . # ? ?
y  @ + ? ?
.  T # ? ?
aa a ? ? ?
+  . ? ? ?
?  . ? ? ?
?  . ? ? ?
?  . ? ? ?
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> look
You are on the street.
You see the clerk sitting to the southwest.
You see the closed bakery door to the east.
You see the closed door of the greengrocer's to the southwest.
You see the guest sitting to the southwest.
You see the dry mint planter to the west.
You see the porter to the south.
You know the porter from around town.
You see the street phone to the south.
.  . # ? ?
y  @ + ? ?
.  T # ? ?
aa a ? ? ?
+  . ? ? ?
?  . ? ? ?
?  . ? ? ?
?  . ? ? ?

> walk to the porter

You reach the porter. You see the closed crate inside the bakery. The bakery door is now open. The porter is now here. You see Bramble Oakhollow to the south.

> hi porter

You introduce yourself to the porter. You see the baker in the bakery doorway. You know the baker from around town. The porter is now to the north. You lose sight of Bramble Oakhollow.

> what's up, porter?

You say, “What have you seen around here?” The porter replies, “Nothing comes to mind.” The baker is now to the north.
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

You say, “How are you holding up?” The porter replies, “Doing all right, thank you.”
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

> 4

You say, “Is there anything I can help you with?” The porter replies, “If you could bring me a mint sprig, I'd give you my old pocket mirror. I hardly use it.”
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

> go into the bakery

You walk toward the bakery. You see the bakery phone inside the bakery. You lose sight of the crate.
You reach the bakery doorway. The baker is outside on the street. The clerk is outside on the street. You see the closed crate inside the bakery. The guest is outside on the street. The mint planter is outside on the street. The porter is outside on the street. The street phone is outside on the street. You lose sight of the door of the greengrocer's.
You enter the bakery. You lose sight of the clerk. You lose sight of the guest. You lose sight of the street phone.

> look
You are in the bakery.
You see the baker outside on the street.
You know the baker from around town.
You see the bakery phone to the east.
You see the closed crate to the north.
You see the open bakery door to the west.
You see the dry mint planter outside on the street.
You see the porter outside on the street.
You know the porter from around town.
. ?  # C .
y aa / @ T
. ?  # . .
? ?  ? . .
? ?  ? # #
? ?  ? ? ?
? ?  ? ? ?
? ?  ? ? ?

> talk to the table
There is no table you can talk to here.

> go out to the street

You head outside. You reach the bakery doorway. The bakery phone is inside the bakery. You see the clerk sitting outside on the street. The crate is inside the bakery. You see the guest sitting outside on the street. You see the street phone outside on the street.
You see the closed door of the greengrocer's to the southwest. You lose sight of the crate.

> walk to the mint planter
You are already within reach of the mint planter.

> water the mint planter

You water the mint planter using its spout.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> walk to the clerk

You walk toward the clerk. You see the closed crate inside the bakery. You lose sight of the bakery phone.
You reach the clerk. You see the closed door of number 2 to the southeast. You lose sight of the crate. You lose sight of the bakery door.

> talk to the table
What do you say? Enter a number, or type cancel or another command to move on.
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?

> 2

You ask the table, “What have you seen around here?” The clerk replies, “I heard the baker check in on the porter. They said they felt fine.”

> time
Day 1 of spring, year 1, early morning.

> wait until afternoon

You wait.
You stop waiting. You see Cedric Puddlefoot to the south.

> look
You are on the street.
You see the baker to the north.
You know the baker from around town.
You see the clerk sitting to the west.
You see the closed door of the greengrocer's to the southwest.
You see the guest sitting to the west.
You see the damp mint planter to the northwest.
You see the porter to the north.
You know the porter from around town.
You see the street phone to the north.
You see Cedric Puddlefoot to the south.
You see the closed door of number 2 to the southeast.
.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  .  + ? ?
?  .  ? ? ?
?  .  ? ? ?
?  a  ? ? ?

> wait until evening

You wait.
You lose sight of Cedric Puddlefoot.
You lose sight of the baker. You lose sight of the porter.
You stop waiting. You see Cedric Puddlefoot to the north.

> time
Day 1 of spring, year 1, morning.

> story
The day so far: I met the porter.

> go home

You head home. You see the closed crate inside the bakery. You see the open bakery door to the northeast. Cedric Puddlefoot is now here. You lose sight of the door of number 2.
You see the baker inside the bakery. The baker is smiling. You see the bakery phone inside the bakery. You see the porter inside the bakery. You know the porter from around town. Cedric Puddlefoot is now to the south. You lose sight of the crate.
You head home to your apartment. You are in your apartment. You see the bed to the east. You see the closed cupboard to the southeast.

> walk to the bed

You reach the bed.

> sleep

You lie down and go to sleep.
Looking back on the day: I met the porter.
You wake up.

> time
Day 1 of spring, year 1, afternoon.

> go out

You go out onto the street. You see the baker inside the bakery. You see the bakery phone inside the bakery. You see the clerk sitting to the southwest. You see the open bakery door to the east. You see the closed door of the greengrocer's to the southwest. You see the guest sitting to the southwest. You see the mint planter with new leaves to the west. You see the porter inside the bakery. You see the street phone to the south. You see Tansy Mossgrove to the south. You see Wren Briarwell to the south.

> wait until evening

You wait.
You stop waiting. You see Wren Wickerby to the south. Tansy Mossgrove is now inside the bakery.

> time
Day 1 of spring, year 1, evening.

> wait until late evening

You wait.
You lose sight of Wren Wickerby. You lose sight of Wren Briarwell.
You lose sight of Tansy Mossgrove.
You stop waiting. The baker is now here. The porter is now here. You see Wren Briarwell to the south.

> time
Day 1 of spring, year 1, evening.

> wait until night

You wait.
You lose sight of Wren Briarwell.
The baker sits down. The porter sits down. The baker is now inside the bakery. The porter is now inside the bakery.
You stop waiting. You see Alder Teacombe to the south.

> go home

You head home to your apartment. You are in your apartment. You see the bed to the east. You see the closed cupboard to the southeast.

> sleep
Walk to the bed first.

> time
Day 1 of spring, year 1, late evening.

> walk to the bed

You reach the bed.

> sleep

You lie down and go to sleep.
Looking back on the day: I met the porter. The day passed quietly at home.
You wake up.

> time
Day 2 of spring, year 1, night.

> go out

You go out onto the street. You see the baker sitting inside the bakery. You see the bakery phone inside the bakery. You see the clerk sitting to the southwest. You see the open bakery door to the east. You see the closed door of the greengrocer's to the southwest. You see the guest sitting to the southwest. You see the mint planter with new leaves to the west. You see the porter sitting inside the bakery. You see the street phone to the south. You see Alder Teacombe lying still to the south.

> look
You are on the street.
You see the baker sitting inside the bakery.
You know the baker from around town.
You see the bakery phone inside the bakery.
You see the clerk sitting to the southwest.
You see the open bakery door to the east.
You see the closed door of the greengrocer's to the southwest.
You see the guest sitting to the southwest.
You see the mint planter with new leaves to the west.
You see the porter sitting inside the bakery.
You know the porter from around town.
You see the street phone to the south.
You see Alder Teacombe lying still to the south.
.  . # ? .
Y  @ / . aTa
.  T # ? .
aa . ? ? ?
+  . ? ? ?
?  . ? ? ?
?  . ? ? ?
?  a ? ? ?

> walk to alder teacombe

You walk toward Alder Teacombe. You see the closed crate inside the bakery. You lose sight of the baker. You lose sight of the bakery phone. You lose sight of the porter.
You see the closed door of number 2 to the southeast. You lose sight of the crate. You lose sight of the bakery door.
You see the closed door of the bookshop to the southwest. You see the closed door of number 4 to the southeast.
You see the closed door of number 6 to the southeast. You see the closed door of number 5 to the southwest. You lose sight of the clerk. You lose sight of the guest.
You reach Alder Teacombe. You see the closed door of number 8 to the southeast. You see the closed door of number 7 to the southwest. You lose sight of the door of the greengrocer's. You lose sight of the door of number 2.

> examine alder teacombe

You find Alder Teacombe lying still. They aren't breathing. There's a bruise on the brow.

> wait until morning

You wait.
You stop waiting. You see Bramble Oakhollow to the north.

> time
Day 2 of spring, year 1, early morning.

> wait until morning

You lose sight of Bramble Oakhollow.
Word spreads along the street like a chill: Alder Teacombe has been found in the street at the far end of Honeysuckle Row, lying still.
You see the baker to the north. You see the porter to the north.
You stop waiting. You catch a few words nearby, but not who said them.

> time
Day 2 of spring, year 1, early morning.

> look
You are on the street.
You see the baker to the north.
You know the baker from around town.
You see the closed door of the bookshop to the northwest.
You see the mint planter with new leaves to the northwest.
You see the porter to the north.
You know the porter from around town.
You see the street phone to the north.
You see Alder Teacombe lying still to the south.
You see the closed door of number 6 to the east.
You see the closed door of number 8 to the southeast.
You see the closed door of number 7 to the southwest.
You see the closed door of number 4 to the northeast.
You see the closed door of number 5 to the west.
. .  ? ? ?
Y aa ? ? ?
? T  ? ? ?
? .  ? ? ?
? .  ? ? ?
+ .  + ? ?
+ @  + ? ?
+ a  + ? ?

> walk to the baker

You walk toward the baker. You see the closed door of the greengrocer's to the northwest. You see the closed door of number 2 to the northeast. You lose sight of the door of number 8. You lose sight of the door of number 7.
You see the clerk sitting to the northwest. You see the guest sitting to the northwest. You lose sight of the door of number 6. You lose sight of the door of number 5.
You lose sight of the door of the bookshop. You lose sight of the door of number 4.
You reach the baker. You see the closed crate inside the bakery. You see the open bakery door to the northeast. You lose sight of the door of number 2.

> talk to the baker
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. How's the bread today?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> 4

You say, “What did you see last night?” The baker replies, “At 4:41, I saw you walk along the street.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. How's the bread today?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> 2

You say, “How are you holding up?” The baker replies, “Doing all right, thank you.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. How's the bread today?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> walk to the porter
You are already within reach of the porter.

> talk to the porter
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I checked in on the baker. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> 4

You say, “What did you see last night?” The porter replies, “At 4:41, I saw you walk along the street.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. You saw me walk along the street?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?

> walk to the clerk

You reach the clerk. You see the closed door of number 2 to the southeast. You lose sight of the crate. You lose sight of the bakery door.

> talk to the clerk
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. The porter told me they saw me walk along the street.
  7. I checked in on the baker. They said they felt fine.
  8. The baker told me they saw me walk along the street.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> 4

You say, “What did you see last night?” The clerk replies, “At 20:40, I heard a heavy thud.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. You heard a heavy thud?
  7. The porter told me they saw me walk along the street.
  8. I checked in on the baker. They said they felt fine.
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
  6. The clerk told me they heard a heavy thud.
  7. The porter told me they saw me walk along the street.
  8. I checked in on the baker. They said they felt fine.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> 4

You say, “What did you see last night?” The guest replies, “At 20:40, I heard a heavy thud.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. You heard a heavy thud?
  7. The clerk told me they heard a heavy thud.
  8. The porter told me they saw me walk along the street.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> wait an hour

You wait.
You lose sight of the baker. You lose sight of the porter.
You stop waiting. You see Tansy Mossgrove to the south.

> wait an hour

You wait.
You lose sight of Tansy Mossgrove.
You stop waiting. You see Wren Wickerby to the south.

> walk to wren wickerby

You walk toward Wren Wickerby. Your destination moved. You pause. You see the closed door of the bookshop to the southwest. Wren Wickerby draws closer. You see Tansy Mossgrove to the north. You see the closed door of number 4 to the southeast.

> walk to wren wickerby

You reach Wren Wickerby. You see the closed door of number 6 to the southeast. Wren Wickerby is now here. Tansy Mossgrove takes a step. You see the closed door of number 5 to the southwest. You lose sight of the clerk. You lose sight of the guest.

> hi wren wickerby

You introduce yourself to Wren Wickerby. Tansy Mossgrove draws closer.

> talk to wren wickerby
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. The guest told me they heard a heavy thud.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 4

You say, “What did you see last night?” Wren Wickerby replies, “I didn't see or hear anything out of the way last night.” Tansy Mossgrove draws closer.
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. The guest told me they heard a heavy thud.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 2

You say, “How are you holding up?” Wren Wickerby replies, “Doing all right, thank you.” Tansy Mossgrove is now here.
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

> look
You are on the street.
You see the closed door of the bookshop to the west.
You see the closed door of the greengrocer's to the northwest.
You see the mint planter with new leaves to the northwest.
You see the street phone to the north.
You see Alder Teacombe lying still to the south.
You see the closed door of number 6 to the southeast.
You see Wren Wickerby here.
You see the closed door of number 2 to the northeast.
You see Tansy Mossgrove here.
You see the closed door of number 4 to the east.
You see the closed door of number 5 to the southwest.
. .   ? ? ?
Y .   ? ? ?
. T   ? ? ?
? .   ? ? ?
+ .   + ? ?
+ @aa + ? ?
+ .   + ? ?
? a   ? ? ?

> hi tansy mossgrove

You introduce yourself to Tansy Mossgrove.

> talk to tansy mossgrove
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I checked in on Wren Wickerby. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 4

You say, “What did you see last night?” Tansy Mossgrove replies, “I was at home all evening. Ask Bramble Oakhollow. They saw me there.”
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I checked in on Wren Wickerby. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.

> 2

You say, “How are you holding up?” Tansy Mossgrove replies, “Doing all right, thank you.”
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

> go into the greengrocer's

You walk toward the greengrocer's. You see the clerk sitting to the northwest. You see the guest sitting to the northwest. You lose sight of the door of number 6. You lose sight of the door of number 5.
You go into the greengrocer's. You see Bramble Oakhollow here. You see the flat iron here.

> talk to bramble oakhollow
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. Tansy Mossgrove said you saw them at home last evening. Is that right?
  7. I checked in on Tansy Mossgrove. They said they felt fine.
  8. I checked in on Wren Wickerby. They said they felt fine.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> 6

You say, “Tansy Mossgrove said you saw them at home last evening. Is that right?” Bramble Oakhollow replies, “I don't remember seeing that.” You feel low.
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I checked in on Tansy Mossgrove. They said they felt fine.
  7. I checked in on Wren Wickerby. They said they felt fine.
  8. The guest told me they heard a heavy thud.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?

> examine the flat iron

You find the flat iron on the ground here.

> look
You are in the greengrocer's.
You feel low.
You see Bramble Oakhollow here.
You see the flat iron here.
? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> go out to the street

You go out onto the street. You see the closed door of the bookshop to the southwest. You see the clerk sitting to the northwest. You see the closed door of the greengrocer's to the west. You see the guest sitting to the northwest. You see the mint planter with new leaves to the northwest. You see the street phone to the north. You see Alder Teacombe lying still to the south. You see the closed door of number 2 to the east. You see the closed door of number 4 to the southeast.

> look
You are on the street.
You feel low.
You see the closed door of the bookshop to the southwest.
You see the clerk sitting to the northwest.
You see the closed door of the greengrocer's to the west.
You see the guest sitting to the northwest.
You see the mint planter with new leaves to the northwest.
You see the street phone to the north.
You see Alder Teacombe lying still to the south.
You see the closed door of number 2 to the east.
You see the closed door of number 4 to the southeast.
.  . ? ? ?
Y  . ? ? ?
.  T ? ? ?
aa . # ? ?
+  @ + ? ?
+  . + ? ?
?  . ? ? ?
?  a ? ? ?

> walk to the door of number 4

You reach the door of number 4. You see the closed door of number 6 to the southeast. You see the closed door of number 5 to the southwest. You lose sight of the clerk. You lose sight of the guest.

> knock on the door of number 4

You knock on the door of number 4. Tansy Mossgrove opens the door and lets you in. You are in Tansy Mossgrove's home, at 4 Honeysuckle Row. You see Tansy Mossgrove here. You see the marble bookend here.

> look
You are in Tansy Mossgrove's home, at 4 Honeysuckle Row.
You feel low.
You see Tansy Mossgrove here.
You see the marble bookend here.
? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> examine the marble bookend

You find the marble bookend on the ground here, a chip off one corner, freshly broken.

> accuse tansy mossgrove on the street with the marble bookend

You tell Tansy Mossgrove, “It was you, on the street, with the marble bookend.” It all fits at last. Tansy Mossgrove did it, in the street at the far end of Honeysuckle Row, with the marble bookend, because they had a secret that Alder Teacombe had found out. The town breathes out, and remembers Alder Teacombe kindly.

> story
The day so far: Alder Teacombe is dead. I met Wren Wickerby. I met Tansy Mossgrove. I found out that what Tansy Mossgrove told me wasn't true. Tansy Mossgrove let me in. I named Tansy Mossgrove as the one who did it, and it all came out.

> book
The Book of a Life
A stranger's days in a village of 10 on Honeysuckle Row, after Hamlet.

Chapter 1 — The story begins

Day 1 of spring, year 1
I met the porter. The day passed quietly at home.

Chapter 2 — A death · Questions · The conscience caught · The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 2 of spring, year 1, so far
Alder Teacombe is dead. I met Wren Wickerby. I met Tansy Mossgrove. I found out that what Tansy Mossgrove told me wasn't true. Tansy Mossgrove let me in. I named Tansy Mossgrove as the one who did it, and it all came out.
```
