# Seed 42, a large town: a first day, played live

**Written after playing — summary and findings, not game output.**

The first printout of a big town ([big-town plan, step 5](../plans/big-town.md)). `-town large` on seed 42 makes a town of 159 people: Honeysuckle Row and four side streets, with the bakery and fourteen other places of business. It runs the base game with no mod, on easy and in the tidy layout. It was played live: each command was chosen after reading the game's last answer, as fast as the game took them, with no aim of winning.

This is the third time it was played. The first time, at version 260, found five problems. The waits stopped every few minutes, walks were told square by square, the street went unnamed, door names could repeat and the journal was long-winded. Version 261 fixed them, and the second play found and fixed "go home" from inside a shop. It was played a third time at the old-save clean-up (11 December 2026), at version 269. Since the police station came, several jobs have changed hands: Elena Zielinski is now the optician and Clara Morales a newsagent, so the player talks with whoever works at the café and the tailor's that morning.

**What happened.**
- **Morning.** The player, Oskar Novak, starts by the bakery at 7:00. They walk to the café, from Honeysuckle Row onto Hollyhock Lane. The walk names only the people noticed on the way, most of them heading to work. In the café, Wei Bianchi, one of the waiters, has heard the baker check in on the porter: "She said she felt fine."
- **Waiting.** The player waits in the café until 9:00. The hour's wait runs through without stopping.
- **The tailor's.** The player walks straight from the café to the tailor's, stepping out of the café first. Four tailors are on shift there. Sven Patel is "Doing all right, thank you."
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

You walk toward the café.
On the way you notice 10 people.
  • Wei Bianchi to the south, a familiar face (the waiter at the café).
  • Soraya Reyes to the south, a familiar face (the carpenter at the carpenter's workshop).
  • the baker to the north, a familiar face.
  • Mei Lopez to the south, a familiar face (an apprentice at the bakery).
  • Xiomara Achterberg to the south, a familiar face (a shop assistant at the bakery).
  • Hana Osei to the south, a familiar face (the newsagent at the newsagent's).
  • Hassan Bianchi to the south, a familiar face (a shop assistant at the bakery).
  • Tomas Mensah to the southwest, a familiar face (the blacksmith at the smithy).
  • Luis Moreau to the east, a familiar face (the waiter at the café).
  • Clara Morales to the east, a familiar face (the newsagent at the newsagent's).
You go into the café.
  • To the east: a shelf.
  • Beside you: Wei Bianchi.

> talk to Wei Bianchi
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

> 3

You ask, “What have you seen around here?” Wei Bianchi replies, “I heard the baker check in on the porter. She said she felt fine.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. So you heard the baker check in on the porter?
Type “talk to Wei Bianchi” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until morning

You wait.
Luis Moreau comes back into view, here.
It is morning now.

> wait 60

You wait.

> time
Day 1 of spring, year 1, 9:00 (morning).

> go into the tailor's

You go out onto the street.
  • Familiar faces: Sven Patel (the tailor at the tailor's), Esther Chowdhury (the tailor at the tailor's), Priya Popescu (the tailor at the tailor's), and Elena Zielinski (the optician at the optician's).
You go into the tailor's.
  • To the east: a shelf.
  • Beside you: Sven Patel, Esther Chowdhury, Thaddeus Farah, and Priya Popescu.
  • Familiar face: Thaddeus Farah (the tailor at the tailor's).

> talk to Sven Patel
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Wei Bianchi told me they heard the baker check in on the porter. She said she felt fine.
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The clerk told me he saw you sit down.”
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 2

You ask, “How are you holding up?” Sven Patel replies, “Doing all right, thank you.”
What do you say?
  1. What have you seen around here?
  2. Is there anything I can help you with?
  3. Wei Bianchi told me they heard the baker check in on the porter. She said she felt fine.
Type “talk to Sven Patel” for everything you could say.
Enter a number, or type cancel or another command to move on.

> go home

You go out onto the street. Oluwaseun Farah's eyes have brightened.
  • Familiar faces: Oluwaseun Farah (Arjun Farah's child) and Rahul Lindqvist (the police constable at the police station).
You notice Oluwaseun Tanaka here, a familiar face (the confectioner at the sweet shop).
Ama Featherstone's eyes have brightened.
  • Familiar face: Ama Featherstone (Rosa Featherstone's child).
On the way you notice 4 people.
  • Ruth Dubois to the north, a familiar face (walking out with Maya Osei, a woman).
  • Kenji Moreau to the north, a familiar face.
  • Alma Farah to the east, a familiar face (married to Saffron Farah, a nonbinary person).
  • Nadia Lindqvist to the north, a familiar face (married to Esther Lindqvist, a nonbinary person).
Nadia Lindqvist is smiling.
On the way you notice 6 people.
  • Zara Bianchi to the south, a familiar face (the curator at the museum).
  • Dev Shah to the north, a familiar face.
  • Aisha Mensah to the south, a familiar face (the curator at the museum).
  • Kofi Kaur to the south, a familiar face (the confectioner at the sweet shop).
  • Caspian Osei to the south, a familiar face (the curator at the museum).
  • Sven Achterberg to the south, a familiar face (the curator at the museum).
Nadia Lindqvist is smiling. Hassan Bianchi's eyes have brightened.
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
I was on Honeysuckle Row. I walked toward the café. I saw the clerk sitting at the table to the southwest. I saw the guest sitting at the table to the southwest. I saw the porter here. I saw Wei Bianchi to the south. I saw Soraya Reyes to the south.
I saw the baker to the north.
I heard the baker check in on the porter. She said she felt fine. I heard “after closing.” I don't know who spoke.
I saw Mei Lopez to the south.
I saw Xiomara Achterberg to the south. I saw Hana Osei to the south.
I saw Hassan Bianchi to the south.
I saw Tomas Mensah to the southwest.
I saw Luis Moreau to the east.
I saw Clara Morales to the east.

Chapter 2 — A familiar town

I was in the café. I went into the café. I saw a shelf to the east.
I asked Wei Bianchi, “What have you seen around here?” Wei Bianchi replied, “I heard the baker check in on the porter. She said she felt fine.”
I waited a while.
I heard Luis Moreau check in on Wei Bianchi. They said they felt fine.
I waited a while.
I was on Hollyhock Lane. I went out onto the street. I saw Sven Patel to the west. I saw Esther Chowdhury to the west. I saw Priya Popescu to the west. I saw Elena Zielinski here.
I was in the tailor's. I went into the tailor's. I saw a shelf to the east. I saw Thaddeus Farah here.
I asked Sven Patel, “How are you holding up?” Sven Patel replied, “Doing all right, thank you.” I heard Esther Chowdhury check in on Priya Popescu. They said they felt fine.
I was on Hollyhock Lane. I went out onto the street. I saw Oluwaseun Farah to the east. I saw Rahul Lindqvist to the east.
I saw Oluwaseun Tanaka here.
I was on Honeysuckle Row. I saw Ama Featherstone to the northeast.
I saw Ruth Dubois to the north. I saw Kenji Moreau to the north. I saw Alma Farah to the east. I saw Nadia Lindqvist to the north.
I saw Zara Bianchi to the south.
I saw Dev Shah to the north.
I saw Aisha Mensah to the south.
I saw Kofi Kaur to the south.
I saw Caspian Osei to the south.
I saw Sven Achterberg to the south.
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
