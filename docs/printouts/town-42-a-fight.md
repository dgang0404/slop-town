# Seed 42, a town: a fight

**Written after playing — summary and findings, not game output.**

Rolls and wounds ([law and combat, step 2](../plans/law-and-combat.md)), at version 264, in the same town of 16 as [the constable](town-42-the-constable.md). It runs the base game with no mod, on easy and in the tidy layout. It was played live, a command at a time.

**What happened.**
- **Morning, outside the bakery.** The player attacks Lina Rossi, a townsperson passing by. The first blow lands and Lina looks bruised. Lina hits back at once, and the player is bruised too. The second blow lands as well. Lina swings back and misses.
- **Lina lands one more** in the minute after the player stops, then stops too.
- **The officer.** Caspian Achterberg, a constable on the beat, saw it, comes over, hurries up to Lina and asks what the trouble is. The law doesn't take anyone away yet; that's step 3.
- **The baker** was inside and saw nothing, but says, "I heard a scuffle."
- **Lina,** greeted afterwards, answers coolly: "Mm. Hello."
- **The journal** keeps it in the player's words: "I hit Lina Rossi. Lina Rossi hit me." and "Lina Rossi swung at me and missed."
- **A slip of the player's.** The second question to the baker picked the wrong number, since the list had moved on by one, so it asks what the baker has heard from other people. The printout keeps it.

**Still to fix.** The player has no way yet to see how hurt they still are after the fight.

Everything below is exactly what the player's terminal showed. Each command the player typed is after `>`, followed by everything the game printed back, maps included. Nothing is cut. The commands are in [scripts/town-42-a-fight.txt](scripts/town-42-a-fight.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town town -seed 42 < docs/printouts/scripts/town-42-a-fight.txt
```

```
A look at your town (seed 42)
  Present day. A working town, busy on weekdays and slow on Sundays.
  A town of 16 people on Honeysuckle Row, with the bakery, a bookshop, a greengrocer's and a police station.
  Honeysuckle Row grew up around a chapel that became a library, then a chapel again.
  The bakery has stood here for seventy years; the bookshop opened twenty-four years ago, the greengrocer's twelve and the police station twenty-one.
  Oskar and Marcus Haddad married three years ago.
  Kenji Moreau: the greengrocer at the greengrocer's, walking out with Priya Popescu, a trans man, lives at 2 Honeysuckle Row.
  Marcus Haddad: married to Oskar Haddad, a nonbinary person, lives at 1 Honeysuckle Row.
  Clara Morales: lives at 5 Honeysuckle Row.
  You are Oskar Novak, a drifter. You are a trans man.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
  • To the southwest: the clerk (at the table), the guest (at the table), and the closed Haddad door.
  • To the east: a closed painted door.
  • In the laying coop: two hamburger eggs, three meatball eggs, two steak eggs, a bacon egg, five ham eggs, a pork chop egg, and four lamb chop eggs.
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
?  c*                ? ? ?
?  ****************c ? ? ?
?  .                 ? ? ?
Map: @ you · a someone · # wall · + closed door · / open door · . open ground · ? out of sight · T phone · C c closed/open box · y Y planter · * a thing. Several symbols on a square are all there.
Enter one command per line. Ask “What can I do here?” for choices, type help for commands or quit to leave.

> wait until morning

