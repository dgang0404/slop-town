# Seed 42, a game of euchre

**Written after playing — summary and spoilers, not game output.**

Oskar Novak walks over to the bakery's second table, where the clerk and the guest are sitting. He asks them to play euchre. Twice there is no third person free, and twice someone says not just now. After a short wait Lina Rossi is close enough, and all three say yes.

The queen of clubs is turned up. Oskar and Lina play against the clerk and the guest. Everyone passes, and the guest names hearts. Between the cards they talk: “Your lead.”, “Nice trick.”, “Lucky again.”, “Hearts look heavy over there.”, and who is out of a suit. Hands run on to ten points. The other side makes most of them. Oskar's side euchres them once and makes a few of their own. On the last hand, diamonds trump, the other side euchres Oskar and Lina. **The game ends 6 to 10.**

**Recorded again on 14 December 2026** from the same commands, after the day's weather and light were added ([richer words](../plans/richer-words.md)): out of doors, a seeded line about the sky is told when it changes and on `look`, and once a day a line about the season. The journal keeps the same lines. Nothing else changed.

**Recorded again on 14 December 2026.** The map now numbers the people the character can see, nearest first, with a "Who's who" line under it. Shakespeare quotes are gone from journals and chapters: the plays give the story its shape, not its lines. Eleven more plays can shape the story, so some chapter titles changed. Out of doors, the menu offers "look for bugs". The changed timing of events moves some people and some seeded moments; one liar in the town-28 mystery no longer glances away the first time they're questioned, but still slips later. Read through before recording.

Recorded again on 14 December 2026: towns now have an era (the twenties, the fifties, present day, a colony, after the floods, a garden town) and a flavour within it (a harbour, a college town, a market town and others), which change the opening lines, the places on the street, which shops come first and how old they are; helpers have their own roles; places you've been into are remembered for fast travel.

Recorded again on 14 December 2026: every card game's menu ends with Let my character play, and the game window opens with the first hand, draws the board after each turn, and closes after the last line.

Everything below is exactly what the player's terminal showed: each command the player typed (after `>`), and everything the game printed back, maps included. Nothing is cut. It's played on easy, in the tidy layout. The player's commands are in [scripts/town-42-euchre.txt](scripts/town-42-euchre.txt). To play it again:

```
go run ./cmd/sloptown town -play -echo -pretty -difficulty easy -second-table -town village -seed 42 < docs/printouts/scripts/town-42-euchre.txt
```

