# Seed 28, Marmalade Row: the overhearing way

**Written after playing — summary and spoilers, not game output.**

The overhearing way. Priya Nakamura, the bookseller, is walking out with Hassan Abebe. The player spends the first day quietly, sleeps at home and waits for morning. Word then comes that Arjun Osei has been found at the far end of the street. In the bookshop, the player asks Priya about last night: “I was at home all evening. Ask Lucia Osei. They saw me there.” That question makes Priya fear the player. Outside the Abebe door, the player waits while Bartholomew Osei comes up twice and moves on. After the bookshop closes, Priya knocks at Hassan's door and goes inside. Through the door the player catches: “I have to tell someone. It was me. Arjun Osei. I never meant it to go so far.” The voice isn't identified, but the player saw Priya enter. That night Priya leaves the copper kettle at the far end of the street, unseen by anyone close by. The following morning, the player finds the dented kettle beside the body. Lina Osei approaches first; after waiting longer, the player sees Priya and makes the accusation. **Solved by overhearing and finding the weapon.** The book is told after Hamlet.

Background learned from developer inspection, not from this playthrough: Priya trusts Hassan most. The town's past also contains a lie Priya told Arjun, but the accusation at the end names envy of Arjun's good fortune as the motive.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-28-overhearing.txt](scripts/town-28-overhearing.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 28 < docs/printouts/scripts/town-28-overhearing.txt
```

```
A look at your town (seed 28)
  Present day. An ordinary village, where everyone knows the baker's hours.
  A village of 12 people on Marmalade Row, with the bakery, a florist's and a bookshop.
  Marmalade Row follows an old drovers' road, and still bends where the cattle once did.
  The bakery has stood here for a hundred and twenty years; the florist's opened twenty-nine years ago and the bookshop forty-nine.
  Ravi Silva: lives at 6 Marmalade Row.
  Priya Nakamura: the bookseller at the bookshop, walking out with Hassan Abebe, lives at 5 Marmalade Row.
  Lucia Osei: married to Arjun Osei, lives at 2 Marmalade Row.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the closed bakery door.
  • To the west: the dry mint planter.
  • To the south: the porter and the street phone.
  • To the southwest: the closed Abebe door.
  • Familiar faces: the clerk, the guest, and the porter.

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
  • Familiar faces: the clerk, the guest, and the porter.

aa .  ? ? ?
.  .  # ? ?
y  @  + ? ?
.  aT # ? ?
+  .  ? ? ?
?  .  ? ? ?
?  .  ? ? ?

> wait until evening

You notice the baker inside the bakery, a familiar face.
  • Inside the bakery: the bakery phone and the prep bench.
The baker's eyes have brightened.
You notice Ravi Silva to the south, a familiar face.
Ravi Silva goes out of sight.
You notice Arjun Osei to the south, a familiar face (the florist at the florist's).
Arjun Osei goes out of sight.
You notice Priya Nakamura to the south, a familiar face (the bookseller at the bookshop).
Priya Nakamura goes out of sight.
You notice Lina Osei to the south, a familiar face (Arjun Osei's child).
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
  • Familiar face: Hassan Abebe (walking out with Priya Nakamura).

> look
You are on the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the open bakery door.
  • To the west: the dry mint planter.
  • To the south: the street phone, Arjun Osei (lying still), and Hassan Abebe.
  • To the southwest: the closed Abebe door.
  • Familiar faces: the baker, the clerk, the guest, the porter, Arjun Osei (the florist at the florist's), and Hassan Abebe (walking out with Priya Nakamura).

aa . ?   ? ?
.  . #   ? .
y  @ a/a * T
.  T #   ? .
+  a ?   ? ?
?  . ?   ? ?
?  a ?   ? ?

> wait 60

You wait.
Hassan Abebe goes out of sight.
Hassan Abebe comes back into view, to the south.
Hassan Abebe goes out of sight.
Priya Nakamura comes back into view, to the south.
Priya Nakamura goes out of sight.
  • In the bakery doorway: the baker and the porter.

> time
Day 2 of spring, year 1, 9:01 (morning).

> go into the bookshop

You walk toward the bookshop.
  • To the north: the baker and the porter.
  • Inside the bakery: the closed crate.
  • To the southeast: the closed Osei door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed door of the florist's.
  • To the southeast: the closed Silva door.
  • To the southwest: the closed Nakamura door.
You go into the bookshop.
  • Beside you: Priya Nakamura and the flat iron.

> talk to priya nakamura
What do you say?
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
Enter a number, or type cancel or another command to move on.

> 4

You say, “What did you see last night?” Priya Nakamura replies, “I was at home all evening. Ask Lucia Osei. They saw me there.”
What do you say?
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
Enter a number, or type cancel or another command to move on.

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

> look
You are on the street.
  • To the north: the baker, the porter, and the street phone.
  • To the southwest: the closed door of the bookshop.
  • To the northwest: the clerk (sitting), the guest (sitting), and the dry mint planter.
  • To the southeast: the closed door of the florist's.
  • To the south: Arjun Osei (lying still).
  • To the east: the closed Osei door.
  • To the west: the closed Abebe door.
  • Familiar faces: the baker, the clerk, the guest, the porter, and Arjun Osei (the florist at the florist's).

aa .  ? ? ?
.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
+  @  + ? ?
+  .  + ? ?
?  a  ? ? ?

> wait until evening

You wait.
You stop waiting. Bartholomew Osei comes up to you.
  • Familiar face: Bartholomew Osei (Arjun Osei's child).

> wait until evening

You wait.
Bartholomew Osei goes out of sight.
  • To the north: the baker and the porter.
Bartholomew Osei comes back into view, to the north.
You stop waiting. Bartholomew Osei comes up to you.

> wait until evening

You wait.
Bartholomew Osei goes out of sight.
Ravi Silva comes back into view, to the south.
Ravi Silva goes out of sight.
  • To the north: the baker and the porter.
  • To the north: the baker and the porter.
It is evening now. Priya Nakamura comes up to you.

> wait 10

You wait.
You hear a knock. Priya Nakamura knocks on the Abebe door.
  • To the north: the baker and the porter.
  • Priya Nakamura goes out of sight.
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
  • Familiar faces: the baker, the clerk, the guest, the porter, and Arjun Osei (the florist at the florist's).

aa .  ? ? ?
.  .  # ? ?
y  aa ? ? ?
.  T  # ? ?
+  @  + ? ?
+  .  + ? ?
?  a  ? ? ?

> story
The day so far: Word came that Arjun Osei had died. The day passed quietly on the street. I caught someone saying they'd done it, but not who.

> go home

You head home.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • To the south: Priya Nakamura.
  • Inside the bakery: the bakery phone and the prep bench.
  • Priya Nakamura moves farther away.
You head home to your house. You are in your living room.
  • To the south: the closed pantry.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: Word came that Arjun Osei had died. The day passed quietly on the street. I caught someone saying they'd done it, but not who.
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
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed door of the florist's.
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
  • Familiar faces: the clerk, the guest, and Arjun Osei (the florist at the florist's).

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
You stop waiting. Lina Osei comes up to you. Lina Osei's eyes are red.

> wait 60

You wait.
Lina Osei goes out of sight.
You stop waiting. Priya Nakamura comes up to you.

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
  • Familiar faces: the clerk, the guest, Arjun Osei (the florist at the florist's), and Priya Nakamura (the bookseller at the bookshop).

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
Word came that Arjun Osei had died. The day passed quietly on the street. I caught someone saying they'd done it, but not who. The day passed quietly at home.

Chapter 3 — The truth named
“The rest is silence.” — Hamlet, Act 5, Scene 2

Day 3 of spring, year 1, so far
I found the copper kettle, and it bore the mark of what had been done. I named Priya Nakamura as the one who did it, and it all came out.
```
