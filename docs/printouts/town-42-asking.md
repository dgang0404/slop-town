# Seed 42, Honeysuckle Row: the asking way

The asking way. The player sleeps through the night of the crime and hears of it in the morning. They introduce themselves around and ask what people saw last night: the clerk and the guest heard a heavy thud at 20:40. They examine the body. Following Wei Vasquez into the bakery, they ask them too: “I was at home all evening. Ask Ruth Ali.”, and Wei's eyes flick away as they say it. Ruth Ali doesn't remember seeing that. At the greengrocer's, the flat iron is “heavy, with a flat base that narrows to a point”, which doesn't fit a cut from a corner. Back on the street, the player tells Wei, “Ruth Ali doesn't remember seeing you at home last evening.” Wei, nervous by nature and having already let their face slip, confesses. A confession names no weapon. At the Vasquez door, Wei, fearing the one who asked, opens it a crack and shuts it again. That night they leave the bookend at the far end of the street, and the player finds it there in the morning, chipped, and waits until Wei comes by. **Solved by asking and confronting.** The book is told after Hamlet.

This is one of [two ways through the same town](README.md). Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-asking.txt](scripts/town-42-asking.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 42 < docs/printouts/scripts/town-42-asking.txt
```

```
A look at your town (seed 42)
  A village of 10 people on Honeysuckle Row, with the bakery, a bookshop and a greengrocer's.
  The year before the story, in spring: Nora Wong and Esther Lindqvist start walking out together.
  The year before the story, in summer: Alma Delacroix tells Ruth Ali a story that isn't true, and is found out.
  The year before the story, in winter: Ruth Ali helps Wei Vasquez.
  Esther Lindqvist: walking out with Nora Wong, lives at 5 Honeysuckle Row.
  Ruth Ali: the greengrocer at the greengrocer's, lives at 2 Honeysuckle Row.
  Nora Wong: the bookseller at the bookshop, walking out with Esther Lindqvist, lives at 8 Honeysuckle Row.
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
You wake up.

> time
Day 1 of spring, year 1, 15:06 (afternoon).

> sleep

You lie down and go to sleep.
Looking back on the day: The day passed quietly at home.
You wake up.

> time
Day 1 of spring, year 1, 23:06 (night).

> wait until morning

You wait.
Word spreads along the street like a chill: Alma Delacroix has been found in the street at the far end of Honeysuckle Row, lying still.
It is morning now.

> go out

You go out onto the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (sitting), the closed door of the greengrocer's, and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the dry mint planter.
  • To the south: the street phone and Alma Delacroix (lying still).
  • Known from around town: the baker, the clerk, the guest, the porter, and Alma Delacroix.

> look
You are on the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the southwest: the clerk (sitting), the closed door of the greengrocer's, and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the dry mint planter.
  • To the south: the street phone and Alma Delacroix (lying still).
  • Known from around town: the baker, the clerk, the guest, the porter, and Alma Delacroix.

.  . #   ? .
y  @ a/a * T
.  T #   ? .
aa . ?   ? ?
+  . ?   ? ?
?  . ?   ? ?
?  . ?   ? ?
?  a ?   ? ?

> walk to the clerk

You walk toward the clerk.
  • Inside the bakery: the closed crate.
  • Out of sight now: the baker, the bakery phone, the porter, and the prep bench.
You reach the clerk.
  • To the southeast: the closed Ali door.
  • Out of sight now: the crate and the bakery door.

> hi clerk

You introduce yourself to the clerk.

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

> hi guest

You introduce yourself to the guest.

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

> walk to alma delacroix

You walk toward Alma Delacroix.
  • To the southwest: the closed door of the bookshop.
  • To the south: Wei Vasquez.
  • To the southeast: the closed Vasquez door.
  • Known from around town: Wei Vasquez.
  • To the southeast: the closed Delacroix door.
  • To the north: Wei Vasquez.
  • To the southwest: the closed Lindqvist door.
  • Out of sight now: the clerk and the guest.
You reach Alma Delacroix.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.
  • Wei Vasquez moves farther away.
  • Out of sight now: the door of the greengrocer's and the Ali door.

> examine alma delacroix

You find Alma Delacroix lying still. They aren't breathing. There's a bruise on the brow, with a small cut where a corner struck. Wei Vasquez moves farther away.

> look
You are on the street.
  • To the northwest: the closed door of the bookshop and the dry mint planter.
  • To the north: the street phone and Wei Vasquez.
  • To the south: Alma Delacroix (lying still).
  • To the east: the closed Delacroix door.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.
  • To the northeast: the closed Vasquez door.
  • To the west: the closed Lindqvist door.
  • Known from around town: Alma Delacroix and Wei Vasquez.

. .  ? ? ?
y .  ? ? ?
? Ta ? ? ?
? .  ? ? ?
? .  ? ? ?
+ .  + ? ?
+ @  + ? ?
+ a  + ? ?

> walk to wei vasquez

You walk toward Wei Vasquez.
  • To the northwest: the closed door of the greengrocer's.
  • To the northeast: the closed Ali door.
  • Wei Vasquez takes a step.
  • Out of sight now: the Wong door and the Kowalski door.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • Out of sight now: the Delacroix door, Wei Vasquez, and the Lindqvist door.

> go into the bakery

You walk toward the bakery.
  • Out of sight now: the door of the bookshop and the Vasquez door.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • Out of sight now: the Ali door.
  • Inside the bakery: the baker, the bakery phone, the porter, the prep bench, and Wei Vasquez.
  • Out of sight now: the crate.
You reach the bakery doorway.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the closed crate.
  • Out of sight now: the door of the greengrocer's and Alma Delacroix.
You enter the bakery.
  • Out of sight now: the clerk, the guest, and the street phone.

> hi wei vasquez

You introduce yourself to Wei Vasquez.

> talk to wei vasquez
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

You say, “What did you see last night?” Wei Vasquez replies, “I was at home all evening. Ask Ruth Ali. They saw me there.” As Wei Vasquez says it, their eyes flick away from yours.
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
Did Ruth Ali see Wei Vasquez at home last evening, as Wei Vasquez said?

> go into the greengrocer's

You walk toward the greengrocer's. You reach the bakery doorway.
  • Inside the bakery: the baker, the bakery phone, the crate, the porter, the prep bench, and Wei Vasquez.
  • Outside on the street: the clerk (sitting), the guest (sitting), and the street phone.
You step onto the street.
  • To the southwest: the closed door of the greengrocer's.
  • To the south: Alma Delacroix (lying still).
  • Out of sight now: the crate.
  • Inside the bakery: the closed crate.
  • Out of sight now: the baker, the bakery phone, the porter, the prep bench, and Wei Vasquez.
  • To the southeast: the closed Ali door.
  • Out of sight now: the crate and the bakery door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Vasquez door.
You go into the greengrocer's.
  • Beside you: Ruth Ali and the flat iron.
  • Known from around town: Ruth Ali.

> hi ruth ali

You introduce yourself to Ruth Ali.

> talk to ruth ali
What do you say? Enter a number, or type cancel or another command to move on.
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

> 3

You say, “Wei Vasquez said you saw them at home last evening. Is that right?” Ruth Ali replies, “I don't remember seeing that.” You feel low.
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

You find the flat iron on the ground here. It's heavy, with a flat base that narrows to a point.

> go out to the street

You go out onto the street.
  • To the southwest: the closed door of the bookshop.
  • To the northwest: the clerk (sitting), the guest (sitting), and the dry mint planter.
  • To the west: the closed door of the greengrocer's.
  • To the north: the street phone.
  • To the south: Alma Delacroix (lying still).
  • To the east: the closed Ali door.
  • To the southeast: the closed Vasquez door.

> look
You are on the street.
You feel low.
  • To the southwest: the closed door of the bookshop.
  • To the northwest: the clerk (sitting), the guest (sitting), and the dry mint planter.
  • To the west: the closed door of the greengrocer's.
  • To the north: the street phone.
  • To the south: Alma Delacroix (lying still).
  • To the east: the closed Ali door.
  • To the southeast: the closed Vasquez door.
  • Known from around town: the clerk, the guest, and Alma Delacroix.

.  . ? ? ?
y  . ? ? ?
.  T ? ? ?
aa . # ? ?
+  @ + ? ?
+  . + ? ?
?  . ? ? ?
?  a ? ? ?

> walk to the vasquez door

You reach the Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Lindqvist door.
  • Out of sight now: the clerk and the guest.

> wait until noon

You wait.
  • To the south: Nora Wong.
  • Known from around town: Nora Wong.
You stop waiting. Nora Wong comes up to you.
  • To the north: Wei Vasquez.

> wait until noon

You wait.
  • Out of sight now: Nora Wong.
You stop waiting. Wei Vasquez comes up to you.

> talk to wei vasquez
What do you say? Enter a number, or type cancel or another command to move on.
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

> 3

You say, “Ruth Ali doesn't remember seeing you at home last evening.” Wei Vasquez replies, “… All right. It was me. I never meant it to go so far.”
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

> wait 10

You wait.
  • Out of sight now: Wei Vasquez.

> look
You are on the street.
You feel low.
  • To the west: the closed door of the bookshop.
  • To the northwest: the closed door of the greengrocer's and the dry mint planter.
  • To the north: the street phone.
  • To the south: Alma Delacroix (lying still).
  • To the southeast: the closed Delacroix door.
  • To the northeast: the closed Ali door.
  • To the east: the closed Vasquez door.
  • To the southwest: the closed Lindqvist door.
  • Known from around town: Alma Delacroix.

. . ? ? ?
y . ? ? ?
. T ? ? ?
? . ? ? ?
+ . + ? ?
+ @ + ? ?
+ . + ? ?
? a ? ? ?

> knock on the vasquez door

You knock on the Vasquez door. Wei Vasquez opens the door a crack, sees it's you, and shuts it again.

> look
You are on the street.
You feel low.
  • To the west: the closed door of the bookshop.
  • To the northwest: the closed door of the greengrocer's and the dry mint planter.
  • To the north: the street phone.
  • To the south: Alma Delacroix (lying still).
  • To the southeast: the closed Delacroix door.
  • To the northeast: the closed Ali door.
  • To the east: the closed Vasquez door.
  • To the southwest: the closed Lindqvist door.
  • Known from around town: Alma Delacroix.

. . ? ? ?
y . ? ? ?
. T ? ? ?
? . ? ? ?
+ . + ? ?
+ @ + ? ?
+ . + ? ?
? a ? ? ?

> go home

You head home.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • Out of sight now: the Delacroix door and the Lindqvist door.
  • Out of sight now: the door of the bookshop and the Vasquez door.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • Out of sight now: the Ali door.
  • Beside you: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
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
Looking back on the day: Alma Delacroix is dead. I met the clerk, the guest, and Wei Vasquez. Wei Vasquez's eyes slipped away from mine as they told me. I met Ruth Ali. I found out that what Wei Vasquez told me wasn't true. Wei Vasquez confessed to me.
You wake up.

> time
Day 2 of spring, year 1, 17:08 (evening).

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
  • To the southwest: the clerk (sitting), the closed door of the greengrocer's, and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the dry mint planter.
  • To the south: the street phone, Alma Delacroix (lying still), and the marble bookend.

> walk to alma delacroix

You walk toward Alma Delacroix.
  • Inside the bakery: the closed crate.
  • Out of sight now: the baker, the bakery phone, the porter, and the prep bench.
  • To the southeast: the closed Ali door.
  • Out of sight now: the crate and the bakery door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed Vasquez door.
  • To the southeast: the closed Delacroix door.
  • To the southwest: the closed Lindqvist door.
  • Out of sight now: the clerk and the guest.
You reach Alma Delacroix.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.
  • Out of sight now: the door of the greengrocer's and the Ali door.

> look
You are on the street.
  • To the northwest: the closed door of the bookshop and the dry mint planter.
  • To the north: the street phone.
  • To the south: Alma Delacroix (lying still) and the marble bookend.
  • To the east: the closed Delacroix door.
  • To the southeast: the closed Wong door.
  • To the southwest: the closed Kowalski door.
  • To the northeast: the closed Vasquez door.
  • To the west: the closed Lindqvist door.
  • Known from around town: Alma Delacroix.

. .  ? ? ?
y .  ? ? ?
? T  ? ? ?
? .  ? ? ?
? .  ? ? ?
+ .  + ? ?
+ @  + ? ?
+ a* + ? ?

> examine the marble bookend

You find the marble bookend on the ground to the south, a chip off one corner, freshly broken. It's a heavy block of marble, with sharp corners.

> take the marble bookend

You take the marble bookend.

> wait until evening

You wait.
You stop waiting. Nora Wong comes up to you.
  • To the south: Nora Wong.

> wait until evening

You wait.
  • Out of sight now: Nora Wong.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
  • Out of sight now: the baker and the porter.
You stop waiting. Esther Lindqvist comes up to you.
  • Beside you: Esther Lindqvist.
  • Known from around town: Esther Lindqvist.

> wait until evening

You wait.
You hear a knock. Esther Lindqvist knocks on the Wong door.
  • Out of sight now: Esther Lindqvist.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
  • Out of sight now: the baker and the porter.
  • To the north: the baker and the porter.
You stop waiting. You catch a few words nearby, but not who said them.

> wait until evening

You wait.
You stop waiting. Kenji Kowalski comes up to you.
  • To the south: Kenji Kowalski.
  • Known from around town: Kenji Kowalski.

> wait until evening

You wait.
  • Out of sight now: Kenji Kowalski.
  • Out of sight now: the baker and the porter.
You stop waiting. Wei Vasquez comes up to you.
  • To the north: Wei Vasquez.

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
The day passed quietly at home.

Chapter 2 — A death · Questions · The conscience caught
“The play's the thing wherein I'll catch the conscience of the king.” — Hamlet, Act 2, Scene 2

Day 2 of spring, year 1
Word came that Alma Delacroix had died. I met the clerk, the guest, and Wei Vasquez. Wei Vasquez's eyes slipped away from mine as they told me. I met Ruth Ali. I found out that what Wei Vasquez told me wasn't true. Wei Vasquez confessed to me. The day passed quietly at home.

Chapter 3 — The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 3 of spring, year 1, so far
I found the marble bookend, and it bore the mark of what had been done. The day passed quietly on the street. I named Wei Vasquez as the one who did it, and it all came out.
```