```
A look at your town (seed 42)
  Present day. A working village, busy on weekdays and slow on Sundays.
  A village of 10 people on Honeysuckle Row, with the bakery, a bookshop, a greengrocer's and a police station.
  Honeysuckle Row was where the nets were mended, and the iron rings for drying them are still in the walls.
  The bakery has stood here for seventy-nine years; the bookshop opened forty-three years ago, the greengrocer's twenty-five and the police station sixty-nine.
  Kenji Moreau: walking out with Julia Achterberg, a man, lives at 5 Honeysuckle Row.
  Luis Moreau: lives at 2 Honeysuckle Row.
  Julia Achterberg: the police constable at the police station, walking out with Kenji Moreau, a man, lives at 8 Honeysuckle Row.
  You are Oskar Novak, a drifter. You are a trans man.
  You've lived here a while, and know most faces. You find yourself wondering what the people on the street make of you.
Type regenerate to draw another town, or any command to begin in this one.

You are on the street.
The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips.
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

> walk to the clerk

You walk toward the clerk. The pavements of Honeysuckle Row are still wet, and hold the sky in long grey strips. The painted door is now open.
  • Inside the bakery: a closed cupboard.
  • Beside you: the porter.
You notice Caspian Osei to the south, a familiar face (the greengrocer at the greengrocer's).
You reach the clerk. The clerk looks up and sees it's you.
  • To the north: the porter.
  • To the southeast: the closed Moreau door at number 2.
  • Caspian Osei draws closer.

> go west

You notice the baker to the northeast, a familiar face.
  • To the southeast: the closed Osei door.

> wait 15

You wait.

> euchre

Shall we play a hand of euchre?
The guest says, “Not just now.”
The clerk says, “Yes, deal me in.”

> wait 15

You wait.

> euchre

Shall we play a hand of euchre?
The guest says, “Yes, deal me in.”
The clerk says, “Yes, deal me in.”

> wait 15

You wait.

> euchre

Shall we play a hand of euchre?
The guest says, “Not just now.”
The clerk says, “Not just now.”

> wait 15

You wait.
Sun along Honeysuckle Row, low enough to come in under the shop awnings.

> euchre

Shall we play a hand of euchre?
The clerk says, “Yes, deal me in.”
The guest says, “Yes, deal me in.”

> wait 15

You wait.
You notice Lina Rossi to the southeast, a familiar face.
  • To the east: Lina Rossi.

> euchre

Shall we play a hand of euchre?
The clerk says, “Yes, deal me in.”
Lina Rossi says, “Yes, deal me in.”
The guest says, “Yes, deal me in.”
The queen of clubs is turned up.
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 0.
Your hand: king of diamonds, nine of diamonds, ace of hearts, nine of hearts, nine of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.

  • Beside you: Lina Rossi.
The euchre table opens.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♥ 9♠ K♦ 9♦ A♥                  │
│ score 0 to 0                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 0.
Your hand: king of diamonds, nine of diamonds, ace of hearts, nine of hearts, nine of spades.

1. I'll pass.
2. Make it diamonds.
3. Make it hearts.
4. Make it spades.
5. Say nothing.
6. Let my character play.

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest names hearts.
The guest says, “Your lead.”
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 0.
Hearts are trump.
Your hand: ace of hearts, nine of hearts, king of diamonds, nine of diamonds, nine of spades.

1. Play the ace of hearts.
2. Play the nine of hearts.
3. Play the king of diamonds.
4. Play the nine of diamonds.
5. Play the nine of spades.
6. Say nothing.
7. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♥ 9♠ K♦ 9♦ A♥                  │
│ trumps ♥ · score 0 to 0                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ace of hearts.
The clerk plays the king of hearts.
Lina Rossi plays the ten of hearts.
The guest plays the jack of hearts.
The guest takes the trick.
The guest plays the ten of diamonds.
Lina Rossi says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 0.
Hearts are trump.
On the table: The guest played the ten of diamonds.
Your hand: nine of hearts, king of diamonds, nine of diamonds, nine of spades.

1. Play the king of diamonds.
2. Play the nine of diamonds.
3. Nice trick.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♥ 9♠ K♦ 9♦                     │
│ On the table: 10♦                          │
│ trumps ♥ · score 0 to 0                    │
└────────────────────────────────────────────┘

> euchre 3

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 0.
Hearts are trump.
On the table: The guest played the ten of diamonds.
Your hand: nine of hearts, king of diamonds, nine of diamonds, nine of spades.

1. Play the king of diamonds.
2. Play the nine of diamonds.
3. Nice trick.
4. Say nothing.
5. Let my character play.

> euchre 1

You play the king of diamonds.
The clerk plays the ace of diamonds.
Lina Rossi plays the jack of diamonds.
Lina Rossi takes the trick.
Lina Rossi plays the jack of spades.
The guest plays the ace of spades.
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 0.
Hearts are trump.
On the table: Lina Rossi played the jack of spades. The guest played the ace of spades.
Your hand: nine of hearts, nine of diamonds, nine of spades.

1. Play the nine of spades.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♥ 9♠ 9♦                        │
│ On the table: J♠ A♠                        │
│ trumps ♥ · score 0 to 0                    │
└────────────────────────────────────────────┘

> euchre 1

You play the nine of spades.
The clerk plays the nine of clubs.
The guest takes the trick.
The guest plays the ace of clubs.
Lina Rossi says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 0.
Hearts are trump.
On the table: The guest played the ace of clubs.
Your hand: nine of hearts, nine of diamonds.

1. Play the nine of hearts.
2. Play the nine of diamonds.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.

You've had enough of people for now.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♥ 9♦                           │
│ On the table: A♣                           │
│ trumps ♥ · score 0 to 0                    │
└────────────────────────────────────────────┘

> euchre 1

You play the nine of hearts.
The clerk plays the ten of clubs.
Lina Rossi plays the king of clubs.
You take the trick.
The clerk says, “Hearts look heavy over there.”
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 0.
Hearts are trump.
Your hand: nine of diamonds.

1. Play the nine of diamonds.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♦                              │
│ trumps ♥ · score 0 to 0                    │
└────────────────────────────────────────────┘

> euchre 1

You play the nine of diamonds.
The clerk plays the queen of diamonds.
Lina Rossi plays the queen of spades.
The guest plays the queen of hearts.
The guest takes the trick.
The other side makes it, for one point.
The nine of hearts is turned up.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 1.
Your hand: king of clubs, queen of diamonds, ace of hearts, king of hearts, jack of hearts.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♥ Q♦ A♥ K♥ K♣                  │
│ score 0 to 1                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 1.
Your hand: king of clubs, queen of diamonds, ace of hearts, king of hearts, jack of hearts.

1. Make it clubs.
2. Make it diamonds.
3. Make it spades.
4. Say nothing.
5. Let my character play.

> euchre 1

You name clubs.
The clerk plays the ten of spades.
Lina Rossi plays the ace of spades.
The guest plays the nine of spades.
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 1.
Clubs are trump.
On the table: The clerk played the ten of spades. Lina Rossi played the ace of spades. The guest played the nine of spades.
Your hand: king of clubs, queen of diamonds, ace of hearts, king of hearts, jack of hearts.

1. Play the king of clubs.
2. Play the queen of diamonds.
3. Play the ace of hearts.
4. Play the king of hearts.
5. Play the jack of hearts.
6. Say nothing.
7. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♥ Q♦ A♥ K♥ K♣                  │
│ On the table: 10♠ A♠ 9♠                    │
│ trumps ♣ · score 0 to 1                    │
└────────────────────────────────────────────┘

> euchre 1

You play the king of clubs.
You take the trick.
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 1.
Clubs are trump.
Your hand: queen of diamonds, ace of hearts, king of hearts, jack of hearts.

1. Play the queen of diamonds.
2. Play the ace of hearts.
3. Play the king of hearts.
4. Play the jack of hearts.
5. Nice trick.
6. Lucky again.
7. Say nothing.
8. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♥ Q♦ A♥ K♥                     │
│ trumps ♣ · score 0 to 1                    │
└────────────────────────────────────────────┘

> euchre 6

You say, “Lucky again.”
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 1.
Clubs are trump.
Your hand: queen of diamonds, ace of hearts, king of hearts, jack of hearts.

1. Play the queen of diamonds.
2. Play the ace of hearts.
3. Play the king of hearts.
4. Play the jack of hearts.
5. Nice trick.
6. Lucky again.
7. Say nothing.
8. Let my character play.

> euchre 1

You play the queen of diamonds.
The clerk plays the nine of diamonds.
Lina Rossi plays the jack of diamonds.
The guest plays the king of diamonds.
The guest takes the trick.
The guest plays the queen of hearts.
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 1.
Clubs are trump.
On the table: The guest played the queen of hearts.
Your hand: ace of hearts, king of hearts, jack of hearts.

1. Play the ace of hearts.
2. Play the king of hearts.
3. Play the jack of hearts.
4. Nice trick.
5. Lucky again.
6. Say nothing.
7. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♥ A♥ K♥                        │
│ On the table: Q♥                           │
│ trumps ♣ · score 0 to 1                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ace of hearts.
The clerk plays the king of spades.
Lina Rossi plays the queen of clubs.
Lina Rossi takes the trick.
Lina Rossi plays the jack of spades.
The guest plays the ace of clubs.
The clerk says, “Oskar Novak is out of spades.”
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 1.
Clubs are trump.
On the table: Lina Rossi played the jack of spades. The guest played the ace of clubs.
Your hand: king of hearts, jack of hearts.

1. Play the king of hearts.
2. Play the jack of hearts.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♥ K♥                           │
│ On the table: J♠ A♣                        │
│ trumps ♣ · score 0 to 1                    │
└────────────────────────────────────────────┘

> euchre 1

You play the king of hearts.
The clerk plays the nine of clubs.
Lina Rossi takes the trick.
Lina Rossi plays the jack of clubs.
The guest plays the ace of diamonds.
The clerk says, “Clubs look heavy over there.”
Euchre. You and Lina Rossi against the clerk and the guest. 0 to 1.
Clubs are trump.
On the table: Lina Rossi played the jack of clubs. The guest played the ace of diamonds.
Your hand: jack of hearts.

1. Play the jack of hearts.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♥                              │
│ On the table: J♣ A♦                        │
│ trumps ♣ · score 0 to 1                    │
└────────────────────────────────────────────┘

> euchre 1

You play the jack of hearts.
The clerk plays the ten of diamonds.
Lina Rossi takes the trick.
Your side makes it, for one point.
The jack of spades is turned up.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 1.
Your hand: queen of clubs, ace of diamonds, nine of diamonds, ace of hearts, queen of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♠ Q♣ A♥ 9♦ A♦                  │
│ score 1 to 1                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 1.
Your hand: queen of clubs, ace of diamonds, nine of diamonds, ace of hearts, queen of spades.

1. I'll pass.
2. Make it clubs.
3. Make it diamonds.
4. Make it hearts.
5. Say nothing.
6. Let my character play.

> euchre 1

You pass.
The clerk names clubs.
Lina Rossi plays the nine of spades.
The guest plays the ten of spades.
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 1.
Clubs are trump.
On the table: Lina Rossi played the nine of spades. The guest played the ten of spades.
Your hand: queen of clubs, ace of diamonds, nine of diamonds, ace of hearts, queen of spades.

1. Play the queen of spades.
2. Say nothing.
3. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♠ Q♣ A♥ 9♦ A♦                  │
│ On the table: 9♠ 10♠                       │
│ trumps ♣ · score 1 to 1                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of spades.
The clerk plays the ace of spades.
The clerk takes the trick.
The clerk plays the nine of hearts.
Lina Rossi plays the king of clubs.
The guest plays the king of hearts.
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 1.
Clubs are trump.
On the table: The clerk played the nine of hearts. Lina Rossi played the king of clubs. The guest played the king of hearts.
Your hand: queen of clubs, ace of diamonds, nine of diamonds, ace of hearts.

1. Play the ace of hearts.
2. Nice trick.
3. Say nothing.
4. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♣ A♥ 9♦ A♦                     │
│ On the table: 9♥ K♣ K♥                     │
│ trumps ♣ · score 1 to 1                    │
└────────────────────────────────────────────┘

> euchre 2

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 1.
Clubs are trump.
On the table: The clerk played the nine of hearts. Lina Rossi played the king of clubs. The guest played the king of hearts.
Your hand: queen of clubs, ace of diamonds, nine of diamonds, ace of hearts.

1. Play the ace of hearts.
2. Nice trick.
3. Say nothing.
4. Let my character play.

> euchre 1

You play the ace of hearts.
Lina Rossi takes the trick.
Lina Rossi plays the ten of diamonds.
The guest plays the jack of diamonds.
The clerk says, “Lina Rossi is out of hearts.”
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 1.
Clubs are trump.
On the table: Lina Rossi played the ten of diamonds. The guest played the jack of diamonds.
Your hand: queen of clubs, ace of diamonds, nine of diamonds.

1. Play the ace of diamonds.
2. Play the nine of diamonds.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♣ 9♦ A♦                        │
│ On the table: 10♦ J♦                       │
│ trumps ♣ · score 1 to 1                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ace of diamonds.
The clerk plays the ten of hearts.
You take the trick.
The clerk says, “Lina Rossi is out of hearts.”
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 1.
Clubs are trump.
Your hand: queen of clubs, nine of diamonds.

1. Play the queen of clubs.
2. Play the nine of diamonds.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♣ 9♦                           │
│ trumps ♣ · score 1 to 1                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of clubs.
The clerk plays the ace of clubs.
Lina Rossi plays the king of diamonds.
The guest plays the jack of clubs.
The guest takes the trick.
The guest plays the queen of diamonds.
Lina Rossi says, “Clubs look heavy over there.”
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 1.
Clubs are trump.
On the table: The guest played the queen of diamonds.
Your hand: nine of diamonds.

1. Play the nine of diamonds.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♦                              │
│ On the table: Q♦                           │
│ trumps ♣ · score 1 to 1                    │
└────────────────────────────────────────────┘

> euchre 1

You play the nine of diamonds.
The clerk plays the nine of clubs.
Lina Rossi plays the king of spades.
The clerk takes the trick.
The other side makes it, for one point.
Lina Rossi deals with a quick riffle.
The ace of clubs is turned up.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 2.
Your hand: nine of clubs, nine of diamonds, ace of hearts, queen of spades, jack of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♣ 9♦ Q♠ J♠ A♥                  │
│ score 1 to 2                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 2.
Your hand: nine of clubs, nine of diamonds, ace of hearts, queen of spades, jack of spades.

1. I'll pass.
2. Make it diamonds.
3. Make it hearts.
4. Make it spades.
5. Say nothing.
6. Let my character play.

> euchre 1

You pass.
The clerk passes.
Lina Rossi names diamonds.
The guest plays the ten of hearts.
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 2.
Diamonds are trump.
On the table: The guest played the ten of hearts.
Your hand: nine of diamonds, nine of clubs, ace of hearts, queen of spades, jack of spades.

1. Play the ace of hearts.
2. Say nothing.
3. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♣ 9♦ Q♠ J♠ A♥                  │
│ On the table: 10♥                          │
│ trumps ♦ · score 1 to 2                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ace of hearts.
The clerk plays the nine of hearts.
Lina Rossi plays the ten of clubs.
You take the trick.
The clerk says, “Your lead.”
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 2.
Diamonds are trump.
Your hand: nine of diamonds, nine of clubs, queen of spades, jack of spades.

1. Play the nine of diamonds.
2. Play the nine of clubs.
3. Play the queen of spades.
4. Play the jack of spades.
5. Nice trick.
6. Lucky again.
7. Say nothing.
8. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♣ 9♦ Q♠ J♠                     │
│ trumps ♦ · score 1 to 2                    │
└────────────────────────────────────────────┘

> euchre 6

You say, “Lucky again.”
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 2.
Diamonds are trump.
Your hand: nine of diamonds, nine of clubs, queen of spades, jack of spades.

1. Play the nine of diamonds.
2. Play the nine of clubs.
3. Play the queen of spades.
4. Play the jack of spades.
5. Nice trick.
6. Lucky again.
7. Say nothing.
8. Let my character play.

> euchre 1

You play the nine of diamonds.
The clerk plays the ten of diamonds.
Lina Rossi plays the jack of hearts.
The guest plays the jack of diamonds.
The guest takes the trick.
The guest plays the ten of spades.
The clerk says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 2.
Diamonds are trump.
On the table: The guest played the ten of spades.
Your hand: nine of clubs, queen of spades, jack of spades.

1. Play the queen of spades.
2. Play the jack of spades.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♣ Q♠ J♠                        │
│ On the table: 10♠                          │
│ trumps ♦ · score 1 to 2                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of spades.
The clerk plays the nine of spades.
Lina Rossi plays the jack of clubs.
You take the trick.
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 2.
Diamonds are trump.
Your hand: nine of clubs, jack of spades.

1. Play the nine of clubs.
2. Play the jack of spades.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♣ J♠                           │
│ trumps ♦ · score 1 to 2                    │
└────────────────────────────────────────────┘

> euchre 1

You play the nine of clubs.
The clerk plays the queen of clubs.
Lina Rossi plays the queen of diamonds.
The guest plays the king of clubs.
Lina Rossi takes the trick.
Lina Rossi plays the ace of diamonds.
The guest plays the queen of hearts.
The clerk says, “Diamonds look heavy over there.”
Euchre. You and Lina Rossi against the clerk and the guest. 1 to 2.
Diamonds are trump.
On the table: Lina Rossi played the ace of diamonds. The guest played the queen of hearts.
Your hand: jack of spades.

1. Play the jack of spades.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♠                              │
│ On the table: A♦ Q♥                        │
│ trumps ♦ · score 1 to 2                    │
└────────────────────────────────────────────┘

> euchre 1

You play the jack of spades.
The clerk plays the ace of spades.
Lina Rossi takes the trick.
Your side makes it, for one point.
The queen of diamonds is turned up.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 2.
Your hand: jack of clubs, ten of diamonds, ace of hearts, king of hearts, ace of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♣ 10♦ A♥ A♠ K♥                 │
│ score 2 to 2                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 2.
Your hand: jack of clubs, ten of diamonds, ace of hearts, king of hearts, ace of spades.

1. I'll pass.
2. Make it clubs.
3. Make it hearts.
4. Make it spades.
5. Say nothing.
6. Let my character play.

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest names hearts.
The clerk says, “Your lead.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 2.
Hearts are trump.
Your hand: ace of hearts, king of hearts, jack of clubs, ten of diamonds, ace of spades.

1. Play the ace of hearts.
2. Play the king of hearts.
3. Play the jack of clubs.
4. Play the ten of diamonds.
5. Play the ace of spades.
6. Say nothing.
7. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♣ 10♦ A♥ A♠ K♥                 │
│ trumps ♥ · score 2 to 2                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ace of hearts.
The clerk plays the jack of spades.
Lina Rossi plays the queen of hearts.
The guest plays the nine of hearts.
You take the trick.
The clerk says, “Your lead.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 2.
Hearts are trump.
Your hand: king of hearts, jack of clubs, ten of diamonds, ace of spades.

1. Play the king of hearts.
2. Play the jack of clubs.
3. Play the ten of diamonds.
4. Play the ace of spades.
5. Nice trick.
6. Lucky again.
7. Say nothing.
8. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♣ 10♦ A♠ K♥                    │
│ trumps ♥ · score 2 to 2                    │
└────────────────────────────────────────────┘

> euchre 5

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 2.
Hearts are trump.
Your hand: king of hearts, jack of clubs, ten of diamonds, ace of spades.

1. Play the king of hearts.
2. Play the jack of clubs.
3. Play the ten of diamonds.
4. Play the ace of spades.
5. Nice trick.
6. Lucky again.
7. Say nothing.
8. Let my character play.

> euchre 1

You play the king of hearts.
The clerk plays the nine of diamonds.
Lina Rossi plays the jack of diamonds.
The guest plays the jack of hearts.
The guest takes the trick.
The guest plays the nine of spades.
The guest says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 2.
Hearts are trump.
On the table: The guest played the nine of spades.
Your hand: jack of clubs, ten of diamonds, ace of spades.

1. Play the ace of spades.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♣ 10♦ A♠                       │
│ On the table: 9♠                           │
│ trumps ♥ · score 2 to 2                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ace of spades.
The clerk plays the king of spades.
Lina Rossi plays the queen of spades.
You take the trick.
The guest says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 2.
Hearts are trump.
Your hand: jack of clubs, ten of diamonds.

1. Play the jack of clubs.
2. Play the ten of diamonds.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.

  • In the bakery doorway: the baker and the porter.
  • The baker is smiling.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: J♣ 10♦                          │
│ trumps ♥ · score 2 to 2                    │
└────────────────────────────────────────────┘

> euchre 1

You play the jack of clubs.
The clerk plays the king of clubs.
Lina Rossi plays the nine of clubs.
The guest plays the ace of clubs.
The guest takes the trick.
The guest plays the ten of spades.
Lina Rossi says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 2.
Hearts are trump.
On the table: The guest played the ten of spades.
Your hand: ten of diamonds.

1. Play the ten of diamonds.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.

  • To the northeast: the baker and the porter.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♦                             │
│ On the table: 10♠                          │
│ trumps ♥ · score 2 to 2                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ten of diamonds.
The clerk plays the ten of clubs.
Lina Rossi plays the ace of diamonds.
The guest takes the trick.
The other side makes it, for one point.
The nine of clubs is turned up.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 3.
Your hand: ace of clubs, queen of clubs, king of diamonds, ten of diamonds, ten of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: A♣ Q♣ 10♦ 10♠ K♦                │
│ score 2 to 3                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk names hearts.
The clerk plays the nine of spades.
Lina Rossi plays the jack of spades.
The guest plays the queen of spades.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 3.
Hearts are trump.
On the table: The clerk played the nine of spades. Lina Rossi played the jack of spades. The guest played the queen of spades.
Your hand: ace of clubs, queen of clubs, king of diamonds, ten of diamonds, ten of spades.

1. Play the ten of spades.
2. Say nothing.
3. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: A♣ Q♣ 10♦ 10♠ K♦                │
│ On the table: 9♠ J♠ Q♠                     │
│ trumps ♥ · score 2 to 3                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ten of spades.
The guest takes the trick.
The guest plays the ten of clubs.
Lina Rossi says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 3.
Hearts are trump.
On the table: The guest played the ten of clubs.
Your hand: ace of clubs, queen of clubs, king of diamonds, ten of diamonds.

1. Play the ace of clubs.
2. Play the queen of clubs.
3. Nice trick.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: A♣ Q♣ 10♦ K♦                    │
│ On the table: 10♣                          │
│ trumps ♥ · score 2 to 3                    │
└────────────────────────────────────────────┘

> euchre 3

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 3.
Hearts are trump.
On the table: The guest played the ten of clubs.
Your hand: ace of clubs, queen of clubs, king of diamonds, ten of diamonds.

1. Play the ace of clubs.
2. Play the queen of clubs.
3. Nice trick.
4. Say nothing.
5. Let my character play.

> euchre 1

You play the ace of clubs.
The clerk plays the nine of hearts.
Lina Rossi plays the king of clubs.
The clerk takes the trick.
The clerk plays the king of spades.
Lina Rossi plays the ace of hearts.
The guest plays the ace of spades.
The guest says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 3.
Hearts are trump.
On the table: The clerk played the king of spades. Lina Rossi played the ace of hearts. The guest played the ace of spades.
Your hand: queen of clubs, king of diamonds, ten of diamonds.

1. Play the queen of clubs.
2. Play the king of diamonds.
3. Play the ten of diamonds.
4. Nice trick.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♣ 10♦ K♦                       │
│ On the table: K♠ A♥ A♠                     │
│ trumps ♥ · score 2 to 3                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of clubs.
Lina Rossi takes the trick.
Lina Rossi plays the ace of diamonds.
The guest plays the ten of hearts.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 3.
Hearts are trump.
On the table: Lina Rossi played the ace of diamonds. The guest played the ten of hearts.
Your hand: king of diamonds, ten of diamonds.

1. Play the king of diamonds.
2. Play the ten of diamonds.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♦ K♦                          │
│ On the table: A♦ 10♥                       │
│ trumps ♥ · score 2 to 3                    │
└────────────────────────────────────────────┘

> euchre 1

You play the king of diamonds.
The clerk plays the queen of hearts.
The clerk takes the trick.
The clerk plays the jack of hearts.
Lina Rossi plays the king of hearts.
The guest plays the jack of diamonds.
Lina Rossi says, “Oskar Novak is out of spades.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 3.
Hearts are trump.
On the table: The clerk played the jack of hearts. Lina Rossi played the king of hearts. The guest played the jack of diamonds.
Your hand: ten of diamonds.

1. Play the ten of diamonds.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♦                             │
│ On the table: J♥ K♥ J♦                     │
│ trumps ♥ · score 2 to 3                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ten of diamonds.
The clerk takes the trick.
The other side makes it, for one point.
The jack of clubs is turned up.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 4.
Your hand: ace of clubs, ten of clubs, king of diamonds, ten of diamonds, ten of hearts.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♥ 10♦ K♦ 10♣ A♣               │
│ score 2 to 4                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 4.
Your hand: ace of clubs, ten of clubs, king of diamonds, ten of diamonds, ten of hearts.

1. I'll pass.
2. Make it diamonds.
3. Make it hearts.
4. Make it spades.
5. Say nothing.
6. Let my character play.

> euchre 1

You pass.
The clerk names spades.
Lina Rossi plays the nine of diamonds.
The guest plays the queen of diamonds.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 4.
Spades are trump.
On the table: Lina Rossi played the nine of diamonds. The guest played the queen of diamonds.
Your hand: ace of clubs, ten of clubs, king of diamonds, ten of diamonds, ten of hearts.

1. Play the king of diamonds.
2. Play the ten of diamonds.
3. Say nothing.
4. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♥ 10♦ K♦ 10♣ A♣               │
│ On the table: 9♦ Q♦                        │
│ trumps ♠ · score 2 to 4                    │
└────────────────────────────────────────────┘

> euchre 1

You play the king of diamonds.
The clerk plays the nine of spades.
The clerk takes the trick.
The clerk plays the queen of hearts.
Lina Rossi plays the king of hearts.
The guest plays the jack of hearts.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 4.
Spades are trump.
On the table: The clerk played the queen of hearts. Lina Rossi played the king of hearts. The guest played the jack of hearts.
Your hand: ace of clubs, ten of clubs, ten of diamonds, ten of hearts.

1. Play the ten of hearts.
2. Nice trick.
3. Say nothing.
4. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♥ 10♦ 10♣ A♣                  │
│ On the table: Q♥ K♥ J♥                     │
│ trumps ♠ · score 2 to 4                    │
└────────────────────────────────────────────┘

> euchre 2

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 4.
Spades are trump.
On the table: The clerk played the queen of hearts. Lina Rossi played the king of hearts. The guest played the jack of hearts.
Your hand: ace of clubs, ten of clubs, ten of diamonds, ten of hearts.

1. Play the ten of hearts.
2. Nice trick.
3. Say nothing.
4. Let my character play.

> euchre 1

You play the ten of hearts.
Lina Rossi takes the trick.
Lina Rossi plays the nine of hearts.
The guest plays the ace of hearts.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 4.
Spades are trump.
On the table: Lina Rossi played the nine of hearts. The guest played the ace of hearts.
Your hand: ace of clubs, ten of clubs, ten of diamonds.

1. Play the ace of clubs.
2. Play the ten of clubs.
3. Play the ten of diamonds.
4. Nice trick.
5. Lucky again.
6. Say nothing.
7. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♦ 10♣ A♣                      │
│ On the table: 9♥ A♥                        │
│ trumps ♠ · score 2 to 4                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ace of clubs.
The clerk plays the king of spades.
The clerk takes the trick.
The clerk plays the ten of spades.
Lina Rossi plays the ace of spades.
The guest plays the jack of spades.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 4.
Spades are trump.
On the table: The clerk played the ten of spades. Lina Rossi played the ace of spades. The guest played the jack of spades.
Your hand: ten of clubs, ten of diamonds.

1. Play the ten of clubs.
2. Play the ten of diamonds.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♦ 10♣                         │
│ On the table: 10♠ A♠ J♠                    │
│ trumps ♠ · score 2 to 4                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ten of clubs.
The guest takes the trick.
The guest plays the queen of clubs.
The clerk says, “Oskar Novak is out of hearts.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 4.
Spades are trump.
On the table: The guest played the queen of clubs.
Your hand: ten of diamonds.

1. Play the ten of diamonds.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♦                             │
│ On the table: Q♣                           │
│ trumps ♠ · score 2 to 4                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ten of diamonds.
The clerk plays the queen of spades.
Lina Rossi plays the nine of clubs.
The clerk takes the trick.
The other side makes it, for one point.
Lina Rossi deals with a quick riffle.
The nine of clubs is turned up.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 5.
Your hand: queen of clubs, jack of clubs, jack of hearts, king of spades, queen of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♠ Q♣ K♠ J♥ J♣                  │
│ score 2 to 5                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 5.
Your hand: queen of clubs, jack of clubs, jack of hearts, king of spades, queen of spades.

1. I'll pass.
2. Make it diamonds.
3. Make it hearts.
4. Make it spades.
5. Say nothing.
6. Let my character play.

> euchre 1

You pass.
The clerk names diamonds.
The guest plays the ace of hearts.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 5.
Diamonds are trump.
On the table: The guest played the ace of hearts.
Your hand: jack of hearts, queen of clubs, jack of clubs, king of spades, queen of spades.

1. Play the jack of hearts.
2. Play the queen of clubs.
3. Play the jack of clubs.
4. Play the king of spades.
5. Play the queen of spades.
6. Say nothing.
7. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♠ Q♣ K♠ J♥ J♣                  │
│ On the table: A♥                           │
│ trumps ♦ · score 2 to 5                    │
└────────────────────────────────────────────┘

> euchre 1

You play the jack of hearts.
The clerk plays the jack of diamonds.
Lina Rossi plays the ten of hearts.
The clerk takes the trick.
The clerk plays the ten of spades.
Lina Rossi plays the ace of spades.
The guest plays the king of clubs.
Lina Rossi says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 5.
Diamonds are trump.
On the table: The clerk played the ten of spades. Lina Rossi played the ace of spades. The guest played the king of clubs.
Your hand: queen of clubs, jack of clubs, king of spades, queen of spades.

1. Play the king of spades.
2. Play the queen of spades.
3. Nice trick.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♠ Q♣ K♠ J♣                     │
│ On the table: 10♠ A♠ K♣                    │
│ trumps ♦ · score 2 to 5                    │
└────────────────────────────────────────────┘

> euchre 3

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 5.
Diamonds are trump.
On the table: The clerk played the ten of spades. Lina Rossi played the ace of spades. The guest played the king of clubs.
Your hand: queen of clubs, jack of clubs, king of spades, queen of spades.

1. Play the king of spades.
2. Play the queen of spades.
3. Nice trick.
4. Say nothing.
5. Let my character play.

> euchre 1

You play the king of spades.
Lina Rossi takes the trick.
Lina Rossi plays the ten of clubs.
The guest plays the ace of clubs.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 5.
Diamonds are trump.
On the table: Lina Rossi played the ten of clubs. The guest played the ace of clubs.
Your hand: queen of clubs, jack of clubs, queen of spades.

1. Play the queen of clubs.
2. Play the jack of clubs.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♠ Q♣ J♣                        │
│ On the table: 10♣ A♣                       │
│ trumps ♦ · score 2 to 5                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of clubs.
The clerk plays the jack of spades.
The guest takes the trick.
The guest plays the queen of diamonds.
Lina Rossi says, “Oskar Novak is out of hearts.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 5.
Diamonds are trump.
On the table: The guest played the queen of diamonds.
Your hand: jack of clubs, queen of spades.

1. Play the jack of clubs.
2. Play the queen of spades.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♠ J♣                           │
│ On the table: Q♦                           │
│ trumps ♦ · score 2 to 5                    │
└────────────────────────────────────────────┘

> euchre 1

You play the jack of clubs.
The clerk plays the ten of diamonds.
Lina Rossi plays the nine of diamonds.
The guest takes the trick.
The guest plays the king of diamonds.
The clerk says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 5.
Diamonds are trump.
On the table: The guest played the king of diamonds.
Your hand: queen of spades.

1. Play the queen of spades.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♠                              │
│ On the table: K♦                           │
│ trumps ♦ · score 2 to 5                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of spades.
The clerk plays the ace of diamonds.
Lina Rossi plays the queen of hearts.
The clerk takes the trick.
The other side makes it, for one point.
The ten of clubs is turned up.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 6.
Your hand: king of clubs, nine of diamonds, ace of hearts, queen of hearts, jack of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: K♣ J♠ Q♥ 9♦ A♥                  │
│ score 2 to 6                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 6.
Your hand: king of clubs, nine of diamonds, ace of hearts, queen of hearts, jack of spades.

1. I'll pass.
2. Make it diamonds.
3. Make it hearts.
4. Make it spades.
5. Say nothing.
6. Let my character play.

> euchre 1

You pass.
The clerk names diamonds.
Lina Rossi says, “Your lead.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 6.
Diamonds are trump.
Your hand: nine of diamonds, king of clubs, ace of hearts, queen of hearts, jack of spades.

1. Play the nine of diamonds.
2. Play the king of clubs.
3. Play the ace of hearts.
4. Play the queen of hearts.
5. Play the jack of spades.
6. Say nothing.
7. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: K♣ J♠ Q♥ 9♦ A♥                  │
│ trumps ♦ · score 2 to 6                    │
└────────────────────────────────────────────┘

> euchre 1

You play the nine of diamonds.
The clerk plays the king of diamonds.
Lina Rossi plays the nine of hearts.
The guest plays the queen of diamonds.
The clerk takes the trick.
The clerk plays the ten of spades.
Lina Rossi plays the queen of spades.
The guest plays the jack of hearts.
Lina Rossi says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 6.
Diamonds are trump.
On the table: The clerk played the ten of spades. Lina Rossi played the queen of spades. The guest played the jack of hearts.
Your hand: king of clubs, ace of hearts, queen of hearts, jack of spades.

1. Play the jack of spades.
2. Nice trick.
3. Say nothing.
4. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: K♣ J♠ Q♥ A♥                     │
│ On the table: 10♠ Q♠ J♥                    │
│ trumps ♦ · score 2 to 6                    │
└────────────────────────────────────────────┘

> euchre 2

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 6.
Diamonds are trump.
On the table: The clerk played the ten of spades. Lina Rossi played the queen of spades. The guest played the jack of hearts.
Your hand: king of clubs, ace of hearts, queen of hearts, jack of spades.

1. Play the jack of spades.
2. Nice trick.
3. Say nothing.
4. Let my character play.

> euchre 1

You play the jack of spades.
The guest takes the trick.
The guest plays the nine of clubs.
The guest says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 6.
Diamonds are trump.
On the table: The guest played the nine of clubs.
Your hand: king of clubs, ace of hearts, queen of hearts.

1. Play the king of clubs.
2. Nice trick.
3. Say nothing.
4. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: K♣ Q♥ A♥                        │
│ On the table: 9♣                           │
│ trumps ♦ · score 2 to 6                    │
└────────────────────────────────────────────┘

> euchre 1

You play the king of clubs.
The clerk plays the ace of diamonds.
Lina Rossi plays the ten of hearts.
The clerk takes the trick.
The clerk plays the king of spades.
Lina Rossi plays the ace of spades.
The guest plays the jack of clubs.
Lina Rossi says, “The clerk is out of clubs.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 6.
Diamonds are trump.
On the table: The clerk played the king of spades. Lina Rossi played the ace of spades. The guest played the jack of clubs.
Your hand: ace of hearts, queen of hearts.

1. Play the ace of hearts.
2. Play the queen of hearts.
3. Nice trick.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♥ A♥                           │
│ On the table: K♠ A♠ J♣                     │
│ trumps ♦ · score 2 to 6                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ace of hearts.
Lina Rossi takes the trick.
Lina Rossi plays the king of hearts.
The guest plays the queen of clubs.
The clerk says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 6.
Diamonds are trump.
On the table: Lina Rossi played the king of hearts. The guest played the queen of clubs.
Your hand: queen of hearts.

1. Play the queen of hearts.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♥                              │
│ On the table: K♥ Q♣                        │
│ trumps ♦ · score 2 to 6                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of hearts.
The clerk plays the jack of diamonds.
The clerk takes the trick.
The other side makes it, for one point.
The king of diamonds is turned up.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 7.
Your hand: queen of clubs, jack of clubs, ace of hearts, ace of spades, king of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: K♠ Q♣ J♣ A♥ A♠                  │
│ score 2 to 7                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 7.
Your hand: queen of clubs, jack of clubs, ace of hearts, ace of spades, king of spades.
┌─ Euchre table ─────────────────────────────┐
│ Seats: you · ▸ the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: K♠ Q♣ J♣ A♥ A♠                  │
│ score 2 to 7                               │
└────────────────────────────────────────────┘

> euchre

The clerk names spades.
The clerk plays the jack of spades.
Lina Rossi plays the nine of hearts.
The guest plays the nine of spades.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 7.
Spades are trump.
On the table: The clerk played the jack of spades. Lina Rossi played the nine of hearts. The guest played the nine of spades.
Your hand: jack of clubs, ace of spades, king of spades, queen of clubs, ace of hearts.

1. Play the jack of clubs.
2. Play the ace of spades.
3. Play the king of spades.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: K♠ Q♣ J♣ A♥ A♠                  │
│ On the table: J♠ 9♥ 9♠                     │
│ trumps ♠ · score 2 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the jack of clubs.
The clerk takes the trick.
The clerk plays the nine of clubs.
Lina Rossi plays the ten of clubs.
The guest plays the ten of hearts.
The clerk says, “Lina Rossi is out of spades.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 7.
Spades are trump.
On the table: The clerk played the nine of clubs. Lina Rossi played the ten of clubs. The guest played the ten of hearts.
Your hand: ace of spades, king of spades, queen of clubs, ace of hearts.

1. Play the queen of clubs.
2. Nice trick.
3. Say nothing.
4. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: K♠ Q♣ A♥ A♠                     │
│ On the table: 9♣ 10♣ 10♥                   │
│ trumps ♠ · score 2 to 7                    │
└────────────────────────────────────────────┘

> euchre 2

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 7.
Spades are trump.
On the table: The clerk played the nine of clubs. Lina Rossi played the ten of clubs. The guest played the ten of hearts.
Your hand: ace of spades, king of spades, queen of clubs, ace of hearts.

1. Play the queen of clubs.
2. Nice trick.
3. Say nothing.
4. Let my character play.

> euchre 1

You play the queen of clubs.
You take the trick.
Lina Rossi says, “The guest is out of clubs.”
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 7.
Spades are trump.
Your hand: ace of spades, king of spades, ace of hearts.

1. Play the ace of spades.
2. Play the king of spades.
3. Play the ace of hearts.
4. Nice trick.
5. Lucky again.
6. Say nothing.
7. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: K♠ A♥ A♠                        │
│ trumps ♠ · score 2 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ace of spades.
The clerk plays the ten of spades.
Lina Rossi plays the jack of hearts.
The guest plays the jack of diamonds.
You take the trick.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 7.
Spades are trump.
Your hand: king of spades, ace of hearts.

1. Play the king of spades.
2. Play the ace of hearts.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: K♠ A♥                           │
│ trumps ♠ · score 2 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the king of spades.
The clerk plays the queen of spades.
Lina Rossi plays the queen of hearts.
The guest plays the queen of diamonds.
You take the trick.
Euchre. You and Lina Rossi against the clerk and the guest. 2 to 7.
Spades are trump.
Your hand: ace of hearts.

1. Play the ace of hearts.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: A♥                              │
│ trumps ♠ · score 2 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ace of hearts.
The clerk plays the king of clubs.
Lina Rossi plays the ace of clubs.
The guest plays the ace of diamonds.
You take the trick.
Your side euchres them, for two points.
The queen of diamonds is turned up.
Lina Rossi goes alone.
The clerk picks up the queen of diamonds.
The clerk discards.
Lina Rossi plays the jack of spades.
The guest plays the queen of spades.
The clerk plays the ten of spades.
The guest takes the trick.
The guest plays the nine of clubs.
The clerk plays the ten of clubs.
Lina Rossi plays the king of spades.
The clerk takes the trick.
The clerk plays the ace of clubs.
Lina Rossi plays the ten of diamonds.
The guest plays the queen of clubs.
Lina Rossi takes the trick.
Lina Rossi plays the ace of diamonds.
The guest plays the ten of hearts.
The clerk plays the queen of diamonds.
Lina Rossi takes the trick.
Lina Rossi plays the jack of hearts.
The guest plays the ace of spades.
The clerk plays the queen of hearts.
Lina Rossi takes the trick.
Your side makes it, for one point.
Lina Rossi deals with a quick riffle.
The nine of spades is turned up.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 5 to 7.
Your hand: queen of clubs, king of diamonds, ten of diamonds, nine of diamonds, jack of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♦ Q♣ J♠ K♦ 10♦                 │
│ score 5 to 7                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 5 to 7.
Your hand: queen of clubs, king of diamonds, ten of diamonds, nine of diamonds, jack of spades.

1. I'll pass.
2. Make it clubs.
3. Make it diamonds.
4. Make it hearts.
5. Say nothing.
6. Let my character play.

> euchre 1

You pass.
The clerk passes.
Lina Rossi names hearts.
The guest plays the nine of clubs.
Euchre. You and Lina Rossi against the clerk and the guest. 5 to 7.
Hearts are trump.
On the table: The guest played the nine of clubs.
Your hand: queen of clubs, king of diamonds, ten of diamonds, nine of diamonds, jack of spades.

1. Play the queen of clubs.
2. Say nothing.
3. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♦ Q♣ J♠ K♦ 10♦                 │
│ On the table: 9♣                           │
│ trumps ♥ · score 5 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of clubs.
The clerk plays the ace of clubs.
Lina Rossi plays the jack of clubs.
The clerk takes the trick.
The clerk plays the king of spades.
Lina Rossi plays the nine of hearts.
The guest plays the ten of spades.
Euchre. You and Lina Rossi against the clerk and the guest. 5 to 7.
Hearts are trump.
On the table: The clerk played the king of spades. Lina Rossi played the nine of hearts. The guest played the ten of spades.
Your hand: king of diamonds, ten of diamonds, nine of diamonds, jack of spades.

1. Play the jack of spades.
2. Nice trick.
3. Say nothing.
4. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♦ J♠ K♦ 10♦                    │
│ On the table: K♠ 9♥ 10♠                    │
│ trumps ♥ · score 5 to 7                    │
└────────────────────────────────────────────┘

> euchre 2

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 5 to 7.
Hearts are trump.
On the table: The clerk played the king of spades. Lina Rossi played the nine of hearts. The guest played the ten of spades.
Your hand: king of diamonds, ten of diamonds, nine of diamonds, jack of spades.

1. Play the jack of spades.
2. Nice trick.
3. Say nothing.
4. Let my character play.

> euchre 1

You play the jack of spades.
Lina Rossi takes the trick.
Lina Rossi plays the king of clubs.
The guest plays the ten of clubs.
Euchre. You and Lina Rossi against the clerk and the guest. 5 to 7.
Hearts are trump.
On the table: Lina Rossi played the king of clubs. The guest played the ten of clubs.
Your hand: king of diamonds, ten of diamonds, nine of diamonds.

1. Play the king of diamonds.
2. Play the ten of diamonds.
3. Play the nine of diamonds.
4. Nice trick.
5. Lucky again.
6. Say nothing.
7. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♦ K♦ 10♦                       │
│ On the table: K♣ 10♣                       │
│ trumps ♥ · score 5 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the king of diamonds.
The clerk plays the queen of spades.
Lina Rossi takes the trick.
Lina Rossi plays the queen of hearts.
The guest plays the king of hearts.
The clerk says, “Hearts look heavy over there.”
Euchre. You and Lina Rossi against the clerk and the guest. 5 to 7.
Hearts are trump.
On the table: Lina Rossi played the queen of hearts. The guest played the king of hearts.
Your hand: ten of diamonds, nine of diamonds.

1. Play the ten of diamonds.
2. Play the nine of diamonds.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♦ 10♦                          │
│ On the table: Q♥ K♥                        │
│ trumps ♥ · score 5 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ten of diamonds.
The clerk plays the queen of diamonds.
The guest takes the trick.
The guest plays the ace of spades.
The guest says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 5 to 7.
Hearts are trump.
On the table: The guest played the ace of spades.
Your hand: nine of diamonds.

1. Play the nine of diamonds.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♦                              │
│ On the table: A♠                           │
│ trumps ♥ · score 5 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the nine of diamonds.
The clerk plays the ace of diamonds.
Lina Rossi plays the ace of hearts.
Lina Rossi takes the trick.
Your side makes it, for one point.
The ace of clubs is turned up.
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 7.
Your hand: nine of clubs, ten of diamonds, queen of hearts, nine of hearts, nine of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♣ 10♦ 9♠ 9♥ Q♥                 │
│ score 6 to 7                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 7.
Your hand: nine of clubs, ten of diamonds, queen of hearts, nine of hearts, nine of spades.

1. I'll pass.
2. Make it diamonds.
3. Make it hearts.
4. Make it spades.
5. Say nothing.
6. Let my character play.

> euchre 1

You pass.
The clerk names spades.
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 7.
Spades are trump.
Your hand: nine of spades, nine of clubs, ten of diamonds, queen of hearts, nine of hearts.

1. Play the nine of spades.
2. Play the nine of clubs.
3. Play the ten of diamonds.
4. Play the queen of hearts.
5. Play the nine of hearts.
6. Say nothing.
7. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♣ 10♦ 9♠ 9♥ Q♥                 │
│ trumps ♠ · score 6 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the nine of spades.
The clerk plays the ten of spades.
Lina Rossi plays the king of spades.
The guest plays the ace of spades.
The guest takes the trick.
The guest plays the ten of clubs.
The guest says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 7.
Spades are trump.
On the table: The guest played the ten of clubs.
Your hand: nine of clubs, ten of diamonds, queen of hearts, nine of hearts.

1. Play the nine of clubs.
2. Nice trick.
3. Say nothing.
4. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♣ 10♦ 9♥ Q♥                    │
│ On the table: 10♣                          │
│ trumps ♠ · score 6 to 7                    │
└────────────────────────────────────────────┘

> euchre 2

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 7.
Spades are trump.
On the table: The guest played the ten of clubs.
Your hand: nine of clubs, ten of diamonds, queen of hearts, nine of hearts.

1. Play the nine of clubs.
2. Nice trick.
3. Say nothing.
4. Let my character play.

> euchre 1

You play the nine of clubs.
The clerk plays the nine of diamonds.
Lina Rossi plays the ten of hearts.
The guest takes the trick.
The guest plays the jack of diamonds.
Lina Rossi says, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 7.
Spades are trump.
On the table: The guest played the jack of diamonds.
Your hand: ten of diamonds, queen of hearts, nine of hearts.

1. Play the ten of diamonds.
2. Nice trick.
3. Say nothing.
4. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♦ 9♥ Q♥                       │
│ On the table: J♦                           │
│ trumps ♠ · score 6 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ten of diamonds.
The clerk plays the jack of hearts.
Lina Rossi plays the king of diamonds.
Lina Rossi takes the trick.
Lina Rossi plays the queen of diamonds.
The guest plays the jack of clubs.
The clerk says, “Lina Rossi is out of clubs.”
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 7.
Spades are trump.
On the table: Lina Rossi played the queen of diamonds. The guest played the jack of clubs.
Your hand: queen of hearts, nine of hearts.

1. Play the queen of hearts.
2. Play the nine of hearts.
3. Nice trick.
4. Lucky again.
5. Say nothing.
6. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♥ Q♥                           │
│ On the table: Q♦ J♣                        │
│ trumps ♠ · score 6 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of hearts.
The clerk plays the queen of spades.
The guest takes the trick.
The guest plays the king of clubs.
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 7.
Spades are trump.
On the table: The guest played the king of clubs.
Your hand: nine of hearts.

1. Play the nine of hearts.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 9♥                              │
│ On the table: K♣                           │
│ trumps ♠ · score 6 to 7                    │
└────────────────────────────────────────────┘

> euchre 1

You play the nine of hearts.
The clerk plays the jack of spades.
Lina Rossi plays the king of hearts.
The clerk takes the trick.
The other side makes it, for one point.
The ace of clubs is turned up.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 8.
Your hand: king of clubs, queen of clubs, ten of clubs, queen of hearts, queen of spades.

1. I'll pass.
2. Pick it up.
3. I'll go alone.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♥ Q♣ 10♣ Q♠ K♣                 │
│ score 6 to 8                               │
└────────────────────────────────────────────┘

> euchre 1

You pass.
The clerk passes.
Lina Rossi passes.
The guest passes.
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 8.
Your hand: king of clubs, queen of clubs, ten of clubs, queen of hearts, queen of spades.

1. Make it diamonds.
2. Make it hearts.
3. Make it spades.
4. Say nothing.
5. Let my character play.

> euchre 1

You name diamonds.
The clerk plays the ace of hearts.
Lina Rossi plays the ten of hearts.
The guest plays the nine of hearts.
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 8.
Diamonds are trump.
On the table: The clerk played the ace of hearts. Lina Rossi played the ten of hearts. The guest played the nine of hearts.
Your hand: king of clubs, queen of clubs, ten of clubs, queen of hearts, queen of spades.

1. Play the queen of hearts.
2. Say nothing.
3. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♥ Q♣ 10♣ Q♠ K♣                 │
│ On the table: A♥ 10♥ 9♥                    │
│ trumps ♦ · score 6 to 8                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of hearts.
The clerk takes the trick.
The clerk plays the jack of clubs.
Lina Rossi plays the ten of diamonds.
The guest plays the jack of hearts.
The guest says, “Lucky again.”
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 8.
Diamonds are trump.
On the table: The clerk played the jack of clubs. Lina Rossi played the ten of diamonds. The guest played the jack of hearts.
Your hand: king of clubs, queen of clubs, ten of clubs, queen of spades.

1. Play the king of clubs.
2. Play the queen of clubs.
3. Play the ten of clubs.
4. Nice trick.
5. Say nothing.
6. Let my character play.

  • In the bakery doorway: the baker and the porter.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♣ 10♣ Q♠ K♣                    │
│ On the table: J♣ 10♦ J♥                    │
│ trumps ♦ · score 6 to 8                    │
└────────────────────────────────────────────┘

> euchre 4

You say, “Nice trick.”
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 8.
Diamonds are trump.
On the table: The clerk played the jack of clubs. Lina Rossi played the ten of diamonds. The guest played the jack of hearts.
Your hand: king of clubs, queen of clubs, ten of clubs, queen of spades.

1. Play the king of clubs.
2. Play the queen of clubs.
3. Play the ten of clubs.
4. Nice trick.
5. Say nothing.
6. Let my character play.

> euchre 1

You play the king of clubs.
The guest takes the trick.
The guest plays the ten of spades.
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 8.
Diamonds are trump.
On the table: The guest played the ten of spades.
Your hand: queen of clubs, ten of clubs, queen of spades.

1. Play the queen of spades.
2. Nice trick.
3. Say nothing.
4. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♣ 10♣ Q♠                       │
│ On the table: 10♠                          │
│ trumps ♦ · score 6 to 8                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of spades.
The clerk plays the king of spades.
Lina Rossi plays the nine of spades.
The clerk takes the trick.
The clerk plays the king of hearts.
Lina Rossi plays the king of diamonds.
The guest plays the ace of spades.
The clerk says, “Diamonds look heavy over there.”
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 8.
Diamonds are trump.
On the table: The clerk played the king of hearts. Lina Rossi played the king of diamonds. The guest played the ace of spades.
Your hand: queen of clubs, ten of clubs.

1. Play the queen of clubs.
2. Play the ten of clubs.
3. Nice trick.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: Q♣ 10♣                          │
│ On the table: K♥ K♦ A♠                     │
│ trumps ♦ · score 6 to 8                    │
└────────────────────────────────────────────┘

> euchre 1

You play the queen of clubs.
Lina Rossi takes the trick.
Lina Rossi plays the jack of spades.
The guest plays the jack of diamonds.
The clerk says, “Oskar Novak is out of hearts.”
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 8.
Diamonds are trump.
On the table: Lina Rossi played the jack of spades. The guest played the jack of diamonds.
Your hand: ten of clubs.

1. Play the ten of clubs.
2. Nice trick.
3. Lucky again.
4. Say nothing.
5. Let my character play.
┌─ Euchre table ─────────────────────────────┐
│ Seats: ▸ you · the clerk · Lina Rossi ·    │
│        the guest                           │
│ Your hand: 10♣                             │
│ On the table: J♠ J♦                        │
│ trumps ♦ · score 6 to 8                    │
└────────────────────────────────────────────┘

> euchre 1

You play the ten of clubs.
The clerk plays the nine of diamonds.
The guest takes the trick.
The other side euchres you, for two points.
Euchre. You and Lina Rossi against the clerk and the guest. 6 to 10.
That's the game.

  • To the north: Lina Rossi.
The game window closes.
```
