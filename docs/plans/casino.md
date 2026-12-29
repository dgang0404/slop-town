# A casino, or a gaming room at the inn

Status: the owner's idea, recorded 13 December 2026. Worked out in detail below ("The design in detail"). Not built. It needs [money](money.md) first, and sits with the other new places ([gym and entertainment](gym-and-entertainment.md)).

## The owner's idea

- A **casino, an inn or something like it** with **roulette, blackjack and slot machines**.
- The games are in the **house's favour, 52 in a hundred**.
- A **lucky item**, from the seed, **flips it: 52 in a hundred in your favour** while you have it.

## The shape

- **The place fits the era.** Like the cinema or theatre, the kind of place comes from the town's era: a casino in a present-day town, a gaming room at the inn in an older one, a pack's own elsewhere. It's a business like the others, with workers (a dealer, a croupier, someone behind the bar), opening hours and regulars.
- **The games.**
  - **Roulette:** pick red or black, odd or even, or a number, and watch one spin.
  - **Blackjack:** a hand against the dealer, using the same deck code as poker ([hobbies and play](hobbies-and-play.md), step 10).
  - **Slot machines:** one pull, one line of what comes up.

  Each is one sentence a turn in the terminal, played through the numbered menu with Up/Down and Enter, and read out sensibly by a screen reader.
- **The house's edge.** Each game is set so that, over many plays, a stake wins 48 times in a hundred and the house 52. That's a rule in the simulation, not a number shown to the player. Anyone can feel it over an evening, and someone with a high intellect may remark that the house always wins in the end.
- **The lucky item.** The seed puts one or a few lucky items in the town: a charm, a coin, a ribbon, a die, picked from a list in the word database. Whoever carries one finds the odds flipped, 52 in a hundred their way, at every game in the casino. Nothing announces it. It shows only in how the evenings go. Townsfolk can carry one too, by the same rules, and a regular who wins too often may be talked about. A lucky item can be given, lost, found, traded or stolen ([law and combat](law-and-combat.md)).
- **Nobody is ruined in the base game.** Stakes are money, and everyone keeps the same reserve that can't be bet, as at poker ([money](money.md)). Nobody goes hungry or homeless for it. Losing costs treats and outings. A pack can lower the reserve, as the owner asked.
- **The same rules for everyone.** Townsfolk play by their nature and the seed: some never go, some go on a Friday, some can't stay away. Winning and losing touch their mood and their money as they do the player's.

## Questions for the owner

- **How rare is luck?** One lucky item in the whole town, or a few? Is it always found somewhere, or carried by a townsperson from the start?
- **Does it wear off?** Lucky for good, or lucky for a seeded while and then ordinary?
- **Only the casino?** Does the lucky item also help at poker and the other card games, or only against the house?

**The owner's answers (15 December 2026):** one lucky item per town, and it can always be found: at home, in a shop, or carried by someone. It doesn't wear off. It helps only against the house, not at poker or the other card games.

## Steps

1. The casino, or the inn's gaming room, as a business that fits the era.
2. Roulette and slot machines, with the house's 52 in a hundred.
3. Blackjack at the dealer's table, using the poker deck.
4. Lucky items from the seed, and the flipped odds.
5. Townsfolk who play, by nature.

Each step works in small towns for tests and is played in a large town with a printout read through.

## The owner's answers (14 December 2026)

- **Finding the lucky item:** a seeded quest or task, and rare to come by.
- **Only the games of chance:** slot machines and roulette. The card games stay pure: "they are real games with real cards". Card games that are easy and fun to play in the terminal could be a big part of the game.
- **Lucky for good:** once someone has the item, it stays lucky.

## The design in detail (14 December 2026)

### Which games

- **Games of chance, with the house's 52** in a hundred and the lucky item: **roulette and the slot machines.** Also the wheel of fortune at the fair and the pier's penny slots ([pastimes](pastimes.md)), by the same rule.
- **Blackjack** is a real card game, so it stays pure (owner, 14 December): a real deck, real rules, and the dealer's fixed rules. The house's edge comes from the rules themselves, as in a real casino, not from a set number. The lucky item doesn't touch it.
- **Every game can be played by roll** ("let my character play"), and opens the game window when played by hand.

### Roulette

- **The wheel:** thirty-seven pockets, numbers 0 to 36, red and black, and the green zero. That's the traditional single-zero wheel, nobody's own.
- **Bets offered as numbered lines,** each one stake:
  - red or black;
  - odd or even;
  - low (1 to 18) or high (19 to 36);
  - a dozen;
  - a single number.
- **The spin:**
  - one turn, told in a sentence or two: the ball rattles, slows, drops into "seventeen, black";
  - in the game window, a wheel and the table's chips.
