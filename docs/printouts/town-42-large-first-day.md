# Seed 42, a large town: a first day, played live

**Written after playing — summary and findings, not game output.**

The first printout of a big town ([big-town plan, step 5](../plans/big-town.md)). `-town large` on seed 42 makes a town of 159 people: Honeysuckle Row and four side streets, with the bakery and fourteen other places of business. It runs the base game with no mod, on easy and in the tidy layout. It was played live: each command was chosen after reading the game's last answer, as fast as the game took them, with no aim of winning.

This is the third time it was played. The first time, at version 260, found five problems. The waits stopped every few minutes, walks were told square by square, the street went unnamed, door names could repeat and the journal was long-winded. Version 261 fixed them, and the second play found and fixed "go home" from inside a shop. It was played a third time at the old-save clean-up (11 December 2026), at version 269. Since the police station came, several jobs have changed hands: Elena Zielinski is now the optician and Clara Morales a newsagent, so the player talks with whoever works at the café and the tailor's that morning.

**What happened.**
- **Morning.** The player, Oskar Novak, starts by the bakery at 7:00. They walk to the café, from Honeysuckle Row onto Hollyhock Lane. The walk names only the people noticed on the way, most of them heading to work. The café is empty when they arrive: since days off came in (12 December 2026), its waiter Wei Bianchi has this day off, and the script now only looks around.
- **Waiting.** The player waits in the café until 9:00. The hour's wait runs through without stopping.
- **The tailor's.** The player walks straight from the café to the tailor's, stepping out of the café first. Three tailors are on shift there, as Sven Patel has the day off. Esther Chowdhury is "Doing all right, thank you."
- **Home.** The player goes home straight from the tailor's, through the morning crowd.
- **Evening and night.** They wait until late evening, then sleep, and wake at five past four.
- **The journal** tells the day in about forty lines.

**Fixed while playing.** One of the bakery's hands was "a apprentice at the bakery". A hand's role now takes "a" or "an" as it should (observation.go): "an apprentice at the bakery".

**What works.** Side streets and junctions, crowds on their way to work, several people to each job, shops opening on time, and walks between shops and home. Waiting nine game hours took about a minute of real time, and the night about two and a half minutes.

**Found while playing:**
1. **The day's look-back is wrong.** The book said "The day passed quietly at home", though the morning was spent at the café and the tailor's. Fixed 12 December 2026: it now tells the afternoon and the evening, and the transcript below shows it. It still doesn't name the café or the tailor's.
2. **Bullets come and go.** In the tidy layout, some lines of a long walk have a bullet and others don't.
3. **Walks are still long.** A walk through the morning crowd still lists everyone noticed for the first time: ten people on the way to the café. The terminal now folds a run of notices. A printout keeps the full list under one heading.
4. **Townsfolk chat now.** Since townsfolk make small talk (12 December 2026), the journal notes what the player overheard: "I heard Luis Moreau check in on Wei Bianchi. They said they felt fine." Small talk doesn't stop a wait. Recorded again from the same script.

