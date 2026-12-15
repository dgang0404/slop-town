# Seed 11, Teacup Lane: an ordinary day

**Written after playing — summary and spoilers, not game output.**

The base game with no mod, on a town that isn't the seed-42 village. The workplace is a confectionery, and the street also has a bookshop, a sweet shop and a police station. Nobody dies and nobody asks for anything. It was played at version 240 to read the everyday wording on its own, replayed at version 244, when eating came in, to eat the apple for breakfast, at version 245, when the laying coop came in, to take a bacon egg for lunch, and at version 253 for the street cast's nights. It was played again at the old-save clean-up (11 December 2026), at version 269: since the police station came, Oluwaseun Chowdhury is its constable and Ama Lindqvist keeps the sweet shop.

The player, Ravi Nakamura, asks the salesperson how they're holding up, takes the apple from the food basket and eats it, walks over to the laying coop and examines it (“two pot pie eggs, a bacon egg, a sausage egg, …, a hen, a pig and a sheep dozing in the straw behind it”) and takes a bacon egg, looks into the confectionery and waters the dry mint planter. At the table they offer the clerk a hand (“Not right now, thanks.”) and ask the guest how they're holding up. The guest doesn't answer straight away. After waiting until noon they crack open the bacon egg for lunch and go into the sweet shop to ask Ama Lindqvist how he's holding up (“Doing all right, thank you. Keeping busy!”), and into the bookshop to ask Aisha Delacroix, “What have you seen around here?” (“Nothing comes to mind.”) and whether it isn't odd, a pig laying a ham egg (“I don't mind a bit. Saves on the cooking.”). From the bookshop's door the mint planter is out of sight on the longer street, so they walk back past the table to it, find it damp, and wait out the afternoon. While they wait until evening they see the guest dancing. By evening the planter is putting out new leaves. They go home late in the evening, sleep and wake in the small hours. Out on the street at six past four, the table is empty: the clerk and the guest, like the chef and the salesperson, have flats on the street and are home in bed. The player goes back to bed, wakes at a quarter past twelve, hungry, and finds the clerk and the guest back at the table.

Reading this day turned up three fixes:
- **Version 238:** a long wait or walk no longer repeats, on its next step, a line it has just told. Before, the workers pottering in the doorway were placed “To the south” twice in a row, and Aisha Delacroix “drew closer” twice.
- **Version 239:** the chef and the salesperson overheard the player ask the guest “How are you holding up?” and each said “Two trays.” to the player. That is the shift's answer to a coworker's check-in. The words were printed nowhere and stopped the noon wait after one minute with a bare “You stop waiting.”, so the shops were still shut when the player tried them. Now only a coworker's check-in gets that answer.
- **Version 240:** typing “walk to the mint planter” with the planter out of view says “You can't see that from here.” instead of “You can't reach that target.”

Still open, noted for the owner in the [depth plan](../plans/depth.md) and taken up in the [food and sleep plan](../plans/food-and-sleep.md):
- The day's talk isn't a moment of the story, so the book tells a sociable day as quiet stretches: “Nothing happened all morning on the street.”, on a morning of eating, two talks and the coop.

**Recorded again on 13 December 2026** from the same commands, after reading and study: Aisha Delacroix is reading in the bookshop when the player goes in.

**Recorded again on 13 December 2026** from the same commands, after the terminal tidy-ups ([terminal plan](../plans/terminal.md), steps 3 and 4): `actions` now groups what can be done, with things that take the same commands on one line, and in a conversation the choices that follow a reply come straight under it, without the question and how-to lines, which show once on entering a conversation and again on `?`.

**Recorded again on 13 December 2026** from the same commands, after long lists fold ([terminal plan](../plans/terminal.md)): the seven kinds of egg in the laying coop are one entry, “the eggs in the laying coop…”, which `actions eggs` opens. The rest of the day is unchanged.

