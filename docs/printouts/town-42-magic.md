# Seed 42, Moonwell Row: the hedge magic mod alone

**Written after playing — summary and spoilers, not game output.**

Seed 42 with the hedge magic mod, a pack of words and lists with no rules of its own. It keeps the base town's shape: ten people, the same homes, the same past and the same jobs. But some of the people have the mod's names, the street is Moonwell Row, and the bookshop is a charm shop. Ruth Ali is Ruth Ashgrove here, Kenji Kowalski is Kenji Castillo, Wei Vasquez is Mira Vasquez, and Nora Wong is Marisol Silverleaf, the charm-maker. The clerk hopes “to learn the old charms my grandmother knew”, one of the mod's own hopes. The porter's keepsake happens to be the base game's silver locket.

The player plays the same day as in [the base game alone](town-42-base-game.md), with the names changed, and calls in at the charm shop. **Nobody dies. Familiar greetings no longer create new-meeting moments, so this quieter day is now told after Twelfth Night. The mod's A Midsummer Night's Dream remains available when the events fit it.**

This is one of [the printouts of mods stacking](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-magic.txt](scripts/town-42-magic.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod hedge-magic -seed 42 < docs/printouts/scripts/town-42-magic.txt
```

```
A look at your town (seed 42)
  Present day, with a little folk magic. A village where a brew for a cough is as ordinary as bread.
  A village of 10 people on Moonwell Row, with the bakery, a charm shop and a greengrocer's.
  Moonwell Row began as a moonlit market for herbs, and the herb sellers never quite left.
  The bakery has stood here for seventy years; the charm shop opened five years ago and the greengrocer's thirty-six.
  Tariq Fischer: walking out with Marisol Silverleaf, lives at 5 Moonwell Row.
  Ruth Ashgrove: the greengrocer at the greengrocer's, lives at 2 Moonwell Row.
  Marisol Silverleaf: the charm-maker at the charm shop, walking out with Tariq Fischer, lives at 8 Moonwell Row.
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
  • You notice Ruth Ashgrove to the south, a familiar face (the greengrocer at the greengrocer's).

> hi porter

You say, “Hello.” The porter replies, “Good to see you again.”
  • You notice the baker in the bakery doorway, a familiar face.
  • To the north: the porter.
  • Ruth Ashgrove goes out of sight.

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

You say, “Is there anything I can help you with?” The porter replies, “If you could bring me a mint sprig, I'd give you my old silver locket. I hardly use it.”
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

You open the crate. Inside lie a recipe book, a sack of flour, and a wooden spoon.

> go out to the street

You head outside. You reach the bakery doorway.
  • Inside the bakery: the bakery phone, the crate, and the prep bench.
  • In the crate: the recipe book, the sack of flour, and the wooden spoon.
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
  Bring the porter a mint sprig for their silver locket.

> walk to the clerk

You walk toward the clerk.
  • In the crate: the recipe book, the sack of flour, and the wooden spoon.
  • Inside the bakery: the open crate.
You reach the clerk.
  • To the southeast: the closed Ashgrove door.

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

You say, “What's been on your mind lately?” The clerk replies, “I'd like to learn the old charms my grandmother knew.”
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
You notice Kenji Castillo to the south, a familiar face.
You stop waiting. Kenji Castillo comes up to you.

> look
You are on the street.
  • To the north: the baker, the porter, and the street phone.
  • To the west: the clerk (sitting) and the guest (sitting).
  • To the south: the open community food stand and Kenji Castillo.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the damp mint planter.
  • In the community food stand: the apple.
  • To the southeast: the closed Ashgrove door.
  • Familiar faces: the baker, the clerk, the guest, the porter, and Kenji Castillo.

.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
aa @  # ? ?
+  a  + ? ?
?  .  ? ? ?
?  .  ? ? ?
?  c* ? ? ?

> hi kenji castillo

You say, “Hello.” Kenji Castillo replies, “Good to see you again.”

> talk to kenji castillo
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

You say, “What's been on your mind lately?” Kenji Castillo replies, “I'd like to know a great deal more than I do.”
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

You say, “Is there anything I can help you with?” Kenji Castillo replies, “Not right now, thanks.”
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
Kenji Castillo goes out of sight.
Kenji Castillo comes back into view, to the north.
You stop waiting. Kenji Castillo comes up to you.

> wait until noon

You wait.
Kenji Castillo goes out of sight.
  • To the north: the baker and the porter.
You notice Marisol Silverleaf to the south, a familiar face (the charm-maker at the charm shop).
Marisol Silverleaf goes out of sight.
It is around noon now.

> walk to the mint planter

You walk toward the mint planter.
  • In the bakery doorway: the baker and the porter.
  • In the crate: the recipe book, the sack of flour, and the wooden spoon.
  • Inside the bakery: the open crate.
  • To the northeast: the open bakery door.
You reach the mint planter.
  • Beside you: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> go into the greengrocer's

You walk toward the greengrocer's.
  • In the crate: the recipe book, the sack of flour, and the wooden spoon.
  • Inside the bakery: the open crate.
  • To the southeast: the closed Ashgrove door.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Vasquez door.
You go into the greengrocer's.
  • Beside you: Ruth Ashgrove.

> look
You are in the greengrocer's.
  • Beside you: Ruth Ashgrove.
  • Familiar face: Ruth Ashgrove (the greengrocer at the greengrocer's).

? #  # ? ?
# @a . . #
# .  . . #
? #  # # ?

> hi ruth ashgrove

You say, “Hello.” Ruth Ashgrove replies, “Good to see you again.”

> talk to ruth ashgrove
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

You say, “What's been on your mind lately?” Ruth Ashgrove replies, “I keep thinking of the day Alma Delacroix brought me what I'd asked for.” Ruth Ashgrove has a small smile at the corners of their mouth.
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

You say, “Is there anything I can help you with?” Ruth Ashgrove replies, “Not right now, thanks.”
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

You say, “How are you holding up?” Ruth Ashgrove replies, “Doing all right, thank you.”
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
  • To the southwest: the closed door of the charm shop.
  • To the west: the closed door of the greengrocer's.
  • In the community food stand: the apple.
  • To the east: the closed Ashgrove door.
  • To the southeast: the closed Vasquez door.

> go into the charm shop

You walk toward the charm shop.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Fischer door.
You go into the charm shop.
  • Beside you: Marisol Silverleaf.

> look
You are in the charm shop.
  • Beside you: Marisol Silverleaf.
  • Familiar face: Marisol Silverleaf (the charm-maker at the charm shop).

? #  # ? ?
# @a . . #
# .  . . #
? #  # # ?

> hi marisol silverleaf

You say, “Hello.” Marisol Silverleaf replies, “Good to see you again.”

> talk to marisol silverleaf
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. What's been on your mind lately?
  6. I checked in on Ruth Ashgrove. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
Enter a number, or type cancel or another command to move on.

> 5

You say, “What's been on your mind lately?” Marisol Silverleaf replies, “I keep thinking of the day Tariq Fischer brought me what I'd asked for.” Marisol Silverleaf has a small smile at the corners of their mouth.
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

You say, “Is there anything I can help you with?” Marisol Silverleaf replies, “Not right now, thanks.”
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

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the north: the baker, the porter, and the street phone.
  • To the south: the open community food stand.
  • To the west: the closed door of the charm shop.
  • To the northwest: the closed door of the greengrocer's and the damp mint planter.
  • In the community food stand: the apple.
  • To the southeast: the closed Delacroix door.
  • To the northeast: the closed Ashgrove door.
  • To the east: the closed Vasquez door.
  • To the southwest: the closed Fischer door.

> wait until afternoon

You wait.
It is afternoon now.

> time
Day 1 of spring, year 1, 13:00 (afternoon).

> walk to the mint planter

You walk toward the mint planter.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the north: the baker and the porter.
  • In the crate: the recipe book, the sack of flour, and the wooden spoon.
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
  • In the crate: the recipe book, the sack of flour, and the wooden spoon.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the open crate.
You enter the bakery.

> give the mint sprig to the porter

You give the mint sprig to the porter. The porter smiles and hands you the silver locket. You carry the silver locket.

> tasks
Nobody is waiting on you for anything now.
What you've done for people
  Brought the porter a mint sprig for their silver locket.

> use the silver locket

You spend a minute with the silver locket open. The portrait inside is you, true to the last detail. Strength: 6 of 10. Intellect: 6 of 10. Charm: 6 of 10. Coordination: 6 of 10. Perception: 6 of 10. Personality: outgoing 5, curious 5, careful 5, warm 5, nerves 5 (out of 10). Emotional endurance: 8 of 10, with 0 spent. Feelings: embarrassed 0, irritated 0, pleased 0 (out of 3). Mood: +0 (from -3 to +3).

> look
You are in the bakery.
  • Beside you: the baker, the porter, and the prep bench.
  • To the east: the bakery phone.
  • In the crate: the recipe book, the sack of flour, and the wooden spoon.
  • To the north: the open crate.
  • To the west: the open bakery door.
  • You carry the silver locket.
  • Outside on the street: the mint planter with clipped stems.
  • Familiar faces: the baker and the porter.

. ? # *c** .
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
  6. I saw Marisol Silverleaf give a small smile.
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
  • In the crate: the recipe book, the sack of flour, and the wooden spoon.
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

You say, “What's been on your mind lately?” Alma Delacroix replies, “I'd like people round here to think well of me.”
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
  • You notice Tariq Fischer to the south, a familiar face (walking out with Marisol Silverleaf).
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
Tariq Fischer goes out of sight.
Ruth Ashgrove comes back into view, to the south.
Ruth Ashgrove goes out of sight.
You stop waiting. Alma Delacroix comes up to you.
  • Inside the bakery: the baker and the porter.
  • In the bakery doorway: Alma Delacroix.

> wait until evening

You wait.
Alma Delacroix goes out of sight.
You notice Mira Vasquez to the south, a familiar face.
You stop waiting. Mira Vasquez comes up to you.

> wait until evening

You wait.
It is evening now.
  • Marisol Silverleaf comes back into view, to the south.
  • Inside the bakery: Mira Vasquez.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: The morning passed quietly on the street. I brought the porter what they'd asked for.

> wait until late evening

You stop waiting. Mira Vasquez comes up to you.
  • In the bakery doorway: the baker, the porter, and Mira Vasquez.
  • Marisol Silverleaf moves farther away.

> time
Day 1 of spring, year 1, 17:01 (evening).

> go home

You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> look
You are in your living room.
You carry the silver locket.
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
Looking back on the day: The morning passed quietly on the street. I brought the porter what they'd asked for.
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
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed door of the greengrocer's.
  • To the east: the open bakery door.
  • To the south: the open community food stand and the street phone.
  • To the west: the mint planter with new leaves.
  • In the community food stand: the apple.

> look
You are on the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (sitting), the guest (sitting), and the closed door of the greengrocer's.
  • To the east: the open bakery door.
  • To the south: the open community food stand and the street phone.
  • You carry the silver locket.
  • To the west: the mint planter with new leaves.
  • In the community food stand: the apple.
  • Familiar faces: the baker, the clerk, the guest, and the porter.

.  .  #   ? .
Y  @  a/a * T
.  T  #   ? .
aa .  ?   ? ?
+  .  ?   ? ?
?  .  ?   ? ?
?  .  ?   ? ?
?  c* ?   ? ?

> walk to the clerk

You walk toward the clerk.
  • In the crate: the recipe book, the sack of flour, and the wooden spoon.
  • Inside the bakery: the open crate.
You reach the clerk.
  • To the southeast: the closed Ashgrove door.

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
A stranger's days in a village of 10 on Moonwell Row, after Twelfth Night.

Chapter 1 — A stranger in town
“If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1

Day 1 of spring, year 1
The morning passed quietly on the street. I brought the porter what they'd asked for. The day passed quietly at home.
```
