# Seed 42, Honeysuckle Row: the base game alone

**Written after playing — summary and spoilers, not game output.**

The base game, with no mod. It uses the same seed as the two mystery printouts, with only the foundation: the town's routines, errands, talk, and the narrator telling the player's story after a Shakespeare play. Nobody dies.

On the first morning the player, Oskar Novak, greets the porter and waters the dry mint planter. At the table the clerk says he heard the baker check in on the porter, who said she was having a hard time. The clerk then offers an old pocket mirror in exchange for a mint sprig. While the leaves grow, the player passes the clerk's news to Lina Rossi and to Caspian Osei in the greengrocer's, and later tells Caspian about the clerk's smile. By early afternoon the mint has new leaves. The player picks a sprig, brings it back to the clerk, gets the mirror and looks into it. They go home in the late evening, sleep, and in the morning, once the clerk is back at the table from breakfast, talk there again. **Nothing happens on the second morning, and the book is told after As You Like It.**

From version 262 the village has a police station, kept by Julia Achterberg as its constable, and “What can I do here?” offers to call it from the street phone. Luis Moreau no longer keeps the greengrocer's, so the script talks with Caspian Osei there, and with Caspian again in the evening, where it used to meet Imani Kowalski. The hint under a short menu names the person as a command is typed (“Type “talk to the porter” …”, “Type “talk to Lina Rossi” …”). From version 223 a walk doesn't retell things seen before that come back into view unchanged, such as the open cupboard's contents. From version 221 a question asked while already talking with someone is told briefly (“You ask if there's anything you can help with.”). From version 220 some replies come with a gesture (“The porter nods.”, “The clerk grins.”). From version 219 the porter looks up as the player comes and goes back to work as they leave, and going in or out no longer lists again what stayed where it was. From version 218, once something has been said, the menu offers the three lines that fit best and says how to see them all, so the script's numbered choices were renumbered to pick the same lines as before; the story is unchanged and the transcript is 108 lines shorter. From version 217 who comes and goes waits while the player talks with the porter, and is told once the talk pauses. From version 216 small talk keeps the player's own words, so “hi porter” says “Hi.” and “what's up, porter?” asks “What's up?”, and a question is told as “You ask”; replies come in the speaker's voice, so the outgoing clerk greets with “Well, look who it is!”. Content version 194 replaced this run's earlier cast. Kenji Kowalski, Ruth Ali and Alma Delacroix no longer exist in seed 42, so the script now speaks to Lina Rossi, Luis Moreau and Imani Kowalski. The mystery and magic printouts were played with the earlier cast and have not been replayed. From version 210 the clerk and the guest show as “(at the table)”, so the group can be found from the scene. From version 204 the actions list includes “search”, looking around a room for smaller details (not used here). From version 202 anyone can offer a worker on shift a hand, so talking with the porter on the first morning ends with “Could I lend a hand with the work?” (not taken here). From version 198 the house is furnished: an armchair and a picture in the living room, a lamp by the bed. From version 195 the book agrees with the opening. The player has lived here a while, so it is “A neighbour's days” and its first chapter is “A familiar town”.

This is one of [two runs that show the mod stacking on the base game](README.md). **Recorded again at version 268** from the same commands. The only change is the town's martial-arts master, Kenji Moreau, practising forms in the street in the morning, and the journal remembering it ([the master](town-3-the-master.md)).

