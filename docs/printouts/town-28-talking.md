# Seed 28, Marmalade Row: talking after a death

Talking differs by who you talk to (depth step 5, content version 107). The same town as [the overhearing way](town-28-overhearing.md). The player sleeps the first day away, and in the morning word comes that Arjun Osei, the florist, has been found at the far end of the street. They knock at the Osei house, and Bartholomew, one of Arjun's children, lets them in. Inside are Arjun's widow Lucia and their other children, Lina and Tariq.

To each of the family the menu offers first “I'm so sorry about Arjun.”, and it's gone once said. From content version 108 each grieves in their own way, drawn from their nature and the seed, and steps through their own answers. All three here are outgoing and warm, and grieve openly, but each answers in their own words. Lucia, his wife: “They'd have liked that you came by.” Lina, his daughter: “It doesn't feel real yet. They were here at supper.” Tariq, his son: “Come and sit a minute. I don't want to be alone with it.” Lucia and Lina are outgoing, so a hello brings their news unasked, said gently in grief: “Hello. I keep thinking about last night. At 19:19, I saw Arjun Osei go out.” That's the last time the family saw him. At the bakery, where nobody is grieving, the baker's menu still asks “How's the bread today?”. The porter, an introvert, just says hello. Introverts open up in a quiet word instead: alone with someone they know, they trust them a step more, once a day, unannounced, so it doesn't show in a transcript. Nobody else in this small town happens to call on the Oseis; [calling on the bereaved](town-15-calling.md) shows a town where they do.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, in the tidy layout. The player's commands are in [scripts/town-28-talking.txt](scripts/town-28-talking.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 28 < docs/printouts/scripts/town-28-talking.txt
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

> walk to arjun osei

You walk toward Arjun Osei.
  • Inside the bakery: the closed crate.
  • To the southeast: the closed Osei door.
  • Hassan Abebe takes a step.
  • Out of sight now: the baker, the bakery phone, the porter, and the prep bench.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed door of the florist's.
  • Hassan Abebe takes a step.
  • Out of sight now: the crate and the bakery door.
You reach Arjun Osei. You hear a knock. Hassan Abebe knocks on the Nakamura door.
  • To the southeast: the closed Silva door.
  • To the southwest: the closed Nakamura door.
  • Out of sight now: Hassan Abebe.

> walk to the osei door

You reach the Osei door.
  • Out of sight now: the Silva door and the Nakamura door.

> knock on the osei door

You knock on the Osei door. Bartholomew Osei opens the door and lets you in. You are in Arjun Osei's home, at 2 Marmalade Row.
  • Beside you: Bartholomew Osei, Lina Osei, Lucia Osei, and Tariq Osei.
  • Known from around town: Bartholomew Osei, Lucia Osei, and Tariq Osei.

> look
You are in Arjun Osei's home, at 2 Marmalade Row.
  • Beside you: Bartholomew Osei, Lina Osei, Lucia Osei, and Tariq Osei.
  • Known from around town: Bartholomew Osei, Lina Osei, Lucia Osei, and Tariq Osei.

@aaaa . . . .
.     . # ? ?
.     . # ? ?
.     . ? ? ?

> introduce yourself to lucia osei

You introduce yourself to Lucia Osei.

> talk to lucia osei
What do you say? Enter a number, or type cancel or another command to move on.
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

> 1

You say, “I'm so sorry about Arjun.” Lucia Osei replies, “They'd have liked that you came by.”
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

> talk to lucia osei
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

> 1

You say, “Hello.” Lucia Osei replies, “Hello. I keep thinking about last night. At 19:19, I saw Arjun Osei go out.”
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

> 2

You say, “How are you holding up?” Lucia Osei replies, “Not so good, to be honest. It's been a hard day.”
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

> introduce yourself to lina osei

You introduce yourself to Lina Osei.

> talk to lina osei
What do you say? Enter a number, or type cancel or another command to move on.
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

> 1

You say, “I'm so sorry about Arjun.” Lina Osei replies, “It doesn't feel real yet. They were here at supper.”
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

> 1

You say, “Hello.” Lina Osei replies, “Hello. I keep thinking about last night. At 19:19, I saw Arjun Osei go out.”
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

> introduce yourself to tariq osei

You introduce yourself to Tariq Osei.

> talk to tariq osei
What do you say? Enter a number, or type cancel or another command to move on.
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

> 1

You say, “I'm so sorry about Arjun.” Tariq Osei replies, “Come and sit a minute. I don't want to be alone with it.”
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

> go out

You go out onto the street.
  • To the southwest: the closed door of the bookshop.
  • To the northwest: the clerk (sitting), the guest (sitting), and the dry mint planter.
  • To the southeast: the closed door of the florist's.
  • To the north: the street phone.
  • To the south: Arjun Osei (lying still).
  • To the east: the closed Osei door.
  • To the west: the closed Abebe door.

> go into the bakery

You walk toward the bakery.
  • Inside the bakery: the closed crate.
  • To the northeast: the open bakery door.
  • Out of sight now: the door of the bookshop and the door of the florist's.
  • Inside the bakery: the baker, the bakery phone, the porter, and the prep bench.
  • Out of sight now: the crate and the Osei door.
You reach the bakery doorway.
  • Outside on the street: the clerk, the guest, the mint planter, and the street phone.
  • Inside the bakery: the closed crate.
  • Out of sight now: Arjun Osei.
You enter the bakery.
  • Out of sight now: the clerk, the guest, the street phone, and the Abebe door.

> look
You are in the bakery.
  • Beside you: the baker, the porter, and the prep bench.
  • To the east: the bakery phone.
  • To the north: the closed crate.
  • To the west: the open bakery door.
  • Outside on the street: the dry mint planter.
  • Known from around town: the baker and the porter.

? ? ? .    .
. ? # C    .
y . / @aa* T
. ? # .    .
? ? ? #    #
? ? ? ?    ?
? ? ? ?    ?

> talk to the baker
What do you say? Enter a number, or type cancel or another command to move on.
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

> 1

You say, “Hello.” The baker replies, “Good to see you again.”
What do you say? Enter a number, or type cancel or another command to move on.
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

> cancel
Cancelled.

> talk to the porter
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
  10. Where can I write to you?
  11. What number can I reach you on?

> 1

You say, “Hello.” The porter replies, “Good to see you again.”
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
  10. Where can I write to you?
  11. What number can I reach you on?

> cancel
Cancelled.

> story
The day so far: Word came that Arjun Osei had died. Bartholomew Osei let me into their home. I met Lucia Osei. I told Lucia Osei I was sorry for their loss. I met Lina Osei and Tariq Osei.
```
