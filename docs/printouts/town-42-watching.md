# Seed 42, Honeysuckle Row: the watching way

**Written after playing — summary and spoilers, not game output.**

The watching way. On the first day the player greets the porter, waters the mint planter, chats at the table and sleeps the afternoon away. In the evening they wait on the street by the bakery. As night comes they see Alma Delacroix fall at the far end of the street, with Wei Vasquez beside them, and the wait stops. From version 105 that's a moment of the player's story: “I saw Alma Delacroix fall.” Up close: no breath, and “a bruise on the brow, with a small cut where a corner struck”. In the morning the player asks nobody anything, so Wei has nobody to fear. They knock at the Vasquez door, Wei Vasquez lets them in, and beside them is a marble bookend, “a heavy block of marble, with sharp corners”, freshly chipped. **Solved by what the player saw, and the weapon fitting the wound.** The book is told after Twelfth Night: a stranger's days, with no questions in them.

This is one of [two ways through the same town](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-watching.txt](scripts/town-42-watching.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 42 < docs/printouts/scripts/town-42-watching.txt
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

> look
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

> 4

You say, “Is there anything I can help you with?” The porter replies, “If you could bring me a mint sprig, I'd give you my old pocket mirror. I hardly use it.”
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

> go out to the street

You head outside. You reach the bakery doorway.
  • Inside the bakery: the bakery phone, the crate, and the prep bench.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
  • To the south: the open community food stand.
  • To the southwest: the closed door of the greengrocer's.
  • In the community food stand: the apple.

> water the mint planter

You water the mint planter using its spout.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> walk to the clerk

You walk toward the clerk.
  • Inside the bakery: the closed crate.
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

> time
Day 1 of spring, year 1, 7:19 (early morning).

> wait until afternoon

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

> wait until evening

You wait.
Kenji Kowalski goes out of sight.
Kenji Kowalski comes back into view, to the north.
You stop waiting. Kenji Kowalski comes up to you.

> time
Day 1 of spring, year 1, 8:26 (morning).

> story
Nothing much has happened today.

> go home

You head home.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • To the south: Kenji Kowalski.
  • Inside the bakery: the baker, the bakery phone, the porter, and the prep bench.
  • The baker is smiling.
  • Kenji Kowalski moves farther away.
You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
You lie down and go to sleep.
You wake up.

> time
Day 1 of spring, year 1, 16:34 (afternoon).

> go out

You go out onto the street.
  • Inside the bakery: the baker, the bakery phone, the porter, the prep bench, and Wei Vasquez.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed door of the greengrocer's.
  • To the east: the open bakery door.
  • To the south: the open community food stand and the street phone.
  • To the west: the mint planter with new leaves.
  • In the community food stand: the apple.
  • Familiar face: Wei Vasquez.

> wait until evening

You wait.
It is evening now.
  • You notice Nora Wong to the south, a familiar face (the bookseller at the bookshop).

> time
Day 1 of spring, year 1, 17:00 (evening).

> wait until late evening

You stop waiting. Wei Vasquez comes up to you.
  • In the bakery doorway: the baker, the porter, and Wei Vasquez.
  • Nora Wong moves farther away.

> time
Day 1 of spring, year 1, 17:01 (evening).

> wait until night

You wait.
Nora Wong goes out of sight.
Wei Vasquez goes out of sight.
The baker sits down. The porter sits down.
  • Inside the bakery: the baker and the porter.
You notice Alma Delacroix to the south, a familiar face.
Wei Vasquez comes back into view, to the south.
You stop waiting. Alma Delacroix is now lying still. Wei Vasquez moves farther away.

> walk to alma delacroix

You walk toward Alma Delacroix.
  • Inside the bakery: the closed crate.
  • Wei Vasquez draws closer.
  • To the southeast: the closed Ali door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Lindqvist door.
You reach Alma Delacroix.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.

> examine alma delacroix

You find Alma Delacroix lying still. They aren't breathing. There's a bruise on the brow, with a small cut where a corner struck.

> look
You are on the street.
  • To the south: the open community food stand and Alma Delacroix (lying still).
  • To the northwest: the closed door of the bookshop and the mint planter with new leaves.
  • In the community food stand: the apple.
  • To the north: the street phone.
  • To the east: the closed Delacroix door.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.
  • To the northeast: the closed Vasquez door.
  • To the west: the closed Lindqvist door.
  • Familiar face: Alma Delacroix.

. .   ? ? ?
Y .   ? ? ?
? T   ? ? ?
? .   ? ? ?
? .   ? ? ?
+ .   + ? ?
+ @   + ? ?
+ c*a + ? ?

> go home

You head home.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Ali door.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • Inside the bakery: the baker (sitting), the bakery phone, the porter (sitting), and the prep bench.
You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: The day passed quietly at home. I saw Alma Delacroix fall. I found Alma Delacroix lying still, and they weren't breathing.
You wake up.

> time
Day 2 of spring, year 1, 4:57 (night).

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

> walk to alma delacroix

You walk toward Alma Delacroix.
  • Inside the bakery: the closed crate.
  • To the southeast: the closed Ali door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Lindqvist door.
You reach Alma Delacroix.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.

> walk to the vasquez door

You reach the Vasquez door.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Ali door.

> knock on the vasquez door

You knock on the Vasquez door. Wei Vasquez opens the door and lets you in. You are in Wei Vasquez's home, at 4 Honeysuckle Row.
  • Beside you: Wei Vasquez and the marble bookend.

> look
You are in Wei Vasquez's home, at 4 Honeysuckle Row.
  • Beside you: Wei Vasquez and the marble bookend.
  • Familiar face: Wei Vasquez.

? #   # ? ?
# @a* . . #
# .   . . #
? #   # # ?

> examine the marble bookend

You find the marble bookend on the ground here, a chip off one corner, freshly broken. It's a heavy block of marble, with sharp corners.

> accuse wei vasquez on the street with the marble bookend

You tell Wei Vasquez, “It was you, on the street, with the marble bookend.” It all fits at last. Wei Vasquez did it, in the street at the far end of Honeysuckle Row, with the marble bookend, because they had a secret that Alma Delacroix had found out. The town breathes out, and remembers Alma Delacroix kindly.

> story
The day so far: Wei Vasquez let me into their home. I found the marble bookend, and it bore the mark of what had been done. I named Wei Vasquez as the one who did it, and it all came out.

> book
The Book of a Life
A stranger's days in a village of 10 on Honeysuckle Row, after Twelfth Night.

Chapter 1 — A stranger in town
“If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1

Day 1 of spring, year 1
The day passed quietly at home. I saw Alma Delacroix fall. I found Alma Delacroix lying still, and they weren't breathing. The day passed quietly at home.

Day 2 of spring, year 1, so far
Wei Vasquez let me into their home. I found the marble bookend, and it bore the mark of what had been done. I named Wei Vasquez as the one who did it, and it all came out.
```
