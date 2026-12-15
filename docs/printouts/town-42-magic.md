# Seed 42, Moonwell Row: the hedge magic mod alone

**Written after playing — summary and spoilers, not game output.**

Seed 42 with the hedge magic mod, a pack of words and lists with no rules of its own. It keeps the base town's shape: ten people, the same homes, the same past and the same jobs. But the people have the mod's names, the street is Moonwell Row, the bookshop is a charm shop and the police station is a warden's lodge. Julia Achterberg, the constable, is Malik Rahman, the warden; Lina Rossi is Rowan Popescu, Luis Moreau is Anwen Popescu and Caspian Osei, the greengrocer, is Yuki Thistlewood; Kenji Moreau keeps his name. The clerk's keepsake is a silver locket rather than the base game's pocket mirror, so where the base game looks in the mirror the player examines the locket.

It was played again at the old-save clean-up (11 December 2026), at version 269, with the same commands as [the base game alone](town-42-base-game.md), names changed. The town does the same things, told in the pack's folksy voice: the porter's “Fair to middling, and glad of it.” for “Doing all right, thank you.”, and Rowan Popescu pats the player's arm: “Bless you, no.” Kenji Moreau practises his forms in the morning, as in the base game. **Nobody dies. This quiet day is told after Twelfth Night (the base game's, after As You Like It: which play fits a quiet day is seeded).**

This is one of [the printouts of mods stacking](README.md). **Recorded again on 12 December 2026** from the same commands, after hobby trips and days off came in. Luis Moreau has the day off and spends longer at the bakery. Also, during the wait until late evening, two townsfolk come into view to the south to practise yo-yo and dancing, and go again.

**Recorded again on 13 December 2026** from the same commands, after the terminal tidy-ups ([terminal plan](../plans/terminal.md), steps 3 and 4): `actions` now groups what can be done, with things that take the same commands on one line, and in a conversation the choices that follow a reply come straight under it, without the question and how-to lines, which show once on entering a conversation and again on `?`.

