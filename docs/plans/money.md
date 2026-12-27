# Money

Status: the owner decided on 13 December 2026 that the game needs money, built right after the supply chains' streamlining step. Steps 1 to 4 are built (14 December 2026, below); the later steps are roadmap step 18's. The [master design](../design/Slop_Town_Master_Design_Revised_v7.docx) already plans it, in "Economy, law, and social order" and "Social and Economic Simulation": a lightweight, emergent economy of the town's own, with money, wages, prices, debts, property and theft, where people and businesses hold money, and where trust, favours and reputation shape who trades with whom.

## Why now

Several things are waiting on it:
- shops hand goods out for nothing, and supply chains carry them between businesses for nothing ([supply chains](supply-chains.md));
- clothes, furniture, the gym and the cinema need a way to pay ([clothes and furniture](clothes-and-furniture.md), [gym and entertainment](gym-and-entertainment.md));
- poker stakes are a hidden "spare" amount until money step 3 ([hobbies and play](hobbies-and-play.md), step 10);
- the needs in the master design list money with food and sleep, and "one who needs money may take a second job".

## The shape

- **Who holds it.** Every person, every household and every business has money: an exact amount the simulation owns. A character speaks of it in words ("enough for the week", "not much left"), and counting it shows the exact amount. Others' money stays hidden: the player learns only what their character sees or is told.
- **Where it comes from.** Wages from work, paid at the end of a shift or a week, by the business that employs them; the business's money comes from what it sells. Nothing is made from nothing after a new town starts, except a starting purse from the seed.
- **What it's for.** Buying from shops: food, clothes, furniture, a ticket, a gym session. A business buys what its supply chain brings it, so a delivery is also a sale. Prices come from the word database and the seed, and can change with how short something is.
- **The currency fits the town.** The seed picks the currency's name from a list in the word database; a pack adds to it or brings its own (a hedge-magic town's coins, a science-fiction town's credits). No real currency.
- **Same rules for everyone.** Townsfolk earn, spend, run short and save by the same rules as the player. Running short is felt: someone skips the tea room, asks for a loan, or takes a second job, by their nature. Nobody goes without food or a bed.
- **Lending and debts.** Asking a friend for a loan, and owing them, by trust ([trust earned](narration-engine.md)). A debt that isn't paid back costs trust.
- **Theft.** Taking money or goods is the law's business ([law and combat](law-and-combat.md)); with no witness it can stay a mystery.
- **Gambling.** Poker stakes become money, always with a reserve that can't be bet in the base game, so nobody loses what they need; a pack can lower it, as the owner asked.
- **A whole town economy, built up in steps.** Wages, sales, supplies and household spending first; savings, rent and a bank only once the simpler parts work and the owner agrees.

## The owner's answers (13 December 2026)

- **A whole town economy.** Not a purse and a few prices: the town's money goes round. Every business pays wages, buys its supplies and sells its goods; every household earns and spends; shortages move prices. The master design's households, ownership, employment and trade relationships all belong in it, kept lightweight and emergent.
- **Exact amounts.** Counting your money shows the exact amount. In ordinary narration a character still speaks of it in words.
- **The currency.** A seeded pick from a list, like every other name in the town. Packs add to the list or replace it.
- **Money from more than jobs** (14 December 2026). Players and townsfolk can earn from their hobbies once they're good enough: a musician paid to play at the pub, a painter selling a picture, a good footballer paid to coach. Some people's jobs are other people's hobbies: a sports coach, a music teacher, a dance teacher, paid by the people they teach. People can keep gardens and trade what they grow or make, with each other or with the shops. A farmer grows for a living; someone with a garden grows for themselves and sells or swaps what's spare.

- **Where in the order.** Right after streamlining in the supply chains, since chains as data, clothes, the gym and the cinema all need prices.
- **Nobody goes hungry in the base game.** The town looks after everyone, like a good, generous society: a well-run shelter with a bed and meals for anyone without a home or money, and free meals for anyone who's short. Running out of money means fewer treats and outings, never hunger or sleeping in the street. Packs can make it harsher.

## Steps

**Steps 6 and 7, and taxes into the council's budget, are roadmap step 12's** (owner, 24 December 2026); step 5 comes as each thing to pay for is built.

**The gaps, and the owner's answers (24 December 2026, by the question tool; all in roadmap step 12):**
- **Taxes, from businesses and wages:** a share of every sale and every wage, taken as it's paid; the rate is the town's, seeded, and the council can vote it up or down as a matter. The council's budget pays the public workers (the hospital, fire station, council and job centre), the free kitchen, the shelter, approved builds and funerals.
- **No rent:** homes are the council's and free to live in, paid for by taxes, so losing money never loses a home. A political pack can bring rent and landlords.
- **Savings at the bank, no interest:** anyone can put money in and take it out at the bank, a real place with a teller; careful natures save, others spend, and saving for something shows in talk.
- **Townsfolk shop by need:** what they need and want (food, gifts, treats, tools for their hobbies), by nature and purse, taken home; prices rise a little when something's short.
- **A business in trouble:** one that runs low cuts hours, asks the council for help, or closes for a while, and its staff go to the job centre.
- **Funerals paid** from the council's budget, so no family pays; the undertaker's is paid from it.
- **Plain money words:** narration names money plainly ("you've 12 dollars left"), not "what you can spare".
- **Real money by region** (replacing "no real currency" of 13 December): a Midwest town counts in dollars and cents, an English town in pounds and pence. The made-up money (tallies, bobbins and the rest) stays for settings that want it, such as the garden town, and for packs.