**Recorded again on 13 December 2026** from the same script. The Going list now includes the sports field.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026** from the same commands, after shops were added ([money](../plans/money.md), step 2): an open shop's wares are on its counter, counted ("three bags of apples"), and `look` there says what's for sale and the prices. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Recorded again on 14 December 2026: memories that don't fit on the talk menu now come at its end, under “Tell them about…”, or on their own when there's only one.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy and in the tidy layout. The player's commands are in [scripts/town-11-ordinary-day.txt](scripts/town-11-ordinary-day.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -seed 11 < docs/printouts/scripts/town-11-ordinary-day.txt
```
```
A look at your town (seed 11)
  The nineteen-twenties. A village of gas lamps and new wireless sets, where everyone knows the baker's hours.
  A village of 7 people on Teacup Lane, with the confectionery, a bookshop, a sweet shop and a police station.
  Teacup Lane runs down to the quay, and every door smells a little of salt and tar.
  The confectionery has stood here for seventy-five years; the bookshop opened twenty-nine years ago, the sweet shop two and the police station seventeen.
  Aisha Delacroix: the bookseller at the bookshop, lives at 2 Teacup Lane.
  Oluwaseun Chowdhury: the police constable at the police station, lives at 4 Teacup Lane.
  Ama Lindqvist: the confectioner at the sweet shop, lives at 1 Teacup Lane.
  You are Ravi Nakamura, a traveler. You are a trans man.
  You've lived here a while, and know most faces. You find yourself thinking how good it would be to have this street's trust.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
The pavements of Teacup Lane are still wet, and hold the sky in long grey strips.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed wooden door.
  • In the laying coop: two pot pie eggs, a bacon egg, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, and a lamb stew egg.
  • To the south: an open wooden food basket, an open laying coop, the salesperson, and a street phone.
  • To the west: a dry mint planter.
  • In the wooden food basket: an apple.
  • To the southwest: the closed Lindqvist door.
  • Familiar faces: the clerk, the guest, and the salesperson.

2 .          ? ? ?
. .          # ? ?
y @          + ? ?
. 1T         # ? ?
+ .          ? ? ?
? c*         ? ? ?
? *********c ? ? ?
? .          ? ? ?
? .          ? ? ?
Who's who: 1 the salesperson · 2 the clerk and the guest, sitting at the table
Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> what can I do here?
Available actions
  Going: go north, go south, go west, go home, go into the confectionery, go to the field
  People
    walk to, examine: the clerk, the guest
    examine, greet, talk to, give my number to: the salesperson
  Things
    examine, open, knock on: the wooden door
    walk to, examine: the wooden food basket, the laying coop, the apple, the Lindqvist door
    examine, water: the mint planter
    examine: the street phone
    the eggs in the laying coop…
  Your time: practise yo-yo, practise painting, wait, rest, listen, search, look for bugs
  Other: ask the salesperson for their number, call the police station
Type actions all for every command in full, or open a group: actions going, actions people, actions things, actions your time, actions other, actions eggs.

> hi salesperson

You say, “Hi.” The salesperson replies, “Good to see you again.” The pavements of Teacup Lane are still wet, and hold the sky in long grey strips.

> talk to the salesperson
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. Where can I write to you?
  12. Could I lend a hand with the work?
  13. Isn't it odd, a pig laying a ham egg?
Enter a number, or type cancel or another command to move on.

> 2

You ask how they're holding up. The salesperson nods. “Doing all right, thank you.”
  1. I won't keep you. Take care.
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?

> cancel
Cancelled.

> walk to the food basket

You walk toward the wooden food basket. The salesperson goes back to work. The wooden door is now open.
  • Inside the confectionery: a closed chest.
  • To the north: the chef and the salesperson.
  • To the southeast: the closed Delacroix door.
You reach the wooden food basket.
  • To the southwest: the closed door of the police station.
  • To the southeast: the closed Chowdhury door.

> take the apple

You take the apple.

> eat the apple

You eat the apple.

> walk to the laying coop

You reach the laying coop.
  • To the southeast: the closed door of the bookshop.
  • To the southwest: the closed door of the sweet shop.

> examine the laying coop

You find the laying coop open with two pot pie eggs, a bacon egg, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs and a lamb stew egg inside, a hen, a pig and a sheep dozing in the straw behind it.

> take the bacon egg

You take the bacon egg.

> go into the confectionery

You walk toward the confectionery.
You reach the confectionery doorway.
You enter the confectionery.

> look
You are in the confectionery.
  • To the east: the confectionery phone.
  • To the west: the open wooden door.
  • You carry the bacon egg.
  • Outside on the street: the dry mint planter, the chef, and the salesperson.
  • To the north: the closed chest.
  • Beside you: the prep bench.
  • Familiar faces: the chef and the salesperson.

