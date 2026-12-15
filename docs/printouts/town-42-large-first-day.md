# Seed 42, a large town: a first day, played live

**Written after playing — summary and findings, not game output.**

The first printout of a big town ([big-town plan, step 5](../plans/big-town.md)). `-town large` on seed 42 makes a town of 159 people: Honeysuckle Row and four side streets, with the bakery and fifteen other places of business. It runs the base game with no mod, on easy and in the tidy layout. It was played live: each command was chosen after reading the game's last answer, as fast as the game took them, with no aim of winning.

The first three playthroughs shaped this script. The first time, at version 260, found five problems. The waits stopped every few minutes, walks were told square by square, the street went unnamed, door names could repeat and the journal was long-winded. Version 261 fixed them, and the second play found and fixed "go home" from inside a shop. It was played a third time at the old-save clean-up (11 December 2026), at version 269. Since the police station came, several jobs have changed hands: Elena Zielinski is now the optician and Clara Morales a newsagent, so the player talks with whoever works at the café and the tailor's that morning.

**What happened.**
- **Morning.** Oskar Novak waits by the bakery until eight, then walks to the police station on Hollyhock Lane. The desk is empty.
- **Waiting.** An hour passes at the station. At 9:20 Oskar heads for the fishmonger's.
- **At the fishmonger's.** Three people are there. Zara Bianchi says she's doing all right.
- **Home.** Oskar walks home through the morning crowd, waits until late evening and sleeps badly. He wakes at five past four.
- **The journal and the book** both recall the talk with Zara.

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

