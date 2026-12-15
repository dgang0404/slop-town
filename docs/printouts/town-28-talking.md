# Seed 28, Marmalade Row: talking after a death

**Written after playing — summary and spoilers, not game output.**

Talking differs by who you talk to. The same town as [the overhearing way](town-28-overhearing.md). It was played again at the old-save clean-up (11 December 2026), at version 269. Since the street gained its police station, Pablo's widow Ana Kim is its constable, and she's at work the morning after.

The player sleeps the first day away, and in the morning word comes that Pablo Kim, the florist, has been found at the far end of the street. On the longer street the Kim door is out of sight from the body, so the player walks up to the street phone, knocks there, and Noah, one of Pablo's children, lets them in. Inside are Pablo's other children, Maya and Samuel.

To each of the family the menu offers first a word of sympathy, “Hard news about Pablo.”, and it's gone once said. Each grieves in their own way, drawn from their nature and the seed, and it shows differently: Noah's lips are pressed thin and Samuel has a far-off look, while Maya's grief doesn't show on the face. Noah: “Sorry doesn't bring them back.”, then a curt “Mm. Hello.” and, offered help, “No. I've got it.” Maya: “It means a lot. I keep setting a place for them.”, and asked how they're holding up, “Not so good, to be honest. It's been a hard day.” Samuel: “I know. I can't say much yet.”

The confectionery's chef offers news of a knock (the player's own, at the Kims' door), and the salesperson just says hello. Then the player goes into the police station, where Ana is at the desk. She answers the sympathy as Noah did, “Sorry doesn't bring them back.” She's outgoing, so a hello brings her news unasked: “Hello. I keep thinking about last night. At 19:19, I saw Pablo go out.” Close family are told of by first name. That's the last time the family saw Pablo.

The day's story keeps only the first of the four words of sympathy: “Word came that Pablo Kim had died. Noah Kim let me into their home. I told Noah Kim I was sorry for their loss.”

**Recorded again on 12 December 2026** from the same commands, after families began to chat at home: only the people on the last map have moved.

**Recorded again on 13 December 2026** from the same commands, after shared events and “Did you see that?” ([narration plan](../plans/narration-engine.md)): one of the family chats again sooner at home, so Noah Kim is already beside the player when the script asks to talk to him, and the script's “walk to Noah Kim” finds the player already there.

**Recorded again on 13 December 2026** from the same commands, after the terminal tidy-ups ([terminal plan](../plans/terminal.md), steps 3 and 4): `actions` now groups what can be done, with things that take the same commands on one line, and in a conversation the choices that follow a reply come straight under it, without the question and how-to lines, which show once on entering a conversation and again on `?`.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Recorded again on 14 December 2026: memories that don't fit on the talk menu now come at its end, under “Tell them about…”, or on their own when there's only one.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, in the tidy layout. The player's commands are in [scripts/town-28-talking.txt](scripts/town-28-talking.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -mod murder-mystery -seed 28 < docs/printouts/scripts/town-28-talking.txt
```

```
A look at your town (seed 28)
  The nineteen-twenties. A village where the hemlines are rising and the old folk are tutting about it.
  A village of 12 people on Marmalade Row, with the confectionery, a bookshop, a library, a police station and a graveyard.
  Marmalade Row runs past the college gates, and in term time the pavements are thick with gowns and bicycles.
  The confectionery has stood here for eighty-four years; the bookshop opened eleven years ago, the library forty-seven, the police station thirty-nine and the graveyard twenty-six.
  Oskar Dubois: lives at 6 Marmalade Row.
  Leila Kowalski: the librarian at the library, walking out with Leopold Fischer, a man, lives at 5 Marmalade Row.
  Ana Kim: the police constable at the police station, married to Pablo Kim, a nonbinary person, lives at 2 Marmalade Row.
  You are Caspian Wong, a visitor. You are a trans man.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
The street lamps on Marmalade Row are still on, though the sky behind the roofs has gone the colour of weak tea.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the south: an open wooden food stand, an open laying coop, the salesperson, and a street phone.
  • To the west: a dry mint planter.
  • In the wooden food stand: a carrot.
  • To the southwest: the closed Fischer door.
  • Familiar faces: the clerk, the guest, and the salesperson.

