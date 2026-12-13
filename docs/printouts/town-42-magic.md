# Seed 42, Moonwell Row: the hedge magic mod alone

**Written after playing — summary and spoilers, not game output.**

Seed 42 with the hedge magic mod, a pack of words and lists with no rules of its own. It keeps the base town's shape: ten people, the same homes, the same past and the same jobs. But the people have the mod's names, the street is Moonwell Row, the bookshop is a charm shop and the police station is a warden's lodge. Julia Achterberg, the constable, is Malik Rahman, the warden; Lina Rossi is Rowan Popescu, Luis Moreau is Anwen Popescu and Caspian Osei, the greengrocer, is Yuki Thistlewood; Kenji Moreau keeps his name. The clerk's keepsake is a silver locket rather than the base game's pocket mirror, so where the base game looks in the mirror the player examines the locket.

It was played again at the old-save clean-up (11 December 2026), at version 269, with the same commands as [the base game alone](town-42-base-game.md), names changed. The town does the same things, told in the pack's folksy voice: the porter's “Fair to middling, and glad of it.” for “Doing all right, thank you.”, and Rowan Popescu pats the player's arm: “Bless you, no.” Kenji Moreau practises his forms in the morning, as in the base game. **Nobody dies. This quiet day is told after Twelfth Night (the base game's, after As You Like It: which play fits a quiet day is seeded).**