? ? ? .  .
. ? # C  .
y 1 / @* T
. ? # .  .
? ? ? #  #
? ? ? ?  ?
? ? ? ?  ?
? ? ? ?  ?
? ? ? ?  ?
Who's who: 1 the chef and the salesperson

> go out to the street

You head outside. You reach the confectionery doorway.
  • Outside on the street: the clerk (at the table) and the guest (at the table).

> water the mint planter

You water the mint planter using its spout.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.

> hi clerk

You say, “Hi.” The clerk nods. “Good to see you again.”

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. Isn't it odd, a pig laying a ham egg?
  13. To be plain with you, I checked in on the salesperson. They said they felt fine.
Enter a number, or type cancel or another command to move on.

> 6

You ask if there's anything you can help with. The clerk smiles. “Not right now, thanks.”
  1. How are you holding up?
  2. I won't keep you. Take care.
  3. What's been on your mind lately?

> cancel
Cancelled.

> tasks
Nobody has asked you for anything.

> hi guest

You say, “Hi.” The guest replies, “Good to see you again.”

> talk to the guest
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. Isn't it odd, a pig laying a ham egg?
  13. To be plain with you, I checked in on the salesperson. They said they felt fine.
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” The guest doesn't answer straight away.
  1. I won't keep you. Take care.
  2. Is there anything I can help you with?
  3. What's been on your mind lately?

> cancel
Cancelled.

> places
Places you've been
  the confectionery
Type travel to NAME to fast travel to a place's entrance from anywhere.

> wait until noon

You wait.
You notice Oluwaseun Chowdhury to the south, a familiar face (the police constable at the police station).
Oluwaseun Chowdhury goes out of sight.
You notice Ama Lindqvist to the south, a familiar face (the confectioner at the sweet shop).
Ama Lindqvist moves slowly through a set of practised forms, striking at the air, turning, and striking again.
Ama Lindqvist goes out of sight.
You notice Aisha Delacroix to the south, a familiar face (the bookseller at the bookshop).
Aisha Delacroix goes out of sight.
  • To the south: the chef and the salesperson.
  • The chef's eyes have brightened.
It is around noon now. Rain, light and patient. Umbrellas come out along Teacup Lane one by one, as if someone gave a signal. Someone's blossom has come down like confetti after a wedding nobody saw.

> eat the bacon egg

You crack open the bacon egg and eat the rashers of bacon inside.

> look
You are on the street.
Rain, light and patient. Umbrellas come out along Teacup Lane one by one, as if someone gave a signal. Someone's blossom has come down like confetti after a wedding nobody saw.
  • To the west: the clerk (at the table) and the guest (at the table).
  • In the laying coop: two pot pie eggs, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, and a lamb stew egg.
  • To the south: the open wooden food basket, the open laying coop, and the street phone.
  • To the southwest: the damp mint planter and the closed Lindqvist door.
  • Familiar faces: the clerk and the guest.

1 @         # ? ?
. .         # ? ?
y .         ? ? ?
. T         # ? ?
+ .         ? ? ?
? c         ? ? ?
? ********c ? ? ?
? .         ? ? ?
? .         ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table

> go into the sweet shop

You walk toward the sweet shop.
  • To the south: the chef and the salesperson.
  • To the southeast: the closed door of number 8.
  • To the southwest: the closed door of number 7.
You go into the sweet shop.
  • To the east: a table, four bags of sweets, two bars of toffee, and four sticks of rock.
  • Beside you: Ama Lindqvist.

> look
You are in the sweet shop.
For sale here: a bag of sweets, 1 bobbin; a bar of toffee, 2 bobbins; a stick of rock, 3 bobbins.
  • To the east: a table, four bags of sweets, two bars of toffee, and four sticks of rock.
  • Beside you: Ama Lindqvist.
  • Familiar face: Ama Lindqvist (the confectioner at the sweet shop).

? #  #   ? ?
# @1 *** . #
# .  .   . #
? #  #   # ?
Who's who: 1 Ama Lindqvist

> hi ama lindqvist

You say, “Hi.” Ama Lindqvist replies, “Well, look who it is! Good to see you again.”

> talk to ama lindqvist
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. Isn't it odd, a pig laying a ham egg?
  13. To be plain with you, I checked in on the salesperson. They said they felt fine.
