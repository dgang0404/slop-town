# Game 1: seed 42, Honeysuckle Row

**Written after playing — summary and spoilers, not game output.**

The investigation, found by the player's own eyes. The player meets the porter and spends a quiet day. Waiting on the street that night, they see Alder Teacombe fall, with Tansy Mossgrove beside them, and go to find the body before the town does. In the morning Tansy Mossgrove says they were at home all evening, as Bramble Oakhollow saw, and their eyes slip away as they say it. Bramble Oakhollow doesn't remember seeing that. The player waits by the Mossgrove door until Tansy comes home, is let in, finds the marble bookend with a fresh chip off one corner, and names Tansy. **Solved.**

**A record of version 98.** This game was played at content version 98, on 2 December 2026. The game has changed a great deal since: the same seed now makes other people, with other names, so the command below no longer plays this game, and its script stops making sense partway through. It's kept as it was played. For how seed 42's mystery plays now, see [the watching way](town-42-watching.md) and [the asking way](town-42-asking.md).

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It is played on easy, so the list of what you can do (“What can I do here?”) shows a note beside each action, and in the tidy layout (`-pretty`), with bullets grouping what you see by place. The player's commands are in [scripts/game-1.txt](scripts/game-1.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 42 < docs/printouts/scripts/game-1.txt
```

`-echo` prints each typed command, so the output reads as a transcript. Without it, a player at the keyboard sees the same thing with their own typing in place of the `>` lines. In a real terminal the tidy layout is on by default, and the place names are dimmed so the names stand out.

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

> look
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

> walk to the porter

You reach the porter.
  • Inside the bakery: the closed crate.
  • The bakery door is now open.
  • Beside you: the porter.
  • To the south: Bramble Oakhollow.
  • Known from around town: Bramble Oakhollow.

> hi porter

You introduce yourself to the porter.
  • In the bakery doorway: the baker.
  • To the north: the porter.
  • Known from around town: the baker.
  • Out of sight now: Bramble Oakhollow.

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

> 4

You say, “Is there anything I can help you with?” The porter replies, “If you could bring me a mint sprig, I'd give you my old pocket mirror. I hardly use it.”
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
  • Inside the bakery: the bakery phone.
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
  • Known from around town: the baker and the porter.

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

You head outside. You reach the bakery doorway.
  • Inside the bakery: the bakery phone and the crate.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • Known from around town: the clerk and the guest.
  • To the southwest: the closed door of the greengrocer's.
  • Out of sight now: the crate.

> walk to the mint planter
You are already within reach of the mint planter.

> water the mint planter

You water the mint planter using its spout.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> walk to the clerk

You walk toward the clerk.
  • Inside the bakery: the closed crate.
  • Out of sight now: the bakery phone.
You reach the clerk.
  • To the southeast: the closed Oakhollow door.
  • Out of sight now: the crate and the bakery door.

> talk to the table
What do you say? Enter a number, or type cancel or another command to move on.
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?

> 2

You ask the table, “What have you seen around here?” The clerk replies, “I heard the baker check in on the porter. They said they felt fine.”

> time
Day 1 of spring, year 1, 7:19 (early morning).

> wait until afternoon

You wait.
  • To the south: Cedric Puddlefoot.
  • Known from around town: Cedric Puddlefoot.
You stop waiting. Cedric Puddlefoot draws closer.

> look
You are on the street.
  • To the north: the baker, the porter, and the street phone.
  • To the west: the clerk (sitting) and the guest (sitting).
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the damp mint planter.
  • To the south: Cedric Puddlefoot.
  • To the southeast: the closed Oakhollow door.
  • Known from around town: the baker, the clerk, the guest, the porter, and Cedric Puddlefoot.

.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  .  + ? ?
?  .  ? ? ?
?  a  ? ? ?
?  .  ? ? ?

> wait until evening

You wait.
  • Out of sight now: Cedric Puddlefoot.
  • Out of sight now: the baker and the porter.
You stop waiting.
  • To the north: Cedric Puddlefoot.

> time
Day 1 of spring, year 1, 8:25 (morning).

> story
The day so far: I met the porter.

> go home

You head home.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • Beside you: Cedric Puddlefoot.
  • Out of sight now: the Oakhollow door.
  • Inside the bakery: the baker, the bakery phone, and the porter.
  • The baker is smiling.
  • To the south: Cedric Puddlefoot.
  • Known from around town: the porter.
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
Looking back on the day: I met the porter.
You wake up.

> time
Day 1 of spring, year 1, 16:33 (afternoon).

> go out

You go out onto the street.
  • Inside the bakery: the baker, the bakery phone, the porter, and Tansy Mossgrove.
  • To the southwest: the clerk (sitting), the closed door of the greengrocer's, and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the mint planter with new leaves.
  • To the south: the street phone.
  • Known from around town: Tansy Mossgrove.

> wait until evening

You wait.
It is evening now.
  • To the south: Wren Wickerby.
  • Known from around town: Wren Wickerby.

> time
Day 1 of spring, year 1, 17:00 (evening).

> wait until late evening

You wait.
  • Out of sight now: Wren Wickerby.
  • Out of sight now: Tansy Mossgrove.
The baker sits down. The porter sits down. The baker moves farther away. The porter moves farther away.
It is late evening now.

> time
Day 1 of spring, year 1, 20:00 (late evening).

> wait until night

You wait.
  • To the south: Alder Teacombe.
  • Known from around town: Alder Teacombe.
  • To the south: Tansy Mossgrove.
You stop waiting. Alder Teacombe is now lying still. Tansy Mossgrove moves farther away.

> walk to alder teacombe

You walk toward Alder Teacombe.
  • Inside the bakery: the closed crate.
  • Tansy Mossgrove draws closer.
  • Out of sight now: the baker, the bakery phone, and the porter.
  • To the southeast: the closed Oakhollow door.
  • Out of sight now: the crate, the bakery door, and Tansy Mossgrove.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Mossgrove door.
  • To the southeast: the closed Teacombe door.
  • To the southwest: the closed Briarwell door.
  • Out of sight now: the clerk and the guest.
You reach Alder Teacombe.
  • To the southeast: the closed Wickerby door.
  • To the southwest: the closed Puddlefoot door.
  • Out of sight now: the door of the greengrocer's and the Oakhollow door.

> examine alder teacombe

You find Alder Teacombe lying still. They aren't breathing. There's a bruise on the brow.

> look
You are on the street.
  • To the northwest: the closed door of the bookshop and the mint planter with new leaves.
  • To the north: the street phone.
  • To the south: Alder Teacombe (lying still).
  • To the east: the closed Teacombe door.
  • To the southeast: the closed Wickerby door.
  • To the southwest: the closed Puddlefoot door.
  • To the northeast: the closed Mossgrove door.
  • To the west: the closed Briarwell door.
  • Known from around town: Alder Teacombe.

. . ? ? ?
Y . ? ? ?
? T ? ? ?
? . ? ? ?
? . ? ? ?
+ . + ? ?
+ @ + ? ?
+ a + ? ?

> go home

You head home.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Oakhollow door.
  • Out of sight now: the Wickerby door and the Puddlefoot door.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • Out of sight now: the Teacombe door and the Briarwell door.
  • Out of sight now: the door of the bookshop and the Mossgrove door.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • Out of sight now: the Oakhollow door.
  • Inside the bakery: the baker (sitting), the bakery phone, and the porter (sitting).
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
Looking back on the day: I met the porter. The day passed quietly at home. I found Alder Teacombe lying still, and they weren't breathing.
You wake up.

> time
Day 2 of spring, year 1, 4:57 (night).

> wait until morning

You wait.
Word spreads along the street like a chill: Alder Teacombe has been found in the street at the far end of Honeysuckle Row, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone.
  • To the southwest: the clerk (sitting), the closed door of the greengrocer's, and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the mint planter with new leaves.
  • To the south: the street phone and Alder Teacombe (lying still).

> look
You are on the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone.
  • To the southwest: the clerk (sitting), the closed door of the greengrocer's, and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the mint planter with new leaves.
  • To the south: the street phone and Alder Teacombe (lying still).
  • Known from around town: the baker, the clerk, the guest, the porter, and Alder Teacombe.

.  . #   ? .
Y  @ a/a . T
.  T #   ? .
aa . ?   ? ?
+  . ?   ? ?
?  . ?   ? ?
?  . ?   ? ?
?  a ?   ? ?

> walk to the clerk

You walk toward the clerk.
  • Inside the bakery: the closed crate.
  • Out of sight now: the baker, the bakery phone, and the porter.
You reach the clerk.
  • To the southeast: the closed Oakhollow door.
  • Out of sight now: the crate and the bakery door.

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

You say, “What did you see last night?” The guest replies, “At 20:40, I heard a heavy thud.”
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

> what can I do here?
Available actions
  go north // walk one square north
  go south // walk one square south
  go west // walk one square west
  go home // walk back to where you live
  go into the bakery // walk there, opening doors on the way
  go into the greengrocer's // walk there, opening doors on the way
  examine the clerk // take a closer look
  introduce yourself to the clerk // tell them who you are
  talk to the clerk // choose something to say
  walk to the door of the greengrocer's // walk over there
  examine the door of the greengrocer's // take a closer look
  examine the guest // take a closer look
  introduce yourself to the guest // tell them who you are
  talk to the guest // choose something to say
  walk to the mint planter // walk over there
  examine the mint planter // take a closer look
  examine the street phone // take a closer look
  walk to Alder Teacombe // walk over there
  examine Alder Teacombe // take a closer look
  walk to the Oakhollow door // walk over there
  examine the Oakhollow door // take a closer look
  talk to the table // say something to everyone sitting there
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening

> walk to alder teacombe

You walk toward Alder Teacombe.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Mossgrove door.
  • To the southeast: the closed Teacombe door.
  • To the southwest: the closed Briarwell door.
  • Out of sight now: the clerk and the guest.
You reach Alder Teacombe.
  • To the southeast: the closed Wickerby door.
  • To the southwest: the closed Puddlefoot door.
  • To the north: Tansy Mossgrove.
  • Out of sight now: the door of the greengrocer's and the Oakhollow door.

> walk to the mossgrove door

You reach the Mossgrove door.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Oakhollow door.
  • Tansy Mossgrove takes a step.
  • Out of sight now: the Wickerby door and the Puddlefoot door.

> knock on the mossgrove door

You knock on the Mossgrove door. Nobody answers. Tansy Mossgrove moves farther away.

> look
You are on the street.
  • To the west: the closed door of the bookshop.
  • To the northwest: the closed door of the greengrocer's and the mint planter with new leaves.
  • To the north: the street phone and Tansy Mossgrove.
  • To the south: Alder Teacombe (lying still).
  • To the southeast: the closed Teacombe door.
  • To the northeast: the closed Oakhollow door.
  • To the east: the closed Mossgrove door.
  • To the southwest: the closed Briarwell door.
  • Known from around town: Alder Teacombe and Tansy Mossgrove.

. . ? ? ?
Y . ? ? ?
. T ? ? ?
? a ? ? ?
+ . + ? ?
+ @ + ? ?
+ . + ? ?
? a ? ? ?

> walk to tansy mossgrove

You walk toward Tansy Mossgrove. Your destination moved. You pause.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • Tansy Mossgrove takes a step.
  • Out of sight now: the Teacombe door and the Briarwell door.

> go into the bakery

You walk toward the bakery. Tansy Mossgrove takes a step.
  • Out of sight now: the door of the bookshop and the Mossgrove door.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • In the bakery doorway: Tansy Mossgrove.
  • Out of sight now: the Oakhollow door.
  • Inside the bakery: the baker, the bakery phone, the porter, and Tansy Mossgrove.
  • Out of sight now: the crate.
You reach the bakery doorway.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the closed crate.
  • Out of sight now: the door of the greengrocer's and Alder Teacombe.
You enter the bakery.
  • Out of sight now: the clerk, the guest, and the street phone.

> look
You are in the bakery.
  • Beside you: the baker, the porter, and Tansy Mossgrove.
  • To the east: the bakery phone.
  • To the north: the closed crate.
  • To the west: the open bakery door.
  • Outside on the street: the mint planter with new leaves.
  • Known from around town: the baker, the porter, and Tansy Mossgrove.

. ? # C    .
Y . / @aaa T
. ? # .    .
? ? ? .    .
? ? ? #    #
? ? ? ?    ?
? ? ? ?    ?
? ? ? ?    ?

> hi tansy mossgrove

You introduce yourself to Tansy Mossgrove.

> talk to tansy mossgrove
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

You say, “What did you see last night?” Tansy Mossgrove replies, “I was at home all evening. Ask Bramble Oakhollow. They saw me there.” As Tansy Mossgrove says it, their eyes flick away from yours.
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

> journal leads
Open leads

Day 2 of spring, year 1
Did Bramble Oakhollow see Tansy Mossgrove at home last evening, as Tansy Mossgrove said?

> go into the greengrocer's

You walk toward the greengrocer's. You reach the bakery doorway.
  • Inside the bakery: the baker, the bakery phone, the crate, the porter, and Tansy Mossgrove.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
You step onto the street.
  • To the southwest: the closed door of the greengrocer's.
  • To the south: Alder Teacombe (lying still).
  • Out of sight now: the crate.
  • Inside the bakery: the closed crate.
  • Out of sight now: the baker, the bakery phone, the porter, and Tansy Mossgrove.
  • To the southeast: the closed Oakhollow door.
  • Out of sight now: the crate and the bakery door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Mossgrove door.
You go into the greengrocer's.
  • Beside you: Bramble Oakhollow and the flat iron.

> look
You are in the greengrocer's.
  • Beside you: Bramble Oakhollow and the flat iron.
  • Known from around town: Bramble Oakhollow.

? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> talk to bramble oakhollow
What do you say? Enter a number, or type cancel or another command to move on.
  1. Hello.
  2. How are you holding up?
  3. Tansy Mossgrove said you saw them at home last evening. Is that right?
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.

> 3

You say, “Tansy Mossgrove said you saw them at home last evening. Is that right?” Bramble Oakhollow replies, “I don't remember seeing that.” You feel low.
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

> examine the flat iron

You find the flat iron on the ground here.

> go out to the street

You go out onto the street.
  • To the southwest: the closed door of the bookshop.
  • To the northwest: the clerk (sitting), the guest (sitting), and the mint planter with new leaves.
  • To the west: the closed door of the greengrocer's.
  • To the north: the street phone.
  • To the south: Alder Teacombe (lying still).
  • To the east: the closed Oakhollow door.
  • To the southeast: the closed Mossgrove door.

> walk to the mossgrove door

You reach the Mossgrove door.
  • To the southeast: the closed Teacombe door.
  • To the southwest: the closed Briarwell door.
  • Out of sight now: the clerk and the guest.

> knock on the mossgrove door

You knock on the Mossgrove door. Nobody answers.

> time
Day 2 of spring, year 1, 8:29 (morning).

> wait until afternoon

You wait.
You stop waiting.
  • To the south: Wren Wickerby.

> wait until afternoon

  • To the north: Tansy Mossgrove.
You stop waiting.
  • Beside you: Wren Wickerby.
  • Tansy Mossgrove draws closer.

> time
Day 2 of spring, year 1, 8:44 (morning).

> look
You are on the street.
You feel low.
  • To the west: the closed door of the bookshop.
  • To the northwest: the closed door of the greengrocer's and the mint planter with new leaves.
  • To the north: the street phone and Tansy Mossgrove.
  • To the south: Alder Teacombe (lying still).
  • To the southeast: the closed Teacombe door.
  • Beside you: Wren Wickerby.
  • To the northeast: the closed Oakhollow door.
  • To the east: the closed Mossgrove door.
  • To the southwest: the closed Briarwell door.
  • Known from around town: Alder Teacombe, Wren Wickerby, and Tansy Mossgrove.

. .  ? ? ?
Y .  ? ? ?
. Ta ? ? ?
? .  ? ? ?
+ .  + ? ?
+ @a + ? ?
+ .  + ? ?
? a  ? ? ?

> wait

Tansy Mossgrove draws closer.
  • Out of sight now: Wren Wickerby.

> wait

Tansy Mossgrove draws closer.

> knock on the mossgrove door

You knock on the Mossgrove door. Nobody answers.
  • Beside you: Tansy Mossgrove.

> look
You are on the street.
You feel low.
  • To the west: the closed door of the bookshop.
  • To the northwest: the closed door of the greengrocer's and the mint planter with new leaves.
  • To the north: the street phone.
  • To the south: Alder Teacombe (lying still).
  • To the southeast: the closed Teacombe door.
  • To the northeast: the closed Oakhollow door.
  • Beside you: Tansy Mossgrove.
  • To the east: the closed Mossgrove door.
  • To the southwest: the closed Briarwell door.
  • Known from around town: Alder Teacombe and Tansy Mossgrove.

. .  ? ? ?
Y .  ? ? ?
. T  ? ? ?
? .  ? ? ?
+ .  + ? ?
+ @a + ? ?
+ .  + ? ?
? a  ? ? ?

> talk to tansy mossgrove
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

> wait

  • Out of sight now: Tansy Mossgrove.

> wait

You wait.

> knock on the mossgrove door

You knock on the Mossgrove door. Tansy Mossgrove opens the door and lets you in. You are in Tansy Mossgrove's home, at 4 Honeysuckle Row.
  • Beside you: Tansy Mossgrove and the marble bookend.

> look
You are in Tansy Mossgrove's home, at 4 Honeysuckle Row.
You feel low.
  • Beside you: Tansy Mossgrove and the marble bookend.
  • Known from around town: Tansy Mossgrove.

? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> examine the marble bookend

You find the marble bookend on the ground here, a chip off one corner, freshly broken.

> what can I do here?
Available actions
  go east // walk one square east
  go south // walk one square south
  go out to the street // walk out, opening doors on the way
  go out // step outside your home
  examine Tansy Mossgrove // take a closer look
  introduce yourself to Tansy Mossgrove // tell them who you are
  talk to Tansy Mossgrove // choose something to say
  examine the marble bookend // take a closer look
  take the marble bookend // pick it up
  discreetly take the marble bookend // pick it up without being noticed
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening

> accuse tansy mossgrove on the street with the marble bookend

You tell Tansy Mossgrove, “It was you, on the street, with the marble bookend.” It all fits at last. Tansy Mossgrove did it, in the street at the far end of Honeysuckle Row, with the marble bookend, because they had a secret that Alder Teacombe had found out. The town breathes out, and remembers Alder Teacombe kindly.

> story
The day so far: I met Tansy Mossgrove. Tansy Mossgrove's eyes slipped away from mine as they told me. I found out that what Tansy Mossgrove told me wasn't true. Tansy Mossgrove let me in. I named Tansy Mossgrove as the one who did it, and it all came out.

> book
The Book of a Life
A stranger's days in a village of 10 on Honeysuckle Row, after Hamlet.

Chapter 1 — A death
“Something is rotten in the state of Denmark.” — Hamlet, Act 1, Scene 4

Day 1 of spring, year 1
I met the porter. The day passed quietly at home. I found Alder Teacombe lying still, and they weren't breathing. The day passed quietly at home.

Chapter 2 — Questions · The conscience caught · The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 2 of spring, year 1, so far
I met Tansy Mossgrove. Tansy Mossgrove's eyes slipped away from mine as they told me. I found out that what Tansy Mossgrove told me wasn't true. Tansy Mossgrove let me in. I named Tansy Mossgrove as the one who did it, and it all came out.
```
