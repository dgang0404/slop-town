# Seed 42, a large town: a first day, played live

**Written after playing — summary and findings, not game output.**

The first printout of a big town ([big-town plan, step 5](../plans/big-town.md)), at version 260. `-town large` on seed 42 made a town of 159 people. It has Honeysuckle Row and four side streets, the bakery and fourteen other places of business. It runs the base game with no mod, on easy and in the tidy layout. It was played live: each command was chosen after reading the game's last answer, as fast as the game took them, with no aim of winning.

**What happened.**
- **Morning.** The player, Oskar Novak, starts on the street by the bakery at 7:00. The museum is closed until 10, so they walk to the café instead. The walk goes down Honeysuckle Row, across a junction and along a side street. Two of the café's three waiters are there.
  - Clara Reyes is "All right."
  - Bartholomew Okafor overheard the player check in on Clara and says so.
- **The side street.** Back outside, the player finds their own front door is on this street (the Novak door). They wait there for the museum to open. Neighbours pass on their way to work, and Anouk Sato stops to say "Good to see you again."
- **The museum.** At 10:43 the player walks to the museum. Four curators are on shift and nobody is visiting. One of them, Saffron Johansson, has seen nothing worth telling.
- **Evening and night.** The player goes home, waits until evening and sleeps.
- **The next morning.** The journal and the book look back: a quiet day.

**What works.**
- **Streets and walking.** Side streets and junctions work: the walk to the café crosses from the main street onto Hollyhock Lane.
- **Shops and staff.** Several people work each job: three waiters, four curators, newsagents, carpenters and blacksmiths on their way to work, and shop assistants at the bakery.
- **Opening hours.** Shops open and close on time. The museum is closed at 7:00 and open at 10:43.
- **Talk.** Townsfolk remember what they overheard and pass it on.
- **The day's rhythm.** Neighbours greet the player and the town sleeps.
- **Speed.** Waiting nine game hours took about a minute of real time, and the night about two and a half minutes. Most of that is saving each minute. Both are far faster than real time.

**What to fix next** (found playing this):
1. **Waits stop constantly.** In a town this busy someone passes every few minutes, and each one ends a wait ("You stop waiting. Kenji Moreau passes close by."). It took fifteen `wait 60`s to get from 8:00 to 10:43.
2. **Walks are told square by square.** Every door and every passer-by gets a line, so the first walk to the café runs to 60 lines.
3. **The street isn't named.** "You are on the street" doesn't say which street.
4. **Door names could repeat across streets.** House numbers now repeat on each street, so two homes of the same family at the same number on different streets would both be "the Rossi door at number 4". It doesn't happen in this town, but it can.
5. **The journal is long-winded too.** It lists every egg in the coop and every step of a walk. It also slips into the second person once ("You'd like some company.").
6. **Two small repeats.** Someone in the bakery doorway is also listed among those inside the bakery. The day's story says the morning "passed quietly on the street" though it was spent in the café and the museum.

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

You are on the street.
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
You are on the street.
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

> What can I do here?
Available actions
  go north // walk one square north
  go south // walk one square south
  go west // walk one square west
  go home // walk back to where you live
  go into the bakery // walk there, opening doors on the way
  walk to the clerk // walk over there
  examine the clerk // take a closer look
  examine the painted door // take a closer look
  open the painted door // open it
  knock on the painted door // knock and see who answers
  walk to the hamburger egg // walk over there
  examine the hamburger egg // take a closer look
  walk to the ham egg // walk over there
  examine the ham egg // take a closer look
  walk to the pork chop egg // walk over there
  examine the pork chop egg // take a closer look
  walk to the lamb chop egg // walk over there
  examine the lamb chop egg // take a closer look
  walk to the lamb stew egg // walk over there
  examine the lamb stew egg // take a closer look
  walk to the meatball egg // walk over there
  examine the meatball egg // take a closer look
  walk to the steak egg // walk over there
  examine the steak egg // take a closer look
  walk to the meatloaf egg // walk over there
  examine the meatloaf egg // take a closer look
  walk to the bacon egg // walk over there
  examine the bacon egg // take a closer look
  walk to the sausage egg // walk over there
  examine the sausage egg // take a closer look
  walk to the painted food basket // walk over there
  examine the painted food basket // take a closer look
  walk to the guest // walk over there
  examine the guest // take a closer look
  walk to the laying coop // walk over there
  examine the laying coop // take a closer look
  examine the mint planter // take a closer look
  water the mint planter // water the plant
  walk to the porter // walk over there
  examine the porter // take a closer look
  walk to the carrot // walk over there
  examine the carrot // take a closer look
  examine the street phone // take a closer look
  walk to the Jensen door // walk over there
  examine the Jensen door // take a closer look
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> go into the museum
The museum is closed.

