# Seed 28, Marmalade Row: talking after a death

**Written after playing — summary and spoilers, not game output.**

Talking differs by who you talk to (depth step 5, content version 107). The same town as [the overhearing way](town-28-overhearing.md). The player sleeps the first day away, and in the morning word comes that Arjun Osei, the florist, has been found at the far end of the street. They knock at the Osei house, and Bartholomew, one of Arjun's children, lets them in. Inside are Arjun's widow Lucia and their other children, Lina and Tariq.

To each of the family the menu offers first “I'm so sorry about Arjun.”, and it's gone once said. From content version 108 each grieves in their own way, drawn from their nature and the seed, and steps through their own answers. All three here are outgoing and warm, and grieve openly, but each answers in their own words. From content version 109 the news hits each of them differently too, and shows differently: Lina's and Tariq's eyes are red, while Lucia's grief, as deep as theirs, doesn't show on the face. Bartholomew, calm by nature, grieves by keeping busy; the news weighs less on Bartholomew, and nothing shows. Lucia, his wife: “They'd have liked that you came by.” Lina, his daughter: “It doesn't feel real yet. They were here at supper.” Tariq, his son: “Come and sit a minute. I don't want to be alone with it.” Lucia and Lina are outgoing, so a hello brings their news unasked, said gently in grief: “Hello. I keep thinking about last night. At 19:19, I saw Arjun Osei go out.” That's the last time the family saw him. At the bakery, where nobody is grieving, the baker's menu still asks “How's the bread today?”. The porter, an introvert, just says hello. Introverts open up in a quiet word instead: alone with someone they know, they trust them a step more, once a day, unannounced, so it doesn't show in a transcript. Nobody else in this small town happens to call on the Oseis; [calling on the bereaved](town-15-calling.md) shows a town where they do.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, in the tidy layout. The player's commands are in [scripts/town-28-talking.txt](scripts/town-28-talking.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 28 < docs/printouts/scripts/town-28-talking.txt
```

```
A look at your town (seed 28)
  Present day. An ordinary village, where everyone knows the baker's hours.
  A village of 12 people on Marmalade Row, with the bakery, a florist's and a bookshop.
  Marmalade Row follows an old drovers' road, and still bends where the cattle once did.
  The bakery has stood here for a hundred and twenty years; the florist's opened fifty-two years ago and the bookshop a hundred.
  Ravi Silva: lives at 6 Marmalade Row.
  Priya Nakamura: the bookseller at the bookshop, walking out with Hassan Abebe, lives at 5 Marmalade Row.
  Lucia Osei: married to Arjun Osei, lives at 2 Marmalade Row.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the closed bakery door.
  • To the south: the open community food stand, the porter, and the street phone.
  • To the west: the dry mint planter.
  • In the community food stand: the carrot.
  • To the southwest: the closed Abebe door.
  • Familiar faces: the clerk, the guest, and the porter.

aa .  ? ? ?
.  .  # ? ?
y  @  + ? ?
.  aT # ? ?
+  .  ? ? ?
?  c* ? ? ?
?  .  ? ? ?
Map: @ you · a someone · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> look
You are on the street.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the closed bakery door.
  • To the south: the open community food stand, the porter, and the street phone.
  • To the west: the dry mint planter.
  • In the community food stand: the carrot.
  • To the southwest: the closed Abebe door.
  • Familiar faces: the clerk, the guest, and the porter.

aa .  ? ? ?
.  .  # ? ?
y  @  + ? ?
.  aT # ? ?
+  .  ? ? ?
?  c* ? ? ?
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
  • To the south: the open community food stand, the street phone, Arjun Osei (lying still), and Hassan Abebe.
  • To the west: the dry mint planter.
  • In the community food stand: the carrot.
  • To the southwest: the closed Abebe door.
  • Familiar face: Hassan Abebe (walking out with Priya Nakamura).

> walk to arjun osei

You walk toward Arjun Osei.
  • Inside the bakery: the closed crate.
  • To the southeast: the closed Osei door.
  • Hassan Abebe takes a step.
  • To the southeast: the closed door of the florist's.
  • To the southwest: the closed door of the bookshop.
  • Hassan Abebe takes a step.
You reach Arjun Osei. You hear a knock. Hassan Abebe knocks on the Nakamura door.
  • To the southeast: the closed Silva door.
  • To the southwest: the closed Nakamura door.

> walk to the osei door

You reach the Osei door.

> knock on the osei door

You knock on the Osei door. Bartholomew Osei opens the door and lets you in. You are in Arjun Osei's home, at 2 Marmalade Row.
  • Beside you: Bartholomew Osei, Lina Osei, Lucia Osei, and Tariq Osei.
  • Lina Osei's eyes are red.
  • Tariq Osei's eyes are red.
  • Familiar faces: Bartholomew Osei (Arjun Osei's child), Lucia Osei (married to the late Arjun Osei), and Tariq Osei (Arjun Osei's child).

> look
You are in Arjun Osei's home, at 2 Marmalade Row.
  • Beside you: Bartholomew Osei, Lina Osei, Lucia Osei, and Tariq Osei.
  • Lina Osei's eyes are red.
  • Tariq Osei's eyes are red.
  • Familiar faces: Bartholomew Osei (Arjun Osei's child), Lina Osei (Arjun Osei's child), Lucia Osei (married to the late Arjun Osei), and Tariq Osei (Arjun Osei's child).

@aaaa . . . .
.     . # ? ?
.     . # ? ?
.     . ? ? ?

> talk to lucia osei
What do you say?
  1. I'm so sorry about Arjun.
  2. Hello.
  3. How are you holding up?
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
Enter a number, or type cancel or another command to move on.

> 1

You say, “I'm so sorry about Arjun.” Lucia Osei replies, “They'd have liked that you came by.”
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

> talk to lucia osei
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

> 1

You say, “Hello.” Lucia Osei replies, “Hello. I keep thinking about last night. At 19:19, I saw Arjun Osei go out.”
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

> 2

You say, “How are you holding up?” Lucia Osei replies, “Not so good, to be honest. It's been a hard day.”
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

> talk to lina osei
What do you say?
  1. I'm so sorry about Arjun.
  2. Hello.
  3. How are you holding up?
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
Enter a number, or type cancel or another command to move on.

> 1

You say, “I'm so sorry about Arjun.” Lina Osei replies, “It doesn't feel real yet. They were here at supper.”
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

> 1

You say, “Hello.” Lina Osei replies, “Hello. I keep thinking about last night. At 19:19, I saw Arjun Osei go out.”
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

> talk to tariq osei
What do you say?
  1. I'm so sorry about Arjun.
  2. Hello.
  3. How are you holding up?
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
Enter a number, or type cancel or another command to move on.

> 1

You say, “I'm so sorry about Arjun.” Tariq Osei replies, “Come and sit a minute. I don't want to be alone with it.”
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

> go out

You go out onto the street.
  • To the northwest: the clerk (sitting), the guest (sitting), and the dry mint planter.
  • To the south: the open community food stand and Arjun Osei (lying still).
  • To the southeast: the closed door of the florist's.
  • To the southwest: the closed door of the bookshop.
  • In the community food stand: the carrot.
  • To the north: the street phone.
  • To the east: the closed Osei door.
  • To the west: the closed Abebe door.

> go into the bakery

You walk toward the bakery.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • Inside the bakery: the baker, the bakery phone, the porter, and the prep bench.
You reach the bakery doorway.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the closed crate.
You enter the bakery.

> look
You are in the bakery.
  • Beside you: the baker, the porter, and the prep bench.
  • To the east: the bakery phone.
  • To the north: the closed crate.
  • To the west: the open bakery door.
  • Outside on the street: the dry mint planter.
  • Familiar faces: the baker and the porter.

? ? ? .    .
. ? # C    .
y . / @aa* T
. ? # .    .
? ? ? #    #
? ? ? ?    ?
? ? ? ?    ?

> talk to the baker
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. What's been on your mind lately?
  7. How's the bread today?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. Where can I write to you?
Enter a number, or type cancel or another command to move on.

> 1

You say, “Hello.” The baker replies, “Good to see you again.”
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. What's been on your mind lately?
  7. How's the bread today?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. Where can I write to you?
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> talk to the porter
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
  10. Where can I write to you?
  11. What number can I reach you on?
Enter a number, or type cancel or another command to move on.

> 1

You say, “Hello.” The porter replies, “Good to see you again.”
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
  10. Where can I write to you?
  11. What number can I reach you on?
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> story
The day so far: Word came that Arjun Osei had died. Bartholomew Osei let me into their home. I told Lucia Osei I was sorry for their loss.
```
