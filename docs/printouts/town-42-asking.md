# Seed 42, Honeysuckle Row: the asking way

**Written after playing — summary and spoilers, not game output.**

The asking way. The player goes home straight away and sleeps through the night of the crime, and hears of it in the morning. They ask the clerk and the guest what they saw last night (nothing out of the way), and examine Lina Rossi's body: “a bruise on the brow, with a small cut where a corner struck”. Caspian Osei lets them in and says, “I was at home all evening. Ask Luis Moreau. They saw me there.” Luis Moreau doesn't remember seeing that. At the greengrocer's, the flat iron is “heavy, with a flat base that narrows to a point”, which doesn't fit a cut from a corner. Caspian now fears the player and won't open the door to them, so the player waits on the street until they come up in the afternoon and tells them, “Luis Moreau doesn't remember seeing you at home last evening.” Caspian insists (“Then they've forgotten. I know where I was.”); the player never saw their face slip. Hungry after a day without food, the player eats a meatball egg from the laying coop before going home. That night Caspian takes the bookend out of their home, and in the morning it lies beside the body at the far end of the street, chipped to fit the wound. The player takes it and names Caspian, who is standing close by. **Solved by asking and finding the weapon, on the third morning.** The book is told after Hamlet.

This is one of [two ways through the same town](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-asking.txt](scripts/town-42-asking.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 42 < docs/printouts/scripts/town-42-asking.txt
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
?  ************c ? ? ?
?  c*            ? ? ?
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

> go home

You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
  • To the southeast: the lamp.
You lie down and go to sleep.
You wake up.

> time
Day 1 of spring, year 1, 15:06 (afternoon).

> sleep

You lie down and go to sleep.
Looking back on the day: The morning passed quietly at home.
You wake up.

> time
Day 1 of spring, year 1, 23:06 (night).

> wait until morning

You wait.
Word spreads along the street like a chill: Lina Rossi has been found in the street at the far end of Honeysuckle Row, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • Inside the bakery: a bakery phone and a prep bench.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed door of the greengrocer's.
  • To the east: the open painted door.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket, the open laying coop, the street phone, and Lina Rossi (lying still).
  • To the west: the dry mint planter.
  • In the bakery doorway: the baker and the porter.
  • In the painted food basket: the carrot.
  • Familiar faces: the baker and Lina Rossi.

> walk to the clerk

You walk toward the clerk.
  • Inside the bakery: a closed cupboard.
You reach the clerk. The clerk looks up and sees it's you.
  • To the southeast: the closed Moreau door at number 2.

> hi clerk

You say, “Hi.” The clerk replies, “Well, look who it is! Good to see you again.”

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The guest told me he saw you sit down.”
  12. Isn't it odd, a pig laying a bacon egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask, “What did you see last night?” The clerk replies, “I didn't see or hear anything out of the way last night.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> hi guest

You say, “Hi.” The guest looks up sharply. “Oh. It's you. Good.”

> talk to the guest
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The clerk told me he saw you sit down.”
  12. Isn't it odd, a pig laying a bacon egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask, “What did you see last night?” The guest replies, “I didn't see or hear anything out of the way last night.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?
Type “talk to the guest” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> walk to lina rossi

You walk toward Lina Rossi.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Osei door.
  • To the southeast: the closed Rossi door.
  • To the southwest: the closed Moreau door at number 5.
You reach Lina Rossi.
  • To the southeast: the closed Achterberg door.
  • To the southwest: the closed Kowalski door.

> examine lina rossi

You find Lina Rossi lying still. She isn't breathing. There's a bruise on the brow, with a small cut where a corner struck.

> walk to the osei door

You reach the Osei door.

> knock on the osei door

You knock on the Osei door. Caspian Osei opens the door and lets you in. You are in Caspian Osei's home, at 4 Honeysuckle Row.
  • To the east: Caspian Osei.
  • To the southeast: a closed cupboard and a picture.
  • To the south: a sofa.
  • Beside you: a marble bookend.
  • Familiar face: Caspian Osei.

> walk to caspian osei

You reach Caspian Osei. Caspian Osei looks up and sees it's you.

> hi caspian osei

You say, “Hi.” Caspian Osei replies, “Hello again.”

> talk to caspian osei
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The clerk told me he saw you sit down.”
  12. Isn't it odd, a pig laying a bacon egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask, “What did you see last night?” Caspian Osei replies, “I was at home all evening. Ask Luis Moreau. They saw me there.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?
Type “talk to Caspian Osei” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out

You go out onto the street.
  • To the south: Lina Rossi (lying still).

> go into the greengrocer's

You walk toward the greengrocer's.
  • To the northwest: the clerk (at the table) and the guest (at the table).
You go into the greengrocer's.
  • To the east: a shelf.
  • Beside you: Luis Moreau and a flat iron.
  • Familiar face: Luis Moreau (the greengrocer at the greengrocer's).

> hi luis moreau

You say, “Hi.” Luis Moreau looks up sharply. “Oh. It's you. Good.”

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
  2. What have you seen around here?
  3. Is there anything I can help you with?
Type “talk to Luis Moreau” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> examine the flat iron

You find the flat iron on the floor here. It's heavy, with a flat base that narrows to a point.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the south: Lina Rossi (lying still).

> walk to the osei door

You reach the Osei door.

> knock on the osei door

You knock on the Osei door. Caspian Osei opens the door a crack, sees it's you, and shuts it again.

> wait until evening

You wait.
You notice Julia Achterberg to the south, a familiar face (the bookseller at the bookshop).
You stop waiting. Julia Achterberg passes close by.

> wait until evening

You wait.
Julia Achterberg goes out of sight.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
You stop waiting. Kenji Moreau passes close by.
  • Familiar face: Kenji Moreau (walking out with Julia Achterberg, a man).

> wait until evening

You wait.
You hear a knock.
You stop waiting. Kenji Moreau passes close by.

> wait until evening

You wait.
Kenji Moreau goes out of sight.
You notice Imani Kowalski to the south, a familiar face.
You stop waiting. Imani Kowalski passes close by.

> wait until evening

You wait.
Imani Kowalski goes out of sight.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
You stop waiting. Caspian Osei passes close by.
You remember the story Caspian Osei told you that wasn't true.

> talk to caspian osei
What do you say?
  1. Hello.
  2. How are you holding up?
  3. Luis Moreau doesn't remember seeing you at home last evening.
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

You say, “Luis Moreau doesn't remember seeing you at home last evening.” Caspian Osei replies, “Then they've forgotten. I know where I was.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?
Type “talk to Caspian Osei” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> take the meatball egg

You take the meatball egg.

> eat the meatball egg

You crack open the meatball egg and eat the meatballs in gravy inside.

> go home

You head home.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the north: Imani Kowalski.
  • Caspian Osei moves farther away.
  • To the south: Imani Kowalski.
You head home to your house. You are in your living room.

> sleep

You head to bed.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: Word came that Lina Rossi had died. Caspian Osei let me into their home. I found out that what Caspian Osei told me wasn't true. It rankled. The morning passed quietly on the street. I told Caspian Osei their story didn't hold up.
You wake up.

> time
Day 2 of spring, year 1, 21:28 (late evening).

> wait until morning

You wait.
It is morning now.

> time
Day 3 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • To the southwest: the clerk (at the table) and the guest (at the table).
  • In the laying coop: a hamburger egg.
  • In the bakery doorway: the baker and the porter.
  • The baker is smiling.
  • To the south: Lina Rossi (lying still) and the marble bookend.
  • Inside the bakery: Caspian Osei.
You remember the story Caspian Osei told you that wasn't true.

> walk to lina rossi

You walk toward Lina Rossi.
  • To the north: Caspian Osei.
You reach Lina Rossi.

> look
You are on the street.
  • In the laying coop: two hamburger eggs, a meatball egg, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket, Lina Rossi (lying still), and the marble bookend.
  • Beside you: the open laying coop.
  • To the northwest: the closed door of the bookshop and the dry mint planter.
  • In the painted food basket: the carrot.
  • To the north: the street phone and Caspian Osei.
  • To the east: the closed Rossi door.
  • To the southeast: the closed Achterberg door.
  • To the southwest: the closed Kowalski door.
  • To the northeast: the closed Osei door.
  • To the west: the closed Moreau door at number 5.
  • Familiar faces: Lina Rossi and Caspian Osei.

. .              ? ? ?
y .              ? ? ?
? T              ? ? ?
? a              ? ? ?
? .              ? ? ?
+ .              + ? ?
+ @************c + ? ?
+ c*a*           + ? ?

> examine the marble bookend

You find the marble bookend on the ground to the south, a chip off one corner, freshly broken. It's a heavy block of marble, with sharp corners. Caspian Osei draws closer.

> take the marble bookend

You take the marble bookend. Caspian Osei draws closer.

> accuse caspian osei on the street with the marble bookend

You tell Caspian Osei, “It was you, on the street, with the marble bookend.” It all fits at last. Caspian Osei did it, in the street at the far end of Honeysuckle Row, with the marble bookend, because they had a secret that Lina Rossi had found out. The town breathes out, and remembers Lina Rossi kindly.
  • Caspian Osei goes out of sight.

> story
The day so far: I found the marble bookend, and it bore the mark of what had been done. I named Caspian Osei as the one who did it, and it all came out.

> book
The Book of a Life
A neighbour's days in a village of 10 on Honeysuckle Row, after Hamlet.

Chapter 1 — The story begins

Day 1 of spring, year 1
The morning passed quietly at home. The night passed quietly at home.

Chapter 2 — A death · Questions · The conscience caught
“The play's the thing wherein I'll catch the conscience of the king.” — Hamlet, Act 2, Scene 2

Day 2 of spring, year 1
Word came that Lina Rossi had died. Caspian Osei let me into their home. I found out that what Caspian Osei told me wasn't true. It rankled. The morning passed quietly on the street. I told Caspian Osei their story didn't hold up. The night passed quietly at home.

Chapter 3 — The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 3 of spring, year 1, so far
I found the marble bookend, and it bore the mark of what had been done. I named Caspian Osei as the one who did it, and it all came out.
```
