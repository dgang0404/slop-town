# Seed 28, Marmalade Row: the overhearing way

The overhearing way. Priya Nakamura, the bookseller, is walking out with Hassan Abebe, and the year before the story she told Arjun Osei a story that wasn't true and was found out. The player sleeps the first day and night away, and in the morning word comes that Arjun Osei has been found at the far end of the street. In the bookshop the player asks Priya what she saw last night: “I was at home all evening. Ask Lucia Osei. They saw me there.” Asked, Priya now fears the player. When the shop closes she goes to the one she trusts most, Hassan, and the player is waiting at the Abebe door. They see Priya knock and go in, and through the door they catch: “I have to tell someone. It was me. Arjun Osei. I never meant it to go so far.” They can't tell who said it, but they saw who went in. That night Priya takes the copper kettle out and leaves it at the far end, where nobody is close by to see. In the morning the player finds it beside the body, dented, waits until Priya comes by, and names her. **Solved by overhearing and finding the weapon.** The book is told after Hamlet.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-28-overhearing.txt](scripts/town-28-overhearing.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 28 < docs/printouts/scripts/town-28-overhearing.txt
```

```
A look at your town (seed 28)
  A village of 12 people on Marmalade Row, with the bakery, a florist's and a bookshop.
  Five years before the story, in winter: Hassan Abebe and Ravi Silva quarrel.
  The year before the story, in autumn: Priya Nakamura and Hassan Abebe start walking out together.
  The year before the story, in winter: Priya Nakamura tells Arjun Osei a story that isn't true, and is found out.
  Ravi Silva: lives at 6 Marmalade Row.
  Priya Nakamura: the bookseller at the bookshop, walking out with Hassan Abebe, lives at 5 Marmalade Row.
  Lucia Osei: married to Arjun Osei, lives at 2 Marmalade Row.
  You've just arrived in town, and nobody here knows you yet. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the closed bakery door.
  • To the west: the dry mint planter.
  • To the south: the porter and the street phone.
  • To the southwest: the closed Abebe door.
  • Known from around town: the clerk, the guest, and the porter.

aa .  ? ? ?
.  .  # ? ?
y  @  + ? ?
.  aT # ? ?
+  .  ? ? ?
?  .  ? ? ?
?  .  ? ? ?
Map: @ you · a someone · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> look
You are on the street.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the closed bakery door.
  • To the west: the dry mint planter.
  • To the south: the porter and the street phone.
  • To the southwest: the closed Abebe door.
  • Known from around town: the clerk, the guest, and the porter.

aa .  ? ? ?
.  .  # ? ?
y  @  + ? ?
.  aT # ? ?
+  .  ? ? ?
?  .  ? ? ?
?  .  ? ? ?

> wait until evening

  • Inside the bakery: the baker, the bakery phone, and the prep bench.
  • Known from around town: the baker.
The baker is smiling.
  • To the south: Ravi Silva.
  • Known from around town: Ravi Silva.
  • Out of sight now: Ravi Silva.
  • To the south: Arjun Osei.
  • Known from around town: Arjun Osei.
  • Out of sight now: Arjun Osei.
  • To the south: Priya Nakamura.
  • Known from around town: Priya Nakamura.
  • Out of sight now: Priya Nakamura.
  • To the south: Lina Osei.
  • Known from around town: Lina Osei.
You stop waiting. Lina Osei comes up to you.
  • Beside you: the baker and the porter.
  • The bakery door is now open.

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
Looking back on the day: The morning passed quietly.
You wake up.

> time
Day 1 of spring, year 1, 19:40 (evening).

> wait until morning

You wait.
Word spreads along the street like a chill: Arjun Osei has been found in the street at the far end of Marmalade Row, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the dry mint planter.
  • To the south: the street phone, Arjun Osei (lying still), and Hassan Abebe.
  • To the southwest: the closed Abebe door.
  • Known from around town: the clerk, the guest, the porter, and Hassan Abebe.

> look
You are on the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the dry mint planter.
  • To the south: the street phone, Arjun Osei (lying still), and Hassan Abebe.
  • To the southwest: the closed Abebe door.
  • Known from around town: the baker, the clerk, the guest, the porter, Arjun Osei, and Hassan Abebe.

aa . ?   ? ?
.  . #   ? .
y  @ a/a * T
.  T #   ? .
+  a ?   ? ?
?  . ?   ? ?
?  a ?   ? ?

> wait 60

You wait.
  • Out of sight now: Hassan Abebe.
  • To the south: Hassan Abebe.
  • Out of sight now: Hassan Abebe.
  • To the south: Priya Nakamura.
  • Out of sight now: Priya Nakamura.
  • In the bakery doorway: the baker and the porter.

> time
Day 2 of spring, year 1, 9:01 (morning).

> go into the bookshop

You walk toward the bookshop.
  • To the north: the baker and the porter.
  • Inside the bakery: the closed crate.
  • To the southeast: the closed Osei door.
  • Out of sight now: the bakery phone and the prep bench.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed door of the florist's.
  • Out of sight now: the crate and the bakery door.
  • To the southeast: the closed Silva door.
  • To the southwest: the closed Nakamura door.
You go into the bookshop.
  • Beside you: Priya Nakamura and the flat iron.

> introduce yourself to priya nakamura

You introduce yourself to Priya Nakamura.

> talk to priya nakamura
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

You say, “What did you see last night?” Priya Nakamura replies, “I was at home all evening. Ask Lucia Osei. They saw me there.”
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

> go out to the street

You go out onto the street.
  • To the north: the baker, the porter, and the street phone.
  • To the west: the closed door of the bookshop.
  • To the northwest: the clerk (sitting), the guest (sitting), the dry mint planter, and the closed Abebe door.
  • To the east: the closed door of the florist's.
  • To the south: Arjun Osei (lying still).
  • To the northeast: the closed Osei door.
  • To the southeast: the closed Silva door.
  • To the southwest: the closed Nakamura door.

> walk to the abebe door

You reach the Abebe door.
  • Out of sight now: the Silva door and the Nakamura door.

> look
You are on the street.
  • To the north: the baker, the porter, and the street phone.
  • To the southwest: the closed door of the bookshop.
  • To the northwest: the clerk (sitting), the guest (sitting), and the dry mint planter.
  • To the southeast: the closed door of the florist's.
  • To the south: Arjun Osei (lying still).
  • To the east: the closed Osei door.
  • To the west: the closed Abebe door.
  • Known from around town: the baker, the clerk, the guest, the porter, and Arjun Osei.

aa .  ? ? ?
.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
+  @  + ? ?
+  .  + ? ?
?  a  ? ? ?

> wait until evening

You wait.
  • Out of sight now: the baker and the porter.
  • To the north: the baker and the porter.
  • Out of sight now: the baker and the porter.
  • To the south: Ravi Silva.
  • Out of sight now: Ravi Silva.
  • To the north: the baker and the porter.
  • Out of sight now: the baker and the porter.
  • To the north: the baker and the porter.
  • Out of sight now: the baker and the porter.
It is evening now. Priya Nakamura comes up to you.
  • To the south: Priya Nakamura.

> wait 10

You wait.
You hear a knock. Priya Nakamura knocks on the Abebe door.
  • To the north: the baker and the porter.
  • Out of sight now: Priya Nakamura.
You stop waiting. Through the Abebe door, you catch words: “I have to tell someone. It was me. Arjun Osei. I never meant it to go so far.” You can't tell who said it.

> look
You are on the street.
  • To the north: the baker, the porter, and the street phone.
  • To the southwest: the closed door of the bookshop.
  • To the northwest: the clerk (sitting), the guest (sitting), and the dry mint planter.
  • To the southeast: the closed door of the florist's.
  • To the south: Arjun Osei (lying still).
  • To the east: the closed Osei door.
  • To the west: the closed Abebe door.
  • Known from around town: the baker, the clerk, the guest, the porter, and Arjun Osei.

aa .  ? ? ?
.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
+  @  + ? ?
+  .  + ? ?
?  a  ? ? ?

> story
The day so far: Word came that Arjun Osei had died. I met Priya Nakamura. The day passed quietly on the street. I caught someone saying they'd done it, but not who.

> go home

You head home.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • To the south: Priya Nakamura.
  • Out of sight now: the door of the bookshop and the door of the florist's.
  • Inside the bakery: the bakery phone and the prep bench.
  • Priya Nakamura moves farther away.
  • Out of sight now: the crate and the Osei door.
You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
  • Out of sight now: the pantry.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: Word came that Arjun Osei had died. I met Priya Nakamura. The day passed quietly on the street. I caught someone saying they'd done it, but not who.
You wake up.

> time
Day 3 of spring, year 1, 1:11 (night).

> wait until morning

You wait.
It is morning now.

> time
Day 3 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the dry mint planter.
  • To the south: the street phone, Arjun Osei (lying still), and the copper kettle.
  • To the southwest: the closed Abebe door.

> walk to arjun osei

You walk toward Arjun Osei.
  • Inside the bakery: the closed crate.
  • To the southeast: the closed Osei door.
  • Out of sight now: the baker, the bakery phone, the porter, and the prep bench.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed door of the florist's.
  • Out of sight now: the crate and the bakery door.
You reach Arjun Osei.
  • To the southeast: the closed Silva door.
  • To the southwest: the closed Nakamura door.

> look
You are on the street.
  • To the west: the closed door of the bookshop.
  • To the northwest: the clerk (sitting), the guest (sitting), the dry mint planter, and the closed Abebe door.
  • To the east: the closed door of the florist's.
  • To the north: the street phone.
  • To the south: Arjun Osei (lying still) and the copper kettle.
  • To the northeast: the closed Osei door.
  • To the southeast: the closed Silva door.
  • To the southwest: the closed Nakamura door.
  • Known from around town: the clerk, the guest, and Arjun Osei.

aa .  ? ? ?
.  .  ? ? ?
y  .  ? ? ?
?  T  ? ? ?
+  .  + ? ?
+  @  + ? ?
+  a* + ? ?

> examine the copper kettle

You find the copper kettle on the ground to the south, a new dent in its side, still bright. It's round-bellied copper, heavy when full.

> take the copper kettle

You take the copper kettle.

> wait 60

You wait.
You stop waiting. Priya Nakamura comes up to you.
  • To the south: Priya Nakamura.

> look
You are on the street.
  • To the west: the closed door of the bookshop.
  • To the northwest: the clerk (sitting), the guest (sitting), the dry mint planter, and the closed Abebe door.
  • To the east: the closed door of the florist's.
  • To the north: the street phone.
  • To the south: Arjun Osei (lying still) and Priya Nakamura.
  • To the northeast: the closed Osei door.
  • To the southeast: the closed Silva door.
  • To the southwest: the closed Nakamura door.
  • You carry the copper kettle.
  • Known from around town: the clerk, the guest, Arjun Osei, and Priya Nakamura.

aa .  ? ? ?
.  .  ? ? ?
y  .  ? ? ?
?  T  ? ? ?
+  .  + ? ?
+  @  + ? ?
+  aa + ? ?

> accuse priya nakamura on the street with the copper kettle

You tell Priya Nakamura, “It was you, on the street, with the copper kettle.” It all fits at last. Priya Nakamura did it, in the street at the far end of Marmalade Row, with the copper kettle, because they had long envied Arjun Osei's good fortune. The town breathes out, and remembers Arjun Osei kindly.
  • Beside you: Priya Nakamura.

> story
The day so far: I found the copper kettle, and it bore the mark of what had been done. I named Priya Nakamura as the one who did it, and it all came out.

> book
The Book of a Life
A stranger's days in a village of 12 on Marmalade Row, after Hamlet.

Chapter 1 — The story begins

Day 1 of spring, year 1
The day passed quietly at home.

Chapter 2 — A death · Questions · The conscience caught
“The play's the thing wherein I'll catch the conscience of the king.” — Hamlet, Act 2, Scene 2

Day 2 of spring, year 1
Word came that Arjun Osei had died. I met Priya Nakamura. The day passed quietly on the street. I caught someone saying they'd done it, but not who. The day passed quietly at home.

Chapter 3 — The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 3 of spring, year 1, so far
I found the copper kettle, and it bore the mark of what had been done. I named Priya Nakamura as the one who did it, and it all came out.
```