1. Money held by people and businesses, a starting purse from the seed, and wages from work.
2. Buying from shops, with prices, and the delivery between businesses as a sale.
3. Poker stakes in money, with the reserve. The hand-over notes are in [hobbies and play](hobbies-and-play.md), step 10: replace `giveSpare`'s starting allowance, connect `canStake`, the table's `Purse` and `installPoker` to the same balances as the shops, check that a saved hand counts each stake once, and check that paying out the pot keeps the total.
4. Running short: what people do about it, loans and debts, and the shelter and free meals that mean nobody goes hungry or homeless.
5. Money for clothes, furniture, the gym and the cinema, as each is built.
6. Earning from hobbies: paid performances, selling what you make, and teaching or coaching once skilled enough; and jobs that are hobbies, such as a sports coach or a music teacher.
7. Gardens and trade: growing for yourself, and selling or swapping what's spare, by the same rules for everyone. Farmers grow for a living (the supply chains' farming step).

Each step works in small towns for tests and is played in a large town with a printout read through.

## Results

### Step 1: purses, funds and wages (14 December 2026)

Built in `internal/simulation/money.go`, for every sized town on the minute clock, large or small.
- **The currency.** The seed picks one from a list: tallies, bobbins, thimbles, pips, chits or acorns. None is a real currency. A pack adds to the list or replaces it (`currencies` in its `lists.json`). Seed 42's town uses chits.
- **Purses.** Every adult starts with a seeded 40 to 240, and every child 0 to 12, the player by the same rule. Each business and the workplace starts with a seeded 3,000 to 8,000 for wages and supplies. Nothing is made from nothing after that.
- **Wages.** At the end of a shift, whoever worked it is paid a day's wage by their business: a seeded 30 to 70 for each job at each place. The workplace's staff are paid at closing, and its hands at the end of their shifts. A business that can't pay in full pays what it has. Nobody is paid for a day off, and the player has no wage until they have a job.
- **Counting.** `count money` (or `money`) takes no game time and gives the exact amount: "You count your money: 136 chits." It's in the menu under "Journal and more…", first, and in `help`. Others' money stays hidden.
- **Saved.** People's money is saved with them, a business's with the business, and the workplace's as `WorkplaceMoney`. Validation refuses negative money, or money in a town without it.

`TestMoneyAndWages` checks seed 42:
- the currency is from the list;
- every purse and fund is in its range;
- a day's wages pay 66 people and skip 18 who were off;
- nobody is paid without working, and the town's total is unchanged;
- counting gives the exact amount;
- the save restores.

Not yet: buying and selling (step 2), so for now money only moves as wages and businesses slowly pay out their funds. At a seeded 30 to 70 a head, a business's fund lasts some weeks to months before step 2 brings money back in.


### Step 2: shops (14 December 2026)