This is one of [the printouts of mods stacking](README.md). **Recorded again on 12 December 2026** from the same commands, after hobby trips and days off came in. Luis Moreau has the day off and spends longer at the bakery. Also, during the wait until late evening, two townsfolk come into view to the south to practise yo-yo and dancing, and go again.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-magic.txt](scripts/town-42-magic.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod hedge-magic -seed 42 < docs/printouts/scripts/town-42-magic.txt
```

```
A look at your town (seed 42)
  Present day, with a little folk magic. A village where a brew for a cough is as ordinary as bread.
  A village of 10 people on Moonwell Row, with the bakery, a charm shop, a greengrocer's and a warden's lodge.
  Moonwell Row began as a moonlit market for herbs, and the herb sellers never quite left.
  The bakery has stood here for seventy years; the charm shop opened twenty-four years ago, the greengrocer's twelve and the warden's lodge twenty-one.
  Kenji Moreau: walking out with Malik Rahman, a man, lives at 5 Moonwell Row.
  Anwen Popescu: lives at 2 Moonwell Row.
  Malik Rahman: the warden at the warden's lodge, walking out with Kenji Moreau, a man, lives at 8 Moonwell Row.
  You are Leopold Ashgrove, a drifter. You are a trans man.
  You've lived here a while, and know most faces. You find yourself thinking how good it would be to have this street's trust.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed door of the greengrocer's.
  • To the east: a closed painted door.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: an open painted food basket, an open laying coop, the porter, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food basket: a carrot.
  • Familiar faces: the clerk, the guest, and the porter.

.  .             # ? ?
y  @             + ? ?
.  T             # ? ?
aa a             ? ? ?
+  c*            ? ? ?
?  ************c ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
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
  practise painting // spend time on one of your interests
  practise music // spend time on one of your interests
  walk to the clerk // walk over there
  examine the clerk // take a closer look
  examine the painted door // take a closer look
  open the painted door // open it
  knock on the painted door // knock and see who answers
  walk to the hamburger egg // walk over there
  examine the hamburger egg // take a closer look
  walk to the meatball egg // walk over there
  examine the meatball egg // take a closer look
  walk to the ham egg // walk over there
  examine the ham egg // take a closer look
  walk to the lamb chop egg // walk over there
  examine the lamb chop egg // take a closer look
  walk to the painted food basket // walk over there
  examine the painted food basket // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
  walk to the laying coop // walk over there
  examine the laying coop // take a closer look
  walk to the door of the greengrocer's // walk over there
  examine the door of the greengrocer's // take a closer look
  examine the mint planter // take a closer look
  water the mint planter // water the plant
  walk to the porter // walk over there
  examine the porter // take a closer look
  walk to the carrot // walk over there
  examine the carrot // take a closer look
  examine the street phone // take a closer look
  call the warden's lodge // phone them
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> walk to the porter

You reach the porter. The porter looks up and sees it's you. The painted door is now open.
  • Inside the bakery: a closed cupboard.
  • Beside you: the porter.
  • You notice Yuki Thistlewood to the south, a familiar face (the greengrocer at the greengrocer's).

> hi porter

You say, “Hi.” The porter replies, “Well met again!”

> what's up, porter?

You ask, “What's up?” The porter replies, “Not a whisper, I'm afraid.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. The porter replies, “Bless you, no. Not today.”
What do you say?
  1. How are you holding up?
  2. Have you had a chance to talk with anyone lately?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask how she's holding up. The porter nods. “Fair to middling, and glad of it.”
What do you say?
  1. Have you had a chance to talk with anyone lately?
  2. What have you heard from other people?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> go into the bakery

You walk toward the bakery. The porter goes back to work.
  • Inside the bakery: a bakery phone and a prep bench.
  • Beside you: the baker.
You reach the bakery doorway.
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
  practise painting // spend time on one of your interests
  practise music // spend time on one of your interests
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
  call the warden's lodge // phone them
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things
  knead the dough // work dough at the prep bench

> open the cupboard

You open the cupboard. Inside lie a recipe book, a sack of flour, and a spatula.

> go out to the street

You head outside. You reach the bakery doorway.
  • Outside on the street: the clerk (at the table) and the guest (at the table).

> water the mint planter

You water the mint planter using its spout.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> tasks
Nobody has asked you for anything.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.
  • To the southeast: the closed Popescu door at number 2.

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

You say, “Hi.” The clerk grins. “Well, look who it is! Good to see you again.”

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
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask if there's anything you can help with. The clerk replies, “If you could bring me a mint sprig, I'd give you my old silver locket. I hardly use it.”
What do you say?
  1. How are you holding up?
  2. So you heard the baker check in on the porter?
  3. I checked in on the porter. She said she felt fine.
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> hi guest

You say, “Hi.” The guest beams. “Well met again!”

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
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” The guest doesn't answer straight away.
What do you say?
  1. Is there anything I can help you with?
  2. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  3. I checked in on the porter. She said she felt fine.
Type “talk to the guest” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask if there's anything you can help with. The guest replies, “Bless you, no. Not today.”
What do you say?
  1. What have you seen around here?
  2. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  3. I checked in on the porter. She said she felt fine.
Type “talk to the guest” for everything you could say.
Enter a number, or type cancel or another command to move on.

> wait until noon

You wait.
You notice Kenji Moreau to the south, a familiar face (walking out with Malik Rahman, a man).
Kenji Moreau moves slowly through a set of practised forms, striking at the air, turning, and striking again.
  • You notice Malik Rahman to the south, a familiar face (the warden at the warden's lodge).
Malik Rahman goes out of sight.
Kenji Moreau goes out of sight.
You notice Rowan Popescu to the south, a familiar face.
You stop waiting. Rowan Popescu passes close by.

> look
You are on the street.
  • To the west: the clerk (at the table) and the guest (at the table).
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket, the open laying coop, and Rowan Popescu.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the damp mint planter.
  • In the painted food basket: the carrot.
  • To the north: the street phone.
  • To the southeast: the closed Popescu door at number 2.
  • Familiar faces: the clerk, the guest, and Rowan Popescu.

.  .             # ? ?
y  .             ? ? ?
.  T             # ? ?
aa @             # ? ?
+  c*a           + ? ?
?  ************c ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?

> hi rowan popescu

You say, “Hi.” Rowan Popescu beams. “Well met again!”

> talk to rowan popescu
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
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 5

You say, “The clerk told me he heard the baker check in on the porter. She said she was having a hard time.” Rowan Popescu replies, “Hm. These things pass.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Rowan Popescu” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. Rowan Popescu pats your arm. “Bless you, no. Not today.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Rowan Popescu” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> keep waiting

You wait.
Kenji Moreau comes back into view, to the south.
Kenji Moreau goes out of sight.
Rowan Popescu goes out of sight.
Rowan Popescu comes back into view, to the north.
Kenji Moreau comes back into view, to the south.
Kenji Moreau goes out of sight.
Rowan Popescu goes out of sight.
  • To the north: the baker and the porter.
  • The baker is smiling.
You notice Ruth Castillo to the south, a familiar face (the charm-maker at the charm shop).
Ruth Castillo goes out of sight.
It is around noon now.

> walk to the mint planter

You walk toward the mint planter.
  • In the bakery doorway: the baker and the porter.
You reach the mint planter.
  • Beside you: the baker and the porter.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> go into the greengrocer's

You walk toward the greengrocer's.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Thistlewood door.
You go into the greengrocer's.
  • To the east: a shelf.
  • Beside you: Yuki Thistlewood.

> look
You are in the greengrocer's.
  • To the east: the shelf.
  • Beside you: Yuki Thistlewood.
  • Familiar face: Yuki Thistlewood (the greengrocer at the greengrocer's).

? #  # ? ?
# @a * . #
# .  . . #
? #  # # ?

> hi yuki thistlewood

You say, “Hi.” Yuki Thistlewood nods. “Hello again.”

> talk to yuki thistlewood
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
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 5

You say, “The clerk told me he heard the baker check in on the porter. She said she was having a hard time.” Yuki Thistlewood replies, “Hm. These things pass.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Yuki Thistlewood” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. Yuki Thistlewood replies, “No, thanks.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Yuki Thistlewood” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask how they're holding up. Yuki Thistlewood replies, “Not so good, to be honest. It's been a hard day.”
What do you say?
  1. What have you seen around here?
  2. Have you had a chance to talk with anyone lately?
  3. What have you heard from other people?
Type “talk to Yuki Thistlewood” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table), the guest (at the table), and the mint planter with new leaves.
  • To the north: the baker and the porter.

> wait until afternoon

You wait.
You notice Anwen Popescu here, a familiar face.
Anwen Popescu goes out of sight.
It is afternoon now.

> time
Day 1 of spring, year 1, 13:00 (afternoon).

> walk to the mint planter

You walk toward the mint planter.
  • To the north: the baker and the porter.
You reach the mint planter.
  • Inside the bakery: Anwen Popescu.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.

> wait an hour

You wait.
  • Inside the bakery: the baker and the porter.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.
  • In the bakery doorway: Anwen Popescu.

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
  practise painting // spend time on one of your interests
  practise music // spend time on one of your interests
  walk to the bakery phone // walk over there
  examine the bakery phone // take a closer look
  walk to the clerk // walk over there
  examine the clerk // take a closer look
  examine the painted door // take a closer look
  knock on the painted door // knock and see who answers
  walk to the hamburger egg // walk over there
  examine the hamburger egg // take a closer look
  walk to the meatball egg // walk over there
  examine the meatball egg // take a closer look
  walk to the ham egg // walk over there
  examine the ham egg // take a closer look
  walk to the lamb chop egg // walk over there
  examine the lamb chop egg // take a closer look
  walk to the painted food basket // walk over there
  examine the painted food basket // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
  walk to the laying coop // walk over there
  examine the laying coop // take a closer look
  walk to the door of the greengrocer's // walk over there
  examine the door of the greengrocer's // take a closer look
  examine the mint planter // take a closer look
  harvest the mint planter // pick what has grown
  walk to the baker // walk over there
  examine the baker // take a closer look
  walk to the porter // walk over there
  examine the porter // take a closer look
  walk to the prep bench // walk over there
  examine the prep bench // take a closer look
  walk to the carrot // walk over there
  examine the carrot // take a closer look
  examine the street phone // take a closer look
  examine Anwen Popescu // take a closer look
  greet Anwen Popescu // say hello
  talk to Anwen Popescu // choose something to say
  call the warden's lodge // phone them
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> harvest the mint planter

You harvest a mint sprig from the mint planter. The mint planter is now cut back to short stems.
  • Beside you: Anwen Popescu.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.

> give the mint sprig to the clerk

You give the mint sprig to the clerk. The clerk smiles and hands you the silver locket. You carry the silver locket.
  • To the south: Anwen Popescu.

> tasks
Nobody is waiting on you for anything now.
What you've done for people
  Brought the clerk a mint sprig for their silver locket.

> examine the silver locket

You find the silver locket in hand.
  • Anwen Popescu goes out of sight.

> look
You are on the street.
  • To the west: the clerk (at the table) and the guest (at the table).
  • The clerk is smiling.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket and the open laying coop.
  • You carry the silver locket.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the mint planter with clipped stems.
  • In the painted food basket: the carrot.
  • To the north: the street phone.
  • To the southeast: the closed Popescu door at number 2.
  • Familiar faces: the clerk and the guest.

.  .             # ? ?
y  .             ? ? ?
.  T             # ? ?
aa @             # ? ?
+  c*            + ? ?
?  ************c ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw you smile.
  6. I checked in on Yuki Thistlewood. They said they were having a hard time.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” The clerk doesn't answer straight away.
What do you say?
  1. What have you seen around here?
  2. Is there anything I can help you with?
  3. I checked in on Yuki Thistlewood. They said they were having a hard time.
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until evening

You wait.
  • To the north: the baker and the porter.
You stop waiting. Yuki Thistlewood passes close by.

> hi yuki thistlewood

You say, “Hi.” Yuki Thistlewood replies, “Hello again.”

> talk to yuki thistlewood
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw the clerk smile.
  6. I checked in on you. You said you were having a hard time.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 5

You say, “I saw the clerk smile.” Yuki Thistlewood replies, “Thanks for telling me.” You feel a small glow of pleasure. You're in good spirits.
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?
Type “talk to Yuki Thistlewood” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask, “What have you seen around here?” Yuki Thistlewood replies, “Not a whisper, I'm afraid.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Have you had a chance to talk with anyone lately?
Type “talk to Yuki Thistlewood” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until evening

You wait.
Yuki Thistlewood goes out of sight.
You stop waiting. Anwen Popescu passes close by.

> wait until evening

You wait.
Anwen Popescu goes out of sight.
It is evening now.
  • Ruth Castillo comes back into view, to the south.

> wait until evening
It is already evening.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: I brought the clerk what he'd asked for.

> wait until late evening

You wait.
  • To the north: the baker and the porter.
Ruth Castillo goes out of sight.
Malik Rahman comes back into view, to the south.
Anwen Popescu comes back into view, to the north.
Malik Rahman goes out of sight.
Anwen Popescu goes out of sight.
Yuki Thistlewood comes back into view, to the south.
  • Kenji Moreau comes back into view, to the south.
You see Yuki Thistlewood practising yo-yo.
You see Kenji Moreau practising dancing.
Kenji Moreau goes out of sight.
Yuki Thistlewood goes out of sight.
It is late evening now. The mint planter is now putting out new leaves.

> time
Day 1 of spring, year 1, 20:00 (late evening).

> go home

You head home.
  • Inside the bakery: the baker (sitting) and the porter (sitting).
You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> look
You are in your living room.
You're in good spirits.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You carry the silver locket.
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
Looking back on the day: I brought the clerk what he'd asked for. The evening passed pleasantly on the street.
You wake up. You slept well.

> time
Day 2 of spring, year 1, 4:08 (night).

> wait until morning

You wait.
Your good spirits settle.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • To the southwest: the guest (at the table).
  • In the bakery doorway: the baker and the porter.

> look
You are on the street.
You're hungry.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the east: the open painted door.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket, the open laying coop, and the street phone.
  • To the southwest: the guest (at the table) and the closed door of the greengrocer's.
  • You carry the silver locket.
  • To the west: the mint planter with new leaves.
  • In the bakery doorway: the baker and the porter.
  • In the painted food basket: the carrot.
  • Familiar faces: the guest, the baker, and the porter.

. .             #   ? .
Y @             /aa * T
. T             #   ? .
a .             ?   ? ?
+ c*            ?   ? ?
? ************c ?   ? ?
? .             ?   ? ?
? .             ?   ? ?
? .             ?   ? ?
? .             ?   ? ?
? .             ?   ? ?

> wait 90

You wait.
The baker is smiling.
  • To the south: the clerk.
The baker looks preoccupied.
The clerk sits down.
  • To the southwest: the clerk.
  • Beside you: the baker and the porter.

> walk to the clerk

You walk toward the clerk.
  • To the south: Ruth Castillo.
You reach the clerk. The clerk looks up and sees it's you. Ruth Castillo draws closer.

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

You ask the table, “What have you heard from other people?” The clerk replies, “I haven't heard a firsthand account I can pass on.” Ruth Castillo draws closer.

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw you sit down.
  6. I saw you smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a pig laying a bacon egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask if there's anything you can help with. The clerk replies, “Not any more. Thank you again for the mint sprig.” You feel a small glow of pleasure. You're in good spirits.
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Have you had a chance to talk with anyone lately?
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> story
Nothing much has happened today.

> book
The Book of a Life
A neighbour's days in a village of 10 on Moonwell Row, after Twelfth Night.

Chapter 1 — A familiar town
“If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1

Day 1 of spring, year 1
I brought the clerk what he'd asked for. The evening passed pleasantly on the street. The night passed peacefully at home.
```