Enter a number, or type cancel or another command to move on.

> 2

You ask how he's holding up. Ama Lindqvist nods. “Doing all right, thank you. Keeping busy!”
  1. I won't keep you. Take care.
  2. Is there anything I can help you with?
  3. What's been on your mind lately?

> 1

You say, “I won't keep you. Take care.” Ama Lindqvist replies, “You too.”
  1. What have you seen around here?
  2. Is there anything I can help you with?
  3. What's been on your mind lately?

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the north: the chef and the salesperson.

> go into the bookshop

You go into the bookshop. You see Aisha Delacroix reading.
  • To the east: a table, four novels, two books of poems, and two guidebooks.
  • Beside you: Aisha Delacroix.

> look
You are in the bookshop.
For sale here: a novel, 16 bobbins; a book of poems, 6 bobbins; a guidebook, 7 bobbins.
  • To the east: a table, four novels, two books of poems, and two guidebooks.
  • Beside you: Aisha Delacroix.
  • Familiar face: Aisha Delacroix (the bookseller at the bookshop).

? #  #   ? ?
# @1 *** . #
# .  .   . #
? #  #   # ?
Who's who: 1 Aisha Delacroix

> hi aisha delacroix

You say, “Hi.” Aisha Delacroix grins. “Well, look who it is! Good to see you again.”

> talk to aisha delacroix
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. Isn't it odd, a pig laying a ham egg?
  13. Tell them about…
Enter a number, or type cancel or another command to move on.

> 3

You ask, “What have you seen around here?” Aisha Delacroix shrugs. “Nothing comes to mind.”
  1. How are you holding up?
  2. I won't keep you. Take care.
  3. Is there anything I can help you with?

> talk to aisha delacroix
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What else have you noticed?
  5. I won't keep you. Take care.
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. Isn't it odd, a pig laying a ham egg?
  13. Tell them about…
Enter a number, or type cancel or another command to move on.

> 12

You ask, “Isn't it odd, a pig laying a ham egg?” Aisha Delacroix replies, “I don't mind a bit. Saves on the cooking.”
  1. How are you holding up?
  2. I won't keep you. Take care.
  3. Is there anything I can help you with?

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the north: the chef and the salesperson.

> wait until afternoon

You wait.
It is afternoon now. Thin sun between the chimneys, and long blue shadows across Teacup Lane.

> places
Places you've been
  the bookshop
  the sweet shop
  the confectionery
Type travel to NAME to fast travel to a place's entrance from anywhere.

> look
You are on the street.
Thin sun between the chimneys, and long blue shadows across Teacup Lane.
  • To the northwest: the clerk (at the table), the guest (at the table), and the closed door of the police station.
  • To the southeast: the closed door of number 8.
  • In the laying coop: two pot pie eggs, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, and a lamb stew egg.
  • To the north: the open wooden food basket and the street phone.
  • To the southwest: the closed door of number 7.
  • Beside you: the open laying coop.
  • To the east: the closed door of the bookshop.
  • To the west: the closed door of the sweet shop.
  • To the northeast: the closed Chowdhury door.
  • Familiar faces: the clerk and the guest.

1 .          ? ? ?
. .          ? ? ?
? .          ? ? ?
? T          ? ? ?
? .          ? ? ?
+ c          + ? ?
+ @********c + ? ?
+ .          + ? ?
? .          ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table

> walk to the clerk

You walk toward the clerk.
  • To the north: the chef and the salesperson.
You reach the clerk. The clerk looks up and sees it's you.

> walk to the mint planter

You walk toward the mint planter.
You reach the mint planter.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> story
The day so far: Nothing happened all morning on the street.

> wait until evening

You wait.
You see the guest dancing.
It is evening now. The last of the light catches a weathervane above Teacup Lane and lets it go. The mint planter is now putting out new leaves.
  • Inside the confectionery: the chef and the salesperson.
  • Aisha Delacroix comes back into view, to the south.

> look
You are on the street.
The last of the light catches a weathervane above Teacup Lane and lets it go. You'd like some time to yourself.
  • Inside the confectionery: the confectionery phone, the chef, the salesperson, and the prep bench.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: the open wooden door.
  • In the laying coop: two pot pie eggs, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, and a lamb stew egg.
  • To the south: the open wooden food basket, the open laying coop, the street phone, and Aisha Delacroix.
  • To the west: the mint planter with new leaves.
  • To the southwest: the closed Lindqvist door.
  • Familiar faces: the clerk, the guest, the chef, the salesperson, and Aisha Delacroix (the bookseller at the bookshop).

