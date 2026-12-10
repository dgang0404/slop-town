# Seed 15, Willowbank Street: calling on the bereaved

**Written after playing — summary and spoilers, not game output.**

Grief and sympathy differ by person. On the first evening Arjun Walsh, the hardware shopkeeper, is killed at the far end of Willowbank Street. In the morning the player knocks at the Walsh home, where their husband Ivan is alone, and stays the day with him.

The day after a death, some townsfolk call on the bereaved. Who goes is drawn from the seed: someone who liked the dead more often, someone warm sometimes, others rarely, and some never. Here only Ingrid Castillo, the confectioner, comes: “I'm so sorry about Arjun.” Her spouse Anouk and Clara Murphy don't. Ivan, who looks tired and keeps busy, grieves by seeing to things, and steps through his own answers, so he doesn't say the same thing twice: to the player “I'm keeping busy. It helps.”, to Ingrid “There's a lot to see to. But it's kind of you.” The player, beside them, hears the visit, and the wait stops for it. Ingrid says her word once and goes on with her day. From version 232 the player's story keeps it: “Nothing happened all morning at 5 Willowbank Street. I heard Ingrid Castillo offer sympathy. Nothing happened all afternoon …”, where it had said nothing happened all day.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, in the tidy layout. The player's commands are in [scripts/town-15-calling.txt](scripts/town-15-calling.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 15 < docs/printouts/scripts/town-15-calling.txt
```

```
A look at your town (seed 15)
  Present day. A village a little off the main road, where most faces are known by sight.
  A village of 9 people on Willowbank Street, with the bakeshop, a sweet shop and a hardware shop.
  Willowbank Street was built for the quarry workers, and the stone in its walls came from up the hill.
  The bakeshop has stood here for ninety years; the sweet shop opened fifty-two years ago and the hardware shop fifteen.
  Ivan and Arjun Walsh married four years ago.
  Arjun Walsh: the shopkeeper at the hardware shop, married to Ivan Walsh, a trans man, lives at 5 Willowbank Street.
  Ivan Walsh: married to Arjun Walsh, a nonbinary person, lives at 5 Willowbank Street.
  Ingrid Castillo: the confectioner at the sweet shop, married to Anouk Castillo, a woman, lives at 2 Willowbank Street.
  You are Elena Cohen, a traveler. You are a man.
  You've lived here a while, and know most faces. You find yourself wondering who, in this town, you might come to love.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a nugget egg, two wing eggs, a hamburger egg, a meatball egg, a steak egg, a meatloaf egg, a turkey leg egg, and three roast turkey eggs.
  • To the south: an open painted food stand, an open laying coop, the steward, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food stand: a pear.
  • To the southwest: the closed Murphy door.
  • Familiar faces: the clerk, the guest, and the steward.

aa .            ? ? ?
.  .            # ? ?
y  @            + ? ?
.  aT           # ? ?
+  c*           ? ? ?
?  ***********c ? ? ?
?  .            ? ? ?
?  .            ? ? ?
?  .            ? ? ?
Map: @ you · a someone · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> look
You are on the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a nugget egg, two wing eggs, a hamburger egg, a meatball egg, a steak egg, a meatloaf egg, a turkey leg egg, and three roast turkey eggs.
  • To the south: an open painted food stand, an open laying coop, the steward, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food stand: a pear.
  • To the southwest: the closed Murphy door.
  • Familiar faces: the clerk, the guest, and the steward.

aa .            ? ? ?
.  .            # ? ?
y  @            + ? ?
.  aT           # ? ?
+  c*           ? ? ?
?  ***********c ? ? ?
?  .            ? ? ?
?  .            ? ? ?
?  .            ? ? ?

> wait until evening

You wait.
  • Inside the bakeshop: a bakeshop phone and a prep bench.
  • You notice the cook inside the bakeshop, a familiar face.
You notice Arjun Walsh to the south, a familiar face (the shopkeeper at the hardware shop). Arjun Walsh is smiling.
Arjun Walsh goes out of sight.
The cook is smiling.
You notice Ingrid Castillo to the south, a familiar face (the confectioner at the sweet shop).
Ingrid Castillo goes out of sight.
You notice Clara Murphy to the south, a familiar face.
You stop waiting. Clara Murphy passes close by. The painted door is now open.
  • Inside the bakeshop: the steward.

> go home

You head home to your house. You are in your living room.
  • To the south: the painting and the closed pantry.
  • To the southeast: the settee.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
  • To the southeast: the lamp.
You lie down and go to sleep.
Looking back on the day: Nothing happened all morning.
You wake up.

> time
Day 1 of spring, year 1, 18:59 (evening).

> wait until morning

You wait.
Word spreads along the street like a chill: Arjun Walsh has been found in the street at the far end of Willowbank Street, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • In the bakeshop doorway: the cook and the steward.
  • To the south: Arjun Walsh (lying still).

> look
You are on the street.
You're hungry.
  • Inside the bakeshop: the bakeshop phone and the prep bench.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: the open painted door.
  • In the laying coop: a nugget egg, two wing eggs, a hamburger egg, a meatball egg, a steak egg, a meatloaf egg, a turkey leg egg, and three roast turkey eggs.
  • To the south: the open painted food stand, the open laying coop, the street phone, and Arjun Walsh (lying still).
  • To the west: the dry mint planter.
  • In the bakeshop doorway: the cook and the steward.
  • In the painted food stand: the pear.
  • To the southwest: the closed Murphy door.
  • Familiar faces: the clerk, the guest, the cook, the steward, and Arjun Walsh (the shopkeeper at the hardware shop).

aa .            ?   ? ?
.  .            #   ? .
y  @            /aa * T
.  T            #   ? .
+  c*           ?   ? ?
?  ***********c ?   ? ?
?  .            ?   ? ?
?  .            ?   ? ?
?  a            ?   ? ?

> walk to arjun walsh

You walk toward Arjun Walsh.
  • Inside the bakeshop: a closed chest.
  • To the southeast: the closed Castillo door.
  • To the southeast: the closed door of the sweet shop.
  • To the southwest: the closed door of the hardware shop.
  • To the southwest: the closed Walsh door.
  • To the southwest: the closed door of number 7.
  • To the southeast: the closed door of number 8.
You reach Arjun Walsh.
  • To the southeast: the closed door of number 10.
  • To the southwest: the closed door of number 9.

> walk to the walsh door

You reach the Walsh door.

> knock on the walsh door

You knock on the Walsh door. Ivan Walsh opens the door and lets you in. You are in Ivan Walsh's home, at 5 Willowbank Street.
  • To the east: Ivan Walsh.
  • Ivan Walsh looks tired, and keeps busy.
  • To the southeast: a closed cupboard and a photograph.
  • To the south: an armchair.
  • Familiar face: Ivan Walsh (married to the late Arjun Walsh, a nonbinary person).

> walk to ivan walsh

You reach Ivan Walsh. Ivan Walsh looks up and sees it's you.

> look
You are in Ivan Walsh's home, at 5 Willowbank Street.
You're hungry.
  • To the east: Ivan Walsh.
  • Ivan Walsh looks tired, and keeps busy.
  • To the southeast: the closed cupboard.
  • To the south: the photograph.
  • To the southwest: the armchair.
  • Familiar face: Ivan Walsh (married to the late Arjun Walsh, a nonbinary person).

? # # # ?
# . @ a #
# * * C #
? # # # ?

> talk to ivan walsh
What do you say?
  1. I heard about Arjun. I'm sorry.
  2. Hello.
  3. How are you holding up?
  4. What have you seen around here?
  5. What did you see last night?
  6. I won't keep you. Take care.
  7. Is there anything I can help you with?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
Enter a number, or type cancel or another command to move on.

> 1

You say, “I heard about Arjun. I'm sorry.” Ivan Walsh replies, “I'm keeping busy. It helps.”
What do you say?
  1. How are you holding up?
  2. I won't keep you. Take care.
  3. Is there anything I can help you with?
Type “talk to Ivan Walsh” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until evening

You wait.
You stop waiting. Ingrid Castillo comes in.

> wait until evening

You wait.
You stop waiting. You hear Ingrid Castillo tell Ivan Walsh, “I'm so sorry about Arjun.” Ivan Walsh answers, “There's a lot to see to. But it's kind of you.”
  • Beside you: Ingrid Castillo.

> wait until evening

You wait.
Ingrid Castillo goes out of sight.
It is evening now.

> story
The day so far: Word came that Arjun Walsh had died. Ivan Walsh let me into his home. I told Ivan Walsh I was sorry for his loss. Nothing happened all morning at 5 Willowbank Street. I heard Ingrid Castillo offer sympathy. Nothing happened all afternoon at 5 Willowbank Street.
```
