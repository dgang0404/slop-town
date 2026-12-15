# Seed 42, Honeysuckle Row: the base game alone, in a large town

**Written after playing — summary and spoilers, not game output.**

The base game, with no mod, in a large town of 159 people: the town's routines, errands, talk and hobbies, and the narrator telling the player's story. Nobody dies. **Played again live on 13 December 2026**, when new games became large towns (the owner's decision: real games have 150 people or more). Before, this printout was the seed-42 village of 10.

On the first morning the player, Oskar Novak, greets the porter, looks in the bakery's cupboard and waters the dry mint planter. A shop assistant at the bakery, Hassan Bianchi, takes the egg question in good part ("Odd or not, they're lovely. I could eat one now."). On Honeysuckle Row, Oskar notices 54 people while waiting until noon. At the fishmonger's, Aisha Mensah tells him about a hand of poker. Back on the street, he spots Lina Rossi and walks over to say hello. A little later Imani Kowalski passes right beside him. Oskar greets Imani, picks a sprig of mint and gives it to the clerk. The clerk tells him how the porter is doing. Oskar goes home to sleep. In the morning he wakes hungry and eats a bacon egg from the coop.

Three things were fixed while playing it, in the terminal (`cmd/sloptown`), and none changes any other printout:
- **A long wait on a busy street.** It used to give each passer-by a line of their own, about fifty of them before noon. When more than eight people pass during one wait, they're now told in one line, "While you wait, you notice 54 people.", with each person listed once, where the first was noticed. Played live, only that line shows, with "Type “sights 1” for the full list". A printout shows the list.
- **People coming and going.** When more than three people draw closer or move away in one turn, only those coming within about three squares are told. `look` tells the rest.
- **New games.** `town -play` with no size and none of the practice options now makes a large town; `-town bakery` gives the practice bakery as before.

Earlier findings from the first playthrough
- **The story.** At five in the afternoon, "story" says only "The morning passed quietly on the street", after the bakery, the café, talk and the mint. The next day it says "Nothing much has happened today."
- **The laying coop.** One coop on the main street holds 171 eggs in ten kinds for the whole town, so the street lists each kind.
- **Going home.** "You head home." comes twice, the second time as "You head home to your house."
- **The journal** (not shown here) gets a line for every person seen, and a few slips: "I made your way there.", "You give the mint sprig to the clerk.", "I saw the Oluwaseun Farah".

**Recorded again on 13 December 2026** from the same commands, after the menu work was merged ([terminal plan](../plans/terminal.md)): “What can I do here?” now groups what can be done, with the ten kinds of egg folded into “the eggs in the laying coop…”, and a reply no longer repeats “What do you say?” and the hints under its short menu.

**Recorded again on 13 December 2026** from the same commands, after the first supply chain came in ([supply chains](../plans/supply-chains.md)): businesses supply each other, and their helpers and the bakery's hands carry the deliveries down the street. Waiting on Honeysuckle Row, the player sees “Hassan Bianchi carrying a basket of bread” (for the school), “Ivan Delacroix carrying a parcel of books” (for the library) and “Jonas Garcia carrying a box of nails” (for the carpenter). The carriers' walks change a few of who passes.

**Recorded again on 13 December 2026** from the same script. The Going list now includes the sports field. A longer game of cricket changes who passes the bakery later in the day and the following morning. The conversations and the mint errand play out as before.

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026**, after merging the town fixes ([big town](../plans/big-town.md)) with the weather and shops: the story now looks back on a busy morning ("I spoke with the porter…"), "You head home." comes once, and the journal groups passers-by ("I noticed 31 people in passing.") and remembers who was spoken to. Nothing else changed.

**Recorded again on 14 December 2026** from the same commands, after the bread chain came in ([supply chains](../plans/supply-chains.md)): the bakery is supplied too, and on each day a blacksmith from the smithy carries “a box of baking tins” to it. Their walks change a few of who passes. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

**Recorded again on 14 December 2026.** With the new street and field games, Elena Achterberg is inside the bakery when the player looks. The late evening wait brings 32 people into view, and the bedtime account ends with the gift to the clerk.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, so “What can I do here?” shows a note beside each action, and in the tidy layout. The player's commands are in [scripts/town-42-base-game.txt](scripts/town-42-base-game.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town large -seed 42 < docs/printouts/scripts/town-42-base-game.txt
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

> what can I do here?
Available actions
  Going: go north, go south, go west, go home, go into the bakery, go to the field
  People
    walk to, examine: the clerk, the guest, the porter
  Things
    examine, open, knock on: the painted door
    walk to, examine: the painted food basket, the laying coop, the carrot, the Jensen door
    examine, water: the mint planter
    examine: the street phone
    the eggs in the laying coop…
  Your time: practise painting, practise music, wait, rest, listen, search, look for bugs
  Other: call the police station
Type actions all for every command in full, or open a group: actions going, actions people, actions things, actions your time, actions other, actions eggs.

> walk to the porter

You reach the porter. The porter looks up and sees it's you. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips. The painted door is now open.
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
  1. How are you holding up?
  2. Have you had a chance to talk with anyone lately?
  3. Could I lend a hand with the work?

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
? ? ? ?  ?
? ? ? ?  ?
? ? ? ?  ?
? ? ? ?  ?
? ? ? ?  ?
Who's who: 1 the baker and the porter

> open the cupboard

You open the cupboard. Inside lie a recipe book, a sack of flour, and a spatula.

> go out to the street

You head outside. You reach the bakery doorway.
On the way you notice 2 people.
  • Mei Lopez to the south, a familiar face (an apprentice at the bakery).
  • Xiomara Achterberg to the south, a familiar face (a shop assistant at the bakery).

> water the mint planter

You water the mint planter using its spout.
  • You notice Zara Bianchi to the south, a familiar face (the fishmonger at the fishmonger's).
  • You notice Hassan Bianchi to the south, a familiar face (a shop assistant at the bakery).
You notice Aisha Mensah to the south, a familiar face (the fishmonger at the fishmonger's).
You notice Sven Achterberg to the south, a familiar face (the fishmonger at the fishmonger's).

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil.
  • Aisha Mensah goes out of sight.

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
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?

> 3

You ask if there's anything you can help with. The clerk waves it off. “Not right now, thanks. Ask me again another time!”
  1. How are you holding up?
  2. What have you seen around here?
  3. Have you had a chance to talk with anyone lately?

> look
You are on Honeysuckle Row.
The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
  • To the west: the clerk (at the table) and the guest (at the table).
  • In the laying coop: 17 hamburger eggs, 18 ham eggs, eleven pork chop eggs, 23 lamb chop eggs, 26 lamb stew eggs, ten meatball eggs, 17 steak eggs, ten meatloaf eggs, 19 bacon eggs, and ten sausage eggs.
  • To the south: the open painted food basket, the open laying coop, and Hassan Bianchi.
  • To the northwest: the damp mint planter.
  • To the north: the baker, the porter, the street phone, and Xiomara Achterberg.
  • In the painted food basket: the carrot.
  • To the southwest: the closed Jensen door.
  • To the southeast: the closed Reyes door at number 2.
  • Familiar faces: the clerk, the guest, the baker, the porter, Xiomara Achterberg (a shop assistant at the bakery), and Hassan Bianchi (a shop assistant at the bakery).

. .                 # ? ?
y 4                 ? ? ?
. T2                # ? ?
1 @                 # ? ?
+ 3                 + ? ?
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
Who's who: 1 the clerk and the guest, sitting at the table · 2 Xiomara Achterberg · 3 Hassan Bianchi · 4 the baker and the porter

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
  1. How are you holding up?
  2. What have you seen around here?
  3. Is there anything I can help you with?

> 2

You ask, “What have you seen around here?” Hassan Bianchi replies, “Nothing comes to mind.”
  1. How are you holding up?
  2. Is there anything I can help you with?
  3. Have you had a chance to talk with anyone lately?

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
  • Oluwaseun Bianchi to the south, a familiar face (the bookseller at the bookshop). Oluwaseun Bianchi's eyes have brightened.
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
  • Arjun Yilmaz to the south, a familiar face (the optician at the optician's).
  • Elena Zielinski to the south, a familiar face (the optician at the optician's).
  • Dev Shah to the south, a familiar face.
  • Pablo Nakamura to the south, a familiar face (the postmaster at the post office).
  • Nadia Lindqvist to the south, a familiar face (married to Esther Lindqvist, a nonbinary person).
  • Soraya Reyes to the south, a familiar face (the carpenter at the carpenter's workshop).
  • Wei Bianchi to the south, a familiar face (the chandler at the chandler's). Wei Bianchi's eyes have brightened.
  • Ruth Dubois to the south, a familiar face (walking out with Maya Osei, a woman).
  • Alma Farah to the south, a familiar face (married to Saffron Farah, a nonbinary person).
  • Kofi Kaur to the south, a familiar face (the confectioner at the sweet shop).
  • Rahul Lindqvist to the south, a familiar face (the police constable at the police station).
  • Kofi Jensen to the south, a familiar face (the confectioner at the sweet shop).
  • Dev Lindqvist to the south, a familiar face (the confectioner at the sweet shop).
  • Hassan Bianchi comes back into view, to the south.
  • Xiomara Bianchi to the south, a familiar face (Zara Bianchi's child).
  • Oluwaseun Garcia to the south, a familiar face (the bookseller at the bookshop).
  • Julia Achterberg to the south, a familiar face (the confectioner at the sweet shop).
  • Bartholomew Kim to the south, a familiar face.
  • Kai Farah to the south, a familiar face (the librarian at the library).
  • Thaddeus Zielinski to the south, a familiar face (the optician at the optician's).
  • Ottilie Featherstone to the south, a familiar face (married to Nora Featherstone, a man).
  • Elena Achterberg to the south, a familiar face (Xiomara Achterberg's child).
  • Daniel Reyes to the south, a familiar face (the brewer at the brewery).
  • Leopold Yilmaz to the south, a familiar face (the brewer at the brewery).
  • Mira Osei to the south, a familiar face.
  • Priya Popescu to the south, a familiar face (the publican at the pub).
  • Samuel Garcia to the south, a familiar face (married to Grace Garcia, a man).
  • Mei Rossi to the south, a familiar face (married to Alma Rossi, a woman). Mei Rossi's eyes have brightened.
  • Ana Blackwood to the south, a familiar face (the librarian at the library).
  • To the north: the baker and the porter.
  • The baker is smiling.
Ama Featherstone's eyes have brightened.
  • To the north: Hassan Bianchi carrying a basket of bread.
  • To the south: Ivan Delacroix carrying a parcel of books.
It is around noon now. The sun is high, and the shadows on Honeysuckle Row have gone small and close, like cats. Bartholomew Kim draws closer.
  • To the south: Pablo Nakamura.
  • Soraya Reyes moves farther away.
  • Ana Blackwood draws closer.

> look
You are on Honeysuckle Row.
The sun is high, and the shadows on Honeysuckle Row have gone small and close, like cats.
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

. .                 # ? ?
y .                 ? ? ?
. T2                # ? ?
1 @                 # ? ?
+ .                 + ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? .                 ? ? ?
? 3                 ? ? ?
? .                 ? ? ?
? 4                 ? ? ?
? .                 ? ? ?
? ****************c ? ? ?
? c*5               ? ? ?
Who's who: 1 the clerk and the guest, sitting at the table · 2 Bartholomew Kim · 3 Pablo Nakamura · 4 Ana Blackwood · 5 Mira Osei, Samuel Garcia, Mei Rossi, and Soraya Reyes

> walk to the mint planter

You walk toward the mint planter.
You notice Tomas Abebe to the south, a familiar face (the confectioner at the sweet shop).
You reach the mint planter.
  • Beside you: the baker and the porter.
  • Inside the bakery: Wei Bianchi, Xiomara Achterberg, Julia Achterberg, Elena Achterberg, Oluwaseun Garcia, and Hassan Bianchi.
  • Wei Bianchi's eyes have brightened.
  • Bartholomew Kim moves farther away.
  • Pablo Nakamura moves farther away.
  • Tomas Abebe moves farther away.

> examine the mint planter

You find the mint planter damp, a brass watering spout over the soil. Bartholomew Kim moves farther away. Pablo Nakamura moves farther away. Ana Blackwood draws closer.

> go into the fishmonger's

You walk toward the fishmonger's.
On the way you notice 3 people.
  • Fatima Rossi to the south, a familiar face (Mei Rossi's child).
  • Kai Sato to the south, a familiar face.
  • Felipe Johansson to the southwest, a familiar face.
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

> hi Aisha Mensah

You say, “Hi.” Aisha Mensah replies, “Well, look who it is! Good to see you again. Have you heard? At 7:41, I played poker with Zara Bianchi and Sven Achterberg.”

> talk to Aisha Mensah
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. You played poker with Zara Bianchi and Sven Achterberg?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. You can write to me at Box 1, Town Post.
  10. You can reach me on 101 at the street phone.
  11. Make up: “The clerk told me he saw you sit down.”
  12. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 3

You ask, “What have you seen around here?” Aisha Mensah replies, “I saw Zara Bianchi out and about.”
  1. Is there anything I can help you with?
  2. You saw Zara Bianchi out and about?
  3. You played poker with Zara Bianchi and Sven Achterberg?

> cancel
Cancelled.

> go out to the street

You go out onto the street.
  • To the north: the baker, the porter, Kai Sato, and Elena Achterberg.
  • To the south: Mei Rossi, Soraya Reyes, Lucia Thistlewood, Tomas Abebe, and Fatima Rossi.
  • Mei Rossi's eyes have brightened.
  • Beside you: Felipe Johansson.
  • Familiar face: Lucia Thistlewood (walking out with Mei Lopez, a woman).

> travel to the bakery

You make your way there.
You notice Malik Kim to the south, a familiar face (Kwame Kim's child).
  • Inside the bakery: Wei Bianchi, Kai Sato, Xiomara Achterberg, Julia Achterberg, Oluwaseun Garcia, and Hassan Bianchi.
  • Elena Achterberg moves farther away.

> wait 82

You wait.
While you wait, you notice 22 people.
  • Saffron Farah to the south, a familiar face (married to Alma Farah, a trans man).
  • Sofia Bianchi to the south, a familiar face (Wei Bianchi's child).
  • Sven Achterberg comes back into view, to the south.
  • Zara Bianchi comes back into view, to the south.
  • Wei Thistlewood to the south, a familiar face (the blacksmith at the smithy).
  • Nadia Adeyemi to the south, a familiar face (walking out with Mira Murphy, a woman).
  • Ravi Cohen to the south, a familiar face (the locksmith at the locksmith's).
  • Mateo Farah to the south, a familiar face (Arjun Farah's child).
  • Zara Reyes to the south, a familiar face (the locksmith at the locksmith's).
  • Ruth Torres to the south, a familiar face.
  • Ingrid Delacroix to the south, a familiar face (an apprentice at the bakery).
  • Kai Farah comes back into view, to the south.
  • Lucia Reyes to the south, a familiar face (Clara Reyes's child).
  • Luis Moreau to the south, a familiar face (the chandler at the chandler's).
  • Samuel Rossi to the south, a familiar face (the postmaster at the post office).
  • Lina Rossi to the south, a familiar face (the police constable at the police station).
  • Tariq Bianchi to the south, a familiar face (Wei Bianchi's child).
  • Noah Lindqvist to the south, a familiar face.
  • Anya Rossi to the south, a familiar face (Mei Rossi's child).
  • Ahmed Thistlewood to the south, a familiar face (married to Wei Thistlewood, a trans man).
  • Rahul Farah to the south, a familiar face (Arjun Farah's child).
  • Hassan Featherstone to the south, a familiar face (Nora Featherstone's child).
Honeysuckle Row smells of warm stone and somebody's lunch.
  • Inside the bakery: the baker, the porter, Noah Lindqvist, and Luis Moreau.
  • In the bakery doorway: Ahmed Thistlewood.
  • Beside you: Wei Thistlewood.
  • Mei Rossi goes out of sight.
  • Nadia Adeyemi goes out of sight.

> time
Day 1 of spring, year 1, 12:46 (around noon).

> look
You are on Honeysuckle Row.
Honeysuckle Row smells of warm stone and somebody's lunch.
  • Inside the bakery: the bakery phone, the baker, the porter, the prep bench, Noah Lindqvist, Xiomara Achterberg, Julia Achterberg, Luis Moreau, and Hassan Bianchi.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed Jensen door.
  • To the east: the open painted door.
  • In the laying coop: 17 hamburger eggs, 18 ham eggs, eleven pork chop eggs, 23 lamb chop eggs, 26 lamb stew eggs, ten meatball eggs, 17 steak eggs, ten meatloaf eggs, 19 bacon eggs, and ten sausage eggs.
  • To the south: the open painted food basket, the open laying coop, the street phone, Lina Rossi, Tariq Bianchi, Ruth Torres, Anya Rossi, Hassan Featherstone, Mateo Farah, Rahul Farah, Fatima Rossi, and Lucia Reyes.
  • To the west: the mint planter with new leaves.
  • In the painted food basket: the carrot.
  • In the bakery doorway: Ahmed Thistlewood.
  • Beside you: Wei Thistlewood.
  • Familiar faces: the clerk, the guest, the baker, the porter, Lina Rossi (the police constable at the police station), Noah Lindqvist, Tariq Bianchi (Wei Bianchi's child), Ruth Torres, Ahmed Thistlewood (married to Wei Thistlewood, a trans man), Xiomara Achterberg (a shop assistant at the bakery), Anya Rossi (Mei Rossi's child), Julia Achterberg (the confectioner at the sweet shop), Hassan Featherstone (Nora Featherstone's child), Mateo Farah (Arjun Farah's child), Rahul Farah (Arjun Farah's child), Luis Moreau (the chandler at the chandler's), Wei Thistlewood (the blacksmith at the smithy), Fatima Rossi (Mei Rossi's child), Lucia Reyes (Clara Reyes's child), and Hassan Bianchi (a shop assistant at the bakery).

. .                  #  ?  .
Y @1                 /2 4* T
. T                  #  ?  .
3 .                  ?  ?  ?
+ .                  ?  ?  ?
? 5                  ?  ?  ?
? 6                  ?  ?  ?
? .                  ?  ?  ?
? 7                  ?  ?  ?
? .                  ?  ?  ?
? .                  ?  ?  ?
? .                  ?  ?  ?
? .                  ?  ?  ?
? 8                  ?  ?  ?
? ****************c9 ?  ?  ?
? c*aa               ?  ?  ?
Who's who: 1 Wei Thistlewood · 2 Ahmed Thistlewood · 3 the clerk and the guest, sitting at the table · 4 the baker, the porter, Noah Lindqvist, Xiomara Achterberg, Julia Achterberg, Luis Moreau, and Hassan Bianchi · 5 Mateo Farah and Rahul Farah · 6 Anya Rossi · 7 Ruth Torres and Hassan Featherstone · 8 Lina Rossi · 9 Tariq Bianchi

> walk to Lina Rossi

You walk toward Lina Rossi.
  • Familiar face: Jonas Garcia (the blacksmith at the smithy).
You reach Lina Rossi. Lina Rossi looks up and sees it's you.

> hi Lina Rossi

You say, “Hi.” Lina Rossi grins. “Well, look who it is! Good to see you again. Have you heard? At 12:19, I heard a knock.”

> time
Day 1 of spring, year 1, 12:56 (around noon).

> travel to the bakery

You make your way there.
Cloud as flat and white as a sheet of paper. Everything on Honeysuckle Row looks drawn in pencil. Someone's blossom has come down like confetti after a wedding nobody saw.
  • In the bakery doorway: the baker, the porter, and Mei Lopez.
  • Inside the bakery: Ahmed Thistlewood, Hassan Featherstone, Rahul Farah, and Luis Moreau.
  • Beside you: Xiomara Achterberg.
You notice Ahmed Featherstone to the south, a familiar face (Rosa Featherstone's child).
  • Beside you: Hassan Bianchi.

> time
Day 1 of spring, year 1, 13:01 (afternoon).

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.
  • Beside you: the baker, the porter, and Mei Lopez.
  • To the south: Xiomara Achterberg and Hassan Bianchi.
  • Jonas Garcia comes back into view, to the south.
  • Aisha Mendoza goes out of sight.

> wait 29

You wait.
While you wait, you notice 13 people.
  • Kwame Kim comes back into view, to the south.
  • Kai Lindqvist to the south, a familiar face (Dev Lindqvist's child).
  • Mira Bianchi to the south, a familiar face (walking out with Xiomara Popescu, a man).
  • Kai Farah comes back into view, to the south.
  • Mei Rossi comes back into view, to the south. Mei Rossi's eyes have brightened.
  • Imani Kowalski to the south, a familiar face.
  • Oluwaseun Bianchi comes back into view, to the south.
  • Isolde Reyes to the south, a familiar face (Clara Reyes's child).
  • Maya Featherstone to the south, a familiar face (Nora Featherstone's child).
  • Isolde Adeyemi to the south, a familiar face (married to Wren Adeyemi, a nonbinary person).
  • Lina Rossi comes back into view, to the south.
  • Ruth Reyes comes back into view, to the south.
  • Oluwaseun Garcia comes back into view, to the south.
  • Beside you: Isolde Reyes and Imani Kowalski.
  • Inside the bakery: Anya Rossi and Oluwaseun Bianchi.
  • To the south: Hassan Featherstone.
  • Kai Lindqvist draws closer.
  • Lina Rossi goes out of sight.

> hi Imani Kowalski

You say, “Hi.” Imani Kowalski nods. “Good to see you again.”

> time
Day 1 of spring, year 1, 13:32 (afternoon).

> wait 28

You wait.
While you wait, you notice 16 people.
  • Soraya Reyes comes back into view, to the south.
  • Dev Moreau comes back into view, to the south.
  • Elena Zielinski comes back into view, to the south.
  • Anya Sato to the south, a familiar face (Anouk Sato's child).
  • Anouk Lindqvist to the south, a familiar face (Dev Lindqvist's child).
  • Saffron Farah comes back into view, to the south.
  • Julia Achterberg comes back into view, to the south.
  • Thaddeus Zielinski comes back into view, to the south.
  • Ivan Delacroix comes back into view, to the south.
  • Mira Reyes comes back into view, to the south.
  • Grace Garcia comes back into view, to the south.
  • Ingrid Delacroix comes back into view, inside the bakery.
  • Yuki Mendoza comes back into view, to the south.
  • Lina Rossi comes back into view, to the south.
  • Ivan Garcia to the south, a familiar face (the chandler at the chandler's).
  • Marcus Sato to the south, a familiar face (Anouk Sato's child).
  • Inside the bakery: Isolde Reyes, Julia Achterberg, Maya Featherstone, and Oluwaseun Garcia.
  • To the south: Anya Rossi.
  • Soraya Reyes moves farther away.
  • In the bakery doorway: Anouk Lindqvist.
  • Ivan Garcia draws closer.
  • Isolde Adeyemi draws closer.

> examine the mint planter

You find the mint planter putting out new leaves, a brass watering spout over the soil.
  • In the bakery doorway: the baker and the porter.
  • Beside you: Anouk Lindqvist.
  • Ivan Garcia draws closer.
  • Isolde Adeyemi moves farther away.
  • Anya Rossi goes out of sight.

> harvest the mint planter

You harvest a mint sprig from the mint planter. The mint planter is now cut back to short stems.
  • Inside the bakery: the baker and the porter.
  • To the south: Anouk Lindqvist.
  • Ivan Garcia draws closer.
  • Isolde Adeyemi moves farther away.

> walk to the clerk

You walk toward the clerk.
You notice Maya Kaur to the south, a familiar face (married to Marcus Kaur, a trans woman).
You reach the clerk. The clerk looks up and sees it's you. Lina Rossi draws closer.
  • To the north: Ivan Garcia.
  • Maya Kaur draws closer.

> give the mint sprig to the clerk

You give the mint sprig to the clerk.
  • Isolde Reyes comes back into view, to the north.
  • Ivan Garcia goes out of sight.

> tasks
Nobody has asked you for anything.

> talk to the clerk
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. Lina Rossi told me she heard a knock.
  6. I saw Tomas Abebe and Mei Rossi playing football.
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. You can write to me at Box 1, Town Post.
  11. You can reach me on 101 at the street phone.
  12. Isn't it odd, a cow laying a meatball egg?
  13. Tell them about…
Enter a number, or type cancel or another command to move on.

> 3

You ask, “What have you seen around here?” The clerk replies, “I heard the baker check in on the porter. She said she was having a hard time.”
  1. Is there anything I can help you with?
  2. So you heard the baker check in on the porter?
  3. Lina Rossi told me she heard a knock.

> cancel
Cancelled.

> wait until evening

You wait.
While you wait, you notice 57 people.
  • Oskar Haddad to the south, a familiar face.
  • Rahul Lindqvist comes back into view, to the south.
  • Oluwaseun Abebe to the south, a familiar face (Tomas Abebe's child).
  • Saffron Johansson to the south, a familiar face.
  • Wei Zielinski to the south, a familiar face (Tomas Zielinski's child).
  • Isolde Farah to the south, a familiar face (Alma Farah's child).
  • Clara Reyes to the south, a familiar face (married to Soraya Reyes, a trans woman).
  • Maya Kaur comes back into view, to the north.
  • Kofi Kaur comes back into view, to the south.
  • Kofi Jensen comes back into view, to the south.
  • Alma Rossi to the south, a familiar face (married to Mei Rossi, a man).
  • Felipe Morales to the south, a familiar face (the carpenter at the carpenter's workshop).
  • Sofia Abebe to the south, a familiar face (the locksmith at the locksmith's).
  • Arjun Farah to the south, a familiar face (married to Thaddeus Farah, a nonbinary person).
  • Lina Rossi comes back into view, to the south.
  • Leila Garcia to the south, a familiar face (Oluwaseun Garcia's child).
  • Lucia Kowalski to the south, a familiar face (married to Omar Kowalski, a man).
  • Maya Featherstone comes back into view, to the north.
  • Saffron Castillo to the south, a familiar face (married to Maya Castillo, a trans man).
  • Aisha Mensah comes back into view, to the south.
  • Wei Thistlewood comes back into view, to the south.
  • Pablo Nakamura comes back into view, to the south.
  • Esther Lindqvist comes back into view, to the south.
  • Tomas Abebe comes back into view, to the south.
  • Mira Sato to the south, a familiar face (Anouk Sato's child).
  • Fatima Rossi comes back into view, to the south.
  • Wei Bianchi comes back into view, to the south.
  • Marcus Kaur to the south, a familiar face (the publican at the pub).
  • Aisha Featherstone to the south, a familiar face (married to Rosa Featherstone, a man).
  • Ruth Reyes comes back into view, to the south.
  • Ingrid Delacroix comes back into view, to the south.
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
  • Daniel Reyes comes back into view, to the south.
  • Leopold Yilmaz comes back into view, to the south.
  • Hana Osei to the south, a familiar face (the brewer at the brewery).
  • Malik Castillo to the south, a familiar face.
  • Julia Achterberg comes back into view, to the north.
  • Ottilie Lopez to the south, a familiar face.
  • Luis Moreau comes back into view, to the south.
  • Diego Farah comes back into view, to the south.
  • Noah Bianchi comes back into view, to the south.
  • To the north: Ingrid Delacroix carrying a basket of bread.
  • To the north: the baker and the porter.
It is evening now. Dusk on Honeysuckle Row. One by one the windows turn yellow.
  • To the south: Wei Bianchi, Malik Castillo, Pablo Nakamura, Mei Haddad, and Ottilie Lopez.
  • Tomas Abebe moves farther away.
  • Lucia Reyes moves farther away.
  • Sofia Abebe moves farther away.

> time
Day 1 of spring, year 1, 17:00 (evening).

> story
The day so far: I spoke with the porter. I spoke with the clerk. I spoke with Hassan Bianchi. I spoke with Aisha Mensah. I spoke with Lina Rossi. I spoke with Imani Kowalski.

> wait until late evening

You wait.
  • To the north: the baker and the porter.
While you wait, you notice 32 people.
  • Arjun Yilmaz comes back into view, to the south.
  • Zara Reyes comes back into view, to the south.
  • Esther Lindqvist comes back into view, to the north.
  • Lina Rossi comes back into view, to the south.
  • Samuel Rossi comes back into view, to the south.
  • Sara Bianchi comes back into view, to the north.
  • Priya Popescu comes back into view, to the south.
  • Samuel Garcia comes back into view, to the south.
  • Soraya Reyes comes back into view, to the south.
  • Dev Moreau comes back into view, to the south.
  • Ahmed Kim to the south, a familiar face (the librarian at the library).
  • Wei Thistlewood comes back into view, to the north.
  • Malik Johansson comes back into view, to the south.
  • Dev Lindqvist comes back into view, to the south.
  • Nadia Garcia comes back into view, to the north.
  • Oluwaseun Tanaka to the south, a familiar face (the confectioner at the sweet shop).
  • Luis Moreau comes back into view, to the north.
  • Ingrid Delacroix comes back into view, to the north.
  • Omar Kowalski comes back into view, to the south.
  • Isolde Reyes comes back into view, to the south.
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
Lucia Reyes's eyes have brightened.
It is late evening now. Stars over Honeysuckle Row, more than you'd think, now the shops are dark. The mint planter is now putting out new leaves.

> go home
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
Looking back on the day: I spoke with the porter. I spoke with the clerk. I spoke with Hassan Bianchi. I spoke with Aisha Mensah. I spoke with Lina Rossi. I spoke with Imani Kowalski.
You wake up. You slept well.

> time
Day 2 of spring, year 1, 4:08 (night).

> wait until morning

You wait.
It is morning now.

> go out

You go out onto the street. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
  • To the south: the guest and Leila Garcia.
  • In the bakery doorway: the baker and the porter.
  • Inside the bakery: Kai Sato, Xiomara Achterberg, Isolde Farah, Fatima Garcia, and Hassan Bianchi.
  • Leila Garcia's eyes have brightened.
  • Fatima Garcia is smiling.
  • Hassan Bianchi's eyes have brightened.

> look
You are on Honeysuckle Row.
The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips. You're hungry.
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

. .                 #  ?  .
Y @                 /1 *2 T
. T                 #  ?  .
. .                 ?  ?  ?
+ .                 ?  ?  ?
? 3                 ?  ?  ?
? .                 ?  ?  ?
? .                 ?  ?  ?
? .                 ?  ?  ?
? .                 ?  ?  ?
? .                 ?  ?  ?
? .                 ?  ?  ?
? .                 ?  ?  ?
? .                 ?  ?  ?
? ****************c ?  ?  ?
? c*4               ?  ?  ?
Who's who: 1 the baker and the porter · 2 Kai Sato, Xiomara Achterberg, Isolde Farah, Fatima Garcia, and Hassan Bianchi · 3 the guest · 4 Leila Garcia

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
While you wait, you notice 59 people.
  • Ahmed Kim comes back into view, to the southwest. Ahmed Kim has a small smile at the corners of their mouth.
  • Isolde Farah comes back into view, to the north.
  • Wei Bianchi comes back into view, to the north. Wei Bianchi's eyes have brightened.
  • Felipe Johansson comes back into view, to the southwest.
  • Fatima Cohen comes back into view, to the north.
  • Rahul Lindqvist comes back into view, to the southeast.
  • Xiomara Popescu to the southeast, a familiar face (the brewer at the brewery).
  • Rosa Lindqvist comes back into view, to the north.
  • Isolde Lindqvist comes back into view, to the southeast.
  • Kai Farah comes back into view, to the north.
  • Saffron Farah comes back into view, to the southeast.
  • Oluwaseun Garcia comes back into view, to the southeast.
  • Ottilie Lopez comes back into view, to the southwest.
  • Mira Reyes comes back into view, to the north.
  • Luis Moreau comes back into view, to the southeast.
  • Yuki Mendoza comes back into view, to the southeast.
  • Thaddeus Zielinski comes back into view, to the southeast.
  • Samuel Garcia comes back into view, to the southeast.
  • Ana Blackwood comes back into view, to the southwest.
  • Grace Garcia comes back into view, to the southeast.
  • Ingrid Kaur comes back into view, to the north.
  • Arjun Yilmaz comes back into view, to the southeast.
  • Anouk Lindqvist comes back into view, to the north.
  • Diego Farah comes back into view, to the southeast.
  • Elena Zielinski comes back into view, to the southeast.
  • Sara Popescu to the southeast, a familiar face (the bookseller at the bookshop).
  • Dev Moreau comes back into view, to the north.
  • Marcus Kaur comes back into view, to the southwest.
  • Ama Featherstone comes back into view, to the southwest.
  • Ruth Torres comes back into view, to the southeast.
  • Ama Brown comes back into view, to the north.
  • Oluwaseun Tanaka comes back into view, to the southwest.
  • Emeka Nakamura to the southwest, a familiar face (the chandler at the chandler's).
  • Kofi Jensen comes back into view, to the north.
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
  • Jonas Garcia comes back into view, to the southwest.
  • Kai Lindqvist comes back into view, to the north.
  • Leopold Yilmaz comes back into view, to the southwest.
  • Esther Chowdhury to the southwest, a familiar face (the publican at the pub).
  • Ottilie Featherstone comes back into view, to the southeast.
  • Sven Patel to the southeast, a familiar face (the publican at the pub).
  • Hana Osei comes back into view, to the southwest.
  • Rahul Bianchi to the southeast, a familiar face (the carpenter at the carpenter's workshop).
  • Priya Popescu comes back into view, to the southeast.
  • Wei Thistlewood comes back into view, to the southwest.
  • Mira Bianchi comes back into view, to the southeast.
  • To the north: the baker and the porter.
  • The baker is smiling.
  • To the southwest: the clerk.
It is around noon now. Even at noon the fog keeps Honeysuckle Row small. The shops come out of it one at a time, like answers. Someone's blossom has come down like confetti after a wedding nobody saw.
  • To the north: Mira Bianchi.
  • Sara Bianchi draws closer.
  • To the south: Ottilie Featherstone and Hana Osei.
  • Dev Shah draws closer.
  • Kai Lindqvist goes out of sight.

> story
The day so far: I had something to eat.
```