- **The 52 in a hundred:**
  - the real single-zero wheel already gives the house a small edge;
  - the simulation tunes the spin so even-money bets (red or black, odd or even, low or high) win 48 in a hundred, and other bets pay so that over many spins the house keeps the same share;
  - with the lucky item, the even-money bets win 52 in a hundred.
  
  It's never shown as a number; it's felt over an evening.

### The slot machines

- **A pull is one turn:** three reels of seeded symbols fitting the era (fruit and bells in the fifties, ships and stars in the colony), told as a line: "cherry, cherry, bell".
- **Paying out:** a small table of wins, tuned so a stake comes back 48 in a hundred over many pulls, or 52 with the lucky item.
- **A machine's name** is seeded, and the arcade's high-score idea becomes "biggest win" talk among the regulars.

### Blackjack

- **The rules:**
  - a hand against the dealer from the same deck code as poker;
  - the player draws or stands;
  - the dealer draws to sixteen and stands on seventeen;
  - a natural pays a little more.
- **Choices as numbered lines:** hit, stand, and later double.
- **Townsfolk sit at the table too,** by nature, with their own hands. A careful player stands sooner; a bold one draws on fifteen.

### The lucky item, in detail

- **Rare and from the seed (owner, 14 December):**
  - the town holds one, sometimes two in a big town;
  - it's found by a seeded quest or task: a lost charm returned to an old gambler who gives it in thanks, a coin found in a well during a town day, a die won from the fortune machine;
  - the item and its finding come from lists in the word database.
- **Lucky for good:** whoever holds it has the even-money odds flipped, for as long as they hold it.
- **It can be given, lost, found, traded or stolen** ([law and combat](law-and-combat.md)). Townsfolk who win too often are talked about.
- **Nothing announces it.** A high-intellect character may remark "I've been winning a lot since I found this." Hearsay can spread.

### Money, and nobody ruined

- **Stakes are money,** and the poker reserve holds: everyone keeps what they need for the day, and that can't be bet.
- **Losing costs treats and outings, never food or a bed.** The council's shelter and meals are always there ([council and care](council-and-care.md)).
- **Townsfolk play by nature:** some never go, some go on payday, some can't stay away. Losing lowers mood and winning lifts it. A run of losses can make someone borrow from a friend ([money](money.md), loans) or quarrel.
- A pack can lower the reserve.

### The place

- A casino in a present-day town, a gaming room at the inn in older settings, a games deck in the colony. It has a croupier, a dealer, a cashier and a doorman, by roles.
- It's open evenings. Its regulars know each other, and the paper prints a big win.

### Steps

(After money and the game window.)
1. **The place, by era, with its roles and hours.**
2. **Roulette:** bets, the spin, the 48 and 52 in a hundred.
   - Test: over ten thousand seeded spins, even-money bets win between 47 and 49 in a hundred, and between 51 and 53 with the lucky item; payouts on the other bets keep the house's share.
3. **The slot machines,** tuned the same way.
   - Test: the long-run return is in range with and without the item.
4. **Blackjack,** with the dealer's rules and no lucky item.
   - Test: the dealer's rules are always followed; the lucky item changes nothing.
5. **The lucky item's quest,** the item in town, being given, lost, found and stolen.
6. **Townsfolk regulars,** by nature, with talk and the paper.

### Worked out for building, 29 December 2026 (nothing built yet)

- **The place** is a kind of its own, `casino`, added beside the street's draw like the observatory (`addedApart`, `addOwnPlots`, the `Workplace` fallback draw), open 17 to 22 and named by its setting. Grown-ups only.
- **The odds, out of 450.** A bet that returns `n` stakes when it wins (2 for red, 3 for a dozen, 36 for a number) wins 432/`n` times, or 468/`n` with the lucky item. That's 48 and 52 in a hundred on red, and the same share for the house on every bet. The win is drawn first, then a pocket that fits it.
- **The slots, out of 4,500 pulls.** Two alike returns 2 stakes, three alike 6, and three of the best 50. That's 1,335, 200 and 9 pulls, or 1,455, 220 and 9 with the lucky item: the same 96 and 104 in a hundred back.
- **The money** goes straight between the player and the house, with no tax on a bet, which would eat the house's edge. The house turns down a bet it couldn't pay out, and nobody can bet what they keep back (`moneyKeptBack`).
- **`bet` is already taken** by fight nights (`ActionBet`), so the typed command has to tell the two apart by where you are.

After these steps: [the Card Room](card-room.md), a pack of ten more card games on a shared card core, with its research prompt ready to paste (owner, 15 December 2026).