You wait.
  • Inside the bakery: a bakery phone and a prep bench.
  • You notice the baker inside the bakery, a familiar face.
  • You notice Kenji Moreau to the south, a familiar face (the greengrocer at the greengrocer's).
Kenji Moreau goes out of sight.
You notice Julia Achterberg to the south, a familiar face (the police constable at the police station). Julia Achterberg is smiling.
Julia Achterberg goes out of sight.
You notice Caspian Achterberg to the south, a familiar face (the police constable at the police station). Caspian Achterberg has a small smile at the corners of their mouth.
Caspian Achterberg goes out of sight.
Caspian Achterberg comes back into view, to the south. Caspian Achterberg has a small smile at the corners of their mouth.
It is morning now. The painted door is now open.
  • Beside you: the baker and the porter.

> wait 40

You wait.
The baker is smiling.
You notice Lina Rossi to the south, a familiar face.
You stop waiting. Lina Rossi passes close by.
  • Inside the bakery: the baker and the porter.
  • Caspian Achterberg moves farther away.

> attack lina rossi

You hit Lina Rossi. Lina Rossi looks bruised. Lina Rossi hits you! You're bruised. Lina Rossi's lips are pressed thin. Caspian Achterberg draws closer.

> attack lina rossi

You hit Lina Rossi. Lina Rossi looks bruised. Lina Rossi swings at you and misses. You feel low. Caspian Achterberg draws closer.

> wait 10

Lina Rossi hits you! You're bruised. You stop waiting. Caspian Achterberg draws closer.

> wait 10

You wait.
Caspian Achterberg hurries up to Lina Rossi and asks what the trouble is.
  • Inside the bakery: Lina Rossi.
  • Caspian Achterberg draws closer.

> walk to the baker

You reach the baker. The baker looks up and sees it's you.
  • Inside the bakery: a closed cupboard.

> talk to the baker
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. How's the bread today?
  6. Have you had a chance to talk with anyone lately?
  7. What have you heard from other people?
  8. What sounds have you heard lately?
  9. Where can I write to you?
  10. What number can I reach you on?
  11. You can write to me at Box 1, Town Post.
  12. Could I lend a hand with the work?
  13. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 3

You ask, “What have you seen around here?” The baker replies, “I checked in on the porter. She said she felt fine.”
What do you say?
  1. Is there anything I can help you with?
  2. So you checked in on the porter?
  3. Could I lend a hand with the work?
Type “talk to the baker” for everything you could say.
Enter a number, or type cancel or another command to move on.

> talk to the baker
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. How's the bread today?
  6. So you checked in on the porter?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?
  12. Could I lend a hand with the work?
  13. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 8

You ask what he's heard from other people. The baker replies, “I haven't heard a firsthand account I can pass on.”
What do you say?
  1. Is there anything I can help you with?
  2. So you checked in on the porter?
  3. Could I lend a hand with the work?
Type “talk to the baker” for everything you could say.
Enter a number, or type cancel or another command to move on.

> talk to the baker
What do you say?
  1. Hello.
  2. How are you holding up?
  3. What have you seen around here?
  4. Is there anything I can help you with?
  5. How's the bread today?
  6. So you checked in on the porter?
  7. Have you had a chance to talk with anyone lately?
  8. What have you heard from other people?
  9. What sounds have you heard lately?
  10. Where can I write to you?
  11. What number can I reach you on?
  12. Could I lend a hand with the work?
  13. Isn't it odd, a cow laying a meatball egg?
Enter a number, or type cancel or another command to move on.

> 9

You ask what sounds he's heard lately. The baker replies, “I heard a scuffle.”
What do you say?
  1. Is there anything I can help you with?
  2. You heard a scuffle?
  3. Could I lend a hand with the work?
Type “talk to the baker” for everything you could say.
Enter a number, or type cancel or another command to move on.

> walk to lina rossi
You are already within reach of Lina Rossi.

> greet lina rossi

You say, “Hello.” Lina Rossi glances up. “Mm. Hello.”

> wait until noon

You wait.
Lina Rossi goes out of sight.
You notice Xiomara Bianchi outside on the street, a familiar face.
You stop waiting. Xiomara Bianchi passes close by.
  • Outside on the street: the baker and the porter.

> journal
My journal

Chapter 1 — Day 1 of spring, year 1 · The visit begins

“The fool doth think he is wise, but the wise man knows himself to be a fool.” — As You Like It, Act 5, Scene 1
I was on the street. I saw a bakery phone inside the bakery. I saw the clerk sitting at the table to the southwest. I saw an open painted door to the east. I saw two hamburger eggs in the laying coop. I saw three meatball eggs in the laying coop. I saw two steak eggs in the laying coop. I saw a bacon egg in the laying coop. I saw five ham eggs in the laying coop. I saw a pork chop egg in the laying coop. I saw four lamb chop eggs in the laying coop. I saw an open painted food basket to the south. I saw the guest sitting at the table to the southwest. I saw an open laying coop to the south. I saw a dry mint planter to the west. I saw the baker inside the bakery. I saw the porter to the south. I saw a prep bench inside the bakery. I saw a carrot in the painted food basket. I saw a street phone to the south. I saw the closed Haddad door to the southwest. I saw Kenji Moreau to the south.
I waited a while.
I heard the baker check in on the porter. She said she felt fine.
I waited a while.
I saw Julia Achterberg to the south.
I waited a while.
I saw Caspian Achterberg to the south.
I waited a while.
I saw Lina Rossi to the south.
I waited a while.
I hit Lina Rossi. Lina Rossi hit me.
I hit Lina Rossi. Lina Rossi swung at me and missed. I felt low.
Lina Rossi hit me.
I waited a while.
I was in the bakery doorway. I reached the baker. I saw a closed cupboard inside the bakery.
I asked the baker, “What have you seen around here?” The baker replied, “I checked in on the porter. She said she felt fine.”
I asked the baker, “What have you heard from other people?” The baker replied, “I haven't heard a firsthand account I can pass on.”
I asked the baker, “What sounds have you heard lately?” The baker replied, “I heard a scuffle.”
I said to Lina Rossi, “Hello.” Lina Rossi replied, “Mm. Hello.”
I waited a while.
I saw Xiomara Bianchi outside on the street.
I waited.

> quit
```
