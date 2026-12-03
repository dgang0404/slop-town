# Seed 15, Willowbank Street: calling on the bereaved

**Written after playing — summary and spoilers, not game output.**

Grief and sympathy differ by person (content version 108). On the first evening Marcus Santos, the hardware shopkeeper, is killed at the far end of Willowbank Street. In the morning the player knocks at the Santos home, where his husband Oskar is alone, and stays the day with him.

The day after a death, some townsfolk call on the bereaved. Who goes is drawn from the seed: someone who liked the dead more often, someone warm sometimes, others rarely, and some never. Here Saffron and Ruth Fischer, a married couple from number 2, both come, separately. Each offers sympathy in their own words, by their nature: Saffron, warm (and an introvert, but warmth speaks first), “I'm so sorry about Marcus.”; Ruth, outgoing, “I was so sorry to hear about Marcus.” Rosa Yilmaz, prickly and with no particular liking for Marcus, doesn't come. Oskar grieves openly, and steps through his own answers, so he doesn't say the same thing twice: to the player “That's kind of you. I keep expecting them to walk in.”, to Saffron “They'd have liked that you came by.”, to Ruth “It helps to hear it. I keep telling myself they'll be home soon.” The player, beside them, hears each visit, and the wait stops for it. Each caller says their word once and goes on with their day.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, in the tidy layout. The player's commands are in [scripts/town-15-calling.txt](scripts/town-15-calling.txt). To play it again:

```
go run ./cmd/sloptown bakery -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 15 < docs/printouts/scripts/town-15-calling.txt
```

```
A look at your town (seed 15)
  Present day. A village a little off the main road, where most faces are known by sight.
  A village of 9 people on Willowbank Street, with the bakery, a sweet shop and a hardware shop.
  Willowbank Street was built for the quarry workers, and the stone in its walls came from up the hill.
  The bakery has stood here for ninety years; the sweet shop opened forty-three years ago and the hardware shop eighty-six.
  Oskar and Marcus Santos married three years ago.
  Marcus Santos: the shopkeeper at the hardware shop, married to Oskar Santos, lives at 5 Willowbank Street.
  Oskar Santos: married to Marcus Santos, lives at 5 Willowbank Street.
  Ruth Fischer: the confectioner at the sweet shop, married to Saffron Fischer, lives at 2 Willowbank Street.
  You've lived here a while, and know most faces. You find yourself thinking how good it would be to have this street's trust.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the closed bakery door.
  • To the south: the open community food stand, the porter, and the street phone.
  • To the west: the dry mint planter.
  • In the community food stand: the carrot.
  • To the southwest: the closed Yilmaz door.
  • Familiar faces: the clerk, the guest, and the porter.

aa .  ? ? ?
.  .  # ? ?
y  @  + ? ?
.  aT # ? ?
+  c* ? ? ?
?  .  ? ? ?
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
  • To the southwest: the closed Yilmaz door.
  • Familiar faces: the clerk, the guest, and the porter.

aa .  ? ? ?
.  .  # ? ?
y  @  + ? ?
.  aT # ? ?
+  c* ? ? ?
?  .  ? ? ?
?  .  ? ? ?

> wait until evening

You notice the baker inside the bakery, a familiar face.
  • Inside the bakery: the bakery phone and the prep bench.
You notice Marcus Santos to the south, a familiar face (the shopkeeper at the hardware shop).
Marcus Santos goes out of sight.
The baker has a small smile at the corners of their mouth.
You notice Ruth Fischer to the south, a familiar face (the confectioner at the sweet shop).
Ruth Fischer goes out of sight.
You notice Rosa Yilmaz to the south, a familiar face.
You stop waiting. Rosa Yilmaz comes up to you. The bakery door is now open.
  • Inside the bakery: the porter.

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
Day 1 of spring, year 1, 18:18 (evening).

> wait until morning

You wait.
Word spreads along the street like a chill: Marcus Santos has been found in the street at the far end of Willowbank Street, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the open bakery door.
  • To the south: the open community food stand, the street phone, and Marcus Santos (lying still).
  • To the west: the dry mint planter.
  • In the community food stand: the carrot.
  • To the southwest: the closed Yilmaz door.

> look
You are on the street.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the northwest: the clerk (sitting) and the guest (sitting).
  • To the east: the open bakery door.
  • To the south: the open community food stand, the street phone, and Marcus Santos (lying still).
  • To the west: the dry mint planter.
  • In the community food stand: the carrot.
  • To the southwest: the closed Yilmaz door.
  • Familiar faces: the baker, the clerk, the guest, the porter, and Marcus Santos (the shopkeeper at the hardware shop).

aa .  ?   ? ?
.  .  #   ? .
y  @  a/a * T
.  T  #   ? .
+  c* ?   ? ?
?  .  ?   ? ?
?  a  ?   ? ?

> walk to marcus santos

You walk toward Marcus Santos.
  • Inside the bakery: the closed crate.
  • To the southeast: the closed Fischer door.
  • To the southeast: the closed door of the sweet shop.
  • To the southwest: the closed door of the hardware shop.
You reach Marcus Santos.
  • To the southwest: the closed Santos door.

> walk to the santos door

You reach the Santos door.

> knock on the santos door

You knock on the Santos door. Oskar Santos opens the door and lets you in. You are in Oskar Santos's home, at 5 Willowbank Street.
  • Beside you: Oskar Santos.
  • Familiar face: Oskar Santos (married to the late Marcus Santos).

> look
You are in Oskar Santos's home, at 5 Willowbank Street.
  • Beside you: Oskar Santos.
  • Familiar face: Oskar Santos (married to the late Marcus Santos).

? #  # ? ?
# @a . . #
# .  . . #
? #  # # ?

> talk to oskar santos
What do you say?
  1. I'm so sorry about Marcus.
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

You say, “I'm so sorry about Marcus.” Oskar Santos replies, “That's kind of you. I keep expecting them to walk in.”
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

> wait until evening

You wait.
You stop waiting. Saffron Fischer comes in.
  • Familiar face: Saffron Fischer (married to Ruth Fischer).

> wait until evening

You wait.
You stop waiting. You hear Saffron Fischer tell Oskar Santos, “I'm so sorry about Marcus.” Oskar Santos answers, “They'd have liked that you came by.”

> wait until evening

Saffron Fischer goes out of sight.
You stop waiting. Ruth Fischer comes in.

> wait until evening

You wait.
You stop waiting. You hear Ruth Fischer tell Oskar Santos, “I was so sorry to hear about Marcus.” Oskar Santos answers, “It helps to hear it. I keep telling myself they'll be home soon.”

> wait until evening

Ruth Fischer goes out of sight.
It is evening now.

> story
The day so far: Word came that Marcus Santos had died. Oskar Santos let me into their home. I told Oskar Santos I was sorry for their loss. The day passed quietly at 5 Willowbank Street.
```
