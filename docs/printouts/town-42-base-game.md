# Seed 42, Honeysuckle Row: the base game alone, in a large town

**Written after playing — summary and spoilers, not game output.**

The base game, with no mod, in a large town of 159 people: the town's routines, errands, talk and hobbies, and the narrator telling the player's story. Nobody dies. **Played again live on 13 December 2026**, when new games became large towns (the owner's decision: real games have 150 people or more). Before, this printout was the seed-42 village of 10.

On the first morning the player, Oskar Novak, greets the porter, looks in the bakery's cupboard and waters the dry mint planter. A shop assistant at the bakery, Hassan Bianchi, takes the egg question in good part ("Odd or not, they're lovely. I could eat one now."). Waiting until noon on Honeysuckle Row, 54 people pass the bakery, told in one line with the list below it. The player walks to the café on Hollyhock Lane, where the waiter Mira Murphy has seen her colleague out and about. Back at the bakery the mint has new leaves by one o'clock. The player harvests a sprig and gives it to the clerk, who passes on that the baker checked in on the porter, who said she was having a hard time. Evening comes with the street still busy, then home, sleep, and the player wakes hungry, takes a bacon egg from the laying coop and eats it.

Three things were fixed while playing it, in the terminal (`cmd/sloptown`), and none changes any other printout:
- **A long wait on a busy street.** It used to give each passer-by a line of their own, about fifty of them before noon. When more than eight people pass during one wait, they're now told in one line, "While you wait, you notice 54 people.", with each person listed once, where the first was noticed. Played live, only that line shows, with "Type “sights 1” for the full list". A printout shows the list.
- **People coming and going.** When more than three people draw closer or move away in one turn, only those coming within about three squares are told. `look` tells the rest.
- **New games.** `town -play` with no size and none of the practice options now makes a large town; `-town bakery` gives the practice bakery as before.

Found while playing, not yet fixed:
- **The story.** At five in the afternoon, "story" says only "The morning passed quietly on the street", after the bakery, the café, talk and the mint. The next day it says "Nothing much has happened today."
- **The laying coop.** One coop on the main street holds 171 eggs in ten kinds for the whole town, so the street lists each kind.
- **Going home.** "You head home." comes twice, the second time as "You head home to your house."
- **The journal** (not shown here) gets a line for every person seen, and a few slips: "I made your way there.", "You give the mint sprig to the clerk.", "I saw the Oluwaseun Farah".

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-base-game.txt](scripts/town-42-base-game.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town large -seed 42 < docs/printouts/scripts/town-42-base-game.txt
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

> what can I do here?
Available actions
  go north // walk one square north
  go south // walk one square south
  go west // walk one square west
  go home // walk back to where you live
  go into the bakery // walk there, opening doors on the way
  practise painting // spend time on one of your interests
  practise music // spend time on one of your interests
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
  call the police station // phone them
  wait // let a little time pass
  rest // sit down and get your breath back
  listen // spend a moment just listening
  search // look around the room for small things

> walk to the porter

You reach the porter. The porter looks up and sees it's you. The painted door is now open.
  • Inside the bakery: a closed cupboard.
  • Beside you: the porter.

> hi porter

You say, “Hi.” The porter replies, “Good to see you again.”

> what's up, porter?

You ask, “What's up?” The porter replies, “Nothing comes to mind.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask if there's anything you can help with. The porter replies, “Not right now, thanks.”
What do you say?
  1. How are you holding up?
  2. Have you had a chance to talk with anyone lately?
  3. Could I lend a hand with the work?
Type “talk to the porter” for everything you could say.
Enter a number, or type cancel or another command to move on.

> go into the bakery

You walk toward the bakery. The porter goes back to work.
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

. ?  # C  .
y aa / @* T
. ?  # .  .
? ?  ? .  .
? ?  ? #  #
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?
? ?  ? ?  ?

> open the cupboard

You open the cupboard. Inside lie a recipe book, a sack of flour, and a spatula.

> go out to the street

You head outside. You reach the bakery doorway.
On the way you notice 2 people.
  • Mei Lopez to the south, a familiar face (an apprentice at the bakery).
  • Xiomara Achterberg to the south, a familiar face (a shop assistant at the bakery).

> water the mint planter

You water the mint planter using its spout.
  • You notice Hassan Bianchi to the south, a familiar face (a shop assistant at the bakery).
Mei Lopez draws closer. Xiomara Achterberg draws closer. Hassan Bianchi draws closer.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil. Mei Lopez draws closer. Xiomara Achterberg draws closer. Hassan Bianchi draws closer.

> tasks
Nobody has asked you for anything.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you.
  • Beside you: Mei Lopez.
  • Xiomara Achterberg draws closer.
  • To the southeast: the closed Reyes door at number 2.
  • Hassan Bianchi draws closer.

> hi clerk

You say, “Hi.” The clerk replies, “Well, look who it is! Good to see you again.”

> talk to the clerk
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
  10. Make up: “The guest told me he saw you sit down.”
  11. Make up: “The baker told me he saw you sit down.”
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 6

You ask what he's heard from other people. The clerk replies, “I haven't heard a firsthand account I can pass on.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 3

You ask if there's anything you can help with. The clerk waves it off. “Not right now, thanks. Ask me again another time!”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Have you had a chance to talk with anyone lately?
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> look
You are on Honeysuckle Row.
  • To the west: the clerk (at the table) and the guest (at the table).
  • In the laying coop: 17 hamburger eggs, 18 ham eggs, eleven pork chop eggs, 23 lamb chop eggs, 26 lamb stew eggs, ten meatball eggs, 17 steak eggs, ten meatloaf eggs, 19 bacon eggs, and ten sausage eggs.
  • To the south: the open painted food basket, the open laying coop, and Hassan Bianchi.
  • To the northwest: the damp mint planter.
  • To the north: the baker, the porter, the street phone, and Xiomara Achterberg.
  • In the painted food basket: the carrot.
  • To the southwest: the closed Jensen door.
  • To the southeast: the closed Reyes door at number 2.
  • Familiar faces: the clerk, the guest, the baker, the porter, Xiomara Achterberg (a shop assistant at the bakery), and Hassan Bianchi (a shop assistant at the bakery).

.  .                 # ? ?
y  aa                ? ? ?
.  Ta                # ? ?
aa @                 # ? ?
+  a                 + ? ?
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

> hi Hassan Bianchi

You say, “Hi.” Hassan Bianchi grins. “Well, look who it is! Good to see you again.”

> talk to Hassan Bianchi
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

> 12

You ask, “Isn't it odd, a cow laying a meatball egg?” Hassan Bianchi replies, “Odd or not, they're lovely. I could eat one now.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?
Type “talk to Hassan Bianchi” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask, “What have you seen around here?” Hassan Bianchi replies, “Nothing comes to mind.”
What do you say?
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Have you had a chance to talk with anyone lately?
Type “talk to Hassan Bianchi” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until noon

You wait.
While you wait, you notice 54 people.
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
  • Oluwaseun Bianchi to the south, a familiar face (the bookseller at the bookshop).
  • Maya Osei to the south, a familiar face (walking out with Ruth Dubois, a woman).
  • Ingrid Kaur to the south, a familiar face.
  • Rahul Chowdhury to the south, a familiar face.
  • Dev Moreau to the south, a familiar face (the optician at the optician's).
  • Ivan Delacroix to the south, a familiar face (the bookseller at the bookshop).
  • Ama Featherstone to the south, a familiar face (Rosa Featherstone's child). Ama Featherstone's eyes have brightened.
  • Pablo Sato to the south, a familiar face (the postmaster at the post office).
  • Kenji Moreau to the south, a familiar face.
  • Mira Reyes to the south, a familiar face (the postmaster at the post office).
  • Oluwaseun Farah to the south, a familiar face (Arjun Farah's child). Oluwaseun Farah's eyes have brightened.
  • Yuki Mendoza to the south, a familiar face (the librarian at the library).
  • Grace Garcia to the south, a familiar face (the postmaster at the post office). Grace Garcia is smiling.
  • Priya Popescu to the south, a familiar face (the tailor at the tailor's).
  • Arjun Yilmaz to the south, a familiar face (the optician at the optician's).
  • Elena Zielinski to the south, a familiar face (the optician at the optician's).
  • Dev Shah to the south, a familiar face.
  • Pablo Nakamura to the south, a familiar face (the postmaster at the post office).
  • Nadia Lindqvist to the south, a familiar face (married to Esther Lindqvist, a nonbinary person).
  • Soraya Reyes to the south, a familiar face (the carpenter at the carpenter's workshop).
  • Wei Bianchi to the south, a familiar face (the waiter at the café).
  • Ruth Dubois to the south, a familiar face (walking out with Maya Osei, a woman).
  • Alma Farah to the south, a familiar face (married to Saffron Farah, a nonbinary person).
  • Zara Bianchi to the south, a familiar face (the curator at the museum).
  • Aisha Mensah to the south, a familiar face (the curator at the museum).
  • Kofi Kaur to the south, a familiar face (the confectioner at the sweet shop).
  • Rahul Lindqvist to the south, a familiar face (the police constable at the police station).
  • Sven Achterberg to the south, a familiar face (the curator at the museum).
  • Kofi Jensen to the south, a familiar face (the confectioner at the sweet shop).
  • Dev Lindqvist to the south, a familiar face (the confectioner at the sweet shop).
  • Xiomara Bianchi to the south, a familiar face (Zara Bianchi's child).
  • Oluwaseun Garcia to the south, a familiar face (the bookseller at the bookshop).
  • Julia Achterberg to the south, a familiar face (the confectioner at the sweet shop).
  • Bartholomew Kim to the south, a familiar face.
  • Kai Farah to the south, a familiar face (the librarian at the library).
  • Thaddeus Zielinski to the south, a familiar face (the optician at the optician's).
  • Ottilie Featherstone to the south, a familiar face (married to Nora Featherstone, a man).
  • Elena Achterberg to the south, a familiar face (Xiomara Achterberg's child).
  • Mira Osei to the south, a familiar face.
  • Samuel Garcia to the south, a familiar face (married to Grace Garcia, a man).
  • Mei Rossi to the south, a familiar face (married to Alma Rossi, a woman). Mei Rossi's eyes have brightened.
  • Ana Blackwood to the south, a familiar face (the librarian at the library).
  • To the north: the baker and the porter.
  • The baker is smiling.
Ama Featherstone's eyes have brightened.
It is around noon now. Bartholomew Kim draws closer.
  • To the south: Pablo Nakamura.
  • Soraya Reyes moves farther away.
  • Ana Blackwood draws closer.

> look
You are on Honeysuckle Row.
  • To the west: the clerk (at the table) and the guest (at the table).
  • In the laying coop: 17 hamburger eggs, 18 ham eggs, eleven pork chop eggs, 23 lamb chop eggs, 26 lamb stew eggs, ten meatball eggs, 17 steak eggs, ten meatloaf eggs, 19 bacon eggs, and ten sausage eggs.
  • To the south: the open painted food basket, the open laying coop, Mira Osei, Samuel Garcia, Mei Rossi, Pablo Nakamura, Soraya Reyes, and Ana Blackwood.
  • To the northwest: the damp mint planter.
  • In the painted food basket: the carrot.
  • To the north: the street phone and Bartholomew Kim.
  • Mei Rossi's eyes have brightened.
  • To the southwest: the closed Jensen door.
  • To the southeast: the closed Reyes door at number 2.
  • Familiar faces: the clerk, the guest, Mira Osei, Samuel Garcia (married to Grace Garcia, a man), Mei Rossi (married to Alma Rossi, a woman), Bartholomew Kim, Pablo Nakamura (the postmaster at the post office), Soraya Reyes (the carpenter at the carpenter's workshop), and Ana Blackwood (the librarian at the library).

.  .                 # ? ?
y  .                 ? ? ?
.  Ta                # ? ?
aa @                 # ? ?
+  .                 + ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  .                 ? ? ?
?  a                 ? ? ?
?  .                 ? ? ?
?  a                 ? ? ?
?  .                 ? ? ?
?  ****************c ? ? ?
?  c*aaaa            ? ? ?

> walk to the mint planter

You walk toward the mint planter.
You notice Tomas Abebe to the south, a familiar face (the confectioner at the sweet shop).
You reach the mint planter.
  • Beside you: the baker and the porter.
  • Inside the bakery: Wei Bianchi, Xiomara Achterberg, Julia Achterberg, Elena Achterberg, Oluwaseun Garcia, and Hassan Bianchi.
  • Bartholomew Kim moves farther away.
  • Pablo Nakamura moves farther away.
  • Tomas Abebe moves farther away.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil. Bartholomew Kim moves farther away. Pablo Nakamura moves farther away.
  • In the bakery doorway: Elena Achterberg.
  • Ana Blackwood draws closer.

> go into the café

You walk toward the café.
On the way you notice 6 people.
  • Fatima Rossi to the south, a familiar face (Mei Rossi's child).
  • Daniel Reyes to the south, a familiar face (the newsagent at the newsagent's).
  • Kai Sato to the south, a familiar face.
  • Felipe Johansson to the southwest, a familiar face.
  • Leopold Yilmaz to the south, a familiar face (the newsagent at the newsagent's).
  • Lucia Thistlewood to the northeast, a familiar face (walking out with Mei Lopez, a woman).
  • Familiar face: Malik Kim (Kwame Kim's child).
You go into the café.
  • To the east: a shelf.
  • Beside you: Mira Murphy and Emeka Nakamura.
  • Familiar faces: Mira Murphy (the waiter at the café) and Emeka Nakamura (the waiter at the café).

> look
You are in the café.
  • To the east: the shelf.
  • Beside you: Mira Murphy and Emeka Nakamura.
  • Familiar faces: Mira Murphy (the waiter at the café) and Emeka Nakamura (the waiter at the café).

? #   # ? ?
# @aa * . #
# .   . . #
? #   # # ?

> hi Mira Murphy

You say, “Hi.” Mira Murphy replies, “Good to see you again.”

> talk to Mira Murphy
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

> 4

You ask if there's anything you can help with. Mira Murphy smiles. “Not right now, thanks.”
What do you say?
  1. How are you holding up?
  2. What have you seen around here?
  3. Have you had a chance to talk with anyone lately?
Type “talk to Mira Murphy” for everything you could say.
Enter a number, or type cancel or another command to move on.

> 2

You ask, “What have you seen around here?” Mira Murphy replies, “I saw Emeka Nakamura out and about.”
What do you say?
  1. How are you holding up?
  2. You saw Emeka Nakamura out and about?
  3. Have you had a chance to talk with anyone lately?
Type “talk to Mira Murphy” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> go out to the street

You go out onto the street.

> wait until afternoon

You wait.
While you wait, you notice 17 people.
  • Mateo Farah to the west, a familiar face (Arjun Farah's child).
  • Nadia Adeyemi to the east, a familiar face (walking out with Mira Murphy, a woman).
  • Zara Reyes to the west, a familiar face (the locksmith at the locksmith's).
  • Marcus Kaur to the east, a familiar face (the tailor at the tailor's).
  • Diego Novak to the west, a familiar face (the tailor at the tailor's).
  • Felipe Johansson comes back into view, to the east.
  • Tomas Mensah to the west, a familiar face (the blacksmith at the smithy).
  • Malik Kim comes back into view, to the east.
  • Ahmed Kim to the west, a familiar face (the librarian at the library).
  • Anya Rossi to the west, a familiar face (Mei Rossi's child). Anya Rossi has a small smile at the corners of their mouth.
  • Rahul Farah to the west, a familiar face (Arjun Farah's child).
  • Lina Rossi to the east, a familiar face (the police constable at the police station).
  • Rosa Achterberg to the east, a familiar face (the librarian at the library).
  • Mei Rossi comes back into view, to the east. Mei Rossi's eyes have brightened.
  • Ana Blackwood comes back into view, to the west.
  • Fatima Rossi comes back into view, to the east.
  • Oluwaseun Tanaka to the west, a familiar face (the confectioner at the sweet shop).
It is afternoon now. Oluwaseun Tanaka moves farther away.

> time
Day 1 of spring, year 1, 13:00 (afternoon).

> travel to the bakery

You make your way there.
  • Familiar faces: Ahmed Featherstone (Rosa Featherstone's child) and Lucia Reyes (Clara Reyes's child).
On the way you notice 4 people.
  • Noah Lindqvist to the north, a familiar face.
  • Wei Kowalski to the southeast, a familiar face (the locksmith at the locksmith's).
  • Kai Lindqvist to the south, a familiar face (Dev Lindqvist's child).
  • Mira Bianchi to the south, a familiar face (walking out with Xiomara Popescu, a man).
  • To the south: Mei Rossi.
  • Mei Rossi's eyes have brightened.
You notice Ahmed Thistlewood inside the bakery, a familiar face (married to Wei Thistlewood, a trans man).
  • To the south: Anya Rossi.
On the way you notice 2 people.
  • Hassan Featherstone inside the bakery, a familiar face (Nora Featherstone's child).
  • Luis Moreau inside the bakery, a familiar face (the waiter at the café).

> walk to the mint planter
You are already within reach of the mint planter.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.
  • Noah Lindqvist goes out of sight.
  • Omar Kowalski goes out of sight.

> wait an hour

You wait.
While you wait, you notice 29 people.
  • Oluwaseun Bianchi comes back into view, to the south.
  • Ingrid Delacroix inside the bakery, a familiar face (an apprentice at the bakery).
  • Kai Farah comes back into view, to the south.
  • Isolde Reyes to the south, a familiar face (Clara Reyes's child).
  • Maya Featherstone to the south, a familiar face (Nora Featherstone's child).
  • Isolde Adeyemi to the south, a familiar face (married to Wren Adeyemi, a nonbinary person).
  • Lina Rossi comes back into view, to the south.
  • Ruth Reyes comes back into view, to the south.
  • Oluwaseun Garcia comes back into view, to the south.
  • Soraya Reyes comes back into view, to the south.
  • Dev Moreau comes back into view, to the south.
  • Elena Zielinski comes back into view, to the south.
  • Anya Sato to the south, a familiar face (Anouk Sato's child).
  • Anouk Lindqvist to the south, a familiar face (Dev Lindqvist's child).
  • Saffron Farah to the south, a familiar face (married to Alma Farah, a trans man).
  • Julia Achterberg comes back into view, to the south.
  • Thaddeus Zielinski comes back into view, to the south.
  • Ivan Delacroix comes back into view, to the south.
  • Mira Reyes comes back into view, to the south.
  • Grace Garcia comes back into view, to the south.
  • Yuki Mendoza comes back into view, to the south.
  • Priya Popescu comes back into view, to the south.
  • Ivan Garcia to the south, a familiar face (the waiter at the café).
  • Marcus Sato to the south, a familiar face (Anouk Sato's child).
  • Sven Achterberg comes back into view, to the south.
  • Zara Bianchi comes back into view, to the south.
  • Maya Kaur to the south, a familiar face (married to Marcus Kaur, a trans woman).
  • Rahul Lindqvist comes back into view, to the south.
  • Oskar Haddad to the south, a familiar face.
  • Inside the bakery: the baker, the porter, Julia Achterberg, Oluwaseun Bianchi, Maya Featherstone, Oluwaseun Garcia, and Ivan Garcia.
  • Isolde Reyes goes out of sight.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil. Rahul Lindqvist draws closer.

> harvest the mint planter

You harvest a mint sprig from the mint planter. The mint planter is now cut back to short stems. Rahul Lindqvist draws closer.
  • You notice Oluwaseun Abebe to the south, a familiar face (Tomas Abebe's child).
  • Maya Kaur draws closer.

> walk to the clerk

You walk toward the clerk.
You reach the clerk. The clerk looks up and sees it's you. Oskar Haddad draws closer.
  • To the north: Rahul Lindqvist and Maya Kaur.
  • Oluwaseun Abebe draws closer.

> give the mint sprig to the clerk

You give the mint sprig to the clerk. Oskar Haddad draws closer. Oluwaseun Abebe draws closer. Maya Kaur moves farther away.
  • Rahul Lindqvist goes out of sight.

> tasks
Nobody has asked you for anything.

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Mira Murphy told me they saw Emeka Nakamura out and about.
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The guest told me he saw you sit down.”
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 3

You ask, “What have you seen around here?” The clerk replies, “I heard the baker check in on the porter. She said she was having a hard time.”
What do you say?
  1. Is there anything I can help you with?
  2. So you heard the baker check in on the porter?
  3. Mira Murphy told me they saw Emeka Nakamura out and about.
Type “talk to the clerk” for everything you could say.
Enter a number, or type cancel or another command to move on.

> cancel
Cancelled.

> wait until evening

You wait.
While you wait, you notice 52 people.
  • Saffron Johansson to the south, a familiar face.
  • Wei Zielinski to the south, a familiar face (Tomas Zielinski's child).
  • Isolde Farah to the south, a familiar face (Alma Farah's child).
  • Rahul Lindqvist comes back into view, to the north.
  • Clara Reyes to the south, a familiar face (married to Soraya Reyes, a trans woman).
  • Maya Kaur comes back into view, to the north.
  • Kofi Kaur comes back into view, to the south.
  • Kofi Jensen comes back into view, to the south.
  • Alma Rossi to the south, a familiar face (married to Mei Rossi, a man).
  • Felipe Morales to the south, a familiar face (the carpenter at the carpenter's workshop).
  • Sofia Abebe to the south, a familiar face (the locksmith at the locksmith's).
  • Mira Sato to the south, a familiar face (Anouk Sato's child).
  • Arjun Farah to the south, a familiar face (married to Thaddeus Farah, a nonbinary person).
  • Oskar Haddad comes back into view, to the north.
  • Lina Rossi comes back into view, to the south.
  • Leila Garcia to the south, a familiar face (Oluwaseun Garcia's child).
  • Oluwaseun Abebe comes back into view, to the north.
  • Lucia Kowalski to the south, a familiar face (married to Omar Kowalski, a man).
  • Maya Featherstone comes back into view, to the north.
  • Saffron Castillo to the south, a familiar face (married to Maya Castillo, a trans man).
  • Wei Thistlewood to the south, a familiar face (the blacksmith at the smithy).
  • Pablo Nakamura comes back into view, to the south.
  • Esther Lindqvist comes back into view, to the south.
  • Tomas Abebe comes back into view, to the south.
  • Fatima Rossi comes back into view, to the south.
  • Wei Bianchi comes back into view, to the south.
  • Aisha Featherstone to the south, a familiar face (married to Rosa Featherstone, a man).
  • Ruth Reyes comes back into view, to the south.
  • Julia Achterberg comes back into view, to the north.
  • Malik Johansson to the south, a familiar face.
  • Oluwaseun Bianchi comes back into view, to the north.
  • Emeka Delacroix to the south, a familiar face (the police constable at the police station).
  • Oluwaseun Garcia comes back into view, to the north.
  • Wren Adeyemi to the south, a familiar face (married to Isolde Adeyemi, a nonbinary person).
  • Ivan Garcia comes back into view, to the north.
  • Thaddeus Zielinski comes back into view, to the south.
  • Nadia Garcia to the south, a familiar face (Oluwaseun Garcia's child).
  • Isolde Lindqvist to the south, a familiar face (Nadia Lindqvist's child).
  • Leah Murphy to the south, a familiar face.
  • Kwame Featherstone to the south, a familiar face (Rosa Featherstone's child).
  • Sara Bianchi to the south, a familiar face (Wei Bianchi's child).
  • Pablo Sato comes back into view, to the south.
  • Mei Haddad to the south, a familiar face.
  • Rosa Lindqvist comes back into view, to the south.
  • Lucia Reyes comes back into view, to the south.
  • Maya Castillo to the south, a familiar face (married to Saffron Castillo, a trans woman). Maya Castillo's lips are pressed thin.
  • Malik Castillo to the south, a familiar face.
  • Ottilie Lopez to the south, a familiar face.
  • Luis Moreau comes back into view, to the south.
  • Diego Farah comes back into view, to the south.
  • Aisha Mensah comes back into view, to the south.
  • Noah Bianchi comes back into view, to the south.
  • To the north: the baker and the porter.
It is evening now.
  • To the south: Malik Castillo, Sara Bianchi, Pablo Nakamura, and Mei Haddad.
  • Lucia Reyes moves farther away.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: The morning passed quietly on the street.

> wait until late evening

You wait.
  • To the north: the baker and the porter.
While you wait, you notice 37 people.
  • Arjun Yilmaz comes back into view, to the south.
  • Zara Reyes comes back into view, to the south.
  • Esther Lindqvist comes back into view, to the north.
  • Lina Rossi comes back into view, to the south.
  • Samuel Rossi to the south, a familiar face (the postmaster at the post office).
  • Marcus Kaur comes back into view, to the south.
  • Wei Bianchi comes back into view, to the north.
  • Samuel Garcia comes back into view, to the south.
  • Soraya Reyes comes back into view, to the south.
  • Dev Moreau comes back into view, to the south.
  • Ahmed Kim comes back into view, to the south.
  • Wei Thistlewood comes back into view, to the north.
  • Malik Johansson comes back into view, to the south.
  • Dev Lindqvist comes back into view, to the south.
  • Nadia Garcia comes back into view, to the north.
  • Oluwaseun Tanaka comes back into view, to the south.
  • Luis Moreau comes back into view, to the north.
  • Ottilie Lopez comes back into view, to the north.
  • Ingrid Delacroix comes back into view, to the north.
  • Daniel Reyes comes back into view, to the south.
  • Leopold Yilmaz comes back into view, to the south.
  • Hana Osei to the south, a familiar face (the newsagent at the newsagent's).
  • Omar Kowalski comes back into view, to the south.
  • Isolde Reyes comes back into view, to the south.
  • Sara Bianchi comes back into view, to the south.
  • Thaddeus Zielinski comes back into view, to the south.
  • Ruth Reyes comes back into view, to the south.
  • Bartholomew Farah to the south, a familiar face (the blacksmith at the smithy).
  • Sofia Abebe comes back into view, to the south.
  • Rahul Lindqvist comes back into view, to the south.
  • Ravi Zielinski to the south, a familiar face (the schoolteacher at the school).
  • Isolde Adeyemi comes back into view, to the south.
  • Diego Farah comes back into view, to the north.
  • Kwame Kim comes back into view, to the south.
  • Kai Lindqvist comes back into view, to the south.
  • Anouk Sato to the south, a familiar face (the blacksmith at the smithy).
  • Mira Sato comes back into view, to the south.
It is late evening now. The mint planter is now putting out new leaves.

> go home

You head home.
You head home to your house. You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

> look
You are in your living room.
  • To the south: the picture and the closed pantry.
  • To the southeast: the armchair.
  • You see the closed wardrobe in your bedroom.

@ . . . C
. . # ? ?
* * # ? ?
C . ? ? ?

> sleep

You head to bed.
You are in your bedroom.
You lie down and go to sleep.
Looking back on the day: The morning passed quietly on the street. The evening passed quietly on the street.
You wake up. You slept well.

> time
Day 2 of spring, year 1, 4:08 (night).

> wait until morning

You wait.
It is morning now.

> go out

You go out onto the street.
  • To the south: the guest and Leila Garcia.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: Kai Sato, Xiomara Achterberg, Isolde Farah, Fatima Garcia, and Hassan Bianchi.
  • Leila Garcia's eyes have brightened.
  • Fatima Garcia is smiling.
  • Hassan Bianchi's eyes have brightened.

> look
You are on Honeysuckle Row.
You're hungry.
  • Inside the bakery: the bakery phone, the prep bench, Kai Sato, Xiomara Achterberg, Isolde Farah, Fatima Garcia, and Hassan Bianchi.
  • To the east: the open painted door.
  • In the laying coop: 17 hamburger eggs, 18 ham eggs, eleven pork chop eggs, 23 lamb chop eggs, 26 lamb stew eggs, ten meatball eggs, 17 steak eggs, ten meatloaf eggs, 19 bacon eggs, and ten sausage eggs.
  • To the south: the open painted food basket, the guest, the open laying coop, the street phone, and Leila Garcia.
  • To the west: the mint planter with new leaves.
  • In the bakery doorway: the baker and the porter.
  • In the painted food basket: the carrot.
  • To the southwest: the closed Jensen door.
  • Leila Garcia's eyes have brightened.
  • Fatima Garcia is smiling.
  • Hassan Bianchi's eyes have brightened.
  • Familiar faces: the guest, the baker, the porter, Kai Sato, Xiomara Achterberg (a shop assistant at the bakery), Isolde Farah (Alma Farah's child), Leila Garcia (Oluwaseun Garcia's child), Fatima Garcia (Oluwaseun Garcia's child), and Hassan Bianchi (a shop assistant at the bakery).

. .                 #   ?      .
Y @                 /aa *aaaaa T
. T                 #   ?      .
. .                 ?   ?      ?
+ .                 ?   ?      ?
? a                 ?   ?      ?
? .                 ?   ?      ?
? .                 ?   ?      ?
? .                 ?   ?      ?
? .                 ?   ?      ?
? .                 ?   ?      ?
? .                 ?   ?      ?
? .                 ?   ?      ?
? .                 ?   ?      ?
? ****************c ?   ?      ?
? c*a               ?   ?      ?

> walk to the laying coop

You walk toward the laying coop.
You notice Ama Brown to the south, a familiar face (the postmaster at the post office).
You reach the laying coop.
  • To the north: Ama Brown and Fatima Garcia.

> take the bacon egg

You take the bacon egg. Ama Brown moves farther away. Fatima Garcia draws closer.

> eat the bacon egg

You crack open the bacon egg and eat the rashers of bacon inside. You hear a knock.
  • Kai Sato comes back into view, to the north.
  • Fatima Garcia draws closer.
  • Ama Brown goes out of sight.

> wait until noon

You wait.
While you wait, you notice 58 people.
  • Ahmed Kim comes back into view, to the southwest. Ahmed Kim has a small smile at the corners of their mouth.
  • Isolde Farah comes back into view, to the north.
  • Felipe Johansson comes back into view, to the southwest.
  • Fatima Cohen comes back into view, to the north.
  • Rahul Lindqvist comes back into view, to the southeast.
  • Xiomara Popescu to the southeast, a familiar face (the newsagent at the newsagent's).
  • Rosa Lindqvist comes back into view, to the north.
  • Isolde Lindqvist comes back into view, to the southeast.
  • Kai Farah comes back into view, to the north.
  • Saffron Farah comes back into view, to the southeast.
  • Oluwaseun Garcia comes back into view, to the southeast.
  • Ottilie Lopez comes back into view, to the southwest.
  • Mira Reyes comes back into view, to the north.
  • Esther Chowdhury to the southwest, a familiar face (the tailor at the tailor's).
  • Yuki Mendoza comes back into view, to the southeast.
  • Thaddeus Zielinski comes back into view, to the southeast.
  • Samuel Garcia comes back into view, to the southeast.
  • Ana Blackwood comes back into view, to the southwest.
  • Sven Patel to the southeast, a familiar face (the tailor at the tailor's).
  • Grace Garcia comes back into view, to the southeast.
  • Priya Popescu comes back into view, to the southeast.
  • Ingrid Kaur comes back into view, to the north.
  • Arjun Yilmaz comes back into view, to the southeast.
  • Anouk Lindqvist comes back into view, to the north.
  • Diego Farah comes back into view, to the southeast.
  • Elena Zielinski comes back into view, to the southeast.
  • Sara Popescu to the southeast, a familiar face (the bookseller at the bookshop).
  • Marcus Kaur comes back into view, to the southeast.
  • Dev Moreau comes back into view, to the north.
  • Ama Featherstone comes back into view, to the southwest.
  • Ruth Torres to the southeast, a familiar face.
  • Ama Brown comes back into view, to the north.
  • Oluwaseun Tanaka comes back into view, to the southwest.
  • Emeka Nakamura comes back into view, to the southwest.
  • Kofi Jensen comes back into view, to the north.
  • Caspian Osei to the southeast, a familiar face (the curator at the museum).
  • Kofi Kaur comes back into view, to the southeast.
  • Clara Reyes comes back into view, to the north.
  • Alma Rossi comes back into view, to the southwest.
  • Xiomara Bianchi comes back into view, to the southeast.
  • Nadia Lindqvist comes back into view, to the southeast.
  • Dev Shah comes back into view, to the southeast.
  • Oskar Haddad comes back into view, to the southeast.
  • Ahmed Featherstone comes back into view, to the southwest.
  • Pablo Okafor to the southeast, a familiar face (the schoolteacher at the school).
  • Mei Rossi comes back into view, to the southwest. Mei Rossi's eyes have brightened.
  • Maya Castillo comes back into view, to the southwest.
  • Sven Achterberg comes back into view, to the southwest.
  • Alma Farah comes back into view, to the southeast.
  • Sara Bianchi comes back into view, to the north.
  • Jonas Garcia to the southwest, a familiar face (the blacksmith at the smithy).
  • Kai Lindqvist comes back into view, to the north.
  • Ottilie Featherstone comes back into view, to the southeast.
  • Hana Osei comes back into view, to the southwest.
  • Rahul Bianchi to the southeast, a familiar face (the carpenter at the carpenter's workshop).
  • Wei Thistlewood comes back into view, to the southwest.
  • Mira Bianchi comes back into view, to the southeast.
  • Ivan Garcia comes back into view, to the southeast.
  • To the north: the baker and the porter.
  • The baker is smiling.
  • To the southwest: the clerk.
It is around noon now.
  • To the north: Mira Bianchi.
  • To the south: Ottilie Featherstone, Hana Osei, and Kai Lindqvist.
  • Dev Shah draws closer.
  • To the southwest: Ivan Garcia.

> story
Nothing much has happened today.
```