1 .          ? ?  ?
. .          # ?  .
Y @          / 2* T
. T          # ?  .
+ .          ? ?  ?
? c          ? ?  ?
? ********c3 ? ?  ?
? .          ? ?  ?
? .          ? ?  ?
Who's who: 1 the clerk and the guest, sitting at the table · 2 the chef and the salesperson · 3 Aisha Delacroix

> wait until late evening

You wait.
Aisha Delacroix goes out of sight.
Ama Lindqvist comes back into view, to the south.
  • Oluwaseun Chowdhury comes back into view, to the south.
Oluwaseun Chowdhury goes out of sight.
The chef sits down. The salesperson sits down. The chef moves farther away. The salesperson moves farther away.
  • Ama Lindqvist goes out of sight.
It is late evening now. Fog has come in and taken the end of Teacup Lane away. Your footsteps sound close.

> go home

You head home to your house. You are in your living room.
  • To the south: the photograph and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
  • To the southeast: the lamp.
You lie down and go to sleep.
Looking back on the day: Nothing happened all morning on the street. Nothing happened all afternoon on the street.
You wake up rested.

> time
Day 2 of spring, year 1, 4:06 (night).

> go out

You go out onto the street. Stars over Teacup Lane, more than you'd think, now the shops are dark.

> look
You are on the street.
Stars over Teacup Lane, more than you'd think, now the shops are dark. You'd like some company.
  • Inside the confectionery: the confectionery phone and the prep bench.
  • To the east: the open wooden door.
  • In the laying coop: two pot pie eggs, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, and a lamb stew egg.
  • To the south: the open wooden food basket, the open laying coop, and the street phone.
  • To the west: the mint planter with new leaves.
  • To the southwest: the closed Lindqvist door.

. .         ? ? ?
. .         # ? .
Y @         / * T
. T         # ? .
+ .         ? ? ?
? c         ? ? ?
? ********c ? ? ?
? .         ? ? ?
? .         ? ? ?

> go home

You head home to your house. You are in your living room.

> sleep

You head to bed.
You are in your bedroom.
You lie down and go to sleep.
You wake up, having barely slept.

> time
Day 2 of spring, year 1, 12:13 (around noon).

> go out

You go out onto the street. The wind has the washing out straight on every line behind Teacup Lane, and a hat in the road.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • In the laying coop: a drumstick egg.
  • Inside the confectionery: the chef and the salesperson.

> wait until noon
It is already around noon.

> look
You are on the street.
The wind has the washing out straight on every line behind Teacup Lane, and a hat in the road. You're hungry. You're irritable.
  • Inside the confectionery: the confectionery phone, the chef, the salesperson, and the prep bench.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: the open wooden door.
  • In the laying coop: two pot pie eggs, a sausage egg, a ham egg, a pork chop egg, two lamb chop eggs, a lamb stew egg, and a drumstick egg.
  • To the south: the open wooden food basket, the open laying coop, and the street phone.
  • To the west: the mint planter with new leaves.
  • To the southwest: the closed Lindqvist door.
  • Familiar faces: the clerk, the guest, the chef, and the salesperson.

1 .          ? ?  ?
. .          # ?  .
Y @          / 2* T
. T          # ?  .
+ .          ? ?  ?
? c          ? ?  ?
? *********c ? ?  ?
? .          ? ?  ?
? .          ? ?  ?
Who's who: 1 the clerk and the guest, sitting at the table · 2 the chef and the salesperson

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.

> talk to the table
What do you say?
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?
Enter a number, or type cancel or another command to move on.

> 1

You ask the table, “Have you had a chance to talk with anyone lately?” The clerk replies, “The guest asked me whether we should come back after closing.”

> story
The day so far: Nothing happened all morning at home.

> book
The Book of a Life
A neighbour's days in a village of 7 on Teacup Lane, after Twelfth Night.

Chapter 1 — A familiar town

Day 1 of spring, year 1
Nothing happened all morning on the street. Nothing happened all afternoon on the street. Nothing happened all night at home.

Day 2 of spring, year 1, so far
Nothing happened all morning at home.

> quit
```