2 .               ? ? ?
. .               # ? ?
y @               + ? ?
. 1T              # ? ?
+ .               ? ? ?
? .               ? ? ?
? c*              ? ? ?
? **************c ? ? ?
? .               ? ? ?
? .               ? ? ?
? .               ? ? ?
Who's who: 1 the salesperson · 2 the clerk and the guest, sitting at the table
Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> look
You are on the street.
The street lamps on Marmalade Row are still on, though the sky behind the roofs has gone the colour of weak tea.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the east: a closed painted door.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the south: an open wooden food stand, an open laying coop, the salesperson, and a street phone.
  • To the west: a dry mint planter.
  • In the wooden food stand: a carrot.
  • To the southwest: the closed Fischer door.
  • Familiar faces: the clerk, the guest, and the salesperson.

2 .               ? ? ?
. .               # ? ?
y @               + ? ?
. 1T              # ? ?
+ .               ? ? ?
? .               ? ? ?
? c*              ? ? ?
? **************c ? ? ?
? .               ? ? ?
? .               ? ? ?
? .               ? ? ?
Who's who: 1 the salesperson · 2 the clerk and the guest, sitting at the table

> wait until evening

You wait.
  • Inside the confectionery: a confectionery phone and a prep bench.
While you wait, you notice 9 people.
  • the chef inside the confectionery, a familiar face.
  • Leila Kowalski to the south, a familiar face (the bookseller at the bookshop).
  • Ana Kim to the south, a familiar face (the police constable at the police station).
  • Leopold Fischer to the south, a familiar face (the sexton at the graveyard).
  • Noah Kim to the south, a familiar face (Pablo Kim's child). Noah Kim's eyes have brightened.
  • Pablo Kim to the south, a familiar face (the florist at the florist's).
  • Oskar Dubois to the south, a familiar face.
  • Maya Kim to the south, a familiar face (Pablo Kim's child).
  • Samuel Kim to the south, a familiar face (Pablo Kim's child).
Leila Kowalski moves slowly through a set of practised forms, striking at the air, turning, and striking again.
Ana Kim goes out of sight.
Leopold Fischer goes out of sight.
The chef has a small smile at the corners of their mouth.
Leila Kowalski goes out of sight.
Noah Kim goes out of sight.
Pablo Kim goes out of sight.
Oskar Dubois goes out of sight.
Samuel Kim goes out of sight.
Maya Kim goes out of sight.
Oskar Dubois goes out of sight.
Pablo Kim goes out of sight.
It is evening now. Fog has come in and taken the end of Marmalade Row away. Your footsteps sound close. The painted door is now open.
  • Inside the confectionery: the salesperson and Maya Kim.

> go home

You head home to your house. You are in your living room.
  • To the south: the photograph and the closed pantry.
  • To the southeast: the settee.
  • You see the closed wardrobe in your bedroom.

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
  • To the southeast: the dresser.
You lie down and go to sleep.
Looking back on the day: Nothing happened all day.
You wake up. You slept badly.

> time
Day 2 of spring, year 1, 1:06 (night).

> wait until morning

You wait.
Word spreads along the street like a chill: Pablo Kim has been found in the street at the far end of Marmalade Row, lying still.
It is morning now.

> time
Day 2 of spring, year 1, 8:00 (morning).

> go out

You go out onto the street. Rain, light and patient. Umbrellas come out along Marmalade Row one by one, as if someone gave a signal.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • In the confectionery doorway: the chef and the salesperson.
  • To the south: Pablo Kim (lying still) and Leila Kowalski.

> walk to pablo kim

You walk toward Pablo Kim.
  • Inside the confectionery: a closed chest.
  • To the southeast: the closed Kim door.
  • To the southeast: the closed door of the florist's.
  • To the southwest: the closed door of number 3.
  • To the southeast: the closed Dubois door.
  • To the southwest: the closed Kowalski door.
  • To the southwest: the closed door of the bookshop.
  • To the southeast: the closed door of the police station.
  • To the southwest: the closed door of number 9.
  • To the southwest: the closed door of number 11.
  • To the southeast: the closed door of number 12.
You reach Pablo Kim.
  • To the southwest: a closed graveyard gate.

> walk to the kim door
You can't see that from here.

> look
You are on the street.
Rain, light and patient. Umbrellas come out along Marmalade Row one by one, as if someone gave a signal. You're hungry.
  • To the west: the closed door of number 11.
  • In the laying coop: a bacon egg, two roast duck eggs, five duck pancake eggs, two lamb chop eggs, and four lamb stew eggs.
  • To the north: the open wooden food stand, the open laying coop, and the street phone.
  • To the northwest: the closed door of number 9.
  • To the southwest: the closed graveyard gate.
  • To the east: the closed door of number 12.
  • In the wooden food stand: the carrot.
  • To the south: Pablo Kim (lying still).
  • Familiar face: Pablo Kim (the florist at the florist's).

? .               ? ? ?
? .               ? ? ?
? .               ? ? ?
? T               ? ? ?
? .               ? ? ?
? .               ? ? ?
? c*              ? ? ?
? **************c ? ? ?
+ .               # ? ?
+ @               + ? ?
+ 1               # ? ?
Who's who: 1 Pablo Kim, lying still

> walk to the street phone

You walk toward the street phone.
  • To the northwest: the clerk (at the table) and the guest (at the table).
You reach the street phone.

> walk to the kim door
You are already within reach of the Kim door.

> knock on the kim door

You knock on the Kim door. Noah Kim opens the door and lets you in. You are in Pablo Kim's home, at 2 Marmalade Row.
  • In the pantry: a duck pancake egg, a lamb chop egg, and two ham eggs.
  • To the south: a painting, an open pantry, Noah Kim, and Maya Kim.
  • To the southeast: an armchair.
  • Noah Kim's lips are pressed thin.
  • Beside you: Samuel Kim.
  • Samuel Kim has a far-off look.

> look
You are in Pablo Kim's home, at 2 Marmalade Row.
You're hungry.
  • In the pantry: a duck pancake egg, a lamb chop egg, and two ham eggs.
  • To the south: the painting, the open pantry, Noah Kim, and Maya Kim.
  • To the southeast: the armchair.
  • Noah Kim's lips are pressed thin.
  • Beside you: Samuel Kim.
  • Samuel Kim has a far-off look.
  • Familiar faces: Noah Kim (Pablo Kim's child), Maya Kim (Pablo Kim's child), and Samuel Kim (Pablo Kim's child).

@1    . . . .
2     . # ? ?
*     * # ? ?
****c . ? ? ?
Who's who: 1 Samuel Kim · 2 Noah Kim and Maya Kim

> talk to noah kim
What do you say?
  1. Hard news about Pablo.
  2. Hello.
  3. How are you holding up?
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. I'm sorry if I upset you.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?
Enter a number, or type cancel or another command to move on.

> walk to noah kim
You are already within reach of Noah Kim.

> talk to noah kim
What do you say?
  1. Hard news about Pablo.
  2. Hello.
  3. How are you holding up?
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. I'm sorry if I upset you.
  9. Have you had a chance to talk with anyone lately?
  10. What have you heard from other people?
  11. What sounds have you heard lately?
Enter a number, or type cancel or another command to move on.

> 1

You say, “Hard news about Pablo.” Noah Kim replies, “Sorry doesn't bring them back.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. I'm sorry if I upset you.

> talk to noah kim
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. What's been on your mind lately?
  7. I'm sorry if I upset you.
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
Enter a number, or type cancel or another command to move on.

> 1

You say, “Hello.” Noah Kim glances up. “Mm. Hello.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. I'm sorry if I upset you.

> 2

You ask if there's anything you can help with. Noah Kim doesn't look up. “No. I've got it.”
  1. How are you holding up?
  2. What's been on your mind lately?
  3. I'm sorry if I upset you.

> cancel
Cancelled.

> walk to maya kim
You are already within reach of Maya Kim.

> talk to maya kim
What do you say?
  1. Hard news about Pablo.
  2. Hello. I'm getting on with things.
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

You say, “Hard news about Pablo.” Maya Kim replies, “It means a lot. I keep setting a place for them.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. What's been on your mind lately?

> 1

You ask how they're holding up. Maya Kim replies, “Not so good, to be honest. It's been a hard day.”
  1. What have you seen around here?
  2. Is there anything I can help you with?
  3. What's been on your mind lately?

> cancel
Cancelled.

> walk to samuel kim
You are already within reach of Samuel Kim.

> talk to samuel kim
What do you say?
  1. Hard news about Pablo.
  2. Hello. Just taking it a day at a time.
  3. How are you holding up?
  4. What have you seen around here?
  5. What did you see last night?
  6. Is there anything I can help you with?
  7. What's been on your mind lately?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. You can write to me at Box 1, Town Post.
  12. To be plain with you, I checked in on Maya Kim. They said they were having a hard time.
Enter a number, or type cancel or another command to move on.

> 1

You say, “Hard news about Pablo.” Samuel Kim replies, “I know. I can't say much yet.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. What's been on your mind lately?

> cancel
Cancelled.

> go out

You go out onto the street.
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • To the south: Pablo Kim (lying still).

> go into the confectionery

You walk toward the confectionery.
  • Inside the confectionery: the chef and the salesperson.
  • The chef has a small smile at the corners of their mouth.
You reach the confectionery doorway.
You enter the confectionery.

> look
You are in the confectionery.
You're hungry.
  • To the east: the confectionery phone.
  • To the west: the open painted door.
  • Outside on the street: the dry mint planter.
  • To the north: the closed chest.
  • Beside you: the chef, the salesperson, and the prep bench.
  • The chef has a small smile at the corners of their mouth.
  • Familiar faces: the chef and the salesperson.

? ? ? .   .
. ? # C   .
y . / @1* T
. ? # .   .
? ? ? #   #
? ? ? ?   ?
? ? ? ?   ?
? ? ? ?   ?
? ? ? ?   ?
? ? ? ?   ?
? ? ? ?   ?
Who's who: 1 the chef and the salesperson

> talk to the chef
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. What did you see last night?
  5. Is there anything I can help you with?
  6. What's been on your mind lately?
  7. How's the cake today?
  8. Have you had a chance to talk with anyone lately?
  9. What have you heard from other people?
  10. What sounds have you heard lately?
  11. Where can I write to you?
  12. Could I lend a hand with the work?
  13. Isn't it odd, a sheep laying a lamb stew egg?
  14. To be plain with you, I checked in on Maya Kim. They said they were having a hard time.
Enter a number, or type cancel or another command to move on.

> 1

You say, “Hello.” The chef replies, “Oh. It's you. Good. Have you heard? At 8:14, I heard a knock.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?

> cancel
Cancelled.

> talk to the salesperson
What do you say?
  1. Hello. I'm keeping busy.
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
  12. Could I lend a hand with the work?
  13. Isn't it odd, a sheep laying a lamb stew egg?
  14. Tell them about…
Enter a number, or type cancel or another command to move on.

> 1

You say, “Hello. I'm keeping busy.” The salesperson replies, “Hello again.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?

> cancel
Cancelled.

> walk to the police station
You can't see that from here.

> go out to the street

You head outside. The salesperson goes back to work. You reach the confectionery doorway.
  • Outside on the street: the clerk (at the table) and the guest (at the table).
  • To the south: Pablo Kim (lying still).

> go into the police station

You walk toward the police station.
You go into the police station.
  • To the east: a shelf.
  • Beside you: a station phone and Ana Kim.

> talk to ana kim
What do you say?
  1. Hard news about Pablo.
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
  12. Tell them about…
Enter a number, or type cancel or another command to move on.

> 1

You say, “Hard news about Pablo.” Ana Kim replies, “Sorry doesn't bring them back.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. What's been on your mind lately?

> talk to ana kim
What do you say?
  1. Hello. I'm getting on with things.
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
  12. Tell them about…
Enter a number, or type cancel or another command to move on.

> 1

You say, “Hello. I'm getting on with things.” Ana Kim replies, “Hello. I keep thinking about last night. At 19:19, I saw Pablo go out.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. What's been on your mind lately?

> cancel
Cancelled.

> story
The day so far: Word came that Pablo Kim had died. Noah Kim let me into their home. I told Noah Kim I was sorry for their loss.

> quit
```
