# Seed 42, a large town: a first day, played live

**Written after playing — summary and findings, not game output.**

The first printout of a big town ([big-town plan, step 5](../plans/big-town.md)). `-town large` on seed 42 makes a town of 159 people: Honeysuckle Row and four side streets, with the bakery and fourteen other places of business. It runs the base game with no mod, on easy and in the tidy layout. It was played live: each command was chosen after reading the game's last answer, as fast as the game took them, with no aim of winning.

This is the second time it was played. The first time, at version 260, found five problems. The waits stopped every few minutes, walks were told square by square, the street went unnamed, door names could repeat and the journal was long-winded. Version 261 fixed them, and this replay found one more: "go home" from inside a shop said "You can't find your way home from here." That was fixed too, and this transcript is the fixed game. The command script was played live on 261 before the last journal fix, then replayed on the finished build. Only three journal lines changed in that replay, which now say where each walk ended.

**What happened.**
- **Morning.** The player, Oskar Novak, starts by the bakery at 7:00. They walk to the café, from Honeysuckle Row onto Hollyhock Lane. The walk names only the people noticed on the way, most of them heading to work. In the café, Elena Zielinski, one of three waiters, has seen nothing worth telling.
- **Waiting.** The player waits in the café until 9:00. The hour's wait runs through without stopping.
- **The tailor's.** The player walks straight from the café to the tailor's, stepping out of the café first. Four tailors are on shift there. Clara Morales is "Doing all right, thank you."
- **Home.** The player goes home straight from the tailor's, through the morning crowd.
- **Evening and night.** They wait until evening, then sleep.
- **The next morning.** The journal tells the day in about thirty lines.

**What works.** Side streets and junctions, crowds on their way to work, several people to each job, shops opening on time, and walks between shops and home. Waiting nine game hours took about a minute of real time, and the night about two and a half minutes.