**Recorded again on 12 December 2026** from the same commands, after hobby trips and days off came in. Luis Moreau has the day off and spends longer at the bakery, so he no longer passes close by and stops the late-morning wait. Also, during the wait until late evening, Caspian Osei and Kenji Moreau come into view to the south to practise yo-yo and dancing, and go again.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-base-game.txt](scripts/town-42-base-game.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -seed 42 < docs/printouts/scripts/town-42-base-game.txt
```

```
A look at your town (seed 42)
  Present day. A working village, busy on weekdays and slow on Sundays.
  A village of 10 people on Honeysuckle Row, with the bakery, a bookshop, a greengrocer's and a police station.
  Honeysuckle Row grew up around a chapel that became a library, then a chapel again.
  The bakery has stood here for seventy years; the bookshop opened twenty-four years ago, the greengrocer's twelve and the police station twenty-one.
  Kenji Moreau: walking out with Julia Achterberg, a man, lives at 5 Honeysuckle Row.
  Luis Moreau: lives at 2 Honeysuckle Row.
  Julia Achterberg: the police constable at the police station, walking out with Kenji Moreau, a man, lives at 8 Honeysuckle Row.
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
  call the police station // phone them
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> walk to the porter

You reach the porter. The porter looks up and sees it's you. The painted door is now open.
  • Inside the bakery: a closed cupboard.
  • Beside you: the porter.
  • You notice Caspian Osei to the south, a familiar face (the greengrocer at the greengrocer's).

> hi porter

You say, “Hi.” The porter replies, “Good to see you again.”

> what's up, porter?

You ask, “What's up?” The porter replies, “Nothing comes to mind.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. The porter replies, “Not right now, thanks.”
What do you say?
  1. How are you holding up?
  2. Have you had a chance to talk with anyone lately?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask how she's holding up. The porter nods. “Doing all right, thank you.”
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
  call the police station // phone them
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

You say, “Hi.” The guest nods. “Good to see you again.”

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

You ask if there's anything you can help with. The guest replies, “Not right now, thanks.”
What do you say?
  1. What have you seen around here?
  2. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  3. I checked in on the porter. She said she felt fine.
Type “talk to the guest” for everything you could say.
Enter a number, or type cancel or another command to move on.

> wait until noon

You wait.
You notice Kenji Moreau to the south, a familiar face (walking out with Julia Achterberg, a man).
Kenji Moreau moves slowly through a set of practised forms, striking at the air, turning, and striking again.
  • You notice Julia Achterberg to the south, a familiar face (the police constable at the police station).
Julia Achterberg goes out of sight.
Kenji Moreau goes out of sight.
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
+  c*a           + ? ?
?  ************c ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?
?  .             ? ? ?

> hi lina rossi

You say, “Hi.” Lina Rossi nods. “Good to see you again.”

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

You ask if there's anything you can help with. Lina Rossi smiles. “Not right now, thanks.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Lina Rossi” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> keep waiting

You wait.
Kenji Moreau comes back into view, to the south.
Kenji Moreau goes out of sight.
Lina Rossi goes out of sight.
You notice Imani Kowalski to the south, a familiar face (the bookseller at the bookshop).
Imani Kowalski goes out of sight.
Lina Rossi comes back into view, to the north.
Kenji Moreau comes back into view, to the south.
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
  • Beside you: Caspian Osei.

> look
You are in the greengrocer's.
  • To the east: the shelf.
  • Beside you: Caspian Osei.
  • Familiar face: Caspian Osei (the greengrocer at the greengrocer's).

? #  # ? ?
# @a * . #
# .  . . #
? #  # # ?

> hi caspian osei

You say, “Hi.” Caspian Osei nods. “Hello again.”

> talk to caspian osei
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

You say, “The clerk told me he heard the baker check in on the porter. She said she was having a hard time.” Caspian Osei replies, “Hm. These things pass.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Caspian Osei” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. Caspian Osei replies, “No, thanks.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. I checked in on the porter. She said she felt fine.
Type “talk to Caspian Osei” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask how they're holding up. Caspian Osei replies, “Not so good, to be honest. It's been a hard day.”
What do you say?
  1. What have you seen around here?
  2. Have you had a chance to talk with anyone lately?
  3. What have you heard from other people?
Type “talk to Caspian Osei” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table), the guest (at the table), and the mint planter with new leaves.
  • To the north: the baker and the porter.

> wait until afternoon

You wait.
You notice Luis Moreau here, a familiar face.
Luis Moreau goes out of sight.
It is afternoon now.

> time
Day 1 of spring, year 1, 13:00 (afternoon).

> walk to the mint planter

You walk toward the mint planter.
  • To the north: the baker and the porter.
You reach the mint planter.
  • Inside the bakery: Luis Moreau.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.

> wait an hour

You wait.
  • Inside the bakery: the baker and the porter.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.
  • In the bakery doorway: Luis Moreau.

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
  examine Luis Moreau // take a closer look
  greet Luis Moreau // say hello
  talk to Luis Moreau // choose something to say
  call the police station // phone them
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> harvest the mint planter

You harvest a mint sprig from the mint planter. The mint planter is now cut back to short stems.
  • Beside you: Luis Moreau.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.

> give the mint sprig to the clerk

You give the mint sprig to the clerk. The clerk smiles and hands you the pocket mirror. You carry the pocket mirror.
  • To the south: Luis Moreau.

> tasks
Nobody is waiting on you for anything now.
What you've done for people
  Brought the clerk a mint sprig for their pocket mirror.

> look in the mirror

You spend a minute looking yourself over in the pocket mirror. Strength: 2 of 10. Intellect: 4 of 10. Charm: 8 of 10. Coordination: 6 of 10. Perception: 4 of 10. Personality: outgoing 9, curious 6, careful 5, warm 6, nerves 2 (out of 10). Emotional endurance: 3 of 10, with 0 spent. Feelings: embarrassed 0, irritated 0, pleased 0 (out of 3). Mood: +0 (from -3 to +3).
  • Luis Moreau goes out of sight.

> look
You are on the street.
  • To the west: the clerk (at the table) and the guest (at the table).
  • The clerk is smiling.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket and the open laying coop.
  • You carry the pocket mirror.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the mint planter with clipped stems.
  • In the painted food basket: the carrot.
  • To the north: the street phone.
  • To the southeast: the closed Moreau door at number 2.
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
  6. I checked in on Caspian Osei. They said they were having a hard time.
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
  3. I checked in on Caspian Osei. They said they were having a hard time.
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until evening

You wait.
  • To the north: the baker and the porter.
You stop waiting. Caspian Osei passes close by.

> hi caspian osei

You say, “Hi.” Caspian Osei replies, “Hello again.”

> talk to caspian osei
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

You say, “I saw the clerk smile.” Caspian Osei replies, “Thanks for telling me.” You feel a small glow of pleasure. You're in good spirits.
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?
Type “talk to Caspian Osei” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask, “What have you seen around here?” Caspian Osei replies, “Nothing comes to mind.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Have you had a chance to talk with anyone lately?
Type “talk to Caspian Osei” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until evening

You wait.
Caspian Osei goes out of sight.
You stop waiting. Luis Moreau passes close by.

> wait until evening

You wait.
Luis Moreau goes out of sight.
It is evening now.
  • Imani Kowalski comes back into view, to the south.

> wait until evening
It is already evening.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: I brought the clerk what he'd asked for.

> wait until late evening

You wait.
  • To the north: the baker and the porter.
Imani Kowalski goes out of sight.
Julia Achterberg comes back into view, to the south.
Luis Moreau comes back into view, to the north.
Julia Achterberg goes out of sight.
Luis Moreau goes out of sight.
Caspian Osei comes back into view, to the south.
  • Kenji Moreau comes back into view, to the south.
You see Caspian Osei practising yo-yo.
You see Kenji Moreau practising dancing.
Kenji Moreau goes out of sight.
Caspian Osei goes out of sight.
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
  • You carry the pocket mirror.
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
Imani Kowalski comes back into view, to the south.
Imani Kowalski goes out of sight.
  • To the south: the clerk.
The baker looks preoccupied.
The clerk sits down.
  • To the southwest: the clerk.
  • Beside you: the baker and the porter.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.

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

You ask the table, “What have you heard from other people?” The clerk replies, “I haven't heard a firsthand account I can pass on.”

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
A neighbour's days in a village of 10 on Honeysuckle Row, after As You Like It.

Chapter 1 — A familiar town
“All the world's a stage, and all the men and women merely players.” — As You Like It, Act 2, Scene 7

Day 1 of spring, year 1
I brought the clerk what he'd asked for. The evening passed pleasantly on the street. The night passed peacefully at home.
```