**Recorded again on 12 December 2026**, after families began to chat at home: one passing look (Ama Featherstone's eyes brightening) is gone.

**Recorded again on 13 December 2026**, after friends began to seek each other out: a few people the player used to pass on the way home are elsewhere, out seeing friends.

**Recorded again on 13 December 2026** from the same commands, after the terminal tidy-ups ([terminal plan](../plans/terminal.md), steps 3 and 4): `actions` now groups what can be done, with things that take the same commands on one line, and in a conversation the choices that follow a reply come straight under it, without the question and how-to lines, which show once on entering a conversation and again on `?`.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026** from the same commands, after shops were added ([money](../plans/money.md), step 2): an open shop's wares are on its counter, counted ("three bags of apples"), and `look` there says what's for sale and the prices. Nothing else changed.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-42-large-first-day.txt](scripts/town-42-large-first-day.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town large -seed 42 < docs/printouts/scripts/town-42-large-first-day.txt
```

```
A look at your town (seed 42)
  Present day. A working town, busy on weekdays and slow on Sundays.
  A large town of 159 people on Honeysuckle Row and the four streets off it, with the bakery and fifteen other places of business, among them a museum, a café and a tailor's.
  Honeysuckle Row grew up around a chapel that became a library, then a chapel again.
  The bakery has stood here for seventy years; the museum opened twenty-four years ago, the café twelve and the tailor's twenty-one.
  Bartholomew and Pablo Okafor married two years ago.
  Anouk Sato: the blacksmith at the smithy, married to Pablo Sato, a woman, lives at 9 Hollyhock Lane.
  Lucia Thistlewood: walking out with Mei Lopez, a woman, lives at 15 Candlewick Row.
  Clara Morales: the newsagent at the newsagent's, lives at 23 Puddle Lane.
  You are Oskar Novak, a drifter. You are a trans man.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on Honeysuckle Row.
The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed Jensen door.
  • To the east: a closed painted door.
  • In the laying coop: 17 hamburger eggs, 18 ham eggs, eleven pork chop eggs, 23 lamb chop eggs, 26 lamb stew eggs, ten meatball eggs, 17 steak eggs, ten meatloaf eggs, 19 bacon eggs, and ten sausage eggs.
  • To the south: an open painted food basket, an open laying coop, the porter, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food basket: a carrot.
  • Familiar faces: the clerk, the guest, and the porter.

.  .                 # ? ?
y  @                 + ? ?
.  T                 # ? ?
aa a                 ? ? ?
+  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  ****************c ? ? ?
?  c*                ? ? ?
Map: @ you · a someone · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> look
You are on Honeysuckle Row.
The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed Jensen door.
  • To the east: a closed painted door.
  • In the laying coop: 17 hamburger eggs, 18 ham eggs, eleven pork chop eggs, 23 lamb chop eggs, 26 lamb stew eggs, ten meatball eggs, 17 steak eggs, ten meatloaf eggs, 19 bacon eggs, and ten sausage eggs.
  • To the south: an open painted food basket, an open laying coop, the porter, and a street phone.
  • To the west: a dry mint planter.
  • In the painted food basket: a carrot.
  • Familiar faces: the clerk, the guest, and the porter.

.  .                 # ? ?
y  @                 + ? ?
.  T                 # ? ?
aa a                 ? ? ?
+  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  ****************c ? ? ?
?  c*                ? ? ?

> go into the café

You walk toward the café. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
On the way you notice 7 people.
  • the baker to the north, a familiar face.
  • Mei Lopez to the south, a familiar face (an apprentice at the bakery).
  • Xiomara Achterberg to the south, a familiar face (a shop assistant at the bakery).
  • Hana Osei to the south, a familiar face (the newsagent at the newsagent's).
  • Hassan Bianchi to the south, a familiar face (a shop assistant at the bakery).
  • Tomas Mensah to the southwest, a familiar face (the blacksmith at the smithy).
  • Clara Morales to the east, a familiar face (the newsagent at the newsagent's).
The pavements of Hollyhock Lane are still wet, and hold the sky in long grey strips. The window boxes are green again, all at once.
You go into the café.
  • To the east: a shelf.

> look
You are in the café.
  • To the east: the shelf.

? # # ? ?
# @ * . #
# . . . #
? # # # ?

> wait until morning

You wait.
It is morning now.

> wait 60

You wait.

> time
Day 1 of spring, year 1, 9:00 (morning).

> go into the tailor's

You go out onto the street. Sun along Hollyhock Lane, low enough to come in under the shop awnings.
  • Familiar faces: Esther Chowdhury (the tailor at the tailor's), Priya Popescu (the tailor at the tailor's), and Elena Zielinski (the optician at the optician's).
You go into the tailor's.
  • To the east: a shelf, three woollen scarves, and three pairs of gloves.
  • Beside you: Esther Chowdhury, Thaddeus Farah, and Priya Popescu.
  • Familiar face: Thaddeus Farah (the tailor at the tailor's).

> talk to Esther Chowdhury
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Have you had a chance to talk with anyone lately?
  6. What have you heard from other people?
  7. What sounds have you heard lately?
  8. You can write to me at Box 1, Town Post.
  9. You can reach me on 101 at the street phone.
  10. Make up: “The clerk told me he saw you sit down.”
  11. Make up: “The guest told me he saw you sit down.”
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” Esther Chowdhury nods. “Doing all right, thank you.”
  1. What have you seen around here?
  2. Is there anything I can help you with?
  3. Have you had a chance to talk with anyone lately?

> go home

You go out onto the street. Oluwaseun Farah's eyes have brightened.
  • Familiar face: Oluwaseun Farah (Arjun Farah's child).
Sun along Honeysuckle Row, low enough to come in under the shop awnings.
  • Familiar face: Ama Featherstone (Rosa Featherstone's child).
On the way you notice 16 people.
  • Wei Bianchi to the north, a familiar face (the waiter at the café).
  • Ruth Dubois to the north, a familiar face (walking out with Maya Osei, a woman).
  • Soraya Reyes to the north, a familiar face (the carpenter at the carpenter's workshop).
  • Kenji Moreau to the north, a familiar face.
  • Alma Farah to the east, a familiar face (married to Saffron Farah, a nonbinary person).
  • Nadia Lindqvist to the north, a familiar face (married to Esther Lindqvist, a nonbinary person).
  • Zara Bianchi to the south, a familiar face (the curator at the museum).
  • Dev Shah to the north, a familiar face.
  • Aisha Mensah to the south, a familiar face (the curator at the museum).
  • Kofi Kaur to the south, a familiar face (the confectioner at the sweet shop).
  • Esther Lindqvist to the north, a familiar face (the bookseller at the bookshop).
  • Pablo Nakamura inside the bakery, a familiar face (the postmaster at the post office).
  • Rahul Lindqvist to the south, a familiar face (the police constable at the police station).
  • Oluwaseun Bianchi inside the bakery, a familiar face (the bookseller at the bookshop).
  • Diego Farah inside the bakery, a familiar face (Alma Farah's child).
  • Sven Achterberg to the south, a familiar face (the curator at the museum).
You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> wait until late evening

You wait.
It is late evening now.

> sleep

You head to bed.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: The afternoon passed quietly at home. The evening passed quietly at home.
You wake up. You slept badly.

> time
Day 2 of spring, year 1, 4:05 (night).

> story
Nothing much has happened today.

> journal
My journal

Chapter 1 — Day 1 of spring, year 1 · The visit begins

“The fool doth think he is wise, but the wise man knows himself to be a fool.” — As You Like It, Act 5, Scene 1
I was on Honeysuckle Row. I walked toward the café. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips. I saw the clerk sitting at the table to the southwest. I saw the guest sitting at the table to the southwest. I saw the porter here.
I saw the baker to the north.
I heard the baker check in on the porter. She said she felt fine. I heard “after closing.” I don't know who spoke.
I saw Mei Lopez to the south.
I saw Xiomara Achterberg to the south. I saw Hana Osei to the south.
I saw Hassan Bianchi to the south.
I saw Tomas Mensah to the southwest.
I saw Clara Morales to the east.
I was on Hollyhock Lane. The pavements of Hollyhock Lane are still wet, and hold the sky in long grey strips. The window boxes are green again, all at once.

Chapter 2 — A familiar town

I was in the café. I went into the café. I saw a shelf to the east.
I waited a while.
I was on Hollyhock Lane. I went out onto the street. Sun along Hollyhock Lane, low enough to come in under the shop awnings. I saw Esther Chowdhury to the west. I saw Priya Popescu to the west. I saw Elena Zielinski here.
I was in the tailor's. I went into the tailor's. I saw a shelf to the east. I saw Thaddeus Farah here. I saw three woollen scarves to the east. I saw three pairs of gloves to the east.
I asked Esther Chowdhury, “How are you holding up?” Esther Chowdhury replied, “Doing all right, thank you.”
I was on Hollyhock Lane. I went out onto the street. Sun along Hollyhock Lane, low enough to come in under the shop awnings. I saw Oluwaseun Farah to the east.
I was on Honeysuckle Row. Sun along Honeysuckle Row, low enough to come in under the shop awnings. I saw Ama Featherstone to the northeast.
I saw Wei Bianchi to the north. I saw Ruth Dubois to the north. I saw Soraya Reyes to the north. I saw Kenji Moreau to the north. I saw Alma Farah to the east. I saw Nadia Lindqvist to the north.
I saw Zara Bianchi to the south.
I saw Dev Shah to the north.
I saw Aisha Mensah to the south.
I saw Kofi Kaur to the south.
I saw Esther Lindqvist to the north.
I saw Pablo Nakamura inside the bakery. I saw Rahul Lindqvist to the south. I saw Oluwaseun Bianchi inside the bakery. I saw Diego Farah inside the bakery. I saw Sven Achterberg to the south.
I was in my living room. I headed home to my house. I saw the picture to the south. I saw the armchair to the southeast. I saw the closed pantry to the south. I saw the closed wardrobe in my bedroom.
I waited a while.
I wanted some company.
I waited a while.
I headed to bed.
I waited a while.
Looking back on the day: The afternoon passed quietly at home. The evening passed quietly at home. The night passed quietly at home.

Chapter 3 — Day 2 of spring, year 1

“There is nothing either good or bad, but thinking makes it so.” — Hamlet, Act 2, Scene 2
I waited a while.

> book
The Book of a Life
A neighbour's days in a large town of 159 on Honeysuckle Row, after As You Like It.

Chapter 1 — A familiar town
“All the world's a stage, and all the men and women merely players.” — As You Like It, Act 2, Scene 7

Day 1 of spring, year 1
The afternoon passed quietly at home. The evening passed quietly at home. The night passed quietly at home.

> quit
```