**Still to fix** (found playing this):
1. **The day's look-back is wrong.** The book says "The day passed quietly at home", though the morning was spent at the café and the tailor's.
2. **Bullets come and go.** In the tidy layout, some lines of a long walk have a bullet and others don't.
3. **Walks are still long.** A walk through the morning crowd still lists everyone noticed for the first time: fourteen people on the way to the café.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-42-large-first-day.txt](scripts/town-42-large-first-day.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town large -seed 42 < docs/printouts/scripts/town-42-large-first-day.txt
```

```
A look at your town (seed 42)
  Present day. A working town, busy on weekdays and slow on Sundays.
  A large town of 159 people on Honeysuckle Row and the four streets off it, with the bakery and fourteen other places of business, among them a museum, a café and a tailor's.
  Honeysuckle Row grew up around a chapel that became a library, then a chapel again.
  The bakery has stood here for seventy years; the museum opened twenty-four years ago, the café twelve and the tailor's twenty-one.
  Bartholomew and Pablo Okafor married two years ago.
  Anouk Sato: married to Pablo Sato, a woman, lives at 9 Hollyhock Lane.
  Lucia Thistlewood: the postmaster at the post office, walking out with Mei Lopez, a woman, lives at 15 Candlewick Row.
  Clara Morales: the tailor at the tailor's, lives at 23 Puddle Lane.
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
  • You notice Clara Reyes to the south, a familiar face (the waiter at the café).
  • You notice Kofi Jensen to the south, a familiar face (the carpenter at the carpenter's workshop).
You notice the baker to the north, a familiar face.
You notice Bartholomew Okafor to the south, a familiar face (the waiter at the café).
You notice Ana Blackwood to the south, a familiar face (the newsagent at the newsagent's).
You notice Mei Lopez to the south, a familiar face (the newsagent at the newsagent's).
  • You notice Noah Lindqvist to the south, a familiar face (the newsagent at the newsagent's).
You notice Ama Brown to the south, a familiar face (the carpenter at the carpenter's workshop).
  • You notice Rosa Wong to the south, a familiar face (the carpenter at the carpenter's workshop).
You notice Ahmed Kim to the southwest, a familiar face (the carpenter at the carpenter's workshop).
  • You notice Grace Garcia to the southeast, a familiar face (the blacksmith at the smithy).
You notice Esther Chowdhury to the south, a familiar face (a shop assistant at the bakery).
  • You notice Tomas Mensah to the southwest, a familiar face (a shop assistant at the bakery).
  • You notice Elena Zielinski to the southeast, a familiar face (the waiter at the café).
  • Familiar face: Rosa Featherstone (the blacksmith at the smithy).
You go into the café.
  • To the east: a shelf.
  • Beside you: Clara Reyes, Bartholomew Okafor, and Elena Zielinski.

> talk to Elena Zielinski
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

You ask, “What have you seen around here?” Elena Zielinski replies, “Nothing comes to mind.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Have you had a chance to talk with anyone lately?
Type “talk to Elena Zielinski” for everything you could say.
Enter a number, or type cancel or another command to move on.

> wait until morning

You wait.
It is morning now.

> wait 60

You wait.

> time
Day 1 of spring, year 1, 9:00 (morning).

> go into the tailor's

You go out onto the street.
  • Familiar faces: Mira Reyes (the tailor at the tailor's) and Leah Murphy (the librarian at the library).
You go into the tailor's.
  • To the east: a shelf.
  • Beside you: Mira Reyes, Amara Osei, Maya Osei, and Clara Morales.
  • Familiar faces: Amara Osei (the tailor at the tailor's), Maya Osei (the tailor at the tailor's), and Clara Morales (the tailor at the tailor's).

> talk to Clara Morales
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

You ask, “How are you holding up?” Clara Morales replies, “Doing all right, thank you.”
What do you say?
  1. What have you seen around here?
  2. Is there anything I can help you with?
  3. Have you had a chance to talk with anyone lately?
Type “talk to Clara Morales” for everything you could say.
Enter a number, or type cancel or another command to move on.

> go home

You go out onto the street. Oluwaseun Farah's eyes have brightened.
  • Familiar face: Oluwaseun Farah (Arjun Farah's child).
You notice Ruth Dubois to the east, a familiar face (walking out with Maya Osei, a woman).
  • Familiar faces: Saffron Johansson (the curator at the museum), Ama Featherstone (Rosa Featherstone's child), and Oluwaseun Garcia (the curator at the museum).
You notice Wei Bianchi to the north, a familiar face (married to Oluwaseun Bianchi, a nonbinary person). Wei Bianchi's eyes have brightened.
  • You notice Pablo Sato to the north, a familiar face (married to Anouk Sato, a man).
  • You notice Kenji Moreau to the north, a familiar face.
  • You notice Nadia Lindqvist to the north, a familiar face (married to Esther Lindqvist, a nonbinary person).
  • Nadia Lindqvist is smiling.
You notice Soraya Reyes to the north, a familiar face (the confectioner at the sweet shop).
  • You notice Luis Moreau to the south, a familiar face (the curator at the museum).
You notice Dev Shah to the north, a familiar face.
You notice Kofi Kaur to the south, a familiar face (the confectioner at the sweet shop).
Wei Bianchi's eyes have brightened. Nadia Lindqvist is smiling.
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
Looking back on the day: The day passed quietly at home.
You wake up.

> time
Day 2 of spring, year 1, 4:05 (night).

> story
Nothing much has happened today.

> journal
My journal

Chapter 1 — Day 1 of spring, year 1 · The visit begins

“The fool doth think he is wise, but the wise man knows himself to be a fool.” — As You Like It, Act 5, Scene 1
I was on Honeysuckle Row. I walked toward the café. I saw the clerk sitting at the table to the southwest. I saw the guest sitting at the table to the southwest. I saw the porter here. I saw Clara Reyes to the south. I saw Kofi Jensen to the south.
I saw the baker to the north.
I heard the baker check in on the porter. She said she felt fine. I heard “after closing.” I don't know who spoke. I saw Bartholomew Okafor to the south.
I saw Ana Blackwood to the south.
I saw Mei Lopez to the south. I saw Noah Lindqvist to the south.
I saw Ama Brown to the south. I saw Rosa Wong to the south.
I saw Ahmed Kim to the southwest. I saw Grace Garcia to the southeast.
I saw Esther Chowdhury to the south. I saw Tomas Mensah to the southwest. I saw Elena Zielinski to the southeast.
I was on Hollyhock Lane. I saw Rosa Featherstone to the west.

Chapter 2 — A familiar town

I was in the café. I went into the café. I saw a shelf to the east.
I asked Elena Zielinski, “What have you seen around here?” Elena Zielinski replied, “Nothing comes to mind.”
I waited a while.
I was on Hollyhock Lane. I went out onto the street. I saw Mira Reyes to the west. I saw Leah Murphy to the west.
I was in the tailor's. I went into the tailor's. I saw a shelf to the east. I saw Amara Osei here. I saw Maya Osei here. I saw Clara Morales here.
I asked Clara Morales, “How are you holding up?” Clara Morales replied, “Doing all right, thank you.”
I was on Hollyhock Lane. I went out onto the street. I saw Oluwaseun Farah to the east.
I saw Ruth Dubois to the east.
I was on Honeysuckle Row. I saw Saffron Johansson to the east. I saw Ama Featherstone to the northeast. I saw Oluwaseun Garcia to the northeast.
I saw Wei Bianchi to the north. I saw Pablo Sato to the north. I saw Kenji Moreau to the north. I saw Nadia Lindqvist to the north.
I saw Soraya Reyes to the north. I saw Luis Moreau to the south.
I saw Dev Shah to the north.
I saw Kofi Kaur to the south.
I was in my living room. I headed home to my house. I saw the picture to the south. I saw the armchair to the southeast. I saw the closed pantry to the south. I saw the closed wardrobe in my bedroom.
I waited a while.
I wanted some company.
I waited a while.
I headed to bed.
I waited a while.
Looking back on the day: The day passed quietly at home. The night passed quietly at home.

Chapter 3 — Day 2 of spring, year 1

“There is nothing either good or bad, but thinking makes it so.” — Hamlet, Act 2, Scene 2
I waited a while.

> book
The Book of a Life
A neighbour's days in a large town of 159 on Honeysuckle Row, after As You Like It.

Chapter 1 — A familiar town
“All the world's a stage, and all the men and women merely players.” — As You Like It, Act 2, Scene 7

Day 1 of spring, year 1
The day passed quietly at home. The night passed quietly at home.

> quit
```
