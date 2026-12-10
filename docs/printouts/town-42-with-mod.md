# Seed 42, Honeysuckle Row: the same day, with the mystery mod

**Written after playing — summary and spoilers, not game output.**

The same town and the same first day as [the base game alone](town-42-base-game.md), with the murder mystery mod on top. Every command of the first day is the same, and so is everything the town does that day. The mod adds only its own things: a garden trowel in the bakery cupboard, a flat iron at the greengrocer's, and its tense voice (“Oh. It's you. Good.”, “No. Not today.”). The player goes home and sleeps through the night of the crime.

In the morning, word comes that Lina Rossi has been found lying still at the far end of the street. The player examines the body (“a bruise on the brow, with a small cut where a corner struck”) and asks the clerk (once they're back at the table from breakfast), the guest, the baker and the porter what they saw last night. The clerk and the guest saw the porter walk along the street at 22:40, and the baker at 22:37: the porter going home to bed. Nobody saw anything else. Caspian Osei lets the player in, says they were at home all evening and names Luis Moreau as their witness. A marble bookend lies on their floor, a chip freshly broken off one corner. Luis Moreau doesn't remember seeing Caspian at home. Back at the Osei door, Caspian, who now fears the player, opens it a crack and shuts it again. The player waits on the street until Caspian comes up in the afternoon, and names them, with the bookend, on the street. **Solved by asking and finding the weapon, on the second day. The same town's book is now told after Hamlet.**

This is one of [two runs that show the mod stacking on the base game](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-with-mod.txt](scripts/town-42-with-mod.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 42 < docs/printouts/scripts/town-42-with-mod.txt
```

```
A look at your town (seed 42)
  Present day. A working village, busy on weekdays and slow on Sundays.
  A village of 10 people on Honeysuckle Row, with the bakery, a bookshop and a greengrocer's.
  Honeysuckle Row grew up around a chapel that became a library, then a chapel again.
  The bakery has stood here for seventy years; the bookshop opened twenty-four years ago and the greengrocer's twelve.
  Kenji Moreau: walking out with Julia Achterberg, a man, lives at 5 Honeysuckle Row.
  Luis Moreau: the greengrocer at the greengrocer's, lives at 2 Honeysuckle Row.
  Julia Achterberg: the bookseller at the bookshop, walking out with Kenji Moreau, a man, lives at 8 Honeysuckle Row.
  You are Oskar Novak, a drifter. You are a trans man.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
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
+  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  c*            ? ? ?
?  ************c ? ? ?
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
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> walk to the porter

You reach the porter. The porter looks up and sees it's you. The painted door is now open.
  • Inside the bakery: a closed cupboard.
  • Beside you: the porter.
  • You notice Luis Moreau to the south, a familiar face (the greengrocer at the greengrocer's).

> hi porter

You say, “Hi.” The porter replies, “Oh. It's you. Good.”

> what's up, porter?

You ask, “What's up?” The porter replies, “Nothing. I've kept my head down.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. The porter replies, “No. Not today.”
What do you say?
  1. How are you holding up?
  2. Have you had a chance to talk with anyone lately?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask how she's holding up. The porter gives a tight nod. “Holding together. Just about.”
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

> what can I do here?
Available actions
  go north // walk one square north
  go east // walk one square east
  go south // walk one square south
  go west // walk one square west
  go home // walk back to where you live
  go out to the street // walk out, opening doors on the way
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
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things
  knead the dough // work dough at the prep bench

> open the cupboard

You open the cupboard. Inside lie a recipe book, a sack of flour, a spatula, and a garden trowel.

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
  • To the southeast: the closed Moreau door at number 2.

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

You ask if there's anything you can help with. The clerk replies, “If you could bring me a mint sprig, I'd give you my old pocket mirror. I hardly use it.”
What do you say?
  1. How are you holding up?
  2. So you heard the baker check in on the porter?
  3. I checked in on the porter. She said she felt fine.
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> hi guest

You say, “Hi.” The guest looks up sharply. “Oh. It's you. Good.”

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

You ask if there's anything you can help with. The guest replies, “No. Not today.”
What do you say?
  1. What have you seen around here?
  2. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  3. I checked in on the porter. She said she felt fine.
Type “talk to the guest” for everything you could say.
Enter a number, or type cancel or another command to move on.

> wait until noon

You wait.
You notice Lina Rossi to the south, a familiar face.
You stop waiting. Lina Rossi passes close by.

> look
You are on the street.
  • To the west: the clerk (at the table) and the guest (at the table).
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket, the open laying coop, and Lina Rossi.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the damp mint planter.
  • In the painted food basket: the carrot.
  • To the north: the street phone.
  • To the southeast: the closed Moreau door at number 2.
  • Familiar faces: the clerk, the guest, and Lina Rossi.

.  .             # ? ?
y  .             ? ? ?
.  T             # ? ?
aa @             # ? ?
+  a             + ? ?
?  .             ? ? ?
?  .             ? ? ?
?  c*            ? ? ?
?  ************c ? ? ?
?  .             ? ? ?

> hi lina rossi

You say, “Hi.” Lina Rossi looks up sharply. “Oh. It's you. Good.”

> talk to lina rossi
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

You say, “The clerk told me he heard the baker check in on the porter. She said she was having a hard time.” Lina Rossi replies, “Hm. These things pass.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Lina Rossi” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. Lina Rossi waves you off. “No. Not today.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Lina Rossi” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until noon

You wait.
You notice Kenji Moreau to the south, a familiar face (walking out with Julia Achterberg, a man).
Kenji Moreau goes out of sight.
Lina Rossi goes out of sight.
You notice Julia Achterberg to the south, a familiar face (the bookseller at the bookshop).
Julia Achterberg goes out of sight.
Lina Rossi comes back into view, to the north.
You stop waiting. Lina Rossi passes close by.
  • Kenji Moreau comes back into view, to the south.

> wait until noon

You wait.
Kenji Moreau goes out of sight.
Lina Rossi goes out of sight.
  • To the north: the baker and the porter.
  • The baker is smiling.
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
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Osei door.
You go into the greengrocer's.
  • To the east: a shelf.
  • Beside you: Luis Moreau and a flat iron.

> look
You are in the greengrocer's.
  • To the east: the shelf.
  • Beside you: Luis Moreau and the flat iron.
  • Familiar face: Luis Moreau (the greengrocer at the greengrocer's).

? #   # ? ?
# @a* * . #
# .   . . #
? #   # # ?

> hi luis moreau

You say, “Hi.” Luis Moreau looks up sharply. “Oh. It's you. Good.”

> talk to luis moreau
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

You say, “The clerk told me he heard the baker check in on the porter. She said she was having a hard time.” Luis Moreau replies, “Hm. These things pass.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Luis Moreau” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. Luis Moreau waves you off. “No. Not today.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Luis Moreau” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask how they're holding up. Luis Moreau gives a tight nod. “Holding together. Just about.”
What do you say?
  1. What have you seen around here?
  2. Have you had a chance to talk with anyone lately?
  3. What have you heard from other people?
Type “talk to Luis Moreau” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table), the guest (at the table), and the mint planter with new leaves.
  • To the north: the baker and the porter.

> wait until afternoon

You wait.
You stop waiting. Caspian Osei passes close by.
  • Familiar face: Caspian Osei.

> time
Day 1 of spring, year 1, 12:35 (around noon).

> walk to the mint planter

You walk toward the mint planter.
You reach the mint planter.
  • Inside the bakery: the baker and the porter.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.
  • Beside you: Caspian Osei.

> wait an hour

You wait.
You stop waiting. Caspian Osei passes close by.
  • Beside you: the baker and the porter.
  • In the bakery doorway: Caspian Osei.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.
  • Beside you: Caspian Osei.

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
  walk to the bakery phone // walk over there
  examine the bakery phone // take a closer look
  walk to the clerk // walk over there
  examine the clerk // take a closer look
  examine the painted door // take a closer look
  close the painted door // close it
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
  examine the baker // take a closer look
  greet the baker // say hello
  talk to the baker // choose something to say
  give my number to the baker // let them phone you
  examine the porter // take a closer look
  greet the porter // say hello
  talk to the porter // choose something to say
  give my number to the porter // let them phone you
  walk to the prep bench // walk over there
  examine the prep bench // take a closer look
  walk to the carrot // walk over there
  examine the carrot // take a closer look
  examine the street phone // take a closer look
  examine Caspian Osei // take a closer look
  greet Caspian Osei // say hello
  talk to Caspian Osei // choose something to say
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> harvest the mint planter

You harvest a mint sprig from the mint planter. The mint planter is now cut back to short stems.
  • To the south: Caspian Osei.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.

> give the mint sprig to the clerk

You give the mint sprig to the clerk. The clerk smiles and hands you the pocket mirror. You carry the pocket mirror. Caspian Osei moves farther away.

> tasks
Nobody is waiting on you for anything now.
What you've done for people
  Brought the clerk a mint sprig for their pocket mirror.

> look in the mirror

You spend a minute looking yourself over in the pocket mirror. Strength: 2 of 10. Intellect: 4 of 10. Charm: 8 of 10. Coordination: 6 of 10. Perception: 4 of 10. Personality: outgoing 9, curious 6, careful 5, warm 6, nerves 2 (out of 10). Emotional endurance: 3 of 10, with 0 spent. Feelings: embarrassed 0, irritated 0, pleased 0 (out of 3). Mood: +0 (from -3 to +3).
  • Caspian Osei goes out of sight.

> look
You are on the street.
  • To the west: the clerk (at the table) and the guest (at the table).
  • The clerk is smiling.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket and the open laying coop.
  • You carry the pocket mirror.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the mint planter with clipped stems.
  • To the north: the baker, the porter, and the street phone.
  • In the painted food basket: the carrot.
  • To the southeast: the closed Moreau door at number 2.
  • Familiar faces: the clerk, the guest, the baker, and the porter.

.  .             # ? ?
y  aa            ? ? ?
.  T             # ? ?
aa @             # ? ?
+  .             + ? ?
?  .             ? ? ?
?  .             ? ? ?
?  c*            ? ? ?
?  ************c ? ? ?
?  .             ? ? ?

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw you smile.
  6. I checked in on Luis Moreau. They said they felt fine.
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
  3. I checked in on Luis Moreau. They said they felt fine.
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until evening

You wait.
You notice Imani Kowalski to the south, a familiar face.
You stop waiting. Imani Kowalski passes close by.

> hi imani kowalski

You say, “Hi.” Imani Kowalski looks up sharply. “Oh. It's you. Good.”

> talk to imani kowalski
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw the clerk smile.
  6. I checked in on Luis Moreau. They said they felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 5

You say, “I saw the clerk smile.” Imani Kowalski replies, “Thanks for telling me.” You feel a small glow of pleasure. You're in good spirits.
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. I checked in on Luis Moreau. They said they felt fine.
Type “talk to Imani Kowalski” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. Imani Kowalski replies, “No. Not today.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. I checked in on Luis Moreau. They said they felt fine.
Type “talk to Imani Kowalski” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until evening

You wait.
Imani Kowalski goes out of sight.
Imani Kowalski comes back into view, to the north.
You stop waiting. Imani Kowalski passes close by.

> wait until evening

You wait.
Imani Kowalski goes out of sight.
  • To the north: the baker and the porter.
You stop waiting. Luis Moreau passes close by.

> wait until evening

You wait.
Luis Moreau goes out of sight.
It is evening now.
  • Julia Achterberg comes back into view, to the south.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: I brought the clerk what he'd asked for. The afternoon passed pleasantly on the street.

> wait until late evening

You wait.
  • To the north: the baker and the porter.
Julia Achterberg goes out of sight.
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
  • You carry the pocket mirror.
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
Looking back on the day: I brought the clerk what he'd asked for. The afternoon passed pleasantly on the street.
Your good spirits settle.
You wake up.

> time
Day 2 of spring, year 1, 4:08 (night).

> wait until morning

You wait.
Word spreads along the street like a chill: Lina Rossi has been found in the street at the far end of Honeysuckle Row, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • To the southwest: the guest (at the table).
  • In the bakery doorway: the baker and the porter.
  • To the south: Lina Rossi (lying still).

> look
You are on the street.
You're hungry.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the east: the open painted door.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket, the open laying coop, the street phone, and Lina Rossi (lying still).
  • To the southwest: the guest (at the table) and the closed door of the greengrocer's.
  • You carry the pocket mirror.
  • To the west: the mint planter with new leaves.
  • In the bakery doorway: the baker and the porter.
  • In the painted food basket: the carrot.
  • Familiar faces: the guest, the baker, the porter, and Lina Rossi.

. .             #   ? .
Y @             /aa * T
. T             #   ? .
a .             ?   ? ?
+ .             ?   ? ?
? .             ?   ? ?
? .             ?   ? ?
? c*            ?   ? ?
? ************c ?   ? ?
? a             ?   ? ?

> walk to lina rossi

You walk toward Lina Rossi.
  • To the southeast: the closed Rossi door.
  • To the southwest: the closed Moreau door at number 5.
  • To the southeast: the closed Achterberg door.
  • To the southwest: the closed Kowalski door.
  • To the southwest: the closed door of number 9.
  • To the southeast: the closed door of number 10.
You reach Lina Rossi.
  • To the southwest: the closed door of number 11.
  • To the southeast: the closed door of number 12.

> examine lina rossi

You find Lina Rossi lying still. She isn't breathing. There's a bruise on the brow, with a small cut where a corner struck.

> walk to the street phone

You walk toward the street phone.
  • To the northwest: the guest (at the table).
You reach the street phone.

> wait 90

You wait.
Julia Achterberg comes back into view, to the south.
Julia Achterberg goes out of sight.
  • To the north: the baker and the porter.
  • The baker is smiling.
  • To the south: the clerk.
The baker looks preoccupied.
The clerk sits down.
  • To the west: the clerk.

> walk to the clerk
You are already within reach of the clerk.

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

> cancel
Cancelled.

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. I saw you sit down.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a pig laying a bacon egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask, “What did you see last night?” The clerk replies, “At 22:40, I saw the porter walk along the street.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. You saw the porter walk along the street?
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> talk to the guest
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. The clerk told me he saw the porter walk along the street.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a pig laying a bacon egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask, “What did you see last night?” The guest replies, “At 22:40, I saw the porter walk along the street.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. You saw the porter walk along the street?
Type “talk to the guest” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go into the bakery

You walk toward the bakery.
You reach the bakery doorway.
You enter the bakery.

> look
You are in the bakery.
You're hungry.
  • To the east: the bakery phone.
  • In the cupboard: the recipe book, the sack of flour, the spatula, and the garden trowel.
  • To the west: the open painted door.
  • You carry the pocket mirror.
  • Outside on the street: the mint planter with new leaves, the baker, and the porter.
  • To the north: the open cupboard.
  • The baker looks preoccupied.
  • Beside you: the prep bench.
  • Familiar faces: the baker and the porter.

. ?  # **c** .
Y aa / @*    T
. ?  # .     .
? ?  ? .     .
? ?  ? #     #
? ?  ? ?     ?
? ?  ? ?     ?
? ?  ? ?     ?
? ?  ? ?     ?
? ?  ? ?     ?

> walk to the baker

You reach the baker. The baker looks up and sees it's you.
  • Outside on the street: the clerk (at the table) and the guest (at the table).

> talk to the baker
What do you say?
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
  12. Could I lend a hand with the work?
  13. Isn't it odd, a pig laying a bacon egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask, “What did you see last night?” The baker replies, “At 22:37, I saw the porter walk along the street.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?
Type “talk to the baker” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> walk to the porter
You are already within reach of the porter.

> talk to the porter
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. The baker told me he saw you walk along the street.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?
  12. Could I lend a hand with the work?
  13. Isn't it odd, a pig laying a bacon egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask, “What did you see last night?” The porter replies, “I didn't see or hear anything out of the way last night.”
What do you say?
  1. Is there anything I can help you with?
  2. The baker told me he saw you walk along the street.
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You step out onto the street. The porter goes back to work.
  • To the south: Lina Rossi (lying still).

> walk to lina rossi

You walk toward Lina Rossi.
You reach Lina Rossi.

> north

One step north.

> north

One step north.

> walk to the osei door

You reach the Osei door.

> knock on the osei door

You knock on the Osei door. Caspian Osei opens the door and lets you in. You are in Caspian Osei's home, at 4 Honeysuckle Row.
  • To the east: Caspian Osei.
  • To the southeast: a closed cupboard and a picture.
  • To the south: a sofa.
  • Beside you: a marble bookend.

> walk to caspian osei

You reach Caspian Osei. Caspian Osei looks up and sees it's you.

> talk to caspian osei
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. The baker told me he saw the porter walk along the street.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a pig laying a bacon egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask, “What did you see last night?” Caspian Osei replies, “I was at home all evening. Ask Luis Moreau. They saw me there.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. The baker told me he saw the porter walk along the street.
Type “talk to Caspian Osei” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> examine the marble bookend

You find the marble bookend on the floor to the west, a chip off one corner, freshly broken. It's a heavy block of marble, with sharp corners.

> go out

You go out onto the street.
  • To the south: Lina Rossi (lying still).

> go into the greengrocer's

You walk toward the greengrocer's.
  • To the northwest: the clerk (at the table) and the guest (at the table).
You go into the greengrocer's.
  • Beside you: Luis Moreau.

> talk to luis moreau
What do you say?
  1. Hello.
  2. How are you holding up?
  3. Caspian Osei said you saw them at home last evening. Is that right?
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a pig laying a bacon egg?
Enter a number, or type cancel or another command to move on.

> 3

You ask, “Caspian Osei said you saw them at home last evening. Is that right?” Luis Moreau replies, “I don't remember seeing that.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. The baker told me he saw the porter walk along the street.
Type “talk to Luis Moreau” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the south: Lina Rossi (lying still).

> walk to the osei door

You reach the Osei door. Your legs feel tired.

> knock on the osei door

You knock on the Osei door. Caspian Osei opens the door a crack, sees it's you, and shuts it again.

> wait until noon

You wait.
It is around noon now.

> wait until noon
It is already around noon.

> wait until afternoon

You wait.
  • To the north: the baker and the porter.
  • The baker looks preoccupied.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
You stop waiting. Kenji Moreau passes close by.

> wait until evening

You wait.
You hear a knock.
You stop waiting. Kenji Moreau passes close by.

> wait until evening

You wait.
Kenji Moreau goes out of sight.
Imani Kowalski comes back into view, to the south.
You stop waiting. Imani Kowalski passes close by.

> wait until evening

You wait.
Imani Kowalski goes out of sight.
  • To the north: the baker and the porter.
  • The baker looks preoccupied.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You stop waiting. Caspian Osei passes close by.
You remember the story Caspian Osei told you that wasn't true.

> time
Day 2 of spring, year 1, 13:15 (afternoon).

> accuse caspian osei on the street with the marble bookend

You tell Caspian Osei, “It was you, on the street, with the marble bookend.” It all fits at last. Caspian Osei did it, in the street at the far end of Honeysuckle Row, with the marble bookend, because they had a secret that Lina Rossi had found out. The town breathes out, and remembers Lina Rossi kindly.
  • To the south: Caspian Osei.

> story
The day so far: Word came that Lina Rossi had died. Caspian Osei let me into their home. I found the marble bookend, and it bore the mark of what had been done. I found out that what Caspian Osei told me wasn't true. It rankled. The morning passed quietly on the street. I named Caspian Osei as the one who did it, and it all came out.

> book
The Book of a Life
A neighbour's days in a village of 10 on Honeysuckle Row, after Hamlet.

Chapter 1 — The story begins

Day 1 of spring, year 1
I brought the clerk what he'd asked for. The afternoon passed pleasantly on the street. The night passed peacefully at home.

Chapter 2 — A death · Questions · The conscience caught · The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 2 of spring, year 1, so far
Word came that Lina Rossi had died. Caspian Osei let me into their home. I found the marble bookend, and it bore the mark of what had been done. I found out that what Caspian Osei told me wasn't true. It rankled. The morning passed quietly on the street. I named Caspian Osei as the one who did it, and it all came out.
```