- Each street business sells the wares the catalog lists for its kind (new `shop_ware` table, 78 rows), as real things on its counter. At opening it puts out a seeded two to four of each; each delivery taken in adds one to three more, up to eight of each. Prices are a seeded pick within each ware's range, a tenth to three tenths dearer on a day its delivery didn't come.
- `buy NAME` works in an open shop with someone working there. It is offered in the menu under Things for each ware. Taking a ware without paying is refused ("That's for sale. Buy it instead."), and carrying limits apply. Look in an open shop says what's for sale and the prices. Identical things are now counted by direction too ("four wooden tops, three kites").
- Townsfolk in a shop off work buy something one visit in three, if they can afford it and keep 20 back. A delivery taken in is paid for: the shop pays its supplier a seeded 20–60.
- `TestShopsAndSales` (seed 42, large town, to about four o'clock): 61 wares put out, 3 bought by townsfolk, the town's total money unchanged; the player buys, can't take one unpaid, sees the prices; the save restores. Passed.
- Played seed 1 large: the toyshop at 9:30 showed "For sale here: a wooden top, 6 bobbins; a kite, 14 bobbins; a jigsaw puzzle, 6 bobbins."; bought the kite and the top; the third purchase was refused for full hands.
- Rough still: townsfolk buy rarely (3 in a day across the town); the wares they buy vanish rather than going home with them.

### Step 4, first part: free meals (14 December 2026)

- Food someone can't afford at a café, tea room, greengrocer's, butcher's or fishmonger's is given free, "on the town", once a day each: "The {item} is on the town: you haven't the money, and nobody here goes hungry." A hungry townsperson without the money who is in such a shop is fed there the same way.
- `TestShopsAndSales` now also checks, at eleven on seed 42, that a player with no money gets one free meal and not a second the same day, with the town's total unchanged. Passed.
- The shelter waits for the new public buildings ([the council and the hospital](council-and-care.md), both built); the owner put it in roadmap step 12 (24 December 2026). Loans and debts are still to come.

### Checks for steps 1, 2 and 4's free meals (14 December 2026)

With townsfolk lending a hand ([supply chains](supply-chains.md)), checked together: the full suite passed (simulation 2370s), and the smoke hash was unchanged. Every printout was replayed; four changed, only by the shops' wares and prices, and were read and recorded again: town-11-ordinary-day, town-28-overhearing, town-42-large-first-day and town-42-the-culprit-taken. Fixed after reading them: "scarfs" is now "scarves"; the map shows at most three wares on a counter's square, not one each; and the prices stay out of the journal. One test that compares a small town's people with a bigger town's now allows for the purse.

### Step 3: poker for money (14 December 2026)

Following the hand-over in [hobbies and play](hobbies-and-play.md), step 10. In a town with money, poker is played with each player's own money; the old hidden allowance (`Spare`) is kept only for towns without money, and refused in a town with it.
- The stake and the reserve nobody can bet are the town's, seeded picks from lists (stakes 1, 2, 3 or 5; reserves 15, 20, 25 or 30), and saved with each hand.
- Money that changes during a hand (wages, buying something) keeps the table's purse in step. Someone who spends below their reserve mid-hand just can't bet again.
- The pot counts as town money while a hand is on, so the town's total never changes (`moneyTotal`).
- `TestPokerKeepsAReserveAndHidesCards` now plays for money: the ante leaves the purse for the pot, nobody bets into their reserve, and the hand neither makes nor loses money. `TestShopsAndSales` counts the pot.
- Played on seed 42 (stake 2): 136 chits; ante, bet and call of 2 each; won with a straight; 142 chits. Narration still speaks of "what you can spare"; `count money` gives the exact amount.
- Every printout replayed the same, the smoke hash was unchanged, and the full suite passed (simulation 2542s).

### Step 4, second part: loans (14 December 2026)

`loans.go`. The same rules for the player and the townsfolk:
- **Asking.** Only someone running short (under the 20 a shopper keeps back) can ask, face to face: `borrow from NAME`, offered in the menu only then. The amount is the town's, a seeded pick from 10, 15, 20 or 25.
- **Lending.** The person asked lends if they like or trust the asker, don't distrust them, can spare it and still keep 20, and aren't already owed by them. Otherwise: "I'm sorry, I can't just now."
- **Paying back.** `pay back NAME`, face to face, as much as you have until it's paid. Paid in full by its due day (a seeded 5 to 9 days), the lender trusts you a step more. Not paid by then, a step less, once; it stays owed.
- **Townsfolk** running short who are in a shop with someone who'd lend ask them; one who owes and has money to spare pays back when face to face with their lender.
- **Counting money** says what you owe and what you're owed.
- `TestLoans` (seed 42, village): not short, no asking; a friend lends; part payment, then full, trusted a step more; a stranger says no; a late loan costs trust once; a townsperson borrows and pays back; the town's money never changes; the save restores. Passed.
- Checks: the full suite passed (simulation 2535s), every printout replayed the same, and the smoke hash was unchanged.

### Step 6, first part: paid for a performance (27 December 2026)

- **A performance pays** (`hobby_earnings.go`). Those who saw it may leave a coin or two, from what they can spare: more likely the better it was and the more they like whoever did it. A café, tea room or pub it happens in pays a seeded fee as well, unless they work there. It's shared when two did it together, and taxed like any income. The same for the player as for the townsfolk.
- **`tip NAME`, `tip 2 to NAME`:** the player tips when they choose to, within a seeded 8 to 15 minutes, once for each performance. The game never tips for them.
- `TestAPerformanceIsPaidFor` (seed 42, town): the town's money never changes, a better performer earns more, and nobody tips twice.
- **Selling what you make** waits for things to be made from materials (roadmap step 13).

### Step 6, second part: paid lessons (27 December 2026)

- **Coaching** (`coaching.go`). Someone as good at a hobby or a sport as a performer is can be paid to teach it, for a seeded 2 to 5, to anyone who's less good: `lesson in music from NAME`, or `coach NAME in music` for somebody who wants one. One lesson a day, a session's practice, and never past the teacher. A sport wants its pitch. A friend still explains for nothing.
- **Townsfolk** who meet of an evening over a hobby buy lessons from each other, never from the player unasked.
- `TestPaidCoaching` (seed 42, town): the town's money never changes; bought, given and bought between townsfolk.

### Step 6, third part: teachers for a living (27 December 2026)

- **Three places in every big town** (`teaching_places.go`, `teaching_places.sql`): a music room, a dance studio and a sports club, open from 13:00 to 21:00, each kept by someone good at what they teach. They're added like the allotments, so no town loses another place to them.
- **Lessons there** follow the same rules as any paid lesson, but the money goes in the till and the teacher has a wage; a sport needs no pitch; and somebody who has never tried it can start, with room for three hobbies.
- **Townsfolk** on their way out for an evening of music or dancing call in first when they want a lesson, and some go to the sports coach.
- `TestTeachersForALiving` and `TestTownsfolkGoForLessons` (seed 42, large town).