**Recorded again on 13 December 2026** from the same script. The Going list now includes the sports field.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: memories that don't fit on the talk menu now come at its end, under “Tell them about…”, or on their own when there's only one.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-magic.txt](scripts/town-42-magic.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod hedge-magic -seed 42 < docs/printouts/scripts/town-42-magic.txt
```

```
A look at your town (seed 42)
  Present day, with a little folk magic. A village where a brew for a cough is as ordinary as bread.
  A village of 10 people on Moonwell Row, with the bakery, a charm shop, a greengrocer's and a warden's lodge.
  Moonwell Row began as a moonlit market for herbs, and the herb sellers never quite left.
  The bakery has stood here for seventy years; the charm shop opened twenty-four years ago, the greengrocer's twelve and the warden's lodge twenty-one.
  Kenji Moreau: walking out with Malik Rahman, a man, lives at 5 Moonwell Row.
  Anwen Popescu: lives at 2 Moonwell Row.
  Malik Rahman: the warden at the warden's lodge, walking out with Kenji Moreau, a man, lives at 8 Moonwell Row.
  You are Leopold Ashgrove, a drifter. You are a trans man.
  You've lived here a while, and know most faces. You find yourself thinking how good it would be to have this street's trust.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
The pavements of Moonwell Row are still wet, and hold the sky in long grey strips.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed door of the greengrocer's.
  • To the east: a closed painted door.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: an open painted food basket, an open laying coop, the porter, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food basket: a carrot.
  • Familiar faces: the clerk, the guest, and the porter.

. .             # ? ?
y @             + ? ?
. T             # ? ?
1 2             ? ? ?
+ c*            ? ? ?
? ************c ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table · 2 the porter
Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> what can I do here?
Available actions
  Going: go north, go south, go west, go home, go into the bakery, go into the greengrocer's, go to the field
  People
    walk to, examine: the clerk, the guest, the porter
  Things
    examine, open, knock on: the painted door
    walk to, examine: the hamburger egg, the meatball egg, the ham egg, the lamb chop egg, the painted food basket, the laying coop, the door of the greengrocer's, the carrot
    examine, water: the mint planter
    examine: the street phone
  Your time: practise painting, practise music, wait, rest, listen, search, look for bugs
  Other: call the warden's lodge
Type actions all for every command in full, or open a group: actions going, actions people, actions things, actions your time, actions other.

> walk to the porter

You reach the porter. The porter looks up and sees it's you. The pavements of Moonwell Row are still wet, and hold the sky in long grey strips. The painted door is now open.
  • Inside the bakery: a closed cupboard.
  • Beside you: the porter.
  • You notice Yuki Thistlewood to the south, a familiar face (the greengrocer at the greengrocer's).

> hi porter

You say, “Hi.” The porter replies, “Well met again!”

> what's up, porter?

You ask, “What's up?” The porter replies, “Not a whisper, I'm afraid.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. The porter replies, “Bless you, no. Not today.”
  1. How are you holding up?
  2. Have you had a chance to talk with anyone lately?
  3. Could I lend a hand with the work?

> 1

You ask how she's holding up. The porter nods. “Fair to middling, and glad of it.”
  1. Have you had a chance to talk with anyone lately?
  2. What have you heard from other people?
  3. Could I lend a hand with the work?

> go into the bakery

You walk toward the bakery. The porter goes back to work.
  • Inside the bakery: a bakery phone and a prep bench.
  • Beside you: the baker.
You reach the bakery doorway.
You enter the bakery.

> look
You are in the bakery.
  • To the east: the bakery phone.
  • To the west: the open painted door.
  • Outside on the street: the dry mint planter, the baker, and the porter.
  • To the north: the closed cupboard.
  • Beside you: the prep bench.
  • Familiar faces: the baker and the porter.

. ? # C  .
y 1 / @* T
. ? # .  .
? ? ? .  .
? ? ? #  #
? ? ? ?  ?
? ? ? ?  ?
? ? ? ?  ?
? ? ? ?  ?
? ? ? ?  ?
? ? ? ?  ?
Who's who: 1 the baker and the porter

> what can I do here?
Available actions
  Going: go north, go east, go south, go west, go home, go out to the street, go to the field
  People
    walk to, examine: the baker, the porter
  Things
    examine: the bakery phone, the prep bench
    examine, close, knock on: the painted door
    walk to, examine: the mint planter
    examine, open, hide behind: the cupboard
  Your time: practise painting, practise music, wait, rest, listen, search, knead the dough
  Other: call the warden's lodge
Type actions all for every command in full, or open a group: actions going, actions people, actions things, actions your time, actions other.

> open the cupboard

You open the cupboard. Inside lie a recipe book, a sack of flour, and a spatula.

> go out to the street

You head outside. You reach the bakery doorway.
  • Outside on the street: the clerk (at the table) and the guest (at the table).

> water the mint planter

You water the mint planter using its spout.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> tasks
Nobody has asked you for anything.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.
  • To the southeast: the closed Popescu door at number 2.

> talk to the table
What do you say?
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?
  5. Draw in the guest: “Have you had a chance to talk with anyone lately?”
  6. Draw in the guest: “What have you seen around here?”
  7. Draw in the guest: “What have you heard from other people?”
  8. Draw in the guest: “What sounds have you heard lately?”
Enter a number, or type cancel or another command to move on.

> 2

You ask the table, “What have you seen around here?” The clerk replies, “I heard the baker check in on the porter. She said she was having a hard time.”

> hi clerk

You say, “Hi.” The clerk grins. “Well, look who it is! Good to see you again.”

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. So you heard the baker check in on the porter?
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 4

You ask if there's anything you can help with. The clerk replies, “If you could bring me a mint sprig, I'd give you my old silver locket. I hardly use it.”
  1. How are you holding up?
  2. So you heard the baker check in on the porter?
  3. I checked in on the porter. She said she felt fine.

> hi guest

You say, “Hi.” The guest beams. “Well met again!”

> talk to the guest
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” The guest doesn't answer straight away.
  1. Is there anything I can help you with?
  2. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  3. I checked in on the porter. She said she felt fine.

> 1

You ask if there's anything you can help with. The guest replies, “Bless you, no. Not today.”
  1. What have you seen around here?
  2. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  3. I checked in on the porter. She said she felt fine.

> wait until noon

You wait.
You notice Kenji Moreau to the south, a familiar face (walking out with Malik Rahman, a man).
Kenji Moreau moves slowly through a set of practised forms, striking at the air, turning, and striking again.
  • You notice Malik Rahman to the south, a familiar face (the warden at the warden's lodge).
Malik Rahman goes out of sight.
Kenji Moreau goes out of sight.
You notice Rowan Popescu to the south, a familiar face.
You stop waiting. Rowan Popescu passes close by. A bright, rinsed morning. The gutters on Moonwell Row are still running from the night.

> look
You are on the street.
A bright, rinsed morning. The gutters on Moonwell Row are still running from the night.
  • To the west: the clerk (at the table) and the guest (at the table).
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket, the open laying coop, and Rowan Popescu.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the damp mint planter.
  • In the painted food basket: the carrot.
  • To the north: the street phone.
  • To the southeast: the closed Popescu door at number 2.
  • Familiar faces: the clerk, the guest, and Rowan Popescu.

. .             # ? ?
y .             ? ? ?
. T             # ? ?
1 @             # ? ?
+ c*2           + ? ?
? ************c ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table · 2 Rowan Popescu

> hi rowan popescu

You say, “Hi.” Rowan Popescu beams. “Well met again!”

> talk to rowan popescu
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 5

You say, “The clerk told me he heard the baker check in on the porter. She said she was having a hard time.” Rowan Popescu replies, “Hm. These things pass.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. I checked in on the porter. She said she felt fine.

> 2

You ask if there's anything you can help with. Rowan Popescu pats your arm. “Bless you, no. Not today.”
  1. How are you holding up?
  2. What have you seen around here?
  3. I checked in on the porter. She said she felt fine.

> cancel
Cancelled.

> keep waiting

You wait.
Kenji Moreau comes back into view, to the south.
Kenji Moreau goes out of sight.
Rowan Popescu goes out of sight.
Rowan Popescu comes back into view, to the north.
Kenji Moreau comes back into view, to the south.
Kenji Moreau goes out of sight.
Rowan Popescu goes out of sight.
  • To the north: the baker and the porter.
  • The baker is smiling.
You notice Ruth Castillo to the south, a familiar face (the charm-maker at the charm shop).
Ruth Castillo goes out of sight.
It is around noon now. Moonwell Row smells of warm stone and somebody's lunch. The window boxes are green again, all at once.

> walk to the mint planter

You walk toward the mint planter.
  • In the bakery doorway: the baker and the porter.
You reach the mint planter.
  • Beside you: the baker and the porter.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.

> go into the greengrocer's

You walk toward the greengrocer's.
  • To the southwest: the closed door of the charm shop.
  • To the southeast: the closed Thistlewood door.
You go into the greengrocer's.
  • To the east: a shelf.
  • Beside you: Yuki Thistlewood.

> look
You are in the greengrocer's.
  • To the east: the shelf.
  • Beside you: Yuki Thistlewood.
  • Familiar face: Yuki Thistlewood (the greengrocer at the greengrocer's).

? #  # ? ?
# @1 * . #
# .  . . #
? #  # # ?
Who's who: 1 Yuki Thistlewood

> hi yuki thistlewood

You say, “Hi.” Yuki Thistlewood nods. “Hello again.”

> talk to yuki thistlewood
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. The clerk told me he heard the baker check in on the porter. She said she was having a hard time.
  6. I checked in on the porter. She said she felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 5

You say, “The clerk told me he heard the baker check in on the porter. She said she was having a hard time.” Yuki Thistlewood replies, “Hm. These things pass.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. I checked in on the porter. She said she felt fine.

> 2

You ask if there's anything you can help with. Yuki Thistlewood replies, “No, thanks.”
  1. How are you holding up?
  2. What have you seen around here?
  3. I checked in on the porter. She said she felt fine.

> 1

You ask how they're holding up. Yuki Thistlewood replies, “Not so good, to be honest. It's been a hard day.”
  1. What have you seen around here?
  2. Have you had a chance to talk with anyone lately?
  3. What have you heard from other people?

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the northwest: the clerk (at the table), the guest (at the table), and the mint planter with new leaves.
  • To the north: the baker and the porter.

> wait until afternoon

You wait.
You notice Anwen Popescu here, a familiar face.
Anwen Popescu goes out of sight.
It is afternoon now. Cloud as flat and white as a sheet of paper. Everything on Moonwell Row looks drawn in pencil.

> time
Day 1 of spring, year 1, 13:00 (afternoon).

> walk to the mint planter

You walk toward the mint planter.
  • To the north: the baker and the porter.
You reach the mint planter.
  • Inside the bakery: Anwen Popescu.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.

> wait an hour

You wait.
  • Inside the bakery: the baker and the porter.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.
  • In the bakery doorway: Anwen Popescu.

> what can I do here?
Available actions
  Going: go north, go east, go south, go west, enter the bakery, go home, go into the bakery, go into the greengrocer's, go to the field
  People
    walk to, examine: the clerk, the guest, the baker, the porter
    examine, greet, talk to: Anwen Popescu
  Things
    walk to, examine: the bakery phone, the hamburger egg, the meatball egg, the ham egg, the lamb chop egg, the painted food basket, the laying coop, the door of the greengrocer's, the prep bench, the carrot
    examine, knock on: the painted door
    examine, harvest: the mint planter
    examine: the street phone
  Your time: practise painting, practise music, wait, rest, listen, search, look for bugs
  Other: call the warden's lodge
Type actions all for every command in full, or open a group: actions going, actions people, actions things, actions your time, actions other.

> harvest the mint planter

You harvest a mint sprig from the mint planter. The mint planter is now cut back to short stems.
  • Beside you: Anwen Popescu.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.

> give the mint sprig to the clerk

You give the mint sprig to the clerk. The clerk smiles and hands you the silver locket. You carry the silver locket.
  • To the south: Anwen Popescu.

> tasks
Nobody is waiting on you for anything now.
What you've done for people
  Brought the clerk a mint sprig for their silver locket.

> examine the silver locket

You find the silver locket in hand.
  • Anwen Popescu goes out of sight.

> look
You are on the street.
Cloud as flat and white as a sheet of paper. Everything on Moonwell Row looks drawn in pencil.
  • To the west: the clerk (at the table) and the guest (at the table).
  • The clerk is smiling.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket and the open laying coop.
  • You carry the silver locket.
  • To the southwest: the closed door of the greengrocer's.
  • To the northwest: the mint planter with clipped stems.
  • In the painted food basket: the carrot.
  • To the north: the street phone.
  • To the southeast: the closed Popescu door at number 2.
  • Familiar faces: the clerk and the guest.

. .             # ? ?
y .             ? ? ?
. T             # ? ?
1 @             # ? ?
+ c*            + ? ?
? ************c ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
? .             ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw you smile.
  6. I checked in on Yuki Thistlewood. They said they were having a hard time.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
  13. Tell them about…
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” The clerk doesn't answer straight away.
  1. What have you seen around here?
  2. Is there anything I can help you with?
  3. I checked in on Yuki Thistlewood. They said they were having a hard time.

> cancel
Cancelled.

> wait until evening

You wait.
  • To the north: the baker and the porter.
You stop waiting. Yuki Thistlewood passes close by. Afternoon light, gold along the upper windows of Moonwell Row, already gone from the doorways.

> hi yuki thistlewood

You say, “Hi.” Yuki Thistlewood replies, “Hello again.”

> talk to yuki thistlewood
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw the clerk smile.
  6. I checked in on you. You said you were having a hard time.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
  13. Tell them about…
Enter a number, or type cancel or another command to move on.

> 5

You say, “I saw the clerk smile.” Yuki Thistlewood replies, “Thanks for telling me.” You feel a small glow of pleasure. You're in good spirits.
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?

> 2

You ask, “What have you seen around here?” Yuki Thistlewood replies, “Not a whisper, I'm afraid.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Have you had a chance to talk with anyone lately?

> cancel
Cancelled.

> wait until evening

You wait.
Yuki Thistlewood goes out of sight.
You stop waiting. Anwen Popescu passes close by.

> wait until evening

You wait.
Anwen Popescu goes out of sight.
It is evening now. The last of the light catches a weathervane above Moonwell Row and lets it go.
  • Ruth Castillo comes back into view, to the south.

> wait until evening
It is already evening.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: I brought the clerk what he'd asked for.

> wait until late evening

You wait.
  • To the north: the baker and the porter.
Ruth Castillo goes out of sight.
Malik Rahman comes back into view, to the south.
Anwen Popescu comes back into view, to the north.
Malik Rahman goes out of sight.
Anwen Popescu goes out of sight.
Yuki Thistlewood comes back into view, to the south.
  • Kenji Moreau comes back into view, to the south.
You see Yuki Thistlewood practising yo-yo.
You see Kenji Moreau practising dancing.
Kenji Moreau goes out of sight.
Yuki Thistlewood goes out of sight.
It is late evening now. Stars over Moonwell Row, more than you'd think, now the shops are dark. The mint planter is now putting out new leaves.

> time
Day 1 of spring, year 1, 20:00 (late evening).

> go home

You head home.
  • Inside the bakery: the baker (sitting) and the porter (sitting).
You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> look
You are in your living room.
You're in good spirits.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You carry the silver locket.
  • You see the closed wardrobe in your bedroom.

@ . . . C
. . # ? ?
* * # ? ?
C . ? ? ?

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
  • To the southeast: the lamp.
You lie down and go to sleep.
Looking back on the day: I brought the clerk what he'd asked for. The evening passed pleasantly on the street.
You wake up. You slept well.

> time
Day 2 of spring, year 1, 4:08 (night).

> wait until morning

You wait.
Your good spirits settle.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street. Cloud as flat and white as a sheet of paper. Everything on Moonwell Row looks drawn in pencil.
  • To the southwest: the guest (at the table).
  • In the bakery doorway: the baker and the porter.

> look
You are on the street.
Cloud as flat and white as a sheet of paper. Everything on Moonwell Row looks drawn in pencil. You're hungry.
  • Inside the bakery: the bakery phone and the prep bench.
  • To the east: the open painted door.
  • In the laying coop: a hamburger egg, two meatball eggs, five ham eggs, and four lamb chop eggs.
  • To the south: the open painted food basket, the open laying coop, and the street phone.
  • To the southwest: the guest (at the table) and the closed door of the greengrocer's.
  • You carry the silver locket.
  • To the west: the mint planter with new leaves.
  • In the bakery doorway: the baker and the porter.
  • In the painted food basket: the carrot.
  • Familiar faces: the guest, the baker, and the porter.

. .             #  ? .
Y @             /1 * T
. T             #  ? .
2 .             ?  ? ?
+ c*            ?  ? ?
? ************c ?  ? ?
? .             ?  ? ?
? .             ?  ? ?
? .             ?  ? ?
? .             ?  ? ?
? .             ?  ? ?
Who's who: 1 the baker and the porter · 2 the guest, sitting at the table

> wait 90

You wait.
The baker is smiling.
  • To the south: the clerk.
The baker looks preoccupied.
The clerk sits down.
  • To the southwest: the clerk.
  • Beside you: the baker and the porter.

> walk to the clerk

You walk toward the clerk.
  • To the south: Ruth Castillo.
You reach the clerk. The clerk looks up and sees it's you. Ruth Castillo draws closer.

> talk to the table
What do you say?
  1. Have you had a chance to talk with anyone lately?
  2. What have you seen around here?
  3. What have you heard from other people?
  4. What sounds have you heard lately?
  5. Draw in the guest: “Have you had a chance to talk with anyone lately?”
  6. Draw in the guest: “What have you seen around here?”
  7. Draw in the guest: “What have you heard from other people?”
  8. Draw in the guest: “What sounds have you heard lately?”
Enter a number, or type cancel or another command to move on.

> 3

You ask the table, “What have you heard from other people?” The clerk replies, “I haven't heard a firsthand account I can pass on.” Ruth Castillo draws closer.

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I saw you sit down.
  6. I saw you smile.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a pig laying a bacon egg?
  13. Tell them about…
Enter a number, or type cancel or another command to move on.

> 4

You ask if there's anything you can help with. The clerk replies, “Not any more. Thank you again for the mint sprig.” You feel a small glow of pleasure. You're in good spirits.
  1. How are you holding up?
  2. What have you seen around here?
  3. Have you had a chance to talk with anyone lately?

> cancel
Cancelled.

> story
Nothing much has happened today.

> book
The Book of a Life
A neighbour's days in a village of 10 on Moonwell Row, after Twelfth Night.

Chapter 1 — A familiar town

Day 1 of spring, year 1
I brought the clerk what he'd asked for. The evening passed pleasantly on the street. The night passed peacefully at home.
```