> go into the café

You walk toward the café. The painted door is now open.
  • Inside the bakery: a closed cupboard.
  • Beside you: the porter.
  • You notice Clara Reyes to the south, a familiar face (the waiter at the café).
  • You notice Kofi Jensen to the south, a familiar face (the carpenter at the carpenter's workshop).
  • To the north: the porter.
  • To the southeast: the closed Reyes door at number 2.
  • To the southwest: the closed door of the vet's.
  • You notice the baker to the north, a familiar face.
  • To the southeast: the closed Reyes door at number 4.
  • To the southwest: the closed Mendoza door at number 5.
  • You notice Bartholomew Okafor to the south, a familiar face (the waiter at the café).
  • To the southeast: the closed Bianchi door at number 6.
  • To the southwest: the closed door of number 7.
  • To the southeast: the closed Cohen door at number 8.
  • To the southwest: the closed Kaur door at number 9.
  • You notice Ana Blackwood to the south, a familiar face (the newsagent at the newsagent's).
  • To the southeast: the closed Delacroix door at number 10.
  • To the southwest: the closed door of the sweet shop.
  • You notice Mei Lopez to the south, a familiar face (the newsagent at the newsagent's).
  • You notice Noah Lindqvist to the south, a familiar face (the newsagent at the newsagent's).
  • To the southeast: the closed Lindqvist door at number 12.
  • To the southwest: the closed Adeyemi door at number 13.
  • To the southeast: the closed Farah door at number 14.
  • To the southeast: the closed Bianchi door at number 16.
  • To the southwest: the closed Moreau door at number 15.
  • To the southeast: the closed door of the museum.
  • To the southwest: the closed Lindqvist door at number 17.
  • You notice Ama Brown to the south, a familiar face (the carpenter at the carpenter's workshop).
  • You notice Rosa Wong to the south, a familiar face (the carpenter at the carpenter's workshop).
  • To the southeast: the closed Sato door at number 20 and Rosa Wong.
  • To the southwest: the closed Kaur door at number 19.
  • You notice Ahmed Kim to the southwest, a familiar face (the carpenter at the carpenter's workshop).
  • You notice Grace Garcia to the southeast, a familiar face (the blacksmith at the smithy).
You notice Esther Chowdhury to the south, a familiar face (a shop assistant at the bakery).
  • To the southwest: Clara Reyes.
  • To the south: Ahmed Kim and Grace Garcia.
  • To the southeast: Kofi Jensen and Ama Brown.
  • You notice Tomas Mensah to the southwest, a familiar face (a shop assistant at the bakery).
  • You notice Elena Zielinski to the southeast, a familiar face (the waiter at the café).
  • To the north: Esther Chowdhury.
  • To the southeast: Ahmed Kim.
  • To the southwest: Grace Garcia.
  • Beside you: Tomas Mensah.
  • To the south: Elena Zielinski.
Esther Chowdhury moves farther away.
  • To the north: Tomas Mensah.
  • To the west: Elena Zielinski.
  • To the northeast: Tomas Mensah.
  • To the northwest: the closed door of the café.
  • To the southwest: the closed door of the optician's.
  • To the west: Grace Garcia, Rosa Featherstone, and Elena Zielinski.
  • Familiar face: Rosa Featherstone (the blacksmith at the smithy).
  • To the southwest: the closed Rossi door at number 4.
  • To the northwest: the closed Novak door.
You go into the café.
  • To the east: a shelf.
  • Beside you: Clara Reyes, Bartholomew Okafor, and Elena Zielinski.

> talk to Clara Reyes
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

You ask, “How are you holding up?” Clara Reyes nods. “All right.”
What do you say?
  1. What have you seen around here?
  2. Is there anything I can help you with?
  3. Have you had a chance to talk with anyone lately?
Type “talk to Clara Reyes” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. Clara Reyes replies, “Not right now, thanks.”
What do you say?
  1. What have you seen around here?
  2. Have you had a chance to talk with anyone lately?
  3. What have you heard from other people?
Type “talk to Clara Reyes” for everything you could say.
Enter a number, or type cancel or another command to move on.

> talk to Bartholomew Okafor
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I checked in on Clara Reyes. He said he felt fine.
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The clerk told me he saw you sit down.”
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 6

You ask, “Have you had a chance to talk with anyone lately?” Bartholomew Okafor replies, “I heard you check in on Clara Reyes. He said he felt fine.”
What do you say?
  1. Is there anything I can help you with?
  2. So you heard me check in on Clara Reyes?
  3. I checked in on Clara Reyes. He said he felt fine.
Type “talk to Bartholomew Okafor” for everything you could say.
Enter a number, or type cancel or another command to move on.

> go out

You go out onto the street.
  • To the west: Grace Garcia.

> look
You are on the street.
  • To the north: the closed door of the café.
  • To the south: the closed door of the optician's.
  • To the southwest: the closed Rossi door at number 4.
  • To the northwest: the closed Novak door.
  • To the west: Grace Garcia.
  • Familiar face: Grace Garcia (the blacksmith at the smithy).

? ? ? ? ? ? ? ? ? ? + + #
. . . . a . . . . . . @ .
? ? ? ? ? ? ? ? ? ? + + #

> time
Day 1 of spring, year 1, 7:22 (early morning).

> walk to Grace Garcia

You walk toward Grace Garcia.
  • To the southwest: the closed door of number 6.
  • To the northwest: the closed Osei door at number 5.
  • To the northwest: the closed Tanaka door.
  • To the southwest: the closed Johansson door at number 8.
  • To the northwest: the closed Sato door at number 9.
  • To the southwest: the closed Osei door at number 10.
  • To the southwest: the closed Murphy door at number 12.
  • To the northwest: the closed Farah door at number 11.

> look
You are on the street.
  • To the north: the closed Sato door at number 9.
  • To the northeast: the closed Tanaka door.
  • To the southwest: the closed Murphy door at number 12.
  • To the northwest: the closed Farah door at number 11.
  • To the southeast: the closed Johansson door at number 8.
  • To the south: the closed Osei door at number 10.

? ? ? ? ? ? + + + ? ? ? ?
. . . . . . . @ . . . . .
? ? ? ? ? ? + + + ? ? ? ?

> examine the Tanaka door

You find the Tanaka door closed.

> wait until 10:00
Wait until early morning, morning, noon, afternoon, evening, late evening or night.

> wait until morning

You wait.
You stop waiting. Anouk Sato passes close by. Anouk Sato has a small smile at the corners of their mouth.
  • Familiar face: Anouk Sato (married to Pablo Sato, a woman).

> talk to Anouk Sato
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Bartholomew Okafor told me she heard me check in on Clara Reyes. He said he felt fine.
  6. I checked in on Clara Reyes. He said he felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 1

You say, “Hello.” Anouk Sato nods. “Good to see you again.”
What do you say?
  1. Is there anything I can help you with?
  2. Bartholomew Okafor told me she heard me check in on Clara Reyes. He said he felt fine.
  3. I checked in on Clara Reyes. He said he felt fine.
Type “talk to Anouk Sato” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask if there's anything you can help with. Anouk Sato replies, “Not right now, thanks.”
What do you say?
  1. How are you holding up?
  2. Bartholomew Okafor told me she heard me check in on Clara Reyes. He said he felt fine.
  3. I checked in on Clara Reyes. He said he felt fine.
Type “talk to Anouk Sato” for everything you could say.
Enter a number, or type cancel or another command to move on.

> wait until morning

You wait.
You notice Leopold Yilmaz to the west, a familiar face (the locksmith at the locksmith's).
You stop waiting. Leopold Yilmaz passes close by.
  • To the east: Anouk Sato.

> time
Day 1 of spring, year 1, 7:42 (early morning).

> wait until morning

You wait.
Anouk Sato goes out of sight.
Leopold Yilmaz goes out of sight.
It is morning now.

> wait until morning
It is already morning.

> wait until morning
It is already morning.

> wait until morning
It is already morning.

> time
Day 1 of spring, year 1, 8:00 (morning).

> wait 60

You wait.
You notice Kenji Moreau to the west, a familiar face.
You stop waiting. Pablo Sato passes close by. Kenji Moreau draws closer.
  • Familiar face: Pablo Sato (married to Anouk Sato, a man).

> wait 60

You wait.
You stop waiting. Kenji Moreau passes close by.
  • To the east: Pablo Sato.

> wait 60

You wait.
Pablo Sato goes out of sight.
You notice Alma Rossi to the east, a familiar face (the postmaster at the post office).
You stop waiting. Oluwaseun Farah passes close by. Oluwaseun Farah's eyes have brightened. Alma Rossi moves farther away.
  • You notice Maya Osei to the east, a familiar face (the tailor at the tailor's).
  • You notice Bartholomew Farah to the west, a familiar face (the librarian at the library).
  • Kenji Moreau goes out of sight.
  • Familiar face: Oluwaseun Farah (Arjun Farah's child).

> time
Day 1 of spring, year 1, 8:38 (morning).

> wait 60

You stop waiting. Maya Osei passes close by.
  • Beside you: Oluwaseun Farah.
  • Bartholomew Farah draws closer.
  • Alma Rossi goes out of sight.

> wait 60

You wait.
You notice Sven Achterberg to the west, a familiar face (the postmaster at the post office).
You notice Aisha Mendoza to the east, a familiar face (the librarian at the library).
You notice Thaddeus Zielinski to the east, a familiar face (the librarian at the library).
  • Bartholomew Farah goes out of sight.
You stop waiting. Sven Achterberg passes close by.
  • To the east: Oluwaseun Farah.
  • Aisha Mendoza draws closer.
  • To the west: Maya Osei.
  • Thaddeus Zielinski draws closer.

> wait 60

You stop waiting. Aisha Mendoza passes close by. Maya Osei moves farther away. Thaddeus Zielinski draws closer.
  • Beside you: Sven Achterberg.
  • You notice Clara Morales to the east, a familiar face (the tailor at the tailor's).
  • Oluwaseun Farah goes out of sight.

> wait 60

You stop waiting. Amara Osei passes close by.
  • Beside you: Aisha Mendoza.
  • Maya Osei moves farther away.
  • Thaddeus Zielinski draws closer.
  • To the east: Sven Achterberg.
  • Clara Morales draws closer.
  • Familiar face: Amara Osei (the tailor at the tailor's).

> wait 60

You wait.
Anouk Sato comes back into view, to the east.
  • Maya Osei goes out of sight.
You stop waiting. Clara Morales passes close by. Anouk Sato draws closer.
  • To the west: Amara Osei, Aisha Mendoza, and Thaddeus Zielinski.
  • Sven Achterberg moves farther away.

> wait 60

You wait.
You stop waiting. Anouk Sato passes close by.
  • You notice Ingrid Delacroix to the east, a familiar face (the optician at the optician's).
  • Amara Osei moves farther away.
  • Thaddeus Zielinski moves farther away.
  • To the west: Clara Morales.
  • Aisha Mendoza goes out of sight.
  • Sven Achterberg goes out of sight.

> wait 60

You wait.
Thaddeus Zielinski goes out of sight.
You notice Leah Murphy to the east, a familiar face (the librarian at the library).
  • Anouk Sato goes out of sight.
  • Ingrid Delacroix goes out of sight.
  • Amara Osei goes out of sight.
You notice Mira Reyes to the east, a familiar face (the tailor at the tailor's).
You stop waiting. Leah Murphy passes close by. Mira Reyes draws closer.
  • Clara Morales goes out of sight.

> wait 60

You wait.
You stop waiting. Mira Reyes passes close by.
  • To the west: Leah Murphy.

> wait 60

You wait.
Leah Murphy goes out of sight.
Mira Reyes goes out of sight.
Oluwaseun Farah comes back into view, to the east. Oluwaseun Farah's eyes have brightened.
You stop waiting. Oluwaseun Farah passes close by.

> wait 60

You wait.
Oluwaseun Farah goes out of sight.
You notice Ruth Dubois to the east, a familiar face (walking out with Maya Osei, a woman).
You hear a knock.
Ruth Dubois goes out of sight.
Kenji Moreau comes back into view, to the east.
You stop waiting. Kenji Moreau passes close by.
  • Pablo Sato comes back into view, to the east.

> wait 60

You wait.
You stop waiting. Pablo Sato passes close by.
  • To the west: Kenji Moreau.

> wait 60

You wait.
Pablo Sato goes out of sight.
Kenji Moreau goes out of sight.
You notice Imani Kowalski to the east, a familiar face (the waiter at the café).
Imani Kowalski goes out of sight.

> time
Day 1 of spring, year 1, 10:43 (morning).

> go into the museum

You walk toward the museum.
  • To the east: Felipe Morales.
  • Familiar face: Felipe Morales (the blacksmith at the smithy).
  • To the southeast: Felipe Morales.
  • To the southwest: Felipe Morales.
  • You notice Julia Achterberg to the north, a familiar face (married to Xiomara Achterberg, a woman).
You notice Mira Osei to the southeast, a familiar face (the blacksmith at the smithy). Julia Achterberg draws closer.
  • To the south: Mira Osei.
You go into the museum.
  • To the east: a counter.
  • Beside you: Saffron Johansson, Luis Moreau, Pablo Okafor, and Oluwaseun Garcia.
  • Familiar faces: Saffron Johansson (the curator at the museum), Luis Moreau (the curator at the museum), Pablo Okafor (the curator at the museum), and Oluwaseun Garcia (the curator at the museum).

> talk to Saffron Johansson
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. I heard a knock.
  6. Bartholomew Okafor told me she heard me check in on Clara Reyes. He said he felt fine.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 3

You ask, “What have you seen around here?” Saffron Johansson shrugs. “Nothing comes to mind.”
What do you say?
  1. Is there anything I can help you with?
  2. I heard a knock.
  3. Bartholomew Okafor told me she heard me check in on Clara Reyes. He said he felt fine.
Type “talk to Saffron Johansson” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 1

You ask if there's anything you can help with. Saffron Johansson replies, “Not right now, thanks. Ask me again another time!”
What do you say?
  1. How are you holding up?
  2. I heard a knock.
  3. Bartholomew Okafor told me she heard me check in on Clara Reyes. He said he felt fine.
Type “talk to Saffron Johansson” for everything you could say.
Enter a number, or type cancel or another command to move on.

> go out

You go out onto the street.
  • To the south: Samuel Garcia.
  • To the southwest: Mei Rossi.
  • Mei Rossi's eyes have brightened.
  • To the north: Julia Achterberg and Dev Moreau.
  • Familiar faces: Samuel Garcia (married to Grace Garcia, a man), Mei Rossi (married to Alma Rossi, a woman), and Dev Moreau.

> go home

You head home.
  • To the south: Mei Rossi.
  • Julia Achterberg draws closer.
  • To the south: Julia Achterberg.
Julia Achterberg moves farther away.
You notice Tomas Abebe to the south, a familiar face (married to Sofia Abebe, a trans woman).
  • To the north: the baker and the porter.
  • Tomas Abebe moves farther away.
You notice Elena Achterberg to the north, a familiar face (Xiomara Achterberg's child).
  • You notice Fatima Rossi to the south, a familiar face (Mei Rossi's child).
  • To the northwest: the clerk (at the table) and the guest (at the table).
  • Elena Achterberg draws closer.
You notice Aisha Mensah to the south, a familiar face (the newsagent at the newsagent's).
  • Beside you: Elena Achterberg.
  • To the south: Elena Achterberg.
  • You notice Daniel Reyes to the south, a familiar face (the newsagent at the newsagent's).
  • In the bakery doorway: Dev Moreau.
  • Inside the bakery: a bakery phone, a prep bench, Esther Chowdhury, Dev Moreau, and Tomas Mensah.
  • Elena Achterberg moves farther away.
You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> story
The day so far: The morning passed quietly on the street.

> time
Day 1 of spring, year 1, 11:09 (around noon).

> wait until late evening

You wait.
It is late evening now.

> time
Day 1 of spring, year 1, 20:00 (late evening).

> sleep

You head to bed.
You see the bed in your bedroom.
You are in your bedroom.
  • To the southeast: the lamp.
You lie down and go to sleep.
Looking back on the day: The morning passed quietly on the street. The afternoon passed quietly at home.
You wake up.

> time
Day 2 of spring, year 1, 4:05 (night).

> journal
My journal

Chapter 1 — Day 1 of spring, year 1 · The visit begins

“The fool doth think he is wise, but the wise man knows himself to be a fool.” — As You Like It, Act 5, Scene 1
I was on the street. I walked toward the café. I saw the clerk sitting at the table to the southwest. I saw an open painted door to the northeast. I saw 17 hamburger eggs in the laying coop. I saw 18 ham eggs in the laying coop. I saw eleven pork chop eggs in the laying coop. I saw 23 lamb chop eggs in the laying coop. I saw 26 lamb stew eggs in the laying coop. I saw ten meatball eggs in the laying coop. I saw 17 steak eggs in the laying coop. I saw ten meatloaf eggs in the laying coop. I saw 19 bacon eggs in the laying coop. I saw ten sausage eggs in the laying coop. I saw an open painted food basket to the south. I saw the guest sitting at the table to the southwest. I saw an open laying coop to the south. I saw a dry mint planter to the northwest. I saw a closed cupboard inside the bakery. I saw the porter here. I saw a carrot in the painted food basket. I saw a street phone here. I saw Clara Reyes to the south. I saw Kofi Jensen to the south. I saw the closed Jensen door to the southwest.
I walked toward the café. I saw the closed Reyes door at number 2 to the southeast.
I walked toward the café. I saw the closed door of the vet's to the southwest. I saw the baker to the north. I saw the closed Reyes door at number 4 to the southeast.
I walked toward the café. I heard the baker check in on the porter. She said she felt fine. I heard “after closing.” I don't know who spoke. I saw the closed Mendoza door at number 5 to the southwest. I saw Bartholomew Okafor to the south. I saw the closed Bianchi door at number 6 to the southeast.
I walked toward the café. I saw the closed door of number 7 to the southwest. I saw the closed Cohen door at number 8 to the southeast.
I walked toward the café. I saw the closed Kaur door at number 9 to the southwest. I saw Ana Blackwood to the south. I saw the closed Delacroix door at number 10 to the southeast.
I walked toward the café. I saw the closed door of the sweet shop to the southwest. I saw Mei Lopez to the south. I saw Noah Lindqvist to the south. I saw the closed Lindqvist door at number 12 to the southeast.
I walked toward the café. I saw the closed Adeyemi door at number 13 to the southwest. I saw the closed Farah door at number 14 to the southeast.
I walked toward the café. I saw the closed Bianchi door at number 16 to the southeast. I saw the closed Moreau door at number 15 to the southwest.
I walked toward the café. I saw the closed door of the museum to the southeast. I saw the closed Lindqvist door at number 17 to the southwest. I saw Ama Brown to the south. I saw Rosa Wong to the south.
I walked toward the café. I saw the closed Sato door at number 20 to the southeast. I saw the closed Kaur door at number 19 to the southwest. I saw Ahmed Kim to the southwest. I saw Grace Garcia to the southeast.
I walked toward the café. I saw Esther Chowdhury to the south. I saw Tomas Mensah to the southwest. I saw Elena Zielinski to the southeast.
I walked toward the café.
I walked toward the café.
I walked toward the café.
I walked toward the café. I saw the closed door of the café to the northwest. I saw the closed door of the optician's to the southwest. I saw Rosa Featherstone to the west.
I walked toward the café. I saw the closed Rossi door at number 4 to the southwest. I saw the closed Novak door to the northwest.

Chapter 2 — A familiar town

I was in the café. I went into the café. I saw a shelf to the east.
I asked Clara Reyes, “How are you holding up?” Clara Reyes replied, “All right.”
I asked Clara Reyes, “Is there anything I can help you with?” Clara Reyes replied, “Not right now, thanks.”
I asked Bartholomew Okafor, “Have you had a chance to talk with anyone lately?” Bartholomew Okafor replied, “I heard you check in on Clara Reyes. He said he felt fine.”
I was on the street. I went out onto the street.
I walked toward Grace Garcia. I saw the closed door of number 6 to the southwest. I saw the closed Osei door at number 5 to the northwest.
I saw the closed Tanaka door to the northwest. I saw the closed Johansson door at number 8 to the southwest.
I saw the closed Sato door at number 9 to the northwest. I saw the closed Osei door at number 10 to the southwest.
I lost sight of my destination. I saw the closed Murphy door at number 12 to the southwest. I saw the closed Farah door at number 11 to the northwest.
I found the Tanaka door closed.
I waited a while.
I saw Anouk Sato here.
I said to Anouk Sato, “Hello.” Anouk Sato replied, “Good to see you again.”
I asked Anouk Sato, “Is there anything I can help you with?” Anouk Sato replied, “Not right now, thanks.”
I waited a while.
I saw Leopold Yilmaz to the west.
I waited a while.
I saw Kenji Moreau to the west.
I waited.
I saw Pablo Sato here.
I waited a while.
I saw Alma Rossi to the east.
I waited.
I saw Oluwaseun Farah to the west. I saw Maya Osei to the east. I saw Bartholomew Farah to the west.
I waited.
I saw Sven Achterberg to the west.
I saw Aisha Mendoza to the east.
I saw Thaddeus Zielinski to the east.
I waited a while.
I saw Clara Morales to the east.
I saw Amara Osei here.
I waited a while.
I saw Ingrid Delacroix to the east.
I waited.
I saw Leah Murphy to the east.
I waited a while.
I saw Mira Reyes to the east.
I waited a while.
I saw Ruth Dubois to the east.
I waited a while.
I heard a knock.
I waited a while.
I saw Imani Kowalski to the east.
I waited a while.
I walked toward the museum.
I walked toward the museum.
I walked toward the museum.
I walked toward the museum.
I walked toward the museum.
I walked toward the museum. I saw Felipe Morales to the east.
I walked toward the museum.
I walked toward the museum. I saw Julia Achterberg to the north.
I walked toward the museum. I saw Mira Osei to the southeast.
I walked toward the museum.
I was in the museum. I went into the museum. I saw a counter to the east. I saw Saffron Johansson here. I saw Luis Moreau here. I saw Pablo Okafor here. I saw Oluwaseun Garcia here.
I asked Saffron Johansson, “What have you seen around here?” Saffron Johansson replied, “Nothing comes to mind.”
I asked Saffron Johansson, “Is there anything I can help you with?” Saffron Johansson replied, “Not right now, thanks. Ask me again another time!”
I was on the street. I went out onto the street. I saw Samuel Garcia to the south. I saw Mei Rossi to the southwest. I saw Dev Moreau to the north.
I headed home.
I headed home.
I headed home.
I headed home. I saw Tomas Abebe to the south.
I headed home.
I headed home.
I headed home. I heard the baker check in on the porter. She said she felt fine. I heard “after closing.” I don't know who spoke. I saw Elena Achterberg to the north. I saw Fatima Rossi to the south.
I headed home.
I headed home. I saw Aisha Mensah to the south.
I headed home. I saw Daniel Reyes to the south.
I headed home. I saw a bakery phone inside the bakery. I saw a prep bench inside the bakery.
I was in my living room. I headed home to my house. I saw the picture to the south. I saw the armchair to the southeast. I saw the closed pantry to the south. I saw the closed wardrobe in my bedroom.
I waited a while.
You'd like some company.
I waited a while.
I headed to bed.
I headed to bed. I saw the bed in my bedroom.
I was in my bedroom. I headed to bed. I saw the lamp to the southeast.
I headed to bed.
I headed to bed.
I lay down and went to sleep.
I waited a while.
Looking back on the day: The morning passed quietly on the street. The afternoon passed quietly at home. The night passed quietly at home.

Chapter 3 — Day 2 of spring, year 1

“There is nothing either good or bad, but thinking makes it so.” — Hamlet, Act 2, Scene 2
I waited a while.

> book
The Book of a Life
A neighbour's days in a large town of 159 on Honeysuckle Row, after As You Like It.

Chapter 1 — A familiar town
“All the world's a stage, and all the men and women merely players.” — As You Like It, Act 2, Scene 7

Day 1 of spring, year 1
The morning passed quietly on the street. The afternoon passed quietly at home. The night passed quietly at home.

> quit
```
