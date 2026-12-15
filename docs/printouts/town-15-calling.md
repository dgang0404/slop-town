# Seed 15, Willowbank Street: calling on the bereaved

**Written after playing — summary and spoilers, not game output.**

Grief and sympathy differ by person. On the first evening Arjun Walsh is killed at the far end of Willowbank Street. It was played again at the old-save clean-up (11 December 2026), at version 269. Since the street gained its police station, Arjun's husband, Ivan Walsh, is its constable, and that changes the day.

The player waits until evening, sleeps, and waits for the morning. Arjun was found at seven, and by the time the player comes out at eight, Ivan has carried him home to be laid out ([food and sleep, step 13](../plans/food-and-sleep.md)), so the street is empty. Ivan isn't at home: he's at work in the police station, and "looks tired, and keeps busy". The player goes in and tells him, "I heard about Arjun. I'm sorry." He answers in his own way of grieving, "I'm keeping busy. It helps.", and the player stays the day with him there. The story keeps it: "Word came that Arjun Walsh had died. I told Ivan Walsh I was sorry for his loss."

**Ingrid calls at the station.** The day after a death, some townsfolk call on the bereaved, drawn from the seed, between ten and four. Since the owner's decision of 11 December 2026, callers find the bereaved wherever they're likely to be ([food and sleep, step 12](../plans/food-and-sleep.md)). Ivan is on shift, so Ingrid Castillo looks for him at the police station and finds him there. The player's wait stops for it: "You hear Ingrid Castillo tell Ivan Walsh, “I'm so sorry about Arjun.” Ivan Walsh answers, “There's a lot to see to. But it's kind of you.”" The story keeps it: "I heard Ingrid Castillo offer sympathy."

**Recorded again on 13 December 2026** from the same commands, after friends began to seek each other out. On his last afternoon Arjun Walsh knocks on Clara Murphy's door, so he no longer passes the player and stops the wait. The player now waits until evening, sleeps, and wakes after one in the morning before waiting for the morning. Everything from the morning on is as before.

**Recorded again on 13 December 2026** from the same commands, after the terminal tidy-ups ([terminal plan](../plans/terminal.md), steps 3 and 4): `actions` now groups what can be done, with things that take the same commands on one line, and in a conversation the choices that follow a reply come straight under it, without the question and how-to lines, which show once on entering a conversation and again on `?`.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Recorded again on 14 December 2026: memories that don't fit on the talk menu now come at its end, under “Tell them about…”, or on their own when there's only one.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, in the tidy layout. The player's commands are in [scripts/town-15-calling.txt](scripts/town-15-calling.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 15 < docs/printouts/scripts/town-15-calling.txt
```

```
A look at your town (seed 15)
  Years from now. A village so quiet that birdsong carries from one end of the high street to the other.
  A village of 9 people on Willowbank Street, with the bakeshop, a tea room, a florist's, a police station and a graveyard.
  Willowbank Street runs down to the old bridge, and the river sets the town's moods.
  The bakeshop has stood here for forty years; the tea room opened twenty years ago, the florist's three, the police station nineteen and the graveyard twenty-three.
  Ivan and Arjun Walsh married four years ago.
  Arjun Walsh: married to Ivan Walsh, a trans man, lives at 5 Willowbank Street.
  Ivan Walsh: the police constable at the police station, married to Arjun Walsh, a nonbinary person, lives at 5 Willowbank Street.
  Ingrid Castillo: the tea maker at the tea room, married to Anouk Castillo, a woman, lives at 2 Willowbank Street.
  You are Elena Cohen, a traveler. You are a man.
  You've lived here a while, and know most faces. You find yourself wondering who, in this town, you might come to love.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
The pavements of Willowbank Street are still wet, and hold the sky in long grey strips.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a nugget egg, two wing eggs, a hamburger egg, a meatball egg, a steak egg, a meatloaf egg, a turkey leg egg, and three roast turkey eggs.
  • To the south: an open painted food stand, an open laying coop, the steward, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food stand: a pear.
  • To the southwest: the closed Murphy door.
  • Familiar faces: the clerk, the guest, and the steward.

2 .            ? ? ?
. .            # ? ?
y @            + ? ?
. 1T           # ? ?
+ c*           ? ? ?
? ***********c ? ? ?
? .            ? ? ?
? .            ? ? ?
? .            ? ? ?
? .            ? ? ?
Who's who: 1 the steward · 2 the clerk and the guest, sitting at the table
Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> look
You are on the street.
The pavements of Willowbank Street are still wet, and hold the sky in long grey strips.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a nugget egg, two wing eggs, a hamburger egg, a meatball egg, a steak egg, a meatloaf egg, a turkey leg egg, and three roast turkey eggs.
  • To the south: an open painted food stand, an open laying coop, the steward, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food stand: a pear.
  • To the southwest: the closed Murphy door.
  • Familiar faces: the clerk, the guest, and the steward.