**Recorded again on 14 December 2026**, after merging the town fixes ([big town](../plans/big-town.md)) with the weather and shops: the story now looks back on a busy morning ("I spoke with the porter…"), "You head home." comes once, and the journal groups passers-by ("I noticed 31 people in passing.") and remembers who was spoken to. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-42-large-first-day.txt](scripts/town-42-large-first-day.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town large -seed 42 < docs/printouts/scripts/town-42-large-first-day.txt
```

```
A look at your town (seed 42)
  Present day. A working town, busy on weekdays and slow on Sundays.
  A large town of 159 people on Honeysuckle Row and the four streets off it, with the bakery and fifteen other places of business, among them a fishmonger's, a chandler's and a pub.
  Honeysuckle Row was where the nets were mended, and the iron rings for drying them are still in the walls.
  The bakery has stood here for seventy-nine years; the fishmonger's opened forty-three years ago, the chandler's twenty-five and the pub sixty-nine.
  Bartholomew and Pablo Okafor married two years ago.
  Anouk Sato: the blacksmith at the smithy, married to Pablo Sato, a woman, lives at 9 Hollyhock Lane.
  Lucia Thistlewood: walking out with Mei Lopez, a woman, lives at 15 Candlewick Row.
  Clara Morales: the brewer at the brewery, lives at 23 Puddle Lane.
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

. .                 # ? ?
y @                 + ? ?
. T                 # ? ?
1 2                 ? ? ?
+ .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? ****************c ? ? ?
? c*                ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table · 2 the porter
Map: @ you · 1 to 9 the people you can see, nearest first, named under the map · a someone further off · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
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

. .                 # ? ?
y @                 + ? ?
. T                 # ? ?
1 2                 ? ? ?
+ .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? ****************c ? ? ?
? c*                ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table · 2 the porter

> wait until morning

You wait.
  • Inside the bakery: a bakery phone and a prep bench.
While you wait, you notice 22 people.
  • the baker inside the bakery, a familiar face.
  • Mei Lopez to the south, a familiar face (an apprentice at the bakery).
  • Xiomara Achterberg to the south, a familiar face (a shop assistant at the bakery).
  • Hana Osei to the south, a familiar face (the brewer at the brewery).
  • Zara Bianchi to the south, a familiar face (the fishmonger at the fishmonger's).
  • Hassan Bianchi to the south, a familiar face (a shop assistant at the bakery).
  • Aisha Mensah to the south, a familiar face (the fishmonger at the fishmonger's).
  • Sven Achterberg to the south, a familiar face (the fishmonger at the fishmonger's).
  • Rosa Lindqvist to the south, a familiar face (the schoolteacher at the school). Rosa Lindqvist has a small smile at the corners of their mouth.
  • Aisha Mendoza to the south, a familiar face (the vet at the vet's).
  • Esther Lindqvist to the south, a familiar face (the bookseller at the bookshop).
  • Omar Kowalski to the south, a familiar face (the vet at the vet's).
  • Noah Bianchi to the south, a familiar face (the vet at the vet's).
  • Ruth Reyes to the south, a familiar face (the locksmith at the locksmith's). Ruth Reyes's eyes have brightened.
  • Diego Farah to the south, a familiar face (Alma Farah's child). Diego Farah is smiling.
  • Rosa Wong to the south, a familiar face (the vet at the vet's).
  • Fatima Garcia to the south, a familiar face (Oluwaseun Garcia's child). Fatima Garcia is smiling.
  • Fatima Cohen to the south, a familiar face.
  • Nora Featherstone to the south, a familiar face (the postmaster at the post office).
  • Kwame Kim to the south, a familiar face (the locksmith at the locksmith's). Kwame Kim is smiling.
  • Oluwaseun Bianchi to the south, a familiar face (the bookseller at the bookshop). Oluwaseun Bianchi's eyes have brightened.
  • Maya Osei to the south, a familiar face (walking out with Ruth Dubois, a woman).
It is morning now. Sun along Honeysuckle Row, low enough to come in under the shop awnings. The painted door is now open.
  • Beside you: the baker, the porter, and Fatima Cohen.
  • Nora Featherstone draws closer.
  • Inside the bakery: Xiomara Achterberg, Diego Farah, Esther Lindqvist, and Hassan Bianchi.
  • Oluwaseun Bianchi draws closer.
  • Fatima Garcia draws closer.

> go into the police station

You walk toward the police station.
On the way you notice 2 people.
  • Ingrid Kaur to the north, a familiar face.
  • Rahul Chowdhury to the east, a familiar face.
Sun along Hollyhock Lane, low enough to come in under the shop awnings.
You go into the police station.
  • To the east: a table.
  • Beside you: a station phone.

> look
You are in the police station.
  • To the east: the table.
  • Beside you: the station phone.

? #  # ? ?
# @T * . #
# .  . . #
? #  # # ?

> wait 60

You wait.

> time
Day 1 of spring, year 1, 9:20 (morning).

> go into the fishmonger's

You go out onto the street.
Sun along Honeysuckle Row, low enough to come in under the shop awnings. Ama Featherstone's eyes have brightened.
  • Familiar faces: Ruth Dubois (walking out with Maya Osei, a woman), Xiomara Patel (walking out with Ravi Cohen, a trans man), and Ama Featherstone (Rosa Featherstone's child).
You notice Wei Bianchi to the north, a familiar face (the chandler at the chandler's).
Wei Bianchi's eyes have brightened.
On the way you notice 4 people.
  • Soraya Reyes to the north, a familiar face (the carpenter at the carpenter's workshop).
  • Kenji Moreau to the north, a familiar face.
  • Nadia Lindqvist to the north, a familiar face (married to Esther Lindqvist, a nonbinary person).
  • Alma Farah to the southeast, a familiar face (married to Saffron Farah, a nonbinary person).
You go into the fishmonger's.
  • To the east: a table, Aisha Mensah, Sven Achterberg, and Zara Bianchi.

> look
You are in the fishmonger's.
  • To the east: the table, Aisha Mensah, Sven Achterberg, and Zara Bianchi.
  • Familiar faces: Aisha Mensah (the fishmonger at the fishmonger's), Sven Achterberg (the fishmonger at the fishmonger's), and Zara Bianchi (the fishmonger at the fishmonger's).

? # #  ? ?
# @ *1 . #
# . .  . #
? # #  # ?
Who's who: 1 Aisha Mensah, Sven Achterberg, and Zara Bianchi

> talk to Zara Bianchi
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

You ask, “How are you holding up?” Zara Bianchi nods. “Doing all right, thank you.”
  1. What have you seen around here?
  2. Is there anything I can help you with?
  3. Have you had a chance to talk with anyone lately?

> cancel
Cancelled.

> go home

You go out onto the street. Wei Bianchi's eyes have brightened.
On the way you notice 3 people.
  • Dev Shah to the north, a familiar face.
  • Kofi Kaur to the south, a familiar face (the confectioner at the sweet shop).
  • Rahul Lindqvist to the south, a familiar face (the police constable at the police station).
Wei Bianchi's eyes have brightened.
On the way you notice 2 people.
  • Pablo Nakamura inside the bakery, a familiar face (the postmaster at the post office).
  • Kofi Jensen to the south, a familiar face (the confectioner at the sweet shop).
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
Looking back on the day: I spoke with Zara Bianchi. The afternoon passed quietly at home. The evening passed quietly at home.
You wake up. You slept badly.

> time
Day 2 of spring, year 1, 4:05 (night).

> story
Nothing much has happened today.

> journal
My journal

Chapter 1 — Day 1 of spring, year 1 · The visit begins

I was on Honeysuckle Row. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips. I saw a bakery phone inside the bakery. I saw an open painted door to the east. I saw 17 hamburger eggs in the laying coop. I saw 18 ham eggs in the laying coop. I saw eleven pork chop eggs in the laying coop. I saw 23 lamb chop eggs in the laying coop. I saw 26 lamb stew eggs in the laying coop. I saw ten meatball eggs in the laying coop. I saw 17 steak eggs in the laying coop. I saw ten meatloaf eggs in the laying coop. I saw 19 bacon eggs in the laying coop. I saw ten sausage eggs in the laying coop. I saw an open painted food basket to the south. I saw an open laying coop to the south. I saw a dry mint planter to the west. I saw a prep bench inside the bakery. I saw a carrot in the painted food basket. I saw a street phone to the south. I saw the closed Jensen door to the southwest.
I waited a while.
I heard the baker check in on the porter. She said she felt fine.
I waited a while.
I saw Zara Bianchi to the south.
I waited a while.
I heard Hassan Bianchi check in on Xiomara Achterberg. He said he felt fine.
I waited a while.
Sun along Honeysuckle Row, low enough to come in under the shop awnings.
I walked toward the police station.
I was on Hollyhock Lane. Sun along Hollyhock Lane, low enough to come in under the shop awnings.

Chapter 2 — A familiar town

I was in the police station. I went into the police station. I saw a table to the east. I saw a station phone here.
I waited a while.
I was on Hollyhock Lane. I went out onto the street. Sun along Hollyhock Lane, low enough to come in under the shop awnings.
I was on Honeysuckle Row. Sun along Honeysuckle Row, low enough to come in under the shop awnings.
I was in the fishmonger's. I went into the fishmonger's. I saw a table to the east.
I asked Zara Bianchi, “How are you holding up?” Zara Bianchi replied, “Doing all right, thank you.”
I was on Honeysuckle Row. I went out onto the street. Sun along Honeysuckle Row, low enough to come in under the shop awnings.
I noticed 39 people in passing.
I was in my living room. I headed home to my house. I saw the picture to the south. I saw the armchair to the southeast. I saw the closed pantry to the south. I saw the closed wardrobe in my bedroom.
I waited a while.
I wanted some company.
I waited a while.
I headed to bed.
I waited a while.
Looking back on the day: I spoke with Zara Bianchi. The afternoon passed quietly at home. The evening passed quietly at home. The night passed quietly at home.

Chapter 3 — Day 2 of spring, year 1

I waited a while.

> book
The Book of a Life
A neighbour's days in a large town of 159 on Honeysuckle Row, after As You Like It.

Chapter 1 — A familiar town

Day 1 of spring, year 1
I spoke with Zara Bianchi. The afternoon passed quietly at home. The evening passed quietly at home. The night passed quietly at home.

> quit
```