2 .            ? ? ?
. .            # ? ?
y @            + ? ?
. 1T           # ? ?
+ c*           ? ? ?
? ***********c ? ? ?
? .            ? ? ?
? .            ? ? ?
? .            ? ? ?
? .            ? ? ?
Who's who: 1 the steward · 2 the clerk and the guest, sitting at the table

> wait until evening

You wait.
  • Inside the bakeshop: a bakeshop phone and a prep bench.
  • You notice the cook inside the bakeshop, a familiar face.
You notice Arjun Walsh to the south, a familiar face (married to Ivan Walsh, a trans man).
You notice Anouk Castillo to the south, a familiar face (the sexton at the graveyard).
You hear a knock. Arjun Walsh knocks on the Murphy door.
  • Arjun Walsh goes out of sight.
You notice Ivan Walsh to the south, a familiar face (the police constable at the police station).
Ivan Walsh goes out of sight.
You notice Clara Murphy to the south, a familiar face (the tool keeper at the tool share).
  • Anouk Castillo goes out of sight.
Clara Murphy goes out of sight.
Arjun Walsh comes back into view, to the south.
Arjun Walsh moves slowly through a set of practised forms, striking at the air, turning, and striking again.
The cook is smiling.
Arjun Walsh goes out of sight.
You notice Ingrid Castillo to the south, a familiar face (the confectioner at the sweet shop).
Ingrid Castillo goes out of sight.
It is evening now. The last of the light catches a weathervane above Willowbank Street and lets it go. The painted door is now open.
  • Inside the bakeshop: the steward.
  • Anouk Castillo comes back into view, to the south.
  • Clara Murphy comes back into view, to the south.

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
Looking back on the day: Nothing happened all day.
You wake up. You slept badly.

> time
Day 2 of spring, year 1, 1:06 (night).

> wait until morning

You wait.
Word spreads along the street like a chill: Arjun Walsh has been found in the street at the far end of Willowbank Street, lying still.
Word goes round: Arjun Walsh's funeral is to be at the graveyard the day after tomorrow, at ten in the morning.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street. Rain, light and patient. Umbrellas come out along Willowbank Street one by one, as if someone gave a signal. The window boxes are green again, all at once.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • In the bakeshop doorway: the cook and the steward.

> look
You are on the street.
Rain, light and patient. Umbrellas come out along Willowbank Street one by one, as if someone gave a signal. The window boxes are green again, all at once. You're hungry.
  • Inside the bakeshop: the bakeshop phone and the prep bench.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: the open painted door.
  • In the laying coop: a nugget egg, two wing eggs, a hamburger egg, a meatball egg, a steak egg, a meatloaf egg, a turkey leg egg, and three roast turkey eggs.
  • To the south: the open painted food stand, the open laying coop, and the street phone.
  • To the west: the dry mint planter.
  • In the bakeshop doorway: the cook and the steward.
  • In the painted food stand: the pear.
  • To the southwest: the closed Murphy door.
  • Familiar faces: the clerk, the guest, the cook, and the steward.

2 .            ?  ? ?
. .            #  ? .
y @            /1 * T
. T            #  ? .
+ c*           ?  ? ?
? ***********c ?  ? ?
? .            ?  ? ?
? .            ?  ? ?
? .            ?  ? ?
? .            ?  ? ?
Who's who: 1 the cook and the steward · 2 the clerk and the guest, sitting at the table

> go into the police station

You walk toward the police station.
  • Inside the bakeshop: a closed chest.
  • To the southeast: the closed Castillo door.
  • To the southeast: the closed door of the sweet shop.
  • To the southwest: the closed door of the tool share.
  • To the southeast: the closed door of the police station.
  • To the southwest: the closed Walsh door.
  • To the southwest: the closed door of number 7.
  • To the southeast: the closed door of number 8.
You go into the police station.
  • To the east: a shelf.
  • Beside you: a station phone and Ivan Walsh.
  • Ivan Walsh looks tired, and keeps busy.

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
  12. Tell them about…
Enter a number, or type cancel or another command to move on.

> 1

You say, “I heard about Arjun. I'm sorry.” Ivan Walsh replies, “I'm keeping busy. It helps.”
  1. How are you holding up?
  2. I won't keep you. Take care.
  3. Is there anything I can help you with?

> cancel
Cancelled.

> wait until evening

You wait.
You stop waiting. Ingrid Castillo passes close by.

> wait until evening

You wait.
You stop waiting. You hear Ingrid Castillo tell Ivan Walsh, “I'm so sorry about Arjun.” Ivan Walsh answers, “There's a lot to see to. But it's kind of you.”

> wait until evening

You wait.
Ingrid Castillo goes out of sight.
It is evening now.

> story
The day so far: Word came that Arjun Walsh had died. I told Ivan Walsh I was sorry for his loss. Nothing happened all morning at the police station. I heard Ingrid Castillo offer sympathy. Nothing happened all afternoon at the police station.

> quit
```
